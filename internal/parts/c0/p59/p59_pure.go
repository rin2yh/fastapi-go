//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p58"
	"unsafe"
)

func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, c, b0, ff, aJ, b1, bB, b2, bC, b3, bD, fg, fh, bE, b4, bF int32
	var b5, aK, fi, fj, fk, bG, fl, fm, b6, bH, bI, b7, fn, b8, b9, bJ int32
	var X, Y, fo, fp, fq, fr, ca, fs, cb, d, b, ft, cc, fu, fv, p int32
	var cd, fw, fx, fy, fz, ce, cf, cg, ch, ci, fA, cj, fB, ck, fC, fD int32
	var q, fE, fF, fG, fH, cl, cm, cn, co, cp, cq, cr, fI, fJ, Z, cs int32
	var ct, cu, cv, fK, fL, H, cw, cx, cy, fM, bK, cz, fN, fO, cA, fP int32
	var bL, cB, fQ, fR, fS, bM, cC, fT, fU, fV, fW, fX, fY, cD, cE, fZ int32
	var f0, f1, cF, f2, cG, f3, cH, cI, f4, aL, f5, cJ, f6, f7, I, f8 int32
	var f9, ga, aM, cK, cL, gb, cM, gc, gd, D, ge, cN, gf, cO, gg, gh int32
	var J, cP, cQ, cR, cS, cT, cU, gi, bN, cV, gj, gk, gl, cW, gm, cX int32
	var gn, gp, E, gq, cY, gr, cZ, gs, gt, K, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, gu, bO, c8, gv, gw, c9, da, gx, gy, e, db, dc, dd, bP int32
	var gz, gA, f, de, df, bQ, dg, gB, dh, gC, di, gD, gE, r, gF, dj int32
	var gG, dk, gH, gI, F, gJ, dl, gK, dm, gL, gM, L, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, aa, dA, dB, dC, dD, dE, dF int32
	var gN, gO, ab, dG, dH, dI, g, dJ, dK, dL, dM, dN, gP, dO, gQ, dP int32
	var gR, gS, s, gT, dQ, gU, dR, gV, gW, G, gX, dS, gY, dT, gZ, g0 int32
	var N, dU, ac, dV, dW, dX, dY, g1, g2, ad, bR, dZ, d0, d1, i, d2 int32
	var d3, d4, d5, d6, g3, bS, d7, g4, g5, d8, g6, aN, g7, aO, g8, g9 int32
	var O, ha, hb, hc, ae, d9, ea, aP, eb, ec, ed, hd, he, P, hf, hg int32
	var hh, aQ, ee, ef, aR, eg, hi, aS, hj, aT, hk, hl, Q, hm, hn, ho int32
	var aU, bT, eh, ei, hp, hq, R, hr, hs, ht, af, ej, ek, aV, bU, el int32
	var em, en, eo, ep, an, ao, aW, aX, aY, bV, ag, ah, ai, aj, ak, eq int32
	var er, hu, bW, es, hv, hw, hx, et, hy, eu, hz, hA, S, hB, hC, hD int32
	var al, ev, ew, aZ, ex, ey, am, ez, eA, bX, eB, u, eC, eD, eE, eF int32
	var t, eG, eH, eI, a0, a1, a2, eJ, eK, eL, eM, bY, a3, a4, a5, a6 int32
	var a7, a8, a9, eN, ba, ap, bb, bc, bd, be, bf, bg, bh, eO, eP, v int32
	var w, x, y, z, A, B, C, eQ, eR, aq, ar, as, at, au, av, aw int32
	var bi, bj, bk, bl, bm, bn, bo, eS, eT, ax, ay, az, aA, aB, aC, bp int32
	var bq, br, bs, bt, bu, eU, eV, aD, aE, bv, aF, aG, eW, bZ, j, k int32
	var l, n, o, eX, eY, T, U, V, W, eZ, e0, e1, e2, e3, e4, h int32
	var bw, e5, e6, bx, e7, e8, aH, by, hE, hF, hG, bz, e9, fa, bA, fb int32
	var fc, fd, aI int32
	var hH int64
	_, _ = fk, hG
	fe = m.G0
	c = fe - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	b0 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ff
	hH = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hH
	if l3 == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto j
	}
	if aJ == 0 {
		goto A
	}
	b1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto B
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 44635
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK + 30796
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aK+124823, c)
	a = m.M
k:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bA == 0 {
		goto u
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fb {
		goto u
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fc
	if fc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
u:
	fd = m.G1
	Fn389(m, fd+44616, 862, fd+2451)
	a = m.M
	aI = 0
l:
	m.G0 = c + 80
	return aI
j:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bz == 0 {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e9 {
		goto k
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fa
	if fa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by + 44635
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = by + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by + 30796
	hE = m.G10
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, by+124823, c+32)
	a = m.M
	goto j
ao:
	aH = X + 2
	goto h
ap:
	aH = X + 3
	goto h
m:
	fs = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[2])))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cc == 0 {
		goto aq
	}
	fu = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, b, cb)
	a = m.M
	p = fu
ar:
	cd = 868
	if p == 0 {
		t = cd
		goto c
	}
	fw = m.G31
	if p == fw {
		goto C
	}
	fx = m.G30
	if p == fx {
		goto C
	}
	fy = m.G5
	if p != fy {
		goto as
	}
C:
	fz = m.G31
	cg = base.B2i32(p == fz)
at:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto D
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if cg != 0 {
		goto au
	}
	fA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[2])))
	fB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ck == 0 {
		goto av
	}
	fC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, d, cj)
	a = m.M
	q = fC
aw:
	if q == 0 {
		t = cd
		goto c
	}
	fE = m.G31
	if q == fE {
		goto E
	}
	fF = m.G30
	if q == fF {
		goto E
	}
	fG = m.G5
	if q != fG {
		goto ax
	}
E:
	fH = m.G31
	cn = base.B2i32(q == fH)
ay:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if cn == 0 {
		goto az
	}
au:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cq + 1
aA:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cr
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Z = m.Env.PyObject_VectorcallMethod(m, fJ, c+56, int32(-2147483647), cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	if Z != 0 {
		goto aB
	}
	t = 869
c:
	eG = m.G1
	Fn389(m, eG+44616, t, eG+2451)
	a = m.M
	h = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bw == 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e5 {
		goto v
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = e6
	if e6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bx == 0 {
		aI = h
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		aI = h
		goto l
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = e8
	if e8 != 0 {
		aI = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aI = h
	goto l
H:
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bJ = l2
		goto aC
	}
	bH = l2
	bI = c + 72 + l2<<2
	b7 = b6
aD:
	fn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fn == 0 {
		aH = bH
		goto h
	}
	b8 = bH + 1
	b9 = b7 + -1
	if b9 != 0 {
		bH = b8
		bI = bI + 4
		b7 = b9
		goto aD
	}
	bJ = b8
aC:
	if uint32(l2+1) < 3 {
		goto m
	}
	X = bJ
	Y = c + 72 + bJ<<2
aE:
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fo == 0 {
		aH = X
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fp != 0 {
		goto aF
	}
	aH = X + 1
	goto h
al:
	bG = 0
	fl = m.G1
	fm = Fn526(m, l3, b1, c+56, bG, c+72, l2, aJ, fl+44635, bG)
	a = m.M
	if fm < bG {
		goto j
	}
	goto H
A:
	if l2 != 2 {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = b4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bF
	goto m
B:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bC
	bD = 0
	fg = m.G1
	fh = Fn526(m, l3, b1, c+56, bD, c+72, l2, aJ, fg+44635, bD)
	a = m.M
	if fh < bD {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto H
am:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = b2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bB
	goto B
aF:
	fq = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if fq == 0 {
		goto ao
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if fr == 0 {
		goto ap
	}
	ca = X + 4
	if ca != 2 {
		X = ca
		Y = Y + 16
		goto aE
	}
	goto m
aq:
	fv = m.Env.PyObject_GetAttr(m, b, cb)
	a = m.M
	p = fv
	goto ar
n:
	if V == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if W == 0 {
		h = T
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		h = T
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	h = T
	goto a
b:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		T = j
		U = k
		V = n
		W = o
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		T = j
		U = k
		V = n
		W = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	T = j
	U = k
	V = n
	W = o
	goto n
o:
	eW = m.G1
	Fn389(m, eW+44616, bv, eW+2451)
	a = m.M
	bZ = 0
	if aE == bZ {
		T = bZ
		U = aD
		V = aF
		W = aG
		goto n
	}
	j = bZ
	k = aD
	l = aE
	n = aF
	o = aG
	goto b
I:
	eU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eU {
		aD = bp
		aE = bq
		bv = br
		aF = bs
		aG = bu
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eV
	if eV != 0 {
		aD = bp
		aE = bq
		bv = br
		aF = bs
		aG = bu
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aD = bp
	aE = bq
	bv = br
	aF = bs
	aG = bu
	goto o
p:
	if aB == 0 {
		aD = ax
		aE = ay
		bv = az
		aF = aA
		aG = aC
		goto o
	}
	bp = ax
	bq = ay
	br = az
	bs = aA
	bt = aB
	bu = aC
	goto I
J:
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		ax = bi
		ay = bj
		az = bl
		aA = bm
		aB = bn
		aC = bo
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		ax = bi
		ay = bj
		az = bl
		aA = bm
		aB = bn
		aC = bo
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ax = bi
	ay = bj
	az = bl
	aA = bm
	aB = bn
	aC = bo
	goto p
q:
	if as == 0 {
		ax = aq
		ay = ar
		az = at
		aA = au
		aB = av
		aC = aw
		goto p
	}
	bi = aq
	bj = ar
	bk = as
	bl = at
	bm = au
	bn = av
	bo = aw
	goto J
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		aq = w
		ar = x
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		aq = w
		ar = x
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aq = w
	ar = x
	as = y
	at = z
	au = A
	av = B
	aw = C
	goto q
y:
	eO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	if ba == 0 {
		aq = bb
		ar = bc
		as = bd
		at = be
		au = bf
		av = bg
		aw = bh
		goto q
	}
	v = ba
	w = bb
	x = bc
	y = bd
	z = be
	A = bf
	B = bg
	C = bh
	goto d
r:
	eN = 0
	ba = a3
	ap = a4
	bb = a5
	bc = a6
	bd = eN
	be = a7
	bf = a8
	bg = eN
	bh = a9
	goto y
L:
	bY = 0
	a3 = bY
	a4 = eJ
	a5 = bY
	a6 = eK
	a7 = eL
	a8 = eM
	a9 = bY
	goto r
s:
	eJ = a0
	eK = a1
	eL = a2
	eM = 0
	goto L
M:
	a0 = eH
	a1 = eI
	a2 = 868
	goto s
as:
	ce = 0
	cf = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cf < ce {
		eH = p
		eI = ce
		goto M
	}
	cg = cf
	goto at
e:
	eC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eC {
		goto N
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eD
	if eD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	if H == 0 {
		h = u
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eE {
		h = u
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eF
	if eF != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	h = u
	goto a
z:
	eB = m.G1
	Fn389(m, eB+44616, bX, eB+2451)
	a = m.M
	u = 0
	goto e
az:
	fV = m.G31
	if b == fV {
		goto O
	}
	fW = m.G30
	if b == fW {
		goto O
	}
	fX = m.G5
	if b != fX {
		goto aK
	}
O:
	fY = m.G31
	cE = base.B2i32(b == fY)
aL:
	fZ = m.G5
	f0 = m.G30
	f1 = m.G31
	cF = base.B2i32(d == f1) | (base.B2i32(d == f0) | base.B2i32(d == fZ))
	if cE != 0 {
		goto aM
	}
	if cF == 0 {
		goto aN
	}
	f2 = m.G31
	er = base.B2i32(d == f2)
aO:
	if er != 0 {
		goto aP
	}
	hu = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[4])))
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		h = bW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[4])))
	h = hw
	goto a
av:
	fD = m.Env.PyObject_GetAttr(m, d, cj)
	a = m.M
	q = fD
	goto aw
ax:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cm < cl {
		eH = q
		eI = cl
		goto M
	}
	cn = cm
	goto ay
aB:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
aQ:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cv
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	H = m.Env.PyObject_VectorcallMethod(m, fL, c+56, int32(-2147483647), cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto P
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if H == 0 {
		bX = 870
		goto z
	}
	cy = Fn393(m, Z, H)
	a = m.M
	if !(0 <= cy) {
		bX = 871
		goto z
	}
	if cy == 0 {
		goto aR
	}
	fM = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cz {
		u = bK
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cz + 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[4])))
	u = fO
	goto e
aR:
	cA = Fn575(m, Z, H)
	a = m.M
	if !(0 <= cA) {
		bX = 873
		goto z
	}
	if cA == 0 {
		goto aS
	}
	fP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[5])))
	cB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cB {
		u = bL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cB + 1
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[5])))
	u = fR
	goto e
aS:
	fS = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[6])))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		u = bM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[6])))
	u = fU
	goto e
aK:
	cD = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= cD {
		cE = cD
		goto aL
	}
	t = 879
	goto c
aT:
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ez {
		h = aZ
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eA
	if eA != 0 {
		h = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	h = aZ
	goto a
Q:
	am = 0
	v = ex
	w = am
	x = am
	y = am
	z = ey
	A = am
	B = am
	C = am
	goto d
aM:
	if cF == 0 {
		goto aU
	}
	f3 = m.G31
	cI = base.B2i32(d == f3)
aV:
	f4 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[7])))
	if cI != 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cJ == 0 {
		goto aX
	}
	f6 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, b, aL)
	a = m.M
	I = f6
aY:
	if I != 0 {
		goto aZ
	}
	t = 885
	goto c
aN:
	cG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cG {
		er = cG
		goto aO
	}
	t = 880
	goto c
aU:
	cH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cH {
		cI = cH
		goto aV
	}
	t = 884
	goto c
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cM == 0 {
		goto a0
	}
	gc = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	D = gc
a1:
	if D != 0 {
		goto a2
	}
	t = 888
	goto c
aX:
	f7 = m.Env.PyObject_GetAttr(m, b, aL)
	a = m.M
	I = f7
	goto aY
aZ:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[5])))
	ga = m.G5
	aM = m.Env.PyNumber_Power(m, f9, I, ga)
	a = m.M
	if aM == 0 {
		a0 = I
		a1 = 0
		a2 = 885
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		h = aM
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		h = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = aM
	goto a
a0:
	gd = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	D = gd
	goto a1
a2:
	ge = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[7])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cO == 0 {
		goto a3
	}
	gg = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, b, cN)
	a = m.M
	J = gg
a4:
	if J != 0 {
		goto a5
	}
	ex = D
	ey = 888
	goto Q
a3:
	gh = m.Env.PyObject_GetAttr(m, b, cN)
	a = m.M
	J = gh
	goto a4
a5:
	cP = 0
	cQ = Fn575(m, D, J)
	a = m.M
	if cP <= cQ {
		goto a6
	}
	do = D
	dp = J
	dq = cP
	dr = 888
	ds = 0
a7:
	dt = do
	du = dp
	dv = 0
	dw = dq
	dx = dr
	dy = ds
a8:
	a3 = dt
	a4 = du
	a5 = dv
	a6 = dw
	a7 = dx
	a8 = dy
	a9 = 0
	goto r
f:
	eq = m.G1
	Fn389(m, eq+44616, ai, eq+2451)
	a = m.M
	j = 0
	k = aj
	l = e
	n = f
	o = ak
	goto b
g:
	ai = ag
	aj = ah
	ak = 0
	goto f
t:
	bV = 0
	v = aW
	w = bV
	x = e
	y = bV
	z = aX
	A = f
	B = aY
	C = bV
	goto d
a9:
	aR = 0
	eg = Fn561(m, e, f)
	a = m.M
	if aR <= eg {
		goto ba
	}
	ag = 904
	ah = aR
	goto g
bb:
	dz = 0
	aa = Fn395(m, F, L, dz)
	a = m.M
	if aa != 0 {
		goto bc
	}
	dA = 0
	ba = r
	ap = F
	bb = dz
	bc = e
	bd = L
	be = dn
	bf = f
	bg = dA
	bh = dA
	goto y
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto R
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto S
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if cQ == 0 {
		goto bd
	}
	gi = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[5])))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		h = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[5])))
	h = gk
	goto a
bd:
	gl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[7])))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cX == 0 {
		goto be
	}
	gn = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, b, cW)
	a = m.M
	E = gn
bf:
	if E != 0 {
		goto bg
	}
	t = 890
	goto c
be:
	gp = m.Env.PyObject_GetAttr(m, b, cW)
	a = m.M
	E = gp
	goto bf
bg:
	gq = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[7])))
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cZ == 0 {
		goto bh
	}
	gs = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	K = gs
bi:
	c0 = 890
	if K != 0 {
		goto bj
	}
	a0 = E
	a1 = 0
	a2 = c0
	goto s
bh:
	gt = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	K = gt
	goto bi
bj:
	c1 = 0
	c2 = Fn575(m, E, K)
	a = m.M
	if !(c1 <= c2) {
		c3 = 0
		dt = K
		du = E
		dv = c1
		dw = c3
		dx = c0
		dy = c3
		goto a8
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if c2 == 0 {
		goto bk
	}
	gu = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[6])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c8 {
		h = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c8 + 1
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[6])))
	h = gw
	goto a
bk:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
bl:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = da
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	e = m.Env.PyObject_VectorcallMethod(m, gy, c+56, int32(-2147483647), da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	if e == 0 {
		t = 893
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bm:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bP
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, gA, c+56, int32(-2147483647), bP)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto W
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if f == 0 {
		ag = 894
		ah = bP
		goto g
	}
	bQ = 0
	dg = Fn393(m, e, f)
	a = m.M
	if !(bQ <= dg) {
		ag = 895
		ah = bQ
		goto g
	}
	if dg == 0 {
		goto a9
	}
	gB = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[9])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if di == 0 {
		goto bn
	}
	gD = m.T0[di].(func(*base.Module, int32, int32) int32)(m, b, dh)
	a = m.M
	r = gD
bo:
	if r != 0 {
		goto bp
	}
	ag = 896
	ah = bQ
	goto g
bn:
	gE = m.Env.PyObject_GetAttr(m, b, dh)
	a = m.M
	r = gE
	goto bo
bp:
	gF = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dk == 0 {
		goto bq
	}
	gH = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, b, dj)
	a = m.M
	F = gH
br:
	if F != 0 {
		goto bs
	}
	aW = r
	aX = 896
	aY = 0
	goto t
bq:
	gI = m.Env.PyObject_GetAttr(m, b, dj)
	a = m.M
	F = gI
	goto br
bs:
	gJ = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[10])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dm == 0 {
		goto bt
	}
	gL = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, d, dl)
	a = m.M
	L = gL
bu:
	dn = 896
	if L != 0 {
		goto bb
	}
	do = r
	dp = F
	dq = e
	dr = dn
	ds = f
	goto a7
bt:
	gM = m.Env.PyObject_GetAttr(m, d, dl)
	a = m.M
	L = gM
	goto bu
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	dF = 896
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[11])))
	ab = m.Env.PyNumber_Multiply(m, gO, aa)
	a = m.M
	if ab == 0 {
		aW = r
		aX = dF
		aY = aa
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Z:
	dI = 0
	g = Fn592(m, r, ab, dI)
	a = m.M
	if g == 0 {
		dJ = 0
		v = r
		w = dJ
		x = e
		y = ab
		z = dF
		A = f
		B = dJ
		C = dI
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dK {
		goto aa
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dL
	if dL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto ab
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN
	if dN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	gP = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[9])))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dP == 0 {
		goto bv
	}
	gR = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, d, dO)
	a = m.M
	s = gR
bw:
	if s != 0 {
		goto bx
	}
	ai = 897
	aj = g
	ak = 0
	goto f
bv:
	gS = m.Env.PyObject_GetAttr(m, d, dO)
	a = m.M
	s = gS
	goto bw
bx:
	gT = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[10])))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dR == 0 {
		goto by
	}
	gV = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, d, dQ)
	a = m.M
	G = gV
bz:
	if G != 0 {
		goto bA
	}
	bp = g
	bq = e
	br = 897
	bs = f
	bt = s
	bu = 0
	goto I
by:
	gW = m.Env.PyObject_GetAttr(m, d, dQ)
	a = m.M
	G = gW
	goto bz
bA:
	gX = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[10])))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dT == 0 {
		goto bB
	}
	gZ = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, b, dS)
	a = m.M
	N = gZ
bC:
	if N != 0 {
		goto bD
	}
	bi = g
	bj = e
	bk = G
	bl = 897
	bm = f
	bn = s
	bo = 0
	goto J
bB:
	g0 = m.Env.PyObject_GetAttr(m, b, dS)
	a = m.M
	N = g0
	goto bC
bD:
	dU = 0
	ac = Fn395(m, G, N, dU)
	a = m.M
	if ac == 0 {
		v = N
		w = g
		x = e
		y = G
		z = 897
		A = f
		B = s
		C = dU
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dV {
		goto ac
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[11])))
	ad = m.Env.PyNumber_Multiply(m, g2, ac)
	a = m.M
	if ad == 0 {
		bR = 0
		ba = bR
		ap = ac
		bb = g
		bc = e
		bd = bR
		be = 897
		bf = f
		bg = s
		bh = bR
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	d1 = 0
	i = Fn592(m, s, ad, d1)
	a = m.M
	if i == 0 {
		v = ad
		w = g
		x = e
		y = d1
		z = 897
		A = f
		B = s
		C = 0
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto af
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	d6 = Fn393(m, g, i)
	a = m.M
	if !(0 <= d6) {
		ai = 898
		aj = g
		ak = i
		goto f
	}
	if d6 == 0 {
		goto bE
	}
	g3 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[4])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d7 {
		j = bS
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d7 + 1
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[4])))
	j = g5
	k = g
	l = e
	n = f
	o = i
	goto b
bE:
	d8 = Fn575(m, g, i)
	a = m.M
	if !(0 <= d8) {
		ai = 900
		aj = g
		ak = i
		goto f
	}
	g6 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[7])))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if d8 == 0 {
		goto bF
	}
	if aO == 0 {
		goto bG
	}
	g8 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	O = g8
bH:
	if O != 0 {
		goto bI
	}
	ai = 901
	aj = g
	ak = i
	goto f
bF:
	if aO == 0 {
		goto bJ
	}
	hd = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	P = hd
bK:
	if P != 0 {
		goto bL
	}
	ai = 903
	aj = g
	ak = i
	goto f
bG:
	g9 = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	O = g9
	goto bH
bI:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[5])))
	hc = m.G5
	ae = m.Env.PyNumber_Power(m, hb, O, hc)
	a = m.M
	if ae == 0 {
		a3 = 0
		a4 = O
		a5 = g
		a6 = e
		a7 = 901
		a8 = f
		a9 = i
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d9 {
		goto ah
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ea
	if ea != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	aP = m.Env.PyNumber_Negative(m, ae)
	a = m.M
	if aP == 0 {
		eb = 0
		v = ae
		w = g
		x = e
		y = eb
		z = 901
		A = f
		B = eb
		C = i
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ec {
		j = aP
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ed
	if ed != 0 {
		j = aP
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	j = aP
	k = g
	l = e
	n = f
	o = i
	goto b
bJ:
	he = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	P = he
	goto bK
bL:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[5])))
	hh = m.G5
	aQ = m.Env.PyNumber_Power(m, hg, P, hh)
	a = m.M
	if aQ == 0 {
		a3 = 0
		a4 = P
		a5 = g
		a6 = e
		a7 = 903
		a8 = f
		a9 = i
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		j = aQ
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		j = aQ
		k = g
		l = e
		n = f
		o = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = aQ
	k = g
	l = e
	n = f
	o = i
	goto b
ba:
	hi = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[7])))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if eg == 0 {
		goto bM
	}
	if aT == 0 {
		goto bN
	}
	hk = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	Q = hk
bO:
	if Q != 0 {
		goto bP
	}
	ag = 905
	ah = aR
	goto g
i:
	j = an
	k = ao
	l = e
	n = f
	o = 0
	goto b
ai:
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	an = en
	ao = ep
	goto i
bM:
	if aT == 0 {
		goto bQ
	}
	hp = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	R = hp
bR:
	if R != 0 {
		goto bS
	}
	ag = 907
	ah = aR
	goto g
bN:
	hl = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	Q = hl
	goto bO
bP:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[5])))
	ho = m.G5
	aU = m.Env.PyNumber_Power(m, hn, Q, ho)
	a = m.M
	if aU == 0 {
		aW = Q
		aX = 905
		aY = 0
		goto t
	}
	bT = 0
	eh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eh {
		an = aU
		ao = bT
		goto i
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ei
	if ei == 0 {
		en = aU
		eo = Q
		ep = bT
		goto ai
	}
	an = aU
	ao = bT
	goto i
bQ:
	hq = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	R = hq
	goto bR
bS:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[5])))
	ht = m.G5
	af = m.Env.PyNumber_Power(m, hs, R, ht)
	a = m.M
	if af == 0 {
		eJ = R
		eK = e
		eL = 907
		eM = f
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	aV = m.Env.PyNumber_Negative(m, af)
	a = m.M
	if aV == 0 {
		aW = af
		aX = 907
		aY = 0
		goto t
	}
	bU = 0
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		an = aV
		ao = bU
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		an = aV
		ao = bU
		goto i
	}
	en = aV
	eo = af
	ep = bU
	goto ai
aP:
	hx = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[7])))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if eu == 0 {
		goto bT
	}
	hz = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, d, et)
	a = m.M
	S = hz
bU:
	if S != 0 {
		goto bV
	}
	t = 883
	goto c
bT:
	hA = m.Env.PyObject_GetAttr(m, d, et)
	a = m.M
	S = hA
	goto bU
bV:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[5])))
	hD = m.G5
	al = m.Env.PyNumber_Power(m, hC, S, hD)
	a = m.M
	if al == 0 {
		a0 = S
		a1 = 0
		a2 = 883
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ev {
		goto ak
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ew
	if ew != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	aZ = m.Env.PyNumber_Negative(m, al)
	a = m.M
	if aZ != 0 {
		goto aT
	}
	ex = al
	ey = 883
	goto Q
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, fK, c, fL, bm, bn, bW, bo, fM, fN, C, aH, fO, fP, fQ, aI int32
	var bX, d, fR, bY, fS, bZ, fT, aJ, fU, fV, fW, b0, b1, fX, n, fY int32
	var fZ, f0, f1, b2, b3, b4, b5, b6, b7, b8, f2, f3, u, b9, ca, f4 int32
	var f5, f6, f7, cb, cc, f8, f9, ga, gb, cd, ce, gc, bp, cf, gd, ge int32
	var gf, cg, gg, ch, gh, gi, k, gj, gk, ci, cj, ck, gl, bq, aK, cl int32
	var l, gm, cm, gn, cn, gp, gq, D, co, gr, gs, cp, cq, cr, gt, aL int32
	var gu, aM, gv, gw, E, gx, gy, gz, T, cs, ct, aN, cu, cv, gA, W int32
	var cw, cx, cy, cz, F, gB, gC, G, aO, cA, cB, cC, br, gD, gE, cD int32
	var cE, b, e, gF, gG, gH, cF, bs, cG, cH, cI, gI, gJ, gK, gL, gM int32
	var gN, cJ, cK, cL, cM, gO, X, o, gP, cN, cO, gQ, gR, gS, cP, gT int32
	var cQ, aP, cR, cS, gU, gV, gW, cT, bt, cU, cV, cW, cX, gX, gY, gZ int32
	var g0, g1, g2, g3, cY, g4, cZ, g5, g6, H, f, c0, c1, c2, aQ, bu int32
	var h, g7, c3, g8, c4, g9, c5, c6, c7, ha, c8, c9, hb, hc, da, hd int32
	var db, dc, he, dd, de, hf, df, hg, dg, hh, dh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, I, ht, di, bv, dj, dk, hu, bw, bx, Y int32
	var dl, dm, v, aR, hv, hw, j, dn, by, do, dp, dq, dr, hx, hy, ds int32
	var bz, hz, dt, du, hA, hB, hC, hD, hE, hF, hG, hH, dv, dw, hI, i int32
	var dx, dy, dz, dA, dB, dC, hJ, dD, dE, bA, aS, dF, g, dG, dH, Z int32
	var hK, hL, hM, hN, dI, dJ, bB, dK, dL, dM, dN, dO, J, U, hO, hP int32
	var hQ, V, aT, dP, dQ, dR, dS, aa, hR, bC, dT, dU, aU, dV, hS, hT int32
	var dW, bD, hU, dX, dY, hV, hW, hX, hY, hZ, h0, h1, h2, dZ, d0, h3 int32
	var x, d1, d2, d3, h4, h5, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, p, y, q, z, A, h6, eg, h7, eh, h8, h9, r, ia, ib int32
	var ic, id, ei, ej, ek, el, em, aV, en, eo, B, aW, ep, eq, ab, ac int32
	var ad, ae, af, ag, er, es, et, aX, aY, aZ, a0, eu, ev, ew, ex, ey int32
	var ah, bE, bF, ez, ai, aj, ak, al, am, eA, eB, eC, eD, eE, ie, ig int32
	var eF, ih, ii, an, eG, eH, eI, eJ, eK, ij, ik, eL, il, im, ao, eM int32
	var eN, eO, eP, eQ, eR, s, eS, bG, bH, bI, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, a1, a2, a3, a4, a5, a6, a7, a8, e5, a9 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, ap, aq, ar, as, at, au, av, aw, ax, ff, fg, ba, K, bb int32
	var bc, bd, L, be, bf, fh, fi, fj, fk, bg, bS, bh, bi, bj, bk, fl int32
	var bT, ay, az, aA, aB, aC, aD, aE, fm, fn, N, O, P, Q, R, S int32
	var fo, fp, fq, fr, fs, ft, fu, fv, w, t, bl, fw, fx, fy, aF, aG int32
	var in, io, ip, fz, fA, fB, fC, iq, ir, fD, bU, fE, fF, is, it, fG int64
	var fH, iu, iv, fI, fJ int64
	var iw, ix, iy float64
	_, _, _ = fQ, fW, hq
	bV = 0
	fK = m.G0
	c = fK - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bV
	fL = m.G1
	in = *(*int64)(unsafe.Add(a, uint32(fL)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = in
	if l3 == bV {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto b
	}
	if bm == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ + 47791
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ + 125401
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aJ+124823, c+16)
	a = m.M
b:
	fy = m.G1
	Fn389(m, fy+47772, 1021, fy+2451)
	a = m.M
	aF = 0
	aG = c
h:
	m.G0 = aG + 80
	return aF
L:
	if n != 0 {
		goto aC
	}
	s = 1035
a:
	eS = m.G1
	Fn389(m, eS+47772, s, eS+2451)
	a = m.M
	w = 0
	t = c
c:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if bl == 0 {
		aF = w
		aG = t
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fw {
		aF = w
		aG = t
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fx
	if fx != 0 {
		aF = w
		aG = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aF = w
	aG = t
	goto h
aD:
	fX = m.Env.PyObject_GetAttr(m, d, bY)
	a = m.M
	n = fX
	goto L
aE:
	if C == 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b1
	if b1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
s:
	fR = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[2])))
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if bZ == 0 {
		goto aD
	}
	fT = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, bY)
	a = m.M
	n = fT
	goto L
J:
	if l2 != 1 {
		goto aB
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	d = aI
	goto s
K:
	bo = 0
	fM = m.G1
	fN = Fn526(m, l3, l1+l2<<2, c+72, bo, c+68, l2, bm, fM+47791, bo)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fN < bo {
		goto aE
	}
	if l2 != 0 {
		d = C
		goto s
	}
	if C != 0 {
		d = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH + 47791
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH + 125401
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aH+124823, c+48)
	a = m.M
	goto b
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bn
	goto K
i:
	if Q == 0 {
		goto t
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fo {
		goto t
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fp
	if fp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	if P == 0 {
		goto u
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto u
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if S == 0 {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fs {
		goto v
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ft
	if ft != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if R == 0 {
		w = N
		t = O
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fu {
		w = N
		t = O
		goto c
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fv
	if fv != 0 {
		w = N
		t = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	w = N
	t = O
	goto c
w:
	fm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fm {
		N = ay
		O = az
		P = aA
		Q = aC
		R = aD
		S = aE
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fn
	if fn != 0 {
		N = ay
		O = az
		P = aA
		Q = aC
		R = aD
		S = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	N = ay
	O = az
	P = aA
	Q = aC
	R = aD
	S = aE
	goto i
x:
	fl = m.G1
	Fn389(m, fl+47772, bS, fl+2451)
	a = m.M
	bT = 0
	if bh == bT {
		N = bT
		O = c
		P = bg
		Q = bi
		R = bj
		S = bk
		goto i
	}
	ay = bT
	az = c
	aA = bg
	aB = bh
	aC = bi
	aD = bj
	aE = bk
	goto w
j:
	if K == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if L == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	bg = ba
	bS = bb
	bh = bc
	bi = bd
	bj = be
	bk = bf
	goto x
A:
	ff = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ff {
		ba = aq
		K = ar
		bb = as
		bc = at
		bd = au
		L = av
		be = aw
		bf = ax
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fg
	if fg != 0 {
		ba = aq
		K = ar
		bb = as
		bc = at
		bd = au
		L = av
		be = aw
		bf = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ba = aq
	K = ar
	bb = as
	bc = at
	bd = au
	L = av
	be = aw
	bf = ax
	goto j
M:
	if bJ == 0 {
		ba = bK
		K = bL
		bb = bM
		bc = bN
		bd = bO
		L = bP
		be = bQ
		bf = bR
		goto j
	}
	ap = bJ
	aq = bK
	ar = bL
	as = bM
	at = bN
	au = bO
	av = bP
	aw = bQ
	ax = bR
	goto A
N:
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
O:
	bJ = e5
	bK = e7
	bL = e8
	bM = e9
	bN = e6
	bO = 0
	bP = fa
	bQ = fb
	bR = fc
	goto M
k:
	e5 = 0
	a9 = a1
	e6 = a2
	e7 = a3
	e8 = a4
	e9 = a5
	fa = a6
	fb = a7
	fc = a8
	goto N
P:
	e4 = 0
	a1 = eY
	a2 = eZ
	a3 = e0
	a4 = e4
	a5 = e1
	a6 = e4
	a7 = e2
	a8 = e3
	goto k
Q:
	eX = 0
	eY = eT
	eZ = eU
	e0 = eV
	e1 = eW
	e2 = eX
	e3 = eX
	goto P
B:
	eT = bG
	eU = bH
	eV = 0
	eW = bI
	goto Q
aC:
	fY = m.G31
	if n == fY {
		goto R
	}
	fZ = m.G30
	if n == fZ {
		goto R
	}
	f0 = m.G5
	if n != f0 {
		goto aH
	}
R:
	f1 = m.G31
	b4 = base.B2i32(n == f1)
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if b4 == 0 {
		goto aJ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
aK:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b8
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	u = m.Env.PyObject_VectorcallMethod(m, f3, c+72, int32(-2147483647), b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if u != 0 {
		goto aL
	}
	s = 1036
	goto a
aH:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aI
	}
	bG = n
	bH = b2
	bI = 1035
	goto B
U:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if eB == 0 {
		goto aM
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eE
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ig
	eF = 1037
	ih = m.G25
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	an = Fn400(m, ii, c+76, -2147483647)
	a = m.M
	if an == eE {
		s = eF
		goto a
	}
	eG = 0
	Fn402(m, an, eG, eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eH {
		s = eF
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eI
	eJ = 1037
	if eI != 0 {
		s = eJ
		goto a
	}
	eQ = an
	eR = eJ
aN:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	s = eR
	goto a
aJ:
	f8 = m.G31
	if d == f8 {
		goto W
	}
	f9 = m.G30
	if d == f9 {
		goto W
	}
	ga = m.G5
	if d != ga {
		goto aO
	}
W:
	gb = m.G31
	ce = base.B2i32(d == gb)
aP:
	if ce != 0 {
		goto aQ
	}
	gc = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[15])))
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		w = bp
		t = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[15])))
	w = ge
	t = c
	goto c
aL:
	f4 = m.G31
	if u == f4 {
		goto X
	}
	f5 = m.G30
	if u == f5 {
		goto X
	}
	f6 = m.G5
	if u != f6 {
		goto aR
	}
X:
	f7 = m.G31
	eB = base.B2i32(u == f7)
	goto U
aR:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cb <= cc {
		eB = cc
		goto U
	}
	bG = u
	bH = cb
	bI = 1036
	goto B
aO:
	cd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cd {
		ce = cd
		goto aP
	}
	s = 1041
	goto a
aQ:
	gf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[9])))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if ch == 0 {
		goto aS
	}
	gh = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	k = gh
aT:
	if k != 0 {
		goto aU
	}
	s = 1046
	goto a
aS:
	gi = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	k = gi
	goto aT
aU:
	gj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gk = m.G36
	if gj != gk {
		goto aV
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if ci <= 1073741823 {
		goto aW
	}
	l = k
C:
	gm = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[10])))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cn == 0 {
		goto aX
	}
	gp = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	D = gp
aY:
	if D != 0 {
		goto aZ
	}
	bE = 1047
	bF = 0
Y:
	ez = 0
	ai = ez
	aj = l
	ak = bE
	al = bF
	am = ez
l:
	eA = m.G1
	Fn389(m, eA+47772, ak, eA+2451)
	a = m.M
	ay = 0
	az = c
	aA = ai
	aB = aj
	aC = 0
	aD = al
	aE = am
	goto w
Z:
	if 1073741823 < bq {
		l = aK
		goto C
	}
	cl = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		l = aK
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = aK
	goto C
aV:
	ck = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ck != 0 {
		goto a0
	}
	bG = k
	bH = 0
	bI = 1046
	goto B
aW:
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	bq = cj
	aK = k
	goto Z
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = gl
	aK = ck
	goto Z
aX:
	gq = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	D = gq
	goto aY
aZ:
	co = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[4])))
	cp = Fn597(m, D, gs)
	a = m.M
	if co <= cp {
		goto a1
	}
	ew = D
	ex = co
	ey = 1047
a2:
	ah = 0
	ap = ew
	aq = ah
	ar = ex
	as = ey
	at = l
	au = ah
	av = ah
	aw = ah
	ax = ah
	goto A
a1:
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto aa
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	gt = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[10])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cp == 0 {
		goto a3
	}
	if aM == 0 {
		goto a4
	}
	gv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	E = gv
a5:
	if E != 0 {
		goto a6
	}
	bE = 1049
	bF = 0
	goto Y
ab:
	eT = eu
	eU = l
	eV = 0
	eW = ev
	goto Q
m:
	ai = e
	aj = aY
	ak = aZ
	al = a0
	am = 0
	goto l
ac:
	aX = 0
	ap = er
	aq = e
	ar = es
	as = et
	at = b
	au = aX
	av = aX
	aw = aX
	ax = aX
	goto A
d:
	bg = ac
	bS = ad
	bh = ab
	bi = ae
	bj = af
	bk = ag
	goto x
n:
	h6 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[7])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if eh == 0 {
		goto a7
	}
	h8 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, d, eg)
	a = m.M
	r = h8
a8:
	if r != 0 {
		goto a9
	}
	ab = p
	ac = y
	ad = 1067
	ae = q
	af = z
	ag = A
	goto d
ad:
	p = ec
	y = ed
	q = ee
	z = ef
	A = eb
	goto n
ae:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	eb = d5
	ec = d6
	ed = d7
	ee = d9
	ef = ea
	goto ad
a3:
	if aM == 0 {
		goto ba
	}
	gB = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	G = gB
bb:
	if G != 0 {
		goto bc
	}
	bE = 1052
	bF = 0
	goto Y
a4:
	gw = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	E = gw
	goto a5
a6:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[16])))
	gz = m.G5
	T = m.Env.PyNumber_Power(m, gy, E, gz)
	a = m.M
	if T == 0 {
		ew = E
		ex = 0
		ey = 1049
		goto a2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	aN = Fn622(m, l, T)
	a = m.M
	if aN == 0 {
		eu = T
		ev = 1049
		goto ab
	}
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	gA = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cw + 1
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(cx <= 1073741823) {
		cy = 0
		p = aN
		y = cy
		q = W
		z = 0
		A = cy
		goto n
	}
	cz = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	F = 0
	if cz == F {
		d5 = F
		d6 = aN
		d7 = F
		d8 = l
		d9 = W
		ea = F
		goto ae
	}
	p = aN
	y = F
	q = W
	z = F
	A = F
	goto n
ba:
	gC = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	G = gC
	goto bb
bc:
	aO = m.Env.PyNumber_Negative(m, G)
	a = m.M
	if aO == 0 {
		eu = G
		ev = 1052
		goto ab
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cC = 0
	br = 1053
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[4])))
	cD = Fn403(m, aO, gE)
	a = m.M
	if !(cC <= cD) {
		ai = aO
		aj = l
		ak = br
		al = cC
		am = 0
		goto l
	}
	cE = cD
	b = l
	e = aO
be:
	if cE == 0 {
		goto ai
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gG = m.G36
	gH = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[17])))
	if gF != gG {
		goto bf
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs&1 == 0 {
		goto bg
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cG {
		o = b
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 1
	o = b
aj:
	gP = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[4])))
	if o != cN {
		goto bh
	}
	aP = 1
D:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if aP == 0 {
		goto ai
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gV = m.G36
	gW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[17])))
	if gU != gV {
		goto bi
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt&1 == 0 {
		goto bj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cU {
		aU = b
		goto bk
	}
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	bC = cV
	dT = b
bl:
	if 1073741823 < bC {
		goto al
	}
	dU = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	if dU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
al:
	aU = dT
bk:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hS = m.G36
	hT = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[6])))
	if dV != hS {
		goto bm
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD&1 == 0 {
		goto bn
	}
	hU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = hU
e:
	if x != 0 {
		goto bo
	}
	aY = aU
	aZ = 1055
	a0 = 0
	goto m
bp:
	ai = x
	aj = aU
	ak = br
	al = d3
	am = 0
	goto l
o:
	if aa != 0 {
		goto bq
	}
	aY = b
	aZ = 1054
	a0 = 0
	goto m
am:
	eY = f
	eZ = b
	e0 = e
	e1 = aQ
	e2 = dS
	e3 = f
	goto P
p:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = v
	j = m.Env.PyObject_VectorcallMethod(m, hw, c+72, int32(-2147483647), aR)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dn {
		goto E
	}
	by = dn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		dp = by
		goto br
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto E
	}
	dp = do
br:
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if j == 0 {
		dS = aR
		goto am
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hx = m.G36
	hy = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[6])))
	if dr != hx {
		goto bs
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bz&1 == 0 {
		goto bt
	}
	hz = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	i = hz
f:
	if i != 0 {
		goto bu
	}
	dx = 0
	e5 = j
	a9 = f
	e6 = b
	e7 = e
	e8 = dx
	e9 = aQ
	fa = dx
	fb = aR
	fc = f
	goto N
an:
	if 1073741823 < bx {
		goto ao
	}
	dl = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		v = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dm + 1
	v = Y
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	bx = bw
	Y = h
	goto an
bv:
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cW != 0 {
		goto bw
	}
	bv = di
bx:
	dj = 5
	dk = base.I32_div_s(bv, dj)
	hu = m.Env.PyLong_FromLong(m, dk-base.B2i32(bv < dk*dj))
	a = m.M
	aa = hu
	goto o
ai:
	g3 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[10])))
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if cZ == 0 {
		goto by
	}
	g5 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	H = g5
bz:
	if H != 0 {
		goto bA
	}
	aY = b
	aZ = 1059
	a0 = 0
	goto m
q:
	if X != 0 {
		o = X
		goto aj
	}
	aY = b
	aZ = br
	a0 = 0
	goto m
bB:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cH != 0 {
		goto bC
	}
	cK = cJ
bD:
	cL = 5
	cM = base.I32_rem_s(cK, cL)
	gO = m.Env.PyLong_FromLong(m, cM>>31&cL+cM)
	a = m.M
	X = gO
	goto q
bf:
	gN = m.Env.PyNumber_Remainder(m, b, cF)
	a = m.M
	X = gN
	goto q
bg:
	cH = bs & 2
	cI = int32(uint32(bs) >> 3)
	if cI == 1 {
		goto bB
	}
	if cI != 2 {
		goto bE
	}
	io = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fz = io<<30 | ip
	if cH != 0 {
		goto bF
	}
	fA = fz
bG:
	fB = 5
	fC = base.I64_rem_s(fA, fB)
	gI = m.Env.PyLong_FromLongLong(m, fC>>63&fB+fC)
	a = m.M
	X = gI
	goto q
bE:
	gJ = m.G36
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+48))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	gM = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, b, cF)
	a = m.M
	X = gM
	goto q
bF:
	fA = 0 - fz
	goto bG
bC:
	cK = 0 - cJ
	goto bD
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gQ = m.G36
	if cO == gQ {
		gR = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aP = gR & 1
		goto D
	}
	gS = m.G35
	if cO == gS {
		iw = *(*float64)(unsafe.Add(a, uint32(o)+8))
		aP = base.F64_eq(iw, float64(0))
		goto D
	}
	cP = 0
	gT = m.Env.PyObject_RichCompare(m, o, cN, int32(2))
	a = m.M
	cQ = Fn424(m, gT)
	a = m.M
	if cP <= cQ {
		aP = cQ
		goto D
	}
	er = o
	es = cP
	et = 1053
	goto ac
bi:
	g2 = m.Env.PyNumber_InPlaceFloorDivide(m, b, cT)
	a = m.M
	aa = g2
	goto o
bj:
	cW = bt & 2
	cX = int32(uint32(bt) >> 3)
	if cX == 1 {
		goto bv
	}
	if cX != 2 {
		goto bH
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fD = iq<<30 | ir
	if cW != 0 {
		goto bI
	}
	bU = fD
bJ:
	fE = 5
	fF = base.I64_div_s(bU, fE)
	gX = m.Env.PyLong_FromLongLong(m, fF-base.I64_extend_i32_u(base.B2i32(bU < fF*fE)))
	a = m.M
	aa = gX
	goto o
bH:
	gY = m.G36
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+116))
	g1 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	aa = g1
	goto o
bI:
	bU = 0 - fD
	goto bJ
by:
	g6 = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	H = g6
	goto bz
bA:
	f = m.Env.PyNumber_Negative(m, H)
	a = m.M
	if f == 0 {
		er = H
		es = 0
		et = 1059
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c2 + 1
bK:
	aQ = 1060
	bu = 0
	h = m.Env.PyNumber_Negative(m, b)
	a = m.M
	if h == bu {
		dS = bu
		goto am
	}
	g7 = m.G5
	if b == g7 {
		goto bL
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = m.G36
	if c3 != g8 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(c4) {
		goto bM
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c5 = g9 * (1 - c4&3)
	if c5 != 0 {
		goto bN
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c6 {
		I = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 + 1
	I = b
g:
	if I != 0 {
		goto bO
	}
bP:
	a1 = f
	a2 = b
	a3 = e
	a4 = h
	a5 = aQ
	a6 = 0
	a7 = bu
	a8 = f
	goto k
bO:
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = ht
	Y = I
	goto an
bL:
	hr = m.G5
	hs = m.Env.PyNumber_And(m, hr, h)
	a = m.M
	I = hs
	goto g
F:
	dd = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	if dd == 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+52))
	if de == 0 {
		goto r
	}
	hf = m.G41
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, b, h)
	a = m.M
	if hf != df {
		I = df
		goto g
	}
	hg = m.G41
	dg = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < dg {
		goto r
	}
	hh = m.G41
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = dh
	if dh != 0 {
		goto r
	}
	hi = m.G41
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 38
	hj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hk
	hn = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 72
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+125184, c)
	a = m.M
	goto bP
ar:
	hd = m.G36
	db = *(*int32)(unsafe.Add(a, uint32(hd)+48))
	if db == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+52))
	if dc == 0 {
		goto F
	}
	he = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, b, h)
	a = m.M
	I = he
	goto g
bM:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hc&1 == 0 {
		goto ar
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if da <= 1073741823 {
		goto bQ
	}
	v = h
	goto p
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(c7) {
		goto ar
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = ha * (1 - c7&3)
	if c8 != 0 {
		goto bR
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c9 <= 1073741823 {
		goto bS
	}
	v = h
	goto p
bR:
	hb = m.Env.PyLong_FromSsize_t(m, c8&c5)
	a = m.M
	I = hb
	goto g
bS:
	bw = c9 + 1
	goto ap
bQ:
	bw = da + 1
	goto ap
bw:
	bv = 0 - di
	goto bx
bT:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dt != 0 {
		goto bU
	}
	dw = dv
bV:
	hI = m.Env.PyLong_FromLong(m, dw+-1)
	a = m.M
	i = hI
	goto f
bs:
	hF = m.G35
	if dr != hF {
		goto bW
	}
	ix = *(*float64)(unsafe.Add(a, uint32(j)+8))
	hG = m.Env.PyFloat_FromDouble(m, base.F64_add(ix, float64(-1)))
	a = m.M
	i = hG
	goto f
bt:
	dt = bz & 2
	du = int32(uint32(bz) >> 3)
	if du == 1 {
		goto bT
	}
	if du != 2 {
		goto bX
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	fG = is<<30 | it
	if dt != 0 {
		goto bY
	}
	fH = fG
bZ:
	hA = m.Env.PyLong_FromLongLong(m, fH+-1)
	a = m.M
	i = hA
	goto f
bX:
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+48))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hE = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, j, ds)
	a = m.M
	i = hE
	goto f
bY:
	fH = 0 - fG
	goto bZ
bW:
	hH = m.Env.PyNumber_Subtract(m, j, ds)
	a = m.M
	i = hH
	goto f
bU:
	dw = 0 - dv
	goto bV
bu:
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dA = 0
	dB = Fn575(m, f, i)
	a = m.M
	if !(dA <= dB) {
		a1 = f
		a2 = b
		a3 = e
		a4 = 0
		a5 = aQ
		a6 = i
		a7 = dA
		a8 = f
		goto k
	}
	if dB == 0 {
		goto b0
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dC + 1
b1:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = hJ
	aS = f
b2:
	if 1073741823 < bA {
		g = aS
		goto G
	}
	dF = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		g = aS
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = aS
G:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto at
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	if Z == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	hK = m.G31
	if g == hK {
		goto au
	}
	hL = m.G30
	if g == hL {
		goto au
	}
	hM = m.G5
	if g != hM {
		goto b3
	}
au:
	hN = m.G31
	dJ = base.B2i32(g == hN)
b4:
	if dJ != 0 {
		goto b5
	}
	J = f
	U = b
b6:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[17])))
	hQ = m.G5
	V = m.Env.PyNumber_Power(m, hP, e, hQ)
	a = m.M
	if V != 0 {
		goto b7
	}
	ab = U
	ac = e
	ad = 1065
	ae = 0
	af = g
	ag = J
	goto d
b0:
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dD <= 1073741823) {
		g = i
		goto G
	}
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	bA = dE
	aS = i
	goto b2
b3:
	dI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto b4
	}
	ab = b
	ac = e
	ad = 1061
	ae = 0
	af = g
	ag = f
	goto d
b5:
	bB = m.Env.PyNumber_InPlaceRshift(m, b, g)
	a = m.M
	if bB == 0 {
		ab = b
		ac = e
		ad = 1062
		ae = 0
		af = g
		ag = f
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	dM = Fn395(m, f, g, 1)
	a = m.M
	if dM == 0 {
		ai = e
		aj = bB
		ak = 1063
		al = g
		am = f
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	J = dM
	U = bB
	goto b6
b7:
	aT = m.Env.PyNumber_Lshift(m, V, J)
	a = m.M
	if aT == 0 {
		dP = 0
		a1 = V
		a2 = U
		a3 = e
		a4 = dP
		a5 = 1065
		a6 = dP
		a7 = g
		a8 = J
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		eb = J
		ec = U
		ed = e
		ee = aT
		ef = g
		goto ad
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		p = U
		y = e
		q = aT
		z = g
		A = J
		goto n
	}
	d5 = J
	d6 = U
	d7 = e
	d8 = V
	d9 = aT
	ea = g
	goto ae
bq:
	hR = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = hR
	dT = aa
	goto bl
b8:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dX != 0 {
		goto b9
	}
	d0 = dZ
ca:
	h3 = m.Env.PyLong_FromLong(m, d0+-1)
	a = m.M
	x = h3
	goto e
bm:
	h0 = m.G35
	if dV != h0 {
		goto cb
	}
	iy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	h1 = m.Env.PyFloat_FromDouble(m, base.F64_add(iy, float64(-1)))
	a = m.M
	x = h1
	goto e
bn:
	dX = bD & 2
	dY = int32(uint32(bD) >> 3)
	if dY == 1 {
		goto b8
	}
	if dY != 2 {
		goto cc
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fI = iu<<30 | iv
	if dX != 0 {
		goto cd
	}
	fJ = fI
ce:
	hV = m.Env.PyLong_FromLongLong(m, fJ+-1)
	a = m.M
	x = hV
	goto e
cc:
	hW = m.G36
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+48))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	hZ = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, e, dW)
	a = m.M
	x = hZ
	goto e
cd:
	fJ = 0 - fI
	goto ce
cb:
	h2 = m.Env.PyNumber_InPlaceSubtract(m, e, dW)
	a = m.M
	x = h2
	goto e
b9:
	d0 = 0 - dZ
	goto ca
bo:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	d3 = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[4])))
	d4 = Fn403(m, x, h5)
	a = m.M
	if d3 <= d4 {
		cE = d4
		b = aU
		e = x
		goto be
	}
	goto bp
a7:
	h9 = m.Env.PyObject_GetAttr(m, d, eg)
	a = m.M
	r = h9
	goto a8
a9:
	ia = m.G31
	if r == ia {
		goto ay
	}
	ib = m.G30
	if r == ib {
		goto ay
	}
	ic = m.G5
	if r != ic {
		goto cf
	}
ay:
	id = m.G31
	ek = base.B2i32(r == id)
cg:
	el = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	if ek != 0 {
		goto ch
	}
	B = p
I:
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aW != 0 {
		goto ci
	}
	bg = y
	bS = 1069
	bh = B
	bi = q
	bj = z
	bk = A
	goto x
cf:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ei <= ej {
		ek = ej
		goto cg
	}
	bJ = r
	bK = y
	bL = 0
	bM = 1067
	bN = p
	bO = q
	bP = ei
	bQ = z
	bR = A
	goto M
ch:
	aV = m.Env.PyNumber_Negative(m, p)
	a = m.M
	if aV == 0 {
		ab = p
		ac = y
		ad = 1068
		ae = q
		af = z
		ag = A
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < en {
		B = aV
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eo
	if eo != 0 {
		B = aV
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = aV
	goto I
ci:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ep + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = B
	eq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eq {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eq + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = q
	ay = aW
	az = c
	aA = y
	aB = B
	aC = q
	aD = z
	aE = A
	goto w
aM:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eK
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ik
	eL = 1039
	il = m.G44
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	ao = Fn400(m, im, c+76, -2147483647)
	a = m.M
	if ao == eK {
		s = eL
		goto a
	}
	eM = 0
	Fn402(m, ao, eM, eM)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eN {
		s = eL
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eO
	eP = 1039
	if eO != 0 {
		s = eP
		goto a
	}
	eQ = ao
	eR = eP
	goto aN
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3266(m, l0)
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
	Fn3351(m, di, b+44, b+76, b+72)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 51359
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	L = m.Env.PyObject_CallFunction(m, fP, dC+30796, b)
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
	Fn3258(m, dI+3400, f, dI+2019)
	a = m.M
	goto j
M:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto c
aA:
	fp = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[20])))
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
	Fn3258(m, cy+3377, D, cy+2019)
	a = m.M
	Fn3351(m, l1, b+56, b+64, b+60)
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
	Fn3283(m, fl, fm, fn, fo)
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
	r = Fn3282(m, P, a8, a7)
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
	bg = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[21])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[22])))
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
	q = Fn3282(m, Q, bu, bv)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[23])))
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
	m.Env.PyErr_SetString(m, dS, dQ+79133)
	a = m.M
	f = aV
	goto b
aZ:
	aW = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[24])))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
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
	av = Fn3298(m, au)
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[26])))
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
	m.Env.PyErr_SetString(m, eY, eW+3668)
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
	Fn3350(m, c)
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
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[27])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[26])))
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
	m.Env.PyErr_SetString(m, eh, ef+3668)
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
	bS = Fn3271(m, c, ei, b+68)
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[28])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[28])))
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
	eC = m.Env.PyErr_Format(m, eB, ez+51505, b+32)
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
	eM = m.Env.PyErr_Format(m, eL, eJ+125133, b+16)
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[26])))
	if aC != eP {
		d = j
		goto C
	}
bh:
	eQ = m.G1
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetString(m, eS, eQ+79260)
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
	b6 = Fn3271(m, d, eZ, b+68)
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
	e4 = Fn3287(m, e3, b+68)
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
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19531)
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
	m.Env.PyErr_SetString(m, ff, fd+56327)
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
	ft = m.Env.Py_EnterRecursiveCall(m, fs+19531)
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
	m.Env.PyErr_SetString(m, fx, fv+56327)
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
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, d9, b, f, ea, eb, ba, ec, ed, ee, bb, bc, ef, aB, eg, R int32
	var bd, be, eh, ei, ej, aC, E, h, F, G, af, bf, aD, aE, aF, S int32
	var k, bg, bh, bi, bj, ek, el, em, en, bk, bl, bm, bn, bo, bp, eo int32
	var bq, ep, br, eq, er, aG, bs, bt, es, aH, et, eu, bu, ev, ew, ex int32
	var ey, H, bv, bw, bx, by, aI, ag, bz, ez, eA, eB, eC, bA, eD, bB int32
	var eE, eF, i, eG, eH, eI, eJ, bC, bD, bE, bF, bG, aJ, bH, eK, l int32
	var eL, eM, ah, ai, bI, bJ, bK, bL, T, I, bM, bN, bO, e, bP, bQ int32
	var bR, bS, bT, t, aj, bU, eN, eO, eP, eQ, bV, eR, bW, eS, eT, c int32
	var U, eU, bX, eV, eW, aK, bY, eX, bZ, b0, eY, ak, b1, eZ, V, aL int32
	var b2, aM, b3, b4, b5, b6, W, b7, aN, aO, aP, e0, e1, aQ, b8, e2 int32
	var aR, b9, e3, ca, cb, n, e4, e5, e6, e7, e8, al, cc, cd, e9, fa int32
	var fb, ce, fc, fd, cf, fe, ff, fg, fh, fi, cg, fj, fk, fl, fm, o int32
	var fn, fo, fp, fq, fr, am, ch, ci, fs, ft, X, cj, an, p, fu, fv int32
	var fw, fx, fy, ao, ck, cl, aS, aT, u, g, cm, cn, co, cp, cq, Y int32
	var fz, fA, fB, fC, cr, cs, ct, cu, cv, aU, fD, fE, fF, cw, fG, aV int32
	var cx, fH, fI, x, aW, cy, cz, v, fJ, fK, ap, aq, cA, cB, cC, cD int32
	var Z, cE, cF, J, cG, w, cH, cI, cJ, cK, cL, cM, fL, cN, fM, cO int32
	var fN, fO, ar, cP, cQ, cR, as, fP, cS, fQ, aX, fR, aa, cT, cU, fS int32
	var fT, fU, aY, cV, fV, y, fW, cW, fX, cX, fY, fZ, at, cY, cZ, c0 int32
	var aZ, c1, c2, f0, a0, f1, ab, c3, c4, f2, f3, f4, c5, q, f5, f6 int32
	var a1, a2, c6, c7, c8, c9, ac, K, da, db, dc, f7, dd, de, df, dg int32
	var j, dh, f8, f9, ga, z, di, gb, gc, r, dj, dk, dl, dm, dn, do int32
	var dp, gd, dq, dr, A, ge, ds, dt, du, L, gf, dv, dw, B, dx, dy int32
	var dz, au, gg, C, dA, gh, av, a3, dB, dC, dD, dE, ad, N, dF, dG int32
	var dH, O, dI, dJ, dK, dL, dM, dN, dO, gi, a4, D, gj, dP, a5, dQ int32
	var a6, dR, gk, dS, dT, dU, dV, gl, dW, aw, dX, dY, gm, gn, a7, dZ int32
	var d0, gp, gq, d, ax, d1, d2, s, ay, d3, d4, az, d5, d6, a8, gr int32
	var d7, aA, a9 int32
	var d8 int64
	var gs, gt, P, Q float64
	_, _ = eB, eP
	ae = 0
	d9 = m.G0
	b = d9 - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ea {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		a9 = ae
	}
B:
	m.G0 = b + 48
	return a9
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4408(m, l0)
	a = m.M
	a9 = aA
	goto B
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay == 0 {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d3 {
		goto k
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4
	if d4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	a8 = 0
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gr == a8 {
		aA = a8
		goto i
	}
	d7 = m.G1
	Fn4543(m)
	a = m.M
	Fn4395(m, d7+20509, s, d7+1687)
	a = m.M
	aA = a8
	goto i
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax == 0 {
		s = d
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		s = d
		goto c
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2
	if d2 != 0 {
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	s = d
	goto c
e:
	d = 149
	goto a
C:
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fK = m.G43
	if fJ == fK {
		goto ap
	}
	Z = v
	cE = b + 28
	cF = -2147483648
	J = 0
aq:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	w = Fn4386(m, Z, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	if J == cG {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	cM = 147
	if w == cL {
		d = cM
		goto a
	}
	fL = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[29])))
	fM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cO == 0 {
		goto ar
	}
	fN = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, w, cN)
	a = m.M
	ar = fN
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	if ar == 0 {
		d = cM
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = m.G5
	if as != fP {
		goto at
	}
	cS = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[31])))
	fR = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aX, fR)
	a = m.M
	if aa == 0 {
		goto au
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cT + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	y = aa
aw:
	fW = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[32])))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cX == 0 {
		goto ax
	}
	fY = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, y, cW)
	a = m.M
	at = fY
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if at != 0 {
		goto az
	}
	d = 148
	goto a
ao:
	E = *(*int32)(unsafe.Add(a, uint32(f)+36))
	h = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = d8
	F = *(*int32)(unsafe.Add(a, uint32(f)+44))
	G = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = d8
	if l2 != 0 {
		goto aA
	}
	af = 0
	Fn4369(m, af)
	a = m.M
	Fn4369(m, af)
	a = m.M
	Fn4369(m, af)
	a = m.M
	bf = m.G1
	Fn4395(m, bf+20490, 152, bf+1687)
	a = m.M
	Fn4537(m, l1, b+40, b+36, b+44)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	S = m.Env.PyTuple_FromArray(m, b+24, int32(3))
	a = m.M
	if S == af {
		goto n
	}
	k = Fn4431(m, h, S)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if k == 0 {
		goto n
	}
	ek = m.G31
	if k == ek {
		goto H
	}
	el = m.G30
	if k == el {
		goto H
	}
	em = m.G5
	if k != em {
		goto aB
	}
H:
	en = m.G31
	aG = base.B2i32(k == en)
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if aG < 0 {
		goto n
	}
	if aG != 0 {
		goto aD
	}
	es = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4424(m, es, aD, aE, aF)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH
n:
	Fn4538(m, l1, E, G, F)
	a = m.M
	goto e
an:
	eb = m.G5
	if l2 == eb {
		goto aE
	}
	ba = 127
	if l2 == 0 {
		d = ba
		goto a
	}
	ec = m.G1
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+34698)
	a = m.M
	d = ba
	goto a
aE:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[30])))
	aB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[33])))
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aB, eg)
	a = m.M
	if R == bb {
		goto aF
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	v = R
	goto C
aF:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto J
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, be, ei)
	a = m.M
	if ej != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	d = 147
	goto a
J:
	aC = Fn4398(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	if aC != 0 {
		v = aC
		goto C
	}
	d = 147
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ag != 0 {
		goto aI
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz + 77806
	ez = m.G27
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, bz+11197, b)
	a = m.M
	d = 154
	goto a
aD:
	Fn4369(m, aD)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn4369(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	Fn4369(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	Fn4538(m, l1, E, G, F)
	a = m.M
	goto h
o:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if H == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto h
aJ:
	et = m.G1
	eu = m.Env.Py_EnterRecursiveCall(m, et+19531)
	a = m.M
	if eu != 0 {
		goto L
	}
	bu = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, h, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		H = bu
		goto o
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev != 0 {
		goto L
	}
	ew = m.G1
	ex = m.G12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+56327)
	a = m.M
L:
	H = 0
	goto o
aB:
	er = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aG = er
	goto aC
aA:
	if E == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if h == 0 {
		goto h
	}
	eo = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[34])))
	ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ep)+64))
	if br != 0 {
		goto aJ
	}
	eq = m.Env.PyObject_Call(m, h, bq, int32(0))
	a = m.M
	H = eq
	goto o
aI:
	eC = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[35])))
	eD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bB == 0 {
		goto aK
	}
	eE = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, ag, bA)
	a = m.M
	i = eE
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i != 0 {
		goto aM
	}
	s = 154
	goto c
aK:
	eF = m.Env.PyObject_GetAttr(m, ag, bA)
	a = m.M
	i = eF
	goto aL
aM:
	eG = m.G31
	if i == eG {
		goto M
	}
	eH = m.G30
	if i == eH {
		goto M
	}
	eI = m.G5
	if i != eI {
		goto aN
	}
M:
	eJ = m.G31
	bD = base.B2i32(i == eJ)
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	if bD == bG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		l = aJ
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = eK
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = m.G43
	if eL == eM {
		goto aQ
	}
	T = l
	I = 0
	bM = b + 28
	bN = -2147483648
aR:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	e = Fn4386(m, T, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if I == bO {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	t = 154
	if e == bT {
		d = t
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj != 0 {
		goto aS
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU + 77806
	eN = m.G27
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, bU+11197, b+16)
	a = m.M
	d = t
	goto a
aN:
	bC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bC {
		bD = bC
		goto aO
	}
	d = 154
	goto a
Q:
	if cv == 0 {
		goto aT
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	fD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fD
	fE = m.G71
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cw = Fn4386(m, fF, b+28, -2147483647)
	a = m.M
	Fn4369(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	if cw != 0 {
		goto aU
	}
	s = 155
	goto c
O:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		aA = cs
		goto i
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	aA = cu
	goto i
aQ:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bI {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bI + 1
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	T = ai
	I = ah
	bM = b + 24
	bN = 1
	goto aR
aS:
	eQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[36])))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if bW == 0 {
		goto aX
	}
	eS = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, aj, bV)
	a = m.M
	c = eS
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		d = t
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eU = m.G35
	if U != eU {
		goto aZ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G35
	if bX != eV {
		goto a0
	}
	gs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(gs, gt) == 0 {
		goto d
	}
	g = 1
b:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cq
	if g == cq {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fz = m.G31
	if Y == fz {
		goto U
	}
	fA = m.G30
	if Y == fA {
		goto U
	}
	fB = m.G5
	if Y != fB {
		goto a1
	}
U:
	fC = m.G31
	cv = base.B2i32(Y == fC)
	goto Q
aX:
	eT = m.Env.PyObject_GetAttr(m, aj, bV)
	a = m.M
	c = eT
	goto aY
f:
	if u < 0 {
		d = t
		goto a
	}
	g = u
	goto b
t:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	u = aS
	goto f
V:
	p = m.Env.PyObject_RichCompare(m, e, c, int32(5))
	a = m.M
	if p == 0 {
		d = t
		goto a
	}
	fu = m.G31
	if p == fu {
		goto W
	}
	fv = m.G30
	if p == fv {
		goto W
	}
	fw = m.G5
	if p != fw {
		goto a2
	}
W:
	fx = m.G31
	ao = base.B2i32(p == fx)
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		u = ao
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		u = ao
		goto f
	}
	aS = ao
	aT = p
	goto t
j:
	g = int32(uint32(an^-1) >> 31)
	goto b
u:
	if X != 0 {
		goto a4
	}
	g = 1
	goto b
d:
	g = 0
	goto b
a5:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = fs - ft
	goto u
g:
	o = m.Env.PyObject_RichCompare(m, e, c, int32(5))
	a = m.M
	if o == 0 {
		d = t
		goto a
	}
	fn = m.G31
	if o == fn {
		goto X
	}
	fo = m.G30
	if o == fo {
		goto X
	}
	fp = m.G5
	if o != fp {
		goto a6
	}
X:
	fq = m.G31
	am = base.B2i32(o == fq)
a7:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		u = am
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		u = am
		goto f
	}
	aS = am
	aT = o
	goto t
aZ:
	eY = m.G36
	if U != eY {
		goto a8
	}
	ak = 1
	if e == c {
		g = ak
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = m.G36
	if b1 != eZ {
		goto a9
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != aL {
		goto ba
	}
	W = int32(uint32(V) >> 3)
bb:
	if W == 0 {
		g = ak
		goto b
	}
	if W == 1 {
		goto a5
	}
	b7 = W<<2 + 8
	aN = e + b7
	aO = W
	aP = c + b7
bc:
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = e0 - e1
	if uint32(aO) < 2 {
		X = aQ
		goto u
	}
	b8 = -4
	if aQ == 0 {
		aN = aN + b8
		aO = aO + -1
		aP = aP + b8
		goto bc
	}
	X = aQ
	goto u
a0:
	eW = m.G36
	if bX != eW {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aK) {
		goto bd
	}
	bY = 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(P, base.F64_convert_i32_s(eX*(bY-aK&3))) == 0 {
		goto d
	}
	g = bY
	goto b
bd:
	if uint64(base.I64_reinterpret_f64(P)<<1) < 18437736874454810624 {
		goto be
	}
	if base.F64_ge(P, float64(0)) == 0 {
		goto d
	}
	g = 1
	goto b
be:
	bZ = aK & 3
	if base.F64_ge(P, float64(0)) == 0 {
		goto bf
	}
	b0 = 1
	if uint32(b0) < uint32(bZ) {
		g = b0
		goto b
	}
	if base.F64_lt(P, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto V
bf:
	if bZ == 0 {
		goto d
	}
	if base.F64_gt(P, float64(-1.073741824e+09)) == 0 {
		goto V
	}
	g = 1
	goto b
a8:
	e9 = m.G17
	if U != e9 {
		goto bg
	}
	if e != c {
		goto bh
	}
	g = 1
	goto b
a9:
	e2 = m.G35
	if b1 != e2 {
		goto g
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aR) {
		goto bi
	}
	b9 = 1
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_le(Q, base.F64_convert_i32_s(e3*(b9-aR&3))) != 0 {
		g = b9
		goto b
	}
	goto d
ba:
	b2 = 3
	aM = V & b2
	b3 = aL & b2
	if !(uint32(aM) <= uint32(b3)) {
		an = -1
		goto j
	}
	if !(uint32(b3) <= uint32(aM)) {
		an = 1
		goto j
	}
	b4 = 3
	b5 = int32(uint32(V) >> (uint(b4) % 32))
	b6 = (b5 - int32(uint32(aL)>>(uint(b4)%32))) * (1 - aM)
	if b6 != 0 {
		an = b6
		goto j
	}
	W = b5
	goto bb
bi:
	if uint64(base.I64_reinterpret_f64(Q)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_le(Q, float64(0)) == 0 {
		goto d
	}
	g = ak
	goto b
bj:
	ca = aR & 3
	if base.F64_ge(Q, float64(0)) == 0 {
		goto bk
	}
	cb = 1
	if uint32(cb) < uint32(ca) {
		goto d
	}
	if base.F64_lt(Q, float64(1.073741824e+09)) != 0 {
		g = cb
		goto b
	}
bl:
	n = m.Env.PyObject_RichCompare(m, e, c, int32(5))
	a = m.M
	if n == 0 {
		d = t
		goto a
	}
	e4 = m.G31
	if n == e4 {
		goto Y
	}
	e5 = m.G30
	if n == e5 {
		goto Y
	}
	e6 = m.G5
	if n != e6 {
		goto bm
	}
Y:
	e7 = m.G31
	al = base.B2i32(n == e7)
bn:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		u = al
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd == 0 {
		aS = al
		aT = n
		goto t
	}
	u = al
	goto f
bk:
	if ca == 0 {
		g = ak
		goto b
	}
	if base.F64_gt(Q, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bl
bm:
	e8 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	al = e8
	goto bn
bg:
	fd = m.G37
	if U != fd {
		goto bo
	}
	if e != c {
		goto bp
	}
	g = 1
	goto b
bh:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = m.G17
	if fa != fb {
		goto g
	}
	ce = m.Env.PyUnicode_Compare(m, e, c)
	a = m.M
	if ce != -1 {
		goto bq
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		d = t
		goto a
	}
bq:
	g = int32(uint32(ce^-1) >> 31)
	goto b
bo:
	fi = m.G38
	if U != fi {
		goto g
	}
	if e != c {
		goto br
	}
	g = 1
	goto b
bp:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = m.G37
	if cf == fe {
		ff = Fn4539(m, e, c)
		a = m.M
		g = ff
		goto b
	}
	fg = m.G38
	if cf != fg {
		goto g
	}
	fh = Fn4540(m, e, c)
	a = m.M
	g = fh
	goto b
br:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G38
	if cg == fj {
		fk = Fn4541(m, e, c)
		a = m.M
		g = fk
		goto b
	}
	fl = m.G37
	if cg != fl {
		goto g
	}
	fm = Fn4542(m, e, c)
	a = m.M
	g = fm
	goto b
a6:
	fr = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	am = fr
	goto a7
a4:
	if V&2 != 0 {
		goto bs
	}
	cj = X
bt:
	an = cj
	goto j
bs:
	cj = 0 - X
	goto bt
a2:
	fy = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ao = fy
	goto a3
a1:
	cr = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= cr {
		cv = cr
		goto Q
	}
	d = 155
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	aW = 0
	Fn4429(m, x, aW, aW, aW)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d = 155
	goto a
aT:
	fG = m.G71
	aV = *(*int32)(unsafe.Add(a, uint32(fG)))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		x = aV
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
	fH = m.G71
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	x = fI
	goto v
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = cw
	goto v
ap:
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA + 1
bu:
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	Z = aq
	cE = b + 24
	cF = 1
	J = ap
	goto aq
ar:
	fO = m.Env.PyObject_GetAttr(m, w, cN)
	a = m.M
	ar = fO
	goto as
w:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aZ
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1
	c2 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[30])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[33])))
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f0, a0, f1)
	a = m.M
	if ab == c1 {
		goto bw
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		q = ab
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c3 + 1
	q = ab
ab:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f6 = m.G43
	if f5 == f6 {
		goto bx
	}
	ac = q
	K = 0
	da = -2147483648
	db = b + 28
by:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	f7 = Fn4386(m, ac, db, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f7
	if K == dc {
		goto x
	}
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		goto bz
	}
	s = 149
	goto c
at:
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		aZ = as
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cV + 1
	fV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = fV
	goto w
au:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ad
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cU, fT)
	a = m.M
	if fU != 0 {
		goto bA
	}
	s = 148
	goto c
ad:
	aY = Fn4398(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	if aY != 0 {
		y = aY
		goto aw
	}
	s = 148
	goto c
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ax:
	fZ = m.Env.PyObject_GetAttr(m, y, cW)
	a = m.M
	at = fZ
	goto ay
az:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	aZ = at
	goto w
bw:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bB
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, c4, f3)
	a = m.M
	if f4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c5 = Fn4398(m, a0)
	a = m.M
	if c5 == 0 {
		goto e
	}
	q = c5
	goto ab
bx:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = c6 + 1
bC:
	c7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c7 + 1
bD:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	ac = a1
	K = a2
	da = 1
	db = b + 24
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	ga = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[37])))
	if z == 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = di + 1
bF:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[38])))
	r = m.Env.PyObject_VectorcallMethod(m, gc, b+24, int32(-2147483647), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dp
	if r == dp {
		goto e
	}
	gd = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[39])))
	A = m.Env.X_PyType_Lookup(m, dq, dr)
	a = m.M
	if A == 0 {
		goto bG
	}
	ge = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ge)+136))
	if ds != 0 {
		goto bH
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		L = A
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dt + 1
	L = A
aj:
	gf = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[40])))
	B = m.Env.X_PyType_Lookup(m, dv, dw)
	a = m.M
	if B == 0 {
		goto bI
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+136))
	if dy != 0 {
		goto bJ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dz {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dz + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = B
	dA = dx
bL:
	gh = m.G43
	if dA == gh {
		goto bM
	}
	ad = C
	N = 0
	dF = -2147483648
	dG = b + 28
bN:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = Fn4386(m, ad, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	if N == dH {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dI {
		goto y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dJ
	if dJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dK {
		goto ak
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dL
	if dL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dM
	if O == dM {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a4 = gi
bO:
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	if D == 0 {
		goto bP
	}
	gj = m.G5
	if D != gj {
		goto bQ
	}
bP:
	dP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if dP != 0 {
		a4 = dP
		goto bO
	}
	a5 = 0
	dS = a5
	dT = a5
	dU = a5
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		dW = O
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dV + 1
	gl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dW = gl
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dS
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dU
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dT
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dX {
		goto A
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dY
	if dY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a9 = dW
	goto B
bG:
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetObject(m, gq, dr)
	a = m.M
	goto e
bH:
	du = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, A, r, dq)
	a = m.M
	if du == 0 {
		goto e
	}
	L = du
	goto aj
z:
	a7 = 149
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		d = a7
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		d = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = a7
	goto a
bI:
	gm = m.G4
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetObject(m, gn, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto z
bJ:
	au = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, B, r, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	if au == 0 {
		goto z
	}
	gg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	C = au
	dA = gg
	goto bL
bM:
	av = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB + 1
bT:
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dC + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	ad = av
	N = a3
	dF = 1
	dG = b + 24
	goto bN
bQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dQ + 1
bV:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR + 1
bW:
	gk = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	dS = gk
	dT = a6
	dU = D
	goto bR
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, eG, f, eH, aU, aV, bi, eI, eJ, N, aD, eK, eL, eM, aE, bj int32
	var ac, bk, aF, bl, eN, bm, bn, ak, eO, aG, eP, eQ, eR, bo, bp, eS int32
	var bq, br, bs, bt, bu, bv, g, bw, eT, aH, eU, bx, eV, by, eW, eX int32
	var n, eY, bz, eZ, bA, e0, e1, i, bB, bC, bD, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, aI, bE, bF, bG, fa, aJ, bH, bI, bJ, h, bK, fb, aW int32
	var fc, al, bL, bM, fd, fe, ff, bN, o, fg, bO, fh, bP, fi, fj, p int32
	var aK, bQ, bR, fk, bS, aX, fl, bT, fm, fn, q, bU, fo, bV, fp, bW int32
	var fq, fr, O, bX, bY, bZ, fs, b0, b1, b2, b3, b4, ft, aY, fu, am int32
	var b5, b6, fv, fw, fx, b7, r, fy, b8, fz, b9, fA, fB, s, ca, cb int32
	var cc, fC, cd, aZ, fD, ce, fE, fF, t, cf, fG, cg, fH, ch, fI, fJ int32
	var P, ci, cj, ck, fK, cl, cm, cn, co, cp, fL, a0, fM, an, cq, cr int32
	var fN, fO, fP, cs, u, fQ, ct, fR, cu, fS, fT, v, aL, cv, cw, fU int32
	var cx, a1, fV, cy, fW, fX, w, cz, fY, cA, fZ, cB, f0, f1, Q, cC int32
	var cD, cE, f2, cF, cG, cH, cI, cJ, f3, a2, f4, ao, cK, cL, f5, f6 int32
	var f7, cM, x, f8, cN, f9, cO, ga, gb, F, a3, cP, cQ, cR, ap, gc int32
	var gd, ge, gf, ad, cS, gg, cT, cU, cV, cW, cX, gh, a4, gi, aq, cY int32
	var cZ, gj, gk, gl, c0, y, gm, c1, gn, c2, gp, gq, G, a5, c3, c4 int32
	var c5, ar, gr, gs, gt, gu, ae, c6, gv, c7, c8, c9, da, db, gw, a6 int32
	var gx, as, dc, dd, gy, gz, gA, de, z, gB, df, gC, dg, gD, gE, H int32
	var a7, dh, di, dj, at, gF, gG, gH, gI, af, dk, gJ, dl, dm, dn, do int32
	var dp, gK, a8, gL, au, dq, dr, gM, gN, gO, ds, A, gP, dt, gQ, du int32
	var gR, gS, I, a9, dv, dw, dx, av, gT, gU, gV, gW, ag, dy, gX, dz int32
	var dA, dB, dC, dD, gY, ba, gZ, aw, dE, dF, g0, g1, g2, dG, B, g3 int32
	var dH, g4, dI, g5, g6, J, bb, dJ, dK, dL, ax, g7, g8, g9, ha, ah int32
	var dM, hb, dN, dO, dP, dQ, dR, hc, bc, hd, ay, dS, dT, he, hf, hg int32
	var dU, C, hh, dV, hi, dW, hj, hk, K, bd, dX, dY, dZ, az, hl, hm int32
	var hn, ho, ai, d0, hp, d1, d2, d3, d4, aA, aB, hq, hr, L, hs, d5 int32
	var ht, d6, hu, hv, D, d7, d8, hw, d9, be, hx, ea, hy, hz, E, hA int32
	var eb, hB, ec, hC, hD, R, ed, ee, ef, hE, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, S, T, er, bf, bg, es, j, k, l, b, c int32
	var d, e, et, eu, aM, aN, aO, aP, ev, ew, U, V, W, aQ, aR, aS int32
	var ex, ey, X, Y, ez, eA, Z, aa, eB, aj, ab, eC, eD, aT, eE, eF int32
	var aC int32
	var hF int64
	_, _, _ = eM, eO, eR
	bh = 0
	eG = m.G0
	f = eG - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bh
	eH = m.G1
	hF = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hF
	if l3 == bh {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto e
	}
	if aU == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 27864
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG + 3254
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG + 125401
	eP = m.G10
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, aG+124823, f)
	a = m.M
e:
	bv = m.G1
	Fn8198(m, bv+27836, 292, bv+1478)
	a = m.M
	aC = 0
h:
	m.G0 = f + 64
	return aC
i:
	eC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aT == 0 {
		aC = ab
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eE {
		aC = ab
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eF
	if eF != 0 {
		aC = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aC = ab
	goto h
c:
	eB = m.G1
	Fn8198(m, eB+27836, aa, eB+1478)
	a = m.M
	aj = Z
	ab = 0
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		aH = ac
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = eT
av:
	eU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[44])))
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if by == 0 {
		goto aw
	}
	eW = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aH, bx)
	a = m.M
	n = eW
ax:
	if n != 0 {
		goto ay
	}
	Z = g
	aa = 295
	goto c
q:
	eS = *(*int32)(unsafe.Add(a, uint32(aF)+152))
	bq = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, aF, 0)
	a = m.M
	if bq != 0 {
		g = bq
		goto p
	}
	br = 292
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		Z = bs
		aa = br
		goto c
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	Z = bu
	aa = br
	goto c
az:
	if N == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
j:
	bk = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[42])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[43])))
	if bl < 1 {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if eN != 12 {
		goto q
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[43]))) = bn
	ak = *(*int32)(unsafe.Add(a, uint32(bm+974228+bn<<2)+1700))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	eO = m.Env.PyObject_Init(m, ak, aF)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	g = ak
	goto p
m:
	if l2 != 1 {
		goto au
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bj + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aE
	ac = aE
	goto j
n:
	eI = m.G1
	eJ = Fn8368(m, l3, l1+l2<<2, f+56, f+52, l2, aU, eI+27864)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if eJ < 0 {
		goto az
	}
	if l2 != 0 {
		ac = N
		goto j
	}
	if N != 0 {
		ac = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD + 27864
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aD + 3254
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aD + 125401
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, aD+124823, f+32)
	a = m.M
	goto e
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aV
	goto n
aw:
	eX = m.Env.PyObject_GetAttr(m, aH, bx)
	a = m.M
	n = eX
	goto ax
ay:
	eY = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[45])))
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bA == 0 {
		goto aC
	}
	e0 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, n, bz)
	a = m.M
	i = e0
aD:
	if i != 0 {
		goto aE
	}
	bB = 0
	aM = bB
	aN = n
	aO = bB
	aP = 295
aF:
	ev = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ev {
		U = aM
		V = aO
		W = aP
		goto f
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ew
	if ew != 0 {
		U = aM
		V = aO
		W = aP
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	U = aM
	V = aO
	W = aP
f:
	if V == 0 {
		X = U
		Y = W
		goto k
	}
	aQ = U
	aR = V
	aS = W
aG:
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		X = aQ
		Y = aS
		goto k
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ey
	if ey != 0 {
		X = aQ
		Y = aS
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	X = aQ
	Y = aS
k:
	if X == 0 {
		Z = g
		aa = Y
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		Z = g
		aa = Y
		goto c
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		Z = g
		aa = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Z = g
	aa = Y
	goto c
aC:
	e1 = m.Env.PyObject_GetAttr(m, n, bz)
	a = m.M
	i = e1
	goto aD
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	e2 = m.G5
	if i == e2 {
		e3 = m.G1
		e4 = m.G10
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		m.Env.PyErr_SetString(m, e5, e3+77715)
		a = m.M
		e6 = m.G5
		aQ = 0
		aR = e6
		aS = 295
		goto aG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e8 = m.G9
	if e7 != e8 {
		goto aH
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if e9 != 1 {
		goto aI
	}
	h = i
g:
	bK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[46])))
	aW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47])))
	fc = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fb, aW, fc)
	a = m.M
	if al == 0 {
		goto aJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bL {
		o = al
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bL + 1
	o = al
s:
	fg = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[48])))
	fh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if bP == 0 {
		goto aK
	}
	fi = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, o, bO)
	a = m.M
	p = fi
aL:
	aK = 296
	if p == 0 {
		bf = o
		bg = aK
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	fk = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[49])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if bT == 0 {
		goto aM
	}
	fm = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, aX, bS)
	a = m.M
	q = fm
aN:
	bU = 0
	if q != 0 {
		goto aO
	}
	b = bU
	c = p
	d = 0
	e = aK
a:
	et = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < et {
		goto u
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eu
	if eu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if c == 0 {
		U = b
		V = d
		W = e
		goto f
	}
	aM = b
	aN = c
	aO = d
	aP = e
	goto aF
v:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	h = bJ
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = i
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bG
	fa = m.G9
	aJ = Fn8190(m, fa, f+60, -2147483647)
	a = m.M
	if aJ != 0 {
		goto aP
	}
	U = bG
	V = i
	W = 294
	goto f
aI:
	aI = m.Env.PyDict_Copy(m, i)
	a = m.M
	if aI == 0 {
		U = 0
		V = i
		W = 295
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		h = aI
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF == 0 {
		bJ = aI
		goto v
	}
	h = aI
	goto g
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		h = aJ
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		h = aJ
		goto g
	}
	bJ = aJ
	goto v
b:
	b = j
	c = 0
	d = k
	e = l
	goto a
w:
	es = 0
	j = es
	k = es
	l = 296
	goto b
aJ:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aQ
	}
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bM, fe)
	a = m.M
	if ff == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bN = Fn8201(m, aW)
	a = m.M
	if bN == 0 {
		goto w
	}
	o = bN
	goto s
aK:
	fj = m.Env.PyObject_GetAttr(m, o, bO)
	a = m.M
	p = fj
	goto aL
l:
	j = 0
	k = bf
	l = bg
	goto b
aM:
	fn = m.Env.PyObject_GetAttr(m, aX, bS)
	a = m.M
	q = fn
	goto aN
aO:
	fo = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[50])))
	fp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if bW == 0 {
		goto aR
	}
	fq = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, q, bV)
	a = m.M
	O = fq
aS:
	if O == 0 {
		b = bU
		c = p
		d = q
		e = aK
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	bZ = 0
	fs = m.Env.PyDict_SetItem(m, h, p, O)
	a = m.M
	if bZ <= fs {
		goto aT
	}
	b = O
	c = p
	d = bZ
	e = aK
	goto a
aR:
	fr = m.Env.PyObject_GetAttr(m, q, bV)
	a = m.M
	O = fr
	goto aS
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	b4 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[46])))
	aY = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[47])))
	fu = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aY, fu)
	a = m.M
	if am == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		r = am
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b5 + 1
	r = am
A:
	fy = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[51])))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if b9 == 0 {
		goto aV
	}
	fA = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, r, b8)
	a = m.M
	s = fA
aW:
	ca = 297
	if s == 0 {
		S = r
		T = ca
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	fC = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[49])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ce == 0 {
		goto aX
	}
	fE = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, aZ, cd)
	a = m.M
	t = fE
aY:
	cf = 0
	if t != 0 {
		goto aZ
	}
	b = 0
	c = s
	d = cf
	e = 298
	goto a
C:
	er = 0
	j = er
	k = er
	l = 297
	goto b
aU:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a0
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, b6, fw)
	a = m.M
	if fx == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b7 = Fn8201(m, aY)
	a = m.M
	if b7 == 0 {
		goto C
	}
	r = b7
	goto A
aV:
	fB = m.Env.PyObject_GetAttr(m, r, b8)
	a = m.M
	s = fB
	goto aW
d:
	j = S
	k = 0
	l = T
	goto b
aX:
	fF = m.Env.PyObject_GetAttr(m, aZ, cd)
	a = m.M
	t = fF
	goto aY
aZ:
	fG = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[52])))
	fH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if ch == 0 {
		goto a1
	}
	fI = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, t, cg)
	a = m.M
	P = fI
a2:
	if P != 0 {
		goto a3
	}
	b = t
	c = s
	d = cf
	e = 298
	goto a
a1:
	fJ = m.Env.PyObject_GetAttr(m, t, cg)
	a = m.M
	P = fJ
	goto a2
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	ck = 0
	fK = m.Env.PyDict_SetItem(m, h, s, P)
	a = m.M
	if !(ck <= fK) {
		b = ck
		c = s
		d = P
		e = ca
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto F
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	cp = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[46])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[47])))
	fM = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a0, fM)
	a = m.M
	if an == 0 {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cq {
		u = an
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cq + 1
	u = an
G:
	fQ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[53])))
	fR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cu == 0 {
		goto a5
	}
	fS = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, u, ct)
	a = m.M
	v = fS
a6:
	aL = 300
	if v == 0 {
		bf = u
		bg = aL
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	fU = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[49])))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cy == 0 {
		goto a7
	}
	fW = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a1, cx)
	a = m.M
	w = fW
a8:
	cz = 0
	if w != 0 {
		goto a9
	}
	b = cz
	c = v
	d = 0
	e = aL
	goto a
I:
	eq = 0
	j = eq
	k = eq
	l = 300
	goto b
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ba
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cr, fO)
	a = m.M
	if fP == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cs = Fn8201(m, a0)
	a = m.M
	if cs == 0 {
		goto I
	}
	u = cs
	goto G
a5:
	fT = m.Env.PyObject_GetAttr(m, u, ct)
	a = m.M
	v = fT
	goto a6
a7:
	fX = m.Env.PyObject_GetAttr(m, a1, cx)
	a = m.M
	w = fX
	goto a8
a9:
	fY = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[53])))
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cB == 0 {
		goto bb
	}
	f0 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, w, cA)
	a = m.M
	Q = f0
bc:
	if Q == 0 {
		b = cz
		c = v
		d = w
		e = aL
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	cE = 0
	f2 = m.Env.PyDict_SetItem(m, h, v, Q)
	a = m.M
	if cE <= f2 {
		goto bd
	}
	b = Q
	c = v
	d = cE
	e = aL
	goto a
bb:
	f1 = m.Env.PyObject_GetAttr(m, w, cA)
	a = m.M
	Q = f1
	goto bc
bd:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto K
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	cJ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[46])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[47])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f3, a2, f4)
	a = m.M
	if ao == 0 {
		goto be
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		x = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK + 1
	x = ao
M:
	f8 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[54])))
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cO == 0 {
		goto bf
	}
	ga = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, x, cN)
	a = m.M
	F = ga
bg:
	a3 = 301
	if F == 0 {
		S = x
		T = a3
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cR = 0
	ap = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[55])))
	gd = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[56])))
	ge = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[46])))
	gf = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[57])))
	ad = Fn8196(m, ap+809840, cR, gc, g, gd, ge, gf)
	a = m.M
	if ad != 0 {
		goto bh
	}
	b = cR
	c = F
	d = 0
	e = a3
	goto a
O:
	ep = 0
	j = ep
	k = ep
	l = 301
	goto b
be:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bi
	}
	f5 = m.G11
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cL, f6)
	a = m.M
	if f7 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cM = Fn8201(m, a2)
	a = m.M
	if cM == 0 {
		goto O
	}
	x = cM
	goto M
bf:
	gb = m.Env.PyObject_GetAttr(m, x, cN)
	a = m.M
	F = gb
	goto bg
bh:
	cS = 0
	gg = m.Env.PyDict_SetItem(m, h, F, ad)
	a = m.M
	if !(cS <= gg) {
		b = ad
		c = F
		d = cS
		e = a3
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	cX = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[46])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	gi = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gh, a4, gi)
	a = m.M
	if aq == 0 {
		goto bj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		y = aq
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY + 1
	y = aq
R:
	gm = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[58])))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if c2 == 0 {
		goto bk
	}
	gp = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, y, c1)
	a = m.M
	G = gp
bl:
	a5 = 302
	if G == 0 {
		S = y
		T = a5
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	c5 = 0
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	gs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	gt = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
	gu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[59])))
	ae = Fn8196(m, ar+809856, c5, gr, g, gs, gt, gu)
	a = m.M
	if ae != 0 {
		goto bm
	}
	b = c5
	c = G
	d = 0
	e = a5
	goto a
T:
	eo = 0
	j = eo
	k = eo
	l = 302
	goto b
bj:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bn
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cZ, gk)
	a = m.M
	if gl == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c0 = Fn8201(m, a4)
	a = m.M
	if c0 == 0 {
		goto T
	}
	y = c0
	goto R
bk:
	gq = m.Env.PyObject_GetAttr(m, y, c1)
	a = m.M
	G = gq
	goto bl
bm:
	c6 = 0
	gv = m.Env.PyDict_SetItem(m, h, G, ae)
	a = m.M
	if !(c6 <= gv) {
		b = ae
		c = G
		d = c6
		e = a5
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	db = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[46])))
	a6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[47])))
	gx = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gw, a6, gx)
	a = m.M
	if as == 0 {
		goto bo
	}
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dc {
		z = as
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dc + 1
	z = as
W:
	gB = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[60])))
	gC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dg == 0 {
		goto bp
	}
	gD = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, z, df)
	a = m.M
	H = gD
bq:
	a7 = 305
	if H == 0 {
		S = z
		T = a7
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	dj = 0
	at = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[55])))
	gG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[56])))
	gH = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	gI = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[61])))
	af = Fn8196(m, at+809872, dj, gF, g, gG, gH, gI)
	a = m.M
	if af != 0 {
		goto br
	}
	b = dj
	c = H
	d = 0
	e = a7
	goto a
Y:
	en = 0
	j = en
	k = en
	l = 305
	goto b
bo:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bs
	}
	gy = m.G11
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dd, gz)
	a = m.M
	if gA == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	de = Fn8201(m, a6)
	a = m.M
	if de == 0 {
		goto Y
	}
	z = de
	goto W
bp:
	gE = m.Env.PyObject_GetAttr(m, z, df)
	a = m.M
	H = gE
	goto bq
br:
	dk = 0
	gJ = m.Env.PyDict_SetItem(m, h, H, af)
	a = m.M
	if !(dk <= gJ) {
		b = af
		c = H
		d = dk
		e = a7
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto Z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dn {
		goto aa
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = do
	if do != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	dp = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[46])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[47])))
	gL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gK, a8, gL)
	a = m.M
	if au == 0 {
		goto bt
	}
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		A = au
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dq + 1
	A = au
ab:
	gP = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[62])))
	gQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if du == 0 {
		goto bu
	}
	gR = m.T0[du].(func(*base.Module, int32, int32) int32)(m, A, dt)
	a = m.M
	I = gR
bv:
	a9 = 306
	if I == 0 {
		S = A
		T = a9
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dv {
		goto ac
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dw
	if dw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	dx = 0
	av = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55])))
	gU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[56])))
	gV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46])))
	gW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[63])))
	ag = Fn8196(m, av+809888, dx, gT, g, gU, gV, gW)
	a = m.M
	if ag != 0 {
		goto bw
	}
	b = dx
	c = I
	d = 0
	e = a9
	goto a
ad:
	em = 0
	j = em
	k = em
	l = 306
	goto b
bt:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bx
	}
	gM = m.G11
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, dr, gN)
	a = m.M
	if gO == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	ds = Fn8201(m, a8)
	a = m.M
	if ds == 0 {
		goto ad
	}
	A = ds
	goto ab
bu:
	gS = m.Env.PyObject_GetAttr(m, A, dt)
	a = m.M
	I = gS
	goto bv
bw:
	dy = 0
	gX = m.Env.PyDict_SetItem(m, h, I, ag)
	a = m.M
	if !(dy <= gX) {
		b = ag
		c = I
		d = dy
		e = a9
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto ae
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto af
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	dD = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[46])))
	ba = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[47])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gY, ba, gZ)
	a = m.M
	if aw == 0 {
		goto by
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		B = aw
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE + 1
	B = aw
ag:
	g3 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[64])))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dI == 0 {
		goto bz
	}
	g5 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, B, dH)
	a = m.M
	J = g5
bA:
	bb = 311
	if J == 0 {
		S = B
		T = bb
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto ah
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	dL = 0
	ax = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	ha = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[65])))
	ah = Fn8196(m, ax+809904, dL, g7, g, g8, g9, ha)
	a = m.M
	if ah != 0 {
		goto bB
	}
	b = dL
	c = J
	d = 0
	e = bb
	goto a
ai:
	el = 0
	j = el
	k = el
	l = 311
	goto b
by:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bC
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dF, g1)
	a = m.M
	if g2 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dG = Fn8201(m, ba)
	a = m.M
	if dG == 0 {
		goto ai
	}
	B = dG
	goto ag
bz:
	g6 = m.Env.PyObject_GetAttr(m, B, dH)
	a = m.M
	J = g6
	goto bA
bB:
	dM = 0
	hb = m.Env.PyDict_SetItem(m, h, J, ah)
	a = m.M
	if !(dM <= hb) {
		b = ah
		c = J
		d = dM
		e = bb
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		goto ak
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	if dQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[46])))
	bc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[47])))
	hd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bc, hd)
	a = m.M
	if ay == 0 {
		goto bD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		C = ay
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS + 1
	C = ay
al:
	hh = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[66])))
	hi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dW == 0 {
		goto bE
	}
	hj = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, C, dV)
	a = m.M
	K = hj
bF:
	bd = 312
	if K == 0 {
		S = C
		T = bd
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	dZ = 0
	az = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55])))
	hm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
	hn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[46])))
	ho = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[67])))
	ai = Fn8196(m, az+809920, dZ, hl, g, hm, hn, ho)
	a = m.M
	if ai != 0 {
		goto bG
	}
	b = dZ
	c = K
	d = 0
	e = bd
	goto a
an:
	ek = 0
	j = ek
	k = ek
	l = 312
	goto b
bD:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bH
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dT, hf)
	a = m.M
	if hg == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dU = Fn8201(m, bc)
	a = m.M
	if dU == 0 {
		goto an
	}
	C = dU
	goto al
bE:
	hk = m.Env.PyObject_GetAttr(m, C, dV)
	a = m.M
	K = hk
	goto bF
bG:
	d0 = 0
	hp = m.Env.PyDict_SetItem(m, h, K, ai)
	a = m.M
	if !(d0 <= hp) {
		b = ai
		c = K
		d = d0
		e = bd
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto ao
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d2
	if d2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d3 {
		goto ap
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d4
	if d4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ap:
	aA = 0
	aB = 313
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[47])))
	L = Fn8188(m, hr)
	a = m.M
	if L == aA {
		bf = aA
		bg = aB
		goto l
	}
	hs = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[68])))
	ht = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d6 == 0 {
		goto bI
	}
	hu = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, L, d5)
	a = m.M
	D = hu
bJ:
	if D == 0 {
		j = L
		k = aA
		l = aB
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	hw = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[49])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ea == 0 {
		goto bK
	}
	hy = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, be, d9)
	a = m.M
	E = hy
bL:
	if E != 0 {
		goto bM
	}
	b = 0
	c = D
	d = aA
	e = aB
	goto a
bI:
	hv = m.Env.PyObject_GetAttr(m, L, d5)
	a = m.M
	D = hv
	goto bJ
bK:
	hz = m.Env.PyObject_GetAttr(m, be, d9)
	a = m.M
	E = hz
	goto bL
bM:
	hA = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[69])))
	hB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if ec == 0 {
		goto bN
	}
	hC = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, E, eb)
	a = m.M
	R = hC
bO:
	if R == 0 {
		b = E
		c = D
		d = aA
		e = aB
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	ef = 0
	hE = m.Env.PyDict_SetItem(m, h, D, R)
	a = m.M
	if ef <= hE {
		goto bP
	}
	b = ef
	c = D
	d = R
	e = aB
	goto a
bN:
	hD = m.Env.PyObject_GetAttr(m, E, eb)
	a = m.M
	R = hD
	goto bO
bP:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		goto as
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	ei = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ei {
		aj = g
		ab = h
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ej
	if ej != 0 {
		aj = g
		ab = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aj = g
	ab = h
	goto i
}
func Fn9514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fM, b, cl, fN, bE, bF, cm, bG, cn, bH, fO, fP, co, fQ, bl, cp int32
	var bI, fR, bm, fS, fT, fU, bn, cq, cr, bo, cs, bJ, bK, ct, fV, bp int32
	var cu, h, cv, aE, fW, bL, fX, aF, cw, ak, fY, cx, cy, cz, fZ, f0 int32
	var f1, bq, cA, cB, cC, cD, f2, f3, f4, cE, x, f5, cF, f6, cG, f7 int32
	var f8, y, L, cH, cI, f9, ga, bM, bN, cJ, cK, cL, cM, cN, aG, al int32
	var cO, bO, g, cP, cQ, cR, cS, cT, gb, gc, cU, cV, br, bP, gd, cW int32
	var cX, cY, cZ, j, bQ, c0, c, d, z, ge, gf, c1, gg, bR, c2, bS int32
	var c3, c4, bT, bU, c5, c6, gh, gi, gj, c7, c8, c9, bV, gk, gl, q int32
	var da, db, gm, gn, gp, dc, dd, de, gq, bW, bs, df, e, f, gr, gs int32
	var dg, gt, gu, bt, dh, di, r, dj, gv, gw, dk, bX, gx, dl, dm, gy int32
	var gz, gA, gB, gC, gD, gE, gF, dn, do, gG, n, dp, bY, gH, dq, dr int32
	var aH, gI, am, ds, dt, du, dv, dw, dx, gJ, dy, dz, gK, gL, bu, dA int32
	var dB, gM, gN, gO, gP, gQ, s, dC, gR, gS, dD, bZ, gT, dE, dF, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, dG, dH, g2, o, dI, b0, g3, dJ, dK int32
	var aI, dL, g4, g5, dM, dN, dO, dP, dQ, dR, dS, g6, b1, g7, aJ, dT int32
	var dU, g8, g9, ha, dV, hb, hc, hd, he, hf, A, hg, dW, hh, dX, hi int32
	var hj, i, dY, dZ, d0, d1, hk, b2, hl, aK, d2, d3, hm, hn, ho, d4 int32
	var B, hp, d5, hq, d6, hr, hs, t, b3, d7, d8, N, ht, d9, hu, hv int32
	var ea, hw, hx, hy, hz, eb, ec, aL, ed, ee, ef, eg, hA, hB, u, eh int32
	var ei, ej, ek, el, em, en, bv, eo, hC, ep, eq, O, hD, hE, er, es int32
	var et, eu, P, ev, hF, aM, hG, hH, hI, hJ, hK, an, ew, ex, ey, ez int32
	var hL, eA, aN, bw, eB, b4, eC, eD, eE, eF, eG, eH, eI, eJ, eK, k int32
	var bx, eL, eM, b5, p, eN, eO, eP, eQ, eR, eS, ao, eT, hM, eU, eV int32
	var eW, eX, eY, eZ, hN, hO, hP, hQ, l, e0, e1, hR, hS, e2, by, e3 int32
	var hT, e4, hU, hV, hW, e5, bz, e6, e7, e8, e9, fa, aO, aP, aQ, aR int32
	var aS, aT, aU, b6, b7, b8, b9, ca, cb, cc, cd, ce, fb, fc, fd, fe int32
	var ff, fg, fh, C, D, v, E, F, G, H, I, fi, fj, bA, J, Q int32
	var R, S, T, U, V, W, X, fk, fl, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, fm, fn, ap, aq, ar, as, at, au, av, aw, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, fo, fp, bd, Y, be, bB, bf, bg, bh, bi, fq int32
	var fr, fs, cf, cg, ch, ci, cj, Z, aa, ab, ac, ad, ft, ax, ay, az int32
	var aA, aB, aC, aD, fu, fv, ae, af, ag, ah, ai, aj, fw, fx, fy, fz int32
	var fA, fB, fC, fD, K, w, bC, fE, fF, bD, fG, fH, bj, bk int32
	var hX, hY, hZ, fI, fJ, h0, h1, fK, fL, ck int64
	var h2, h3 float64
	_, _, _, _, _, _ = fU, fY, f1, gQ, hf, hD
	fM = m.G0
	b = fM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cl = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fN
	hX = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hX
	if l3 == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto s
	}
	if bE == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 24473
	fY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	cx = ak + 6360
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	if l2 < 1 {
		goto aN
	}
	cy = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	if l2 < 1 {
		goto aP
	}
	cz = ak + 30796
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, ak+124823, b)
	a = m.M
j:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	cC = m.G1
	Fn9193(m, cC+24453, 161, cC+967)
	a = m.M
	bj = 0
	bk = b
k:
	m.G0 = bk + 112
	return bj
d:
	bC = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if bC == 0 {
		goto u
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fE {
		goto u
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fF
	if fF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bD == 0 {
		bj = K
		bk = w
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fG {
		bj = K
		bk = w
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fH
	if fH != 0 {
		bj = K
		bk = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bj = K
	bk = w
	goto k
l:
	if ag == 0 {
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto v
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fy {
		goto w
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fz
	if fz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto x
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if aj == 0 {
		K = ae
		w = af
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fC {
		K = ae
		w = af
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fD
	if fD != 0 {
		K = ae
		w = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	K = ae
	w = af
	goto d
m:
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		ae = ax
		af = ay
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		goto l
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fv
	if fv != 0 {
		ae = ax
		af = ay
		ag = aA
		ah = aB
		ai = aC
		aj = aD
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ae = ax
	af = ay
	ag = aA
	ah = aB
	ai = aC
	aj = aD
	goto l
b:
	ft = m.G1
	Fn9193(m, ft+24453, Z, ft+967)
	a = m.M
	ax = 0
	ay = b
	az = g
	aA = aa
	aB = ab
	aC = ac
	aD = ad
	goto m
y:
	Z = cg
	aa = ch
	ab = ci
	ac = cj
	ad = 0
	goto b
n:
	if Y == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	fs = m.G1
	Fn9193(m, fs+24453, bB, fs+967)
	a = m.M
	cf = 0
	if be == cf {
		ae = cf
		af = bd
		ag = bf
		ah = bg
		ai = bh
		aj = bi
		goto l
	}
	ax = cf
	ay = bd
	az = be
	aA = bf
	aB = bg
	aC = bh
	aD = bi
	goto m
A:
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		bd = a5
		Y = a6
		be = a7
		bB = a8
		bf = a9
		bg = ba
		bh = bb
		bi = bc
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		bd = a5
		Y = a6
		be = a7
		bB = a8
		bf = a9
		bg = ba
		bh = bb
		bi = bc
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bd = a5
	Y = a6
	be = a7
	bB = a8
	bf = a9
	bg = ba
	bh = bb
	bi = bc
	goto n
e:
	if ap == 0 {
		bd = b
		Y = aq
		be = ar
		bB = as
		bf = at
		bg = au
		bh = av
		bi = aw
		goto n
	}
	a4 = ap
	a5 = b
	a6 = aq
	a7 = ar
	a8 = as
	a9 = at
	ba = au
	bb = av
	bc = aw
	goto A
B:
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		ap = aV
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		av = a2
		aw = a3
		goto e
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		ap = aV
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		av = a2
		aw = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ap = aV
	aq = aX
	ar = aY
	as = aZ
	at = a0
	au = a1
	av = a2
	aw = a3
	goto e
c:
	fk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if R == 0 {
		ap = Q
		aq = S
		ar = g
		as = T
		at = U
		au = V
		av = W
		aw = X
		goto e
	}
	aV = Q
	aW = R
	aX = S
	aY = g
	aZ = T
	a0 = U
	a1 = V
	a2 = W
	a3 = X
	goto B
a:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	bA = 0
	if C == bA {
		ap = D
		aq = bA
		ar = g
		as = E
		at = F
		au = G
		av = H
		aw = I
		goto e
	}
	J = C
	Q = D
	R = bA
	S = bA
	T = E
	U = F
	V = G
	W = H
	X = I
	goto c
U:
	fh = 0
	C = fh
	D = fh
	v = fb
	E = fc
	F = fd
	G = fe
	H = ff
	I = fg
	goto a
C:
	fb = ca
	fc = cb
	fd = cc
	fe = cd
	ff = ce
	fg = 0
	goto U
D:
	ca = b6
	cb = b7
	cc = b8
	cd = b9
	ce = 0
	goto C
V:
	c0 = 0
	c = c0
	d = c0
	z = cZ
E:
	if bQ != 0 {
		goto aR
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ge != gf {
		goto aS
	}
	if c1 <= z {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(gg+z<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c2 < 1073741824 {
		c4 = c2
		bT = bR
		goto W
	}
	bU = bR
X:
	k = bU
	bx = z + 1
aT:
	if d == 0 {
		goto F
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto F
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	b5 = 0
	p = Fn9519(m, k, b5, b5)
	a = m.M
	if p != 0 {
		goto aU
	}
	ca = j
	cb = 166
	cc = k
	cd = c
	ce = b5
	goto C
G:
	cY = m.G1
	Fn9193(m, cY+24453, 164, cY+967)
	a = m.M
	K = 0
	w = b
	goto d
H:
	f5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[72])))
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cG == 0 {
		goto aV
	}
	f7 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, x, cF)
	a = m.M
	y = f7
aW:
	if y != 0 {
		goto aX
	}
	L = 0
	aV = L
	aW = x
	aX = L
	aY = L
	aZ = 164
	a0 = L
	a1 = L
	a2 = L
	a3 = L
	goto B
aY:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto aZ
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cD, f3)
	a = m.M
	if f4 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cE = Fn9213(m, bL)
	a = m.M
	if cE == 0 {
		goto G
	}
	x = cE
	goto H
p:
	cv = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[73])))
	bL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[74])))
	fX = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bL, fX)
	a = m.M
	if aF == 0 {
		goto aY
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cw {
		x = aF
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cw + 1
	x = aF
	goto H
P:
	switch l2 + -1 {
	case 0:
		bJ = 0
		goto Y
	case 1:
		goto a0
	default:
		goto aK
	}
s:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bn == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cq {
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cr
	if cr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto j
Q:
	bH = 0
	fO = m.G1
	fP = Fn9492(m, l3, l1+l2<<2, b+88, bH, b+104, l2, bE, fO+24473, bH)
	a = m.M
	if fP < bH {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if co != 0 {
		bI = co
		goto a1
	}
	fQ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[75])))
	cp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cp + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bI = bl
a1:
	if l2 != 0 {
		h = bI
		goto p
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fR != 0 {
		h = bI
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 24473
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm + 125401
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, bm+124823, b+64)
	a = m.M
	goto s
R:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cn + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	goto Q
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	goto R
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ct {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ct + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if bJ != 0 {
		h = bJ
		goto p
	}
	fV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[75])))
	cu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cu {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cu + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	h = bp
	goto p
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	bJ = bo
	goto Y
aL:
	cx = ak + 7330
	goto aM
aN:
	cy = 1
	goto aO
aP:
	cz = ak + 125401
	goto aQ
aV:
	f8 = m.Env.PyObject_GetAttr(m, x, cF)
	a = m.M
	y = f8
	goto aW
aX:
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ga = m.G43
	if f9 == ga {
		goto a8
	}
	cN = b + 92
	aG = y
	al = 0
	cO = -2147483648
a9:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	g = Fn9203(m, aG, cN, cO, bO)
	a = m.M
	if al == bO {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	if g == 0 {
		goto G
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gb = m.G20
	if cT == gb {
		goto ba
	}
	gc = m.G21
	if cT != gc {
		goto bb
	}
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cU {
		cV = 0
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cU + 1
	cV = 0
bc:
	cZ = cV
	j = aE
	bQ = 0
	goto V
a8:
	bM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cJ + 1
bd:
	cK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cK + 1
be:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cN = b + 88
	aG = bM
	al = bN
	cO = 1
	goto a9
bb:
	br = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	if br == 0 {
		bP = 0
		cg = 165
		ch = bP
		ci = bP
		cj = bP
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+112))
	if cW != 0 {
		cZ = -1
		j = br
		bQ = cW
		goto V
	}
	cX = 0
	b6 = br
	b7 = 165
	b8 = cX
	b9 = cX
	goto D
f:
	C = 0
	D = aO
	v = aP
	E = aQ
	F = aR
	G = aS
	H = aT
	I = aU
	goto a
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto ac
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c9 + 1
bf:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	q = m.Env.PyObject_VectorcallMethod(m, gl, b+88, int32(-2147483647), bV)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	if q != 0 {
		goto bg
	}
	cg = 170
	ch = d
	ci = c
	cj = bV
	goto y
aR:
	c5 = m.T0[bQ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if c5 != 0 {
		k = c5
		bx = z
		goto aT
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto o
	}
	gh = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = Fn9243(m, c6, gi)
	a = m.M
	if gj != 0 {
		goto bh
	}
	b6 = j
	b7 = 165
	b8 = d
	b9 = c
	goto D
W:
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4 + 1
	bU = bT
	goto X
aS:
	if c1 <= z {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+16+z<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c3 {
		bU = bS
		goto X
	}
	c4 = c3
	bT = bS
	goto W
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bg:
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gn = m.G20
	if gm != gn {
		goto ae
	}
	gp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if gp == 0 {
		goto ae
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if dc <= 1073741823 {
		goto bi
	}
	e = q
J:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto bj
	}
	cg = 172
	ch = d
	ci = c
	cj = e
	goto y
af:
	if 1073741823 < bW {
		e = bs
		goto J
	}
	df = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		e = bs
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = bs
	goto J
ae:
	de = m.Env.PySequence_List(m, q)
	a = m.M
	if de != 0 {
		goto bk
	}
	b6 = q
	b7 = 170
	b8 = d
	b9 = c
	goto D
bi:
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	bW = dd
	bs = q
	goto af
bk:
	gq = *(*int32)(unsafe.Add(a, uint32(q)))
	bW = gq
	bs = de
	goto af
bj:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[75])))
	dg = Fn9515(m, h, gs)
	a = m.M
	if !(0 <= dg) {
		Z = 173
		aa = d
		ab = c
		ac = e
		ad = f
		goto b
	}
	if dg == 0 {
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gt == 0 {
		goto bl
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(gu)))
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dh {
		r = bt
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dh + 1
	r = bt
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gv = m.G36
	gw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[75])))
	if dj != gv {
		goto bm
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bX&1 == 0 {
		goto bn
	}
	gx = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	n = gx
g:
	if n != 0 {
		goto bo
	}
	a4 = r
	a5 = b
	a6 = 0
	a7 = g
	a8 = 174
	a9 = d
	ba = c
	bb = e
	bc = f
	goto A
ah:
	eK = 0
	J = eI
	Q = 0
	R = eK
	S = eK
	T = eJ
	U = d
	V = c
	W = e
	X = f
	goto c
K:
	hg = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[77])))
	hh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dX == 0 {
		goto bp
	}
	hi = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, A, dW)
	a = m.M
	i = hi
bq:
	if i != 0 {
		goto br
	}
	a4 = A
	a5 = b
	a6 = 0
	a7 = g
	a8 = 177
	a9 = d
	ba = c
	bb = e
	bc = f
	goto A
ai:
	hb = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hb
	hc = m.G1
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, hc+50570, b+48)
	a = m.M
	C = s
	D = 0
	v = o
	E = 175
	F = d
	G = c
	H = e
	I = f
	goto a
q:
	dS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[73])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[78])))
	g7 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, g6, b1, g7)
	a = m.M
	if aJ == 0 {
		goto bs
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		A = aJ
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dT + 1
	A = aJ
	goto K
bl:
	di = Fn9516(m, e, 0)
	a = m.M
	if di != 0 {
		r = di
		goto ag
	}
	Z = 174
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bt:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dl != 0 {
		goto bu
	}
	do = dn
bv:
	gG = m.Env.PyLong_FromLong(m, do+-1)
	a = m.M
	n = gG
	goto g
bm:
	gD = m.G35
	if dj != gD {
		goto bw
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	gE = m.Env.PyFloat_FromDouble(m, base.F64_add(h2, float64(-1)))
	a = m.M
	n = gE
	goto g
bn:
	dl = bX & 2
	dm = int32(uint32(bX) >> 3)
	if dm == 1 {
		goto bt
	}
	if dm != 2 {
		goto bx
	}
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hZ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fI = hY<<30 | hZ
	if dl != 0 {
		goto by
	}
	fJ = fI
bz:
	gy = m.Env.PyLong_FromLongLong(m, fJ+-1)
	a = m.M
	n = gy
	goto g
bx:
	gz = m.G36
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+48))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gC = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, h, dk)
	a = m.M
	n = gC
	goto g
by:
	fJ = 0 - fI
	goto bz
bw:
	gF = m.Env.PyNumber_Subtract(m, h, dk)
	a = m.M
	n = gF
	goto g
bu:
	do = 0 - dn
	goto bv
bo:
	dp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dp)+56))
	if bY == 0 {
		goto aj
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if gH == 0 {
		goto aj
	}
	dq = 174
	dr = m.G5
	aH = m.Env.PySlice_New(m, dr, n, dr)
	a = m.M
	if aH == 0 {
		aO = r
		aP = n
		aQ = dq
		aR = d
		aS = c
		aT = e
		aU = f
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	am = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, r, aH)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	if am == 0 {
		aO = r
		aP = n
		aQ = dq
		aR = d
		aS = c
		aT = e
		aU = f
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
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
	gJ = m.Env.PyList_Extend(m, f, am)
	a = m.M
	if gJ != -1 {
		goto bA
	}
	eI = am
	eJ = 174
	goto ah
L:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gR = m.G36
	gS = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[75])))
	if dC != gR {
		goto bB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bZ&1 == 0 {
		goto bC
	}
	gT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = gT
h:
	if o != 0 {
		goto bD
	}
	eI = s
	eJ = 175
	goto ah
aj:
	gM = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gM
	gN = m.G1
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, gN+82676, b+32)
	a = m.M
	aO = r
	aP = n
	aQ = 174
	aR = d
	aS = c
	aT = e
	aU = f
	goto f
bA:
	dy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gK == 0 {
		goto bE
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(gL)))
	dA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dA {
		s = bu
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dA + 1
	s = bu
	goto L
bE:
	dB = Fn9516(m, e, 0)
	a = m.M
	if dB != 0 {
		s = dB
		goto L
	}
	Z = 175
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dE != 0 {
		goto bG
	}
	dH = dG
bH:
	g2 = m.Env.PyLong_FromLong(m, dH+-1)
	a = m.M
	o = g2
	goto h
bB:
	gZ = m.G35
	if dC != gZ {
		goto bI
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	g0 = m.Env.PyFloat_FromDouble(m, base.F64_add(h3, float64(-1)))
	a = m.M
	o = g0
	goto h
bC:
	dE = bZ & 2
	dF = int32(uint32(bZ) >> 3)
	if dF == 1 {
		goto bF
	}
	if dF != 2 {
		goto bJ
	}
	h0 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	h1 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fK = h0<<30 | h1
	if dE != 0 {
		goto bK
	}
	fL = fK
bL:
	gU = m.Env.PyLong_FromLongLong(m, fL+-1)
	a = m.M
	o = gU
	goto h
bJ:
	gV = m.G36
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+48))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, h, dD)
	a = m.M
	o = gY
	goto h
bK:
	fL = 0 - fK
	goto bL
bI:
	g1 = m.Env.PyNumber_Subtract(m, h, dD)
	a = m.M
	o = g1
	goto h
bG:
	dH = 0 - dG
	goto bH
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dI)+56))
	if b0 == 0 {
		goto ai
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if g3 == 0 {
		goto ai
	}
	dJ = 175
	dK = m.G5
	aI = m.Env.PySlice_New(m, dK, o, dK)
	a = m.M
	if aI == 0 {
		C = s
		D = 0
		v = o
		E = dJ
		F = d
		G = c
		H = e
		I = f
		goto a
	}
	dL = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	g5 = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, s, aI, dL)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ao:
	if g5 < 0 {
		C = s
		D = dL
		v = o
		E = dJ
		F = d
		G = c
		H = e
		I = f
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto ap
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
bs:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto aq
	}
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dU, g9)
	a = m.M
	if ha != 0 {
		goto bM
	}
	Z = 177
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
aq:
	dV = Fn9213(m, b1)
	a = m.M
	if dV != 0 {
		A = dV
		goto K
	}
	Z = 177
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bp:
	hj = m.Env.PyObject_GetAttr(m, A, dW)
	a = m.M
	i = hj
	goto bq
br:
	dY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dY {
		goto ar
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dZ
	if dZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d0 + 1
bN:
	d1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[73])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[78])))
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hk, b2, hl)
	a = m.M
	if aK == 0 {
		goto bO
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		B = aK
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d2 + 1
	B = aK
as:
	hp = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[79])))
	hq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if d6 == 0 {
		goto bP
	}
	hr = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, B, d5)
	a = m.M
	t = hr
bQ:
	b3 = 178
	if t != 0 {
		goto bR
	}
	J = i
	Q = B
	R = i
	S = 0
	T = b3
	U = d
	V = c
	W = e
	X = f
	goto c
at:
	eH = 0
	J = i
	Q = eH
	R = i
	S = eH
	T = 178
	U = d
	V = c
	W = e
	X = f
	goto c
bO:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bS
	}
	hm = m.G11
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, d3, hn)
	a = m.M
	if ho == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	d4 = Fn9213(m, b2)
	a = m.M
	if d4 == 0 {
		goto at
	}
	B = d4
	goto as
bP:
	hs = m.Env.PyObject_GetAttr(m, B, d5)
	a = m.M
	t = hs
	goto bQ
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d7 {
		goto au
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d8
	if d8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	N = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if N == 0 {
		J = i
		Q = 0
		R = i
		S = t
		T = b3
		U = d
		V = c
		W = e
		X = f
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ht)+64))
	if d9 == 0 {
		goto bT
	}
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+19531)
	a = m.M
	if hv != 0 {
		goto M
	}
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, t, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ea != 0 {
		aL = ea
		goto av
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto M
	}
	hx = m.G1
	hy = m.G12
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+56327)
	a = m.M
M:
	J = i
	Q = N
	R = i
	S = t
	T = b3
	U = d
	V = c
	W = e
	X = f
	goto c
av:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto ax
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	u = m.Env.PyObject_VectorcallMethod(m, hB, b+88, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	if u != 0 {
		goto bU
	}
	Z = 177
	aa = d
	ab = c
	ac = e
	ad = f
	goto b
bT:
	eb = 0
	ec = m.Env.PyObject_Call(m, t, N, eb)
	a = m.M
	if ec == eb {
		goto M
	}
	aL = ec
	goto av
bU:
	en = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[81])))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[82])))
	if eo < 1 {
		goto aB
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if hC != 28 {
		goto aB
	}
	ep = m.G1
	eq = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[82]))) = eq
	O = *(*int32)(unsafe.Add(a, uint32(ep+981428+eq<<2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 0
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(O))) = ck
	hD = m.Env.PyObject_Init(m, O, bv)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	P = O
bV:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = u
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ev + 1
bW:
	hF = m.G2
	aM = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[84])))
	hH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[85])))
	hI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[86])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[87])))
	hK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[88])))
	an = Fn9518(m, hG, hF+5764, hH, P, hI, hJ, hK)
	a = m.M
	if an == 0 {
		aN = P
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	hL = m.Env.PyList_Extend(m, f, an)
	a = m.M
	if hL == -1 {
		eA = 0
		aV = eA
		aW = an
		aX = eA
		aY = g
		aZ = 176
		a0 = d
		a1 = c
		a2 = e
		a3 = f
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aE:
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if eG <= 1073741823 {
		goto bX
	}
	ax = f
	ay = b
	az = g
	aA = d
	aB = c
	aC = e
	aD = f
	goto m
N:
	bw = 177
	eB = m.G1
	Fn9193(m, eB+33046, bw, eB+967)
	a = m.M
	b4 = 0
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eC <= 1073741823 {
		goto bY
	}
	C = b4
	D = 0
	v = u
	E = bw
	F = d
	G = c
	H = e
	I = f
	goto a
aB:
	hE = *(*int32)(unsafe.Add(a, uint32(bv)+152))
	er = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, bv, 0)
	a = m.M
	if er != 0 {
		P = er
		goto bV
	}
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		aN = es
		goto N
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	aN = eu
	goto N
bY:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eD
	if eD != 0 {
		C = b4
		D = 0
		v = u
		E = bw
		F = d
		G = c
		H = e
		I = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	C = b4
	D = 0
	v = u
	E = bw
	F = d
	G = c
	H = e
	I = f
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(f))) = eG + 1
	ax = f
	ay = b
	az = g
	aA = d
	aB = c
	aC = e
	aD = f
	goto m
aU:
	if c == 0 {
		goto O
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	eP = 0
	eQ = m.Env.PySequence_Contains(m, g, p)
	a = m.M
	if eP <= eQ {
		goto bZ
	}
	e1 = 167
b0:
	ca = j
	cb = e1
	cc = k
	cd = p
	ce = eP
	goto C
b1:
	hR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hS = m.G20
	if hR != hS {
		goto b2
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e2 <= by {
		goto aF
	}
	if by <= e2>>1 {
		goto aF
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = by + 1
	hT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(hT+by<<2))) = k
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		c = p
		d = k
		z = bx
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		c = p
		d = k
		z = bx
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = p
	d = k
	z = bx
	goto E
bZ:
	if eQ != 0 {
		goto r
	}
	eR = 168
	eS = 0
	ao = m.Env.PyList_New(m, eS)
	a = m.M
	if ao != 0 {
		goto b4
	}
	fb = j
	fc = eR
	fd = k
	fe = p
	ff = 0
	fg = eS
	goto U
r:
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eY == 0 {
		goto aG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eZ == 0 {
		goto aG
	}
	hN = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, g, p)
	a = m.M
	l = hN
aH:
	e0 = 169
	if l != 0 {
		goto b1
	}
	e1 = e0
	goto b0
b4:
	eT = 0
	hM = m.Env.PyObject_SetItem(m, g, p, ao)
	a = m.M
	if !(eT <= hM) {
		aO = ao
		aP = j
		aQ = eR
		aR = k
		aS = p
		aT = 0
		aU = eT
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto r
aG:
	if eX == 0 {
		goto b5
	}
	hO = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	if hO != 0 {
		hP = Fn9520(m, g, p)
		a = m.M
		l = hP
		goto aH
	}
b5:
	hQ = Fn9521(m, g, p)
	a = m.M
	l = hQ
	goto aH
b6:
	e7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e7 {
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = e8
	if e8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto i
aI:
	aO = l
	aP = j
	aQ = e0
	aR = k
	aS = p
	aT = e6
	aU = 0
	goto f
b2:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	e5 = 0
	bz = m.Env.PyObject_VectorcallMethod(m, hW, b+88, int32(-2147483646), e5)
	a = m.M
	if bz != 0 {
		goto b6
	}
	e6 = e5
	goto aI
aF:
	e4 = 0
	hU = m.Env.PyList_Append(m, l, k)
	a = m.M
	if hU < e4 {
		e6 = e4
		goto aI
	}
	goto i
	goto i
}
func Fn11334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fi, b, fj, a9, ba, bT, fk, fl, J, aC, fm, fn, fo, aD, bU int32
	var c, v, fp, bV, fq, bW, fr, aE, fs, ft, fu, bX, bY, fv, r, bZ int32
	var fw, fx, fy, fz, b0, b1, b2, b3, b4, b5, b6, b7, b8, k, fA, bb int32
	var K, fB, b9, bc, ca, bd, cb, fC, L, g, l, fD, cc, fE, cd, fF int32
	var fG, h, ce, fH, cf, fI, cg, fJ, fK, N, fL, fM, d, ch, ci, cj int32
	var ck, cl, cm, cn, co, fN, fO, cp, cq, aF, cr, fP, cs, aG, ct, cu int32
	var am, fQ, fR, fS, fT, cv, cw, fU, fV, fW, an, cx, ao, cy, be, bf int32
	var cz, cA, n, cB, cC, bg, fX, bh, S, ap, cD, cE, cF, fY, cG, cH int32
	var fZ, f0, f1, f2, f3, cI, cJ, w, x, cK, f4, cL, f5, cM, f6, f7 int32
	var o, cN, cO, f8, f9, aq, cP, bi, cQ, cR, cS, bj, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, aH, c2, c3, c4, c5, aI, c6, c7, bk, aJ, c8 int32
	var c9, da, ar, ga, f, gb, O, gc, s, gd, ge, gf, as, bl, bm, db int32
	var dc, bn, bo, dd, bp, gg, bq, de, gh, df, br, dg, bs, bt, dh, di int32
	var bu, dj, gi, p, aK, gj, gk, gl, gm, T, dk, P, dl, dm, dn, gn int32
	var bv, Q, C, gp, do, gq, gr, gs, gt, gu, bw, dp, bx, dq, gv, dr int32
	var by, ds, gw, gx, bz, gy, bA, dt, gz, e, gA, R, gB, t, gC, gD int32
	var gE, at, bB, bC, du, dv, bD, bE, dw, bF, gF, bG, dx, gG, dy, bH int32
	var dz, bI, bJ, dA, dB, bK, dC, gH, q, aL, gI, gJ, dD, dE, dF, U int32
	var aM, aN, gK, gL, aO, dG, dH, dI, dJ, aP, au, aQ, aR, aS, dK, dL int32
	var gM, gN, gO, dM, dN, i, dO, dP, dQ, gP, gQ, aT, dR, dS, dT, dU int32
	var dV, dW, gR, dX, dY, dZ, gS, aU, d0, d1, gT, gU, gV, gW, gX, gY int32
	var bL, d2, j, d3, gZ, d4, g0, d5, g1, g2, u, d6, g3, g4, aV, d7 int32
	var bM, d8, d9, ea, eb, ec, ed, ee, aW, ef, eg, eh, ei, ej, aX, ek int32
	var el, em, aY, en, eo, ep, eq, er, av, es, z, bN, g5, et, eu, bO int32
	var ev, aw, ew, bP, ex, ey, aZ, ez, eA, D, E, eB, eC, eD, eE, V int32
	var W, bQ, eF, eG, eH, a0, eI, eJ, eK, eL, eM, eN, X, a1, a2, g6 int32
	var g7, a3, eO, eP, eQ, eR, eS, eT, bR, Y, Z, aa, ab, ac, a4, eU int32
	var eV, eW, ad, ae, af, ag, eX, a5, eY, eZ, e0, e1, e2, e3, A, F int32
	var G, H, I, a6, e4, e5, e6, e7, ah, ax, ay, az, a7, e8, e9, fa int32
	var ai, aj, ak, al, fb, fc, fd, fe, B, y, a8, ff, fg, fh, aA, aB int32
	var g8 int64
	_, _, _, _, _, _, _ = fo, fu, fT, fW, f1, gL, g7
	bS = 0
	fi = m.G0
	b = fi - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	fj = m.G1
	g8 = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g8
	if l3 == bS {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto d
	}
	if a9 == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 4048
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 125401
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, aE+124823, b+48)
	a = m.M
d:
	fh = m.G1
	Fn11032(m, fh+3886, 1266, fh+933)
	a = m.M
	aA = 0
	aB = b
j:
	m.G0 = aB + 160
	return aA
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	if r != 0 {
		goto aH
	}
	bZ = 0
	ah = b
	ax = bZ
	ay = bZ
	az = 1267
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+148))
	if a7 == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	fa = m.G1
	Fn11032(m, fa+3886, az, fa+933)
	a = m.M
	ai = 0
	aj = ah
	ak = ax
	al = ay
W:
	if al == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if ak == 0 {
		B = ai
		y = aj
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		B = ai
		y = aj
		goto f
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fe
	if fe != 0 {
		B = ai
		y = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	B = ai
	y = aj
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if a8 == 0 {
		aA = B
		aB = y
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ff {
		aA = B
		aB = y
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fg
	if fg != 0 {
		aA = B
		aB = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aA = B
	aB = y
	goto j
aI:
	fv = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	r = fv
	goto V
aJ:
	if J == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
s:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	fp = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[91])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if bW == v {
		goto aI
	}
	fr = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	r = fr
	goto V
T:
	if l2 != 1 {
		goto aG
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	c = aD
	goto s
U:
	fk = m.G1
	fl = Fn11199(m, l3, l1+l2<<2, b+112, b+108, l2, a9, fk+4048)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fl < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = J
		goto s
	}
	if J != 0 {
		c = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 4048
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 125401
	fm = m.G10
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+124823, b+80)
	a = m.M
	goto d
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	goto U
aH:
	fw = m.G31
	if r == fw {
		goto X
	}
	fx = m.G30
	if r == fx {
		goto X
	}
	fy = m.G5
	if r != fy {
		goto aM
	}
X:
	fz = m.G31
	b3 = base.B2i32(r == fz)
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if b3 == 0 {
		goto aO
	}
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		B = b6
		y = b
		goto f
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	B = b8
	y = b
	goto f
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if a6 == 0 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e4 {
		goto t
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e5
	if e5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	if G == 0 {
		ah = A
		ax = F
		ay = H
		az = I
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e6 {
		ah = A
		ax = F
		ay = H
		az = I
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e7
	if e7 != 0 {
		ah = A
		ax = F
		ay = H
		az = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ah = A
	ax = F
	ay = H
	az = I
	goto k
aM:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto aN
	}
	b2 = 0
	A = b
	F = b2
	G = b0
	H = b2
	I = 1267
	goto g
aO:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bb = fA
aP:
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	if K == 0 {
		goto aQ
	}
	fB = m.G5
	if K != fB {
		goto aR
	}
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if b9 != 0 {
		bb = b9
		goto aP
	}
	bc = 0
	L = bc
	g = bc
	l = bc
aS:
	fD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[92])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cd == 0 {
		goto aT
	}
	fF = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	h = fF
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	if h == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + 1
aV:
	fH = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[93])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cg == 0 {
		goto aW
	}
	fJ = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	N = fJ
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	if N == 0 {
		aH = h
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	d = m.Env.PyObject_VectorcallMethod(m, fM, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	if d == cn {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G21
	if co == fN {
		goto aY
	}
	fO = m.G20
	if co != fO {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp != 2 {
		am = cp
		goto ad
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cr {
		cs = cq
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cr + 1
	fP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = fP
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ct {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ct + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	be = aG
	bf = aF
ae:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	w = be
	x = bf
u:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	f4 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[95])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cM == cK {
		goto a2
	}
	f6 = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	o = f6
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	cN = 1280
	if o != 0 {
		goto a4
	}
	ad = w
	ae = 0
	af = x
	ag = cN
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = L
	if a5 == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eZ
	if eZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		goto w
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if l == 0 {
		A = b
		F = ad
		G = ae
		H = af
		I = ag
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e2 {
		A = b
		F = ad
		G = ae
		H = af
		I = ag
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e3
	if e3 != 0 {
		A = b
		F = ad
		G = ae
		H = af
		I = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = b
	F = ad
	G = ae
	H = af
	I = ag
	goto g
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ca + 1
a5:
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
a6:
	fC = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	g = bd
	l = fC
	goto aS
aT:
	fG = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	h = fG
	goto aU
ah:
	ad = eU
	ae = eV
	af = 0
	ag = eW
	goto ag
e:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	eU = a4
	eV = Z
	eW = ab
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	Fn11033(m, av, b+144, b+140, b+136)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto aj
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	eH = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bQ
	if a0 == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
x:
	if W == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if V == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a2 == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if g6 == X {
		goto ak
	}
	g7 = m.Env.PyException_SetTraceback(m, a2, X)
	a = m.M
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a2
	if a3 == 0 {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eP
	if eP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto B
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eR
	if eR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if X == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eS {
		goto C
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eT
	if eT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	Y = b + 124
	Z = j
	aa = b + 128
	ab = 1274
	ac = b + 132
	goto e
m:
	eE = 0
	V = eE
	W = eE
	bQ = bN
	goto ai
c:
	eB = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < eC {
		ai = eB
		aj = b
		ak = D
		al = E
		goto W
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC + 1
	ai = eD
	aj = b
	ak = D
	al = E
	goto W
al:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = ez
	E = eA
	goto c
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aJ == bk {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ar == da {
		f = bk
		goto a7
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	f = ga
a7:
	gb = m.G80
	O = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = m.G79
	if f == O {
		P = ar
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(gc)))
	if f == s {
		P = ar
		goto F
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if -1 < ge {
		goto am
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gf&64 == 0 {
		goto am
	}
	if O == 0 {
		goto a8
	}
	as = 1
	if f == O {
		p = as
		goto a
	}
	if f == s {
		p = as
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bl != 0 {
		goto a9
	}
	bm = f
ba:
	if bm == 0 {
		goto bb
	}
	db = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if db != O {
		bm = db
		goto ba
	}
	p = as
a:
	aK = p
G:
	T = ar
	dk = aK
bc:
	if dk == 0 {
		goto bd
	}
	P = T
F:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = dl
	if P == dl {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto i
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	em = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = L
	if aY == 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < en {
		goto H
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eo
	if eo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto I
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	er = 0
	if l != 0 {
		goto be
	}
	D = er
	E = 0
	goto c
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto h
bf:
	f2 = m.T0[bh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	f3 = Fn11213(m, f2, 2)
	a = m.M
	if f3 < 0 {
		aH = n
		goto Z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		w = ap
		x = S
		goto u
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		w = ap
		x = S
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = ap
	x = S
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto h
aW:
	fK = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	N = fK
	goto aX
aZ:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto ao
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fX)+112))
	S = m.T0[bh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == bg {
		cD = bg
		goto bg
	}
	ap = m.T0[bh].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	if ap != 0 {
		goto bf
	}
	cD = 1
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto ap
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	fY = Fn11214(m)
	a = m.M
	if fY != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if S != 0 {
		goto bh
	}
	cH = 30796
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	fZ = m.G25
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, cG+60307, b+32)
	a = m.M
	goto l
bj:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cx + 1
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		be = ao
		bf = an
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy + 1
	be = ao
	bf = an
	goto ae
ad:
	if am < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fQ = m.G1
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+124907, b)
	a = m.M
	goto n
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 2 {
		goto bj
	}
	am = cu
	goto ad
bl:
	if am < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	cv = m.G1
	if am == 1 {
		goto bm
	}
	cw = 30796
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv + cw
	fU = m.G25
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, cv+60307, b+16)
	a = m.M
	goto n
bm:
	cw = 125401
	goto bn
bh:
	cH = 125401
	goto bi
a2:
	f7 = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	o = f7
	goto a3
a4:
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	aq = m.Env.PyObject_VectorcallMethod(m, f9, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if cP < 1073741824 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
J:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	if aq == bj {
		ad = w
		ae = bj
		af = x
		ag = cN
		goto ag
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		goto aq
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	if g == cV {
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if l == 0 {
		D = w
		E = x
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		D = w
		E = x
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 == 0 {
		ez = w
		eA = x
		goto al
	}
	D = w
	E = x
	goto c
bp:
	bi = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cR = bi
br:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto J
bq:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ
	goto br
be:
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		D = er
		E = 0
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	aZ = 0
	if ey != 0 {
		D = aZ
		E = aZ
		goto c
	}
	ez = aZ
	eA = aZ
	goto al
ar:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(av)+92))
	z = *(*int32)(unsafe.Add(a, uint32(es)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(es))) = bN
	if z == bN {
		goto bs
	}
	g5 = m.G5
	if z != g5 {
		goto bt
	}
bs:
	if z == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto m
bd:
	gn = m.G67
	bv = 0
	if T == bv {
		e = bv
		goto as
	}
	Q = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = *(*int32)(unsafe.Add(a, uint32(gn)))
	if Q == C {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if do&67108864 == 0 {
		goto bu
	}
	gq = Fn11051(m, Q, C)
	a = m.M
	bz = gq
at:
	if bz != 0 {
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bA = gy
bv:
	if bA == 0 {
		e = bv
		goto as
	}
	dt = bA
bw:
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	e = gz
as:
	gA = m.G75
	R = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = m.G76
	if e == R {
		goto M
	}
	t = *(*int32)(unsafe.Add(a, uint32(gB)))
	if e == t {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+84))
	if -1 < gD {
		goto au
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gE&64 == 0 {
		goto au
	}
	if R == 0 {
		goto bx
	}
	at = 1
	if e == R {
		q = at
		goto b
	}
	if e == t {
		q = at
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bB != 0 {
		goto by
	}
	bC = e
bz:
	if bC == 0 {
		goto bA
	}
	du = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if du != R {
		bC = du
		goto bz
	}
	q = at
b:
	aL = q
N:
	dD = aL
bB:
	if dD == 0 {
		goto bC
	}
M:
	dE = m.G1
	Fn11032(m, dE+3886, 1270, dE+933)
	a = m.M
	Fn11033(m, k, b+148, b+152, b+156)
	a = m.M
	dF = m.Env.PyThreadState_Get(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aN == 0 {
		goto av
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if gK == U {
		goto av
	}
	gL = m.Env.PyException_SetTraceback(m, aN, U)
	a = m.M
av:
	aO = *(*int32)(unsafe.Add(a, uint32(dF)+88))
	*(*int32)(unsafe.Add(a, uint32(dF)+88)) = aN
	if aO == 0 {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	if aM == 0 {
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dI {
		goto P
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dJ
	if dJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
P:
	aP = 1276
	au = 0
	aQ = b + 156
	aR = b + 152
	aS = b + 148
	if U == au {
		Y = aQ
		Z = au
		aa = aR
		ab = aP
		ac = aS
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		Y = aQ
		Z = au
		aa = aR
		ab = aP
		ac = aS
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		Y = aQ
		Z = au
		aa = aR
		ab = aP
		ac = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	Y = aQ
	Z = au
	aa = aR
	ab = aP
	ac = aS
	goto e
am:
	gj = m.Env.PyErr_GivenExceptionMatches(m, f, O)
	a = m.M
	if gj == 0 {
		goto bD
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)+88))
	P = gk
	goto F
a8:
	df = 1
	if f == s {
		p = df
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if br == 0 {
		goto bE
	}
	dg = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if 1 <= dg {
		goto bF
	}
	aK = 0
	goto G
bb:
	gg = m.G14
	if O == gg {
		p = as
		goto a
	}
	bq = f
bG:
	if bq == 0 {
		goto bH
	}
	de = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if de != s {
		bq = de
		goto bG
	}
	p = as
	goto a
a9:
	dc = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if !(1 <= dc) {
		aK = 0
		goto G
	}
	bn = bl + 16
	bo = dc + -1
bI:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = base.B2i32(dd == O) | base.B2i32(dd == s)
	if bp != 0 {
		p = bp
		goto a
	}
	if bo != 0 {
		bn = bn + 4
		bo = bo + -1
		goto bI
	}
	p = bp
	goto a
bH:
	gh = m.G14
	aK = base.B2i32(s == gh)
	goto G
bE:
	bu = f
bJ:
	if bu == 0 {
		goto bK
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if dj != s {
		bu = dj
		goto bJ
	}
	p = df
	goto a
bF:
	bs = br + 16
	bt = dg + -1
bL:
	dh = *(*int32)(unsafe.Add(a, uint32(bs)))
	di = base.B2i32(dh == s)
	if dh == s {
		p = di
		goto a
	}
	if bt != 0 {
		bs = bs + 4
		bt = bt + -1
		goto bL
	}
	p = di
	goto a
bK:
	gi = m.G14
	p = base.B2i32(s == gi)
	goto a
bD:
	gl = m.Env.PyErr_GivenExceptionMatches(m, f, s)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(k)+88))
	T = gm
	dk = gl
	goto bc
o:
	d2 = m.G1
	Fn11032(m, d2+3886, 1270, d2+933)
	a = m.M
	Fn11033(m, k, b+156, b+152, b+148)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + 1
bM:
	gZ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[95])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if d5 == 0 {
		goto bN
	}
	g1 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	u = g1
bO:
	if u == 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d6 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aV = m.Env.PyObject_VectorcallMethod(m, g4, b+112, int32(-2147483646), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto Q
	}
	bM = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		d9 = bM
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8
bQ:
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if aV == 0 {
		goto ar
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aW == 0 {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aX == ej {
		goto S
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto i
bu:
	gr = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+84))
	if -1 < gs {
		goto p
	}
	if -1 < do {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if gt&1073741824 == 0 {
		goto p
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gu&64 == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if bw == 0 {
		goto bR
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if dp < 1 {
		dt = T
		goto bw
	}
	bx = bw + 16
	dq = dp
bS:
	gv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if gv == C {
		goto o
	}
	dr = dq + -1
	if dr == 0 {
		bA = T
		goto bv
	}
	bx = bx + 4
	dq = dr
	goto bS
p:
	gx = m.Env.PyErr_GivenExceptionMatches(m, Q, C)
	a = m.M
	bz = gx
	goto at
bR:
	by = Q
bT:
	if by == 0 {
		goto bU
	}
	ds = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if ds == C {
		goto o
	}
	by = ds
	goto bT
bU:
	gw = m.G14
	bz = base.B2i32(C == gw)
	goto at
bC:
	gM = m.G70
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = Fn11031(m, k, gN)
	a = m.M
	if gO != 0 {
		goto bV
	}
	dM = 0
	eU = dM
	eV = dM
	eW = 1270
	goto ah
au:
	gI = m.Env.PyErr_GivenExceptionMatches(m, e, R)
	a = m.M
	if gI != 0 {
		goto M
	}
	gJ = m.Env.PyErr_GivenExceptionMatches(m, e, t)
	a = m.M
	dD = gJ
	goto bB
bx:
	dy = 1
	if e == t {
		q = dy
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bH == 0 {
		goto bW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if 1 <= dz {
		goto bX
	}
	aL = 0
	goto N
bA:
	gF = m.G14
	if R == gF {
		q = at
		goto b
	}
	bG = e
bY:
	if bG == 0 {
		goto bZ
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if dx != t {
		bG = dx
		goto bY
	}
	q = at
	goto b
by:
	dv = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if !(1 <= dv) {
		aL = 0
		goto N
	}
	bD = bB + 16
	bE = dv + -1
b0:
	dw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = base.B2i32(dw == R) | base.B2i32(dw == t)
	if bF != 0 {
		q = bF
		goto b
	}
	if bE != 0 {
		bD = bD + 4
		bE = bE + -1
		goto b0
	}
	q = bF
	goto b
bZ:
	gG = m.G14
	aL = base.B2i32(t == gG)
	goto N
bW:
	bK = e
b1:
	if bK == 0 {
		goto b2
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if dC != t {
		bK = dC
		goto b1
	}
	q = dy
	goto b
bX:
	bI = bH + 16
	bJ = dz + -1
b3:
	dA = *(*int32)(unsafe.Add(a, uint32(bI)))
	dB = base.B2i32(dA == t)
	if dA == t {
		q = dB
		goto b
	}
	if bJ != 0 {
		bI = bI + 4
		bJ = bJ + -1
		goto b3
	}
	q = dB
	goto b
b2:
	gH = m.G14
	q = base.B2i32(t == gH)
	goto b
bV:
	dN = m.G1
	Fn11032(m, dN+3886, 1270, dN+933)
	a = m.M
	Fn11033(m, k, b+156, b+152, b+148)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dO + 1
b4:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	dQ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aT = m.Env.PyObject_VectorcallMethod(m, gQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto az
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aT == 0 {
		goto b6
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dT {
		goto aA
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dU
	if dU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn11010(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto aC
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	gS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn11010(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	goto i
b6:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn11228(m, aU, b+136, b+140, b+144)
	a = m.M
	Fn11033(m, aU, b+124, b+128, b+132)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto aD
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11034(m, aU, gT, gU, gV)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11078(m, aU, gW, gX, gY)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	Y = b + 144
	Z = i
	aa = b + 140
	ab = 1278
	ac = b + 136
	goto e
bN:
	g2 = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	u = g2
	goto bO
bt:
	bO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ev {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ev + 1
b7:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aw != 0 {
		goto b8
	}
	bP = 0
aE:
	V = bP
	W = bO
	bQ = z
	goto ai
b8:
	ew = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ew {
		bP = aw
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew + 1
	bP = aw
	goto aE
}
func Fn11721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, b, bz, fn, aM, bA, a2, bB, a3, bC, a4, fo, fp, a5, bD, a6 int32
	var bE, aN, fq, fr, fs, a7, ft, fu, bF, a8, a9, bG, fv, bH, bI, ba int32
	var P, Q, fw, fx, fy, fz, bJ, fA, bK, e, c, fB, bL, fC, fD, bM int32
	var bN, bO, bP, fE, fF, bb, d, bQ, bR, bS, bT, bU, fG, bV, fH, bc int32
	var fI, Y, bW, bX, fJ, fK, fL, bY, r, fM, bZ, fN, b0, fO, fP, l int32
	var bd, b1, b2, fQ, b3, fR, b4, fS, fT, v, aO, fU, b5, fV, b6, fW int32
	var fX, x, aP, fY, fZ, be, bf, b7, b8, b9, ca, cb, cc, R, y, f0 int32
	var z, cd, A, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aQ, co, cp int32
	var cq, cr, cs, f1, ct, f2, cu, f3, f4, cv, cw, cx, cy, f5, cz, f6 int32
	var cA, f7, f8, n, cB, cC, cD, f9, ga, bg, aR, cE, bh, cF, cG, cH int32
	var cI, cJ, gb, cK, gc, cL, gd, ge, k, gf, gg, gh, Z, cM, aS, cN int32
	var gi, cO, gj, gk, gl, bi, aT, cP, cQ, cR, cS, cT, cU, gm, gn, aU int32
	var f, cV, cW, gp, cX, gq, bj, gr, aa, cY, cZ, gs, gt, gu, c0, s int32
	var gv, c1, gw, c2, gx, gy, o, c3, c4, gz, c5, gA, c6, gB, gC, w int32
	var c7, gD, c8, gE, c9, gF, gG, B, da, db, dc, dd, gH, gI, bk, bl int32
	var de, df, dg, dh, di, C, S, dj, gJ, D, dk, E, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, aV, dv, dw, dx, dy, gK, dz, gL, dA, gM int32
	var gN, dB, dC, dD, dE, gO, dF, gP, dG, gQ, gR, p, dH, dI, gS, gT int32
	var bm, aW, dJ, bn, dK, dL, dM, dN, dO, gU, dP, gV, dQ, gW, gX, F int32
	var gY, gZ, g0, dR, dS, dT, dU, g1, g2, dV, t, dW, dX, g3, dY, g4 int32
	var bo, g5, ab, dZ, d0, g6, g7, g8, d1, u, g9, d2, ha, d3, hb, hc int32
	var q, d4, d5, hd, d6, he, d7, hf, hg, G, d8, d9, ea, eb, ec, ed int32
	var hh, hi, bp, bq, ee, ef, eg, eh, ei, T, ej, H, hj, hk, I, ek int32
	var J, el, em, en, eo, ep, eq, er, es, br, et, eu, ev, hl, ew, hm int32
	var ex, hn, ho, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, U, V int32
	var W, X, eJ, eK, eL, eM, eN, eO, eP, ac, eQ, eR, eS, eT, bs, bt int32
	var bu, bv, bw, bx, by, ad, ae, af, ag, ah, ai, aj, eU, eV, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, eW, eX, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, eY, eZ, K, L, N, O, e0, e1, e2, e3 int32
	var e4, e5, g, h, i, j, e6, aG, aH, aI, aJ, e7, e8, e9, fa, fb int32
	var fc, aX, fd, fe, aY, ff, fg, aK, aZ, hp, hq, hr, a0, fh, fi, a1 int32
	var fj, fk, fl, aL int32
	var hs int64
	_, _ = fs, hr
	fm = m.G0
	b = fm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bz = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	hs = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hs
	if l3 == 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto c
	}
	if aM == 0 {
		goto z
	}
	bA = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto A
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 30796
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+124823, b)
	a = m.M
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto l
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	fl = m.G1
	Fn11585(m, fl+84242, 40, fl+1119)
	a = m.M
	aL = 0
e:
	m.G0 = b + 96
	return aL
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 == 0 {
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fh {
		goto d
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fi
	if fi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 84440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 30796
	hp = m.G10
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, aZ+124823, b+32)
	a = m.M
	goto c
ar:
	aK = P + 2
	goto b
as:
	aK = P + 3
	goto b
f:
	fA = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[102])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if bL == 0 {
		goto at
	}
	fC = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, e)
	a = m.M
	bM = fC
au:
	bN = 0
	if bN <= bM {
		goto av
	}
	bS = 0
	bT = 41
aw:
	bU = 0
	g = bS
	h = bU
	i = bU
	j = bT
a:
	e6 = m.G1
	Fn11585(m, e6+84242, j, e6+1119)
	a = m.M
	aG = g
	aH = h
	aI = i
	aJ = bN
ax:
	if aH == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if aI == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	if aG == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == 0 {
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fd {
		goto p
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fe
	if fe != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
p:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		aL = aJ
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		aL = aJ
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		aL = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aL = aJ
	goto e
B:
	bF = (2 - l2) & 3
	if bF == 0 {
		ba = l2
		goto ay
	}
	a8 = l2
	a9 = b + 56 + l2<<2
	bG = bF
az:
	fv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fv == 0 {
		aK = a8
		goto b
	}
	bH = a8 + 1
	bI = bG + -1
	if bI != 0 {
		a8 = bH
		a9 = a9 + 4
		bG = bI
		goto az
	}
	ba = bH
ay:
	if uint32(l2+1) < 3 {
		goto f
	}
	P = ba
	Q = b + 56 + ba<<2
aA:
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fw == 0 {
		aK = P
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fx != 0 {
		goto aB
	}
	aK = P + 1
	goto b
ao:
	a7 = 0
	ft = m.G1
	fu = Fn11713(m, l3, bA, b+64, a7, b+56, l2, aM, ft+84440, a7)
	a = m.M
	if fu < a7 {
		goto c
	}
	goto B
z:
	if l2 != 2 {
		goto aq
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	goto f
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bC + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = 0
	fo = m.G1
	fp = Fn11713(m, l3, bA, b+64, a4, b+56, l2, aM, fo+84440, a4)
	a = m.M
	if fp < a4 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto A
aB:
	fy = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fy == 0 {
		goto ar
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fz == 0 {
		goto as
	}
	bJ = P + 4
	if bJ != 2 {
		P = bJ
		Q = Q + 16
		goto aA
	}
	goto f
at:
	fD = m.Env.PyObject_SetAttr(m, c, bK, e)
	a = m.M
	bM = fD
	goto au
aG:
	fG = m.G5
	if d == fG {
		goto g
	}
	bV = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[103])))
	bc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[104])))
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bc, fI)
	a = m.M
	if Y == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		r = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW + 1
	r = Y
C:
	fM = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[105])))
	fN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if b0 == 0 {
		goto aI
	}
	fO = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, r, bZ)
	a = m.M
	l = fO
aJ:
	if l != 0 {
		goto aK
	}
	bd = 0
	d8 = bd
	d9 = bd
	ea = r
	eb = bd
	ec = 45
aL:
	ed = 0
	ad = d8
	ae = d9
	af = ea
	ag = eb
	ah = ec
	ai = ed
	aj = ed
D:
	eU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eU {
		ak = ad
		al = ae
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eV
	if eV != 0 {
		ak = ad
		al = ae
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ak = ad
	al = ae
	am = ag
	an = ah
	ao = ai
	ap = aj
q:
	if ao == 0 {
		aw = ak
		ax = al
		ay = am
		az = an
		aA = ap
		goto r
	}
	aq = ak
	ar = al
	as = am
	at = an
	au = ao
	av = ap
E:
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		aw = aq
		ax = ar
		ay = as
		az = at
		aA = av
		goto r
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		aw = aq
		ax = ar
		ay = as
		az = at
		aA = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = av
r:
	if aA == 0 {
		K = aw
		L = ax
		N = ay
		O = az
		goto s
	}
	aB = aw
	aC = ax
	aD = ay
	aE = az
	aF = aA
F:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		K = aB
		L = aC
		N = aD
		O = aE
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		K = aB
		L = aC
		N = aD
		O = aE
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	K = aB
	L = aC
	N = aD
	O = aE
s:
	if N == 0 {
		g = K
		h = d
		i = L
		j = O
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e0 {
		g = K
		h = d
		i = L
		j = O
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e1
	if e1 != 0 {
		g = K
		h = d
		i = L
		j = O
		goto a
	}
	e2 = K
	e3 = L
	e4 = N
	e5 = O
aM:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	g = e2
	h = d
	i = e3
	j = e5
	goto a
av:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
aN:
	bP = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bb = 0
	d = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483646), bb)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if d != 0 {
		goto aG
	}
	bS = bb
	bT = 43
	goto aw
H:
	g = bb
	h = d
	i = 0
	j = 45
	goto a
I:
	if bu == 0 {
		ak = bs
		al = bt
		am = bv
		an = bw
		ao = bx
		ap = by
		goto q
	}
	ad = bs
	ae = bt
	af = bu
	ag = bv
	ah = bw
	ai = bx
	aj = by
	goto D
J:
	eR = 0
	if ac == eR {
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eS {
		goto t
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eT
	if eT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	bs = eQ
	bt = eL
	bu = eM
	bv = eR
	bw = eN
	bx = eO
	by = eP
	goto I
h:
	eJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eJ {
		g = U
		h = d
		i = V
		j = X
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eK
	if eK != 0 {
		g = U
		h = d
		i = V
		j = X
		goto a
	}
	e2 = U
	e3 = V
	e4 = W
	e5 = X
	goto aM
K:
	U = eG
	V = 0
	W = eH
	X = eI
	goto h
L:
	eG = eF
	eH = k
	eI = 48
	goto K
M:
	g = t
	h = d
	i = f
	j = 59
	goto a
i:
	eB = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < eC {
		eE = eB
		goto aO
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC + 1
	eE = eD
aO:
	aG = t
	aH = d
	aI = f
	aJ = eE
	goto ax
aP:
	hh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hi = m.G43
	if hh == hi {
		goto aQ
	}
	ei = b + 64 | 4
	T = q
	ej = -2147483647
	H = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	hk = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[108])))
	if I == 0 {
		et = T
		eu = G
		ev = H
		goto aS
	}
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ek + 1
aT:
	J = m.Env.PyObject_Vectorcall(m, T, ei, ej, I)
	a = m.M
	if H == 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < el {
		goto u
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	if em != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < er {
		goto P
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = es
	if es != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if J != 0 {
		goto aU
	}
	br = 0
	et = br
	eu = br
	ev = br
aS:
	eL = f
	eM = et
	eN = 59
	eO = 0
	eP = eu
	ac = ev
	eQ = t
	goto J
g:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cT + 1
aV:
	cU = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = 0
	f = m.Env.PyObject_VectorcallMethod(m, gn, b+64, int32(-2147483646), aU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto Q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if f != 0 {
		goto aW
	}
	g = aU
	h = d
	i = 0
	j = 50
	goto a
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aX
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bX, fK)
	a = m.M
	if fL == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bY = Fn11588(m, bc)
	a = m.M
	if bY == 0 {
		goto H
	}
	r = bY
	goto C
aI:
	fP = m.Env.PyObject_GetAttr(m, r, bZ)
	a = m.M
	l = fP
	goto aJ
aK:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	fQ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[110])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b4 == 0 {
		goto aY
	}
	fS = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	v = fS
aZ:
	if v != 0 {
		goto a0
	}
	aO = 0
	aq = aO
	ar = aO
	as = aO
	at = 45
	au = l
	av = aO
	goto E
aY:
	fT = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	v = fT
	goto aZ
a0:
	fU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[111])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b6 == 0 {
		goto a1
	}
	fW = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	x = fW
a2:
	if x != 0 {
		goto a3
	}
	aP = 0
	ad = aP
	ae = aP
	af = v
	ag = aP
	ah = 46
	ai = l
	aj = aP
	goto D
a1:
	fX = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	x = fX
	goto a2
a3:
	fY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fZ = m.G43
	if fY == fZ {
		goto a4
	}
	cb = b + 68
	cc = -2147483648
	R = l
	y = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	f0 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[112])))
	if z == 0 {
		co = v
		cp = R
		cq = x
		cr = y
		goto a6
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cd + 1
a7:
	A = m.Env.PyObject_Vectorcall(m, R, cb, cc, z)
	a = m.M
	if y == 0 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	if A != 0 {
		goto a8
	}
	aQ = 0
	co = aQ
	cp = aQ
	cq = aQ
	cr = aQ
a6:
	cs = 0
	eL = cs
	eM = co
	eN = 45
	eO = cp
	eP = cq
	ac = cr
	eQ = cs
	goto J
a4:
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b7 + 1
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b8 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b8 + 1
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cb = b + 64
	cc = 1
	R = be
	y = bf
	goto a5
a8:
	f1 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[113])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(f2)+76))
	if cu == 0 {
		goto bb
	}
	f3 = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, A)
	a = m.M
	cv = f3
bc:
	cw = 0
	if cw <= cv {
		goto bd
	}
	eG = cw
	eH = A
	eI = 45
	goto K
bb:
	f4 = m.Env.PyObject_SetAttr(m, c, ct, A)
	a = m.M
	cv = f4
	goto bc
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	f5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[113])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cA == 0 {
		goto be
	}
	f7 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	n = f7
bf:
	cB = 47
	if n != 0 {
		goto bg
	}
	cC = 0
	g = cC
	h = d
	i = cC
	j = cB
	goto a
be:
	f8 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	n = f8
	goto bf
bg:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cD + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bg = 0
	aR = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), bg)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto w
	}
	bh = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		cG = bh
		goto bi
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF
bi:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if aR == 0 {
		g = bg
		h = d
		i = 0
		j = cB
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	gb = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[115])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cL == 0 {
		goto bj
	}
	gd = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	k = gd
bk:
	if k != 0 {
		goto bl
	}
	g = bg
	h = d
	i = 0
	j = 48
	goto a
bj:
	ge = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	k = ge
	goto bk
bl:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gg = m.G20
	gh = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[106])))
	if gf != gg {
		goto bm
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cM <= aS {
		goto Z
	}
	if aS <= cM>>1 {
		goto Z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS + 1
	gi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+aS<<2))) = Z
j:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto g
bm:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bi = 0
	aT = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483646), bi)
	a = m.M
	if aT == bi {
		eF = bi
		goto L
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cP {
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ
	if cQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto j
Z:
	cO = 0
	gj = m.Env.PyList_Append(m, k, Z)
	a = m.M
	if cO <= gj {
		goto j
	}
	eF = cO
	goto L
aW:
	gp = m.G5
	if f == gp {
		goto k
	}
	cX = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[103])))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[104])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bj, gr)
	a = m.M
	if aa == 0 {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		s = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cY + 1
	s = aa
aa:
	gv = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[105])))
	gw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c2 == 0 {
		goto bp
	}
	gx = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	o = gx
bq:
	if o != 0 {
		goto br
	}
	da = 52
	db = s
	dc = 0
bs:
	dd = 0
	aq = dd
	ar = f
	as = dd
	at = da
	au = db
	av = dc
	goto E
k:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
bt:
	dU = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dV = 0
	t = m.Env.PyObject_VectorcallMethod(m, g2, b+64, int32(-2147483646), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto ab
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	if t != 0 {
		goto bu
	}
	g = dV
	h = d
	i = f
	j = 57
	goto a
bo:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto ac
	}
	gs = m.G11
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cZ, gt)
	a = m.M
	if gu != 0 {
		goto bv
	}
	g = aU
	h = d
	i = f
	j = 52
	goto a
ac:
	c0 = Fn11588(m, bj)
	a = m.M
	if c0 != 0 {
		s = c0
		goto aa
	}
	g = aU
	h = d
	i = f
	j = 52
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bp:
	gy = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	o = gy
	goto bq
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gI = m.G43
	if gH == gI {
		goto bx
	}
	di = b + 68
	C = 0
	S = o
	dj = -2147483648
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	gJ = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[112])))
	if D != 0 {
		goto bz
	}
	dv = B
	dw = C
	dx = w
	dy = S
bA:
	bs = 0
	bt = f
	bu = dv
	bv = dw
	bw = 52
	bx = dx
	by = dy
	goto I
br:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	gz = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[110])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if c6 == 0 {
		goto bB
	}
	gB = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	w = gB
bC:
	if w != 0 {
		goto bD
	}
	c7 = 0
	aB = c7
	aC = f
	aD = c7
	aE = 52
	aF = o
	goto F
bB:
	gC = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	w = gC
	goto bC
bD:
	gD = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[111])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if c9 == 0 {
		goto bE
	}
	gF = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	B = gF
bF:
	if B != 0 {
		goto bw
	}
	da = 53
	db = w
	dc = o
	goto bs
bE:
	gG = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	B = gG
	goto bF
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < de {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = de + 1
bG:
	df = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < df {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = df + 1
bH:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	di = b + 64
	C = bl
	S = bk
	dj = 1
	goto by
bI:
	gK = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[118])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gL)+76))
	if dA == 0 {
		goto bJ
	}
	gM = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, E)
	a = m.M
	dB = gM
bK:
	dC = 0
	if dC <= dB {
		goto bL
	}
	U = dC
	V = f
	W = E
	X = 52
	goto h
bz:
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dk + 1
bM:
	E = m.Env.PyObject_Vectorcall(m, S, di, dj, D)
	a = m.M
	if C == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto af
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	dt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	if E != 0 {
		goto bI
	}
	aV = 0
	dv = aV
	dw = aV
	dx = aV
	dy = aV
	goto bA
bJ:
	gN = m.Env.PyObject_SetAttr(m, c, dz, E)
	a = m.M
	dB = gN
	goto bK
bL:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	gO = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[118])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dG == 0 {
		goto bN
	}
	gQ = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	p = gQ
bO:
	dH = 54
	if p != 0 {
		goto bP
	}
	g = 0
	h = d
	i = f
	j = dH
	goto a
bN:
	gR = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	p = gR
	goto bO
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dI + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bm = 0
	aW = m.Env.PyObject_VectorcallMethod(m, gT, b+64, int32(-2147483646), bm)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		goto y
	}
	bn = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		dL = bn
		goto bR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK
bR:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dM
	if dM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if aW == 0 {
		g = bm
		h = d
		i = f
		j = dH
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dN {
		goto ak
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dO
	if dO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	gU = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[115])))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dQ == 0 {
		goto bS
	}
	gW = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	F = gW
bT:
	if F != 0 {
		goto bU
	}
	g = bm
	h = d
	i = f
	j = 55
	goto a
bS:
	gX = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	F = gX
	goto bT
bU:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[109])))
	g0 = Fn11722(m, F, gZ)
	a = m.M
	if g0 == -1 {
		U = 0
		V = f
		W = F
		X = 55
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto k
bu:
	g3 = m.G5
	if t == g3 {
		goto i
	}
	dY = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[103])))
	bo = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[104])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bo, g5)
	a = m.M
	if ab == 0 {
		goto bV
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dZ {
		u = ab
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dZ + 1
	u = ab
al:
	g9 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[119])))
	ha = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if d3 == 0 {
		goto bW
	}
	hb = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, u, d2)
	a = m.M
	q = hb
bX:
	if q != 0 {
		goto bY
	}
	aB = t
	aC = f
	aD = 0
	aE = 59
	aF = u
	goto F
bV:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bZ
	}
	g6 = m.G11
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d0, g7)
	a = m.M
	if g8 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	d1 = Fn11588(m, bo)
	a = m.M
	if d1 == 0 {
		goto M
	}
	u = d1
	goto al
bW:
	hc = m.Env.PyObject_GetAttr(m, u, d2)
	a = m.M
	q = hc
	goto bX
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto am
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	hd = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[111])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if d7 == 0 {
		goto b0
	}
	hf = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	G = hf
b1:
	if G != 0 {
		goto aP
	}
	d8 = t
	d9 = f
	ea = q
	eb = 0
	ec = 62
	goto aL
b0:
	hg = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	G = hg
	goto b1
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	ei = b + 64
	T = bp
	ej = 2
	H = bq
	goto aR
aU:
	hl = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[120])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hm)+76))
	if ex == 0 {
		goto b4
	}
	hn = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, c, ew, J)
	a = m.M
	ey = hn
b5:
	if 0 <= ey {
		goto b6
	}
	U = t
	V = f
	W = J
	X = 59
	goto h
b4:
	ho = m.Env.PyObject_SetAttr(m, c, ew, J)
	a = m.M
	ey = ho
	goto b5
b6:
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto i
}
func Fn11768(m *base.Module, l0 int32) int32 {
	a := m.M
	var d6, e, d7, a4, d8, d9, ea, a5, a6, ai, ar, a7, a8, a9, ba, bb int32
	var bc, as, eb, ec, ed, ee, at, bd, au, be, ef, bf, av, eg, bg, eh int32
	var bh, bi, bj, bk, bl, bm, bn, aw, j, R, bo, bp, ax, ei, ej, K int32
	var aj, E, ek, el, bq, br, em, bs, bt, ay, S, en, eo, az, ak, aA int32
	var aB, al, am, aC, an, aD, aE, ep, eq, bu, bv, ao, er, ap, bw, bx int32
	var es, by, bz, et, r, bA, eu, bB, ev, bC, ew, bD, ex, bE, ey, bF int32
	var ez, bG, eA, bH, bI, bJ, aF, bK, eB, eC, eD, bL, aG, eE, bM, eF int32
	var bN, T, bO, bP, bQ, bR, eG, eH, aH, eI, eJ, eK, bS, bT, bU, bV int32
	var bW, bX, bY, eL, eM, bZ, eN, U, V, b0, b1, b2, b3, b4, eO, b5 int32
	var eP, eQ, eR, eS, eT, aI, eU, eV, eW, eX, aJ, eY, eZ, b6, e0, e1 int32
	var k, aK, e2, b7, b8, e3, e4, e5, e6, e7, n, aL, e8, e9, fa, fb int32
	var aM, fc, fd, fe, F, b9, ff, ca, L, cb, fg, fh, fi, cc, cd, ce int32
	var cf, aN, fj, fk, fl, G, cg, fm, ch, N, ci, fn, fo, fp, cj, ck int32
	var cl, cm, aO, fq, fr, fs, H, cn, ft, co, O, cp, fu, fv, fw, cq int32
	var cr, cs, ct, aP, fx, fy, fz, I, cu, fA, cv, P, cw, fB, fC, fD int32
	var cx, cy, cz, cA, aQ, fE, fF, fG, b, cB, aR, W, fH, fI, fJ, fK int32
	var s, fL, fM, fN, fO, cC, fP, fQ, cD, cE, cF, cG, cH, aS, X, fR int32
	var fS, fT, fU, t, fV, fW, fX, fY, cI, fZ, f0, cJ, cK, cL, cM, cN int32
	var Y, f1, f2, f3, f4, u, f5, f6, f7, f8, cO, f9, ga, cP, cQ, cR int32
	var cS, cT, Z, gb, gc, gd, ge, v, gf, gg, gh, gi, cU, gj, gk, cV int32
	var cW, cX, cY, cZ, aa, gl, gm, gn, gp, w, gq, gr, gs, gt, c0, gu int32
	var gv, c1, c2, c3, c4, c5, aT, ab, gw, gx, gy, gz, x, gA, gB, gC int32
	var gD, c6, gE, gF, c7, c8, c9, da, ac, l, db, dc, gG, gH, gI, dd int32
	var de, gJ, gK, gL, aU, ad, gM, gN, gO, gP, o, gQ, ae, gR, gS, gT int32
	var df, gU, gV, dg, dh, di, dj, dk, aV, af, gW, gX, gY, gZ, y, g0 int32
	var g1, g2, g3, dl, g4, g5, dm, dn, do, dp, dq, aW, ag, g6, g7, g8 int32
	var g9, z, ha, hb, hc, hd, dr, he, hf, ds, dt, du, dv, dw, aX, ah int32
	var hg, hh, hi, hj, A, hk, hl, hm, hn, dx, ho, hp, dy, dz, dA, dB int32
	var dC, dD, hq, hr, J, hs, dE, dF, ht, hu, hv, dG, dH, dI, dJ, Q int32
	var dK, dL, hw, hx, hy, dM, dN, p, q, B, C, D, f, i, g, h int32
	var dO, dP, dQ, dR, dS, dT, dU, aY, aZ, dV, dW, hz, hA, hB, a0, a1 int32
	var dX, dY, dZ, d0, c, d, hC, d1, hD, hE, a2, d2, aq, hF, d3, d4 int32
	var hG, hH, hI, hJ, hK, hL, d5, a3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ef, fL, fV, f5, gf, gq, gA, gQ, g0, ha, hk, hs
	d6 = m.G0
	e = d6 - 256
	m.G0 = e
	d7 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[121])))
	if a4 == 0 {
		goto O
	}
	if a4 != l0 {
		goto P
	}
	a3 = 0
k:
	m.G0 = e + 256
	return a3
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a5 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 + 1
Q:
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[121]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[122]))) = ai
	ar = 0
	if ai != 0 {
		goto R
	}
	c = ar
	d = 1
a:
	hC = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[121])))
	if d1 == 0 {
		goto S
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[122])))
	if c^1|base.B2i32(hE == 0) != 0 {
		aq = d1
		goto T
	}
	a2 = m.G1
	Fn11780(m, a2+24325, d, a2+1262)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[121])))
	if d2 == 0 {
		goto e
	}
	aq = d2
T:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[121]))) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d3 {
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d4
	if d4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
e:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[121])))
	if hL != 0 {
		goto U
	}
	d5 = -1
V:
	a3 = d5
	goto k
P:
	d8 = m.G1
	d9 = m.G6
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+120346)
	a = m.M
	a3 = -1
	goto k
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
W:
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[123]))) = a9
	if a9 == 0 {
		c = ar
		d = 1
		goto a
	}
	ba = m.G1
	bb = m.Env.PyImport_AddModuleRef(m, ba+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[124]))) = bb
	if bb == 0 {
		c = ar
		d = 1
		goto a
	}
	bc = 0
	as = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121])))
	ec = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[123])))
	ed = m.Env.PyObject_SetAttrString(m, eb, as+106005, ec)
	a = m.M
	if !(bc <= ed) {
		c = bc
		d = 1
		goto a
	}
	ee = m.G7
	at = *(*int32)(unsafe.Add(a, uint32(ee)))
	if at&-65536 == 51314688 {
		goto X
	}
	bd = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(at) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(at)>>(uint(bd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au + 24330
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = au + 61814
	be = e + 48
	ef = m.Env.PyOS_snprintf(m, be, int32(200), au+92658, e+bd)
	a = m.M
	bf = 1
	av = 0
	eg = m.Env.PyErr_WarnEx(m, av, be, bf)
	a = m.M
	if eg < av {
		c = av
		d = bf
		goto a
	}
X:
	bg = 0
	eh = m.G1
	bh = m.Env.PyTuple_New(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[125]))) = bh
	if bh == 0 {
		c = bg
		d = 1
		goto a
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyBytes_FromStringAndSize(m, bj+125401, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[126]))) = bk
	if bk == 0 {
		c = bi
		d = 1
		goto a
	}
	bl = 0
	bm = m.G1
	bn = m.Env.PyUnicode_FromStringAndSize(m, bm+125401, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[127]))) = bn
	if bn == 0 {
		c = bl
		d = 1
		goto a
	}
	aw = 0
	j = m.Env.PyBytes_FromStringAndSize(m, aw, int32(2708))
	a = m.M
	if j == aw {
		c = aw
		d = 1
		goto a
	}
	R = j + 16
	bo = 0
	bp = bo
	ax = bo
Y:
	ei = m.G1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+543696+ax))))
	K = bp
	aj = ej | 65280
	E = ax + 1
Z:
	if aj&1 == 0 {
		goto aa
	}
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+543696+E))))
	*(*uint8)(unsafe.Add(a, uint32(R+K))) = uint8(el)
	bq = 1
	al = K + bq
	am = E + bq
ab:
	if 2708 <= uint32(al) {
		goto ac
	}
	if aj&512 == 0 {
		bp = al
		ax = am
		goto Y
	}
	K = al
	aj = int32(uint32(aj) >> 1)
	E = am
	goto Z
ac:
	if am != 1805 {
		goto ad
	}
	aC = 0
	an = aC
	aD = aC
	aE = aC
ae:
	ep = m.G1
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(ep+543184+an))))
	bu = eq & 1023
	bv = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, R+aD, bu, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ao
	if ao == bv {
		ap = ao
		goto l
	}
	if uint32(aE) < 26 {
		ap = ao
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ap = er
l:
	if ap != 0 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	c = 0
	d = 1
	goto a
aa:
	br = E + 2
	em = m.G1
	bs = em + 543696 + E
	bt = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	ay = bt & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bs+1))))
	if bt <= -1 {
		goto ag
	}
	az = br
	ak = S
	aA = ay
n:
	aB = ak + 3
	if aB == 0 {
		goto ah
	}
	base.MemoryCopy(m, R+K, R+(K-(aA+ak))+-3, aB)
ah:
	al = aB + K
	am = az
	goto ab
ag:
	if !(base.I32_extend8_s(S) < 0) {
		az = br
		ak = S & 31
		aA = S<<2&384 + ay
		goto n
	}
	en = m.G1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+543696+E+2))))
	az = E + 3
	ak = eo
	aA = S<<7&16256 + ay
	goto n
o:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = dZ
	d = d0
	goto a
ad:
	hz = m.G1
	hA = m.G6
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+90949)
	a = m.M
	a0 = 1
	a1 = 0
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dX {
		c = a1
		d = a0
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dY
	if dY != 0 {
		c = a1
		d = a0
		goto a
	}
	dZ = a1
	d0 = a0
	goto o
ai:
	et = m.G1
	r = R + by
	bA = m.Env.PyBytes_FromStringAndSize(m, r, int32(242))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[128]))) = bA
	if bA == 0 {
		goto f
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, r+242, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[129]))) = bB
	if bB == 0 {
		goto f
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, r+325, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[130]))) = bC
	if bC == 0 {
		goto f
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, r+361, int32(111))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[131]))) = bD
	if bD == 0 {
		goto f
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, r+472, int32(188))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[132]))) = bE
	if bE == 0 {
		goto f
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, r+660, int32(90))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[133]))) = bF
	if bF == 0 {
		goto f
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, r+750, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[134]))) = bG
	if bG == 0 {
		goto f
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, r+752, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[135]))) = bH
	if bH == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aF = 152
aj:
	bK = 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+1002644+aF)))
	eD = m.Env.PyObject_Hash(m, eC)
	a = m.M
	if eD == -1 {
		goto ak
	}
	bL = aF + 4
	if bL == 684 {
		goto al
	}
	aF = bL
	goto aj
af:
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es+1002644+an+152))) = ap
	by = aD + bu
	bz = aE + 1
	if bz != 125 {
		an = an + 4
		aD = by
		aE = bz
		goto ae
	}
	goto ai
f:
	aY = 1
	aZ = 0
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		c = aZ
		d = aY
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW == 0 {
		dZ = aZ
		d0 = aY
		goto o
	}
	c = aZ
	d = aY
	goto a
al:
	aG = 0
	eE = m.G1
	bM = m.Env.PyLong_FromLong(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[136]))) = bM
	if bM == aG {
		c = aG
		d = bK
		goto a
	}
	eF = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	bN = 1
	T = m.Env.PyTuple_Pack(m, bN, e)
	a = m.M
	if T == 0 {
		goto am
	}
	bO = m.G1
	bP = Fn11769(m, 0, bO+866448, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[137]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		aH = bP
		goto an
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[137])))
	aH = eH
an:
	if aH != 0 {
		bS = aH
		goto q
	}
am:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto ap
	}
	c = bN
	d = 1
	goto a
ak:
	c = 0
	d = bK
	goto a
q:
	bT = m.G1
	bU = 0
	bV = Fn11769(m, bS, bT+866536, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[138]))) = bV
	if bV == bU {
		goto aq
	}
	bW = m.G1
	bX = 0
	bY = Fn11769(m, bX, bW+866556, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[139]))) = bY
	if bY != 0 {
		goto ar
	}
aq:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto c
	}
ar:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM != 0 {
		goto c
	}
	bZ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	eN = m.G1
	U = m.Env.PyUnicode_FromStringAndSize(m, eN+114226, int32(9))
	a = m.M
	if U == 0 {
		goto h
	}
	V = m.Env.PyObject_GetItem(m, bZ, U)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if V == 0 {
		goto h
	}
	b2 = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if b2 == -1 {
		goto h
	}
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[140]))) = b2
as:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto c
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[141])))
	if eT == 0 {
		goto at
	}
	aI = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[142])))
	eW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[143])))
	eX = m.Env.PyObject_SetAttr(m, eU, eV, eW)
	a = m.M
	if eX < 0 {
		goto c
	}
at:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		goto c
	}
	eY = m.G1
	eZ = m.Env.PyDict_GetItemString(m, aJ, eY+24330)
	a = m.M
	if eZ != 0 {
		goto au
	}
	b6 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[121])))
	e1 = m.Env.PyDict_SetItemString(m, aJ, b6+24330, e0)
	a = m.M
	if e1 < 0 {
		goto c
	}
au:
	k = m.G1
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144]))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145]))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147]))) = k + 1003292
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148]))) = k + 1003236
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))) = k + 1003216
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e2
	b7 = 1
	b8 = m.Env.PyTuple_FromArray(m, e+48, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151]))) = b8
	if b8 != 0 {
		goto av
	}
	c = b7
	d = 1
	goto a
ap:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[137])))
	bS = eK
	goto q
c:
	dU = 1
	c = dU
	d = dU
	goto a
h:
	b5 = 1
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[140]))) = b5
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto as
	}
	c = b5
	d = 1
	goto a
av:
	e3 = Fn11770(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn11771(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn11772(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn11773(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn11774(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	n = 1
	aL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[122])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[152])))
	fa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	fb = m.Env.PyDict_SetItem(m, e8, e9, fa)
	a = m.M
	if !(0 <= fb) {
		c = n
		d = 5
		goto a
	}
	aM = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[154])))
	fe = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[155])))
	F = Fn11775(m, fd, e+48, fe)
	a = m.M
	if F == 0 {
		c = n
		d = 7
		goto a
	}
	b9 = 7
	ff = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[153])))
	L = Fn11776(m, F, ca)
	a = m.M
	if L == 0 {
		p = b9
		q = F
		goto d
	}
	cb = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[122])))
	fi = m.Env.PyDict_SetItem(m, fh, ca, L)
	a = m.M
	if fi < cb {
		f = b9
		i = F
		g = cb
		h = L
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto u
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	aN = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[154])))
	fl = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[155])))
	G = Fn11775(m, fk, e+48, fl)
	a = m.M
	if G != 0 {
		goto aw
	}
	c = n
	d = 8
	goto a
b:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if h == 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		c = n
		d = f
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dS {
		c = n
		d = f
		goto a
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	if dT != 0 {
		c = n
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = n
	d = f
	goto a
g:
	f = B
	i = C
	g = 0
	h = D
	goto b
d:
	B = p
	C = q
	D = 0
	goto g
aw:
	cg = 8
	fm = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[156])))
	N = Fn11776(m, G, ch)
	a = m.M
	if N == 0 {
		p = cg
		q = G
		goto d
	}
	ci = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[122])))
	fp = m.Env.PyDict_SetItem(m, fo, ch, N)
	a = m.M
	if fp < ci {
		f = cg
		i = G
		g = ci
		h = N
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	aO = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[154])))
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[155])))
	H = Fn11775(m, fr, e+48, fs)
	a = m.M
	if H == 0 {
		c = n
		d = 9
		goto a
	}
	cn = 9
	ft = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[157])))
	O = Fn11776(m, H, co)
	a = m.M
	if O == 0 {
		p = cn
		q = H
		goto d
	}
	cp = 0
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[122])))
	fw = m.Env.PyDict_SetItem(m, fv, co, O)
	a = m.M
	if fw < cp {
		f = cn
		i = H
		g = cp
		h = O
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	aP = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	fz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[155])))
	I = Fn11775(m, fy, e+48, fz)
	a = m.M
	if I == 0 {
		c = n
		d = 10
		goto a
	}
	cu = 10
	fA = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[158])))
	P = Fn11776(m, I, cv)
	a = m.M
	if P == 0 {
		p = cu
		q = I
		goto d
	}
	cw = 0
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[122])))
	fD = m.Env.PyDict_SetItem(m, fC, cv, P)
	a = m.M
	if fD < cw {
		f = cu
		i = I
		g = cw
		h = P
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto A
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cz {
		goto B
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cA
	if cA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aQ = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[150])))
	fF = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[159])))
	fG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[160])))
	b = Fn11777(m, fE, fF, fG)
	a = m.M
	if b == 0 {
		c = n
		d = 13
		goto a
	}
	cB = 29
	aR = 0
	W = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
	fI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[159])))
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[122])))
	fK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[162])))
	s = Fn11778(m, W+866288, aR, fH, fI, fJ, fK)
	a = m.M
	if s == aR {
		B = cB
		C = b
		D = aR
		goto g
	}
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fN = m.G9
	fO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[163])))
	if fM != fN {
		goto ax
	}
	fP = m.Env.PyDict_SetItem(m, b, cC, s)
	a = m.M
	cD = fP
ay:
	cE = 0
	if cE <= cD {
		goto az
	}
	f = cB
	i = b
	g = cE
	h = s
	goto b
ax:
	fQ = m.Env.PyObject_SetItem(m, b, cC, s)
	a = m.M
	cD = fQ
	goto ay
az:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cH = 42
	aS = 0
	X = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[164])))
	fS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[159])))
	fT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	fU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[165])))
	t = Fn11778(m, X+866304, aS, fR, fS, fT, fU)
	a = m.M
	if t == aS {
		B = cH
		C = b
		D = aS
		goto g
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[166])))
	if fW != fX {
		goto aA
	}
	fZ = m.Env.PyDict_SetItem(m, b, cI, t)
	a = m.M
	cJ = fZ
aB:
	cK = 0
	if cK <= cJ {
		goto aC
	}
	f = cH
	i = b
	g = cK
	h = t
	goto b
aA:
	f0 = m.Env.PyObject_SetItem(m, b, cI, t)
	a = m.M
	cJ = f0
	goto aB
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cN = 56
	Y = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[167])))
	f2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[122])))
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[168])))
	u = Fn11778(m, Y+866320, 8, f1, f2, f3, f4)
	a = m.M
	if u == 0 {
		p = cN
		q = b
		goto d
	}
	f5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = m.G9
	f8 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[169])))
	if f6 != f7 {
		goto aD
	}
	f9 = m.Env.PyDict_SetItem(m, b, cO, u)
	a = m.M
	cP = f9
aE:
	cQ = 0
	if cP < cQ {
		f = cN
		i = b
		g = cQ
		h = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cT = 72
	Z = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[170])))
	gc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
	gd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	ge = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[171])))
	v = Fn11778(m, Z+866336, 8, gb, gc, gd, ge)
	a = m.M
	if v == 0 {
		p = cT
		q = b
		goto d
	}
	gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gh = m.G9
	gi = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[172])))
	if gg != gh {
		goto aF
	}
	gj = m.Env.PyDict_SetItem(m, b, cU, v)
	a = m.M
	cV = gj
aG:
	cW = 0
	if cV < cW {
		f = cT
		i = b
		g = cW
		h = v
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cZ = 86
	aa = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	gm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[159])))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[122])))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	w = Fn11778(m, aa+866352, 8, gl, gm, gn, gp)
	a = m.M
	if w == 0 {
		p = cZ
		q = b
		goto d
	}
	gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gs = m.G9
	gt = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[175])))
	if gr != gs {
		goto aH
	}
	gu = m.Env.PyDict_SetItem(m, b, c0, w)
	a = m.M
	c1 = gu
aI:
	c2 = 0
	if c1 < c2 {
		f = cZ
		i = b
		g = c2
		h = w
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	c5 = 206
	aT = 0
	ab = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	gx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[159])))
	gy = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122])))
	gz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	x = Fn11778(m, ab+866368, aT, gw, gx, gy, gz)
	a = m.M
	if x == aT {
		B = c5
		C = b
		D = aT
		goto g
	}
	gA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gC = m.G9
	gD = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[178])))
	if gB != gC {
		goto aJ
	}
	gE = m.Env.PyDict_SetItem(m, b, c6, x)
	a = m.M
	c7 = gE
aK:
	c8 = 0
	if c8 <= c7 {
		goto aL
	}
	f = c5
	i = b
	g = c8
	h = x
	goto b
aD:
	ga = m.Env.PyObject_SetItem(m, b, cO, u)
	a = m.M
	cP = ga
	goto aE
aF:
	gk = m.Env.PyObject_SetItem(m, b, cU, v)
	a = m.M
	cV = gk
	goto aG
aH:
	gv = m.Env.PyObject_SetItem(m, b, c0, w)
	a = m.M
	c1 = gv
	goto aI
aJ:
	gF = m.Env.PyObject_SetItem(m, b, c6, x)
	a = m.M
	c7 = gF
	goto aK
aL:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	ac = 244
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		p = ac
		q = b
		goto d
	}
	db = 0
	dc = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[179])))
	gH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[180])))
	gI = m.Env.PyDict_SetItem(m, l, gG, gH)
	a = m.M
	if gI < db {
		f = ac
		i = b
		g = db
		h = l
		goto b
	}
	dd = 0
	de = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[181])))
	gK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[182])))
	gL = m.Env.PyDict_SetItem(m, l, gJ, gK)
	a = m.M
	if gL < dd {
		f = ac
		i = b
		g = dd
		h = l
		goto b
	}
	aU = 0
	ad = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[183])))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[159])))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	o = Fn11778(m, ad+866384, aU, gM, gN, gO, gP)
	a = m.M
	if o == aU {
		f = ac
		i = b
		g = aU
		h = l
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	if ae == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G9
	gT = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[185])))
	if gR != gS {
		goto aM
	}
	gU = m.Env.PyDict_SetItem(m, b, df, o)
	a = m.M
	dg = gU
aN:
	dh = 0
	if dh <= dg {
		goto aO
	}
	f = ac
	i = b
	g = o
	h = dh
	goto b
aM:
	gV = m.Env.PyObject_SetItem(m, b, df, o)
	a = m.M
	dg = gV
	goto aN
aO:
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dk = 248
	aV = 0
	af = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[186])))
	gX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[159])))
	gY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[122])))
	gZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[187])))
	y = Fn11778(m, af+866400, aV, gW, gX, gY, gZ)
	a = m.M
	if y == aV {
		B = dk
		C = b
		D = aV
		goto g
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = m.G9
	g3 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[188])))
	if g1 != g2 {
		goto aP
	}
	g4 = m.Env.PyDict_SetItem(m, b, dl, y)
	a = m.M
	dm = g4
aQ:
	dn = 0
	if dm < dn {
		f = dk
		i = b
		g = y
		h = dn
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	dq = 255
	aW = 0
	ag = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[122])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[190])))
	z = Fn11778(m, ag+866416, aW, g6, g7, g8, g9)
	a = m.M
	if z == aW {
		B = dq
		C = b
		D = aW
		goto g
	}
	ha = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hc = m.G9
	hd = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[191])))
	if hb != hc {
		goto aR
	}
	he = m.Env.PyDict_SetItem(m, b, dr, z)
	a = m.M
	ds = he
aS:
	dt = 0
	if ds < dt {
		f = dq
		i = b
		g = z
		h = dt
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto K
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	dw = 309
	aX = 0
	ah = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[192])))
	hh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[159])))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[193])))
	A = Fn11778(m, ah+866432, aX, hg, hh, hi, hj)
	a = m.M
	if A == aX {
		B = dw
		C = b
		D = aX
		goto g
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = m.G9
	hn = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[194])))
	if hl != hm {
		goto aT
	}
	ho = m.Env.PyDict_SetItem(m, b, dx, A)
	a = m.M
	dy = ho
aU:
	dz = 0
	if dy < dz {
		f = dw
		i = b
		g = A
		h = dz
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	dC = 13
	dD = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[150])))
	hr = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[125])))
	J = Fn11779(m, hq, hr, b)
	a = m.M
	if J == 0 {
		p = dC
		q = b
		goto d
	}
	hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dE = 0
	dF = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[122])))
	hu = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[150])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, J)
	a = m.M
	if hv < dE {
		f = dC
		i = b
		g = J
		h = dE
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dG {
		goto M
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dH
	if dH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	dK = 0
	dL = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[122])))
	hx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[195])))
	hy = m.Env.PyDict_SetItem(m, hw, hx, Q)
	a = m.M
	if dK <= hy {
		goto aV
	}
	B = 1
	C = Q
	D = dK
	goto g
aP:
	g5 = m.Env.PyObject_SetItem(m, b, dl, y)
	a = m.M
	dm = g5
	goto aQ
aR:
	hf = m.Env.PyObject_SetItem(m, b, dr, z)
	a = m.M
	ds = hf
	goto aS
aT:
	hp = m.Env.PyObject_SetItem(m, b, dx, A)
	a = m.M
	dy = hp
	goto aU
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
S:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG != 0 {
		goto e
	}
	hH = m.G1
	hI = m.G3
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+24325)
	a = m.M
	goto e
U:
	d5 = 0
	goto V
}
func Fn14350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, eJ, b, c, eK, eL, bf, eM, eN, eO, eP, x, bg, eQ, eR, eS int32
	var bh, bi, eT, eU, s, bj, bk, bl, L, eV, bm, bn, A, eW, bo, bp int32
	var bq, d, eX, br, bs, B, bt, bu, bv, ai, eY, bw, C, eZ, aj, aJ int32
	var bx, by, bz, bA, N, W, bB, bC, bD, X, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, e0, aK, D, e1, bO, aL, bP, aM, bQ, e2, h, i int32
	var j, bR, bS, e3, aN, e4, Y, bT, bU, e5, e6, e7, bV, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, bW, e8, e9, bX, bY, fa, fb, y, fc, fd int32
	var bZ, fe, ff, fg, fh, q, b0, fi, aX, fj, b1, fk, fl, b2, fm, fn int32
	var fo, fp, b3, Z, b4, b5, fq, fr, ak, al, b6, b7, b8, b9, O, aa int32
	var ca, cb, t, cc, cd, ce, cf, cg, ch, z, fs, ci, cj, E, ft, ck int32
	var cl, fu, fv, cm, u, fw, cn, co, F, cp, cq, cr, am, fx, G, cs int32
	var fy, an, aY, ct, cu, cv, cw, ab, P, cx, cy, cz, o, cA, cB, cC int32
	var cD, cE, cF, cG, fz, aZ, H, fA, cH, a0, cI, a1, cJ, fB, ac, ad int32
	var ae, fC, cK, fD, cL, fE, cM, cN, ao, fF, cO, af, fG, fH, cP, fI int32
	var fJ, cQ, cR, ap, cS, cT, fK, fL, fM, fN, a2, Q, v, aq, r, a3 int32
	var I, J, R, cU, ar, cV, cW, cX, cY, cZ, c0, c1, fO, c2, fP, c3 int32
	var fQ, c4, fR, fS, fT, c5, fU, fV, fW, fX, S, c6, c7, c8, c9, da int32
	var as, db, dc, dd, de, df, dg, fY, dh, fZ, di, f0, dj, f1, f2, f3 int32
	var dk, dl, f4, f5, dm, f6, f7, f8, f9, T, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, a4, ag, a5, K, a6 int32
	var a7, a8, a9, dE, dF, ga, gb, gc, ah, w, dG, dH, dI, dJ, gd, ge int32
	var gf, gg, gh, ba, dK, dL, gi, gj, gk, gl, bb, k, l, g, e, f int32
	var at, dM, dN, au, dO, dP, dQ, dR, av, dS, dT, dU, gm, gn, gp, U int32
	var gq, dV, gr, gs, gt, dW, gu, gv, gw, gx, p, dX, dY, dZ, d0, gy int32
	var gz, gA, gB, gC, bc, d1, d2, gD, gE, gF, gG, bd, d3, aw, d4, d5 int32
	var d6, d7, ax, d8, d9, ay, ea, eb, ec, az, ed, ee, ef, aA, eg, eh int32
	var ei, aB, ej, ek, el, em, en, eo, ep, gH, aC, gI, gJ, gK, gL, aD int32
	var eq, er, es, et, eu, n, aE, ev, ew, aF, ex, ey, aG, ez, eA, gM int32
	var eB, eC, eD, gN, be, gO, eE, eF, aH, eG, eH, gP, eI int32
	var aI int64
	_, _ = eS, fg
	V = 0
	eJ = m.G0
	b = eJ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eK {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		eI = V
	}
aD:
	m.G0 = b + 48
	return eI
L:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eI = gP
	goto aD
M:
	gO = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(gO)+40))
	if eE == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	if eF == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eF
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = be
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eG {
		goto g
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eH
	if eH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto L
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	goto L
c:
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		goto d
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = eD + 1
	goto d
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ev {
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ew
	if ew != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
h:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aF == 0 {
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto i
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aG == 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ez {
		goto j
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eA
	if eA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gM == 0 {
		goto d
	}
	Fn14333(m, 0)
	a = m.M
	eB = m.G1
	Fn14065(m, eB+39452, n, eB+2827)
	a = m.M
	goto d
O:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	goto c
aE:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14020(m, gH)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	gI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn14020(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14020(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	Fn14346(m, l1, a4, a6, a9)
	a = m.M
	Fn14020(m, a7)
	a = m.M
	Fn14020(m, a5)
	a = m.M
	Fn14020(m, a8)
	a = m.M
	if K == aC {
		goto c
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[196])))
	aD = Fn14102(m, K, gL, 0)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	if aD != 0 {
		goto aF
	}
	n = 108
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	dU = m.G1
	Fn14065(m, dU+39415, 108, dU+2827)
	a = m.M
	Fn14334(m, l1, b+32, b+40, b+36)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gp
	U = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if U == 0 {
		goto o
	}
	gq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gq)+64))
	if dV != 0 {
		goto aG
	}
	gr = m.Env.PyObject_Call(m, g, U, int32(0))
	a = m.M
	p = gr
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto R
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto S
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d0
	if d0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if p == 0 {
		goto o
	}
	gy = m.G31
	if p == gy {
		goto T
	}
	gz = m.G30
	if p == gz {
		goto T
	}
	gA = m.G5
	if p != gA {
		goto aH
	}
T:
	gB = m.G31
	bc = base.B2i32(p == gB)
aI:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if bc < 0 {
		goto o
	}
	if bc != 0 {
		goto aJ
	}
	gD = m.Env.PyThreadState_Get(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn14093(m, gD, gE, gF, gG)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
o:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = l
	if aw == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ax = 108
	if f == 0 {
		n = ax
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d8 {
		n = ax
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d9
	if d9 != 0 {
		n = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = ax
	goto b
V:
	Fn14020(m, dE)
	a = m.M
	Fn14020(m, dC)
	a = m.M
	Fn14020(m, dD)
	a = m.M
	dF = m.G1
	Fn14065(m, dF+39415, 109, dF+2827)
	a = m.M
	Fn14334(m, l1, b+36, b+40, b+32)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gc
	ah = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if ah == 0 {
		goto r
	}
	w = Fn14102(m, ag, ah, 0)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		goto X
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dJ
	if dJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if w == 0 {
		goto r
	}
	gd = m.G31
	if w == gd {
		goto Y
	}
	ge = m.G30
	if w == ge {
		goto Y
	}
	gf = m.G5
	if w != gf {
		goto aK
	}
Y:
	gg = m.G31
	ba = base.B2i32(w == gg)
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto Z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dL
	if dL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	if ba < 0 {
		goto r
	}
	if ba != 0 {
		goto aE
	}
	gi = m.Env.PyThreadState_Get(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14093(m, gi, gj, gk, gl)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
r:
	Fn14346(m, l1, a4, a6, a9)
	a = m.M
	k = 0
	l = a5
	g = K
	e = a7
	f = a8
	goto a
aa:
	dB = 0
	dC = dB
	dD = ds
	a4 = dt
	ag = du
	a5 = dv
	K = dw
	a6 = dx
	a7 = dy
	a8 = dz
	a9 = dA
	dE = dB
	goto V
s:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dr
	ds = dr
	dt = ac
	du = u
	dv = h
	dw = d
	dx = ad
	dy = i
	dz = j
	dA = ae
	goto aa
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fY
	goto d
t:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto ab
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	if T != 0 {
		goto aM
	}
	n = 108
	goto b
aN:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+19531)
	a = m.M
	if f5 != 0 {
		goto ac
	}
	dm = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, r, di, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		T = dm
		goto t
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto ac
	}
	f7 = m.G1
	f8 = m.G12
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+56327)
	a = m.M
ac:
	T = 0
	goto t
u:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = z
	l = h
	g = d
	e = i
	f = j
	goto a
aO:
	f2 = m.G4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m.Env.PyErr_SetObject(m, f3, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto u
v:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a3
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	if ar == cV {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	if v == c2 {
		goto f
	}
	fP = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[196])))
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if c4 != 0 {
		goto aP
	}
	fR = m.Env.PyObject_Call(m, v, c3, int32(0))
	a = m.M
	S = fR
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if S != 0 {
		goto aQ
	}
	k = 0
	l = aq
	g = r
	e = I
	f = J
	goto a
af:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	if fd != 0 {
		goto aR
	}
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ + 93366
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, bZ+77819, b+16)
	a = m.M
	k = 0
	l = h
	g = d
	e = i
	f = j
	goto a
aS:
	fa = m.G4
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetObject(m, fb, bn)
	a = m.M
	n = L
	goto b
z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		n = L
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		n = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = L
	goto b
aT:
	e8 = m.G4
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetObject(m, e9, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
aC:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aI
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aI
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aI
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aI
	if l2 != 0 {
		goto aU
	}
	ds = 0
	dt = aT
	du = aU
	dv = aS
	dw = aQ
	dx = aW
	dy = aP
	dz = aR
	dA = aV
	goto aa
aB:
	eL = m.G5
	if l2 == eL {
		goto aV
	}
	bf = 107
	if l2 == 0 {
		n = bf
		goto b
	}
	eM = m.G1
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+34698)
	a = m.M
	n = bf
	goto b
aV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	if x == 0 {
		bg = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bg + 67342
		eQ = m.G15
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
		eS = m.Env.PyErr_Format(m, eR, bg+77819, b)
		a = m.M
		n = 108
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
aW:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	s = m.Env.PyObject_VectorcallMethod(m, eU, b+20, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto ag
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	L = 108
	if s == bl {
		n = L
		goto b
	}
	eV = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[198])))
	A = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if A == 0 {
		goto aS
	}
	eW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(eW)+136))
	if bo != 0 {
		goto aX
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		d = A
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bp + 1
	d = A
ah:
	eX = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[199])))
	B = m.Env.X_PyType_Lookup(m, br, bs)
	a = m.M
	if B == 0 {
		goto aT
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+136))
	if bu != 0 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bv + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	bw = bt
	C = B
a0:
	eZ = m.G43
	if bw == eZ {
		goto a1
	}
	N = 0
	W = C
	bB = b + 24
	bC = -2147483648
a2:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	X = Fn14063(m, W, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if N == bD {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto ai
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI
	if X == bI {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto aj
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto ak
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bN = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aK = e0
a3:
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if D == 0 {
		goto a4
	}
	e1 = m.G5
	if D != e1 {
		goto a5
	}
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bO != 0 {
		aK = bO
		goto a3
	}
	aL = 0
	h = aL
	i = aL
	j = aL
a6:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[200])))
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[201])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aN, e4)
	a = m.M
	if Y == bR {
		goto a7
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	y = Y
	goto af
aX:
	bq = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, A, s, bm)
	a = m.M
	if bq == 0 {
		n = L
		goto b
	}
	d = bq
	goto ah
aY:
	ai = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, B, s, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	if ai == 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bw = eY
	C = ai
	goto a0
a1:
	aj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
a9:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto al
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	N = aJ
	W = aj
	bB = b + 20
	bC = 1
	goto a2
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bP + 1
bb:
	aM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bQ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bQ + 1
bc:
	e2 = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	h = D
	i = aM
	j = e2
	goto a6
a7:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto am
	}
	e5 = m.G11
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, bU, e6)
	a = m.M
	if e7 != 0 {
		goto bd
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	k = bV
	l = h
	g = d
	e = i
	f = j
	goto a
am:
	aO = Fn14068(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO != 0 {
		y = aO
		goto af
	}
	k = 0
	l = h
	g = d
	e = i
	f = j
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		a2 = l2
		Q = aT
		v = aU
		aq = aS
		r = aQ
		a3 = aW
		I = aP
		J = aR
		R = aV
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	a2 = l2
	Q = aT
	v = aU
	aq = aS
	r = aQ
	a3 = aW
	I = aP
	J = aR
	R = aV
	goto v
aR:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = m.Env.PyDict_Copy(m, fh)
	a = m.M
	if q == 0 {
		k = 0
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)+64))
	if b1 == 0 {
		goto be
	}
	fk = m.G1
	fl = m.Env.Py_EnterRecursiveCall(m, fk+19531)
	a = m.M
	if fl != 0 {
		k = q
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, aX, b0, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		Z = b2
		goto an
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm != 0 {
		k = q
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	fn = m.G1
	fo = m.G12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+56327)
	a = m.M
	k = q
	l = h
	g = d
	e = i
	f = j
	goto a
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto ao
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fr = m.G43
	if fq == fr {
		goto bf
	}
	O = 0
	aa = y
	ca = bN
	cb = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	t = Fn14063(m, aa, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if O == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto B
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		goto ap
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf
	if cf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cg {
		goto aq
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch
	if ch != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	if t == z {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[198])))
	E = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if E == 0 {
		goto bh
	}
	ft = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ft)+136))
	if ck != 0 {
		goto bi
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		u = E
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cl + 1
	u = E
ar:
	fw = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[199])))
	F = m.Env.X_PyType_Lookup(m, cn, co)
	a = m.M
	if F == 0 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+136))
	if cq != 0 {
		goto bj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cr + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	G = F
	cs = cp
bl:
	fy = m.G43
	if cs == fy {
		goto bm
	}
	ab = G
	P = 0
	cx = bN
	cy = -2147483648
bn:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	o = Fn14063(m, ab, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if P == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto as
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	if o == cE {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto at
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aZ = fz
bo:
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if H == 0 {
		goto bp
	}
	fA = m.G5
	if H != fA {
		goto bq
	}
bp:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cH != 0 {
		aZ = cH
		goto bo
	}
	a0 = 0
	ac = a0
	ad = a0
	ae = a0
br:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fC = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[202])))
	if cK != fD {
		goto bs
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cL + 1
bt:
	fE = m.G5
	cM = Fn14081(m, o, fE, b+44)
	a = m.M
	if cM != 1 {
		cR = cM
		ap = o
		goto au
	}
	be = o
	goto M
be:
	b3 = m.Env.PyObject_Call(m, aX, b0, q)
	a = m.M
	if b3 == 0 {
		k = q
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	Z = b3
	goto an
bf:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b6 + 1
bu:
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b7 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto av
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	O = ak
	aa = al
	ca = b + 20
	cb = 2
	goto bg
bi:
	cm = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, E, t, ci)
	a = m.M
	if cm == 0 {
		k = z
		l = h
		g = d
		e = i
		f = j
		goto a
	}
	u = cm
	goto ar
bh:
	fu = m.G4
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetObject(m, fv, cj)
	a = m.M
	k = z
	l = h
	g = d
	e = i
	f = j
	goto a
bj:
	am = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, F, t, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	if am == 0 {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	G = am
	cs = fx
	goto bl
bm:
	an = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct + 1
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cu {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cu + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	ab = an
	P = aY
	cx = b + 20
	cy = 1
	goto bn
bq:
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cI + 1
by:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cJ + 1
bz:
	fB = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ac = a1
	ad = H
	ae = fB
	goto br
au:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto ax
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	if cR == 0 {
		goto bA
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = fL
	dD = fK
	a4 = ac
	ag = u
	a5 = h
	K = d
	a6 = ad
	a7 = i
	a8 = j
	a9 = ae
	dE = fM
	goto V
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(cK)+108))
	if cN == 0 {
		goto bB
	}
	ao = m.T0[cN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ao == 0 {
		goto s
	}
	fF = m.Env.PyIter_Check(m, ao)
	a = m.M
	if fF != 0 {
		af = ao
		goto ay
	}
	Fn14351(m, ao)
	a = m.M
	goto s
ay:
	fG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	cP = m.T0[fH].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	if cP != 0 {
		be = af
		goto M
	}
	fI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fJ = Fn14097(m, fI, b+44)
	a = m.M
	if fJ != 0 {
		goto bC
	}
	cQ = 0
bD:
	cR = cQ
	ap = af
	goto au
bB:
	cO = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if cO == 0 {
		goto s
	}
	af = cO
	goto ay
bC:
	cQ = -1
	goto bD
bA:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = fN
	Q = ac
	v = u
	aq = h
	r = d
	a3 = ad
	I = i
	J = j
	R = ae
	goto v
f:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	if as == 0 {
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto E
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto F
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dg
	if dg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dh
	if r == dh {
		goto e
	}
	fZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[196])))
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if dj != 0 {
		goto aN
	}
	f1 = m.Env.PyObject_Call(m, r, di, int32(0))
	a = m.M
	T = f1
	goto t
aP:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+19531)
	a = m.M
	if fT != 0 {
		goto az
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, v, c3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		S = c5
		goto ad
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto az
	}
	fV = m.G1
	fW = m.G12
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+56327)
	a = m.M
az:
	S = 0
	goto ad
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c8 {
		goto f
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c9
	if c9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
aM:
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
aK:
	gh = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ba = gh
	goto aL
aJ:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay == 0 {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az == ec {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == ef {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = l
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	if aB == ej {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if e == 0 {
		goto K
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if f == 0 {
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto c
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep == 0 {
		eu = f
		goto O
	}
	goto c
aG:
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+19531)
	a = m.M
	if gt != 0 {
		goto aA
	}
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		p = dW
		goto Q
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		goto aA
	}
	gv = m.G1
	gw = m.G12
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+56327)
	a = m.M
aA:
	p = 0
	goto Q
aH:
	gC = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bc = gC
	goto aI
aF:
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto c
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto c
	}
	eu = aD
	goto O
}
