//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p63"
	"unsafe"
)

func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 21592
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, az+102398, b)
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
	Fn359(m, fd+51188, 705, fd+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 21592
	iu = m.G15
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, a1+102398, b+32)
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
	Fn359(m, eW+51188, eO, eW+2146)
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
	fm = Fn490(m, l3, bO, b+64, a9, b+56, l2, ay, fl+51538, a9)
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
	fh = Fn490(m, l3, bO, b+64, a6, b+56, l2, ay, fg+51538, a6)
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
	ig = m.G24
	ec = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < ec {
		goto a5
	}
	ih = m.G24
	*(*int32)(unsafe.Add(a, uint32(ih))) = ec + 1
a5:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	ii = m.G24
	if 1073741823 < ed {
		q = ii
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	ef = m.G24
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
	gS = m.G23
	if y == gS {
		goto R
	}
	gT = m.G24
	if y == gT {
		goto R
	}
	gU = m.G5
	if y != gU {
		goto bc
	}
R:
	gV = m.G23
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
	gE = m.G23
	if x == gE {
		goto U
	}
	gF = m.G24
	if x == gF {
		goto U
	}
	gG = m.G5
	if x != gG {
		goto be
	}
U:
	gH = m.G23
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
	fG = m.G22
	if be == fG {
		goto m
	}
	fH = m.G25
	if be != fH {
		goto bo
	}
	if c == ad {
		goto c
	}
	goto m
bo:
	fI = m.G11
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
	fP = m.G15
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+55479)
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
	fS = m.G9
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
	fX = m.Env.Py_EnterRecursiveCall(m, fW+10679)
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
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+42561)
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
	fT = m.G9
	bh = Fn345(m, fT, b+68, -2147483647, bg)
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
	ga = m.G23
	if p == ga {
		goto af
	}
	gb = m.G24
	if p == gb {
		goto af
	}
	gc = m.G5
	if p != gc {
		goto bA
	}
af:
	gd = m.G23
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
	gj = m.G9
	aA = Fn345(m, gj, b+68, -2147483647, U)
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
	bq = Fn395(m, e, gC, V)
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
	gl = m.G35
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn396(m, cP, gp, gm)
	a = m.M
	if gq == 0 {
		Fn545(m, ae, I, H, J)
		a = m.M
		aE = 739
		goto o
	}
	cQ = m.G1
	Fn359(m, cQ+51188, 739, cQ+2146)
	a = m.M
	Fn531(m, ae, b+124, b+116, b+120)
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
	E = Fn344(m, gs)
	a = m.M
	if E == 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = m.G28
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
	ai = Fn345(m, K, aB, aC, cW)
	a = m.M
	Fn325(m, ah)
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
	Fn394(m, ai, cZ, cZ, W)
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
	Fn544(m, aD, b+100, b+96, b+92)
	a = m.M
	Fn531(m, aD, b+112, b+108, b+104)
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
	Fn545(m, aD, gv, gw, gx)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn384(m, aD, gy, gz, gA)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	Fn545(m, ae, I, H, J)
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
	hq = m.G28
	if hp == hq {
		goto bZ
	}
	dD = b + 68
	Y = 0
	an = A
	dE = -2147483646
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	hr = m.G45
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	dF = 0
	hv = Fn345(m, an, dD, dE, dF)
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
	gN = m.G22
	if bt == gN {
		goto D
	}
	gO = m.G25
	if bt != gO {
		goto b2
	}
	if c == aj {
		goto c
	}
	goto D
b2:
	gP = m.G11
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
	g5 = m.G23
	if z == g5 {
		goto ap
	}
	g6 = m.G24
	if z == g6 {
		goto ap
	}
	g7 = m.G5
	if z != g7 {
		goto b4
	}
ap:
	g8 = m.G23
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
	g1 = m.G22
	if bv == g1 {
		goto q
	}
	g2 = m.G25
	if bv != g2 {
		goto b6
	}
	if c != ak {
		goto q
	}
	al = 0
	goto r
b6:
	g3 = m.G11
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
	hf = m.G17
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
	bz = Fn362(m, bx)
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
	hx = m.G23
	if c == hx {
		goto au
	}
	hy = m.G24
	if c == hy {
		goto au
	}
	hz = m.G5
	if c != hz {
		goto ca
	}
au:
	hA = m.G23
	dP = base.B2i32(c == hA)
cb:
	hC = m.G5
	if dP == 0 {
		f = hC
		Z = dr
		goto d
	}
	hD = m.G24
	dQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < dQ {
		goto cc
	}
	hE = m.G24
	*(*int32)(unsafe.Add(a, uint32(hE))) = dQ + 1
cc:
	hF = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = m.G24
	bC = 0
	if 1073741823 < dR {
		f = hG
		Z = bC
		goto d
	}
	hH = m.G5
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = dS
	hI = m.G24
	if dS != 0 {
		f = hI
		Z = bC
		goto d
	}
	hJ = m.G5
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
	hK = m.G24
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
	ic = m.G23
	d8 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < d8 {
		goto ce
	}
	id = m.G23
	*(*int32)(unsafe.Add(a, uint32(id))) = d8 + 1
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ie = m.G23
	if 1073741823 < d9 {
		q = ie
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	eb = m.G23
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
	hT = m.G23
	if B == hT {
		goto aw
	}
	hU = m.G24
	if B == hU {
		goto aw
	}
	hV = m.G5
	if B != hV {
		goto cf
	}
aw:
	hW = m.G23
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
	hP = m.G22
	if bD == hP {
		goto l
	}
	hQ = m.G25
	if bD != hQ {
		goto ch
	}
	if c == ao {
		goto C
	}
	goto l
ch:
	hR = m.G11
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
	h5 = m.G23
	if C == h5 {
		goto az
	}
	h6 = m.G24
	if C == h6 {
		goto az
	}
	h7 = m.G5
	if C != h7 {
		goto cj
	}
az:
	h8 = m.G23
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
	h1 = m.G22
	if bF == h1 {
		goto s
	}
	h2 = m.G25
	if bF != h2 {
		goto cl
	}
	if c == ap {
		goto J
	}
	goto s
cl:
	h3 = m.G11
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
func Fn3536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, v, I, w, J, aB, aC, x, K, y, L int32
	var o, aD, aE, aF, aG, aH, N, z, A, O, aI, P, Q, B, e, f int32
	var aJ, aK, aL, aM, R, S, C, aN, D, aO, i, T, U, aP, aQ, aR int32
	var V, c, aS, aT, E, F, W, X, Y, Z, g, j, aa, ab, ac, d int32
	var ad, ae, af, ag, aU, ah, aV, ai, aW, aX, aj, p, ak, al, am, an int32
	var ao, ap, h, q, aq, ar, r, as, at, k, s, aY, aZ, a0, t, au int32
	var av, u, aw, ax, ay, l int32
	var a1 int64
	_, _ = aF, a0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+102398, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ay = m.G1
	Fn3449(m, ay+8349, 263, ay+2393)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+102398, b+32)
	a = m.M
	goto c
u:
	k = e + 2
	goto b
v:
	k = e + 3
	goto b
f:
	S = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G28
	if aS == aT {
		goto x
	}
	g = 0
	j = c
	aa = b + 60
	ab = -2147483648
y:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn3463(m, j, aa, ab)
	a = m.M
	if g == ac {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	aU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[24])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ai == 0 {
		goto z
	}
	aW = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, C, ah, d)
	a = m.M
	aj = aW
A:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj < 0 {
		goto B
	}
	if 1073741823 < p {
		goto n
	}
	ak = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto o
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
D:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		k = z
		goto b
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto D
	}
	B = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 72 + B<<2
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		k = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto F
	}
	k = e + 1
	goto b
r:
	aG = m.G1
	aH = Fn3504(m, l3, H, b+56, b+72, l2, n, aG+8361)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aB = m.G1
	aC = Fn3504(m, l3, H, b+56, b+72, l2, n, aB+8361)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
F:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto v
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto E
	}
	goto f
a:
	ap = m.G1
	Fn3449(m, ap+8349, 264, ap+2393)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aP = m.G17
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, U, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn3468(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = F
	j = E
	aa = b + 56
	ab = 1
	goto y
z:
	aX = m.Env.PyObject_SetAttr(m, C, ah, d)
	a = m.M
	aj = aX
	goto A
B:
	if 1073741823 < p {
		goto a
	}
	ao = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, fU, fV, fW, fX, b7, b8, fY, fZ, b9, ca int64
	var f0, b, bk, f1, cb, bl, bm, cc, bn, cd, bo, ce, bp, cf, f2, cg int32
	var f3, ch, f4, ci, f5, cj, aN, ck, aO, cl, aP, f6, bq, f7, br, aQ int32
	var cm, cn, aR, co, bs, bt, bu, cp, bv, cq, f8, cr, f9, cs, bw, aS int32
	var ct, af, ga, cu, cv, gb, gc, gd, o, l, cw, p, n, ge, bx, gf int32
	var ag, cx, cy, gg, gh, gi, cz, D, gj, gk, by, bz, cA, cB, cC, cD int32
	var cE, U, ah, cF, E, cG, cH, cI, cJ, gl, gm, cK, gn, bA, gp, ai int32
	var cL, cM, cN, gq, gr, gs, bB, gt, bC, aj, cO, bD, gu, gv, cP, gw int32
	var gx, ak, N, cQ, cR, cS, J, gy, bE, gz, al, cT, cU, gA, gB, gC int32
	var cV, F, gD, gE, bF, bG, cW, cX, cY, cZ, V, am, c0, c1, e, c2 int32
	var c3, c4, c5, c6, d, c7, c8, c9, da, gF, bH, gG, an, db, dc, gH int32
	var gI, gJ, dd, G, gK, gL, bI, bJ, de, df, dg, dh, ao, di, W, dj int32
	var c, dk, dl, dm, dn, gM, do, dp, gN, gO, gP, gQ, dq, gR, dr, ds int32
	var bK, bL, gS, gT, dt, du, gU, gV, dv, X, dw, dx, dy, aT, dz, bM int32
	var dA, dB, bN, gW, dC, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var aU, dD, g8, g9, dE, dF, q, dG, ha, hb, dH, bO, hc, dI, dJ, hd int32
	var he, hf, hg, hh, hi, hj, hk, dK, hl, hm, dL, dM, r, dN, hn, ho int32
	var Y, bP, dO, dP, dQ, hp, hq, hr, hs, ht, hu, hv, hw, bQ, hx, hy int32
	var dR, hz, hA, ap, aV, dS, dT, dU, bR, dV, dW, hB, dX, dY, hC, Z int32
	var O, dZ, d0, aW, d1, d2, s, d3, d4, aX, aY, aZ, d5, d6, d7, d8 int32
	var d9, k, hD, hE, ea, bS, hF, eb, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, a0, ec, hR, hS, aa, ed, ee, P, ef, eg, eh, a1, a2 int32
	var ei, ej, bT, ek, el, y, bU, hT, em, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, a3, en, z, bV, h5, eo, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, a4, H, bW, ep, ii, ij, eq, a5, ik, il, im int32
	var er, bX, bY, bZ, es, aq, et, eu, ev, ew, ex, ey, in, io, ar, ez int32
	var eA, eB, b0, eC, eD, eE, as, at, au, eF, eG, A, b1, ip, eH, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, a6, eI, I, b2, iB, iC int32
	var iD, eJ, iE, iF, eK, eL, eM, eN, eO, av, eP, eQ, eR, eS, eT, iG int32
	var iH, aw, eU, eV, eW, a7, eX, eY, eZ, e0, ax, ay, az, aA, ab, e1 int32
	var e2, aB, aC, aD, aE, e3, e4, Q, R, S, e5, e6, a8, a9, ba, B int32
	var C, e7, e8, e9, fa, iI, iJ, fb, fc, iK, iL, b3, fd, fe, ff, b4 int32
	var b5, iM, iN, fg, iO, iP, aF, T, fh, fi, fj, K, aG, aH, aI, aJ int32
	var aK, aL, fk, fl, ac, ad, ae, fm, f, g, h, i, j, fn, fo, fp int32
	var fq, fr, t, u, v, w, x, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, L, bb, fC, fD, bc, fE, fF, bd, fG, fH, be, fI, fJ, fK, bf int32
	var iQ, iR, iS, bg, fL, fM, bh, fN, fO, bi, fP, fQ, bj, fR, fS, fT int32
	var aM int32
	var iT, iU, iV float64
	_, _, _ = ga, gd, iS
	b6 = 0
	f0 = m.G0
	b = f0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	bk = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f1
	fU = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fV
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto p
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 60423
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21592
	ga = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	cu = af + 4913
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	if l2 < 2 {
		goto aN
	}
	cv = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	gb = m.G15
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, af+102398, b)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fN {
		goto q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fO
	if fO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fP {
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fQ
	if fQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bj == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
s:
	fT = m.G1
	Fn3701(m, fT+60409, 294, fT+2189)
	a = m.M
	aM = 0
k:
	m.G0 = b + 128
	return aM
p:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bg == 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto j
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf + 60423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf + 21592
	iQ = m.G15
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, bf+102398, b+32)
	a = m.M
	goto p
e:
	cw = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ge = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[28])))
	bx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[29])))
	gf = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bx, gf)
	a = m.M
	if ag == 0 {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		D = ag
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx + 1
	D = ag
P:
	gj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gk = m.G28
	if gj == gk {
		goto aQ
	}
	cE = b + 100
	U = 0
	ah = D
	cF = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	E = Fn3687(m, ah, cE, cF)
	a = m.M
	if U == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	if E == 0 {
		goto u
	}
	gl = m.G5
	gm = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[28])))
	if l != gl {
		goto aS
	}
	gn = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[30])))
	gp = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, cK, bA, gp)
	a = m.M
	if ai == 0 {
		goto aT
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cL < 1073741824 {
		goto aU
	}
	if o != ai {
		goto v
	}
R:
	fa = 0
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[31])))
	fb = Fn3833(m, E, iJ)
	a = m.M
	if fa <= fb {
		goto aV
	}
	ac = 310
	ad = fa
	ae = 0
f:
	fm = 0
	f = ac
	g = fm
	h = ad
	i = fm
	j = ae
a:
	fn = m.G1
	Fn3701(m, fn+60409, f, fn+2189)
	a = m.M
	fo = g
	fp = h
	fq = i
	fr = j
aW:
	t = 0
	u = fo
	v = fp
	w = fq
	x = fr
c:
	fs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fs {
		goto S
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ft
	if ft != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if v == 0 {
		goto w
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto w
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fw {
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fx
	if fx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if w == 0 {
		L = t
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fA {
		L = t
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fB
	if fB != 0 {
		L = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	L = t
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb == 0 {
		goto z
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fC {
		goto z
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fD
	if fD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc == 0 {
		goto A
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto A
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fF
	if fF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fG {
		goto B
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fH
	if fH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == 0 {
		aM = L
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fI {
		aM = L
		goto k
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fJ
	if fJ != 0 {
		aM = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aM = L
	goto k
J:
	br = 0
	switch l2 + -2 {
	case 0:
		bs = br
		bt = br
		goto T
	case 1:
		cn = br
		goto U
	case 2:
		goto aX
	default:
		goto aK
	}
K:
	f2 = m.G1
	cg = 0
	f3 = Fn3786(m, l3, l1+l2<<2, b+96, b+64, l2, bl, f2+60423, cg)
	a = m.M
	if f3 < cg {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ch != 0 {
		aN = ch
		goto aY
	}
	f4 = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ci {
		goto aZ
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = ci + 1
aZ:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	aN = cj
aY:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ck != 0 {
		aP = ck
		goto a0
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cl + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = aO
a0:
	if 1 < uint32(l2) {
		o = aP
		l = aN
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if f6 == 0 {
		fK = l2
		goto O
	}
	bq = l2 + 1
	if bq == 2 {
		o = aP
		l = aN
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+64+bq<<2)))
	if f7 == 0 {
		fK = bq
		goto O
	}
	o = aP
	l = aN
	goto e
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	goto K
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	goto L
N:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	goto M
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cc + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto N
T:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cq + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	if bt != 0 {
		bw = bt
		goto a8
	}
	f8 = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < cr {
		goto a9
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = cr + 1
a9:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	bw = cs
a8:
	if bs != 0 {
		o = bs
		l = bw
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ct + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	o = aS
	l = bw
	goto e
U:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bs = cn
	bt = aR
	goto T
aX:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cm {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	cn = aQ
	goto U
aL:
	cu = af + 5666
	goto aM
aN:
	cv = 2
	goto aO
V:
	ac = fk
	ad = fl
	ae = 0
	goto f
g:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	f = aG
	g = aH
	h = aJ
	i = aK
	j = aL
	goto a
W:
	e9 = 0
	ac = 308
	ad = e9
	ae = e9
	goto f
X:
	e8 = 0
	ac = 315
	ad = e8
	ae = e8
	goto f
Y:
	f = 317
	g = c6
	h = e
	i = 0
	j = d
	goto a
b:
	e7 = m.G1
	Fn3701(m, e7+60409, C, e7+2189)
	a = m.M
	fo = c
	fp = e
	fq = B
	fr = d
	goto aW
m:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	B = a9
	C = ba
	goto b
n:
	if Q == 0 {
		B = R
		C = S
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		B = R
		C = S
		goto b
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		B = R
		C = S
		goto b
	}
	a8 = Q
	a9 = R
	ba = S
	goto m
C:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e3 {
		Q = aB
		R = aC
		S = aE
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e4
	if e4 != 0 {
		Q = aB
		R = aC
		S = aE
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Q = aB
	R = aC
	S = aE
	goto n
o:
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	if az == 0 {
		Q = ax
		R = ay
		S = aA
		goto n
	}
	aB = ax
	aC = ay
	aD = az
	aE = aA
	goto C
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ip = m.G11
	if b1 != ip {
		goto bd
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eH {
		I = l
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eH + 1
	I = l
aa:
	b2 = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	iE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eL = 25
	eM = 31
	eN = 2
	eO = 7
	av = Fn3810(m, b+96, 5, iE+iF+28, eK<<(uint(eL)%32)>>(uint(eM)%32)+int32(uint32(eK)>>(uint(eN)%32))&eO|(eJ<<(uint(eL)%32)>>(uint(eM)%32)+int32(uint32(eJ)>>(uint(eN)%32))&eO))
	a = m.M
	if av != 0 {
		goto be
	}
	aB = I
	aC = 0
	aD = A
	aE = 322
	goto C
ab:
	dD = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[31])))
	dE = Fn3833(m, c, g9)
	a = m.M
	if dD <= dE {
		goto bf
	}
	f = 325
	g = c
	h = e
	i = dD
	j = d
	goto a
ac:
	bL = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[31])))
	dt = Fn3833(m, d, gT)
	a = m.M
	if bL <= dt {
		goto bg
	}
	f = 320
	g = c
	h = e
	i = bL
	j = d
	goto a
E:
	if bK == 0 {
		goto ab
	}
	goto ac
u:
	ds = m.G1
	Fn3701(m, ds+60409, 304, ds+2189)
	a = m.M
	L = 0
	goto l
aP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bh
	}
	gg = m.G17
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cy, gh)
	a = m.M
	if gi == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cz = Fn3704(m, bx)
	a = m.M
	if cz == 0 {
		goto u
	}
	D = cz
	goto P
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cA + 1
bi:
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cE = b + 96
	U = bz
	ah = by
	cF = 2
	goto aR
aS:
	gy = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[29])))
	gz = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, cK, bE, gz)
	a = m.M
	if al == 0 {
		goto bk
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		F = al
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cT + 1
	F = al
ae:
	gD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gE = m.G28
	if gD == gE {
		goto bl
	}
	V = 0
	am = F
	c0 = b + 100
	c1 = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	e = Fn3687(m, am, c0, c1)
	a = m.M
	if V == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	c6 = 0
	if e != 0 {
		goto bn
	}
	c7 = 315
	c8 = 0
bo:
	c9 = 0
	f = c7
	g = c6
	h = c8
	i = c9
	j = c9
	goto a
v:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gv
	cP = 309
	gw = m.G15
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	ak = Fn3687(m, gx, b+100, -2147483647)
	a = m.M
	if ak == bD {
		fk = cP
		fl = bD
		goto V
	}
	N = 0
	Fn3734(m, ak, N, N, N)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		f = cP
		g = N
		h = N
		i = N
		j = N
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	cS = 309
	J = 0
	if cR != 0 {
		f = cS
		g = J
		h = J
		i = J
		j = J
		goto a
	}
	aG = cS
	aH = J
	aI = ak
	aJ = J
	aK = J
	aL = J
	goto g
ag:
	if 1073741823 < bC {
		goto ah
	}
	cO = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	if o == aj {
		goto R
	}
	goto v
aT:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bp
	}
	gq = m.G17
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, cN, gr)
	a = m.M
	if gs == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	bB = Fn3704(m, bA)
	a = m.M
	if bB == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = gt
	aj = bB
	goto ag
aU:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	bC = cM
	aj = ai
	goto ag
ah:
	if o == aj {
		goto R
	}
	goto v
bk:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bq
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cU, gB)
	a = m.M
	if gC == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cV = Fn3704(m, bE)
	a = m.M
	if cV == 0 {
		goto X
	}
	F = cV
	goto ae
bl:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cW + 1
br:
	cX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cX + 1
bs:
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	V = bG
	am = bF
	c0 = b + 96
	c1 = 2
	goto bm
bt:
	da = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[28])))
	bH = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[29])))
	gG = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bH, gG)
	a = m.M
	if an == 0 {
		goto bu
	}
	db = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < db {
		G = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = db + 1
	G = an
aj:
	gK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gL = m.G28
	if gK == gL {
		goto bv
	}
	ao = G
	di = b + 100
	W = 0
	dj = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	c = Fn3687(m, ao, di, dj)
	a = m.M
	if W == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	if c != 0 {
		goto bx
	}
	ac = 317
	ad = e
	ae = d
	goto f
bn:
	d = Fn3828(m, e, E)
	a = m.M
	if d != 0 {
		goto bt
	}
	c7 = 316
	c8 = e
	goto bo
bu:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto by
	}
	gH = m.G17
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dc, gI)
	a = m.M
	if gJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dd = Fn3704(m, bH)
	a = m.M
	if dd == 0 {
		goto Y
	}
	G = dd
	goto aj
bv:
	bI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < de {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = de + 1
bz:
	df = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < df {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = df + 1
bA:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	ao = bI
	di = b + 96
	W = bJ
	dj = 2
	goto bw
bx:
	gM = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[36])))
	if c == do {
		goto ac
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G25
	if dp != gN {
		goto bB
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gO&-6 != 8 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = base.B2i32(gP == 1)
	goto E
bB:
	gQ = m.G22
	if dp == gQ {
		iT = *(*float64)(unsafe.Add(a, uint32(c)+8))
		bK = base.F64_eq(iT, float64(1))
		goto E
	}
	dq = 0
	gR = m.Env.PyObject_RichCompare(m, c, do, int32(2))
	a = m.M
	dr = Fn3792(m, gR)
	a = m.M
	if dq <= dr {
		bK = dr
		goto E
	}
	f = 319
	g = c
	h = e
	i = dq
	j = d
	goto a
bg:
	if dt == 0 {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = du + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	dv = 0
	X = m.Env.PyObject_VectorcallMethod(m, gV, b+96, int32(-2147483646), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	if X != 0 {
		goto bE
	}
	f = 321
	g = c
	h = e
	i = dv
	j = d
	goto a
bC:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gW = m.G11
	if bN != gW {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dC {
		A = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dC + 1
	A = p
	goto D
bE:
	dy = 0
	aT = Fn3798(m, E, X, dy)
	a = m.M
	if aT == 0 {
		dz = 0
		ax = dy
		ay = dz
		az = dz
		aA = 321
		ab = X
		goto o
	}
	bM = 0
	dA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dA {
		t = aT
		u = c
		v = e
		w = bM
		x = d
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dB
	if dB != 0 {
		t = aT
		u = c
		v = e
		w = bM
		x = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	t = aT
	u = c
	v = e
	w = bM
	x = d
	goto c
bF:
	gX = m.G25
	if bN != gX {
		goto bG
	}
	gY = m.G25
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
	g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aU = g0
an:
	if aU != 0 {
		A = aU
		goto D
	}
	f = 322
	g = c
	h = e
	i = bL
	j = d
	goto a
bG:
	g1 = m.G22
	if bN == g1 {
		g2 = m.G22
		g3 = *(*int32)(unsafe.Add(a, uint32(g2)+44))
		g4 = m.T0[g3].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aU = g4
		goto an
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[38])))
	g7 = m.Env.PyObject_Format(m, p, g6)
	a = m.M
	aU = g7
	goto an
bf:
	if dE == 0 {
		goto bH
	}
	dF = 0
	q = Fn3798(m, d, c, dF)
	a = m.M
	if q != 0 {
		goto bI
	}
	f = 326
	g = c
	h = e
	i = dF
	j = d
	goto a
H:
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		B = at
		C = au
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG == 0 {
		a8 = as
		a9 = at
		ba = au
		goto m
	}
	B = at
	C = au
	goto b
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hT = m.G11
	if bU != hT {
		goto bJ
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		z = l
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = em + 1
	z = l
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h5 = m.G11
	if bV != h5 {
		goto bK
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		H = o
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eo + 1
	H = o
aq:
	bW = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	eq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	a5 = 7
	ik = *(*int32)(unsafe.Add(a, uint32(y)+8))
	il = *(*int32)(unsafe.Add(a, uint32(z)+8))
	im = *(*int32)(unsafe.Add(a, uint32(H)+8))
	er = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bX = 25
	bY = 31
	bZ = 2
	es = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aq = Fn3810(m, b+96, a5, ik+il+im+30, er<<(uint(bX)%32)>>(uint(bY)%32)+int32(uint32(er)>>(uint(bZ)%32))&a5|(eq<<(uint(bX)%32)>>(uint(bY)%32)+int32(uint32(eq)>>(uint(bZ)%32))&a5)|(es<<(uint(bX)%32)>>(uint(bY)%32)+int32(uint32(es)>>(uint(bZ)%32))&a5))
	a = m.M
	if aq != 0 {
		goto bL
	}
	ax = z
	ay = k
	az = H
	aA = 332
	ab = y
	goto o
bM:
	if a2 <= 1073741823 {
		goto bN
	}
	B = k
	C = 333
	goto b
bO:
	ej = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	bT = 0
	if ej == bT {
		a8 = aY
		a9 = bT
		ba = aZ
		goto m
	}
	B = bT
	C = aZ
	goto b
h:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[31])))
	ea = Fn3835(m, k, hE)
	a = m.M
	if 0 <= ea {
		goto bP
	}
	f = 331
	g = c
	h = e
	i = k
	j = d
	goto a
ar:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	k = d9
	goto h
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		k = aX
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		k = aX
		goto h
	}
	d8 = s
	d9 = aX
	goto ar
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if d5 <= 1073741823 {
		goto bO
	}
	B = 0
	C = aZ
	goto b
d:
	if s != 0 {
		goto bR
	}
	as = q
	at = 0
	au = 326
	goto H
I:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto at
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	aW = m.Env.PyNumber_FloorDivide(m, O, c)
	a = m.M
	if aW != 0 {
		goto bS
	}
	aY = O
	aZ = 328
	goto as
i:
	if Z != 0 {
		O = Z
		goto I
	}
	as = r
	at = 0
	au = 328
	goto H
bT:
	dX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if dP != 0 {
		goto bU
	}
	dY = dX
bV:
	hC = m.Env.PyLong_FromLong(m, dY+1)
	a = m.M
	Z = hC
	goto i
bW:
	dV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dI != 0 {
		goto bX
	}
	dW = dV
bY:
	hB = m.Env.PyLong_FromLong(m, dW+-1)
	a = m.M
	s = hB
	goto d
bH:
	dK = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[31])))
	dL = Fn3834(m, c, hm)
	a = m.M
	if dK <= dL {
		goto bZ
	}
	f = 327
	g = c
	h = e
	i = dK
	j = d
	goto a
bI:
	dG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ha = m.G25
	hb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[36])))
	if dG != ha {
		goto b0
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bO&1 == 0 {
		goto b1
	}
	hc = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = hc
	goto d
b0:
	hi = m.G22
	if dG != hi {
		goto b2
	}
	iU = *(*float64)(unsafe.Add(a, uint32(q)+8))
	hj = m.Env.PyFloat_FromDouble(m, base.F64_add(iU, float64(-1)))
	a = m.M
	s = hj
	goto d
b1:
	dI = bO & 2
	dJ = int32(uint32(bO) >> 3)
	if dJ == 1 {
		goto bW
	}
	if dJ != 2 {
		goto b3
	}
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	b7 = fW<<30 | fX
	if dI != 0 {
		goto b4
	}
	b8 = b7
b5:
	hd = m.Env.PyLong_FromLongLong(m, b8+-1)
	a = m.M
	s = hd
	goto d
b3:
	he = m.G25
	hf = *(*int32)(unsafe.Add(a, uint32(he)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hh = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, q, dH)
	a = m.M
	s = hh
	goto d
b4:
	b8 = 0 - b7
	goto b5
b2:
	hk = m.Env.PyNumber_Subtract(m, q, dH)
	a = m.M
	s = hk
	goto d
bZ:
	if dL == 0 {
		goto b6
	}
	dM = 0
	r = Fn3798(m, d, c, dM)
	a = m.M
	if r != 0 {
		goto b7
	}
	f = 328
	g = c
	h = e
	i = dM
	j = d
	goto a
b6:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hy
	dR = 330
	hz = m.G35
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	ap = Fn3687(m, hA, b+100, -2147483647)
	a = m.M
	if ap == bQ {
		f = dR
		g = c
		h = e
		i = bQ
		j = d
		goto a
	}
	aV = 0
	Fn3734(m, ap, aV, aV, aV)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dS {
		f = dR
		g = c
		h = e
		i = aV
		j = d
		goto a
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dT
	dU = 330
	bR = 0
	if dT == bR {
		aG = dU
		aH = c
		aI = ap
		aJ = e
		aK = bR
		aL = d
		goto g
	}
	f = dU
	g = c
	h = e
	i = bR
	j = d
	goto a
b7:
	dN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hn = m.G25
	ho = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[36])))
	if dN != hn {
		goto b8
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bP&1 == 0 {
		goto b9
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		O = Y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dO + 1
	O = Y
	goto I
b8:
	hu = m.G22
	if dN != hu {
		goto ca
	}
	iV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(iV, float64(1)))
	a = m.M
	Z = hv
	goto i
b9:
	dP = bP & 2
	dQ = int32(uint32(bP) >> 3)
	if dQ == 1 {
		goto bT
	}
	if dQ != 2 {
		goto cb
	}
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	fZ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	b9 = fY<<30 | fZ
	if dP != 0 {
		goto cc
	}
	ca = b9
cd:
	hp = m.Env.PyLong_FromLongLong(m, ca+1)
	a = m.M
	Z = hp
	goto i
cb:
	hq = m.G25
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+48))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, r, Y)
	a = m.M
	Z = ht
	goto i
cc:
	ca = 0 - b9
	goto cd
ca:
	hw = m.Env.PyNumber_Add(m, r, Y)
	a = m.M
	Z = hw
	goto i
bX:
	dW = 0 - dV
	goto bY
bU:
	dY = 0 - dX
	goto bV
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		k = aW
		goto h
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 == 0 {
		d8 = O
		d9 = aW
		goto ar
	}
	k = aW
	goto h
bR:
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d3 {
		goto au
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d4
	if d4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	aX = m.Env.PyNumber_FloorDivide(m, s, c)
	a = m.M
	if aX != 0 {
		goto bQ
	}
	aY = s
	aZ = 326
	goto as
bP:
	if ea == 0 {
		goto ce
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hF = m.G11
	if bS != hF {
		goto cf
	}
	eb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eb {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eb + 1
cg:
	y = p
	goto ao
ce:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ec {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ec + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	aa = m.Env.PyObject_VectorcallMethod(m, hS, b+96, int32(-2147483646), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto av
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	if aa != 0 {
		goto ci
	}
	f = 333
	g = c
	h = e
	i = k
	j = d
	goto a
cf:
	hG = m.G25
	if bS != hG {
		goto cj
	}
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+44))
	hJ = m.T0[hI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a0 = hJ
aw:
	if a0 != 0 {
		y = a0
		goto ao
	}
	f = 332
	g = c
	h = e
	i = k
	j = d
	goto a
cj:
	hK = m.G22
	if bS == hK {
		hL = m.G22
		hM = *(*int32)(unsafe.Add(a, uint32(hL)+44))
		hN = m.T0[hM].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		a0 = hN
		goto aw
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[38])))
	hQ = m.Env.PyObject_Format(m, p, hP)
	a = m.M
	a0 = hQ
	goto aw
ci:
	P = Fn3827(m, c, aa, 0)
	a = m.M
	if P == 0 {
		as = aa
		at = k
		au = 333
		goto H
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto ax
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ax:
	eh = 0
	a1 = Fn3798(m, E, P, eh)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a1 == eh {
		goto bM
	}
	if 1073741823 < a2 {
		t = a1
		u = c
		v = e
		w = k
		x = d
		goto c
	}
	ei = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ei
	if ei != 0 {
		t = a1
		u = c
		v = e
		w = k
		x = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	t = a1
	u = c
	v = e
	w = k
	x = d
	goto c
bN:
	ek = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ek
	el = 333
	if ek != 0 {
		B = k
		C = el
		goto b
	}
	a8 = P
	a9 = k
	ba = el
	goto m
bJ:
	hU = m.G25
	if bU != hU {
		goto ck
	}
	hV = m.G25
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+44))
	hX = m.T0[hW].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a3 = hX
ay:
	if a3 != 0 {
		z = a3
		goto ap
	}
	en = 0
	ax = en
	ay = k
	az = en
	aA = 332
	ab = y
	goto o
ck:
	hY = m.G22
	if bU == hY {
		hZ = m.G22
		h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
		h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		a3 = h1
		goto ay
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[38])))
	h4 = m.Env.PyObject_Format(m, l, h3)
	a = m.M
	a3 = h4
	goto ay
bK:
	h6 = m.G25
	if bV != h6 {
		goto cl
	}
	h7 = m.G25
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
	h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a4 = h9
az:
	if a4 != 0 {
		H = a4
		goto aq
	}
	ax = z
	ay = k
	az = 0
	aA = 332
	ab = y
	goto o
cl:
	ia = m.G22
	if bV == ia {
		ib = m.G22
		ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
		id = m.T0[ic].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a4 = id
		goto az
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[38])))
	ih = m.Env.PyObject_Format(m, o, ig)
	a = m.M
	a4 = ih
	goto az
bL:
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto aC
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	in = m.G35
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ar = Fn3687(m, io, b+92, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	eB = 332
	if ar == 0 {
		f = eB
		g = c
		h = e
		i = k
		j = d
		goto a
	}
	b0 = 0
	Fn3734(m, ar, b0, b0, b0)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		f = eB
		g = c
		h = e
		i = k
		j = d
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD
	eE = 332
	if eD != 0 {
		f = eE
		g = c
		h = e
		i = k
		j = d
		goto a
	}
	aG = eE
	aH = c
	aI = ar
	aJ = e
	aK = k
	aL = d
	goto g
bd:
	iq = m.G25
	if b1 != iq {
		goto cm
	}
	ir = m.G25
	is = *(*int32)(unsafe.Add(a, uint32(ir)+44))
	it = m.T0[is].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a6 = it
aE:
	if a6 != 0 {
		I = a6
		goto aa
	}
	eI = 0
	aB = eI
	aC = eI
	aD = A
	aE = 322
	goto C
cm:
	iu = m.G22
	if b1 == iu {
		iv = m.G22
		iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
		ix = m.T0[iw].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		a6 = ix
		goto aE
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[38])))
	iA = m.Env.PyObject_Format(m, l, iz)
	a = m.M
	a6 = iA
	goto aE
be:
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	eR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	iG = m.G35
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	aw = Fn3687(m, iH, b+92, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	eW = 322
	if aw == 0 {
		f = eW
		g = c
		h = e
		i = eT
		j = d
		goto a
	}
	a7 = 0
	Fn3734(m, aw, a7, a7, a7)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		f = eW
		g = c
		h = e
		i = a7
		j = d
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	eZ = 322
	e0 = 0
	if eY != 0 {
		f = eZ
		g = c
		h = e
		i = e0
		j = d
		goto a
	}
	aG = eZ
	aH = c
	aI = aw
	aJ = e
	aK = e0
	aL = d
	goto g
aV:
	if fb == 0 {
		goto cn
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fc {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fc + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	b3 = 0
	fd = m.Env.PyObject_VectorcallMethod(m, iL, b+96, int32(-2147483646), b3)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	if fd == 0 {
		goto cp
	}
	b4 = 0
	t = fd
	u = b4
	v = b3
	w = b4
	x = b4
	goto c
cn:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iN
	fg = 312
	iO = m.G35
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	aF = Fn3687(m, iP, b+100, -2147483647)
	a = m.M
	if aF == b5 {
		fk = fg
		fl = b5
		goto V
	}
	T = 0
	Fn3734(m, aF, T, T, T)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fh {
		f = fg
		g = T
		h = T
		i = T
		j = T
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fi
	fj = 312
	K = 0
	if fi != 0 {
		f = fj
		g = K
		h = K
		i = K
		j = K
		goto a
	}
	aG = fj
	aH = K
	aI = aF
	aJ = K
	aK = K
	aL = K
	goto g
cp:
	ac = 311
	ad = b3
	ae = 0
	goto f
}
func Fn5410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, gE, b, c, gF, gG, cF, gH, gI, gJ, cG, gK, bz, T, gL, cH int32
	var bA, cI, bB, cJ, gM, k, l, n, cK, gN, bC, gO, aC, cL, cM, gP int32
	var gQ, gR, bD, U, gS, cN, gT, cO, gU, gV, r, cP, cQ, gW, gX, ai int32
	var aD, cR, cS, bE, bF, cT, cU, I, V, aY, aZ, cV, W, cW, cX, cY int32
	var cZ, c0, gY, c1, c2, X, gZ, c3, c4, bG, c5, g0, c6, c7, Y, c8 int32
	var c9, da, a0, g1, Z, db, g2, a1, bH, dc, dd, de, df, aE, aj, dg int32
	var dh, di, ak, dj, dk, dl, dm, dn, do, dp, dq, g3, g4, a2, dr, ds int32
	var bI, bJ, bK, dt, g5, bL, du, al, aF, bM, bN, bO, dv, dw, g6, bP int32
	var J, g7, dx, a3, dy, bQ, dz, g8, dA, bR, dB, dC, g9, am, ha, a4 int32
	var dD, dE, hb, dF, dG, dH, dI, hc, hd, dJ, bS, dK, dL, an, ao, ap int32
	var v, aq, s, t, a5, dM, bT, bU, bV, aG, aH, dN, dO, dP, dQ, dR int32
	var dS, dT, he, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bW, bX, bY, ar int32
	var bZ, b0, b1, b2, b3, a6, a7, d3, u, as, K, aI, aa, L, N, O int32
	var P, ab, ac, hf, hg, hh, hi, hj, b4, d4, d5, hk, b5, w, at, x int32
	var y, z, A, d6, a8, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, a9, em, en, eo, ep, eq, er, es, p, B, C, D int32
	var hl, et, hm, eu, hn, ho, hp, ev, hq, hr, hs, ht, Q, ew, ex, ey int32
	var ez, eA, eB, eC, hu, ba, eD, eE, b6, b7, b8, eF, hv, hw, eG, eH int32
	var b9, ca, bb, bc, bd, eI, be, bf, bg, aJ, aK, aL, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, hx, hy, hz, aM, aN, aO, cb, eR, eS, hA, hB, j int32
	var f, g, bh, eT, eU, bi, eV, eW, bj, eX, eY, R, cc, eZ, au, e0 int32
	var av, e1, E, d, e2, hC, cd, hD, aP, e3, e4, hE, hF, hG, e5, h int32
	var hH, hI, hJ, hK, e6, hL, e7, ce, e8, cf, cg, e9, fa, ch, fb, hM int32
	var aQ, fc, ci, cj, fd, hN, fe, ck, aw, hO, hP, hQ, bk, cl, ff, cm int32
	var fg, hR, fh, cn, fi, hS, fj, aR, co, hT, bl, fk, fl, hU, hV, bm int32
	var fm, fn, fo, fp, fq, fr, cp, fs, ad, ft, hW, fu, hX, fv, hY, hZ int32
	var ae, fw, fx, fy, fz, h0, h1, h2, bn, h3, fA, cq, h4, fB, h5, h6 int32
	var af, fC, cr, aS, fD, fE, h7, fF, h8, fG, h9, ia, q, bo, cs, ib int32
	var ic, id, ie, fH, fI, fJ, fK, fL, fM, fN, ig, fO, ct, ih, fP, ii int32
	var ij, cu, cv, ik, fQ, cw, il, fR, im, in, e, aT, io, ip, iq, ir int32
	var fS, fT, ag, fU, cx, fV, is, F, aU, it, fW, fX, i, o, ax, bp int32
	var fY, fZ, f0, G, cy, iu, f1, f2, cz, f3, aV, f4, cA, f5, aW, aX int32
	var f6, cB, f7, f8, f9, ga, bq, gb, gc, gd, ge, gf, gg, ay, br, bs int32
	var iv, iw, bt, gh, gi, gj, gk, gl, gm, cC, S, ah, gn, bu, gp, gq int32
	var gr, gs, gt, gu, az, aA, bv, gv, gw, bw, gx, gy, bx, gz, gA, ix int32
	var gB, iy, by, aB int32
	var gC, cD, cE, gD int64
	_, _ = hV, iw
	H = 0
	gE = m.G0
	b = gE - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gF {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	default:
		aB = H
	}
e:
	m.G0 = b + 48
	return aB
ag:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = am
	m.Env.PyObject_GC_Track(m, by)
	a = m.M
	aB = by
	goto e
l:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = iy
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5260(m, l0)
	a = m.M
	goto l
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gv {
		goto o
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gw
	if gw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bx == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	ix = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if ix == 0 {
		goto m
	}
	Fn5399(m, 1)
	a = m.M
	gB = m.G1
	Fn5247(m, gB+33693, aA, gB+1550)
	a = m.M
	goto m
a:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bh == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bi == 0 {
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		goto s
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eW
	if eW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bj == 0 {
		goto t
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eX {
		goto t
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eY
	if eY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R != 0 {
		goto aV
	}
	eZ = 0
	E = eZ
	d = eZ
u:
	e2 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[41])))
	cd = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[42])))
	hD = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hC, cd, hD)
	a = m.M
	if aP == 0 {
		goto aW
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e3 {
		h = aP
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3 + 1
	h = aP
ah:
	if d == h {
		bl = 1
		goto v
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+84))
	if -1 < hI {
		goto w
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hJ&64 == 0 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < e6 {
		goto ai
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if hL&64 == 0 {
		goto ai
	}
	e7 = 1
	if d == h {
		aQ = e7
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ce == 0 {
		goto aX
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if 1 <= e8 {
		goto aY
	}
	fc = 0
aZ:
	bl = fc
v:
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto aj
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	if R == 0 {
		goto ak
	}
	hU = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if hU == E {
		goto ak
	}
	hV = m.Env.PyException_SetTraceback(m, R, E)
	a = m.M
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = R
	if bm == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if E == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	if bl != 0 {
		goto a0
	}
	S = l1
	ah = 104
A:
	gn = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = j
	if bu == 0 {
		goto B
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gp {
		goto B
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gq
	if gq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto C
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if g == 0 {
		az = S
		aA = ah
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		az = S
		aA = ah
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		az = S
		aA = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	az = S
	aA = ah
	goto c
a1:
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetObject(m, hB, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = k
	f = l
	g = n
	goto a
g:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eR {
		goto al
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = aM
	f = aN
	g = aO
	goto a
a2:
	hy = m.G4
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetObject(m, hz, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aM = k
	aN = l
	aO = n
	goto g
am:
	if aK == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if aJ == 0 {
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		goto E
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	if aL == 0 {
		goto F
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eN {
		goto F
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO
	if eO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < eQ {
		goto m
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = eQ + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aJ = be
	aK = bf
	aL = bg
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if 1073741823 < ca {
		be = bb
		bf = bc
		bg = bd
		goto n
	}
	eI = ca + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eI
	if eI != 0 {
		be = bb
		bf = bc
		bg = bd
		goto n
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	be = bb
	bf = bc
	bg = bd
	goto n
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gD
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eF
	hv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hv
	if l2 == eF {
		j = b6
		f = b7
		g = b8
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eG < 1073741824 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	be = b6
	bf = b7
	bg = b8
	goto n
h:
	if p == 0 {
		aJ = B
		aK = C
		aL = D
		goto am
	}
	hl = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[43])))
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hm)+64))
	if eu != 0 {
		goto a4
	}
	hn = m.Env.PyObject_Call(m, p, et, int32(0))
	a = m.M
	Q = hn
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	if Q == ey {
		j = B
		f = C
		g = D
		goto a
	}
	ez = Fn5405(m, l0, Q, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ez == 1 {
		goto a5
	}
	if ez != 0 {
		j = B
		f = C
		g = D
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(eC)))
	b9 = eC
	ca = hu
	bb = B
	bc = C
	bd = D
	goto an
a6:
	if aa == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	if ab == ef {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ei
	if ac == ei {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aI
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	if a9 == em {
		goto J
	}
	en = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < en {
		goto J
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo
	if eo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	if P == 0 {
		goto K
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if K == 0 {
		p = as
		B = L
		C = N
		D = O
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < er {
		p = as
		B = L
		C = N
		D = O
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = es
	if es != 0 {
		p = as
		B = L
		C = N
		D = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = as
	B = L
	C = N
	D = O
	goto h
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = at
	if a8 == 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d7 {
		goto L
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d8
	if d8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	if A == 0 {
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		goto M
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if w == 0 {
		j = x
		f = y
		g = z
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eb {
		j = x
		f = y
		g = z
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		j = x
		f = y
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
	f = y
	g = z
	goto a
N:
	hf = m.G23
	if u == hf {
		goto ar
	}
	hg = m.G24
	if u == hg {
		goto ar
	}
	hh = m.G5
	if u != hh {
		goto a7
	}
ar:
	hi = m.G23
	b4 = base.B2i32(u == hi)
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto as
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if b4 < 0 {
		w = K
		at = aI
		x = L
		y = N
		z = O
		A = P
		goto d
	}
	if b4 != 0 {
		goto a6
	}
	hk = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5277(m, hk, aa, ab, ac)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5
	w = K
	at = aI
	x = L
	y = N
	z = O
	A = P
	goto d
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cE
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	if l2 == ar {
		w = a7
		at = a6
		x = bW
		y = bX
		z = bY
		A = b3
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d3 {
		u = l2
		as = b1
		K = a7
		aI = a6
		aa = bZ
		L = bW
		N = bX
		O = bY
		P = b3
		ab = b0
		ac = b2
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d3 + 1
	u = l2
	as = b1
	K = a7
	aI = a6
	aa = bZ
	L = bW
	N = bX
	O = bY
	P = b3
	ab = b0
	ac = b2
	goto N
aS:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cD
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cD
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if l2 != 0 {
		goto a9
	}
	a5 = 0
	Fn5225(m, a5)
	a = m.M
	Fn5225(m, a5)
	a = m.M
	Fn5225(m, a5)
	a = m.M
	dM = m.G1
	Fn5247(m, dM+33676, 105, dM+1550)
	a = m.M
	Fn5400(m, l1, b+36, b+40, b+32)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	aG = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if aG == a5 {
		w = s
		at = t
		x = an
		y = ao
		z = ap
		A = v
		goto d
	}
	aH = Fn5286(m, aq, aG)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto au
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
au:
	if aH == 0 {
		w = s
		at = t
		x = an
		y = ao
		z = ap
		A = v
		goto d
	}
	dR = Fn5405(m, l0, aH, b+44)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
av:
	if dR == 1 {
		goto ba
	}
	if dR != 0 {
		w = s
		at = t
		x = an
		y = ao
		z = ap
		A = v
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dU
	u = he
	as = dU
	K = s
	aI = t
	aa = bT
	L = an
	N = ao
	O = ap
	P = v
	ab = bU
	ac = bV
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto aw
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bP = g6
bb:
	J = *(*int32)(unsafe.Add(a, uint32(bP)))
	if J == 0 {
		goto bc
	}
	g7 = m.G5
	if J != g7 {
		goto bd
	}
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if dx != 0 {
		bP = dx
		goto bb
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	dA = a3
	bR = a3
	dB = a3
be:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dC {
		am = al
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dC + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = g9
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dB
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ha
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	hb = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[44])))
	if dF == 0 {
		goto bg
	}
	dG = m.G1
	dH = dF + -1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[44]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dG+909220+dH<<2+1040)))
	m.Env.X_Py_NewReference(m, dI)
	a = m.M
	by = dI
	goto ag
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gC
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dt
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g5
	if l2 == dt {
		aM = bI
		aN = bJ
		aO = bK
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < du {
		al = l2
		aF = bL
		bM = bI
		bN = bJ
		bO = bK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = du + 1
	al = l2
	aF = bL
	bM = bI
	bN = bJ
	bO = bK
	goto O
aQ:
	gG = m.G5
	if l2 == gG {
		goto bh
	}
	cF = 101
	if l2 == 0 {
		az = l1
		aA = cF
		goto c
	}
	gH = m.G1
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetString(m, gJ, gH+26777)
	a = m.M
	az = l1
	aA = cF
	goto c
bh:
	cG = b + 12
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bz = gK
bi:
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	if T == 0 {
		goto bj
	}
	gL = m.G5
	if T != gL {
		goto bk
	}
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cH != 0 {
		bz = cH
		goto bi
	}
	bA = 0
	k = bA
	l = bA
	n = bA
bl:
	cK = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[41])))
	bC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[45])))
	gO = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bC, gO)
	a = m.M
	if aC == 0 {
		goto bm
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cL + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	U = aC
bo:
	gS = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[46])))
	gT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cO == 0 {
		goto bp
	}
	gU = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, U, cN)
	a = m.M
	r = gU
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		j = k
		f = l
		g = n
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto ax
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gX = m.G28
	if gW == gX {
		goto br
	}
	I = 0
	V = r
	aY = cG
	aZ = -2147483648
Q:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	W = Fn5240(m, V, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if I == cV {
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cY {
		goto ay
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	if cZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0
	if W == c0 {
		j = k
		f = l
		g = n
		goto a
	}
	gY = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[47])))
	X = m.Env.X_PyType_Lookup(m, c1, c2)
	a = m.M
	if X == 0 {
		goto a1
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gZ)+136))
	if c3 != 0 {
		goto bs
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c4 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	c5 = X
bu:
	g0 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[48])))
	Y = m.Env.X_PyType_Lookup(m, c6, c7)
	a = m.M
	if Y == 0 {
		goto a2
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+136))
	if c9 != 0 {
		goto bv
	}
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = da + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = Y
	db = c8
bx:
	g2 = m.G28
	if db == g2 {
		goto by
	}
	aE = Z
	aj = 0
	dg = cG
	dh = -2147483648
bz:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = Fn5240(m, aE, dg, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	if aj == di {
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto S
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
az:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	if ak == dn {
		aM = k
		aN = l
		aO = n
		goto g
	}
	do = Fn5405(m, l0, ak, b+44)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto aA
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if do == 1 {
		goto bA
	}
	if do != 0 {
		aM = k
		aN = l
		aO = n
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = g3
	aF = g4
	bM = k
	bN = l
	bO = n
	goto O
bk:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cI + 1
bB:
	bB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cJ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cJ + 1
bC:
	gM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	k = T
	l = bB
	n = gM
	goto bl
bm:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aB
	}
	gP = m.G17
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cM, gQ)
	a = m.M
	if gR != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j = k
	f = l
	g = n
	goto a
aB:
	bD = Fn5250(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	if bD == 0 {
		j = k
		f = l
		g = n
		goto a
	}
	U = bD
	goto bo
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bp:
	gV = m.Env.PyObject_GetAttr(m, U, cN)
	a = m.M
	r = gV
	goto bq
br:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR + 1
bE:
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	bE = 1
	bF = b + 8
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		I = aD
		V = ai
		aY = bF
		aZ = bE
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		I = aD
		V = ai
		aY = bF
		aZ = bE
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = aD
	V = ai
	aY = bF
	aZ = bE
	goto Q
bs:
	bG = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, X, W, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	if bG == 0 {
		j = k
		f = l
		g = n
		goto a
	}
	c5 = bG
	goto bu
bv:
	a0 = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, Y, W, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	if a0 == 0 {
		aM = k
		aN = l
		aO = n
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = a0
	db = g1
	goto bx
by:
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dc + 1
bG:
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dd + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto aC
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	aE = a1
	aj = bH
	dg = b + 8
	dh = 1
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto T
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dy + 1
bI:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dz {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dz + 1
bJ:
	g8 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	dA = J
	bR = g8
	dB = bQ
	goto be
bg:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[49])))
	dJ = m.Env.X_PyObject_GC_New(m, hd)
	a = m.M
	if dJ != 0 {
		by = dJ
		goto ag
	}
	bS = 0
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		aB = bS
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		aB = bS
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aB = bS
	goto e
ba:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto l
a9:
	if v == 0 {
		goto U
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto U
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if t == 0 {
		goto V
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	if s == dZ {
		goto W
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = aq
	B = an
	C = ao
	D = ap
	goto h
a7:
	hj = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	b4 = hj
	goto a8
a4:
	ho = m.G1
	hp = m.Env.Py_EnterRecursiveCall(m, ho+10679)
	a = m.M
	if hp != 0 {
		goto aD
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, p, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		Q = ev
		goto ao
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq != 0 {
		goto aD
	}
	hr = m.G1
	hs = m.G16
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.Env.PyErr_SetString(m, ht, hr+42561)
	a = m.M
aD:
	Q = 0
	goto ao
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ba == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eD {
		goto X
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eE
	if eE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto l
a3:
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eH
	b9 = l2
	ca = eH
	bb = b6
	bc = b7
	bd = b8
	goto an
aV:
	au = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	e0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = e0 + 1
bK:
	av = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	if av == 0 {
		E = 0
		d = au
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e1 {
		E = av
		d = au
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e1 + 1
	E = av
	d = au
	goto u
aW:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aE
	}
	hE = m.G17
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, e4, hF)
	a = m.M
	if hG != 0 {
		goto bL
	}
	S = l1
	ah = 106
	goto A
aE:
	e5 = Fn5250(m, cd)
	a = m.M
	if e5 != 0 {
		h = e5
		goto ah
	}
	S = l1
	ah = 106
	goto A
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
w:
	hT = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	bl = hT
	goto v
ai:
	if e6&67108864 == 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= ci {
		goto bM
	}
	co = 0
aF:
	bl = co
	goto v
f:
	fc = aQ
	goto aZ
aX:
	ch = d
bN:
	if ch == 0 {
		goto bO
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if fb != h {
		ch = fb
		goto bN
	}
	aQ = e7
	goto f
aY:
	cf = ce + 16
	cg = e8 + -1
bP:
	e9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	fa = base.B2i32(e9 == h)
	if e9 == h {
		aQ = fa
		goto f
	}
	if cg != 0 {
		cf = cf + 4
		cg = cg + -1
		goto bP
	}
	aQ = fa
	goto f
bO:
	hM = m.G20
	aQ = base.B2i32(h == hM)
	goto f
bM:
	cj = h + 16
	fd = ci
bQ:
	hN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if d == hN {
		goto bR
	}
	fe = fd + -1
	if fe != 0 {
		cj = cj + 4
		fd = fe
		goto bQ
	}
	ck = 0
bS:
	aw = *(*int32)(unsafe.Add(a, uint32(h+16+ck<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+84))
	if -1 < hP {
		goto i
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if hQ&64 == 0 {
		goto i
	}
	bk = 1
	if d == aw {
		aR = bk
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cl == 0 {
		goto bT
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if ff < 1 {
		goto i
	}
	cm = cl + 16
	fg = ff
bU:
	hR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if hR == aw {
		aR = bk
		goto j
	}
	fh = fg + -1
	if fh == 0 {
		goto i
	}
	cm = cm + 4
	fg = fh
	goto bU
bR:
	co = 1
	goto aF
j:
	co = aR
	goto aF
bV:
	aR = 0
	goto j
i:
	fj = ck + 1
	if fj != ci {
		ck = fj
		goto bS
	}
	goto bV
bT:
	cn = d
bW:
	if cn == 0 {
		goto bX
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if fi != aw {
		cn = fi
		goto bW
	}
	aR = bk
	goto j
bX:
	hS = m.G20
	if aw == hS {
		aR = bk
		goto j
	}
	goto i
a0:
	fs = m.G1
	Fn5247(m, fs+33676, 104, fs+1550)
	a = m.M
	Fn5400(m, l1, b+36, b+40, b+32)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ft {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	hW = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[50])))
	hX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if fv == 0 {
		goto bZ
	}
	hY = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, ad, fu)
	a = m.M
	ae = hY
b0:
	fw = 107
	if ae != 0 {
		goto b1
	}
	i = 0
	o = fw
b:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	if i == bp {
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto Y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	G = *(*int32)(unsafe.Add(a, uint32(f0)))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(f0))) = cy
	if G == cy {
		goto b2
	}
	iu = m.G5
	if G != iu {
		goto b3
	}
b2:
	if G == 0 {
		goto Z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f1 {
		goto Z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f2
	if f2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	f5 = 0
	aW = f5
	aX = f5
	f6 = cy
b4:
	Fn5400(m, ax, b+28, b+20, b+24)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f7 {
		goto aG
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = f8
	if f8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aG:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = f6
	if bq == f9 {
		goto aa
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aa:
	if aX == 0 {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gd {
		goto ab
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge
	if ge != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	if aW == 0 {
		goto ac
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gf {
		goto ac
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg
	if gg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bs == 0 {
		goto aH
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if iv == ay {
		goto aH
	}
	iw = m.Env.PyException_SetTraceback(m, bs, ay)
	a = m.M
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = bs
	if bt == 0 {
		goto ad
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gh {
		goto ad
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gi
	if gi != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ad:
	if br == 0 {
		goto ae
	}
	gj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gj {
		goto ae
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gk
	if gk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	if ay == 0 {
		goto af
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gl {
		goto af
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gm
	if gm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	S = ax
	ah = o
	goto A
bZ:
	hZ = m.Env.PyObject_GetAttr(m, ad, fu)
	a = m.M
	ae = hZ
	goto b0
b1:
	fx = m.Env.PyObject_Size(m, ae)
	a = m.M
	if fx == -1 {
		i = ae
		o = fw
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		goto aI
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	if fx != 1 {
		h0 = m.Env.PyThreadState_Get(m)
		a = m.M
		h1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		h2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		Fn5277(m, h0, h1, ad, h2)
		a = m.M
		bn = 0
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
		i = bn
		o = 108
		goto b
	}
	h3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[50])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h4 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if fB == 0 {
		goto b5
	}
	h5 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, cq, fA)
	a = m.M
	af = h5
b6:
	fC = 110
	if af != 0 {
		goto b7
	}
	i = 0
	o = fC
	goto b
b5:
	h6 = m.Env.PyObject_GetAttr(m, cq, fA)
	a = m.M
	af = h6
	goto b6
b7:
	cr = 0
	aS = Fn5382(m, af, cr, cr)
	a = m.M
	if aS == cr {
		i = af
		o = fC
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	h7 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[51])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if fG == 0 {
		goto b8
	}
	h9 = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, aS, fF)
	a = m.M
	q = h9
b9:
	bo = 0
	cs = 111
	if q == bo {
		i = bo
		o = cs
		goto b
	}
	ib = m.G23
	if q == ib {
		goto aK
	}
	ic = m.G24
	if q == ic {
		goto aK
	}
	id = m.G5
	if q != id {
		goto ca
	}
aK:
	ie = m.G23
	fI = base.B2i32(q == ie)
cb:
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	if fI == 0 {
		goto cc
	}
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		cv = fL
		goto aM
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	cv = fN
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	ik = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[52])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	il = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if fR == 0 {
		goto cd
	}
	im = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, cw, fQ)
	a = m.M
	e = im
ce:
	aT = 112
	if e == 0 {
		i = bo
		o = aT
		goto b
	}
	io = m.G23
	if e == io {
		goto aN
	}
	ip = m.G24
	if e == ip {
		goto aN
	}
	iq = m.G5
	if e != iq {
		goto cf
	}
aN:
	ir = m.G23
	fT = base.B2i32(e == ir)
cg:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if fT != 0 {
		goto ch
	}
	if 1073741823 < ag {
		goto aO
	}
	fU = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		F = cx
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fV + 1
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = is
k:
	aU = 0
	it = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5282(m, it, aU, aU, F)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fW {
		i = aU
		o = aT
		goto b
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fX
	if fX != 0 {
		i = aU
		o = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	i = aU
	o = aT
	goto b
b8:
	ia = m.Env.PyObject_GetAttr(m, aS, fF)
	a = m.M
	q = ia
	goto b9
ca:
	fH = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= fH {
		fI = fH
		goto cb
	}
	i = q
	o = cs
	goto b
cc:
	ig = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[53])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if fP == 0 {
		goto ci
	}
	ii = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, ct, fO)
	a = m.M
	cu = ii
cj:
	if cu == 0 {
		i = bo
		o = cs
		goto b
	}
	cv = cu
	goto aM
ci:
	ij = m.Env.PyObject_GetAttr(m, ct, fO)
	a = m.M
	cu = ij
	goto cj
cd:
	in = m.Env.PyObject_GetAttr(m, cw, fQ)
	a = m.M
	e = in
	goto ce
cf:
	fS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fS {
		fT = fS
		goto cg
	}
	i = e
	o = aT
	goto b
ch:
	if 1073741823 < ag {
		F = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
	if ag == 1073741823 {
		F = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		F = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = e
	goto k
b3:
	cz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f3 + 1
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aV != 0 {
		goto cl
	}
	cA = 0
aP:
	aW = cA
	aX = cz
	f6 = G
	goto b4
cl:
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f4 {
		cA = aV
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = f4 + 1
	cA = aV
	goto aP
}
func Fn6305(m *base.Module, l0 int32) int32 {
	a := m.M
	var fo, b, fp, bO, fq, fr, fs, bP, bQ, bd, bm, bR, bS, bT, bU, bV int32
	var bW, bn, ft, fu, fv, fw, bo, bX, bp, bY, fx, bZ, bq, fy, b0, fz int32
	var b1, b2, b3, b4, br, b5, b6, bs, be, bt, bu, b7, fA, b8, b9, bf int32
	var fB, bg, fC, ca, cb, cc, bh, cd, aJ, ae, fD, ce, fE, cf, fF, cg int32
	var bv, fG, fH, fI, ch, fJ, fK, ci, aK, cj, ck, cl, cm, fL, fM, cn int32
	var fN, fO, fP, fQ, bw, fR, fS, fT, fU, bx, fV, fW, co, fX, fY, J int32
	var by, fZ, f0, bz, f1, G, f2, B, bA, cp, cq, af, cr, ag, cs, f3 int32
	var f4, f5, ct, cu, ah, cv, f6, f7, f8, cw, cx, ai, cy, f9, ga, gb int32
	var cz, cA, cB, cC, bB, gc, gd, C, bC, cD, cE, aj, cF, ak, cG, ge int32
	var gf, gg, cH, cI, al, cJ, gh, gi, gj, cK, cL, am, cM, gk, gl, gm int32
	var cN, cO, cP, cQ, cR, gn, gp, aL, gq, gr, an, cS, cT, cU, cV, gs int32
	var gt, gu, cW, cX, gv, gw, ao, cY, cZ, gx, gy, gz, c0, c1, gA, gB int32
	var H, aM, ap, K, gC, gD, Z, c2, gE, gF, aq, c3, ar, c4, c5, c6 int32
	var c7, as, c8, c9, da, db, at, dc, dd, de, df, dg, dh, gG, gH, gI int32
	var di, dj, gJ, gK, I, gL, gM, au, S, dk, dl, bi, bD, gN, gO, av int32
	var gP, aw, dm, dn, ax, do, dp, dq, dr, ay, ds, dt, du, dv, bj, dw int32
	var gQ, gR, gS, dx, dy, gT, gU, D, bE, gV, gW, T, gX, gY, aa, gZ int32
	var g0, az, U, dz, dA, dB, dC, dD, dE, g1, g2, aA, dF, g3, aB, dG int32
	var dH, dI, aC, dJ, dK, dL, dM, aD, bF, dN, dO, dP, dQ, dR, g4, g5 int32
	var g6, dS, dT, g7, g8, ab, g9, ha, aE, aF, dU, dV, dW, dX, o, dY int32
	var dZ, d0, d1, bk, l, bG, d2, d3, bH, p, d4, d5, hb, n, d6, hc int32
	var hd, d7, d8, u, d9, aN, ea, he, hf, hg, eb, ec, hh, hi, hj, ed int32
	var ee, hk, hl, hm, ef, hn, ho, hp, aO, hq, hr, hs, ht, L, hu, aP int32
	var hv, hw, hx, eg, hy, hz, eh, ei, ej, ek, hA, hB, ac, hC, el, hD int32
	var hE, hF, em, en, eo, ep, eq, er, es, et, bI, hG, eu, hH, c, v int32
	var ev, aQ, ew, hI, hJ, hK, ex, ey, hL, hM, hN, ez, eA, hO, hP, hQ int32
	var bJ, eB, hR, hS, hT, aR, hU, hV, hW, hX, N, hY, aS, hZ, h0, h1 int32
	var eC, h2, h3, eD, eE, eF, eG, O, bK, eH, eI, h4, h5, h6, aT, h7 int32
	var h8, h9, ia, P, ib, aU, ic, id, ie, eJ, ig, ih, eK, eL, eM, eN int32
	var Q, bL, eO, eP, ii, ij, ik, aV, il, im, in, io, R, ip, aW, iq int32
	var ir, is, eQ, it, iu, eR, eS, eT, eU, eV, iv, iw, ix, ad, iy, eW int32
	var eX, iz, iA, iB, eY, eZ, e0, e1, aG, e2, iC, iD, iE, e3, e4, V int32
	var W, X, Y, e5, aH, aI, e6, aX, aY, aZ, a0, e7, g, h, f, i int32
	var j, k, e8, e9, w, x, y, z, A, fa, fb, a1, a2, a3, a4, q int32
	var r, s, t, fc, fd, a5, a6, a7, a8, a9, ba, fe, ff, bb, bc, E int32
	var F, fg, fh, fi, d, e, iF, fj, iG, iH, bM, fk, bl, iI, fl, fm int32
	var iJ, iK, iL, iM, iN, iO, fn, bN int32
	var iP, iQ int64
	_, _, _, _, _, _, _ = fx, hu, hC, hY, ib, ip, iy
	fo = m.G0
	b = fo - 256
	m.G0 = b
	fp = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[54])))
	if bO == 0 {
		goto at
	}
	if bO != l0 {
		goto au
	}
	bN = 0
s:
	m.G0 = b + 256
	return bN
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP + 1
av:
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[54]))) = l0
	bd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[55]))) = bd
	bm = 0
	if bd != 0 {
		goto aw
	}
	d = bm
	e = 1
a:
	iF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[54])))
	if fj == 0 {
		goto ax
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[55])))
	if d^1|base.B2i32(iH == 0) != 0 {
		bl = fj
		goto ay
	}
	bM = m.G1
	Fn6320(m, bM+54578, e, bM+2851)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	if fk == 0 {
		goto f
	}
	bl = fk
ay:
	iI = m.G1
	*(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[54]))) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fl {
		goto f
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fm
	if fm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
f:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[54])))
	if iO != 0 {
		goto az
	}
	fn = -1
aA:
	bN = fn
	goto s
au:
	fq = m.G1
	fr = m.G6
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetString(m, fs, fq+101586)
	a = m.M
	bN = -1
	goto s
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aB:
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56]))) = bT
	if bT == 0 {
		d = bm
		e = 1
		goto a
	}
	bU = m.G1
	bV = m.Env.PyImport_AddModuleRef(m, bU+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[57]))) = bV
	if bV == 0 {
		d = bm
		e = 1
		goto a
	}
	bW = 0
	bn = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[54])))
	fu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	fv = m.Env.PyObject_SetAttrString(m, ft, bn+82552, fu)
	a = m.M
	if !(bW <= fv) {
		d = bW
		e = 1
		goto a
	}
	fw = m.G7
	bo = *(*int32)(unsafe.Add(a, uint32(fw)))
	if bo&-65536 == 51314688 {
		goto aC
	}
	bX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bo) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bo)>>(uint(bX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp + 54583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 45249
	bY = b + 48
	fx = m.Env.PyOS_snprintf(m, bY, int32(200), bp+66868, b+bX)
	a = m.M
	bZ = 1
	bq = 0
	fy = m.Env.PyErr_WarnEx(m, bq, bY, bZ)
	a = m.M
	if fy < bq {
		d = bq
		e = bZ
		goto a
	}
aC:
	b0 = 0
	fz = m.G1
	b1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[58]))) = b1
	if b1 == 0 {
		d = b0
		e = 1
		goto a
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, b3+102944, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[59]))) = b4
	if b4 == 0 {
		d = b2
		e = 1
		goto a
	}
	br = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+102944, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[60]))) = b6
	if b6 == br {
		d = br
		e = 1
		goto a
	}
	bs = 0
	be = bs
	bt = bs
	bu = bs
aD:
	b7 = m.G1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b7+441152+be))))
	b8 = fA & 63
	b9 = 0
	bf = m.Env.PyUnicode_DecodeUTF8(m, b7+441456+bt, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	if bf == b9 {
		bg = bf
		goto t
	}
	if uint32(bu) < 13 {
		bg = bf
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = fB
t:
	if bg != 0 {
		goto aE
	}
	d = 0
	e = 1
	goto a
aF:
	cc = m.G1
	bh = cc + 441456 + ca
	cd = m.Env.PyBytes_FromStringAndSize(m, bh, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[61]))) = cd
	aJ = 1
	ae = 0
	if cd == ae {
		d = ae
		e = aJ
		goto a
	}
	fD = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, bh+29, int32(110))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[62]))) = ce
	if ce == 0 {
		d = ae
		e = aJ
		goto a
	}
	fE = m.G1
	cf = m.Env.PyBytes_FromStringAndSize(m, bh+139, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[63]))) = cf
	if cf == 0 {
		d = ae
		e = aJ
		goto a
	}
	fF = m.G1
	cg = m.Env.PyBytes_FromStringAndSize(m, bh+147, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[64]))) = cg
	if cg == 0 {
		d = ae
		e = aJ
		goto a
	}
	bv = 100
aG:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG+917780+bv)))
	fI = m.Env.PyObject_Hash(m, fH)
	a = m.M
	if fI == -1 {
		d = ae
		e = aJ
		goto a
	}
	ch = bv + 4
	if ch != 412 {
		bv = ch
		goto aG
	}
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ != 0 {
		goto g
	}
	fK = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	ci = 1
	aK = m.Env.PyTuple_Pack(m, ci, b)
	a = m.M
	if aK == 0 {
		goto aH
	}
	cj = m.G1
	ck = Fn6306(m, 0, cj+764464, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[65]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cl {
		cn = ck
		goto aI
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm
	if cm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aJ:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[65])))
	cn = fM
aI:
	if cn != 0 {
		goto u
	}
aH:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto u
	}
	d = ci
	e = 1
	goto a
aE:
	fC = m.G1
	*(*int32)(unsafe.Add(a, uint32(fC+917780+be+100))) = bg
	ca = bt + b8
	cb = bu + 1
	if cb != 74 {
		be = be + 4
		bt = ca
		bu = cb
		goto aD
	}
	goto aF
g:
	fi = 1
	d = fi
	e = fi
	goto a
u:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO != 0 {
		goto g
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[66])))
	if fQ == 0 {
		goto aK
	}
	bw = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[54])))
	fS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[67])))
	fT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[68])))
	fU = m.Env.PyObject_SetAttr(m, fR, fS, fT)
	a = m.M
	if fU < 0 {
		goto g
	}
aK:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	fV = m.G1
	fW = m.Env.PyDict_GetItemString(m, bx, fV+54583)
	a = m.M
	if fW != 0 {
		goto aL
	}
	co = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[54])))
	fY = m.Env.PyDict_SetItemString(m, bx, co+54583, fX)
	a = m.M
	if fY < 0 {
		goto g
	}
aL:
	J = m.G1
	by = m.G9
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69]))) = by
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))) = by
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71]))) = by
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72]))) = J + 918172
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73]))) = J + 918140
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))) = J + 918120
	fZ = Fn6307(m)
	a = m.M
	if fZ < 0 {
		goto g
	}
	f0 = Fn6308(m)
	a = m.M
	if f0 < 0 {
		goto g
	}
	bz = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	iP = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iP
	G = 1
	f2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[77])))
	B = Fn6309(m, f2, b+48)
	a = m.M
	if B == 0 {
		d = G
		e = 3
		goto a
	}
	bA = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[78])))
	cq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[76])))
	af = 3
	cr = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[75])))
	ag = Fn6310(m, B, cr)
	a = m.M
	if ag == 0 {
		aH = af
		aI = B
		goto i
	}
	cs = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[55])))
	f5 = m.Env.PyDict_SetItem(m, f4, cr, ag)
	a = m.M
	if f5 < cs {
		V = ag
		W = af
		X = B
		Y = cs
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ah = Fn6310(m, B, cq)
	a = m.M
	if ah == 0 {
		aH = af
		aI = B
		goto i
	}
	cv = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[55])))
	f8 = m.Env.PyDict_SetItem(m, f7, cq, ah)
	a = m.M
	if f8 < cv {
		V = ah
		W = af
		X = B
		Y = cv
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	ai = Fn6310(m, B, cp)
	a = m.M
	if ai == 0 {
		aH = af
		aI = B
		goto i
	}
	cy = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[55])))
	gb = m.Env.PyDict_SetItem(m, ga, cp, ai)
	a = m.M
	if gb < cy {
		V = ai
		W = af
		X = B
		Y = cy
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bB = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gc
	iQ = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iQ
	gd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[81])))
	C = Fn6309(m, gd, b+48)
	a = m.M
	if C != 0 {
		goto aM
	}
	d = G
	e = 4
	goto a
e:
	fg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fg {
		d = G
		e = E
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fh
	if fh != 0 {
		d = G
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	e = E
	goto a
k:
	if bc == 0 {
		d = G
		e = bb
		goto a
	}
	E = bb
	F = bc
	goto e
n:
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		bb = a8
		bc = a9
		goto k
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		bb = a8
		bc = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bb = a8
	bc = a9
	goto k
l:
	if a7 == 0 {
		bb = a5
		bc = a6
		goto k
	}
	a8 = a5
	a9 = a6
	ba = a7
	goto n
c:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		a5 = q
		a6 = r
		a7 = s
		goto l
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	if fd != 0 {
		a5 = q
		a6 = r
		a7 = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	a5 = q
	a6 = r
	a7 = s
	goto l
m:
	if a4 == 0 {
		a5 = a1
		a6 = a2
		a7 = a3
		goto l
	}
	q = a1
	r = a2
	s = a3
	t = a4
	goto c
d:
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		a1 = x
		a2 = y
		a3 = z
		a4 = A
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fb
	if fb != 0 {
		a1 = x
		a2 = y
		a3 = z
		a4 = A
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	goto m
b:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		a1 = h
		a2 = i
		a3 = j
		a4 = k
		goto m
	}
	w = g
	x = h
	y = i
	z = j
	A = k
	goto d
j:
	e7 = 0
	g = e7
	h = aX
	f = aY
	i = aZ
	j = a0
	k = e7
	goto b
i:
	e6 = 0
	aX = aH
	aY = aI
	aZ = e6
	a0 = e6
	goto j
h:
	e5 = 0
	g = V
	h = W
	f = X
	i = Y
	j = e5
	k = e5
	goto b
aM:
	bC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[82])))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[80])))
	aj = 4
	cF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	ak = Fn6310(m, C, cF)
	a = m.M
	if ak == 0 {
		aH = aj
		aI = C
		goto i
	}
	cG = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[55])))
	gg = m.Env.PyDict_SetItem(m, gf, cF, ak)
	a = m.M
	if gg < cG {
		V = ak
		W = aj
		X = C
		Y = cG
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto A
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = Fn6310(m, C, cE)
	a = m.M
	if al == 0 {
		aH = aj
		aI = C
		goto i
	}
	cJ = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[55])))
	gj = m.Env.PyDict_SetItem(m, gi, cE, al)
	a = m.M
	if gj < cJ {
		V = al
		W = aj
		X = C
		Y = cJ
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = Fn6310(m, C, cD)
	a = m.M
	if am == 0 {
		aH = aj
		aI = C
		goto i
	}
	cM = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[55])))
	gm = m.Env.PyDict_SetItem(m, gl, cD, am)
	a = m.M
	if gm < cM {
		V = am
		W = aj
		X = C
		Y = cM
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cR = 6
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[80])))
	aL = Fn6311(m, gp)
	a = m.M
	if aL == 0 {
		d = G
		e = cR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	an = Fn6312(m, aL, b+52, -2147483647)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if an == 0 {
		d = G
		e = cR
		goto a
	}
	cU = 0
	cV = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[55])))
	gt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[83])))
	gu = m.Env.PyDict_SetItem(m, gs, gt, an)
	a = m.M
	if !(cU <= gu) {
		aX = 6
		aY = an
		aZ = cU
		a0 = 0
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[79])))
	ao = Fn6311(m, gw)
	a = m.M
	if ao == 0 {
		d = G
		e = 9
		goto a
	}
	cY = 0
	cZ = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[55])))
	gy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[84])))
	gz = m.Env.PyDict_SetItem(m, gx, gy, ao)
	a = m.M
	if !(cY <= gz) {
		aX = 9
		aY = ao
		aZ = cY
		a0 = 0
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[76])))
	H = Fn6311(m, gB)
	a = m.M
	if H == 0 {
		d = G
		e = 10
		goto a
	}
	aM = 0
	ap = 10
	K = m.Env.PyList_New(m, aM)
	a = m.M
	if K == 0 {
		V = aM
		W = ap
		X = H
		Y = 0
		goto h
	}
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[75])))
	Z = Fn6311(m, gD)
	a = m.M
	if Z == 0 {
		c2 = 0
		g = aM
		h = ap
		f = H
		i = c2
		j = c2
		k = K
		goto b
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[79])))
	aq = Fn6311(m, gF)
	a = m.M
	if aq == 0 {
		c3 = 0
		g = Z
		h = ap
		f = H
		i = c3
		j = c3
		k = K
		goto b
	}
	ar = Fn6313(m, Z, aq)
	a = m.M
	if ar == 0 {
		g = Z
		h = ap
		f = H
		i = 0
		j = aq
		k = K
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	as = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if as == 0 {
		g = aM
		h = ap
		f = H
		i = ar
		j = 0
		k = K
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	at = Fn6313(m, H, as)
	a = m.M
	if at == 0 {
		dc = 0
		g = aM
		h = ap
		f = H
		i = dc
		j = as
		k = dc
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto L
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	dh = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[55])))
	gH = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[85])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, at)
	a = m.M
	if !(0 <= gI) {
		E = 10
		F = at
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[76])))
	I = Fn6311(m, gK)
	a = m.M
	if I == 0 {
		d = G
		e = 11
		goto a
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[79])))
	au = Fn6311(m, gM)
	a = m.M
	if au == 0 {
		E = 11
		F = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	S = Fn6314(m, b+48, 1)
	a = m.M
	if S == 0 {
		a8 = 11
		a9 = I
		ba = au
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	bi = 0
	bD = 11
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[75])))
	av = Fn6311(m, gO)
	a = m.M
	if av == bi {
		V = bi
		W = bD
		X = S
		Y = I
		goto h
	}
	gP = m.G5
	aw = Fn6313(m, av, gP)
	a = m.M
	if aw == 0 {
		g = bi
		h = bD
		f = S
		i = I
		j = av
		k = 0
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	ax = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ax == 0 {
		g = bi
		h = bD
		f = S
		i = I
		j = 0
		k = aw
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dq {
		goto R
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr
	if dr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	ay = Fn6313(m, I, ax)
	a = m.M
	if ay == 0 {
		a8 = 11
		a9 = I
		ba = ax
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ds {
		goto S
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dt
	if dt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	bj = 0
	dw = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[55])))
	gR = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[86])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, ay)
	a = m.M
	if !(bj <= gS) {
		q = 11
		r = bj
		s = 0
		t = ay
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dx {
		goto U
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dy
	if dy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[76])))
	D = Fn6311(m, gU)
	a = m.M
	if D == 0 {
		d = 1
		e = 14
		goto a
	}
	bE = 14
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[84])))
	T = Fn6311(m, gW)
	a = m.M
	if T == 0 {
		q = bE
		r = bj
		s = 0
		t = D
		goto c
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[85])))
	aa = Fn6311(m, gY)
	a = m.M
	if aa == 0 {
		q = bE
		r = bj
		s = T
		t = D
		goto c
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[86])))
	az = Fn6311(m, g0)
	a = m.M
	if az == 0 {
		q = bE
		r = aa
		s = T
		t = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = Fn6314(m, b+48, 3)
	a = m.M
	if U == 0 {
		g = 0
		h = 14
		f = az
		i = aa
		j = T
		k = D
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dz {
		goto V
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	if dA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	dB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dB {
		goto W
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dC
	if dC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	dD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dD {
		goto X
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dE
	if dE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
X:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[75])))
	aA = Fn6311(m, g2)
	a = m.M
	if aA == 0 {
		dF = 0
		w = U
		x = 14
		y = dF
		z = dF
		A = D
		goto d
	}
	g3 = m.G5
	aB = Fn6313(m, aA, g3)
	a = m.M
	if aB == 0 {
		dG = 0
		g = U
		h = 14
		f = aA
		i = dG
		j = dG
		k = D
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto Y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dI
	if dI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	aC = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aC == 0 {
		w = U
		x = 14
		y = aB
		z = 0
		A = D
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto Z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto aa
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aa:
	aD = Fn6313(m, D, aC)
	a = m.M
	if aD == 0 {
		bF = 0
		g = bF
		h = 14
		f = aC
		i = bF
		j = bF
		k = D
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dN {
		goto ab
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dO
	if dO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		goto ac
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ
	if dQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ac:
	dR = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[55])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[87])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, aD)
	a = m.M
	if !(0 <= g6) {
		E = 14
		F = aD
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dS {
		goto ad
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dT
	if dT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ad:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[82])))
	ab = Fn6311(m, g8)
	a = m.M
	if ab == 0 {
		d = 1
		e = 17
		goto a
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[83])))
	aE = Fn6311(m, ha)
	a = m.M
	if aE == 0 {
		E = 17
		F = ab
		goto e
	}
	aF = Fn6313(m, ab, aE)
	a = m.M
	if aF == 0 {
		aX = 17
		aY = aE
		aZ = ab
		a0 = 0
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	dW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dW {
		goto af
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX
	if dX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	o = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if o == 0 {
		dY = 0
		q = 17
		r = dY
		s = dY
		t = aF
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dZ {
		goto ag
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d0
	if d0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d1 + 1
aN:
	bk = 17
	l = Fn6315(m, o)
	a = m.M
	if l == 0 {
		bG = 0
		g = bG
		h = bk
		f = o
		i = bG
		j = bG
		k = o
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	bH = 0
	p = Fn6316(m, l)
	a = m.M
	if p == bH {
		aX = bk
		aY = o
		aZ = l
		a0 = bH
		goto j
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[88])))
	hb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[89])))
	n = Fn6317(m, p, l, d5, d5, hb)
	a = m.M
	if n == 0 {
		g = 0
		h = bk
		f = o
		i = l
		j = bH
		k = p
		goto b
	}
	if l == o {
		goto aO
	}
	d6 = 0
	hc = m.G1
	hd = m.Env.PyDict_SetItemString(m, n, hc+83084, o)
	a = m.M
	if hd < d6 {
		g = n
		h = bk
		f = o
		i = l
		j = d6
		k = p
		goto b
	}
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ai
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		w = n
		x = 18
		y = l
		z = 0
		A = p
		goto d
	}
	d9 = 0
	aN = 18
	ea = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[90])))
	hf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[87])))
	hg = m.Env.PyDict_SetItem(m, u, he, hf)
	a = m.M
	if hg < d9 {
		g = n
		h = aN
		f = u
		i = l
		j = d9
		k = p
		goto b
	}
	eb = 0
	ec = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[91])))
	hi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[92])))
	hj = m.Env.PyDict_SetItem(m, u, hh, hi)
	a = m.M
	if hj < eb {
		g = n
		h = aN
		f = u
		i = l
		j = eb
		k = p
		goto b
	}
	ed = 0
	ee = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[93])))
	hl = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[94])))
	hm = m.Env.PyDict_SetItem(m, u, hk, hl)
	a = m.M
	if hm < ed {
		g = n
		h = aN
		f = u
		i = l
		j = ed
		k = p
		goto b
	}
	ef = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[95])))
	ho = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[87])))
	hp = m.Env.PyDict_SetItem(m, u, hn, ho)
	a = m.M
	if !(0 <= hp) {
		g = n
		h = aN
		f = u
		i = l
		j = 0
		k = p
		goto b
	}
	aO = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[96])))
	hr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[89])))
	hs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	ht = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[97])))
	L = Fn6318(m, aO+764400, hq, hr, hs, ht)
	a = m.M
	if L == 0 {
		g = n
		h = aN
		f = u
		i = l
		j = 0
		k = p
		goto b
	}
	hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = u
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
	if aP == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	hv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G9
	hx = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[98])))
	if hv != hw {
		goto aP
	}
	hy = m.Env.PyDict_SetItem(m, n, eg, L)
	a = m.M
	eh = hy
aQ:
	if 0 <= eh {
		goto aR
	}
	w = n
	x = 18
	y = l
	z = L
	A = p
	goto d
aP:
	hz = m.Env.PyObject_SetItem(m, n, eg, L)
	a = m.M
	eh = hz
	goto aQ
aR:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aj
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	ek = 17
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[88])))
	ac = Fn6319(m, p, hB, l, n)
	a = m.M
	if ac == 0 {
		w = n
		x = ek
		y = l
		z = 0
		A = p
		goto d
	}
	hC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	el = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[55])))
	hE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[88])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, ac)
	a = m.M
	if hF < 0 {
		w = n
		x = ek
		y = l
		z = ac
		A = p
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	eo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eo {
		goto al
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eq {
		goto am
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	bI = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	eu = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[99])))
	hH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[89])))
	c = Fn6317(m, 0, hG, eu, eu, hH)
	a = m.M
	if c == 0 {
		d = 1
		e = 21
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		E = 22
		F = c
		goto e
	}
	ev = 0
	aQ = 22
	ew = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[100])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[101])))
	hK = m.Env.PyDict_SetItem(m, v, hI, hJ)
	a = m.M
	if hK < ev {
		q = aQ
		r = c
		s = ev
		t = v
		goto c
	}
	ex = 0
	ey = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[91])))
	hM = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[92])))
	hN = m.Env.PyDict_SetItem(m, v, hL, hM)
	a = m.M
	if hN < ex {
		q = aQ
		r = c
		s = ex
		t = v
		goto c
	}
	ez = 0
	eA = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[93])))
	hP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[94])))
	hQ = m.Env.PyDict_SetItem(m, v, hO, hP)
	a = m.M
	if hQ < ez {
		q = aQ
		r = c
		s = ez
		t = v
		goto c
	}
	bJ = 0
	eB = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[95])))
	hS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[102])))
	hT = m.Env.PyDict_SetItem(m, v, hR, hS)
	a = m.M
	if hT < bJ {
		q = aQ
		r = c
		s = bJ
		t = v
		goto c
	}
	aR = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[103])))
	hV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[89])))
	hW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[55])))
	hX = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[104])))
	N = Fn6318(m, aR+764416, hU, hV, hW, hX)
	a = m.M
	if N == 0 {
		q = aQ
		r = c
		s = bJ
		t = v
		goto c
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = v
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	if aS == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h0 = m.G9
	h1 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[105])))
	if hZ != h0 {
		goto aS
	}
	h2 = m.Env.PyDict_SetItem(m, c, eC, N)
	a = m.M
	eD = h2
aT:
	eE = 0
	if eE <= eD {
		goto aU
	}
	w = N
	x = 22
	y = c
	z = 0
	A = eE
	goto d
aS:
	h3 = m.Env.PyObject_SetItem(m, c, eC, N)
	a = m.M
	eD = h3
	goto aT
aU:
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		E = 27
		F = c
		goto e
	}
	bK = 0
	eH = 27
	eI = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[95])))
	h5 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[106])))
	h6 = m.Env.PyDict_SetItem(m, O, h4, h5)
	a = m.M
	if !(bK <= h6) {
		w = O
		x = eH
		y = c
		z = bK
		A = 0
		goto d
	}
	aT = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[107])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[89])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[55])))
	ia = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[108])))
	P = Fn6318(m, aT+764432, h7, h8, h9, ia)
	a = m.M
	if P == 0 {
		w = O
		x = eH
		y = c
		z = bK
		A = 0
		goto d
	}
	ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = O
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
	if aU == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = m.G9
	ie = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[109])))
	if ic != id {
		goto aV
	}
	ig = m.Env.PyDict_SetItem(m, c, eJ, P)
	a = m.M
	eK = ig
aW:
	eL = 0
	if eL <= eK {
		goto aX
	}
	q = 27
	r = c
	s = eL
	t = P
	goto c
aV:
	ih = m.Env.PyObject_SetItem(m, c, eJ, P)
	a = m.M
	eK = ih
	goto aW
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eM {
		goto ap
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eN
	if eN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		E = 31
		F = c
		goto e
	}
	bL = 0
	eO = 31
	eP = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[95])))
	ij = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[110])))
	ik = m.Env.PyDict_SetItem(m, Q, ii, ij)
	a = m.M
	if ik < bL {
		q = eO
		r = c
		s = bL
		t = Q
		goto c
	}
	aV = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	im = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[89])))
	in = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[55])))
	io = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[112])))
	R = Fn6318(m, aV+764448, il, im, in, io)
	a = m.M
	if R == 0 {
		q = eO
		r = c
		s = bL
		t = Q
		goto c
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + 1
	if aW == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ir = m.G9
	is = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[113])))
	if iq != ir {
		goto aY
	}
	it = m.Env.PyDict_SetItem(m, c, eQ, R)
	a = m.M
	eR = it
aZ:
	eS = 0
	if eS <= eR {
		goto a0
	}
	w = R
	x = 31
	y = c
	z = 0
	A = eS
	goto d
aY:
	iu = m.Env.PyObject_SetItem(m, c, eQ, R)
	a = m.M
	eR = iu
	goto aZ
a0:
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto aq
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	eV = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[58])))
	iw = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[99])))
	ix = m.G8
	ad = Fn6319(m, ix, iw, iv, c)
	a = m.M
	if ad == 0 {
		E = 21
		F = c
		goto e
	}
	iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	eW = 0
	eX = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[55])))
	iA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[99])))
	iB = m.Env.PyDict_SetItem(m, iz, iA, ad)
	a = m.M
	if !(eW <= iB) {
		w = ad
		x = 21
		y = c
		z = 0
		A = eW
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eY {
		goto ar
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eZ
	if eZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto as
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	if e1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		goto g
	}
	e2 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[55])))
	iD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[114])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, aG)
	a = m.M
	if !(0 <= iE) {
		E = 1
		F = aG
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e3 {
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e4
	if e4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto f
ax:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ != 0 {
		goto f
	}
	iK = m.G1
	iL = m.G3
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.Env.PyErr_SetString(m, iM, iK+54578)
	a = m.M
	goto f
az:
	fn = 0
	goto aA
}
func Fn6849(m *base.Module, l0 int32) int32 {
	a := m.M
	var fi, g, fj, bn, fk, fl, fm, bo, bp, aB, aN, bq, br, bs, bt, bu int32
	var bv, aO, fn, fo, fp, fq, aP, bw, aQ, bx, fr, by, aR, fs, bz, ft int32
	var bA, bB, bC, bD, bE, bF, bG, aS, p, aj, bH, bI, aT, fu, fv, L int32
	var aC, D, fw, fx, bJ, bK, fy, bL, bM, aU, ak, fz, fA, aV, aD, aW int32
	var aX, aE, aF, aY, aG, aZ, a0, fB, fC, bN, bO, aH, fD, aI, bP, bQ int32
	var fE, bR, bS, fF, al, bT, fG, bU, fH, bV, fI, bW, fJ, bX, bY, bZ int32
	var a1, a2, a3, fK, fL, fM, b0, fN, b1, fO, b2, fP, b3, fQ, am, an int32
	var b4, b5, b6, b7, b8, fR, b9, fS, fT, fU, ca, ao, cb, cc, cd, ce int32
	var fV, fW, a4, fX, fY, fZ, cf, cg, ch, ci, cj, ck, cl, f0, f1, f2 int32
	var f3, f4, a5, f5, f6, f7, f8, a6, f9, ga, cm, gb, gc, y, a7, gd int32
	var ge, gf, gg, gh, gi, cn, gj, N, gk, E, co, gl, cp, O, cq, gm int32
	var gn, gp, cr, cs, ct, cu, cv, gq, gr, F, cw, gs, cx, P, cy, gt int32
	var gu, gv, cz, cA, cB, cC, aJ, gw, gx, gy, gz, q, a8, cD, cE, Q int32
	var cF, R, cG, gA, gB, gC, cH, cI, S, cJ, gD, gE, gF, cK, cL, T int32
	var cM, gG, gH, gI, cN, cO, cP, cQ, a9, gJ, gK, gL, u, cR, cS, aK int32
	var cT, U, cU, gM, gN, gO, cV, cW, V, cX, gP, gQ, gR, cY, cZ, c0 int32
	var c1, c2, gS, gT, G, c3, gU, c4, W, c5, gV, gW, gX, c6, c7, c8 int32
	var c9, ba, gY, gZ, g0, v, da, db, aL, dc, X, dd, g1, g2, g3, de int32
	var df, Y, dg, g4, g5, g6, dh, di, dj, dk, ap, g7, g8, g9, ha, l int32
	var aq, dl, dm, dn, do, w, dp, Z, dq, hb, hc, hd, dr, ds, aa, dt int32
	var he, hf, hg, du, dv, ab, dw, hh, hi, hj, dx, dy, ac, dz, hk, hl int32
	var hm, dA, dB, ad, dC, hn, ho, hp, dD, dE, dF, dG, dH, hq, hr, H int32
	var dI, hs, dJ, ae, dK, ht, hu, hv, dL, dM, dN, dO, dP, hw, hx, b int32
	var I, n, dQ, dR, hy, hz, hA, dS, dT, hB, hC, hD, dU, dV, hE, hF int32
	var hG, dW, dX, hH, hI, hJ, bb, ar, hK, hL, hM, hN, x, hO, hP, bc int32
	var dY, as, hQ, hR, hS, dZ, hT, hU, d0, d1, d2, d3, af, r, d4, d5 int32
	var hV, hW, hX, d6, d7, hY, hZ, h0, d8, d9, h1, h2, h3, bd, at, h4 int32
	var h5, h6, h7, z, h8, au, h9, ia, ib, ea, ic, id, eb, ec, ed, ee int32
	var J, o, ef, eg, ie, ig, ih, eh, ei, ii, ij, ik, ej, ek, il, im int32
	var in, be, el, io, ip, iq, av, ir, is, it, iu, A, iv, aw, iw, ix int32
	var iy, em, iz, iA, en, eo, ep, eq, ag, s, er, es, iB, iC, iD, et int32
	var eu, iE, iF, iG, bf, ev, iH, iI, iJ, ax, iK, iL, iM, iN, B, iO int32
	var ay, iP, iQ, iR, ew, iS, iT, ex, ey, ez, eA, ah, t, eB, eC, iU int32
	var iV, iW, eD, eE, iX, iY, iZ, bg, eF, i0, i1, i2, az, i3, i4, i5 int32
	var i6, C, i7, aA, i8, i9, ja, eG, jb, jc, eH, eI, eJ, eK, eL, eM int32
	var jd, je, K, jf, eN, eO, jg, jh, ji, eP, eQ, eR, eS, ai, eT, eU int32
	var jj, jk, jl, eV, eW, j, k, eX, eY, eZ, f, c, d, e, e0, e1 int32
	var e2, e3, e4, e5, e6, bh, bi, e7, e8, jm, jn, jo, bj, bk, e9, fa int32
	var fb, fc, h, i, jp, fd, jq, jr, bl, fe, aM, js, ff, fg, jt, ju int32
	var jv, jw, jx, jy, fh, bm int32
	var jz int64
	_, _, _, _, _, _, _ = fr, hO, h8, iv, iO, i7, jf
	fi = m.G0
	g = fi - 256
	m.G0 = g
	fj = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[115])))
	if bn == 0 {
		goto ad
	}
	if bn != l0 {
		goto ae
	}
	bm = 0
n:
	m.G0 = g + 256
	return bm
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bo + 1
af:
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[115]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[116]))) = aB
	aN = 0
	if aB != 0 {
		goto ag
	}
	h = aN
	i = 1
b:
	jp = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[115])))
	if fd == 0 {
		goto ah
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[116])))
	if h^1|base.B2i32(jr == 0) != 0 {
		aM = fd
		goto ai
	}
	bl = m.G1
	Fn6862(m, bl+15477, i, bl+1412)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[115])))
	if fe == 0 {
		goto e
	}
	aM = fe
ai:
	js = m.G1
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[115]))) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
e:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[115])))
	if jy != 0 {
		goto aj
	}
	fh = -1
ak:
	bm = fh
	goto n
ae:
	fk = m.G1
	fl = m.G6
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetString(m, fm, fk+98362)
	a = m.M
	bm = -1
	goto n
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq + 1
al:
	br = m.G1
	bs = m.Env.PyImport_AddModuleRef(m, br+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117]))) = bs
	if bs == 0 {
		h = aN
		i = 1
		goto b
	}
	bt = m.G1
	bu = m.Env.PyImport_AddModuleRef(m, bt+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[118]))) = bu
	if bu == 0 {
		h = aN
		i = 1
		goto b
	}
	bv = 0
	aO = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[115])))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[117])))
	fp = m.Env.PyObject_SetAttrString(m, fn, aO+82552, fo)
	a = m.M
	if !(bv <= fp) {
		h = bv
		i = 1
		goto b
	}
	fq = m.G7
	aP = *(*int32)(unsafe.Add(a, uint32(fq)))
	if aP&-65536 == 51314688 {
		goto am
	}
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(aP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(aP)>>(uint(bw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aQ + 15482
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aQ + 45249
	bx = g + 48
	fr = m.Env.PyOS_snprintf(m, bx, int32(200), aQ+66868, g+bw)
	a = m.M
	by = 1
	aR = 0
	fs = m.Env.PyErr_WarnEx(m, aR, bx, by)
	a = m.M
	if fs < aR {
		h = aR
		i = by
		goto b
	}
am:
	bz = 0
	ft = m.G1
	bA = m.Env.PyTuple_New(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[119]))) = bA
	if bA == 0 {
		h = bz
		i = 1
		goto b
	}
	bB = 0
	bC = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, bC+102944, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[120]))) = bD
	if bD == 0 {
		h = bB
		i = 1
		goto b
	}
	bE = 0
	bF = m.G1
	bG = m.Env.PyUnicode_FromStringAndSize(m, bF+102944, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121]))) = bG
	if bG == 0 {
		h = bE
		i = 1
		goto b
	}
	aS = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aS, int32(1361))
	a = m.M
	if p == aS {
		h = aS
		i = 1
		goto b
	}
	aj = p + 16
	bH = 0
	bI = bH
	aT = bH
an:
	fu = m.G1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+450560+aT))))
	L = bI
	aC = fv | 65280
	D = aT + 1
ao:
	if aC&1 == 0 {
		goto ap
	}
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+450560+D))))
	*(*uint8)(unsafe.Add(a, uint32(aj+L))) = uint8(fx)
	bJ = 1
	aE = L + bJ
	aF = D + bJ
aq:
	if 1361 <= uint32(aE) {
		goto ar
	}
	if aC&512 == 0 {
		bI = aE
		aT = aF
		goto an
	}
	L = aE
	aC = int32(uint32(aC) >> 1)
	D = aF
	goto ao
ar:
	if aF != 866 {
		goto as
	}
	aY = 0
	aG = aY
	aZ = aY
	a0 = aY
at:
	fB = m.G1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+450176+aG))))
	bN = fC & 63
	bO = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, aj+aZ, bN, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aH
	if aH == bO {
		aI = aH
		goto o
	}
	if uint32(a0) < 10 {
		aI = aH
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aI = fD
o:
	if aI != 0 {
		goto au
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	h = 0
	i = 1
	goto b
ap:
	bK = D + 2
	fy = m.G1
	bL = fy + 450560 + D
	bM = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	aU = bM & 255
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bL+1))))
	if bM <= -1 {
		goto av
	}
	aV = bK
	aD = ak
	aW = aU
q:
	aX = aD + 3
	if aX == 0 {
		goto aw
	}
	base.MemoryCopy(m, aj+L, aj+(L-(aW+aD))+-3, aX)
aw:
	aE = aX + L
	aF = aV
	goto aq
av:
	if !(base.I32_extend8_s(ak) < 0) {
		aV = bK
		aD = ak & 31
		aW = ak<<2&384 + aU
		goto q
	}
	fz = m.G1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+450560+D+2))))
	aV = D + 3
	aD = fA
	aW = ak<<7&16256 + aU
	goto q
r:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = fb
	i = fc
	goto b
as:
	jm = m.G1
	jn = m.G6
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.Env.PyErr_SetString(m, jo, jm+66037)
	a = m.M
	bj = 1
	bk = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e9 {
		h = bk
		i = bj
		goto b
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fa
	if fa != 0 {
		h = bk
		i = bj
		goto b
	}
	fb = bk
	fc = bj
	goto r
ax:
	fF = m.G1
	al = aj + bR
	bT = m.Env.PyBytes_FromStringAndSize(m, al, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[122]))) = bT
	if bT == 0 {
		goto f
	}
	fG = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, al+93, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[123]))) = bU
	if bU == 0 {
		goto f
	}
	fH = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, al+154, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[124]))) = bV
	if bV == 0 {
		goto f
	}
	fI = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, al+166, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[125]))) = bW
	if bW == 0 {
		goto f
	}
	fJ = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, al+175, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[126]))) = bX
	if bX == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	a1 = 140
ay:
	a2 = 1
	a3 = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK+921204+a1)))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		h = a3
		i = a2
		goto b
	}
	b0 = a1 + 4
	if b0 != 544 {
		a1 = b0
		goto ay
	}
	fN = m.G1
	b1 = m.Env.PyLong_FromLong(m, int32(204))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[127]))) = b1
	if b1 == 0 {
		h = a3
		i = a2
		goto b
	}
	fO = m.G1
	b2 = m.Env.PyLong_FromLong(m, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[128]))) = b2
	if b2 == 0 {
		h = a3
		i = a2
		goto b
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP != 0 {
		goto d
	}
	b3 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if b3 == 0 {
		goto g
	}
	fQ = m.G1
	am = m.Env.PyUnicode_FromStringAndSize(m, fQ+92420, int32(9))
	a = m.M
	if am == 0 {
		goto g
	}
	an = m.Env.PyObject_GetItem(m, b3, am)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		goto g
	}
	b6 = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	if b6 == -1 {
		goto g
	}
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[129]))) = b6
az:
	fU = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = fU
	ca = 1
	ao = m.Env.PyTuple_Pack(m, ca, g)
	a = m.M
	if ao == 0 {
		goto aA
	}
	cb = m.G1
	cc = Fn6850(m, 0, cb+773104, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[130]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		a4 = cc
		goto aB
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	if ce != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[130])))
	a4 = fW
aB:
	if a4 != 0 {
		cf = a4
		goto v
	}
aA:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aD
	}
	h = ca
	i = 1
	goto b
au:
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(fE+921204+aG+140))) = aI
	bR = aZ + bN
	bS = a0 + 1
	if bS != 96 {
		aG = aG + 4
		aZ = bR
		a0 = bS
		goto at
	}
	goto ax
f:
	bh = 1
	bi = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		h = bi
		i = bh
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 == 0 {
		fb = bi
		fc = bh
		goto r
	}
	h = bi
	i = bh
	goto b
d:
	e6 = 1
	h = e6
	i = e6
	goto b
g:
	b9 = 1
	fS = m.G1
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[129]))) = b9
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto az
	}
	h = b9
	i = 1
	goto b
v:
	cg = m.G1
	ch = 0
	ci = Fn6850(m, cf, cg+773192, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[131]))) = ci
	if ci == ch {
		goto aE
	}
	cj = m.G1
	ck = 0
	cl = Fn6850(m, ck, cj+773212, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132]))) = cl
	if cl != 0 {
		goto aF
	}
aE:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 != 0 {
		goto d
	}
aF:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		goto d
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[133])))
	if f4 == 0 {
		goto aG
	}
	a5 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[135])))
	f8 = m.Env.PyObject_SetAttr(m, f5, f6, f7)
	a = m.M
	if f8 < 0 {
		goto d
	}
aG:
	a6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a6 == 0 {
		goto d
	}
	f9 = m.G1
	ga = m.Env.PyDict_GetItemString(m, a6, f9+15482)
	a = m.M
	if ga != 0 {
		goto aH
	}
	cm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[115])))
	gc = m.Env.PyDict_SetItemString(m, a6, cm+15482, gb)
	a = m.M
	if gc < 0 {
		goto d
	}
aH:
	y = m.G1
	a7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136]))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137]))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138]))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139]))) = y + 921712
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140]))) = y + 921628
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141]))) = y + 921616
	gd = Fn6851(m)
	a = m.M
	if gd < 0 {
		goto d
	}
	ge = Fn6852(m)
	a = m.M
	if ge < 0 {
		goto d
	}
	gf = Fn6853(m)
	a = m.M
	if gf < 0 {
		goto d
	}
	gg = Fn6854(m)
	a = m.M
	if gg < 0 {
		goto d
	}
	gh = Fn6855(m)
	a = m.M
	if gh < 0 {
		goto d
	}
	gi = Fn6856(m)
	a = m.M
	if gi < 0 {
		goto d
	}
	cn = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gj
	N = 1
	gk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[143])))
	E = Fn6857(m, gk, g+48, N)
	a = m.M
	if E != 0 {
		goto aI
	}
	h = N
	i = 3
	goto b
aD:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[130])))
	cf = fZ
	goto v
aI:
	co = 3
	gl = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[142])))
	O = Fn6858(m, E, cp)
	a = m.M
	if O == 0 {
		j = E
		k = co
		goto c
	}
	cq = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[116])))
	gp = m.Env.PyDict_SetItem(m, gn, cp, O)
	a = m.M
	if gp < cq {
		f = E
		c = co
		d = cq
		e = O
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	cv = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[145])))
	F = Fn6857(m, gr, g+48, 1)
	a = m.M
	if F != 0 {
		goto aJ
	}
	h = 1
	i = 4
	goto b
a:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if e == 0 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto h
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		h = N
		i = c
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		h = N
		i = c
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		h = N
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = N
	i = c
	goto b
z:
	f = eX
	c = eY
	d = eZ
	e = 0
	goto a
c:
	eX = j
	eY = k
	eZ = 0
	goto z
aJ:
	cw = 4
	gs = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[144])))
	P = Fn6858(m, F, cx)
	a = m.M
	if P == 0 {
		j = F
		k = cw
		goto c
	}
	cy = 0
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[116])))
	gv = m.Env.PyDict_SetItem(m, gu, cx, P)
	a = m.M
	if gv < cy {
		f = F
		c = cw
		d = cy
		e = P
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	aJ = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[149])))
	q = Fn6857(m, gz, g+48, 3)
	a = m.M
	if q == 0 {
		h = 1
		i = 6
		goto b
	}
	a8 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[148])))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[147])))
	Q = 6
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[146])))
	R = Fn6858(m, q, cF)
	a = m.M
	if R == 0 {
		j = q
		k = Q
		goto c
	}
	cG = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[116])))
	gC = m.Env.PyDict_SetItem(m, gB, cF, R)
	a = m.M
	if gC < cG {
		f = q
		c = Q
		d = cG
		e = R
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cH {
		goto C
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cI
	if cI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	S = Fn6858(m, q, cE)
	a = m.M
	if S == 0 {
		j = q
		k = Q
		goto c
	}
	cJ = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[116])))
	gF = m.Env.PyDict_SetItem(m, gE, cE, S)
	a = m.M
	if gF < cJ {
		f = q
		c = Q
		d = cJ
		e = S
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	T = Fn6858(m, q, cD)
	a = m.M
	if T == 0 {
		j = q
		k = Q
		goto c
	}
	cM = 0
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[116])))
	gI = m.Env.PyDict_SetItem(m, gH, cD, T)
	a = m.M
	if gI < cM {
		f = q
		c = Q
		d = cM
		e = T
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	a9 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[152])))
	u = Fn6857(m, gL, g+48, 2)
	a = m.M
	if u == 0 {
		h = 1
		i = 11
		goto b
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[151])))
	aK = 11
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[150])))
	U = Fn6858(m, u, cT)
	a = m.M
	if U == 0 {
		j = u
		k = aK
		goto c
	}
	cU = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[116])))
	gO = m.Env.PyDict_SetItem(m, gN, cT, U)
	a = m.M
	if gO < cU {
		f = u
		c = aK
		d = cU
		e = U
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cV {
		goto G
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	V = Fn6858(m, u, cS)
	a = m.M
	if V == 0 {
		j = u
		k = aK
		goto c
	}
	cX = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[116])))
	gR = m.Env.PyDict_SetItem(m, gQ, cS, V)
	a = m.M
	if gR < cX {
		f = u
		c = aK
		d = cX
		e = V
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cY {
		goto H
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	if cZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	c2 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[154])))
	G = Fn6857(m, gT, g+48, 1)
	a = m.M
	if G == 0 {
		h = 1
		i = 12
		goto b
	}
	c3 = 12
	gU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[153])))
	W = Fn6858(m, G, c4)
	a = m.M
	if W == 0 {
		j = G
		k = c3
		goto c
	}
	c5 = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[116])))
	gX = m.Env.PyDict_SetItem(m, gW, c4, W)
	a = m.M
	if gX < c5 {
		f = G
		c = c3
		d = c5
		e = W
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	ba = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[157])))
	v = Fn6857(m, g0, g+48, 2)
	a = m.M
	if v == 0 {
		h = 1
		i = 13
		goto b
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[156])))
	aL = 13
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[155])))
	X = Fn6858(m, v, dc)
	a = m.M
	if X == 0 {
		j = v
		k = aL
		goto c
	}
	dd = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[116])))
	g3 = m.Env.PyDict_SetItem(m, g2, dc, X)
	a = m.M
	if g3 < dd {
		f = v
		c = aL
		d = dd
		e = X
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	Y = Fn6858(m, v, db)
	a = m.M
	if Y == 0 {
		j = v
		k = aL
		goto c
	}
	dg = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[116])))
	g6 = m.Env.PyDict_SetItem(m, g5, db, Y)
	a = m.M
	if g6 < dg {
		f = v
		c = aL
		d = dg
		e = Y
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dh {
		goto M
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	if di != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto N
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	ap = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g9
	jz = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = jz
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[162])))
	l = Fn6857(m, ha, g+48, 5)
	a = m.M
	if l == 0 {
		h = 1
		i = 14
		goto b
	}
	aq = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	dm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[160])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[159])))
	w = 14
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[158])))
	Z = Fn6858(m, l, dp)
	a = m.M
	if Z == 0 {
		j = l
		k = w
		goto c
	}
	dq = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[116])))
	hd = m.Env.PyDict_SetItem(m, hc, dp, Z)
	a = m.M
	if hd < dq {
		f = l
		c = w
		d = dq
		e = Z
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	aa = Fn6858(m, l, do)
	a = m.M
	if aa == 0 {
		j = l
		k = w
		goto c
	}
	dt = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[116])))
	hg = m.Env.PyDict_SetItem(m, hf, do, aa)
	a = m.M
	if hg < dt {
		f = l
		c = w
		d = dt
		e = aa
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	ab = Fn6858(m, l, dn)
	a = m.M
	if ab == 0 {
		j = l
		k = w
		goto c
	}
	dw = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[116])))
	hj = m.Env.PyDict_SetItem(m, hi, dn, ab)
	a = m.M
	if hj < dw {
		f = l
		c = w
		d = dw
		e = ab
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		goto Q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dy
	if dy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	ac = Fn6858(m, l, dm)
	a = m.M
	if ac == 0 {
		j = l
		k = w
		goto c
	}
	dz = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[116])))
	hm = m.Env.PyDict_SetItem(m, hl, dm, ac)
	a = m.M
	if hm < dz {
		f = l
		c = w
		d = dz
		e = ac
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ad = Fn6858(m, l, dl)
	a = m.M
	if ad == 0 {
		j = l
		k = w
		goto c
	}
	dC = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[116])))
	hp = m.Env.PyDict_SetItem(m, ho, dl, ad)
	a = m.M
	if hp < dC {
		f = l
		c = w
		d = dC
		e = ad
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dD {
		goto S
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE
	if dE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	dH = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[165])))
	H = Fn6857(m, hr, g+48, 1)
	a = m.M
	if H == 0 {
		h = 1
		i = 15
		goto b
	}
	dI = 15
	hs = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[164])))
	ae = Fn6858(m, H, dJ)
	a = m.M
	if ae == 0 {
		j = H
		k = dI
		goto c
	}
	dK = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[116])))
	hv = m.Env.PyDict_SetItem(m, hu, dJ, ae)
	a = m.M
	if hv < dK {
		f = H
		c = dI
		d = dK
		e = ae
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dM
	if dM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dN {
		goto V
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	dP = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[166])))
	hx = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[167])))
	b = Fn6859(m, hw, hx)
	a = m.M
	if b == 0 {
		h = 1
		i = 18
		goto b
	}
	I = 19
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		j = b
		k = I
		goto c
	}
	dQ = 0
	dR = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[168])))
	hz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[158])))
	hA = m.Env.PyDict_SetItem(m, n, hy, hz)
	a = m.M
	if hA < dQ {
		f = b
		c = I
		d = dQ
		e = n
		goto a
	}
	dS = 0
	dT = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[169])))
	hC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[170])))
	hD = m.Env.PyDict_SetItem(m, n, hB, hC)
	a = m.M
	if hD < dS {
		f = b
		c = I
		d = dS
		e = n
		goto a
	}
	dU = 0
	dV = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[171])))
	hF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[172])))
	hG = m.Env.PyDict_SetItem(m, n, hE, hF)
	a = m.M
	if hG < dU {
		f = b
		c = I
		d = dU
		e = n
		goto a
	}
	dW = 0
	dX = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[173])))
	hI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[174])))
	hJ = m.Env.PyDict_SetItem(m, n, hH, hI)
	a = m.M
	if hJ < dW {
		f = b
		c = I
		d = dW
		e = n
		goto a
	}
	bb = 0
	ar = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	hL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[167])))
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	x = Fn6860(m, ar+773024, bb, hK, hL, hM, hN)
	a = m.M
	if x == bb {
		f = b
		c = I
		d = bb
		e = n
		goto a
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	hP = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bc
	dY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = n
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	if as == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hR = m.G9
	hS = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[178])))
	if hQ != hR {
		goto aL
	}
	hT = m.Env.PyDict_SetItem(m, b, dZ, x)
	a = m.M
	d0 = hT
aM:
	d1 = 0
	if d1 <= d0 {
		goto aN
	}
	f = b
	c = I
	d = x
	e = d1
	goto a
aL:
	hU = m.Env.PyObject_SetItem(m, b, dZ, x)
	a = m.M
	d0 = hU
	goto aM
aN:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto W
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	af = 36
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		j = b
		k = af
		goto c
	}
	d4 = 0
	d5 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[179])))
	hW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[180])))
	hX = m.Env.PyDict_SetItem(m, r, hV, hW)
	a = m.M
	if hX < d4 {
		f = b
		c = af
		d = r
		e = d4
		goto a
	}
	d6 = 0
	d7 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[181])))
	hZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[159])))
	h0 = m.Env.PyDict_SetItem(m, r, hY, hZ)
	a = m.M
	if h0 < d6 {
		f = b
		c = af
		d = r
		e = d6
		goto a
	}
	d8 = 0
	d9 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[173])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[174])))
	h3 = m.Env.PyDict_SetItem(m, r, h1, h2)
	a = m.M
	if h3 < d8 {
		f = b
		c = af
		d = r
		e = d8
		goto a
	}
	bd = 0
	at = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[182])))
	h5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[167])))
	h6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[116])))
	h7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[183])))
	z = Fn6860(m, at+773040, bd, h4, h5, h6, h7)
	a = m.M
	if z == bd {
		f = b
		c = af
		d = r
		e = bd
		goto a
	}
	h8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = r
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	if au == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = m.G9
	ib = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[184])))
	if h9 != ia {
		goto aO
	}
	ic = m.Env.PyDict_SetItem(m, b, ea, z)
	a = m.M
	eb = ic
aP:
	ec = 0
	if ec <= eb {
		goto aQ
	}
	f = b
	c = af
	d = ec
	e = z
	goto a
aO:
	id = m.Env.PyObject_SetItem(m, b, ea, z)
	a = m.M
	eb = id
	goto aP
aQ:
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	J = 47
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		j = b
		k = J
		goto c
	}
	ef = 0
	eg = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[185])))
	ig = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[161])))
	ih = m.Env.PyDict_SetItem(m, o, ie, ig)
	a = m.M
	if ih < ef {
		f = b
		c = J
		d = ef
		e = o
		goto a
	}
	eh = 0
	ei = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[186])))
	ij = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[160])))
	ik = m.Env.PyDict_SetItem(m, o, ii, ij)
	a = m.M
	if ik < eh {
		f = b
		c = J
		d = eh
		e = o
		goto a
	}
	ej = 0
	ek = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[187])))
	im = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[163])))
	in = m.Env.PyDict_SetItem(m, o, il, im)
	a = m.M
	if in < ej {
		f = b
		c = J
		d = ej
		e = o
		goto a
	}
	be = 0
	el = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[173])))
	ip = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[174])))
	iq = m.Env.PyDict_SetItem(m, o, io, ip)
	a = m.M
	if iq < be {
		f = b
		c = J
		d = be
		e = o
		goto a
	}
	av = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[188])))
	is = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[167])))
	it = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[116])))
	iu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[189])))
	A = Fn6860(m, av+773056, 8, ir, is, it, iu)
	a = m.M
	if A == 0 {
		f = b
		c = J
		d = be
		e = o
		goto a
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = o
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	if aw == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ix = m.G9
	iy = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[190])))
	if iw != ix {
		goto aR
	}
	iz = m.Env.PyDict_SetItem(m, b, em, A)
	a = m.M
	en = iz
aS:
	eo = 0
	if eo <= en {
		goto aT
	}
	f = b
	c = J
	d = A
	e = eo
	goto a
aR:
	iA = m.Env.PyObject_SetItem(m, b, em, A)
	a = m.M
	en = iA
	goto aS
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	ag = 65
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		j = b
		k = ag
		goto c
	}
	er = 0
	es = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[191])))
	iC = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[153])))
	iD = m.Env.PyDict_SetItem(m, s, iB, iC)
	a = m.M
	if iD < er {
		f = b
		c = ag
		d = s
		e = er
		goto a
	}
	et = 0
	eu = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[192])))
	iF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[193])))
	iG = m.Env.PyDict_SetItem(m, s, iE, iF)
	a = m.M
	if iG < et {
		f = b
		c = ag
		d = s
		e = et
		goto a
	}
	bf = 0
	ev = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[173])))
	iI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[156])))
	iJ = m.Env.PyDict_SetItem(m, s, iH, iI)
	a = m.M
	if iJ < bf {
		f = b
		c = ag
		d = s
		e = bf
		goto a
	}
	ax = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[194])))
	iL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[167])))
	iM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[116])))
	iN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[195])))
	B = Fn6860(m, ax+773072, 8, iK, iL, iM, iN)
	a = m.M
	if B == 0 {
		f = b
		c = ag
		d = s
		e = bf
		goto a
	}
	iO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iQ = m.G9
	iR = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[196])))
	if iP != iQ {
		goto aU
	}
	iS = m.Env.PyDict_SetItem(m, b, ew, B)
	a = m.M
	ex = iS
aV:
	ey = 0
	if ey <= ex {
		goto aW
	}
	f = b
	c = ag
	d = ey
	e = B
	goto a
aU:
	iT = m.Env.PyObject_SetItem(m, b, ew, B)
	a = m.M
	ex = iT
	goto aV
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto Z
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	if eA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ah = 71
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		j = b
		k = ah
		goto c
	}
	eB = 0
	eC = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[197])))
	iV = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[164])))
	iW = m.Env.PyDict_SetItem(m, t, iU, iV)
	a = m.M
	if iW < eB {
		f = b
		c = ah
		d = eB
		e = t
		goto a
	}
	eD = 0
	eE = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[192])))
	iY = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[193])))
	iZ = m.Env.PyDict_SetItem(m, t, iX, iY)
	a = m.M
	if iZ < eD {
		f = b
		c = ah
		d = eD
		e = t
		goto a
	}
	bg = 0
	eF = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[173])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[174])))
	i2 = m.Env.PyDict_SetItem(m, t, i0, i1)
	a = m.M
	if i2 < bg {
		f = b
		c = ah
		d = bg
		e = t
		goto a
	}
	az = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198])))
	i4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[167])))
	i5 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[116])))
	i6 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[199])))
	C = Fn6860(m, az+773088, 8, i3, i4, i5, i6)
	a = m.M
	if C == 0 {
		f = b
		c = ah
		d = bg
		e = t
		goto a
	}
	i7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i9 = m.G9
	ja = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[200])))
	if i8 != i9 {
		goto aX
	}
	jb = m.Env.PyDict_SetItem(m, b, eG, C)
	a = m.M
	eH = jb
aY:
	eI = 0
	if eI <= eH {
		goto aZ
	}
	f = b
	c = ah
	d = C
	e = eI
	goto a
aX:
	jc = m.Env.PyObject_SetItem(m, b, eG, C)
	a = m.M
	eH = jc
	goto aY
aZ:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto aa
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	eL = 18
	eM = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[166])))
	je = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[119])))
	K = Fn6861(m, jd, je, b)
	a = m.M
	if K == 0 {
		j = b
		k = eL
		goto c
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	eN = 0
	eO = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[116])))
	jh = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[166])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, K)
	a = m.M
	if ji < eN {
		f = b
		c = eL
		d = K
		e = eN
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	eT = 0
	eU = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[116])))
	jk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[201])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, ai)
	a = m.M
	if !(eT <= jl) {
		eX = ai
		eY = 1
		eZ = eT
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eV {
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eW
	if eW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
ah:
	jt = m.Env.PyErr_Occurred(m)
	a = m.M
	if jt != 0 {
		goto e
	}
	ju = m.G1
	jv = m.G3
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	m.Env.PyErr_SetString(m, jw, ju+15477)
	a = m.M
	goto e
aj:
	fh = 0
	goto ak
}
func Fn10839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jw = *(*int64)(unsafe.Add(a, uint32(hq)+uint32(_consts[202])))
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
	hs = Fn10745(m, l3, l1+l2<<2, b+112, b+108, cP, b3, hr+4893)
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[203])))
	D = Fn10631(m, hu, b5, b5)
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
	Fn10645(m, gV+4888, bn, gV+2510)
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
	Fn10645(m, ho+4888, 424, ho+2510)
	a = m.M
	bv = b2
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1 + 4893
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1 + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1 + 102944
	jt = m.G15
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, b1+102398, b+80)
	a = m.M
	goto c
a2:
	b7 = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[204])))
	k = Fn10631(m, hB, b7, b7)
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[205])))
	c = Fn10631(m, hz, b6, b6)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 4893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 102944
	hv = m.G15
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, bx+102398, b)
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[206])))
	d = Fn10631(m, hD, b8, b8)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[207])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[208])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[210])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[211])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[212])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[213])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[214])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[215])))
	dv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dv {
		dw = cc
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dv + 1
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[215])))
	dw = hZ
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw
	h0 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[216])))
	dy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dy {
		dz = cd
		dA = dx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dy + 1
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[216])))
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dz = h2
	dA = h3
by:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[217])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[211])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[218])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[219])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[220])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[207])))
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
	il = m.G9
	u = Fn10635(m, il, b+116, -2147483647)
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
	im = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[221])))
	in = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[222])))
	io = m.Env.PyDict_SetItem(m, u, im, in)
	a = m.M
	if !(ch <= io) {
		av = ch
		aw = 437
		goto d
	}
	d9 = 439
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[223])))
	J = m.Env.PyObject_RichCompare(m, H, iq, int32(3))
	a = m.M
	if J == 0 {
		av = ch
		aw = d9
		goto d
	}
	ir = m.G23
	if J == ir {
		goto at
	}
	is = m.G24
	if J == is {
		goto at
	}
	it = m.G5
	if J != it {
		goto bQ
	}
at:
	iu = m.G23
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
	en = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[224])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[225])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[226])))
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
	iJ = m.G23
	if f == iJ {
		goto ax
	}
	iK = m.G24
	if f == iK {
		goto ax
	}
	iL = m.G5
	if f != iL {
		goto b8
	}
ax:
	iM = m.G23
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
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[227])))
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
	iP = m.G29
	if eW == iP {
		goto ca
	}
	iQ = m.G12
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
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[228])))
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
	i4 = Fn10754(m)
	a = m.M
	if i4 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	fr = m.G1
	if X != 0 {
		goto cg
	}
	fs = 21592
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fr + fs
	i5 = m.G35
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, fr+44210, b+64)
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
	iT = m.G35
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+102482, b+32)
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
	e5 = 21592
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4 + e5
	iW = m.G35
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, e4+44210, b+48)
	a = m.M
	ag = e3
	ah = j
	ai = f
	aj = l
	goto f
cm:
	e5 = 102944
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
	i1 = Fn10753(m, i0, 2)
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
	fs = 102944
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
	jg = m.G20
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
	jh = m.G20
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
	ji = m.G20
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
func Fn10966(m *base.Module) int32 {
	a := m.M
	var bF, b, at, c, Y, bG, bH, bI, bJ, bK, bL, au, p, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, av, q, bU, bV, bW, bX, bY, bZ, b0, b1, aw int32
	var z, b2, b3, b4, b5, b6, b7, b8, ax, ah, b9, ca, cb, cc, cd, ay int32
	var A, ce, cf, cg, ch, ci, cj, ck, az, B, cl, cm, cn, co, cp, cq int32
	var cr, aA, r, cs, ct, cu, cv, cw, cx, cy, cz, aB, C, cA, cB, cC int32
	var cD, cE, cF, cG, aC, D, cH, cI, cJ, cK, cL, cM, cN, aD, ai, cO int32
	var cP, cQ, cR, cS, aE, d, cT, cU, cV, cW, cX, aF, cY, cZ, c0, c1 int32
	var aG, E, c2, c3, c4, c5, c6, c7, c8, aH, Z, c9, da, db, dc, dd int32
	var de, aI, aa, df, dg, dh, di, dj, dk, aJ, s, dl, dm, dn, aK, do int32
	var dp, dq, dr, aL, F, ds, dt, du, dv, dw, dx, dy, aM, ab, dz, dA int32
	var dB, dC, dD, dE, aN, aj, dF, dG, dH, dI, dJ, aO, G, dK, dL, dM int32
	var dN, dO, dP, dQ, aP, ak, dR, dS, dT, dU, dV, aQ, H, dW, dX, dY int32
	var dZ, d0, d1, d2, aR, j, d3, d4, d5, d6, d7, d8, d9, ea, eb, aS int32
	var e, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, aT, k, en, eo int32
	var ep, eq, er, es, et, eu, ev, aU, t, ew, ex, ey, ez, eA, eB, eC int32
	var eD, aV, u, eE, eF, eG, eH, eI, eJ, eK, eL, aW, v, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, aX, i, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, aY, al, e4, e5, e6, e7, e8, aZ, ac, e9, fa, fb, fc, fd, fe int32
	var a0, I, ff, fg, fh, fi, fj, fk, fl, a1, J, fm, fn, fo, fp, fq int32
	var fr, fs, a2, l, ft, fu, fv, fw, fx, fy, fz, fA, fB, a3, w, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, a4, K, fK, fL, a5, fM, fN, fO, fP int32
	var a6, ad, fQ, fR, fS, fT, fU, fV, a7, ae, fW, fX, fY, fZ, f0, f1 int32
	var a8, am, f2, f3, f4, f5, f6, a9, an, f7, f8, f9, ga, gb, ba, L int32
	var gc, gd, ge, gf, gg, gh, gi, bb, n, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, bc, f, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bd int32
	var N, gE, gF, gG, gH, gI, gJ, gK, be, O, gL, gM, gN, gO, gP, gQ int32
	var gR, bf, ao, gS, gT, gU, gV, gW, bg, x, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, bh, P, g5, g6, g7, g8, g9, ha, hb, bi, Q, hc, hd, he int32
	var hf, hg, hh, hi, bj, g, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, bk, af, hu, hv, hw, hx, hy, hz, bl, R, hA, hB, hC, hD, hE int32
	var hF, hG, bm, S, hH, hI, hJ, hK, hL, hM, hN, bn, h, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, hY, bo, T, hZ, h0, h1, h2, h3, h4 int32
	var h5, bp, U, h6, h7, h8, h9, ia, ib, ic, bq, V, id, ie, ig, ih int32
	var ii, ij, ik, br, ap, il, im, in, io, ip, bs, ag, iq, ir, is, it int32
	var iu, iv, bt, W, iw, ix, iy, iz, iA, iB, iC, bu, X, iD, iE, iF int32
	var iG, iH, iI, iJ, bv, y, iK, iL, bw, bx, iM, iN, iO, iP, by, o int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, bz, bA, bB, ar, bC, as, bD int32
	var bE, aq int32
	var iZ int64
	bF = m.G0
	b = bF - 304
	m.G0 = b
	at = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aq = at
		goto b
	}
	Y = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[232])))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[233])))
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[234])))
	au = Fn10992(m, b+252, b+256, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[235]))) = au
	if au == 0 {
		goto a
	}
	p = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	av = Fn10992(m, b+248, b+256, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242]))) = av
	if av == 0 {
		goto a
	}
	q = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	aw = Fn10992(m, b+244, b+256, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248]))) = aw
	if aw == 0 {
		goto a
	}
	z = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[250])))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[247])))
	ax = Fn10992(m, b+240, b+256, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251]))) = ax
	if ax == 0 {
		goto a
	}
	ah = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[232])))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[253])))
	cd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[247])))
	ay = Fn10992(m, b+236, b+256, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[254]))) = ay
	if ay == 0 {
		goto a
	}
	A = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[247])))
	az = Fn10992(m, b+232, b+256, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[258]))) = az
	if az == 0 {
		goto a
	}
	B = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[232])))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[240])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[260])))
	aA = Fn10992(m, b+228, b+256, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[261]))) = aA
	if aA == 0 {
		goto a
	}
	r = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[246])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	aB = Fn10992(m, b+224, b+256, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265]))) = aB
	if aB == 0 {
		goto a
	}
	C = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[232])))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[247])))
	aC = Fn10992(m, b+220, b+256, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[267]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[247])))
	aD = Fn10992(m, b+216, b+256, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[269]))) = aD
	if aD == 0 {
		goto a
	}
	ai = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[232])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[272])))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[273])))
	aE = Fn10992(m, b+212, b+256, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[274]))) = aE
	if aE == 0 {
		goto a
	}
	d = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cX
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aF
	iZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = iZ
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c1
	aG = Fn10992(m, b+208, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[232])))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[284])))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[285])))
	aH = Fn10992(m, b+204, b+256, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[286]))) = aH
	if aH == 0 {
		goto a
	}
	Z = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = da
	db = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[232])))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[289])))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[290])))
	aI = Fn10992(m, b+200, b+256, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[291]))) = aI
	if aI == 0 {
		goto a
	}
	aa = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	dj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293])))
	dk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[294])))
	aJ = Fn10992(m, b+196, b+256, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[295]))) = aJ
	if aJ == 0 {
		goto a
	}
	s = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dn
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aK
	do = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[299])))
	aL = Fn10992(m, b+192, b+256, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[300]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[303])))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[304])))
	aM = Fn10992(m, b+188, b+256, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[305]))) = aM
	if aM == 0 {
		goto a
	}
	ab = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[232])))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[307])))
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[308])))
	aN = Fn10992(m, b+184, b+256, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[309]))) = aN
	if aN == 0 {
		goto a
	}
	aj = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[232])))
	dI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[311])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[312])))
	aO = Fn10992(m, b+180, b+256, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[313]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[315])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[316])))
	aP = Fn10992(m, b+176, b+256, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[317]))) = aP
	if aP == 0 {
		goto a
	}
	ak = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[232])))
	dU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[319])))
	dV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[320])))
	aQ = Fn10992(m, b+172, b+256, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[321]))) = aQ
	if aQ == 0 {
		goto a
	}
	H = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[323])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[324])))
	aR = Fn10992(m, b+168, b+256, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[325]))) = aR
	if aR == 0 {
		goto a
	}
	j = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[328])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	aS = Fn10992(m, b+164, b+256, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330]))) = aS
	if aS == 0 {
		goto a
	}
	e = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	el = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	em = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	aT = Fn10992(m, b+160, b+256, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336]))) = aT
	if aT == 0 {
		goto a
	}
	k = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	es = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
	et = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340])))
	aU = Fn10992(m, b+156, b+256, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[341]))) = aU
	if aU == 0 {
		goto a
	}
	t = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[232])))
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[343])))
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[344])))
	aV = Fn10992(m, b+152, b+256, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[345]))) = aV
	if aV == 0 {
		goto a
	}
	u = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[348])))
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[349])))
	aW = Fn10992(m, b+148, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[350]))) = aW
	if aW == 0 {
		goto a
	}
	v = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[352])))
	eT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[353])))
	aX = Fn10992(m, b+144, b+256, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[354]))) = aX
	if aX == 0 {
		goto a
	}
	i = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[358])))
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[359])))
	aY = Fn10992(m, b+140, b+256, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360]))) = aY
	if aY == 0 {
		goto a
	}
	al = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[232])))
	e7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[362])))
	e8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[363])))
	aZ = Fn10992(m, b+136, b+256, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[364]))) = aZ
	if aZ == 0 {
		goto a
	}
	ac = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[232])))
	fd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[366])))
	fe = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[367])))
	a0 = Fn10992(m, b+132, b+256, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[368]))) = a0
	if a0 == 0 {
		goto a
	}
	I = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[232])))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[371])))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[372])))
	a1 = Fn10992(m, b+128, b+256, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[373]))) = a1
	if a1 == 0 {
		goto a
	}
	J = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[375])))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[376])))
	a2 = Fn10992(m, b+124, b+256, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[377]))) = a2
	if a2 == 0 {
		goto a
	}
	l = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381])))
	a3 = Fn10992(m, b+120, b+256, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382]))) = a3
	if a3 == 0 {
		goto a
	}
	w = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[232])))
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[298])))
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[384])))
	a4 = Fn10992(m, b+116, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[385]))) = a4
	if a4 == 0 {
		goto a
	}
	K = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a5
	fM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
	fO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[298])))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[388])))
	a6 = Fn10992(m, b+112, b+256, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[389]))) = a6
	if a6 == 0 {
		goto a
	}
	ad = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[232])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[307])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[391])))
	a7 = Fn10992(m, b+108, b+256, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[392]))) = a7
	if a7 == 0 {
		goto a
	}
	ae = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[232])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[303])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[394])))
	a8 = Fn10992(m, b+104, b+256, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[395]))) = a8
	if a8 == 0 {
		goto a
	}
	am = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[232])))
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[311])))
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[312])))
	a9 = Fn10992(m, b+100, b+256, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[397]))) = a9
	if a9 == 0 {
		goto a
	}
	an = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[232])))
	ga = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[319])))
	gb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[320])))
	ba = Fn10992(m, b+96, b+256, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[399]))) = ba
	if ba == 0 {
		goto a
	}
	L = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	gh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[323])))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[401])))
	bb = Fn10992(m, b+92, b+256, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[402]))) = bb
	if bb == 0 {
		goto a
	}
	n = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	gr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	gs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[404])))
	bc = Fn10992(m, b+88, b+256, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[405]))) = bc
	if bc == 0 {
		goto a
	}
	f = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[333])))
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[406])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gD
	bd = Fn10992(m, b+84, b+256, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[408]))) = bd
	if bd == 0 {
		goto a
	}
	N = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[232])))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[339])))
	gK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[410])))
	be = Fn10992(m, b+80, b+256, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[411]))) = be
	if be == 0 {
		goto a
	}
	O = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[232])))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[315])))
	gR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[413])))
	bf = Fn10992(m, b+76, b+256, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[414]))) = bf
	if bf == 0 {
		goto a
	}
	ao = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[232])))
	gV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[416])))
	gW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[417])))
	bg = Fn10992(m, b+72, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[418]))) = bg
	if bg == 0 {
		goto a
	}
	x = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343])))
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[420])))
	bh = Fn10992(m, b+68, b+256, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[421]))) = bh
	if bh == 0 {
		goto a
	}
	P = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[232])))
	ha = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[348])))
	hb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[423])))
	bi = Fn10992(m, b+64, b+256, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[424]))) = bi
	if bi == 0 {
		goto a
	}
	Q = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[232])))
	hh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[352])))
	hi = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[426])))
	bj = Fn10992(m, b+60, b+256, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[427]))) = bj
	if bj == 0 {
		goto a
	}
	g = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[358])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[429])))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ht
	bk = Fn10992(m, b+56, b+256, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[431]))) = bk
	if bk == 0 {
		goto a
	}
	af = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[232])))
	hy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[366])))
	hz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[367])))
	bl = Fn10992(m, b+52, b+256, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[433]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[232])))
	hF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[371])))
	hG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[372])))
	bm = Fn10992(m, b+48, b+256, hE, hF, hG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[435]))) = bm
	if bm == 0 {
		goto a
	}
	S = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[232])))
	hM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[375])))
	hN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[376])))
	bn = Fn10992(m, b+44, b+256, hL, hM, hN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[437]))) = bn
	if bn == 0 {
		goto a
	}
	h = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	hW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	hY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hY
	bo = Fn10992(m, b+40, b+256, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442]))) = bo
	if bo == 0 {
		goto a
	}
	T = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[232])))
	h4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[284])))
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[445])))
	bp = Fn10992(m, b+36, b+256, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[446]))) = bp
	if bp == 0 {
		goto a
	}
	U = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
	ib = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[448])))
	ic = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[449])))
	bq = Fn10992(m, b+32, b+256, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[450]))) = bq
	if bq == 0 {
		goto a
	}
	V = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[232])))
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[452])))
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[453])))
	br = Fn10992(m, b+28, b+256, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[454]))) = br
	if br == 0 {
		goto a
	}
	ap = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = im
	in = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[232])))
	io = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[456])))
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[457])))
	bs = Fn10992(m, b+24, b+256, in, io, ip, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[458]))) = bs
	if bs == 0 {
		goto a
	}
	ag = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = is
	it = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[438])))
	iv = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[460])))
	bt = Fn10992(m, b+20, b+256, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[461]))) = bt
	if bt == 0 {
		goto a
	}
	W = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[232])))
	iB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[438])))
	iC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[463])))
	bu = Fn10992(m, b+16, b+256, iA, iB, iC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[464]))) = bu
	if bu == 0 {
		goto a
	}
	X = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[232])))
	iI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[319])))
	iJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[466])))
	bv = Fn10992(m, b+12, b+256, iH, iI, iJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[467]))) = bv
	if bv == 0 {
		goto a
	}
	y = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iL
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bx
	iM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[232])))
	iO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[472])))
	iP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[473])))
	by = Fn10992(m, b+8, b+256, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[474]))) = by
	if by == 0 {
		goto a
	}
	o = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[232])))
	iX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[479])))
	iY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[480])))
	bz = Fn10992(m, b+4, b+256, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[481]))) = bz
	if bz == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		aq = 0
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	ar = 0
	if bB == ar {
		bE = ar
		goto c
	}
	aq = ar
b:
	m.G0 = b + 304
	return aq
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bE
	goto b
a:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		aq = at
		goto b
	}
	as = -1
	bD = bC + as
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		aq = as
		goto b
	}
	bE = as
	goto c
}
func Fn11775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11657(m, he+40608, 337, he+2701)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD + 40648
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD + 102944
	jJ = m.G15
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, bD+102398, b+80)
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
	jM = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[483])))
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
	hh = Fn11740(m, l3, l1+l2<<2, b+128, c, b+112, db, bH, hg+40648, 1)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[484])))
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
	Fn11657(m, gI+40608, t, gI+2701)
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
	hy = m.G23
	if y == hy {
		goto T
	}
	hz = m.G24
	if y == hz {
		goto T
	}
	hA = m.G5
	if y != hA {
		goto bc
	}
T:
	hB = m.G23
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
	ap = Fn11651(m, hD, b+132, -2147483647)
	a = m.M
	if ap == bP {
		cV = bP
		cW = dD
		goto z
	}
	aq = 0
	Fn11690(m, ap, aq, aq)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 40648
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 102944
	hv = m.G15
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, a6+102398, b+48)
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[485])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[484])))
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
	hE = m.G12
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
	dX = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[484])))
	if e == dX {
		goto F
	}
	hZ = m.G5
	if e == hZ {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = m.G11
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
	ei = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[486])))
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
	hL = m.G9
	if E != hL {
		goto bB
	}
	hM = m.G9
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
	hK = Fn11776(m, j, 0)
	a = m.M
	u = hK
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(bS))) = dJ + 1
	e = bS
	goto E
bp:
	hI = m.G29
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
	hH = Fn11776(m, j, 0)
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
		hU = Fn11777(m, j, dQ, 0)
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
		hW = Fn11777(m, j, dU, 0)
		a = m.M
		u = hW
		goto b
	}
ad:
	hX = Fn11776(m, j, 0)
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
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[487])))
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
	ie = m.G23
	if z == ie {
		goto ag
	}
	ig = m.G24
	if z == ig {
		goto ag
	}
	ih = m.G5
	if z != ih {
		goto bG
	}
ag:
	ii = m.G23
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
	av = Fn11651(m, ik, b+132, -2147483647)
	a = m.M
	if av == bZ {
		cT = bZ
		cU = ed
		goto A
	}
	b0 = 0
	Fn11690(m, av, b0, b0)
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
	d4 = Fn11778(m, ib)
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
	el = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[488])))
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
	L = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[489])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[490])))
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
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[491])))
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
	iy = m.G23
	if d == iy {
		goto am
	}
	iz = m.G24
	if d == iz {
		goto am
	}
	iA = m.G5
	if d != iA {
		goto bZ
	}
am:
	iB = m.G23
	gc = base.B2i32(d == iB)
b0:
	if gc != 0 {
		goto b1
	}
	jB = m.G23
	if c == jB {
		goto an
	}
	jC = m.G24
	if c == jC {
		goto an
	}
	jD = m.G5
	if c != jD {
		goto b2
	}
an:
	jE = m.G23
	gf = base.B2i32(c == jE)
b3:
	if gf == 0 {
		goto b4
	}
b1:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cA
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jG
	gg = 351
	jH = m.G35
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	aE = Fn11651(m, jI, b+132, -2147483647)
	a = m.M
	if aE == cA {
		aF = cA
		aG = gg
		goto n
	}
	cB = 0
	Fn11690(m, aE, cB, cB)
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
	iC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[493])))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[494])))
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
	iI = m.G29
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
	iK = m.G9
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
	iE = m.G17
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eE, iF)
	a = m.M
	if iG == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eF = Fn11664(m, b4)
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
	iO = m.Env.Py_EnterRecursiveCall(m, iN+10679)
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
	iQ = m.G16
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
	iL = m.G9
	eK = Fn11651(m, iL, b+132, -2147483647)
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
	jw = Fn11750(m)
	a = m.M
	if jw != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	jx = m.G1
	jy = m.G35
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+44210, b+32)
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
	cd = iP + 42561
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
	iS = m.G29
	if eX == iS {
		goto cf
	}
	iT = m.G12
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
	i9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[493])))
	cb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[495])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[496])))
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
	co = i3 + 21592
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
	iX = m.G35
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, iW+102482, b)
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
	e7 = 21592
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e6 + e7
	i0 = m.G35
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, e6+44210, b+16)
	a = m.M
	cr = e5
	cs = b8
	goto G
ct:
	e7 = 102944
	goto cu
co:
	i5 = m.G1
	ae = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ae == 0 {
		co = i5 + 102944
		cp = 1
		cq = 0
		goto H
	}
	i6 = m.G1
	aC = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aC == 0 {
		co = i6 + 21592
		cp = 2
		cq = ae
		goto H
	}
	fj = 0
	i7 = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	i8 = Fn11749(m, i7, 3)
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
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fw, jc)
	a = m.M
	if jd == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fx = Fn11664(m, cb)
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
	jj = m.G29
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
	jl = m.G15
	if l == fP {
		cd = jk + 55479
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
	jn = m.G9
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
	jr = m.Env.Py_EnterRecursiveCall(m, jq+10679)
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
	jo = m.G9
	fS = Fn11651(m, jo, b+132, -2147483647)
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
	jt = m.G16
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju != 0 {
		cm = cc
		cn = fW
		goto I
	}
	cd = js + 42561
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
