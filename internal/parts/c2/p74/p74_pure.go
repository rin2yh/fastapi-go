//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p73"
	"unsafe"
)

func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj
	hk = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27185
	fs = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cr = U + 6388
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
	fv = m.Env.PyErr_Format(m, fu, U+122245, b)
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
	Fn1574(m, fg+12151, 99, fg+1087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 27185
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, ba+122245, b+32)
	a = m.M
	goto h
b:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[3])))
	bs = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[4])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[5])))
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
	Fn1574(m, eQ+12151, o, eQ+1087)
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
	fl = Fn1657(m, l3, l1+l2<<2, b+96, b+64, l2, bg, fk+12441)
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
	cr = U + 6849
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
	fy = m.G13
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cw, fz)
	a = m.M
	if fA == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cx = Fn1577(m, bs)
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
	fG = m.G27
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
	d = Fn1566(m, Y, cH, cG)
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
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[6])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[7])))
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
	fN = m.G22
	if r == fN {
		goto S
	}
	fO = m.G21
	if r == fO {
		goto S
	}
	fP = m.G5
	if r != fP {
		goto a9
	}
S:
	fQ = m.G22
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[8])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dE
	gG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[10])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(bG+196192+bL<<2)))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[11])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[3])))
	bv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[12])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[13])))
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
	fT = m.G13
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c3, fU)
	a = m.M
	if fV == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c4 = Fn1577(m, bv)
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
	i = Fn1566(m, y, b+100, -2147483647)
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
	f0 = m.G26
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
	gd = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[3])))
	bz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[14])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[15])))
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
	j = Fn1566(m, z, b+100, -2147483647)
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
	gm = m.G26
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
	dA = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[16])))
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
	f1 = m.G24
	if bx != f1 {
		goto bK
	}
	f2 = m.G24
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
	f5 = m.G25
	if bx == f5 {
		f6 = m.G25
		f7 = *(*int32)(unsafe.Add(a, uint32(f6)+44))
		f8 = m.T0[f7].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aK = f8
		goto al
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[17])))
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
	gf = m.G13
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, di, gg)
	a = m.M
	if gh == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dj = Fn1577(m, bz)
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
	gn = m.G24
	if bB != gn {
		goto bN
	}
	gp = m.G24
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
	gs = m.G25
	if bB == gs {
		gt = m.G25
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aM = gv
		goto an
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[17])))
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
	gS = m.G34
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+54868)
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[18])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[19])))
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
	g1 = m.G22
	if t == g1 {
		goto as
	}
	g2 = m.G21
	if t == g2 {
		goto as
	}
	g3 = m.G5
	if t != g3 {
		goto bS
	}
as:
	g4 = m.G22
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
	el = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[19])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[20])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[21])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[18])))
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
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, ew, b, aJ, aK, aL, bf, aM, bg, aN, bh, aO, bi, aP, bj, aQ int32
	var ex, ey, bk, ez, bl, eA, bm, ae, bn, eB, bo, eC, bp, af, bq, eD int32
	var br, eE, bs, ag, eF, aR, eG, aS, ah, bt, bu, ai, bv, bw, bx, aj int32
	var by, aT, aU, aV, aW, bz, aX, bA, eH, bB, eI, bC, aY, eJ, bD, eK int32
	var bE, aZ, eL, bF, eM, bG, R, eN, bH, bI, eO, eP, eQ, S, l, T int32
	var ak, w, bJ, bK, bL, eR, a0, eS, U, bM, bN, eT, eU, eV, bO, a1 int32
	var bP, x, eW, bQ, eX, bR, eY, eZ, o, bS, bT, bU, e0, e1, al, a2 int32
	var bV, bW, bX, bY, E, V, bZ, b0, b1, c, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, e2, ca, e3, cb, cc, e4, e5, p, a3, cd, e6, ce, e7, cf int32
	var e8, e9, q, cg, ch, fa, a4, fb, ci, fc, fd, fe, ff, F, cj, ck int32
	var cl, W, fg, fh, G, cm, cn, am, co, cp, cq, cr, fi, s, cs, fj int32
	var fk, r, ct, cu, cv, cw, cx, cy, fl, cz, cA, y, fm, cB, cC, fn int32
	var fo, cD, e, fp, cE, cF, z, cG, cH, cI, an, fq, cJ, A, fr, ao int32
	var a5, cK, cL, cM, cN, H, X, cO, cP, a6, d, cQ, cR, cS, cT, cU int32
	var cV, cW, Y, fs, a7, B, ft, cX, a8, cY, a9, cZ, fu, ap, j, k int32
	var c0, fv, fw, aq, c1, c2, c3, c4, ar, c5, c6, c7, c8, c9, da, db int32
	var fx, dc, fy, dd, fz, de, I, J, K, L, fA, df, fB, fC, fD, dg int32
	var fE, fF, fG, fH, n, dh, di, dj, dk, fI, fJ, fK, fL, fM, ba, dl int32
	var dm, fN, bb, dn, as, do, dp, dq, dr, Z, at, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, au, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, fO, fP, dN, fQ, fR, fS, fT, N, dO, dP, dQ, dR, fU, fV, bc int32
	var bd, dS, dT, aa, ab, dU, dV, f, g, h, i, av, dW, dX, dY, dZ int32
	var O, P, ac, aw, d0, d1, ax, d2, d3, d4, be, t, u, v, d5, d6 int32
	var C, D, d7, d8, ay, d9, ea, az, eb, ec, aA, ed, ee, aB, ef, eg int32
	var aC, eh, ei, ej, aD, fW, fX, fY, aE, ek, el, aF, em, en, aG, eo int32
	var ep, aH, eq, er, aI, es, et, eu, ad int32
	var ev, fZ, f0, f1 int64
	_, _, _ = eN, eQ, fY
	Q = 0
	ew = m.G0
	b = ew - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	aJ = m.G1
	fZ = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	if l3 == Q {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto h
	}
	if aK == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 6204
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	eN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ax
	}
	bH = R + 6388
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 2 {
		goto az
	}
	bI = 5
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, R+122245, b)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto i
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eo {
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ep
	if ep != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eq {
		goto k
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = er
	if er != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aI == 0 {
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < es {
		goto l
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = et
	if et != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	eu = m.G1
	Fn2709(m, eu+6191, 998, eu+4148)
	a = m.M
	ad = 0
f:
	m.G0 = b + 128
	return ad
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE == 0 {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ek {
		goto e
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = el
	if el != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 6204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27185
	fW = m.G10
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aD+122245, b+32)
	a = m.M
	goto h
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bK + 1
aB:
	bL = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[25])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[26])))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a0, eS)
	a = m.M
	if U == 0 {
		goto aC
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	x = U
aE:
	eW = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[27])))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bR == 0 {
		goto aF
	}
	eY = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, x, bQ)
	a = m.M
	o = eY
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bS = 1004
	if o != 0 {
		goto aH
	}
	dU = 0
	dV = bS
aI:
	f = 0
	g = dU
	h = l
	i = dV
a:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	if g == 0 {
		O = f
		P = h
		ac = i
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		O = f
		P = h
		ac = i
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		O = f
		P = h
		ac = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = f
	P = h
	ac = i
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	d4 = m.G1
	Fn2709(m, d4+6191, ac, d4+4148)
	a = m.M
	be = 0
	if O == be {
		C = be
		D = P
		goto p
	}
	t = O
	u = be
	v = P
c:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		C = u
		D = v
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		C = u
		D = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = u
	D = v
p:
	if D == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aC == 0 {
		ad = C
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eh {
		ad = C
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei
	if ei != 0 {
		ad = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ad = C
	goto f
K:
	aS = 0
	switch l2 + -2 {
	case 0:
		aT = Q
		aU = aS
		aV = aS
		goto R
	case 1:
		bw = aS
		bx = Q
		goto S
	case 2:
		bu = Q
		goto T
	case 3:
		goto aJ
	default:
		goto aw
	}
L:
	aQ = 0
	ex = m.G1
	ey = Fn2835(m, l3, l1+l2<<2, b+64, aQ, b+96, l2, aK, ex+6204, aQ)
	a = m.M
	if ey < aQ {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk != 0 {
		ae = bk
		goto aK
	}
	ez = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bl {
		goto aL
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bl + 1
aL:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	ae = bm
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn != 0 {
		af = bn
		goto aM
	}
	eB = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bo {
		goto aN
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bo + 1
aN:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	af = bp
aM:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		ag = bq
		goto aO
	}
	eD = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < br {
		goto aP
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = br + 1
aP:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	ag = bs
aO:
	if 1 < uint32(l2) {
		S = ag
		l = ae
		T = af
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if eF == 0 {
		ej = l2
		goto Q
	}
	aR = l2 + 1
	if aR == 2 {
		S = ag
		l = ae
		T = af
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b+96+aR<<2)))
	if eG == 0 {
		ej = aR
		goto Q
	}
	S = ag
	l = ae
	T = af
	goto b
M:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	goto L
N:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto M
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	goto N
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	goto O
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bf {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bf + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	goto P
R:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bz + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aU != 0 {
		aY = aU
		goto aX
	}
	eH = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bB {
		goto aY
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = bB + 1
aY:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	aY = bC
aX:
	if aV != 0 {
		aZ = aV
		goto aZ
	}
	eJ = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bD {
		goto a0
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = bD + 1
a0:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	aZ = bE
aZ:
	if aT != 0 {
		S = aT
		l = aY
		T = aZ
		goto b
	}
	eL = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bF {
		goto a1
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bF + 1
a1:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	S = bG
	l = aY
	T = aZ
	goto b
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	aT = bx
	aU = aj
	aV = bw
	goto R
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	bw = ai
	bx = bu
	goto S
aJ:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	bu = ah
	goto T
ax:
	bH = R + 6849
	goto ay
az:
	bI = 2
	goto aA
aC:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto U
	}
	eT = m.G13
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bN, eU)
	a = m.M
	if eV != 0 {
		goto a5
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = bO
a6:
	dU = bP
	dV = 1004
	goto aI
U:
	a1 = Fn2728(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 != 0 {
		x = a1
		goto aE
	}
	bP = 0
	goto a6
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aF:
	eZ = m.Env.PyObject_GetAttr(m, x, bQ)
	a = m.M
	o = eZ
	goto aG
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = m.G27
	if e0 == e1 {
		goto a7
	}
	E = 0
	V = o
	bZ = b + 68
	b0 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	b1 = 0
	c = Fn2720(m, V, bZ, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if E == b1 {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	if c != 0 {
		goto a9
	}
	f = b6
	g = 0
	h = l
	i = bS
	goto a
a7:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
ba:
	bW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bW {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bW + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto X
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	E = a2
	V = al
	bZ = b + 64
	b0 = 2
	goto a8
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if e2&16 != 0 {
		goto bc
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	e3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[28])))
	cc = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if cc == ca {
		goto bd
	}
	e4 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, ak, cb)
	a = m.M
	p = e4
be:
	a3 = 0
	cd = 1007
	if p != 0 {
		goto bf
	}
	f = a3
	g = 0
	h = c
	i = cd
	goto a
d:
	f = 0
	g = aa
	h = c
	i = ab
	goto a
bc:
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cq + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	s = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	if s == 0 {
		cy = w
		goto bh
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cs + 1
bi:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[31])))
	r = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483647), s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if r != 0 {
		goto bj
	}
	cy = cx
bh:
	f = 0
	g = cy
	h = c
	i = 1008
	goto a
bd:
	e5 = m.Env.PyObject_GetAttr(m, ak, cb)
	a = m.M
	p = e5
	goto be
bf:
	e6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[32])))
	e7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cf == 0 {
		goto bk
	}
	e8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, p, ce)
	a = m.M
	q = e8
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q == 0 {
		f = a3
		g = p
		h = c
		i = cd
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	fa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[33])))
	fb = m.G5
	if a4 == fb {
		goto bm
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	fd = m.G26
	if ci == fd {
		goto ac
	}
	if fc&268435456 == 0 {
		goto ac
	}
bm:
	fe = m.Env.PyNumber_Remainder(m, a4, q)
	a = m.M
	F = fe
bn:
	cj = 1006
	if F != 0 {
		goto bo
	}
	f = a3
	g = 0
	h = c
	i = cj
	goto a
bk:
	e9 = m.Env.PyObject_GetAttr(m, p, ce)
	a = m.M
	q = e9
	goto bl
ac:
	ff = m.Env.PyUnicode_Format(m, a4, q)
	a = m.M
	F = ff
	goto bn
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	G = Fn2720(m, fh, b+68, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	if G == 0 {
		aa = W
		ab = cj
		goto d
	}
	am = 0
	Fn2757(m, G, am, am, am)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < co {
		goto af
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cp
	if cp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	O = am
	P = c
	ac = 1006
	goto g
bj:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[34])))
	y = m.Env.X_PyType_Lookup(m, cz, cA)
	a = m.M
	if y == 0 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fm)+136))
	if cB != 0 {
		goto bq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		e = y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cC + 1
	e = y
ag:
	fp = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[35])))
	z = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if z == 0 {
		goto br
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+136))
	if cH != 0 {
		goto bs
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cI + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	cJ = cG
	A = z
bu:
	fr = m.G27
	if cJ == fr {
		goto bv
	}
	H = 0
	X = A
	cO = b + 68
	cP = -2147483648
bw:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	d = Fn2720(m, X, cO, cP, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	if H == a6 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	if d == cU {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a7 = fs
bx:
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	if B == 0 {
		goto by
	}
	ft = m.G5
	if B != ft {
		goto bz
	}
by:
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cX != 0 {
		a7 = cX
		goto bx
	}
	a8 = 0
	ap = a8
	j = a8
	k = a8
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aq = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	if aq == c3 {
		goto bC
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ap
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	if ar == c5 {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	fx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[37])))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fy)+64))
	if dd != 0 {
		goto bD
	}
	fz = m.Env.PyObject_Call(m, e, dc, int32(0))
	a = m.M
	N = fz
ak:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dO {
		goto al
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	if dP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if N != 0 {
		goto bE
	}
	f = d
	g = 0
	h = c
	i = 1008
	goto a
am:
	aa = 0
	ab = 1008
	goto d
bq:
	cD = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, y, r, cz)
	a = m.M
	if cD != 0 {
		e = cD
		goto ag
	}
	goto am
bp:
	fn = m.G4
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetObject(m, fo, cA)
	a = m.M
	goto am
x:
	bc = 0
	bd = 1008
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		aa = bc
		ab = bd
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		aa = bc
		ab = bd
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = bc
	ab = bd
	goto d
br:
	fU = m.G4
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetObject(m, fV, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto x
bs:
	an = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, z, r, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = fq
	A = an
	goto bu
bv:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cK + 1
bF:
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cL + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	H = a5
	X = ao
	cO = b + 64
	cP = 1
	goto bw
bz:
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cY + 1
bH:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cZ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cZ + 1
bI:
	fu = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	ap = B
	j = a9
	k = fu
	goto bA
bD:
	fO = m.G1
	fP = m.Env.Py_EnterRecursiveCall(m, fO+12537)
	a = m.M
	if fP != 0 {
		goto ao
	}
	dN = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, e, dc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dN != 0 {
		N = dN
		goto ak
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		goto ao
	}
	fR = m.G1
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+50997)
	a = m.M
ao:
	N = 0
	goto ak
bC:
	de = m.G1
	Fn2709(m, de+6191, 1009, de+4148)
	a = m.M
	Fn2710(m, Y, b+120, b+124, b+116)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if L == 0 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fA)+64))
	if df != 0 {
		goto bJ
	}
	fB = m.Env.PyObject_Call(m, e, L, int32(0))
	a = m.M
	n = fB
ap:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if n == 0 {
		goto B
	}
	fI = m.G22
	if n == fI {
		goto as
	}
	fJ = m.G21
	if n == fJ {
		goto as
	}
	fK = m.G5
	if n != fK {
		goto bK
	}
as:
	fL = m.G22
	ba = base.B2i32(n == fL)
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	if ba < 0 {
		goto B
	}
	if ba != 0 {
		goto bM
	}
	fN = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2748(m, fN, I, J, K)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
B:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ap
	if as == 0 {
		goto C
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto C
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	Z = 0
	at = 1008
	if k == Z {
		f = d
		g = Z
		h = c
		i = at
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		f = d
		g = Z
		h = c
		i = at
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		f = d
		g = Z
		h = c
		i = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = d
	g = Z
	h = c
	i = at
	goto a
bM:
	if I == 0 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dv
	if dv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	if J == dw {
		goto F
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	if K == dz {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ap
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	if au == dD {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	dK = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < dL {
		t = d
		u = dK
		v = c
		goto c
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL + 1
	t = d
	u = dM
	v = c
	goto c
bJ:
	fC = m.G1
	fD = m.Env.Py_EnterRecursiveCall(m, fC+12537)
	a = m.M
	if fD != 0 {
		goto au
	}
	dg = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, e, L, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dg != 0 {
		n = dg
		goto ap
	}
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE != 0 {
		goto au
	}
	fF = m.G1
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+50997)
	a = m.M
au:
	n = 0
	goto ap
bK:
	fM = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ba = fM
	goto bL
bE:
	dQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dQ {
		t = d
		u = aq
		v = c
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dR
	if dR != 0 {
		t = d
		u = aq
		v = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = d
	u = aq
	v = c
	goto c
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, eI, b, eJ, bl, bm, bZ, eK, eL, E, aI, eM, eN, eO, aJ, b0 int32
	var an, bn, eP, b1, eQ, b2, eR, aK, eS, eT, eU, b3, b4, eV, j, aL int32
	var eW, eX, b5, eY, b6, eZ, e0, e1, e2, c, g, F, b7, e3, bo, e4 int32
	var ao, b8, b9, e5, e6, e7, ca, bp, G, e8, e9, fa, cb, cc, f, cd int32
	var ce, cf, cg, fb, bq, fc, ap, ch, ci, cj, fd, fe, ff, br, fg, aq int32
	var bs, ck, cl, fh, fi, bt, bu, cm, cn, bv, bw, co, cp, aM, aN, ar int32
	var aO, aP, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aQ, cB, cC int32
	var as, fj, cD, fk, fl, fm, fn, cE, H, cF, cG, fo, fp, cH, cI, aR int32
	var cJ, fq, cK, aS, cL, cM, at, fr, fs, ft, fu, fv, bx, fw, cN, cO int32
	var cP, fx, fy, fz, fA, aT, cQ, aU, cR, u, fB, aV, cS, cT, cU, fC int32
	var by, af, bz, cV, fD, fE, fF, bA, cW, cX, au, av, cY, cZ, fG, c0 int32
	var fH, c1, fI, e, d, fJ, fK, fL, fM, c2, c3, c4, aW, fN, c5, fO int32
	var c6, fP, fQ, v, bB, c7, fR, bC, fS, aw, c8, c9, fT, fU, fV, da int32
	var bD, I, fW, db, fX, dc, fY, fZ, h, dd, de, bE, f0, df, f1, f2 int32
	var f3, f4, dg, f5, f6, dh, f7, f8, di, dj, bF, J, dk, dl, f9, ga int32
	var bG, bH, dm, dn, gb, y, ag, bI, bJ, do, K, dp, bK, z, A, gc int32
	var gd, ah, dq, dr, ds, ax, dt, du, ge, gf, dv, gg, gh, ai, aj, dw int32
	var dx, bL, bM, dy, dz, L, aX, B, aY, ak, dA, dB, dC, dD, dE, dF int32
	var gi, dG, dH, gj, dI, dJ, ay, az, N, O, gk, gl, gm, gn, dK, dL int32
	var dM, dN, gp, dO, gq, gr, gs, gt, dP, gu, gv, dQ, gw, gx, dR, dS int32
	var bN, P, dT, dU, gy, gz, bO, bP, dV, dW, gA, C, al, Q, dX, w int32
	var x, gB, gC, bQ, dY, dZ, d0, bR, d1, d2, gD, aA, aB, aC, aD, aE int32
	var d3, d4, aF, aG, d5, d6, d7, bS, bT, bU, d8, d9, ea, bV, gE, gF int32
	var eb, ec, gG, gH, gI, gJ, R, S, T, U, V, bW, bX, am, ed, D int32
	var k, l, n, i, o, p, q, r, s, t, aZ, ee, ef, eg, eh, a0 int32
	var ei, ej, a1, ek, el, em, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, en, eo, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, bk, eF, eG, eH, aH int32
	var gK int64
	_, _, _, _, _, _, _ = eO, eU, fu, fz, f3, gs, gI
	bY = 0
	eI = m.G0
	b = eI - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	eJ = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	if l3 == bY {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto c
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 68406
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 122704
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, aK+122245, b+80)
	a = m.M
c:
	eH = m.G1
	Fn3370(m, eH+68388, 1854, eH+3301)
	a = m.M
	aH = 0
g:
	m.G0 = b + 176
	return aH
L:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	aL = 0
	if j != 0 {
		goto au
	}
	ed = 1855
av:
	D = 0
	k = D
	l = D
	n = D
	i = aL
	o = D
	p = ed
	q = D
	r = D
	s = D
	t = D
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ == 0 {
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ee {
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ef
	if ef != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eg {
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ei {
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ej
	if ej != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ek {
		goto l
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = el
	if el != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
l:
	em = m.G1
	Fn3370(m, em+68388, p, em+3301)
	a = m.M
	a2 = k
	a3 = l
	a4 = n
	a5 = 0
	a6 = o
	a7 = q
	a8 = r
	a9 = s
	ba = t
M:
	if j == 0 {
		W = a2
		X = a3
		Y = a4
		Z = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = ba
		goto m
	}
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
aw:
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < en {
		W = bb
		X = bc
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo
	if eo != 0 {
		W = bb
		X = bc
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = bb
	X = bc
	Y = bd
	Z = be
	aa = bf
	ab = bg
	ac = bh
	ad = bi
	ae = bj
m:
	if X == 0 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < et {
		goto p
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eu
	if eu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if Y == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ew
	if ew != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if ac == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if ab == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bk == 0 {
		aH = Z
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eF {
		aH = Z
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eG
	if eG != 0 {
		aH = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aH = Z
	goto g
ax:
	eV = m.Env.PyObject_GetAttr(m, an, b1)
	a = m.M
	j = eV
	goto L
ay:
	if E == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
v:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bn
	eP = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[39])))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if b2 == bn {
		goto ax
	}
	eR = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, an, b1)
	a = m.M
	j = eR
	goto L
J:
	if l2 != 1 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	an = aJ
	goto v
K:
	eK = m.G1
	eL = Fn3462(m, l3, l1+l2<<2, b+144, b+140, l2, bl, eK+68406)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eL < 0 {
		goto ay
	}
	if l2 != 0 {
		an = E
		goto v
	}
	if E != 0 {
		an = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 68406
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI + 122704
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aI+122245, b+112)
	a = m.M
	goto c
as:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	goto K
au:
	eW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eX = m.G28
	if eW != eX {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b5 <= eY>>1 {
		goto aC
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+b6<<2)))
	c = e0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto aD
	}
	ed = 1856
	goto av
aB:
	e2 = Fn3583(m, j)
	a = m.M
	c = e2
	goto N
aC:
	e1 = Fn3582(m, j)
	a = m.M
	c = e1
	goto N
aD:
	g = Fn3380(m, j, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g == 0 {
		F = 0
		k = F
		l = c
		n = F
		i = aL
		o = F
		p = 1857
		q = F
		r = F
		s = F
		t = F
		goto a
	}
	b7 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[40])))
	bo = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[41])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, e3, bo, e4)
	a = m.M
	if ao == 0 {
		goto aE
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	G = ao
aG:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[42])))
	fa = m.Env.PyObject_GetOptionalAttr(m, g, e9, b+144)
	a = m.M
	if fa != 0 {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cb + 1
aI:
	f = G
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[40])))
	bq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41])))
	fc = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bq, fc)
	a = m.M
	if ap == cf {
		goto aK
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ch < 1073741824 {
		goto aL
	}
	if f != ap {
		goto w
	}
P:
	fj = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < cD {
		goto aM
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = cD + 1
aM:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+87)))
	fn = m.G5
	if fm&4 == 0 {
		e = c
		d = fn
		goto Q
	}
	cE = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	H = 0
	cF = m.G5
	switch cE + 1 {
	case 0:
		k = f
		l = c
		n = cF
		i = H
		o = g
		p = 1863
		q = H
		r = H
		s = H
		t = H
		goto a
	default:
		e = c
		d = cF
	case 3:
		goto aN
	}
Q:
	fJ = m.G22
	if e == fJ {
		goto R
	}
	fK = m.G21
	if e == fK {
		goto R
	}
	fL = m.G5
	if e != fL {
		goto aO
	}
R:
	fM = m.G22
	c4 = base.B2i32(e == fM)
aP:
	if c4 != 0 {
		goto aQ
	}
	aW = 0
	ay = aW
	az = aW
	N = aW
	O = aW
aR:
	gk = m.G22
	if d == gk {
		goto S
	}
	gl = m.G21
	if d == gl {
		goto S
	}
	gm = m.G5
	if d != gm {
		goto aS
	}
S:
	gn = m.G22
	dM = base.B2i32(d == gn)
aT:
	if dM != 0 {
		goto aU
	}
	aF = N
	aG = O
x:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		a2 = f
		a3 = e
		a4 = d
		a5 = d5
		a6 = g
		a7 = aF
		a8 = aG
		a9 = ay
		ba = az
		goto M
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	a2 = f
	a3 = e
	a4 = d
	a5 = d7
	a6 = g
	a7 = aF
	a8 = aG
	a9 = ay
	ba = az
	goto M
y:
	am = 0
	k = am
	l = c
	n = am
	i = bX
	o = g
	p = 1858
	q = am
	r = am
	s = am
	t = am
	goto a
aE:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto T
	}
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b9, e6)
	a = m.M
	if e7 != 0 {
		goto aV
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ca
	bX = ca
	goto y
T:
	bp = Fn3383(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bp
	if bp == 0 {
		bX = aL
		goto y
	}
	G = bp
	goto aG
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cc == 0 {
		bX = aL
		goto y
	}
	f = cc
	goto aJ
U:
	as = 0
	k = f
	l = c
	n = as
	i = cB
	o = g
	p = cC
	q = as
	r = as
	s = as
	t = as
	goto a
V:
	cB = 0
	cC = 1859
	goto U
w:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G27
	if fh == fi {
		goto aX
	}
	aM = b + 148
	aN = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aP = Fn3379(m, aO, aM, aN)
	a = m.M
	if ar == 0 {
		goto A
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aP != 0 {
		goto aY
	}
	cB = cs
	cC = 1860
	goto U
X:
	if 1073741823 < bs {
		goto Y
	}
	ck = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	if f == aq {
		goto P
	}
	goto w
aK:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto aZ
	}
	fd = m.G13
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, cj, fe)
	a = m.M
	if ff == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	br = Fn3383(m, bq)
	a = m.M
	if br == 0 {
		goto V
	}
	fg = *(*int32)(unsafe.Add(a, uint32(br)))
	aq = br
	bs = fg
	goto X
aL:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci
	aq = ap
	bs = ci
	goto X
Y:
	if f == aq {
		goto P
	}
	goto w
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cm {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cm + 1
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cn {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cn + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = 2
	bw = b + 144
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		aM = bw
		aN = bv
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		aM = bw
		aN = bv
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aM = bw
	aN = bv
	goto z
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto a2
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
a2:
	aQ = 0
	bb = f
	bc = c
	bd = 0
	be = cA
	bf = g
	bg = aQ
	bh = aQ
	bi = aQ
	bj = aQ
	goto aw
b:
	bW = 0
	k = f
	l = R
	n = S
	i = T
	o = g
	p = U
	q = V
	r = bW
	s = bW
	t = bW
	goto a
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	gE = m.G5
	gF = Fn3511(m)
	a = m.M
	if gF != 0 {
		R = c
		S = gE
		T = af
		U = aV
		V = bV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8
	eb = m.G1
	if af != 0 {
		goto a3
	}
	ec = 27185
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb + ec
	gG = m.G17
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, eb+52540, b+64)
	a = m.M
	gJ = m.G5
	R = c
	S = gJ
	T = af
	U = aV
	V = bV
	goto b
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G29
	if cG == fo {
		goto a5
	}
	fp = m.G28
	if cG != fp {
		goto a6
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cH != 2 {
		at = cH
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cJ {
		cK = cI
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 1
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = fq
a7:
	aS = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cL {
		au = aS
		av = aR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cL + 1
	au = aS
	av = aR
h:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	fG = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < c0 {
		goto ae
	}
	fH = m.G5
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = c1
	if c1 != 0 {
		goto ae
	}
	fI = m.G5
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = av
	d = au
	goto Q
a8:
	fC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	af = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if af != 0 {
		goto a9
	}
	d8 = 0
	goto aa
af:
	R = c
	S = cS
	T = cT
	U = cU
	V = 0
	goto b
a6:
	u = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	fB = m.G5
	aV = 1864
	if u != 0 {
		goto a8
	}
	cS = fB
	cT = H
	cU = aV
	goto af
ba:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ + 1
bb:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cR {
		au = aU
		av = aT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cR + 1
	au = aU
	av = aT
	goto h
ac:
	if at < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fr = m.G1
	fs = m.G17
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, fr+122329, b+32)
	a = m.M
	fv = m.G5
	R = c
	S = fv
	T = H
	U = 1864
	V = 0
	goto b
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM == 2 {
		goto ba
	}
	at = cM
	goto ac
bc:
	bx = 0
	fw = m.G5
	cN = 1864
	if at < bx {
		cS = fw
		cT = bx
		cU = cN
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	cO = m.G1
	if at == 1 {
		goto bd
	}
	cP = 27185
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO + cP
	fx = m.G17
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, cO+52540, b+48)
	a = m.M
	fA = m.G5
	R = c
	S = fA
	T = bx
	U = cN
	V = 0
	goto b
bd:
	cP = 122704
	goto be
a9:
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	if bz == 0 {
		d8 = 1
		goto aa
	}
	cV = 0
	fD = m.T0[by].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	fE = Fn3516(m, fD, 2)
	a = m.M
	fF = m.G5
	if !(cV <= fE) {
		bA = 0
		k = f
		l = c
		n = fF
		i = af
		o = g
		p = aV
		q = cV
		r = bA
		s = bA
		t = bA
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	au = bz
	av = af
	goto h
aO:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto aP
	}
	R = e
	S = d
	T = c2
	U = 1865
	V = 0
	goto b
B:
	bU = 0
	k = f
	l = e
	n = d
	i = bT
	o = g
	p = 1867
	q = bU
	r = bU
	s = bU
	t = v
	goto a
C:
	k = f
	l = e
	n = d
	i = K
	o = g
	p = bS
	q = ax
	r = ah
	s = h
	t = v
	goto a
aQ:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[43])))
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if c6 == 0 {
		goto bf
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, g, c5)
	a = m.M
	v = fP
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	bB = 0
	if v != 0 {
		goto bh
	}
	R = e
	S = d
	T = bB
	U = 1866
	V = 0
	goto b
bf:
	fQ = m.Env.PyObject_GetAttr(m, g, c5)
	a = m.M
	v = fQ
	goto bg
bh:
	c7 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[40])))
	bC = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[44])))
	fS = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bC, fS)
	a = m.M
	if aw == 0 {
		goto bi
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	I = aw
bk:
	fW = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[45])))
	fX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dc == 0 {
		goto bl
	}
	fY = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, I, db)
	a = m.M
	h = fY
bm:
	if h == 0 {
		bT = bB
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	f0 = m.G5
	if e != f0 {
		goto bn
	}
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df + 19817
	f1 = m.G4
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, df+122409, b+16)
	a = m.M
	f4 = m.G5
	bI = f4
	bJ = bE
ai:
	do = 0
	k = f
	l = bI
	n = d
	i = bJ
	o = g
	p = 1868
	q = do
	r = do
	s = h
	t = v
	goto a
bi:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aj
	}
	fT = m.G13
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c9, fU)
	a = m.M
	if fV != 0 {
		goto bo
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	bT = da
	goto B
aj:
	bD = Fn3383(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bD
	if bD == 0 {
		bT = bB
		goto B
	}
	I = bD
	goto bk
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bl:
	fZ = m.Env.PyObject_GetAttr(m, I, db)
	a = m.M
	h = fZ
	goto bm
ak:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	z = bK
	A = bK
al:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gd = Fn3506(m, K, gc, b+164, b+168, b+172, dp)
	a = m.M
	switch gd + 1 {
	case 0:
		k = f
		l = e
		n = d
		i = K
		o = g
		p = 1868
		q = z
		r = A
		s = h
		t = v
		goto a
	case 1:
		goto bp
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if A == 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if z == ds {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = du
	if du != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gf = m.G26
	if ge != gf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dv + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G27
	if gg == gh {
		goto bs
	}
	L = h
	aX = -2147483647
	B = 0
	aY = b + 148
F:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	ak = Fn3379(m, L, aY, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	if B == 0 {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = 1870
	if ak == dE {
		bS = dF
		goto C
	}
	gi = m.Env.PyObject_SetItem(m, v, ak, ax)
	a = m.M
	if gi < 0 {
		bS = dF
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	z = ax
	A = ah
	goto al
ao:
	K = J
	dp = 0
	goto ak
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f5 = m.G9
	f6 = m.G1
	if dg == f5 {
		goto bt
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[46])))
	f7 = m.G33
	if dg != f7 {
		goto bu
	}
bt:
	f8 = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f8
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		y = e
		ag = 1
		goto d
	}
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = di + dj
	y = e
	ag = dj
d:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	if y != 0 {
		K = y
		dp = ag
		goto ak
	}
	bI = e
	bJ = 0
	goto ai
bu:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	if dh == bF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	J = m.Env.PyObject_VectorcallMethod(m, dh, b+144, int32(-2147483647), int32(0))
	a = m.M
	if J != 0 {
		goto bw
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	bI = e
	bJ = dk
	goto ai
bv:
	gb = m.Env.PyObject_GetIter(m, e)
	a = m.M
	y = gb
	ag = bF
	goto d
bw:
	dl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f9 = m.G29
	if dl == f9 {
		goto ao
	}
	ga = m.G28
	if dl == ga {
		goto ao
	}
	bG = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bH = 0
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		y = bG
		ag = bH
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		y = bG
		ag = bH
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = bG
	ag = bH
	goto d
bp:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	ay = h
	az = v
	N = z
	O = A
	goto aR
bq:
	gj = m.Env.PyObject_SetItem(m, v, ah, ax)
	a = m.M
	if 0 <= gj {
		z = ax
		A = ah
		goto al
	}
	bS = 1872
	goto C
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw + 1
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	bL = 2
	bM = b + 144
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		L = aj
		aX = bL
		B = ai
		aY = bM
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		L = aj
		aX = bL
		B = ai
		aY = bM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aj
	aX = bL
	B = ai
	aY = bM
	goto F
bz:
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		aF = w
		aG = x
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4
	if d4 != 0 {
		aF = w
		aG = x
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aF = w
	aG = x
	goto x
e:
	k = f
	l = e
	n = aA
	i = aB
	o = g
	p = aC
	q = aD
	r = aE
	s = ay
	t = az
	goto a
aS:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dK <= dL {
		dM = dL
		goto aT
	}
	aA = d
	aB = dK
	aC = 1873
	aD = N
	aE = O
	goto e
aU:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	gp = m.G5
	if d == gp {
		dO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 19817
		gq = m.G4
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, dO+122409, b)
		a = m.M
		gt = m.G5
		aA = gt
		aB = dN
		aC = 1874
		aD = N
		aE = O
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gu = m.G9
	gv = m.G1
	if dP == gu {
		goto bA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[46])))
	gw = m.G33
	if dP != gw {
		goto bB
	}
bA:
	gx = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gx
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		C = d
		al = 1
		goto f
	}
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + dS
	C = d
	al = dS
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if C != 0 {
		Q = C
		dX = al
		goto aq
	}
	aA = d
	aB = 0
	aC = 1874
	aD = N
	aE = O
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	w = N
	x = O
bC:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gC = Fn3506(m, Q, gB, b+160, b+172, b+156, dX)
	a = m.M
	switch gC + 1 {
	case 0:
		k = f
		l = e
		n = d
		i = Q
		o = g
		p = 1874
		q = w
		r = x
		s = ay
		t = az
		goto a
	case 1:
		goto bz
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if x == 0 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto H
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == d0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gD = m.Env.PyObject_SetAttr(m, g, bQ, bR)
	a = m.M
	if gD != -1 {
		w = bR
		x = bQ
		goto bC
	}
	aA = d
	aB = Q
	aC = 1875
	aD = bR
	aE = bQ
	goto e
ar:
	Q = P
	dX = 0
	goto aq
bB:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if dQ == bN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	P = m.Env.PyObject_VectorcallMethod(m, dQ, b+144, int32(-2147483647), int32(0))
	a = m.M
	if P != 0 {
		goto bE
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dT
	aA = d
	aB = dT
	aC = 1874
	aD = N
	aE = O
	goto e
bD:
	gA = m.Env.PyObject_GetIter(m, d)
	a = m.M
	C = gA
	al = bN
	goto f
bE:
	dU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gy = m.G29
	if dU == gy {
		goto ar
	}
	gz = m.G28
	if dU == gz {
		goto ar
	}
	bO = m.Env.PyObject_GetIter(m, P)
	a = m.M
	bP = 0
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		C = bO
		al = bP
		goto f
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	if dW != 0 {
		C = bO
		al = bP
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = bO
	al = bP
	goto f
a3:
	ec = 122704
	goto a4
}
func Fn4392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eH, b, bJ, eI, ak, bK, aS, bL, aT, bM, eJ, eK, aU, bN, aV, bO int32
	var al, eL, eM, eN, eO, eP, bP, aW, aX, bQ, eQ, bR, bS, aY, F, G int32
	var eR, eS, eT, eU, bT, f, e, bU, eV, eW, bV, bW, eX, aZ, eY, S int32
	var bX, bY, eZ, e0, e1, bZ, a0, b0, H, e2, a1, y, e3, b1, a2, b2 int32
	var a3, b3, e4, am, z, A, e5, e6, e7, b4, e8, e9, I, an, fa, fb int32
	var fc, b5, ao, b6, b7, b8, b9, ca, cb, a4, ap, fd, k, fe, ff, q int32
	var fg, fh, a5, a6, cc, cd, ce, cf, T, cg, ch, a7, U, ci, cj, fi int32
	var fj, a8, a9, ck, cl, cm, cn, co, ba, V, cp, cq, cr, cs, ct, cu int32
	var bb, cv, cw, bc, cx, cy, bd, cz, cA, be, bf, bg, r, fk, fl, aq int32
	var ar, cB, cC, cD, cE, cF, cG, W, J, h, cH, cI, as, cJ, cK, cL int32
	var cM, fm, fn, cN, cO, cP, at, fo, cQ, fp, bh, au, av, aw, cR, ax int32
	var s, X, bi, fq, t, n, o, K, fr, fs, cS, ft, bj, cT, bk, cU int32
	var cV, bl, bm, cW, bn, cX, fu, fv, fw, bo, cY, cZ, c0, bp, fx, c1 int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, ay, l, bq, fJ, c2 int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, az, p, fV, fW, c3 int32
	var fX, fY, c4, c5, c6, c7, c8, L, br, c9, da, db, dc, bs, fZ, f0 int32
	var N, dd, de, df, bt, dg, dh, aA, aB, di, dj, dk, dl, dm, dn, do int32
	var j, aC, dp, dq, f1, dr, f2, ds, f3, f4, g, dt, du, f5, bu, f6 int32
	var Y, dv, dw, f7, f8, f9, dx, O, ga, gb, c, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, gc, bv, gd, Z, dI, dJ, dK, ge, gf, gg, bw int32
	var bx, gh, aa, by, dL, dM, gi, gj, gk, gl, dN, gm, d, dO, dP, bz int32
	var gn, dQ, gp, gq, ab, ac, dR, dS, bA, bB, dT, dU, aD, u, B, aE int32
	var gr, ad, dV, dW, dX, dY, bC, bD, dZ, d0, d1, bE, d2, gs, d3, d4 int32
	var d5, d6, d7, ae, af, bF, bG, d8, d9, ea, eb, bH, ag, ec, ed, ee int32
	var aF, P, Q, R, v, w, x, ah, aG, ef, eg, aH, eh, ei, aI, ej int32
	var ek, el, em, en, eo, ep, eq, er, bI, aJ, aK, aL, aM, es, et, C int32
	var D, E, eu, ev, ew, ex, i, aN, ey, ez, aO, eA, eB, ai, aP, gt int32
	var gu, gv, aQ, eC, eD, aR, eE, eF, eG, aj int32
	var gw int64
	_, _ = eN, gv
	eH = m.G0
	b = eH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bJ = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eI
	gw = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gw
	if l3 == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto e
	}
	if ak == 0 {
		goto E
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto F
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 24204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27185
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, al+122245, b)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eG = m.G1
	Fn4266(m, eG+24173, 357, eG+1361)
	a = m.M
	aj = 0
g:
	m.G0 = b + 96
	return aj
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD
	if eD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 24204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 27185
	gt = m.G10
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, aP+122245, b+32)
	a = m.M
	goto e
aC:
	ai = F + 2
	goto b
aD:
	ai = F + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+87)))
	if eW&4 == bU {
		goto aE
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[50])))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aZ, eY)
	a = m.M
	if S == bV {
		goto aF
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	r = S
aH:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fl = m.G27
	if fk == fl {
		goto aI
	}
	cF = b + 76
	cG = -2147483647
	W = r
	J = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	h = Fn4260(m, W, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if J == 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	if h == cL {
		ag = as
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fm = m.G28
	if cM == fm {
		goto aK
	}
	fn = m.G29
	if cM != fn {
		goto aL
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if cN <= 1073741823 {
		goto aM
	}
	ax = 0
	s = h
	X = 0
m:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	fq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = bi
	n = ax
	o = bi
	K = fq
n:
	if X != 0 {
		goto aN
	}
	fr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fs = m.G28
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fr != fs {
		goto aO
	}
	if cS <= n {
		goto H
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ft+n<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cT < 1073741824 {
		cV = cT
		bl = bj
		goto I
	}
	bm = bj
J:
	j = bm
	aC = n + 1
aP:
	if t == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	f1 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[51])))
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if ds == 0 {
		goto aQ
	}
	f3 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, j, dr)
	a = m.M
	g = f3
aR:
	if g != 0 {
		goto aS
	}
	bF = K
	bG = 0
K:
	d8 = o
	d9 = bF
	ea = bG
	eb = 378
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d9
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	P = bH
	Q = d8
	R = j
	v = bH
	w = ea
	x = 0
	ah = eb
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aG == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto r
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	er = m.G1
	Fn4266(m, er+24173, ah, er+1361)
	a = m.M
	bI = 0
	if R == bI {
		C = P
		D = Q
		E = bI
		goto v
	}
	aJ = P
	aK = Q
	aL = bI
	aM = R
aU:
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		C = aJ
		D = aK
		E = aL
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		C = aJ
		D = aK
		E = aL
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	C = aJ
	D = aK
	E = aL
v:
	if D == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if C == 0 {
		i = E
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		i = E
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = E
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO == 0 {
		aj = i
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eA {
		aj = i
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eB
	if eB != 0 {
		aj = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aj = i
	goto g
L:
	bP = (2 - l2) & 3
	if bP == 0 {
		aY = l2
		goto aV
	}
	aW = l2
	aX = b + 56 + l2<<2
	bQ = bP
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eQ == 0 {
		ai = aW
		goto b
	}
	bR = aW + 1
	bS = bQ + -1
	if bS != 0 {
		aW = bR
		aX = aX + 4
		bQ = bS
		goto aW
	}
	aY = bR
aV:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = aY
	G = b + 56 + aY<<2
aX:
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if eR == 0 {
		ai = F
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eS != 0 {
		goto aY
	}
	ai = F + 1
	goto b
az:
	eO = m.G1
	eP = Fn4368(m, l3, bK, b+72, b+56, l2, ak, eO+24204)
	a = m.M
	if eP < 0 {
		goto e
	}
	goto L
E:
	if l2 != 2 {
		goto aB
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto h
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bM + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	eJ = m.G1
	eK = Fn4368(m, l3, bK, b+72, b+56, l2, ak, eJ+24204)
	a = m.M
	if eK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto L
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto F
aY:
	eT = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eT == 0 {
		goto aC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eU == 0 {
		goto aD
	}
	bT = F + 4
	if bT != 2 {
		F = bT
		G = G + 16
		goto aX
	}
	goto h
M:
	aF = 0
	P = aF
	Q = aF
	R = aF
	v = ec
	w = aF
	x = ed
	ah = ee
	goto i
c:
	ec = 0
	ed = ag
	ee = 377
	goto M
aE:
	b0 = b + 76
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a1 = e2
a3:
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	if y == 0 {
		goto a4
	}
	e3 = m.G5
	if y != e3 {
		goto a5
	}
a4:
	b1 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if b1 != 0 {
		a1 = b1
		goto a3
	}
	a2 = 0
	am = a2
	z = a2
	A = a2
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+87)))
	if e6&16 == 0 {
		goto N
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b4 == 0 {
		goto N
	}
	e8 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	I = e8
a7:
	if I != 0 {
		goto a8
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	fa = m.G4
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = Fn4377(m, H, fb)
	a = m.M
	if fc != 0 {
		goto a9
	}
	be = 387
O:
	bf = 0
	bg = be
P:
	Fn4378(m, H, A, am, z)
	a = m.M
	ec = an
	ed = bf
	ee = bg
	goto M
aF:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto Q
	}
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bY, e0)
	a = m.M
	if e1 != 0 {
		goto ba
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	ag = bZ
	goto c
Q:
	a0 = Fn4269(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if a0 != 0 {
		r = a0
		goto aH
	}
	ag = 0
	goto c
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b2 + 1
bb:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b3 + 1
bc:
	e4 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	am = y
	z = e4
	A = a3
	goto a6
N:
	e9 = m.Env.PyObject_GetAttr(m, e, f)
	a = m.M
	I = e9
	goto a7
a9:
	a4 = m.G1
	Fn4266(m, a4+24173, 387, a4+1361)
	a = m.M
	Fn4376(m, H, b+84, b+88, b+92)
	a = m.M
	ap = 389
	fd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[52])))
	k = Fn4257(m, fd)
	a = m.M
	if k == 0 {
		be = ap
		goto O
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[53])))
	q = Fn4257(m, ff)
	a = m.M
	if q == 0 {
		bf = k
		bg = ap
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fh = m.G27
	if fg == fh {
		goto bd
	}
	T = q
	cg = b0
	ch = -2147483647
	a7 = 0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	U = Fn4260(m, T, cg, ch)
	a = m.M
	Fn4244(m, a7)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if U == 0 {
		bf = k
		bg = ap
		goto P
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G27
	if fi == fj {
		goto bf
	}
	co = -2147483646
	ba = 0
	V = k
	cp = b0
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	cq = Fn4260(m, V, cp, co)
	a = m.M
	Fn4244(m, ba)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if cq == 0 {
		be = ap
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	Fn4378(m, H, A, am, z)
	a = m.M
	i = cq
	goto a
a8:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = am
	if ao == 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if z == 0 {
		i = I
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		i = I
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		i = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = I
	goto a
bd:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cc {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cc + 1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cd + 1
bi:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	T = a5
	cg = b + 72
	ch = 2
	a7 = a6
	goto be
bf:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	co = 3
	ba = a9
	V = a8
	cp = b + 72
	goto bg
aI:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cC + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	cF = b + 72
	cG = 2
	W = ar
	J = aq
	goto aJ
aa:
	if 1073741823 < bh {
		ax = au
		s = av
		X = aw
		goto m
	}
	cR = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		ax = au
		s = av
		X = aw
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ax = au
	s = av
	X = aw
	goto m
aL:
	at = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	if at == 0 {
		ag = as
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fo)+112))
	if cQ == 0 {
		ag = as
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = fp
	au = -1
	av = at
	aw = cQ
	goto aa
aM:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	cP = 0
	bh = cO
	au = cP
	av = h
	aw = cP
	goto aa
ab:
	bF = g
	bG = g
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aJ = ae
	aK = c
	aL = af
	aM = j
	goto aU
ac:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	ae = d5
	af = d6
	goto d
ad:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bn:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	gs = m.G5
	if 1073741823 < d2 {
		ae = gs
		af = c
		goto d
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3
	d4 = m.G5
	if d3 != 0 {
		ae = d4
		af = c
		goto d
	}
	d5 = d4
	d6 = c
	d7 = bE
	goto ac
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gn = m.G5
	if d == gn {
		goto ad
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ + 1
bp:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gq = m.G27
	if gp == gq {
		goto bq
	}
	aD = -2147483646
	u = 0
	B = d
	aE = b + 76
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ad = Fn4260(m, B, aE, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if u == 0 {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto ae
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dY
	if dY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	if ad != 0 {
		goto br
	}
	bC = 0
	P = d
	Q = c
	R = j
	v = bC
	w = bC
	x = bC
	ah = 382
	goto i
af:
	bz = 0
	P = bz
	Q = c
	R = j
	v = bz
	w = bz
	x = dO
	ah = dP
	goto i
bs:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[54])))
	gk = m.Env.PyObject_GetOptionalAttr(m, c, gj, b+72)
	a = m.M
	if gk != 0 {
		goto bt
	}
	gl = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < dN {
		goto bu
	}
	gm = m.G5
	*(*int32)(unsafe.Add(a, uint32(gm))) = dN + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ad
ag:
	P = 0
	Q = o
	R = t
	v = dl
	w = dm
	x = dn
	ah = do
	goto i
ah:
	dl = di
	dm = 0
	dn = dj
	do = dk
	goto ag
j:
	di = 0
	dj = aA
	dk = aB
	goto ah
C:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fx = m.G26
	if bp != fx {
		goto bv
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		l = f
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c1 + 1
	l = f
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = m.G26
	if bq != fJ {
		goto bw
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		p = e
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	p = e
ak:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	fX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c5 = 25
	c6 = 31
	c7 = 2
	c8 = 7
	L = Fn4393(m, b+72, 3, fX+fY+14, c4<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c4)>>(uint(c7)%32))&c8|(c3<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c3)>>(uint(c7)%32))&c8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	br = 384
	if L != 0 {
		goto bx
	}
	dl = l
	dm = p
	dn = 0
	do = br
	goto ag
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto C
aN:
	cW = m.T0[X].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if cW != 0 {
		j = cW
		aC = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == bn {
		goto C
	}
	fu = m.G18
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn4290(m, cX, fv)
	a = m.M
	if fw != 0 {
		goto by
	}
	aA = bn
	aB = 377
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cV + 1
	bm = bl
	goto J
aO:
	if cS <= n {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s+16+n<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cU {
		bm = bk
		goto J
	}
	cV = cU
	bl = bk
	goto I
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
bv:
	fy = m.G24
	if bp != fy {
		goto bz
	}
	fz = m.G24
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ay = fB
al:
	if ay != 0 {
		l = ay
		goto aj
	}
	aA = 0
	aB = 384
	goto j
bz:
	fC = m.G25
	if bp == fC {
		fD = m.G25
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+44))
		fF = m.T0[fE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ay = fF
		goto al
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[56])))
	fI = m.Env.PyObject_Format(m, f, fH)
	a = m.M
	ay = fI
	goto al
bw:
	fK = m.G24
	if bq != fK {
		goto bA
	}
	fL = m.G24
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	az = fN
am:
	if az != 0 {
		p = az
		goto ak
	}
	di = l
	dj = 0
	dk = 384
	goto ah
bA:
	fO = m.G25
	if bq == fO {
		fP = m.G25
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		az = fR
		goto am
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[56])))
	fU = m.Env.PyObject_Format(m, e, fT)
	a = m.M
	az = fU
	goto am
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	fZ = m.G4
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	N = Fn4260(m, f0, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	if N == df {
		aA = bs
		aB = br
		goto j
	}
	bt = 0
	Fn4301(m, N, bt, bt)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aA = bt
	aB = br
	goto j
aQ:
	f4 = m.Env.PyObject_GetAttr(m, j, dr)
	a = m.M
	g = f4
	goto aR
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dt + 1
bB:
	du = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[49])))
	bu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[57])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bu, f6)
	a = m.M
	if Y == 0 {
		goto bC
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		O = Y
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv + 1
	O = Y
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	c = m.Env.PyObject_VectorcallMethod(m, gb, b+72, int32(-2147483645), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	dE = 0
	if c != 0 {
		goto bD
	}
	bF = dE
	bG = 0
	goto K
bC:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bE
	}
	f7 = m.G13
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dw, f8)
	a = m.M
	if f9 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dx = Fn4269(m, bu)
	a = m.M
	if dx == 0 {
		goto ab
	}
	O = dx
	goto ar
bD:
	if o == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	dH = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[49])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[57])))
	gd = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bv, gd)
	a = m.M
	if Z == 0 {
		goto bF
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dI < 1073741824 {
		goto bG
	}
	if c == Z {
		t = j
		n = aC
		o = c
		K = 0
		goto n
	}
av:
	goto bs
aw:
	if 1073741823 < by {
		goto ax
	}
	dL = by + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	if c == aa {
		t = j
		n = aC
		o = c
		K = 0
		goto n
	}
	goto av
bF:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ay
	}
	ge = m.G13
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dK, gf)
	a = m.M
	if gg != 0 {
		goto bH
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	dO = bw
	dP = 379
	goto af
bG:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ
	aa = Z
	by = dJ
	goto aw
ay:
	bx = Fn4269(m, bv)
	a = m.M
	if bx != 0 {
		goto bI
	}
	d8 = c
	d9 = dE
	ea = 0
	eb = 379
	goto aT
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bI:
	gh = *(*int32)(unsafe.Add(a, uint32(bx)))
	aa = bx
	by = gh
	goto aw
ax:
	if c == aa {
		t = j
		n = aC
		o = c
		K = 0
		goto n
	}
	goto av
bt:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bo
	}
	dO = dM
	dP = 380
	goto af
bq:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dR + 1
bJ:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS + 1
bK:
	bA = 3
	bB = b + 72
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		aD = bA
		u = ac
		B = ab
		aE = bB
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		aD = bA
		u = ac
		B = ab
		aE = bB
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aD = bA
	u = ac
	B = ab
	aE = bB
	goto A
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dZ {
		ae = d
		af = ad
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = d0
	if d0 != 0 {
		ae = d
		af = ad
		goto d
	}
	d5 = d
	d6 = ad
	d7 = bD
	goto ac
}
func Fn5332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, fs, b, ft, ax, bB, aG, bC, fu, fv, fw, fx, fy, ay, fz, fA int32
	var fB, aH, bD, bE, fC, aI, fD, Y, bF, az, fE, fF, fG, bG, fH, fI int32
	var fJ, bH, i, fK, bI, fL, bJ, fM, fN, c, bK, bL, bM, fO, aJ, fP int32
	var Z, bN, bO, fQ, fR, fS, bP, j, fT, bQ, fU, bR, fV, fW, d, aK int32
	var bS, bT, bU, fX, aL, fY, aa, bV, bW, fZ, f0, f1, bX, k, f2, bY int32
	var f3, bZ, f4, f5, e, aM, b0, b1, b2, f6, aN, f7, ab, b3, b4, f8 int32
	var f9, ga, b5, l, gb, b6, gc, b7, gd, ge, n, aA, b8, b9, gf, gg int32
	var aO, aP, ca, cb, cc, cd, ac, ce, D, cf, cg, y, ch, ci, cj, ck int32
	var E, aQ, cl, gh, aR, gi, ad, cm, cn, gj, gk, gl, co, o, gm, cp int32
	var gn, cq, gp, gq, f, cr, cs, ct, cu, gr, aS, gs, ae, cv, cw, gt int32
	var gu, gv, cx, p, gw, cy, gx, cz, gy, gz, q, cA, cB, cC, gA, cD int32
	var gB, cE, gC, gD, F, aT, cF, cG, gE, gF, aU, aV, cH, cI, cJ, cK int32
	var G, af, cL, cM, aW, cN, cO, cP, cQ, cR, cS, aX, H, aY, cT, gG int32
	var gH, aZ, a0, cU, cV, cW, cX, cY, I, ag, cZ, r, c0, c1, c2, c3 int32
	var c4, c5, aB, a1, c6, gI, a2, gJ, ah, c7, c8, gK, gL, gM, c9, s int32
	var gN, da, gO, db, gP, gQ, g, dc, dd, de, gR, a3, gS, ai, df, dg int32
	var gT, gU, gV, dh, t, gW, di, gX, dj, gY, gZ, u, dk, dl, g0, dm int32
	var g1, dn, g2, g3, J, do, dp, g4, g5, a4, a5, dq, dr, ds, dt, K int32
	var du, dv, aj, L, dw, dx, dy, dz, dA, dB, dC, g6, g7, a6, a7, dD int32
	var dE, dF, dG, dH, dI, N, z, g8, A, dJ, v, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, aC, g9, ha, a8, a9, dU, dV, dW, dX, h, dY int32
	var dZ, w, ba, hb, hc, B, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, C, O, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, bb, bc, eu, ev, ew, bd, ex, ey, ez, eA int32
	var eB, eC, be, bf, bg, bh, bi, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, bj, bk, bl, bm, bn, bo, eR, eS, eT, eU, eV int32
	var eW, eX, eY, P, Q, R, S, T, U, V, W, X, eZ, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, ak, al, am, an, ao, ap, aq, aD int32
	var ar, as, at, au, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, x, fm, av, aE, fn, fo int32
	var aF, fp, fq, fr, aw int32
	var hd int64
	_, _ = fB, fG
	bA = 0
	fs = m.G0
	b = fs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	ft = m.G1
	hd = *(*int64)(unsafe.Add(a, uint32(ft)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	if l3 == bA {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto b
	}
	if ax == 0 {
		goto y
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 82733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 122704
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, az+122245, b)
	a = m.M
b:
	fr = m.G1
	Fn4944(m, fr+82682, 1955, fr+3579)
	a = m.M
	aw = 0
d:
	m.G0 = b + 80
	return aw
z:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fp {
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fq
	if fq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		aw = av
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fn {
		aw = av
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fo
	if fo != 0 {
		aw = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aw = av
	goto d
a:
	fm = m.G1
	Fn4944(m, fm+82682, x, fm+3579)
	a = m.M
	av = 0
	goto A
f:
	fK = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[62])))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if bJ == 0 {
		goto aH
	}
	fM = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, i, bI)
	a = m.M
	c = fM
aI:
	if c != 0 {
		goto aJ
	}
	C = i
	O = 0
e:
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	ee = 1956
	if O == 0 {
		x = ee
		goto a
	}
	eK = ee
	eL = O
aK:
	eM = 0
	eN = eM
	eO = eK
	eP = eL
	eQ = eM
aL:
	bj = eN
	bk = eO
	bl = eP
	bm = 0
	bn = eQ
C:
	bo = 0
	eR = bj
	eS = bo
	eT = bo
	eU = bk
	eV = bl
	eW = bm
	eX = bn
	eY = bo
aM:
	P = eR
	Q = eS
	R = 0
	S = eT
	T = eU
	U = eV
	V = eW
	W = eX
	X = eY
c:
	eZ = 0
	bp = P
	bq = Q
	br = R
	bs = S
	bt = eZ
	bu = eZ
	bv = T
	bw = U
	bx = V
	by = W
	bz = X
D:
	ak = bp
	al = bq
	am = br
	an = bs
	ao = bt
	ap = bu
	aq = bv
	aD = bw
	ar = bx
	as = by
	at = bz
	au = 0
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e0 {
		goto E
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1
	if e1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if as == 0 {
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e2 {
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e3
	if e3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
g:
	if ak == 0 {
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e4 {
		goto h
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e5
	if e5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
h:
	if ar == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e6 {
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e7
	if e7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	if at == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e8 {
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e9
	if e9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	if al == 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fa {
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fb
	if fb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	if an == 0 {
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fc {
		goto l
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fd
	if fd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if au == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if ap == 0 {
		x = aq
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fk {
		x = aq
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fl
	if fl != 0 {
		x = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	goto a
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto F
	}
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, bG, fI)
	a = m.M
	if fJ != 0 {
		goto aP
	}
	x = 1956
	goto a
p:
	bE = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[60])))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fC, aI, fD)
	a = m.M
	if Y == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bF {
		i = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF + 1
	i = Y
	goto f
y:
	if l2 != 1 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bD {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto p
aE:
	fw = m.G1
	fx = Fn5146(m, l3, bB, b+64, b+60, l2, ax, fw+82733)
	a = m.M
	if fx < 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fy != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 82733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 122704
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, ay+122245, b+32)
	a = m.M
	goto b
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	fu = m.G1
	fv = Fn5146(m, l3, bB, b+64, b+60, l2, ax, fu+82733)
	a = m.M
	if 0 <= fv {
		goto p
	}
	goto z
F:
	bH = Fn4947(m, aI)
	a = m.M
	if bH != 0 {
		i = bH
		goto f
	}
	x = 1956
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aH:
	fN = m.Env.PyObject_GetAttr(m, i, bI)
	a = m.M
	c = fN
	goto aI
G:
	eK = 1957
	eL = c
	goto aK
H:
	eJ = 0
	bj = eJ
	bk = 1958
	bl = c
	bm = d
	bn = eJ
	goto C
I:
	eI = 0
	P = eE
	Q = eF
	R = eI
	S = eI
	T = 1958
	U = c
	V = d
	W = eG
	X = eH
	goto c
q:
	eD = 0
	eR = be
	eS = eD
	eT = bf
	eU = bg
	eV = c
	eW = bh
	eX = bi
	eY = eD
	goto aM
J:
	eC = 0
	be = eC
	bf = e
	bg = 1959
	bh = d
	bi = eC
	goto q
K:
	P = ey
	Q = ez
	R = 0
	S = e
	T = 1959
	U = c
	V = d
	W = eA
	X = eB
	goto c
r:
	ex = 0
	ey = ex
	ez = y
	eA = bd
	eB = ex
	goto K
L:
	bp = eu
	bq = y
	br = ev
	bs = e
	bt = f
	bu = 0
	bv = 1959
	bw = c
	bx = d
	by = E
	bz = ew
	goto D
M:
	bc = 0
	eu = bc
	ev = bc
	ew = bc
	goto L
N:
	bj = r
	bk = 1961
	bl = c
	bm = d
	bn = aB
	goto C
O:
	bb = 0
	P = r
	Q = bb
	R = bb
	S = bb
	T = 1961
	U = c
	V = d
	W = es
	X = et
	goto c
P:
	er = 0
	ak = ej
	al = ek
	am = el
	an = em
	ao = er
	ap = er
	aq = en
	aD = c
	ar = d
	as = eo
	at = ep
	au = eq
	goto aN
Q:
	ei = 0
	ej = r
	ek = eg
	el = ei
	em = ei
	en = 1961
	eo = aB
	ep = eh
	eq = g
	goto P
R:
	eg = 0
	eh = ef
	goto Q
S:
	ef = 0
	goto R
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	bM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[60])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[61])))
	fP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fO, aJ, fP)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		j = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN + 1
	j = Z
U:
	fT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[63])))
	fU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if bR == 0 {
		goto aT
	}
	fV = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	d = fV
aU:
	aK = 1957
	if d != 0 {
		goto aV
	}
	eN = j
	eO = aK
	eP = c
	eQ = 0
	goto aL
aS:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aW
	}
	fQ = m.G13
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, bO, fR)
	a = m.M
	if fS == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bP = Fn4947(m, aJ)
	a = m.M
	if bP == 0 {
		goto G
	}
	j = bP
	goto U
aT:
	fW = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	d = fW
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	bU = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[61])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fX, aL, fY)
	a = m.M
	if aa == 0 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV + 1
	k = aa
W:
	f2 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[64])))
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bZ == 0 {
		goto aY
	}
	f4 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	e = f4
aZ:
	if e != 0 {
		goto a0
	}
	aM = 0
	eE = aM
	eF = k
	eG = aM
	eH = aM
	goto I
aX:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a1
	}
	fZ = m.G13
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, bW, f0)
	a = m.M
	if f1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bX = Fn4947(m, aL)
	a = m.M
	if bX == 0 {
		goto H
	}
	k = bX
	goto W
aY:
	f5 = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	e = f5
	goto aZ
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	b2 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[60])))
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[61])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f6, aN, f7)
	a = m.M
	if ab == 0 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		l = ab
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	l = ab
Y:
	gb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[65])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if b7 == 0 {
		goto a3
	}
	gd = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = gd
a4:
	if n != 0 {
		goto a5
	}
	aA = 0
	P = aA
	Q = aA
	R = l
	S = e
	T = 1959
	U = c
	V = d
	W = aA
	X = aA
	goto c
a2:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a6
	}
	f8 = m.G13
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, b4, f9)
	a = m.M
	if ga == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b5 = Fn4947(m, aN)
	a = m.M
	if b5 == 0 {
		goto J
	}
	l = b5
	goto Y
a3:
	ge = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = ge
	goto a4
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gg = m.G27
	if gf == gg {
		goto a7
	}
	ac = n
	ce = b + 68
	D = 0
	cf = -2147483648
a8:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	y = Fn4931(m, ac, ce, cf)
	a = m.M
	if D == cg {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	E = 0
	if y != 0 {
		goto a9
	}
	aQ = 0
	ey = aQ
	ez = aQ
	eA = E
	eB = aQ
	goto K
a7:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ca {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca + 1
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
bb:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	ac = aO
	ce = b + 64
	D = aP
	cf = 1
	goto a8
a9:
	cl = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[60])))
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[61])))
	gi = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gh, aR, gi)
	a = m.M
	if ad == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		o = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm + 1
	o = ad
ac:
	gm = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[66])))
	gn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cq == 0 {
		goto bd
	}
	gp = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, o, cp)
	a = m.M
	f = gp
be:
	if f != 0 {
		goto bf
	}
	cr = 0
	P = cr
	Q = y
	R = o
	S = e
	T = 1959
	U = c
	V = d
	W = E
	X = cr
	goto c
bc:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bg
	}
	gj = m.G13
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cn, gk)
	a = m.M
	if gl == 0 {
		bd = E
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	co = Fn4947(m, aR)
	a = m.M
	if co == 0 {
		bd = E
		goto r
	}
	o = co
	goto ac
bd:
	gq = m.Env.PyObject_GetAttr(m, o, cp)
	a = m.M
	f = gq
	goto be
bf:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	cu = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[60])))
	aS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[67])))
	gs = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gr, aS, gs)
	a = m.M
	if ae == 0 {
		goto bh
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		p = ae
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	p = ae
ae:
	gw = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[68])))
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cz == 0 {
		goto bi
	}
	gy = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, p, cy)
	a = m.M
	q = gy
bj:
	if q != 0 {
		goto bk
	}
	cA = 0
	eu = cA
	ev = p
	ew = cA
	goto L
bh:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bl
	}
	gt = m.G13
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cw, gu)
	a = m.M
	if gv == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cx = Fn4947(m, aS)
	a = m.M
	if cx == 0 {
		goto M
	}
	p = cx
	goto ae
bi:
	gz = m.Env.PyObject_GetAttr(m, p, cy)
	a = m.M
	q = gz
	goto bj
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gA = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[69])))
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cE == 0 {
		goto bm
	}
	gC = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, q, cD)
	a = m.M
	F = gC
bn:
	if F != 0 {
		goto bo
	}
	aT = 0
	bp = aT
	bq = y
	br = aT
	bs = e
	bt = f
	bu = q
	bv = 1959
	bw = c
	bx = d
	by = E
	bz = aT
	goto D
bm:
	gD = m.Env.PyObject_GetAttr(m, q, cD)
	a = m.M
	F = gD
	goto bn
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	gE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = m.G27
	if gE == gF {
		goto bp
	}
	G = 0
	af = f
	cL = b + 68
	cM = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aW = Fn4931(m, af, cL, cM)
	a = m.M
	if G == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto t
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	aX = 0
	if aW == aX {
		bd = aX
		goto r
	}
	H = m.Env.PyList_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto br
	}
	aY = 0
	ej = aY
	ek = y
	el = aY
	em = e
	en = 1959
	eo = aX
	ep = aY
	eq = aW
	goto P
bp:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cH {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH + 1
bs:
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cI + 1
bt:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	G = aV
	af = aU
	cL = b + 64
	cM = 2
	goto bq
br:
	cT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G27
	if gG == gH {
		goto bu
	}
	cY = b + 68
	I = 0
	ag = e
	cZ = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	r = Fn4931(m, ag, cY, cZ)
	a = m.M
	if I == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	aB = 0
	if r != 0 {
		goto bw
	}
	a1 = 0
	eE = a1
	eF = a1
	eG = aB
	eH = a1
	goto I
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cU + 1
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cV + 1
by:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	cY = b + 64
	I = a0
	ag = aZ
	cZ = 2
	goto bv
bw:
	c6 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[60])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[61])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, a2, gJ)
	a = m.M
	if ah == 0 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		s = ah
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7 + 1
	s = ah
an:
	gN = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[66])))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if db == 0 {
		goto bA
	}
	gP = m.T0[db].(func(*base.Module, int32, int32) int32)(m, s, da)
	a = m.M
	g = gP
bB:
	if g == 0 {
		es = aB
		et = s
		goto O
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	de = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[60])))
	a3 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[67])))
	gS = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gR, a3, gS)
	a = m.M
	if ai == 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		t = ai
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
	t = ai
ap:
	gW = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[68])))
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dj == 0 {
		goto bD
	}
	gY = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, t, di)
	a = m.M
	u = gY
bE:
	if u == 0 {
		ef = t
		goto R
	}
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	g0 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[69])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dn == 0 {
		goto bF
	}
	g2 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, u, dm)
	a = m.M
	J = g2
bG:
	if J != 0 {
		goto bH
	}
	eg = u
	eh = 0
	goto Q
bz:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bI
	}
	gK = m.G13
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, c8, gL)
	a = m.M
	if gM == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	c9 = Fn4947(m, a2)
	a = m.M
	if c9 == 0 {
		goto N
	}
	s = c9
	goto an
bA:
	gQ = m.Env.PyObject_GetAttr(m, s, da)
	a = m.M
	g = gQ
	goto bB
bC:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bJ
	}
	gT = m.G13
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dg, gU)
	a = m.M
	if gV == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dh = Fn4947(m, a3)
	a = m.M
	if dh == 0 {
		goto S
	}
	t = dh
	goto ap
bD:
	gZ = m.Env.PyObject_GetAttr(m, t, di)
	a = m.M
	u = gZ
	goto bE
bF:
	g3 = m.Env.PyObject_GetAttr(m, u, dm)
	a = m.M
	J = g3
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = m.G27
	if g4 == g5 {
		goto bK
	}
	K = 0
	du = b + 68
	dv = -2147483647
	aj = g
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = Fn4931(m, aj, du, dv)
	a = m.M
	if K == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	if L != 0 {
		goto bM
	}
	dC = 0
	es = dC
	et = dC
	goto O
bK:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dq + 1
bN:
	dr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dr {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dr + 1
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	K = a5
	du = b + 64
	dv = 2
	aj = a4
	goto bL
bM:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G27
	if g6 == g7 {
		goto bP
	}
	dH = b + 68
	dI = -2147483648
	N = d
	z = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[70])))
	if A == 0 {
		be = r
		bf = L
		bg = aK
		bh = N
		bi = z
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ + 1
bR:
	v = m.Env.PyObject_Vectorcall(m, N, dH, dI, A)
	a = m.M
	if z == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	dM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		goto ax
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dR
	if dR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dS {
		goto ay
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dT
	if dT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if v != 0 {
		goto bS
	}
	aC = 0
	be = aC
	bf = aC
	bg = aK
	bh = aC
	bi = aC
	goto q
bP:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dD {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dD + 1
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE + 1
bU:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto az
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	dH = b + 64
	dI = 1
	N = a6
	z = a7
	goto bQ
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = m.G27
	if g9 == ha {
		goto bV
	}
	h = 0
	dY = b + 64 | 4
	dZ = -2147483648
	w = c
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ba = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	B = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[73])))
	if B == 0 {
		goto bX
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d0 + 1
bY:
	d1 = m.Env.PyObject_Vectorcall(m, w, dY, dZ, B)
	a = m.M
	if h == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aC
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	if d1 != 0 {
		av = d1
		goto A
	}
	x = 1956
	goto a
bV:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU + 1
bZ:
	dV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dV + 1
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aD
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	h = a9
	dY = b + 64
	dZ = 1
	w = a8
	goto bW
bX:
	if h == 0 {
		C = v
		O = w
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ea {
		C = v
		O = w
		goto e
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eb
	if eb != 0 {
		C = v
		O = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = v
	O = w
	goto e
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, br, et, aw, bs, aS, bt, aT, bu, eu, ev, aU, bv, aV, bw int32
	var ax, ew, ex, ey, ez, eA, bx, aW, aX, by, eB, bz, bA, aY, ab, ac int32
	var eC, eD, eE, eF, bB, j, f, bC, A, eG, aZ, J, eH, bD, a0, bE int32
	var a1, bF, eI, B, g, h, bG, bH, eJ, eK, i, bI, bJ, eL, eM, eN int32
	var eO, eP, eQ, bK, bL, eR, ah, eS, a2, K, C, a3, a4, eT, bM, eU int32
	var eV, eW, eX, eY, a5, eZ, bN, a6, bO, e0, bP, a7, bQ, e1, e2, a8 int32
	var bR, e3, ay, bS, az, bT, bU, bV, aA, bW, bX, bY, bZ, a9, b0, b1 int32
	var b2, b3, b4, b5, e4, b6, e5, b7, e6, e7, ad, e8, b8, e9, fa, b9 int32
	var ca, cb, cc, cd, fb, ce, aB, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, d, fc, ct, fd, cu, fe, ff, c, fg, aC, cv int32
	var ba, cw, cx, fh, fi, fj, fk, cy, cz, fl, bb, cA, cB, cC, cD, fm int32
	var bc, fn, ai, cE, cF, fo, fp, fq, fr, fs, cG, ft, cH, fu, cI, fv int32
	var fw, e, fx, bd, cJ, cK, fy, fz, fA, fB, cL, fC, be, cM, cN, cO int32
	var fD, fE, cP, u, cQ, cR, fF, cS, fG, bf, fH, aj, cT, cU, fI, fJ int32
	var fK, fL, fM, cV, cW, fN, bg, fO, ak, cX, cY, fP, fQ, fR, fS, fT int32
	var cZ, v, fU, c0, fV, c1, fW, fX, w, fY, c2, c3, fZ, f0, al, am int32
	var c4, c5, bh, bi, c6, c7, D, L, aD, aE, c8, c9, da, db, dc, dd int32
	var f1, bj, bk, bl, x, f2, de, f3, df, f4, f5, y, f6, dg, dh, f7 int32
	var f8, bm, bn, di, dj, dk, dl, ae, an, dm, dn, f9, ga, af, do, dp int32
	var dq, dr, gb, gc, gd, ge, ds, dt, du, bo, dv, bp, z, gf, dw, gg int32
	var dx, gh, gi, s, gj, dy, dz, dA, dB, dC, dD, gk, gl, gm, gn, N int32
	var gp, dE, dF, dG, gq, gr, dH, dI, dJ, dK, dL, gs, bq, ao, ap, aq int32
	var ar, gt, dM, dN, gu, dO, dP, O, P, Q, R, dQ, aF, dR, dS, dT int32
	var dU, dV, dW, S, aG, aH, aI, aJ, as, aK, aL, dX, dY, aM, T, ag int32
	var U, V, W, X, Y, Z, aa, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, k, l, n, o, p, q, r, gv, E, F, t, G, H int32
	var I, eb, ec, ed, ee, ef, eg, eh, ei, aN, ej, ek, aO, el, em, at int32
	var aP, gw, gx, gy, aQ, en, eo, aR, ep, eq, er, au, av int32
	var gz int64
	_, _ = ey, gy
	es = m.G0
	b = es - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	br = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = et
	gz = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gz
	if l3 == 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto e
	}
	if aw == 0 {
		goto J
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto K
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 77589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27185
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ax+122245, b)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ep {
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq
	if eq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	er = m.G1
	Fn4944(m, er+77538, 2258, er+3579)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 80
	return av
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < en {
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eo
	if eo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 77589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 27185
	gw = m.G10
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, aP+122245, b+32)
	a = m.M
	goto e
ax:
	at = ab + 2
	goto c
ay:
	at = ab + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bC = b + 60
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aZ = eG
az:
	J = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if J == 0 {
		goto aA
	}
	eH = m.G5
	if J != eH {
		goto aB
	}
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bD != 0 {
		aZ = bD
		goto az
	}
	a0 = 0
	B = a0
	g = a0
	h = a0
aC:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
aD:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = m.Env.PyObject_VectorcallMethod(m, eK, b+56, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	eL = m.G1
	if i == 0 {
		goto aE
	}
	eM = m.G22
	if i == eM {
		goto M
	}
	eN = m.G21
	if i == eN {
		goto M
	}
	eO = m.G5
	if i != eO {
		goto aF
	}
M:
	eP = m.G22
	b4 = base.B2i32(i == eP)
aG:
	if b4 == 0 {
		goto aH
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aI:
	e4 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[77])))
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if b7 == 0 {
		goto aJ
	}
	e6 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, j, b6)
	a = m.M
	ad = e6
aK:
	e8 = m.G1
	b8 = 2266
	if ad != 0 {
		goto aL
	}
	O = i
	P = f
	Q = e8 + 3579
	R = b8
d:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = B
	if aF == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dR {
		goto m
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dS
	if dS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	S = 0
	if P == S {
		k = S
		l = O
		n = b
		o = S
		p = S
		q = Q
		r = R
		goto a
	}
	aG = S
	aH = O
	aI = S
	aJ = S
	as = P
	aK = Q
	aL = R
N:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	aM = 0
	if aG == aM {
		k = aJ
		l = aH
		n = b
		o = aI
		p = aM
		q = aK
		r = aL
		goto a
	}
	T = aJ
	ag = aG
	U = aH
	V = b
	W = aI
	X = aM
	Y = aM
	Z = aK
	aa = aL
p:
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	if X != 0 {
		goto aM
	}
	k = T
	l = U
	n = V
	o = W
	p = Y
	q = Z
	r = aa
a:
	gv = m.G1
	Fn4944(m, gv+77538, r, q)
	a = m.M
	E = k
	F = l
	t = n
	G = 0
	H = o
	I = p
i:
	if F == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto r
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto s
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if aN == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if aO == 0 {
		au = t
		av = G
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < el {
		au = t
		av = G
		goto g
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = em
	if em != 0 {
		au = t
		av = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	au = t
	av = G
	goto g
Q:
	bx = (2 - l2) & 3
	if bx == 0 {
		aY = l2
		goto aN
	}
	aW = l2
	aX = b + 72 + l2<<2
	by = bx
aO:
	eB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eB == 0 {
		at = aW
		goto c
	}
	bz = aW + 1
	bA = by + -1
	if bA != 0 {
		aW = bz
		aX = aX + 4
		by = bA
		goto aO
	}
	aY = bz
aN:
	if uint32(l2+1) < 3 {
		goto h
	}
	ab = aY
	ac = b + 72 + aY<<2
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eC == 0 {
		at = ab
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if eD != 0 {
		goto aQ
	}
	at = ab + 1
	goto c
au:
	ez = m.G1
	eA = Fn5146(m, l3, bs, b+56, b+72, l2, aw, ez+77589)
	a = m.M
	if eA < 0 {
		goto e
	}
	goto Q
J:
	if l2 != 2 {
		goto aw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto h
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	eu = m.G1
	ev = Fn5146(m, l3, bs, b+56, b+72, l2, aw, eu+77589)
	a = m.M
	if ev < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto Q
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	goto K
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if eE == 0 {
		goto ax
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if eF == 0 {
		goto ay
	}
	bB = ab + 4
	if bB != 2 {
		ab = bB
		ac = ac + 16
		goto aP
	}
	goto h
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
aV:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
aW:
	eI = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	B = J
	g = a1
	h = eI
	goto aC
R:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	k = d3
	l = d4
	n = d5
	o = d7
	p = d8
	q = d9
	r = ea
	goto a
j:
	dP = 0
	E = dP
	F = i
	t = b
	G = b9
	H = cj
	I = dP
	goto i
b:
	fc = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[78])))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cu == 0 {
		goto aX
	}
	fe = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, j, ct)
	a = m.M
	c = fe
aY:
	fg = m.G1
	aC = 0
	if c != 0 {
		goto aZ
	}
	cv = 0
	k = cv
	l = d
	n = b
	o = cv
	p = aC
	q = fg + 3579
	r = 2268
	goto a
S:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = cs
	goto b
aE:
	eR = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eS = m.G4
	a2 = 0
	if ah != 0 {
		goto a0
	}
	b3 = eR + 3579
a1:
	O = 0
	P = a2
	Q = b3
	R = 2260
	goto d
aF:
	eQ = m.G1
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bK <= bL {
		b4 = bL
		goto aG
	}
	O = i
	P = bK
	Q = eQ + 3579
	R = 2265
	goto d
a0:
	K = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = *(*int32)(unsafe.Add(a, uint32(eS)))
	if K != C {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	az = ah
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = B
	if aA == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a9 = 0
	if h == a9 {
		d = a9
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		d = a9
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	b2 = 0
	if b1 != 0 {
		d = b2
		goto b
	}
	cs = b2
	goto S
a2:
	if i != 0 {
		goto a4
	}
	a3 = 2260
a5:
	if i != 0 {
		goto a6
	}
	a4 = eL + 3579
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eT)+84))
	if bM&67108864 == 0 {
		goto a8
	}
	eU = Fn5253(m, K, C)
	a = m.M
	a8 = eU
T:
	bR = 0
	if a8 == bR {
		O = bR
		P = a2
		Q = a4
		R = a3
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ay = e3
U:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bS
	if ay == bS {
		goto v
	}
	az = ay
	goto a3
a4:
	a3 = 0
	goto a5
a6:
	a4 = 0
	goto a7
a8:
	eV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto k
	}
	if -1 < bM {
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if eX&1073741824 == 0 {
		goto k
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eY&64 == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if a5 == 0 {
		goto a9
	}
	eZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if 1 <= bN {
		goto ba
	}
	b3 = eZ + 3579
	goto a1
k:
	e2 = m.Env.PyErr_GivenExceptionMatches(m, K, C)
	a = m.M
	a8 = e2
	goto T
a9:
	a7 = K
bb:
	if a7 == 0 {
		goto bc
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if bQ != C {
		a7 = bQ
		goto bb
	}
	ay = ah
	goto U
ba:
	a6 = a5 + 16
	bO = bN
bd:
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e0 == C {
		ay = ah
		goto U
	}
	bP = bO + -1
	if bP != 0 {
		a6 = a6 + 4
		bO = bP
		goto bd
	}
	O = 0
	P = a2
	Q = a4
	R = a3
	goto d
bc:
	e1 = m.G15
	a8 = base.B2i32(C == e1)
	goto T
aH:
	if g == 0 {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if h == 0 {
		d = i
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		d = i
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		d = i
		goto b
	}
	cs = i
	goto S
aJ:
	e7 = m.Env.PyObject_GetAttr(m, j, b6)
	a = m.M
	ad = e7
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	b9 = m.Env.PyObject_VectorcallMethod(m, fa, b+56, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	fb = m.G1
	if b9 == 0 {
		O = i
		P = 0
		Q = fb + 3579
		R = b8
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = B
	if aB == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = 0
	if h == cj {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
aX:
	ff = m.Env.PyObject_GetAttr(m, j, ct)
	a = m.M
	c = ff
	goto aY
aZ:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		cx = ba
		goto be
	}
	cw = ba + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	cx = cw
be:
	fh = m.G22
	if c == fh {
		goto X
	}
	fi = m.G21
	if c == fi {
		goto X
	}
	fj = m.G5
	if c != fj {
		goto bf
	}
X:
	fk = m.G22
	bb = cx
	cA = base.B2i32(c != fk)
bg:
	if 1073741823 < bb {
		goto Y
	}
	cB = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if cA != 0 {
		goto bh
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
bi:
	cD = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[80])))
	fn = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bc, fn)
	a = m.M
	if ai == 0 {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		z = ai
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
	z = ai
Z:
	gf = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[81])))
	gg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dx == 0 {
		goto bk
	}
	gh = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, z, dw)
	a = m.M
	s = gh
bl:
	gj = m.G1
	if s != 0 {
		goto bm
	}
	aG = f
	aH = d
	aI = 0
	aJ = c
	as = z
	aK = gj + 3579
	aL = 2269
	goto N
C:
	gt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dM <= 1073741823 {
		goto bn
	}
	k = c
	l = d
	n = b
	o = ap
	p = aq
	q = gt + 3579
	r = ar
	goto a
bf:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(cy <= cz) {
		ao = c
		ap = cy
		aq = 0
		ar = 2268
		goto C
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = fl
	cA = base.B2i32(cz == 0)
	goto bg
aa:
	bp = 0
	T = c
	ag = f
	U = d
	V = b
	W = bp
	X = bp
	Y = bp
	Z = dv
	aa = 2269
	goto p
bh:
	ft = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[82])))
	fu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cI == 0 {
		goto bo
	}
	fv = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	e = fv
bp:
	fx = m.G1
	if e != 0 {
		goto bq
	}
	k = c
	l = d
	n = b
	o = 0
	p = aC
	q = fx + 3579
	r = 2271
	goto a
bj:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto ab
	}
	fo = m.G1
	fp = m.G13
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cF, fq)
	a = m.M
	if fr != 0 {
		goto br
	}
	dv = fo + 3579
	goto aa
ab:
	fs = m.G1
	cG = Fn4947(m, bc)
	a = m.M
	if cG != 0 {
		z = cG
		goto Z
	}
	dv = fs + 3579
	goto aa
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bo:
	fw = m.Env.PyObject_GetAttr(m, j, cH)
	a = m.M
	e = fw
	goto bp
bq:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		cK = bd
		goto bs
	}
	cJ = bd + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	cK = cJ
bs:
	fy = m.G22
	if e == fy {
		goto ac
	}
	fz = m.G21
	if e == fz {
		goto ac
	}
	fA = m.G5
	if e != fA {
		goto bt
	}
ac:
	fB = m.G22
	be = cK
	cM = base.B2i32(e != fB)
bu:
	if 1073741823 < be {
		goto ad
	}
	cN = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if cM != 0 {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cO + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cP = 0
	u = m.Env.PyObject_VectorcallMethod(m, fE, b+56, int32(-2147483646), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	fF = m.G1
	if u != 0 {
		goto bx
	}
	k = c
	l = d
	n = b
	o = e
	p = cP
	q = fF + 3579
	r = 2272
	goto a
bt:
	cL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(0 <= cL) {
		ao = e
		ap = e
		aq = 0
		ar = 2271
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	be = fC
	cM = base.B2i32(cL == 0)
	goto bu
D:
	k = c
	l = d
	n = b
	o = e
	p = u
	q = bo
	r = 2273
	goto a
E:
	f2 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[83])))
	f3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if df == 0 {
		goto by
	}
	f4 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, x, de)
	a = m.M
	y = f4
bz:
	f6 = m.G1
	if y != 0 {
		goto bA
	}
	T = c
	ag = x
	U = d
	V = b
	W = e
	X = 0
	Y = u
	Z = f6 + 3579
	aa = 2273
	goto p
bv:
	cW = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[60])))
	bg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[61])))
	fO = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bg, fO)
	a = m.M
	if ak == 0 {
		goto bB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		v = ak
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX + 1
	v = ak
af:
	fU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[65])))
	fV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c1 == 0 {
		goto bC
	}
	fW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	w = fW
bD:
	fY = m.G1
	if w != 0 {
		goto bE
	}
	aG = 0
	aH = d
	aI = e
	aJ = c
	as = v
	aK = fY + 3579
	aL = 2276
	goto N
bx:
	cS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[60])))
	bf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[61])))
	fH = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bf, fH)
	a = m.M
	if aj == 0 {
		goto bF
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		x = aj
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT + 1
	x = aj
	goto E
bF:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ag
	}
	fI = m.G1
	fJ = m.G13
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cU, fK)
	a = m.M
	if fL != 0 {
		goto bG
	}
	bo = fI + 3579
	goto D
ag:
	fM = m.G1
	cV = Fn4947(m, bf)
	a = m.M
	if cV != 0 {
		x = cV
		goto E
	}
	bo = fM + 3579
	goto D
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
F:
	k = c
	l = d
	n = b
	o = e
	p = bk
	q = bl
	r = 2276
	goto a
bB:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ah
	}
	fP = m.G1
	fQ = m.G13
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cY, fR)
	a = m.M
	if fS != 0 {
		goto bH
	}
	bk = aC
	bl = fP + 3579
	goto F
ah:
	fT = m.G1
	cZ = Fn4947(m, bg)
	a = m.M
	if cZ != 0 {
		v = cZ
		goto af
	}
	bk = aC
	bl = fT + 3579
	goto F
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bC:
	fX = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	w = fX
	goto bD
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f0 = m.G27
	if fZ == f0 {
		goto bI
	}
	D = 0
	L = w
	aD = -2147483648
	aE = bC
G:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	c9 = Fn4931(m, L, aE, aD)
	a = m.M
	if D == c8 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	f1 = m.G1
	bj = 0
	if c9 == bj {
		goto bJ
	}
	E = c
	F = d
	t = b
	G = c9
	H = e
	I = bj
	goto i
bI:
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c4 + 1
bK:
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c5 + 1
bL:
	bh = 1
	bi = b + 56
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		D = am
		L = al
		aD = bh
		aE = bi
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		D = am
		L = al
		aD = bh
		aE = bi
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = am
	L = al
	aD = bh
	aE = bi
	goto G
bJ:
	bk = bj
	bl = f1 + 3579
	goto F
by:
	f5 = m.Env.PyObject_GetAttr(m, x, de)
	a = m.M
	y = f5
	goto bz
bA:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f8 = m.G27
	if f7 == f8 {
		goto bM
	}
	ae = 0
	an = y
	dm = -2147483647
	dn = bC
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ga
	af = Fn4931(m, an, dn, dm)
	a = m.M
	if ae == 0 {
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto I
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto al
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	gb = m.G1
	if af != 0 {
		goto bO
	}
	bo = gb + 3579
	goto D
bM:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dj + 1
bQ:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	ae = bn
	an = bm
	dm = 2
	dn = b + 56
	goto bN
bO:
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[85])))
	ge = m.Env.PyObject_SetItem(m, u, gd, af)
	a = m.M
	if !(0 <= ge) {
		ao = af
		ap = e
		aq = u
		ar = 2273
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bR:
	E = c
	F = d
	t = b
	G = u
	H = e
	I = u
	goto i
bk:
	gi = m.Env.PyObject_GetAttr(m, z, dw)
	a = m.M
	s = gi
	goto bl
bm:
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ap
	}
	gk = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, s, c)
	a = m.M
	N = gk
aq:
	gp = m.G1
	if N != 0 {
		goto bS
	}
	dE = 0
	T = c
	ag = f
	U = d
	V = b
	W = dE
	X = s
	Y = dE
	Z = gp + 3579
	aa = 2269
	goto p
ap:
	if dB == 0 {
		goto bT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if gl != 0 {
		gm = Fn4948(m, s, c)
		a = m.M
		N = gm
		goto aq
	}
bT:
	gn = Fn4949(m, s, c)
	a = m.M
	N = gn
	goto aq
bS:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	dH = m.Env.PyObject_VectorcallMethod(m, gr, b+56, int32(-2147483646), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto at
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	gs = m.G1
	bq = 0
	if dH != bq {
		E = c
		F = d
		t = b
		G = dH
		H = bq
		I = 0
		goto i
	}
	k = c
	l = d
	n = b
	o = bq
	p = 0
	q = gs + 3579
	r = 2269
	goto a
bn:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	gu = m.G1
	dO = gu + 3579
	if dN == 0 {
		d3 = c
		d4 = d
		d5 = b
		d6 = ao
		d7 = ap
		d8 = aq
		d9 = dO
		ea = ar
		goto R
	}
	k = c
	l = d
	n = b
	o = ap
	p = aq
	q = dO
	r = ar
	goto a
aM:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(d1 <= 1073741823) {
		k = T
		l = U
		n = V
		o = W
		p = Y
		q = Z
		r = aa
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		k = T
		l = U
		n = V
		o = W
		p = Y
		q = Z
		r = aa
		goto a
	}
	d3 = T
	d4 = U
	d5 = V
	d6 = X
	d7 = W
	d8 = Y
	d9 = Z
	ea = aa
	goto R
}
func Fn6884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, eE, b, eF, a0, a1, bp, eG, eH, F, aL, eI, eJ, eK, aM, bq int32
	var ah, br, aN, bs, eL, bt, bu, X, eM, aO, eN, eO, eP, bv, bw, eQ int32
	var bx, by, bz, bA, bB, bC, d, bD, bE, eR, a2, eS, ai, bF, bG, eT int32
	var eU, eV, bH, r, eW, eX, a3, a4, bI, bJ, bK, bL, aj, Y, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, eY, a5, eZ, ak, bV, bW, e0, e1, e2 int32
	var bX, s, e3, e4, a6, a7, bY, bZ, b0, b1, al, Z, b2, b3, e5, b4 int32
	var b5, b6, b7, b8, t, b9, ca, e6, e7, e8, am, e9, fa, fb, fc, A int32
	var an, cb, fd, a8, fe, ao, cc, cd, ff, fg, fh, ce, u, fi, cf, fj int32
	var cg, fk, fl, v, ap, ch, ci, fm, fn, a9, ba, cj, ck, cl, cm, aa int32
	var cn, aq, co, fo, k, cp, cq, cr, cs, bb, fp, fq, fr, fs, ct, cu int32
	var cv, cw, cx, ft, bc, fu, ar, cy, cz, fv, fw, fx, cA, cB, cC, cD int32
	var cE, w, fy, fz, bd, be, cF, cG, cH, cI, as, cJ, ab, cK, fA, l int32
	var cL, cM, cN, cO, cP, aP, cQ, fB, cR, cS, G, fC, fD, cT, cU, cV int32
	var cW, n, cX, cY, at, aQ, aR, aS, aT, fE, e, fF, cZ, aU, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, h, dc, dd, de, bf, fG int32
	var fH, df, au, aV, dg, bg, dh, di, ac, c, fI, dj, fJ, dk, fK, fL int32
	var i, fM, fN, fO, fP, dl, fQ, fR, fS, fT, fU, av, bh, aW, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, fV, bi, fW, aw, dv, dw, fX, fY, fZ int32
	var dx, f, dy, f0, bj, f1, ax, dz, dA, f2, f3, f4, dB, g, ay, az int32
	var aA, dC, dD, f5, bk, f6, aB, dE, dF, f7, f8, f9, dG, aX, o, dH int32
	var dI, dJ, dK, ga, gb, gc, gd, B, dL, dM, dN, dO, dP, ge, dQ, gf int32
	var dR, gg, gh, ad, dS, gi, gj, bl, bm, dT, dU, dV, dW, dX, aC, dY int32
	var ae, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aD, d8, bn, H, I, J int32
	var d9, ea, C, K, L, N, O, P, Q, eb, ec, aE, aF, aG, aH, aI int32
	var aJ, ed, ee, R, S, T, U, V, ef, eg, eh, ei, ej, ek, el, em int32
	var en, af, ag, eo, ep, p, q, eq, j, D, W, er, es, et, eu, ev int32
	var ew, x, y, ex, z, E, ey, ez, aY, eA, eB, aK int32
	var gk, eC, aZ, eD int64
	_, _, _, _, _ = eK, eM, eP, fC, fU
	bo = 0
	eE = m.G0
	b = eE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	eF = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(eF)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	if l3 == bo {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 377
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 122704
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aO+122245, b+16)
	a = m.M
c:
	bC = m.G1
	Fn6726(m, bC+346, 460, bC+1482)
	a = m.M
	aK = 0
j:
	m.G0 = b + 96
	return aK
d:
	ey = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ey {
		goto z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ez
	if ez != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY == 0 {
		aK = z
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eA {
		aK = z
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eB
	if eB != 0 {
		aK = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aK = z
	goto j
b:
	ex = m.G1
	Fn6726(m, ex+346, x, ex+1482)
	a = m.M
	z = 0
	E = y
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD + 1
aF:
	bE = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[90])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	eS = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a2, eS)
	a = m.M
	if ai == 0 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		r = ai
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
	r = ai
B:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G27
	if eW == eX {
		goto aH
	}
	aj = r
	Y = 0
	bM = b + 84
	bN = -2147483648
aI:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	bP = Fn6723(m, aj, bM, bN)
	a = m.M
	if Y == bO {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	bS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	if bP != 0 {
		goto aJ
	}
	x = 461
	y = d
	goto b
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+152))
	bx = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, aN, 0)
	a = m.M
	if bx != 0 {
		d = bx
		goto A
	}
	by = 460
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		x = by
		y = bz
		goto b
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	x = by
	y = bB
	goto b
aK:
	if F == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
m:
	br = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[88])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	if bs < 1 {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if eL != 20 {
		goto D
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89]))) = bu
	X = *(*int32)(unsafe.Add(a, uint32(bt+959348+bu<<2)+1468))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = eC
	*(*int64)(unsafe.Add(a, uint32(X))) = eC
	eM = m.Env.PyObject_Init(m, X, aN)
	a = m.M
	m.Env.PyObject_GC_Track(m, X)
	a = m.M
	d = X
	goto A
x:
	if l2 != 1 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	ah = aM
	goto m
y:
	eG = m.G1
	eH = Fn6817(m, l3, l1+l2<<2, b+80, b+76, l2, a0, eG+377)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eH < 0 {
		goto aK
	}
	if l2 != 0 {
		ah = F
		goto m
	}
	if F != 0 {
		ah = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 377
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 122704
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aL+122245, b+48)
	a = m.M
	goto c
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto y
aG:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto E
	}
	eT = m.G13
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bG, eU)
	a = m.M
	if eV != 0 {
		goto aN
	}
	x = 461
	y = d
	goto b
E:
	bH = Fn6733(m, a2)
	a = m.M
	if bH != 0 {
		r = bH
		goto B
	}
	x = 461
	y = d
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bJ + 1
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	aj = a3
	Y = a4
	bM = b + 80
	bN = 1
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bP
	bU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[90])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[92])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a5, eZ)
	a = m.M
	if ak == 0 {
		goto aQ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bV {
		s = ak
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bV + 1
	s = ak
G:
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e4 = m.G27
	if e3 == e4 {
		goto aR
	}
	al = s
	Z = 0
	b2 = b + 84
	b3 = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	b4 = Fn6723(m, al, b2, b3)
	a = m.M
	if Z == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	if b4 != 0 {
		goto aT
	}
	x = 463
	y = d
	goto b
aQ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto I
	}
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bW, e1)
	a = m.M
	if e2 != 0 {
		goto aU
	}
	x = 463
	y = d
	goto b
I:
	bX = Fn6733(m, a5)
	a = m.M
	if bX != 0 {
		s = bX
		goto G
	}
	x = 463
	y = d
	goto b
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aR:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bZ + 1
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	al = a6
	Z = a7
	b2 = b + 80
	b3 = 2
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b4
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		x = 465
		y = d
		goto b
	}
	b9 = 465
	ca = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[93])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	e8 = m.Env.PyDict_SetItem(m, t, e6, e7)
	a = m.M
	if 0 <= e8 {
		goto aX
	}
	av = t
	bh = b9
	aW = 0
K:
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	do = m.G1
	Fn6726(m, do+346, bh, do+1482)
	a = m.M
	dp = 0
	if aW != 0 {
		j = dp
		D = dp
		W = aW
		goto h
	}
	z = 0
	E = d
	goto d
h:
	er = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < er {
		goto M
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = es
	if es != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if D == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if j != 0 {
		goto aY
	}
	z = 0
	E = d
	goto d
a:
	eq = m.G1
	Fn6726(m, eq+346, p, eq+1482)
	a = m.M
	j = 0
	D = q
	W = A
	goto h
N:
	p = ep
	q = 0
	goto a
O:
	ep = 488
	goto N
e:
	eo = m.G1
	Fn6726(m, eo+346, ag, eo+1482)
	a = m.M
	j = 0
	D = af
	W = A
	goto h
P:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	af = em
	ag = en
	goto e
k:
	if V == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if R == 0 {
		af = S
		ag = U
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ej {
		af = S
		ag = U
		goto e
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ek
	if ek != 0 {
		af = S
		ag = U
		goto e
	}
	el = R
	em = S
	en = U
	goto P
r:
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		R = aE
		S = aF
		T = aG
		U = aI
		V = aJ
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		R = aE
		S = aF
		T = aG
		U = aI
		V = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	R = aE
	S = aF
	T = aG
	U = aI
	V = aJ
	goto k
f:
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if O == 0 {
		R = K
		S = L
		T = N
		U = P
		V = Q
		goto k
	}
	aE = K
	aF = L
	aG = N
	aH = O
	aI = P
	aJ = Q
	goto r
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		af = I
		ag = J
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		af = I
		ag = J
		goto e
	}
	el = H
	em = I
	en = J
	goto P
R:
	bn = 0
	aE = bn
	aF = c
	aG = bn
	aH = f
	aI = 494
	aJ = bn
	goto r
S:
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d8 {
		j = aD
		D = c
		W = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d8 + 1
	j = aD
	D = c
	W = A
	goto h
aZ:
	du = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[90])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[100])))
	fW = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bi, fW)
	a = m.M
	if aw == 0 {
		goto a0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		f = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dv + 1
	f = aw
T:
	dy = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[90])))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[101])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if ax == 0 {
		goto a1
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		g = ax
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz + 1
	g = ax
U:
	ay = 494
	az = 0
	aA = m.Env.PyList_New(m, az)
	a = m.M
	if aA != 0 {
		goto a2
	}
	dC = 0
	C = g
	K = az
	L = c
	N = dC
	O = f
	P = ay
	Q = dC
	goto f
V:
	dt = Fn6887(m, A)
	a = m.M
	if dt != 0 {
		aD = dt
		goto S
	}
	p = 496
	q = c
	goto a
W:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto X
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if dq != 0 {
		goto aZ
	}
	goto V
aX:
	am = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	fa = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[96])))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	A = Fn6721(m, am+830360, e9, d, fa, fb, fc)
	a = m.M
	if A == 0 {
		av = t
		bh = b9
		aW = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = t
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	if an == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[90])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[98])))
	fe = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fd, a8, fe)
	a = m.M
	if ao == 0 {
		goto a3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		u = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cc + 1
	u = ao
Y:
	fi = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[99])))
	fj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cg == 0 {
		goto a4
	}
	fk = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, u, cf)
	a = m.M
	v = fk
a5:
	if v != 0 {
		goto a6
	}
	ap = 0
	C = u
	K = ap
	L = ap
	N = ap
	O = ap
	P = 488
	Q = ap
	goto f
a3:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a7
	}
	ff = m.G13
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cd, fg)
	a = m.M
	if fh == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	ce = Fn6733(m, a8)
	a = m.M
	if ce == 0 {
		goto O
	}
	u = ce
	goto Y
a4:
	fl = m.Env.PyObject_GetAttr(m, u, cf)
	a = m.M
	v = fl
	goto a5
a6:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	fm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fn = m.G27
	if fm == fn {
		goto a8
	}
	aa = 0
	cn = b + 84
	aq = v
	co = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	fo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	k = Fn6723(m, aq, cn, co)
	a = m.M
	if aa == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aa:
	bb = 0
	if k != 0 {
		goto ba
	}
	p = 488
	q = bb
	goto a
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bc:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	aa = ba
	cn = b + 80
	aq = a9
	co = 2
	goto a9
ba:
	fp = m.G22
	if k == fp {
		goto ac
	}
	fq = m.G21
	if k == fq {
		goto ac
	}
	fr = m.G5
	if k != fr {
		goto bd
	}
ac:
	fs = m.G22
	cu = base.B2i32(k == fs)
be:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if cu == 0 {
		goto bf
	}
	cx = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[90])))
	bc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	fu = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bc, fu)
	a = m.M
	if ar == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		w = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cy + 1
	w = ar
ae:
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fz = m.G27
	if fy == fz {
		goto bh
	}
	as = w
	cJ = b + 84
	ab = 0
	cK = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	l = Fn6723(m, as, cJ, cK)
	a = m.M
	if ab == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	if l != 0 {
		goto bj
	}
	ep = 489
	goto N
bd:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto be
	}
	H = k
	I = 0
	J = 488
	goto i
ag:
	av = e
	bh = 489
	aW = A
	goto K
bk:
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = m.G1
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+35994, b)
	a = m.M
	goto ag
g:
	if ac == 0 {
		goto V
	}
	fI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[103])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if dk == 0 {
		goto bl
	}
	fK = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	i = fK
bm:
	if i != 0 {
		goto bn
	}
	p = 492
	q = c
	goto a
bf:
	cB = 0
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		ac = cB
		c = cC
		goto g
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	ac = cB
	c = cE
	goto g
bg:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ah
	}
	fv = m.G13
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cz, fw)
	a = m.M
	if fx != 0 {
		goto bo
	}
	p = 489
	q = bb
	goto a
ah:
	cA = Fn6733(m, bc)
	a = m.M
	if cA != 0 {
		w = cA
		goto ae
	}
	p = 489
	q = bb
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	be = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cF + 1
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cG + 1
bq:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	as = bd
	cJ = b + 80
	ab = be
	cK = 2
	goto bi
bj:
	cP = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[104])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[105])))
	if cQ < 1 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if fB != 32 {
		goto aj
	}
	cR = m.G1
	cS = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[105]))) = cS
	G = *(*int32)(unsafe.Add(a, uint32(cR+959348+cS<<2)+1540))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G))) = aZ
	fC = m.Env.PyObject_Init(m, G, aP)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	n = G
br:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cY + 1
bt:
	at = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[96])))
	aR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[106])))
	aS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	aT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[108])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	e = m.Env.X_PyObject_GC_New(m, fE)
	a = m.M
	if e == 0 {
		au = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	fF = m.G2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fF + 3646
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ + 1
bu:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aU
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aU)
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eD
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	if aR == aU {
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aR
	if aS == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aS
	if aQ == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c2 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aQ
	if aT == 0 {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aT
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if c9 == 0 {
		goto bk
	}
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if da != 0 {
		h = da
		goto bv
	}
	db = Fn6886(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	h = db
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	de = m.G22
	bf = base.B2i32(h == de)
	if h == de {
		ac = bf
		c = h
		goto g
	}
	fG = m.G21
	if h == fG {
		ac = bf
		c = h
		goto g
	}
	fH = m.G5
	if h == fH {
		ac = bf
		c = h
		goto g
	}
	df = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= df {
		ac = df
		c = h
		goto g
	}
	p = 492
	q = h
	goto a
v:
	aV = 489
	dg = m.G1
	Fn6726(m, dg+31889, aV, dg+1482)
	a = m.M
	bg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		H = l
		I = bg
		J = aV
		goto i
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		H = l
		I = bg
		J = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	H = l
	I = bg
	J = aV
	goto i
aj:
	fD = *(*int32)(unsafe.Add(a, uint32(aP)+152))
	cT = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, aP, 0)
	a = m.M
	if cT != 0 {
		n = cT
		goto br
	}
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		au = cU
		goto v
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	au = cW
	goto v
bl:
	fL = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	i = fL
	goto bm
bn:
	fM = m.G22
	if i == fM {
		goto ar
	}
	fN = m.G21
	if i == fN {
		goto ar
	}
	fO = m.G5
	if i != fO {
		goto bw
	}
ar:
	fP = m.G22
	dq = base.B2i32(i == fP)
	goto W
bw:
	dl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dl {
		dq = dl
		goto W
	}
	H = i
	I = c
	J = 492
	goto i
a0:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto as
	}
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dw, fY)
	a = m.M
	if fZ != 0 {
		goto bx
	}
	p = 494
	q = c
	goto a
as:
	dx = Fn6733(m, bi)
	a = m.M
	if dx != 0 {
		f = dx
		goto T
	}
	p = 494
	q = c
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
a1:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto by
	}
	f2 = m.G13
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dA, f3)
	a = m.M
	if f4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dB = Fn6733(m, bj)
	a = m.M
	if dB == 0 {
		goto R
	}
	g = dB
	goto U
a2:
	dD = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[90])))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[110])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bk, f6)
	a = m.M
	if aB == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		aX = aB
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dE + 1
	aX = aB
at:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		C = g
		K = az
		L = c
		N = aX
		O = f
		P = ay
		Q = aA
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	if dJ == 0 {
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if dK == 0 {
		goto au
	}
	ga = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	B = ga
av:
	if B != 0 {
		goto bA
	}
	dL = 0
	C = g
	K = o
	L = c
	N = dL
	O = f
	P = ay
	Q = dL
	goto f
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto aw
	}
	f7 = m.G13
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dF, f8)
	a = m.M
	if f9 != 0 {
		goto bB
	}
	C = g
	K = az
	L = c
	N = 0
	O = f
	P = ay
	Q = aA
	goto f
aw:
	dG = Fn6733(m, bk)
	a = m.M
	if dG != 0 {
		aX = dG
		goto at
	}
	C = g
	K = az
	L = c
	N = 0
	O = f
	P = ay
	Q = aA
	goto f
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
au:
	if dI == 0 {
		goto bC
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	if gb != 0 {
		gc = Fn6888(m, g, o)
		a = m.M
		B = gc
		goto av
	}
bC:
	gd = Fn6889(m, g, o)
	a = m.M
	B = gd
	goto av
bA:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ax
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	ge = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[103])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dR == 0 {
		goto bD
	}
	gg = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	ad = gg
bE:
	if ad != 0 {
		goto bF
	}
	dS = 0
	aE = dS
	aF = c
	aG = B
	aH = f
	aI = 494
	aJ = dS
	goto r
bD:
	gh = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	ad = gh
	goto bE
bF:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G27
	if gi == gj {
		goto bG
	}
	dX = b + 84
	aC = f
	dY = -2147483646
	ae = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dZ = Fn6723(m, aC, dX, dY)
	a = m.M
	if ae == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	if dZ != 0 {
		aD = dZ
		goto S
	}
	p = 494
	q = c
	goto a
bG:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dT {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dT + 1
bI:
	dU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dU + 1
bJ:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	dX = b + 80
	aC = bl
	dY = 3
	ae = bm
	goto bH
aY:
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ev {
		z = j
		E = d
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	if ew != 0 {
		z = j
		E = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = j
	E = d
	goto d
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eU, b, bD, eV, as, bE, aW, bF, aX, bG, eW, eX, aY, bH, aZ, bI int32
	var at, eY, eZ, e0, e1, e2, bJ, a0, a1, bK, e3, bL, bM, a2, L, N int32
	var e4, e5, e6, e7, bN, c, O, W, bO, e8, e9, bP, fa, fb, fc, l int32
	var bQ, bR, fd, fe, bS, bT, bU, bV, bW, au, bX, ff, bY, fg, a3, av int32
	var aw, ax, bZ, ay, g, X, a4, i, j, e, fh, fi, b0, fj, a5, b1 int32
	var a6, b2, b3, a7, az, a8, b4, fk, fl, fm, b5, b6, b7, b8, fn, fo int32
	var b9, fp, fq, fr, F, ca, fs, ft, cb, cc, cd, ce, cf, cg, h, y int32
	var ch, ci, z, fu, a9, G, fv, cj, ba, ck, bb, cl, fw, H, k, n int32
	var cm, fx, fy, aA, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var A, bc, cz, P, cA, Q, cB, u, d, cC, fz, bd, fA, Y, cD, cE int32
	var fB, fC, fD, cF, f, fE, fF, fG, fH, cG, fI, cH, be, cI, bf, bg int32
	var cJ, cK, bh, cL, fJ, Z, cM, bi, bj, cN, fK, cO, bk, R, fL, fM int32
	var fN, aB, bl, cP, bm, cQ, fO, cR, bn, cS, fP, cT, aa, bo, fQ, aC int32
	var cU, cV, fR, fS, aD, cW, cX, cY, cZ, c0, c1, bp, c2, v, c3, c4 int32
	var fT, bq, fU, ab, c5, c6, fV, fW, fX, c7, t, c8, fY, fZ, c9, f0 int32
	var f1, f2, S, da, f3, f4, br, bs, db, dc, dd, de, ac, df, T, dg int32
	var o, dh, di, dj, dk, dl, dm, ad, dn, do, f5, dp, f6, dq, f7, f8 int32
	var w, aE, bt, dr, f9, ds, ga, dt, gb, gc, aF, I, du, gd, ge, U int32
	var dv, dw, dx, dy, dz, gf, dA, dB, dC, dD, dE, dF, bu, dG, dH, bv int32
	var dI, dJ, dK, aG, dL, dM, dN, aH, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, bw, bx, by, B, C, ae, af, D, E, ag, aI, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, x, bz, gg, d6, d7, bA, d8, ah, d9, bB, ea int32
	var ai, eb, aj, ec, ed, ee, aJ, ef, eg, eh, ei, ej, ek, V, aK, aL int32
	var gh, gi, aM, el, em, en, eo, ep, eq, bC, J, K, er, aN, es, et int32
	var eu, ev, ew, ex, p, q, r, s, aO, ey, ez, eA, eB, ak, al, am int32
	var aP, eC, eD, aQ, eE, eF, eG, an, ao, ap, eH, eI, eJ, eK, aR, eL int32
	var eM, aS, eN, eO, aq, aT, gj, gk, gl, aU, eP, eQ, aV, eR, eS, eT int32
	var ar int32
	var gm int64
	_, _, _, _ = e0, fS, gi, gl
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bD = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	gm = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto Y
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto Z
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 76234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 27185
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, at+122245, b)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eR {
		goto o
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eS
	if eS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	eT = m.G1
	Fn8000(m, eT+76194, 2293, eT+3548)
	a = m.M
	ar = 0
j:
	m.G0 = b + 112
	return ar
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU == 0 {
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eP {
		goto i
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ
	if eQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 76234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 27185
	gj = m.G10
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+122245, b+32)
	a = m.M
	goto h
aI:
	aq = L + 2
	goto c
aJ:
	aq = L + 3
	goto c
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e8 = m.G9
	e9 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[113])))
	if bO == e8 {
		goto aK
	}
	fa = m.G33
	if bO != fa {
		goto aL
	}
aK:
	fb = Fn8158(m, O, bP)
	a = m.M
	l = fb
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	if l != 0 {
		goto aN
	}
	bQ = 0
	ak = bQ
	al = bQ
	am = 2302
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == 0 {
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		goto p
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aQ == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	eG = m.G1
	Fn8000(m, eG+76194, am, eG+3548)
	a = m.M
	an = 0
	ao = ak
	ap = al
aO:
	if ao == 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI
	if eI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if ap == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		goto t
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eM
	if eM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		ar = an
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		ar = an
		goto j
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		ar = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ar = an
	goto j
aa:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a2 = l2
		goto aP
	}
	a0 = l2
	a1 = b + 80 + l2<<2
	bK = bJ
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e3 == 0 {
		aq = a0
		goto c
	}
	bL = a0 + 1
	bM = bK + -1
	if bM != 0 {
		a0 = bL
		a1 = a1 + 4
		bK = bM
		goto aQ
	}
	a2 = bL
aP:
	if uint32(l2+1) < 3 {
		goto k
	}
	L = a2
	N = b + 80 + a2<<2
aR:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if e4 == 0 {
		aq = L
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if e5 != 0 {
		goto aS
	}
	aq = L + 1
	goto c
aF:
	e1 = m.G1
	e2 = Fn8137(m, l3, bE, b+64, b+80, l2, as, e1+76234)
	a = m.M
	if e2 < 0 {
		goto h
	}
	goto aa
Y:
	if l2 != 2 {
		goto aH
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bH + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto k
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	eW = m.G1
	eX = Fn8137(m, l3, bE, b+64, b+80, l2, as, eW+76234)
	a = m.M
	if eX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto Z
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if e6 == 0 {
		goto aI
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if e7 == 0 {
		goto aJ
	}
	bN = L + 4
	if bN != 2 {
		L = bN
		N = N + 16
		goto aR
	}
	goto k
aL:
	fc = m.Env.PyObject_GetItem(m, O, bP)
	a = m.M
	l = fc
	goto aM
aN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fd = m.G28
	if bR == fd {
		goto aX
	}
	fe = m.G29
	if bR != fe {
		goto aY
	}
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if bS <= 1073741823 {
		goto aZ
	}
	ay = 0
	g = l
	X = 0
u:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	i = a4
	j = ay
	e = a4
b:
	if X != 0 {
		goto a0
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G28
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fh != fi {
		goto a1
	}
	if b0 <= j {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(fj+j<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b1 < 1073741824 {
		b3 = b1
		a7 = a5
		goto ab
	}
	az = a5
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	h = az
	y = j + 1
a2:
	if i == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(z)+92))
	a9 = fu
a3:
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	if G == 0 {
		goto a4
	}
	fv = m.G5
	if G != fv {
		goto a5
	}
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cj != 0 {
		a9 = cj
		goto a3
	}
	ba = 0
	H = ba
	k = ba
	n = ba
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if aA == cp {
		goto a8
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	if k == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if n == 0 {
		i = h
		j = y
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		i = h
		j = y
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		i = h
		j = y
		goto b
	}
	dV = e
a9:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	j = y
	e = dV
	goto b
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	if q == 0 {
		ak = p
		al = r
		am = s
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		ak = p
		al = r
		am = s
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	if eB != 0 {
		ak = p
		al = r
		am = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ak = p
	al = r
	am = s
	goto l
af:
	if 1073741823 < a3 {
		ay = av
		g = aw
		X = ax
		goto u
	}
	bZ = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		ay = av
		g = aw
		X = ax
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ay = av
	g = aw
	X = ax
	goto u
aY:
	bV = 0
	bW = 2302
	au = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if au != 0 {
		goto ba
	}
	bX = 0
	p = bX
	q = bX
	r = bV
	s = bW
	goto a
aZ:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	bU = 0
	a3 = bT
	av = bU
	aw = l
	ax = bU
	goto af
ba:
	ff = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if bY == 0 {
		p = 0
		q = au
		r = bV
		s = bW
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = fg
	av = -1
	aw = au
	ax = bY
	goto af
n:
	er = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = H
	if aN == 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto A
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if n != 0 {
		goto bb
	}
	p = h
	q = g
	r = J
	s = K
	goto a
d:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if D == aI {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto D
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto E
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	x = *(*int32)(unsafe.Add(a, uint32(d5)))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(d5))) = bz
	if x == bz {
		goto bc
	}
	gg = m.G5
	if x != gg {
		goto bd
	}
bc:
	if x == 0 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto F
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	ea = 0
	ai = ea
	eb = bz
	aj = ea
be:
	Fn8152(m, ag, b+96, b+92, b+88)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eb
	if aJ == 0 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto G
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg
	if eg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if ai == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		goto ah
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if gh == V {
		goto ah
	}
	gi = m.Env.PyException_SetTraceback(m, aL, V)
	a = m.M
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aL
	if aM == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		goto K
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eo
	if eo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if V == 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto L
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eq
	if eq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	J = ae
	K = af
	goto n
M:
	by = 0
	B = bw
	C = by
	ae = e
	af = bx
	D = by
	E = by
	goto d
ai:
	bw = 0
	bx = 2306
	goto M
bf:
	B = ad
	C = dW
	ae = o
	af = aE
	D = w
	E = 0
	goto d
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto aj
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fn = m.G9
	fo = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[115])))
	if b8 == fn {
		goto bh
	}
	fp = m.G33
	if b8 != fp {
		goto bi
	}
bh:
	fq = Fn8158(m, O, b9)
	a = m.M
	F = fq
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ca = 2309
	if F != 0 {
		goto bk
	}
	p = i
	q = 0
	r = e
	s = ca
	goto a
a0:
	a8 = m.T0[X].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 != 0 {
		h = a8
		y = j
		goto a2
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto m
	}
	fk = m.G18
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8024(m, b4, fl)
	a = m.M
	if fm != 0 {
		goto bl
	}
	p = i
	q = g
	r = e
	s = 2302
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(a7))) = b3 + 1
	az = a7
	goto ac
a1:
	if b0 <= j {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+16+j<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b2 {
		az = a6
		goto ac
	}
	b3 = b2
	a7 = a6
	goto ab
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bi:
	fr = m.Env.PyObject_GetItem(m, O, b9)
	a = m.M
	F = fr
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cb = m.Env.PyObject_VectorcallMethod(m, ft, b+64, int32(-2147483646), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto ak
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto al
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	if cb != 0 {
		an = cb
		ao = i
		ap = e
		goto aO
	}
	p = i
	q = cg
	r = e
	s = ca
	goto a
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ck + 1
bm:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bn:
	fw = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	k = bb
	n = fw
	goto a6
am:
	goto bf
a8:
	A = *(*int32)(unsafe.Add(a, uint32(z)+88))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A != 0 {
		goto bo
	}
	cz = 0
	u = cz
	d = cz
N:
	cC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[116])))
	bd = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	fA = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bd, fA)
	a = m.M
	if Y == 0 {
		goto bp
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		f = Y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD + 1
	f = Y
an:
	if d == f {
		aC = 1
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto P
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fG&64 == 0 {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < cG {
		goto ao
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fI&64 == 0 {
		goto ao
	}
	cH = 1
	if d == f {
		Z = cH
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if be == 0 {
		goto bq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= cI {
		goto br
	}
	cM = 0
bs:
	aC = cM
O:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if A == 0 {
		goto aq
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if fR == u {
		goto aq
	}
	fS = m.Env.PyException_SetTraceback(m, A, u)
	a = m.M
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = A
	if aD == 0 {
		goto Q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto R
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if u == 0 {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if aC != 0 {
		goto bt
	}
	J = e
	K = 2304
	goto n
bo:
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cA + 1
bu:
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	if Q == 0 {
		u = 0
		d = P
		goto N
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		u = Q
		d = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB + 1
	u = Q
	d = P
	goto N
bp:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ar
	}
	fB = m.G13
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cE, fC)
	a = m.M
	if fD != 0 {
		goto bv
	}
	J = e
	K = 2305
	goto n
ar:
	cF = Fn8003(m, bd)
	a = m.M
	if cF != 0 {
		f = cF
		goto an
	}
	J = e
	K = 2305
	goto n
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
P:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aC = fQ
	goto O
ao:
	if cG&67108864 == 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bi {
		goto bw
	}
	bo = 0
as:
	aC = bo
	goto O
e:
	cM = Z
	goto bs
bq:
	bh = d
bx:
	if bh == 0 {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cL != f {
		bh = cL
		goto bx
	}
	Z = cH
	goto e
br:
	bf = be + 16
	bg = cI + -1
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	cK = base.B2i32(cJ == f)
	if cJ == f {
		Z = cK
		goto e
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bz
	}
	Z = cK
	goto e
by:
	fJ = m.G15
	Z = base.B2i32(f == fJ)
	goto e
bw:
	bj = f + 16
	cN = bi
bA:
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if d == fK {
		goto bB
	}
	cO = cN + -1
	if cO != 0 {
		bj = bj + 4
		cN = cO
		goto bA
	}
	bk = 0
bC:
	R = *(*int32)(unsafe.Add(a, uint32(f+16+bk<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if fN&64 == 0 {
		goto f
	}
	aB = 1
	if d == R {
		aa = aB
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bl == 0 {
		goto bD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if cP < 1 {
		goto f
	}
	bm = bl + 16
	cQ = cP
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fO == R {
		aa = aB
		goto g
	}
	cR = cQ + -1
	if cR == 0 {
		goto f
	}
	bm = bm + 4
	cQ = cR
	goto bE
bB:
	bo = 1
	goto as
g:
	bo = aa
	goto as
bF:
	aa = 0
	goto g
f:
	cT = bk + 1
	if cT != bi {
		bk = cT
		goto bC
	}
	goto bF
bD:
	bn = d
bG:
	if bn == 0 {
		goto bH
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if cS != R {
		bn = cS
		goto bG
	}
	aa = aB
	goto g
bH:
	fP = m.G15
	if R == fP {
		aa = aB
		goto g
	}
	goto f
bt:
	c2 = m.G1
	Fn8000(m, c2+76194, 2304, c2+3548)
	a = m.M
	Fn8152(m, z, b+100, b+104, b+108)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c3 + 1
bI:
	c4 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[116])))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[118])))
	fU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bq, fU)
	a = m.M
	if ab == 0 {
		goto bJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		t = ab
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	t = ab
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fY = m.G9
	fZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[119])))
	if c8 == fY {
		goto bK
	}
	f0 = m.G33
	if c8 != f0 {
		goto bL
	}
bK:
	f1 = Fn8158(m, h, c9)
	a = m.M
	S = f1
bM:
	da = 2306
	if S == 0 {
		bw = t
		bx = da
		goto M
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f4 = m.G27
	if f3 == f4 {
		goto bN
	}
	ac = t
	df = -2147483647
	T = 0
	dg = b + 68
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	o = Fn7993(m, ac, dg, df)
	a = m.M
	if T == 0 {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	ad = 0
	if o == ad {
		bw = ad
		bx = da
		goto M
	}
	if e == 0 {
		goto U
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto U
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	f5 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[120])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dq == 0 {
		goto bP
	}
	f7 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	w = f7
bQ:
	aE = 2307
	if w != 0 {
		goto bR
	}
	bt = 0
	B = ad
	C = bt
	ae = o
	af = aE
	D = bt
	E = bt
	goto d
bJ:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bS
	}
	fV = m.G13
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, c6, fW)
	a = m.M
	if fX == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c7 = Fn8003(m, bq)
	a = m.M
	if c7 == 0 {
		goto ai
	}
	t = c7
	goto at
bL:
	f2 = m.Env.PyObject_GetItem(m, h, c9)
	a = m.M
	S = f2
	goto bM
bN:
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = db + 1
bT:
	dc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dc + 1
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aw
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ac = br
	df = 2
	T = bs
	dg = b + 64
	goto bO
bP:
	f8 = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	w = f8
	goto bQ
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bV:
	f9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[121])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if dt == 0 {
		goto bW
	}
	gb = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	aF = gb
bX:
	if aF == 0 {
		dW = c
		goto am
	}
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I != 0 {
		goto bY
	}
	B = ad
	C = c
	ae = o
	af = aE
	D = w
	E = aF
	goto d
bW:
	gc = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	aF = gc
	goto bX
bY:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ax
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	if U == 0 {
		dW = 0
		goto am
	}
	dz = 0
	gf = m.Env.PyObject_SetItem(m, w, U, v)
	a = m.M
	if !(dz <= gf) {
		B = U
		C = 0
		ae = o
		af = aE
		D = w
		E = dz
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto az
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dC {
		goto aA
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aB
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dI {
		goto aD
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dJ
	if dJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aD:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == dK {
		goto V
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	dN = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = H
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	if aH == dO {
		goto W
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dP {
		goto W
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dQ
	if dQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	if k == 0 {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if n == 0 {
		i = h
		j = y
		e = o
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		i = h
		j = y
		e = o
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		i = h
		j = y
		e = o
		goto b
	}
	dV = o
	goto a9
bd:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
b0:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ah != 0 {
		goto b1
	}
	bB = 0
aE:
	ai = bB
	eb = x
	aj = bA
	goto be
b1:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		bB = ah
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9 + 1
	bB = ah
	goto aE
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ew <= 1073741823) {
		p = h
		q = g
		r = J
		s = K
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		p = h
		q = g
		r = J
		s = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = h
	q = g
	r = J
	s = K
	goto a
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, Q, p, R, z, S, A, T, B, U, aR, aS, C, V int32
	var D, W, E, X, q, aT, aU, aV, aW, aX, Y, Z, F, G, aY, H int32
	var I, f, g, aZ, a0, a1, a2, aa, ab, d, a3, J, a4, i, ac, ad int32
	var a5, a6, a7, ae, c, K, a8, af, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, r, ag, e, bk, bl, j, k, ah, ai, aj, ak, al, am int32
	var bm, bn, L, N, an, ao, ap, aq, l, h, ar, as, n, at, au, av int32
	var aw, ax, ay, O, az, aA, aB, aC, s, aD, aE, t, aF, aG, u, aH int32
	var aI, o, v, bo, bp, bq, w, aJ, aK, x, aL, aM, y, aN, aO, aP int32
	var br, bs int64
	_, _ = aV, bq
	P = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == P {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 78178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, q+122245, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aP = m.G1
	Fn8000(m, aP+78138, 2665, aP+3548)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 78178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+122245, b+32)
	a = m.M
	goto c
B:
	o = g + 2
	goto b
C:
	o = g + 3
	goto b
D:
	o = l2 + G
	goto b
f:
	ab = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if i == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	c = i
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G26
	if K != a8 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	e = d
p:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[125])))
	j = m.Env.PyUnicode_Concat(m, bl, e)
	a = m.M
	if j != 0 {
		goto G
	}
	k = e
H:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if k == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak == 0 {
		aB = k
		goto r
	}
a:
	aC = m.G1
	Fn8000(m, aC+78138, 2666, aC+3548)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		I = l2
		goto I
	}
	F = b + 80 + l2<<2
	G = 0
J:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == 0 {
		goto D
	}
	H = G + 1
	if Z^H != 3 {
		F = F + 4
		G = H
		goto J
	}
	I = l2 + H
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + I<<2
	g = I
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ == 0 {
		o = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a0 != 0 {
		goto L
	}
	o = g + 1
	goto b
y:
	aW = m.G1
	aX = Fn8137(m, l3, R, b+64, b+80, l2, p, aW+78178)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	aR = m.G1
	aS = Fn8137(m, l3, R, b+64, b+80, l2, p, aR+78178)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a1 == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a2 == 0 {
		goto C
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto K
	}
	goto f
E:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto S
	}
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ae = Fn8003(m, J)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto o
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
G:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G27
	if bm == bn {
		goto T
	}
	l = c
	h = 0
	ar = b + 68
	as = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn7993(m, l, ar, as)
	a = m.M
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if n == 0 {
		goto a
	}
	O = 0
	Fn8035(m, n, O, O, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	aB = n
	goto r
F:
	a9 = m.G24
	if K != a9 {
		goto V
	}
	ba = m.G24
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = bc
w:
	ag = 0
	if r == ag {
		k = ag
		goto H
	}
	e = r
	goto p
V:
	bd = m.G25
	if K == bd {
		be = m.G25
		bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
		bg = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = bg
		goto w
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[126])))
	bj = m.Env.PyObject_Format(m, d, bi)
	a = m.M
	r = bj
	goto w
T:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = L
	h = N
	ar = b + 64
	as = 2
	goto U
}
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, ds, c, y, V, dt, W, ap, X, du, dv, aq, dw, ar, dx, as int32
	var L, at, dy, au, dz, av, Y, aw, N, ax, Z, ay, dA, az, dB, aA int32
	var aa, aB, dC, aC, dD, aD, z, aE, dE, aF, dF, aG, h, dG, A, B int32
	var i, ab, ac, dH, dI, dJ, dK, O, dL, dM, dN, dO, aH, b, dP, aI int32
	var dQ, dR, aJ, aK, dS, dT, dU, j, aL, dV, aM, dW, aN, dX, dY, aO int32
	var aP, aQ, dZ, aR, aS, aT, ad, p, d0, aU, d1, aV, d2, d3, aW, aX int32
	var aY, d4, aZ, d5, a0, d6, d7, a1, a2, d8, ae, d9, F, a3, a4, ea int32
	var eb, ec, a5, P, ed, ee, ef, k, eg, eh, af, ag, a6, a7, a8, a9 int32
	var C, ba, G, bb, bc, v, bd, be, bf, bg, ei, bh, ej, bi, ek, el int32
	var bj, bk, bl, em, bm, en, bn, eo, ep, bo, eq, er, es, et, bp, bq int32
	var br, l, H, e, eu, bs, ev, bt, ew, ex, bu, bv, bw, ey, bx, ez int32
	var by, eA, eB, bz, eC, bA, eD, bB, eE, eF, bC, eG, bD, eH, bE, eI int32
	var eJ, bF, eK, bG, eL, bH, eM, eN, bI, eO, bJ, eP, bK, eQ, eR, bL int32
	var eS, eT, eU, eV, bM, bN, bO, bP, eW, eX, q, eY, eZ, ah, ai, bQ int32
	var bR, bS, bT, I, aj, bU, bV, n, bW, bX, J, f, e0, bY, e1, bZ int32
	var e2, e3, b0, b1, b2, e4, b3, e5, b4, e6, e7, o, e8, b5, e9, b6 int32
	var fa, fb, r, b7, b8, fc, b9, fd, ca, fe, ff, cb, cc, cd, fg, ce int32
	var fh, cf, fi, fj, s, fk, cg, fl, ch, fm, fn, ci, cj, ck, fo, cl int32
	var fp, cm, fq, fr, fs, ft, cn, fu, co, fv, cp, fw, fx, fy, fz, cq int32
	var fA, cr, fB, cs, fC, fD, fE, fF, ct, fG, cu, fH, cv, fI, fJ, fK int32
	var fL, cw, fM, cx, fN, cy, fO, fP, fQ, fR, cz, w, fS, cA, fT, cB int32
	var fU, fV, cC, cD, cE, fW, cF, fX, cG, fY, fZ, f0, f1, cH, f2, cI int32
	var f3, cJ, f4, f5, f6, f7, cK, f8, cL, f9, cM, ga, gb, gc, gd, cN int32
	var ge, gf, x, gg, cO, gh, cP, gi, gj, cQ, cR, cS, gk, cT, gl, cU int32
	var gm, gn, g, cV, cW, gp, gq, Q, cX, ak, cY, cZ, c0, c1, c2, c3 int32
	var c4, gr, gs, R, c5, c6, c7, c8, c9, da, db, D, E, dc, dd, t int32
	var u, de, df, dg, dh, d, di, al, am, S, dj, dk, dl, T, dm, gt int32
	var gu, gv, gw, gx, an, U, dn, do, dp, dq, dr int32
	var K, gy, gz, gA, gB, gC, gD int64
	_, _, _, _ = dK, dN, ef, gx
	ao = 0
	ds = m.G0
	c = ds - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ao
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = K
	y = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gD
	if l3 == ao {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto c
	}
	if V == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto o
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O + 92332
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O + 122704
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, O+122245, c+16)
	a = m.M
c:
	an = 0
O:
	U = *(*int32)(unsafe.Add(a, uint32(c+144+an)))
	if U == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	dp = an + 4
	if dp != 44 {
		an = dp
		goto O
	}
	dq = m.G1
	Fn10771(m, dq+91938, 393, dq+2309)
	a = m.M
	dr = 0
P:
	m.G0 = c + 192
	return dr
f:
	dm = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(T)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dm + 92332
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gu
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, dm+107563, c+80)
	a = m.M
	goto c
h:
	am = 0
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c+144+am)))
	if S == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	dl = am + 4
	if dl != 44 {
		am = dl
		goto Q
	}
	dr = al
	goto P
a:
	di = m.G1
	Fn10771(m, di+91938, d, di+2309)
	a = m.M
	al = aK
	goto h
p:
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	d = dg
	goto a
b:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		d = t
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		d = t
		goto a
	}
	dg = t
	dh = u
	goto p
j:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G27
	if eg == eh {
		goto R
	}
	C = 0
	ba = c + 100
	G = k
	bb = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = C
	bc = 0
	v = Fn10758(m, G, ba, bb, bc)
	a = m.M
	if C == bc {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if v != 0 {
		goto T
	}
	d = 411
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P + 92332
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P + 122704
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, P+122245, c+48)
	a = m.M
	goto c
V:
	dO = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[133])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if aI == 0 {
		goto W
	}
	dQ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, A)
	a = m.M
	aJ = dQ
X:
	aK = 0
	if aK <= aJ {
		goto Y
	}
	d = 407
	goto a
n:
	if l2 != 1 {
		goto N
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 92332
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dH
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+107563, c)
	a = m.M
	goto c
o:
	X = 0
	du = m.G1
	dv = Fn10889(m, l3, l1+l2<<2, c+96, X, c+144, l2, V, du+92332, X)
	a = m.M
	if dv < X {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if aq != 0 {
		L = aq
		goto Z
	}
	dw = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ar {
		goto aa
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = as
	L = as
Z:
	at = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if at != 0 {
		Y = at
		goto ab
	}
	dy = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < au {
		goto ac
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = au + 1
ac:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = av
	Y = av
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aw != 0 {
		Z = aw
		goto ad
	}
	N = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = N
	Z = N
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ay != 0 {
		aa = ay
		goto af
	}
	dA = m.G21
	az = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < az {
		goto ag
	}
	dB = m.G21
	*(*int32)(unsafe.Add(a, uint32(dB))) = az + 1
ag:
	aA = m.G21
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aA
	aa = aA
af:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if aB != 0 {
		z = aB
		goto ah
	}
	dC = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aC {
		goto ai
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aD
	z = aD
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aE != 0 {
		h = aE
		goto aj
	}
	dE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aF {
		goto ak
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = aF + 1
ak:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aG
	h = aG
aj:
	if l2 != 0 {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if dG == 0 {
		goto U
	}
al:
	A = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if A != 0 {
		goto am
	}
	T = c + 96 | 4
	goto f
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = W
	goto o
am:
	B = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if B == 0 {
		T = c + 96 | 8
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if i == 0 {
		T = c + 96 | 12
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if ab != 0 {
		goto V
	}
	T = c + 112
	goto f
W:
	dR = m.Env.PyObject_SetAttr(m, b, aH, A)
	a = m.M
	aJ = dR
	goto X
Y:
	dS = m.G5
	dT = m.G22
	dU = m.G21
	if z == dS {
		goto ao
	}
	j = dT
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
aq:
	dV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[134])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dW)+76))
	if aN == 0 {
		goto ar
	}
	dX = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, j)
	a = m.M
	aO = dX
as:
	if 0 <= aO {
		goto at
	}
	t = 408
	u = j
	goto b
ao:
	j = dU
	goto ap
ar:
	dY = m.Env.PyObject_SetAttr(m, b, aM, j)
	a = m.M
	aO = dY
	goto as
at:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	dZ = m.G5
	if z == dZ {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR < 1073741824 {
		aT = aR
		ad = z
		goto s
	}
	p = z
t:
	d0 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[135])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if aV == 0 {
		goto av
	}
	d2 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, b, aU, p)
	a = m.M
	aW = d2
aw:
	if 0 <= aW {
		goto ax
	}
	t = 409
	u = p
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
	p = ad
	goto t
au:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		p = A
		goto t
	}
	aT = aS
	ad = A
	goto s
av:
	d3 = m.Env.PyObject_SetAttr(m, b, aU, p)
	a = m.M
	aW = d3
	goto aw
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	d4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[136])))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if a0 == 0 {
		goto ay
	}
	d6 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, b, aZ, B)
	a = m.M
	a1 = d6
az:
	if 0 <= a1 {
		goto aA
	}
	d = 410
	goto a
ay:
	d7 = m.Env.PyObject_SetAttr(m, b, aZ, B)
	a = m.M
	a1 = d7
	goto az
aA:
	a2 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[137])))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[138])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, d8, ae, d9)
	a = m.M
	if F == 0 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		k = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	k = F
	goto j
aB:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto v
	}
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, a4, eb)
	a = m.M
	if ec != 0 {
		goto aC
	}
	d = 411
	goto a
v:
	a5 = Fn10774(m, ae)
	a = m.M
	if a5 != 0 {
		k = a5
		goto j
	}
	d = 411
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	C = ag
	ba = c + 96
	G = af
	bb = 2
	goto S
T:
	ei = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[139])))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bi == 0 {
		goto aF
	}
	ek = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, b, bh, v)
	a = m.M
	bj = ek
aG:
	if 0 <= bj {
		goto aH
	}
	t = 411
	u = v
	goto b
aF:
	el = m.Env.PyObject_SetAttr(m, b, bh, v)
	a = m.M
	bj = el
	goto aG
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	em = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[140])))
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(en)+76))
	if bn == 0 {
		goto aI
	}
	eo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, b, bm, B)
	a = m.M
	bo = eo
aJ:
	if 0 <= bo {
		goto aK
	}
	d = 412
	goto a
aI:
	ep = m.Env.PyObject_SetAttr(m, b, bm, B)
	a = m.M
	bo = ep
	goto aJ
aK:
	eq = m.G22
	if i == eq {
		goto y
	}
	er = m.G21
	if i == er {
		goto y
	}
	es = m.G5
	if i != es {
		goto aL
	}
y:
	et = m.G22
	bq = base.B2i32(i == et)
aM:
	if bq == 0 {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
	e = i
d:
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[141])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if bt == 0 {
		goto aO
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, b, bs, e)
	a = m.M
	bu = ew
aP:
	if 0 <= bu {
		goto aQ
	}
	t = 413
	u = e
	goto b
aL:
	bp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto aM
	}
	d = 413
	goto a
aN:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		d = 413
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	if H == 1073741823 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		e = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = l
	goto d
aO:
	ex = m.Env.PyObject_SetAttr(m, b, bs, e)
	a = m.M
	bu = ex
	goto aP
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ey = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[142])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if by == 0 {
		goto aR
	}
	eA = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, b, bx, L)
	a = m.M
	bz = eA
aS:
	if 0 <= bz {
		goto aT
	}
	d = 414
	goto a
aR:
	eB = m.Env.PyObject_SetAttr(m, b, bx, L)
	a = m.M
	bz = eB
	goto aS
aT:
	eC = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[143])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if bB == 0 {
		goto aU
	}
	eE = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, b, bA, Y)
	a = m.M
	bC = eE
aV:
	if 0 <= bC {
		goto aW
	}
	d = 415
	goto a
aU:
	eF = m.Env.PyObject_SetAttr(m, b, bA, Y)
	a = m.M
	bC = eF
	goto aV
aW:
	eG = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[144])))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bE == 0 {
		goto aX
	}
	eI = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, b, bD, Z)
	a = m.M
	bF = eI
aY:
	if 0 <= bF {
		goto aZ
	}
	d = 416
	goto a
aX:
	eJ = m.Env.PyObject_SetAttr(m, b, bD, Z)
	a = m.M
	bF = eJ
	goto aY
aZ:
	eK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[145])))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if bH == 0 {
		goto a0
	}
	eM = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, b, bG, aa)
	a = m.M
	bI = eM
a1:
	if 0 <= bI {
		goto a2
	}
	d = 417
	goto a
a0:
	eN = m.Env.PyObject_SetAttr(m, b, bG, aa)
	a = m.M
	bI = eN
	goto a1
a2:
	eO = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[146])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bK == 0 {
		goto a3
	}
	eQ = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, b, bJ, ab)
	a = m.M
	bL = eQ
a4:
	if 0 <= bL {
		goto a5
	}
	d = 418
	goto a
a3:
	eR = m.Env.PyObject_SetAttr(m, b, bJ, ab)
	a = m.M
	bL = eR
	goto a4
a5:
	eS = m.G22
	if h == eS {
		goto A
	}
	eT = m.G21
	if h == eT {
		goto A
	}
	eU = m.G5
	if h != eU {
		goto a6
	}
A:
	eV = m.G22
	bN = base.B2i32(h == eV)
a7:
	if bN == 0 {
		goto a8
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	f = h
e:
	e0 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[147])))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if bZ == 0 {
		goto a9
	}
	e2 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, b, bY, f)
	a = m.M
	b0 = e2
ba:
	if 0 <= b0 {
		goto bb
	}
	t = 419
	u = f
	goto b
a6:
	bM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto a7
	}
	d = 419
	goto a
a8:
	bP = 419
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[148])))
	q = Fn10757(m, eX)
	a = m.M
	if q == 0 {
		d = bP
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eZ = m.G27
	if eY == eZ {
		goto bc
	}
	I = q
	aj = 0
	bU = c + 100
	bV = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aj
	n = Fn10758(m, I, bU, bV, 0)
	a = m.M
	Fn10740(m, aj)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if n == 0 {
		d = bP
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	if J == 1073741823 {
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		f = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = n
	goto e
bc:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
be:
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bR + 1
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	I = ah
	aj = ai
	bU = c + 96
	bV = 2
	goto bd
a9:
	e3 = m.Env.PyObject_SetAttr(m, b, bY, f)
	a = m.M
	b0 = e3
	goto ba
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto D
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	e4 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[147])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if b4 == 0 {
		goto bg
	}
	e6 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	o = e6
bh:
	if o != 0 {
		goto bi
	}
	d = 420
	goto a
bg:
	e7 = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	o = e7
	goto bh
bi:
	e8 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[149])))
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b6 == 0 {
		goto bj
	}
	fa = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, o, b5)
	a = m.M
	r = fa
bk:
	if r != 0 {
		goto bl
	}
	t = 420
	u = o
	goto b
bj:
	fb = m.Env.PyObject_GetAttr(m, o, b5)
	a = m.M
	r = fb
	goto bk
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	fc = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[150])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if ca == 0 {
		goto bm
	}
	fe = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b, b9, r)
	a = m.M
	cb = fe
bn:
	if 0 <= cb {
		goto bo
	}
	D = 420
	E = r
l:
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dc {
		d = D
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dd
	if dd != 0 {
		d = D
		goto a
	}
	dg = D
	dh = E
	goto p
bm:
	ff = m.Env.PyObject_SetAttr(m, b, b9, r)
	a = m.M
	cb = ff
	goto bn
bo:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	fg = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[150])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cf == 0 {
		goto bp
	}
	fi = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, b, ce)
	a = m.M
	s = fi
bq:
	if s != 0 {
		goto br
	}
	d = 421
	goto a
bp:
	fj = m.Env.PyObject_GetAttr(m, b, ce)
	a = m.M
	s = fj
	goto bq
br:
	fk = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[151])))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fl)+76))
	if ch == 0 {
		goto bs
	}
	fm = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, s)
	a = m.M
	ci = fm
bt:
	if 0 <= ci {
		goto bu
	}
	D = 421
	E = s
	goto l
bs:
	fn = m.Env.PyObject_SetAttr(m, b, cg, s)
	a = m.M
	ci = fn
	goto bt
bu:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	fo = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[152])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fp)+76))
	if cm == 0 {
		goto bv
	}
	fq = m.G21
	fr = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, b, cl, fq)
	a = m.M
	cn = fr
bw:
	if 0 <= cn {
		goto bx
	}
	d = 423
	goto a
bv:
	fs = m.G21
	ft = m.Env.PyObject_SetAttr(m, b, cl, fs)
	a = m.M
	cn = ft
	goto bw
bx:
	fu = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[153])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cp == 0 {
		goto by
	}
	fw = m.G21
	fx = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, b, co, fw)
	a = m.M
	cq = fx
bz:
	if 0 <= cq {
		goto bA
	}
	d = 424
	goto a
by:
	fy = m.G21
	fz = m.Env.PyObject_SetAttr(m, b, co, fy)
	a = m.M
	cq = fz
	goto bz
bA:
	fA = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[154])))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if cs == 0 {
		goto bB
	}
	fC = m.G5
	fD = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, b, cr, fC)
	a = m.M
	ct = fD
bC:
	if 0 <= ct {
		goto bD
	}
	d = 425
	goto a
bB:
	fE = m.G5
	fF = m.Env.PyObject_SetAttr(m, b, cr, fE)
	a = m.M
	ct = fF
	goto bC
bD:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[155])))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if cv == 0 {
		goto bE
	}
	fI = m.G5
	fJ = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, b, cu, fI)
	a = m.M
	cw = fJ
bF:
	if 0 <= cw {
		goto bG
	}
	d = 426
	goto a
bE:
	fK = m.G5
	fL = m.Env.PyObject_SetAttr(m, b, cu, fK)
	a = m.M
	cw = fL
	goto bF
bG:
	fM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[156])))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cy == 0 {
		goto bH
	}
	fO = m.G5
	fP = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, fO)
	a = m.M
	cz = fP
bI:
	if 0 <= cz {
		goto bJ
	}
	d = 427
	goto a
bH:
	fQ = m.G5
	fR = m.Env.PyObject_SetAttr(m, b, cx, fQ)
	a = m.M
	cz = fR
	goto bI
bJ:
	w = m.Env.PyList_New(m, int32(0))
	a = m.M
	if w == 0 {
		d = 428
		goto a
	}
	fS = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[157])))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if cB == 0 {
		goto bK
	}
	fU = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, w)
	a = m.M
	cC = fU
bL:
	if 0 <= cC {
		goto bM
	}
	D = 428
	E = w
	goto l
bK:
	fV = m.Env.PyObject_SetAttr(m, b, cA, w)
	a = m.M
	cC = fV
	goto bL
bM:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fW = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[158])))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if cG == 0 {
		goto bN
	}
	fY = m.G5
	fZ = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, b, cF, fY)
	a = m.M
	cH = fZ
bO:
	if 0 <= cH {
		goto bP
	}
	d = 429
	goto a
bN:
	f0 = m.G5
	f1 = m.Env.PyObject_SetAttr(m, b, cF, f0)
	a = m.M
	cH = f1
	goto bO
bP:
	f2 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[159])))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f3)+76))
	if cJ == 0 {
		goto bQ
	}
	f4 = m.G5
	f5 = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, b, cI, f4)
	a = m.M
	cK = f5
bR:
	if 0 <= cK {
		goto bS
	}
	d = 430
	goto a
bQ:
	f6 = m.G5
	f7 = m.Env.PyObject_SetAttr(m, b, cI, f6)
	a = m.M
	cK = f7
	goto bR
bS:
	f8 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[160])))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if cM == 0 {
		goto bT
	}
	ga = m.G21
	gb = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, b, cL, ga)
	a = m.M
	cN = gb
bU:
	if 0 <= cN {
		goto bV
	}
	d = 431
	goto a
bT:
	gc = m.G21
	gd = m.Env.PyObject_SetAttr(m, b, cL, gc)
	a = m.M
	cN = gd
	goto bU
bV:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[161])))
	x = Fn10757(m, gf)
	a = m.M
	if x == 0 {
		d = 432
		goto a
	}
	gg = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[162])))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gh)+76))
	if cP == 0 {
		goto bW
	}
	gi = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, b, cO, x)
	a = m.M
	cQ = gi
bX:
	if 0 <= cQ {
		goto bY
	}
	D = 432
	E = x
	goto l
bW:
	gj = m.Env.PyObject_SetAttr(m, b, cO, x)
	a = m.M
	cQ = gj
	goto bX
bY:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto I
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	gk = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[146])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cU == 0 {
		goto bZ
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	g = gm
b0:
	cV = 433
	if g == 0 {
		d = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cW + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, gq, c+96, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto m
	}
	ak = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		cZ = ak
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY
b2:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if Q == 0 {
		d = cV
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto J
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c3 + 1
b3:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c4
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	R = m.Env.PyObject_VectorcallMethod(m, gs, c+96, int32(-2147483647), c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if R != 0 {
		goto b4
	}
	d = 434
	goto a
bZ:
	gn = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	g = gn
	goto b0
b4:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		al = c9
		goto h
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	al = db
	goto h
}
func Fn11324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bO, e1, au, bP, aY, bQ, aZ, bR, a0, e2, e3, a1, bS, a2 int32
	var bT, av, e4, e5, e6, a3, e7, e8, bU, a4, a5, bV, e9, bW, bX, a6 int32
	var J, K, fa, fb, fc, fd, bY, d, B, aw, bZ, b0, fe, ff, b1, g int32
	var b2, b3, b4, b5, b6, fg, fh, b7, ax, fi, a7, C, fj, b8, a8, b9 int32
	var a9, ca, fk, L, p, q, V, fl, W, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, h, fm, fn, fo, fp, fq, ba, ck, fr, c, fs, D, ft, k int32
	var fu, fv, fw, X, bb, bc, cl, cm, bd, be, cn, bf, fx, bg, co, fy int32
	var cp, bh, cq, bi, bj, cr, cs, bk, ct, fz, i, ay, fA, fB, cu, cv int32
	var N, cw, fC, cx, fD, cy, fE, fF, e, bl, fG, cz, cA, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, az, aA, fS, bm, aB, cB, l, fT int32
	var cC, fU, cD, fV, fW, r, fX, cE, fY, cF, fZ, f0, f, cG, cH, bn int32
	var f1, cI, cJ, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, aC, cK int32
	var cL, gd, aD, bo, cM, n, ge, gf, cN, gg, gh, cO, cP, cQ, cR, cS int32
	var Y, cT, cU, cV, cW, Z, gi, gj, O, cX, cY, cZ, bp, c0, gk, bq int32
	var gl, aa, c1, c2, gm, gn, gp, c3, j, c4, gq, br, gr, ab, c5, c6 int32
	var gs, gt, gu, c7, o, c8, gv, bs, gw, ac, c9, da, gx, gy, gz, db int32
	var E, gA, gB, bt, bu, dc, dd, de, df, dg, F, dh, P, gC, G, di int32
	var bv, dj, dk, dl, dm, dn, do, dp, dq, bw, dr, ds, dt, du, ad, Q int32
	var aE, gD, gE, gF, ae, af, dv, dw, bx, by, dx, dy, t, H, aF, aG int32
	var dz, ag, dA, dB, dC, dD, dE, dF, ah, dG, dH, dI, gG, gH, bz, aH int32
	var gI, bA, R, gJ, dJ, gK, dK, gL, gM, dL, gN, gO, gP, gQ, dM, bB int32
	var dN, dO, dP, dQ, aI, aJ, dR, dS, bC, ai, aj, ak, dT, dU, dV, dW int32
	var dX, bD, bE, bF, bG, bH, bI, dY, u, al, v, w, am, x, y, z int32
	var an, aK, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, s int32
	var bJ, gR, ec, ed, bK, ee, ao, ef, bL, eg, ap, aq, eh, ei, ej, ek int32
	var aL, el, em, en, eo, ep, eq, S, aM, aN, gS, gT, aO, er, es, et int32
	var eu, ev, ew, bM, ex, ey, ez, aP, eA, eB, eC, eD, eE, eF, T, U int32
	var bN, aQ, eG, eH, aR, eI, eJ, aS, eK, eL, eM, ar, eN, eO, A, I int32
	var eP, eQ, aT, eR, eS, aU, eT, eU, as, aV, gU, gV, gW, aW, eV, eW int32
	var aX, eX, eY, eZ, at int32
	var gX int64
	_, _, _ = e6, gT, gW
	e0 = m.G0
	b = e0 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bO = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	gX = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gX
	if l3 == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto e
	}
	if au == 0 {
		goto Q
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto R
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 52660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 27185
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, av+122245, b)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX == 0 {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto m
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eY
	if eY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
m:
	eZ = m.G1
	Fn11121(m, eZ+52633, 540, eZ+2982)
	a = m.M
	at = 0
g:
	m.G0 = b + 112
	return at
e:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aW == 0 {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV + 52660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV + 27185
	gU = m.G10
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, aV+122245, b+32)
	a = m.M
	goto e
aH:
	as = J + 2
	goto b
aI:
	as = J + 3
	goto b
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	b1 = 0
	g = m.Env.PyObject_VectorcallMethod(m, ff, b+88, int32(-2147483646), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if g != 0 {
		goto aL
	}
	T = B
	U = b1
	bN = 542
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto p
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eL
	if eL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	eM = m.G1
	Fn11121(m, eM+52633, bN, eM+2982)
	a = m.M
	ar = 0
	if U == ar {
		A = ar
		I = T
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eN {
		A = ar
		I = T
		goto i
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	if eO != 0 {
		A = ar
		I = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	A = ar
	I = T
i:
	eP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		at = A
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		at = A
		goto g
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		at = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	at = A
	goto g
V:
	bU = (2 - l2) & 3
	if bU == 0 {
		a6 = l2
		goto aM
	}
	a4 = l2
	a5 = b + 56 + l2<<2
	bV = bU
aN:
	e9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if e9 == 0 {
		as = a4
		goto b
	}
	bW = a4 + 1
	bX = bV + -1
	if bX != 0 {
		a4 = bW
		a5 = a5 + 4
		bV = bX
		goto aN
	}
	a6 = bW
aM:
	if uint32(l2+1) < 3 {
		goto h
	}
	J = a6
	K = b + 56 + a6<<2
aO:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if fa == 0 {
		as = J
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fb != 0 {
		goto aP
	}
	as = J + 1
	goto b
aE:
	a3 = 0
	e7 = m.G1
	e8 = Fn11252(m, l3, bP, b+88, a3, b+56, l2, au, e7+52660, a3)
	a = m.M
	if e8 < a3 {
		goto e
	}
	goto V
Q:
	if l2 != 2 {
		goto aG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto h
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = 0
	e2 = m.G1
	e3 = Fn11252(m, l3, bP, b+88, a0, b+56, l2, au, e2+52660, a0)
	a = m.M
	if e3 < a0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto V
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto R
aP:
	fc = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fc == 0 {
		goto aH
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fd == 0 {
		goto aI
	}
	bY = J + 4
	if bY != 2 {
		J = bY
		K = K + 16
		goto aO
	}
	goto h
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+87)))
	if fh&32 == b6 {
		goto aU
	}
	h = g
j:
	fm = m.G5
	if h != fm {
		goto aV
	}
	fn = m.G1
	fo = m.G10
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+61584)
	a = m.M
	fq = m.G5
	aI = fq
	aJ = 0
r:
	T = aI
	U = aJ
	bN = 549
	goto T
X:
	ez = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = L
	if aP == 0 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eA {
		goto s
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB
	if eB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eC {
		goto t
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	if eD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	T = g
	U = ex
	bN = ey
	goto T
c:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	if z == aK {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dZ {
		goto v
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d0
	if d0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if u == 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto w
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if x == 0 {
		goto z
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d7 {
		goto z
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d9 {
		goto A
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ea
	if ea != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	eb = *(*int32)(unsafe.Add(a, uint32(an)+92))
	s = *(*int32)(unsafe.Add(a, uint32(eb)))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(eb))) = bJ
	if s == bJ {
		goto aW
	}
	gR = m.G5
	if s != gR {
		goto aX
	}
aW:
	if s == 0 {
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	eg = 0
	ap = eg
	aq = eg
	eh = bJ
aY:
	Fn11293(m, an, b+84, b+80, b+76)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	ek = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = eh
	if aL == 0 {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	if aq == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	if ap == 0 {
		goto E
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ep {
		goto E
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eq
	if eq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto Z
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if gS == S {
		goto Z
	}
	gT = m.Env.PyException_SetTraceback(m, aN, S)
	a = m.M
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(an)+88))
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = aN
	if aO == 0 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < er {
		goto F
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = es
	if es != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if aM == 0 {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
G:
	if S == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	ex = al
	ey = am
	goto X
I:
	dY = 0
	u = bE
	al = dY
	v = bF
	w = bG
	am = 547
	x = bH
	y = bI
	z = dY
	goto c
aa:
	bD = 0
	bE = dX
	bF = l
	bG = bD
	bH = bD
	bI = bD
	goto I
ab:
	bE = 0
	bF = dT
	bG = dU
	bH = dV
	bI = dW
	goto I
d:
	ak = 0
	u = ak
	al = O
	v = ak
	w = ai
	am = aj
	x = ak
	y = ak
	z = ak
	goto c
ac:
	ai = Z
	aj = 548
	goto d
ad:
	bC = 0
	u = bC
	al = O
	v = bC
	w = Z
	am = dR
	x = dS
	y = bC
	z = j
	goto c
ae:
	dR = 548
	dS = 0
	goto ad
af:
	dR = 548
	dS = o
	goto ad
aV:
	gG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gH = m.G9
	if gG != gH {
		goto aZ
	}
	bz = m.Env.PyDict_Copy(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	if bz != 0 {
		R = bz
		goto ag
	}
a0:
	aI = h
	aJ = 0
	goto r
a1:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	if ck == ba {
		c = V
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	c = fr
a2:
	fs = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = m.G17
	if c == D {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(ft)))
	if c == k {
		goto k
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if -1 < fv {
		goto ah
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fw&64 == 0 {
		goto ah
	}
	if D == 0 {
		goto a3
	}
	X = 1
	if c == D {
		i = X
		goto a
	}
	if c == k {
		i = X
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bb != 0 {
		goto a4
	}
	bc = c
a5:
	if bc == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if cl != D {
		bc = cl
		goto a5
	}
	i = X
a:
	ay = i
J:
	cu = ay
a7:
	if cu != 0 {
		goto k
	}
	ex = 0
	ey = 545
	goto X
aU:
	b7 = b + 68
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	a7 = fi
a8:
	C = *(*int32)(unsafe.Add(a, uint32(a7)))
	if C == 0 {
		goto a9
	}
	fj = m.G5
	if C != fj {
		goto ba
	}
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if b8 != 0 {
		a7 = b8
		goto a8
	}
	a8 = 0
	L = a8
	p = a8
	q = a8
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	fl = m.G9
	W = Fn11107(m, fl, b+92, -2147483647, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if W == V {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto ai
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	if p == cd {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if q == 0 {
		h = W
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		h = W
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		h = W
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = W
	goto j
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
bd:
	fk = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	L = C
	p = a9
	q = fk
	goto bb
k:
	cv = m.G1
	Fn11121(m, cv+52633, 545, cv+2982)
	a = m.M
	Fn11293(m, ax, b+108, b+104, b+100)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cw + 1
be:
	fC = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[168])))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cy == 0 {
		goto bf
	}
	fE = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, cx)
	a = m.M
	e = fE
bg:
	if e != 0 {
		goto bh
	}
	cZ = 0
bi:
	bp = 0
	dT = bp
	dU = cZ
	dV = bp
	dW = bp
	goto ab
ah:
	fA = m.Env.PyErr_GivenExceptionMatches(m, c, D)
	a = m.M
	if fA != 0 {
		goto k
	}
	fB = m.Env.PyErr_GivenExceptionMatches(m, c, k)
	a = m.M
	cu = fB
	goto a7
a3:
	cp = 1
	if c == k {
		i = cp
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bh == 0 {
		goto bj
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 1 <= cq {
		goto bk
	}
	ay = 0
	goto J
a6:
	fx = m.G15
	if D == fx {
		i = X
		goto a
	}
	bg = c
bl:
	if bg == 0 {
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if co != k {
		bg = co
		goto bl
	}
	i = X
	goto a
a4:
	cm = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if !(1 <= cm) {
		ay = 0
		goto J
	}
	bd = bb + 16
	be = cm + -1
bn:
	cn = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = base.B2i32(cn == D) | base.B2i32(cn == k)
	if bf != 0 {
		i = bf
		goto a
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bn
	}
	i = bf
	goto a
bm:
	fy = m.G15
	ay = base.B2i32(k == fy)
	goto J
bj:
	bk = c
bo:
	if bk == 0 {
		goto bp
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if ct != k {
		bk = ct
		goto bo
	}
	i = cp
	goto a
bk:
	bi = bh + 16
	bj = cq + -1
bq:
	cr = *(*int32)(unsafe.Add(a, uint32(bi)))
	cs = base.B2i32(cr == k)
	if cr == k {
		i = cs
		goto a
	}
	if bj != 0 {
		bi = bi + 4
		bj = bj + -1
		goto bq
	}
	i = cs
	goto a
bp:
	fz = m.G15
	i = base.B2i32(k == fz)
	goto a
bf:
	fF = m.Env.PyObject_GetAttr(m, d, cx)
	a = m.M
	e = fF
	goto bg
br:
	c0 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[169])))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[170])))
	gl = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bq, gl)
	a = m.M
	if aa == 0 {
		goto bs
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		j = aa
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1 + 1
	j = aa
aj:
	c4 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[169])))
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[171])))
	gr = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gq, br, gr)
	a = m.M
	if ab == 0 {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		o = ab
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	o = ab
ak:
	c8 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[169])))
	bs = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[172])))
	gw = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bs, gw)
	a = m.M
	if ac == 0 {
		goto bu
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		E = ac
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	E = ac
al:
	gA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gB = m.G27
	if gA == gB {
		goto bv
	}
	dg = -2147483647
	F = 0
	dh = b7
	P = o
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	gC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[173])))
	if G == 0 {
		dr = F
		ds = P
		dt = E
		goto bx
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = di + 1
by:
	bv = m.Env.PyObject_Vectorcall(m, P, dh, dg, G)
	a = m.M
	if F == 0 {
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	if bv != 0 {
		goto bz
	}
	bw = 0
	dr = bw
	ds = bw
	dt = bw
bx:
	du = 0
	u = du
	al = O
	v = dr
	w = du
	am = 548
	x = ds
	y = dt
	z = j
	goto c
bh:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = m.G26
	if bl != fG {
		goto bA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz <= 1073741823 {
		goto bB
	}
	l = e
N:
	fT = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[174])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cD == 0 {
		goto bC
	}
	fV = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, g, cC)
	a = m.M
	r = fV
bD:
	if r != 0 {
		goto bE
	}
	cK = 0
bF:
	cL = 0
	dT = l
	dU = cK
	dV = cL
	dW = cL
	goto ab
ap:
	if 1073741823 < bm {
		l = aB
		goto N
	}
	cB = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		l = aB
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aB
	goto N
bA:
	fH = m.G24
	if bl != fH {
		goto bG
	}
	fI = m.G24
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	az = fK
aq:
	if az != 0 {
		goto bH
	}
	aA = 0
	bE = e
	bF = aA
	bG = aA
	bH = aA
	bI = aA
	goto I
bB:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	bm = cA
	aB = e
	goto ap
bG:
	fL = m.G25
	if bl == fL {
		fM = m.G25
		fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
		fO = m.T0[fN].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		az = fO
		goto aq
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[175])))
	fR = m.Env.PyObject_Format(m, e, fQ)
	a = m.M
	az = fR
	goto aq
bH:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = fS
	aB = az
	goto ap
bC:
	fW = m.Env.PyObject_GetAttr(m, g, cC)
	a = m.M
	r = fW
	goto bD
l:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	cN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	gg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cP = 25
	cQ = 31
	cR = 2
	cS = 7
	Y = Fn11274(m, b+88, 3, gg+gh+19, cO<<(uint(cP)%32)>>(uint(cQ)%32)+int32(uint32(cO)>>(uint(cR)%32))&cS|(cN<<(uint(cP)%32)>>(uint(cQ)%32)+int32(uint32(cN)>>(uint(cR)%32))&cS))
	a = m.M
	if Y == 0 {
		dX = n
		goto aa
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto ar
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto as
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	O = Fn11107(m, gj, b+68, -2147483647, Z)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cX {
		goto at
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY
	if cY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
at:
	if O != 0 {
		goto br
	}
	cZ = Z
	goto bi
au:
	if 1073741823 < bo {
		n = aD
		goto l
	}
	cM = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		n = aD
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = aD
	goto l
bI:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = aC
	bo = gd
	goto au
bE:
	fX = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[168])))
	fY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cF == 0 {
		goto bJ
	}
	fZ = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, r, cE)
	a = m.M
	f = fZ
bK:
	if f == 0 {
		dX = r
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto av
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f1 = m.G26
	if bn != f1 {
		goto bL
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if cI <= 1073741823 {
		goto bM
	}
	n = f
	goto l
bJ:
	f0 = m.Env.PyObject_GetAttr(m, r, cE)
	a = m.M
	f = f0
	goto bK
bL:
	f2 = m.G24
	if bn != f2 {
		goto bN
	}
	f3 = m.G24
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aC = f5
aw:
	if aC != 0 {
		goto bI
	}
	cK = f
	goto bF
bM:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	aD = f
	bo = cJ
	goto au
bN:
	f6 = m.G25
	if bn == f6 {
		f7 = m.G25
		f8 = *(*int32)(unsafe.Add(a, uint32(f7)+44))
		f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aC = f9
		goto aw
	}
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[175])))
	gc = m.Env.PyObject_Format(m, f, gb)
	a = m.M
	aC = gc
	goto aw
bs:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bO
	}
	gm = m.G13
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, c2, gn)
	a = m.M
	if gp == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c3 = Fn11124(m, bq)
	a = m.M
	if c3 == 0 {
		goto ac
	}
	j = c3
	goto aj
bt:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bP
	}
	gs = m.G13
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, c6, gt)
	a = m.M
	if gu == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	c7 = Fn11124(m, br)
	a = m.M
	if c7 == 0 {
		goto ae
	}
	o = c7
	goto ak
bu:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bQ
	}
	gx = m.G13
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, da, gy)
	a = m.M
	if gz == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	db = Fn11124(m, bs)
	a = m.M
	if db == 0 {
		goto af
	}
	E = db
	goto al
bv:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dd {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dd + 1
bS:
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto ax
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	dg = 2
	F = bu
	dh = b + 64
	P = bt
	goto bw
bz:
	ad = 548
	Q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if Q == 0 {
		aE = 0
		u = bv
		al = O
		v = aE
		w = aE
		am = ad
		x = aE
		y = aE
		z = j
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(gD))) = bv
	gE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gF = m.G27
	if gE == gF {
		goto bT
	}
	t = 0
	H = j
	aF = b7
	aG = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dz = 0
	ag = Fn11107(m, H, aF, aG, dz)
	a = m.M
	if t == dz {
		goto P
	}
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dA {
		goto P
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dB
	if dB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dC {
		goto ay
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dD
	if dD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto az
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	ah = 0
	if ag == ah {
		ai = ah
		aj = ad
		goto d
	}
	dG = 0
	Fn11156(m, ag, dG, dG, N)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dH {
		ai = ah
		aj = ad
		goto d
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dI
	if dI != 0 {
		ai = ah
		aj = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ah
	aj = ad
	goto d
bT:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dv + 1
bU:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dw + 1
bV:
	bx = 3
	by = b + 64
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		t = af
		H = ae
		aF = by
		aG = bx
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		t = af
		H = ae
		aF = by
		aG = bx
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = af
	H = ae
	aF = by
	aG = bx
	goto O
ag:
	gJ = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[177])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if dK == 0 {
		goto bW
	}
	gL = m.G1
	gM = m.Env.Py_EnterRecursiveCall(m, gL+12537)
	a = m.M
	if gM != 0 {
		goto aA
	}
	dL = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, d, dJ, R)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dL != 0 {
		dN = dL
		goto aB
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		goto aA
	}
	gO = m.G1
	gP = m.G16
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetString(m, gQ, gO+50997)
	a = m.M
aA:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	aI = h
	aJ = dM
	goto r
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	gI = m.G9
	bA = Fn11107(m, gI, b+92, -2147483647, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	if bA == aH {
		aI = h
		aJ = aH
		goto r
	}
	R = bA
	goto ag
aB:
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dO {
		goto aC
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dP
	if dP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dQ
	A = dN
	I = h
	goto i
bW:
	bB = m.Env.PyObject_Call(m, d, dJ, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	if bB == 0 {
		goto a0
	}
	dN = bB
	goto aB
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ee {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ee + 1
bX:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ao != 0 {
		goto bY
	}
	bL = 0
aD:
	ap = bL
	aq = bK
	eh = s
	goto aY
bY:
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		bL = ao
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ef + 1
	bL = ao
	goto aD
}
