//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p40"
	"unsafe"
)

func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 44122
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK + 30434
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, aK+123345, c)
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
	Fn388(m, fd+44103, 862, fd+2422)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by + 44122
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = by + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by + 30434
	hE = m.G10
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, by+123345, c+32)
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
	Fn388(m, eG+44103, t, eG+2422)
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
	fm = Fn524(m, l3, b1, c+56, bG, c+72, l2, aJ, fl+44122, bG)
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
	fh = Fn524(m, l3, b1, c+56, bD, c+72, l2, aJ, fg+44122, bD)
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
	Fn388(m, eW+44103, bv, eW+2422)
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
	Fn388(m, eB+44103, bX, eB+2422)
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
	cy = Fn392(m, Z, H)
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
	cA = Fn573(m, Z, H)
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
	cQ = Fn573(m, D, J)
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
	Fn388(m, eq+44103, ai, eq+2422)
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
	eg = Fn559(m, e, f)
	a = m.M
	if aR <= eg {
		goto ba
	}
	ag = 904
	ah = aR
	goto g
bb:
	dz = 0
	aa = Fn394(m, F, L, dz)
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
	c2 = Fn573(m, E, K)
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
	dg = Fn392(m, e, f)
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
	g = Fn590(m, r, ab, dI)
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
	ac = Fn394(m, G, N, dU)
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
	i = Fn590(m, s, ad, d1)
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
	d6 = Fn392(m, g, i)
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
	d8 = Fn573(m, g, i)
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
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dt, iw, b, cj, bU, du, ck, dv, cl, dw, cm, dx, cn, dy, co, dz int32
	var cp, ix, iy, cq, dA, cr, dB, cs, dC, ct, dD, cu, dE, bV, iz, iA int32
	var iB, cv, iC, iD, dF, cw, dG, cx, iE, dH, dI, cy, ag, ah, iF, iG int32
	var iH, iI, dJ, c, dK, dL, R, v, iJ, iK, iL, dM, iM, iN, A, iO int32
	var iP, dN, dO, ai, dP, L, iQ, cz, cA, bW, dQ, N, dR, dS, dT, aj int32
	var g, dU, dV, dW, iR, cB, iS, a4, dX, dY, iT, iU, iV, dZ, z, d0 int32
	var q, cC, d1, iW, iX, ak, cD, d2, d3, d4, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, d5, d6, d7, i6, al, d8, d9, ea, eb, ec, am, ed, ee, i7 int32
	var i8, cE, cF, ef, eg, eh, ei, ej, an, a5, ek, e, el, em, en, eo int32
	var ep, eq, er, f, cG, ao, i9, ja, es, et, S, eu, ev, jb, jc, jd int32
	var ap, cH, ew, bX, ex, ey, ez, eA, eB, je, cI, jf, a6, eC, eD, jg int32
	var jh, ji, eE, w, cJ, eF, aq, eG, ar, eH, jj, jk, jl, a7, eI, eJ int32
	var eK, eL, jm, jn, cK, cL, eM, eN, eO, eP, as, a8, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, d, jo, e1, e2, jp, jq, jr, e3, js int32
	var e4, cM, jt, ju, e5, e6, e7, jv, cN, jw, a9, e8, e9, jx, jy, jz int32
	var fa, t, fb, jA, jB, at, cO, fc, fd, fe, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, ff, fg, jK, au, T, av, cP, fh, fi, fj, jL, jM, aw, cQ int32
	var fk, fl, fm, jN, jO, jP, jQ, jR, jS, jT, jU, fn, fo, jV, ax, fp int32
	var ay, jW, jX, cR, cS, fq, fr, fs, ft, ba, fu, az, fv, i, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, jY, jZ, fF, fG, bY, fH, j0, fI, cT int32
	var fJ, fK, bb, j1, j2, j3, j4, cU, fL, fM, fN, j5, j6, j7, bZ, fO int32
	var cV, fP, fQ, cW, fR, bc, bd, fS, fT, u, fU, fV, j8, cX, O, be int32
	var fW, j9, ka, fX, fY, fZ, f0, f1, x, h, f2, kb, cY, kc, bf, f3 int32
	var f4, kd, ke, kf, f5, B, kg, kh, cZ, c0, f6, f7, f8, f9, aA, bg int32
	var ga, gb, ki, kj, c1, gc, gd, ge, gf, gg, gh, gi, kk, kl, aB, c2 int32
	var gj, gk, gl, km, kn, ko, kp, kq, kr, ks, kt, gm, gn, ku, aC, c3 int32
	var gp, gq, gr, gs, gt, gu, kv, gv, gw, kw, kx, ky, c4, U, gx, gy int32
	var gz, aD, aE, gA, gB, kz, kA, V, gC, gD, kB, kC, aF, gE, gF, gG int32
	var gH, gI, gJ, gK, kD, kE, gL, c5, kF, gM, gN, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, r, gO, gP, kR, kS, gQ, c6, kT, gR, gS int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, gT, gU, k2, gV, gW, k3, P, gX int32
	var gY, gZ, y, g0, g1, g2, k4, k5, k6, s, g3, g4, g5, k7, k8, aG int32
	var c7, g6, g7, g8, k9, la, lb, lc, ld, le, lf, lg, g9, ha, lh, aH int32
	var aI, hb, hc, hd, li, lj, aJ, c8, he, hf, hg, lk, ll, lm, ln, lo int32
	var lp, lq, lr, hh, hi, ls, aK, c9, C, D, b0, hj, hk, hl, hm, hn int32
	var da, db, dc, dd, ho, hp, de, df, dg, dh, di, dj, hq, dk, dl, hr int32
	var bh, j, k, l, n, o, p, hs, ht, W, X, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, hu, hv, dm, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, hw, hx, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, hy, hz, bA, bB, Y, bC, bD, bE, bF, bG, hA int32
	var hB, E, F, G, H, I, J, K, hC, hD, Z, aa, ab, ac, ad, ae int32
	var b1, b2, b3, b4, b5, b6, hE, hF, bH, b7, bI, bJ, bK, hG, af, dn int32
	var do, dp, dq, dr, ds, bL, hH, hI, bM, bN, bO, bP, bQ, bR, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, Q, b8, hT, hU, b9, hV, hW, ca int32
	var hX, hY, cb, hZ, h0, cc, h1, h2, bS, cd, lt, lu, lv, ce, h3, h4 int32
	var cf, h5, h6, cg, h7, h8, ch, h9, ia, ci, ib, ic, id, bT int32
	var ie, lw, lx, ly, lz, lA, ig, ih, lB, lC, ii, ij, lD, lE, ik, il int64
	var lF, lG, im, in, lH, lI, io, ip, lJ, lK, iq, ir, lL, lM, is, it int64
	var lN, lO, iu, iv int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX float64
	_, _, _, _, _ = iB, j4, j7, ky, lv
	dt = 0
	ie = 0
	iw = m.G0
	b = iw - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ie
	cj = m.G1
	lw = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ly
	if l3 == dt {
		goto X
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU < 0 {
		goto n
	}
	if bU == 0 {
		goto X
	}
	du = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV + 35823
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV + 30434
	iz = m.G10
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, bV+123345, b+48)
	a = m.M
o:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cf == 0 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h5 {
		goto w
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h6
	if h6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cg == 0 {
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h7 {
		goto x
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h8
	if h8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ch == 0 {
		goto y
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h9 {
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ia
	if ia != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ci == 0 {
		goto z
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ib {
		goto z
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ic
	if ic != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
z:
	id = m.G1
	Fn388(m, id+35812, 6043, id+2422)
	a = m.M
	bT = 0
p:
	m.G0 = b + 176
	return bT
n:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ce == 0 {
		goto o
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h3 {
		goto o
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h4
	if h4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 35823
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 30434
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cd+123345, b+80)
	a = m.M
	goto n
bf:
	bS = ah + 2
	goto d
bg:
	bS = ah + 3
	goto d
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iK = m.G36
	if iJ != iK {
		goto bh
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if iL&2 != 0 {
		goto bi
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		ai = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dM + 1
	ai = v
ac:
	dP = m.Env.PyObject_Str(m, ai)
	a = m.M
	if dP != 0 {
		goto bj
	}
	L = 0
	X = ai
	aL = L
	aM = L
	aN = L
	aO = L
	aP = L
	aQ = 6059
	aR = L
	aS = L
	aT = L
r:
	hu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hu {
		goto ad
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hv
	if hv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	dm = 0
	if aL == dm {
		bi = dm
		bj = aM
		bk = aN
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		goto A
	}
	aU = dm
	aV = aL
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
B:
	hw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hw {
		bi = aU
		bj = aW
		bk = aX
		bl = aY
		bm = aZ
		bn = a0
		bo = a1
		bp = a2
		bq = a3
		goto A
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hx
	if hx != 0 {
		bi = aU
		bj = aW
		bk = aX
		bl = aY
		bm = aZ
		bn = a0
		bo = a1
		bp = a2
		bq = a3
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bi = aU
	bj = aW
	bk = aX
	bl = aY
	bm = aZ
	bn = a0
	bo = a1
	bp = a2
	bq = a3
A:
	if bk == 0 {
		bA = bi
		bB = bj
		Y = bl
		bC = bm
		bD = bn
		bE = bo
		bF = bp
		bG = bq
		goto C
	}
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bm
	bw = bn
	bx = bo
	by = bp
	bz = bq
ae:
	hy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hy {
		bA = br
		bB = bs
		Y = bu
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		goto C
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hz
	if hz != 0 {
		bA = br
		bB = bs
		Y = bu
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		goto C
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bA = br
	bB = bs
	Y = bu
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = bz
C:
	if Y == 0 {
		goto D
	}
	hA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hA {
		goto D
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hB
	if hB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if bB == 0 {
		Z = bA
		aa = bC
		ab = bD
		ac = bE
		ad = bF
		ae = bG
		goto e
	}
	E = bA
	F = bB
	G = bC
	H = bD
	I = bE
	J = bF
	K = bG
b:
	hC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hC {
		Z = E
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto e
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hD
	if hD != 0 {
		Z = E
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	Z = E
	aa = G
	ab = H
	ac = I
	ad = J
	ae = K
e:
	if Z == 0 {
		bH = aa
		b7 = ab
		bI = ac
		bJ = ad
		bK = ae
		goto E
	}
	b1 = Z
	b2 = aa
	b3 = ab
	b4 = ac
	b5 = ad
	b6 = ae
bk:
	hE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hE {
		bH = b2
		b7 = b3
		bI = b4
		bJ = b5
		bK = b6
		goto E
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF
	if hF != 0 {
		bH = b2
		b7 = b3
		bI = b4
		bJ = b5
		bK = b6
		goto E
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bH = b2
	b7 = b3
	bI = b4
	bJ = b5
	bK = b6
E:
	hG = m.G1
	Fn388(m, hG+35812, b7, hG+2422)
	a = m.M
	af = 0
	if bK == af {
		bM = af
		bN = af
		bO = af
		bP = bH
		bQ = bI
		bR = bJ
		goto bl
	}
	dn = af
	do = af
	dp = af
	dq = bH
	dr = bI
	ds = bJ
	bL = bK
af:
	hH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hH {
		goto ag
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hI
	if hI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ag:
	bM = dn
	bN = dp
	bO = do
	bP = dq
	bQ = dr
	bR = ds
bl:
	if bR == 0 {
		goto F
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hJ {
		goto F
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hK
	if hK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
F:
	if bQ == 0 {
		goto G
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hL {
		goto G
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM
	if hM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
G:
	if bP == 0 {
		goto H
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hN {
		goto H
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hO
	if hO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
H:
	if bM == 0 {
		goto I
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hP {
		goto I
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hQ
	if hQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
I:
	if bO == 0 {
		Q = bN
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hR {
		Q = bN
		goto s
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hS
	if hS != 0 {
		Q = bN
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	Q = bN
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 == 0 {
		goto J
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hT {
		goto J
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hU
	if hU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		goto K
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hV {
		goto K
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hW
	if hW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
K:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto L
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hX {
		goto L
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hY
	if hY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
L:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto M
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hZ {
		goto M
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h0
	if h0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
M:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cc == 0 {
		bT = Q
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h1 {
		bT = Q
		goto p
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = h2
	if h2 != 0 {
		bT = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bT = Q
	goto p
ah:
	dF = (1 - l2) & 3
	if dF == 0 {
		cy = l2
		goto bm
	}
	cw = b + 144 + l2<<2
	dG = dF
	cx = l2
bn:
	iE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if iE == 0 {
		bS = cx
		goto d
	}
	dH = cx + 1
	dI = dG + -1
	if dI != 0 {
		cw = cw + 4
		dG = dI
		cx = dH
		goto bn
	}
	cy = dH
bm:
	if uint32(l2+-2) < 3 {
		goto q
	}
	ag = b + 144 + cy<<2
	ah = cy
bo:
	iF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if iF == 0 {
		bS = ah
		goto d
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if iG != 0 {
		goto bp
	}
	bS = ah + 1
	goto d
bc:
	cv = 0
	iC = m.G1
	iD = Fn524(m, l3, du, b+112, cv, b+144, l2, bU, iC+35823, cv)
	a = m.M
	if iD < cv {
		goto n
	}
	goto ah
X:
	if l2 != 5 {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dA + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dB + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dD + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	goto q
Y:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dz {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dz + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = 0
	ix = m.G1
	iy = Fn524(m, l3, du, b+112, cp, b+144, l2, bU, ix+35823, cp)
	a = m.M
	if iy < cp {
		goto n
	}
	if 4 < uint32(l2) {
		goto q
	}
	goto ah
Z:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dy {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dy + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	goto Y
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dx {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dx + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	goto Z
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dw + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	goto aa
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dv {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dv + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	goto ab
bp:
	iH = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if iH == 0 {
		goto bf
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if iI == 0 {
		goto bg
	}
	dJ = ah + 4
	if dJ != 5 {
		ag = ag + 16
		ah = dJ
		goto bo
	}
	goto q
ai:
	W = 0
	aU = 0
	aV = ht
	aW = W
	aX = W
	aY = W
	aZ = W
	a0 = 6059
	a1 = W
	a2 = W
	a3 = W
	goto B
a:
	hs = m.G1
	Fn388(m, hs+35812, l, hs+2422)
	a = m.M
	dn = j
	do = k
	dp = 0
	dq = n
	dr = o
	ds = p
	bL = g
	goto af
N:
	bh = 0
	j = bh
	k = bh
	l = 6062
	n = bh
	o = bh
	p = bh
	goto a
O:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto aj
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = m.G43
	if i7 == i8 {
		goto bA
	}
	ej = b + 112 | 4
	an = 0
	a5 = z
	ek = -2147483645
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	e = Fn399(m, a5, ej, ek)
	a = m.M
	if an == 0 {
		goto P
	}
	el = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < el {
		goto P
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = em
	if em != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	en = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ak:
	ep = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ep {
		goto al
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eq
	if eq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
al:
	if e == 0 {
		goto N
	}
	er = 0
	f = Fn394(m, dK, g, er)
	a = m.M
	if f != 0 {
		goto bC
	}
	cG = 0
	j = cG
	k = er
	l = 6065
	n = cG
	o = cG
	p = e
	goto a
am:
	ec = 0
	br = ec
	bs = ec
	bt = z
	bu = d9
	bv = ea
	bw = 6062
	bx = eb
	by = d0
	bz = g
	goto ae
f:
	if al != 0 {
		am = al
		goto O
	}
	d8 = 0
	d9 = q
	ea = d8
	eb = d8
	goto am
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d3 != 0 {
		goto bE
	}
	d7 = d6
bF:
	i6 = m.Env.PyLong_FromLong(m, d7+1)
	a = m.M
	al = i6
	goto f
an:
	d5 = m.G1
	Fn388(m, d5+35812, 6059, d5+2422)
	a = m.M
	Q = 0
	goto s
t:
	dR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dR == -1 {
		ht = N
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	aj = m.Env.PyLong_FromSsize_t(m, dR)
	a = m.M
	if aj == 0 {
		goto an
	}
	g = Fn644(m, aj, dK)
	a = m.M
	if g == 0 {
		ht = aj
		goto ai
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		goto ap
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	dW = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[15])))
	cB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	iS = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iR, cB, iS)
	a = m.M
	if a4 == 0 {
		goto bG
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dX {
		z = a4
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dX + 1
	z = a4
aq:
	d0 = 0
	q = Fn590(m, c, g, d0)
	a = m.M
	if q != 0 {
		goto bH
	}
	cC = 0
	d9 = cC
	ea = cC
	eb = cC
	goto am
ar:
	if 1073741823 < cz {
		N = bW
		goto t
	}
	dQ = cz + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = dQ
	if dQ != 0 {
		N = bW
		goto t
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	N = bW
	goto t
as:
	if A == 0 {
		goto an
	}
	iO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iP = m.G17
	if iO != iP {
		ai = A
		goto ac
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if dN <= 1073741823 {
		goto bI
	}
	N = A
	goto t
bh:
	iN = m.Env.PyNumber_Absolute(m, v)
	a = m.M
	A = iN
	goto as
bi:
	iM = Fn596(m, v)
	a = m.M
	A = iM
	goto as
bI:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	cz = dO
	cA = A
	bW = A
	goto ar
bj:
	iQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	cz = iQ
	cA = ai
	bW = dP
	goto ar
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bJ
	}
	iT = m.G11
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dY, iU)
	a = m.M
	if iV == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dZ = Fn410(m, cB)
	a = m.M
	if dZ == 0 {
		goto N
	}
	z = dZ
	goto aq
bH:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iW = m.G36
	iX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[6])))
	if d1 != iW {
		goto bK
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cD&1 == 0 {
		goto bL
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d2 {
		am = ak
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2 + 1
	am = ak
	goto O
bK:
	i3 = m.G35
	if d1 != i3 {
		goto bM
	}
	lP = *(*float64)(unsafe.Add(a, uint32(q)+8))
	i4 = m.Env.PyFloat_FromDouble(m, base.F64_add(lP, float64(1)))
	a = m.M
	al = i4
	goto f
bL:
	d3 = cD & 2
	d4 = int32(uint32(cD) >> 3)
	if d4 == 1 {
		goto bD
	}
	if d4 != 2 {
		goto bN
	}
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	lA = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	ig = lz<<30 | lA
	if d3 != 0 {
		goto bO
	}
	ih = ig
bP:
	iY = m.Env.PyLong_FromLongLong(m, ih+1)
	a = m.M
	al = iY
	goto f
bN:
	iZ = m.G36
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, q, ak)
	a = m.M
	al = i2
	goto f
bO:
	ih = 0 - ig
	goto bP
bM:
	i5 = m.Env.PyNumber_Add(m, q, ak)
	a = m.M
	al = i5
	goto f
bE:
	d7 = 0 - d6
	goto bF
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ef {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ef + 1
bQ:
	eg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eg + 1
bR:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	ej = b + 112
	an = cF
	a5 = cE
	ek = 4
	goto bB
bC:
	ao = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[4])))
	es = Fn595(m, f, ja)
	a = m.M
	if ao <= es {
		goto bS
	}
	dk = ao
	dl = 6066
au:
	hr = 0
	j = hr
	k = dk
	l = dl
	n = hr
	o = f
	p = e
	goto a
bS:
	if es == 0 {
		goto bT
	}
	et = 0
	S = Fn572(m, e, v, et)
	a = m.M
	if S != 0 {
		goto bU
	}
	eu = 0
	j = et
	k = eu
	l = 6067
	n = eu
	o = f
	p = e
	goto a
Q:
	hq = 0
	X = df
	aL = hq
	aM = dg
	aN = dh
	aO = di
	aP = hq
	aQ = dj
	aR = f
	aS = e
	aT = g
	goto r
u:
	jo = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[4])))
	if d == e1 {
		goto bV
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jp = m.G36
	if e2 != jp {
		goto bW
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = jq & 1
av:
	if cM == 0 {
		goto bX
	}
bV:
	jt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ju = m.G17
	if jt != ju {
		goto bY
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		U = R
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e5 + 1
	U = R
aw:
	gx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if gx == -1 {
		de = U
		goto R
	}
	gy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	aD = m.Env.PyLong_FromSsize_t(m, gx)
	a = m.M
	if aD != 0 {
		goto bZ
	}
	hp = 0
b0:
	j = 0
	k = hp
	l = 6074
	n = d
	o = f
	p = e
	goto a
bT:
	eB = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[15])))
	cI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[17])))
	jf = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, je, cI, jf)
	a = m.M
	if a6 == 0 {
		goto b1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eC {
		w = a6
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eC + 1
	w = a6
ay:
	cJ = 0
	eF = 6069
	aq = Fn572(m, e, v, cJ)
	a = m.M
	if aq != 0 {
		goto b2
	}
	eG = 0
	df = w
	dg = eG
	dh = cJ
	di = eG
	dj = eF
	goto Q
bU:
	ev = 6067
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[18])))
	jd = m.G5
	ap = m.Env.PyNumber_Power(m, jc, f, jd)
	a = m.M
	if ap == 0 {
		cH = 0
		df = S
		dg = cH
		dh = cH
		di = cH
		dj = ev
		goto Q
	}
	ew = 0
	bX = Fn572(m, S, ap, ew)
	a = m.M
	if bX == 0 {
		df = S
		dg = 0
		dh = ap
		di = ew
		dj = ev
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		d = bX
		goto u
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		d = bX
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = bX
	goto u
aA:
	dk = ao
	dl = 6069
	goto au
b1:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b3
	}
	jg = m.G11
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, eD, jh)
	a = m.M
	if ji == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	eE = Fn410(m, cI)
	a = m.M
	if eE == 0 {
		goto aA
	}
	w = eE
	goto ay
b2:
	ar = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if ar != 0 {
		goto b4
	}
	eH = 0
	eI = eH
	eJ = eH
b5:
	X = w
	aL = aq
	aM = eI
	aN = cJ
	aO = eJ
	aP = 0
	aQ = eF
	aR = f
	aS = e
	aT = g
	goto r
b6:
	eK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eK {
		goto aB
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jn = m.G43
	if jm == jn {
		goto b7
	}
	as = 0
	a8 = w
	eQ = b + 116
	eR = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	eS = Fn399(m, a8, eQ, eR)
	a = m.M
	if as == 0 {
		goto S
	}
	eT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eT {
		goto S
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eU
	if eU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	eV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eV {
		goto aC
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eW
	if eW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aC:
	eX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eZ {
		goto aE
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e0
	if e0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aE:
	if eS != 0 {
		d = eS
		goto u
	}
	dk = 0
	dl = 6069
	goto au
b4:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[18])))
	jl = m.G5
	a7 = m.Env.PyNumber_Power(m, jk, ar, jl)
	a = m.M
	if a7 != 0 {
		goto b6
	}
	eI = 0
	eJ = ar
	goto b5
b7:
	cK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eM + 1
b9:
	eN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eN {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eN + 1
ca:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	as = cL
	a8 = cK
	eQ = b + 112
	eR = 3
	goto b8
R:
	E = 0
	F = de
	G = d
	H = 6074
	I = f
	J = e
	K = g
	goto b
T:
	ho = 0
	X = da
	aL = ho
	aM = db
	aN = ho
	aO = dc
	aP = d
	aQ = dd
	aR = f
	aS = e
	aT = g
	goto r
aG:
	da = hl
	db = hm
	dc = 0
	dd = hn
	goto T
g:
	b0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b0 != 0 {
		goto cb
	}
	j = C
	k = D
	l = 6083
	n = d
	o = f
	p = e
	goto a
bX:
	e7 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[15])))
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[19])))
	jw = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cN, jw)
	a = m.M
	if a9 == 0 {
		goto cc
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		t = a9
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8 + 1
	t = a9
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jA = m.G36
	jB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[6])))
	if fb != jA {
		goto cd
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cO&1 == 0 {
		goto ce
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fc {
		T = at
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fc + 1
	T = at
aI:
	av = m.Env.PyNumber_Negative(m, T)
	a = m.M
	if av != 0 {
		goto cf
	}
	cP = 0
	aU = t
	aV = T
	aW = cP
	aX = cP
	aY = cP
	aZ = d
	a0 = 6079
	a1 = f
	a2 = e
	a3 = g
	goto B
bW:
	jr = m.G35
	if e2 == jr {
		lQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cM = base.F64_eq(lQ, float64(0))
		goto av
	}
	e3 = 0
	js = m.Env.PyObject_RichCompare(m, d, e1, int32(2))
	a = m.M
	e4 = Fn423(m, js)
	a = m.M
	if e3 <= e4 {
		cM = e4
		goto av
	}
	j = e3
	k = 0
	l = 6071
	n = d
	o = f
	p = e
	goto a
bY:
	e6 = m.Env.PyObject_Str(m, R)
	a = m.M
	if e6 != 0 {
		U = e6
		goto aw
	}
	hp = ao
	goto b0
U:
	j = 0
	k = c4
	l = 6079
	n = d
	o = f
	p = e
	goto a
cc:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cg
	}
	jx = m.G11
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, e9, jy)
	a = m.M
	if jz == 0 {
		c4 = ao
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fa = Fn410(m, cN)
	a = m.M
	if fa == 0 {
		c4 = ao
		goto U
	}
	t = fa
	goto aH
h:
	if au != 0 {
		T = au
		goto aI
	}
	b1 = t
	b2 = d
	b3 = 6079
	b4 = f
	b5 = e
	b6 = g
	goto bk
ch:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fd != 0 {
		goto ci
	}
	fg = ff
cj:
	jK = m.Env.PyLong_FromLong(m, fg+1)
	a = m.M
	au = jK
	goto h
cd:
	jH = m.G35
	if fb != jH {
		goto ck
	}
	lR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jI = m.Env.PyFloat_FromDouble(m, base.F64_add(lR, float64(1)))
	a = m.M
	au = jI
	goto h
ce:
	fd = cO & 2
	fe = int32(uint32(cO) >> 3)
	if fe == 1 {
		goto ch
	}
	if fe != 2 {
		goto cl
	}
	lB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ii = lB<<30 | lC
	if fd != 0 {
		goto cm
	}
	ij = ii
cn:
	jC = m.Env.PyLong_FromLongLong(m, ij+1)
	a = m.M
	au = jC
	goto h
cl:
	jD = m.G36
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+48))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	au = jG
	goto h
cm:
	ij = 0 - ii
	goto cn
ck:
	jJ = m.Env.PyNumber_Add(m, c, at)
	a = m.M
	au = jJ
	goto h
ci:
	fg = 0 - ff
	goto cj
cf:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = m.G36
	jM = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[6])))
	if fj != jL {
		goto co
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cQ&1 == 0 {
		goto cp
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		ay = aw
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fk + 1
	ay = aw
aK:
	jW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jX = m.G43
	if jW == jX {
		goto cq
	}
	ba = t
	fu = b + 112 | 4
	az = 0
	fv = -2147483645
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	i = Fn399(m, ba, fu, fv)
	a = m.M
	if az == 0 {
		goto V
	}
	fw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fw {
		goto V
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fx
	if fx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	fy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fy {
		goto aL
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fz
	if fz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aL:
	fA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fA {
		goto aM
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fB
	if fB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto aN
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aN:
	if i != 0 {
		goto cs
	}
	c4 = 0
	goto U
i:
	if ax != 0 {
		ay = ax
		goto aK
	}
	fp = 0
	br = t
	bs = fp
	bt = av
	bu = fp
	bv = d
	bw = 6079
	bx = f
	by = e
	bz = g
	goto ae
ct:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fl != 0 {
		goto cu
	}
	fo = fn
cv:
	jV = m.Env.PyLong_FromLong(m, fo+1)
	a = m.M
	ax = jV
	goto i
co:
	jS = m.G35
	if fj != jS {
		goto cw
	}
	lS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jT = m.Env.PyFloat_FromDouble(m, base.F64_add(lS, float64(1)))
	a = m.M
	ax = jT
	goto i
cp:
	fl = cQ & 2
	fm = int32(uint32(cQ) >> 3)
	if fm == 1 {
		goto ct
	}
	if fm != 2 {
		goto cx
	}
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ik = lD<<30 | lE
	if fl != 0 {
		goto cy
	}
	il = ik
cz:
	jN = m.Env.PyLong_FromLongLong(m, il+1)
	a = m.M
	ax = jN
	goto i
cx:
	jO = m.G36
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+48))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	ax = jR
	goto i
cy:
	il = 0 - ik
	goto cz
cw:
	jU = m.Env.PyNumber_Add(m, c, aw)
	a = m.M
	ax = jU
	goto i
cu:
	fo = 0 - fn
	goto cv
cq:
	cR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fq {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fq + 1
cA:
	fr = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fr {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fr + 1
cB:
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		goto aO
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	ba = cR
	fu = b + 112
	az = cS
	fv = 4
	goto cr
cs:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jY = m.G21
	if fE == jY {
		goto cC
	}
	jZ = m.G20
	if fE != jZ {
		goto cD
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fF != 2 {
		bb = fF
		goto aP
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fH {
		fI = fG
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fH + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fI = j0
cE:
	cT = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fJ <= 1073741823 {
		fQ = bY
		cW = cT
		fR = fJ
		goto aQ
	}
	bc = bY
	bd = cT
aR:
	fS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fS {
		x = bc
		h = bd
		goto v
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fT
	if fT == 0 {
		fZ = bc
		f0 = bd
		f1 = i
		goto aS
	}
	x = bc
	h = bd
v:
	f2 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[15])))
	cY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[17])))
	kc = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cY, kc)
	a = m.M
	if bf == 0 {
		goto cF
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f3 {
		B = bf
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = f3 + 1
	B = bf
aT:
	kg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kh = m.G43
	if kg == kh {
		goto cG
	}
	aA = 0
	bg = B
	ga = b + 116
	gb = -2147483646
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kj
	c1 = Fn399(m, bg, ga, gb)
	a = m.M
	if aA == 0 {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aU:
	if c1 != 0 {
		goto cI
	}
	j = x
	k = h
	l = 6080
	n = d
	o = f
	p = e
	goto a
aV:
	gs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gs {
		goto aW
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gt
	if gt != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	gu = 6079
	kv = Fn553(m)
	a = m.M
	if kv != 0 {
		Z = O
		aa = d
		ab = gu
		ac = f
		ad = e
		ae = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gr
	gv = m.G1
	if O != 0 {
		goto cJ
	}
	gw = 30434
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gv + gw
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, gv+59554, b+32)
	a = m.M
	Z = O
	aa = d
	ab = gu
	ac = f
	ad = e
	ae = g
	goto e
aS:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	x = fZ
	h = f0
	goto v
cL:
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fU {
		goto aX
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fV
	if fV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aX:
	j8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	O = m.T0[cX].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if O != 0 {
		goto cM
	}
	gr = 0
	goto aV
aY:
	E = 0
	F = i
	G = d
	H = 6079
	I = f
	J = e
	K = g
	goto b
cD:
	u = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if u != 0 {
		goto cL
	}
	goto aY
aQ:
	*(*int32)(unsafe.Add(a, uint32(cW))) = fR + 1
	bc = fQ
	bd = cW
	goto aR
cN:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fO + 1
cO:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741824 <= fP {
		bc = bZ
		bd = cV
		goto aR
	}
	fQ = bZ
	cW = cV
	fR = fP
	goto aQ
aP:
	if bb < 3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j1 = m.G1
	j2 = m.G25
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+123429, b)
	a = m.M
	goto aY
cC:
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fK == 2 {
		goto cN
	}
	bb = fK
	goto aP
cP:
	cU = 0
	fL = 6079
	if bb < cU {
		E = cU
		F = i
		G = d
		H = fL
		I = f
		J = e
		K = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	fM = m.G1
	if bb == 1 {
		goto cQ
	}
	fN = 30434
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM + fN
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, fM+59554, b+16)
	a = m.M
	E = cU
	F = i
	G = d
	H = fL
	I = f
	J = e
	K = g
	goto b
cQ:
	fN = 123923
	goto cR
cM:
	be = m.T0[cX].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if be == 0 {
		gr = 1
		goto aV
	}
	fW = 0
	j9 = m.T0[cX].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ka = Fn556(m, j9)
	a = m.M
	if !(fW <= ka) {
		aU = O
		aV = be
		aW = fW
		aX = u
		aY = 0
		aZ = d
		a0 = 6079
		a1 = f
		a2 = e
		a3 = g
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fX {
		x = O
		h = be
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fY
	if fY != 0 {
		x = O
		h = be
		goto v
	}
	fZ = O
	f0 = be
	f1 = u
	goto aS
cF:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto aZ
	}
	kd = m.G11
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, f4, ke)
	a = m.M
	if kf != 0 {
		goto cS
	}
	j = x
	k = h
	l = 6080
	n = d
	o = f
	p = e
	goto a
aZ:
	f5 = Fn410(m, cY)
	a = m.M
	if f5 != 0 {
		B = f5
		goto aT
	}
	j = x
	k = h
	l = 6080
	n = d
	o = f
	p = e
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cG:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f6 + 1
cT:
	f7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f7 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f7 + 1
cU:
	f8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f8 {
		goto a0
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f9
	if f9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	aA = c0
	bg = cZ
	ga = b + 112
	gb = 3
	goto cH
cI:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kk = m.G36
	kl = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[6])))
	if gi != kk {
		goto cV
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c2&1 == 0 {
		goto cW
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gj {
		c3 = aB
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj + 1
	c3 = aB
a2:
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a3:
	C = c1
	D = c3
	goto g
j:
	if aC != 0 {
		c3 = aC
		goto a2
	}
	j = c1
	k = h
	l = 6081
	n = d
	o = f
	p = e
	goto a
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gk != 0 {
		goto cY
	}
	gn = gm
cZ:
	ku = m.Env.PyLong_FromLong(m, gn+1)
	a = m.M
	aC = ku
	goto j
cV:
	kr = m.G35
	if gi != kr {
		goto c0
	}
	lT = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ks = m.Env.PyFloat_FromDouble(m, base.F64_add(lT, float64(1)))
	a = m.M
	aC = ks
	goto j
cW:
	gk = c2 & 2
	gl = int32(uint32(c2) >> 3)
	if gl == 1 {
		goto cX
	}
	if gl != 2 {
		goto c1
	}
	lF = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lG = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	im = lF<<30 | lG
	if gk != 0 {
		goto c2
	}
	in = im
c3:
	km = m.Env.PyLong_FromLongLong(m, in+1)
	a = m.M
	aC = km
	goto j
c1:
	kn = m.G36
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+48))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	aC = kq
	goto j
c2:
	in = 0 - im
	goto c3
c0:
	kt = m.Env.PyNumber_InPlaceAdd(m, h, aB)
	a = m.M
	aC = kt
	goto j
cY:
	gn = 0 - gm
	goto cZ
cJ:
	gw = 123923
	goto cK
bZ:
	aE = Fn644(m, aD, dL)
	a = m.M
	if aE == 0 {
		de = aD
		goto R
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[6])))
	V = Fn589(m, aE, kA)
	a = m.M
	if V == 0 {
		hl = aE
		hm = 0
		hn = 6074
		goto aG
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto a5
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[4])))
	aF = Fn616(m, v, kC)
	a = m.M
	if aF == 0 {
		de = V
		goto R
	}
	gE = 0
	gF = Fn392(m, V, aF)
	a = m.M
	if !(gE <= gF) {
		da = aF
		db = V
		dc = gE
		dd = 6074
		goto T
	}
	gG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gG {
		goto a6
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gH
	if gH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a6:
	gI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gI {
		goto a7
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gJ
	if gJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a7:
	if gF == 0 {
		goto c4
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G36
	kE = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[6])))
	if gK != kD {
		goto c5
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c5&1 == 0 {
		goto c6
	}
	kF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	y = kF
k:
	if y != 0 {
		goto c7
	}
	g0 = 0
	j = g0
	k = g0
	l = 6075
	n = d
	o = f
	p = e
	goto a
c:
	if P != 0 {
		goto c8
	}
	E = 0
	F = r
	G = d
	H = 6077
	I = f
	J = e
	K = g
	goto b
c9:
	gV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if gR != 0 {
		goto da
	}
	gW = gV
db:
	k3 = m.Env.PyLong_FromLong(m, gW+-1)
	a = m.M
	P = k3
	goto c
dc:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gM != 0 {
		goto dd
	}
	gU = gT
de:
	k2 = m.Env.PyLong_FromLong(m, gU+-1)
	a = m.M
	y = k2
	goto k
c4:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[18])))
	kQ = m.G5
	r = m.Env.PyNumber_Power(m, kP, c, kQ)
	a = m.M
	if r != 0 {
		goto df
	}
	gO = 0
	j = gO
	k = gO
	l = 6077
	n = d
	o = f
	p = e
	goto a
c5:
	kL = m.G35
	if gK != kL {
		goto dg
	}
	lU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	kM = m.Env.PyFloat_FromDouble(m, base.F64_add(lU, float64(-1)))
	a = m.M
	y = kM
	goto k
c6:
	gM = c5 & 2
	gN = int32(uint32(c5) >> 3)
	if gN == 1 {
		goto dc
	}
	if gN != 2 {
		goto dh
	}
	lH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	io = lH<<30 | lI
	if gM != 0 {
		goto di
	}
	ip = io
dj:
	kG = m.Env.PyLong_FromLongLong(m, ip+-1)
	a = m.M
	y = kG
	goto k
dh:
	kH = m.G36
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+48))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	kK = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, c, gL)
	a = m.M
	y = kK
	goto k
di:
	ip = 0 - io
	goto dj
dg:
	kN = m.Env.PyNumber_Subtract(m, c, gL)
	a = m.M
	y = kN
	goto k
df:
	gP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kR = m.G36
	kS = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[6])))
	if gP != kR {
		goto dk
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c6&1 == 0 {
		goto dl
	}
	kT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	P = kT
	goto c
dk:
	kZ = m.G35
	if gP != kZ {
		goto dm
	}
	lV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	k0 = m.Env.PyFloat_FromDouble(m, base.F64_add(lV, float64(-1)))
	a = m.M
	P = k0
	goto c
dl:
	gR = c6 & 2
	gS = int32(uint32(c6) >> 3)
	if gS == 1 {
		goto c9
	}
	if gS != 2 {
		goto dn
	}
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	lK = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	iq = lJ<<30 | lK
	if gR != 0 {
		goto do
	}
	ir = iq
dp:
	kU = m.Env.PyLong_FromLongLong(m, ir+-1)
	a = m.M
	P = kU
	goto c
dn:
	kV = m.G36
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+48))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+4))
	kY = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, r, gQ)
	a = m.M
	P = kY
	goto c
do:
	ir = 0 - iq
	goto dp
dm:
	k1 = m.Env.PyNumber_Subtract(m, r, gQ)
	a = m.M
	P = k1
	goto c
dd:
	gU = 0 - gT
	goto de
da:
	gW = 0 - gV
	goto db
c8:
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto a8
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	gZ = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if gZ != 0 {
		C = P
		D = gZ
		goto g
	}
	hl = P
	hm = 0
	hn = 6077
	goto aG
c7:
	g1 = 0
	g2 = 6075
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[18])))
	k6 = m.G5
	s = m.Env.PyNumber_Power(m, k5, y, k6)
	a = m.M
	if s == 0 {
		da = y
		db = 0
		dc = g1
		dd = g2
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k7 = m.G36
	k8 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[6])))
	if g5 != k7 {
		goto dq
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if c7&1 == 0 {
		goto dr
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		aI = aG
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = g6 + 1
	aI = aG
ba:
	hb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hb {
		goto bb
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hc
	if hc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bb:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	li = m.G36
	lj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[6])))
	if hd != li {
		goto ds
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c8&1 == 0 {
		goto dt
	}
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		C = aI
		D = aJ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = he + 1
	C = aI
	D = aJ
	goto g
l:
	if aH != 0 {
		aI = aH
		goto ba
	}
	E = 0
	F = s
	G = d
	H = 6075
	I = f
	J = e
	K = g
	goto b
du:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g7 != 0 {
		goto dv
	}
	ha = g9
dw:
	lh = m.Env.PyLong_FromLong(m, ha+1)
	a = m.M
	aH = lh
	goto l
dq:
	le = m.G35
	if g5 != le {
		goto dx
	}
	lW = *(*float64)(unsafe.Add(a, uint32(s)+8))
	lf = m.Env.PyFloat_FromDouble(m, base.F64_add(lW, float64(1)))
	a = m.M
	aH = lf
	goto l
dr:
	g7 = c7 & 2
	g8 = int32(uint32(c7) >> 3)
	if g8 == 1 {
		goto du
	}
	if g8 != 2 {
		goto dy
	}
	lL = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	lM = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	is = lL<<30 | lM
	if g7 != 0 {
		goto dz
	}
	it = is
dA:
	k9 = m.Env.PyLong_FromLongLong(m, it+1)
	a = m.M
	aH = k9
	goto l
dy:
	la = m.G36
	lb = *(*int32)(unsafe.Add(a, uint32(la)+48))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, s, aG)
	a = m.M
	aH = ld
	goto l
dz:
	it = 0 - is
	goto dA
dx:
	lg = m.Env.PyNumber_Add(m, s, aG)
	a = m.M
	aH = lg
	goto l
dv:
	ha = 0 - g9
	goto dw
m:
	if aK != 0 {
		C = aI
		D = aK
		goto g
	}
	c9 = 0
	X = aI
	aL = c9
	aM = c9
	aN = c9
	aO = g1
	aP = d
	aQ = g2
	aR = f
	aS = e
	aT = g
	goto r
dB:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hf != 0 {
		goto dC
	}
	hi = 0 - hh
dD:
	ls = m.Env.PyLong_FromLong(m, hi+1)
	a = m.M
	aK = ls
	goto m
ds:
	lp = m.G35
	if hd != lp {
		goto dE
	}
	lX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	lq = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), lX))
	a = m.M
	aK = lq
	goto m
dt:
	hf = c8 & 2
	hg = int32(uint32(c8) >> 3)
	if hg == 1 {
		goto dB
	}
	if hg != 2 {
		goto dF
	}
	lN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	lO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	iu = lN<<30 | lO
	if hf != 0 {
		goto dG
	}
	iv = 0 - iu
dH:
	lk = m.Env.PyLong_FromLongLong(m, iv+1)
	a = m.M
	aK = lk
	goto m
dF:
	ll = m.G36
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+48))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	lo = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aJ, c)
	a = m.M
	aK = lo
	goto m
dG:
	iv = iu
	goto dH
dE:
	lr = m.Env.PyNumber_Subtract(m, aJ, c)
	a = m.M
	aK = lr
	goto m
dC:
	hi = hh
	goto dD
cb:
	hj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hj + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = C
	hk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hk {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hk + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = D
	dn = C
	do = D
	dp = b0
	dq = d
	dr = f
	ds = e
	bL = g
	goto af
}
func Fn3956(m *base.Module) int32 {
	a := m.M
	var cC, b, aZ, c, J, cD, cE, cF, cG, cH, a0, K, cI, cJ, cK, cL int32
	var cM, a1, L, cN, cO, cP, cQ, cR, a2, i, cS, cT, cU, cV, cW, cX int32
	var a3, N, cY, cZ, c0, c1, c2, a4, O, c3, c4, c5, c6, c7, a5, j int32
	var c8, c9, da, db, dc, dd, a6, P, de, df, dg, dh, di, a7, Q, dj int32
	var dk, dl, dm, dn, a8, k, do, dp, dq, dr, ds, dt, a9, R, du, dv int32
	var dw, dx, dy, ba, r, dz, dA, dB, dC, dD, dE, bb, l, dF, dG, dH int32
	var dI, dJ, dK, dL, bc, S, dM, dN, dO, dP, dQ, bd, n, dR, dS, dT int32
	var dU, dV, dW, be, T, dX, dY, dZ, d0, d1, bf, U, d2, d3, d4, d5 int32
	var d6, bg, V, d7, d8, d9, ea, eb, bh, o, ec, ed, ee, ef, eg, eh int32
	var bi, W, ei, ej, ek, el, em, bj, s, en, eo, ep, eq, er, es, bk int32
	var X, et, eu, ev, ew, ex, bl, p, ey, ez, eA, eB, eC, eD, bm, Y int32
	var eE, eF, eG, eH, eI, bn, t, eJ, eK, eL, eM, eN, eO, bo, Z, eP int32
	var eQ, eR, eS, eT, bp, aa, eU, eV, eW, eX, eY, bq, ab, eZ, e0, e1 int32
	var e2, e3, br, ac, e4, e5, e6, e7, e8, bs, ad, e9, fa, fb, fc, fd int32
	var bt, ae, fe, ff, fg, fh, fi, bu, af, fj, fk, fl, fm, fn, bv, ag int32
	var fo, fp, fq, fr, fs, bw, ah, ft, fu, fv, fw, fx, bx, ai, fy, fz int32
	var fA, fB, fC, by, u, fD, fE, fF, fG, fH, fI, bz, aj, fJ, fK, fL int32
	var fM, fN, bA, ak, fO, fP, fQ, fR, fS, bB, al, fT, fU, fV, fW, fX int32
	var bC, am, fY, fZ, f0, f1, f2, bD, v, f3, f4, f5, f6, f7, f8, bE int32
	var w, f9, ga, gb, gc, gd, ge, bF, an, gf, gg, gh, gi, gj, bG, ao int32
	var gk, gl, gm, gn, gp, bH, ap, gq, gr, gs, gt, gu, bI, aq, gv, gw int32
	var gx, gy, gz, bJ, ar, gA, gB, gC, gD, gE, bK, x, gF, gG, gH, gI int32
	var gJ, gK, bL, as, gL, gM, gN, gO, gP, bM, at, gQ, gR, gS, gT, gU int32
	var bN, au, gV, gW, gX, gY, gZ, bO, av, g0, g1, g2, g3, g4, bP, d int32
	var g5, g6, g7, g8, g9, ha, hb, hc, bQ, y, hd, he, hf, hg, hh, hi int32
	var bR, aw, hj, hk, hl, hm, hn, bS, e, ho, hp, hq, hr, hs, ht, hu int32
	var hv, bT, f, hw, hx, hy, hz, hA, hB, hC, hD, bU, ax, hE, hF, hG int32
	var hH, hI, bV, ay, hJ, hK, hL, hM, hN, bW, az, hO, hP, hQ, hR, hS int32
	var bX, aA, hT, hU, hV, hW, hX, bY, aB, hY, hZ, h0, h1, h2, bZ, g int32
	var h3, h4, h5, h6, h7, h8, h9, ia, b0, h, ib, ic, id, ie, ig, ih int32
	var ii, ij, b1, aC, ik, il, im, in, io, b2, aD, ip, iq, ir, is, it int32
	var b3, aE, iu, iv, iw, ix, iy, b4, aF, iz, iA, iB, iC, iD, b5, aG int32
	var iE, iF, iG, iH, iI, b6, aH, iJ, iK, iL, iM, iN, b7, z, iO, iP int32
	var iQ, iR, iS, iT, b8, aI, iU, iV, iW, iX, iY, b9, A, iZ, i0, i1 int32
	var i2, i3, i4, ca, aJ, i5, i6, i7, i8, i9, cb, aK, ja, jb, jc, jd int32
	var je, cc, aL, jf, jg, jh, ji, jj, cd, B, jk, jl, jm, jn, jo, jp int32
	var ce, aM, jq, jr, js, jt, ju, cf, C, jv, jw, jx, jy, jz, jA, cg int32
	var aN, jB, jC, jD, jE, jF, ch, D, jG, jH, jI, jJ, jK, jL, ci, E int32
	var jM, jN, jO, jP, jQ, jR, cj, aO, jS, jT, jU, jV, jW, ck, aP, jX int32
	var jY, jZ, j0, j1, cl, F, j2, j3, j4, j5, j6, j7, cm, aQ, j8, j9 int32
	var ka, kb, kc, cn, aR, kd, ke, kf, kg, kh, co, aS, ki, kj, kk, kl int32
	var km, cp, G, kn, ko, kp, kq, kr, ks, cq, aT, kt, ku, kv, kw, kx int32
	var cr, H, ky, kz, kA, kB, kC, kD, cs, aU, kE, kF, kG, kH, kI, ct int32
	var I, kJ, kK, kL, kM, kN, kO, cu, aV, kP, kQ, kR, kS, kT, cv, q int32
	var kU, kV, kW, kX, kY, kZ, cw, cx, cy, aX, cz, aY, cA, cB, aW int32
	var k0, k1, k2, k3, k4, k5, k6 int64
	cC = m.G0
	b = cC - 400
	m.G0 = b
	aZ = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aW = aZ
		goto b
	}
	J = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	cG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	a0 = Fn3996(m, b+380, b+384, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[25]))) = a0
	if a0 == 0 {
		goto a
	}
	K = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	cL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	a1 = Fn3996(m, b+376, b+384, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))) = a1
	if a1 == 0 {
		goto a
	}
	L = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	a2 = Fn3996(m, b+372, b+384, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31]))) = a2
	if a2 == 0 {
		goto a
	}
	i = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cS
	k0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k0
	cT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	a3 = Fn3996(m, b+368, b+384, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	a4 = Fn3996(m, b+364, b+384, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41]))) = a4
	if a4 == 0 {
		goto a
	}
	O = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	a5 = Fn3996(m, b+360, b+384, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43]))) = a5
	if a5 == 0 {
		goto a
	}
	j = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c8
	k1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k1
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	a6 = Fn3996(m, b+356, b+384, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = a6
	if a6 == 0 {
		goto a
	}
	P = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = de
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	di = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	a7 = Fn3996(m, b+352, b+384, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47]))) = a7
	if a7 == 0 {
		goto a
	}
	Q = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[30])))
	a8 = Fn3996(m, b+348, b+384, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49]))) = a8
	if a8 == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = do
	k2 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k2
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	a9 = Fn3996(m, b+344, b+384, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = a9
	if a9 == 0 {
		goto a
	}
	R = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	ba = Fn3996(m, b+340, b+384, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53]))) = ba
	if ba == 0 {
		goto a
	}
	r = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	bb = Fn3996(m, b+336, b+384, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56]))) = bb
	if bb == 0 {
		goto a
	}
	l = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	bc = Fn3996(m, b+332, b+384, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))) = bc
	if bc == 0 {
		goto a
	}
	S = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	bd = Fn3996(m, b+328, b+384, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[64]))) = bd
	if bd == 0 {
		goto a
	}
	n = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dR
	k3 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k3
	dS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	dW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	be = Fn3996(m, b+324, b+384, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))) = be
	if be == 0 {
		goto a
	}
	T = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	bf = Fn3996(m, b+320, b+384, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68]))) = bf
	if bf == 0 {
		goto a
	}
	U = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	bg = Fn3996(m, b+316, b+384, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70]))) = bg
	if bg == 0 {
		goto a
	}
	V = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	bh = Fn3996(m, b+312, b+384, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ec
	k4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k4
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	bi = Fn3996(m, b+308, b+384, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74]))) = bi
	if bi == 0 {
		goto a
	}
	W = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	em = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	bj = Fn3996(m, b+304, b+384, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76]))) = bj
	if bj == 0 {
		goto a
	}
	s = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	er = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	es = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	bk = Fn3996(m, b+300, b+384, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81]))) = bk
	if bk == 0 {
		goto a
	}
	X = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	bl = Fn3996(m, b+296, b+384, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83]))) = bl
	if bl == 0 {
		goto a
	}
	p = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ey
	k5 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k5
	ez = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	bm = Fn3996(m, b+292, b+384, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))) = bm
	if bm == 0 {
		goto a
	}
	Y = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	bn = Fn3996(m, b+288, b+384, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[87]))) = bn
	if bn == 0 {
		goto a
	}
	t = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	bo = Fn3996(m, b+284, b+384, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89]))) = bo
	if bo == 0 {
		goto a
	}
	Z = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	eS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	eT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	bp = Fn3996(m, b+280, b+384, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[94]))) = bp
	if bp == 0 {
		goto a
	}
	aa = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	bq = Fn3996(m, b+276, b+384, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98]))) = bq
	if bq == 0 {
		goto a
	}
	ab = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[100])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	br = Fn3996(m, b+272, b+384, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102]))) = br
	if br == 0 {
		goto a
	}
	ac = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	bs = Fn3996(m, b+268, b+384, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106]))) = bs
	if bs == 0 {
		goto a
	}
	ad = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	fc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	fd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	bt = Fn3996(m, b+264, b+384, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[109]))) = bt
	if bt == 0 {
		goto a
	}
	ae = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	fh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[111])))
	fi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	bu = Fn3996(m, b+260, b+384, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[113]))) = bu
	if bu == 0 {
		goto a
	}
	af = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	fm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[115])))
	fn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[116])))
	bv = Fn3996(m, b+256, b+384, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117]))) = bv
	if bv == 0 {
		goto a
	}
	ag = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	fr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
	fs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[119])))
	bw = Fn3996(m, b+252, b+384, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[120]))) = bw
	if bw == 0 {
		goto a
	}
	ah = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	fw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	bx = Fn3996(m, b+248, b+384, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123]))) = bx
	if bx == 0 {
		goto a
	}
	ai = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	fB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	by = Fn3996(m, b+244, b+384, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126]))) = by
	if by == 0 {
		goto a
	}
	u = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	fI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	bz = Fn3996(m, b+240, b+384, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	fM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	fN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[133])))
	bA = Fn3996(m, b+236, b+384, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[134]))) = bA
	if bA == 0 {
		goto a
	}
	ak = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[136])))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	bB = Fn3996(m, b+232, b+384, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138]))) = bB
	if bB == 0 {
		goto a
	}
	al = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	fW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[140])))
	fX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[101])))
	bC = Fn3996(m, b+228, b+384, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[141]))) = bC
	if bC == 0 {
		goto a
	}
	am = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	f1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	f2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	bD = Fn3996(m, b+224, b+384, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144]))) = bD
	if bD == 0 {
		goto a
	}
	v = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	f7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	f8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	bE = Fn3996(m, b+220, b+384, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147]))) = bE
	if bE == 0 {
		goto a
	}
	w = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	gd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	ge = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	bF = Fn3996(m, b+216, b+384, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150]))) = bF
	if bF == 0 {
		goto a
	}
	an = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[22])))
	gi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[152])))
	gj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[153])))
	bG = Fn3996(m, b+212, b+384, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[154]))) = bG
	if bG == 0 {
		goto a
	}
	ao = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22])))
	gn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[132])))
	gp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[156])))
	bH = Fn3996(m, b+208, b+384, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[157]))) = bH
	if bH == 0 {
		goto a
	}
	ap = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	gt = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	gu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[159])))
	bI = Fn3996(m, b+204, b+384, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[160]))) = bI
	if bI == 0 {
		goto a
	}
	aq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	gy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	gz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[162])))
	bJ = Fn3996(m, b+200, b+384, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163]))) = bJ
	if bJ == 0 {
		goto a
	}
	ar = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
	gD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	gE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[165])))
	bK = Fn3996(m, b+196, b+384, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[166]))) = bK
	if bK == 0 {
		goto a
	}
	x = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	gK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	bL = Fn3996(m, b+192, b+384, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[170]))) = bL
	if bL == 0 {
		goto a
	}
	as = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	gO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[172])))
	gP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[173])))
	bM = Fn3996(m, b+188, b+384, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[174]))) = bM
	if bM == 0 {
		goto a
	}
	at = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[22])))
	gT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	gU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[156])))
	bN = Fn3996(m, b+184, b+384, gS, gT, gU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[176]))) = bN
	if bN == 0 {
		goto a
	}
	au = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	gY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	gZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[159])))
	bO = Fn3996(m, b+180, b+384, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178]))) = bO
	if bO == 0 {
		goto a
	}
	av = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	g3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	g4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	bP = Fn3996(m, b+176, b+384, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[181]))) = bP
	if bP == 0 {
		goto a
	}
	d = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	hb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	bQ = Fn3996(m, b+172, b+384, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187]))) = bQ
	if bQ == 0 {
		goto a
	}
	y = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	hh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	bR = Fn3996(m, b+168, b+384, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191]))) = bR
	if bR == 0 {
		goto a
	}
	aw = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	hm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[104])))
	hn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[193])))
	bS = Fn3996(m, b+164, b+384, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[194]))) = bS
	if bS == 0 {
		goto a
	}
	e = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	bT = Fn3996(m, b+160, b+384, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199]))) = bT
	if bT == 0 {
		goto a
	}
	f = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	hC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	bU = Fn3996(m, b+156, b+384, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202]))) = bU
	if bU == 0 {
		goto a
	}
	ax = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22])))
	hH = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[132])))
	hI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[133])))
	bV = Fn3996(m, b+152, b+384, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[204]))) = bV
	if bV == 0 {
		goto a
	}
	ay = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[22])))
	hM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[136])))
	hN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[137])))
	bW = Fn3996(m, b+148, b+384, hL, hM, hN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[206]))) = bW
	if bW == 0 {
		goto a
	}
	az = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	hR = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[208])))
	hS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[209])))
	bX = Fn3996(m, b+144, b+384, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[210]))) = bX
	if bX == 0 {
		goto a
	}
	aA = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	hW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[196])))
	hX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[212])))
	bY = Fn3996(m, b+140, b+384, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[213]))) = bY
	if bY == 0 {
		goto a
	}
	aB = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[104])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[143])))
	bZ = Fn3996(m, b+136, b+384, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[215]))) = bZ
	if bZ == 0 {
		goto a
	}
	g = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	ia = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	b0 = Fn3996(m, b+132, b+384, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218]))) = b0
	if b0 == 0 {
		goto a
	}
	h = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	ii = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	ij = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	b1 = Fn3996(m, b+128, b+384, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221]))) = b1
	if b1 == 0 {
		goto a
	}
	aC = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[22])))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[223])))
	io = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[224])))
	b2 = Fn3996(m, b+124, b+384, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[225]))) = b2
	if b2 == 0 {
		goto a
	}
	aD = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[22])))
	is = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	it = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[227])))
	b3 = Fn3996(m, b+120, b+384, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[228]))) = b3
	if b3 == 0 {
		goto a
	}
	aE = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[22])))
	ix = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[136])))
	iy = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[230])))
	b4 = Fn3996(m, b+116, b+384, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[231]))) = b4
	if b4 == 0 {
		goto a
	}
	aF = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[22])))
	iC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[208])))
	iD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[233])))
	b5 = Fn3996(m, b+112, b+384, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[234]))) = b5
	if b5 == 0 {
		goto a
	}
	aG = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	iH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[196])))
	iI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[236])))
	b6 = Fn3996(m, b+108, b+384, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[237]))) = b6
	if b6 == 0 {
		goto a
	}
	aH = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[22])))
	iM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[104])))
	iN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[239])))
	b7 = Fn3996(m, b+104, b+384, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[240]))) = b7
	if b7 == 0 {
		goto a
	}
	z = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	iS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	iT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[243])))
	b8 = Fn3996(m, b+100, b+384, iR, iS, iT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[244]))) = b8
	if b8 == 0 {
		goto a
	}
	aI = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	iX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[241])))
	iY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[246])))
	b9 = Fn3996(m, b+96, b+384, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[247]))) = b9
	if b9 == 0 {
		goto a
	}
	A = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	i3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[249])))
	ca = Fn3996(m, b+92, b+384, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250]))) = ca
	if ca == 0 {
		goto a
	}
	aJ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[252])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[253])))
	cb = Fn3996(m, b+88, b+384, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[254]))) = cb
	if cb == 0 {
		goto a
	}
	aK = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	jd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	je = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[257])))
	cc = Fn3996(m, b+84, b+384, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[258]))) = cc
	if cc == 0 {
		goto a
	}
	aL = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[22])))
	ji = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[132])))
	jj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[260])))
	cd = Fn3996(m, b+80, b+384, jh, ji, jj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[261]))) = cd
	if cd == 0 {
		goto a
	}
	B = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	jo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	jp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	ce = Fn3996(m, b+76, b+384, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265]))) = ce
	if ce == 0 {
		goto a
	}
	aM = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[22])))
	jt = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[136])))
	ju = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[267])))
	cf = Fn3996(m, b+72, b+384, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[268]))) = cf
	if cf == 0 {
		goto a
	}
	C = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	jz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	jA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	cg = Fn3996(m, b+68, b+384, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[272]))) = cg
	if cg == 0 {
		goto a
	}
	aN = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	jE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	jF = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[274])))
	ch = Fn3996(m, b+64, b+384, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[275]))) = ch
	if ch == 0 {
		goto a
	}
	D = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	jK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	jL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[277])))
	ci = Fn3996(m, b+60, b+384, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[278]))) = ci
	if ci == 0 {
		goto a
	}
	E = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	jR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[280])))
	cj = Fn3996(m, b+56, b+384, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[281]))) = cj
	if cj == 0 {
		goto a
	}
	aO = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[22])))
	jV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[283])))
	jW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[284])))
	ck = Fn3996(m, b+52, b+384, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[285]))) = ck
	if ck == 0 {
		goto a
	}
	aP = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[22])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[241])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[287])))
	cl = Fn3996(m, b+48, b+384, jZ, j0, j1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[288]))) = cl
	if cl == 0 {
		goto a
	}
	F = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	j6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	j7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[290])))
	cm = Fn3996(m, b+44, b+384, j5, j6, j7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[291]))) = cm
	if cm == 0 {
		goto a
	}
	aQ = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22])))
	kb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[252])))
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[293])))
	cn = Fn3996(m, b+40, b+384, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[294]))) = cn
	if cn == 0 {
		goto a
	}
	aR = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	kg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[256])))
	kh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[296])))
	co = Fn3996(m, b+36, b+384, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[297]))) = co
	if co == 0 {
		goto a
	}
	aS = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[22])))
	kl = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[132])))
	km = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[299])))
	cp = Fn3996(m, b+32, b+384, kk, kl, km, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[300]))) = cp
	if cp == 0 {
		goto a
	}
	G = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	kr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	ks = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[302])))
	cq = Fn3996(m, b+28, b+384, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[303]))) = cq
	if cq == 0 {
		goto a
	}
	aT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[136])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[305])))
	cr = Fn3996(m, b+24, b+384, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[306]))) = cr
	if cr == 0 {
		goto a
	}
	H = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	kC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	kD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[308])))
	cs = Fn3996(m, b+20, b+384, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[309]))) = cs
	if cs == 0 {
		goto a
	}
	aU = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[22])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[104])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[311])))
	ct = Fn3996(m, b+16, b+384, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[312]))) = ct
	if ct == 0 {
		goto a
	}
	I = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	kN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	kO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[315])))
	cu = Fn3996(m, b+12, b+384, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[316]))) = cu
	if cu == 0 {
		goto a
	}
	aV = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[318])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[319])))
	cv = Fn3996(m, b+8, b+384, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[320]))) = cv
	if cv == 0 {
		goto a
	}
	q = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kU
	k6 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = k6
	kV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	kY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[322])))
	kZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323])))
	cw = Fn3996(m, b+4, b+384, kX, kY, kZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[324]))) = cw
	if cw == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		aW = 0
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	aX = 0
	if cy == aX {
		cB = aX
		goto c
	}
	aW = aX
b:
	m.G0 = b + 400
	return aW
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aW = cB
	goto b
a:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		aW = aZ
		goto b
	}
	aY = -1
	cA = cz + aY
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		aW = aY
		goto b
	}
	cB = aY
	goto c
}
func Fn8490(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8491(m)
	return a
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, hd, c, he, bc, bB, cr, hf, hg, bC, cs, bD, bE, bF, bG, ct int32
	var bH, cu, bI, hh, cv, cw, cx, bJ, cy, bK, cz, cA, hi, aC, cB, cC int32
	var cD, cE, cF, cG, cH, cI, bd, cJ, be, hj, hk, hl, b, aD, hm, hn int32
	var d, cK, cL, ho, aE, hp, cM, bL, hq, hr, hs, ht, cN, v, hu, hv int32
	var hw, hx, hy, bM, cO, cP, bf, cQ, e, cR, bN, hz, cS, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, bg, hL, aF, hM, hN, bO, hO, hP int32
	var hQ, hR, cT, w, hS, hT, hU, hV, hW, bP, cU, cV, bh, cW, cX, bQ int32
	var hX, cY, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, bi, cZ, h9 int32
	var aG, ia, ib, bR, ic, id, ie, ig, c0, x, ih, ii, ij, ik, il, bS int32
	var c1, c2, bj, c3, c4, im, bT, in, aH, c5, c6, io, ip, iq, c7, y int32
	var ir, c8, is, c9, it, iu, i, bU, da, db, iv, aI, iw, ix, bV, iy int32
	var iz, iA, z, iB, iC, iD, iE, iF, bW, dc, dd, de, iG, aJ, df, dg int32
	var dh, bX, iH, di, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bk int32
	var dj, iT, aK, iU, iV, bY, iW, iX, iY, iZ, dk, A, i0, i1, i2, i3 int32
	var i4, bZ, dl, dm, bl, dn, do, i5, b0, i6, aL, dp, dq, i7, i8, i9 int32
	var dr, B, ja, ds, jb, dt, jc, jd, j, b1, du, dv, dw, je, aM, jf int32
	var jg, b2, jh, ji, jj, C, jk, jl, jm, jn, jo, b3, dx, dy, dz, jp int32
	var aN, dA, dB, dC, b4, jq, dD, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, bm, dE, dF, dG, jC, b5, jD, aO, dH, dI, jE, jF, jG, dJ int32
	var J, jH, dK, bn, jI, jJ, jK, dL, k, dM, dN, jL, dO, bo, jM, jN int32
	var jO, dP, t, b6, jP, jQ, dQ, jR, jS, b7, dR, dS, dT, dU, dV, dW int32
	var dX, b8, jT, s, bp, dY, dZ, jU, d0, d1, d2, b9, as, aP, aQ, ca int32
	var d3, jV, d4, d5, d6, jW, d7, d8, d9, ea, eb, ec, jX, jY, u, ed int32
	var ee, ef, eg, eh, jZ, j0, j1, ei, ej, ek, j2, el, aR, at, em, en int32
	var eo, j3, j4, j5, j6, j7, j8, j9, ka, ep, eq, er, es, et, eu, R int32
	var ev, kb, kc, au, ew, ex, ey, kd, S, ez, ke, kf, bq, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, cb, eL, kg, kh, K, ki, eM, kj int32
	var eN, kk, kl, aS, eO, eP, eQ, eR, eS, T, eT, km, kn, av, eU, eV int32
	var eW, ko, U, eX, kp, kq, br, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, kr, cc, ks, aT, fa, fb, kt, ku, kv, fc, D, kw, fd int32
	var kx, fe, ky, kz, aU, ff, fg, fh, fi, fj, fk, fl, V, fm, kA, kB int32
	var aw, fn, fo, fp, kC, W, fq, kD, kE, bs, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, kF, cd, kG, aV, fD, fE, kH, kI, kJ, fF int32
	var E, kK, fG, kL, fH, kM, kN, l, ce, cf, fI, fJ, kO, aW, kP, kQ int32
	var cg, kR, kS, kT, F, kU, kV, kW, kX, kY, ch, fK, fL, fM, kZ, aX int32
	var fN, fO, k0, fP, k1, ci, k2, aY, fQ, fR, k3, k4, k5, fS, G, k6 int32
	var fT, k7, fU, k8, k9, aZ, fV, fW, fX, fY, la, cj, lb, a0, fZ, f0 int32
	var lc, ld, le, f1, H, lf, f2, lg, f3, lh, li, a1, f4, f5, f6, f7 int32
	var bt, bu, bv, f8, f9, ga, gb, a2, a3, gc, gd, ge, X, ck, lj, lk int32
	var ax, gf, gg, gh, gi, ll, Y, gj, lm, ln, bw, gk, gl, gm, gn, gp int32
	var gq, gr, cl, cm, cn, co, gs, gt, gu, lo, cp, lp, a4, gv, gw, lq int32
	var lr, ls, gx, I, lt, gy, lu, gz, lv, lw, a5, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, n, o, p, q, r, bx, gJ, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, ay, gK, gL, gM, gN, L, N, O, P int32
	var gO, gP, gQ, gR, gS, gT, al, am, an, az, aA, aB, gU, gV, a6, a7 int32
	var a8, a9, gW, gX, gY, gZ, g0, g1, ao, ap, aq, g2, g3, g4, f, g int32
	var h, g5, g6, Q, ar, by, g7, g8, bz, lx, ly, lz, g9, lA, lB, lC int32
	var bA, ha, hb, hc, ba, bb int32
	var lD int64
	_, _, _, _ = hl, j7, lz, lC
	cq = 0
	hd = m.G0
	c = hd - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cq
	he = m.G1
	lD = *(*int64)(unsafe.Add(a, uint32(he)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = lD
	if l3 == cq {
		goto L
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto g
	}
	if bc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be + 104928
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = be + 123923
	hj = m.G10
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, be+123345, c+16)
	a = m.M
j:
	hc = m.G1
	Fn8852(m, hc+104855, 51, hc+2948)
	a = m.M
	ba = c
	bb = 0
k:
	m.G0 = ba + 128
	return bb
g:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bA == 0 {
		goto j
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ha {
		goto j
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hb
	if hb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bG
	g9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g9 + 104928
	lA = m.G10
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, g9+123879, c+80)
	a = m.M
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bz + 104928
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bz + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bz + 123923
	lx = m.G10
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_Format(m, ly, bz+123345, c+48)
	a = m.M
	goto g
l:
	aD = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[326])))
	d = Fn8846(m, hn, aD, aD, aD, aD)
	a = m.M
	if d != 0 {
		goto br
	}
	cK = m.G1
	Fn8852(m, cK+104855, 52, cK+2948)
	a = m.M
	Q = c
	ar = aD
z:
	by = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	if by == 0 {
		ba = Q
		bb = ar
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g7 {
		ba = Q
		bb = ar
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g8
	if g8 != 0 {
		ba = Q
		bb = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	ba = Q
	bb = ar
	goto k
L:
	if l2 != 1 {
		goto bp
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bd
	b = bd
	goto l
M:
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if hg&4 == 0 {
		goto bt
	}
	bC = l2 << 2
	cs = l1 + bC
	bD = c + 112 + bC
	bE = 0
bu:
	bF = bE << 2
	bG = *(*int32)(unsafe.Add(a, uint32(l3+16+bF)))
	ct = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ct == 0 {
		goto bv
	}
	bH = bD + 4
	cu = ct
	bI = c + 100 + bC
bw:
	hh = *(*int32)(unsafe.Add(a, uint32(cu)))
	if hh == bG {
		goto bx
	}
	cv = 4
	cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if cw != 0 {
		bH = bH + cv
		cu = cw
		bI = bI + cv
		goto bw
	}
bv:
	cx = Fn8892(m, bG, c+112, bD, c+104)
	a = m.M
	if cx != 1 {
		goto by
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(cs+bF)))
	cy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cy {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cy + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bJ
bA:
	cA = bE + 1
	if cA != bc {
		bE = cA
		goto bu
	}
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if 0 < l2 {
		b = aC
		goto l
	}
	cB = (1 - l2) & 7
	if cB == 0 {
		cG = l2
		goto bC
	}
	cC = l2
	cD = cB
bD:
	if aC == 0 {
		goto N
	}
	cE = cC + 1
	cF = cD + -1
	if cF != 0 {
		cC = cE
		cD = cF
		goto bD
	}
	cG = cE
bC:
	if uint32(l2+6) < 7 {
		b = aC
		goto l
	}
	cH = cG + -1
bE:
	if aC == 0 {
		goto N
	}
	cI = cH + 8
	if cI != 0 {
		cH = cI
		goto bE
	}
	b = aC
	goto l
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cr + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bB
	goto M
by:
	if cx != -1 {
		goto bq
	}
	goto g
bt:
	hi = Fn8893(m, l3, c+112, c+100, l2, bc)
	a = m.M
	if hi < 0 {
		goto g
	}
	goto bB
bx:
	bK = *(*int32)(unsafe.Add(a, uint32(cs+bF)))
	cz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cz + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	goto bA
br:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cL + 1
bH:
	ho = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[327])))
	hp = m.G5
	if aE != hp {
		goto bI
	}
	cM = m.G5
	if b != cM {
		goto m
	}
	e = cM
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
bK:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hz = m.G17
	if bN != hz {
		goto bL
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		X = e
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
	X = e
O:
	ck = 56
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[328])))
	ax = m.Env.PyUnicode_Concat(m, lk, X)
	a = m.M
	if ax != 0 {
		goto bM
	}
	gf = 0
	ag = gf
	ah = ck
	ai = X
	aj = d
	ak = gf
	ay = e
A:
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gK {
		goto P
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gL
	if gL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	if ak == 0 {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gM {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gN
	if gN != 0 {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = ag
	N = ah
	O = ai
	P = aj
n:
	if P == 0 {
		al = L
		am = N
		an = O
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gO {
		al = L
		am = N
		an = O
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gP
	if gP != 0 {
		al = L
		am = N
		an = O
		goto h
	}
	gQ = L
	gR = N
	gS = O
	gT = P
bN:
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	al = gQ
	am = gR
	an = gS
h:
	if an == 0 {
		a6 = al
		a7 = am
		goto B
	}
	az = al
	aA = am
	aB = an
C:
	gU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gU {
		a6 = az
		a7 = aA
		goto B
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gV
	if gV != 0 {
		a6 = az
		a7 = aA
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	a6 = az
	a7 = aA
B:
	if a6 == 0 {
		ao = c
		ap = a7
		aq = d
		goto d
	}
	a8 = a6
	a9 = a7
Q:
	gW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gW {
		ao = c
		ap = a9
		aq = d
		goto d
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gX
	if gX != 0 {
		ao = c
		ap = a9
		aq = d
		goto d
	}
	gY = a8
	gZ = c
	g0 = a9
	g1 = d
bO:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	ao = gZ
	ap = g0
	aq = g1
d:
	g2 = m.G1
	Fn8852(m, g2+104855, ap, g2+2948)
	a = m.M
	g3 = ao
	g4 = aq
bP:
	f = g3
	g = g4
	h = 0
a:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		Q = f
		ar = h
		goto z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		Q = f
		ar = h
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Q = f
	ar = h
	goto z
e:
	if b == 0 {
		L = ac
		N = ad
		O = ae
		P = af
		goto n
	}
	ag = ac
	ah = ad
	ai = ae
	aj = af
	ak = 0
	ay = b
	goto A
c:
	ac = Z
	ad = aa
	ae = ab
	af = 0
	goto e
o:
	gJ = 0
	Z = gJ
	aa = bx
	ab = gJ
	goto c
b:
	ag = n
	ah = o
	ai = 0
	aj = p
	ak = q
	ay = r
	goto A
R:
	gI = 0
	n = gI
	o = gF
	p = gI
	q = gG
	r = gH
	goto b
bQ:
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto S
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
S:
	gu = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[329])))
	cp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[330])))
	lp = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cp, lp)
	a = m.M
	if a4 == 0 {
		goto bR
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gv {
		I = a4
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gv + 1
	I = a4
T:
	lt = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[331])))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gz == 0 {
		goto bS
	}
	lv = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	a5 = lv
bT:
	if a5 != 0 {
		goto bU
	}
	gA = 0
	n = gA
	o = 57
	p = gA
	q = I
	r = e
	goto b
D:
	n = cl
	o = cm
	p = cn
	q = 0
	r = co
	goto b
U:
	n = 0
	o = gc
	p = d
	q = gd
	r = ge
	goto b
bV:
	hL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[332])))
	hM = m.G5
	if aF != hM {
		goto bW
	}
	hN = m.G5
	if b != hN {
		goto p
	}
E:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bX:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hX = m.G17
	if bQ != hX {
		goto bY
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cY {
		V = b
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 1
	V = b
V:
	fm = 59
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[328])))
	aw = m.Env.PyUnicode_Concat(m, kB, V)
	a = m.M
	if aw != 0 {
		goto bZ
	}
	n = V
	o = fm
	p = 0
	q = d
	r = b
	goto b
F:
	e = b
	goto bJ
W:
	if cQ == 0 {
		goto bV
	}
	goto F
m:
	cN = 55
	v = m.Env.PyObject_RichCompare(m, b, aE, int32(2))
	a = m.M
	if v == 0 {
		bx = cN
		goto o
	}
	hu = m.G31
	if v == hu {
		goto X
	}
	hv = m.G30
	if v == hv {
		goto X
	}
	hw = m.G5
	if v != hw {
		goto b0
	}
X:
	hx = m.G31
	bM = base.B2i32(v == hx)
b1:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	bf = 0
	if bM < bf {
		ac = bf
		ad = cN
		ae = bf
		af = bf
		goto e
	}
	cQ = bM
	goto W
bI:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hq = m.G35
	if bL == hq {
		goto m
	}
	hr = m.G36
	if bL != hr {
		goto b2
	}
	if b == aE {
		goto F
	}
	goto m
b2:
	hs = m.G17
	if bL != hs {
		goto m
	}
	if b == aE {
		goto F
	}
	ht = m.Env.PyUnicode_Equal(m, b, aE)
	a = m.M
	cQ = base.B2i32(ht != 0)
	goto W
b0:
	hy = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bM = hy
	goto b1
bL:
	hA = m.G36
	if bN != hA {
		goto b3
	}
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+44))
	hD = m.T0[hC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bg = hD
Z:
	if bg != 0 {
		X = bg
		goto O
	}
	gc = 56
	gd = 0
	ge = e
	goto U
b3:
	hE = m.G35
	if bN == hE {
		hF = m.G35
		hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
		hH = m.T0[hG].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bg = hH
		goto Z
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[333])))
	hK = m.Env.PyObject_Format(m, e, hJ)
	a = m.M
	bg = hK
	goto Z
i:
	gF = a2
	gG = a3
	gH = b
	goto R
aa:
	a2 = 60
	a3 = 0
	goto i
ab:
	n = f9
	o = ga
	p = 0
	q = gb
	r = b
	goto b
ac:
	a2 = 61
	a3 = 0
	goto i
ad:
	a2 = 62
	a3 = 0
	goto i
q:
	f8 = 0
	ag = f8
	ah = bt
	ai = bu
	aj = f8
	ak = bv
	ay = b
	goto A
b4:
	h9 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[334])))
	ia = m.G5
	if aG != ia {
		goto b5
	}
	ib = m.G5
	if b != ib {
		goto r
	}
G:
	c4 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[329])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[335])))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, im, bT, in)
	a = m.M
	if aH == 0 {
		goto b6
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c5 {
		y = aH
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c5 + 1
	y = aH
ae:
	ir = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[336])))
	is = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if c9 == 0 {
		goto b7
	}
	it = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, y, c8)
	a = m.M
	i = it
b8:
	bU = 64
	if i != 0 {
		goto b9
	}
	Z = y
	aa = bU
	ab = 0
	goto c
af:
	if cW == 0 {
		goto b4
	}
	goto E
p:
	cT = 58
	w = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if w == 0 {
		bx = cT
		goto o
	}
	hS = m.G31
	if w == hS {
		goto ag
	}
	hT = m.G30
	if w == hT {
		goto ag
	}
	hU = m.G5
	if w != hU {
		goto ca
	}
ag:
	hV = m.G31
	bP = base.B2i32(w == hV)
cb:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bh = 0
	if bP < bh {
		ac = bh
		ad = cT
		ae = bh
		af = bh
		goto e
	}
	cW = bP
	goto af
bW:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = m.G35
	if bO == hO {
		goto p
	}
	hP = m.G36
	if bO != hP {
		goto cc
	}
	if b == aF {
		goto E
	}
	goto p
cc:
	hQ = m.G17
	if bO != hQ {
		goto p
	}
	if b == aF {
		goto E
	}
	hR = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	cW = base.B2i32(hR != 0)
	goto af
ca:
	hW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bP = hW
	goto cb
bY:
	hY = m.G36
	if bQ != hY {
		goto cd
	}
	hZ = m.G36
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bi = h1
ai:
	if bi != 0 {
		V = bi
		goto V
	}
	cZ = 0
	n = cZ
	o = 59
	p = cZ
	q = d
	r = b
	goto b
cd:
	h2 = m.G35
	if bQ == h2 {
		h3 = m.G35
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bi = h5
		goto ai
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[333])))
	h8 = m.Env.PyObject_Format(m, b, h7)
	a = m.M
	bi = h8
	goto ai
aj:
	fl = 0
	Z = fl
	aa = 64
	ab = fl
	goto c
ak:
	Z = 0
	aa = fj
	ab = fk
	goto c
H:
	eT = 65
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[328])))
	av = m.Env.PyUnicode_Concat(m, kn, T)
	a = m.M
	if av != 0 {
		goto ce
	}
	n = d
	o = eT
	p = T
	q = 0
	r = b
	goto b
al:
	eS = 0
	Z = eS
	aa = 69
	ab = eS
	goto c
I:
	ev = 70
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[328])))
	au = m.Env.PyUnicode_Concat(m, kc, R)
	a = m.M
	if au != 0 {
		goto cf
	}
	n = 0
	o = ev
	p = d
	q = R
	r = b
	goto b
J:
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	dG = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[329])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[337])))
	jD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jC, b5, jD)
	a = m.M
	if aO == 0 {
		goto cg
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		J = aO
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH + 1
	J = aO
an:
	jH = m.G1
	dK = 74
	bn = m.Env.PyObject_Repr(m, J)
	a = m.M
	if bn != 0 {
		goto ch
	}
	az = 0
	aA = dK
	aB = J
	goto C
ci:
	iT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[338])))
	iU = m.G5
	if aK != iU {
		goto cj
	}
	iV = m.G5
	if b != iV {
		goto s
	}
K:
	do = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[329])))
	b0 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[335])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i5, b0, i6)
	a = m.M
	if aL == 0 {
		goto ck
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		B = aL
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp + 1
	B = aL
ao:
	ja = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[336])))
	jb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dt == 0 {
		goto cl
	}
	jc = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, B, ds)
	a = m.M
	j = jc
cm:
	b1 = 69
	if j != 0 {
		goto cn
	}
	du = 0
	ac = du
	ad = b1
	ae = du
	af = B
	goto e
ap:
	if c3 == 0 {
		goto ci
	}
	goto G
r:
	c0 = 63
	x = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if x == 0 {
		bx = c0
		goto o
	}
	ih = m.G31
	if x == ih {
		goto aq
	}
	ii = m.G30
	if x == ii {
		goto aq
	}
	ij = m.G5
	if x != ij {
		goto co
	}
aq:
	ik = m.G31
	bS = base.B2i32(x == ik)
cp:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto ar
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	bj = 0
	if bS < bj {
		ac = bj
		ad = c0
		ae = bj
		af = bj
		goto e
	}
	c3 = bS
	goto ap
b5:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ic = m.G35
	if bR == ic {
		goto r
	}
	id = m.G36
	if bR != id {
		goto cq
	}
	if b == aG {
		goto G
	}
	goto r
cq:
	ie = m.G17
	if bR != ie {
		goto r
	}
	if b == aG {
		goto G
	}
	ig = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	c3 = base.B2i32(ig != 0)
	goto ap
co:
	il = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bS = il
	goto cp
b6:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto cr
	}
	io = m.G11
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, c6, ip)
	a = m.M
	if iq == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	c7 = Fn8853(m, bT)
	a = m.M
	if c7 == 0 {
		goto aj
	}
	y = c7
	goto ae
b7:
	iu = m.Env.PyObject_GetAttr(m, y, c8)
	a = m.M
	i = iu
	goto b8
b9:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	iv = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[339])))
	iw = m.G5
	if aI != iw {
		goto cs
	}
	ix = m.G5
	if i != ix {
		goto t
	}
	aJ = 1
u:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if aJ == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
ct:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = m.G17
	if bX != iH {
		goto cu
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < di {
		T = b
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = di + 1
	T = b
	goto H
cv:
	iG = m.Env.PyUnicode_Equal(m, i, aI)
	a = m.M
	aJ = base.B2i32(iG != 0)
	goto u
t:
	z = m.Env.PyObject_RichCompare(m, i, aI, int32(2))
	a = m.M
	if z == 0 {
		fj = bU
		fk = i
		goto ak
	}
	iB = m.G31
	if z == iB {
		goto au
	}
	iC = m.G30
	if z == iC {
		goto au
	}
	iD = m.G5
	if z != iD {
		goto cw
	}
au:
	iE = m.G31
	bW = base.B2i32(z == iE)
cx:
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto av
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	de = 0
	if bW < de {
		Z = de
		aa = bU
		ab = i
		goto c
	}
	aJ = bW
	goto u
cs:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iy = m.G35
	if bV == iy {
		goto t
	}
	iz = m.G36
	if bV != iz {
		goto cy
	}
	if i != aI {
		goto t
	}
	aJ = 1
	goto u
cy:
	iA = m.G17
	if bV != iA {
		goto t
	}
	if i != aI {
		goto cv
	}
	aJ = 1
	goto u
cw:
	iF = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bW = iF
	goto cx
cu:
	iI = m.G36
	if bX != iI {
		goto cz
	}
	iJ = m.G36
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	iL = m.T0[iK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bk = iL
aw:
	if bk != 0 {
		T = bk
		goto H
	}
	dj = 0
	n = d
	o = 65
	p = dj
	q = dj
	r = b
	goto b
cz:
	iM = m.G35
	if bX == iM {
		iN = m.G35
		iO = *(*int32)(unsafe.Add(a, uint32(iN)+44))
		iP = m.T0[iO].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bk = iP
		goto aw
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[333])))
	iS = m.Env.PyObject_Format(m, b, iR)
	a = m.M
	bk = iS
	goto aw
ax:
	if dn == 0 {
		goto J
	}
	goto K
s:
	dk = 68
	A = m.Env.PyObject_RichCompare(m, b, aK, int32(2))
	a = m.M
	if A == 0 {
		bx = dk
		goto o
	}
	i0 = m.G31
	if A == i0 {
		goto ay
	}
	i1 = m.G30
	if A == i1 {
		goto ay
	}
	i2 = m.G5
	if A != i2 {
		goto cA
	}
ay:
	i3 = m.G31
	bZ = base.B2i32(A == i3)
cB:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	bl = 0
	if bZ < bl {
		ac = bl
		ad = dk
		ae = bl
		af = bl
		goto e
	}
	dn = bZ
	goto ax
cj:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G35
	if bY == iW {
		goto s
	}
	iX = m.G36
	if bY != iX {
		goto cC
	}
	if b == aK {
		goto K
	}
	goto s
cC:
	iY = m.G17
	if bY != iY {
		goto s
	}
	if b == aK {
		goto K
	}
	iZ = m.Env.PyUnicode_Equal(m, b, aK)
	a = m.M
	dn = base.B2i32(iZ != 0)
	goto ax
cA:
	i4 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bZ = i4
	goto cB
ck:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto cD
	}
	i7 = m.G11
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dq, i8)
	a = m.M
	if i9 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	dr = Fn8853(m, b0)
	a = m.M
	if dr == 0 {
		goto al
	}
	B = dr
	goto ao
cl:
	jd = m.Env.PyObject_GetAttr(m, B, ds)
	a = m.M
	j = jd
	goto cm
cn:
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dv {
		goto aA
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dw
	if dw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	je = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[339])))
	jf = m.G5
	if aM != jf {
		goto cE
	}
	jg = m.G5
	if j != jg {
		goto v
	}
	aN = 1
w:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	if aN == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
cF:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G17
	if b4 != jq {
		goto cG
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dD {
		R = b
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dD + 1
	R = b
	goto I
cH:
	jp = m.Env.PyUnicode_Equal(m, j, aM)
	a = m.M
	aN = base.B2i32(jp != 0)
	goto w
v:
	C = m.Env.PyObject_RichCompare(m, j, aM, int32(2))
	a = m.M
	if C == 0 {
		fj = b1
		fk = j
		goto ak
	}
	jk = m.G31
	if C == jk {
		goto aC
	}
	jl = m.G30
	if C == jl {
		goto aC
	}
	jm = m.G5
	if C != jm {
		goto cI
	}
aC:
	jn = m.G31
	b3 = base.B2i32(C == jn)
cJ:
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dx {
		goto aD
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dy
	if dy != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	dz = 0
	if b3 < dz {
		Z = dz
		aa = b1
		ab = j
		goto c
	}
	aN = b3
	goto w
cE:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jh = m.G35
	if b2 == jh {
		goto v
	}
	ji = m.G36
	if b2 != ji {
		goto cK
	}
	if j != aM {
		goto v
	}
	aN = 1
	goto w
cK:
	jj = m.G17
	if b2 != jj {
		goto v
	}
	if j != aM {
		goto cH
	}
	aN = 1
	goto w
cI:
	jo = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	b3 = jo
	goto cJ
cG:
	jr = m.G36
	if b4 != jr {
		goto cL
	}
	js = m.G36
	jt = *(*int32)(unsafe.Add(a, uint32(js)+44))
	ju = m.T0[jt].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bm = ju
aE:
	if bm != 0 {
		R = bm
		goto I
	}
	gc = 70
	gd = 0
	ge = b
	goto U
cL:
	jv = m.G35
	if b4 == jv {
		jw = m.G35
		jx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
		jy = m.T0[jx].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bm = jy
		goto aE
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[333])))
	jB = m.Env.PyObject_Format(m, b, jA)
	a = m.M
	bm = jB
	goto aE
aF:
	eu = m.G1
	Fn8852(m, eu+104855, 74, eu+2948)
	a = m.M
	g3 = c
	g4 = d
	goto bP
cg:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cM
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, dI, jF)
	a = m.M
	if jG == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	dJ = Fn8853(m, b5)
	a = m.M
	if dJ == 0 {
		goto aF
	}
	J = dJ
	goto an
ch:
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[333])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jK = m.G17
	if jJ == jK {
		k = bn
		goto aG
	}
	dL = Fn8894(m, bn, jI)
	a = m.M
	if dL != 0 {
		k = dL
		goto aG
	}
	az = 0
	aA = dK
	aB = J
	goto C
aG:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto aH
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	jL = m.G1
	dO = 74
	bo = m.Env.PyObject_Repr(m, b)
	a = m.M
	if bo == 0 {
		a8 = k
		a9 = dO
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[333])))
	jN = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jO = m.G17
	if jN == jO {
		t = bo
		goto cN
	}
	dP = Fn8894(m, bo, jM)
	a = m.M
	if dP == 0 {
		a8 = k
		a9 = dO
		goto Q
	}
	t = dP
cN:
	b6 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = t
	jR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = 25
	dR = jR + jS + b7
	dS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dT = 31
	dU = 2
	dV = 7
	dW = dS<<(uint(b7)%32)>>(uint(dT)%32) + int32(uint32(dS)>>(uint(dU)%32))&dV | (dQ<<(uint(b7)%32)>>(uint(dT)%32) + int32(uint32(dQ)>>(uint(dU)%32))&dV)
	dX = 4
	if dW < dX {
		goto cO
	}
	b8 = dX
cP:
	jT = *(*int32)(unsafe.Add(a, uint32(b6+443280+b8<<2)))
	s = m.Env.PyUnicode_New(m, dR, jT)
	a = m.M
	if s == 0 {
		az = k
		aA = 74
		aB = t
		goto C
	}
	bp = b8 >> 1
	dY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dY&32 == 0 {
		goto cQ
	}
	if dY&64 != 0 {
		goto cR
	}
	dZ = 28
cS:
	d0 = s + dZ
cT:
	d1 = int32(base.Ui32(int32(2147483647)) >> (uint(bp) % 32))
	if d1 < dR {
		goto aI
	}
	d2 = 0
	b9 = d2
	as = d2
cU:
	aP = *(*int32)(unsafe.Add(a, uint32(c+112+b9)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == 0 {
		d7 = as
		goto cV
	}
	if d1-aQ < as {
		goto aI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if ca&32 == 0 {
		goto cW
	}
	if ca&64 != 0 {
		goto cX
	}
	d3 = 28
cY:
	d4 = aP + d3
cZ:
	if int32(uint32(ca)>>2)&7 != int32(1)<<(uint(bp)%32) {
		goto c0
	}
	d5 = aQ << (uint(bp) % 32)
	if d5 == 0 {
		goto aJ
	}
	base.MemoryCopy(m, int32(int64(d0)+int64(as<<(uint(bp)%32))), d4, d5)
aJ:
	d7 = aQ + as
cV:
	d8 = b9 + 4
	if d8 != 16 {
		b9 = d8
		as = d7
		goto cU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto aK
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eb {
		goto aL
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ec
	if ec != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	jX = m.G4
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	u = Fn8872(m, jY, c+108)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	ef = 74
	if u == 0 {
		ao = c
		ap = ef
		aq = d
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	if eh&1073741824 == 0 {
		goto c1
	}
	m.Env.PyErr_SetObject(m, eg, u)
	a = m.M
f:
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		ao = c
		ap = ef
		aq = d
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	et = 74
	if es != 0 {
		ao = c
		ap = et
		aq = d
		goto d
	}
	gY = u
	gZ = c
	g0 = et
	g1 = d
	goto bO
cO:
	b8 = dW
	goto cP
cQ:
	jU = *(*int32)(unsafe.Add(a, uint32(s)+28))
	d0 = jU
	goto cT
cR:
	dZ = 20
	goto cS
c1:
	if -1 < eh {
		goto aN
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if j2&64 == 0 {
		goto aN
	}
	el = 0
	aR = m.Env.PyTuple_New(m, el)
	a = m.M
	if aR == el {
		goto f
	}
	at = m.Env.PyObject_Call(m, u, aR, int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if at == 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if j3&64 != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eo
	j4 = m.G1
	j5 = m.G10
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+114090, c)
	a = m.M
c3:
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		al = k
		am = 74
		an = t
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	ek = 74
	if ej != 0 {
		al = k
		am = ek
		an = t
		goto h
	}
	gQ = k
	gR = ek
	gS = t
	gT = s
	goto bN
aI:
	jZ = m.G1
	j0 = m.G44
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+63051)
	a = m.M
	goto aP
cW:
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	d4 = jV
	goto cZ
cX:
	d3 = 20
	goto cY
c0:
	d6 = 0
	jW = m.Env.PyUnicode_CopyCharacters(m, s, as, aP, d6, aQ)
	a = m.M
	if jW < d6 {
		goto aP
	}
	goto aJ
c2:
	m.Env.PyErr_SetObject(m, u, at)
	a = m.M
	goto c3
aN:
	j8 = m.G1
	j9 = m.G10
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+49744)
	a = m.M
	goto f
cf:
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	ey = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kd
	S = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[343])))
	if S != 0 {
		goto c4
	}
	eH = au
	eI = d
c5:
	n = eH
	o = ev
	p = eI
	q = 0
	r = b
	goto b
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eJ {
		goto aR
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eK
	if eK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	cb = 0
	eL = 71
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[344])))
	K = Fn8848(m, kh)
	a = m.M
	if K == cb {
		a2 = eL
		a3 = cb
		goto i
	}
	ki = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[345])))
	kj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eN == 0 {
		goto c7
	}
	kk = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, K, eM)
	a = m.M
	aS = kk
c8:
	if aS == 0 {
		bt = eL
		bu = K
		bv = cb
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto aS
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eP
	if eP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eQ {
		f = c
		g = d
		h = aS
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	if eR != 0 {
		f = c
		g = d
		h = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aS
	goto a
c4:
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
c9:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[346])))
	bq = m.Env.PyObject_VectorcallMethod(m, kf, c+112, int32(-2147483646), S)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aT
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto aU
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	if bq != 0 {
		goto c6
	}
	eG = 0
	eH = eG
	eI = eG
	goto c5
c7:
	kl = m.Env.PyObject_GetAttr(m, K, eM)
	a = m.M
	aS = kl
	goto c8
ce:
	eU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eU {
		goto aW
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eV
	if eV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	eW = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ko
	U = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[343])))
	if U != 0 {
		goto da
	}
	e5 = d
	e6 = av
db:
	n = e5
	o = eT
	p = 0
	q = e6
	r = b
	goto b
dc:
	e7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e7 {
		goto aX
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e8
	if e8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aX:
	e9 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[329])))
	cc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[344])))
	ks = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cc, ks)
	a = m.M
	if aT == 0 {
		goto dd
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fa {
		D = aT
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fa + 1
	D = aT
aY:
	kw = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[347])))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fe == 0 {
		goto de
	}
	ky = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, D, fd)
	a = m.M
	aU = ky
df:
	if aU != 0 {
		goto dg
	}
	bt = 66
	bu = D
	bv = 0
	goto q
da:
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eX + 1
dh:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[346])))
	br = m.Env.PyObject_VectorcallMethod(m, kq, c+112, int32(-2147483646), U)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto a0
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a0:
	e2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	if br != 0 {
		goto dc
	}
	e4 = 0
	e5 = e4
	e6 = e4
	goto db
a2:
	a2 = 66
	a3 = 0
	goto i
dd:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto di
	}
	kt = m.G11
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, fb, ku)
	a = m.M
	if kv == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	fc = Fn8853(m, cc)
	a = m.M
	if fc == 0 {
		goto a2
	}
	D = fc
	goto aY
de:
	kz = m.Env.PyObject_GetAttr(m, D, fd)
	a = m.M
	aU = kz
	goto df
dg:
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ff {
		goto a3
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fg
	if fg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	fh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fh {
		f = c
		g = d
		h = aU
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	if fi != 0 {
		f = c
		g = d
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aU
	goto a
bZ:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto a4
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	fp = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kC
	W = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[343])))
	if W != 0 {
		goto dj
	}
	fy = aw
	fz = d
dk:
	n = 0
	o = fm
	p = fy
	q = fz
	r = b
	goto b
dl:
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fA {
		goto a5
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fB
	if fB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a5:
	fC = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[329])))
	cd = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[335])))
	kG = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cd, kG)
	a = m.M
	if aV == 0 {
		goto dm
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fD {
		E = aV
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fD + 1
	E = aV
a6:
	kK = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[336])))
	kL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fH == 0 {
		goto dn
	}
	kM = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, E, fG)
	a = m.M
	l = kM
do:
	ce = 0
	cf = 60
	if l == ce {
		bt = cf
		bu = E
		bv = ce
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto a7
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	kO = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[339])))
	kP = m.G5
	if aW != kP {
		goto dp
	}
	kQ = m.G5
	if l != kQ {
		goto x
	}
	aX = 1
y:
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto a8
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	k0 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[329])))
	if aX == 0 {
		goto dq
	}
	k1 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[344])))
	k2 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, fP, ci, k2)
	a = m.M
	if aY == 0 {
		goto dr
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fQ {
		G = aY
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fQ + 1
	G = aY
a9:
	k6 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[348])))
	k7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fU == 0 {
		goto ds
	}
	k8 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, G, fT)
	a = m.M
	aZ = k8
dt:
	if aZ != 0 {
		goto du
	}
	f9 = G
	ga = 61
	gb = 0
	goto ab
dj:
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fq + 1
dv:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[346])))
	bs = m.Env.PyObject_VectorcallMethod(m, kE, c+112, int32(-2147483646), W)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto ba
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ba:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto bb
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bb:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto bc
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fw
	if fw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bc:
	if bs != 0 {
		goto dl
	}
	fx = 0
	fy = fx
	fz = fx
	goto dk
dm:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto dw
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fE, kI)
	a = m.M
	if kJ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	fF = Fn8853(m, cd)
	a = m.M
	if fF == 0 {
		goto aa
	}
	E = fF
	goto a6
dn:
	kN = m.Env.PyObject_GetAttr(m, E, fG)
	a = m.M
	l = kN
	goto do
dx:
	kZ = m.Env.PyUnicode_Equal(m, l, aW)
	a = m.M
	aX = base.B2i32(kZ != 0)
	goto y
x:
	F = m.Env.PyObject_RichCompare(m, l, aW, int32(2))
	a = m.M
	if F != 0 {
		goto dy
	}
	f9 = l
	ga = cf
	gb = 0
	goto ab
dp:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kR = m.G35
	if cg == kR {
		goto x
	}
	kS = m.G36
	if cg != kS {
		goto dz
	}
	if l != aW {
		goto x
	}
	aX = 1
	goto y
dz:
	kT = m.G17
	if cg != kT {
		goto x
	}
	if l != aW {
		goto dx
	}
	aX = 1
	goto y
dy:
	kU = m.G31
	if F == kU {
		goto bd
	}
	kV = m.G30
	if F == kV {
		goto bd
	}
	kW = m.G5
	if F != kW {
		goto dA
	}
bd:
	kX = m.G31
	ch = base.B2i32(F == kX)
dB:
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto be
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
be:
	fM = 0
	if fM <= ch {
		aX = ch
		goto y
	}
	cl = l
	cm = cf
	cn = fM
	co = b
	goto D
dA:
	kY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ch = kY
	goto dB
dq:
	la = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[349])))
	lb = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, fP, cj, lb)
	a = m.M
	if a0 == 0 {
		goto dC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fZ {
		H = a0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ + 1
	H = a0
bf:
	lf = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[348])))
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if f3 == 0 {
		goto dD
	}
	lh = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, H, f2)
	a = m.M
	a1 = lh
dE:
	if a1 != 0 {
		goto dF
	}
	bt = 62
	bu = H
	bv = ce
	goto q
dr:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto dG
	}
	k3 = m.G11
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, fR, k4)
	a = m.M
	if k5 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	fS = Fn8853(m, ci)
	a = m.M
	if fS == 0 {
		goto ac
	}
	G = fS
	goto a9
ds:
	k9 = m.Env.PyObject_GetAttr(m, G, fT)
	a = m.M
	aZ = k9
	goto dt
du:
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bg:
	fX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fX {
		f = c
		g = d
		h = aZ
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	if fY != 0 {
		f = c
		g = d
		h = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aZ
	goto a
dC:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto dH
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, f0, ld)
	a = m.M
	if le == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	f1 = Fn8853(m, cj)
	a = m.M
	if f1 == 0 {
		goto ad
	}
	H = f1
	goto bf
dD:
	li = m.Env.PyObject_GetAttr(m, H, f2)
	a = m.M
	a1 = li
	goto dE
dF:
	f4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f4 {
		goto bh
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f5
	if f5 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bh:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f6 {
		f = c
		g = d
		h = a1
		goto a
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	if f7 != 0 {
		f = c
		g = d
		h = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = a1
	goto a
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto bi
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	gi = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ll
	Y = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[343])))
	if Y == 0 {
		cl = ax
		cm = ck
		cn = d
		co = e
		goto D
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj + 1
dI:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[346])))
	bw = m.Env.PyObject_VectorcallMethod(m, ln, c+112, int32(-2147483646), Y)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gk {
		goto bj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gl
	if gl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gm {
		goto bk
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gn
	if gn != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bk:
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto bl
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bl:
	if bw != 0 {
		goto bQ
	}
	gr = 0
	cl = gr
	cm = ck
	cn = gr
	co = e
	goto D
bm:
	gF = 57
	gG = 0
	gH = e
	goto R
bR:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dJ
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, gw, lr)
	a = m.M
	if ls == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gx = Fn8853(m, cp)
	a = m.M
	if gx == 0 {
		goto bm
	}
	I = gx
	goto T
bS:
	lw = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	a5 = lw
	goto bT
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gB {
		goto bn
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gC
	if gC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bn:
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gD {
		f = c
		g = d
		h = a5
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gE
	if gE != 0 {
		f = c
		g = d
		h = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = d
	h = a5
	goto a
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var il, b, dl, im, br, dm, b6, dn, b7, do, b8, in, io, b9, dp, ca int32
	var dq, bs, ip, iq, ir, cb, is, it, dr, cc, cd, ds, iu, dt, du, ce int32
	var ak, al, iv, iw, ix, iy, dv, E, h, dw, dx, iz, iA, q, dy, dz int32
	var cf, dA, iB, iC, iD, iE, dB, dC, dD, dE, dF, dG, iF, cg, dH, iG int32
	var iH, bt, dI, dJ, j, dK, dL, iI, iJ, ch, i, dM, dN, iK, iL, dO int32
	var iM, dP, iN, iO, bu, aH, dQ, ci, dR, iP, dS, dT, dU, dV, dW, d int32
	var cj, iQ, iR, dX, iS, dY, iT, dZ, iU, iV, am, d0, d1, iW, iX, d2 int32
	var iY, d3, iZ, i0, F, i1, d4, i2, d5, i3, i4, r, d6, d7, i5, i6 int32
	var i7, i8, d8, d9, ea, eb, ec, i9, ed, ja, ee, jb, jc, G, ef, jd int32
	var eg, je, eh, jf, jg, ac, ei, ej, ek, jh, ji, jj, el, em, en, aI int32
	var eo, ep, e, eq, jk, g, er, jl, bv, aJ, jm, es, et, bw, aK, ck int32
	var eu, f, jn, c, ev, ew, ex, cl, ey, bx, jo, aL, jp, jq, cm, jr int32
	var js, jt, ju, ez, H, jv, jw, jx, jy, jz, cn, eA, eB, eC, eD, jA int32
	var jB, aM, jC, jD, co, jE, jF, jG, eE, I, jH, jI, jJ, jK, jL, cp int32
	var eF, eG, eH, jM, aN, eI, eJ, eK, eL, eM, eN, jN, jO, jP, jQ, by int32
	var bz, bA, eO, eP, jR, aO, jS, jT, cq, jU, jV, jW, jX, eQ, J, jY int32
	var jZ, j0, j1, j2, cr, eR, eS, eT, eU, j3, aP, j4, j5, cs, j6, j7 int32
	var j8, j9, eV, K, ka, kb, kc, kd, ke, ct, eW, eX, eY, eZ, e0, kf int32
	var cu, kg, aQ, e1, e2, kh, ki, kj, e3, L, kk, e4, kl, e5, km, kn int32
	var N, cv, e6, e7, e8, ko, kp, cw, cx, e9, fa, fb, fc, aR, fd, fe int32
	var an, kq, ff, ao, fg, fh, fi, fj, bB, kr, ks, k, fk, fl, fm, fn int32
	var kt, cy, fo, ku, kv, fp, cz, fq, fr, kw, ap, kx, cA, ky, fs, kz int32
	var cB, kA, kB, kC, kD, kE, kF, kG, cC, kH, aS, ft, fu, kI, kJ, fv int32
	var fw, kK, fx, cD, kL, aT, fy, fz, kM, kN, fA, fB, kO, fC, l, fD int32
	var kP, fE, cE, fF, fG, cF, fH, fI, kQ, fJ, cG, fK, fL, fM, fN, fO int32
	var kR, cH, kS, aU, fP, fQ, kT, kU, kV, fR, O, kW, fS, kX, fT, kY int32
	var kZ, P, cI, fU, fV, k0, k1, cJ, cK, fW, fX, fY, fZ, aq, f0, f1 int32
	var aV, k2, f2, ar, f3, f4, f5, f6, bC, k3, k4, n, f7, f8, f9, ga int32
	var k5, cL, gb, k6, k7, gc, cM, gd, ge, k8, as, k9, cN, la, gf, lb int32
	var cO, lc, ld, le, lf, lg, lh, li, cP, lj, aW, gg, gh, lk, ll, gi int32
	var gj, lm, gk, cQ, ln, aX, gl, gm, lo, lp, gn, gp, lq, gq, o, gr int32
	var lr, gs, gt, gu, gv, gw, gx, ls, lt, lu, lv, gy, gz, gA, gB, gC int32
	var gD, cR, gE, gF, cS, gG, gH, gI, gJ, cT, cU, p, cV, lw, gK, lx int32
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, bD, s, ad, cW, lI, gL int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, aY, aa, lV, lW int32
	var gM, gN, lX, lY, cX, gO, gP, gQ, gR, Q, gS, gT, gU, gV, gW, bE int32
	var gX, lZ, l4, cY, gY, gZ, ae, af, g0, g1, g2, g3, g4, g5, g6, aZ int32
	var g7, g8, g9, ha, at, hb, l5, au, av, hc, hd, he, l6, cZ, l7, a0 int32
	var hf, hg, l8, l9, ma, hh, R, mb, hi, mc, hj, md, me, t, hk, hl int32
	var mf, mg, aw, c0, mh, mi, c1, c2, hm, hn, ho, hp, hq, ax, hr, ag int32
	var mj, ah, hs, bF, ht, hu, hv, hw, hx, hy, hz, hA, c3, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, c4, c5, c6, c7, bG, S, T, U, V, W int32
	var X, Y, Z, hK, u, v, w, x, y, z, A, B, C, D, hL, hM int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, hN, hO, ba, bb, bc, bd, be, bf, ai, bg, hP, hQ, bH, bI int32
	var bJ, bK, bL, bM, bN, hR, hS, bO, bP, bQ, bR, aj, bS, hT, hU, bT int32
	var c8, c9, da, db, hV, bU, bV, bW, bX, bY, bZ, dc, dd, de, df, dg int32
	var dh, di, dj, dk, hW, bh, bi, ab, bj, bk, bl, bm, bn, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, b0, h7, h8, h9, ia, b1, ib, ic, b2 int32
	var id, ie, bo, b3, mk, ml, mm, b4, ig, ih, b5, ii, ij, ik, bp, bq int32
	var mn int64
	_, _, _ = ir, lv, mm
	il = m.G0
	b = il - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	dl = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = im
	mn = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mn
	if l3 == 0 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto i
	}
	if br == 0 {
		goto Z
	}
	dm = l1 + l2<<2
	switch l2 {
	case 0:
		goto bd
	case 1:
		goto aa
	case 2:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs + 39659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs + 30434
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, bs+123345, b+16)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b5 == 0 {
		goto x
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ii {
		goto x
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ij
	if ij != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
x:
	ik = m.G1
	Fn8947(m, ik+39625, 1851, ik+967)
	a = m.M
	bp = b
	bq = 0
k:
	m.G0 = bp + 112
	return bq
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == 0 {
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ig {
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ih
	if ih != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3 + 39659
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3 + 30434
	mk = m.G10
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, b3+123345, b+48)
	a = m.M
	goto i
bg:
	bo = ak + 2
	goto h
bh:
	bo = ak + 3
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dw + 1
bi:
	dx = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	q = m.Env.PyObject_VectorcallMethod(m, iA, b+96, int32(-2147483646), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cf = 0
	if q != 0 {
		goto bj
	}
	dA = 0
	dD = dA
	dE = 1866
	dF = dA
bk:
	c8 = dD
	c9 = dE
	da = dF
	db = 0
ac:
	hV = 0
	bU = c8
	bV = hV
	bW = c9
	bX = da
	bY = db
	bZ = hV
y:
	dc = bU
	dd = bV
	de = b
	df = bW
	dg = cf
	dh = bX
	di = bY
	dj = bZ
	dk = 0
ad:
	hW = m.G1
	Fn8947(m, hW+39625, df, hW+967)
	a = m.M
	bh = dc
	bi = dd
	ab = de
	bj = dg
	bk = dh
	bl = di
	bm = dj
	bn = dk
bl:
	if bh == 0 {
		goto z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hX {
		goto z
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hY
	if hY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	if bk == 0 {
		goto A
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hZ {
		goto A
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h0
	if h0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	if bl == 0 {
		goto B
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h1 {
		goto B
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h2
	if h2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	if bm == 0 {
		goto C
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h3 {
		goto C
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = h4
	if h4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	if bi == 0 {
		goto D
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h5 {
		goto D
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h6
	if h6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
D:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	if b0 == 0 {
		goto E
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto E
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	if bn == 0 {
		goto F
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h9 {
		goto F
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ia
	if ia != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if b1 == 0 {
		goto G
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		goto G
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	if b2 == 0 {
		bp = ab
		bq = bj
		goto k
	}
	id = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < id {
		bp = ab
		bq = bj
		goto k
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ie
	if ie != 0 {
		bp = ab
		bq = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bp = ab
	bq = bj
	goto k
ae:
	dr = (2 - l2) & 3
	if dr == 0 {
		ce = l2
		goto bm
	}
	cc = l2
	cd = b + 72 + l2<<2
	ds = dr
bn:
	iu = *(*int32)(unsafe.Add(a, uint32(cd)))
	if iu == 0 {
		bo = cc
		goto h
	}
	dt = cc + 1
	du = ds + -1
	if du != 0 {
		cc = dt
		cd = cd + 4
		ds = du
		goto bn
	}
	ce = dt
bm:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = ce
	al = b + 72 + ce<<2
bo:
	iv = *(*int32)(unsafe.Add(a, uint32(al)))
	if iv == 0 {
		bo = ak
		goto h
	}
	iw = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if iw != 0 {
		goto bp
	}
	bo = ak + 1
	goto h
bd:
	cb = 0
	is = m.G1
	it = Fn9245(m, l3, dm, b+96, cb, b+72, l2, br, is+39659, cb)
	a = m.M
	if it < cb {
		goto i
	}
	goto ae
Z:
	if l2 != 2 {
		goto bf
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dq {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dq + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	goto l
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < do {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = do + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = 0
	in = m.G1
	io = Fn9245(m, l3, dm, b+96, b8, b+72, l2, br, in+39659, b8)
	a = m.M
	if io < b8 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ae
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	goto aa
bp:
	ix = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if ix == 0 {
		goto bg
	}
	iy = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if iy == 0 {
		goto bh
	}
	dv = ak + 4
	if dv != 2 {
		ak = dv
		al = al + 16
		goto bo
	}
	goto l
af:
	if dG == 0 {
		goto bu
	}
	j = q
H:
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dK + 1
bv:
	dL = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	ch = 0
	i = m.Env.PyObject_VectorcallMethod(m, iJ, b+96, int32(-2147483646), ch)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ag
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if i != 0 {
		goto bw
	}
	c8 = j
	c9 = 1870
	da = 0
	db = ch
	goto ac
bj:
	iB = m.G31
	if q == iB {
		goto ah
	}
	iC = m.G30
	if q == iC {
		goto ah
	}
	iD = m.G5
	if q != iD {
		goto bx
	}
ah:
	iE = m.G31
	dG = base.B2i32(q == iE)
	goto af
bx:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dB <= dC {
		dG = dC
		goto af
	}
	dD = q
	dE = 1867
	dF = dB
	goto bk
bu:
	iF = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[355])))
	dH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dH {
		bt = cg
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dH + 1
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[355])))
	bt = iH
by:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		j = bt
		goto H
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		j = bt
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = bt
	goto H
bw:
	iK = m.G5
	if i == iK {
		goto bz
	}
	iL = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[356])))
	iM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if dP == 0 {
		goto bA
	}
	iN = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, i, dO)
	a = m.M
	bu = iN
bB:
	if bu != 0 {
		goto bC
	}
	c8 = j
	c9 = 1872
	da = i
	db = ch
	goto ac
m:
	bU = j
	bV = cj
	bW = bT
	bX = i
	bY = d
	bZ = 0
	goto y
n:
	if aj == 0 {
		goto I
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hT {
		goto I
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hU
	if hU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	dc = j
	dd = bO
	de = b
	df = bP
	dg = cf
	dh = i
	di = bQ
	dj = bR
	dk = bS
	goto ad
ai:
	hR = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hR {
		bO = bI
		bP = bJ
		bQ = bK
		bR = bL
		aj = bM
		bS = bN
		goto n
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hS
	if hS != 0 {
		bO = bI
		bP = bJ
		bQ = bK
		bR = bL
		aj = bM
		bS = bN
		goto n
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	bO = bI
	bP = bJ
	bQ = bK
	bR = bL
	aj = bM
	bS = bN
	goto n
o:
	if ai == 0 {
		goto J
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hP {
		goto J
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hQ
	if hQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	if ba == 0 {
		bO = bb
		bP = bc
		bQ = bd
		bR = be
		aj = bf
		bS = bg
		goto n
	}
	bH = ba
	bI = bb
	bJ = bc
	bK = bd
	bL = be
	bM = bf
	bN = bg
	goto ai
p:
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		ba = ay
		bb = az
		bc = aB
		bd = aC
		be = aD
		bf = aE
		ai = aF
		bg = aG
		goto o
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		ba = ay
		bb = az
		bc = aB
		bd = aC
		be = aD
		bf = aE
		ai = aF
		bg = aG
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ba = ay
	bb = az
	bc = aB
	bd = aC
	be = aD
	bf = aE
	ai = aF
	bg = aG
	goto o
q:
	if a3 == 0 {
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		ai = a8
		bg = a9
		goto o
	}
	ay = a1
	az = a2
	aA = a3
	aB = a4
	aC = a5
	aD = a6
	aE = a7
	aF = a8
	aG = a9
	goto p
b:
	hL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hL {
		a1 = u
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hM
	if hM != 0 {
		a1 = u
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a1 = u
	a2 = w
	a3 = x
	a4 = y
	a5 = z
	a6 = A
	a7 = B
	a8 = C
	a9 = D
	goto q
a:
	hK = 0
	u = hK
	v = S
	w = T
	x = U
	y = V
	z = W
	A = X
	B = hK
	C = Y
	D = Z
	goto b
K:
	bG = 0
	S = c4
	T = bG
	U = bG
	V = c5
	W = c6
	X = c7
	Y = bG
	Z = bG
	goto a
L:
	cj = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[357])))
	dX = m.Env.PySequence_Contains(m, h, iR)
	a = m.M
	if cj <= dX {
		goto bD
	}
	bT = 1876
	goto m
bz:
	dU = m.G30
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < dV {
		d = dU
		goto L
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV + 1
	d = dW
	goto L
bA:
	iO = m.Env.PyObject_GetAttr(m, i, dO)
	a = m.M
	bu = iO
	goto bB
bC:
	aH = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aH == 0 {
		dQ = 0
		c4 = bu
		c5 = 1872
		c6 = dQ
		c7 = dQ
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dR {
		dS = ci
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dR + 1
	iP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dS = iP
bE:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dT + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = i
	d = aH
	goto L
bD:
	if dX != 0 {
		goto d
	}
	iS = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[358])))
	iT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if dZ == 0 {
		goto bG
	}
	iU = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, E, dY)
	a = m.M
	am = iU
bH:
	if am != 0 {
		goto bI
	}
	bT = 1877
	goto m
d:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto bJ
	}
	bT = 1882
	goto m
bG:
	iV = m.Env.PyObject_GetAttr(m, E, dY)
	a = m.M
	am = iV
	goto bH
bI:
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	iW = m.G5
	if am == iW {
		goto d
	}
	iX = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[358])))
	iY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if d3 == 0 {
		goto bK
	}
	iZ = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, E, d2)
	a = m.M
	F = iZ
bL:
	if F != 0 {
		goto bM
	}
	bT = 1878
	goto m
bK:
	i0 = m.Env.PyObject_GetAttr(m, E, d2)
	a = m.M
	F = i0
	goto bL
bM:
	i1 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[359])))
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if d5 == 0 {
		goto bN
	}
	i3 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, F, d4)
	a = m.M
	r = i3
bO:
	if r != 0 {
		goto bP
	}
	el = F
	em = 1878
	en = 0
bQ:
	aI = 0
	ay = aI
	az = aI
	aA = el
	aB = em
	aC = d
	aD = aI
	aE = en
	aF = aI
	aG = aI
	goto p
bN:
	i4 = m.Env.PyObject_GetAttr(m, F, d4)
	a = m.M
	r = i4
	goto bO
bR:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ep
	if ep != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	i5 = m.G31
	if r == i5 {
		goto al
	}
	i6 = m.G30
	if r == i6 {
		goto al
	}
	i7 = m.G5
	if r != i7 {
		goto bS
	}
al:
	i8 = m.G31
	ea = base.B2i32(r == i8)
bT:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	if ea == 0 {
		goto d
	}
	i9 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[358])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if ee == 0 {
		goto bU
	}
	jb = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, E, ed)
	a = m.M
	G = jb
bV:
	if G != 0 {
		goto bW
	}
	ef = 0
	bU = j
	bV = ef
	bW = 1880
	bX = i
	bY = d
	bZ = ef
	goto y
bS:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bT
	}
	c4 = r
	c5 = 1878
	c6 = d
	c7 = d8
	goto K
bU:
	jc = m.Env.PyObject_GetAttr(m, E, ed)
	a = m.M
	G = jc
	goto bV
bW:
	jd = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[359])))
	je = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if eh == 0 {
		goto bX
	}
	jf = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, G, eg)
	a = m.M
	ac = jf
bY:
	if ac != 0 {
		goto bZ
	}
	c4 = G
	c5 = 1880
	c6 = d
	c7 = 0
	goto K
bX:
	jg = m.Env.PyObject_GetAttr(m, G, eg)
	a = m.M
	ac = jg
	goto bY
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ek = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[360])))
	jj = m.Env.PyObject_SetItem(m, h, ji, ac)
	a = m.M
	if ek <= jj {
		goto bR
	}
	el = ac
	em = 1879
	en = ek
	goto bQ
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eq + 1
b0:
	jk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jk))) = j
	g = m.Env.PySequence_List(m, h)
	a = m.M
	if g == 0 {
		bU = j
		bV = cj
		bW = 1883
		bX = i
		bY = d
		bZ = e
		goto y
	}
	er = 0
	jl = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(er <= jl) {
		bv = 0
		ay = bv
		az = bv
		aA = g
		aB = 1883
		aC = d
		aD = e
		aE = er
		aF = bv
		aG = bv
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
	if aJ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	jm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jm {
		goto b1
	}
	es = 0
	au = es
	av = es
b2:
	hc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hc {
		goto ao
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	he = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[361])))
	cZ = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[362])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, cZ, l7)
	a = m.M
	if a0 == 0 {
		goto b3
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hf {
		R = a0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf + 1
	R = a0
ap:
	mb = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[363])))
	mc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if hj == 0 {
		goto b4
	}
	md = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, R, hi)
	a = m.M
	t = md
b5:
	if t != 0 {
		goto b6
	}
	bH = R
	bI = au
	bJ = 1899
	bK = d
	bL = e
	bM = 0
	bN = av
	goto ai
b1:
	et = b + 88
	bw = 0
	aK = bw
	ck = bw
	eu = bw
	f = bw
b7:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(jn+ck)))
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
b8:
	if aK == 0 {
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto N
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		bx = cl
		goto b9
	}
	ey = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	bx = ey
b9:
	jo = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[352])))
	jp = m.G5
	if aL != jp {
		goto ca
	}
	jq = m.G5
	if c != jq {
		goto r
	}
	aZ = bx
O:
	if 1073741823 < aZ {
		at = f
		goto s
	}
	g7 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 != 0 {
		at = f
		goto s
	}
	g8 = c
	g9 = f
cb:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	ha = g9
cc:
	at = ha
s:
	hb = eu + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hb < l5 {
		aK = c
		ck = ck + 4
		eu = hb
		f = at
		goto b7
	}
	au = c
	av = at
	goto b2
aq:
	S = g
	T = c
	U = c
	V = g6
	W = d
	X = e
	Y = 0
	Z = f
	goto a
ar:
	S = g
	T = c
	U = c
	V = g4
	W = d
	X = e
	Y = g5
	Z = f
	goto a
as:
	if eD == 0 {
		goto cd
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = jA
	goto O
r:
	ez = 1884
	H = m.Env.PyObject_RichCompare(m, c, aL, int32(2))
	a = m.M
	if H == 0 {
		g6 = ez
		goto aq
	}
	jv = m.G31
	if H == jv {
		goto at
	}
	jw = m.G30
	if H == jw {
		goto at
	}
	jx = m.G5
	if H != jx {
		goto ce
	}
at:
	jy = m.G31
	cn = base.B2i32(H == jy)
cf:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	eC = 0
	if cn < eC {
		g4 = ez
		g5 = eC
		goto ar
	}
	eD = cn
	goto as
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jr = m.G35
	if cm == jr {
		goto r
	}
	js = m.G36
	if cm != js {
		goto cg
	}
	if c == aL {
		aZ = bx
		goto O
	}
	goto r
cg:
	jt = m.G17
	if cm != jt {
		goto r
	}
	if c == aL {
		aZ = bx
		goto O
	}
	ju = m.Env.PyUnicode_Equal(m, c, aL)
	a = m.M
	eD = base.B2i32(ju != 0)
	goto as
ce:
	jz = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	cn = jz
	goto cf
cd:
	jB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[354])))
	jC = m.G5
	if aM != jC {
		goto ch
	}
	jD = m.G5
	if c != jD {
		goto t
	}
	aN = 1
u:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if aN != 0 {
		at = f
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+52))
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	if eM == 0 {
		goto aw
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if eN == 0 {
		goto aw
	}
	jN = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	by = jN
ax:
	bz = 0
	if by != 0 {
		goto ci
	}
	ae = 1886
	af = f
e:
	g0 = 0
	g1 = ae
	g2 = af
cj:
	g3 = 0
	u = g3
	v = g
	w = c
	x = g0
	y = g1
	z = d
	A = e
	B = bz
	C = g3
	D = g2
	goto b
ck:
	jM = m.Env.PyUnicode_Equal(m, c, aM)
	a = m.M
	aN = base.B2i32(jM != 0)
	goto u
t:
	eE = 1884
	I = m.Env.PyObject_RichCompare(m, c, aM, int32(2))
	a = m.M
	if I == 0 {
		g6 = eE
		goto aq
	}
	jH = m.G31
	if I == jH {
		goto ay
	}
	jI = m.G30
	if I == jI {
		goto ay
	}
	jJ = m.G5
	if I != jJ {
		goto cl
	}
ay:
	jK = m.G31
	cp = base.B2i32(I == jK)
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	eH = 0
	if cp < eH {
		g4 = eE
		g5 = eH
		goto ar
	}
	aN = cp
	goto u
ch:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = m.G35
	if co == jE {
		goto t
	}
	jF = m.G36
	if co != jF {
		goto cn
	}
	if c != aM {
		goto t
	}
	aN = 1
	goto u
cn:
	jG = m.G17
	if co != jG {
		goto t
	}
	if c != aM {
		goto ck
	}
	aN = 1
	goto u
cl:
	jL = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cp = jL
	goto cm
aw:
	if eL == 0 {
		goto co
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if jO != 0 {
		jP = Fn9273(m, h, c)
		a = m.M
		by = jP
		goto ax
	}
co:
	jQ = Fn9274(m, h, c)
	a = m.M
	by = jQ
	goto ax
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if bA == 0 {
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eO {
		goto P
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eP
	if eP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
P:
	jR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[357])))
	jS = m.G5
	if aO != jS {
		goto cp
	}
	jT = m.G5
	if c != jT {
		goto v
	}
Q:
	fO = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[361])))
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[364])))
	kS = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cH, kS)
	a = m.M
	if aU == 0 {
		goto cq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fP {
		O = aU
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP + 1
	O = aU
aA:
	kW = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[365])))
	kX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fT == 0 {
		goto cr
	}
	kY = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, O, fS)
	a = m.M
	P = kY
cs:
	cI = 1888
	if P == 0 {
		gy = O
		gz = cI
		gA = bz
		gB = f
		goto aB
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto aC
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	k0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k1 = m.G43
	if k0 == k1 {
		goto ct
	}
	aq = 0
	f0 = -2147483647
	f1 = et
	aV = P
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k2
	f2 = 0
	ar = Fn8957(m, aV, f1, f0, f2)
	a = m.M
	if aq == f2 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f3 {
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f4
	if f4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f5 {
		goto aD
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f6
	if f6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aD:
	bC = 0
	if ar == bC {
		gI = cI
		gJ = bC
		goto aE
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[366])))
	n = m.Env.PyUnicode_Join(m, k4, ar)
	a = m.M
	if n == 0 {
		S = g
		T = c
		U = ar
		V = cI
		W = d
		X = e
		Y = bC
		Z = f
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	if f == 0 {
		goto S
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	k5 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[367])))
	gb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gb {
		gc = cL
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gb + 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[367])))
	gc = k7
cv:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gd {
		goto aG
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aG:
	k8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[368])))
	if as == 0 {
		goto cw
	}
	k9 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[369])))
	if cN == 4 {
		goto cx
	}
	switch cN + -128 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
	}
	switch cN + -1 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
cz:
	cP = m.G1
	lj = m.G0
	aW = lj - 16
	m.G0 = aW
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[370])))
	if gg != 0 {
		gi = gg
		goto cD
	}
	gh = 0
	lk = Fn9411(m, cP+964316)
	a = m.M
	if lk < gh {
		gk = gh
		goto cE
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[370])))
	gi = ll
cD:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = n
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = gj
	lm = Fn8957(m, gi, aW+12, -2147483647, gj)
	a = m.M
	gk = lm
cE:
	m.G0 = aW + 16
	o = gk
f:
	if o != 0 {
		goto cF
	}
	S = g
	T = c
	U = 0
	V = 1890
	W = d
	X = e
	Y = bC
	Z = n
	goto a
aH:
	ae = 1888
	af = f
	goto e
c:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lw = m.G17
	if cV != lw {
		goto cG
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gK {
		s = c
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gK + 1
	s = c
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lI = m.G17
	if cW != lI {
		goto cH
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		aa = ad
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gL + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aY = lJ
T:
	if aY != 0 {
		aa = aY
		goto aJ
	}
	g0 = s
	g1 = 1897
	g2 = p
	goto cj
U:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	p = cU
	goto c
aE:
	S = g
	T = c
	U = 0
	V = gI
	W = d
	X = e
	Y = gJ
	Z = f
	goto a
cI:
	gD = Fn9460(m, b+108, o)
	a = m.M
	if gD != 0 {
		goto cJ
	}
	cR = 0
	u = cR
	v = g
	w = c
	x = cR
	y = 1890
	z = d
	A = e
	B = o
	C = cR
	D = n
	goto b
aB:
	gC = 0
	u = gy
	v = g
	w = c
	x = gC
	y = gz
	z = d
	A = e
	B = gA
	C = gC
	D = gB
	goto b
aK:
	gx = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ls
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, gx+30205, b)
	a = m.M
	gy = gs
	gz = gu
	gA = gv
	gB = gw
	goto aB
aL:
	S = g
	T = c
	U = fM
	V = fN
	W = d
	X = e
	Y = 0
	Z = f
	goto a
aM:
	if eU != 0 {
		goto Q
	}
	j3 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[360])))
	j4 = m.G5
	if aP != j4 {
		goto cK
	}
	j5 = m.G5
	if c != j5 {
		goto w
	}
V:
	e0 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[361])))
	cu = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[364])))
	kg = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cu, kg)
	a = m.M
	if aQ == 0 {
		goto cL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		L = aQ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e1 + 1
	L = aQ
aN:
	kk = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[365])))
	kl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if e5 == 0 {
		goto cM
	}
	km = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, L, e4)
	a = m.M
	N = km
cN:
	cv = 1892
	if N != 0 {
		goto cO
	}
	e6 = 0
	u = e6
	v = g
	w = c
	x = e6
	y = cv
	z = d
	A = e
	B = bz
	C = L
	D = f
	goto b
v:
	eQ = 1887
	J = m.Env.PyObject_RichCompare(m, c, aO, int32(2))
	a = m.M
	if J == 0 {
		ae = eQ
		af = f
		goto e
	}
	jY = m.G31
	if J == jY {
		goto aO
	}
	jZ = m.G30
	if J == jZ {
		goto aO
	}
	j0 = m.G5
	if J != j0 {
		goto cP
	}
aO:
	j1 = m.G31
	cr = base.B2i32(J == j1)
cQ:
	eR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eR {
		goto aP
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eS
	if eS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	eT = 0
	if cr < eT {
		fM = eT
		fN = eQ
		goto aL
	}
	eU = cr
	goto aM
cp:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jU = m.G35
	if cq == jU {
		goto v
	}
	jV = m.G36
	if cq != jV {
		goto cR
	}
	if c == aO {
		goto Q
	}
	goto v
cR:
	jW = m.G17
	if cq != jW {
		goto v
	}
	if c == aO {
		goto Q
	}
	jX = m.Env.PyUnicode_Equal(m, c, aO)
	a = m.M
	eU = base.B2i32(jX != 0)
	goto aM
cP:
	j2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cr = j2
	goto cQ
aQ:
	ae = 1892
	af = f
	goto e
cS:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = m.Env.PyObject_Repr(m, kQ)
	a = m.M
	if fJ != 0 {
		goto cT
	}
	ae = 1896
	af = f
	goto e
aR:
	if eZ == 0 {
		goto cS
	}
	goto V
w:
	eV = 1891
	K = m.Env.PyObject_RichCompare(m, c, aP, int32(2))
	a = m.M
	if K == 0 {
		ae = eV
		af = f
		goto e
	}
	ka = m.G31
	if K == ka {
		goto aS
	}
	kb = m.G30
	if K == kb {
		goto aS
	}
	kc = m.G5
	if K != kc {
		goto cU
	}
aS:
	kd = m.G31
	ct = base.B2i32(K == kd)
cV:
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	eY = 0
	if ct < eY {
		fM = eY
		fN = eV
		goto aL
	}
	eZ = ct
	goto aR
cK:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j6 = m.G35
	if cs == j6 {
		goto w
	}
	j7 = m.G36
	if cs != j7 {
		goto cW
	}
	if c == aP {
		goto V
	}
	goto w
cW:
	j8 = m.G17
	if cs != j8 {
		goto w
	}
	if c == aP {
		goto V
	}
	j9 = m.Env.PyUnicode_Equal(m, c, aP)
	a = m.M
	eZ = base.B2i32(j9 != 0)
	goto aR
cU:
	ke = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	ct = ke
	goto cV
cL:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cX
	}
	kh = m.G11
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, e2, ki)
	a = m.M
	if kj == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	e3 = Fn8967(m, cu)
	a = m.M
	if e3 == 0 {
		goto aQ
	}
	L = e3
	goto aN
cM:
	kn = m.Env.PyObject_GetAttr(m, L, e4)
	a = m.M
	N = kn
	goto cN
cO:
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e7 {
		goto aU
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	ko = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kp = m.G43
	if ko == kp {
		goto cY
	}
	aR = N
	fd = -2147483647
	fe = et
	an = 0
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	kq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kq
	ff = 0
	ao = Fn8957(m, aR, fe, fd, ff)
	a = m.M
	if an == ff {
		goto W
	}
	fg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fg {
		goto W
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aV:
	bB = 0
	if ao == bB {
		gI = cv
		gJ = bB
		goto aE
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[366])))
	k = m.Env.PyUnicode_Join(m, ks, ao)
	a = m.M
	if k == 0 {
		S = g
		T = c
		U = ao
		V = cv
		W = d
		X = e
		Y = bB
		Z = f
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aW:
	if f == 0 {
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto X
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	kt = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[371])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fo {
		fp = cy
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fo + 1
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[371])))
	fp = kv
c0:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto aX
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fr
	if fr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aX:
	kw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[368])))
	if ap == 0 {
		goto c1
	}
	kx = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[369])))
	if cA == 4 {
		goto c2
	}
	switch cA + -128 {
	case 0:
		goto c3
	case 1:
		goto c4
	case 2:
		goto c5
	default:
	}
	switch cA + -1 {
	case 0:
		goto c6
	default:
	case 2:
		goto c7
	}
c4:
	cC = m.G1
	kH = m.G0
	aS = kH - 16
	m.G0 = aS
	ft = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[370])))
	if ft != 0 {
		fv = ft
		goto c8
	}
	fu = 0
	kI = Fn9411(m, cC+964316)
	a = m.M
	if kI < fu {
		fx = fu
		goto c9
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[370])))
	fv = kJ
c8:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = k
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = fw
	kK = Fn8957(m, fv, aS+12, -2147483647, fw)
	a = m.M
	fx = kK
c9:
	m.G0 = aS + 16
	l = fx
g:
	if l != 0 {
		goto da
	}
	S = g
	T = c
	U = 0
	V = 1894
	W = d
	X = e
	Y = bB
	Z = k
	goto a
cY:
	cw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e9 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e9 + 1
db:
	fa = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fa {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fa + 1
dc:
	fb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fb {
		goto aY
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fc
	if fc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aY:
	aR = cw
	fd = 2
	fe = b + 84
	an = cx
	goto cZ
c1:
	cD = m.G1
	kL = m.G0
	aT = kL - 16
	m.G0 = aT
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[370])))
	if fy != 0 {
		fA = fy
		goto dd
	}
	fz = 0
	kM = Fn9411(m, cD+964316)
	a = m.M
	if kM < fz {
		fC = fz
		goto de
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[370])))
	fA = kN
dd:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = k
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = fB
	kO = Fn8957(m, fA, aT+12, -2147483647, fB)
	a = m.M
	fC = kO
de:
	m.G0 = aT + 16
	l = fC
	goto g
c6:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[372])))
	kG = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, kF)
	a = m.M
	l = kG
	goto g
c7:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[372])))
	kD = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, kC, 0)
	a = m.M
	l = kD
	goto g
c5:
	cB = 0
	kA = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, cB, cB, cB)
	a = m.M
	l = kA
	goto g
c3:
	fs = 0
	kz = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, fs, fs)
	a = m.M
	l = kz
	goto g
c2:
	ky = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	l = ky
	goto g
da:
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kP = m.G17
	if fD != kP {
		gs = l
		gt = fD
		gu = 1894
		gv = 0
		gw = k
		goto aK
	}
	fE = Fn9460(m, b+108, l)
	a = m.M
	if fE == 0 {
		cE = 0
		u = l
		v = g
		w = c
		x = cE
		y = 1894
		z = d
		A = e
		B = cE
		C = cE
		D = k
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto aZ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	if fG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	fH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fH {
		p = k
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fI
	if fI == 0 {
		cT = cF
		cU = k
		goto U
	}
	p = k
	goto c
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if !(fK <= 1073741823) {
		p = f
		goto c
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fL
	if fL != 0 {
		p = f
		goto c
	}
	cT = cG
	cU = f
	goto U
cq:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto df
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fQ, kU)
	a = m.M
	if kV == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fR = Fn8967(m, cH)
	a = m.M
	if fR == 0 {
		goto aH
	}
	O = fR
	goto aA
cr:
	kZ = m.Env.PyObject_GetAttr(m, O, fS)
	a = m.M
	P = kZ
	goto cs
ct:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fW {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fW + 1
dg:
	fX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fX + 1
dh:
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto a0
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a0:
	aq = cK
	f0 = 2
	f1 = b + 84
	aV = cJ
	goto cu
cw:
	cQ = m.G1
	ln = m.G0
	aX = ln - 16
	m.G0 = aX
	gl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[370])))
	if gl != 0 {
		gn = gl
		goto di
	}
	gm = 0
	lo = Fn9411(m, cQ+964316)
	a = m.M
	if lo < gm {
		gq = gm
		goto dj
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[370])))
	gn = lp
di:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = n
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = gp
	lq = Fn8957(m, gn, aX+12, -2147483647, gp)
	a = m.M
	gq = lq
dj:
	m.G0 = aX + 16
	o = gq
	goto f
cB:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[372])))
	li = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, lh)
	a = m.M
	o = li
	goto f
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[372])))
	lf = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, n, le, 0)
	a = m.M
	o = lf
	goto f
cA:
	cO = 0
	lc = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, cO, cO, cO)
	a = m.M
	o = lc
	goto f
cy:
	gf = 0
	lb = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, n, gf, gf)
	a = m.M
	o = lb
	goto f
cx:
	la = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	o = la
	goto f
cF:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lr = m.G17
	if gr == lr {
		goto cI
	}
	gs = 0
	gt = gr
	gu = 1890
	gv = o
	gw = n
	goto aK
cJ:
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a1:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gD
	gG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gG {
		p = n
		goto c
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gH
	if gH == 0 {
		cT = cS
		cU = n
		goto U
	}
	p = n
	goto c
cG:
	lx = m.G36
	if cV != lx {
		goto dk
	}
	ly = m.G36
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+44))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bD = lA
a2:
	if bD != 0 {
		s = bD
		goto aI
	}
	ae = 1897
	af = p
	goto e
dk:
	lB = m.G35
	if cV == lB {
		lC = m.G35
		lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
		lE = m.T0[lD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bD = lE
		goto a2
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[373])))
	lH = m.Env.PyObject_Format(m, c, lG)
	a = m.M
	bD = lH
	goto a2
aJ:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	gM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	gN = 1897
	lX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cX = 2
	gO = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gP = 25
	gQ = 31
	gR = 7
	Q = Fn9300(m, b+96, 3, lX+lY+cX, gO<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(gO)>>(uint(cX)%32))&gR|(gM<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(gM)>>(uint(cX)%32))&gR))
	a = m.M
	if Q != 0 {
		goto dl
	}
	u = aa
	v = g
	w = c
	x = s
	y = gN
	z = d
	A = e
	B = bz
	C = 0
	D = p
	goto b
cH:
	lK = m.G36
	if cW == lK {
		lL = m.G36
		lM = *(*int32)(unsafe.Add(a, uint32(lL)+44))
		lN = m.T0[lM].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		aY = lN
		goto T
	}
	lO = m.G35
	if cW == lO {
		lP = m.G35
		lQ = *(*int32)(unsafe.Add(a, uint32(lP)+44))
		lR = m.T0[lQ].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		aY = lR
		goto T
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[373])))
	lU = m.Env.PyObject_Format(m, ad, lT)
	a = m.M
	aY = lU
	goto T
dl:
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto a3
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a3:
	gU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gU {
		goto a4
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gV
	if gV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a4:
	gW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gW <= bE {
		goto a5
	}
	if bE <= gW>>1 {
		goto a5
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bE<<2))) = Q
dn:
	gY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gY {
		ha = p
		goto cc
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gZ
	if gZ != 0 {
		at = p
		goto s
	}
	g8 = Q
	g9 = p
	goto cb
a5:
	l4 = m.Env.PyList_Append(m, e, Q)
	a = m.M
	if l4 != -1 {
		goto dn
	}
	cY = 0
	u = cY
	v = g
	w = c
	x = cY
	y = gN
	z = d
	A = e
	B = Q
	C = cY
	D = p
	goto b
a6:
	dc = j
	dd = au
	de = b
	df = 1899
	dg = cf
	dh = i
	di = d
	dj = e
	dk = av
	goto ad
b3:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto do
	}
	l8 = m.G11
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, hg, l9)
	a = m.M
	if ma == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	hh = Fn8967(m, cZ)
	a = m.M
	if hh == 0 {
		goto a6
	}
	R = hh
	goto ap
b4:
	me = m.Env.PyObject_GetAttr(m, R, hi)
	a = m.M
	t = me
	goto b5
b6:
	hk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hk {
		goto a7
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hl
	if hl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[375])))
	aw = m.Env.PyUnicode_Join(m, mg, e)
	a = m.M
	if aw == 0 {
		c0 = 0
		ay = c0
		az = au
		aA = t
		aB = 1899
		aC = d
		aD = e
		aE = c0
		aF = c0
		aG = av
		goto p
	}
	mh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mi = m.G43
	if mh == mi {
		goto dp
	}
	hq = b + 88
	ax = t
	hr = -2147483647
	ag = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	mj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[376])))
	if ah == 0 {
		hB = aw
		hC = ax
		hD = ag
		goto dr
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hs {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hs + 1
ds:
	bF = m.Env.PyObject_Vectorcall(m, ax, hq, hr, ah)
	a = m.M
	if ag == 0 {
		goto Y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ht {
		goto Y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hu
	if hu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	hv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hv {
		goto a8
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hw
	if hw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a8:
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hx {
		goto a9
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	if hy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto ba
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hA
	if hA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	if bF != 0 {
		goto dt
	}
	c3 = 0
	hB = c3
	hC = c3
	hD = c3
dr:
	a1 = hB
	a2 = au
	a3 = hC
	a4 = 1899
	a5 = d
	a6 = e
	a7 = hD
	a8 = 0
	a9 = av
	goto q
dp:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hm {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hm + 1
du:
	hn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hn {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn + 1
dv:
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		goto bb
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hq = b + 84
	ax = c1
	hr = 2
	ag = c2
	goto dq
dt:
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bc:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < hH {
		hJ = hG
		goto dw
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = hH + 1
	hJ = hI
dw:
	bh = j
	bi = au
	ab = b
	bj = hJ
	bk = i
	bl = d
	bm = e
	bn = av
	goto bl
}
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, gb, b, s, R, ap, aQ, aR, bL, aS, bM, aT, bN, aU, bO, aV int32
	var bP, aW, bQ, aX, bR, aY, bS, aZ, bT, a0, bU, a1, bV, gc, gd, bW int32
	var ge, bX, gf, bY, aq, bZ, gg, b0, gh, b1, ar, b2, a2, a3, b3, gi int32
	var b4, b5, a4, S, T, gj, gk, gl, gm, b6, a5, as, b7, b8, at, b9 int32
	var a6, a7, a8, ca, a9, cb, ba, cc, bb, cd, bc, ce, bd, cf, be, cg int32
	var bf, ch, bg, ci, gn, cj, gp, ck, bh, gq, cl, gr, cm, Y, Z, gs int32
	var cn, co, cp, gt, D, cq, cr, c, U, u, gu, gv, gw, aa, gx, cs int32
	var ct, gy, gz, gA, cu, cv, cw, au, bi, gB, gC, gD, cx, cy, gE, gF int32
	var n, cz, cA, bj, cB, cC, gG, gH, cD, ab, cE, bk, cF, cG, cH, bl int32
	var cI, cJ, cK, gI, cL, gJ, cM, gK, gL, gM, gN, cN, cO, gO, cP, gP int32
	var cQ, gQ, gR, cR, cS, gS, cT, gT, cU, gU, gV, cV, cW, gW, cX, gX int32
	var cY, gY, gZ, g0, g1, cZ, c0, g2, c1, g3, c2, g4, g5, g6, g7, c3 int32
	var c4, g8, c5, g9, c6, ha, hb, hc, hd, c7, c8, c9, E, he, da, hf int32
	var db, hg, hh, dc, dd, de, df, bm, hi, hj, v, hk, dg, hl, dh, hm int32
	var hn, p, bn, di, dj, ho, hp, av, aw, dk, dl, dm, dn, bo, do, dp int32
	var ac, dq, F, dr, ds, bp, hq, dt, hr, du, hs, ht, dv, bq, dw, dx int32
	var G, hu, dy, hv, dz, hw, hx, dA, dB, dC, dD, dE, hy, dF, hz, dG int32
	var hA, hB, hC, hD, dH, dI, hE, hF, w, hG, dJ, hH, dK, hI, hJ, H int32
	var dL, dM, br, dN, dO, dP, hK, dQ, hL, dR, hM, hN, I, dS, ax, hO int32
	var hP, dT, dU, hQ, hR, x, hS, dV, hT, dW, hU, hV, J, dX, dY, bs int32
	var dZ, d0, d1, hW, d2, hX, d3, hY, hZ, y, d4, h0, h1, d5, d6, h2 int32
	var h3, z, h4, d7, h5, d8, h6, h7, K, d9, ea, bt, eb, ec, ed, ee int32
	var h8, ef, h9, eg, ia, ib, L, eh, bu, ic, id, ei, ej, bv, ie, ek int32
	var ig, el, ih, ii, N, ij, bw, f, em, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, ay, iC, iD, iE, ad int32
	var en, eo, ep, eq, er, es, ae, iF, iG, iH, iI, et, iJ, eu, iK, iL int32
	var t, iM, ev, iN, ew, iO, iP, A, ex, ey, ez, iQ, eA, iR, eB, iS int32
	var iT, eC, eD, eE, eF, iU, eG, iV, eH, iW, iX, O, iY, eI, iZ, eJ int32
	var i0, i1, P, eK, bx, i2, i3, i4, eL, eM, eN, eO, eP, i5, eQ, i6 int32
	var eR, i7, i8, o, by, eS, eT, i9, ja, q, eU, bz, eV, eW, eX, bA int32
	var jb, jc, jd, je, bB, eY, eZ, e0, e1, bC, jf, jg, e2, bD, bE, B int32
	var jh, ji, C, e3, jj, e4, jk, e5, jl, jm, r, e6, e7, jn, e8, jo int32
	var e9, jp, jq, az, jr, js, aA, bF, fa, fb, fc, fd, af, fe, ff, fg int32
	var jt, ju, jv, jw, bG, fh, fi, fj, fk, aB, fl, fm, V, jx, fn, jy int32
	var fo, jz, jA, j, bH, fp, fq, jB, jC, W, fr, fs, jD, jE, ag, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, ah, ai, aj, fE, fF, fG int32
	var jF, jG, aC, fH, fI, fJ, fK, jH, jI, jJ, jK, bI, fL, jL, jM, jN int32
	var aD, d, e, g, h, i, fM, aE, aF, aG, aH, fN, fO, Q, aI, aJ int32
	var fP, fQ, k, l, aK, fR, fS, fT, fU, aL, fV, fW, fX, ak, X, fY int32
	var fZ, bJ, aM, f0, f1, f2, f3, f4, al, aN, jO, jP, jQ, aO, bK, aP int32
	var f5, f6, f7, f8, f9, ga, am int32
	var an, jR, jS, jT, jU, jV, jW int64
	_, _, _ = gx, gA, jQ
	ao = 0
	gb = m.G0
	b = gb - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == ao {
		am = ao
		goto g
	}
	R = m.G1
	jR = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jW
	if l3 == 0 {
		goto w
	}
	ap = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < ap {
		aO = ap
		goto l
	}
	if aQ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 30434
	gx = base.B2i32(l2 < 9)
	if l2 < 9 {
		goto aC
	}
	cs = aa + 6331
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 9 {
		goto aE
	}
	ct = 11
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gy = m.G10
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, aa+123345, b)
	a = m.M
	aO = 0
l:
	bK = aO
aG:
	aP = *(*int32)(unsafe.Add(a, uint32(b+112+bK)))
	if aP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	f7 = bK + 4
	if f7 != 44 {
		bK = f7
		goto aG
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	ga = m.G1
	Fn9575(m, ga+99197, 15, ga+1085)
	a = m.M
	am = ao
g:
	m.G0 = b + 192
	return am
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30434
	jO = m.G10
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, aN+123345, b+32)
	a = m.M
	aO = ap
	goto l
aH:
	al = T + 2
	goto e
aI:
	al = T + 3
	goto e
n:
	if X == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bJ = 0
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(b+112+bJ)))
	if aM == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	f2 = bJ + 4
	if f2 != 44 {
		bJ = f2
		goto aJ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		am = ak
		goto g
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		am = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = ak
	goto g
J:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aL == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	fX = m.G1
	Fn9575(m, fX+99197, fT, fX+1085)
	a = m.M
	ak = 0
	X = fU
	goto n
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aK == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	fT = l
	fU = k
	goto J
h:
	if Q == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	k = aJ
	l = aI
	goto b
K:
	fN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fN {
		Q = aE
		aI = aF
		aJ = aH
		goto h
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fO
	if fO != 0 {
		Q = aE
		aI = aF
		aJ = aH
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Q = aE
	aI = aF
	aJ = aH
	goto h
c:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fM == 0 {
		Q = g
		aI = h
		aJ = i
		goto h
	}
	aE = g
	aF = h
	aG = fM
	aH = i
	goto K
a:
	g = d
	h = e
	i = 0
	goto c
aK:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cv = b + 68
	cw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[383])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[384])))
	if bi != gB {
		goto aM
	}
	cx = 24
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(au+cx)))
	if cy == 0 {
		goto L
	}
	gE = m.T0[cy].(func(*base.Module, int32, int32, int32, int32) int32)(m, au, cv, -2147483646, 0)
	a = m.M
	n = gE
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bj
	cB = 18
	if n == bj {
		d = bj
		e = cB
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cD = 0
	ab = m.Env.PyObject_VectorcallMethod(m, gH, b+64, int32(-2147483646), cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto t
	}
	bk = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		cG = bk
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF
aQ:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	if ab == bl {
		g = cD
		h = cB
		i = bl
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	gI = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[386])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if cM == cK {
		goto aR
	}
	gK = m.G30
	gL = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, gK)
	a = m.M
	cN = gL
aS:
	cO = 0
	if cO <= cN {
		goto aT
	}
	d = cO
	e = 19
	goto a
f:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	if u != 0 {
		goto aK
	}
	gu = m.G1
	gv = m.G6
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+54851)
	a = m.M
	d = U
	e = 18
	goto a
w:
	a5 = 0
	switch l2 + -9 {
	case 0:
		a6 = a5
		a7 = a5
		goto O
	case 1:
		b8 = a5
		goto P
	case 2:
		goto aU
	default:
		goto aB
	}
x:
	gc = m.G1
	gd = Fn9685(m, l3, l1+l2<<2, b+64, s, b+112, l2, aQ, gc+103078, 1)
	a = m.M
	if gd < 0 {
		aO = ap
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW != 0 {
		aq = bW
		goto aV
	}
	ge = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bX {
		goto aW
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = bX + 1
aW:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	aq = bY
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bZ != 0 {
		ar = bZ
		goto aX
	}
	gg = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b0 {
		goto aY
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b0 + 1
aY:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	ar = b1
aX:
	if 8 < uint32(l2) {
		Y = aq
		Z = ar
		goto f
	}
	b2 = (1 - l2) & 3
	if b2 == 0 {
		a4 = l2
		goto aZ
	}
	a2 = b + 112 + l2<<2
	a3 = l2
	b3 = b2
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gi == 0 {
		al = a3
		goto e
	}
	b4 = a3 + 1
	b5 = b3 + -1
	if b5 != 0 {
		a2 = a2 + 4
		a3 = b4
		b3 = b5
		goto a0
	}
	a4 = b4
aZ:
	if 5 < uint32(l2) {
		Y = aq
		Z = ar
		goto f
	}
	S = b + 112 + a4<<2
	T = a4
a1:
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if gj == 0 {
		al = T
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gk != 0 {
		goto a2
	}
	al = T + 1
	goto e
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bV + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	goto x
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	goto y
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	goto z
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bS + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto A
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bR {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	goto C
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	goto D
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	goto E
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	goto F
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bM + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	goto G
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	goto H
a2:
	gl = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gl == 0 {
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gm == 0 {
		goto aI
	}
	b6 = T + 4
	if b6 != 9 {
		S = S + 16
		T = b6
		goto a1
	}
	Y = aq
	Z = ar
	goto f
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cb + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cd {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cd + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ce {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cf + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ch + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	if a6 != 0 {
		bh = a6
		goto bn
	}
	gn = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < cj {
		goto bo
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = cj + 1
bo:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	bh = ck
bn:
	if a7 != 0 {
		Y = bh
		Z = a7
		goto f
	}
	gq = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < cl {
		goto bp
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = cl + 1
bp:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	Y = bh
	Z = cm
	goto f
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	a6 = at
	a7 = b8
	goto O
aU:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b7 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	b8 = as
	goto P
aC:
	cs = aa + 7301
	goto aD
aE:
	ct = 9
	goto aF
L:
	gF = m.Env.PyObject_VectorcallDict(m, au, cv, int32(-2147483646), int32(0))
	a = m.M
	n = gF
	goto aO
aM:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+85)))
	if gC&8 == 0 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	cx = gD
	goto aN
aR:
	gM = m.G30
	gN = m.Env.PyObject_SetAttr(m, c, cL, gM)
	a = m.M
	cN = gN
	goto aS
aT:
	gO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[387])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if cQ == 0 {
		goto bs
	}
	gQ = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, c, cP, cq)
	a = m.M
	cR = gQ
bt:
	cS = 0
	if cS <= cR {
		goto bu
	}
	d = cS
	e = 20
	goto a
bs:
	gR = m.Env.PyObject_SetAttr(m, c, cP, cq)
	a = m.M
	cR = gR
	goto bt
bu:
	gS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[388])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gT)+76))
	if cU == 0 {
		goto bv
	}
	gU = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, cr)
	a = m.M
	cV = gU
bw:
	cW = 0
	if cW <= cV {
		goto bx
	}
	d = cW
	e = 21
	goto a
bv:
	gV = m.Env.PyObject_SetAttr(m, c, cT, cr)
	a = m.M
	cV = gV
	goto bw
bx:
	gW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[389])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gX)+76))
	if cY == 0 {
		goto by
	}
	gY = m.G5
	gZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, gY)
	a = m.M
	cZ = gZ
bz:
	c0 = 0
	if c0 <= cZ {
		goto bA
	}
	d = c0
	e = 22
	goto a
by:
	g0 = m.G5
	g1 = m.Env.PyObject_SetAttr(m, c, cX, g0)
	a = m.M
	cZ = g1
	goto bz
bA:
	g2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[390])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g3)+76))
	if c2 == 0 {
		goto bB
	}
	g4 = m.G5
	g5 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, c, c1, g4)
	a = m.M
	c3 = g5
bC:
	c4 = 0
	if c4 <= c3 {
		goto bD
	}
	d = c4
	e = 23
	goto a
bB:
	g6 = m.G5
	g7 = m.Env.PyObject_SetAttr(m, c, c1, g6)
	a = m.M
	c3 = g7
	goto bC
bD:
	g8 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[391])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if c6 == 0 {
		goto bE
	}
	ha = m.G5
	hb = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, ha)
	a = m.M
	c7 = hb
bF:
	c8 = 0
	if c8 <= c7 {
		goto bG
	}
	d = c8
	e = 24
	goto a
bE:
	hc = m.G5
	hd = m.Env.PyObject_SetAttr(m, c, c5, hc)
	a = m.M
	c7 = hd
	goto bF
bG:
	c9 = 0
	E = m.Env.PySet_New(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	if E == 0 {
		k = c9
		l = 25
		goto b
	}
	he = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[392])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if db == 0 {
		goto bH
	}
	hg = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c, da, E)
	a = m.M
	dc = hg
bI:
	dd = 0
	if dd <= dc {
		goto bJ
	}
	d = dd
	e = 25
	goto a
bH:
	hh = m.Env.PyObject_SetAttr(m, c, da, E)
	a = m.M
	dc = hh
	goto bI
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[393])))
	v = Fn9566(m, hj)
	a = m.M
	if v == 0 {
		fT = 26
		fU = bm
		goto J
	}
	hk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[394])))
	hl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dh == 0 {
		goto bK
	}
	hm = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	p = hm
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	bn = 26
	if p == 0 {
		d = v
		e = bn
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto R
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hp = m.G43
	if ho == hp {
		goto bM
	}
	bo = 0
	do = b + 68
	dp = -2147483648
	ac = p
bN:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	F = Fn9579(m, ac, do, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = F
	Fn9553(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	if F == bp {
		d = bp
		e = bn
		goto a
	}
	hq = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[395])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if du == 0 {
		goto bO
	}
	hs = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, F)
	a = m.M
	dv = hs
bP:
	bq = 0
	if dv < bq {
		g = bq
		h = bn
		i = bq
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G != 0 {
		goto bQ
	}
	k = 0
	l = 27
	goto b
bK:
	hn = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	p = hn
	goto bL
bM:
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
bR:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bo = av
	do = b + 64
	dp = 1
	ac = aw
	goto bN
bO:
	ht = m.Env.PyObject_SetAttr(m, c, dt, F)
	a = m.M
	dv = ht
	goto bP
bQ:
	hu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[396])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if dz == 0 {
		goto bT
	}
	hw = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, G)
	a = m.M
	dA = hw
bU:
	dB = 0
	if dB <= dA {
		goto bV
	}
	d = dB
	e = 27
	goto a
bT:
	hx = m.Env.PyObject_SetAttr(m, c, dy, G)
	a = m.M
	dA = hx
	goto bU
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto V
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	hy = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[397])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dG == dE {
		goto bW
	}
	hA = m.G30
	hB = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, hA)
	a = m.M
	dH = hB
bX:
	dI = 0
	if dI <= dH {
		goto bY
	}
	d = dI
	e = 28
	goto a
bW:
	hC = m.G30
	hD = m.Env.PyObject_SetAttr(m, c, dF, hC)
	a = m.M
	dH = hD
	goto bX
bY:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[398])))
	w = Fn9566(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = w
	if w == 0 {
		k = 0
		l = 30
		goto b
	}
	hG = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[399])))
	hH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if dK == 0 {
		goto bZ
	}
	hI = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, w, dJ)
	a = m.M
	H = hI
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H != 0 {
		goto b1
	}
	d = 0
	e = 30
	goto a
bZ:
	hJ = m.Env.PyObject_GetAttr(m, w, dJ)
	a = m.M
	H = hJ
	goto b0
b1:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	dN = Fn9686(m, cp, H)
	a = m.M
	if !(br <= dN) {
		k = br
		l = 30
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	if dN == 0 {
		goto u
	}
	hK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[396])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dR == 0 {
		goto b2
	}
	hM = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	I = hM
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	dS = 31
	if I == 0 {
		aD = dS
		goto i
	}
	ax = 0
	hO = m.G5
	hP = Fn9687(m, I, ax, hO)
	a = m.M
	if hP < ax {
		g = ax
		h = dS
		i = ax
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[398])))
	x = Fn9566(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	if x != 0 {
		goto b4
	}
	d = 0
	e = 32
	goto a
i:
	d = 0
	e = aD
	goto a
b2:
	hN = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	I = hN
	goto b3
b4:
	hS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[399])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dW == 0 {
		goto b5
	}
	hU = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	J = hU
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	if J != 0 {
		goto b7
	}
	k = 0
	l = 32
	goto b
b5:
	hV = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	J = hV
	goto b6
b7:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bs
	dZ = Fn9686(m, co, J)
	a = m.M
	if !(bs <= dZ) {
		d = bs
		e = 32
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d0 {
		goto Z
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d1
	if d1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if dZ == 0 {
		goto j
	}
	hW = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[396])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d3 == 0 {
		goto b8
	}
	hY = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, d2)
	a = m.M
	y = hY
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	if y != 0 {
		goto ca
	}
	k = 0
	l = 33
	goto b
j:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[398])))
	z = Fn9566(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	if z != 0 {
		goto cb
	}
	k = 0
	l = 34
	goto b
b8:
	hZ = m.Env.PyObject_GetAttr(m, c, d2)
	a = m.M
	y = hZ
	goto b9
ca:
	d4 = 0
	h0 = m.G5
	h1 = Fn9687(m, y, 1, h0)
	a = m.M
	if !(d4 <= h1) {
		aE = 0
		aF = 33
		aG = y
		aH = d4
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto j
cb:
	h4 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[399])))
	h5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if d8 == 0 {
		goto cc
	}
	h6 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, z, d7)
	a = m.M
	K = h6
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	if K != 0 {
		goto ce
	}
	d = 0
	e = 34
	goto a
cc:
	h7 = m.Env.PyObject_GetAttr(m, z, d7)
	a = m.M
	K = h7
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto aa
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	eb = Fn9686(m, cn, K)
	a = m.M
	if !(bt <= eb) {
		k = bt
		l = 34
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto ab
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ed
	if ed != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	if eb == ee {
		goto cf
	}
	h8 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[396])))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eg == 0 {
		goto cg
	}
	ia = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, c, ef)
	a = m.M
	L = ia
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	eh = 35
	if L == 0 {
		aD = eh
		goto i
	}
	bu = 0
	ic = m.G5
	id = Fn9687(m, L, 2, ic)
	a = m.M
	if id < bu {
		g = bu
		h = eh
		i = bu
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
cf:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9688(m, bv, b+176, b+172, b+168)
	a = m.M
	ie = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[400])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if el == 0 {
		goto ci
	}
	ih = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = ih
cj:
	if N != 0 {
		goto ck
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ah = 39
	ai = ij
	aj = 0
k:
	Fn9553(m, aj)
	a = m.M
	Fn9553(m, ai)
	a = m.M
	Fn9553(m, N)
	a = m.M
	fE = m.G1
	Fn9575(m, fE+99197, ah, fE+1085)
	a = m.M
	Fn9691(m, bv, b+184, b+188, b+180)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
cl:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483647), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto ad
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	if fI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if aC != 0 {
		goto cm
	}
	fL = 42
cn:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9692(m, bv, jL, jM, jN)
	a = m.M
	d = 0
	e = fL
	goto a
cg:
	ib = m.Env.PyObject_GetAttr(m, c, ef)
	a = m.M
	L = ib
	goto ch
ci:
	ii = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = ii
	goto cj
ck:
	bw = 39
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		em = 0
		ah = bw
		ai = em
		aj = em
		goto k
	}
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[402])))
	im = m.Env.PyDict_SetItem(m, f, il, D)
	a = m.M
	if im < 0 {
		goto d
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[403])))
	ip = m.Env.PyDict_SetItem(m, f, io, gt)
	a = m.M
	if ip < 0 {
		goto d
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[404])))
	is = m.Env.PyDict_SetItem(m, f, ir, cp)
	a = m.M
	if is < 0 {
		goto d
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[405])))
	iv = m.Env.PyDict_SetItem(m, f, iu, co)
	a = m.M
	if iv < 0 {
		goto d
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[406])))
	iy = m.Env.PyDict_SetItem(m, f, ix, cn)
	a = m.M
	if iy < 0 {
		goto d
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[407])))
	iB = m.Env.PyDict_SetItem(m, f, iA, gs)
	a = m.M
	if iB < 0 {
		goto d
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	iC = Fn9689(m, f, s)
	a = m.M
	if ay <= iC {
		goto co
	}
	ah = 40
	ai = ay
	aj = f
	goto k
d:
	ah = bw
	ai = f
	aj = 0
	goto k
co:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[408])))
	ad = Fn9604(m, N, iE, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	if ad == 0 {
		ah = bw
		ai = ay
		aj = f
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto ae
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		goto af
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		goto ag
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	iF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn9553(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9553(m, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	iH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9553(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	iI = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[389])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eu == ae {
		goto cp
	}
	iK = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	t = iK
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if t != 0 {
		goto cr
	}
	d = 0
	e = 45
	goto a
cp:
	iL = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	t = iL
	goto cq
cr:
	iM = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[409])))
	iN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ew == 0 {
		goto cs
	}
	iO = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, t, ev)
	a = m.M
	A = iO
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	if A != 0 {
		goto cu
	}
	k = 0
	l = 45
	goto b
cs:
	iP = m.Env.PyObject_GetAttr(m, t, ev)
	a = m.M
	A = iP
	goto ct
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ex {
		goto ah
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	iQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[390])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if eB == ez {
		goto cv
	}
	iS = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, A)
	a = m.M
	eC = iS
cw:
	eD = 0
	if eD <= eC {
		goto cx
	}
	d = eD
	e = 45
	goto a
cv:
	iT = m.Env.PyObject_SetAttr(m, c, eA, A)
	a = m.M
	eC = iT
	goto cw
cx:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto ai
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	iU = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[389])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eH == 0 {
		goto cy
	}
	iW = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	O = iW
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	if O != 0 {
		goto cA
	}
	k = 0
	l = 46
	goto b
cy:
	iX = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	O = iX
	goto cz
cA:
	iY = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[410])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eJ == 0 {
		goto cB
	}
	i0 = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	P = i0
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	eK = 46
	if P == 0 {
		aD = eK
		goto i
	}
	bx = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[398])))
	i4 = m.Env.PyObject_SetItem(m, P, i3, O)
	a = m.M
	if i4 < bx {
		g = bx
		h = eK
		i = bx
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aj
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto ak
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eP
	i5 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[388])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eR == eP {
		goto cD
	}
	i7 = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	o = i7
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	by = 48
	if o == 0 {
		aD = by
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eS + 1
cF:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	q = m.Env.PyObject_VectorcallMethod(m, ja, b+64, int32(-2147483647), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	if eU < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
v:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if q == bA {
		d = bA
		e = by
		goto a
	}
	jb = m.G31
	if q == jb {
		goto al
	}
	jc = m.G30
	if q == jc {
		goto al
	}
	jd = m.G5
	if q != jd {
		goto cH
	}
al:
	je = m.G31
	eZ = base.B2i32(q == je)
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bC
	if eZ == bC {
		V = bC
		goto an
	}
	jf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+87)))
	if jg&24 == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e2 <= 1073741823 {
		goto cK
	}
	B = D
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[412])))
	C = Fn9566(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	e3 = 53
	if C != 0 {
		goto cL
	}
	g = 0
	h = e3
	i = B
	goto c
cB:
	i1 = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	P = i1
	goto cC
cD:
	i8 = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	o = i8
	goto cE
cG:
	bz = eU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eW = bz
cN:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eX
	if eX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto v
cM:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV
	goto cN
cH:
	bB = 0
	eY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if eY < bB {
		g = bB
		h = by
		i = bB
		goto c
	}
	eZ = eY
	goto cI
an:
	jx = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[388])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fo == 0 {
		goto cO
	}
	jz = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	j = jz
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	bH = 56
	if j != 0 {
		goto cQ
	}
	g = 0
	h = bH
	i = V
	goto c
cJ:
	bD = 0
	bE = Fn9690(m, D, bD, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	if bE != 0 {
		goto cR
	}
	k = bD
	l = 52
	goto b
cK:
	*(*int32)(unsafe.Add(a, uint32(D))) = e2 + 1
	B = D
	goto ao
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	B = bE
	goto ao
cL:
	jj = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[413])))
	jk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e5 == 0 {
		goto cS
	}
	jl = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, C, e4)
	a = m.M
	r = jl
cT:
	if r != 0 {
		goto cU
	}
	g = 0
	h = e3
	i = B
	goto c
cS:
	jm = m.Env.PyObject_GetAttr(m, C, e4)
	a = m.M
	r = jm
	goto cT
cU:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto ap
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	jn = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[390])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if e9 == 0 {
		goto cV
	}
	jp = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	az = jp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	if az != 0 {
		goto cX
	}
	g = r
	h = 54
	i = B
	goto c
cV:
	jq = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	az = jq
	goto cW
cX:
	jr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	js = m.G43
	if jr == js {
		goto cY
	}
	af = r
	fe = 0
	ff = b + 64 | 4
	fg = -2147483645
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = Fn9579(m, af, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9553(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aB != 0 {
		goto c0
	}
	k = B
	l = 53
	goto b
cY:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fa {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fa + 1
c1:
	fb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fb + 1
c2:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto as
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	af = bF
	fe = aA
	ff = b + 64
	fg = 4
	goto cZ
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fl {
		goto at
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fm
	if fm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	V = B
	goto an
cO:
	jA = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	j = jA
	goto cP
cQ:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fp + 1
c3:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fq {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fq + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, jC, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fr {
		goto au
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fs
	if fs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if W == 0 {
		g = j
		h = bH
		i = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ag = m.Env.PyObject_VectorcallMethod(m, jE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ag
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ft {
		goto av
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fu
	if fu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if ag == 0 {
		g = 0
		h = bH
		i = V
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ak = fB
		X = V
		goto n
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ak = fD
	X = V
	goto n
cm:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
az:
	jH = m.Env.PyThreadState_Get(m)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn9603(m, jH, jI, jJ, jK)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	fL = 43
	goto cn
}
func Fn13150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gI, b, b1, gJ, bd, be, b2, bf, b3, bg, gK, gL, b4, gM, aN, b5 int32
	var bh, gN, aO, gO, gP, gQ, aP, b6, b7, aQ, b8, bi, bj, b9, gR, aR int32
	var ca, F, c, aj, gS, gT, cb, ak, gU, cc, cd, ce, gV, gW, gX, aS int32
	var cf, cg, ch, ci, bk, gY, gZ, cj, ck, cl, cm, g0, g1, g2, g3, cn int32
	var co, cp, cq, g4, cr, g5, cs, g6, g7, G, g8, g9, ha, hb, ct, cu int32
	var cv, cw, cx, hc, cy, hd, he, f, d, hf, cz, hg, cA, hh, hi, Q int32
	var hj, cB, hk, cC, hl, hm, H, cD, cE, hn, ho, hp, hq, cF, cG, cH int32
	var cI, cJ, hr, aT, hs, aU, ht, hu, R, hv, cK, hw, cL, hx, hy, h int32
	var cM, cN, hz, hA, hB, hC, cO, cP, ad, cQ, cR, hD, cS, hE, cT, hF int32
	var hG, s, cU, cV, cW, hH, bl, hI, aw, cX, cY, hJ, hK, hL, cZ, hM int32
	var hN, S, hO, c0, hP, c1, hQ, hR, I, c2, c3, hS, hT, hU, hV, c4 int32
	var c5, c6, c7, c8, hW, c9, hX, da, hY, hZ, t, aV, db, dc, h0, bm int32
	var h1, ax, dd, de, h2, h3, h4, df, al, h5, h6, J, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, h7, h8, h9, ia, dp, ib, bn, dq, ic, id, dr int32
	var ds, dt, du, bo, ie, ig, ih, ii, am, dv, dw, dx, ay, ij, dy, ik int32
	var dz, il, im, K, dA, dB, in, io, bp, dC, bq, dD, dE, dF, dG, dH int32
	var an, ip, iq, L, dI, dJ, dK, dL, dM, dN, dO, az, br, e, dP, dQ int32
	var dR, ir, is, it, iu, dS, dT, iv, dU, iw, dV, ix, iy, T, iz, dW int32
	var iA, dX, iB, iC, p, bs, iD, iE, iF, iG, iH, iI, iJ, aA, dY, dZ int32
	var d0, iK, bt, d1, d2, U, d3, iL, d4, iM, d5, iN, iO, bu, iP, iQ int32
	var iR, iS, d6, bv, ao, d7, d8, d9, ea, eb, iT, ec, iU, ed, iV, iW int32
	var ee, ef, eg, W, iX, bw, ae, iY, eh, bx, ei, by, ej, iZ, af, u int32
	var v, i0, ek, i1, el, i2, i3, N, em, i4, i5, ap, en, bz, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, X, bA, eB, aq, eC int32
	var ar, eD, V, o, i6, eE, i7, eF, i8, i9, q, ja, jb, jc, jd, eG int32
	var je, eH, bB, eI, eJ, bC, eK, jf, eL, bD, eM, jg, aB, eN, bE, bF int32
	var eO, jh, eP, bG, as, ji, jj, jk, aW, bH, eQ, bI, eR, jl, eS, bJ int32
	var eT, jm, eU, aC, bK, jn, aX, eV, eW, jo, jp, aY, eX, eY, eZ, e0 int32
	var e1, e2, bL, e3, bM, e4, e5, bN, e6, e7, e8, aZ, e9, fa, fb, a0 int32
	var fc, fd, fe, ff, fg, fh, fi, z, ag, jq, jr, js, jt, fj, fk, aD int32
	var fl, a1, fm, fn, fo, fp, aE, fq, fr, r, ah, ju, jv, jw, jx, fs int32
	var ft, fu, fv, jy, fw, fx, jz, jA, jB, jC, fy, fz, jD, fA, jE, fB int32
	var jF, jG, Y, jH, fC, jI, fD, jJ, jK, fE, fF, fG, fH, jL, bO, fI int32
	var jM, jN, jO, fJ, fK, jP, jQ, bP, a2, fL, g, i, fM, jR, jS, fN int32
	var jT, fO, bQ, jU, jV, jW, jX, fP, fQ, jY, jZ, fR, j0, fS, j1, fT int32
	var j2, j3, j4, j5, j6, fU, j7, fV, fW, fX, j8, fY, bR, j9, bS, ka int32
	var fZ, f0, kb, kc, f1, f2, kd, f3, ke, f4, kf, f5, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, O, kr, bT, f6, a3, at, bU, f7, f8 int32
	var f9, ks, ga, kt, gb, ku, kv, gc, gd, ge, gf, gg, gh, au, av, gi int32
	var gj, gk, w, x, y, ai, aF, aG, aH, gl, gm, kw, bV, gn, kx, ky int32
	var gp, gq, j, k, l, n, a4, gr, gs, A, B, C, D, a5, gt, gu int32
	var aI, Z, aJ, aK, a6, gv, gw, gx, gy, gz, bW, bX, a7, kz, a8, bY int32
	var bZ, a9, ba, gA, aa, ab, ac, gB, gC, P, E, bb, gD, gE, bc, gF int32
	var gG, aL, aM int32
	var kA int64
	var gH, b0, kB float64
	_, _, _, _, _ = gQ, gU, gX, jp, ko
	gI = m.G0
	b = gI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gJ
	kA = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kA
	if l3 == 0 {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto w
	}
	if bd == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 91538
	gU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bd
	}
	cc = ak + 6331
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 1 {
		goto bf
	}
	cd = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	if l2 < 1 {
		goto bh
	}
	ce = ak + 30434
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ak+123345, b)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	ch = m.G1
	Fn13086(m, ch+91409, 72, ch+1379)
	a = m.M
	aL = 0
	aM = b
p:
	m.G0 = aM + 112
	return aL
e:
	bb = *(*int32)(unsafe.Add(a, uint32(E)+80))
	if bb == 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gD {
		goto y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gE
	if gE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bc == 0 {
		aL = P
		aM = E
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gF {
		aL = P
		aM = E
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gG
	if gG != 0 {
		aL = P
		aM = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = P
	aM = E
	goto p
g:
	if ac == 0 {
		P = aa
		E = ab
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		P = aa
		E = ab
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		P = aa
		E = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = aa
	E = ab
	goto e
ad:
	if 1073741823 < bZ {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	gA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gA
	if gA != 0 {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	aa = a8
	ab = a9
	ac = ba
	goto g
ae:
	if a7 != 0 {
		goto bj
	}
	aa = bW
	ab = b
	ac = bX
	goto g
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gx {
		goto A
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gy
	if gy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	gz = m.G1
	Fn13086(m, gz+91409, aJ, gz+1379)
	a = m.M
	bW = 0
	bX = aI
	a7 = aK
	goto ae
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 == 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gt {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gu
	if gu != 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aI = A
	Z = B
	aJ = C
	aK = D
	goto h
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gr {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gs
	if gs != 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = j
	B = k
	C = l
	D = n
	goto c
af:
	gq = 0
	j = gq
	k = aj
	l = gp
	n = gq
	goto a
bk:
	if cb == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bm:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cj = m.Env.PyObject_VectorcallMethod(m, gZ, b+88, int32(-2147483647), bk)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cj != 0 {
		P = cj
		E = b
		goto e
	}
	cm = 0
	A = cm
	B = bk
	C = 74
	D = cm
	goto c
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[420])))
	cb = Fn13151(m, F, gT)
	a = m.M
	if aj <= cb {
		goto bk
	}
	gp = 73
	goto af
aa:
	switch l2 + -1 {
	case 0:
		bi = 0
		goto ah
	case 1:
		goto bn
	default:
		goto bc
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aP == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ab:
	bg = 0
	gK = m.G1
	gL = Fn13133(m, l3, l1+l2<<2, b+88, bg, b+80, l2, bd, gK+91538, bg)
	a = m.M
	if gL < bg {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b4 != 0 {
		bh = b4
		goto bo
	}
	gM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[421])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b5 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bh = aN
bo:
	if l2 != 0 {
		F = bh
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gN != 0 {
		F = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 91538
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 123923
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aO+123345, b+48)
	a = m.M
	goto w
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	goto ab
bb:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto ac
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	if bi != 0 {
		F = bi
		goto q
	}
	gR = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[421])))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	F = aR
	goto q
bn:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b8 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	bi = aQ
	goto ah
bd:
	cc = ak + 7301
	goto be
bf:
	cd = 1
	goto bg
bh:
	ce = ak + 123923
	goto bi
bl:
	g0 = m.G31
	if F == g0 {
		goto ai
	}
	g1 = m.G30
	if F == g1 {
		goto ai
	}
	g2 = m.G5
	if F != g2 {
		goto bv
	}
ai:
	g3 = m.G31
	cq = base.B2i32(F == g3)
bw:
	if cq == 0 {
		goto aj
	}
	g4 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[422])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cs == 0 {
		goto bx
	}
	g6 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	G = g6
by:
	if G != 0 {
		goto bz
	}
	gp = 76
	goto af
bv:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if cn <= co {
		cq = co
		goto bw
	}
	cp = 0
	j = cp
	k = cp
	l = 76
	n = cn
	goto a
aj:
	kw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[423])))
	gn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gn {
		P = bV
		E = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gn + 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[423])))
	P = ky
	E = b
	goto e
bx:
	g7 = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	G = g7
	goto by
bz:
	g8 = m.G31
	if G == g8 {
		goto ak
	}
	g9 = m.G30
	if G == g9 {
		goto ak
	}
	ha = m.G5
	if G != ha {
		goto bA
	}
ak:
	hb = m.G31
	cv = base.B2i32(G == hb)
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cv != 0 {
		goto aj
	}
	hc = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cy {
		goto bC
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cy + 1
bC:
	he = m.G5
	f = 0
	d = he
bD:
	hf = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[424])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cA == 0 {
		goto bE
	}
	hh = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	Q = hh
bF:
	if Q == 0 {
		goto am
	}
	hj = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[425])))
	hk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if cC == 0 {
		goto bG
	}
	hl = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, Q, cB)
	a = m.M
	H = hl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	if H != 0 {
		goto bI
	}
	ai = Q
	aF = f
	aG = 82
	aH = d
r:
	gl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gl {
		goto an
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	if gm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	j = aF
	k = aj
	l = aG
	n = aH
	goto a
bA:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bB
	}
	ai = G
	aF = 0
	aG = 76
	aH = ct
	goto r
b:
	j = w
	k = 0
	l = x
	n = y
	goto a
am:
	w = f
	x = 82
	y = d
	goto b
ao:
	w = f
	x = 83
	y = d
	goto b
ap:
	ju = m.G31
	if r == ju {
		goto aq
	}
	jv = m.G30
	if r == jv {
		goto aq
	}
	jw = m.G5
	if r != jw {
		goto bJ
	}
aq:
	jx = m.G31
	fu = base.B2i32(r == jx)
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fu != 0 {
		goto bL
	}
	jy = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[422])))
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if fx == 0 {
		goto bM
	}
	jz = m.G31
	jA = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, c, fw, jz)
	a = m.M
	fy = jA
bN:
	fz = 0
	if fz <= fy {
		goto bO
	}
	au = fz
	av = 107
i:
	j = ah
	k = au
	l = av
	n = r
	goto a
j:
	r = d
	ah = e
	goto ap
B:
	j = e
	k = 0
	l = 88
	n = d
	goto a
bP:
	fl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = af
	if a1 == 0 {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto C
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto D
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fp
	if fp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aE = 0
	if v == aE {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	k = aE
	l = aD
	n = d
	goto a
bE:
	hi = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	Q = hi
	goto bF
bG:
	hm = m.Env.PyObject_GetAttr(m, Q, cB)
	a = m.M
	H = hm
	goto bH
bI:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	hn = m.G31
	if H == hn {
		goto as
	}
	ho = m.G30
	if H == ho {
		goto as
	}
	hp = m.G5
	if H != hp {
		goto bQ
	}
as:
	hq = m.G31
	cG = base.B2i32(H == hq)
bR:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto at
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[424])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cG == cJ {
		goto bS
	}
	if aU == 0 {
		goto bT
	}
	ht = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	R = ht
bU:
	if R == 0 {
		goto ao
	}
	hv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[426])))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cL == 0 {
		goto bV
	}
	hx = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, R, cK)
	a = m.M
	h = hx
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto bX
	}
	ai = R
	aF = f
	aG = 83
	aH = d
	goto r
bQ:
	cF = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if cF < 0 {
		goto am
	}
	cG = cF
	goto bR
au:
	goto bP
k:
	jq = m.G31
	if z == jq {
		goto av
	}
	jr = m.G30
	if z == jr {
		goto av
	}
	js = m.G5
	if z != js {
		goto bY
	}
av:
	jt = m.G31
	fk = base.B2i32(z == jt)
bZ:
	if fk == 0 {
		f = ag
		d = z
		goto bD
	}
	r = z
	ah = ag
	goto ap
f:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	if f == dP {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ir = m.G31
	if e == ir {
		goto aw
	}
	is = m.G30
	if e == is {
		goto aw
	}
	it = m.G5
	if e != it {
		goto b0
	}
aw:
	iu = m.G31
	dT = base.B2i32(e == iu)
b1:
	if dT == 0 {
		goto j
	}
	iv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[427])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dV == 0 {
		goto b2
	}
	ix = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	T = ix
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto b4
	}
	A = e
	B = 0
	C = 88
	D = d
	goto c
ax:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = br
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	L = m.Env.PyObject_VectorcallMethod(m, iq, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if L == dO {
		w = f
		x = cU
		y = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto f
bS:
	if aU == 0 {
		goto b6
	}
	hM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	S = hM
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		goto aB
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[429])))
	hP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto b8
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, S, c0)
	a = m.M
	I = hQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto ca
	}
	A = f
	B = 0
	C = 96
	D = d
	goto c
bT:
	hu = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	R = hu
	goto bU
bV:
	hy = m.Env.PyObject_GetAttr(m, R, cK)
	a = m.M
	h = hy
	goto bW
bX:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		goto aC
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	hz = m.G31
	if h == hz {
		goto aD
	}
	hA = m.G30
	if h == hA {
		goto aD
	}
	hB = m.G5
	if h != hB {
		goto cb
	}
aD:
	hC = m.G31
	cP = base.B2i32(h == hC)
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if cP != 0 {
		goto cd
	}
	if 1073741823 < ad {
		goto aE
	}
	cQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	hD = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[430])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cT == cR {
		goto ce
	}
	hF = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	s = hF
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	cU = 84
	if s != 0 {
		goto cg
	}
	w = f
	x = cU
	y = d
	goto b
cb:
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cO < 0 {
		goto ao
	}
	cP = cO
	goto cc
cg:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
ch:
	cW = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[431])))
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[432])))
	hI = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bl, hI)
	a = m.M
	if aw == 0 {
		goto ci
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cX {
		an = aw
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cX + 1
	an = aw
	goto F
cd:
	if ad < 1073741824 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = h
	goto f
ce:
	hG = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	s = hG
	goto cf
cj:
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if ad == 1073741823 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad == 0 {
		br = h
		goto ax
	}
	e = h
	goto f
ci:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto aF
	}
	hJ = m.G11
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, cY, hK)
	a = m.M
	if hL != 0 {
		goto ck
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
aF:
	cZ = Fn13088(m, bl)
	a = m.M
	if cZ != 0 {
		an = cZ
		goto F
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b6:
	hN = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	S = hN
	goto b7
aB:
	w = f
	x = 96
	y = d
	goto b
b8:
	hR = m.Env.PyObject_GetAttr(m, S, c0)
	a = m.M
	I = hR
	goto b9
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto aG
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	hS = m.G31
	if I == hS {
		goto aH
	}
	hT = m.G30
	if I == hT {
		goto aH
	}
	hU = m.G5
	if I != hU {
		goto cl
	}
aH:
	hV = m.G31
	c5 = base.B2i32(I == hV)
cm:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto aI
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	if c5 == c8 {
		goto cn
	}
	hW = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[430])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if da == 0 {
		goto co
	}
	hY = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	t = hY
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aV = 97
	if t == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = db + 1
cq:
	dc = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[431])))
	bm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[432])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bm, h1)
	a = m.M
	if ax == 0 {
		goto cr
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		al = ax
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd + 1
	al = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = m.Env.PyObject_VectorcallMethod(m, h6, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto aK
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto aL
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	if J == dm {
		w = f
		x = aV
		y = d
		goto b
	}
	if f == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h7 = m.G31
	if J == h7 {
		goto aN
	}
	h8 = m.G30
	if J == h8 {
		goto aN
	}
	h9 = m.G5
	if J != h9 {
		goto cs
	}
aN:
	ia = m.G31
	du = base.B2i32(J == ia)
ct:
	if du == 0 {
		goto cu
	}
	ay = J
cv:
	ij = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[424])))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dz == 0 {
		goto cw
	}
	il = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	K = il
cx:
	dA = 103
	if K == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dB + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bp = m.Env.PyObject_VectorcallMethod(m, io, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if dC < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if bp == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto aO
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = bp
	ag = ay
	goto k
cl:
	c4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if c4 < 0 {
		goto aB
	}
	c5 = c4
	goto cm
cn:
	ib = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[423])))
	dq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dq {
		dr = bn
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[423])))
	dr = id
cA:
	if f == 0 {
		goto I
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	ay = dr
	goto cv
co:
	hZ = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	t = hZ
	goto cp
cr:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cB
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, de, h3)
	a = m.M
	if h4 == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	df = Fn13088(m, bm)
	a = m.M
	if df == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	al = df
	goto aJ
cs:
	dp = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if 0 <= dp {
		du = dp
		goto ct
	}
	j = J
	k = 0
	l = 98
	n = d
	goto a
cu:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ig
	ih = m.G73
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	am = Fn13089(m, ii, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am == 0 {
		aI = J
		Z = bo
		aJ = 99
		aK = d
		goto h
	}
	Fn13134(m, am)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto aP
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx
	A = J
	B = dx
	C = 99
	D = d
	goto c
cw:
	im = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	K = im
	goto cx
cz:
	bq = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dE = bq
cD:
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto H
cC:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD
	goto cD
b5:
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if az == 1073741823 {
		e = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	if az != 0 {
		e = L
		goto f
	}
	br = L
	goto ax
b0:
	dS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dS {
		dT = dS
		goto b1
	}
	j = e
	k = 0
	l = 85
	n = d
	goto a
b2:
	iy = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	T = iy
	goto b3
b4:
	iz = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[435])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if dX == 0 {
		goto cE
	}
	iB = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	p = iB
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bs = 89
	if p != 0 {
		goto cG
	}
	j = e
	k = 0
	l = bs
	n = d
	goto a
cE:
	iC = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	p = iC
	goto cF
cG:
	iD = m.G5
	if p == iD {
		iE = m.G1
		iF = m.G10
		iG = *(*int32)(unsafe.Add(a, uint32(iF)))
		m.Env.PyErr_SetString(m, iG, iE+76850)
		a = m.M
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iI = m.G9
	if iH != iI {
		goto cH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ != 1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	U = p
s:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	iL = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[436])))
	iM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iM)+64))
	if d5 == d3 {
		goto cJ
	}
	iN = m.G1
	iO = m.Env.Py_EnterRecursiveCall(m, iN+19374)
	a = m.M
	if iO != 0 {
		goto J
	}
	bu = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, T, d4, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	ao = bu
cL:
	d7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto aR
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	iT = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[424])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iU)+76))
	if ed == eb {
		goto cM
	}
	iV = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, ao)
	a = m.M
	ee = iV
cN:
	if ee < 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto aS
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = iX
cO:
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ae == 0 {
		goto cP
	}
	iY = m.G5
	if ae != iY {
		goto cQ
	}
cP:
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if eh != 0 {
		bw = eh
		goto cO
	}
	bx = 0
	af = bx
	u = bx
	v = bx
cR:
	i0 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[424])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if el == 0 {
		goto cS
	}
	i2 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = i2
cT:
	if N == 0 {
		goto aT
	}
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = em + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ap = m.Env.PyObject_VectorcallMethod(m, i5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if en < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
K:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = er
	if ap == er {
		goto aT
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	if u == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if af == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if v != 0 {
		goto cW
	}
	z = ap
	ag = e
	goto k
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d0
	iK = m.G9
	bt = Fn13089(m, iK, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	if bt == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aV
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	U = bt
	goto s
cI:
	aA = m.Env.PyDict_Copy(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(dY <= 1073741823) {
		U = aA
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		U = aA
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = aA
	goto s
cJ:
	bv = m.Env.PyObject_Call(m, T, d4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if bv == 0 {
		goto B
	}
	ao = bv
	goto cL
J:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	j = e
	k = d6
	l = 88
	n = d
	goto a
cK:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP != 0 {
		goto J
	}
	iQ = m.G1
	iR = m.G12
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+55649)
	a = m.M
	goto J
cM:
	iW = m.Env.PyObject_SetAttr(m, c, ec, ao)
	a = m.M
	ee = iW
	goto cN
cQ:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei + 1
cX:
	by = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ej {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ej + 1
cY:
	iZ = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	u = by
	v = iZ
	goto cR
cS:
	i3 = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = i3
	goto cT
aT:
	X = *(*int32)(unsafe.Add(a, uint32(W)+88))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if X != 0 {
		goto cZ
	}
	eB = 0
	V = eB
	o = eB
N:
	i6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[437])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eF == 0 {
		goto c0
	}
	i8 = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	q = i8
c1:
	if q != 0 {
		goto c2
	}
	aD = 92
	goto au
cV:
	bz = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz == 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ep = bz
c4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto K
c3:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto K
	}
	ep = eo
	goto c4
cW:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(ez <= 1073741823) {
		z = ap
		ag = e
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eA
	if eA != 0 {
		z = ap
		ag = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = ap
	ag = e
	goto k
cZ:
	aq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC + 1
c5:
	ar = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		V = 0
		o = aq
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		V = ar
		o = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD + 1
	V = ar
	o = aq
	goto N
c0:
	i9 = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	q = i9
	goto c1
c2:
	if o == q {
		aX = 1
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+84))
	if -1 < jb {
		goto O
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if jc&64 == 0 {
		goto O
	}
	jd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < eG {
		goto aW
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if je&64 == 0 {
		goto aW
	}
	eH = 1
	if o == q {
		aB = eH
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bB == 0 {
		goto c6
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if eJ < 1 {
		aB = eI
		goto l
	}
	bC = bB + 16
	eK = eJ
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if jf == q {
		goto c8
	}
	eL = eK + -1
	if eL == 0 {
		aB = eI
		goto l
	}
	bC = bC + 4
	eK = eL
	goto c7
t:
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	if X == 0 {
		goto aY
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if jo == V {
		goto aY
	}
	jp = m.Env.PyException_SetTraceback(m, X, V)
	a = m.M
aY:
	aY = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = X
	if aY == 0 {
		goto P
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto P
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if V == 0 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e1 {
		goto R
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e2
	if e2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if aX != 0 {
		goto c9
	}
	aD = 91
	goto au
O:
	jn = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aX = jn
	goto t
aW:
	if eG&67108864 == 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bE {
		goto da
	}
	bK = 0
aZ:
	aX = bK
	goto t
a0:
	aX = eN
	goto t
l:
	eN = aB
	goto a0
c6:
	bD = o
db:
	if bD == 0 {
		goto dc
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if eM != q {
		bD = eM
		goto db
	}
	aB = eH
	goto l
c8:
	eN = 1
	goto a0
dc:
	jg = m.G14
	aB = base.B2i32(q == jg)
	goto l
da:
	bF = q + 16
	eO = bE
dd:
	jh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if o == jh {
		goto de
	}
	eP = eO + -1
	if eP != 0 {
		bF = bF + 4
		eO = eP
		goto dd
	}
	bG = 0
df:
	as = *(*int32)(unsafe.Add(a, uint32(q+16+bG<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(as)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	if -1 < jj {
		goto m
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if jk&64 == 0 {
		goto m
	}
	aW = 1
	if o == as {
		aC = aW
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bH == 0 {
		goto dg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if eQ < 1 {
		goto m
	}
	bI = bH + 16
	eR = eQ
dh:
	jl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if jl == as {
		aC = aW
		goto n
	}
	eS = eR + -1
	if eS == 0 {
		goto m
	}
	bI = bI + 4
	eR = eS
	goto dh
de:
	bK = 1
	goto aZ
n:
	bK = aC
	goto aZ
di:
	aC = 0
	goto n
m:
	eU = bG + 1
	if eU != bE {
		bG = eU
		goto df
	}
	goto di
dg:
	bJ = o
dj:
	if bJ == 0 {
		goto dk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if eT != as {
		bJ = eT
		goto dj
	}
	aC = aW
	goto n
dk:
	jm = m.G14
	if as == jm {
		aC = aW
		goto n
	}
	goto m
c9:
	e3 = m.G1
	Fn13086(m, e3+91409, 91, e3+1379)
	a = m.M
	Fn13148(m, W, b+104, b+108, b+100)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto a1
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e6 {
		goto a2
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = e7
	if e7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a2:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e8
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == e8 {
		goto S
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto S
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
S:
	fb = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = af
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fc
	if a0 == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fh {
		goto j
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fi
	if fi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto j
bY:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fj {
		fk = fj
		goto bZ
	}
	w = ag
	x = 104
	y = z
	goto b
a3:
	A = ah
	B = gj
	C = gk
	D = r
	goto c
a4:
	bW = gi
	bX = ah
	a7 = r
	goto ae
a5:
	w = ah
	x = a2
	y = r
	goto b
bJ:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fs <= ft {
		fu = ft
		goto bK
	}
	au = fs
	av = 106
	goto i
bL:
	jO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[438])))
	fK = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if fK == 0 {
		goto dl
	}
	jP = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	bP = jP
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	if bP != 0 {
		goto dn
	}
	gj = 0
	gk = 110
	goto a3
bM:
	jB = m.G31
	jC = m.Env.PyObject_SetAttr(m, c, fw, jB)
	a = m.M
	fy = jC
	goto bN
bO:
	jD = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[438])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fB == 0 {
		goto do
	}
	jF = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, c, fA)
	a = m.M
	Y = jF
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto dq
	}
	gj = 0
	gk = 108
	goto a3
do:
	jG = m.Env.PyObject_GetAttr(m, c, fA)
	a = m.M
	Y = jG
	goto dp
dq:
	jH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[439])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if fD == 0 {
		goto dr
	}
	jJ = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, c, fC, Y)
	a = m.M
	fE = jJ
ds:
	fF = 0
	if fF <= fE {
		goto dt
	}
	au = fF
	av = 108
	goto i
dr:
	jK = m.Env.PyObject_SetAttr(m, c, fC, Y)
	a = m.M
	fE = jK
	goto ds
dt:
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fG {
		goto a6
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fH
	if fH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jL = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[423])))
	fI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fI {
		gi = bO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fI + 1
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[423])))
	gi = jN
	goto a4
dl:
	jQ = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	bP = jQ
	goto dm
dn:
	a2 = 110
	fL = m.Env.PyObject_Size(m, r)
	a = m.M
	if fL == -1 {
		goto a5
	}
	g = m.Env.PyLong_FromSsize_t(m, fL)
	a = m.M
	if g == 0 {
		goto a5
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jR = m.G35
	if fM != jR {
		goto du
	}
	jS = m.G5
	if g == jS {
		goto dv
	}
	fN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fN) {
		goto dw
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fO = jT * (1 - fN&3)
	if fO != 0 {
		goto dx
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bQ < 1073741824 {
		bT = bQ
		goto V
	}
	a3 = bQ
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	at = i
	bU = a3
dy:
	if 1073741823 < bU {
		goto a7
	}
	f7 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	ks = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[438])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kt)+76))
	if gb == 0 {
		goto dz
	}
	ku = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, c, ga, at)
	a = m.M
	gc = ku
dA:
	gd = 0
	if gc < gd {
		au = gd
		av = a2
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if gg <= 1073741823 {
		goto dB
	}
	aa = r
	ab = b
	ac = ah
	goto g
V:
	f6 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	a3 = f6
	goto W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O == 0 {
		au = g
		av = a2
		goto i
	}
	kr = *(*int32)(unsafe.Add(a, uint32(i)))
	at = O
	bU = kr
	goto dy
dC:
	kq = m.Env.PyLong_FromSsize_t(m, fY+fV)
	a = m.M
	O = kq
	goto d
dD:
	kp = m.Env.PyNumber_InPlaceAdd(m, i, g)
	a = m.M
	O = kp
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	au = g
	av = a2
	goto i
du:
	j5 = m.G36
	if fM != j5 {
		goto dD
	}
	j6 = m.G5
	if g == j6 {
		goto Y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(fU) {
		goto dE
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = j7 * (1 - fU&3)
	if fV != 0 {
		goto dF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		O = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fW + 1
	O = g
	goto d
dv:
	jW = m.G5
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if fP == 0 {
		goto u
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto u
	}
	jY = m.G41
	jZ = m.G5
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, i, jZ)
	a = m.M
	if jY != fR {
		O = fR
		goto d
	}
	j0 = m.G41
	fS = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < fS {
		goto u
	}
	j1 = m.G41
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = fT
	if fT != 0 {
		goto u
	}
	j2 = m.G41
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
u:
	j3 = m.G1
	j4 = m.G5
	Fn13154(m, i, j4, j3+123302, 1)
	a = m.M
	goto X
Z:
	kB = *(*float64)(unsafe.Add(a, uint32(i)+8))
	jV = m.Env.PyFloat_FromDouble(m, base.F64_add(b0, kB))
	a = m.M
	O = jV
	goto d
dw:
	gH = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(gH, float64(-1)) != 0 {
		b0 = gH
		goto Z
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU != 0 {
		goto X
	}
	b0 = float64(-1)
	goto Z
dx:
	b0 = base.F64_convert_i32_s(fO)
	goto Z
Y:
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kc)+48))
	if f1 == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 == 0 {
		goto v
	}
	kd = m.G41
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	if kd != f3 {
		O = f3
		goto d
	}
	ke = m.G41
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < f4 {
		goto v
	}
	kf = m.G41
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = f5
	if f5 != 0 {
		goto v
	}
	kg = m.G41
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ki
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 88
	km = m.G10
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, kl+123706, b+32)
	a = m.M
	goto X
ba:
	ka = m.G36
	fZ = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	if fZ == 0 {
		goto Y
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if f0 == 0 {
		goto Y
	}
	kb = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	O = kb
	goto d
dE:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j9&1 == 0 {
		goto ba
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if bS < 1073741824 {
		bT = bS
		goto V
	}
	a3 = bS
	goto W
dF:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fX) {
		goto ba
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fY = j8 * (1 - fX&3)
	if fY != 0 {
		goto dC
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bR {
		a3 = bR
		goto W
	}
	bT = bR
	goto V
dz:
	kv = m.Env.PyObject_SetAttr(m, c, ga, at)
	a = m.M
	gc = kv
	goto dA
dB:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	a8 = r
	bY = r
	bZ = gh
	a9 = b
	ba = ah
	goto ad
bj:
	kz = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = bW
	bY = a7
	bZ = kz
	a9 = b
	ba = bX
	goto ad
}
