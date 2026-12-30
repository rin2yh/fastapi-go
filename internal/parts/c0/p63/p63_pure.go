//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p62"
	"unsafe"
)

func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, eV, b, eW, a0, a1, bK, a2, eX, eY, W, as, eZ, e0, e1, at int32
	var bL, d, e2, bM, e3, bN, e4, au, e5, e6, e7, bO, bP, e8, X, bQ int32
	var av, bR, aw, e9, fa, bS, bT, a3, bU, bV, bW, bX, bY, c, bZ, b0 int32
	var fb, ah, fc, fd, a4, fe, ff, fg, fh, b1, z, fi, fj, fk, fl, fm int32
	var a5, b2, b3, b4, b5, fn, b6, fo, b7, fp, fq, g, Y, b8, fr, a6 int32
	var fs, ai, b9, ca, ft, fu, fv, cb, A, fw, cc, fx, cd, fy, fz, p int32
	var ce, cf, cg, fA, a7, fB, aj, ch, ci, fC, fD, fE, cj, B, fF, ck int32
	var fG, cl, fH, fI, C, cm, cn, fJ, fK, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, fL, cA, fM, cB, fN, fO, D, ax, fP, cC, fQ int32
	var cD, fR, fS, Z, cE, cF, fT, fU, fV, fW, cG, fX, fY, cH, e, cI int32
	var cJ, a8, cK, cL, fZ, f0, f1, f2, cM, cN, cO, f3, cP, a9, cQ, f4 int32
	var cR, f5, cS, f6, f7, E, ak, f8, cT, f9, cU, ga, gb, h, cV, cW int32
	var ba, gc, cX, cY, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, ay int32
	var gp, bb, az, cZ, q, bc, gq, c0, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, aA, v, bd, gC, c1, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, aB, c2, F, be, gO, gP, gQ, c3, gR, gS, gT, c4, bf int32
	var bg, bh, bi, c5, aC, c6, c7, c8, c9, da, db, dc, bj, f, gU, dd int32
	var gV, de, gW, gX, R, bk, gY, df, gZ, g0, dg, g1, g2, g3, g4, aa int32
	var g5, dh, di, dj, dk, dl, g6, aD, g7, aE, g8, g9, G, ac, ha, dm int32
	var hb, dn, hc, hd, i, do, dp, bl, he, dq, dr, hf, hg, hh, hi, hj int32
	var hk, hl, hm, hn, ho, hp, aF, hq, bm, aG, ds, n, hr, dt, hs, du int32
	var ht, hu, H, hv, dv, hw, dw, hx, hy, j, dx, dy, bn, hz, dz, dA int32
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, aH, dB, hL, bo, aI int32
	var dC, w, dD, hM, hN, dE, hO, hP, bp, dF, dG, dH, dI, aJ, dJ, dK int32
	var dL, dM, hQ, hR, I, al, hS, dN, hT, dO, hU, hV, k, dP, dQ, bq int32
	var hW, dR, dS, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, aK, h8 int32
	var aL, br, dT, r, bs, h9, dU, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, aM, J, dV, im, in, dW, io, ip, bt, dX, dY, dZ, d0, aN int32
	var d1, d2, d3, d4, bu, bv, bw, d5, bx, by, bz, bA, bB, d6, d7, d8 int32
	var d9, ea, aO, aP, eb, ad, ae, af, ag, ec, iq, ed, ir, ee, is, it int32
	var K, ab, iu, ef, iv, eg, iw, ix, l, eh, ei, bC, iy, ej, ek, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, aQ, iK, bD, aR, el, o int32
	var iL, em, iM, en, iN, iO, S, iP, aS, iQ, iR, iS, eo, T, ep, eq int32
	var er, iT, iU, es, iV, iW, bE, et, eu, ev, ew, bF, ex, ey, ez, eA int32
	var eB, aT, aU, eC, eD, eE, eF, aV, aW, aX, eG, bG, bH, eH, eI, eJ int32
	var eK, aY, eL, eM, bI, am, an, ao, ap, aq, L, N, O, x, y, P int32
	var Q, eN, s, t, u, eO, eP, U, V, eQ, eR, aZ, eS, eT, eU, ar int32
	var iX int64
	_, _ = e1, e7
	bJ = 0
	eV = m.G0
	b = eV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	eW = m.G1
	iX = *(*int64)(unsafe.Add(a, uint32(eW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iX
	if l3 == bJ {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 98896
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, au+98279, b)
	a = m.M
c:
	eU = m.G1
	Fn1224(m, eU+85415, 330, eU+2295)
	a = m.M
	ar = 0
f:
	m.G0 = b + 96
	return ar
C:
	bQ = 0
	if X != 0 {
		goto aG
	}
	av = 0
	bU = av
	bV = av
	bW = av
	bX = av
aH:
	bY = 0
	L = bU
	N = bV
	O = bW
	x = bY
	y = bY
	P = 331
	Q = bX
a:
	Fn1200(m, O)
	a = m.M
	Fn1200(m, N)
	a = m.M
	Fn1200(m, L)
	a = m.M
	Fn1200(m, Q)
	a = m.M
	eN = m.G1
	Fn1224(m, eN+85415, P, eN+2295)
	a = m.M
	if x == 0 {
		U = y
		V = bQ
		goto g
	}
	s = x
	t = y
	u = bQ
b:
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		U = t
		V = u
		goto g
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	if eP != 0 {
		U = t
		V = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	U = t
	V = u
g:
	if U == 0 {
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		ar = V
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		ar = V
		goto f
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		ar = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ar = V
	goto f
aI:
	e8 = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	X = e8
	goto C
aJ:
	if W == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
o:
	e2 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bN == 0 {
		goto aI
	}
	e4 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	X = e4
	goto C
A:
	if l2 != 1 {
		goto aF
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	d = at
	goto o
B:
	a2 = 0
	eX = m.G1
	eY = Fn1319(m, l3, l1+l2<<2, b+64, a2, b+60, l2, a0, eX+85637, a2)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eY < a2 {
		goto aJ
	}
	if l2 != 0 {
		d = W
		goto o
	}
	if W != 0 {
		d = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 98896
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, as+98279, b+32)
	a = m.M
	goto c
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bK + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	goto B
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	fb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[2])))
	fc = m.G5
	if ah != fc {
		goto aM
	}
	fd = m.G5
	if c != fd {
		goto h
	}
q:
	iq = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[4])))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if ee == 0 {
		goto aN
	}
	is = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, d, ed)
	a = m.M
	K = is
aO:
	ab = 333
	if K == 0 {
		aY = ab
		goto i
	}
	iu = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[3])))
	iv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eg == 0 {
		goto aP
	}
	iw = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, K, ef)
	a = m.M
	l = iw
aQ:
	if l == 0 {
		bG = K
		bH = ab
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto E
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iy = m.G17
	if bC != iy {
		goto aR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if ej <= 1073741823 {
		goto aS
	}
	o = l
s:
	iL = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[1])))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if en == 0 {
		goto aT
	}
	iN = m.T0[en].(func(*base.Module, int32, int32) int32)(m, d, em)
	a = m.M
	S = iN
aU:
	if S == 0 {
		bG = o
		bH = ab
		goto r
	}
	iP = m.G1
	aS = m.Env.PyObject_Repr(m, S)
	a = m.M
	if aS == 0 {
		aV = o
		aW = S
		aX = ab
		goto j
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[5])))
	iR = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iS = m.G17
	if iR == iS {
		T = aS
		goto aV
	}
	eo = Fn1337(m, aS, iQ)
	a = m.M
	if eo == 0 {
		aV = o
		aW = S
		aX = ab
		goto j
	}
	T = eo
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	er = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	es = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	iV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bE = 2
	et = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eu = 25
	ev = 31
	ew = 7
	bF = Fn1336(m, b+64, 4, iV+iW+bE, et<<(uint(eu)%32)>>(uint(ev)%32)+int32(uint32(et)>>(uint(bE)%32))&ew|(es<<(uint(eu)%32)>>(uint(ev)%32)+int32(uint32(es)>>(uint(bE)%32))&ew))
	a = m.M
	if bF == 0 {
		eH = T
		eI = o
		eJ = ab
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eA {
		goto I
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eB
	if eB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if c != 0 {
		s = c
		t = ez
		u = bF
		goto b
	}
	U = ez
	V = bF
	goto g
aG:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2])))
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	fa = m.Env.PyObject_GetOptionalAttr(m, X, e9, b+64)
	a = m.M
	if fa != 0 {
		goto aW
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		c = aw
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
	c = aw
	goto p
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT != 0 {
		c = bT
		goto p
	}
	a3 = 0
	bU = a3
	bV = a3
	bW = X
	bX = a3
	goto aH
d:
	L = am
	N = an
	O = ao
	x = c
	y = 0
	P = ap
	Q = aq
	goto a
J:
	bI = 0
	am = eL
	an = bI
	ao = bI
	ap = eM
	aq = bI
	goto d
i:
	eL = 0
	eM = aY
	goto J
G:
	eK = 0
	am = eH
	an = eI
	ao = eK
	ap = eJ
	aq = eK
	goto d
r:
	eH = 0
	eI = bG
	eJ = bH
	goto G
j:
	eG = 0
	am = eG
	an = aV
	ao = aW
	ap = aX
	aq = eG
	goto d
K:
	eF = 0
	am = eC
	an = eF
	ao = eD
	ap = eE
	aq = eF
	goto d
k:
	eC = 0
	eD = aT
	eE = aU
	goto K
L:
	if b5 != 0 {
		goto q
	}
	fn = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if b7 == 0 {
		goto aX
	}
	fp = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, d, b6)
	a = m.M
	g = fp
aY:
	Y = 334
	if g == 0 {
		aY = Y
		goto i
	}
	b8 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[8])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[9])))
	fs = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a6, fs)
	a = m.M
	if ai == 0 {
		goto aZ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		A = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + 1
	A = ai
M:
	fw = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[10])))
	fx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cd == 0 {
		goto a0
	}
	fy = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, A, cc)
	a = m.M
	p = fy
a1:
	if p == 0 {
		eC = A
		eD = g
		eE = Y
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	cg = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[8])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[9])))
	fB = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a7, fB)
	a = m.M
	if aj == 0 {
		goto a2
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ch {
		B = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ch + 1
	B = aj
O:
	fF = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[11])))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cl == 0 {
		goto a3
	}
	fH = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, B, ck)
	a = m.M
	C = fH
a4:
	if C != 0 {
		goto a5
	}
	am = B
	an = p
	ao = g
	ap = Y
	aq = 0
	goto d
h:
	b1 = 332
	z = m.Env.PyObject_RichCompare(m, c, ah, int32(2))
	a = m.M
	if z == 0 {
		aY = b1
		goto i
	}
	fi = m.G31
	if z == fi {
		goto P
	}
	fj = m.G30
	if z == fj {
		goto P
	}
	fk = m.G5
	if z != fk {
		goto a6
	}
P:
	fl = m.G31
	a5 = base.B2i32(z == fl)
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	b4 = 0
	if a5 < b4 {
		eL = b4
		eM = b1
		goto J
	}
	b5 = a5
	goto L
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = m.G35
	if a4 == fe {
		goto h
	}
	ff = m.G36
	if a4 != ff {
		goto a8
	}
	if c == ah {
		goto q
	}
	goto h
a8:
	fg = m.G17
	if a4 != fg {
		goto h
	}
	if c == ah {
		goto q
	}
	fh = m.Env.PyUnicode_Equal(m, c, ah)
	a = m.M
	b5 = base.B2i32(fh != 0)
	goto L
a6:
	fm = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a5 = fm
	goto a7
aX:
	fq = m.Env.PyObject_GetAttr(m, d, b6)
	a = m.M
	g = fq
	goto aY
aZ:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a9
	}
	ft = m.G11
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, ca, fu)
	a = m.M
	if fv == 0 {
		aT = g
		aU = Y
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cb = Fn1229(m, a6)
	a = m.M
	if cb == 0 {
		aT = g
		aU = Y
		goto k
	}
	A = cb
	goto M
a0:
	fz = m.Env.PyObject_GetAttr(m, A, cc)
	a = m.M
	p = fz
	goto a1
a2:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto ba
	}
	fC = m.G11
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, ci, fD)
	a = m.M
	if fE == 0 {
		aV = p
		aW = g
		aX = Y
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cj = Fn1229(m, a7)
	a = m.M
	if cj == 0 {
		aV = p
		aW = g
		aX = Y
		goto j
	}
	B = cj
	goto O
a3:
	fI = m.Env.PyObject_GetAttr(m, B, ck)
	a = m.M
	C = fI
	goto a4
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	fJ = m.Env.PyObject_IsInstance(m, g, p)
	a = m.M
	if fJ != 0 {
		goto bb
	}
	fK = m.Env.PyObject_IsInstance(m, g, C)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if fK != 0 {
		goto l
	}
	f = 0
bc:
	gU = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if de == 0 {
		goto bd
	}
	gW = m.T0[de].(func(*base.Module, int32, int32) int32)(m, d, dd)
	a = m.M
	R = gW
be:
	bk = 338
	if R == 0 {
		aO = f
		aP = bk
		goto m
	}
	gY = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[12])))
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dg == 0 {
		goto bf
	}
	g1 = m.G17
	g2 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, g1, df)
	a = m.M
	aa = g2
bg:
	if aa == 0 {
		bx = R
		by = bk
		goto t
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dh = m.Env.PyObject_IsInstance(m, R, g5)
	a = m.M
	if dh == -1 {
		ad = R
		ae = f
		af = bk
		ag = aa
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	dk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	g6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[4])))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dh == 0 {
		goto bh
	}
	if aE == 0 {
		goto bi
	}
	g8 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	G = g8
bj:
	ac = 339
	if G == 0 {
		aO = f
		aP = ac
		goto m
	}
	ha = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[3])))
	hb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dn == 0 {
		goto bk
	}
	hc = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, G, dm)
	a = m.M
	i = hc
bl:
	if i == 0 {
		d5 = G
		goto X
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	he = m.G17
	if bl != he {
		goto bm
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if dq <= 1073741823 {
		goto bn
	}
	n = i
u:
	hr = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if du == 0 {
		goto bo
	}
	ht = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	H = ht
bp:
	if H == 0 {
		d5 = n
		goto X
	}
	hv = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[13])))
	hw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if dw == 0 {
		goto bq
	}
	hx = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, H, dv)
	a = m.M
	j = hx
br:
	if j == 0 {
		ad = H
		ae = f
		af = ac
		ag = n
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto Z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hz = m.G17
	if bn != hz {
		goto bs
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if dz <= 1073741823 {
		goto bt
	}
	w = j
v:
	dD = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	dE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	hO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = 2
	dF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dG = 25
	dH = 31
	dI = 7
	aJ = Fn1336(m, b+64, 4, hO+hP+bp, dF<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dF)>>(uint(bp)%32))&dI|(dE<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dE)>>(uint(bp)%32))&dI))
	a = m.M
	if aJ != 0 {
		goto bu
	}
	ad = w
	ae = f
	af = ac
	ag = n
e:
	ec = 0
	L = ad
	N = ec
	O = ec
	x = c
	y = ae
	P = af
	Q = ag
	goto a
m:
	eb = 0
	ad = eb
	ae = aO
	af = aP
	ag = eb
	goto e
aa:
	ea = 0
	L = d6
	N = d7
	O = ea
	x = c
	y = d8
	P = d9
	Q = ea
	goto a
w:
	d6 = 0
	d7 = bz
	d8 = bA
	d9 = bB
	goto aa
t:
	ad = bx
	ae = f
	af = by
	ag = 0
	goto e
X:
	ad = 0
	ae = f
	af = ac
	ag = d5
	goto e
x:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	s = c
	t = bv
	u = bw
	goto b
l:
	fL = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cB == 0 {
		goto bv
	}
	fN = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	D = fN
bw:
	ax = 335
	if D == 0 {
		aY = ax
		goto i
	}
	fP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[14])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cD == 0 {
		goto bx
	}
	fR = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, D, cC)
	a = m.M
	Z = fR
by:
	if Z == 0 {
		aT = D
		aU = ax
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[3])))
	fV = m.Env.PyObject_GetOptionalAttr(m, Z, fU, b+64)
	a = m.M
	if fV != 0 {
		goto bz
	}
	fW = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < cG {
		goto bA
	}
	fX = m.G5
	*(*int32)(unsafe.Add(a, uint32(fX))) = cG + 1
bA:
	fY = m.G5
	e = fY
bB:
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto ac
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		cL = a8
		goto bC
	}
	cK = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	cL = cK
bC:
	fZ = m.G31
	if e == fZ {
		goto ad
	}
	f0 = m.G30
	if e == f0 {
		goto ad
	}
	f1 = m.G5
	if e != f1 {
		goto bD
	}
ad:
	f2 = m.G31
	cP = base.B2i32(e != f2)
	a9 = cL
bE:
	if 1073741823 < a9 {
		goto ae
	}
	cQ = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if cP != 0 {
		f = e
		goto bc
	}
	f4 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[4])))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cS == 0 {
		goto bF
	}
	f6 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	E = f6
bG:
	ak = 337
	if E == 0 {
		aO = e
		aP = ak
		goto m
	}
	f8 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[3])))
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cU == 0 {
		goto bH
	}
	ga = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, E, cT)
	a = m.M
	h = ga
bI:
	if h == 0 {
		dc = E
		goto af
	}
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gc = m.G17
	if ba != gc {
		goto bJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if cX <= 1073741823 {
		goto bK
	}
	q = h
y:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gq = m.G17
	if bc != gq {
		goto bL
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		v = e
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
	v = e
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G17
	if bd != gC {
		goto bM
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		F = c
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
	F = c
ai:
	be = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	gR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bf = 25
	bg = 31
	bh = 2
	bi = 7
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aC = Fn1336(m, b+64, 6, gR+gS+gT+3, c4<<(uint(bf)%32)>>(uint(bg)%32)+int32(uint32(c4)>>(uint(bh)%32))&bi|(c3<<(uint(bf)%32)>>(uint(bg)%32)+int32(uint32(c3)>>(uint(bh)%32))&bi)|(c5<<(uint(bf)%32)>>(uint(bg)%32)+int32(uint32(c5)>>(uint(bh)%32))&bi))
	a = m.M
	if aC != 0 {
		goto bN
	}
	L = 0
	N = v
	O = q
	x = c
	y = e
	P = ak
	Q = F
	goto a
bb:
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto aj
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto l
bv:
	fO = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	D = fO
	goto bw
bx:
	fS = m.Env.PyObject_GetAttr(m, D, cC)
	a = m.M
	Z = fS
	goto by
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH == 0 {
		bG = Z
		bH = ax
		goto r
	}
	e = cH
	goto bB
bD:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(cM <= cN) {
		cO = 0
		L = cM
		N = cO
		O = e
		x = c
		y = e
		P = ax
		Q = cO
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = base.B2i32(cN == 0)
	a9 = f3
	goto bE
bF:
	f7 = m.Env.PyObject_GetAttr(m, d, cR)
	a = m.M
	E = f7
	goto bG
bH:
	gb = m.Env.PyObject_GetAttr(m, E, cT)
	a = m.M
	h = gb
	goto bI
af:
	bj = 0
	L = bj
	N = bj
	O = dc
	x = c
	y = e
	P = ak
	Q = bj
	goto a
al:
	if 1073741823 < bb {
		q = az
		goto y
	}
	cZ = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		q = az
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = az
	goto y
bJ:
	gd = m.G36
	if ba != gd {
		goto bO
	}
	ge = m.G36
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+44))
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ay = gg
am:
	if ay == 0 {
		bz = h
		bA = e
		bB = ak
		goto w
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = gp
	az = ay
	goto al
bK:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	bb = cY
	az = h
	goto al
bO:
	gh = m.G35
	if ba == gh {
		gi = m.G35
		gj = *(*int32)(unsafe.Add(a, uint32(gi)+44))
		gk = m.T0[gj].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ay = gk
		goto am
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[5])))
	gn = m.Env.PyObject_Format(m, h, gm)
	a = m.M
	ay = gn
	goto am
bL:
	gr = m.G36
	if bc != gr {
		goto bP
	}
	gs = m.G36
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+44))
	gu = m.T0[gt].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aA = gu
an:
	if aA == 0 {
		dc = q
		goto af
	}
	v = aA
	goto ah
bP:
	gv = m.G35
	if bc == gv {
		gw = m.G35
		gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
		gy = m.T0[gx].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aA = gy
		goto an
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5])))
	gB = m.Env.PyObject_Format(m, e, gA)
	a = m.M
	aA = gB
	goto an
bM:
	gD = m.G36
	if bd != gD {
		goto bQ
	}
	gE = m.G36
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+44))
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aB = gG
ao:
	if aB != 0 {
		F = aB
		goto ai
	}
	c2 = 0
	L = c2
	N = v
	O = q
	x = c
	y = e
	P = ak
	Q = c2
	goto a
bQ:
	gH = m.G35
	if bd == gH {
		gI = m.G35
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)+44))
		gK = m.T0[gJ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aB = gK
		goto ao
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[5])))
	gN = m.Env.PyObject_Format(m, c, gM)
	a = m.M
	aB = gN
	goto ao
bN:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	da = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(da <= 1073741823) {
		s = c
		t = e
		u = aC
		goto b
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = db
	if db == 0 {
		bu = F
		bv = e
		bw = aC
		goto x
	}
	s = c
	t = e
	u = aC
	goto b
bd:
	gX = m.Env.PyObject_GetAttr(m, d, dd)
	a = m.M
	R = gX
	goto be
bf:
	g3 = m.G17
	g4 = m.Env.PyObject_GetAttr(m, g3, df)
	a = m.M
	aa = g4
	goto bg
bh:
	if aE == 0 {
		goto bR
	}
	hQ = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	I = hQ
bS:
	al = 340
	if I == 0 {
		aO = f
		aP = al
		goto m
	}
	hS = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[3])))
	hT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dO == 0 {
		goto bT
	}
	hU = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, I, dN)
	a = m.M
	k = hU
bU:
	if k == 0 {
		bz = I
		bA = f
		bB = al
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hW = m.G17
	if bq != hW {
		goto bV
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if dR <= 1073741823 {
		goto bW
	}
	r = k
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = m.G17
	if bs != h9 {
		goto bX
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		J = c
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
	J = c
as:
	dV = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = im
	in = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = in
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	io = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bt = 2
	dX = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dY = 25
	dZ = 31
	d0 = 7
	aN = Fn1336(m, b+64, 4, io+ip+bt, dX<<(uint(dY)%32)>>(uint(dZ)%32)+int32(uint32(dX)>>(uint(bt)%32))&d0|(dW<<(uint(dY)%32)>>(uint(dZ)%32)+int32(uint32(dW)>>(uint(bt)%32))&d0))
	a = m.M
	if aN != 0 {
		goto bY
	}
	d6 = J
	d7 = r
	d8 = f
	d9 = al
	goto aa
bi:
	g9 = m.Env.PyObject_GetAttr(m, d, aD)
	a = m.M
	G = g9
	goto bj
bk:
	hd = m.Env.PyObject_GetAttr(m, G, dm)
	a = m.M
	i = hd
	goto bl
at:
	if 1073741823 < bm {
		n = aG
		goto u
	}
	ds = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		n = aG
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = aG
	goto u
bm:
	hf = m.G36
	if bl != hf {
		goto bZ
	}
	hg = m.G36
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+44))
	hi = m.T0[hh].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aF = hi
au:
	if aF == 0 {
		bx = i
		by = ac
		goto t
	}
	hq = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = hq
	aG = aF
	goto at
bn:
	dr = dq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	bm = dr
	aG = i
	goto at
bZ:
	hj = m.G35
	if bl == hj {
		hk = m.G35
		hl = *(*int32)(unsafe.Add(a, uint32(hk)+44))
		hm = m.T0[hl].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aF = hm
		goto au
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[5])))
	hp = m.Env.PyObject_Format(m, i, ho)
	a = m.M
	aF = hp
	goto au
bo:
	hu = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	H = hu
	goto bp
bq:
	hy = m.Env.PyObject_GetAttr(m, H, dv)
	a = m.M
	j = hy
	goto br
av:
	if 1073741823 < bo {
		w = aI
		goto v
	}
	dC = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		w = aI
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = aI
	goto v
bs:
	hA = m.G36
	if bn != hA {
		goto b0
	}
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+44))
	hD = m.T0[hC].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aH = hD
aw:
	if aH != 0 {
		goto b1
	}
	dB = 0
	L = dB
	N = j
	O = dB
	x = c
	y = f
	P = ac
	Q = n
	goto a
bt:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	bo = dA
	aI = j
	goto av
b0:
	hE = m.G35
	if bn == hE {
		hF = m.G35
		hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
		hH = m.T0[hG].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aH = hH
		goto aw
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[5])))
	hK = m.Env.PyObject_Format(m, j, hJ)
	a = m.M
	aH = hK
	goto aw
b1:
	hL = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = hL
	aI = aH
	goto av
bu:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(dL <= 1073741823) {
		s = c
		t = f
		u = aJ
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM == 0 {
		bu = w
		bv = f
		bw = aJ
		goto x
	}
	s = c
	t = f
	u = aJ
	goto b
bR:
	hR = m.Env.PyObject_GetAttr(m, d, aD)
	a = m.M
	I = hR
	goto bS
bT:
	hV = m.Env.PyObject_GetAttr(m, I, dN)
	a = m.M
	k = hV
	goto bU
ay:
	if 1073741823 < br {
		r = aL
		goto z
	}
	dT = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		r = aL
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = aL
	goto z
bV:
	hX = m.G36
	if bq != hX {
		goto b2
	}
	hY = m.G36
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+44))
	h0 = m.T0[hZ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aK = h0
az:
	if aK == 0 {
		bx = k
		by = al
		goto t
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = aK
	br = h8
	goto ay
bW:
	dS = dR + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dS
	aL = k
	br = dS
	goto ay
b2:
	h1 = m.G35
	if bq == h1 {
		h2 = m.G35
		h3 = *(*int32)(unsafe.Add(a, uint32(h2)+44))
		h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aK = h4
		goto az
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[5])))
	h7 = m.Env.PyObject_Format(m, k, h6)
	a = m.M
	aK = h7
	goto az
bX:
	ia = m.G36
	if bs != ia {
		goto b3
	}
	ib = m.G36
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = id
aA:
	if aM == 0 {
		bz = r
		bA = f
		bB = al
		goto w
	}
	J = aM
	goto as
b3:
	ie = m.G35
	if bs == ie {
		ig = m.G35
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aM = ii
		goto aA
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[5])))
	il = m.Env.PyObject_Format(m, c, ik)
	a = m.M
	aM = il
	goto aA
bY:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto aB
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(d3 <= 1073741823) {
		s = c
		t = f
		u = aN
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d4
	if d4 == 0 {
		bu = J
		bv = f
		bw = aN
		goto x
	}
	s = c
	t = f
	u = aN
	goto b
aN:
	it = m.Env.PyObject_GetAttr(m, d, ed)
	a = m.M
	K = it
	goto aO
aP:
	ix = m.Env.PyObject_GetAttr(m, K, ef)
	a = m.M
	l = ix
	goto aQ
aC:
	if 1073741823 < bD {
		o = aR
		goto s
	}
	el = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = el
	if el != 0 {
		o = aR
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = aR
	goto s
aR:
	iz = m.G36
	if bC != iz {
		goto b4
	}
	iA = m.G36
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+44))
	iC = m.T0[iB].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aQ = iC
aD:
	if aQ == 0 {
		aT = l
		aU = ab
		goto k
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l)))
	bD = iK
	aR = aQ
	goto aC
aS:
	ek = ej + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	bD = ek
	aR = l
	goto aC
b4:
	iD = m.G35
	if bC == iD {
		iE = m.G35
		iF = *(*int32)(unsafe.Add(a, uint32(iE)+44))
		iG = m.T0[iF].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aQ = iG
		goto aD
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[5])))
	iJ = m.Env.PyObject_Format(m, l, iI)
	a = m.M
	aQ = iJ
	goto aD
aT:
	iO = m.Env.PyObject_GetAttr(m, d, em)
	a = m.M
	S = iO
	goto aU
}
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, eP, b, eQ, a7, a8, bD, eR, eS, S, aK, eT, eU, eV, aL, bE int32
	var e, eW, bF, eX, bG, eY, aM, eZ, e0, e1, bH, bI, e2, n, bJ, bK int32
	var e3, e4, a9, bL, ba, bM, bN, bO, c, e5, e6, bP, e7, bQ, e8, e9 int32
	var f, bR, fa, bb, fb, as, bS, bT, fc, fd, fe, bU, d, at, ff, bV int32
	var fg, fh, bc, bW, fi, bX, u, fj, fk, fl, fm, fn, aN, bY, bZ, fo int32
	var b0, fp, aO, bd, b1, b2, b3, b4, b5, au, b6, be, bf, bg, fq, fr int32
	var b7, b8, fs, bh, b9, ft, ca, v, fu, fv, fw, fx, fy, aP, cb, cc int32
	var fz, fA, fB, fC, fD, cd, fE, fF, fG, fH, fI, ce, fJ, fK, fL, fM int32
	var w, fN, fO, fP, fQ, fR, aQ, cf, cg, bi, bj, G, ch, ci, fS, fT int32
	var h, cj, ck, cl, cm, fU, cn, fV, co, fW, fX, W, aR, cp, cq, fY int32
	var fZ, cr, f0, cs, f1, f2, H, f3, ct, cu, aS, f4, f5, f6, cv, X int32
	var cw, cx, f7, f8, x, cy, cz, cA, aT, cB, f9, ga, cC, gb, bk, gc int32
	var av, cD, cE, gd, ge, gf, cF, y, gg, cG, gh, cH, gi, gj, r, bl int32
	var cI, cJ, gk, cK, gl, cL, gm, gn, Y, cM, gp, gq, bm, bn, cN, cO int32
	var cP, cQ, aw, cR, Z, cS, i, cT, cU, cV, cW, cX, cY, bo, bp, gr int32
	var cZ, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, aU, T, gD, gE int32
	var z, c0, c1, c2, aV, c3, gF, gG, c4, c5, bq, c6, c7, c8, c9, da int32
	var g, gH, db, gI, dc, gJ, gK, o, aW, gL, gM, gN, gO, dd, de, df int32
	var dg, dh, di, gP, br, gQ, ax, dj, dk, gR, gS, gT, dl, s, gU, dm int32
	var gV, dn, gW, gX, aa, do, gY, gZ, bs, bt, dp, dq, dr, ds, ay, dt int32
	var ab, du, A, dv, dw, dx, dy, dz, dA, dB, aX, dC, g0, g1, dD, dE int32
	var g2, dF, g3, dG, g4, g5, p, g6, g7, g8, g9, dH, dI, dJ, dK, dL int32
	var ha, dM, hb, dN, hc, hd, U, q, dO, dP, dQ, j, bu, he, dR, dS int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, aY, hq, bv, aZ, dT int32
	var l, k, bw, hr, dU, dV, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, a0, hD, a1, bx, dW, t, dX, hE, hF, dY, hG, hH, dZ, d0, d1 int32
	var d2, d3, B, d4, d5, d6, d7, d8, a2, d9, hI, hJ, ea, eb, az, ec int32
	var ed, ee, ac, ad, ae, af, ag, ef, eg, eh, ei, ej, by, a3, a4, C int32
	var D, E, ek, el, em, en, ah, V, ai, aj, eo, ep, a5, aA, aB, aC int32
	var aD, aE, eq, er, es, et, eu, ev, ew, I, J, K, L, N, O, P int32
	var Q, ex, ey, ak, al, am, aF, an, ez, eA, bz, eB, eC, hK, bA, eD int32
	var eE, bB, eF, eG, eH, ao, ap, aq, ar, eI, eJ, eK, eL, R, F, a6 int32
	var eM, eN, eO, aG, aH int32
	var hL int64
	var hM, hN, aI, aJ float64
	_, _ = eV, e1
	bC = 0
	eP = m.G0
	b = eP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	eQ = m.G1
	hL = *(*int64)(unsafe.Add(a, uint32(eQ)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hL
	if l3 == bC {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto e
	}
	if a7 == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 39780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 98896
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aM+98279, b)
	a = m.M
e:
	eO = m.G1
	Fn2500(m, eO+39759, 44, eO+1554)
	a = m.M
	aG = 0
	aH = b
j:
	m.G0 = aH + 80
	return aG
D:
	if n == 0 {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ + 1
aD:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	a9 = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto q
	}
	ba = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		bN = ba
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto q
	}
	bN = bM
aE:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if a9 == 0 {
		goto E
	}
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto aF
	}
	el = a9
	em = 47
aG:
	en = 0
	ah = en
	V = el
	ai = en
	aj = em
k:
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		goto F
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ep
	if ep != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	a5 = 0
	if ah == a5 {
		ak = b
		al = c
		am = ai
		aF = aj
		an = a5
		goto l
	}
	aA = ah
	aB = a5
	aC = ai
	aD = aj
	aE = a5
G:
	eq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eq {
		I = aB
		J = aC
		K = aD
		L = aE
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = er
	if er != 0 {
		I = aB
		J = aC
		K = aD
		L = aE
		goto f
	}
	es = aA
	et = aB
	eu = aC
	ev = aD
	ew = aE
aH:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	I = et
	J = eu
	K = ev
	L = ew
f:
	if I == 0 {
		ak = b
		al = c
		am = J
		aF = K
		an = L
		goto l
	}
	N = I
	O = J
	P = K
	Q = L
h:
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		ak = b
		al = c
		am = O
		aF = P
		an = Q
		goto l
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		ak = b
		al = c
		am = O
		aF = P
		an = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ak = b
	al = c
	am = O
	aF = P
	an = Q
l:
	ez = m.G1
	Fn2500(m, ez+39759, aF, ez+1554)
	a = m.M
	if al == 0 {
		goto aI
	}
	eA = ak
	bz = al
	eB = am
	eC = an
aJ:
	hK = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = hK
	eD = 0
	eE = eA
	bB = bz
	eF = eB
	eG = eC
aK:
	if 1073741823 < bA {
		goto H
	}
	eH = bA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
H:
	ao = eD
	ap = eE
	aq = eF
	ar = eG
I:
	if aq == 0 {
		goto r
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eI {
		goto r
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eJ
	if eJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	if ar == 0 {
		R = ao
		F = ap
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eK {
		R = ao
		F = ap
		goto m
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eL
	if eL != 0 {
		R = ao
		F = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	R = ao
	F = ap
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if a6 == 0 {
		aG = R
		aH = F
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		aG = R
		aH = F
		goto j
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		aG = R
		aH = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aG = R
	aH = F
	goto j
aL:
	e2 = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	n = e2
	goto D
aM:
	if S == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
s:
	eW = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[18])))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bG == 0 {
		goto aL
	}
	eY = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	n = eY
	goto D
B:
	if l2 != 1 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bE + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	e = aL
	goto s
C:
	eR = m.G1
	eS = Fn2540(m, l3, l1+l2<<2, b+64, b+60, l2, a7, eR+39780)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eS < 0 {
		goto aM
	}
	if l2 != 0 {
		e = S
		goto s
	}
	if S != 0 {
		e = S
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 39780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 98896
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, aK+98279, b+32)
	a = m.M
	goto e
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bD + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	goto C
c:
	ek = m.G1
	Fn2500(m, ek+39759, C, ek+1554)
	a = m.M
	eA = b
	bz = c
	eB = D
	eC = E
	goto aJ
n:
	C = a3
	D = 0
	E = a4
	goto c
J:
	by = 0
	aA = ei
	aB = by
	aC = by
	aD = ej
	aE = by
	goto G
K:
	ei = f
	ej = 48
	goto J
L:
	ah = f
	V = d
	ai = eh
	aj = 48
	goto k
t:
	eh = 0
	goto L
a:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto N
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if h != 0 {
		goto aP
	}
	g = 0
i:
	gH = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[19])))
	gI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dc == 0 {
		goto aQ
	}
	gJ = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, e, db)
	a = m.M
	o = gJ
aR:
	aW = 0
	if o != 0 {
		goto aS
	}
	C = 56
	D = g
	E = aW
	goto c
b:
	h = 0
	goto a
aT:
	fS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = base.B2i32(fS-fT == 0)
	goto a
E:
	ci = m.G1
	Fn2500(m, ci+39759, 47, ci+1554)
	a = m.M
	R = 0
	F = b
	goto m
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5))) = a9
	e6 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[18])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bQ == 0 {
		goto aU
	}
	e8 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	f = e8
aV:
	if f != 0 {
		goto aW
	}
	a3 = 48
	a4 = 0
	goto n
aU:
	e9 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	f = e9
	goto aV
aW:
	bR = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[20])))
	bb = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[21])))
	fb = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fa, bb, fb)
	a = m.M
	if as == 0 {
		goto aX
	}
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		d = as
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bS + 1
	d = as
O:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ff = m.G35
	if at != ff {
		goto aY
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G35
	if bV != fg {
		goto aZ
	}
	hM = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(hM, hN) != 0 {
		goto b
	}
	h = 1
	goto a
aX:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a0
	}
	fc = m.G11
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bT, fd)
	a = m.M
	if fe == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bU = Fn2506(m, bb)
	a = m.M
	if bU == 0 {
		goto K
	}
	d = bU
	goto O
d:
	ch = 0
	if G < ch {
		eh = ch
		goto L
	}
	h = G
	goto a
u:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	G = bj
	goto d
g:
	w = m.Env.PyObject_RichCompare(m, f, d, int32(2))
	a = m.M
	if w == 0 {
		goto t
	}
	fN = m.G31
	if w == fN {
		goto P
	}
	fO = m.G30
	if w == fO {
		goto P
	}
	fP = m.G5
	if w != fP {
		goto a1
	}
P:
	fQ = m.G31
	aQ = base.B2i32(w == fQ)
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		G = aQ
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		G = aQ
		goto d
	}
	bi = w
	bj = aQ
	goto u
aY:
	fo = m.G36
	if at != fo {
		goto a3
	}
	if f == d {
		h = 1
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fp = m.G36
	if b0 != fp {
		goto a4
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != bd {
		goto a5
	}
	au = int32(uint32(aO) >> 3)
a6:
	if au == 0 {
		h = 1
		goto a
	}
	if au == 1 {
		goto aT
	}
	b6 = au<<2 + 8
	be = au
	bf = f + b6
	bg = d + b6
a7:
	fq = *(*int32)(unsafe.Add(a, uint32(bf)))
	fr = *(*int32)(unsafe.Add(a, uint32(bg)))
	b7 = fq - fr
	if uint32(be) < 2 {
		goto a8
	}
	b8 = -4
	if b7 == 0 {
		be = be + -1
		bf = bf + b8
		bg = bg + b8
		goto a7
	}
a8:
	h = base.B2i32(b7 == 0)
	goto a
aZ:
	fh = m.G36
	if bV != fh {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bc) {
		goto a9
	}
	bW = 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(aI, base.F64_convert_i32_s(fi*(bW-bc&3))) != 0 {
		goto b
	}
	h = bW
	goto a
a9:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aI)<<1) {
		goto b
	}
	bX = bc & 3
	if base.F64_ge(aI, float64(0)) == 0 {
		goto ba
	}
	if 1 < uint32(bX) {
		goto b
	}
	if base.F64_lt(aI, float64(1.073741824e+09)) != 0 {
		goto b
	}
bb:
	u = m.Env.PyObject_RichCompare(m, f, d, int32(2))
	a = m.M
	if u == 0 {
		goto t
	}
	fj = m.G31
	if u == fj {
		goto Q
	}
	fk = m.G30
	if u == fk {
		goto Q
	}
	fl = m.G5
	if u != fl {
		goto bc
	}
Q:
	fm = m.G31
	aN = base.B2i32(u == fm)
bd:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		G = aN
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ == 0 {
		bi = u
		bj = aN
		goto u
	}
	G = aN
	goto d
ba:
	if bX == 0 {
		goto b
	}
	if base.F64_gt(aI, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bb
bc:
	fn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aN = fn
	goto bd
a3:
	fz = m.G17
	if at != fz {
		goto be
	}
	if f != d {
		goto bf
	}
	h = 1
	goto a
a4:
	fs = m.G35
	if b0 != fs {
		goto g
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bh) {
		goto bg
	}
	b9 = 1
	ft = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(aJ, base.F64_convert_i32_s(ft*(b9-bh&3))) != 0 {
		h = b9
		goto a
	}
	goto b
a5:
	b1 = 3
	b2 = aO & b1
	if b2 != bd&b1 {
		h = 0
		goto a
	}
	b3 = 0
	b4 = 3
	b5 = int32(uint32(aO) >> (uint(b4) % 32))
	if base.B2i32(b5-int32(uint32(bd)>>(uint(b4)%32)) != b3)&base.B2i32(b2 != 1) != 0 {
		h = b3
		goto a
	}
	au = b5
	goto a6
bg:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aJ)<<1) {
		goto b
	}
	ca = bh & 3
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto bh
	}
	if 1 < uint32(ca) {
		goto b
	}
	if base.F64_lt(aJ, float64(1.073741824e+09)) != 0 {
		goto b
	}
bi:
	v = m.Env.PyObject_RichCompare(m, f, d, int32(2))
	a = m.M
	if v == 0 {
		goto t
	}
	fu = m.G31
	if v == fu {
		goto R
	}
	fv = m.G30
	if v == fv {
		goto R
	}
	fw = m.G5
	if v != fw {
		goto bj
	}
R:
	fx = m.G31
	aP = base.B2i32(v == fx)
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cb {
		G = aP
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc == 0 {
		bi = v
		bj = aP
		goto u
	}
	G = aP
	goto d
bh:
	if ca == 0 {
		goto b
	}
	if base.F64_gt(aJ, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bi
bj:
	fy = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aP = fy
	goto bk
be:
	fD = m.G37
	if at != fD {
		goto bl
	}
	if f != d {
		goto bm
	}
	h = 1
	goto a
bf:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fB = m.G17
	if fA != fB {
		goto g
	}
	fC = m.Env.PyUnicode_Equal(m, f, d)
	a = m.M
	h = base.B2i32(fC != 0)
	goto a
bl:
	fI = m.G38
	if at != fI {
		goto g
	}
	if f != d {
		goto bn
	}
	h = 1
	goto a
bm:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G37
	if cd == fE {
		fF = Fn2556(m, f, d)
		a = m.M
		h = fF
		goto a
	}
	fG = m.G38
	if cd != fG {
		goto g
	}
	fH = Fn2557(m, f, d)
	a = m.M
	h = fH
	goto a
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = m.G38
	if ce == fJ {
		fK = Fn2558(m, f, d)
		a = m.M
		h = fK
		goto a
	}
	fL = m.G37
	if ce != fL {
		goto g
	}
	fM = Fn2559(m, f, d)
	a = m.M
	h = fM
	goto a
a1:
	fR = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aQ = fR
	goto a2
o:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		I = ad
		J = ae
		K = af
		L = ag
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		I = ad
		J = ae
		K = af
		L = ag
		goto f
	}
	es = ac
	et = ad
	eu = ae
	ev = af
	ew = ag
	goto aH
aP:
	fU = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[22])))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if co == 0 {
		goto bo
	}
	fW = m.T0[co].(func(*base.Module, int32, int32) int32)(m, e, cn)
	a = m.M
	W = fW
bp:
	aR = 0
	if W != 0 {
		goto bq
	}
	a3 = 49
	a4 = aR
	goto n
bo:
	fX = m.Env.PyObject_GetAttr(m, e, cn)
	a = m.M
	W = fX
	goto bp
bq:
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		goto S
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cq
	if cq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	fY = m.G5
	if W == fY {
		goto br
	}
	fZ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[22])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cs == 0 {
		goto bs
	}
	f1 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, e, cr)
	a = m.M
	H = f1
bt:
	if H != 0 {
		goto bu
	}
	a3 = 50
	a4 = aR
	goto n
T:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	g = da
	goto i
U:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c6 <= 1073741823 {
		goto bv
	}
	g = 0
	goto i
br:
	cC = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[20])))
	bk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[23])))
	gc = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gb, bk, gc)
	a = m.M
	if av == 0 {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cD {
		y = av
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cD + 1
	y = av
V:
	gg = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[24])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cH == 0 {
		goto bx
	}
	gi = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, y, cG)
	a = m.M
	r = gi
by:
	if r != 0 {
		goto bz
	}
	bl = 0
	ac = y
	ad = bl
	ae = bl
	af = 54
	ag = bl
	goto o
bs:
	f2 = m.Env.PyObject_GetAttr(m, e, cr)
	a = m.M
	H = f2
	goto bt
bu:
	f3 = m.G1
	ct = 50
	cu = 0
	aS = m.Env.PyObject_Repr(m, H)
	a = m.M
	if aS == 0 {
		ah = 0
		V = H
		ai = cu
		aj = ct
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[25])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	f6 = m.G17
	if f5 == f6 {
		X = aS
		goto W
	}
	cv = Fn2560(m, aS, f4)
	a = m.M
	if cv != 0 {
		X = cv
		goto W
	}
	ah = 0
	V = H
	ai = cu
	aj = ct
	goto k
W:
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[26])))
	x = m.Env.PyUnicode_Concat(m, f8, X)
	a = m.M
	if x == 0 {
		ei = X
		ej = 50
		goto J
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cA <= aT {
		goto Z
	}
	if aT <= cA>>1 {
		goto Z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f9+aT<<2))) = x
	goto U
Z:
	ga = m.Env.PyList_Append(m, c, x)
	a = m.M
	if ga != -1 {
		goto U
	}
	el = x
	em = 50
	goto aG
v:
	a3 = 54
	a4 = bq
	goto n
bw:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bB
	}
	gd = m.G11
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, cE, ge)
	a = m.M
	if gf == 0 {
		bq = aR
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	cF = Fn2506(m, bk)
	a = m.M
	if cF == 0 {
		bq = aR
		goto v
	}
	y = cF
	goto V
bx:
	gj = m.Env.PyObject_GetAttr(m, y, cG)
	a = m.M
	r = gj
	goto by
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	gk = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[27])))
	gl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cL == 0 {
		goto bC
	}
	gm = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, e, cK)
	a = m.M
	Y = gm
bD:
	if Y != 0 {
		goto bE
	}
	cM = 0
	N = r
	O = cM
	P = 54
	Q = cM
	goto h
bC:
	gn = m.Env.PyObject_GetAttr(m, e, cK)
	a = m.M
	Y = gn
	goto bD
bE:
	gp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gq = m.G43
	if gp == gq {
		goto bF
	}
	aw = r
	cR = b + 68
	Z = 0
	cS = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	i = Fn2499(m, aw, cR, cS)
	a = m.M
	if Z == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	bo = 0
	if i == bo {
		bq = bo
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = m.G17
	if bp != gr {
		goto bH
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		T = i
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ + 1
	T = i
ad:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[28])))
	z = m.Env.PyUnicode_Concat(m, gE, T)
	a = m.M
	if z != 0 {
		goto bI
	}
	ah = 0
	V = T
	ai = i
	aj = 55
	goto k
bF:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cN + 1
bJ:
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cO + 1
bK:
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	aw = bm
	cR = b + 64
	Z = bn
	cS = 2
	goto bG
bH:
	gs = m.G36
	if bp != gs {
		goto bL
	}
	gt = m.G36
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
	gv = m.T0[gu].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aU = gv
af:
	if aU != 0 {
		T = aU
		goto ad
	}
	C = 55
	D = i
	E = bo
	goto c
bL:
	gw = m.G35
	if bp == gw {
		gx = m.G35
		gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
		gz = m.T0[gy].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aU = gz
		goto af
	}
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[25])))
	gC = m.Env.PyObject_Format(m, i, gB)
	a = m.M
	aU = gC
	goto af
bI:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c2 <= aV {
		goto ah
	}
	if aV <= c2>>1 {
		goto ah
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c3 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV + 1
	gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gF+aV<<2))) = z
bN:
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		g = i
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 == 0 {
		c9 = z
		da = i
		goto T
	}
	g = i
	goto i
ah:
	gG = m.Env.PyList_Append(m, c, z)
	a = m.M
	if gG != -1 {
		goto bN
	}
	N = z
	O = i
	P = 55
	Q = 0
	goto h
bv:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	c8 = 0
	if c7 != 0 {
		g = c8
		goto i
	}
	c9 = x
	da = c8
	goto T
aQ:
	gK = m.Env.PyObject_GetAttr(m, e, db)
	a = m.M
	o = gK
	goto aR
aS:
	gL = m.G31
	if o == gL {
		goto ai
	}
	gM = m.G30
	if o == gM {
		goto ai
	}
	gN = m.G5
	if o != gN {
		goto bO
	}
ai:
	gO = m.G31
	df = base.B2i32(o == gO)
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	if df == 0 {
		goto p
	}
	di = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[29])))
	gQ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gP, br, gQ)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		s = ax
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dj + 1
	s = ax
ak:
	gU = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[19])))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dn == 0 {
		goto bR
	}
	gW = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, e, dm)
	a = m.M
	aa = gW
bS:
	if aa != 0 {
		goto bT
	}
	do = 0
	ac = s
	ad = do
	ae = g
	af = 57
	ag = do
	goto o
bO:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dd <= de {
		df = de
		goto bP
	}
	I = o
	J = g
	K = 56
	L = dd
	goto f
p:
	g2 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[30])))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dG == 0 {
		goto bU
	}
	g4 = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, e, dF)
	a = m.M
	p = g4
bV:
	if p != 0 {
		goto bW
	}
	C = 58
	D = g
	E = aW
	goto c
bQ:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto al
	}
	gR = m.G11
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dk, gS)
	a = m.M
	if gT != 0 {
		goto bX
	}
	C = 57
	D = g
	E = aW
	goto c
al:
	dl = Fn2506(m, br)
	a = m.M
	if dl != 0 {
		s = dl
		goto ak
	}
	C = 57
	D = g
	E = aW
	goto c
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bR:
	gX = m.Env.PyObject_GetAttr(m, e, dm)
	a = m.M
	aa = gX
	goto bS
bT:
	gY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gZ = m.G43
	if gY == gZ {
		goto bY
	}
	ay = s
	dt = b + 68
	ab = 0
	du = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	A = Fn2499(m, ay, dt, du)
	a = m.M
	if ab == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
am:
	dz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dz {
		goto an
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dA
	if dA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
an:
	if A != 0 {
		goto b0
	}
	C = 57
	D = g
	E = 0
	goto c
bY:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dp {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dp + 1
b1:
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dq + 1
b2:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto ao
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	ay = bs
	dt = b + 64
	ab = bt
	du = 2
	goto bZ
b0:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dB <= aX {
		goto ap
	}
	if aX <= dB>>1 {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dC + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g0+aX<<2))) = A
b4:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto p
ap:
	g1 = m.Env.PyList_Append(m, c, A)
	a = m.M
	if g1 != -1 {
		goto b4
	}
	N = A
	O = g
	P = 57
	Q = 0
	goto h
bU:
	g5 = m.Env.PyObject_GetAttr(m, e, dF)
	a = m.M
	p = g5
	goto bV
bW:
	g6 = m.G31
	if p == g6 {
		goto aq
	}
	g7 = m.G30
	if p == g7 {
		goto aq
	}
	g8 = m.G5
	if p != g8 {
		goto b5
	}
aq:
	g9 = m.G31
	dJ = base.B2i32(p == g9)
b6:
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dK {
		goto ar
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dL
	if dL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	if dJ != 0 {
		goto b7
	}
	az = 0
y:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec <= 1073741823 {
		goto b8
	}
	ao = c
	ap = b
	aq = g
	ar = az
	goto I
b5:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto b6
	}
	I = p
	J = g
	K = 58
	L = dH
	goto f
as:
	ac = ee
	ad = 0
	ae = g
	af = 60
	ag = q
	goto o
b7:
	ha = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[30])))
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dN == 0 {
		goto b9
	}
	hc = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, e, dM)
	a = m.M
	U = hc
ca:
	if U != 0 {
		goto cb
	}
	C = 59
	D = g
	E = 0
	goto c
b9:
	hd = m.Env.PyObject_GetAttr(m, e, dM)
	a = m.M
	U = hd
	goto ca
cb:
	q = Fn2548(m, U, -1, 1)
	a = m.M
	if q == 0 {
		N = U
		O = g
		P = 59
		Q = 0
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dO {
		goto at
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dP
	if dP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	dQ = 0
	j = Fn2548(m, q, dQ, dQ)
	a = m.M
	if j == 0 {
		C = 60
		D = g
		E = q
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	he = m.G17
	if bu != he {
		goto cc
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if dR <= 1073741823 {
		goto cd
	}
	l = j
z:
	k = Fn2548(m, q, 1, 0)
	a = m.M
	if k != 0 {
		goto ce
	}
	N = l
	O = g
	P = 60
	Q = q
	goto h
au:
	if 1073741823 < bv {
		l = aZ
		goto z
	}
	dT = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		l = aZ
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = aZ
	goto z
cc:
	hf = m.G36
	if bu != hf {
		goto cf
	}
	hg = m.G36
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+44))
	hi = m.T0[hh].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aY = hi
av:
	if aY == 0 {
		ee = j
		goto as
	}
	hq = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = hq
	aZ = aY
	goto au
cd:
	dS = dR + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dS
	bv = dS
	aZ = j
	goto au
cf:
	hj = m.G35
	if bu == hj {
		hk = m.G35
		hl = *(*int32)(unsafe.Add(a, uint32(hk)+44))
		hm = m.T0[hl].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aY = hm
		goto av
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[25])))
	hp = m.Env.PyObject_Format(m, j, ho)
	a = m.M
	aY = hp
	goto av
ce:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hr = m.G17
	if bw != hr {
		goto cg
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if dU <= 1073741823 {
		goto ch
	}
	t = k
A:
	dX = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	hG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d0 = 25
	d1 = 31
	d2 = 2
	d3 = 7
	B = Fn2550(m, b+64, 4, hG+hH+12, dZ<<(uint(d0)%32)>>(uint(d1)%32)+int32(uint32(dZ)>>(uint(d2)%32))&d3|(dY<<(uint(d0)%32)>>(uint(d1)%32)+int32(uint32(dY)>>(uint(d2)%32))&d3))
	a = m.M
	if B != 0 {
		goto ci
	}
	aA = t
	aB = l
	aC = g
	aD = 60
	aE = q
	goto G
aw:
	if 1073741823 < bx {
		t = a1
		goto A
	}
	dW = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dW
	if dW != 0 {
		t = a1
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = a1
	goto A
cg:
	hs = m.G36
	if bw != hs {
		goto cj
	}
	ht = m.G36
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+44))
	hv = m.T0[hu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	a0 = hv
ax:
	if a0 != 0 {
		goto ck
	}
	ac = k
	ad = l
	ae = g
	af = 60
	ag = q
	goto o
ch:
	dV = dU + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	a1 = k
	bx = dV
	goto aw
cj:
	hw = m.G35
	if bw == hw {
		hx = m.G35
		hy = *(*int32)(unsafe.Add(a, uint32(hx)+44))
		hz = m.T0[hy].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		a0 = hz
		goto ax
	}
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[25])))
	hC = m.Env.PyObject_Format(m, k, hB)
	a = m.M
	a0 = hC
	goto ax
ck:
	hD = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = a0
	bx = hD
	goto aw
ci:
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		goto ay
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto az
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	if d7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d8 <= a2 {
		goto aA
	}
	if a2 <= d8>>1 {
		goto aA
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d9 + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hI+a2<<2))) = B
cm:
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		az = q
		goto y
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		az = q
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	az = q
	goto y
aA:
	hJ = m.Env.PyList_Append(m, c, B)
	a = m.M
	if hJ == -1 {
		ee = B
		goto as
	}
	goto cm
b8:
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	bA = ed
	eD = c
	eE = b
	bB = c
	eF = g
	eG = az
	goto aK
aI:
	ao = 0
	ap = ak
	aq = am
	ar = an
	goto I
}
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, d9, c, ea, a4, a5, bp, a6, eb, ec, T, ax, ed, ee, ef, ay int32
	var bq, d, eg, br, eh, bs, ei, az, ej, ek, el, bt, bu, em, E, bv int32
	var en, bw, eo, bx, ep, eq, aA, by, bz, bA, b, er, es, bB, et, bC int32
	var eu, ev, s, ew, ex, ey, ez, bD, bE, bF, bG, bH, bI, aB, eA, aC int32
	var bJ, eB, eC, eD, bK, eE, bL, eF, eG, ad, bM, bN, eH, eI, bO, eJ int32
	var bP, eK, eL, h, a7, eM, bQ, bR, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, aD, eY, aE, a8, bS, L, eZ, e0, F, bT, bU, bV, aF int32
	var bW, e1, e2, bX, bY, e3, bZ, e4, b0, e5, e6, ae, b1, b2, e7, e8 int32
	var aG, e9, b3, fa, fb, i, a9, fc, b4, b5, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, aH, fo, aI, ba, b6, N, fp, fq, G, b7, b8 int32
	var b9, aJ, ca, fr, fs, cb, cc, ft, cd, fu, fv, af, ce, cf, cg, ag int32
	var ch, fw, fx, aK, ci, fy, fz, fA, aL, cj, fB, fC, fD, ck, fE, cl int32
	var fF, fG, t, cm, cn, co, fH, fI, aM, f, cp, bb, cq, cr, cs, u int32
	var v, ct, fJ, fK, cu, fL, cv, fM, fN, j, bc, fO, cw, cx, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, aN, f0, bd, aO, cy, O, f1 int32
	var f2, H, cz, cA, cB, cC, aP, cD, f3, f4, cE, cF, f5, cG, f6, cH int32
	var f7, f8, w, cI, cJ, cK, f9, ga, be, e, cL, bf, cM, cN, cO, gb int32
	var cP, gc, cQ, gd, ge, x, cR, cS, cT, gf, gg, g, cU, bg, cV, cW int32
	var cX, gh, gi, cY, gj, cZ, gk, gl, k, bh, gm, c0, c1, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, aQ, gz, bi, aR, c2, P, gA, gB int32
	var I, c3, c4, c5, aS, c6, gC, gD, gE, gF, c7, gG, c8, gH, gI, l int32
	var bj, gJ, c9, da, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, aT int32
	var gV, bk, aU, db, Q, gW, gX, J, dc, dd, de, aV, df, gY, gZ, dg int32
	var dh, g0, g1, di, g2, dj, g3, g4, n, bl, g5, dk, dl, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, aW, hh, bm, aX, dm, R, hi, hj int32
	var K, dn, do, dp, aY, dq, hk, hl, dr, ds, dt, du, dv, hm, U, dw int32
	var hn, ho, ar, hp, hq, as, dx, dy, dz, dA, dB, hr, dC, dD, hs, ht int32
	var hu, hv, V, W, X, Y, dE, dF, o, p, q, r, dG, dH, dI, dJ int32
	var dK, aZ, a0, a1, a2, dL, y, z, A, B, C, D, dM, dN, at, au int32
	var dO, dP, dQ, ah, dR, dS, dT, dU, dV, dW, av, ai, aj, ak, al, dX int32
	var bn, am, an, ao, ap, aq, dY, dZ, Z, aa, ab, ac, d0, d1, d2, d3 int32
	var d4, d5, S, a3, d6, d7, d8, aw int32
	var hw int64
	_, _, _ = ef, el, hv
	bo = 0
	d9 = m.G0
	c = d9 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bo
	ea = m.G1
	hw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hw
	if l3 == bo {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto e
	}
	if a4 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az + 98896
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, az+98279, c+16)
	a = m.M
e:
	d8 = m.G1
	Fn2586(m, d8+84240, 58, d8+1061)
	a = m.M
	aw = 0
h:
	m.G0 = c + 80
	return aw
F:
	if E != 0 {
		goto ax
	}
	bv = m.G1
	Fn2586(m, bv+84240, 59, bv+1061)
	a = m.M
	S = 0
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if a3 == 0 {
		aw = S
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		aw = S
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d7
	if d7 != 0 {
		aw = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aw = S
	goto h
ay:
	em = m.Env.PyObject_GetAttr(m, d, br)
	a = m.M
	E = em
	goto F
az:
	if T == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
n:
	eg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[34])))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bs == 0 {
		goto ay
	}
	ei = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, d, br)
	a = m.M
	E = ei
	goto F
D:
	if l2 != 1 {
		goto aw
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ay
	d = ay
	goto n
E:
	a6 = 0
	eb = m.G1
	ec = Fn2696(m, l3, l1+l2<<2, c+72, a6, c+68, l2, a4, eb+85637, a6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ec < a6 {
		goto az
	}
	if l2 != 0 {
		d = T
		goto n
	}
	if T != 0 {
		d = T
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax + 98896
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ax+98279, c+48)
	a = m.M
	goto e
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a5
	goto E
ax:
	en = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[35])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bx == 0 {
		goto aC
	}
	ep = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, E, bw)
	a = m.M
	aA = ep
aD:
	if aA != 0 {
		goto aE
	}
	by = 0
	aZ = 59
	a0 = by
	a1 = E
	a2 = by
o:
	dL = 0
	y = aZ
	z = a0
	A = a1
	B = dL
	C = a2
	D = dL
c:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		av = y
		ai = z
		aj = B
		ak = C
		al = D
		goto j
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN == 0 {
		dR = y
		dS = z
		dT = A
		dU = B
		dV = C
		dW = D
		goto G
	}
	av = y
	ai = z
	aj = B
	ak = C
	al = D
j:
	dX = m.G1
	Fn2586(m, dX+84240, av, dX+1061)
	a = m.M
	bn = 0
	if ai == bn {
		Z = aj
		aa = ak
		ab = al
		ac = bn
		goto p
	}
	am = ai
	an = aj
	ao = ak
	ap = al
	aq = bn
q:
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dY {
		Z = an
		aa = ao
		ab = ap
		ac = aq
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ
	if dZ != 0 {
		Z = an
		aa = ao
		ab = ap
		ac = aq
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Z = an
	aa = ao
	ab = ap
	ac = aq
p:
	if Z == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if ab == 0 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d2 {
		goto s
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d3
	if d3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if aa == 0 {
		S = ac
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d4 {
		S = ac
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5
	if d5 != 0 {
		S = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	S = ac
	goto i
aC:
	eq = m.Env.PyObject_GetAttr(m, E, bw)
	a = m.M
	aA = eq
	goto aD
G:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	av = dR
	ai = dS
	aj = dU
	ak = dV
	al = dW
	goto j
t:
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if dO <= 1073741823 {
		goto aF
	}
	dP = 0
	av = at
	ai = b
	aj = dP
	ak = 0
	al = dP
	goto j
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		at = 59
		au = aA
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(er))) = aA
	es = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[36])))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bC == 0 {
		goto aG
	}
	eu = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	s = eu
aH:
	if s != 0 {
		goto aI
	}
	u = 0
	v = 60
b:
	ct = 0
	o = ct
	p = u
	q = ct
	r = v
a:
	dG = m.G1
	Fn2586(m, dG+84240, r, dG+1061)
	a = m.M
	am = b
	an = o
	ao = p
	ap = q
	aq = 0
	goto q
aG:
	ev = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	s = ev
	goto aH
I:
	aZ = 63
	a0 = b
	a1 = dK
	a2 = 0
	goto o
J:
	aZ = 65
	a0 = b
	a1 = dJ
	a2 = 0
	goto o
K:
	dI = 0
	y = 73
	z = b
	A = dH
	B = f
	C = dI
	D = dI
	goto c
aJ:
	fJ = m.G5
	if f == fJ {
		goto k
	}
	fK = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[43])))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cv == 0 {
		goto aK
	}
	fM = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, f, cu)
	a = m.M
	j = fM
aL:
	if j != 0 {
		goto aM
	}
	o = f
	p = aM
	q = 0
	r = 73
	goto a
aI:
	ew = m.G31
	if s == ew {
		goto L
	}
	ex = m.G30
	if s == ex {
		goto L
	}
	ey = m.G5
	if s != ey {
		goto aN
	}
L:
	ez = m.G31
	bF = base.B2i32(s == ez)
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if bF == 0 {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eA = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[44])))
	if bI <= aB {
		goto O
	}
	if aB <= bI>>1 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB + 1
	eB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eB+aB<<2))) = aC
N:
	eD = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[37])))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bL == 0 {
		goto aQ
	}
	eF = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, d, bK)
	a = m.M
	ad = eF
aR:
	if ad != 0 {
		goto aS
	}
	u = 0
	v = 62
	goto b
aN:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aO
	}
	aZ = 60
	a0 = b
	a1 = s
	a2 = bD
	goto o
O:
	eC = m.Env.PyList_Append(m, b, aC)
	a = m.M
	if eC != -1 {
		goto N
	}
	u = 0
	v = 61
	goto b
aQ:
	eG = m.Env.PyObject_GetAttr(m, d, bK)
	a = m.M
	ad = eG
	goto aR
aS:
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	eH = m.G5
	if ad == eH {
		goto l
	}
	eI = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[37])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bP == 0 {
		goto aT
	}
	eK = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	h = eK
aU:
	if h != 0 {
		goto aV
	}
	u = 0
	v = 63
	goto b
l:
	e3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[38])))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b0 == 0 {
		goto aW
	}
	e5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	ae = e5
aX:
	if ae != 0 {
		goto aY
	}
	u = 0
	v = 64
	goto b
aT:
	eL = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	h = eL
	goto aU
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G17
	if a7 != eM {
		goto aZ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bQ <= 1073741823 {
		goto a0
	}
	L = h
u:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[45])))
	F = m.Env.PyUnicode_Concat(m, e0, L)
	a = m.M
	if F != 0 {
		goto a1
	}
	at = 63
	au = L
	goto t
Q:
	if 1073741823 < a8 {
		L = aE
		goto u
	}
	bS = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		L = aE
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aE
	goto u
aZ:
	eN = m.G36
	if a7 != eN {
		goto a2
	}
	eO = m.G36
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+44))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aD = eQ
R:
	if aD == 0 {
		dK = h
		goto I
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = aD
	a8 = eY
	goto Q
a0:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	aE = h
	a8 = bR
	goto Q
a2:
	eR = m.G35
	if a7 == eR {
		eS = m.G35
		eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
		eU = m.T0[eT].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aD = eU
		goto R
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[46])))
	eX = m.Env.PyObject_Format(m, h, eW)
	a = m.M
	aD = eX
	goto R
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bV <= aF {
		goto T
	}
	if aF <= bV>>1 {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e1+aF<<2))) = F
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto l
T:
	e2 = m.Env.PyList_Append(m, b, F)
	a = m.M
	if e2 == -1 {
		dK = F
		goto I
	}
	goto a4
aW:
	e6 = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	ae = e6
	goto aX
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	e7 = m.G5
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if ae == e7 {
		goto a5
	}
	e9 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[38])))
	if aG == 0 {
		goto a6
	}
	fa = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, b3)
	a = m.M
	i = fa
a7:
	if i != 0 {
		goto a8
	}
	u = 0
	v = 65
	goto b
d:
	fD = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[40])))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cl == 0 {
		goto a9
	}
	fF = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	t = fF
ba:
	cm = 71
	if t != 0 {
		goto bb
	}
	u = 0
	v = cm
	goto b
a5:
	ft = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[37])))
	if aG == 0 {
		goto bc
	}
	fu = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	af = fu
bd:
	if af != 0 {
		goto be
	}
	u = 0
	v = 66
	goto b
a6:
	fb = m.Env.PyObject_GetAttr(m, d, b3)
	a = m.M
	i = fb
	goto a7
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fc = m.G17
	if a9 != fc {
		goto bf
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4 <= 1073741823 {
		goto bg
	}
	N = i
v:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[47])))
	G = m.Env.PyUnicode_Concat(m, fq, N)
	a = m.M
	if G != 0 {
		goto bh
	}
	at = 65
	au = N
	goto t
V:
	if 1073741823 < ba {
		N = aI
		goto v
	}
	b6 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		N = aI
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	N = aI
	goto v
bf:
	fd = m.G36
	if a9 != fd {
		goto bi
	}
	fe = m.G36
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aH = fg
W:
	if aH == 0 {
		dJ = i
		goto J
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = aH
	ba = fo
	goto V
bg:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	aI = i
	ba = b5
	goto V
bi:
	fh = m.G35
	if a9 == fh {
		fi = m.G35
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aH = fk
		goto W
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[46])))
	fn = m.Env.PyObject_Format(m, i, fm)
	a = m.M
	aH = fn
	goto W
bh:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b9 <= aJ {
		goto Y
	}
	if aJ <= b9>>1 {
		goto Y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ca {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ca + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ + 1
	fr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fr+aJ<<2))) = G
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
Y:
	fs = m.Env.PyList_Append(m, b, G)
	a = m.M
	if fs == -1 {
		dJ = G
		goto J
	}
	goto bk
bc:
	fv = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	af = fv
	goto bd
be:
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = base.B2i32(ag < cg) & base.B2i32(cg>>1 < ag)
	fw = m.G5
	if af == fw {
		goto bl
	}
	fx = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[48])))
	if ch == 0 {
		goto bm
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag + 1
	fy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+ag<<2))) = aK
	goto d
bl:
	fA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[39])))
	if ch == 0 {
		goto bo
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fB+ag<<2))) = aL
	goto d
bm:
	fz = m.Env.PyList_Append(m, b, aK)
	a = m.M
	if fz != -1 {
		goto d
	}
	u = 0
	v = 67
	goto b
bo:
	fC = m.Env.PyList_Append(m, b, aL)
	a = m.M
	if fC != -1 {
		goto d
	}
	u = 0
	v = 69
	goto b
a9:
	fG = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	t = fG
	goto ba
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cn + 1
bq:
	co = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	aM = 0
	f = m.Env.PyObject_VectorcallMethod(m, fI, c+72, int32(-2147483646), aM)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto w
	}
	bb = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		cr = bb
		goto br
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto w
	}
	cr = cq
br:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if f != 0 {
		goto aJ
	}
	u = aM
	v = cm
	goto b
g:
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		o = f
		p = V
		q = W
		r = X
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		o = f
		p = V
		q = W
		r = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = f
	p = V
	q = W
	r = X
	goto a
k:
	f5 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[40])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cH == 0 {
		goto bs
	}
	f7 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, cG)
	a = m.M
	w = f7
bt:
	cI = 75
	if w != 0 {
		goto bu
	}
	o = f
	p = aM
	q = 0
	r = cI
	goto a
aK:
	fN = m.Env.PyObject_GetAttr(m, f, cu)
	a = m.M
	j = fN
	goto aL
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fO = m.G17
	if bc != fO {
		goto bv
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if cw <= 1073741823 {
		goto bw
	}
	O = j
x:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[49])))
	H = m.Env.PyUnicode_Concat(m, f2, O)
	a = m.M
	if H != 0 {
		goto bx
	}
	cz = 0
	V = cz
	W = cz
	X = 73
	Y = O
	goto g
aa:
	if 1073741823 < bd {
		O = aO
		goto x
	}
	cy = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		O = aO
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	O = aO
	goto x
bv:
	fP = m.G36
	if bc != fP {
		goto by
	}
	fQ = m.G36
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+44))
	fS = m.T0[fR].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aN = fS
ab:
	if aN == 0 {
		dH = j
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = f0
	aO = aN
	goto aa
bw:
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	bd = cx
	aO = j
	goto aa
by:
	fT = m.G35
	if bc == fT {
		fU = m.G35
		fV = *(*int32)(unsafe.Add(a, uint32(fU)+44))
		fW = m.T0[fV].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aN = fW
		goto ab
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[46])))
	fZ = m.Env.PyObject_Format(m, j, fY)
	a = m.M
	aN = fZ
	goto ab
bx:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cC <= aP {
		goto ad
	}
	if aP <= cC>>1 {
		goto ad
	}
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f3+aP<<2))) = H
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto k
ad:
	f4 = m.Env.PyList_Append(m, b, H)
	a = m.M
	if f4 == -1 {
		dH = H
		goto K
	}
	goto bA
bs:
	f8 = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	w = f8
	goto bt
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bB:
	cK = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	be = 0
	e = m.Env.PyObject_VectorcallMethod(m, ga, c+72, int32(-2147483646), be)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto y
	}
	bf = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		cN = bf
		goto bC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM
bC:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cO
	if cO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if e == 0 {
		o = f
		p = be
		q = 0
		r = cI
		goto a
	}
	gb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[40])))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cQ == 0 {
		goto bD
	}
	gd = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	x = gd
bE:
	cR = 76
	if x == 0 {
		o = f
		p = be
		q = e
		r = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cS + 1
bF:
	cT = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = x
	g = m.Env.PyObject_VectorcallMethod(m, gg, c+72, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto z
	}
	bg = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		cW = bg
		goto bG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV
bG:
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if g != 0 {
		goto bH
	}
	o = f
	p = 0
	q = e
	r = cR
	goto a
bD:
	ge = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	x = ge
	goto bE
bH:
	gh = m.G5
	if e == gh {
		goto ae
	}
	if g != e {
		goto ae
	}
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[43])))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto bI
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, e, cY)
	a = m.M
	k = gk
bJ:
	if k != 0 {
		goto bK
	}
	o = f
	p = g
	q = e
	r = 78
	goto a
f:
	hm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[52])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dw + 1
bL:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[53])))
	ar = m.Env.PyUnicode_Join(m, ho, b)
	a = m.M
	if ar != 0 {
		goto bM
	}
	V = g
	W = e
	X = 85
	Y = U
	goto g
af:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	goto f
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dt {
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = du
	if du != 0 {
		goto f
	}
	dv = I
	goto af
ae:
	gE = m.G5
	if e == gE {
		goto m
	}
	gF = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[43])))
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c8 == 0 {
		goto bN
	}
	gH = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, e, c7)
	a = m.M
	l = gH
bO:
	if l != 0 {
		goto bP
	}
	o = f
	p = g
	q = e
	r = 81
	goto a
bI:
	gl = m.Env.PyObject_GetAttr(m, e, cY)
	a = m.M
	k = gl
	goto bJ
bK:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gm = m.G17
	if bh != gm {
		goto bQ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c0 <= 1073741823 {
		goto bR
	}
	P = k
A:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[54])))
	I = m.Env.PyUnicode_Concat(m, gB, P)
	a = m.M
	if I != 0 {
		goto bS
	}
	V = g
	W = e
	X = 78
	Y = P
	goto g
ah:
	if 1073741823 < bi {
		P = aR
		goto A
	}
	c2 = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		P = aR
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	P = aR
	goto A
bQ:
	gn = m.G36
	if bh != gn {
		goto bT
	}
	gp = m.G36
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aQ = gr
ai:
	if aQ != 0 {
		goto bU
	}
	y = 78
	z = b
	A = k
	B = f
	C = g
	D = e
	goto c
bR:
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	bi = c1
	aR = k
	goto ah
bT:
	gs = m.G35
	if bh == gs {
		gt = m.G35
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aQ = gv
		goto ai
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[46])))
	gy = m.Env.PyObject_Format(m, k, gx)
	a = m.M
	aQ = gy
	goto ai
bU:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = gz
	aR = aQ
	goto ah
bS:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c5 <= aS {
		goto ak
	}
	if aS <= c5>>1 {
		goto ak
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC+aS<<2))) = I
	goto ag
ak:
	gD = m.Env.PyList_Append(m, b, I)
	a = m.M
	if gD != -1 {
		goto ag
	}
	y = 78
	z = b
	A = I
	B = f
	C = g
	D = e
	goto c
m:
	g0 = m.G5
	if g == g0 {
		goto f
	}
	g1 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[43])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dj == 0 {
		goto bW
	}
	g3 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, g, di)
	a = m.M
	n = g3
bX:
	if n != 0 {
		goto bY
	}
	o = f
	p = g
	q = e
	r = 83
	goto a
bN:
	gI = m.Env.PyObject_GetAttr(m, e, c7)
	a = m.M
	l = gI
	goto bO
bP:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gJ = m.G17
	if bj != gJ {
		goto bZ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c9 <= 1073741823 {
		goto b0
	}
	Q = l
B:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[55])))
	J = m.Env.PyUnicode_Concat(m, gX, Q)
	a = m.M
	if J != 0 {
		goto b1
	}
	V = g
	W = e
	X = 81
	Y = Q
	goto g
al:
	if 1073741823 < bk {
		Q = aU
		goto B
	}
	db = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		Q = aU
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	Q = aU
	goto B
bZ:
	gK = m.G36
	if bj != gK {
		goto b2
	}
	gL = m.G36
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+44))
	gN = m.T0[gM].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aT = gN
am:
	if aT != 0 {
		goto b3
	}
	y = 81
	z = b
	A = l
	B = f
	C = g
	D = e
	goto c
b0:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	bk = da
	aU = l
	goto al
b2:
	gO = m.G35
	if bj == gO {
		gP = m.G35
		gQ = *(*int32)(unsafe.Add(a, uint32(gP)+44))
		gR = m.T0[gQ].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		aT = gR
		goto am
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[46])))
	gU = m.Env.PyObject_Format(m, l, gT)
	a = m.M
	aT = gU
	goto am
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = gV
	aU = aT
	goto al
b1:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if de <= aV {
		goto ao
	}
	if aV <= de>>1 {
		goto ao
	}
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = df + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV + 1
	gY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+aV<<2))) = J
b5:
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto m
ao:
	gZ = m.Env.PyList_Append(m, b, J)
	a = m.M
	if gZ != -1 {
		goto b5
	}
	y = 81
	z = b
	A = J
	B = f
	C = g
	D = e
	goto c
bW:
	g4 = m.Env.PyObject_GetAttr(m, g, di)
	a = m.M
	n = g4
	goto bX
bY:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g5 = m.G17
	if bl != g5 {
		goto b6
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if dk <= 1073741823 {
		goto b7
	}
	R = n
C:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[56])))
	K = m.Env.PyUnicode_Concat(m, hj, R)
	a = m.M
	if K != 0 {
		goto b8
	}
	V = g
	W = e
	X = 83
	Y = R
	goto g
ap:
	if 1073741823 < bm {
		R = aX
		goto C
	}
	dm = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		R = aX
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	R = aX
	goto C
b6:
	g6 = m.G36
	if bl != g6 {
		goto b9
	}
	g7 = m.G36
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aW = g9
aq:
	if aW != 0 {
		goto ca
	}
	y = 83
	z = b
	A = n
	B = f
	C = g
	D = e
	goto c
b7:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	bm = dl
	aX = n
	goto ap
b9:
	ha = m.G35
	if bl == ha {
		hb = m.G35
		hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
		hd = m.T0[hc].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aW = hd
		goto aq
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[46])))
	hg = m.Env.PyObject_Format(m, n, hf)
	a = m.M
	aW = hg
	goto aq
ca:
	hh = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = hh
	aX = aW
	goto ap
b8:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dp <= aY {
		goto as
	}
	if aY <= dp>>1 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dq {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dq + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY + 1
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hk+aY<<2))) = K
cc:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds == 0 {
		dv = K
		goto af
	}
	goto f
as:
	hl = m.Env.PyList_Append(m, b, K)
	a = m.M
	if hl != -1 {
		goto cc
	}
	y = 83
	z = b
	A = K
	B = f
	C = g
	D = e
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	as = m.Env.PyObject_VectorcallMethod(m, hq, c+72, int32(-2147483646), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if as == 0 {
		o = f
		p = g
		q = e
		r = 85
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hr = m.G17
	if dB == hr {
		am = b
		an = f
		ao = g
		ap = e
		aq = as
		goto q
	}
	dC = m.G5
	if as == dC {
		am = b
		an = f
		ao = g
		ap = e
		aq = dC
		goto q
	}
	dD = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = dD + 24846
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hs
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dD+24481, c)
	a = m.M
	y = 85
	z = b
	A = as
	B = f
	C = g
	D = e
	goto c
aF:
	dQ = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dQ
	ah = 0
	if dQ != 0 {
		av = at
		ai = b
		aj = ah
		ak = ah
		al = ah
		goto j
	}
	dR = at
	dS = b
	dT = au
	dU = ah
	dV = ah
	dW = ah
	goto G
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ev, b, E, ew, aG, aH, a9, aI, ba, aJ, bb, aK, bc, aL, bd, aM int32
	var be, aN, bf, aO, bg, ex, ey, bh, ez, bi, eA, bj, u, bk, eB, bl int32
	var eC, bm, v, bn, eD, bo, eE, bp, w, bq, eF, br, eG, bs, x, eH int32
	var aP, eI, aQ, eJ, aR, eK, aS, bt, aT, bu, aU, bv, aV, bw, aW, bx int32
	var aX, by, aY, bz, aZ, bA, bB, eL, bC, eM, bD, a0, bE, eN, bF, eO int32
	var bG, a1, bH, eP, bI, eQ, bJ, a2, bK, eR, bL, eS, bM, F, eT, bN int32
	var bO, eU, eV, eW, p, q, j, r, eX, bP, eY, eZ, e0, c, e1, bQ int32
	var e2, e3, e4, e5, bR, bS, s, e6, e7, e8, bT, bU, bV, Z, a3, e9 int32
	var fa, fb, bW, bX, fc, fd, e, bY, bZ, b0, b1, fe, ff, aa, b2, a4 int32
	var b3, b4, b5, b6, b7, fg, b8, fh, b9, fi, fj, fk, fl, ca, fm, cb int32
	var fn, cc, fo, fp, fq, fr, cd, ce, fs, a5, ft, G, cf, cg, fu, fv int32
	var fw, ch, f, fx, fy, fz, fA, ci, cj, ck, cl, fB, ab, fC, cm, fD int32
	var fE, k, fF, cn, fG, co, fH, fI, cp, cq, cr, fJ, cs, fK, fL, l int32
	var fM, ct, fN, cu, fO, fP, cv, cw, cx, cy, cz, fQ, a6, fR, H, cA int32
	var cB, fS, fT, fU, cC, h, fV, cD, fW, cE, fX, fY, g, cF, cG, cH int32
	var fZ, cI, f0, cJ, f1, f2, y, f3, f4, a7, a8, cK, cL, cM, cN, I int32
	var z, cO, cP, ac, cQ, cR, cS, cT, cU, cV, cW, cX, cY, f5, cZ, f6 int32
	var c0, f7, f8, i, f9, c1, ga, c2, gb, gc, A, c3, c4, c5, gd, ge int32
	var ad, c6, c7, c8, c9, da, db, dc, gf, dd, gg, de, gh, gi, n, df int32
	var dg, gj, dh, gk, di, gl, gm, t, gn, dj, gp, dk, gq, gr, B, gs int32
	var gt, ae, dl, dm, dn, do, dp, dq, dr, ds, dt, du, gu, dv, gv, gw int32
	var o, gx, dw, gy, dx, gz, gA, C, dy, dz, gB, gC, gD, af, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, ag, ah, J, ai, aj int32
	var dN, dO, K, L, N, O, dP, dQ, P, Q, R, ak, al, am, dR, dS int32
	var S, T, U, V, dT, dU, W, X, dV, dW, d, dX, D, an, dY, dZ int32
	var ao, d0, d1, ap, d2, d3, aq, d4, d5, ar, d6, d7, as, d8, d9, at int32
	var ea, eb, au, ec, ed, av, aw, gE, gF, gG, ax, ee, ef, ay, eg, eh int32
	var az, ei, ej, aA, ek, el, aB, em, en, aC, eo, ep, aD, eq, er, aE int32
	var es, et, eu, Y int32
	var aF, gH, gI, gJ, gK int64
	_, _, _ = eT, eW, gG
	ev = m.G0
	b = ev - 144
	m.G0 = b
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	E = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ew
	gH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	if l3 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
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
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24710
	eT = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aw
	}
	bN = F + 5792
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	if l2 < 4 {
		goto ay
	}
	bO = 8
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, F+98279, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay == 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto i
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == 0 {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ei {
		goto j
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ej
	if ej != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	if el != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aB == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto m
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep
	if ep != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto n
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE == 0 {
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	eu = m.G1
	Fn3792(m, eu+78764, 944, eu+969)
	a = m.M
	Y = 0
e:
	m.G0 = b + 144
	return Y
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax == 0 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto d
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 24710
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aw+98279, b+32)
	a = m.M
	goto h
b:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[63])))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if bQ == 0 {
		goto aA
	}
	e2 = m.G5
	e3 = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, e2)
	a = m.M
	bR = e3
aB:
	bS = 0
	if bS <= bR {
		goto aC
	}
	d = 946
a:
	dX = m.G1
	Fn3792(m, dX+78764, d, dX+969)
	a = m.M
	D = bS
K:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto q
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if as == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		Y = D
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ec {
		Y = D
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ed
	if ed != 0 {
		Y = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Y = D
	goto e
B:
	switch l2 + -4 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto aD
	default:
		goto av
	}
C:
	ex = m.G1
	ey = Fn3958(m, l3, l1+l2<<2, b+64, b+112, l2, aG, ex+81865)
	a = m.M
	if ey < 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		u = bh
		goto aE
	}
	ez = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bi {
		goto aF
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bi + 1
aF:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	u = bj
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk != 0 {
		v = bk
		goto aG
	}
	eB = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bl {
		goto aH
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bl + 1
aH:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	v = bm
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn != 0 {
		w = bn
		goto aI
	}
	eD = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bo {
		goto aJ
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bo + 1
aJ:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	w = bp
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq != 0 {
		x = bq
		goto aK
	}
	eF = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < br {
		goto aL
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = br + 1
aL:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	x = bs
aK:
	if 3 < uint32(l2) {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if eH != 0 {
		goto aM
	}
	av = l2
	goto f
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	goto C
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	goto D
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	goto E
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	goto F
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	goto G
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	goto H
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	goto I
au:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	goto J
aM:
	aP = l2 + 1
	if aP == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b+112+aP<<2)))
	if eI == 0 {
		av = aP
		goto f
	}
	aQ = l2 + 2
	if aQ == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+112+aQ<<2)))
	if eJ == 0 {
		av = aQ
		goto f
	}
	aR = l2 + 3
	if aR == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+112+aR<<2)))
	if eK == 0 {
		av = aR
		goto f
	}
	p = v
	q = w
	j = u
	r = x
	goto b
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bB != 0 {
		a0 = bB
		goto aZ
	}
	eL = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bC {
		goto a0
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bC + 1
a0:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	a0 = bD
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bE != 0 {
		a1 = bE
		goto a1
	}
	eN = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bF {
		goto a2
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bF + 1
a2:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	a1 = bG
a1:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bH != 0 {
		a2 = bH
		goto a3
	}
	eP = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bI {
		goto a4
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bI + 1
a4:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bJ
	a2 = bJ
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK != 0 {
		p = a1
		q = a2
		j = a0
		r = bK
		goto b
	}
	eR = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bL {
		goto a5
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bL + 1
a5:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	p = a1
	q = a2
	j = a0
	r = bM
	goto b
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto L
N:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto N
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto O
aw:
	bN = F + 6863
	goto ax
ay:
	bO = 4
	goto az
aA:
	e4 = m.G5
	e5 = m.Env.PyObject_SetAttr(m, c, bP, e4)
	a = m.M
	bR = e5
	goto aB
aC:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		e6 = m.G1
		e7 = m.G6
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
		m.Env.PyErr_SetString(m, e8, e6+46286)
		a = m.M
		d = 947
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bU = b + 68
	bV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[64])))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[65])))
	if a3 != e9 {
		goto bb
	}
	bW = 24
bc:
	bX = *(*int32)(unsafe.Add(a, uint32(Z+bW)))
	if bX == 0 {
		goto P
	}
	fc = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, bU, -2147483646, 0)
	a = m.M
	e = fc
bd:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	b0 = 947
	if e == 0 {
		d = b0
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aa = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483641), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto w
	}
	a4 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b4 = a4
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3
bf:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aa == 0 {
		d = b0
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	fg = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[67])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fh)+76))
	if b9 == 0 {
		goto bg
	}
	fi = m.G30
	fj = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, fi)
	a = m.M
	ca = fj
bh:
	if 0 <= ca {
		goto bi
	}
	d = 948
	goto a
P:
	fd = m.Env.PyObject_VectorcallDict(m, Z, bU, int32(-2147483646), int32(0))
	a = m.M
	e = fd
	goto bd
bb:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+85)))
	if fa&8 == 0 {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	bW = fb
	goto bc
bg:
	fk = m.G30
	fl = m.Env.PyObject_SetAttr(m, c, b8, fk)
	a = m.M
	ca = fl
	goto bh
bi:
	fm = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[68])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if cc == 0 {
		goto bj
	}
	fo = m.G5
	fp = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, fo)
	a = m.M
	cd = fp
bk:
	if 0 <= cd {
		goto bl
	}
	d = 949
	goto a
bj:
	fq = m.G5
	fr = m.Env.PyObject_SetAttr(m, c, cb, fq)
	a = m.M
	cd = fr
	goto bk
bl:
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[69])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[70])))
	ft = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, fs, a5, ft)
	a = m.M
	if G == 0 {
		goto bm
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		f = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cf + 1
	f = G
S:
	fx = m.G31
	if f == fx {
		goto T
	}
	fy = m.G30
	if f == fy {
		goto T
	}
	fz = m.G5
	if f != fz {
		goto bn
	}
T:
	fA = m.G31
	cj = base.B2i32(f == fA)
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cj == 0 {
		goto bp
	}
	fC = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[71])))
	if ab == 0 {
		goto bq
	}
	fD = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	k = fD
br:
	if k != 0 {
		goto bs
	}
	d = 951
	goto a
bm:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto V
	}
	fu = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cg, fv)
	a = m.M
	if fw != 0 {
		goto bt
	}
	d = 950
	goto a
V:
	ch = Fn3813(m, a5)
	a = m.M
	if ch != 0 {
		f = ch
		goto S
	}
	d = 950
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
x:
	dV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dV {
		d = W
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dW
	if dW != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = W
	goto a
bn:
	ci = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ci {
		cj = ci
		goto bo
	}
	W = 950
	X = f
	goto x
c:
	cz = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[69])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[72])))
	fR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, a6, fR)
	a = m.M
	if H == 0 {
		goto bu
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		h = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA + 1
	h = H
W:
	fV = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[73])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cE == 0 {
		goto bv
	}
	fX = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	g = fX
bw:
	if g != 0 {
		goto bx
	}
	cF = 0
	dJ = 957
	dK = h
	dL = cF
	dM = cF
by:
	ag = 0
	ah = dJ
	J = dK
	ai = dL
	aj = dM
X:
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if ai == 0 {
		P = ag
		Q = ah
		R = aj
		goto y
	}
	K = ag
	L = ah
	N = ai
	O = aj
Z:
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		P = K
		Q = L
		R = O
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		P = K
		Q = L
		R = O
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	P = K
	Q = L
	R = O
y:
	if R == 0 {
		S = P
		T = Q
		goto z
	}
	ak = P
	al = Q
	am = R
bz:
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		S = ak
		T = al
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		S = ak
		T = al
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = ak
	T = al
z:
	if S == 0 {
		d = T
		goto a
	}
	U = S
	V = T
aa:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		d = V
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto a
ab:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto c
bp:
	fJ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[74])))
	if ab == 0 {
		goto bA
	}
	fK = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	l = fK
bB:
	if l != 0 {
		goto bC
	}
	d = 953
	goto a
bq:
	fE = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	k = fE
	goto br
bs:
	fF = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[75])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if co == 0 {
		goto bD
	}
	fH = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, c, cn, k)
	a = m.M
	cp = fH
bE:
	if 0 <= cp {
		goto bF
	}
	W = 951
	X = k
	goto x
bD:
	fI = m.Env.PyObject_SetAttr(m, c, cn, k)
	a = m.M
	cp = fI
	goto bE
bF:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		cy = k
		goto ab
	}
	goto c
bA:
	fL = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	l = fL
	goto bB
bC:
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[75])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cu == 0 {
		goto bG
	}
	fO = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, l)
	a = m.M
	cv = fO
bH:
	if 0 <= cv {
		goto bI
	}
	W = 953
	X = l
	goto x
bG:
	fP = m.Env.PyObject_SetAttr(m, c, ct, l)
	a = m.M
	cv = fP
	goto bH
bI:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto c
	}
	cy = l
	goto ab
bu:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ac
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cB, fT)
	a = m.M
	if fU != 0 {
		goto bJ
	}
	d = 957
	goto a
ac:
	cC = Fn3813(m, a6)
	a = m.M
	if cC != 0 {
		h = cC
		goto W
	}
	d = 957
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bv:
	fY = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	g = fY
	goto bw
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[76])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cJ == 0 {
		goto bK
	}
	f1 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	y = f1
bL:
	if y != 0 {
		goto bM
	}
	U = g
	V = 957
	goto aa
bK:
	f2 = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	y = f2
	goto bL
bM:
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f4 = m.G43
	if f3 == f4 {
		goto bN
	}
	I = g
	z = 0
	cO = b + 68
	cP = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ac = Fn3797(m, I, cO, cP)
	a = m.M
	if z == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if ac != 0 {
		goto bP
	}
	d = 957
	goto a
bN:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cK {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cK + 1
bQ:
	cL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cL {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cL + 1
bR:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	I = a7
	z = a8
	cO = b + 64
	cP = 2
	goto bO
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
bS:
	f5 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[77])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if c0 == 0 {
		goto bT
	}
	f7 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	i = f7
bU:
	if i != 0 {
		goto bV
	}
	U = c
	V = 959
	goto aa
bT:
	f8 = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	i = f8
	goto bU
bV:
	f9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[78])))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if c2 == 0 {
		goto bW
	}
	gb = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, i, c1)
	a = m.M
	A = gb
bX:
	if A != 0 {
		goto bY
	}
	c3 = 0
	ag = c
	ah = 959
	J = i
	ai = c3
	aj = c3
	goto X
bW:
	gc = m.Env.PyObject_GetAttr(m, i, c1)
	a = m.M
	A = gc
	goto bX
bY:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[79])))
	ad = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483645), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	if ad == 0 {
		d = 959
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bZ:
	gf = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[80])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if de == 0 {
		goto b0
	}
	gh = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	n = gh
b1:
	df = 0
	dg = 961
	if n != 0 {
		goto b2
	}
	K = 0
	L = dg
	N = c
	O = df
	goto Z
b0:
	gi = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	n = gi
	goto b1
b2:
	gj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[81])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if di == 0 {
		goto b3
	}
	gl = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	t = gl
b4:
	if t != 0 {
		goto b5
	}
	K = n
	L = dg
	N = c
	O = df
	goto Z
b3:
	gm = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	t = gm
	goto b4
b5:
	gn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[82])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dk == 0 {
		goto b6
	}
	gq = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	B = gq
b7:
	if B != 0 {
		goto b8
	}
	ag = n
	ah = 961
	J = t
	ai = c
	aj = 0
	goto X
b6:
	gr = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	B = gr
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, gt, b+64, int32(-2147483644), int32(0))
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	if ae == 0 {
		d = 961
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	gu = m.G5
	if j == gu {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
b9:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[83])))
	o = Fn3796(m, gw)
	a = m.M
	if o != 0 {
		goto ca
	}
	ak = 0
	al = 964
	am = c
	goto bz
g:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		D = dG
		goto K
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	D = dI
	goto K
ca:
	gx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[84])))
	gy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dx == 0 {
		goto cb
	}
	gz = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, o, dw)
	a = m.M
	C = gz
cc:
	if C != 0 {
		goto cd
	}
	dJ = 964
	dK = o
	dL = 0
	dM = c
	goto by
cb:
	gA = m.Env.PyObject_GetAttr(m, o, dw)
	a = m.M
	C = gA
	goto cc
cd:
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, gD, b+64, int32(-2147483644), int32(0))
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	if af == 0 {
		d = 964
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto g
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, gn, b, cu, aW, cv, bH, cw, bI, cx, bJ, cy, bK, gp, gq, bL int32
	var cz, bM, cA, bN, cB, aX, gr, gs, gt, bO, gu, gv, cC, cD, bP, bQ int32
	var gw, bR, bS, J, K, gx, gy, gz, gA, cE, cF, cG, gB, d, gC, bT int32
	var gD, ak, cH, cI, gE, gF, gG, cJ, j, gH, cK, gI, cL, gJ, gK, k int32
	var L, cM, cN, gL, gM, bU, bV, cO, cP, cQ, cR, al, cS, N, cT, bW int32
	var y, cU, cV, cW, cX, gN, cY, gO, cZ, gP, gQ, c0, c1, c2, c3, gR int32
	var c4, gS, c5, gT, gU, gV, gW, c6, aY, c7, gX, bX, gY, am, c8, c9 int32
	var gZ, g0, g1, da, l, g2, db, g3, dc, g4, g5, n, z, dd, de, g6 int32
	var g7, bY, bZ, df, dg, dh, di, an, dj, O, dk, b0, c, dl, dm, dn int32
	var do, aZ, dp, g8, b1, g9, ao, dq, dr, ha, hb, hc, ds, o, hd, he int32
	var b2, b3, dt, du, dv, dw, ap, dx, P, dy, b4, A, dz, dA, dB, dC int32
	var hf, dD, hg, dE, hh, hi, dF, dG, dH, dI, dJ, e, a0, dK, Q, b5 int32
	var b6, b7, b8, dL, s, dM, dN, dO, B, b9, aq, ca, dP, dQ, dR, hj int32
	var cb, hk, ar, dS, dT, hl, hm, hn, dU, p, ho, hp, cc, cd, dV, dW int32
	var dX, dY, R, dZ, C, d0, hq, D, d1, S, d2, d3, d4, d5, d6, d7 int32
	var d8, hr, d9, ea, eb, ec, ce, hs, as, ht, ed, cf, cg, ee, ef, eg int32
	var eh, ei, ej, ek, g, ch, el, f, ci, at, cj, em, en, eo, hu, ep int32
	var hv, eq, hw, hx, T, er, a1, hy, hz, a2, es, et, eu, ev, a3, ew int32
	var ex, ey, hA, ck, hB, au, ez, eA, hC, hD, hE, eB, q, hF, eC, hG int32
	var eD, hH, hI, i, cl, cm, eE, eF, hJ, eG, hK, eH, hL, hM, U, hN int32
	var hO, cn, co, eI, eJ, eK, eL, V, av, eM, eN, eO, a4, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, h, hP, eZ, e0, e1, e2, e3, hQ, hR int32
	var e4, hS, e5, hT, e6, hU, hV, W, e7, hW, hX, E, e8, e9, fa, fb int32
	var hY, fc, hZ, fd, h0, h1, fe, ff, fg, fh, h2, fi, h3, fj, h4, h5 int32
	var fk, fl, fm, F, h6, fn, h7, fo, h8, h9, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, aw, ax, ay, az, aA, aB, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, G, fO, fP, a5, a6, a7, a8, a9, ba, bb, bc, bd, fQ, fR int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, fS, fT, aL, aM, aN, aO, aP, aQ, aR, aS, bn, bo, bp, bq int32
	var br, bs, bt, bu, fU, fV, H, I, bv, bw, bx, by, bz, fW, fX, fY int32
	var fZ, cp, f0, f1, cq, cr, cs, f2, t, u, v, w, x, f3, ag, r int32
	var ah, ai, aj, f4, f5, f6, f7, f8, f9, bA, ga, gb, bB, gc, gd, bC int32
	var ge, gf, aT, bD, ia, ib, ic, bE, gg, gh, bF, gi, gj, bG, gk, gl int32
	var gm, aU, aV int32
	var id, ie int64
	_, _ = gt, ic
	ct = 0
	gn = m.G0
	b = gn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cu = m.G1
	id = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ie
	if l3 == ct {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto d
	}
	if aW == 0 {
		goto H
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aD
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 24710
	gr = m.G10
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aX+98279, b)
	a = m.M
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == 0 {
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gi {
		goto j
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gj
	if gj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
j:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG == 0 {
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gk {
		goto k
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gl
	if gl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
k:
	gm = m.G1
	Fn4709(m, gm+79692, 574, gm+1425)
	a = m.M
	aU = 0
	aV = b
f:
	m.G0 = aV + 96
	return aU
d:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gg {
		goto e
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gh
	if gh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD + 24710
	ia = m.G10
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, bD+98279, b+32)
	a = m.M
	goto d
aG:
	aT = K + 2
	goto b
aH:
	aT = K + 3
	goto b
aI:
	aT = l2 + bQ
	goto b
g:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[87])))
	bT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[88])))
	gD = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bT, gD)
	a = m.M
	if ak == 0 {
		goto aJ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		j = ak
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH + 1
	j = ak
K:
	gH = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[89])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cL == 0 {
		goto aK
	}
	gJ = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, j, cK)
	a = m.M
	k = gJ
aL:
	if k != 0 {
		goto aM
	}
	L = 0
	be = L
	bf = L
	bg = b
	bh = j
	bi = L
	bj = L
	bk = 575
	bl = L
	bm = L
aN:
	fS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fS {
		aL = be
		aM = bf
		aN = bg
		aO = bi
		aP = bj
		aQ = bk
		aR = bl
		aS = bm
		goto l
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fT
	if fT != 0 {
		aL = be
		aM = bf
		aN = bg
		aO = bi
		aP = bj
		aQ = bk
		aR = bl
		aS = bm
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aL = be
	aM = bf
	aN = bg
	aO = bi
	aP = bj
	aQ = bk
	aR = bl
	aS = bm
l:
	if aS == 0 {
		H = aL
		I = aM
		bv = aN
		bw = aO
		bx = aP
		by = aQ
		bz = aR
		goto m
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	bu = aS
aO:
	fU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fU {
		H = bn
		I = bo
		bv = bp
		bw = bq
		bx = br
		by = bs
		bz = bt
		goto m
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fV
	if fV != 0 {
		H = bn
		I = bo
		bv = bp
		bw = bq
		bx = br
		by = bs
		bz = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	H = bn
	I = bo
	bv = bp
	bw = bq
	bx = br
	by = bs
	bz = bt
m:
	if H == 0 {
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto n
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	t = bv
	u = bw
	v = by
	w = bz
	x = bx
a:
	f3 = m.G1
	Fn4709(m, f3+79692, v, f3+1425)
	a = m.M
	ag = 0
	r = t
	ah = u
	ai = w
	aj = x
L:
	if ai == 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f6 {
		goto q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f7
	if f7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ah == 0 {
		goto r
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f8 {
		goto r
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f9
	if f9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if bA == 0 {
		goto s
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ga {
		goto s
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb
	if gb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if bB == 0 {
		goto t
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gc {
		goto t
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gd
	if gd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
t:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if bC == 0 {
		aU = ag
		aV = r
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ge {
		aU = ag
		aV = r
		goto f
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gf
	if gf != 0 {
		aU = ag
		aV = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aU = ag
	aV = r
	goto f
M:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bS = l2
		goto aP
	}
	bP = b + 80 + l2<<2
	bQ = 0
aQ:
	gw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if gw == 0 {
		goto aI
	}
	bR = bQ + 1
	if cD^bR != 3 {
		bP = bP + 4
		bQ = bR
		goto aQ
	}
	bS = l2 + bR
aP:
	if uint32(l2) < 3 {
		goto g
	}
	J = b + 80 + bS<<2
	K = bS
aR:
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if gx == 0 {
		aT = K
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if gy != 0 {
		goto aS
	}
	aT = K + 1
	goto b
aD:
	bO = 0
	gu = m.G1
	gv = Fn4877(m, l3, cv, b+64, bO, b+80, l2, aW, gu+81865, bO)
	a = m.M
	if gv < bO {
		goto d
	}
	goto M
H:
	if l2 != 3 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cz + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cA + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cB + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	goto g
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cy {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cy + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = 0
	gp = m.G1
	gq = Fn4877(m, l3, cv, b+64, bK, b+80, l2, aW, gp+81865, bK)
	a = m.M
	if gq < bK {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto M
J:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cx + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	goto I
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	goto J
aS:
	gz = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if gz == 0 {
		goto aG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if gA == 0 {
		goto aH
	}
	cE = K + 4
	if cE != 3 {
		J = J + 16
		K = cE
		goto aR
	}
	goto g
u:
	f2 = 0
	t = b
	u = cr
	v = cs
	w = f2
	x = f2
	goto a
v:
	cr = 0
	cs = 575
	goto u
aJ:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto aZ
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cI, gF)
	a = m.M
	if gG == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cJ = Fn4712(m, bT)
	a = m.M
	if cJ == 0 {
		goto v
	}
	j = cJ
	goto K
aK:
	gK = m.Env.PyObject_GetAttr(m, j, cK)
	a = m.M
	k = gK
	goto aL
w:
	cr = cq
	cs = 578
	goto u
N:
	t = b
	u = f0
	v = f1
	w = c
	x = 0
	goto a
x:
	f0 = cp
	f1 = 579
	goto N
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	gL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gM = m.G43
	if gL == gM {
		goto a0
	}
	al = k
	cS = b + 68
	N = 0
	cT = -2147483648
a1:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	y = Fn4697(m, al, cS, cT, bW)
	a = m.M
	if N == bW {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto P
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	if y == 0 {
		goto v
	}
	gN = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[90])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if cZ == 0 {
		goto a2
	}
	gP = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, d, cY, y)
	a = m.M
	c0 = gP
a3:
	c1 = 0
	if c1 <= c0 {
		goto a4
	}
	b5 = 0
	b6 = 575
	b7 = c1
	b8 = y
Q:
	dL = 0
	aw = dL
	ax = dL
	ay = b5
	az = b6
	aA = b7
	aB = b8
h:
	fy = 0
	fz = aw
	fA = ax
	fB = ay
	fC = az
	fD = aA
	fE = aB
a5:
	fF = fy
	fG = 0
	fH = fz
	fI = fA
	fJ = fB
	fK = fC
	fL = fD
	fM = fE
a6:
	fN = 0
	X = fF
	Y = fN
	Z = fG
	aa = fH
	ab = fI
	ac = fJ
	ad = fK
	ae = fL
	af = fN
	G = fM
i:
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto R
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if Y == 0 {
		aC = X
		aD = Z
		aE = b
		aF = aa
		aG = ab
		aH = ac
		aI = ad
		aJ = ae
		aK = af
		goto z
	}
	a5 = X
	a6 = Y
	a7 = Z
	a8 = aa
	a9 = ab
	ba = ac
	bb = ad
	bc = ae
	bd = af
a7:
	fQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fQ {
		aC = a5
		aD = a7
		aE = b
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		aJ = bc
		aK = bd
		goto z
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fR
	if fR != 0 {
		aC = a5
		aD = a7
		aE = b
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		aJ = bc
		aK = bd
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aC = a5
	aD = a7
	aE = b
	aF = a8
	aG = a9
	aH = ba
	aI = bb
	aJ = bc
	aK = bd
z:
	if aF == 0 {
		aL = aC
		aM = aD
		aN = aE
		aO = aG
		aP = aH
		aQ = aI
		aR = aJ
		aS = aK
		goto l
	}
	be = aC
	bf = aD
	bg = aE
	bh = aF
	bi = aG
	bj = aH
	bk = aI
	bl = aJ
	bm = aK
	goto aN
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cO + 1
a8:
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		goto S
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	al = bU
	cS = b + 64
	N = bV
	cT = 1
	goto a1
a2:
	gQ = m.Env.PyObject_SetAttr(m, d, cY, y)
	a = m.M
	c0 = gQ
	goto a3
ba:
	s = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if s != 0 {
		goto bb
	}
	aw = Q
	ax = 0
	ay = dK
	az = a0
	aA = c
	aB = e
	goto h
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	gR = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[91])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if c5 == 0 {
		goto bc
	}
	gT = m.G5
	gU = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, d, c4, gT)
	a = m.M
	c6 = gU
bd:
	aY = 0
	if aY <= c6 {
		goto be
	}
	cr = aY
	cs = 576
	goto u
bc:
	gV = m.G5
	gW = m.Env.PyObject_SetAttr(m, d, c4, gV)
	a = m.M
	c6 = gW
	goto bd
be:
	c7 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[87])))
	bX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[92])))
	gY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bX, gY)
	a = m.M
	if am == 0 {
		goto bf
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		l = am
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c8 + 1
	l = am
U:
	g2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[93])))
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dc == 0 {
		goto bg
	}
	g4 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, l, db)
	a = m.M
	n = g4
bh:
	if n != 0 {
		goto bi
	}
	z = 0
	a5 = z
	a6 = l
	a7 = z
	a8 = z
	a9 = z
	ba = z
	bb = 578
	bc = z
	bd = z
	goto a7
bf:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bj
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, c9, g0)
	a = m.M
	if g1 == 0 {
		cq = aY
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	da = Fn4712(m, bX)
	a = m.M
	if da == 0 {
		cq = aY
		goto w
	}
	l = da
	goto U
bg:
	g5 = m.Env.PyObject_GetAttr(m, l, db)
	a = m.M
	n = g5
	goto bh
bi:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g7 = m.G43
	if g6 == g7 {
		goto bk
	}
	an = n
	dj = b + 68
	O = 0
	dk = -2147483648
bl:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn4697(m, an, dj, dk, b0)
	a = m.M
	if O == b0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dn {
		goto W
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = do
	if do != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	aZ = 0
	if c == aZ {
		cq = aZ
		goto w
	}
	dp = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[87])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[94])))
	g9 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g8, b1, g9)
	a = m.M
	if ao == 0 {
		goto bm
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		o = ao
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
	o = ao
X:
	hd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	he = m.G43
	if hd == he {
		goto bn
	}
	ap = o
	dx = b + 68
	P = 0
	dy = -2147483648
bo:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	A = Fn4697(m, ap, dx, dy, b4)
	a = m.M
	if P == b4 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto Y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	if A != 0 {
		goto bp
	}
	cp = 0
	goto x
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dg + 1
br:
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		goto Z
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = di
	if di != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	an = bY
	dj = b + 64
	O = bZ
	dk = 1
	goto bl
bm:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bs
	}
	ha = m.G11
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, dr, hb)
	a = m.M
	if hc == 0 {
		cp = aZ
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ds = Fn4712(m, b1)
	a = m.M
	if ds == 0 {
		cp = aZ
		goto x
	}
	o = ds
	goto X
bn:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dt {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dt + 1
bt:
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < du {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = du + 1
bu:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto aa
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	ap = b2
	dx = b + 64
	P = b3
	dy = 1
	goto bo
bp:
	hf = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[95])))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hg)+76))
	if dE == 0 {
		goto bv
	}
	hh = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, d, dD, A)
	a = m.M
	dF = hh
bw:
	dG = 0
	if dG <= dF {
		goto bx
	}
	b5 = dG
	b6 = 579
	b7 = c
	b8 = A
	goto Q
bv:
	hi = m.Env.PyObject_SetAttr(m, d, dD, A)
	a = m.M
	dF = hi
	goto bw
bx:
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	dJ = 0
	e = m.Env.PySet_New(m, dJ)
	a = m.M
	if e == 0 {
		f0 = dJ
		f1 = 580
		goto N
	}
	a0 = 580
	dK = 0
	Q = m.Env.PySet_New(m, gB)
	a = m.M
	if Q != 0 {
		goto ba
	}
	b5 = dK
	b6 = a0
	b7 = c
	b8 = e
	goto Q
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto ac
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	dO = m.Env.PyIter_Next(m, s)
	a = m.M
	if dO == 0 {
		goto by
	}
	b9 = dO
	ca = 0
	B = b9
	aq = ca
bz:
	if aq == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	dR = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[87])))
	cb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[96])))
	hk = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hj, cb, hk)
	a = m.M
	if ar == 0 {
		goto bA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		p = ar
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS + 1
	p = ar
ad:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hp = m.G43
	if ho == hp {
		goto bB
	}
	R = p
	dZ = -2147483647
	C = 0
	d0 = b + 68
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	hq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[97])))
	if D == 0 {
		cf = R
		cg = C
		goto ae
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d1 + 1
bD:
	S = m.Env.PyObject_Vectorcall(m, R, d0, dZ, D)
	a = m.M
	if C == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto af
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto ag
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	if S != 0 {
		goto bE
	}
	d8 = 0
	cf = d8
	cg = d8
ae:
	ee = cf
	ef = 0
	eg = cg
bF:
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if eh <= 1073741823 {
		goto bG
	}
ah:
	fx = 0
	X = ee
	Y = ef
	Z = fx
	aa = eg
	ab = fx
	ac = 0
	ad = a0
	ae = c
	af = s
	G = e
	goto i
bG:
	fw = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto ah
ai:
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	Fn4672(m, ei)
	a = m.M
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto bH
	}
	t = b
	u = 0
	v = 581
	w = c
	x = e
	goto a
E:
	ed = 0
	cf = ed
	cg = ed
	goto ae
bI:
	ht = Fn4941(m)
	a = m.M
	if ht == 0 {
		ei = B
		goto ai
	}
	goto E
by:
	ce = 0
	hs = Fn4941(m)
	a = m.M
	if hs == ce {
		ei = ce
		goto ai
	}
	as = 0
	X = as
	Y = as
	Z = as
	aa = as
	ab = ce
	ac = as
	ad = a0
	ae = c
	af = s
	G = e
	goto i
bA:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bJ
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, dT, hm)
	a = m.M
	if hn == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dU = Fn4712(m, cb)
	a = m.M
	if dU == 0 {
		goto E
	}
	p = dU
	goto ad
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dV {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dV + 1
bK:
	dW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dW {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dW + 1
bL:
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	R = cc
	dZ = 2
	C = cd
	d0 = b + 64
	goto bC
bE:
	hr = m.Env.PySet_Add(m, e, S)
	a = m.M
	if hr != 0 {
		d9 = 0
		ee = d9
		ef = S
		eg = d9
		goto bF
	}
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	ec = m.Env.PyIter_Next(m, s)
	a = m.M
	if ec == 0 {
		goto bI
	}
	b9 = ec
	ca = B
	B = b9
	aq = ca
	goto bz
bH:
	ch = 0
	el = m.Env.PyIter_Next(m, g)
	a = m.M
	if el == ch {
		h = ch
		goto am
	}
	ci = el
	cj = 0
	f = ci
	at = cj
bM:
	if at == 0 {
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eo + 1
bN:
	hu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[98])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if eq == 0 {
		goto bO
	}
	hw = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, d, ep)
	a = m.M
	T = hw
bP:
	er = 582
	if T != 0 {
		goto bQ
	}
	a1 = 0
	X = a1
	Y = f
	Z = a1
	aa = a1
	ab = f
	ac = e
	ad = er
	ae = c
	af = a1
	G = g
	goto i
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto an
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	hQ = m.G5
	if cG == hQ {
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hR == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
bS:
	hS = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[99])))
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if e6 == 0 {
		goto bT
	}
	hU = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, d, e5)
	a = m.M
	W = hU
bU:
	if W != 0 {
		goto bV
	}
	e7 = 0
	bn = e7
	bo = e7
	bp = b
	bq = h
	br = e
	bs = 586
	bt = c
	bu = c
	goto aO
ao:
	aw = eZ
	ax = e0
	ay = e
	az = e1
	aA = c
	aB = g
	goto h
am:
	hP = Fn4941(m)
	a = m.M
	if hP == 0 {
		goto bR
	}
	eZ = ch
	e0 = h
	e1 = 581
	goto ao
ap:
	fy = a3
	fz = 0
	fA = f
	fB = e
	fC = eY
	fD = c
	fE = g
	goto a5
bW:
	eY = 583
	goto ap
bO:
	hx = m.Env.PyObject_GetAttr(m, d, ep)
	a = m.M
	T = hx
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	a2 = m.Env.PyObject_VectorcallMethod(m, hz, b+64, int32(-2147483646), int32(0))
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	a3 = 0
	if a2 == a3 {
		eY = er
		goto ap
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ew {
		goto as
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ex
	if ex != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
as:
	ey = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[87])))
	ck = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[101])))
	hB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hA, ck, hB)
	a = m.M
	if au == 0 {
		goto bX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ez {
		q = au
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ez + 1
	q = au
at:
	hF = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[102])))
	hG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if eD == 0 {
		goto bY
	}
	hH = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, q, eC)
	a = m.M
	i = hH
bZ:
	cl = 583
	if i != 0 {
		goto b0
	}
	cm = 0
	X = a3
	Y = q
	Z = cm
	aa = cm
	ab = f
	ac = e
	ad = cl
	ae = c
	af = cm
	G = g
	goto i
au:
	goto bW
bX:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto b1
	}
	hC = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, eA, hD)
	a = m.M
	if hE == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eB = Fn4712(m, ck)
	a = m.M
	if eB == 0 {
		goto au
	}
	q = eB
	goto at
bY:
	hI = m.Env.PyObject_GetAttr(m, q, eC)
	a = m.M
	i = hI
	goto bZ
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto av
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	hJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[95])))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if eH == 0 {
		goto b2
	}
	hL = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, d, eG)
	a = m.M
	U = hL
b3:
	if U != 0 {
		goto b4
	}
	fF = a3
	fG = i
	fH = 0
	fI = f
	fJ = e
	fK = cl
	fL = c
	fM = g
	goto a6
b2:
	hM = m.Env.PyObject_GetAttr(m, d, eG)
	a = m.M
	U = hM
	goto b3
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hO = m.G43
	if hN == hO {
		goto b5
	}
	V = 0
	av = i
	eM = -2147483646
	eN = b + 68
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	eO = 0
	a4 = Fn4697(m, av, eN, eM, eO)
	a = m.M
	if V == eO {
		goto G
	}
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto G
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto aw
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto ax
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if a4 != 0 {
		goto b7
	}
	eZ = 0
	e0 = f
	e1 = cl
	goto ao
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eI + 1
b8:
	eJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eJ + 1
b9:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		goto ay
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	V = co
	av = cn
	eM = 3
	eN = b + 64
	goto b6
b7:
	eV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eV {
		goto az
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eW
	if eW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
az:
	eX = m.Env.PyIter_Next(m, g)
	a = m.M
	if eX != 0 {
		ci = eX
		cj = f
		f = ci
		at = cj
		goto bM
	}
	h = f
	goto am
c:
	h2 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[103])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if fj == 0 {
		goto ca
	}
	h4 = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, d, fi, e)
	a = m.M
	fk = h4
cb:
	if 0 <= fk {
		goto cc
	}
	t = b
	u = h
	v = 588
	w = c
	x = e
	goto a
bT:
	hV = m.Env.PyObject_GetAttr(m, d, e5)
	a = m.M
	W = hV
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, hX, b+64, int32(-2147483645), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto aA
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	fa = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fa {
		goto aB
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fb
	if fb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	if E == 0 {
		t = b
		u = h
		v = 586
		w = c
		x = e
		goto a
	}
	hY = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[91])))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(hZ)+76))
	if fd == 0 {
		goto cd
	}
	h0 = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, d, fc, E)
	a = m.M
	fe = h0
ce:
	ff = 0
	if ff <= fe {
		goto cf
	}
	aw = ff
	ax = h
	ay = e
	az = 585
	aA = c
	aB = E
	goto h
cd:
	h1 = m.Env.PyObject_SetAttr(m, d, fc, E)
	a = m.M
	fe = h1
	goto ce
cf:
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		goto c
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fh
	if fh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
ca:
	h5 = m.Env.PyObject_SetAttr(m, d, fi, e)
	a = m.M
	fk = h5
	goto cb
cc:
	fl = 589
	fm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fm == -1 {
		t = b
		u = h
		v = fl
		w = c
		x = e
		goto a
	}
	F = m.Env.PyLong_FromSsize_t(m, fm)
	a = m.M
	if F == 0 {
		t = b
		u = h
		v = fl
		w = c
		x = e
		goto a
	}
	h6 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[105])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(h7)+76))
	if fo == 0 {
		goto cg
	}
	h8 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, d, fn, F)
	a = m.M
	fp = h8
ch:
	fq = 0
	if fq <= fp {
		goto ci
	}
	aw = fq
	ax = h
	ay = e
	az = 589
	aA = c
	aB = F
	goto h
cg:
	h9 = m.Env.PyObject_SetAttr(m, d, fn, F)
	a = m.M
	fp = h9
	goto ch
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto aC
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aC:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		ag = ft
		r = b
		ah = h
		ai = c
		aj = e
		goto L
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	ag = fv
	r = b
	ah = h
	ai = c
	aj = e
	goto L
}
func Fn5703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fA, b, b3, aD, b4, bb, b5, bc, b6, bd, b7, be, fB, fC, bf int32
	var b8, bg, b9, bh, ca, aE, fD, fE, fF, bi, fG, fH, cb, cc, bj, bk int32
	var fI, bl, bm, Y, Z, fJ, fK, fL, fM, cd, u, L, ce, bn, ai, fN int32
	var bo, N, fO, cf, bp, cg, bq, ch, fP, O, f, g, ci, fQ, br, fR int32
	var aj, cj, ck, fS, fT, fU, bs, bt, P, fV, cl, fW, cm, fX, fY, v int32
	var cn, co, fZ, f0, aa, ak, cp, cq, bu, bv, cr, cs, B, Q, aF, aG int32
	var f1, f2, ct, c, cu, cv, cw, cx, aH, cy, f3, f4, cz, cA, al, cB int32
	var f5, cC, bw, cD, cE, am, f6, f7, f8, f9, bx, cF, cG, ga, gb, gc int32
	var by, an, cH, bz, cI, cJ, bA, cK, ao, ap, cL, h, cM, cN, cO, bB int32
	var gd, bC, C, aq, cP, cQ, cR, bD, ge, cS, cT, gf, gg, gh, gi, gj int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, e, d, ar, c3, c4, gk, bE int32
	var gl, as, c5, c6, gm, gn, gp, c7, bF, D, gq, gr, ab, at, c8, c9 int32
	var bG, bH, da, db, E, aI, aJ, R, dc, i, dd, de, df, dg, dh, bI int32
	var di, dj, bJ, gs, gt, w, dk, dl, dm, gu, gv, gw, gx, dn, do, dp int32
	var dq, dr, ds, dt, du, gy, bK, gz, au, dv, dw, gA, gB, gC, dx, y int32
	var gD, dy, gE, dz, gF, gG, x, dA, dB, dC, gH, gI, ac, ad, dD, dE int32
	var bL, bM, dF, dG, F, S, aK, aL, gJ, gK, dH, av, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, j, k, aM, dX, dY int32
	var dZ, d0, d1, aN, d2, d3, aw, d4, d5, d6, d7, gL, T, G, gM, d8 int32
	var gN, gO, gP, gQ, gR, bN, d9, bO, ea, gS, eb, bP, ec, gT, gU, bQ int32
	var ed, ee, gV, bR, ef, gW, gX, ae, eg, gY, bS, gZ, ax, eh, ei, g0 int32
	var g1, g2, ej, z, g3, ek, g4, el, g5, g6, A, em, en, eo, g7, g8 int32
	var ay, az, ep, eq, bT, bU, er, es, H, U, aO, aP, g9, ha, et, aQ int32
	var eu, ev, ew, ex, ey, ez, eA, aR, eB, eC, eD, aS, eE, eF, eG, aT int32
	var eH, eI, eJ, aU, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var l, n, I, bV, eW, eX, hb, bW, eY, hc, bX, bY, bZ, b0, aV, o int32
	var p, q, r, s, t, eZ, aW, e0, e1, e2, e3, e4, e5, af, ag, ah int32
	var J, K, aA, aX, e6, e7, e8, e9, aY, fa, fb, aZ, fc, fd, fe, ff int32
	var fg, b1, a0, a1, a2, a3, fh, fi, V, W, X, fj, fk, fl, fm, a4 int32
	var fn, fo, a5, fp, fq, a6, fr, fs, aB, a7, hd, he, hf, a8, ft, fu int32
	var a9, fv, fw, ba, fx, fy, fz, aC int32
	var hg, hh int64
	_, _, _, _, _ = fF, f9, gc, gh, hf
	b2 = 0
	fA = m.G0
	b = fA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	b3 = m.G1
	hg = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hh
	if l3 == b2 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto W
	}
	b4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aD
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 38312
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 24710
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aE+98279, b+48)
	a = m.M
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fv {
		goto m
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fw
	if fw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fx {
		goto n
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy
	if fy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	fz = m.G1
	Fn5456(m, fz+38270, 994, fz+939)
	a = m.M
	aC = 0
g:
	m.G0 = b + 160
	return aC
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 == 0 {
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ft {
		goto f
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fu
	if fu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 38312
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 24710
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, a7+98279, b+80)
	a = m.M
	goto e
aG:
	aB = Z + 2
	goto d
aH:
	aB = Z + 3
	goto d
aI:
	aB = l2 + bk
	goto d
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	bn = b + 132
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bo = fN
aJ:
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	if N == 0 {
		goto aK
	}
	fO = m.G5
	if N != fO {
		goto aL
	}
aK:
	cf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cf != 0 {
		bo = cf
		goto aJ
	}
	bp = 0
	O = bp
	f = bp
	g = bp
aM:
	ci = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[108])))
	br = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[109])))
	fR = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, br, fR)
	a = m.M
	if aj == 0 {
		goto aN
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	P = aj
aP:
	fV = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[110])))
	fW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cm == 0 {
		goto aQ
	}
	fX = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, P, cl)
	a = m.M
	v = fX
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if v == 0 {
		goto Z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto aa
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f0 = m.G43
	if fZ == f0 {
		goto aS
	}
	B = 0
	Q = v
	aF = bn
	aG = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f2
	ct = 0
	c = Fn5445(m, Q, aF, aG, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	if B == ct {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	aH = 0
	if c == aH {
		by = aH
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = m.G21
	if cy == f3 {
		goto aT
	}
	f4 = m.G20
	if cy != f4 {
		goto aU
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cz != 2 {
		am = cz
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cB {
		cC = cA
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cB + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = f5
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	bw = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cD <= 1073741823 {
		cJ = al
		bA = bw
		cK = cD
		goto ad
	}
	ao = al
	ap = bw
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL <= 1073741823 {
		goto aW
	}
	e = ao
	d = ap
	ar = b + 156
i:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	c4 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[108])))
	bE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
	gl = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bE, gl)
	a = m.M
	if as == c3 {
		goto aX
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c5 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	D = as
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gr = m.G43
	if gq == gr {
		goto a0
	}
	E = 0
	aI = bn
	aJ = -2147483647
	R = D
r:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	dc = 0
	i = Fn5445(m, R, aI, aJ, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	if E == dc {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	if i != 0 {
		goto a1
	}
	bI = dh
ag:
	di = 0
	o = e
	p = di
	q = d
	r = bI
	s = di
	t = 1006
b:
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = O
	if aW == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		af = o
		ag = p
		ah = q
		J = r
		K = s
		aA = t
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		af = o
		ag = p
		ah = q
		J = r
		K = s
		aA = t
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e5
	if e5 != 0 {
		af = o
		ag = p
		ah = q
		J = r
		K = s
		aA = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = o
	ag = p
	ah = q
	J = r
	K = s
	aA = t
j:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aX == 0 {
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto v
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY == 0 {
		goto x
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fa {
		goto x
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fb
	if fb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aZ == 0 {
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fc {
		goto y
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fd
	if fd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	if J == 0 {
		goto z
	}
	fe = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fe {
		goto z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ff
	if ff != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	fg = m.G1
	Fn5456(m, fg+38270, aA, fg+939)
	a = m.M
	b1 = 0
	if af == b1 {
		V = ag
		W = b1
		X = ah
		goto A
	}
	a0 = af
	a1 = ag
	a2 = b1
	a3 = ah
a2:
	fh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fh {
		V = a1
		W = a2
		X = a3
		goto A
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fi
	if fi != 0 {
		V = a1
		W = a2
		X = a3
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	V = a1
	W = a2
	X = a3
A:
	if X == 0 {
		goto B
	}
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto B
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	fl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fl {
		goto C
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fm
	if fm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto D
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto D
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 == 0 {
		goto E
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto E
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == 0 {
		aC = W
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fr {
		aC = W
		goto g
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fs
	if fs != 0 {
		aC = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aC = W
	goto g
ah:
	cb = 3
	cc = l2 & cb
	if cc == cb {
		bm = l2
		goto a3
	}
	bj = b + 112 + l2<<2
	bk = 0
a4:
	fI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fI == 0 {
		goto aI
	}
	bl = bk + 1
	if cc^bl != 3 {
		bj = bj + 4
		bk = bl
		goto a4
	}
	bm = l2 + bl
a3:
	if uint32(l2) < 3 {
		goto h
	}
	Y = b + 112 + bm<<2
	Z = bm
a5:
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fJ == 0 {
		aB = Z
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fK != 0 {
		goto a6
	}
	aB = Z + 1
	goto d
aD:
	bi = 0
	fG = m.G1
	fH = Fn5575(m, l3, b4, b+128, bi, b+112, l2, aD, fG+38312, bi)
	a = m.M
	if fH < bi {
		goto e
	}
	goto ah
W:
	if l2 != 3 {
		goto aF
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b8 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b9 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b9 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ca {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ca + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	goto h
X:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = 0
	fB = m.G1
	fC = Fn5575(m, l3, b4, b+128, be, b+112, l2, aD, fB+38312, be)
	a = m.M
	if fC < be {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto ah
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	goto X
aE:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b5 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	goto Y
a6:
	fL = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if fL == 0 {
		goto aG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if fM == 0 {
		goto aH
	}
	cd = Z + 4
	if cd != 3 {
		Y = Y + 16
		Z = cd
		goto a5
	}
	goto h
aL:
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cg + 1
bd:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
be:
	fP = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	f = bq
	g = fP
	goto aM
k:
	aV = 0
	o = aV
	p = aV
	q = aV
	r = aV
	s = aw
	t = 996
	goto b
F:
	o = u
	p = ae
	q = 0
	r = bY
	s = bZ
	t = b0
	goto b
ai:
	bY = 0
	bZ = aw
	b0 = 1002
	goto F
c:
	bV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	if bV != 0 {
		goto bf
	}
	eW = 0
	af = l
	ag = n
	ah = I
	J = eW
	K = eW
	aA = 1010
	goto j
aj:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = eT
	n = eU
	I = eV
	goto c
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aM == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
G:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	if k == dZ {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aN == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	if j == aw {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	gL = m.G84
	if d7 == d6 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gL)))
	if T == G {
		goto K
	}
	gM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if d8&67108864 == 0 {
		goto bg
	}
	gN = Fn5582(m, T, G)
	a = m.M
	bQ = gN
ak:
	if bQ == 0 {
		goto k
	}
K:
	ed = m.G1
	Fn5456(m, ed+38270, 996, ed+939)
	a = m.M
	Fn5593(m, ai, b+156, b+152, b+148)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ee + 1
bh:
	gV = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[113])))
	ef = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ef {
		ae = bR
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ef + 1
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[113])))
	ae = gX
bi:
	eg = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[108])))
	bS = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[114])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bS, gZ)
	a = m.M
	if ax == 0 {
		goto bj
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eh {
		z = ax
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh + 1
	z = ax
al:
	g3 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[115])))
	g4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	el = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if el == 0 {
		goto bk
	}
	g5 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, z, ek)
	a = m.M
	A = g5
bl:
	em = 1002
	if A == 0 {
		bY = z
		bZ = aw
		b0 = em
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto am
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g8 = m.G43
	if g7 == g8 {
		goto bm
	}
	H = 0
	U = A
	aO = -2147483646
	aP = bn
L:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ha
	et = 0
	aQ = Fn5445(m, U, aP, aO, et)
	a = m.M
	if H == et {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	ew = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if aQ != 0 {
		goto bn
	}
	ey = 0
	bY = ey
	bZ = ey
	b0 = em
	goto F
Z:
	dW = 0
	j = dW
	k = dW
	goto a
aN:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto ao
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, ck, fT)
	a = m.M
	if fU != 0 {
		goto bo
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	j = bs
	k = bs
	goto a
ao:
	bt = Fn5459(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bt
	if bt == 0 {
		goto Z
	}
	P = bt
	goto aP
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
aQ:
	fY = m.Env.PyObject_GetAttr(m, P, cl)
	a = m.M
	v = fY
	goto aR
aS:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp + 1
bp:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	bu = 3
	bv = b + 128
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		B = ak
		Q = aa
		aF = bv
		aG = bu
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		B = ak
		Q = aa
		aF = bv
		aG = bu
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	B = ak
	Q = aa
	aF = bv
	aG = bu
	goto o
ap:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	e = cZ
	d = c1
	ar = c2
	goto i
aW:
	cX = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	cY = b + 156
	if cX != 0 {
		e = ao
		d = ap
		ar = cY
		goto i
	}
	cZ = ao
	c0 = c
	c1 = ap
	c2 = cY
	goto ap
aU:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	cM = 0
	if h == cM {
		j = aH
		k = cM
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto aq
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(gd)+112))
	C = m.T0[bC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if C == bB {
		cP = bB
		goto br
	}
	aq = m.T0[bC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aq != 0 {
		goto bs
	}
	cP = 1
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto ar
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	ge = Fn5614(m)
	a = m.M
	if ge != 0 {
		j = C
		k = bD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cP
	cS = m.G1
	if C != 0 {
		goto bt
	}
	cT = 24710
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS + cT
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, cS+49421, b+32)
	a = m.M
	j = C
	k = bD
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cK + 1
	ao = cJ
	ap = bA
	goto ae
bv:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cH + 1
bw:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741824 <= cI {
		ao = an
		ap = bz
		goto ae
	}
	cJ = an
	bA = bz
	cK = cI
	goto ad
q:
	j = by
	k = 0
	goto a
ac:
	if am < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f6 = m.G1
	f7 = m.G25
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, f6+98363, b)
	a = m.M
	j = aH
	k = 0
	goto a
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 2 {
		goto bv
	}
	am = cE
	goto ac
bx:
	bx = 0
	if am < bx {
		by = bx
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	cF = m.G1
	if am == 1 {
		goto by
	}
	cG = 24710
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	ga = m.G25
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, cF+49421, b+16)
	a = m.M
	by = bx
	goto q
by:
	cG = 98896
	goto bz
bs:
	gi = m.T0[bC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gj = Fn5617(m, gi)
	a = m.M
	if gj < 0 {
		j = C
		k = aq
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bA
	}
	e = C
	d = aq
	ar = b + 152
	goto i
bt:
	cT = 98896
	goto bu
bA:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = b + 152
	if cV == 0 {
		cZ = C
		c0 = h
		c1 = aq
		c2 = cW
		goto ap
	}
	e = C
	d = aq
	ar = cW
	goto i
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dj + 1
bB:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	w = m.Env.PyObject_VectorcallMethod(m, gt, b+128, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	dk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dk {
		goto as
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dl
	if dl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	dm = 1007
	if w != 0 {
		goto bC
	}
	o = e
	p = i
	q = d
	r = bJ
	s = 0
	t = dm
	goto b
aX:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto at
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, c6, gn)
	a = m.M
	if gp != 0 {
		goto bD
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	bI = c7
	goto ag
at:
	bF = Fn5459(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	if bF != 0 {
		D = bF
		goto aZ
	}
	bI = 0
	goto ag
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
a0:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c8 + 1
bE:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	bG = 2
	bH = b + 128
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		E = at
		aI = bH
		aJ = bG
		R = ab
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		E = at
		aI = bH
		aJ = bG
		R = ab
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = at
	aI = bH
	aJ = bG
	R = ab
	goto r
bC:
	gu = m.G31
	if w == gu {
		goto au
	}
	gv = m.G30
	if w == gv {
		goto au
	}
	gw = m.G5
	if w != gw {
		goto bG
	}
au:
	gx = m.G31
	dp = base.B2i32(w == gx)
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	if dp == ds {
		goto aw
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dt
	du = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[108])))
	bK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[114])))
	gz = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bK, gz)
	a = m.M
	if au == dt {
		goto bI
	}
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		y = au
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv + 1
	y = au
ax:
	gD = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[118])))
	gE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dz == 0 {
		goto bJ
	}
	gF = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, y, dy)
	a = m.M
	x = gF
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	dA = 1008
	if x != 0 {
		goto bL
	}
	o = e
	p = i
	q = d
	r = 0
	s = y
	t = dA
	goto b
bG:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dn <= do {
		dp = do
		goto bH
	}
	o = e
	p = i
	q = d
	r = dn
	s = 0
	t = dm
	goto b
ay:
	dV = 0
	o = e
	p = i
	q = d
	r = dV
	s = dV
	t = 1008
	goto b
aw:
	if f == 0 {
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if O == 0 {
		goto O
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto O
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if g == 0 {
		l = e
		n = i
		I = d
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		l = e
		n = i
		I = d
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU == 0 {
		eT = e
		eU = i
		eV = d
		goto aj
	}
	l = e
	n = i
	I = d
	goto c
bI:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bM
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, dw, gB)
	a = m.M
	if gC == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dx = Fn5459(m, bK)
	a = m.M
	if dx == 0 {
		goto ay
	}
	y = dx
	goto ax
bJ:
	gG = m.Env.PyObject_GetAttr(m, y, dy)
	a = m.M
	x = gG
	goto bK
bL:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto az
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	gH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gI = m.G43
	if gH == gI {
		goto bN
	}
	F = 0
	S = x
	aK = b + 128 | 4
	aL = -2147483645
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gK
	dH = 0
	av = Fn5445(m, S, aK, aL, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	if F == dH {
		goto Q
	}
	dI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dI {
		goto Q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dJ
	if dJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if av != 0 {
		goto bO
	}
	o = e
	p = i
	q = d
	r = dK
	s = 0
	t = dA
	goto b
bN:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD + 1
bP:
	dE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dE {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	bL = 4
	bM = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		F = ac
		S = ad
		aK = bM
		aL = bL
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		F = ac
		S = ad
		aK = bM
		aL = bL
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	F = ac
	S = ad
	aK = bM
	aL = bL
	goto P
bO:
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto aw
bg:
	gO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	if -1 < gP {
		goto l
	}
	if -1 < d8 {
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if gQ&1073741824 == 0 {
		goto l
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gR&64 == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bN == 0 {
		goto bR
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if d9 < 1 {
		goto k
	}
	bO = bN + 16
	ea = d9
bS:
	gS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if gS == G {
		goto K
	}
	eb = ea + -1
	if eb == 0 {
		goto k
	}
	bO = bO + 4
	ea = eb
	goto bS
l:
	gU = m.Env.PyErr_GivenExceptionMatches(m, T, G)
	a = m.M
	bQ = gU
	goto ak
bR:
	bP = T
bT:
	if bP == 0 {
		goto bU
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bP)+128))
	if ec != G {
		bP = ec
		goto bT
	}
	goto K
bU:
	gT = m.G14
	bQ = base.B2i32(G == gT)
	goto ak
bj:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto bV
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, ei, g1)
	a = m.M
	if g2 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ej = Fn5459(m, bS)
	a = m.M
	if ej == 0 {
		goto ai
	}
	z = ej
	goto al
bk:
	g6 = m.Env.PyObject_GetAttr(m, z, ek)
	a = m.M
	A = g6
	goto bl
bm:
	ay = *(*int32)(unsafe.Add(a, uint32(A)+8))
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ep + 1
bW:
	eq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eq {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eq + 1
bX:
	bT = 3
	bU = b + 128
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		H = az
		U = ay
		aO = bT
		aP = bU
		goto L
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		H = az
		U = ay
		aO = bT
		aP = bU
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = az
	U = ay
	aO = bT
	aP = bU
	goto L
bn:
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ez {
		goto aC
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eA
	if eA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aR == 0 {
		goto R
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eB {
		goto R
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eC
	if eC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	aS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aS == eD {
		goto S
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
S:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eG
	aT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aT == eG {
		goto T
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eH {
		goto T
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eI
	if eI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = O
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eK
	if aU == eK {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	eP = 0
	if g == 0 {
		l = u
		n = ae
		I = eP
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(eQ <= 1073741823) {
		l = u
		n = ae
		I = eP
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	eS = 0
	if eR != 0 {
		l = u
		n = ae
		I = eS
		goto c
	}
	eT = u
	eU = ae
	eV = eS
	goto aj
bf:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		bW = bV
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eX + 1
	hb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bW = hb
bY:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = l
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eY {
		bX = bW
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eY + 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bX = hc
bZ:
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a0 = l
	a1 = n
	a2 = bX
	a3 = I
	goto a2
}
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bo, eX, au, bp, aV, bq, aW, br, aX, eY, eZ, aY, bs, aZ int32
	var bt, av, e0, e1, e2, a0, e3, e4, bu, a1, a2, bv, e5, bw, bx, a3 int32
	var P, Q, e6, e7, e8, e9, by, v, fa, a4, x, bz, fb, bA, bB, E int32
	var fc, bC, bD, fd, fe, bE, c, bF, ff, bG, bH, F, bI, bJ, bK, aw int32
	var fg, G, bL, fh, ax, ay, bM, bN, bO, bP, R, ad, bQ, bR, bS, d int32
	var bT, bU, bV, bW, bX, bY, bZ, az, fi, a5, H, fj, b0, a6, b1, a7 int32
	var b2, fk, I, h, i, b3, b4, fl, fm, b5, y, b6, b7, a8, fn, b8 int32
	var b9, J, fo, ca, cb, fp, fq, cc, fr, fs, a9, ba, cd, ce, aA, aB int32
	var cf, e, ft, cg, ch, K, ci, cj, ck, aC, fu, L, cl, fv, aD, bb int32
	var cm, cn, co, cp, ae, cq, S, cr, cs, g, ct, cu, cv, cw, cx, cy int32
	var cz, aE, fw, bc, N, fx, cA, bd, cB, be, cC, fy, O, j, k, cD int32
	var cE, af, fz, fA, l, cF, cG, cH, cI, ag, cJ, cK, bf, fB, ah, cL int32
	var ai, cM, cN, fC, fD, cO, cP, cQ, cR, cS, cT, cU, cV, fE, cW, fF int32
	var cX, fG, bg, bh, cY, cZ, fH, fI, c0, fJ, fK, fL, fM, T, c1, c2 int32
	var c3, c4, fN, fO, bi, c5, c6, aj, fP, fQ, fR, fS, fT, f, z, c7 int32
	var U, V, W, X, fU, c8, fV, fW, fX, c9, fY, fZ, f0, f1, t, da int32
	var db, dc, dd, f2, f3, f4, f5, f6, bj, de, df, f7, bk, dg, aF, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aG, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, A, B, aH, dF, dG, n, o, aI int32
	var dH, dI, aJ, dJ, dK, dL, Y, Z, aa, ab, f8, dM, f9, ga, gb, dN int32
	var gc, gd, ge, gf, u, dO, dP, dQ, dR, gg, gh, gi, gj, gk, bl, dS int32
	var dT, gl, bm, dU, aK, dV, dW, dX, dY, aL, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, aM, ea, eb, ec, ed, ee, ef, eg, C, eh, ei int32
	var ej, ek, el, em, gm, en, gn, eo, gp, gq, gr, ep, gs, gt, gu, gv int32
	var ac, eq, er, es, et, eu, ev, ew, w, D, ex, gw, gx, gy, ey, ez int32
	var bn, p, q, r, s, aN, eA, eB, ak, al, am, an, aO, eC, eD, aP int32
	var eE, eF, eG, ao, ap, aq, ar, eH, eI, eJ, eK, eL, eM, aQ, eN, eO int32
	var aR, eP, eQ, as, aS, gz, gA, gB, aT, eR, eS, aU, eT, eU, eV, at int32
	var gC int64
	_, _, _, _ = e2, fT, gy, gB
	eW = m.G0
	b = eW - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bo = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	gC = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gC
	if l3 == 0 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto h
	}
	if au == 0 {
		goto Y
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto Z
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 38470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 24710
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, av+98279, b+32)
	a = m.M
i:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aU == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto o
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	eV = m.G1
	Fn6097(m, eV+38424, 66, eV+1329)
	a = m.M
	at = 0
j:
	m.G0 = b + 128
	return at
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eS
	if eS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 38470
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS + 24710
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aS+98279, b+64)
	a = m.M
	goto h
aN:
	as = P + 2
	goto e
aO:
	as = P + 3
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	x = m.Env.PyMemoryView_FromObject(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		goto aP
	}
	bz = 0
	ak = 67
	al = bz
	am = a4
	an = bz
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == 0 {
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto p
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aP == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	eG = m.G1
	Fn6097(m, eG+38424, ak, eG+1329)
	a = m.M
	ao = 0
	ap = al
	aq = am
	ar = an
aQ:
	if aq == 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eI
	if eI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if ap == 0 {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eL {
		goto t
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eM
	if eM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto u
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		at = ao
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		at = ao
		goto j
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		at = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	at = ao
	goto j
aa:
	bu = (2 - l2) & 3
	if bu == 0 {
		a3 = l2
		goto aR
	}
	a1 = l2
	a2 = b + 96 + l2<<2
	bv = bu
aS:
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if e5 == 0 {
		as = a1
		goto e
	}
	bw = a1 + 1
	bx = bv + -1
	if bx != 0 {
		a1 = bw
		a2 = a2 + 4
		bv = bx
		goto aS
	}
	a3 = bw
aR:
	if uint32(l2+1) < 3 {
		goto k
	}
	P = a3
	Q = b + 96 + a3<<2
aT:
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e6 == 0 {
		as = P
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if e7 != 0 {
		goto aU
	}
	as = P + 1
	goto e
aK:
	a0 = 0
	e3 = m.G1
	e4 = Fn6144(m, l3, bp, b+104, a0, b+96, l2, au, e3+38470, a0)
	a = m.M
	if e4 < a0 {
		goto h
	}
	goto aa
Y:
	if l2 != 2 {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bs + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	goto k
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = 0
	eY = m.G1
	eZ = Fn6144(m, l3, bp, b+104, aX, b+96, l2, au, eY+38470, aX)
	a = m.M
	if eZ < aX {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	goto Z
aU:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if e8 == 0 {
		goto aN
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if e9 == 0 {
		goto aO
	}
	by = P + 4
	if by != 2 {
		P = by
		Q = Q + 16
		goto aT
	}
	goto k
aP:
	fb = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[122])))
	E = m.Env.X_PyType_Lookup(m, bA, bB)
	a = m.M
	if E == 0 {
		goto aZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(fc)+136))
	if bC != 0 {
		goto a0
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		c = E
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	c = E
ab:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	ff = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[123])))
	F = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if F == bF {
		goto a1
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+136))
	if bJ != 0 {
		goto a2
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bK + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	G = F
	bL = bI
a4:
	fh = m.G43
	if bL == fh {
		goto a5
	}
	R = 0
	ad = G
	bQ = b + 108
	bR = -2147483648
a6:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	d = Fn6100(m, ad, bQ, bR)
	a = m.M
	if R == bS {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	if d == bX {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(az)+92))
	a5 = fi
a7:
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	if H == 0 {
		goto a8
	}
	fj = m.G5
	if H != fj {
		goto a9
	}
a8:
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b0 != 0 {
		a5 = b0
		goto a7
	}
	a6 = 0
	I = a6
	h = a6
	i = a6
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
bb:
	b4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	b5 = 0
	y = m.Env.PyObject_VectorcallMethod(m, fm, b+104, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	if y == a8 {
		n = a8
		o = b5
		goto m
	}
	fn = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[122])))
	J = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if J == 0 {
		goto bc
	}
	fo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fo)+136))
	if ca != 0 {
		goto bd
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		e = J
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cb + 1
	e = J
af:
	ft = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[123])))
	K = m.Env.X_PyType_Lookup(m, cg, ch)
	a = m.M
	if K == 0 {
		goto be
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+136))
	if cj != 0 {
		goto bf
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ck + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = K
	cl = ci
bh:
	fv = m.G43
	if cl == fv {
		goto bi
	}
	ae = L
	cq = b + 108
	S = 0
	cr = -2147483648
bj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	g = Fn6100(m, ae, cq, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if S == cs {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	if g == cx {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bc = fw
bk:
	N = *(*int32)(unsafe.Add(a, uint32(bc)))
	if N == 0 {
		goto bl
	}
	fx = m.G5
	if N != fx {
		goto bm
	}
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if cA != 0 {
		bc = cA
		goto bk
	}
	bd = 0
	O = bd
	j = bd
	k = bd
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cD + 1
bo:
	cE = m.Env.PyObject_Size(m, g)
	a = m.M
	if cE == -1 {
		goto ai
	}
	af = m.Env.PyLong_FromSsize_t(m, cE)
	a = m.M
	if af == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	l = m.Env.PyObject_VectorcallMethod(m, fA, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if l != 0 {
		goto bp
	}
	f = 0
	z = 68
a:
	c7 = m.G1
	Fn6097(m, c7+38424, z, c7+1329)
	a = m.M
	Fn6159(m, aE, b+120, b+124, b+116)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	X = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if X == 0 {
		goto z
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fU)+64))
	if c8 != 0 {
		goto bq
	}
	fV = m.Env.PyObject_Call(m, e, X, int32(0))
	a = m.M
	t = fV
al:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if t == 0 {
		goto z
	}
	f2 = m.G31
	if t == f2 {
		goto ao
	}
	f3 = m.G30
	if t == f3 {
		goto ao
	}
	f4 = m.G5
	if t != f4 {
		goto br
	}
ao:
	f5 = m.G31
	bj = base.B2i32(t == f5)
bs:
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if bj < 0 {
		goto z
	}
	if bj != 0 {
		goto bt
	}
	f7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6160(m, f7, U, V, W)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
z:
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = O
	if aF == 0 {
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto B
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if j == 0 {
		A = f
		B = g
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		A = f
		B = g
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		A = f
		B = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = f
	B = g
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		n = A
		o = B
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		n = A
		o = B
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dG
	if dG != 0 {
		n = A
		o = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	n = A
	o = B
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dH {
		goto C
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dI
	if dI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ == 0 {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	dL = m.G1
	Fn6097(m, dL+38424, 67, dL+1329)
	a = m.M
	Fn6159(m, az, b+116, b+124, b+120)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if ab == 0 {
		goto E
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if dM != 0 {
		goto bu
	}
	f9 = m.Env.PyObject_Call(m, c, ab, int32(0))
	a = m.M
	u = f9
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	if u == 0 {
		goto E
	}
	gg = m.G31
	if u == gg {
		goto at
	}
	gh = m.G30
	if u == gh {
		goto at
	}
	gi = m.G5
	if u != gi {
		goto bv
	}
at:
	gj = m.G31
	bl = base.B2i32(u == gj)
bw:
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	if bl < 0 {
		goto E
	}
	if bl != 0 {
		goto bx
	}
	gl = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6160(m, gl, Y, Z, aa)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
E:
	dU = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = I
	if aK == 0 {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dV {
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW
	if dW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aL = 67
	if h == 0 {
		p = aL
		q = n
		r = d
		s = o
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		p = aL
		q = n
		r = d
		s = o
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		p = aL
		q = n
		r = d
		s = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aL
	q = n
	r = d
	s = o
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		ak = p
		al = q
		am = r
		an = s
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		ak = p
		al = q
		am = r
		an = s
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		ak = p
		al = q
		am = r
		an = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ak = p
	al = q
	am = r
	an = s
	goto l
c:
	if w != 0 {
		goto by
	}
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ex + 76056
	gw = m.G27
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, ex+11032, b)
	a = m.M
	p = 70
	q = 0
	r = d
	s = D
	goto b
av:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	w = eu
	D = ev
	goto c
d:
	if i == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	gm = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[127])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(gn)+64))
	if eo != 0 {
		goto bz
	}
	gp = m.Env.PyObject_Call(m, c, en, int32(0))
	a = m.M
	ac = gp
aw:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto ax
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if ac != 0 {
		goto bA
	}
	p = 67
	q = C
	r = d
	s = g
	goto b
ay:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	C = dD
	goto d
az:
	fP = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fP
	fQ = m.G1
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+11081, b+16)
	a = m.M
	f = l
	z = ag
	goto a
g:
	A = aj
	B = 0
	goto f
n:
	cf = 0
	p = aA
	q = aB
	r = cf
	s = cf
	goto b
aA:
	aA = 67
	aB = 0
	goto n
a0:
	bE = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, E, x, bA)
	a = m.M
	if bE != 0 {
		c = bE
		goto ab
	}
	goto aA
aZ:
	fd = m.G4
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetObject(m, fe, bB)
	a = m.M
	goto aA
w:
	a9 = 0
	ba = 67
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		aA = ba
		aB = a9
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		aA = ba
		aB = a9
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = ba
	aB = a9
	goto n
a1:
	fr = m.G4
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetObject(m, fs, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto w
a2:
	aw = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, F, x, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	if aw == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	G = aw
	bL = fg
	goto a4
a5:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
bB:
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto aB
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	R = ax
	ad = ay
	bQ = b + 104
	bR = 1
	goto a6
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b1 + 1
bD:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b2 + 1
bE:
	fk = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	h = fk
	i = a7
	goto ba
bd:
	cc = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, J, y, b8)
	a = m.M
	if cc != 0 {
		e = cc
		goto af
	}
	aj = 0
	goto g
bc:
	fp = m.G4
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	m.Env.PyErr_SetObject(m, fq, b9)
	a = m.M
	aj = 0
	goto g
y:
	bi = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		aj = bi
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if c6 != 0 {
		aj = bi
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = bi
	goto g
be:
	fN = m.G4
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	m.Env.PyErr_SetObject(m, fO, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto y
bf:
	aC = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, K, y, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	if aC == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	L = aC
	cl = fu
	goto bh
bi:
	aD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cm + 1
bF:
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cn {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cn + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto aC
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aC:
	ae = aD
	cq = b + 104
	S = bb
	cr = 1
	goto bj
bm:
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cB + 1
bH:
	be = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cC + 1
bI:
	fy = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	j = fy
	k = be
	goto bn
K:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		goto aD
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if T == 0 {
		A = l
		B = g
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		C = l
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		C = l
		goto d
	}
	dD = l
	dE = T
	goto ay
bJ:
	fH = m.G1
	fI = m.Env.Py_EnterRecursiveCall(m, fH+15237)
	a = m.M
	if fI != 0 {
		goto aE
	}
	c0 = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, e, cW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		T = c0
		goto K
	}
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ != 0 {
		goto aE
	}
	fK = m.G1
	fL = m.G12
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+46857)
	a = m.M
aE:
	T = 0
	goto K
ai:
	bg = 0
	bh = 68
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		f = bg
		z = bh
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		f = bg
		z = bh
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = bg
	z = bh
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ag = 69
	cJ = m.Env.PyObject_Size(m, l)
	a = m.M
	if cJ == -1 {
		f = l
		z = ag
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if bf == 0 {
		goto az
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if fB == 0 {
		goto az
	}
	ah = m.Env.PyLong_FromSsize_t(m, cJ)
	a = m.M
	if ah == 0 {
		f = l
		z = ag
		goto a
	}
	cL = m.G5
	ai = m.Env.PySlice_New(m, cL, ah, cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto aF
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	if ai == 0 {
		f = l
		z = ag
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	fD = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, g, ai, l)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto aG
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aG:
	if fD < 0 {
		f = l
		z = ag
		goto a
	}
	if k == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if O == 0 {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto N
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	fE = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[127])))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if cX != 0 {
		goto bJ
	}
	fG = m.Env.PyObject_Call(m, e, cW, int32(0))
	a = m.M
	T = fG
	goto K
bt:
	if U == 0 {
		goto O
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto O
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	if V == dp {
		goto P
	}
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	if W == ds {
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = O
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	if aG == dw {
		goto R
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	if j == 0 {
		C = f
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		C = f
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		C = f
		goto d
	}
	dD = f
	dE = j
	goto ay
bq:
	fW = m.G1
	fX = m.Env.Py_EnterRecursiveCall(m, fW+15237)
	a = m.M
	if fX != 0 {
		goto aH
	}
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, e, X, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c9 != 0 {
		t = c9
		goto al
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY != 0 {
		goto aH
	}
	fZ = m.G1
	f0 = m.G12
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+46857)
	a = m.M
aH:
	t = 0
	goto al
br:
	f6 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bj = f6
	goto bs
bx:
	if Y == 0 {
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
	if Z == d3 {
		goto U
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d4 {
		goto U
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d5
	if d5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d6
	if aa == d6 {
		goto V
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(az)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = I
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	if aM == ea {
		goto W
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		goto W
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ec
	if ec != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	if i == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if h == 0 {
		w = n
		D = o
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		w = n
		D = o
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg == 0 {
		eu = n
		ev = o
		ew = h
		goto av
	}
	w = n
	D = o
	goto c
bu:
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+15237)
	a = m.M
	if gb != 0 {
		goto aI
	}
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dN != 0 {
		u = dN
		goto aq
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto aI
	}
	gd = m.G1
	ge = m.G12
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+46857)
	a = m.M
aI:
	u = 0
	goto aq
bv:
	gk = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bl = gk
	goto bw
bz:
	gq = m.G1
	gr = m.Env.Py_EnterRecursiveCall(m, gq+15237)
	a = m.M
	if gr != 0 {
		goto aJ
	}
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, c, en, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ep != 0 {
		ac = ep
		goto aw
	}
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs != 0 {
		goto aJ
	}
	gt = m.G1
	gu = m.G12
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+46857)
	a = m.M
aJ:
	ac = 0
	goto aw
bA:
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < es {
		w = C
		D = g
		goto c
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = et
	if et != 0 {
		w = C
		D = g
		goto c
	}
	eu = C
	ev = g
	ew = ac
	goto av
by:
	ey = 70
	ez = m.Env.PyObject_Size(m, w)
	a = m.M
	if ez == -1 {
		p = ey
		q = w
		r = d
		s = D
		goto b
	}
	bn = m.Env.PyLong_FromSsize_t(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	if bn == 0 {
		p = ey
		q = w
		r = d
		s = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ao = bn
	ap = w
	aq = d
	ar = D
	goto aQ
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, by, b, H, I, J, ad, K, ae, L, af, N, ag, O, ah, P int32
	var bz, bA, ai, bB, aj, bC, ak, Q, al, bD, am, bE, an, R, ao, bF int32
	var ap, bG, aq, S, ar, bH, as, bI, at, T, bJ, r, bK, bL, bM, s int32
	var au, av, i, t, aw, ax, u, ay, az, aA, v, aB, aC, aD, aE, w int32
	var aF, U, V, W, X, Y, aG, bN, aH, bO, aI, Z, bP, aJ, bQ, aK int32
	var aa, bR, aL, bS, aM, ab, bT, aN, bU, aO, l, c, n, o, bV, aP int32
	var d, bW, aQ, bX, j, bY, aR, aS, aT, bZ, b0, b1, x, aU, aV, y int32
	var aW, aX, z, aY, aZ, A, a0, a1, a2, b2, a3, a4, b3, a5, b4, a6 int32
	var b5, b6, a7, b7, a8, b8, a9, b9, ca, ba, cb, cc, cd, ce, bb, bc int32
	var bd, f, p, e, cf, be, cg, bf, ch, ci, bg, B, bh, bi, bj, bk int32
	var ac, bl, g, bm, k, C, bn, bo, D, bp, bq, E, br, bs, F, bt int32
	var bu, G, bv, bw, q int32
	var bx, cj, ck, cl int64
	_, _, _ = bM, bY, b1
	h = 0
	by = m.G0
	b = by - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	H = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == h {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81865
	bY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aR = j + 5792
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto G
	}
	aS = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto I
	}
	aT = j + 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, j+98279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a2 = m.G1
	Fn7465(m, a2+79966, 557, a2+1473)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
u:
	a4 = 0
	if a4 <= a3 {
		goto K
	}
	g = 558
a:
	bm = m.G1
	Fn7465(m, bm+79966, g, bm+1473)
	a = m.M
	k = a4
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		q = k
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		q = k
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = k
	goto d
L:
	b2 = m.Env.PyObject_SetAttr(m, d, aP, n)
	a = m.M
	a3 = b2
	goto u
e:
	bV = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[131])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aQ == 0 {
		goto L
	}
	bX = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, n)
	a = m.M
	a3 = bX
	goto u
o:
	i = 0
	switch l2 + -1 {
	case 0:
		U = i
		V = h
		W = i
		X = i
		goto w
	case 1:
		aC = h
		aD = i
		aE = i
		goto x
	case 2:
		az = h
		aA = i
		goto y
	case 3:
		ax = h
		goto z
	case 4:
		goto M
	default:
		goto D
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
p:
	P = 0
	bz = m.G1
	bA = Fn7598(m, l3, l1+l2<<2, b+64, P, b+96, l2, I, bz+81865, P)
	a = m.M
	if bA < P {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai != 0 {
		Q = ai
		goto N
	}
	bB = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aj {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj + 1
O:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	Q = ak
N:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		R = al
		goto P
	}
	bD = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < am {
		goto Q
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = am + 1
Q:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	R = an
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao != 0 {
		S = ao
		goto R
	}
	bF = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ap {
		goto S
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap + 1
S:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	S = aq
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar != 0 {
		T = ar
		goto T
	}
	bH = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < as {
		goto U
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = as + 1
U:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	T = at
T:
	if l2 != 0 {
		l = R
		c = T
		n = Q
		o = S
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bJ != 0 {
		l = R
		c = T
		n = Q
		o = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, r+98279, b+32)
	a = m.M
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if W != 0 {
		Z = W
		goto ab
	}
	bN = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aH {
		goto ac
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aH + 1
ac:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	Z = aI
ab:
	if U != 0 {
		aa = U
		goto ad
	}
	bP = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aJ {
		goto ae
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aJ + 1
ae:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aa = aK
ad:
	if X != 0 {
		ab = X
		goto af
	}
	bR = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aL {
		goto ag
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aL + 1
ag:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ab = aM
af:
	if V != 0 {
		l = aa
		c = V
		n = Z
		o = ab
		goto e
	}
	bT = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aN {
		goto ah
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	l = aa
	c = aO
	n = Z
	o = ab
	goto e
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	U = aE
	V = aC
	W = w
	X = aD
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aC = az
	aD = aA
	aE = v
	goto x
z:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	az = ax
	aA = u
	goto y
M:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	ax = t
	goto z
E:
	aR = j + 6863
	goto F
G:
	aS = 1
	goto H
I:
	aT = j + 98896
	goto J
K:
	b3 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[132])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if a6 == 0 {
		goto am
	}
	b5 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, a5, l)
	a = m.M
	a7 = b5
an:
	if 0 <= a7 {
		goto ao
	}
	g = 559
	goto a
am:
	b6 = m.Env.PyObject_SetAttr(m, d, a5, l)
	a = m.M
	a7 = b6
	goto an
ao:
	b7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[133])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	if a9 == 0 {
		goto ap
	}
	b9 = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, o)
	a = m.M
	ba = b9
aq:
	if 0 <= ba {
		goto ar
	}
	g = 560
	goto a
ap:
	ca = m.Env.PyObject_SetAttr(m, d, a8, o)
	a = m.M
	ba = ca
	goto aq
ar:
	cb = m.G31
	if c == cb {
		goto A
	}
	cc = m.G30
	if c == cc {
		goto A
	}
	cd = m.G5
	if c != cd {
		goto as
	}
A:
	ce = m.G31
	bc = base.B2i32(c == ce)
at:
	if bc == 0 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	e = c
b:
	cf = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[134])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if bf == 0 {
		goto av
	}
	ch = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, e)
	a = m.M
	bg = ch
aw:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg < 0 {
		goto ax
	}
	if 1073741823 < B {
		goto B
	}
	bh = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		k = bi
		goto v
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	k = bk
	goto v
as:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto at
	}
	g = 561
	goto a
au:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		g = 561
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	if p == 1073741823 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		e = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto b
av:
	ci = m.Env.PyObject_SetAttr(m, d, be, e)
	a = m.M
	bg = ci
	goto aw
ax:
	ac = 561
	if 1073741823 < B {
		g = ac
		goto a
	}
	bl = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		g = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = ac
	goto a
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fy, b, fz, bn, bo, bZ, bp, fA, fB, x, aJ, fC, fD, fE, aK int32
	var b0, i, b1, b2, fF, bq, fG, Y, b3, aL, fH, fI, fJ, b4, b5, b6 int32
	var fK, fL, fM, b7, q, fN, fO, br, bs, b8, b9, ca, cb, Z, cc, H int32
	var cd, ce, c, cf, cg, ch, ci, cj, fP, bt, fQ, aa, ck, cl, fR, fS int32
	var fT, cm, r, fU, fV, bu, bv, cn, co, cp, cq, ab, cr, I, cs, g int32
	var ct, cu, cv, cw, cx, fW, fX, cy, cz, aM, cA, fY, cB, bw, cC, cD int32
	var ac, fZ, f0, f1, f2, bx, cE, cF, cG, f3, f4, f5, aN, cH, by, cI int32
	var bz, cJ, cK, ad, ae, cL, cM, k, cN, cO, f6, bA, w, af, cP, f7 int32
	var f8, cQ, cR, cS, cT, cU, d, e, cV, cW, f9, ga, cX, aO, cY, gb int32
	var gc, gd, ge, cZ, aP, c0, c1, gf, gg, gh, gi, c2, c3, c4, ag, f int32
	var gj, c5, gk, gl, gm, gn, ah, bB, c6, c7, gp, c8, gq, gr, gs, gt int32
	var gu, c9, gv, da, gw, ai, db, gx, dc, aQ, dd, de, gy, df, gz, dg int32
	var gA, gB, j, dh, gC, bC, gD, aj, di, dj, gE, gF, gG, dk, s, gH int32
	var dl, gI, dm, gJ, gK, t, bD, dn, do, gL, gM, bE, bF, dp, dq, dr int32
	var ds, ak, J, dt, du, gN, gO, n, dv, dw, dx, dy, gP, gQ, dz, aR int32
	var dA, gR, dB, gS, gT, gU, dC, aS, dD, dE, dF, dG, dH, dI, dJ, aT int32
	var dK, dL, dM, gV, bG, gW, al, dN, dO, gX, gY, gZ, dP, u, g0, dQ int32
	var g1, dR, bH, g2, g3, bI, dS, g4, g5, g6, g7, dT, dU, o, dV, dW int32
	var g8, g9, dX, aU, dY, ha, dZ, hb, hc, hd, bJ, aV, d0, d1, d2, d3 int32
	var d4, he, bK, hf, am, d5, d6, hg, hh, hi, d7, p, d8, d9, ea, hj int32
	var hk, hl, hm, hn, ho, hp, an, hq, hr, bL, bM, eb, ec, ed, ee, K int32
	var ef, eg, ao, h, eh, ei, ej, ek, el, em, en, hs, ht, eo, ep, aW int32
	var eq, hu, er, bN, es, et, ap, hv, hw, hx, hy, bO, eu, ev, ew, hz int32
	var hA, hB, aX, ex, bP, ey, ez, eA, bQ, aq, ar, eB, eC, l, eD, eE int32
	var hC, bR, y, as, eF, hD, hE, eG, eH, eI, eJ, eK, z, v, eL, eM int32
	var eN, eO, hF, aY, eP, eQ, eR, eS, eT, eU, hG, eV, eW, hH, hI, hJ int32
	var bS, bT, eX, aZ, a0, bU, bV, a1, a2, a3, L, eY, eZ, e0, hK, e1 int32
	var e2, hL, hM, hN, N, e3, at, au, av, aw, ax, ay, az, e4, e5, bW int32
	var bX, e6, aA, aB, aC, aD, aE, aF, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, O, P, Q, R, S, T, a4, a5, a6, a7, a8, a9, fh, fi int32
	var A, B, C, D, E, fj, fk, U, V, W, X, ba, bb, bc, bd, fl int32
	var fm, be, bf, bg, fn, bh, bi, bj, fo, aG, aH, F, fp, fq, fr, fs int32
	var bk, bl, ft, fu, G, bm, fv, fw, fx, aI int32
	var hO int64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f2, f5, hn, hy, hB, hJ, hN
	bY = 0
	fy = m.G0
	b = fy - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	fz = m.G1
	hO = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hO
	if l3 == bY {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 75027
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 98896
	fH = m.G10
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aL+98279, b+112)
	a = m.M
a:
	fx = m.G1
	Fn7966(m, fx+75000, 1686, fx+1698)
	a = m.M
	aI = 0
f:
	m.G0 = b + 176
	return aI
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bm == 0 {
		aI = G
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		aI = G
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		aI = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aI = G
	goto f
L:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		G = bl
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		G = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	G = bl
	goto g
h:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if F == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if aG == 0 {
		G = aH
		goto g
	}
	bk = aG
	bl = aH
	goto L
i:
	fo = m.G1
	Fn7966(m, fo+75000, bj, fo+1698)
	a = m.M
	aG = bh
	aH = 0
	F = bi
	goto h
t:
	bh = i
	bi = 0
	bj = 1691
	goto i
j:
	fn = m.G1
	Fn7966(m, fn+75000, bg, fn+1698)
	a = m.M
	aG = be
	aH = 0
	F = bf
	goto h
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	be = ba
	bf = bb
	bg = bd
	goto j
c:
	if W == 0 {
		be = U
		bf = V
		bg = X
		goto j
	}
	ba = U
	bb = V
	bc = W
	bd = X
	goto N
k:
	if B == 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = A
	V = C
	W = D
	X = E
	goto c
O:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a5
	B = a6
	C = a7
	D = a8
	E = a9
	goto k
d:
	if O == 0 {
		A = P
		B = Q
		C = R
		D = S
		E = T
		goto k
	}
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
	a9 = T
	goto O
P:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	O = fa
	P = fb
	Q = fc
	R = fe
	S = ff
	T = fg
	goto d
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = 0
		T = aF
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	e9 = 0
	if e8 != 0 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = e9
		T = aF
		goto d
	}
	fa = aA
	fb = aB
	fc = aC
	fd = aD
	fe = aE
	ff = e9
	fg = aF
	goto P
v:
	e6 = 0
	aA = e6
	aB = i
	aC = e6
	aD = g
	aE = bW
	aF = bX
	goto u
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e4 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e5
	if e5 != 0 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	fa = at
	fb = au
	fc = av
	fd = aw
	fe = ax
	ff = ay
	fg = az
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hK = Fn8220(m)
	a = m.M
	if hK != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eY
	e1 = m.G1
	if w != 0 {
		goto aS
	}
	e2 = 24710
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1 + e2
	hL = m.G25
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, e1+49421, b+96)
	a = m.M
aR:
	N = 0
	e3 = 1691
	if w == N {
		bh = i
		bi = N
		bj = e3
		goto i
	}
	at = N
	au = i
	av = N
	aw = w
	ax = N
	ay = N
	az = e3
	goto w
b:
	bh = d
	bi = e
	bj = L
	goto i
S:
	L = 1692
	goto b
l:
	aA = 0
	aB = d
	aC = a1
	aD = a2
	aE = e
	aF = a3
	goto u
x:
	a1 = bU
	a2 = j
	a3 = bV
	goto l
T:
	bU = 0
	bV = 1694
	goto x
aU:
	dM = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[136])))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[138])))
	gW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bG, gW)
	a = m.M
	if al == 0 {
		goto aV
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dN {
		u = al
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dN + 1
	u = al
U:
	g0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[139])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if dR == 0 {
		goto aW
	}
	bH = 1697
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+15237)
	a = m.M
	if g3 == 0 {
		goto aX
	}
	aZ = 0
	a0 = bH
y:
	a4 = u
	a5 = d
	a6 = aZ
	a7 = e
	a8 = 0
	a9 = a0
	goto O
V:
	gy = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[140])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dg == 0 {
		goto aY
	}
	gA = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	j = gA
aZ:
	if j != 0 {
		goto a0
	}
	L = 1694
	goto b
m:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if aQ == 0 {
		goto aU
	}
	goto V
a1:
	db = 0
	gx = m.Env.PyObject_RichCompare(m, f, c5, int32(3))
	a = m.M
	dc = Fn8148(m, gx)
	a = m.M
	if db <= dc {
		aQ = dc
		goto m
	}
	a1 = db
	a2 = f
	a3 = 1693
	goto l
z:
	aQ = 1
	goto m
e:
	if ai == 64 {
		aQ = ag
		goto m
	}
	goto z
a2:
	if bB == 0 {
		goto a3
	}
	if ah&64 != 0 {
		goto a4
	}
	c9 = 28
a5:
	da = f + c9
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(da)))
	ai = gw
	goto e
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
	ai = gu
	goto e
a8:
	if bB == 0 {
		goto a9
	}
	if ah&64 != 0 {
		goto ba
	}
	c8 = 28
bb:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f+c8))))
	ai = gq
	goto e
X:
	L = 1693
	goto b
Y:
	if c4 == 0 {
		goto V
	}
	ag = 0
	f = Fn8133(m, d, ag, ag)
	a = m.M
	if f == ag {
		goto X
	}
	gj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[141])))
	if f == c5 {
		aQ = ag
		goto m
	}
	gk = m.G5
	if f == gk {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G17
	if gl != gm {
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gn != 1 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = ah & 32
	c6 = int32(uint32(ah)>>2) & 7
	if c6 == 1 {
		goto a8
	}
	if c6 != 2 {
		goto a2
	}
	if bB == 0 {
		goto a7
	}
	if ah&64 != 0 {
		goto bc
	}
	c7 = 28
bd:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(f+c7))))
	ai = gp
	goto e
A:
	c3 = m.G1
	Fn7966(m, c3+75000, 1690, c3+1698)
	a = m.M
	bk = i
	bl = 0
	goto L
B:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G43
	if fN == fO {
		goto be
	}
	Z = q
	cc = b + 172
	H = 0
	cd = -2147483648
bf:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	c = Fn7958(m, Z, cc, cd)
	a = m.M
	if H == ce {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	if c == 0 {
		goto A
	}
	cj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[136])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[142])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bt, fQ)
	a = m.M
	if aa == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		r = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	r = aa
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fV = m.G43
	if fU == fV {
		goto bh
	}
	ab = r
	cr = b + 172
	I = 0
	cs = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	g = Fn7958(m, ab, cr, cs)
	a = m.M
	if I == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if g == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G21
	if cx == fW {
		goto bj
	}
	fX = m.G20
	if cx != fX {
		goto bk
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ac = cy
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		cB = cz
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fY
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cC <= 1073741823 {
		bz = bw
		cJ = cC
		cK = aM
		goto ad
	}
	ad = bw
	ae = aM
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		d = ad
		e = ae
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cS = ad
		cT = g
		cU = ae
		goto af
	}
	d = ad
	e = ae
n:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G20
	if f9 != ga {
		goto bm
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX <= aO {
		goto ah
	}
	if aO <= cX>>1 {
		goto ah
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aO<<2))) = e
o:
	gf = m.G31
	if d == gf {
		goto ai
	}
	gg = m.G30
	if d == gg {
		goto ai
	}
	gh = m.G5
	if d != gh {
		goto bo
	}
ai:
	gi = m.G31
	c4 = base.B2i32(d == gi)
	goto Y
bp:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bq
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, b6, fL)
	a = m.M
	if fM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	b7 = Fn7969(m, bq)
	a = m.M
	if b7 == 0 {
		goto A
	}
	q = b7
	goto B
br:
	if x == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
bs:
	b2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[136])))
	bq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[137])))
	fG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bq, fG)
	a = m.M
	if Y == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		q = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3 + 1
	q = Y
	goto B
J:
	if l2 != 1 {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	i = aK
	goto E
K:
	bp = 0
	fA = m.G1
	fB = Fn8112(m, l3, l1+l2<<2, b+168, bp, b+164, l2, bn, fA+75027, bp)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fB < bp {
		goto br
	}
	if l2 != 0 {
		i = x
		goto E
	}
	if x != 0 {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ + 75027
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ + 98896
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aJ+98279, b+144)
	a = m.M
	goto a
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	goto K
be:
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
bw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	Z = br
	cc = b + 168
	H = bs
	cd = 1
	goto bf
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bx
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cl, fS)
	a = m.M
	if fT == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cm = Fn7969(m, bt)
	a = m.M
	if cm == 0 {
		goto t
	}
	r = cm
	goto aa
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
by:
	co = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = co + 1
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	ab = bu
	cr = b + 168
	I = bv
	cs = 2
	goto bi
af:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	d = cS
	e = cU
	goto n
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	w = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto bB
	}
	eY = 0
	goto Q
am:
	bW = 0
	bX = 1691
	goto v
bk:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bA
	}
	goto am
ad:
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
	ad = bz
	ae = cK
	goto ae
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cH + 1
bD:
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= cI {
		ad = by
		ae = aN
		goto ae
	}
	bz = by
	cJ = cI
	cK = aN
	goto ad
ac:
	if ac < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fZ = m.G1
	f0 = m.G25
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+98363, b+64)
	a = m.M
	goto am
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bC
	}
	ac = cD
	goto ac
bE:
	bx = 0
	cE = 1691
	if ac < bx {
		bW = bx
		bX = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cF = m.G1
	if ac == 1 {
		goto bF
	}
	cG = 24710
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF + cG
	f3 = m.G25
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, cF+49421, b+80)
	a = m.M
	bW = bx
	bX = cE
	goto v
bF:
	cG = 98896
	goto bG
bB:
	af = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if af == 0 {
		eY = 1
		goto Q
	}
	cP = 0
	f7 = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn8223(m, f7, 2)
	a = m.M
	if !(cP <= f8) {
		at = af
		au = i
		av = k
		aw = w
		ax = cP
		ay = 0
		az = 1691
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		d = af
		e = w
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		d = af
		e = w
		goto n
	}
	cS = af
	cT = k
	cU = w
	goto af
bm:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cZ = 0
	aP = m.Env.PyObject_VectorcallMethod(m, ge, b+168, int32(-2147483646), cZ)
	a = m.M
	if aP == cZ {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ah:
	gc = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= gc {
		goto o
	}
	goto S
bo:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c4 = c2
		goto Y
	}
	goto X
bc:
	c7 = 20
	goto bd
a9:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	ai = gs
	goto e
ba:
	c8 = 20
	goto bb
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	da = gv
	goto a6
a4:
	c9 = 20
	goto a5
aY:
	gB = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	j = gB
	goto aZ
a0:
	dh = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[136])))
	bC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[144])))
	gD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bC, gD)
	a = m.M
	if aj == 0 {
		goto bH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		s = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = di + 1
	s = aj
an:
	gH = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[145])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dm == 0 {
		goto bI
	}
	gJ = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = gJ
bJ:
	bD = 1694
	if t == 0 {
		bU = s
		bV = bD
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gM = m.G43
	if gL == gM {
		goto bK
	}
	ak = t
	J = 0
	dt = b + 172
	du = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	n = Fn7958(m, ak, dt, du)
	a = m.M
	if J == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	if n != 0 {
		goto bM
	}
	bU = 0
	bV = bD
	goto x
bH:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bN
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dj, gF)
	a = m.M
	if gG == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dk = Fn7969(m, bC)
	a = m.M
	if dk == 0 {
		goto T
	}
	s = dk
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = gK
	goto bJ
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
bO:
	dq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dq {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dq + 1
bP:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	ak = bE
	J = bF
	dt = b + 168
	du = 2
	goto bL
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G20
	if gP != gQ {
		goto bQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dz <= aR {
		goto ar
	}
	if aR <= dz>>1 {
		goto ar
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dA + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gR+aR<<2))) = n
p:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aT != 0 {
		goto bS
	}
	L = 1696
	goto b
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
au:
	aA = n
	aB = d
	aC = dD
	aD = j
	aE = e
	aF = bD
	goto u
bQ:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	dC = 0
	aS = m.Env.PyObject_VectorcallMethod(m, gU, b+168, int32(-2147483646), dC)
	a = m.M
	if aS != 0 {
		goto bT
	}
	dD = dC
	goto au
ar:
	dB = 0
	gS = m.Env.PyList_Append(m, j, n)
	a = m.M
	if gS < dB {
		dD = dB
		goto au
	}
	goto p
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d
	aG = d
	aH = aT
	F = e
	goto h
av:
	L = 1697
	goto b
aV:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bW
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dO, gY)
	a = m.M
	if gZ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dP = Fn7969(m, bG)
	a = m.M
	if dP == 0 {
		goto av
	}
	u = dP
	goto U
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G20
	if g8 != g9 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dX <= aU {
		goto ay
	}
	if aU <= dX>>1 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+aU<<2))) = o
q:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	d4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[136])))
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[147])))
	hf = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, he, bK, hf)
	a = m.M
	if am == 0 {
		goto bZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		p = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d5 + 1
	p = am
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if d9 == 0 {
		goto b0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea != 0 {
		goto b1
	}
b0:
	hj = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = m.G1
	hl = m.G10
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+67404, b)
	a = m.M
b2:
	ba = d
	bb = e
	bc = p
	bd = 1698
	goto N
aW:
	dT = 0
	dU = m.Env.PyObject_Call(m, u, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto aw
	}
	aZ = dT
	a0 = 1697
	goto y
aX:
	bI = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, u, dQ, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto aw
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		aZ = bI
		a0 = bH
		goto y
	}
	g5 = m.G1
	g6 = m.G12
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+46857)
	a = m.M
	aZ = bI
	a0 = bH
	goto y
aB:
	a1 = eX
	a2 = o
	a3 = 1697
	goto l
bX:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, hd, b+168, int32(-2147483646), bJ)
	a = m.M
	if aV == bJ {
		eX = bJ
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto q
ay:
	dZ = 0
	hb = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dZ <= hb {
		goto q
	}
	eX = dZ
	goto aB
G:
	L = 1698
	goto b
bZ:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b3
	}
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d6, hh)
	a = m.M
	if hi == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	d7 = Fn7969(m, bK)
	a = m.M
	if d7 == 0 {
		goto G
	}
	p = d7
	goto aA
b4:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hr = m.G43
	if hq == hr {
		goto b5
	}
	K = 0
	ef = b + 172
	eg = -2147483647
	ao = p
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	h = Fn7958(m, ao, ef, eg)
	a = m.M
	if K == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto aD
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = em
	if em != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	if h == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G21
	if en == hs {
		goto b7
	}
	ht = m.G20
	if en != ht {
		goto b8
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eo != 2 {
		ap = eo
		goto aE
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		er = ep
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eq + 1
	hu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = hu
b9:
	bN = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bN)))
	if es <= 1073741823 {
		ez = es
		eA = aW
		bQ = bN
		goto aF
	}
	aq = aW
	ar = bN
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		z = aq
		v = ar
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC == 0 {
		eI = h
		eJ = aq
		eK = ar
		goto aH
	}
	z = aq
	v = ar
r:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	hF = Fn8211(m, c, z)
	a = m.M
	if hF != -1 {
		goto ca
	}
	eR = 1699
cb:
	bh = v
	bi = z
	bj = eR
	goto i
b1:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[148])))
	an = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, hp)
	a = m.M
	if an != 0 {
		goto b4
	}
	goto b2
b5:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eb + 1
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto aK
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	K = bM
	ef = b + 168
	eg = 2
	ao = bL
	goto b6
I:
	a1 = bS
	a2 = h
	a3 = bT
	goto l
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	hG = Fn8220(m)
	a = m.M
	if hG != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eV = m.G1
	if y != 0 {
		goto cf
	}
	eW = 24710
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eV+49421, b+48)
	a = m.M
ce:
	U = d
	V = e
	W = y
	X = 1698
	goto c
aH:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = eJ
	v = eK
	goto r
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	y = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto ci
	}
	eS = 0
	goto aL
aO:
	bS = 0
	bT = 1698
	goto I
b8:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l != 0 {
		goto ch
	}
	goto aO
aF:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ez + 1
	aq = eA
	ar = bQ
	goto aG
cj:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
ck:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= ey {
		aq = aX
		ar = bP
		goto aG
	}
	ez = ey
	eA = aX
	bQ = bP
	goto aF
aE:
	if ap < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	hv = m.G1
	hw = m.G25
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+98363, b+16)
	a = m.M
	goto aO
b7:
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if et == 2 {
		goto cj
	}
	ap = et
	goto aE
cl:
	bO = 0
	eu = 1698
	if ap < bO {
		bS = bO
		bT = eu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	ev = m.G1
	if ap == 1 {
		goto cm
	}
	ew = 24710
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ev + ew
	hz = m.G25
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ev+49421, b+32)
	a = m.M
	bS = bO
	bT = eu
	goto I
cm:
	ew = 98896
	goto cn
ci:
	as = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if as == 0 {
		eS = 1
		goto aL
	}
	eF = 0
	hD = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hE = Fn8223(m, hD, 2)
	a = m.M
	if !(eF <= hE) {
		at = l
		au = d
		av = eF
		aw = as
		ax = e
		ay = y
		az = 1698
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eG {
		z = y
		v = as
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		z = y
		v = as
		goto r
	}
	eI = l
	eJ = y
	eK = as
	goto aH
ca:
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY == 0 {
		eR = 1700
		goto cb
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
co:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = v
	aG = v
	aH = aY
	F = z
	goto h
cf:
	eW = 98896
	goto cg
aS:
	e2 = 98896
	goto aT
}
func Fn8937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, A, fs, ag, aX, aY, bL, aZ, bM, a0, bN, a1, bO, a2, bP int32
	var a3, bQ, a4, bR, a5, bS, a6, bT, a7, bU, a8, ft, fu, fv, fw, a9 int32
	var bV, bW, fx, ah, bX, ai, bY, fy, bZ, fz, b0, aj, b1, fA, b2, fB int32
	var b3, ak, b4, fC, b5, fD, b6, al, b7, fE, b8, fF, b9, am, ca, fG int32
	var cb, fH, cc, an, cd, fI, ce, fJ, cf, ao, fK, ba, fL, bb, cg, bc int32
	var ch, bd, ci, be, cj, bf, ck, bg, cl, bh, cm, bi, cn, bj, co, bk int32
	var cp, fM, fN, bl, cq, cr, fO, ap, cs, bm, ct, fP, cu, fQ, cv, bn int32
	var cw, fR, cx, fS, cy, bo, cz, fT, cA, fU, cB, bp, cC, fV, cD, fW int32
	var cE, bq, cF, fX, cG, fY, cH, br, cI, fZ, cJ, f0, cK, J, f1, cL int32
	var cM, f2, f3, f4, g, c, K, L, N, O, P, f5, f6, d, cN, cO int32
	var cP, f7, bs, f8, Q, cQ, cR, f9, ga, gb, cS, o, gc, gd, bt, bu int32
	var cT, cU, cV, cW, R, B, cX, cY, ge, gf, aq, cZ, c0, c1, c2, c3 int32
	var c4, c5, gg, bv, gh, S, c6, c7, gi, gj, gk, c8, p, gl, c9, gm int32
	var da, gn, gp, l, ar, db, dc, dd, gq, gr, h, de, bw, df, dg, dh int32
	var gs, di, gt, dj, gu, gv, f, dk, dl, dm, gw, bx, gx, T, dn, do int32
	var gy, gz, gA, dp, n, gB, dq, gC, dr, gD, gE, C, ds, gF, gG, by int32
	var bz, dt, du, dv, dw, dx, U, D, dy, e, dz, dA, dB, dC, dD, dE int32
	var dF, gH, gI, dG, dH, as, dI, gJ, dJ, bA, dK, dL, V, gK, gL, gM int32
	var gN, dM, dN, gO, gP, gQ, at, dO, bB, dP, dQ, bC, dR, W, X, dS int32
	var dT, i, dU, dV, gR, bD, r, Y, dW, gS, gT, dX, dY, dZ, d0, d1 int32
	var j, k, d2, d3, d4, gU, gV, au, d5, d6, d7, d8, d9, gW, ea, gX int32
	var x, eb, gY, gZ, av, ec, ed, ee, ef, eg, eh, ei, g0, g1, g2, ej int32
	var g3, bE, g4, Z, ek, el, g5, g6, g7, em, q, g8, g9, bF, bG, en int32
	var eo, ep, eq, aa, E, er, es, aw, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ax, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, bH, eV, ha, eW, eX, hb, hc, hd, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, eY, eZ, ab, ac, ad int32
	var aM, ae, y, e0, e1, e2, bI, e3, e4, e5, e6, F, G, H, I, e7 int32
	var s, t, u, v, w, e8, e9, aN, aO, z, aP, fa, fb, aQ, fc, aR int32
	var aS, fd, fe, ff, fg, fh, bJ, aT, fi, fj, fk, fl, aU, he, hf, hg int32
	var aV, bK, aW, fm, fn, fo, fp, fq int32
	var af, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = f1, f4, gN, gQ, hd, hg
	fr = m.G0
	b = fr - 208
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	A = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fs
	hh = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	if l3 == 0 {
		goto t
	}
	ag = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < ag {
		aV = ag
		goto g
	}
	if aX == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 10259
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24710
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cL = J + 5792
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if l2 < 2 {
		goto aB
	}
	cM = 10
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, J+98279, b)
	a = m.M
	aV = 0
g:
	bK = aV
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(b+160+bK)))
	if aW == 0 {
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
h:
	fo = bK + 4
	if fo != 40 {
		bK = fo
		goto aD
	}
	fp = m.G1
	Fn8843(m, fp+10238, 172, fp+1735)
	a = m.M
	fq = 0
aE:
	m.G0 = b + 208
	return fq
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU + 10259
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU + 24710
	he = m.G10
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, aU+98279, b+80)
	a = m.M
	aV = ag
	goto g
b:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
aG:
	cP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[157])))
	bs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[158])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bs, f8)
	a = m.M
	if Q == 0 {
		goto aH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		o = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ + 1
	o = Q
F:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gd = m.G43
	if gc == gd {
		goto aI
	}
	R = o
	B = 0
	cX = b + 112 | 4
	cY = -2147483644
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f5
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	aq = Fn8842(m, R, cX, cY)
	a = m.M
	if B == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if aq == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto H
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	c5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[157])))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[160])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if S == 0 {
		goto aK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		p = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	p = S
I:
	gl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[161])))
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if da == 0 {
		goto aL
	}
	gn = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	l = gn
aM:
	if l != 0 {
		goto aN
	}
	ar = 0
	eJ = g
	eK = c
	ax = p
	eL = ar
	eM = 177
	eN = ar
	eO = ar
	eP = ar
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ay = eK
	az = eN
	aA = eL
	aB = eO
	aC = eM
	aD = eJ
	aE = eP
K:
	if az == 0 {
		ab = ay
		ac = aA
		ad = aB
		aM = aC
		ae = aD
		y = aE
		goto k
	}
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aF
	ac = aH
	ad = aI
	aM = aJ
	ae = aK
	y = aL
k:
	if y == 0 {
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto l
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	e2 = m.G1
	Fn8843(m, e2+10238, aM, e2+1735)
	a = m.M
	bI = 0
	if ac == bI {
		aN = ab
		aO = bI
		z = ad
		aP = ae
		goto m
	}
	s = ab
	t = bI
	u = ac
	v = ad
	w = ae
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aN = s
	aO = t
	z = v
	aP = w
m:
	if z == 0 {
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto n
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aR = aP
	aS = aN
	fd = aO
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	bJ = 0
aR:
	aT = *(*int32)(unsafe.Add(a, uint32(b+160+bJ)))
	if aT == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	fk = bJ + 4
	if fk != 40 {
		bJ = fk
		goto aR
	}
	fq = fd
	goto aE
t:
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto aS
	default:
		goto ay
	}
u:
	a8 = 0
	ft = m.G1
	fu = Fn8889(m, l3, l1+l2<<2, b+112, a8, b+160, l2, aX, ft+10259, a8)
	a = m.M
	if fu < a8 {
		aV = ag
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fv != 0 {
		goto aT
	}
	fw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[155])))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW != 0 {
		ai = bW
		goto aV
	}
	fx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[156])))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bY != 0 {
		aj = bY
		goto aX
	}
	fy = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bZ {
		goto aY
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bZ + 1
aY:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aj = b0
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1 != 0 {
		ak = b1
		goto aZ
	}
	fA = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < b2 {
		goto a0
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = b2 + 1
a0:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b3
	ak = b3
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b4 != 0 {
		al = b4
		goto a1
	}
	fC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto a2
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
a2:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	al = b6
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 != 0 {
		am = b7
		goto a3
	}
	fE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < b8 {
		goto a4
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = b8 + 1
a4:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	am = b9
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ca != 0 {
		an = ca
		goto a5
	}
	fG = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cb {
		goto a6
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cb + 1
a6:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cc
	an = cc
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd != 0 {
		ao = cd
		goto a7
	}
	fI = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ce {
		goto a8
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ce + 1
a8:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	ao = cf
a7:
	if 1 < uint32(l2) {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if fK == 0 {
		fl = l2
		goto E
	}
	ba = l2 + 1
	if ba == 2 {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+160+ba<<2)))
	if fL == 0 {
		fl = ba
		goto E
	}
	g = ai
	c = aj
	K = ao
	L = ak
	N = al
	O = am
	P = an
	goto b
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto v
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto w
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto x
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto y
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bO + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	goto A
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a0
	goto B
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bM + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	goto C
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	goto D
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fM != 0 {
		goto bl
	}
	fN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[155])))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cr != 0 {
		bm = cr
		goto bn
	}
	fO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[156])))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bm = ap
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct != 0 {
		bn = ct
		goto bp
	}
	fP = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cu {
		goto bq
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cu + 1
bq:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	bn = cv
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cw != 0 {
		bo = cw
		goto br
	}
	fR = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cx {
		goto bs
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx + 1
bs:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	bo = cy
br:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cz != 0 {
		bp = cz
		goto bt
	}
	fT = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cA {
		goto bu
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA + 1
bu:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	bp = cB
bt:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cC != 0 {
		bq = cC
		goto bv
	}
	fV = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cD {
		goto bw
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cD + 1
bw:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	bq = cE
bv:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cF != 0 {
		br = cF
		goto bx
	}
	fX = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cG {
		goto by
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = cG + 1
by:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	br = cH
bx:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cI != 0 {
		g = bm
		c = bn
		K = cI
		L = bo
		N = bp
		O = bq
		P = br
		goto b
	}
	fZ = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cJ {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cK
	g = bm
	c = bn
	K = cK
	L = bo
	N = bp
	O = bq
	P = br
	goto b
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	goto N
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	goto O
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	goto P
R:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ck {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	goto Q
S:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	goto R
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ci {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ci + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	goto S
U:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ch {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	goto T
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	goto U
az:
	cL = J + 6863
	goto aA
aB:
	cM = 2
	goto aC
d:
	fc = m.G1
	Fn8843(m, fc+10238, aQ, fc+1735)
	a = m.M
	aR = g
	aS = c
	fd = 0
	goto aQ
j:
	aQ = 175
	goto d
aH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bI
	}
	f9 = m.G11
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cR, ga)
	a = m.M
	if gb == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cS = Fn8849(m, bs)
	a = m.M
	if cS == 0 {
		goto j
	}
	o = cS
	goto F
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cT + 1
bJ:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cU + 1
bK:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = bt
	B = bu
	cX = b + 112
	cY = 5
	goto aJ
aK:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto W
	}
	gi = m.G11
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c7, gj)
	a = m.M
	if gk != 0 {
		goto bL
	}
	aQ = 177
	goto d
W:
	c8 = Fn8849(m, bv)
	a = m.M
	if c8 != 0 {
		p = c8
		goto I
	}
	aQ = 177
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aL:
	gp = m.Env.PyObject_GetAttr(m, p, c9)
	a = m.M
	l = gp
	goto aM
a:
	e7 = m.G1
	Fn8843(m, e7+10238, F, e7+1735)
	a = m.M
	s = G
	t = 0
	u = h
	v = H
	w = I
	goto c
X:
	F = 179
	G = c
	H = 0
	I = f
	goto a
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	e5 = m.G1
	Fn8843(m, e5+10238, 179, e5+1735)
	a = m.M
	e6 = 0
	s = c
	t = e6
	u = h
	v = e6
	w = f
	goto c
Z:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	bH = 0
	eV = 179
	ha = Fn8922(m)
	a = m.M
	if ha == bH {
		goto bM
	}
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
p:
	F = 183
	G = j
	H = k
	I = f
	goto a
aN:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = m.Env.PyObject_VectorcallMethod(m, gr, b+112, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto q
	}
	bw = de + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dg = bw
		goto bO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto q
	}
	dg = df
bO:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if h == 0 {
		aQ = 177
		goto d
	}
	gs = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[163])))
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dj == 0 {
		goto bP
	}
	gu = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	f = gu
bQ:
	if f != 0 {
		goto bR
	}
	F = 178
	G = c
	H = 0
	I = g
	goto a
bP:
	gv = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	f = gv
	goto bQ
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ac
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	dm = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[157])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[164])))
	gx = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bx, gx)
	a = m.M
	if T == 0 {
		goto bS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		n = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dn + 1
	n = T
ad:
	gB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[165])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dr == 0 {
		goto bT
	}
	gD = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, d, dq)
	a = m.M
	C = gD
bU:
	if C != 0 {
		goto bV
	}
	ds = 0
	aF = c
	aG = n
	aH = h
	aI = ds
	aJ = 179
	aK = f
	aL = ds
	goto aP
bS:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bW
	}
	gy = m.G11
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, do, gz)
	a = m.M
	if gA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dp = Fn8849(m, bx)
	a = m.M
	if dp == 0 {
		goto X
	}
	n = dp
	goto ad
bT:
	gE = m.Env.PyObject_GetAttr(m, d, dq)
	a = m.M
	C = gE
	goto bU
bV:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G43
	if gF == gG {
		goto bX
	}
	dx = b + 112 | 4
	U = n
	D = 0
	dy = -2147483644
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	e = Fn8842(m, U, dx, dy)
	a = m.M
	if D == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if e != 0 {
		goto bZ
	}
	F = 179
	G = c
	H = 0
	I = f
	goto a
bX:
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dt {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
b0:
	du = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	dx = b + 112
	U = by
	D = bz
	dy = 5
	goto bY
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G21
	if dF == gH {
		goto b2
	}
	gI = m.G20
	if dF != gI {
		goto b3
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dG != 2 {
		V = dG
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		dJ = dH
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = gJ
b4:
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dK <= 1073741823 {
		dQ = as
		bC = bA
		dR = dK
		goto ai
	}
	W = as
	X = bA
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		j = W
		k = X
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		dZ = e
		d0 = W
		d1 = X
		goto ak
	}
	j = W
	k = X
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	au = m.Env.PyObject_VectorcallMethod(m, gV, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if au != 0 {
		goto b6
	}
	F = 180
	G = j
	H = k
	I = f
	goto a
an:
	eJ = f
	eK = eD
	ax = eE
	eL = h
	eM = eF
	eN = eG
	eO = eH
	eP = eI
	goto aO
ak:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	j = d0
	k = d1
	goto f
b3:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	r = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r != 0 {
		goto b7
	}
	eS = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
	W = dQ
	X = bC
	goto aj
b8:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
b9:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dP {
		W = at
		X = bB
		goto aj
	}
	dQ = at
	bC = bB
	dR = dP
	goto ai
ah:
	if V < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gK = m.G1
	gL = m.G25
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, gK+98363, b+32)
	a = m.M
	goto e
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dL == 2 {
		goto b8
	}
	V = dL
	goto ah
ca:
	if V < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	dM = m.G1
	if V == 1 {
		goto cb
	}
	dN = 24710
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM + dN
	gO = m.G25
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, dM+49421, b+48)
	a = m.M
	goto e
cb:
	dN = 98896
	goto cc
b7:
	Y = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		eS = 1
		goto Z
	}
	dW = 0
	gS = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gT = Fn8925(m, gS)
	a = m.M
	if !(dW <= gT) {
		eD = c
		eE = Y
		eF = 179
		eG = r
		eH = dW
		eI = i
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		j = r
		k = Y
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		j = r
		k = Y
		goto f
	}
	dZ = i
	d0 = r
	d1 = Y
	goto ak
b6:
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	gW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	ea = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	x = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[167])))
	if x == 0 {
		goto ce
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
cf:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[168])))
	av = m.Env.PyObject_VectorcallMethod(m, gZ, b+112, int32(-2147483645), x)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if av != 0 {
		goto cg
	}
	eg = m.G1
	Fn8843(m, eg+10238, 181, eg+1735)
	a = m.M
	s = j
	t = 0
	u = h
	v = k
	w = f
	goto c
ce:
	eC = 0
	eD = j
	eE = d
	eF = 181
	eG = eC
	eH = k
	eI = eC
	goto an
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[169])))
	g2 = m.Env.PyObject_SetItem(m, d, g1, j)
	a = m.M
	if !(0 <= g2) {
		F = 182
		G = j
		H = k
		I = f
		goto a
	}
	ej = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[157])))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[170])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if Z == 0 {
		goto ch
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		q = Z
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ek + 1
	q = Z
at:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G43
	if g8 == g9 {
		goto ci
	}
	aa = q
	E = 0
	er = -2147483643
	es = b + 112 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aw = Fn8842(m, aa, es, er)
	a = m.M
	if E == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	if aw == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA <= 1073741823 {
		goto ck
	}
	s = j
	t = ez
	u = h
	v = k
	w = f
	goto c
ch:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cl
	}
	g5 = m.G11
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, el, g6)
	a = m.M
	if g7 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	em = Fn8849(m, bE)
	a = m.M
	if em == 0 {
		goto p
	}
	q = em
	goto at
ci:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < en {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = en + 1
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eo + 1
cn:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	aa = bF
	E = bG
	er = 6
	es = b + 112
	goto cj
ck:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	s = j
	t = eB
	u = h
	v = k
	w = f
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if r != 0 {
		goto co
	}
	eX = 24710
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hb = m.G25
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, eW+49421, b+64)
	a = m.M
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
co:
	eX = 98896
	goto cp
}
