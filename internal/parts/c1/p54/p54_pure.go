//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p53"
	"unsafe"
)

func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eM, b, bF, eN, az, bG, aS, bH, aT, bI, eO, eP, aU, bJ, aV, bK int32
	var aA, eQ, eR, eS, eT, eU, bL, aW, aX, bM, eV, bN, bO, aY, T, U int32
	var eW, eX, eY, eZ, bP, e0, L, aZ, s, V, e1, a0, bQ, e2, e3, bR int32
	var bS, e4, a1, bT, e5, e6, e7, bU, a2, e8, a3, bV, e9, fa, fb, bW int32
	var a4, fc, a5, bX, fd, fe, ff, bY, a6, fg, a7, bZ, fh, fi, fj, b0 int32
	var a8, fk, a9, b1, fl, fm, fn, b2, ba, fo, bb, b3, fp, fq, fr, b4 int32
	var b5, bc, D, W, b6, b7, b8, b9, fs, ft, fu, fv, E, ca, cb, cc int32
	var cd, ce, fw, cf, aB, fx, fy, fz, cg, d, ch, ci, cj, aj, y, X int32
	var ck, fA, cl, cm, cn, aC, fB, fC, co, cp, N, fD, ak, O, fE, fF int32
	var e, cq, cr, cs, ct, f, al, am, fG, bd, cu, fH, fI, cv, cw, fJ int32
	var be, cx, fK, fL, fM, cy, bf, fN, bg, cz, fO, fP, fQ, cA, bh, fR int32
	var bi, cB, fS, fT, fU, cC, bj, fV, bk, cD, fW, fX, fY, cE, bl, fZ int32
	var bm, cF, f0, f1, f2, cG, bn, f3, bo, cH, f4, f5, f6, cI, bp, f7 int32
	var bq, cJ, f8, f9, ga, cK, br, gb, bs, cL, gc, gd, ge, cM, bt, gf int32
	var bu, cN, gg, gh, gi, cO, bv, gj, bw, cP, gk, gl, gm, cQ, bx, gn int32
	var by, cR, gp, gq, gr, cS, cT, aD, aE, z, cU, cV, gs, gt, cW, bz int32
	var gu, cX, cY, gv, gw, gx, gy, gz, gA, gB, gC, cZ, c0, gD, A, c1 int32
	var c2, c3, c4, c5, c6, gE, gF, gG, gH, F, c7, c8, c9, da, gI, db int32
	var aF, gJ, gK, gL, dc, c, dd, de, B, an, u, df, gM, dg, dh, di int32
	var aG, gN, gO, dj, dk, ao, gP, P, gQ, gR, g, dl, dm, dn, do, dp int32
	var v, dq, gS, dr, ds, dt, aH, gT, gU, du, dv, bA, gV, Q, gW, gX int32
	var h, dw, dx, dy, dz, w, dA, dB, dC, dD, bB, dE, dF, gY, dG, dH int32
	var dI, aI, gZ, g0, dJ, dK, bC, g1, R, g2, g3, t, dL, dM, dN, dO int32
	var x, dP, Y, Z, aa, ab, ac, dQ, dR, g4, dS, dT, dU, aJ, g5, g6 int32
	var dV, dW, g7, S, g8, g9, C, dX, dY, dZ, d0, ha, d1, aK, hb, hc int32
	var hd, d2, G, bD, he, aL, d3, d4, d5, d6, d7, d8, d9, ea, hf, hg int32
	var hh, hi, hj, hk, hl, hm, H, I, J, K, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, ap, aq, ar, as int32
	var at, au, av, hn, ho, hp, ad, ae, af, ag, ah, ai, bE, aM, et, eu int32
	var ev, ew, ex, ey, ez, i, j, k, l, n, o, p, q, r, eA, aw int32
	var aN, eB, eC, aO, eD, eE, ax, aP, hq, hr, hs, aQ, eF, eG, aR, eH int32
	var eI, eJ, ay int32
	var ht, hu, hv, eK, eL int64
	var hw float64
	_, _ = eS, hs
	eM = m.G0
	b = eM - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	ht = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ht
	if l3 == 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto x
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto y
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 55877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 24961
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aA+94797, b)
	a = m.M
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto k
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eJ = m.G1
	Fn481(m, eJ+55865, 230, eJ+2093)
	a = m.M
	ay = 0
i:
	m.G0 = b + 128
	return ay
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		goto h
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 55877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 24961
	hq = m.G10
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, aP+94797, b+32)
	a = m.M
	goto g
al:
	ax = T + 2
	goto b
am:
	ax = T + 3
	goto b
j:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = 232
	s = m.Env.PyList_New(m, int32(7))
	a = m.M
	if s != 0 {
		goto an
	}
	V = 0
	et = V
	eu = V
	ev = V
	ew = V
	ex = V
	ey = V
ao:
	ez = 0
	i = et
	j = eu
	k = ev
	l = ez
	n = ez
	o = ew
	p = aZ
	q = ex
	r = ey
a:
	Fn465(m, l)
	a = m.M
	Fn465(m, n)
	a = m.M
	Fn465(m, i)
	a = m.M
	Fn465(m, k)
	a = m.M
	Fn465(m, j)
	a = m.M
	Fn465(m, o)
	a = m.M
	Fn465(m, q)
	a = m.M
	Fn465(m, r)
	a = m.M
	eA = m.G1
	Fn481(m, eA+55865, p, eA+2093)
	a = m.M
	aw = 0
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eB {
		goto l
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eC
	if eC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO == 0 {
		ay = aw
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eD {
		ay = aw
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eE
	if eE != 0 {
		ay = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ay = aw
	goto i
z:
	bL = (2 - l2) & 3
	if bL == 0 {
		aY = l2
		goto aq
	}
	aW = l2
	aX = b + 56 + l2<<2
	bM = bL
ar:
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eV == 0 {
		ax = aW
		goto b
	}
	bN = aW + 1
	bO = bM + -1
	if bO != 0 {
		aW = bN
		aX = aX + 4
		bM = bO
		goto ar
	}
	aY = bN
aq:
	if uint32(l2+1) < 3 {
		goto j
	}
	T = aY
	U = b + 56 + aY<<2
as:
	eW = *(*int32)(unsafe.Add(a, uint32(U)))
	if eW == 0 {
		ax = T
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if eX != 0 {
		goto at
	}
	ax = T + 1
	goto b
ai:
	eT = m.G1
	eU = Fn569(m, l3, bG, b+64, b+56, l2, az, eT+55877)
	a = m.M
	if eU < 0 {
		goto g
	}
	goto z
x:
	if l2 != 2 {
		goto ak
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto j
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	eO = m.G1
	eP = Fn569(m, l3, bG, b+64, b+56, l2, az, eO+55877)
	a = m.M
	if eP < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto z
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto y
at:
	eY = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if eY == 0 {
		goto al
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if eZ == 0 {
		goto am
	}
	bP = T + 4
	if bP != 2 {
		T = bP
		U = U + 16
		goto as
	}
	goto j
an:
	e1 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bQ {
		bR = a0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bQ + 1
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[2])))
	bR = e3
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	e4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	bT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bT {
		bU = a1
		a2 = bS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT + 1
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[3])))
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bU = e6
	a2 = e7
az:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bU
	e8 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		bW = a3
		a4 = a2
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[4])))
	fb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = fa
	a4 = fb
aA:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = bW
	fc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[5])))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		bY = a5
		a6 = a4
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[5])))
	ff = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = fe
	a6 = ff
aB:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bY
	fg = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[6])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bZ {
		b0 = a7
		a8 = a6
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bZ + 1
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[6])))
	fj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b0 = fi
	a8 = fj
aC:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = b0
	fk = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[7])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		b2 = a9
		ba = a8
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[7])))
	fn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b2 = fm
	ba = fn
aD:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = b2
	fo = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[8])))
	b3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b3 {
		b4 = bb
		b5 = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b3 + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[8])))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = fq
	b5 = fr
aE:
	*(*int32)(unsafe.Add(a, uint32(b5)+24)) = b4
	bc = 0
	D = Fn601(m, L, 6, bc)
	a = m.M
	if D == 0 {
		W = 0
		i = W
		j = W
		k = bc
		l = s
		n = W
		o = W
		p = aZ
		q = W
		r = W
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+56))
	if b8 == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto A
	}
	fs = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	E = fs
B:
	if E != 0 {
		goto aF
	}
	ca = 0
	ad = ca
	ae = bc
	af = s
	ag = D
	ah = ca
	ai = aZ
c:
	bE = 0
	i = bE
	j = ad
	k = ae
	l = af
	n = ag
	o = ah
	p = ai
	q = bE
	r = bE
	goto a
A:
	if b7 == 0 {
		goto aG
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if ft != 0 {
		fu = Fn606(m, s, D)
		a = m.M
		E = fu
		goto B
	}
aG:
	fv = Fn607(m, s, D)
	a = m.M
	E = fv
	goto B
C:
	aM = 0
	et = E
	eu = aM
	ev = cf
	ew = aM
	ex = aM
	ey = aM
	goto ao
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	fw = m.G1
	cf = 0
	aB = m.Env.PyObject_Str(m, E)
	a = m.M
	if aB == cf {
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[9])))
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fz = m.G20
	if fy == fz {
		d = aB
		goto aH
	}
	cg = Fn580(m, aB, fx)
	a = m.M
	if cg == 0 {
		goto C
	}
	d = cg
aH:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	cj = 233
	aj = 0
	y = Fn601(m, L, 2, aj)
	a = m.M
	if y == 0 {
		X = 0
		i = X
		j = X
		k = X
		l = X
		n = d
		o = X
		p = cj
		q = X
		r = aj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	if fA&1 == 0 {
		goto aI
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		O = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cl + 1
	O = y
m:
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[10])))
	e = m.Env.PyObject_Format(m, O, fF)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	f = m.Env.PyList_New(m, int32(12))
	a = m.M
	if f != 0 {
		goto aJ
	}
	al = 0
	i = al
	j = al
	k = al
	l = e
	n = d
	o = al
	p = 234
	q = al
	r = aj
	goto a
J:
	ad = 0
	ae = F
	af = e
	ag = d
	ah = db
	ai = aD
	goto c
d:
	hn = m.G1
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	m.Env.PyErr_SetString(m, hp, hn+64035)
	a = m.M
	i = ap
	j = aq
	k = ar
	l = as
	n = d
	o = at
	p = au
	q = av
	r = aj
	goto a
aJ:
	fG = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[11])))
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cu {
		cv = bd
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cu + 1
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[11])))
	cv = fI
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	fJ = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[12])))
	cx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cx {
		cy = be
		bf = cw
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cx + 1
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[12])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = fL
	bf = fM
aL:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cy
	fN = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[13])))
	cz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cz {
		cA = bg
		bh = bf
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cz + 1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[13])))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = fP
	bh = fQ
aM:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cA
	fR = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[14])))
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cB {
		cC = bi
		bj = bh
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cB + 1
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[14])))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = fT
	bj = fU
aN:
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cC
	fV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[15])))
	cD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cD {
		cE = bk
		bl = bj
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cD + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[15])))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = fX
	bl = fY
aO:
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = cE
	fZ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[16])))
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cF {
		cG = bm
		bn = bl
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cF + 1
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[16])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = f1
	bn = f2
aP:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = cG
	f3 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[17])))
	cH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cH {
		cI = bo
		bp = bn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cH + 1
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[17])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cI = f5
	bp = f6
aQ:
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = cI
	f7 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[18])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cJ {
		cK = bq
		br = bp
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[18])))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = f9
	br = ga
aR:
	*(*int32)(unsafe.Add(a, uint32(br)+28)) = cK
	gb = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[19])))
	cL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cL {
		cM = bs
		bt = br
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cL + 1
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[19])))
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = gd
	bt = ge
aS:
	*(*int32)(unsafe.Add(a, uint32(bt)+32)) = cM
	gf = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[20])))
	cN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cN {
		cO = bu
		bv = bt
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cN + 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[20])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = gh
	bv = gi
aT:
	*(*int32)(unsafe.Add(a, uint32(bv)+36)) = cO
	gj = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[21])))
	cP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cP {
		cQ = bw
		bx = bv
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cP + 1
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[21])))
	gm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cQ = gl
	bx = gm
aU:
	*(*int32)(unsafe.Add(a, uint32(bx)+40)) = cQ
	gn = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[22])))
	cR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cR {
		cS = by
		cT = bx
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cR + 1
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[22])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = gq
	cT = gr
aV:
	*(*int32)(unsafe.Add(a, uint32(cT)+44)) = cS
	aD = 235
	aE = 0
	z = Fn601(m, L, 1, aE)
	a = m.M
	if z != 0 {
		goto aW
	}
	cU = 0
	Y = f
	Z = cU
	aa = cU
	ab = aE
	ac = aD
e:
	dQ = 0
	i = Y
	j = Z
	k = aa
	l = e
	n = d
	o = ab
	p = ac
	q = dQ
	r = dQ
	goto a
H:
	am = 0
	i = y
	j = am
	k = am
	l = am
	n = d
	o = am
	p = cj
	q = am
	r = aj
	goto a
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if cm == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if cn == 0 {
		goto n
	}
	aC = m.T0[cn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aC == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fC = m.G34
	if fB == fC {
		O = aC
		goto m
	}
	co = Fn608(m, aC)
	a = m.M
	if co != 0 {
		O = co
		goto m
	}
	goto H
n:
	cp = 233
	N = 0
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == N {
		ap = y
		aq = N
		ar = N
		as = N
		at = N
		au = cp
		av = N
		goto d
	}
	ak = 0
	i = y
	j = ak
	k = N
	l = ak
	n = d
	o = ak
	p = cp
	q = ak
	r = ak
	goto a
aX:
	dR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if g4&1 == 0 {
		goto aY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		S = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dS + 1
	S = x
o:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[10])))
	C = m.Env.PyObject_Format(m, S, g9)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto K
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	if C != 0 {
		goto aZ
	}
	i = g
	j = c
	k = x
	l = e
	n = d
	o = h
	p = B
	q = t
	r = 0
	goto a
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gs = m.G34
	gt = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[23])))
	if cV != gs {
		goto a0
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bz&1 == 0 {
		goto a1
	}
	gu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = gu
f:
	if A != 0 {
		goto a2
	}
	Y = f
	Z = 0
	aa = z
	ab = aE
	ac = aD
	goto e
a3:
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cX != 0 {
		goto a4
	}
	c0 = cZ
a5:
	gD = m.Env.PyLong_FromLong(m, c0+-1)
	a = m.M
	A = gD
	goto f
a0:
	gA = m.G33
	if cV != gA {
		goto a6
	}
	hw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	gB = m.Env.PyFloat_FromDouble(m, base.F64_add(hw, float64(-1)))
	a = m.M
	A = gB
	goto f
a1:
	cX = bz & 2
	cY = int32(uint32(bz) >> 3)
	if cY == 1 {
		goto a3
	}
	if cY != 2 {
		goto a7
	}
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	eK = hu<<30 | hv
	if cX != 0 {
		goto a8
	}
	eL = eK
a9:
	gv = m.Env.PyLong_FromLongLong(m, eL+-1)
	a = m.M
	A = gv
	goto f
a7:
	gw = m.G34
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	gz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, z, cW)
	a = m.M
	A = gz
	goto f
a8:
	eL = 0 - eK
	goto a9
a6:
	gC = m.Env.PyNumber_Subtract(m, z, cW)
	a = m.M
	A = gC
	goto f
a4:
	c0 = 0 - cZ
	goto a5
a2:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+52))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	if c5 == 0 {
		goto M
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		goto M
	}
	gE = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	F = gE
N:
	if F == 0 {
		dA = f
		dB = A
		dC = aE
		dD = aD
		goto O
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto Q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	gI = m.G1
	db = 0
	aF = m.Env.PyObject_Str(m, F)
	a = m.M
	if aF == db {
		goto J
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[9])))
	gK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gL = m.G20
	if gK == gL {
		c = aF
		goto ba
	}
	dc = Fn580(m, aF, gJ)
	a = m.M
	if dc == 0 {
		goto J
	}
	c = dc
ba:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	B = 236
	an = 0
	u = Fn601(m, L, an, an)
	a = m.M
	if u != 0 {
		goto bb
	}
	ad = c
	ae = 0
	af = e
	ag = d
	ah = an
	ai = B
	goto c
M:
	if c4 == 0 {
		goto bc
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if gF != 0 {
		gG = Fn606(m, f, A)
		a = m.M
		F = gG
		goto N
	}
bc:
	gH = Fn607(m, f, A)
	a = m.M
	F = gH
	goto N
bd:
	dF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+87)))
	if gY&1 == 0 {
		goto be
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		R = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dG + 1
	R = w
p:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[10])))
	t = m.Env.PyObject_Format(m, R, g3)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto S
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if t == 0 {
		Y = g
		Z = c
		aa = w
		ab = h
		ac = B
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto T
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	if dO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	x = Fn601(m, L, 5, 0)
	a = m.M
	if x != 0 {
		goto aX
	}
	dP = 0
	i = g
	j = c
	k = dP
	l = e
	n = d
	o = h
	p = B
	q = t
	r = dP
	goto a
q:
	dE = 0
	i = g
	j = c
	k = bB
	l = e
	n = d
	o = dE
	p = B
	q = dp
	r = dE
	goto a
O:
	Y = dA
	Z = dB
	aa = 0
	ab = dC
	ac = dD
	goto e
bb:
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(df)+87)))
	if gM&1 == 0 {
		goto bf
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		P = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dg + 1
	P = u
r:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[24])))
	g = m.Env.PyObject_Format(m, P, gR)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dl {
		goto U
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dm
	if dm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if g == 0 {
		ad = c
		ae = u
		af = e
		ag = d
		ah = an
		ai = B
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto V
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	if do != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	dp = 0
	v = Fn601(m, L, 3, dp)
	a = m.M
	if v != 0 {
		goto bg
	}
	bB = 0
	goto q
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(df)+48))
	if dh == 0 {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if di == 0 {
		goto s
	}
	aG = m.T0[di].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aG == 0 {
		goto s
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gO = m.G34
	if gN == gO {
		P = aG
		goto r
	}
	dj = Fn608(m, aG)
	a = m.M
	if dj != 0 {
		P = dj
		goto r
	}
	ad = c
	ae = u
	af = e
	ag = d
	ah = an
	ai = B
	goto c
s:
	dk = 236
	ao = 0
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == ao {
		ap = ao
		aq = c
		ar = u
		as = e
		at = ao
		au = dk
		av = ao
		goto d
	}
	ad = c
	ae = u
	af = e
	ag = d
	ah = ao
	ai = dk
	goto c
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+87)))
	if gS&1 == 0 {
		goto bh
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dr {
		Q = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dr + 1
	Q = v
t:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[10])))
	h = m.Env.PyObject_Format(m, Q, gX)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dw {
		goto W
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dx
	if dx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	if h == 0 {
		bB = v
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		goto X
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	w = Fn601(m, L, 4, 0)
	a = m.M
	if w != 0 {
		goto bd
	}
	dA = g
	dB = c
	dC = h
	dD = B
	goto O
bh:
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if ds == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if dt == 0 {
		goto u
	}
	aH = m.T0[dt].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aH == 0 {
		goto u
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gU = m.G34
	if gT == gU {
		Q = aH
		goto t
	}
	du = Fn608(m, aH)
	a = m.M
	if du != 0 {
		Q = du
		goto t
	}
	bB = v
	goto q
u:
	dv = 236
	bA = 0
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		Y = g
		Z = c
		aa = v
		ab = bA
		ac = dv
		goto e
	}
	ap = g
	aq = c
	ar = v
	as = e
	at = bA
	au = dv
	av = bA
	goto d
be:
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	if dH == 0 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if dI == 0 {
		goto v
	}
	aI = m.T0[dI].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aI == 0 {
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	g0 = m.G34
	if gZ == g0 {
		R = aI
		goto p
	}
	dJ = Fn608(m, aI)
	a = m.M
	if dJ != 0 {
		R = dJ
		goto p
	}
	Y = g
	Z = c
	aa = w
	ab = h
	ac = B
	goto e
v:
	dK = 236
	bC = 0
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == bC {
		ap = g
		aq = c
		ar = w
		as = e
		at = h
		au = dK
		av = bC
		goto d
	}
	i = g
	j = c
	k = w
	l = e
	n = d
	o = h
	p = dK
	q = bC
	r = 0
	goto a
aY:
	dT = *(*int32)(unsafe.Add(a, uint32(dR)+48))
	if dT == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	if dU == 0 {
		goto w
	}
	aJ = m.T0[dU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aJ == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	g6 = m.G34
	if g5 == g6 {
		S = aJ
		goto o
	}
	dV = Fn608(m, aJ)
	a = m.M
	if dV != 0 {
		S = dV
		goto o
	}
	i = g
	j = c
	k = x
	l = e
	n = d
	o = h
	p = B
	q = t
	r = 0
	goto a
w:
	dW = 236
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		ap = g
		aq = c
		ar = x
		as = e
		at = h
		au = dW
		av = t
		goto d
	}
	i = g
	j = c
	k = x
	l = e
	n = d
	o = h
	p = dW
	q = t
	r = 0
	goto a
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto Y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ha = m.G1
	d1 = 237
	aK = m.Env.PyObject_Str(m, e0)
	a = m.M
	if aK == 0 {
		i = g
		j = c
		k = 0
		l = e
		n = d
		o = h
		p = d1
		q = t
		r = C
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[9])))
	hc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hd = m.G20
	if hc == hd {
		G = aK
		goto Z
	}
	d2 = Fn580(m, aK, hb)
	a = m.M
	if d2 != 0 {
		G = d2
		goto Z
	}
	i = g
	j = c
	k = 0
	l = e
	n = d
	o = h
	p = d1
	q = t
	r = C
	goto a
Z:
	bD = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = he
	aL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ea = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	hf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = 25
	I = 31
	J = 2
	K = 7
	eb = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ec = Fn581(m, b+64, 15, hf+hg+hh+hi+hj+hk+hl+hm+8, d5<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d5)>>(uint(J)%32))&K|(d4<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d4)>>(uint(J)%32))&K)|(d6<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d6)>>(uint(J)%32))&K)|(d7<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d7)>>(uint(J)%32))&K)|(d8<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d8)>>(uint(J)%32))&K)|(d9<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d9)>>(uint(J)%32))&K)|(ea<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(ea)>>(uint(J)%32))&K)|(eb<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(eb)>>(uint(J)%32))&K))
	a = m.M
	if ec == 0 {
		i = g
		j = c
		k = G
		l = e
		n = d
		o = h
		p = 231
		q = t
		r = C
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		goto ab
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	if eg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto ac
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	if ei != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto ad
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		goto ae
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto af
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto ag
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	aw = ec
	goto ap
}
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, eW, b, eX, aQ, aR, bE, eY, eZ, H, aA, e0, e1, e2, aB, bF int32
	var I, bG, e3, aS, e4, af, bH, aC, e5, e6, e7, bI, bJ, bK, e8, e9 int32
	var fa, bL, v, fb, fc, aT, aU, bM, bN, bO, bP, ag, bQ, O, bR, r int32
	var bS, bT, bU, bV, aD, fd, fe, ff, fg, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, fh, aV, fi, ah, b5, b6, fj, fk, fl, b7, w, fm, fn, aW int32
	var aX, b8, b9, ca, cb, P, ai, cc, cd, c, ce, cf, cg, ch, J, ci int32
	var fo, aY, fp, aj, cj, ck, cl, fq, fr, fs, aZ, ft, a0, ak, cm, cn int32
	var fu, a1, fv, al, co, cp, cq, fw, fx, fy, a2, fz, a3, am, cr, cs int32
	var fA, a4, fB, an, ct, cu, fC, fD, fE, cv, x, fF, fG, a5, a6, cw int32
	var cx, cy, cz, ao, cA, Q, cB, g, cC, cD, cE, cF, cG, fH, fI, cH int32
	var cI, cJ, cK, cL, aE, cM, cN, cO, cP, cQ, fJ, cR, fK, aF, a7, aG int32
	var aH, cS, e, aI, ap, K, y, fL, fM, cT, fN, a8, cU, a9, cV, cW int32
	var ba, bb, cX, cY, fO, fP, fQ, cZ, c0, c1, F, c2, c3, c4, fR, bc int32
	var fS, aq, c5, c6, fT, fU, fV, c7, z, fW, fX, bd, be, c8, c9, da int32
	var db, dc, ar, R, dd, s, de, df, dg, dh, fY, fZ, f0, f1, di, dj int32
	var dk, dl, dm, f2, dn, f3, do, bf, f4, dp, f5, f6, d, dq, f7, bg int32
	var f8, as, dr, ds, f9, ga, gb, dt, A, gc, gd, bh, bi, du, dv, dw int32
	var dx, dy, at, S, dz, t, dA, dB, dC, dD, ge, gf, gg, gh, dE, dF int32
	var dG, dH, dI, dJ, gi, bj, gj, au, dK, dL, gk, gl, gm, dM, B, gn int32
	var gp, bk, bl, dN, dO, dP, dQ, dR, av, T, dS, h, dT, dU, dV, dW int32
	var dX, gq, gr, dY, dZ, d0, aJ, gs, d1, gt, bm, aK, aL, aM, d2, f int32
	var aN, aw, C, L, gu, gv, d3, gw, bn, d4, bo, d5, d6, bp, bq, d7 int32
	var d8, gx, gy, gz, d9, ea, N, eb, ec, ed, ee, gA, br, gB, ax, ef int32
	var eg, gC, gD, gE, eh, D, gF, gG, bs, bt, ei, ej, ek, el, ay, em int32
	var U, en, u, eo, ep, eq, er, es, gH, gI, gJ, gK, et, eu, ev, ew int32
	var gL, ex, gM, ey, gN, ez, gO, gP, aO, eA, eB, eC, eD, bu, bv, V int32
	var G, W, X, Y, Z, eE, eF, bw, bx, by, bz, bA, aa, ab, ac, ad int32
	var ae, eG, eH, bB, bC, eI, eJ, eK, eL, i, j, k, l, eM, n, o int32
	var p, q, eN, eO, eP, eQ, eR, eS, E, aP, eT, eU, eV, az int32
	var gQ int64
	_, _ = e2, e7
	bD = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	eX = m.G1
	gQ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	if l3 == bD {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 85406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 95378
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aC+94797, b)
	a = m.M
c:
	eV = m.G1
	Fn814(m, eV+85383, 210, eV+3294)
	a = m.M
	az = 0
h:
	m.G0 = b + 64
	return az
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		az = E
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eT {
		az = E
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eU
	if eU != 0 {
		az = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	az = E
	goto h
b:
	if q == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		E = n
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		E = n
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	E = n
	goto d
a:
	eM = m.G1
	Fn814(m, eM+85383, l, eM+3294)
	a = m.M
	n = 0
	o = i
	p = j
	q = k
	goto b
K:
	eL = 0
	i = eL
	j = eJ
	k = eL
	l = eK
	goto a
L:
	eJ = eI
	eK = 211
	goto K
M:
	eI = 0
	goto L
p:
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fc = m.G21
	if fb == fc {
		goto aG
	}
	ag = v
	bQ = b + 60
	O = 0
	bR = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	r = Fn811(m, ag, bQ, bR)
	a = m.M
	if O == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	aD = 0
	if r == aD {
		eI = aD
		goto L
	}
	fd = m.G12
	if r == fd {
		goto O
	}
	fe = m.G11
	if r == fe {
		goto O
	}
	ff = m.G5
	if r != ff {
		goto aI
	}
O:
	fg = m.G12
	bY = base.B2i32(r == fg)
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bY == 0 {
		goto aK
	}
	b1 = m.G12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		E = b1
		goto d
	}
	b3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	E = b3
	goto d
aL:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	e8 = m.G15
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bK, e9)
	a = m.M
	if fa == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn817(m, aS)
	a = m.M
	if bL == 0 {
		goto M
	}
	v = bL
	goto p
aN:
	if H == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	bG = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[29])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[30])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aS, e4)
	a = m.M
	if af == 0 {
		goto aL
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		v = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
	v = af
	goto p
I:
	if l2 != 1 {
		goto aF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	I = aB
	goto r
J:
	eY = m.G1
	eZ = Fn915(m, l3, l1+l2<<2, b+56, b+52, l2, aQ, eY+85406)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eZ < 0 {
		goto aN
	}
	if l2 != 0 {
		I = H
		goto r
	}
	if H != 0 {
		I = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 85406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 95378
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aA+94797, b+32)
	a = m.M
	goto c
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	goto J
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
aQ:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ag = aT
	bQ = b + 56
	O = aU
	bR = 2
	goto aH
s:
	eJ = bC
	eK = 213
	goto K
t:
	i = 0
	j = bB
	k = c
	l = 215
	goto a
i:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = ab
	j = ac
	k = ad
	l = ae
	goto a
u:
	aa = e
	ab = F
	ac = 0
	ad = c
	ae = 216
	goto i
R:
	if bw == 0 {
		i = bx
		j = by
		k = bz
		l = bA
		goto a
	}
	aa = bw
	ab = bx
	ac = by
	ad = bz
	ae = bA
	goto i
e:
	eE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bw = V
	bx = Y
	by = Z
	bz = W
	bA = X
	goto R
f:
	dq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[29])))
	bg = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bg, f8)
	a = m.M
	if as == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		A = as
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dr + 1
	A = as
T:
	gc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = m.G21
	if gc == gd {
		goto aT
	}
	dy = b + 60
	at = A
	S = 0
	dz = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	t = Fn811(m, at, dy, dz)
	a = m.M
	if S == 0 {
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto v
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto U
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if t != 0 {
		goto aV
	}
	i = d
	j = 0
	k = c
	l = 218
	goto a
j:
	K = aI
	y = 0
aW:
	if ap != 0 {
		goto aX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = m.G30
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL != fM {
		goto aY
	}
	if cT <= K {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fN+K<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cU < 1073741824 {
		cW = cU
		ba = a8
		goto V
	}
	bb = a8
W:
	c1 = K + 1
	F = bb
aZ:
	if y == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	c4 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[29])))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[30])))
	fS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bc, fS)
	a = m.M
	if aq == 0 {
		goto a0
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		z = aq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c5 + 1
	z = aq
X:
	fW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fX = m.G21
	if fW == fX {
		goto a1
	}
	dc = -2147483647
	ar = z
	R = 0
	dd = b + 60
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	s = Fn811(m, ar, dd, dc)
	a = m.M
	if R == 0 {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	if s == 0 {
		goto u
	}
	fY = m.G12
	if s == fY {
		goto Z
	}
	fZ = m.G11
	if s == fZ {
		goto Z
	}
	f0 = m.G5
	if s != f0 {
		goto a3
	}
Z:
	f1 = m.G12
	dk = base.B2i32(s == f1)
a4:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dk == 0 {
		K = c1
		y = F
		goto aW
	}
	f2 = m.G12
	dn = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dn {
		goto a5
	}
	f3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(f3))) = dn + 1
a5:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 0
	f4 = m.G12
	if do <= 1073741823 {
		goto a6
	}
	n = f4
	o = F
	p = bf
	q = c
	goto b
ab:
	if 1073741823 < a7 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	cS = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = aF
	aI = aG
	ap = aH
	goto j
a7:
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	if cR != 0 {
		goto a8
	}
	V = aE
	G = g
	W = c
	X = cK
	Y = cL
	Z = 0
	goto e
ac:
	cQ = 0
	V = cQ
	G = cM
	W = cN
	X = cO
	Y = cP
	Z = cQ
	goto e
aI:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aJ
	}
	cM = r
	cN = bW
	cO = 211
	cP = 0
	goto ac
aK:
	b4 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[29])))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[32])))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aV, fi)
	a = m.M
	if ah == 0 {
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b5 {
		w = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5 + 1
	w = ah
ad:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G21
	if fm == fn {
		goto ba
	}
	P = 0
	ai = w
	cc = b + 60
	cd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	c = Fn811(m, ai, cc, cd)
	a = m.M
	if P == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	J = 0
	if c == J {
		bC = J
		goto s
	}
	ci = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[29])))
	aY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[33])))
	fp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fo, aY, fp)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj < 1073741824 {
		goto bd
	}
	if c != aj {
		goto z
	}
g:
	cs = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[29])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	fB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a4, fB)
	a = m.M
	if an == 0 {
		goto be
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		x = an
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ct + 1
	x = an
af:
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fG = m.G21
	if fF == fG {
		goto bf
	}
	ao = x
	cA = b + 60
	Q = 0
	cB = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	g = Fn811(m, ao, cA, cB)
	a = m.M
	if Q == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	if g != 0 {
		goto bh
	}
	bB = 0
	goto t
a9:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bi
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, b6, fk)
	a = m.M
	if fl == 0 {
		bC = aD
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	b7 = Fn817(m, aV)
	a = m.M
	if b7 == 0 {
		bC = aD
		goto s
	}
	w = b7
	goto ad
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
bj:
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 + 1
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = aX
	ai = aW
	cc = b + 56
	cd = 2
	goto bb
l:
	i = 0
	j = J
	k = c
	l = 214
	goto a
z:
	cn = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[29])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[35])))
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a1, fv)
	a = m.M
	if al == 0 {
		goto bl
	}
	co = *(*int32)(unsafe.Add(a, uint32(al)))
	if co < 1073741824 {
		goto bm
	}
	if c == al {
		goto g
	}
	d = 0
	goto f
ai:
	if 1073741823 < a0 {
		goto aj
	}
	cm = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	if c == ak {
		goto g
	}
	goto z
bc:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bn
	}
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cl, fr)
	a = m.M
	if fs == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aZ = Fn817(m, aY)
	a = m.M
	if aZ == 0 {
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = ft
	ak = aZ
	goto ai
bd:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	a0 = ck
	ak = aj
	goto ai
aj:
	if c == ak {
		goto g
	}
	goto z
ak:
	if 1073741823 < a3 {
		goto al
	}
	cr = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	if c == am {
		goto g
	}
	d = 0
	goto f
bl:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bo
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cq, fx)
	a = m.M
	if fy == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	a2 = Fn817(m, a1)
	a = m.M
	if a2 == 0 {
		goto l
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = fz
	am = a2
	goto ak
bm:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cp
	a3 = cp
	am = al
	goto ak
al:
	if c == am {
		goto g
	}
	d = 0
	goto f
be:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bp
	}
	fC = m.G15
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cu, fD)
	a = m.M
	if fE == 0 {
		bB = J
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cv = Fn817(m, a4)
	a = m.M
	if cv == 0 {
		bB = J
		goto t
	}
	x = cv
	goto af
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cx + 1
br:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto am
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ao = a5
	cA = b + 56
	Q = a6
	cB = 2
	goto bg
bh:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fH = m.G30
	if cG == fH {
		goto bs
	}
	fI = m.G31
	if cG != fI {
		goto bt
	}
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto bu
	}
	e = g
	aI = 0
	ap = 0
	goto j
bt:
	cK = 215
	cL = 0
	aE = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aE != 0 {
		goto a7
	}
	cM = g
	cN = c
	cO = cK
	cP = cL
	goto ac
bu:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cJ = 0
	aF = g
	a7 = cI
	aG = cJ
	aH = cJ
	goto ab
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = aE
	a7 = fK
	aG = -1
	aH = cR
	goto ab
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		d = y
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		d = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = y
	goto f
aX:
	cX = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cX != 0 {
		c1 = K
		F = cX
		goto aZ
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto k
	}
	fO = m.G25
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn838(m, cY, fP)
	a = m.M
	if fQ != 0 {
		goto bv
	}
	aa = e
	ab = y
	ac = 0
	ad = c
	ae = 215
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cW + 1
	bb = ba
	goto W
aY:
	if cT <= K {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16+K<<2)))
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		bb = a9
		goto W
	}
	cW = cV
	ba = a9
	goto V
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a0:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bw
	}
	fT = m.G15
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c6, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c7 = Fn817(m, bc)
	a = m.M
	if c7 == 0 {
		goto u
	}
	z = c7
	goto X
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	dc = 2
	ar = bd
	R = be
	dd = b + 56
	goto a2
a3:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if di <= dj {
		dk = dj
		goto a4
	}
	V = e
	G = s
	W = c
	X = 216
	Y = F
	Z = di
	goto e
a6:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	f5 = m.G12
	if dp != 0 {
		n = f5
		o = F
		p = bf
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f6 = m.G12
	n = f6
	o = F
	p = bf
	q = c
	goto b
aS:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ao
	}
	f9 = m.G15
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, ds, ga)
	a = m.M
	if gb != 0 {
		goto bz
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
ao:
	dt = Fn817(m, bg)
	a = m.M
	if dt != 0 {
		A = dt
		goto T
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = du + 1
bA:
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dv + 1
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	dy = b + 56
	at = bh
	S = bi
	dz = 2
	goto aU
aV:
	ge = m.G12
	if t == ge {
		goto aq
	}
	gf = m.G11
	if t == gf {
		goto aq
	}
	gg = m.G5
	if t != gg {
		goto bC
	}
aq:
	gh = m.G12
	dG = base.B2i32(t == gh)
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if dG != 0 {
		goto bE
	}
	aO = 0
B:
	eA = m.G11
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < eB {
		eD = eA
		goto bF
	}
	eC = m.G11
	*(*int32)(unsafe.Add(a, uint32(eC))) = eB + 1
	eD = eC
bF:
	n = eD
	o = d
	p = aO
	q = c
	goto b
bC:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bD
	}
	bw = t
	bx = d
	by = dE
	bz = c
	bA = 218
	goto R
C:
	i = d
	j = 0
	k = c
	l = 219
	goto a
D:
	V = bu
	G = f
	W = c
	X = bv
	Y = d
	Z = N
	goto e
as:
	bu = 0
	bv = 220
	goto D
bE:
	dJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[29])))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bj, gj)
	a = m.M
	if au == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		B = au
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	B = au
at:
	gn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G21
	if gn == gp {
		goto bH
	}
	dR = b + 60
	av = B
	T = 0
	dS = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	h = Fn811(m, av, dR, dS)
	a = m.M
	if T == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto au
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	if h == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gq = m.G30
	if dX == gq {
		goto bJ
	}
	gr = m.G31
	if dX != gr {
		goto bK
	}
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if dY <= 1073741823 {
		goto bL
	}
	f = h
	aN = 0
	aw = 0
F:
	C = 0
	L = aN
bM:
	if aw != 0 {
		goto bN
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G30
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto bO
	}
	if d3 <= L {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(gw+L<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if d4 < 1073741824 {
		d6 = d4
		bp = bn
		goto av
	}
	bq = bn
aw:
	N = bq
	eb = L + 1
bP:
	if C == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ee = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[29])))
	br = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36])))
	gB = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gA, br, gB)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		D = ax
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	D = ax
ax:
	gF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gG = m.G21
	if gF == gG {
		goto bR
	}
	ay = D
	em = -2147483647
	U = 0
	en = b + 60
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	u = Fn811(m, ay, en, em)
	a = m.M
	if U == 0 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	eq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eq {
		goto ay
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = er
	if er != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	es = 220
	if u != 0 {
		goto bT
	}
	bu = 0
	bv = es
	goto D
bG:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bU
	}
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dL, gl)
	a = m.M
	if gm == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dM = Fn817(m, bj)
	a = m.M
	if dM == 0 {
		goto C
	}
	B = dM
	goto at
bH:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
bV:
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dO + 1
bW:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	dR = b + 56
	av = bk
	T = bl
	dS = 2
	goto bI
aA:
	if 1073741823 < bm {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	d2 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = aK
	aN = aL
	aw = aM
	goto F
bK:
	aJ = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aJ != 0 {
		goto bX
	}
	aa = h
	ab = d
	ac = 0
	ad = c
	ae = 219
	goto i
bL:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	d0 = 0
	bm = dZ
	aK = h
	aL = d0
	aM = d0
	goto aA
bX:
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if d1 == 0 {
		V = h
		G = aJ
		W = c
		X = 219
		Y = d
		Z = 0
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = gt
	aK = aJ
	aL = -1
	aM = d1
	goto aA
bY:
	gL = m.G12
	ex = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < ex {
		goto bZ
	}
	gM = m.G12
	*(*int32)(unsafe.Add(a, uint32(gM))) = ex + 1
bZ:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	gN = m.G12
	if 1073741823 < ey {
		n = gN
		o = d
		p = N
		q = c
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	gO = m.G12
	if ez != 0 {
		n = gO
		o = d
		p = N
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	gP = m.G12
	n = gP
	o = d
	p = N
	q = c
	goto b
m:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		aO = C
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		aO = C
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aO = C
	goto B
bN:
	d7 = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if d7 != 0 {
		N = d7
		eb = L
		goto bP
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto m
	}
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn838(m, d8, gy)
	a = m.M
	if gz != 0 {
		goto b0
	}
	V = 0
	G = f
	W = c
	X = 219
	Y = d
	Z = C
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(bp))) = d6 + 1
	bq = bp
	goto aw
bO:
	if d3 <= L {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+L<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d5 {
		bq = bo
		goto aw
	}
	d6 = d5
	bp = bo
	goto av
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bQ:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto b1
	}
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, eg, gD)
	a = m.M
	if gE == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eh = Fn817(m, br)
	a = m.M
	if eh == 0 {
		goto as
	}
	D = eh
	goto ax
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ei + 1
b2:
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ej {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej + 1
b3:
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ay = bs
	em = 2
	U = bt
	en = b + 56
	goto bS
bT:
	gH = m.G12
	if u == gH {
		goto aC
	}
	gI = m.G11
	if u == gI {
		goto aC
	}
	gJ = m.G5
	if u != gJ {
		goto b4
	}
aC:
	gK = m.G12
	eu = base.B2i32(u == gK)
b5:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	if eu == 0 {
		C = N
		L = eb
		goto bM
	}
	goto bY
b4:
	et = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if et < 0 {
		bu = u
		bv = es
		goto D
	}
	eu = et
	goto b5
}
func Fn1126(m *base.Module, l0 int32) int32 {
	a := m.M
	var fd, b, fe, cc, ff, fg, fh, cd, ce, aI, bn, cf, cg, ch, ci, cj int32
	var ck, bo, fi, fj, fk, fl, bp, cl, bq, cm, fm, cn, br, fn, co, fo int32
	var cp, cq, cr, cs, ct, cu, cv, bs, o, ai, cw, cx, bt, fp, fq, T int32
	var aJ, C, fr, fs, cy, cz, ft, cA, cB, bu, aj, fu, fv, bv, aK, bw int32
	var bx, aL, aM, by, aN, bz, bA, fw, fx, cC, cD, aO, fy, aP, cE, cF int32
	var fz, cG, cH, fA, cI, aQ, bB, bC, cJ, cK, bD, fB, fC, fD, cL, fE int32
	var cM, ak, cN, cO, cP, cQ, fF, fG, cR, fH, fI, fJ, fK, bE, fL, fM int32
	var fN, fO, bF, fP, fQ, cS, fR, fS, y, bG, fT, fU, fV, cT, fW, cU int32
	var fX, D, cV, fY, cW, U, cX, fZ, f0, f1, cY, cZ, c0, c1, c2, f2 int32
	var bH, f3, E, c3, f4, c4, V, c5, f5, f6, f7, c6, c7, c8, c9, aR int32
	var f8, f9, da, ga, i, aS, db, dc, dd, z, de, W, df, gb, gc, gd int32
	var dg, dh, X, di, ge, gf, gg, dj, dk, Y, dl, gh, gi, gj, dm, dn int32
	var Z, do, gk, gl, gm, dp, dq, dr, ds, dt, gn, bI, gp, F, du, gq int32
	var dv, aa, dw, gr, gs, gt, dx, dy, dz, dA, gu, gv, ab, bJ, dB, f int32
	var dC, dD, dE, e, al, dF, dG, g, am, bK, gw, gx, gy, gz, j, bL int32
	var dH, gA, gB, h, bM, dI, gC, gD, dJ, dK, k, bN, dL, dM, gE, gF int32
	var gG, dN, dO, gH, gI, gJ, dP, dQ, gK, gL, gM, gN, gO, gP, dR, gQ int32
	var gR, dS, dT, dU, dV, bO, gS, gT, l, dW, gU, ac, gV, gW, A, dX int32
	var gX, gY, ad, gZ, aT, dY, g0, G, dZ, an, d0, d1, d2, d3, d4, ao int32
	var d5, d6, d7, d8, bP, ae, d9, ea, eb, ec, g1, g2, g3, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bQ, g4, g5, af, g6, g7, ap int32
	var ep, ag, eq, er, es, et, eu, ev, g8, g9, ha, ew, ex, x, ey, bR int32
	var ez, hb, hc, hd, bS, eA, he, hf, hg, aU, hh, hi, hj, hk, B, hl int32
	var aq, eB, eC, hm, hn, ho, eD, eE, ah, eF, eG, hp, hq, hr, eH, eI int32
	var bT, bU, bV, bW, aV, aW, aX, aY, ar, as, bX, bY, bZ, eJ, aZ, H int32
	var I, J, K, at, L, N, eK, eL, eM, au, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, p, q, n, r, s, t, u, v, w, eN, eO, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, eP, eQ, av, aw, ax, ay, az, aA, aB, a8, a9 int32
	var ba, bb, bc, bd, be, eR, eS, aC, aD, aE, aF, aG, aH, bf, bg, bh int32
	var bi, bj, bk, eT, eU, O, P, Q, R, S, eV, eW, eX, eY, eZ, e0 int32
	var bl, e1, e2, e3, hs, ht, hu, b8, b9, e4, e5, e6, e7, c, d, hv int32
	var e8, hw, hx, ca, e9, bm, hy, fa, fb, hz, hA, hB, hC, hD, hE, fc int32
	var cb int32
	var hF int64
	_, _, _ = fm, gU, hl
	fd = m.G0
	b = fd - 256
	m.G0 = b
	fe = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[37])))
	if cc == 0 {
		goto ai
	}
	if cc != l0 {
		goto aj
	}
	cb = 0
s:
	m.G0 = b + 256
	return cb
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
ak:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37]))) = l0
	aI = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[38]))) = aI
	bn = 0
	if aI != 0 {
		goto al
	}
	c = bn
	d = 1
a:
	hv = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[37])))
	if e8 == 0 {
		goto am
	}
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[38])))
	if c^1|base.B2i32(hx == 0) != 0 {
		bm = e8
		goto an
	}
	ca = m.G1
	Fn1140(m, ca+15455, d, ca+1498)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	if e9 == 0 {
		goto c
	}
	bm = e9
an:
	hy = m.G1
	*(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[37]))) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fa {
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fb
	if fb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
c:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[37])))
	if hE != 0 {
		goto ao
	}
	fc = -1
ap:
	cb = fc
	goto s
aj:
	ff = m.G1
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetString(m, fh, ff+88495)
	a = m.M
	cb = -1
	goto s
al:
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
aq:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[39]))) = ch
	if ch == 0 {
		c = bn
		d = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40]))) = cj
	if cj == 0 {
		c = bn
		d = 1
		goto a
	}
	ck = 0
	bo = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
	fj = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	fk = m.Env.PyObject_SetAttrString(m, fi, bo+76223, fj)
	a = m.M
	if !(ck <= fk) {
		c = ck
		d = 1
		goto a
	}
	fl = m.G7
	bp = *(*int32)(unsafe.Add(a, uint32(fl)))
	if bp&-65536 == 51314688 {
		goto ar
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bp) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bp)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq + 15460
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq + 49329
	cm = b + 48
	fm = m.Env.PyOS_snprintf(m, cm, int32(200), bq+66380, b+cl)
	a = m.M
	cn = 1
	br = 0
	fn = m.Env.PyErr_WarnEx(m, br, cm, cn)
	a = m.M
	if fn < br {
		c = br
		d = cn
		goto a
	}
ar:
	co = 0
	fo = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[41]))) = cp
	if cp == 0 {
		c = co
		d = 1
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+95378, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[42]))) = cs
	if cs == 0 {
		c = cq
		d = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+95378, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43]))) = cv
	if cv == 0 {
		c = ct
		d = 1
		goto a
	}
	bs = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bs, int32(875))
	a = m.M
	if o == bs {
		c = bs
		d = 1
		goto a
	}
	ai = o + 16
	cw = 0
	cx = cw
	bt = cw
as:
	fp = m.G1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+125744+bt))))
	T = cx
	aJ = fq | 65280
	C = bt + 1
at:
	if aJ&1 == 0 {
		goto au
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+125744+C))))
	*(*uint8)(unsafe.Add(a, uint32(ai+T))) = uint8(fs)
	cy = 1
	aL = T + cy
	aM = C + cy
av:
	if 875 <= uint32(aL) {
		goto aw
	}
	if aJ&512 == 0 {
		cx = aL
		bt = aM
		goto as
	}
	T = aL
	aJ = int32(uint32(aJ) >> 1)
	C = aM
	goto at
aw:
	if aM != 613 {
		goto ax
	}
	by = 0
	aN = by
	bz = by
	bA = by
ay:
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+125520+aN))))
	cC = fx & 127
	cD = 0
	aO = m.Env.PyUnicode_DecodeUTF8(m, ai+bz, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	if aO == cD {
		aP = aO
		goto t
	}
	if uint32(bA) < 8 {
		aP = aO
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = fy
t:
	if aP != 0 {
		goto az
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	c = 0
	d = 1
	goto a
au:
	cz = C + 2
	ft = m.G1
	cA = ft + 125744 + C
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bu = cB & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aA
	}
	bv = cz
	aK = aj
	bw = bu
u:
	bx = aK + 3
	if bx == 0 {
		goto aB
	}
	base.MemoryCopy(m, ai+T, ai+(T-(bw+aK))+-3, bx)
aB:
	aL = bx + T
	aM = bv
	goto av
aA:
	if !(base.I32_extend8_s(aj) < 0) {
		bv = cz
		aK = aj & 31
		bw = aj<<2&384 + bu
		goto u
	}
	fu = m.G1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+125744+C+2))))
	bv = C + 3
	aK = fv
	bw = aj<<7&16256 + bu
	goto u
v:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = e6
	d = e7
	goto a
ax:
	hs = m.G1
	ht = m.G6
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+64509)
	a = m.M
	b8 = 0
	b9 = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e4 {
		c = b8
		d = b9
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e5
	if e5 != 0 {
		c = b8
		d = b9
		goto a
	}
	e6 = b8
	e7 = b9
	goto v
aC:
	fA = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, ai+cG, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[44]))) = cI
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI != 0 {
		goto aD
	}
	bB = 0
	bC = 1
	if 1073741823 < aQ {
		c = bB
		d = bC
		goto a
	}
	cJ = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ == 0 {
		e6 = bB
		e7 = bC
		goto v
	}
	c = bB
	d = bC
	goto a
az:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(fz+821892+aN+92))) = aP
	cG = bz + cC
	cH = bA + 1
	if cH != 54 {
		aN = aN + 4
		bz = cG
		bA = cH
		goto ay
	}
	goto aC
aD:
	if 1073741823 < aQ {
		goto w
	}
	cK = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bD = 92
aE:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB+821892+bD)))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		goto l
	}
	cL = bD + 4
	if cL != 312 {
		bD = cL
		goto aE
	}
	fE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	cM = 1
	ak = m.Env.PyTuple_Pack(m, cM, b)
	a = m.M
	if ak == 0 {
		goto aF
	}
	cN = m.G1
	cO = Fn1127(m, 0, cN+646608, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[45]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		cR = cO
		goto aG
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[45])))
	cR = fG
aG:
	if cR != 0 {
		goto aI
	}
aF:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		c = 1
		d = cM
		goto a
	}
aI:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI != 0 {
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[46])))
	if fK == 0 {
		goto aJ
	}
	bE = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	fM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[47])))
	fN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[48])))
	fO = m.Env.PyObject_SetAttr(m, fL, fM, fN)
	a = m.M
	if fO < 0 {
		goto d
	}
aJ:
	bF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bF == 0 {
		goto d
	}
	fP = m.G1
	fQ = m.Env.PyDict_GetItemString(m, bF, fP+15460)
	a = m.M
	if fQ != 0 {
		goto aK
	}
	cS = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[37])))
	fS = m.Env.PyDict_SetItemString(m, bF, cS+15460, fR)
	a = m.M
	if fS < 0 {
		goto d
	}
aK:
	y = m.G1
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52]))) = y + 822192
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))) = y + 822156
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))) = y + 822132
	fT = Fn1128(m)
	a = m.M
	if fT < 0 {
		goto d
	}
	fU = Fn1129(m)
	a = m.M
	if fU < 0 {
		goto d
	}
	fV = Fn1130(m)
	a = m.M
	if fV < 0 {
		goto d
	}
	cT = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	cU = 1
	fX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[56])))
	D = Fn1131(m, fX, b+48, cU)
	a = m.M
	if D != 0 {
		goto aL
	}
	c = 1
	d = cU
	goto a
d:
	e3 = 1
	c = e3
	d = e3
	goto a
aL:
	cV = 1
	fY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[55])))
	U = Fn1132(m, D, cW)
	a = m.M
	if U == 0 {
		L = cV
		N = D
		goto e
	}
	cX = 0
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[38])))
	f1 = m.Env.PyDict_SetItem(m, f0, cW, U)
	a = m.M
	if f1 < cX {
		H = cV
		I = D
		J = cX
		K = U
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c2 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2
	bH = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	E = Fn1131(m, f3, b+48, bH)
	a = m.M
	if E != 0 {
		goto aM
	}
	c = bH
	d = 3
	goto a
h:
	if O == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eX {
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eY
	if eY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eZ {
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e0
	if e0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	bl = 1
	if R == 0 {
		c = bl
		d = P
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e1 {
		c = bl
		d = P
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e2
	if e2 != 0 {
		c = bl
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = bl
	d = P
	goto a
z:
	eT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eT {
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eU
	if eU != 0 {
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	O = bf
	P = bg
	Q = bh
	R = bi
	S = bj
	goto h
i:
	if aH == 0 {
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		goto h
	}
	bf = aC
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	goto z
A:
	eR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eR {
		aC = a8
		aD = a9
		aE = ba
		aF = bb
		aG = bc
		aH = be
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eS
	if eS != 0 {
		aC = a8
		aD = a9
		aE = ba
		aF = bb
		aG = bc
		aH = be
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aC = a8
	aD = a9
	aE = ba
	aF = bb
	aG = bc
	aH = be
	goto i
j:
	if aA == 0 {
		aC = av
		aD = aw
		aE = ax
		aF = ay
		aG = az
		aH = aB
		goto i
	}
	a8 = av
	a9 = aw
	ba = ax
	bb = ay
	bc = az
	bd = aA
	be = aB
	goto A
B:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eP {
		av = a0
		aw = a1
		ax = a2
		ay = a3
		az = a4
		aA = a6
		aB = a7
		goto j
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eQ
	if eQ != 0 {
		av = a0
		aw = a1
		ax = a2
		ay = a3
		az = a4
		aA = a6
		aB = a7
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	av = a0
	aw = a1
	ax = a2
	ay = a3
	az = a4
	aA = a6
	aB = a7
	goto j
b:
	eN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if u == 0 {
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = v
		aB = w
		goto j
	}
	a0 = p
	a1 = q
	a2 = r
	a3 = s
	a4 = t
	a5 = u
	a6 = v
	a7 = w
	goto B
p:
	p = b0
	q = b1
	n = b2
	r = b3
	s = b4
	t = b5
	u = 0
	v = b6
	w = b7
	goto b
D:
	au = 0
	b0 = au
	b1 = eK
	b2 = eL
	b3 = au
	b4 = eM
	b5 = au
	b6 = au
	b7 = au
	goto p
e:
	eK = L
	eL = N
	eM = 0
	goto D
f:
	at = 0
	p = at
	q = H
	n = I
	r = at
	s = J
	t = at
	u = K
	v = at
	w = at
	goto b
aM:
	c3 = 3
	f4 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[57])))
	V = Fn1132(m, E, c4)
	a = m.M
	if V == 0 {
		L = c3
		N = E
		goto e
	}
	c5 = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[38])))
	f7 = m.Env.PyDict_SetItem(m, f6, c4, V)
	a = m.M
	if f7 < c5 {
		H = c3
		I = E
		J = c5
		K = V
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	aR = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f8
	hF = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = hF
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f9
	da = 4
	ga = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	i = Fn1131(m, ga, b+48, da)
	a = m.M
	if i == 0 {
		c = bH
		d = da
		goto a
	}
	aS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[61])))
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[63])))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	z = 4
	de = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	W = Fn1132(m, i, de)
	a = m.M
	if W == 0 {
		L = z
		N = i
		goto e
	}
	df = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[38])))
	gd = m.Env.PyDict_SetItem(m, gc, de, W)
	a = m.M
	if gd < df {
		H = z
		I = i
		J = df
		K = W
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto G
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	X = Fn1132(m, i, dd)
	a = m.M
	if X == 0 {
		L = z
		N = i
		goto e
	}
	di = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[38])))
	gg = m.Env.PyDict_SetItem(m, gf, dd, X)
	a = m.M
	if gg < di {
		H = z
		I = i
		J = di
		K = X
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn1132(m, i, dc)
	a = m.M
	if Y == 0 {
		L = z
		N = i
		goto e
	}
	dl = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[38])))
	gj = m.Env.PyDict_SetItem(m, gi, dc, Y)
	a = m.M
	if gj < dl {
		H = z
		I = i
		J = dl
		K = Y
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	Z = Fn1132(m, i, db)
	a = m.M
	if Z == 0 {
		L = z
		N = i
		goto e
	}
	do = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[38])))
	gm = m.Env.PyDict_SetItem(m, gl, db, Z)
	a = m.M
	if gm < do {
		H = z
		I = i
		J = do
		K = Z
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto K
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	dt = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gn
	bI = 1
	gp = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[65])))
	F = Fn1131(m, gp, b+48, bI)
	a = m.M
	if F == 0 {
		c = bI
		d = 5
		goto a
	}
	du = 5
	gq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[64])))
	aa = Fn1132(m, F, dv)
	a = m.M
	if aa == 0 {
		L = du
		N = F
		goto e
	}
	dw = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[38])))
	gt = m.Env.PyDict_SetItem(m, gs, dv, aa)
	a = m.M
	if gt < dw {
		H = du
		I = F
		J = dw
		K = aa
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[64])))
	ab = Fn1133(m, gv)
	a = m.M
	if ab == 0 {
		c = bI
		d = 9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bJ = 0
	dB = 9
	f = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if f == bJ {
		eK = dB
		eL = ab
		eM = bJ
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto N
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dE + 1
aN:
	e = Fn1134(m, f)
	a = m.M
	if e == 0 {
		al = 0
		p = al
		q = dB
		n = f
		r = al
		s = bJ
		t = al
		u = f
		v = al
		w = al
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		am = 0
		a0 = am
		a1 = 9
		a2 = am
		a3 = am
		a4 = am
		a5 = f
		a6 = e
		a7 = am
		goto B
	}
	bK = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[66])))
	gy = m.G11
	gz = m.Env.PyDict_SetItem(m, g, gx, gy)
	a = m.M
	if gz < bK {
		goto P
	}
	j = Fn1135(m, e, g)
	a = m.M
	if j == 0 {
		goto P
	}
	bL = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	gA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68])))
	gB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[69])))
	h = Fn1136(m, j, e, dH, dH, g, gA, gB)
	a = m.M
	if h != 0 {
		goto aO
	}
	bM = 0
	p = bM
	q = 9
	n = g
	r = bM
	s = bK
	t = bM
	u = f
	v = e
	w = j
	goto b
P:
	aZ = 0
	p = aZ
	q = 9
	n = g
	r = aZ
	s = bK
	t = aZ
	u = f
	v = e
	w = aZ
	goto b
aO:
	if e == f {
		goto aP
	}
	dI = 0
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, h, gC+76538, f)
	a = m.M
	if gD < dI {
		ar = dI
		as = f
		goto g
	}
aP:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto Q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aQ
	}
	bN = 0
	b0 = h
	b1 = 9
	b2 = g
	b3 = bN
	b4 = bN
	b5 = bN
	b6 = e
	b7 = j
	goto p
q:
	eJ = 0
	p = h
	q = bX
	n = g
	r = eJ
	s = bY
	t = eJ
	u = bZ
	v = e
	w = j
	goto b
g:
	bX = 9
	bY = ar
	bZ = as
	goto q
aQ:
	dL = 0
	dM = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[70])))
	gF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[71])))
	gG = m.Env.PyDict_SetItem(m, k, gE, gF)
	a = m.M
	if gG < dL {
		ar = dL
		as = k
		goto g
	}
	dN = 0
	dO = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[72])))
	gI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[73])))
	gJ = m.Env.PyDict_SetItem(m, k, gH, gI)
	a = m.M
	if gJ < dN {
		ar = dN
		as = k
		goto g
	}
	dP = 0
	dQ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[74])))
	gL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[75])))
	gM = m.Env.PyDict_SetItem(m, k, gK, gL)
	a = m.M
	if gM < dP {
		ar = dP
		as = k
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gO = m.G9
	gP = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[76])))
	if gN != gO {
		goto aR
	}
	gQ = m.Env.PyDict_SetItem(m, h, dR, k)
	a = m.M
	dS = gQ
aS:
	dT = 0
	if dS < dT {
		ar = dT
		as = k
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bO = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[67])))
	l = Fn1137(m, j, gT, e, h, g)
	a = m.M
	if l != 0 {
		goto aT
	}
	dW = 0
	b0 = h
	b1 = 9
	b2 = g
	b3 = dW
	b4 = dW
	b5 = bO
	b6 = e
	b7 = j
	goto p
aR:
	gR = m.Env.PyObject_SetItem(m, h, dR, k)
	a = m.M
	dS = gR
	goto aS
aT:
	gU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	ac = 8
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[61])))
	A = Fn1133(m, gW)
	a = m.M
	if A == 0 {
		dX = 0
		p = h
		q = ac
		n = g
		r = dX
		s = dX
		t = bO
		u = l
		v = e
		w = j
		goto b
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[59])))
	ad = Fn1133(m, gY)
	a = m.M
	if ad == 0 {
		p = h
		q = ac
		n = g
		r = A
		s = 0
		t = bO
		u = l
		v = e
		w = j
		goto b
	}
	gZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gZ
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	dY = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	G = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[78])))
	if G == aT {
		p = h
		q = ac
		n = g
		r = A
		s = ad
		t = aT
		u = l
		v = e
		w = j
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ + 1
aU:
	an = m.Env.PyObject_Vectorcall(m, ad, b+52, int32(-2147483648), G)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	if an == 0 {
		p = h
		q = ac
		n = g
		r = A
		s = 0
		t = aT
		u = l
		v = e
		w = j
		goto b
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = Fn1138(m, A, b+52, -2147483647, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if ao == 0 {
		bX = ac
		bY = 0
		bZ = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	ae = Fn1138(m, ao, b+52, -2147483647, bP)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		goto W
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if ae == 0 {
		bX = ac
		bY = bP
		bZ = l
		goto q
	}
	eb = 0
	ec = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[38])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[67])))
	g3 = m.Env.PyDict_SetItem(m, g1, g2, ae)
	a = m.M
	if !(eb <= g3) {
		p = h
		q = 9
		n = g
		r = 0
		s = eb
		t = ae
		u = l
		v = e
		w = j
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto Y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto aa
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < en {
		goto ac
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eo
	if eo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	bQ = 1
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[63])))
	af = Fn1133(m, g5)
	a = m.M
	if af == 0 {
		c = bQ
		d = 23
		goto a
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[67])))
	ap = Fn1133(m, g7)
	a = m.M
	if ap != 0 {
		goto aV
	}
	bT = 0
	bU = 23
	bV = af
ad:
	bW = 0
	bf = bT
	bg = bU
	bh = bW
	bi = bW
	bj = bW
	bk = bV
	goto z
k:
	aY = 0
	a8 = aY
	a9 = aV
	ba = aY
	bb = aW
	bc = aY
	bd = aX
	be = aY
	goto A
aV:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	ag = Fn1138(m, af, b+52, -2147483647, ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eq {
		goto ae
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = er
	if er != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	es = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < es {
		goto af
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = et
	if et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	if ag == 0 {
		c = bQ
		d = 23
		goto a
	}
	eu = 0
	ev = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[38])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[79])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, ag)
	a = m.M
	if !(eu <= ha) {
		aV = 23
		aW = eu
		aX = ag
		goto k
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ew {
		goto ag
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ex
	if ex != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bQ
		d = 26
		goto a
	}
	ey = 0
	bR = 26
	ez = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	hc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[81])))
	hd = m.Env.PyDict_SetItem(m, x, hb, hc)
	a = m.M
	if hd < ey {
		aV = bR
		aW = ey
		aX = x
		goto k
	}
	bS = 0
	eA = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[82])))
	hf = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[67])))
	hg = m.Env.PyDict_SetItem(m, x, he, hf)
	a = m.M
	if hg < bS {
		aV = bR
		aW = bS
		aX = x
		goto k
	}
	aU = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[83])))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[68])))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[38])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[84])))
	B = Fn1139(m, hh, hi, hj, hk)
	a = m.M
	if B == 0 {
		aV = bR
		aW = bS
		aX = x
		goto k
	}
	hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	if aq == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	eB = 0
	eC = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[38])))
	hn = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[83])))
	ho = m.Env.PyDict_SetItem(m, hm, hn, B)
	a = m.M
	if !(eB <= ho) {
		bT = eB
		bU = 26
		bV = B
		goto ad
	}
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto ah
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	eF = 0
	eG = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[38])))
	hq = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[85])))
	hr = m.Env.PyDict_SetItem(m, hp, hq, ah)
	a = m.M
	if !(eF <= hr) {
		bT = eF
		bU = 1
		bV = ah
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eH {
		goto c
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eI
	if eI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
am:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	hA = m.G1
	hB = m.G3
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+15455)
	a = m.M
	goto c
ao:
	fc = 0
	goto ap
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, fp, b, fq, bm, bn, bX, fr, fs, I, aF, ft, fu, fv, aG, bY int32
	var e, bZ, aH, b0, fw, b1, b2, ab, fx, aI, fy, fz, fA, b3, b4, fB int32
	var b5, b6, b7, b8, b9, ca, c, fC, fD, fE, fF, cb, cc, cd, ce, cf int32
	var d, cg, fG, fH, ch, ci, cj, ck, cl, aJ, fI, cm, bo, f, aK, bp int32
	var x, k, fJ, fK, cn, fL, bq, co, br, cp, cq, bs, bt, cr, cs, fM int32
	var fN, fO, ct, cu, cv, cw, cx, bu, cy, cz, cA, cB, cC, cD, fP, bv int32
	var fQ, ac, cE, cF, fR, fS, fT, cG, y, fU, fV, ad, ae, cH, cI, bw int32
	var bx, cJ, cK, J, E, aL, aM, fW, cL, p, cM, cN, cO, cP, fX, fY int32
	var fZ, f0, cQ, cR, cS, cT, cU, cV, cW, cX, f1, f2, f3, f4, f5, f6 int32
	var f7, q, cY, aN, cZ, f8, c0, c1, T, f9, ga, c2, c3, c4, c5, F int32
	var c6, c7, gb, af, gc, gd, ge, gf, gg, r, c8, c9, da, db, gh, gi int32
	var by, ag, aO, dc, bz, dd, de, bA, gj, gk, s, df, dg, dh, gl, gm int32
	var gn, gp, di, dj, dk, dl, dm, dn, do, dp, gq, dq, bB, gr, dr, gs int32
	var gt, K, gu, gv, gw, gx, ds, gy, gz, dt, t, du, dv, gA, gB, gC int32
	var gD, dw, dx, dy, dz, dA, dB, dC, dD, gE, dE, bC, gF, dF, gG, gH int32
	var z, dG, gI, bD, gJ, ah, dH, dI, gK, gL, gM, dJ, A, gN, dK, gO int32
	var dL, gP, gQ, L, dM, dN, dO, dP, dQ, dR, dS, dT, dU, gR, bE, gS int32
	var ai, dV, dW, gT, gU, gV, dX, n, gW, dY, bF, gX, dZ, gY, gZ, B int32
	var bG, aP, g0, d0, g1, d1, g2, g3, N, d2, d3, d4, d5, g4, bH, g5 int32
	var aj, d6, d7, g6, g7, g8, d8, U, g9, ha, ak, al, d9, ea, bI, bJ int32
	var eb, ec, G, aQ, O, aR, ed, u, ee, ef, eg, eh, ei, ej, ek, el int32
	var hb, hc, hd, he, em, en, eo, ep, eq, er, hf, hg, H, hh, hi, am int32
	var an, es, et, bK, bL, eu, ev, P, ao, aS, aT, hj, v, ew, ex, hk int32
	var hl, hm, hn, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, bM, bN, bO, ap, aq, ar, eO, eP, eQ, l, eR, aU, C int32
	var eS, eT, ho, eU, hp, eV, hq, hr, Q, hs, eW, eX, as, at, bP, bQ int32
	var eY, eZ, V, W, X, Y, Z, au, bR, bS, bT, bU, e0, e1, e2, e3 int32
	var e4, e5, aV, aW, aa, aX, aY, aZ, a0, e6, e7, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, e8, e9, av, aw, ax, ay, az, bd, be int32
	var bf, bg, bh, fa, fb, R, aA, S, aB, bi, aC, fc, fd, fe, ff, fg int32
	var bV, g, h, i, j, fh, fi, bj, bk, fj, w, o, D, fk, fl, bl int32
	var fm, fn, aD, aE int32
	var ht, fo int64
	_, _, _, _, _, _ = fv, fx, fA, f5, f9, gk
	bW = 0
	fp = m.G0
	b = fp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	fq = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ht
	if l3 == bW {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto d
	}
	if bm == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 23564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 95378
	fy = m.G10
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aI+94797, b+16)
	a = m.M
d:
	ca = m.G1
	Fn1806(m, ca+23537, 1185, ca+2056)
	a = m.M
	aD = 0
	aE = b
f:
	m.G0 = aE + 96
	return aD
c:
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fk {
		goto E
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fl
	if fl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if bl == 0 {
		aD = w
		aE = o
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fm {
		aD = w
		aE = o
		goto f
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fn
	if fn != 0 {
		aD = w
		aE = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aD = w
	aE = o
	goto f
g:
	fj = m.G1
	Fn1806(m, fj+23537, bj, fj+2056)
	a = m.M
	w = 0
	o = b
	D = bk
	goto c
F:
	fC = m.G12
	if e == fC {
		goto G
	}
	fD = m.G11
	if e == fD {
		goto G
	}
	fE = m.G5
	if e != fE {
		goto aA
	}
G:
	fF = m.G12
	cc = base.B2i32(e == fF)
aB:
	if cc != 0 {
		goto aC
	}
	cd = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		w = cd
		o = b
		D = c
		goto c
	}
	cf = m.G11
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	w = cf
	o = b
	D = c
	goto c
H:
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	b5 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if b5 != 0 {
		c = b5
		goto F
	}
	b6 = 1185
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		bj = b6
		bk = b7
		goto g
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	bj = b6
	bk = b9
	goto g
aD:
	if I == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
j:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[88])))
	if b0 < 1 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fw != 12 {
		goto H
	}
	b1 = m.G1
	b2 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[88]))) = b2
	ab = *(*int32)(unsafe.Add(a, uint32(b1+826084+b2<<2)+3968))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	fx = m.Env.PyObject_Init(m, ab, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	c = ab
	goto F
C:
	if l2 != 1 {
		goto az
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bY + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	e = aG
	goto j
D:
	fr = m.G1
	fs = Fn2072(m, l3, l1+l2<<2, b+80, b+76, l2, bm, fr+23564)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fs < 0 {
		goto aD
	}
	if l2 != 0 {
		e = I
		goto j
	}
	if I != 0 {
		e = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 23564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 95378
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aF+94797, b+48)
	a = m.M
	goto d
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	goto D
aA:
	cb = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cb {
		cc = cb
		goto aB
	}
	bj = 1186
	bk = c
	goto g
aC:
	d = m.Env.PySet_New(m, int32(0))
	a = m.M
	if d == 0 {
		bj = 1190
		bk = c
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = m.G30
	if cg == fG {
		goto aG
	}
	fH = m.G31
	if cg != fH {
		goto aH
	}
aG:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		bo = ch
		f = e
		aK = ch
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
	cj = 0
	bo = cj
	f = e
	aK = cj
I:
	bp = b + 84
	x = bo
	k = 0
k:
	if aK != 0 {
		goto aI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fK = m.G30
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fJ != fK {
		goto aJ
	}
	if cn <= x {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(fL+x<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bq)))
	if co < 1073741824 {
		cq = co
		bs = bq
		goto J
	}
	bt = bq
K:
	aU = x + 1
	C = bt
aK:
	if k == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	ho = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[89])))
	hp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if eV == 0 {
		goto aL
	}
	hq = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, C, eU)
	a = m.M
	Q = hq
aM:
	if Q != 0 {
		goto aN
	}
	as = 0
	at = C
L:
	bP = 0
	bQ = 1190
	eY = *(*int32)(unsafe.Add(a, uint32(at)))
	if eY <= 1073741823 {
		goto aO
	}
	V = as
	W = d
	X = f
	Y = bQ
	Z = bP
i:
	au = 0
	if W == au {
		a1 = au
		a2 = V
		a3 = X
		a4 = au
		a5 = Y
		a6 = Z
		goto M
	}
	aV = au
	aW = V
	aa = W
	aX = au
	aY = X
	aZ = Y
	a0 = Z
m:
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto N
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e7
	if e7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	a1 = aV
	a2 = aW
	a3 = aY
	a4 = aX
	a5 = aZ
	a6 = a0
M:
	if a3 == 0 {
		av = a1
		aw = a2
		ax = a4
		ay = a5
		az = a6
		goto n
	}
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
aP:
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		av = a7
		aw = a8
		ax = ba
		ay = bb
		az = bc
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e9
	if e9 != 0 {
		av = a7
		aw = a8
		ax = ba
		ay = bb
		az = bc
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	av = a7
	aw = a8
	ax = ba
	ay = bb
	az = bc
n:
	if aw == 0 {
		R = av
		aA = b
		S = ax
		aB = c
		bi = ay
		aC = az
		goto o
	}
	bd = av
	be = aw
	bf = ax
	bg = ay
	bh = az
aQ:
	fa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fa {
		R = bd
		aA = b
		S = bf
		aB = c
		bi = bg
		aC = bh
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fb
	if fb != 0 {
		R = bd
		aA = b
		S = bf
		aB = c
		bi = bg
		aC = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	R = bd
	aA = b
	S = bf
	aB = c
	bi = bg
	aC = bh
o:
	if R == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	fg = m.G1
	Fn1806(m, fg+23537, bi, fg+2056)
	a = m.M
	bV = 0
	if aC == bV {
		w = bV
		o = aA
		D = aB
		goto c
	}
	g = bV
	h = aA
	i = aB
	j = aC
b:
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		w = g
		o = h
		D = i
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fi
	if fi != 0 {
		w = g
		o = h
		D = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = g
	o = h
	D = i
	goto c
O:
	e5 = 0
	aV = e5
	aW = e0
	aa = e1
	aX = e5
	aY = e2
	aZ = e3
	a0 = e4
	goto m
r:
	e0 = 0
	e1 = bR
	e2 = bS
	e3 = bT
	e4 = bU
	goto O
aH:
	ck = 1190
	cl = 0
	aJ = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aJ == 0 {
		bR = d
		bS = 0
		bT = ck
		bU = cl
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	if cm != 0 {
		bo = -1
		f = aJ
		aK = cm
		goto I
	}
	bR = d
	bS = aJ
	bT = ck
	bU = cl
	goto r
a:
	eR = m.G1
	Fn1806(m, eR+23537, l, eR+2056)
	a = m.M
	g = 0
	h = b
	i = c
	j = d
	goto b
s:
	fU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fV = m.G21
	if fU == fV {
		goto aR
	}
	J = y
	E = 0
	aL = -2147483647
	aM = bp
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	cL = 0
	p = Fn1802(m, J, aM, aL, cL)
	a = m.M
	if E == cL {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	if p != 0 {
		goto aS
	}
	l = 1196
	goto a
aT:
	V = bu
	W = d
	X = f
	Y = 1190
	Z = 0
	goto i
aU:
	if cx < 2 {
		goto aV
	}
	cy = m.G12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		g = cy
		h = b
		i = c
		j = d
		goto b
	}
	cA = m.G12
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	g = cA
	h = b
	i = c
	j = d
	goto b
aW:
	bu = 0
	if k == bu {
		goto aT
	}
	as = bu
	at = k
	goto L
h:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if k == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cx != -1 {
		goto aU
	}
	l = 1192
	goto a
aI:
	cr = m.T0[aK].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cr != 0 {
		aU = x
		C = cr
		goto aK
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto h
	}
	fM = m.G25
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = Fn1841(m, cs, fN)
	a = m.M
	if fO == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cq + 1
	bt = bs
	goto K
aJ:
	if cn <= x {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cp {
		bt = br
		goto K
	}
	cq = cp
	bs = br
	goto J
aV:
	cB = 0
	cC = Fn2111(m, e, cB, cB)
	a = m.M
	if cC == 0 {
		l = 1194
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cC
	cD = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[90])))
	bv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[91])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bv, fQ)
	a = m.M
	if ac == 0 {
		goto aX
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		y = ac
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE + 1
	y = ac
	goto s
aX:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto R
	}
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cF, fS)
	a = m.M
	if fT != 0 {
		goto aY
	}
	l = 1196
	goto a
R:
	cG = Fn1813(m, bv)
	a = m.M
	if cG != 0 {
		y = cG
		goto s
	}
	l = 1196
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aR:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH + 1
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI + 1
a0:
	bw = 2
	bx = b + 80
	cJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cJ {
		J = ad
		E = ae
		aL = bw
		aM = bx
		goto t
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cK
	if cK != 0 {
		J = ad
		E = ae
		aL = bw
		aM = bx
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = ad
	E = ae
	aL = bw
	aM = bx
	goto t
aS:
	fX = m.G12
	if p == fX {
		goto S
	}
	fY = m.G11
	if p == fY {
		goto S
	}
	fZ = m.G5
	if p != fZ {
		goto a1
	}
S:
	f0 = m.G12
	cS = base.B2i32(p == f0)
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if cS == 0 {
		goto U
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	if cW == 0 {
		goto a3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if cX != 0 {
		goto a4
	}
a3:
	f1 = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = m.G1
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+58379, b)
	a = m.M
a5:
	l = 1199
	goto a
V:
	V = eO
	W = eP
	X = 0
	Y = eQ
	Z = d
	goto i
a1:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto a2
	}
	eO = cQ
	eP = p
	eQ = 1196
	goto V
e:
	bR = ap
	bS = aq
	bT = ar
	bU = d
	goto r
w:
	bd = bM
	be = bN
	bf = 0
	bg = bO
	bh = d
	goto aQ
U:
	gq = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[92])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dr == 0 {
		goto a6
	}
	gs = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, bB, dq)
	a = m.M
	K = gs
a7:
	if K != 0 {
		goto a8
	}
	l = 1203
	goto a
a4:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[93])))
	q = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	if q == 0 {
		goto a5
	}
	cY = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[94])))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[95])))
	if cZ < 1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if f8 != 20 {
		goto W
	}
	c0 = m.G1
	c1 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[95]))) = c1
	T = *(*int32)(unsafe.Add(a, uint32(c0+826084+c1<<2)+4004))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = fo
	*(*int64)(unsafe.Add(a, uint32(T))) = fo
	f9 = m.Env.PyObject_Init(m, T, aN)
	a = m.M
	m.Env.PyObject_GC_Track(m, T)
	a = m.M
	F = T
a9:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c7 + 1
bb:
	gb = m.G2
	af = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[98])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[100])))
	r = Fn2089(m, gc, gb+932, gd, F, ge, gf, gg)
	a = m.M
	if r == 0 {
		ag = F
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto X
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c9
	if c9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(gi)
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if gh == by {
		goto bc
	}
	Fn1823(m, r)
	a = m.M
	df = by
bd:
	bM = df
	bN = r
	bO = 1198
	goto w
be:
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto Z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	gl = m.G12
	if s == gl {
		goto aa
	}
	gm = m.G11
	if s == gm {
		goto aa
	}
	gn = m.G5
	if s != gn {
		goto bf
	}
aa:
	gp = m.G12
	dk = base.B2i32(s == gp)
bg:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if dk == 0 {
		goto U
	}
	dn = m.G12
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		g = dn
		h = b
		i = c
		j = d
		goto b
	}
	dp = m.G12
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	g = dp
	h = b
	i = c
	j = d
	goto b
bc:
	bA = 0
	gj = m.G5
	gk = Fn1826(m, r, gj, b+80, bA)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(bA)
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s != 0 {
		goto be
	}
	df = bA
	goto bd
x:
	aO = 1198
	dc = m.G1
	Fn1806(m, dc+29957, aO, dc+2056)
	a = m.M
	bz = 0
	dd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dd {
		ap = q
		aq = bz
		ar = aO
		goto e
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = de
	if de != 0 {
		ap = q
		aq = bz
		ar = aO
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ap = q
	aq = bz
	ar = aO
	goto e
W:
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+152))
	c2 = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aN, 0)
	a = m.M
	if c2 != 0 {
		F = c2
		goto a9
	}
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		ag = c3
		goto x
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	ag = c5
	goto x
bf:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if di <= dj {
		dk = dj
		goto bg
	}
	eO = di
	eP = s
	eQ = 1198
	goto V
a6:
	gt = m.Env.PyObject_GetAttr(m, bB, dq)
	a = m.M
	K = gt
	goto a7
a8:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[101])))
	gw = m.Env.PyObject_GetOptionalAttr(m, K, gv, b+80)
	a = m.M
	if gw != 0 {
		goto bh
	}
	gx = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < ds {
		goto bi
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = ds + 1
bi:
	gz = m.G5
	t = gz
bj:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	gA = m.G12
	if t == gA {
		goto ad
	}
	gB = m.G11
	if t == gB {
		goto ad
	}
	gC = m.G5
	if t != gC {
		goto bk
	}
ad:
	gD = m.G12
	dy = base.B2i32(t == gD)
bl:
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dz {
		goto ae
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if dy == 0 {
		goto bm
	}
	dB = m.G12
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		g = dB
		h = b
		i = c
		j = d
		goto b
	}
	dD = m.G12
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	g = dD
	h = b
	i = c
	j = d
	goto b
bh:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dt != 0 {
		t = dt
		goto bj
	}
	ap = K
	aq = 0
	ar = 1203
	goto e
bk:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bl
	}
	bM = dw
	bN = t
	bO = 1203
	goto w
bm:
	gE = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[92])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dF == 0 {
		goto bn
	}
	gG = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, bC, dE)
	a = m.M
	z = gG
bo:
	if z != 0 {
		goto bp
	}
	l = 1208
	goto a
bn:
	gH = m.Env.PyObject_GetAttr(m, bC, dE)
	a = m.M
	z = gH
	goto bo
bp:
	dG = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[90])))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[102])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bD, gJ)
	a = m.M
	if ah == 0 {
		goto bq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dH {
		A = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dH + 1
	A = ah
af:
	gN = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[103])))
	gO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dL == 0 {
		goto br
	}
	gP = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, A, dK)
	a = m.M
	L = gP
bs:
	if L != 0 {
		goto bt
	}
	e0 = z
	e1 = A
	e2 = 0
	e3 = 1208
	e4 = d
	goto O
ag:
	bM = 0
	bN = z
	bO = 1208
	goto w
bq:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bu
	}
	gK = m.G15
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dI, gL)
	a = m.M
	if gM == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dJ = Fn1813(m, bD)
	a = m.M
	if dJ == 0 {
		goto ag
	}
	A = dJ
	goto af
br:
	gQ = m.Env.PyObject_GetAttr(m, A, dK)
	a = m.M
	L = gQ
	goto bs
bt:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dO = m.Env.PyObject_IsInstance(m, z, L)
	a = m.M
	if dO == -1 {
		dP = 0
		a7 = dP
		a8 = z
		a9 = L
		ba = dP
		bb = 1208
		bc = d
		goto aP
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if dO == 0 {
		goto y
	}
	dU = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[104])))
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bE, gS)
	a = m.M
	if ai == 0 {
		goto bv
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		n = ai
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV + 1
	n = ai
ak:
	gW = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[92])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dZ == 0 {
		goto bw
	}
	gY = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, bF, dY)
	a = m.M
	B = gY
bx:
	bG = 1209
	aP = 0
	if B == aP {
		ap = n
		aq = aP
		ar = bG
		goto e
	}
	g0 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[105])))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d1 == 0 {
		goto by
	}
	g2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, B, d0)
	a = m.M
	N = g2
bz:
	if N != 0 {
		goto bA
	}
	d2 = 0
	aV = B
	aW = d2
	aa = n
	aX = d2
	aY = aP
	aZ = bG
	a0 = d
	goto m
al:
	eN = 0
	aV = eN
	aW = eN
	aa = n
	aX = N
	aY = aP
	aZ = bG
	a0 = d
	goto m
am:
	eM = 0
	a1 = eM
	a2 = eJ
	a3 = eK
	a4 = eM
	a5 = eL
	a6 = d
	goto M
y:
	eG = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		g = eG
		h = b
		i = c
		j = d
		goto b
	}
	eI = m.G11
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH + 1
	g = eI
	h = b
	i = c
	j = d
	goto b
bv:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto an
	}
	gT = m.G15
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dW, gU)
	a = m.M
	if gV != 0 {
		goto bB
	}
	l = 1209
	goto a
an:
	dX = Fn1813(m, bE)
	a = m.M
	if dX != 0 {
		n = dX
		goto ak
	}
	l = 1209
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bw:
	gZ = m.Env.PyObject_GetAttr(m, bF, dY)
	a = m.M
	B = gZ
	goto bx
by:
	g3 = m.Env.PyObject_GetAttr(m, B, d0)
	a = m.M
	N = g3
	goto bz
bA:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	d5 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[90])))
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[106])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bH, g5)
	a = m.M
	if aj == 0 {
		goto bC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d6 {
		U = aj
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6 + 1
	U = aj
ap:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ha = m.G21
	if g9 == ha {
		goto bD
	}
	G = 0
	aQ = -2147483646
	O = n
	aR = bp
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	ed = 0
	u = Fn1802(m, O, aR, aQ, ed)
	a = m.M
	if G == ed {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto aq
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	if u != 0 {
		goto bE
	}
	l = 1209
	goto a
bC:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto bF
	}
	g6 = m.G15
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d7, g7)
	a = m.M
	if g8 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d8 = Fn1813(m, bH)
	a = m.M
	if d8 == 0 {
		goto al
	}
	U = d8
	goto ap
bD:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = d9 + 1
bG:
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ea + 1
bH:
	bI = 3
	bJ = b + 80
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		G = al
		aQ = bI
		O = ak
		aR = bJ
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	if ec != 0 {
		G = al
		aQ = bI
		O = ak
		aR = bJ
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = al
	aQ = bI
	O = ak
	aR = bJ
	goto z
bE:
	hb = m.G12
	if u == hb {
		goto at
	}
	hc = m.G11
	if u == hc {
		goto at
	}
	hd = m.G5
	if u != hd {
		goto bI
	}
at:
	he = m.G12
	eo = base.B2i32(u == he)
bJ:
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	if eo != 0 {
		goto y
	}
	er = 1210
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[91])))
	H = Fn1801(m, hg)
	a = m.M
	if H == 0 {
		l = er
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hi = m.G21
	if hh == hi {
		goto bK
	}
	P = H
	ao = 0
	aS = -2147483647
	aT = bp
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hj
	v = Fn1802(m, P, aT, aS, 0)
	a = m.M
	Fn1763(m, ao)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if v == 0 {
		l = er
		goto a
	}
	hk = m.G12
	if v == hk {
		goto aw
	}
	hl = m.G11
	if v == hl {
		goto aw
	}
	hm = m.G5
	if v != hm {
		goto bL
	}
aw:
	hn = m.G12
	eA = base.B2i32(v == hn)
bM:
	eB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	if eA != 0 {
		goto y
	}
	eD = m.G12
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		g = eD
		h = b
		i = c
		j = d
		goto b
	}
	eF = m.G12
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	g = eF
	h = b
	i = c
	j = d
	goto b
bI:
	em = 0
	en = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if em <= en {
		eo = en
		goto bJ
	}
	eJ = em
	eK = u
	eL = 1209
	goto am
bK:
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
bN:
	et = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < et {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = et + 1
bO:
	bK = 2
	bL = b + 80
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		P = am
		ao = an
		aS = bK
		aT = bL
		goto B
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		P = am
		ao = an
		aS = bK
		aT = bL
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	P = am
	ao = an
	aS = bK
	aT = bL
	goto B
bL:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if ey <= ez {
		eA = ez
		goto bM
	}
	eJ = ey
	eK = v
	eL = 1210
	goto am
aL:
	hr = m.Env.PyObject_GetAttr(m, C, eU)
	a = m.M
	Q = hr
	goto aM
aN:
	hs = m.Env.PySet_Add(m, d, Q)
	a = m.M
	if hs != 0 {
		as = Q
		at = C
		goto L
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eW {
		x = aU
		k = C
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eX
	if eX != 0 {
		x = aU
		k = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = aU
	k = C
	goto k
aO:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eZ
	if eZ != 0 {
		V = as
		W = d
		X = f
		Y = bQ
		Z = bP
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	V = as
	W = d
	X = f
	Y = bQ
	Z = bP
	goto i
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aJ, b, I, x, y, J, z, K, A, L, aK, aL, N, aM, O int32
	var aN, P, k, aO, B, aP, l, Q, C, D, R, n, S, aQ, T, aR int32
	var U, g, aS, V, W, aT, aU, aV, o, aW, f, h, i, d, aX, aY int32
	var aZ, X, Y, Z, p, E, a0, a1, a2, aa, ab, a3, a4, c, ac, ad int32
	var F, ae, G, a5, e, af, a6, a7, q, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, H, ar, as, at, au, j, av, aw, ax, ay, az, aA int32
	var aB, r, a8, a9, ba, s, aC, aD, t, aE, aF, u, aG, aH, aI, v int32
	var bb, bc int64
	_, _, _ = aS, aV, ba
	w = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == w {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	V = g + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto B
	}
	W = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, g+94797, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aI = m.G1
	Fn2452(m, aI+72302, 128, aI+1773)
	a = m.M
	v = 0
g:
	m.G0 = b + 96
	return v
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+94797, b+32)
	a = m.M
	goto d
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto D
	}
	aX = m.G1
	aY = m.G6
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+45664)
	a = m.M
a:
	au = m.G1
	Fn2452(m, au+72302, 154, au+1773)
	a = m.M
	j = 0
p:
	if f == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		v = j
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		v = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = j
	goto g
c:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = aW
	h = o
	goto o
j:
	switch l2 + -2 {
	case 0:
		C = w
		goto q
	case 1:
		goto E
	default:
		goto y
	}
k:
	aK = m.G1
	aL = Fn2492(m, l3, l1+l2<<2, b+64, b+80, l2, x, aK+74495)
	a = m.M
	if aL < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
		goto F
	}
	aM = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < O {
		goto G
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
F:
	if 1 < uint32(l2) {
		o = k
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aO == 0 {
		aB = l2
		goto n
	}
	B = l2 + 1
	if B == 2 {
		o = k
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aP == 0 {
		aB = B
		goto n
	}
	o = k
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto l
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto m
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if C != 0 {
		f = n
		h = C
		goto o
	}
	aQ = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < T {
		goto M
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = T + 1
M:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	o = U
	goto c
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto q
z:
	V = g + 7675
	goto A
B:
	W = 2
	goto C
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[109])))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[110])))
	if E != a0 {
		goto P
	}
	aa = 24
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(p+aa)))
	if ab == 0 {
		goto r
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, Y, -2147483646, 0)
	a = m.M
	c = a3
R:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto S
	}
	ae = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	G = ae
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[111])))
	if e == 0 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
U:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[112])))
	q = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483647), e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto p
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto p
r:
	a4 = m.Env.PyObject_VectorcallDict(m, p, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a4
	goto R
P:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a2
	goto Q
T:
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		as = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar
V:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2660(m *base.Module, l0 int32) int32 {
	a := m.M
	var d8, g, d9, a2, ea, eb, ec, a3, a4, ai, aw, a5, a6, a7, a8, a9 int32
	var ba, ax, ed, ee, ef, eg, ay, bb, az, bc, eh, bd, aA, ei, be, ej int32
	var bf, bg, bh, bi, bj, bk, bl, aB, r, W, bm, bn, aC, ek, el, O int32
	var aj, G, em, en, bo, bp, eo, bq, br, aD, X, ep, eq, aE, ak, aF int32
	var aG, al, am, aH, an, aI, aJ, er, es, bs, bt, ao, et, ap, bu, bv int32
	var eu, bw, bx, ev, aq, by, ew, bz, ex, bA, ey, bB, bC, bD, aK, ez int32
	var eA, eB, bE, eC, eD, bF, Y, bG, bH, bI, bJ, eE, eF, bK, eG, eH int32
	var eI, eJ, aL, eK, eL, eM, eN, aM, eO, eP, bL, eQ, eR, v, aN, eS int32
	var eT, eU, eV, eW, aO, P, aP, bM, eX, eY, eZ, bN, bO, bP, bQ, e0 int32
	var t, bR, bS, ar, bT, Q, bU, e1, e2, e3, bV, bW, R, bX, e4, e5 int32
	var e6, bY, bZ, b0, b1, b2, e7, b3, e8, H, b4, e9, b5, S, b6, fa int32
	var fb, fc, b7, b8, b9, ca, cb, fd, cc, fe, I, cd, ff, ce, T, cf int32
	var fg, fh, fi, cg, ch, ci, cj, ck, fj, J, fk, K, cl, fl, cm, U int32
	var cn, fm, fn, fo, co, cp, cq, cr, s, cs, aQ, ct, fp, fq, fr, aR int32
	var cu, fs, ft, fu, Z, fv, fw, fx, fy, C, fz, aa, cv, cw, fA, fB int32
	var fC, cx, cy, q, cz, ab, cA, fD, fE, fF, cB, cC, fG, fH, fI, cD int32
	var fJ, fK, fL, fM, cE, fN, fO, fP, fQ, cF, fR, fS, fT, fU, cG, cH int32
	var fV, fW, fX, cI, cJ, b, cK, L, cL, fY, fZ, f0, cM, cN, f1, f2 int32
	var f3, cO, cP, f4, f5, f6, cQ, f7, f8, f9, ga, cR, gb, gc, gd, ge int32
	var aS, gf, gg, gh, gi, e, cS, u, cT, gj, gk, gl, cU, cV, gm, gn int32
	var gp, cW, cX, gq, gr, gs, cY, cZ, gt, gu, gv, c0, c1, gw, gx, gy int32
	var c2, c3, gz, gA, gB, c4, c5, gC, gD, gE, c6, c7, gF, gG, gH, aT int32
	var c8, gI, gJ, gK, ac, gL, gM, gN, gO, w, gP, c9, da, db, dc, dd int32
	var de, df, gQ, gR, gS, dg, dh, k, as, di, gT, gU, gV, dj, gW, gX int32
	var gY, gZ, g0, g1, g2, l, dk, N, dl, g3, g4, g5, dm, dn, g6, g7 int32
	var g8, do, dp, g9, ha, hb, dq, dr, hc, hd, he, ds, dt, hf, hg, hh int32
	var du, hi, hj, hk, ad, hl, hm, hn, ho, x, hp, dv, dw, dx, dy, dz int32
	var dA, dB, dC, hq, hr, hs, dD, dE, y, aU, dF, dG, ht, hu, hv, ae int32
	var hw, hx, hy, hz, D, hA, af, dH, dI, hB, hC, hD, dJ, dK, V, dL int32
	var dM, hE, hF, hG, dN, dO, at, au, dP, dQ, z, A, B, f, h, i int32
	var j, dR, dS, n, o, p, dT, dU, ag, ah, E, F, aV, dV, dW, dX int32
	var dY, aW, aX, dZ, d0, hH, hI, hJ, aY, aZ, d1, d2, c, d, hK, d3 int32
	var hL, hM, a0, d4, av, hN, d5, d6, hO, hP, hQ, hR, hS, hT, d7, a1 int32
	var hU int64
	_, _, _, _, _ = eh, fz, gP, hp, hA
	d8 = m.G0
	g = d8 - 256
	m.G0 = g
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[113])))
	if a2 == 0 {
		goto O
	}
	if a2 != l0 {
		goto P
	}
	a1 = 0
n:
	m.G0 = g + 256
	return a1
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
Q:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[113]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[114]))) = ai
	aw = 0
	if ai != 0 {
		goto R
	}
	c = aw
	d = 1
a:
	hK = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[113])))
	if d3 == 0 {
		goto S
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[114])))
	if c^1|base.B2i32(hM == 0) != 0 {
		av = d3
		goto T
	}
	a0 = m.G1
	Fn2668(m, a0+24202, d, a0+2466)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[113])))
	if d4 == 0 {
		goto f
	}
	av = d4
T:
	hN = m.G1
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[113]))) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[113])))
	if hT != 0 {
		goto U
	}
	d7 = -1
V:
	a1 = d7
	goto n
P:
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+90885)
	a = m.M
	a1 = -1
	goto n
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
W:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[115]))) = a7
	if a7 == 0 {
		c = aw
		d = 1
		goto a
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[116]))) = a9
	if a9 == 0 {
		c = aw
		d = 1
		goto a
	}
	ba = 0
	ax = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[113])))
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[115])))
	ef = m.Env.PyObject_SetAttrString(m, ed, ax+76223, ee)
	a = m.M
	if !(ba <= ef) {
		c = ba
		d = 1
		goto a
	}
	eg = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(eg)))
	if ay&-65536 == 51314688 {
		goto X
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(ay)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = az + 24207
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = az + 49329
	bc = g + 48
	eh = m.Env.PyOS_snprintf(m, bc, int32(200), az+66380, g+bb)
	a = m.M
	bd = 1
	aA = 0
	ei = m.Env.PyErr_WarnEx(m, aA, bc, bd)
	a = m.M
	if ei < aA {
		c = aA
		d = bd
		goto a
	}
X:
	be = 0
	ej = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[117]))) = bf
	if bf == 0 {
		c = be
		d = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+95378, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[118]))) = bi
	if bi == 0 {
		c = bg
		d = 1
		goto a
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyUnicode_FromStringAndSize(m, bk+95378, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[119]))) = bl
	if bl == 0 {
		c = bj
		d = 1
		goto a
	}
	aB = 0
	r = m.Env.PyBytes_FromStringAndSize(m, aB, int32(9057))
	a = m.M
	if r == aB {
		c = aB
		d = 1
		goto a
	}
	W = r + 16
	bm = 0
	bn = bm
	aC = bm
Y:
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+163296+aC))))
	O = bn
	aj = el | 65280
	G = aC + 1
Z:
	if aj&1 == 0 {
		goto aa
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+163296+G))))
	*(*uint8)(unsafe.Add(a, uint32(W+O))) = uint8(en)
	bo = 1
	al = O + bo
	am = G + bo
ab:
	if 9057 <= uint32(al) {
		goto ac
	}
	if aj&512 == 0 {
		bn = al
		aC = am
		goto Y
	}
	O = al
	aj = int32(uint32(aj) >> 1)
	G = am
	goto Z
ac:
	if am != 3747 {
		goto ad
	}
	aH = 0
	an = aH
	aI = aH
	aJ = aH
ae:
	er = m.G1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er+162864+an))))
	bs = es & 4095
	bt = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, W+aI, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ao
	if ao == bt {
		ap = ao
		goto o
	}
	if uint32(aJ) < 47 {
		ap = ao
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ap = et
o:
	if ap != 0 {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	c = 0
	d = 1
	goto a
aa:
	bp = G + 2
	eo = m.G1
	bq = eo + 163296 + G
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aD = br & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br <= -1 {
		goto ag
	}
	aE = bp
	ak = X
	aF = aD
p:
	aG = ak + 3
	if aG == 0 {
		goto ah
	}
	base.MemoryCopy(m, W+O, W+(O-(aF+ak))+-3, aG)
ah:
	al = aG + O
	am = aE
	goto ab
ag:
	if !(base.I32_extend8_s(X) < 0) {
		aE = bp
		ak = X & 31
		aF = X<<2&384 + aD
		goto p
	}
	ep = m.G1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+163296+G+2))))
	aE = G + 3
	ak = eq
	aF = X<<7&16256 + aD
	goto p
ad:
	hH = m.G1
	hI = m.G6
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+64509)
	a = m.M
	aY = 1
	aZ = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		c = aZ
		d = aY
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		c = aZ
		d = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aZ
	d = aY
	goto a
ai:
	ev = m.G1
	aq = W + bw
	by = m.Env.PyBytes_FromStringAndSize(m, aq, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[120]))) = by
	if by == 0 {
		goto h
	}
	ew = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, aq+97, int32(225))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[121]))) = bz
	if bz == 0 {
		goto h
	}
	ex = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, aq+322, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[122]))) = bA
	if bA == 0 {
		goto h
	}
	ey = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, aq+370, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[123]))) = bB
	if bB == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aK = 116
aj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez+834676+aK)))
	eB = m.Env.PyObject_Hash(m, eA)
	a = m.M
	if eB == -1 {
		goto k
	}
	bE = aK + 4
	if bE != 556 {
		aK = bE
		goto aj
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto d
	}
	eD = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	bF = 1
	Y = m.Env.PyTuple_Pack(m, bF, g)
	a = m.M
	if Y == 0 {
		goto ak
	}
	bG = m.G1
	bH = Fn2661(m, 0, bG+672912, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[124]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		bK = bH
		goto al
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[124])))
	bK = eF
al:
	if bK != 0 {
		goto r
	}
ak:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto r
	}
	c = bF
	d = 1
	goto a
af:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(eu+834676+an+116))) = ap
	bw = aI + bs
	bx = aJ + 1
	if bx != 106 {
		an = an + 4
		aI = bw
		aJ = bx
		goto ae
	}
	goto ai
h:
	aW = 1
	aX = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		c = aX
		d = aW
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		c = aX
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aX
	d = aW
	goto a
d:
	dY = 1
	c = dY
	d = dY
	goto a
r:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto d
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[125])))
	if eJ == 0 {
		goto an
	}
	aL = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[113])))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[126])))
	eM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[127])))
	eN = m.Env.PyObject_SetAttr(m, eK, eL, eM)
	a = m.M
	if eN < 0 {
		goto d
	}
an:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto d
	}
	eO = m.G1
	eP = m.Env.PyDict_GetItemString(m, aM, eO+24207)
	a = m.M
	if eP != 0 {
		goto ao
	}
	bL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[113])))
	eR = m.Env.PyDict_SetItemString(m, aM, bL+24207, eQ)
	a = m.M
	if eR < 0 {
		goto d
	}
ao:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131]))) = v + 835208
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132]))) = v + 835132
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133]))) = v + 835104
	eS = Fn2662(m)
	a = m.M
	if eS < 0 {
		goto d
	}
	eT = Fn2663(m)
	a = m.M
	if eT < 0 {
		goto d
	}
	eU = Fn2664(m)
	a = m.M
	if eU < 0 {
		goto d
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[134])))
	aO = 0
	P = Fn2665(m, eW, aO, aO)
	a = m.M
	if P == aO {
		goto d
	}
	aP = 0
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[114])))
	eY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[134])))
	eZ = m.Env.PyDict_SetItem(m, eX, eY, P)
	a = m.M
	if eZ < aP {
		dP = P
		dQ = aP
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	bP = m.G1
	hU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = hU
	bQ = 2
	e0 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[136])))
	t = Fn2665(m, e0, g+48, bQ)
	a = m.M
	if t == 0 {
		dX = bQ
		goto u
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[137])))
	ar = 2
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[135])))
	Q = Fn2666(m, t, bT)
	a = m.M
	if Q == 0 {
		z = t
		A = ar
		B = aP
		goto e
	}
	bU = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[114])))
	e3 = m.Env.PyDict_SetItem(m, e2, bT, Q)
	a = m.M
	if e3 < bU {
		f = t
		h = ar
		i = bU
		j = Q
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = Fn2666(m, t, bS)
	a = m.M
	if R == 0 {
		at = t
		au = ar
		goto i
	}
	bX = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[114])))
	e6 = m.Env.PyDict_SetItem(m, e5, bS, R)
	a = m.M
	if e6 < bX {
		f = t
		h = ar
		i = bX
		j = R
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	b2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = e7
	b3 = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[139])))
	H = Fn2665(m, e8, g+48, b3)
	a = m.M
	if H != 0 {
		goto ap
	}
	c = b3
	d = 4
	goto a
u:
	c = 1
	d = dX
	goto a
g:
	aV = 1
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		c = aV
		d = E
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		c = aV
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = aV
	d = E
	goto a
j:
	if ah == 0 {
		dX = ag
		goto u
	}
	E = ag
	F = ah
	goto g
c:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		ag = n
		ah = o
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		ag = n
		ah = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ag = n
	ah = o
	goto j
b:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if j == 0 {
		ag = h
		ah = i
		goto j
	}
	n = h
	o = i
	p = j
	goto c
e:
	f = z
	h = A
	i = B
	j = 0
	goto b
s:
	z = dP
	A = 1
	B = dQ
	goto e
i:
	z = at
	A = au
	B = 0
	goto e
ap:
	b4 = 4
	e9 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[138])))
	S = Fn2666(m, H, b5)
	a = m.M
	if S == 0 {
		at = H
		au = b4
		goto i
	}
	b6 = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[114])))
	fc = m.Env.PyDict_SetItem(m, fb, b5, S)
	a = m.M
	if fc < b6 {
		f = H
		h = b4
		i = b6
		j = S
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fd
	cc = 1
	fe = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[141])))
	I = Fn2665(m, fe, g+48, cc)
	a = m.M
	if I == 0 {
		c = cc
		d = 5
		goto a
	}
	cd = 5
	ff = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[140])))
	T = Fn2666(m, I, ce)
	a = m.M
	if T == 0 {
		at = I
		au = cd
		goto i
	}
	cf = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[114])))
	fi = m.Env.PyDict_SetItem(m, fh, ce, T)
	a = m.M
	if fi < cf {
		f = I
		h = cd
		i = cf
		j = T
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	ck = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fj
	J = 1
	fk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[143])))
	K = Fn2665(m, fk, g+48, J)
	a = m.M
	if K == 0 {
		c = J
		d = 6
		goto a
	}
	cl = 6
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[142])))
	U = Fn2666(m, K, cm)
	a = m.M
	if U == 0 {
		at = K
		au = cl
		goto i
	}
	cn = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[114])))
	fo = m.Env.PyDict_SetItem(m, fn, cm, U)
	a = m.M
	if fo < cn {
		f = K
		h = cl
		i = cn
		j = U
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto D
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto E
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = J
		d = 9
		goto a
	}
	cs = 0
	aQ = 9
	ct = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[144])))
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[137])))
	fr = m.Env.PyDict_SetItem(m, s, fp, fq)
	a = m.M
	if fr < cs {
		z = s
		A = aQ
		B = cs
		goto e
	}
	aR = 0
	cu = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[145])))
	ft = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[146])))
	fu = m.Env.PyDict_SetItem(m, s, fs, ft)
	a = m.M
	if fu < aR {
		z = s
		A = aQ
		B = aR
		goto e
	}
	Z = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[147])))
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[148])))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[149])))
	C = Fn2667(m, Z+672848, fv, fw, fx, fy)
	a = m.M
	if C == 0 {
		z = s
		A = aQ
		B = aR
		goto e
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	cv = 0
	cw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[114])))
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[147])))
	fC = m.Env.PyDict_SetItem(m, fA, fB, C)
	a = m.M
	if !(cv <= fC) {
		n = 9
		o = cv
		p = C
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = J
		d = 32
		goto a
	}
	cz = 0
	ab = 32
	cA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[151])))
	fF = m.Env.PyDict_SetItem(m, q, fD, fE)
	a = m.M
	if fF < cz {
		n = ab
		o = cz
		p = q
		goto c
	}
	cB = 0
	cC = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[152])))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[153])))
	fI = m.Env.PyDict_SetItem(m, q, fG, fH)
	a = m.M
	if fI < cB {
		n = ab
		o = cB
		p = q
		goto c
	}
	cD = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[154])))
	fL = m.G12
	fM = m.Env.PyDict_SetItem(m, q, fK, fL)
	a = m.M
	if fM < cD {
		n = ab
		o = cD
		p = q
		goto c
	}
	cE = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[155])))
	fP = m.G12
	fQ = m.Env.PyDict_SetItem(m, q, fO, fP)
	a = m.M
	if fQ < cE {
		n = ab
		o = cE
		p = q
		goto c
	}
	cF = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[156])))
	fT = m.G12
	fU = m.Env.PyDict_SetItem(m, q, fS, fT)
	a = m.M
	if fU < cF {
		n = ab
		o = cF
		p = q
		goto c
	}
	cG = 0
	cH = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[114])))
	fW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[157])))
	fX = m.Env.PyDict_SetItem(m, fV, fW, q)
	a = m.M
	if !(cG <= fX) {
		n = 22
		o = cG
		p = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		c = J
		d = 40
		goto a
	}
	cK = 0
	L = 40
	cL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[158])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[159])))
	f0 = m.Env.PyDict_SetItem(m, b, fY, fZ)
	a = m.M
	if f0 < cK {
		n = L
		o = cK
		p = b
		goto c
	}
	cM = 0
	cN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[160])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[161])))
	f3 = m.Env.PyDict_SetItem(m, b, f1, f2)
	a = m.M
	if f3 < cM {
		n = L
		o = cM
		p = b
		goto c
	}
	cO = 0
	cP = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[162])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[163])))
	f6 = m.Env.PyDict_SetItem(m, b, f4, f5)
	a = m.M
	if f6 < cO {
		n = L
		o = cO
		p = b
		goto c
	}
	cQ = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[164])))
	f9 = m.G5
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < cQ {
		n = L
		o = cQ
		p = b
		goto c
	}
	cR = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[165])))
	gd = m.G5
	ge = m.Env.PyDict_SetItem(m, b, gc, gd)
	a = m.M
	if ge < cR {
		n = L
		o = cR
		p = b
		goto c
	}
	aS = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[166])))
	gh = m.G5
	gi = m.Env.PyDict_SetItem(m, b, gg, gh)
	a = m.M
	if gi < aS {
		n = L
		o = aS
		p = b
		goto c
	}
	e = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if e == 0 {
		n = L
		o = aS
		p = b
		goto c
	}
	cS = 0
	u = 40
	cT = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[167])))
	gk = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[168])))
	gl = m.Env.PyDict_SetItem(m, e, gj, gk)
	a = m.M
	if gl < cS {
		f = e
		h = u
		i = cS
		j = b
		goto b
	}
	cU = 0
	cV = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[169])))
	gn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[170])))
	gp = m.Env.PyDict_SetItem(m, e, gm, gn)
	a = m.M
	if gp < cU {
		f = e
		h = u
		i = cU
		j = b
		goto b
	}
	cW = 0
	cX = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[158])))
	gr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[171])))
	gs = m.Env.PyDict_SetItem(m, e, gq, gr)
	a = m.M
	if gs < cW {
		f = e
		h = u
		i = cW
		j = b
		goto b
	}
	cY = 0
	cZ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[160])))
	gu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[172])))
	gv = m.Env.PyDict_SetItem(m, e, gt, gu)
	a = m.M
	if gv < cY {
		f = e
		h = u
		i = cY
		j = b
		goto b
	}
	c0 = 0
	c1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[162])))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[173])))
	gy = m.Env.PyDict_SetItem(m, e, gw, gx)
	a = m.M
	if gy < c0 {
		f = e
		h = u
		i = c0
		j = b
		goto b
	}
	c2 = 0
	c3 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[164])))
	gA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[174])))
	gB = m.Env.PyDict_SetItem(m, e, gz, gA)
	a = m.M
	if gB < c2 {
		f = e
		h = u
		i = c2
		j = b
		goto b
	}
	c4 = 0
	c5 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[165])))
	gD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[175])))
	gE = m.Env.PyDict_SetItem(m, e, gC, gD)
	a = m.M
	if gE < c4 {
		f = e
		h = u
		i = c4
		j = b
		goto b
	}
	c6 = 0
	c7 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[166])))
	gG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[176])))
	gH = m.Env.PyDict_SetItem(m, e, gF, gG)
	a = m.M
	if gH < c6 {
		f = e
		h = u
		i = c6
		j = b
		goto b
	}
	aT = 0
	c8 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[145])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[142])))
	gK = m.Env.PyDict_SetItem(m, e, gI, gJ)
	a = m.M
	if gK < aT {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	ac = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[148])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	gO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[178])))
	w = Fn2667(m, ac+672864, gL, gM, gN, gO)
	a = m.M
	if w == 0 {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	gP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = b
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = e
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	df = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[114])))
	gR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[177])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, w)
	a = m.M
	if !(0 <= gS) {
		E = 40
		F = w
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = J
		d = 197
		goto a
	}
	as = 197
	di = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[179])))
	gU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[180])))
	gV = m.Env.PyDict_SetItem(m, k, gT, gU)
	a = m.M
	if !(0 <= gV) {
		E = as
		F = k
		goto g
	}
	dj = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[181])))
	gX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[163])))
	gY = m.Env.PyDict_SetItem(m, k, gW, gX)
	a = m.M
	if !(0 <= gY) {
		E = as
		F = k
		goto g
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[182])))
	g1 = m.G12
	g2 = m.Env.PyDict_SetItem(m, k, g0, g1)
	a = m.M
	if !(0 <= g2) {
		E = as
		F = k
		goto g
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		E = as
		F = k
		goto g
	}
	dk = 0
	N = 197
	dl = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[167])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[183])))
	g5 = m.Env.PyDict_SetItem(m, l, g3, g4)
	a = m.M
	if g5 < dk {
		f = l
		h = N
		i = k
		j = dk
		goto b
	}
	dm = 0
	dn = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[169])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[170])))
	g8 = m.Env.PyDict_SetItem(m, l, g6, g7)
	a = m.M
	if g8 < dm {
		f = l
		h = N
		i = k
		j = dm
		goto b
	}
	do = 0
	dp = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[179])))
	ha = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[184])))
	hb = m.Env.PyDict_SetItem(m, l, g9, ha)
	a = m.M
	if hb < do {
		f = l
		h = N
		i = k
		j = do
		goto b
	}
	dq = 0
	dr = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[181])))
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[173])))
	he = m.Env.PyDict_SetItem(m, l, hc, hd)
	a = m.M
	if he < dq {
		f = l
		h = N
		i = k
		j = dq
		goto b
	}
	ds = 0
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[182])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[185])))
	hh = m.Env.PyDict_SetItem(m, l, hf, hg)
	a = m.M
	if hh < ds {
		f = l
		h = N
		i = k
		j = ds
		goto b
	}
	du = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[145])))
	hj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[142])))
	hk = m.Env.PyDict_SetItem(m, l, hi, hj)
	a = m.M
	if hk < 0 {
		z = l
		A = N
		B = k
		goto e
	}
	ad = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[186])))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	x = Fn2667(m, ad+672880, hl, hm, hn, ho)
	a = m.M
	if x == 0 {
		z = l
		A = N
		B = k
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = k
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dv + 1
as:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = l
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
at:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dB = 0
	dC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[114])))
	hr = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[186])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, x)
	a = m.M
	if !(dB <= hs) {
		n = 197
		o = dB
		p = x
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = J
		d = 301
		goto a
	}
	aU = 0
	dF = 301
	dG = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[145])))
	hu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[142])))
	hv = m.Env.PyDict_SetItem(m, y, ht, hu)
	a = m.M
	if hv < aU {
		n = dF
		o = aU
		p = y
		goto c
	}
	ae = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[188])))
	hx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[148])))
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[114])))
	hz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[189])))
	D = Fn2667(m, ae+672896, hw, hx, hy, hz)
	a = m.M
	if D == 0 {
		n = dF
		o = aU
		p = y
		goto c
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = y
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
	if af == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dH = 0
	dI = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[114])))
	hC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[188])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, D)
	a = m.M
	if !(dH <= hD) {
		z = D
		A = 301
		B = dH
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto d
	}
	dL = 0
	dM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[114])))
	hF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[190])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, V)
	a = m.M
	if hG < dL {
		dP = V
		dQ = dL
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
S:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		goto f
	}
	hP = m.G1
	hQ = m.G3
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+24202)
	a = m.M
	goto f
U:
	d7 = 0
	goto V
}
func Fn4682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, a1, dF, al, a2, aw, a3, ax, a4, dG, dH, ay, a5, az, a6 int32
	var am, dI, dJ, dK, dL, dM, a7, aA, aB, a8, dN, a9, ba, aC, B, C int32
	var dO, dP, dQ, dR, bb, f, g, bc, dS, dT, bd, dU, dV, dW, c, dX int32
	var U, dY, dZ, aD, d0, d1, d2, d3, be, bf, q, d4, d5, d6, d7, d8 int32
	var aE, bg, bh, bi, bj, bk, d9, ea, bl, eb, ec, ed, D, bm, ee, ef int32
	var v, bn, bo, bp, bq, eg, br, bs, bt, bu, eh, ei, ej, ek, el, em int32
	var en, E, bv, bw, eo, V, ep, eq, aF, er, es, et, eu, bx, r, ev int32
	var ew, ex, ey, ez, aG, by, bz, bA, bB, bC, eA, eB, bD, eC, eD, eE int32
	var F, aH, eF, eG, aI, bE, bF, bG, bH, o, eH, bI, eI, eJ, eK, bJ int32
	var bK, bL, bM, eL, eM, eN, eO, eP, eQ, eR, G, bN, bO, bP, eS, W int32
	var eT, eU, aJ, eV, eW, eX, eY, bQ, s, eZ, e0, e1, e2, e3, aK, bR int32
	var bS, bT, bU, bV, e4, e5, bW, e6, e7, e8, H, bX, e9, fa, h, bY int32
	var bZ, b0, b1, fb, fc, fd, b2, fe, b3, ff, b4, b5, b6, b7, fg, b8 int32
	var fh, fi, b9, ca, fj, fk, fl, cb, fm, cc, cd, fn, fo, ce, cf, fp int32
	var fq, cg, fr, ch, fs, ci, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, X, fF, Y, fG, fH, aL, fI, fJ, fK, fL, cj, t, fM, fN int32
	var fO, fP, fQ, aM, ck, cl, cm, cn, fR, aN, fS, Z, co, cp, fT, fU int32
	var fV, cq, fW, fX, cr, fY, cs, fZ, ct, f0, f1, j, cu, cv, f2, f3 int32
	var cw, f4, f5, f6, I, cx, f7, f8, i, cy, cz, cA, cB, cC, cD, an int32
	var f9, ga, gb, gc, cE, cF, gd, ge, J, ao, cG, cH, cI, w, cJ, gf int32
	var gg, n, cK, gh, gi, cL, gj, gk, gl, K, gm, gn, aO, aP, cM, cN int32
	var cO, cP, aQ, cQ, cR, aa, u, cS, cT, cU, cV, ab, cW, cX, cY, k int32
	var cZ, gp, gq, c0, gr, gs, gt, l, aR, aS, c1, c2, c3, c4, gu, gv int32
	var c5, c6, c7, gw, aT, ap, c8, p, c9, da, db, dc, gx, gy, gz, gA int32
	var L, dd, de, df, dg, aU, aV, gB, aW, aq, dh, x, ac, ad, ae, af int32
	var di, dj, aX, aY, aZ, a0, N, O, P, Q, dk, dl, ag, ah, ai, R int32
	var S, T, dm, dn, y, z, do, dp, dq, dr, d, ds, e, dt, du, A int32
	var ar, dv, dw, as, dx, dy, aj, at, gC, gD, gE, au, dz, dA, av, dB int32
	var dC, dD, ak int32
	var gF int64
	_, _, _ = dK, fC, gE
	dE = m.G0
	b = dE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a1 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
	gF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	if l3 == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto e
	}
	if al == 0 {
		goto D
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto E
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 55657
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 24961
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, am+94797, b+16)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	dD = m.G1
	Fn4470(m, dD+55374, 284, dD+1187)
	a = m.M
	ak = 0
g:
	m.G0 = b + 96
	return ak
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 55657
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 24961
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, at+94797, b+48)
	a = m.M
	goto e
aB:
	aj = B + 2
	goto c
aC:
	aj = B + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dS = m.G9
	dT = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[193])))
	if bc == dS {
		goto aD
	}
	dU = m.G32
	if bc != dU {
		goto aE
	}
aD:
	dV = Fn4655(m, g, bd)
	a = m.M
	c = dV
aF:
	if c == 0 {
		goto aG
	}
	dX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[194])))
	dY = m.G5
	if U != dY {
		goto aH
	}
	dZ = m.G5
	if c != dZ {
		goto i
	}
p:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + 1
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = m.G9
	ea = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[195])))
	if bk == d9 {
		goto aJ
	}
	eb = m.G32
	if bk != eb {
		goto aK
	}
aJ:
	ec = Fn4655(m, g, bl)
	a = m.M
	D = ec
aL:
	if D != 0 {
		goto aM
	}
	bm = 0
	N = f
	O = bm
	P = 287
	Q = bm
q:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		ag = O
		ah = P
		ai = Q
		goto r
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		ag = O
		ah = P
		ai = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = O
	ah = P
	ai = Q
r:
	if ag == 0 {
		y = ah
		z = ai
		goto s
	}
	R = ag
	S = ah
	T = ai
t:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		y = S
		z = T
		goto s
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		y = S
		z = T
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = S
	z = T
s:
	if z == 0 {
		d = y
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		d = y
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		d = y
		goto a
	}
	dq = y
	dr = z
aN:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	d = dq
a:
	ds = m.G1
	Fn4470(m, ds+55374, d, ds+1187)
	a = m.M
	e = 0
b:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		A = e
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		A = e
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = e
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		ak = A
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		ak = A
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		ak = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ak = A
	goto g
F:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aC = l2
		goto aO
	}
	aA = l2
	aB = b + 88 + l2<<2
	a8 = a7
aP:
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dN == 0 {
		aj = aA
		goto c
	}
	a9 = aA + 1
	ba = a8 + -1
	if ba != 0 {
		aA = a9
		aB = aB + 4
		a8 = ba
		goto aP
	}
	aC = a9
aO:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = aC
	C = b + 88 + aC<<2
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if dO == 0 {
		aj = B
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dP != 0 {
		goto aR
	}
	aj = B + 1
	goto c
ay:
	dL = m.G1
	dM = Fn4623(m, l3, a2, b+72, b+88, l2, al, dL+55657)
	a = m.M
	if dM < 0 {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto aA
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	goto h
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	dG = m.G1
	dH = Fn4623(m, l3, a2, b+72, b+88, l2, al, dG+55657)
	a = m.M
	if dH < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
az:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	goto E
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dQ == 0 {
		goto aB
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dR == 0 {
		goto aC
	}
	bb = B + 4
	if bb != 2 {
		B = bb
		C = C + 16
		goto aQ
	}
	goto h
aE:
	dW = m.Env.PyObject_GetItem(m, g, bd)
	a = m.M
	c = dW
	goto aF
G:
	if aX == 0 {
		ag = aY
		ah = aZ
		ai = a0
		goto r
	}
	N = aX
	O = aY
	P = aZ
	Q = a0
	goto q
d:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto H
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	aX = af
	aY = ac
	aZ = ad
	a0 = ae
	goto G
I:
	if 1073741823 < aW {
		e = aq
		goto b
	}
	dh = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		e = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aq
	goto b
w:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = gB
	aq = aV
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	aW = aU
	aq = h
	goto I
aW:
	gu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gv = m.G31
	if gu != gv {
		goto aX
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c5 <= 1073741823 {
		goto aY
	}
	p = l
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+52))
	db = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	if db == 0 {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if dc == 0 {
		goto K
	}
	gx = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, k, p)
	a = m.M
	L = gx
L:
	if L != 0 {
		goto aZ
	}
	x = k
	ac = 0
	ad = aS
	ae = aR
	af = p
	goto d
M:
	c4 = 0
	x = c1
	ac = c4
	ad = c2
	ae = c3
	af = c4
	goto d
a0:
	eo = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[196])))
	ep = m.G5
	if V != ep {
		goto a1
	}
	eq = m.G5
	if c != eq {
		goto j
	}
y:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
a2:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G9
	eB = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[195])))
	if bC == eA {
		goto a3
	}
	eC = m.G32
	if bC != eC {
		goto a4
	}
a3:
	eD = Fn4655(m, g, bD)
	a = m.M
	F = eD
a5:
	if F != 0 {
		goto a6
	}
	aH = 0
	x = f
	ac = aH
	ad = 289
	ae = aH
	af = aH
	goto d
N:
	if bi == 0 {
		goto a0
	}
	goto p
i:
	bf = 286
	q = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	if q == 0 {
		d = bf
		goto a
	}
	d4 = m.G12
	if q == d4 {
		goto O
	}
	d5 = m.G11
	if q == d5 {
		goto O
	}
	d6 = m.G5
	if q != d6 {
		goto a7
	}
O:
	d7 = m.G12
	aE = base.B2i32(q == d7)
a8:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if aE < 0 {
		d = bf
		goto a
	}
	bi = aE
	goto N
aG:
	be = m.G1
	Fn4470(m, be+55374, 285, be+1187)
	a = m.M
	A = 0
	goto u
aH:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G33
	if aD == d0 {
		goto i
	}
	d1 = m.G34
	if aD != d1 {
		goto a9
	}
	if c == U {
		goto p
	}
	goto i
a9:
	d2 = m.G20
	if aD != d2 {
		goto i
	}
	if c == U {
		goto p
	}
	d3 = m.Env.PyUnicode_Equal(m, c, U)
	a = m.M
	bi = base.B2i32(d3 != 0)
	goto N
a7:
	d8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aE = d8
	goto a8
aK:
	ed = m.Env.PyObject_GetItem(m, g, bl)
	a = m.M
	D = ed
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	v = m.Env.PyObject_VectorcallMethod(m, ef, b+72, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	if v == 0 {
		d = 287
		goto a
	}
	eg = m.G30
	br = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bt == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == 0 {
		goto S
	}
	eh = m.G30
	ei = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, eh, v)
	a = m.M
	E = ei
T:
	if E != 0 {
		goto ba
	}
	c1 = v
	c2 = 287
	c3 = 0
	goto M
S:
	if bs == 0 {
		goto bb
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if ej != 0 {
		ek = m.G30
		el = Fn4683(m, ek, v)
		a = m.M
		E = el
		goto T
	}
bb:
	em = m.G30
	en = Fn4684(m, em, v)
	a = m.M
	E = en
	goto T
ba:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		e = E
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		e = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = E
	goto b
bc:
	eS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[198])))
	eT = m.G5
	if W != eT {
		goto bd
	}
	eU = m.G5
	if c != eU {
		goto k
	}
z:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G9
	e5 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[195])))
	if bV == e4 {
		goto bf
	}
	e6 = m.G32
	if bV != e6 {
		goto bg
	}
bf:
	e7 = Fn4655(m, g, bW)
	a = m.M
	H = e7
bh:
	if H != 0 {
		goto bi
	}
	bX = 0
	N = f
	O = bX
	P = 291
	Q = bX
	goto q
U:
	if bA == 0 {
		goto bc
	}
	goto y
j:
	bx = 288
	r = m.Env.PyObject_RichCompare(m, c, V, int32(2))
	a = m.M
	if r == 0 {
		d = bx
		goto a
	}
	ev = m.G12
	if r == ev {
		goto V
	}
	ew = m.G11
	if r == ew {
		goto V
	}
	ex = m.G5
	if r != ex {
		goto bj
	}
V:
	ey = m.G12
	aG = base.B2i32(r == ey)
bk:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	if aG < 0 {
		d = bx
		goto a
	}
	bA = aG
	goto U
a1:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = m.G33
	if aF == er {
		goto j
	}
	es = m.G34
	if aF != es {
		goto bl
	}
	if c == V {
		goto y
	}
	goto j
bl:
	et = m.G20
	if aF != et {
		goto j
	}
	if c == V {
		goto y
	}
	eu = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	bA = base.B2i32(eu != 0)
	goto U
bj:
	ez = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aG = ez
	goto bk
a4:
	eE = m.Env.PyObject_GetItem(m, g, bD)
	a = m.M
	F = eE
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aI = m.Env.PyObject_VectorcallMethod(m, eG, b+72, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto Y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if aI == 0 {
		d = 289
		goto a
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		R = aI
		S = 289
		T = 0
		goto t
	}
	eH = m.G20
	bI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bI {
		goto bm
	}
	eI = m.G20
	*(*int32)(unsafe.Add(a, uint32(eI))) = bI + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aI
	eJ = m.G20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eJ
	eK = m.G9
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	if bL == 0 {
		goto Z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto Z
	}
	eL = m.G9
	eM = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, eL, o)
	a = m.M
	G = eM
aa:
	if G != 0 {
		goto bn
	}
	bN = 0
	N = o
	O = bN
	P = 289
	Q = bN
	goto q
Z:
	if bK == 0 {
		goto bo
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if eN != 0 {
		eO = m.G9
		eP = Fn4683(m, eO, o)
		a = m.M
		G = eP
		goto aa
	}
bo:
	eQ = m.G9
	eR = Fn4684(m, eQ, o)
	a = m.M
	G = eR
	goto aa
bn:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		e = G
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		e = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = G
	goto b
bp:
	fF = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[199])))
	fG = m.G5
	if Y != fG {
		goto bq
	}
	fH = m.G5
	if c != fH {
		goto l
	}
A:
	cn = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[200])))
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[201])))
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fR, aN, fS)
	a = m.M
	if Z == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		k = Z
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	k = Z
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gp = m.G9
	gq = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[202])))
	if cZ == gp {
		goto bs
	}
	gr = m.G32
	if cZ != gr {
		goto bt
	}
bs:
	gs = Fn4655(m, g, c0)
	a = m.M
	l = gs
bu:
	aR = 0
	aS = 293
	if l != 0 {
		goto aW
	}
	c1 = k
	c2 = aS
	c3 = aR
	goto M
ac:
	if bT == 0 {
		goto bp
	}
	goto z
k:
	bQ = 290
	s = m.Env.PyObject_RichCompare(m, c, W, int32(2))
	a = m.M
	if s == 0 {
		d = bQ
		goto a
	}
	eZ = m.G12
	if s == eZ {
		goto ad
	}
	e0 = m.G11
	if s == e0 {
		goto ad
	}
	e1 = m.G5
	if s != e1 {
		goto bv
	}
ad:
	e2 = m.G12
	aK = base.B2i32(s == e2)
bw:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto ae
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if aK < 0 {
		d = bQ
		goto a
	}
	bT = aK
	goto ac
bd:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G33
	if aJ == eV {
		goto k
	}
	eW = m.G34
	if aJ != eW {
		goto bx
	}
	if c == W {
		goto z
	}
	goto k
bx:
	eX = m.G20
	if aJ != eX {
		goto k
	}
	if c == W {
		goto z
	}
	eY = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	bT = base.B2i32(eY != 0)
	goto ac
bv:
	e3 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aK = e3
	goto bw
bg:
	e8 = m.Env.PyObject_GetItem(m, g, bW)
	a = m.M
	H = e8
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	h = m.Env.PyObject_VectorcallMethod(m, fa, b+72, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto af
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		goto ag
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	if h == 0 {
		d = 291
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fc = m.G34
	if fb != fc {
		goto by
	}
	fd = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	fe = m.G34
	if b2 != fe {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(b3) {
		goto bz
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = ff * (1 - b3&3)
	if b4 != 0 {
		goto bA
	}
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		aV = b5
		goto w
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	aV = b7
	goto w
ah:
	R = h
	S = 291
	T = 0
	goto t
m:
	if X != 0 {
		aV = X
		goto w
	}
	goto ah
by:
	fD = m.G5
	fE = m.Env.PyNumber_Or(m, h, fD)
	a = m.M
	X = fE
	goto m
B:
	ce = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if ce == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+60))
	if cf == 0 {
		goto n
	}
	fp = m.G38
	fq = m.G5
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, h, fq)
	a = m.M
	if fp != cg {
		X = cg
		goto m
	}
	fr = m.G38
	ch = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ch {
		goto n
	}
	fs = m.G38
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ci
	if ci != 0 {
		goto n
	}
	ft = m.G38
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	fu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	fw = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+95158, b)
	a = m.M
	goto ah
ai:
	fm = m.G34
	cc = *(*int32)(unsafe.Add(a, uint32(fm)+48))
	if cc == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+60))
	if cd == 0 {
		goto B
	}
	fn = m.G5
	fo = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, fn)
	a = m.M
	X = fo
	goto m
bz:
	fk = m.G5
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+8)))
	if fl&1 == 0 {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb <= 1073741823 {
		goto bB
	}
	e = h
	goto b
bA:
	fg = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	if 15 < uint32(b8) {
		goto ai
	}
	fh = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	b9 = fi * (1 - b8&3)
	if b9 != 0 {
		goto bC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if ca <= 1073741823 {
		goto bD
	}
	e = h
	goto b
bC:
	fj = m.Env.PyLong_FromSsize_t(m, b9|b4)
	a = m.M
	X = fj
	goto m
bD:
	aU = ca + 1
	goto J
bB:
	aU = cb + 1
	goto J
bE:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[203])))
	cr = Fn4662(m, c, fX)
	a = m.M
	if 0 <= cr {
		goto bF
	}
	d = 294
	goto a
aj:
	if cm == 0 {
		goto bE
	}
	goto A
l:
	cj = 292
	t = m.Env.PyObject_RichCompare(m, c, Y, int32(2))
	a = m.M
	if t == 0 {
		d = cj
		goto a
	}
	fM = m.G12
	if t == fM {
		goto ak
	}
	fN = m.G11
	if t == fN {
		goto ak
	}
	fO = m.G5
	if t != fO {
		goto bG
	}
ak:
	fP = m.G12
	aM = base.B2i32(t == fP)
bH:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto al
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if aM < 0 {
		d = cj
		goto a
	}
	cm = aM
	goto aj
bq:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = m.G33
	if aL == fI {
		goto l
	}
	fJ = m.G34
	if aL != fJ {
		goto bI
	}
	if c == Y {
		goto A
	}
	goto l
bI:
	fK = m.G20
	if aL != fK {
		goto l
	}
	if c == Y {
		goto A
	}
	fL = m.Env.PyUnicode_Equal(m, c, Y)
	a = m.M
	cm = base.B2i32(fL != 0)
	goto aj
bG:
	fQ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aM = fQ
	goto bH
br:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto am
	}
	fT = m.G15
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cp, fU)
	a = m.M
	if fV != 0 {
		goto bJ
	}
	d = 293
	goto a
am:
	cq = Fn4473(m, aN)
	a = m.M
	if cq != 0 {
		k = cq
		goto ab
	}
	d = 293
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bF:
	if cr == 0 {
		goto bK
	}
	fY = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[204])))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if ct == 0 {
		goto bL
	}
	f0 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, f, cs)
	a = m.M
	j = f0
bM:
	if j != 0 {
		goto bN
	}
	d = 295
	goto a
an:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if cI != 0 {
		goto bO
	}
	if 1073741823 < w {
		goto ao
	}
	cJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[205])))
	n = Fn4462(m, gg)
	a = m.M
	if n == 0 {
		d = an
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G9
	gi = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[206])))
	if cK == gh {
		goto bP
	}
	gj = m.G32
	if cK != gj {
		goto bQ
	}
bP:
	gk = Fn4655(m, g, cL)
	a = m.M
	K = gk
bR:
	if K == 0 {
		goto bS
	}
	gm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = m.G21
	if gm == gn {
		goto bT
	}
	aQ = 0
	cQ = b + 76
	cR = -2147483647
	aa = n
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	u = Fn4463(m, aa, cQ, cR, 0)
	a = m.M
	Fn4440(m, aQ)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto ap
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		goto aq
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	if cV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	if u == 0 {
		d = an
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	if ab == 1073741823 {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		e = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = u
	goto b
bK:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[207])))
	J = Fn4462(m, ge)
	a = m.M
	if J != 0 {
		goto bV
	}
	d = 296
	goto a
bL:
	f1 = m.Env.PyObject_GetAttr(m, f, cs)
	a = m.M
	j = f1
	goto bM
bN:
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cu + 1
bW:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G9
	f3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[206])))
	if cv == f2 {
		goto bX
	}
	f4 = m.G32
	if cv != f4 {
		goto bY
	}
bX:
	f5 = Fn4655(m, g, cw)
	a = m.M
	I = f5
bZ:
	if I != 0 {
		goto b0
	}
	cx = 0
	x = j
	ac = cx
	ad = 295
	ae = j
	af = cx
	goto d
bY:
	f6 = m.Env.PyObject_GetItem(m, g, cw)
	a = m.M
	I = f6
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	i = m.Env.PyObject_VectorcallMethod(m, f8, b+72, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto ar
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto as
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto at
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	an = 295
	if i == 0 {
		d = an
		goto a
	}
	f9 = m.G12
	if i == f9 {
		goto au
	}
	ga = m.G11
	if i == ga {
		goto au
	}
	gb = m.G5
	if i != gb {
		goto b1
	}
au:
	gc = m.G12
	cI = base.B2i32(i == gc)
	goto an
b1:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cE <= cF {
		cI = cF
		goto an
	}
	aX = i
	aY = cE
	aZ = 295
	a0 = 0
	goto G
bV:
	ao = Fn4685(m, J, c)
	a = m.M
	if ao == 0 {
		R = J
		S = 296
		T = 0
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		e = ao
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		e = ao
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = ao
	goto b
bQ:
	gl = m.Env.PyObject_GetItem(m, g, cL)
	a = m.M
	K = gl
	goto bR
bO:
	if 1073741823 < w {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	e = i
	goto b
bS:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		d = an
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	cY = 295
	if cX != 0 {
		d = cY
		goto a
	}
	dq = cY
	dr = n
	goto aN
bT:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cM {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cM + 1
b2:
	cN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cN {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cN + 1
b3:
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto av
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	aQ = aP
	cQ = b + 72
	cR = 2
	aa = aO
	goto bU
bt:
	gt = m.Env.PyObject_GetItem(m, g, c0)
	a = m.M
	l = gt
	goto bu
aw:
	if 1073741823 < aT {
		p = ap
		goto x
	}
	c8 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		p = ap
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = ap
	goto x
aX:
	c7 = m.Env.PySequence_Tuple(m, l)
	a = m.M
	if c7 != 0 {
		goto b4
	}
	x = k
	ac = l
	ad = aS
	ae = aR
	af = 0
	goto d
aY:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	aT = c6
	ap = l
	goto aw
b4:
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = gw
	ap = c7
	goto aw
K:
	if da == 0 {
		goto b5
	}
	gy = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if gy != 0 {
		gz = Fn4683(m, k, p)
		a = m.M
		L = gz
		goto L
	}
b5:
	gA = Fn4684(m, k, p)
	a = m.M
	L = gA
	goto L
aZ:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ax
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		e = L
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		e = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = L
	goto b
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, eH, b, d, bH, bI, e, bJ, bK, bL, aT, aU, bM, bN, eI, eJ int32
	var eK, al, bO, am, aV, F, bP, bQ, an, bR, eL, eM, eN, ao, eO, eP int32
	var eQ, ap, bS, bT, eR, bU, eS, bV, eT, eU, c, X, eV, eW, eX, eY int32
	var bW, bX, bY, aq, eZ, aW, x, e0, bZ, aX, b0, aY, b1, e1, G, o int32
	var p, i, b2, e2, e3, e4, b3, b4, b5, e5, e6, e7, ar, e8, b6, e9 int32
	var b7, fa, fb, y, H, b8, b9, fc, fd, I, ca, cb, cc, cd, ce, cf int32
	var aZ, cg, a0, fe, ff, fg, ch, ci, cj, ck, fh, Y, a1, cl, cm, J int32
	var fi, fj, a2, K, Z, cn, co, cp, cq, cr, a3, cs, ct, cu, aa, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, a4, cE, as, a5, a6, cF, at, cG int32
	var fk, fl, fm, fn, cH, fo, cI, fp, fq, au, g, s, av, cJ, fr, fs int32
	var ft, fu, cK, fv, cL, fw, fx, f, L, aw, fy, fz, fA, fB, fC, fD int32
	var fE, ab, cM, cN, a7, fF, a8, cO, cP, t, a9, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, cQ, cR, cS, ax, cT, fQ, fR, fS, fT, cU, fU int32
	var cV, fV, fW, ba, ac, cW, bb, cX, fX, fY, cY, bc, cZ, fZ, N, bd int32
	var c0, c1, c2, be, c3, c4, z, c5, c6, c7, u, O, f0, c8, f1, f2 int32
	var bf, f3, f4, f5, f6, c9, bg, da, db, dc, dd, de, df, dg, P, Q int32
	var R, A, B, dh, ad, ae, di, dj, dk, ay, dl, dm, q, af, az, dn int32
	var do, v, dp, f7, C, w, f8, dq, f9, ga, gb, gc, gd, bh, dr, ds int32
	var bi, ge, dt, bj, du, gf, gg, bk, dv, bl, gh, dw, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, aA, h, bm, bn, ag, aB, gu, dx, dy int32
	var dz, dA, aC, gv, dB, dC, gw, bo, dD, bp, gx, aD, j, bq, aE, D int32
	var aF, dE, dF, gy, aG, dG, aH, aI, aJ, gz, dH, gA, dI, gB, dJ, gC int32
	var br, bs, bt, bu, dK, gD, dL, dM, gE, dN, r, dO, gF, gG, dP, dQ int32
	var gH, gI, ah, dR, dS, dT, dU, dV, gJ, gK, ai, dW, dX, S, dY, dZ int32
	var aK, k, l, n, d0, aL, d1, d2, d3, d4, d5, d6, d7, d8, d9, bv int32
	var bw, bx, by, bz, bA, bB, bC, T, bD, bE, U, bF, V, bG, aM, ea int32
	var eb, aN, ec, ed, ee, ef, aO, eg, eh, ei, ej, ek, el, em, aj, aP int32
	var ak, aQ, aR, en, eo, ep, eq, er, es, et, eu, aS, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, E int32
	_, _, _, _, _, _, _, _, _ = eN, eQ, e4, e7, fm, ft, fP, fS, gw
	W = 0
	eH = m.G0
	b = eH - 176
	m.G0 = b
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == W {
		E = W
		goto b
	}
	bH = 1
	if bH < l2 {
		goto as
	}
	bI = bH
at:
	e = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if e != 0 {
		goto au
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		E = W
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK == 0 {
		eB = W
		goto G
	}
	E = W
b:
	m.G0 = b + 176
	return E
c:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	eG = m.G1
	Fn5134(m, eG+61968, 454, eG+2003)
	a = m.M
	E = 0
	goto b
G:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = eB
	goto b
au:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	if l3 == bL {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT <= -1 {
		goto c
	}
	if aT == 0 {
		goto J
	}
	if l2 == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	bN = 0
	eI = m.G1
	eJ = Fn5294(m, l3, l1+l2<<2, b+144, d, b+132, bN, aT, eI+62013, 1)
	a = m.M
	if eJ < bN {
		goto aw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = eK
ax:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 1
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
az:
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if an != 0 {
		goto aA
	}
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 51033
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bR+55760, b+32)
	a = m.M
aB:
	X = 0
	bw = X
	bx = X
	by = X
	bz = X
	bA = 455
	bB = X
L:
	bC = bw
	T = bx
	bD = d
	bE = by
	U = bz
	bF = bA
	V = bB
	bG = e
M:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aM == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aO == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	em = m.G1
	Fn5134(m, em+61968, bF, em+2003)
	a = m.M
	aj = bC
	aP = bD
	ak = bE
	aQ = 0
	aR = bG
aC:
	en = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	if ak == 0 {
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < er {
		goto r
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = es
	if es != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aS == 0 {
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ev {
		goto t
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew
	if ew != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto P
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		E = aQ
		goto b
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		E = aQ
		goto b
	}
	eB = aQ
	goto G
as:
	bI = l2
	goto at
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eV = m.G12
	if c == eV {
		goto Q
	}
	eW = m.G11
	if c == eW {
		goto Q
	}
	eX = m.G5
	if c != eX {
		goto aE
	}
Q:
	eY = m.G12
	bY = base.B2i32(c == eY)
aF:
	if bY == 0 {
		goto aG
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aW = eZ
aH:
	x = *(*int32)(unsafe.Add(a, uint32(aW)))
	if x == 0 {
		goto aI
	}
	e0 = m.G5
	if x != e0 {
		goto aJ
	}
aI:
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bZ != 0 {
		aW = bZ
		goto aH
	}
	aX = 0
	G = aX
	o = aX
	p = aX
aK:
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if i != 0 {
		goto aL
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2 + 51033
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, b2+55760, b+112)
	a = m.M
	a5 = 458
	a6 = 0
R:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	q = a5
	af = a6
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	f7 = m.G29
	if dp != 0 {
		goto aM
	}
	k = v
	l = q
	n = 0
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = G
	if aL == 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	d5 = 0
	if p == d5 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bw = af
	bx = d5
	by = c
	bz = k
	bA = l
	bB = n
	goto L
aA:
	eR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[209])))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bV == 0 {
		goto aN
	}
	eT = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, an, bU)
	a = m.M
	c = eT
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto aD
	}
	goto aB
aw:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 62013
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 95378
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ao+94797, b)
	a = m.M
	goto c
J:
	if l2 < 1 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	am = al
	goto ax
aN:
	eU = m.Env.PyObject_GetAttr(m, an, bU)
	a = m.M
	c = eU
	goto aO
S:
	bv = 0
	bw = bv
	bx = d8
	by = c
	bz = bv
	bA = d9
	bB = bv
	goto L
aE:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aF
	}
	d8 = bW
	d9 = 456
	goto S
T:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	ay = 458
	if ad == dk {
		q = ay
		af = ae
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		q = ay
		af = ae
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		q = ay
		af = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	q = ay
	af = ae
	goto g
V:
	ad = 0
	goto T
e:
	av = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if av != 0 {
		goto aQ
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ + 51033
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, cJ+55760, b+64)
	a = m.M
	A = 0
	B = 466
d:
	dh = 0
	bC = g
	T = A
	bD = d
	bE = c
	U = dh
	bF = B
	V = dh
	bG = s
	goto M
aG:
	at = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if at != 0 {
		goto aR
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 51033
	fk = m.G16
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, cG+55760, b+48)
	a = m.M
aS:
	d8 = 0
	d9 = 465
	goto S
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1 + 1
aU:
	e1 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	G = x
	o = aY
	p = e1
	goto aK
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		ar = i
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b4 != 0 {
		ar = b4
		goto W
	}
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5 + 51033
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, b5+55760, b+128)
	a = m.M
	goto V
W:
	e8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[210])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b7 == 0 {
		goto aV
	}
	fa = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, ar, b6)
	a = m.M
	y = fa
aW:
	if y == 0 {
		goto V
	}
	H = m.Env.PyNumber_Add(m, y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	if H == 0 {
		ad = y
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto X
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	I = m.Env.PyObject_VectorcallMethod(m, fd, b+144, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	if I != 0 {
		goto aX
	}
	a5 = 458
	a6 = ce
	goto R
aV:
	fb = m.Env.PyObject_GetAttr(m, ar, b6)
	a = m.M
	y = fb
	goto aW
aX:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		a0 = aZ
		goto aY
	}
	cg = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	a0 = cg
aY:
	fe = m.G5
	if c == fe {
		K = cf
		Z = a0
		goto y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+87)))
	if fg&1 == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = int32(uint32(ch) >> 3)
	switch ci {
	case 0:
		K = ci
		Z = a0
		goto y
	case 1:
		goto a0
	default:
	}
	fh = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	J = fh
h:
	if J == -1 {
		goto aa
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	K = J
	Z = fi
y:
	if 1073741823 < Z {
		goto ab
	}
	cn = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = co + K
	cq = 0
	if cq < cp {
		goto a1
	}
	cr = cq
a2:
	if K < 0 {
		goto a3
	}
	a3 = K
a4:
	cs = co - a3
	ct = 0
	if ct < cs {
		goto a5
	}
	cu = ct
a6:
	aa = m.Env.PyTuple_FromArray(m, e+a3<<2+16, cu)
	a = m.M
	if aa != 0 {
		goto a7
	}
	as = 459
z:
	a5 = as
	a6 = I
	goto R
a8:
	a4 = 459
	if 1073741823 < a2 {
		as = a4
		goto z
	}
	cE = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		as = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = a4
	goto z
aa:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if fj != 0 {
		goto a8
	}
	K = -1
	Z = a2
	goto y
aZ:
	Y = m.Env.PyNumber_Index(m, c)
	a = m.M
	if Y == 0 {
		goto aa
	}
	a1 = Fn5330(m, Y)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		J = a1
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		J = a1
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = a1
	goto h
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ch&2 != 0 {
		goto a9
	}
	ck = cj
ba:
	J = ck
	goto h
a9:
	ck = 0 - cj
	goto ba
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	if o == cx {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if p == 0 {
		g = I
		s = aa
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		g = I
		s = aa
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		g = I
		s = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = I
	s = aa
	goto e
a1:
	cr = cp
	goto a2
a3:
	a3 = cr
	goto a4
a5:
	cu = cs
	goto a6
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g = au
	s = e
	goto e
aR:
	fn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[210])))
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cI == 0 {
		goto bc
	}
	fp = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, at, cH)
	a = m.M
	au = fp
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	if au != 0 {
		goto bb
	}
	goto aS
bc:
	fq = m.Env.PyObject_GetAttr(m, at, cH)
	a = m.M
	au = fq
	goto bd
aQ:
	fu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[212])))
	fv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cL == 0 {
		goto be
	}
	fw = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, av, cK)
	a = m.M
	f = fw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	L = 466
	aw = 0
	if f == aw {
		A = aw
		B = L
		goto d
	}
	fy = m.G5
	if f != fy {
		goto bg
	}
	fz = m.G1
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+55662)
	a = m.M
	A = aw
	B = L
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, av, cK)
	a = m.M
	f = fx
	goto bf
bg:
	fC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fD = m.G9
	if fC != fD {
		goto bh
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if fE != 1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	t = f
i:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	fG = m.Env.PyDict_Update(m, t, d)
	a = m.M
	if -1 < fG {
		goto bj
	}
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_ExceptionMatches(m, fI)
	a = m.M
	if fJ == 0 {
		A = a9
		B = L
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = m.G1
	fN = m.G10
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, fM+50431, b+80)
	a = m.M
	A = a9
	B = L
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	fF = m.G9
	a8 = Fn5122(m, fF, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	if a8 == a7 {
		A = a7
		B = L
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	t = a8
	goto i
bi:
	ab = m.Env.PyDict_Copy(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	if ab == 0 {
		A = aw
		B = L
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cM <= 1073741823) {
		t = ab
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		t = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = ab
	goto i
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	ax = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ax != 0 {
		goto bk
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT + 51033
	fQ = m.G16
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cT+55760, b+96)
	a = m.M
	P = cS
	Q = 467
	R = 0
f:
	bC = g
	T = P
	bD = t
	bE = c
	U = 0
	bF = Q
	V = R
	bG = s
	goto M
bk:
	fT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[213])))
	fU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cV == 0 {
		goto bl
	}
	fV = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, ax, cU)
	a = m.M
	ba = fV
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	ac = 467
	cW = 0
	if ba == cW {
		goto j
	}
	bb = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	if bb == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = am
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = m.G31
	if fX != fY {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cY + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	cZ = g
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	N = m.Env.PyNumber_Add(m, fZ, cZ)
	a = m.M
	if N == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	be = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	z = m.Env.PyNumber_Add(m, N, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	if z != 0 {
		goto br
	}
	P = N
	Q = ac
	R = c2
	goto f
bl:
	fW = m.Env.PyObject_GetAttr(m, ax, cU)
	a = m.M
	ba = fW
	goto bm
j:
	P = cW
	Q = ac
	R = 0
	goto f
bo:
	bc = m.Env.PySequence_Tuple(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	if bc == 0 {
		goto j
	}
	cZ = bc
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	c7 = 0
	u = m.Env.PyDict_Copy(m, t)
	a = m.M
	if u == 0 {
		P = 0
		Q = ac
		R = c7
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c8 == 0 {
		goto bs
	}
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+12646)
	a = m.M
	if f2 != 0 {
		goto C
	}
	bf = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, O, z, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	da = bf
bu:
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	aj = g
	aP = t
	ak = c
	aQ = da
	aR = s
	goto aC
bs:
	bg = m.Env.PyObject_Call(m, O, z, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	if bg == 0 {
		P = u
		Q = ac
		R = c7
		goto f
	}
	da = bg
	goto bu
C:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c9
	P = u
	Q = ac
	R = c9
	goto f
bt:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		goto C
	}
	f4 = m.G1
	f5 = m.G14
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+45831)
	a = m.M
	goto C
aM:
	C = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f7)))
	if C == w {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if dq&67108864 == 0 {
		goto bv
	}
	f9 = Fn5141(m, C, w)
	a = m.M
	bk = f9
al:
	if bk == 0 {
		k = v
		l = q
		n = 0
		goto a
	}
D:
	dv = m.G1
	Fn5134(m, dv+61968, q, dv+2003)
	a = m.M
	Fn5345(m, aq, b+172, b+164, b+168)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G20
	if bl != gh {
		goto bw
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		h = c
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
	h = c
am:
	bm = 463
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == -1 {
		k = v
		l = bm
		n = h
		goto a
	}
	ag = b + 159
	aB = bn
bx:
	gu = m.G1
	dx = 100
	dy = base.I32_div_s(aB, dx)
	dz = aB - dy*dx
	dA = dz >> 31
	aC = dz ^ dA - dA
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(gu+266576+aC<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ag+-3))) = uint16(gv)
	dB = ag + -2
	if 198 < uint32(aB+99) {
		ag = dB
		aB = dy
		goto bx
	}
	dC = ag + -3
	gw = base.B2i32(uint32(aC) < 10)
	if uint32(aC) < 10 {
		goto by
	}
	bo = dC
bz:
	dD = b + 158 - bo
	if -1 < bn {
		aD = bo
		j = dD
		goto bA
	}
	if uint32(aC) < 10 {
		goto bB
	}
	bp = ag + -4
bC:
	gx = 45
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gx)
	aD = bp
	j = dD + 1
bA:
	if j == 1 {
		goto bD
	}
	bq = 0
	if bq < j {
		goto bE
	}
	aE = bq
bF:
	D = m.Env.PyUnicode_New(m, aE, int32(127))
	a = m.M
	if D == 0 {
		k = bq
		l = bm
		n = h
		goto a
	}
	aF = aE - j
	dE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dE&32 == 0 {
		goto bG
	}
	if dE&64 != 0 {
		goto bH
	}
	dF = 28
bI:
	aG = D + dF
bJ:
	if aF < 1 {
		goto an
	}
	if aF == 0 {
		goto an
	}
	base.MemoryFill(m, aG, int32(32), aF)
an:
	if j < 1 {
		r = D
		goto E
	}
	dG = j & 3
	if uint32(j) < 4 {
		bs = 0
		goto bK
	}
	aH = 0
bL:
	aI = aG + aF + aH
	aJ = aD + aH
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(gz)
	dH = 1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dH))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dH))) = uint8(gA)
	dI = 2
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dI))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dI))) = uint8(gB)
	dJ = 3
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dJ))) = uint8(gC)
	br = aH + 4
	if j&2147483644 != br {
		aH = br
		goto bL
	}
	if dG == 0 {
		r = D
		goto E
	}
	bs = br
bK:
	bt = aG + (bs + aE - j)
	bu = aD + bs
	dK = dG
bM:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(gD)
	dL = 1
	dM = dK + -1
	if dM != 0 {
		bt = bt + dL
		bu = bu + dL
		dK = dM
		goto bM
	}
	r = D
E:
	dO = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	dP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	dQ = 461
	gH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = Fn5348(m, b+144, 4, gH+gI+78, dP<<25>>31+int32(uint32(dP)>>2)&7)
	a = m.M
	if ah != 0 {
		goto bN
	}
	k = r
	l = dQ
	n = h
	goto a
bv:
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+84))
	if -1 < gb {
		goto k
	}
	if -1 < dq {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if gc&1073741824 == 0 {
		goto k
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if gd&64 == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bh == 0 {
		goto bO
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 1 <= dr {
		goto bP
	}
	k = v
	l = q
	n = 0
	goto a
k:
	gg = m.Env.PyErr_GivenExceptionMatches(m, C, w)
	a = m.M
	bk = gg
	goto al
bO:
	bj = C
bQ:
	if bj == 0 {
		goto bR
	}
	du = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if du == w {
		goto D
	}
	bj = du
	goto bQ
bP:
	ds = dr
	bi = bh + 16
bS:
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ge == w {
		goto D
	}
	dt = ds + -1
	if dt != 0 {
		ds = dt
		bi = bi + 4
		goto bS
	}
	k = v
	l = q
	n = 0
	goto a
bR:
	gf = m.G18
	bk = base.B2i32(w == gf)
	goto al
bw:
	gi = m.G34
	if bl != gi {
		goto bT
	}
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+44))
	gl = m.T0[gk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aA = gl
ao:
	if aA != 0 {
		h = aA
		goto am
	}
	k = v
	l = 463
	n = 0
	goto a
bT:
	gm = m.G33
	if bl == gm {
		gn = m.G33
		gp = *(*int32)(unsafe.Add(a, uint32(gn)+44))
		gq = m.T0[gp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aA = gq
		goto ao
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[216])))
	gt = m.Env.PyObject_Format(m, c, gs)
	a = m.M
	aA = gt
	goto ao
by:
	bo = dB
	goto bz
bB:
	bp = dC
	goto bC
bD:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	dN = m.Env.PyUnicode_FromOrdinal(m, gE)
	a = m.M
	if dN == 0 {
		k = v
		l = bm
		n = h
		goto a
	}
	r = dN
	goto E
bE:
	aE = j
	goto bF
bG:
	gy = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aG = gy
	goto bJ
bH:
	dF = 20
	goto bI
bN:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	gJ = m.G10
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ai = Fn5122(m, gK, b+140, -2147483647)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if ai == 0 {
		aK = dV
		goto F
	}
	S = 0
	Fn5167(m, ai, S, S, S)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		aK = S
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		aK = S
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aK = S
F:
	k = 0
	l = dQ
	n = aK
	goto a
}
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fh, d, fi, bf, bg, cg, bh, fj, fk, ac, aE, fl, fm, fn, aF int32
	var ch, ad, ci, bi, p, cj, bj, aG, fo, fp, fq, ck, cl, cm, aH, b int32
	var bk, Q, bl, t, bm, R, bn, S, bo, g, bp, cn, fr, fs, co, cp int32
	var cq, cr, cs, aI, ft, ct, bq, k, aJ, T, u, fu, fv, cu, fw, br int32
	var cv, bs, cw, bt, cx, bu, cy, cz, fx, fy, fz, cA, cB, cC, cD, cE int32
	var cF, fA, fB, fC, fD, cG, cH, cI, cJ, cK, fE, fF, cL, cM, cN, aK int32
	var fG, cO, h, aL, bv, K, L, C, U, fH, fI, cP, fJ, bw, cQ, bx int32
	var cR, cS, by, bz, cT, cU, fK, fL, fM, cV, cW, cX, fN, fO, fP, D int32
	var aM, cY, cZ, al, N, c0, c1, c2, fQ, fR, c3, c4, c5, c6, aN, fS int32
	var c7, bA, i, aO, ae, af, fT, fU, c8, fV, bB, c9, bC, da, bD, db int32
	var bE, dc, dd, fW, fX, fY, de, df, dg, dh, di, O, dj, dk, dl, dm int32
	var dn, fZ, f0, f1, f2, f3, do, f4, f5, am, dp, dq, dr, f6, ds, f7 int32
	var dt, du, dv, f8, dw, f9, ga, q, r, c, gb, dx, gc, gd, ge, gf int32
	var ao, aP, gg, bF, dy, gh, dz, gi, gj, dA, aQ, dB, gk, gl, dC, gm int32
	var gn, dD, dE, dF, aR, gp, dG, bG, l, aS, dH, aT, Z, V, gq, gr int32
	var dI, gs, bH, dJ, bI, dK, bJ, dL, bK, dM, dN, gt, gu, gv, dO, dP int32
	var dQ, bL, v, dR, dS, dT, an, e, ap, gw, dU, gx, gy, bM, dV, gz int32
	var dW, W, gA, gB, gC, gD, gE, aU, dX, dY, gF, dZ, gG, aV, bN, d0 int32
	var d1, d2, d3, d4, aq, d5, bO, bP, bQ, gH, gI, d6, d7, gJ, bR, d8 int32
	var gK, d9, X, gL, gM, gN, gO, gP, aW, ea, eb, gQ, gR, gS, gT, gU int32
	var ec, gV, bS, gW, gX, gY, bT, gZ, g0, bU, g1, g2, ed, g3, bV, g4 int32
	var g5, bW, ee, g6, aX, g7, ef, g8, eg, g9, bX, ha, hb, aY, hc, eh int32
	var hd, he, bY, hf, Y, hg, hh, hi, hj, hk, aZ, ei, ej, bZ, b0, aa int32
	var ek, hl, hm, f, el, em, a0, hn, en, eo, ep, b1, ar, b2, eq, er int32
	var es, et, eu, ho, ev, ew, b3, as, b4, ex, ey, b5, at, b6, ez, eA int32
	var P, eB, a1, a2, eC, eD, b7, b8, b9, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, a3, j, eP, eQ, hp, hq, hr, hs, eR, eS, ht, ca int32
	var eT, hu, hv, cb, a4, cc, cd, eU, eV, au, av, aw, n, E, s, F int32
	var G, H, I, o, J, eW, eX, eY, eZ, e0, e1, w, x, y, z, A int32
	var B, e2, hw, ce, a5, a6, a7, a8, a9, ba, e3, ax, ay, ag, az, ah int32
	var ai, aj, e4, e5, e6, e7, e8, e9, fa, fb, bb, bc, bd, fc, fd, ak int32
	var ab, be, fe, ff, fg, aA, aB int32
	var hx int64
	var hy, hz, aC, aD float64
	_, _, _, _ = fn, fq, fP, f3
	cf = 0
	fh = m.G0
	d = fh - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cf
	fi = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = hx
	if l3 == cf {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto g
	}
	if bf == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG + 59370
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG + 4379
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG + 95378
	fo = m.G10
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aG+94797, d+32)
	a = m.M
g:
	fg = m.G1
	Fn5134(m, fg+59360, 756, fg+2003)
	a = m.M
	aA = 0
	aB = d
j:
	m.G0 = aB + 96
	return aA
k:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if be == 0 {
		aA = ak
		aB = ab
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		aA = ak
		aB = ab
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		aA = ak
		aB = ab
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = ak
	aB = ab
	goto j
N:
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		ak = bb
		ab = bc
		goto k
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		ak = bb
		ab = bc
		goto k
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ak = bb
	ab = bc
	goto k
l:
	if ah == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if az == 0 {
		ak = ax
		ab = ay
		goto k
	}
	bb = ax
	bc = ay
	bd = az
	goto N
O:
	if 1073741823 < ce {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	e3 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = a5
	ay = d
	ag = a6
	az = a7
	ah = a8
	ai = a9
	aj = ba
	goto l
c:
	e2 = m.G1
	Fn5134(m, e2+59360, B, e2+2003)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = hw
	a5 = 0
	a6 = w
	a7 = x
	a8 = y
	a9 = z
	ba = A
	goto O
aA:
	aH = 0
	bk = cj
	bl = aH
	bm = ad
	bn = aH
	bo = aH
	bp = aH
	b = bk
	Q = bl
	t = bm
	R = bn
	S = bo
	g = bp
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fr = m.G30
	if cn == fr {
		goto aC
	}
	fs = m.G31
	if cn != fs {
		goto aD
	}
aC:
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		bq = co
		k = t
		aJ = co
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cp + 1
	cq = 0
	bq = cq
	k = t
	aJ = cq
P:
	T = bq
	u = 0
v:
	if aJ != 0 {
		goto aE
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fv = m.G30
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fu != fv {
		goto aF
	}
	if cu <= T {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fw+T<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(br)))
	if cv < 1073741824 {
		bt = br
		cx = cv
		goto Q
	}
	bu = br
R:
	a3 = T + 1
	j = bu
aG:
	if u == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	hp = m.G12
	if j == hp {
		goto S
	}
	hq = m.G11
	if j == hq {
		goto S
	}
	hr = m.G5
	if j != hr {
		goto aH
	}
S:
	hs = m.G12
	eS = base.B2i32(j == hs)
aI:
	if eS == 0 {
		T = a3
		u = j
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ht <= ca {
		goto aJ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca + 1
	hu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hu+ca<<2))) = j
	T = a3
	u = j
	goto v
aL:
	cm = m.G1
	Fn5134(m, cm+59360, 762, cm+2003)
	a = m.M
	bb = 0
	bc = d
	bd = ad
	goto N
aM:
	if ac == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto g
x:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci + 1
aN:
	bi = 0
	p = m.Env.PyList_New(m, bi)
	a = m.M
	if p == bi {
		goto aL
	}
	cj = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cj != 0 {
		goto aA
	}
	bj = 0
	w = bj
	x = ad
	y = bi
	z = bj
	A = bj
	B = 764
	goto c
L:
	if l2 != 1 {
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ch {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ch + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aF
	ad = aF
	goto x
M:
	bh = 0
	fj = m.G1
	fk = Fn5294(m, l3, l1+l2<<2, d+88, bh, d+84, l2, bf, fj+59370, bh)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if fk < bh {
		goto aM
	}
	if l2 != 0 {
		ad = ac
		goto x
	}
	if ac != 0 {
		ad = ac
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aE + 59370
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aE + 95378
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aE+94797, d+64)
	a = m.M
	goto g
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cg + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	goto M
d:
	eW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eW {
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	if eX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if n == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	w = E
	x = H
	y = J
	z = I
	A = F
	B = G
	goto c
i:
	n = au
	E = Q
	s = b
	F = g
	G = av
	H = t
	I = S
	o = aw
	J = R
	goto d
U:
	cc = 764
	cd = 0
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eU {
		au = k
		av = cc
		aw = cd
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eV
	if eV != 0 {
		au = k
		av = cc
		aw = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	au = k
	av = cc
	aw = cd
	goto i
aQ:
	if cb != 0 {
		a4 = cb
		goto U
	}
	au = k
	av = 764
	aw = 0
	goto i
aD:
	cr = 764
	cs = 0
	aI = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aI == 0 {
		n = 0
		E = Q
		s = b
		F = g
		G = cr
		H = t
		I = S
		o = cs
		J = R
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	if ct == 0 {
		au = aI
		av = cr
		aw = cs
		goto i
	}
	bq = -1
	k = aI
	aJ = ct
	goto P
V:
	goto aQ
m:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	if u == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fA = m.G12
	if b == fA {
		goto Y
	}
	fB = m.G11
	if b == fB {
		goto Y
	}
	fC = m.G5
	if b != fC {
		goto aR
	}
Y:
	fD = m.G12
	cH = base.B2i32(b == fD)
aS:
	if cH != 0 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if cI <= 1073741823 {
		goto aU
	}
	ax = p
	ay = d
	ag = Q
	az = b
	ah = R
	ai = S
	aj = g
	goto l
aE:
	cy = m.T0[aJ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cy != 0 {
		a3 = T
		j = cy
		goto aG
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto m
	}
	fx = m.G25
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn5158(m, cz, fy)
	a = m.M
	if fz != 0 {
		goto aV
	}
	cb = u
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cx + 1
	bu = bt
	goto R
aF:
	if cu <= T {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cw {
		bu = bs
		goto R
	}
	bt = bs
	cx = cw
	goto Q
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aR:
	cG = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto aS
	}
	w = Q
	x = b
	y = R
	z = S
	A = g
	B = 765
	goto c
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = m.G30
	if cK == fE {
		goto aW
	}
	fF = m.G31
	if cK != fF {
		goto aX
	}
aW:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		h = b
		aL = cL
		bv = cL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 1
	cN = 0
	h = b
	aL = cN
	bv = cN
Z:
	K = Q
	L = R
	C = S
	U = bv
B:
	if aL != 0 {
		goto aY
	}
	fH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fI = m.G30
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != fI {
		goto aZ
	}
	if cP <= U {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(fJ+U<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cQ < 1073741824 {
		cS = cQ
		by = bw
		goto aa
	}
	bz = bw
ab:
	D = bz
	aM = U + 1
a0:
	if L == 0 {
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	al = 0
	N = Fn5331(m, D, al, al)
	a = m.M
	if N != 0 {
		goto a1
	}
	n = 0
	E = K
	s = h
	F = g
	G = 768
	H = b
	I = C
	o = al
	J = D
	goto d
aU:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	ce = cJ
	a5 = p
	a6 = Q
	a7 = b
	a8 = R
	a9 = S
	ba = g
	goto O
ac:
	eO = 0
	n = eO
	E = eI
	s = eJ
	F = eM
	G = eN
	H = b
	I = eL
	o = eO
	J = eK
	goto d
ad:
	eI = eE
	eJ = eF
	eK = eG
	eL = eH
	eM = g
	eN = 767
	goto ac
aX:
	aK = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aK == 0 {
		w = Q
		x = b
		y = R
		z = S
		A = g
		B = 767
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	if cO == 0 {
		eE = Q
		eF = aK
		eG = R
		eH = S
		goto ad
	}
	h = aK
	aL = cO
	bv = -1
	goto Z
D:
	n = b7
	E = b8
	s = h
	F = g
	G = b9
	H = b
	I = N
	o = al
	J = D
	goto d
ae:
	gb = m.G5
	if c != gb {
		goto a2
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dx
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	ge = m.G6
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ao = Fn5122(m, gf, d+92, -2147483647)
	a = m.M
	aP = 776
	gg = m.G5
	if ao == dx {
		w = q
		x = b
		y = r
		z = gg
		A = g
		B = aP
		goto c
	}
	bF = 0
	Fn5167(m, ao, bF, bF, bF)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	gh = m.G5
	if 1073741823 < dy {
		w = q
		x = b
		y = r
		z = gh
		A = g
		B = aP
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	gi = m.G5
	if dz != 0 {
		w = q
		x = b
		y = r
		z = gi
		A = g
		B = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	gj = m.G5
	w = q
	x = b
	y = r
	z = gj
	A = g
	B = aP
	goto c
n:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if C != 0 {
		q = K
		r = L
		c = C
		goto ae
	}
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cX + 53824
	fN = m.G37
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cX+9457, d+16)
	a = m.M
	w = K
	x = b
	y = L
	z = 0
	A = g
	B = 775
	goto c
aY:
	cT = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cT != 0 {
		D = cT
		aM = U
		goto a0
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto n
	}
	fK = m.G25
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = Fn5158(m, cU, fL)
	a = m.M
	if fM == 0 {
		eE = K
		eF = h
		eG = L
		eH = C
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(by))) = cS + 1
	bz = by
	goto ab
aZ:
	if cP <= U {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h+16+U<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cR {
		bz = bx
		goto ab
	}
	cS = cR
	by = bx
	goto aa
a1:
	if C == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fQ = m.G30
	if c2 == fQ {
		goto a3
	}
	fR = m.G31
	if c2 != fR {
		goto a4
	}
a3:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		bA = c3
		i = b
		aO = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c4 + 1
	c5 = 0
	bA = c5
	i = b
	aO = c5
ag:
	ae = bA
	af = K
a5:
	if aO != 0 {
		goto a6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fU = m.G30
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fT != fU {
		goto a7
	}
	if c8 <= ae {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fV+ae<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c9 < 1073741824 {
		bD = bB
		db = c9
		goto ah
	}
	bE = bB
ai:
	di = ae + 1
	O = bE
a8:
	if af == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+56))
	if dm == 0 {
		goto a9
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn != 0 {
		goto ba
	}
a9:
	fZ = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+58379, d)
	a = m.M
	b7 = i
	b8 = O
	b9 = 770
	goto D
a4:
	c6 = 769
	aN = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aN == 0 {
		n = 0
		E = K
		s = h
		F = g
		G = c6
		H = b
		I = N
		o = al
		J = D
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if c7 == 0 {
		b7 = aN
		b8 = K
		b9 = c6
		goto D
	}
	bA = -1
	i = aN
	aO = c7
	goto ag
bb:
	f6 = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ds {
		goto bc
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = ds + 1
bc:
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = m.G5
	if 1073741823 < dv {
		K = O
		L = D
		C = f8
		U = aM
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	f9 = m.G5
	if dw != 0 {
		K = O
		L = D
		C = f9
		U = aM
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ga = m.G5
	K = O
	L = D
	C = ga
	U = aM
	goto B
o:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	q = af
	r = D
	c = N
	goto ae
a6:
	dc = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dc != 0 {
		di = ae
		O = dc
		goto a8
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto o
	}
	fW = m.G25
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn5158(m, dd, fX)
	a = m.M
	if fY != 0 {
		goto bd
	}
	n = i
	E = af
	s = h
	F = g
	G = 769
	H = b
	I = N
	o = al
	J = D
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(bD))) = db + 1
	bE = bD
	goto ai
a7:
	if c8 <= ae {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i+16+ae<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < da {
		bE = bC
		goto ai
	}
	bD = bC
	db = da
	goto ah
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ba:
	do = 770
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[219])))
	am = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	if am == 0 {
		b7 = i
		b8 = O
		b9 = do
		goto D
	}
	dp = m.Env.PySequence_Contains(m, am, N)
	a = m.M
	if !(0 <= dp) {
		n = i
		E = O
		s = h
		F = g
		G = do
		H = b
		I = N
		o = am
		J = D
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if dp != 1 {
		ae = di
		af = O
		goto a5
	}
	goto bb
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dA <= aQ {
		goto an
	}
	if aQ <= dA>>1 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ + 1
	gk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aQ<<2))) = c
bf:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = m.G30
	if dC == gm {
		goto bg
	}
	gn = m.G31
	if dC != gn {
		goto bh
	}
bg:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		bG = dD
		l = b
		aS = dD
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dE + 1
	dF = 0
	bG = dF
	l = b
	aS = dF
ao:
	dH = 16
	aT = c + dH
	Z = bG
	V = g
ap:
	if aS != 0 {
		goto bi
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gr = m.G30
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gq != gr {
		goto bj
	}
	if dI <= Z {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gs+Z<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dJ < 1073741824 {
		bJ = bH
		dL = dJ
		goto aq
	}
	bK = bH
ar:
	bL = Z + 1
	v = bK
bk:
	if V == 0 {
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dT = 780
	an = 0
	e = Fn5331(m, v, an, an)
	a = m.M
	if e != 0 {
		goto bl
	}
	n = 0
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = an
	J = r
	goto d
an:
	gl = m.Env.PyList_Append(m, p, c)
	a = m.M
	if gl != -1 {
		goto bf
	}
	w = q
	x = b
	y = r
	z = c
	A = g
	B = 777
	goto c
as:
	eI = q
	eJ = eC
	eK = r
	eL = c
	eM = eD
	eN = 779
	goto ac
bh:
	aR = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aR == 0 {
		w = q
		x = b
		y = r
		z = c
		A = g
		B = 779
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gp)+112))
	if dG == 0 {
		eC = aR
		eD = g
		goto as
	}
	bG = -1
	l = aR
	aS = dG
	goto ao
q:
	n = e
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = a2
	J = r
	goto d
bm:
	n = a1
	E = q
	s = l
	F = v
	G = 781
	H = b
	I = c
	o = 0
	J = r
	goto d
p:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto at
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	dQ = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dQ != 0 {
		bk = dQ
		bl = q
		bm = b
		bn = r
		bo = c
		bp = V
		b = bk
		Q = bl
		t = bm
		R = bn
		S = bo
		g = bp
		goto aB
	}
	w = q
	x = b
	y = r
	z = c
	A = V
	B = 764
	goto c
bi:
	dM = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dM != 0 {
		bL = Z
		v = dM
		goto bk
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto p
	}
	gt = m.G25
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = Fn5158(m, dN, gu)
	a = m.M
	if gv == 0 {
		eC = l
		eD = V
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
	bK = bJ
	goto ar
bj:
	if dI <= Z {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+dH+Z<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dK {
		bK = bI
		goto ar
	}
	bJ = bI
	dL = dK
	goto aq
bl:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gw = m.G33
	if ap != gw {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G33
	if dU != gx {
		goto bo
	}
	hy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(hy, hz) != 0 {
		goto a
	}
	f = 1
b:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if f == 0 {
		Z = bL
		V = v
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	en = hn & 96
	if en == 32 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if eo == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if ep == 0 {
		goto H
	}
	b1 = 0
	ar = m.Env.PyLong_FromSsize_t(m, b1)
	a = m.M
	if ar == b1 {
		a1 = b1
		goto I
	}
	b2 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, v, ar, 0)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eq {
		P = b2
		goto e
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = er
	if er != 0 {
		P = b2
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	P = b2
e:
	eB = 0
	if eB <= P {
		Z = bL
		V = v
		goto ap
	}
	a1 = eB
I:
	goto bm
bp:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(hl-hm == 0)
	goto b
f:
	ek = 0
	if aa < ek {
		a2 = ek
		goto q
	}
	f = aa
	goto b
J:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aa = bZ
	goto f
h:
	Y = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if Y == 0 {
		a2 = an
		goto q
	}
	hg = m.G12
	if Y == hg {
		goto av
	}
	hh = m.G11
	if Y == hh {
		goto av
	}
	hi = m.G5
	if Y != hi {
		goto bq
	}
av:
	hj = m.G12
	aZ = base.B2i32(Y == hj)
br:
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ei {
		aa = aZ
		goto f
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej
	if ej != 0 {
		aa = aZ
		goto f
	}
	bZ = aZ
	b0 = Y
	goto J
a:
	f = 0
	goto b
bn:
	gF = m.G34
	if ap != gF {
		goto bs
	}
	if e == c {
		f = 1
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = m.G34
	if dZ != gG {
		goto bt
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != bN {
		goto bu
	}
	aq = int32(uint32(aV) >> 3)
bv:
	if aq == 0 {
		f = 1
		goto b
	}
	if aq == 1 {
		goto bp
	}
	d5 = aq << 2
	bO = c + 8 + d5
	bP = e + d5 + 8
	bQ = aq
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(bP)))
	gI = *(*int32)(unsafe.Add(a, uint32(bO)))
	d6 = gH - gI
	if uint32(bQ) < 2 {
		goto bx
	}
	d7 = -4
	if d6 == 0 {
		bO = bO + d7
		bP = bP + d7
		bQ = bQ + -1
		goto bw
	}
bx:
	f = base.B2i32(d6 == 0)
	goto b
bo:
	gy = m.G34
	if dU != gy {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bM) {
		goto by
	}
	dV = 1
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aC, base.F64_convert_i32_s(gz*(dV-bM&3))) != 0 {
		goto a
	}
	f = dV
	goto b
by:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto a
	}
	dW = bM & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(dW) {
		goto a
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto a
	}
bA:
	W = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if W == 0 {
		a2 = an
		goto q
	}
	gA = m.G12
	if W == gA {
		goto aw
	}
	gB = m.G11
	if W == gB {
		goto aw
	}
	gC = m.G5
	if W != gC {
		goto bB
	}
aw:
	gD = m.G12
	aU = base.B2i32(W == gD)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		aa = aU
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY == 0 {
		bZ = aU
		b0 = W
		goto J
	}
	aa = aU
	goto f
bz:
	if dW == 0 {
		goto a
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	gE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	aU = gE
	goto bC
bs:
	gQ = m.G20
	if ap != gQ {
		goto bD
	}
	if e != c {
		goto bE
	}
	f = 1
	goto b
bt:
	gJ = m.G33
	if dZ != gJ {
		goto h
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bR) {
		goto bF
	}
	d8 = 1
	gK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(aD, base.F64_convert_i32_s(gK*(d8-bR&3))) != 0 {
		goto a
	}
	f = d8
	goto b
bu:
	d0 = 3
	d1 = aV & d0
	if d1 != bN&d0 {
		f = 0
		goto b
	}
	d2 = 0
	d3 = 3
	d4 = int32(uint32(aV) >> (uint(d3) % 32))
	if base.B2i32(d4-int32(uint32(bN)>>(uint(d3)%32)) != d2)&base.B2i32(d1 != 1) != 0 {
		f = d2
		goto b
	}
	aq = d4
	goto bv
bF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aD)<<1) {
		goto a
	}
	d9 = bR & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bG
	}
	if 1 < uint32(d9) {
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		goto a
	}
bH:
	X = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if X == 0 {
		a2 = an
		goto q
	}
	gL = m.G12
	if X == gL {
		goto ax
	}
	gM = m.G11
	if X == gM {
		goto ax
	}
	gN = m.G5
	if X != gN {
		goto bI
	}
ax:
	gO = m.G12
	aW = base.B2i32(X == gO)
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		aa = aW
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb == 0 {
		bZ = aW
		b0 = X
		goto J
	}
	aa = aW
	goto f
bG:
	if d9 == 0 {
		goto a
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bH
bI:
	gP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	aW = gP
	goto bJ
bD:
	gU = m.G35
	if ap != gU {
		goto bK
	}
	if e != c {
		goto bL
	}
	f = 1
	goto b
bE:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G20
	if gR != gS {
		goto h
	}
	gT = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(gT != 0)
	goto b
bK:
	g5 = m.G36
	if ap != g5 {
		goto h
	}
	bW = 1
	if e == c {
		f = bW
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = m.G36
	if ee != g6 {
		goto bM
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX != g7 {
		goto a
	}
	if aX == 0 {
		f = bW
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if g8 != g9 {
		goto a
	}
	bX = 1
	if aX == bX {
		f = bX
		goto b
	}
	ha = m.Env.Memcmp(m, ef, eg, aX)
	a = m.M
	if ha != 0 {
		goto a
	}
	f = bX
	goto b
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G35
	if ec != gV {
		goto bN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != gW {
		goto a
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gX != gY {
		goto a
	}
	bT = 1
	if bS == bT {
		f = bT
		goto b
	}
	gZ = m.Env.Memcmp(m, e+16, aT, bS)
	a = m.M
	if gZ != 0 {
		goto a
	}
	f = bT
	goto b
bN:
	g0 = m.G36
	if ec != g0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bU != g1 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if g2 != g3 {
		goto a
	}
	bV = 1
	if bU == bV {
		f = bV
		goto b
	}
	g4 = m.Env.Memcmp(m, e+16, ed, bU)
	a = m.M
	if g4 != 0 {
		goto a
	}
	f = bV
	goto b
bM:
	hb = m.G35
	if ee != hb {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != hc {
		goto a
	}
	if aY == 0 {
		f = bW
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hd != he {
		goto a
	}
	bY = 1
	if aY == bY {
		f = bY
		goto b
	}
	hf = m.Env.Memcmp(m, eh, aT, aY)
	a = m.M
	if hf == 0 {
		f = bY
		goto b
	}
	goto a
bq:
	hk = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	aZ = hk
	goto br
H:
	es = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if es == 0 {
		goto bO
	}
	et = *(*int32)(unsafe.Add(a, uint32(es)+20))
	if et != 0 {
		eu = 0
		ho = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, v, eu, eu)
		a = m.M
		P = ho
		goto e
	}
bO:
	if en != 32 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if ev == 0 {
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if ew == 0 {
		goto K
	}
	b3 = 0
	as = m.Env.PyLong_FromSsize_t(m, b3)
	a = m.M
	if as == b3 {
		a1 = b3
		goto I
	}
	b4 = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, v, as, 0)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		P = b4
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ey
	if ey != 0 {
		P = b4
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	P = b4
	goto e
K:
	b5 = 0
	at = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	if at == b5 {
		a1 = b5
		goto I
	}
	b6 = m.Env.PyObject_DelItem(m, v, at)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		P = b6
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		P = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	P = b6
	goto e
aH:
	eR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if eR < 0 {
		cb = j
		goto V
	}
	eS = eR
	goto aI
aJ:
	hv = m.Env.PyList_Append(m, b, j)
	a = m.M
	if hv == 0 {
		T = a3
		u = j
		goto v
	}
	a4 = j
	goto U
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ex, d, c, ey, ez, bh, eA, eB, eC, bi, eD, aB, eE, U, bj, bk int32
	var eF, eG, eH, bl, eI, eJ, eK, H, eL, bm, bn, bo, aC, bp, bq, q int32
	var br, eM, eN, bs, aD, eO, bt, bu, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var bv, bw, eX, h, eY, bx, aE, eZ, by, e0, e1, w, bz, bA, bB, bC int32
	var bD, bE, bF, e2, x, aF, e3, bG, bH, bI, bJ, e4, aG, e5, V, bK int32
	var bL, e6, e7, e8, bM, y, e9, bN, bO, bP, bQ, fa, fb, an, fc, fd int32
	var W, aH, bR, bS, fe, bT, aI, ff, bU, fg, fh, r, fi, bV, aJ, fj int32
	var bW, fk, fl, z, bX, bY, bZ, b0, b1, b2, b3, fm, b4, ao, fn, fo int32
	var fp, b5, l, fq, aK, b6, fr, ap, fs, ft, fu, b7, b8, s, b9, fv int32
	var fw, ca, fx, fy, cb, cc, cd, ce, cf, X, Y, Z, cg, ch, ci, cj int32
	var ck, cl, fz, fA, aa, cm, cn, aq, aL, co, cp, fB, cq, cr, fC, fD int32
	var ar, fE, fF, ab, aM, cs, ct, fG, cu, aN, fH, cv, fI, fJ, i, fK int32
	var cw, cx, fL, fM, fN, cy, fO, cz, fP, ac, cA, cB, cC, fQ, aO, fR int32
	var as, cD, cE, fS, fT, fU, cF, fV, cG, aP, fW, cH, fX, fY, j, fZ int32
	var cI, cJ, f0, f1, f2, cK, f3, cL, f4, ad, cM, cN, cO, f5, aQ, f6 int32
	var at, cP, cQ, f7, f8, f9, cR, cS, ga, gb, au, gc, gd, ae, aR, cT int32
	var cU, cV, aS, af, ge, cW, aT, gf, cX, gg, gh, aU, gi, cY, aV, gj int32
	var cZ, gk, gl, aW, gm, c0, aX, gn, c1, gp, gq, av, c2, gr, c3, c4 int32
	var gs, gt, f, c5, gu, gv, I, aY, c6, c7, c8, gw, gx, gy, gz, gA int32
	var gB, gC, gD, c9, da, db, dc, dd, gE, J, k, de, df, dg, dh, gF int32
	var gG, g, di, aZ, dj, dk, dl, dm, gH, gI, dn, a0, gJ, do, dp, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, dq, dr, gS, e, ds, dt, du, dv, dw int32
	var dx, gT, a1, gU, ag, dy, dz, gV, gW, gX, dA, p, gY, gZ, a2, a3 int32
	var dB, dC, dD, dE, dF, ah, K, dG, g0, g1, n, dH, dI, dJ, dK, dL int32
	var dM, dN, g2, dO, dP, a4, aw, dQ, t, dR, dS, ai, ax, dT, dU, a5 int32
	var dV, g3, o, dW, g4, g5, a6, A, a7, dX, g6, dY, g7, g8, a8, a9 int32
	var dZ, d0, d1, d2, aj, d3, L, d4, d5, d6, d7, d8, d9, ea, eb, ay int32
	var ec, ed, ba, ee, g9, ef, az, eg, eh, bb, bc, bd, B, C, D, be int32
	var ei, ej, N, O, P, Q, R, S, T, ek, el, E, F, G, ak, al int32
	var am, em, en, u, v, eo, ep, b, bf, ha, eq, aA, bg int32
	var hb, hc, er, es, hd, he, et, eu, hf, hg, ev, ew int64
	var hh, hi, hj, hk, hl float64
	ex = m.G0
	d = ex - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ey {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		bg = 0
	}
A:
	m.G0 = d + 32
	return bg
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	bg = aA
	goto A
a:
	bf = 0
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ha == bf {
		aA = bf
		goto i
	}
	eq = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, eq+59457, b, eq+1558)
	a = m.M
	aA = bf
	goto i
c:
	if v == 0 {
		b = u
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eo {
		b = u
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	if ep != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = u
	goto a
n:
	em = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < em {
		u = al
		v = am
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = en
	if en != 0 {
		u = al
		v = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	u = al
	v = am
	goto c
b:
	if E == 0 {
		u = F
		v = G
		goto c
	}
	ak = E
	al = F
	am = G
	goto n
j:
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		E = Q
		F = S
		G = T
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		E = Q
		F = S
		G = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = Q
	F = S
	G = T
	goto b
d:
	if N == 0 {
		u = O
		v = P
		goto c
	}
	Q = 0
	R = N
	S = O
	T = P
	goto j
e:
	be = 0
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		N = C
		O = D
		P = be
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		N = C
		O = D
		P = be
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = C
	O = D
	P = be
	goto d
o:
	Q = bb
	R = bc
	S = bd
	T = 0
	goto j
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	dx = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[220])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[224])))
	gU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gT, a1, gU)
	a = m.M
	if ag == 0 {
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		p = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	p = ag
C:
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gZ = m.G21
	if gY == gZ {
		goto al
	}
	dF = d + 20
	ah = p
	K = 0
	dG = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g1
	n = Fn8056(m, ah, dF, dG)
	a = m.M
	if K == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if n == 0 {
		goto q
	}
	dL = 0
	dM = Fn8280(m, e, n)
	a = m.M
	if dM < dL {
		Q = e
		R = n
		S = ds
		T = dL
		goto j
	}
	if dM == 0 {
		goto an
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
ao:
	g2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = g2
	aw = e
ap:
	if 1073741823 < a4 {
		t = aw
		goto r
	}
	dQ = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	if dQ != 0 {
		t = aw
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = aw
r:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	if ai == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if ax == 0 {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dV {
		o = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dV + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = g3
aq:
	dW = 245
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a6 = Fn8295(m, g4, g5)
	a = m.M
	if a6 != 0 {
		goto ar
	}
	N = o
	O = dW
	P = 0
	goto d
F:
	bb = 0
	bc = dt
	bd = du
	goto o
u:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dg + 1
as:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dh
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	g = m.Env.PyObject_VectorcallMethod(m, gG, d+16, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto v
	}
	aZ = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		dk = aZ
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj
at:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if g == 0 {
		b = c4
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G34
	gI = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[226])))
	if dm != gH {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0&1 == 0 {
		goto av
	}
	gJ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = gJ
f:
	ds = 244
	if e != 0 {
		goto aj
	}
	dt = g
	du = ds
	goto F
g:
	if J != 0 {
		k = J
		goto u
	}
	B = f
	C = 0
	D = 244
	goto e
aw:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c7 != 0 {
		goto ax
	}
	dd = dc
ay:
	gE = m.Env.PyLong_FromLong(m, dd+1)
	a = m.M
	J = gE
	goto g
H:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		aA = c9
		goto i
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	aA = db
	goto i
I:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = Fn8294(m, gr, c2)
	a = m.M
	if 0 <= c3 {
		goto az
	}
	b = 242
	goto a
w:
	aF = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyObject_IsInstance(m, e3, x)
	a = m.M
	if bG != -1 {
		goto aA
	}
	B = x
	C = aF
	D = 223
	goto e
ai:
	if l2 != 0 {
		goto aB
	}
	b = 246
	goto a
ah:
	ez = m.G5
	if l2 == ez {
		goto aC
	}
	bh = 197
	if l2 == 0 {
		b = bh
		goto a
	}
	eA = m.G1
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+32934)
	a = m.M
	b = bh
	goto a
aC:
	bi = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[220])))
	aB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[221])))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aB, eE)
	a = m.M
	if U == 0 {
		goto aD
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		x = U
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
	x = U
	goto w
aD:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto J
	}
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bk, eG)
	a = m.M
	if eH != 0 {
		goto aE
	}
	b = 223
	goto a
J:
	bl = Fn8070(m, aB)
	a = m.M
	if bl != 0 {
		x = bl
		goto w
	}
	b = 223
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aB:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[226])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = m.Env.PyNumber_Lshift(m, eJ, eK)
	a = m.M
	if H == 0 {
		b = 247
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = Fn8290(m, eL, H, 1)
	a = m.M
	if bm == 0 {
		ak = H
		al = 247
		am = 0
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eM = m.G34
	eN = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[226])))
	if br != eM {
		goto aF
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aD&1 == 0 {
		goto aG
	}
	eO = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = eO
h:
	if h != 0 {
		goto aH
	}
	b = 248
	goto a
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bt != 0 {
		goto aJ
	}
	bw = bv
aK:
	eX = m.Env.PyLong_FromLong(m, bw+-1)
	a = m.M
	h = eX
	goto h
aF:
	eU = m.G33
	if br != eU {
		goto aL
	}
	hh = *(*float64)(unsafe.Add(a, uint32(q)+8))
	eV = m.Env.PyFloat_FromDouble(m, base.F64_add(hh, float64(-1)))
	a = m.M
	h = eV
	goto h
aG:
	bt = aD & 2
	bu = int32(uint32(aD) >> 3)
	if bu == 1 {
		goto aI
	}
	if bu != 2 {
		goto aM
	}
	hb = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	er = hb<<30 | hc
	if bt != 0 {
		goto aN
	}
	es = er
aO:
	eP = m.Env.PyLong_FromLongLong(m, es+-1)
	a = m.M
	h = eP
	goto h
aM:
	eQ = m.G34
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eT = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, q, bs)
	a = m.M
	h = eT
	goto h
aN:
	es = 0 - er
	goto aO
aL:
	eW = m.Env.PyNumber_Subtract(m, q, bs)
	a = m.M
	h = eW
	goto h
aJ:
	bw = 0 - bv
	goto aK
aH:
	eY = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[227])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if by == 0 {
		goto aP
	}
	e0 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aE, bx)
	a = m.M
	w = e0
aQ:
	bz = 248
	if w == 0 {
		dt = h
		du = bz
		goto F
	}
	bA = 0
	bB = Fn8291(m, h, w)
	a = m.M
	if bB < bA {
		Q = w
		R = h
		S = bz
		T = bA
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if bB != 0 {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c2 = e2
	goto I
aP:
	e1 = m.Env.PyObject_GetAttr(m, aE, bx)
	a = m.M
	w = e1
	goto aQ
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if bG == 0 {
		goto P
	}
	bJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[220])))
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[221])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aG, e5)
	a = m.M
	if V == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		y = V
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	y = V
Q:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = m.Env.PyObject_IsInstance(m, e9, y)
	a = m.M
	if bN != -1 {
		goto aS
	}
	B = y
	C = aF
	D = 224
	goto e
aT:
	fe = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[223])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bU == 0 {
		goto aU
	}
	fg = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aI, bT)
	a = m.M
	r = fg
aV:
	if r != 0 {
		goto aW
	}
	b = 226
	goto a
P:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bQ
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb
	an = 225
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	W = Fn8056(m, fd, d+20, -2147483647)
	a = m.M
	if W == bQ {
		b = an
		goto a
	}
	aH = 0
	Fn8097(m, W, aH, aH, aH)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		b = an
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		b = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	b = an
	goto a
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto R
	}
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bL, e7)
	a = m.M
	if e8 != 0 {
		goto aX
	}
	b = 224
	goto a
R:
	bM = Fn8070(m, aG)
	a = m.M
	if bM != 0 {
		y = bM
		goto Q
	}
	b = 224
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if bN != 0 {
		goto aT
	}
	goto P
aU:
	fh = m.Env.PyObject_GetAttr(m, aI, bT)
	a = m.M
	r = fh
	goto aV
aW:
	fi = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[223])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bW == 0 {
		goto aY
	}
	fk = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, aJ, bV)
	a = m.M
	z = fk
aZ:
	bX = 226
	if z == 0 {
		B = r
		C = aF
		D = bX
		goto e
	}
	bY = Fn8269(m, r, z)
	a = m.M
	if 0 <= bY {
		goto a0
	}
	B = r
	C = z
	D = bX
	goto e
aY:
	fl = m.Env.PyObject_GetAttr(m, aJ, bV)
	a = m.M
	z = fl
	goto aZ
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY == 0 {
		goto a1
	}
	fm = m.G1
	b4 = 228
	ao = m.Env.PyObject_Str(m, b3)
	a = m.M
	if ao == 0 {
		b = b4
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[228])))
	fo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fp = m.G20
	if fo == fp {
		l = ao
		goto a2
	}
	b5 = Fn8249(m, ao, fn)
	a = m.M
	if b5 == 0 {
		b = b4
		goto a
	}
	l = b5
a2:
	fq = m.G1
	aK = 0
	b6 = 228
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = m.Env.PyObject_Str(m, fr)
	a = m.M
	if ap != 0 {
		goto a3
	}
	Y = 0
	Z = b6
V:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		E = Y
		F = Z
		G = aK
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		E = Y
		F = Z
		G = aK
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	E = Y
	F = Z
	G = aK
	goto b
a1:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cq = Fn8293(m, b3, fB)
	a = m.M
	if 0 <= cq {
		goto a4
	}
	b = 229
	goto a
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aa = Fn8056(m, fA, d+12, -2147483647)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	aq = 227
	if aa == 0 {
		b = aq
		goto a
	}
	aL = 0
	Fn8097(m, aa, aL, aL, aL)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		b = aq
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		b = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	b = aq
	goto a
a3:
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[228])))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = m.G20
	if ft == fu {
		s = ap
		goto a6
	}
	b7 = 0
	b8 = Fn8249(m, ap, fs)
	a = m.M
	if b8 == b7 {
		Y = b7
		Z = b6
		goto V
	}
	s = b8
a6:
	b9 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	fx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cc = 25
	cd = 31
	ce = 2
	cf = 7
	X = Fn8292(m, d+16, 4, fx+fy+33, cb<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(cb)>>(uint(ce)%32))&cf|(ca<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(ca)>>(uint(ce)%32))&cf))
	a = m.M
	if X != 0 {
		goto a5
	}
	Y = s
	Z = 227
	goto V
a4:
	if cq == 0 {
		goto a7
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cr
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fD
	ar = 230
	fE = m.G24
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ab = Fn8056(m, fF, d+20, -2147483647)
	a = m.M
	if ab == cr {
		b = ar
		goto a
	}
	aM = 0
	Fn8097(m, ab, aM, aM, aM)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		b = ar
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	b = ar
	goto a
a7:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[223])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cv == 0 {
		goto a8
	}
	fI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, aN, cu)
	a = m.M
	i = fI
a9:
	if i != 0 {
		goto ba
	}
	b = 232
	goto a
a8:
	fJ = m.Env.PyObject_GetAttr(m, aN, cu)
	a = m.M
	i = fJ
	goto a9
ba:
	fK = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[232])))
	if i != cw {
		goto bb
	}
	ac = 1
k:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if ac == 0 {
		goto bc
	}
	cC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[220])))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[233])))
	fR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aO, fR)
	a = m.M
	if as == 0 {
		goto bd
	}
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cD {
		af = as
		goto l
	}
	cV = cD
	aS = as
be:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cV + 1
	af = aS
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ge = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[234])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cX == 0 {
		goto bf
	}
	gg = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, aT, cW)
	a = m.M
	aU = gg
bg:
	if aU != 0 {
		goto bh
	}
	b = 239
	goto a
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fL = m.G34
	if cx != fL {
		goto bi
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fM&-6 != 8 {
		ac = 0
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = base.B2i32(fP == 4)
	goto k
bi:
	fN = m.G33
	if cx == fN {
		hi = *(*float64)(unsafe.Add(a, uint32(i)+8))
		ac = base.F64_eq(hi, float64(4))
		goto k
	}
	cy = 0
	fO = m.Env.PyObject_RichCompare(m, i, cw, int32(2))
	a = m.M
	cz = Fn8277(m, fO)
	a = m.M
	if cy <= cz {
		ac = cz
		goto k
	}
	bb = cy
	bc = i
	bd = 232
	goto o
bc:
	fV = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[223])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cH == 0 {
		goto bj
	}
	fX = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, aP, cG)
	a = m.M
	j = fX
bk:
	if j != 0 {
		goto bl
	}
	b = 234
	goto a
bd:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aa
	}
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cE, fT)
	a = m.M
	if fU != 0 {
		goto bm
	}
	b = 233
	goto a
aa:
	cF = Fn8070(m, aO)
	a = m.M
	if cF != 0 {
		af = cF
		goto l
	}
	b = 233
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bj:
	fY = m.Env.PyObject_GetAttr(m, aP, cG)
	a = m.M
	j = fY
	goto bk
bl:
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[235])))
	if j != cI {
		goto bn
	}
	ad = 1
m:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	if ad == 0 {
		goto bo
	}
	cO = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[220])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[236])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, f5, aQ, f6)
	a = m.M
	if at == 0 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(at)))
	if cP < 1073741824 {
		cV = cP
		aS = at
		goto be
	}
	af = at
	goto l
bn:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f0 = m.G34
	if cJ != f0 {
		goto bq
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f1&-6 != 8 {
		ad = 0
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = base.B2i32(f4 == 6)
	goto m
bq:
	f2 = m.G33
	if cJ == f2 {
		hj = *(*float64)(unsafe.Add(a, uint32(j)+8))
		ad = base.F64_eq(hj, float64(6))
		goto m
	}
	cK = 0
	f3 = m.Env.PyObject_RichCompare(m, j, cI, int32(2))
	a = m.M
	cL = Fn8277(m, f3)
	a = m.M
	if cK <= cL {
		ad = cL
		goto m
	}
	bb = cK
	bc = j
	bd = 234
	goto o
bo:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cS
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb
	au = 237
	gc = m.G24
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ae = Fn8056(m, gd, d+20, -2147483647)
	a = m.M
	if ae == cS {
		b = au
		goto a
	}
	aR = 0
	Fn8097(m, ae, aR, aR, aR)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		b = au
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		b = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b = au
	goto a
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto ac
	}
	f7 = m.G15
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f8)
	a = m.M
	if f9 != 0 {
		goto br
	}
	b = 235
	goto a
ac:
	cR = Fn8070(m, aQ)
	a = m.M
	if cR != 0 {
		af = cR
		goto l
	}
	b = 235
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bf:
	gh = m.Env.PyObject_GetAttr(m, aT, cW)
	a = m.M
	aU = gh
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[238])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto bs
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aV, cY)
	a = m.M
	aW = gk
bt:
	if aW != 0 {
		goto bu
	}
	b = 240
	goto a
bs:
	gl = m.Env.PyObject_GetAttr(m, aV, cY)
	a = m.M
	aW = gl
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	gm = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[238])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if c1 == 0 {
		goto bv
	}
	gp = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, aX, c0)
	a = m.M
	av = gp
bw:
	if av != 0 {
		goto bx
	}
	b = 241
	goto a
bv:
	gq = m.Env.PyObject_GetAttr(m, aX, c0)
	a = m.M
	av = gq
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	c2 = av
	goto I
az:
	if c3 == 0 {
		goto H
	}
	c4 = 244
	gs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn8295(m, gs, gt)
	a = m.M
	if f == 0 {
		b = c4
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = m.G34
	gv = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[226])))
	if c5 != gu {
		goto by
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aY&1 == 0 {
		goto bz
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		k = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 + 1
	k = I
	goto u
by:
	gB = m.G33
	if c5 != gB {
		goto bA
	}
	hk = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gC = m.Env.PyFloat_FromDouble(m, base.F64_add(hk, float64(1)))
	a = m.M
	J = gC
	goto g
bz:
	c7 = aY & 2
	c8 = int32(uint32(aY) >> 3)
	if c8 == 1 {
		goto aw
	}
	if c8 != 2 {
		goto bB
	}
	hd = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	he = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	et = hd<<30 | he
	if c7 != 0 {
		goto bC
	}
	eu = et
bD:
	gw = m.Env.PyLong_FromLongLong(m, eu+1)
	a = m.M
	J = gw
	goto g
bB:
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+48))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	J = gA
	goto g
bC:
	eu = 0 - et
	goto bD
bA:
	gD = m.Env.PyNumber_Add(m, f, I)
	a = m.M
	J = gD
	goto g
ax:
	dd = 0 - dc
	goto ay
bE:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if do != 0 {
		goto bF
	}
	dr = dq
bG:
	gS = m.Env.PyLong_FromLong(m, dr+-1)
	a = m.M
	e = gS
	goto f
au:
	gP = m.G33
	if dm != gP {
		goto bH
	}
	hl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gQ = m.Env.PyFloat_FromDouble(m, base.F64_add(hl, float64(-1)))
	a = m.M
	e = gQ
	goto f
av:
	do = a0 & 2
	dp = int32(uint32(a0) >> 3)
	if dp == 1 {
		goto bE
	}
	if dp != 2 {
		goto bI
	}
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	ev = hf<<30 | hg
	if do != 0 {
		goto bJ
	}
	ew = ev
bK:
	gK = m.Env.PyLong_FromLongLong(m, ew+-1)
	a = m.M
	e = gK
	goto f
bI:
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gO = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, g, dn)
	a = m.M
	e = gO
	goto f
bJ:
	ew = 0 - ev
	goto bK
bH:
	gR = m.Env.PyNumber_Subtract(m, g, dn)
	a = m.M
	e = gR
	goto f
bF:
	dr = 0 - dq
	goto bG
q:
	ak = e
	al = 243
	am = 0
	goto n
ak:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bL
	}
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dz, gW)
	a = m.M
	if gX == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dA = Fn8070(m, a1)
	a = m.M
	if dA == 0 {
		goto q
	}
	p = dA
	goto C
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB + 1
bM:
	dC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dC + 1
bN:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto ad
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	dF = d + 16
	ah = a2
	K = a3
	dG = 3
	goto am
an:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(dO <= 1073741823) {
		t = n
		goto r
	}
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	a4 = dP
	aw = n
	goto ap
ar:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		N = o
		O = dW
		P = a6
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dX {
		dY = a7
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dX + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = g6
bO:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dY
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g8 = m.G21
	if g7 == g8 {
		goto bP
	}
	aj = o
	d3 = d + 20
	L = 0
	d4 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	d5 = Fn8056(m, aj, d3, d4)
	a = m.M
	if L == 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	if d5 != 0 {
		goto bR
	}
	b = 245
	goto a
bP:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dZ + 1
bS:
	d0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d0 + 1
bT:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto ag
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	aj = a8
	d3 = d + 16
	L = a9
	d4 = 2
	goto bQ
bR:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d5
	if ay == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ee {
		ef = ba
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ef = g9
bU:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eg {
		goto z
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eh
	if eh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = ef
	goto A
}
func Fn11006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fi, b, bf, fj, b9, bg, bh, ca, bi, cb, bj, cc, bk, cd, fk, fl int32
	var ce, fm, cf, fn, cg, aE, ch, aF, ci, aG, fo, bl, fp, bm, aH, cj int32
	var ck, aI, cl, bn, bo, bp, cm, bq, cn, fq, co, fr, cp, br, aJ, cq int32
	var U, fs, cr, cs, ft, fu, fv, V, e, ct, cu, I, fw, bs, fx, W int32
	var cv, cw, fy, fz, fA, cx, w, fB, cy, fC, cz, fD, fE, x, X, cA int32
	var cB, fF, fG, bt, bu, cC, cD, cE, cF, cG, Y, J, cH, d, cI, cJ int32
	var cK, cL, cM, Z, fH, fI, c, cN, cO, cP, fJ, cQ, fK, cR, fL, fM int32
	var r, fN, fO, fP, fQ, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, fR int32
	var bv, fS, aa, c2, c3, fT, fU, fV, c4, y, fW, c5, fX, c6, fY, fZ int32
	var A, c7, bw, i, c8, c9, da, db, bx, f0, dc, dd, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, aK, de, gc, by, aL, df, g, dg, gd int32
	var bz, ge, ab, dh, di, gf, gg, gh, dj, z, gi, dk, gj, dl, gk, gl int32
	var B, dm, dn, do, dp, dq, dr, bA, j, ds, dt, du, dv, bB, gm, dw int32
	var dx, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aM, dy, gz, bC int32
	var aN, dz, h, gA, dA, gB, dB, gC, gD, C, bD, bE, bF, gE, gF, s int32
	var dC, dD, bG, dE, gG, dF, gH, gI, gJ, dG, dH, bH, bI, bJ, bK, dI int32
	var dJ, dK, bL, gK, f, aO, dL, dM, gL, dN, dO, dP, K, bM, ac, ad int32
	var bN, dQ, gM, dR, dS, dT, gN, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var gO, d3, gP, d4, gQ, gR, gS, gT, d5, d6, ae, af, gU, L, bO, gV int32
	var gW, aP, d7, d8, d9, ea, eb, ec, ed, gX, ee, gY, ef, gZ, g0, t int32
	var g1, g2, g3, g4, eg, eh, ei, ej, ek, g5, el, g6, em, g7, g8, u int32
	var en, eo, g9, ha, D, ep, bP, eq, er, es, et, hb, eu, hc, ev, hd int32
	var he, N, ew, hf, hg, aQ, ex, ey, ez, eA, eB, eC, aR, eD, eE, eF int32
	var eG, bQ, bR, bS, bT, bU, bV, bW, aS, bX, eH, eI, ag, O, P, Q int32
	var R, S, T, eJ, eK, aT, aU, aV, aW, aX, bY, bZ, b0, b1, b2, ah int32
	var ai, aj, ak, al, am, an, ao, eL, eM, ap, aq, ar, as, at, au, av int32
	var eN, aY, aZ, a0, a1, a2, a3, a4, eO, eP, a5, k, l, n, o, p int32
	var q, eQ, b3, b4, b5, b6, b7, b8, aw, ax, ay, az, aA, aB, eR, eS int32
	var E, F, v, G, H, eT, eU, eV, eW, eX, eY, a6, eZ, e0, a7, e1 int32
	var e2, a8, e3, e4, a9, e5, e6, e7, ba, hh, hi, hj, bb, e8, e9, bc int32
	var fa, fb, bd, fc, fd, be, fe, ff, fg, aC, aD int32
	var fh, hk, hl int64
	_, _, _ = fs, fv, hj
	fi = m.G0
	b = fi - 128
	m.G0 = b
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	bf = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj
	hk = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hl
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto h
	}
	if bg == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 24961
	fs = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cr = U + 7248
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	if l2 < 2 {
		goto aB
	}
	cs = 4
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, U+94797, b)
	a = m.M
d:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto j
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		goto k
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
k:
	fg = m.G1
	Fn10900(m, fg+12247, 99, fg+926)
	a = m.M
	aC = 0
	aD = b
e:
	m.G0 = aD + 128
	return aC
h:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb == 0 {
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e8 {
		goto d
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e9
	if e9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 24961
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, ba+94797, b+32)
	a = m.M
	goto h
b:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[242])))
	bs = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[243])))
	fx = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fw, bs, fx)
	a = m.M
	if W == 0 {
		goto aD
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		w = W
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cv + 1
	w = W
H:
	fB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[244])))
	fC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cz == 0 {
		goto aE
	}
	fD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, w, cy)
	a = m.M
	x = fD
aF:
	if x != 0 {
		goto aG
	}
	X = 0
	ah = X
	ai = w
	aj = b
	ak = X
	al = 109
	am = X
	an = X
	ao = X
I:
	eL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eL {
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		av = ao
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		av = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ap = ah
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	av = ao
l:
	if av == 0 {
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		goto a
	}
	aY = ap
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
	a3 = au
	a4 = av
aH:
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a3
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP != 0 {
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	k = aY
	l = aZ
	n = a0
	o = a1
	p = a2
	q = a3
a:
	eQ = m.G1
	Fn10900(m, eQ+12247, o, eQ+926)
	a = m.M
	b3 = k
	b4 = 0
	b5 = l
	b6 = n
	b7 = p
	b8 = q
aI:
	if b7 == 0 {
		E = b3
		F = b4
		v = b5
		G = b6
		H = b8
		goto m
	}
	aw = b3
	ax = b4
	ay = b5
	az = b6
	aA = b7
	aB = b8
J:
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eR {
		E = aw
		F = ax
		v = ay
		G = az
		H = aB
		goto m
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eS
	if eS != 0 {
		E = aw
		F = ax
		v = ay
		G = az
		H = aB
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	E = aw
	F = ax
	v = ay
	G = az
	H = aB
m:
	if H == 0 {
		goto n
	}
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto n
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if a6 == 0 {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eZ {
		goto q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e0
	if e0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if a7 == 0 {
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto r
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if a8 == 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e3 {
		goto s
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e4
	if e4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+76))
	if a9 == 0 {
		aC = F
		aD = v
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e5 {
		aC = F
		aD = v
		goto e
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	if e6 != 0 {
		aC = F
		aD = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aC = F
	aD = v
	goto e
B:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto K
	case 1:
		ck = bm
		goto L
	case 2:
		goto aJ
	default:
		goto ay
	}
C:
	fk = m.G1
	fl = Fn10983(m, l3, l1+l2<<2, b+96, b+64, l2, bg, fk+12537)
	a = m.M
	if fl < 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ce != 0 {
		aE = ce
		goto aK
	}
	fm = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < cf {
		goto aL
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = cf + 1
aL:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	aE = cg
aK:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ch != 0 {
		aG = ch
		goto aM
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ci + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = aF
aM:
	if 1 < uint32(l2) {
		V = aE
		e = aG
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fo == 0 {
		e7 = l2
		goto G
	}
	bl = l2 + 1
	if bl == 2 {
		V = aE
		e = aG
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+64+bl<<2)))
	if fp == 0 {
		e7 = bl
		goto G
	}
	V = aE
	e = aG
	goto b
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cd + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	goto C
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	goto D
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	goto E
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ca {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ca + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	goto F
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cm + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cn + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bn != 0 {
		br = bn
		goto aU
	}
	fq = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < co {
		goto aV
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = co + 1
aV:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	br = cp
aU:
	if bo != 0 {
		V = br
		e = bo
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cq {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cq + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	V = br
	e = aJ
	goto b
L:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cl + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bn = aI
	bo = ck
	goto K
aJ:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	ck = aH
	goto L
az:
	cr = U + 7675
	goto aA
aB:
	cs = 2
	goto aC
t:
	a5 = 0
	k = a5
	l = b
	n = a5
	o = 109
	p = a5
	q = a5
	goto a
aD:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto aZ
	}
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cw, fz)
	a = m.M
	if fA == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cx = Fn10903(m, bs)
	a = m.M
	if cx == 0 {
		goto t
	}
	w = cx
	goto H
aE:
	fE = m.Env.PyObject_GetAttr(m, w, cy)
	a = m.M
	x = fE
	goto aF
M:
	k = Z
	l = b
	n = 0
	o = 113
	p = d
	q = c
	goto a
N:
	eN = 0
	aY = eN
	aZ = b
	a0 = eN
	a1 = 113
	a2 = d
	a3 = c
	a4 = g
	goto aH
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fG = m.G21
	if fF == fG {
		goto a0
	}
	cG = -2147483647
	Y = x
	J = 0
	cH = b + 100
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	d = Fn10892(m, Y, cH, cG)
	a = m.M
	if J == 0 {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto P
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	if d == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
a2:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	c = m.Env.PyObject_VectorcallMethod(m, fI, b+96, int32(-2147483647), Z)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if c != 0 {
		goto a3
	}
	cP = 0
	k = Z
	l = b
	n = cP
	o = 110
	p = d
	q = cP
	goto a
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cC {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cC + 1
a4:
	cD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cD + 1
a5:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto R
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	cG = 2
	Y = bt
	J = bu
	cH = b + 96
	goto a1
a3:
	fJ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[246])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cR == 0 {
		goto a6
	}
	fL = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	r = fL
a7:
	if r != 0 {
		goto a8
	}
	k = Z
	l = b
	n = 0
	o = 111
	p = d
	q = c
	goto a
a6:
	fM = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	r = fM
	goto a7
a8:
	fN = m.G12
	if r == fN {
		goto S
	}
	fO = m.G11
	if r == fO {
		goto S
	}
	fP = m.G5
	if r != fP {
		goto a9
	}
S:
	fQ = m.G12
	cU = base.B2i32(r == fQ)
ba:
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cV {
		goto T
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if cU != 0 {
		goto bb
	}
	cX = 0
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ <= 1073741823 {
		goto bc
	}
	aw = 0
	ax = cY
	ay = b
	az = cX
	aA = d
	aB = c
	goto J
U:
	if bZ == 0 {
		ap = bY
		aq = b
		ar = b0
		as = b1
		at = d
		au = c
		av = b2
		goto l
	}
	ah = bY
	ai = bZ
	aj = b
	ak = b0
	al = b1
	am = d
	an = c
	ao = b2
	goto I
f:
	bY = aT
	bZ = aU
	b0 = aX
	b1 = aV
	b2 = aW
	goto U
g:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		aT = O
		aU = P
		aV = Q
		aW = R
		aX = T
		goto f
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		aT = O
		aU = P
		aV = Q
		aW = R
		aX = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = T
	goto f
V:
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto W
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
W:
	ag = 0
	if bX == ag {
		bY = ag
		bZ = bU
		b0 = ag
		b1 = bV
		b2 = bW
		goto U
	}
	O = ag
	P = bU
	Q = bV
	R = bW
	S = bX
	T = ag
	goto g
v:
	bU = bQ
	bV = bR
	bW = bS
	aS = bT
	bX = 0
	goto V
X:
	if L != 0 {
		goto bd
	}
	bO = 0
	O = bO
	P = bO
	Q = 114
	R = bO
	S = e
	T = f
	goto g
be:
	gU = m.Env.PyObject_GetAttr(m, I, d3)
	a = m.M
	L = gU
	goto X
c:
	bU = 0
	bV = bA
	bW = g
	aS = ae
	bX = af
	goto V
bf:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[247])))
	s = m.Env.PyObject_Format(m, C, gF)
	a = m.M
	if s == 0 {
		bQ = C
		bR = bA
		bS = g
		bT = h
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto Y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	bG = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
	gG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	gH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dG = gH + gI + gJ + 5
	dH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = 25
	bI = 31
	bJ = 2
	bK = 7
	dI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dJ = dH<<(uint(bH)%32)>>(uint(bI)%32) + int32(uint32(dH)>>(uint(bJ)%32))&bK | (dF<<(uint(bH)%32)>>(uint(bI)%32) + int32(uint32(dF)>>(uint(bJ)%32))&bK) | (dI<<(uint(bH)%32)>>(uint(bI)%32) + int32(uint32(dI)>>(uint(bJ)%32))&bK)
	dK = 4
	if dJ < dK {
		goto bg
	}
	bL = dK
bh:
	gK = *(*int32)(unsafe.Add(a, uint32(bG+605760+bL<<2)))
	f = m.Env.PyUnicode_New(m, dG, gK)
	a = m.M
	if f == 0 {
		ae = h
		af = s
		goto c
	}
	aO = bL >> 1
	dL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dL&32 == 0 {
		goto bi
	}
	if dL&64 != 0 {
		goto bj
	}
	dM = 28
bk:
	dN = f + dM
bl:
	dO = int32(base.Ui32(int32(2147483647)) >> (uint(aO) % 32))
	if dO < dG {
		goto Z
	}
	dP = 0
	K = dP
	bM = dP
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(b+96+bM)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad == 0 {
		dU = K
		goto bn
	}
	if dO-ad < K {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if bN&32 == 0 {
		goto bo
	}
	if bN&64 != 0 {
		goto bp
	}
	dQ = 28
bq:
	dR = ac + dQ
br:
	if int32(uint32(bN)>>2)&7 != int32(1)<<(uint(aO)%32) {
		goto bs
	}
	dS = ad << (uint(aO) % 32)
	if dS == 0 {
		goto aa
	}
	base.MemoryCopy(m, int32(int64(dN)+int64(K<<(uint(aO)%32))), dR, dS)
aa:
	dU = ad + K
bn:
	dV = bM + 4
	if dV != 24 {
		K = dU
		bM = dV
		goto bm
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ab
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto ac
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d2 + 1
bt:
	gO = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[250])))
	gP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d4 == 0 {
		goto be
	}
	gQ = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, I, d3)
	a = m.M
	L = gQ
	goto X
w:
	bQ = 0
	bR = bD
	bS = bE
	bT = bF
	goto v
a9:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cS <= cT {
		cU = cT
		goto ba
	}
	bD = 111
	bE = cS
	bF = r
	goto w
bb:
	c1 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[242])))
	bv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[251])))
	fS = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bv, fS)
	a = m.M
	if aa == 0 {
		goto bu
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		y = aa
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2 + 1
	y = aa
ae:
	fW = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[252])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c6 == 0 {
		goto bv
	}
	fY = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	A = fY
bw:
	c7 = 113
	if A != 0 {
		goto bx
	}
	bD = c7
	bE = 0
	bF = y
	goto w
bc:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	aw = 0
	ax = c0
	ay = b
	az = cX
	aA = d
	aB = c
	goto J
bu:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto by
	}
	fT = m.G15
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c3, fU)
	a = m.M
	if fV == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c4 = Fn10903(m, bv)
	a = m.M
	if c4 == 0 {
		goto M
	}
	y = c4
	goto ae
bv:
	fZ = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	A = fZ
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	i = Fn10892(m, y, b+100, -2147483647)
	a = m.M
	if i == bw {
		bQ = bw
		bR = c7
		bS = A
		bT = y
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f0 = m.G20
	if bx != f0 {
		goto bz
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if dc <= 1073741823 {
		goto bA
	}
	g = i
x:
	dg = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[242])))
	bz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[253])))
	ge = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bz, ge)
	a = m.M
	if ab == 0 {
		goto bB
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dh {
		z = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dh + 1
	z = ab
ah:
	gi = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[254])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if dl == 0 {
		goto bC
	}
	gk = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, c, dk)
	a = m.M
	B = gk
bD:
	if B != 0 {
		goto bE
	}
	dm = 0
	dn = 113
	do = g
	dp = z
bF:
	dq = 0
	O = dq
	P = dm
	Q = dn
	R = do
	S = dp
	T = dq
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	bA = 113
	j = Fn10892(m, z, b+100, -2147483647)
	a = m.M
	if j == dr {
		ae = B
		af = z
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gm = m.G20
	if bB != gm {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if dw <= 1073741823 {
		goto bH
	}
	h = j
y:
	gA = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[255])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dB == 0 {
		goto bI
	}
	gC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	C = gC
bJ:
	if C != 0 {
		goto bf
	}
	bD = bA
	bE = g
	bF = h
	goto w
ak:
	if 1073741823 < by {
		g = aL
		goto x
	}
	df = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		g = aL
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aL
	goto x
bz:
	f1 = m.G34
	if bx != f1 {
		goto bK
	}
	f2 = m.G34
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+44))
	f4 = m.T0[f3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aK = f4
al:
	if aK != 0 {
		goto bL
	}
	de = 0
	dm = de
	dn = 113
	do = de
	dp = i
	goto bF
bA:
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	by = dd
	aL = i
	goto ak
bK:
	f5 = m.G33
	if bx == f5 {
		f6 = m.G33
		f7 = *(*int32)(unsafe.Add(a, uint32(f6)+44))
		f8 = m.T0[f7].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aK = f8
		goto al
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[256])))
	gb = m.Env.PyObject_Format(m, i, ga)
	a = m.M
	aK = gb
	goto al
bL:
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	by = gc
	aL = aK
	goto ak
bB:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bM
	}
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, di, gg)
	a = m.M
	if gh == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dj = Fn10903(m, bz)
	a = m.M
	if dj == 0 {
		goto N
	}
	z = dj
	goto ah
bC:
	gl = m.Env.PyObject_GetAttr(m, c, dk)
	a = m.M
	B = gl
	goto bD
am:
	if 1073741823 < bC {
		h = aN
		goto y
	}
	dz = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		h = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = aN
	goto y
bG:
	gn = m.G34
	if bB != gn {
		goto bN
	}
	gp = m.G34
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aM = gr
an:
	if aM != 0 {
		goto bO
	}
	dy = 0
	ah = dy
	ai = j
	aj = b
	ak = dy
	al = 113
	am = d
	an = c
	ao = g
	goto I
bH:
	dx = dw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	bC = dx
	aN = j
	goto am
bN:
	gs = m.G33
	if bB == gs {
		gt = m.G33
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aM = gv
		goto an
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[256])))
	gy = m.Env.PyObject_Format(m, j, gx)
	a = m.M
	aM = gy
	goto an
bO:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = gz
	aN = aM
	goto am
bI:
	gD = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	C = gD
	goto bJ
bg:
	bL = dJ
	goto bh
bi:
	gL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dN = gL
	goto bl
bj:
	dM = 20
	goto bk
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		ae = h
		af = s
		goto c
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		ae = h
		af = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ae = h
	af = s
	goto c
Z:
	gR = m.G1
	gS = m.G28
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+50295)
	a = m.M
	goto ao
bo:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	dR = gM
	goto br
bp:
	dQ = 20
	goto bq
bs:
	dT = 0
	gN = m.Env.PyUnicode_CopyCharacters(m, f, K, ac, dT, ad)
	a = m.M
	if gN < dT {
		goto ao
	}
	goto aa
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aP = m.Env.PyObject_VectorcallMethod(m, gW, b+80, int32(-2147483644), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eb = 0
	if aP == 0 {
		k = eb
		l = b
		n = f
		o = 114
		p = d
		q = c
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	gX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[258])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if ef == 0 {
		goto bP
	}
	gZ = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	t = gZ
bQ:
	if t != 0 {
		goto bR
	}
	k = eb
	l = b
	n = f
	o = 115
	p = d
	q = c
	goto a
bP:
	g0 = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	t = g0
	goto bQ
bR:
	g1 = m.G12
	if t == g1 {
		goto as
	}
	g2 = m.G11
	if t == g2 {
		goto as
	}
	g3 = m.G5
	if t != g3 {
		goto bS
	}
as:
	g4 = m.G12
	ei = base.B2i32(t == g4)
bT:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	if ei != 0 {
		goto bU
	}
	aR = 0
z:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		eG = eD
		goto bV
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	eG = eF
bV:
	b3 = aR
	b4 = eG
	b5 = b
	b6 = f
	b7 = d
	b8 = c
	goto aI
bS:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eg <= eh {
		ei = eh
		goto bT
	}
	aT = 0
	aU = t
	aV = 115
	aW = eg
	aX = f
	goto f
au:
	k = 0
	l = b
	n = f
	o = 116
	p = d
	q = c
	goto a
bU:
	g5 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[258])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if em == 0 {
		goto bW
	}
	g7 = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	u = g7
bX:
	if u == 0 {
		goto au
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = en + 1
bY:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	D = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483647), eo)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto A
	}
	bP = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		er = bP
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto A
	}
	er = eq
bZ:
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if D == 0 {
		goto au
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
b0:
	hb = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[260])))
	hc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if ev == 0 {
		goto b1
	}
	hd = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, I, eu)
	a = m.M
	N = hd
b2:
	if N != 0 {
		goto b3
	}
	ew = 0
	O = D
	P = ew
	Q = 117
	R = ew
	S = e
	T = f
	goto g
bW:
	g8 = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	u = g8
	goto bX
b1:
	he = m.Env.PyObject_GetAttr(m, I, eu)
	a = m.M
	N = he
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, hg, b+80, int32(-2147483644), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ez {
		goto aw
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	if eA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	if aQ == 0 {
		k = D
		l = b
		n = f
		o = 117
		p = d
		q = c
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		aR = D
		goto z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		aR = D
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aR = D
	goto z
}
