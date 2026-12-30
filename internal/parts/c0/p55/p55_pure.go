//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p54"
	"unsafe"
)

func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 122975
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, au+122397, b)
	a = m.M
c:
	eU = m.G1
	Fn1219(m, eU+105824, 330, eU+2805)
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
	Fn1195(m, O)
	a = m.M
	Fn1195(m, N)
	a = m.M
	Fn1195(m, L)
	a = m.M
	Fn1195(m, Q)
	a = m.M
	eN = m.G1
	Fn1219(m, eN+105824, P, eN+2805)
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
	eY = Fn1314(m, l3, l1+l2<<2, b+64, a2, b+60, l2, a0, eX+106022, a2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 122975
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, as+122397, b+32)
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
	eo = Fn1332(m, aS, iQ)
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
	bF = Fn1331(m, b+64, 4, iV+iW+bE, et<<(uint(eu)%32)>>(uint(ev)%32)+int32(uint32(et)>>(uint(bE)%32))&ew|(es<<(uint(eu)%32)>>(uint(ev)%32)+int32(uint32(es)>>(uint(bE)%32))&ew))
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
	cb = Fn1224(m, a6)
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
	cj = Fn1224(m, a7)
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
	aJ = Fn1331(m, b+64, 4, hO+hP+bp, dF<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dF)>>(uint(bp)%32))&dI|(dE<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dE)>>(uint(bp)%32))&dI))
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
	aC = Fn1331(m, b+64, 6, gR+gS+gT+3, c4<<(uint(bf)%32)>>(uint(bg)%32)+int32(uint32(c4)>>(uint(bh)%32))&bi|(c3<<(uint(bf)%32)>>(uint(bg)%32)+int32(uint32(c3)>>(uint(bh)%32))&bi)|(c5<<(uint(bf)%32)>>(uint(bg)%32)+int32(uint32(c5)>>(uint(bh)%32))&bi))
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
	aN = Fn1331(m, b+64, 4, io+ip+bt, dX<<(uint(dY)%32)>>(uint(dZ)%32)+int32(uint32(dX)>>(uint(bt)%32))&d0|(dW<<(uint(dY)%32)>>(uint(dZ)%32)+int32(uint32(dW)>>(uint(bt)%32))&d0))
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
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, fs, b, b6, aD, ba, b7, bb, b8, bc, b9, ft, fu, bd, ca, be int32
	var bf, bg, bh, cb, bi, cc, bj, fv, cd, ce, cf, bk, cg, fw, bl, ch int32
	var ci, fx, cj, fy, aE, ck, aF, cl, fz, cm, fA, cn, aG, co, bm, bn int32
	var cp, fB, cq, cr, bo, A, B, fC, fD, fE, fF, cs, aH, ct, cu, aI int32
	var cv, bp, bq, br, cw, fG, aJ, cx, bs, fH, cy, fI, cz, L, c, cA int32
	var fJ, bt, fK, N, cB, C, fL, cC, cD, cE, fM, fN, fO, cF, fP, fQ int32
	var fR, cG, j, fS, cH, fT, cI, fU, fV, d, cJ, cK, cL, O, fW, cM int32
	var fX, fY, bu, cN, fZ, bv, cO, bw, k, f0, f1, f2, f3, f4, aK, cP int32
	var cQ, f5, cR, f6, aL, bx, cS, cT, cU, cV, cW, P, cX, by, bz, bA int32
	var f7, f8, bB, cY, f9, bC, cZ, ga, bD, c0, bE, l, gb, gc, gd, ge int32
	var gf, aM, c1, c2, gg, gh, gi, gj, gk, c3, gl, c4, bF, gm, gn, gp int32
	var c5, c6, gq, gr, gs, gt, c7, gu, gv, gw, gx, n, gy, gz, gA, gB int32
	var gC, aN, c8, c9, bG, bH, u, da, gD, gE, bI, e, db, dc, gF, gG int32
	var dd, gH, gI, de, gJ, gK, Q, df, dg, dh, gL, o, gM, di, gN, bJ int32
	var gO, dj, p, gP, gQ, gR, gS, gT, aO, dk, dl, gU, R, bK, dm, bL int32
	var dn, do, dp, dq, S, dr, bM, bN, bO, gV, gW, bP, ds, gX, gY, T int32
	var gZ, g0, U, dt, aP, du, g1, dv, g2, bQ, g3, V, dw, dx, g4, g5 int32
	var g6, dy, q, g7, g8, bR, bS, dz, dA, dB, dC, v, dD, y, dE, g9 int32
	var ha, bT, hb, hc, z, dF, aQ, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var hd, bU, he, W, dP, dQ, hf, hg, hh, dR, dS, aR, g, dT, hi, bV int32
	var hj, X, dU, dV, hk, hl, hm, dW, r, dX, dY, dZ, d0, hn, ho, hp int32
	var hq, i, d1, d2, d3, d4, hr, hs, bW, bX, d5, d6, d7, d8, d9, D int32
	var Y, ea, w, eb, ec, ed, ee, ef, ht, bY, hu, Z, eg, eh, hv, hw int32
	var hx, ei, s, hy, hz, bZ, b0, ej, ek, el, em, aa, en, E, eo, ab int32
	var ep, eq, er, es, et, hA, b1, hB, ac, eu, ev, hC, hD, hE, ew, t int32
	var hF, hG, b2, b3, ex, ey, ez, eA, ad, eB, eC, F, b4, eD, eE, eF int32
	var eG, eH, aS, ae, af, ag, ah, eI, eJ, eK, eL, eM, hH, hI, eN, hJ int32
	var hK, ai, eO, eP, eQ, eR, eS, f, eT, eU, G, H, I, J, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aj, ak, al, am, an, aT int32
	var aU, aV, aW, aX, e7, e8, ao, ap, aq, ar, aY, aZ, a0, a1, e9, fa int32
	var as, at, a2, fb, b5, au, av, aw, fc, fd, x, h, a3, fe, ff, a4 int32
	var fg, fh, a5, fi, fj, ax, a6, hL, hM, hN, fk, hO, hP, hQ, a7, fl int32
	var fm, a8, fn, fo, a9, fp, fq, fr, ay, az int32
	var hR, hS int64
	var hT, hU, aA, aB, K float64
	_, _, _, _ = fL, fO, hN, hQ
	aC = 0
	fs = m.G0
	b = fs - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b6 = m.G1
	hR = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hS
	if l3 == aC {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto g
	}
	if aD == 0 {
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
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 94073
	fL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aE
	}
	cC = C + 6181
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	if l2 < 1 {
		goto aG
	}
	cD = 3
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	if l2 < 1 {
		goto aI
	}
	cE = C + 30144
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, C+122397, b)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 == 0 {
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fp {
		goto v
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fq
	if fq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	fr = m.G1
	Fn3734(m, fr+93841, 36, fr+1347)
	a = m.M
	ay = 0
	az = b
m:
	m.G0 = az + 112
	return ay
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 == 0 {
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fl {
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm
	if fm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto l
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	fk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk + 94073
	hO = m.G10
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, fk+122931, b+64)
	a = m.M
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 122975
	hL = m.G10
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, a6+122397, b+32)
	a = m.M
	goto g
aL:
	ax = A + 2
	goto h
aM:
	ax = A + 3
	goto h
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if a3 == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if a4 == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if a5 == 0 {
		ay = x
		az = h
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fi {
		ay = x
		az = h
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fj
	if fj != 0 {
		ay = x
		az = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	ay = x
	az = h
	goto m
y:
	fc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fc {
		x = au
		h = av
		goto i
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fd
	if fd != 0 {
		x = au
		h = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	x = au
	h = av
	goto i
n:
	fb = m.G1
	Fn3734(m, fb+93841, a2, fb+1347)
	a = m.M
	b5 = 0
	if at == b5 {
		x = b5
		h = as
		goto i
	}
	au = b5
	av = as
	aw = at
	goto y
O:
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e9 {
		as = aZ
		at = a0
		a2 = a1
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fa
	if fa != 0 {
		as = aZ
		at = a0
		a2 = a1
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	as = aZ
	at = a0
	a2 = a1
	goto n
o:
	if ao == 0 {
		as = ap
		at = aq
		a2 = ar
		goto n
	}
	aY = ao
	aZ = ap
	a0 = aq
	a1 = ar
	goto O
P:
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		ao = aT
		ap = aU
		aq = aV
		ar = aX
		goto o
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		ao = aT
		ap = aU
		aq = aV
		ar = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ao = aT
	ap = aU
	aq = aV
	ar = aX
	goto o
p:
	if am == 0 {
		ao = aj
		ap = ak
		aq = al
		ar = an
		goto o
	}
	aT = aj
	aU = ak
	aV = al
	aW = am
	aX = an
	goto P
Q:
	aj = e3
	ak = b
	al = e4
	am = e5
	an = e6
	goto p
R:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	e3 = eY
	e4 = e0
	e5 = e1
	e6 = e2
	goto Q
q:
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		e3 = 0
		e4 = H
		e5 = I
		e6 = J
		goto Q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	eX = 0
	if eW != 0 {
		aj = eX
		ak = b
		al = H
		am = I
		an = J
		goto p
	}
	eY = eX
	eZ = G
	e0 = H
	e1 = I
	e2 = J
	goto R
S:
	G = d
	H = 0
	I = eU
	J = 39
	goto q
z:
	eU = 0
	goto S
b:
	eT = m.G1
	Fn3734(m, eT+93841, f, eT+1347)
	a = m.M
	x = 0
	h = b
	goto i
A:
	fS = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[18])))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cI == 0 {
		goto aN
	}
	fU = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	d = fU
aO:
	if d != 0 {
		goto aP
	}
	cJ = 0
	ae = j
	af = cJ
	ag = cJ
	ah = 39
T:
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if eI <= 1073741823 {
		goto aQ
	}
	aj = af
	ak = b
	al = 0
	am = ag
	an = ah
	goto p
aR:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto U
	}
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, cF, fQ)
	a = m.M
	if fR != 0 {
		goto aS
	}
	f = 39
	goto b
aT:
	if cf != -1 {
		goto aK
	}
	goto g
j:
	cA = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[19])))
	bt = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[20])))
	fK = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bt, fK)
	a = m.M
	if N == 0 {
		goto aR
	}
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		j = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cB + 1
	j = N
	goto A
K:
	switch l2 + -1 {
	case 0:
		bp = aC
		bq = 0
		goto V
	case 1:
		cu = aC
		goto W
	case 2:
		goto aU
	default:
		goto aD
	}
L:
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+87)))
	if fu&4 == 0 {
		goto aV
	}
	bd = l2 << 2
	ca = l1 + bd
	be = b + 96 + bd
	bf = 0
aW:
	bg = bf << 2
	bh = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	cb = *(*int32)(unsafe.Add(a, uint32(be)))
	if cb == 0 {
		goto aX
	}
	bi = b + 80 + bd
	cc = cb
	bj = be + 4
aY:
	fv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fv == bh {
		goto aZ
	}
	cd = 4
	ce = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ce != 0 {
		bi = bi + cd
		cc = ce
		bj = bj + cd
		goto aY
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cf = Fn3778(m, bh, b+96, be, b+92)
	a = m.M
	if cf != 1 {
		goto aT
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ca+bg)))
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cg + 1
a0:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+fw<<2))) = bk
a1:
	ci = bf + 1
	if ci != aD {
		bf = ci
		goto aW
	}
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj != 0 {
		aF = cj
		goto a3
	}
	fy = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[21])))
	ck = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ck {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ck + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	aF = aE
a3:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cl != 0 {
		aG = cl
		goto a5
	}
	fz = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < cm {
		goto a6
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = cm + 1
a6:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	aG = cn
a5:
	if 0 < l2 {
		L = aG
		c = aF
		goto j
	}
	co = (1 - l2) & 3
	if co == 0 {
		bo = l2
		goto a7
	}
	bm = l2
	bn = b + 80 + l2<<2
	cp = co
a8:
	fB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fB == 0 {
		ax = bm
		goto h
	}
	cq = bm + 1
	cr = cp + -1
	if cr != 0 {
		bm = cq
		bn = bn + 4
		cp = cr
		goto a8
	}
	bo = cq
a7:
	if uint32(l2+2) < 3 {
		L = aG
		c = aF
		goto j
	}
	A = bo
	B = b + 80 + bo<<2
a9:
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if fC == 0 {
		ax = A
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if fD != 0 {
		goto ba
	}
	ax = A + 1
	goto h
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b9 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	goto L
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b8 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	goto M
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b7 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	goto N
aV:
	fx = Fn3779(m, l3, b+96, b+80, l2, aD)
	a = m.M
	if fx < 0 {
		goto g
	}
	goto a2
aZ:
	bl = *(*int32)(unsafe.Add(a, uint32(ca+bg)))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
be:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bl
	goto a1
ba:
	fE = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fE == 0 {
		goto aL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if fF == 0 {
		goto aM
	}
	cs = A + 4
	if cs != 1 {
		A = cs
		B = B + 16
		goto a9
	}
	L = aG
	c = aF
	goto j
V:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	if bq != 0 {
		bs = bq
		goto bg
	}
	fG = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[21])))
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	bs = aJ
bg:
	if bp != 0 {
		L = bp
		c = bs
		goto j
	}
	fH = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < cy {
		goto bi
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = cy + 1
bi:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cz
	L = cz
	c = bs
	goto j
W:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cv {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cv + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	bp = cu
	bq = aI
	goto V
aU:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	cu = aH
	goto W
aE:
	cC = C + 7131
	goto aF
aG:
	cD = 1
	goto aH
aI:
	cE = C + 122975
	goto aJ
U:
	cG = Fn3735(m, bt)
	a = m.M
	if cG != 0 {
		j = cG
		goto A
	}
	f = 39
	goto b
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aN:
	fV = m.Env.PyObject_GetAttr(m, j, cH)
	a = m.M
	d = fV
	goto aO
X:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	f = eR
	goto b
k:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eM
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hI
	eN = 42
	hJ = m.G25
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	ai = Fn3726(m, hK, b+100, -2147483647)
	a = m.M
	if ai == eM {
		f = eN
		goto b
	}
	Fn3783(m, ai)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		f = eN
		goto b
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	eQ = 42
	if eP != 0 {
		f = eQ
		goto b
	}
	eR = eQ
	eS = ai
	goto X
Y:
	aY = g
	aZ = b
	a0 = 0
	a1 = 51
	goto O
Z:
	G = ab
	H = w
	I = 0
	J = 52
	goto q
B:
	eL = m.G1
	Fn3734(m, eL+93841, 52, eL+1347)
	a = m.M
	au = 0
	av = b
	aw = w
	goto y
aP:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = m.G35
	if O != fW {
		goto bl
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = m.G35
	if cM != fX {
		goto bm
	}
	hT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(hT, hU) != 0 {
		goto c
	}
	e = 1
a:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if e == 0 {
		goto ac
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+87)))
	if gG&1 != 0 {
		goto ac
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gI
	de = 40
	gJ = m.G25
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	Q = Fn3726(m, gK, b+100, -2147483647)
	a = m.M
	if Q == dd {
		f = de
		goto b
	}
	Fn3783(m, Q)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		f = de
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	dh = 40
	if dg != 0 {
		f = dh
		goto b
	}
	eR = dh
	eS = Q
	goto X
C:
	e = base.B2i32(bI != 0)
	goto a
c:
	e = 0
	goto a
bn:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = gD - gE
	goto C
d:
	da = 0
	if da <= u {
		e = u
		goto a
	}
	eU = da
	goto S
D:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	u = bH
	goto d
f:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if n == 0 {
		goto z
	}
	gy = m.G31
	if n == gy {
		goto ad
	}
	gz = m.G30
	if n == gz {
		goto ad
	}
	gA = m.G5
	if n != gA {
		goto bo
	}
ad:
	gB = m.G31
	aN = base.B2i32(n == gB)
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		u = aN
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		u = aN
		goto d
	}
	bG = n
	bH = aN
	goto D
bl:
	f5 = m.G36
	if O != f5 {
		goto bq
	}
	if c == d {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = m.G36
	if cR != f6 {
		goto br
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != bx {
		goto bs
	}
	P = int32(uint32(aL) >> 3)
bt:
	if P != 0 {
		goto bu
	}
	e = 0
	goto a
bm:
	fY = m.G36
	if cM != fY {
		goto f
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bu) {
		goto bv
	}
	cN = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(aA, base.F64_convert_i32_s(fZ*(cN-bu&3))) != 0 {
		goto c
	}
	e = cN
	goto a
bv:
	bv = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aA)<<1) {
		e = bv
		goto a
	}
	cO = bu & 3
	if base.F64_ge(aA, float64(0)) == 0 {
		goto bw
	}
	bw = 1
	if uint32(bw) < uint32(cO) {
		e = bw
		goto a
	}
	if base.F64_lt(aA, float64(1.073741824e+09)) != 0 {
		e = bw
		goto a
	}
bx:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if k == 0 {
		goto z
	}
	f0 = m.G31
	if k == f0 {
		goto ae
	}
	f1 = m.G30
	if k == f1 {
		goto ae
	}
	f2 = m.G5
	if k != f2 {
		goto by
	}
ae:
	f3 = m.G31
	aK = base.B2i32(k == f3)
bz:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		u = aK
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ == 0 {
		bG = k
		bH = aK
		goto D
	}
	u = aK
	goto d
bw:
	if cO == 0 {
		e = bv
		goto a
	}
	if base.F64_gt(aA, float64(-1.073741824e+09)) != 0 {
		e = bv
		goto a
	}
	goto bx
by:
	f4 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aK = f4
	goto bz
bq:
	gg = m.G17
	if O != gg {
		goto bA
	}
	if c == d {
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G17
	if gh != gi {
		goto f
	}
	gj = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	e = base.B2i32(gj == 0)
	goto a
br:
	f9 = m.G35
	if cR != f9 {
		goto f
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bC) {
		goto bB
	}
	cZ = 1
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(aB, base.F64_convert_i32_s(ga*(cZ-bC&3))) != 0 {
		goto c
	}
	e = cZ
	goto a
bs:
	cS = 3
	cT = aL & cS
	if cT != bx&cS {
		e = 1
		goto a
	}
	cU = 1
	cV = 3
	cW = int32(uint32(aL) >> (uint(cV) % 32))
	if base.B2i32(cW-int32(uint32(bx)>>(uint(cV)%32)) != 0)&base.B2i32(cT != cU) != 0 {
		e = cU
		goto a
	}
	P = cW
	goto bt
bu:
	if P == 1 {
		goto bn
	}
	cX = P<<2 + 8
	by = P
	bz = c + cX
	bA = d + cX
bC:
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = f7 - f8
	if uint32(by) < 2 {
		bI = bB
		goto C
	}
	cY = -4
	if bB == 0 {
		by = by + -1
		bz = bz + cY
		bA = bA + cY
		goto bC
	}
	bI = bB
	goto C
bB:
	bD = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aB)<<1) {
		e = bD
		goto a
	}
	c0 = bC & 3
	if base.F64_ge(aB, float64(0)) == 0 {
		goto bD
	}
	bE = 1
	if uint32(bE) < uint32(c0) {
		e = bE
		goto a
	}
	if base.F64_lt(aB, float64(1.073741824e+09)) != 0 {
		e = bE
		goto a
	}
bE:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	if l == 0 {
		goto z
	}
	gb = m.G31
	if l == gb {
		goto af
	}
	gc = m.G30
	if l == gc {
		goto af
	}
	gd = m.G5
	if l != gd {
		goto bF
	}
af:
	ge = m.G31
	aM = base.B2i32(l == ge)
bG:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		u = aM
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 == 0 {
		bG = l
		bH = aM
		goto D
	}
	u = aM
	goto d
bD:
	if c0 == 0 {
		e = bD
		goto a
	}
	if base.F64_gt(aB, float64(-1.073741824e+09)) != 0 {
		e = bD
		goto a
	}
	goto bE
bF:
	gf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aM = gf
	goto bG
bA:
	gk = m.G37
	if O != gk {
		goto bH
	}
	if c == d {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = m.G37
	if c3 != gl {
		goto bI
	}
	c4 = 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bF != gm {
		e = c4
		goto a
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if gn != gp {
		e = c4
		goto a
	}
	c5 = 1
	if bF == c5 {
		goto c
	}
	c6 = 16
	gq = m.Env.Memcmp(m, c+c6, d+c6, bF)
	a = m.M
	if gq != 0 {
		e = c5
		goto a
	}
	goto c
bH:
	gt = m.G38
	if O != gt {
		goto f
	}
	if c == d {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gu = m.G38
	if c7 != gu {
		goto bJ
	}
	gv = Fn3781(m, c, d)
	a = m.M
	e = gv
	goto a
bI:
	gr = m.G38
	if c3 != gr {
		goto f
	}
	gs = Fn3780(m, c, d)
	a = m.M
	e = gs
	goto a
bJ:
	gw = m.G37
	if c7 != gw {
		goto f
	}
	gx = Fn3782(m, c, d)
	a = m.M
	e = gx
	goto a
bo:
	gC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = gC
	goto bp
ac:
	gL = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[21])))
	gM = m.G5
	if o == gM {
		goto ag
	}
	if c == o {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G35
	if di != gN {
		goto bK
	}
	K = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(bJ) {
		goto bL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.F64_lt(K, base.F64_convert_i32_s(gO*(1-bJ&3))) != 0 {
		goto k
	}
e:
	g1 = m.G5
	if L == g1 {
		goto r
	}
	dv = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[19])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[24])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bQ, g3)
	a = m.M
	if V == 0 {
		goto bM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dw {
		q = V
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dw + 1
	q = V
ah:
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g8 = m.G43
	if g7 == g8 {
		goto bN
	}
	v = 0
	dD = -2147483646
	y = q
	dE = b + 96 | 4
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	g9 = m.G55
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ha
	bT = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hc
	z = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[27])))
	if z == 0 {
		goto bP
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dF {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dF + 1
bQ:
	aQ = m.Env.PyObject_Vectorcall(m, y, dE, dD, z)
	a = m.M
	if v == 0 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto E
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		goto aj
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	if aQ != 0 {
		goto bR
	}
	f = 44
	goto b
ak:
	if du != 0 {
		goto k
	}
	goto e
s:
	du = int32(uint32(aP) >> 31)
	goto ak
F:
	if U == 0 {
		goto e
	}
	if R&2 != 0 {
		goto bS
	}
	dt = U
bT:
	aP = dt
	goto s
bU:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	U = gZ - g0
	goto F
t:
	if 0 <= T {
		du = T
		goto ak
	}
	f = 41
	goto b
ag:
	gX = m.Env.PyObject_RichCompare(m, c, o, int32(0))
	a = m.M
	gY = Fn3784(m, gX)
	a = m.M
	T = gY
	goto t
bK:
	gU = m.G36
	if di != gU {
		goto ag
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if R != bK {
		goto bV
	}
	S = int32(uint32(R) >> 3)
bW:
	if S == 0 {
		goto e
	}
	if S == 1 {
		goto bU
	}
	dr = S<<2 + 8
	bM = c + dr
	bN = S
	bO = o + dr
bX:
	gV = *(*int32)(unsafe.Add(a, uint32(bM)))
	gW = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = gV - gW
	if uint32(bN) < 2 {
		U = bP
		goto F
	}
	ds = -4
	if bP == 0 {
		bM = bM + ds
		bN = bN + -1
		bO = bO + ds
		goto bX
	}
	U = bP
	goto F
bL:
	if uint64(base.I64_reinterpret_f64(K)<<1) < 18437736874454810624 {
		goto bY
	}
	if base.F64_lt(K, float64(0)) != 0 {
		goto k
	}
	goto e
bY:
	dj = bJ & 3
	if base.F64_ge(K, float64(0)) == 0 {
		goto bZ
	}
	if 1 < uint32(dj) {
		goto e
	}
	if base.F64_lt(K, float64(1.073741824e+09)) != 0 {
		goto k
	}
b0:
	p = m.Env.PyObject_RichCompare(m, c, o, int32(0))
	a = m.M
	if p != 0 {
		goto b1
	}
	f = 41
	goto b
bZ:
	if dj == 0 {
		goto k
	}
	if base.F64_gt(K, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto b0
b1:
	gP = m.G31
	if p == gP {
		goto al
	}
	gQ = m.G30
	if p == gQ {
		goto al
	}
	gR = m.G5
	if p != gR {
		goto b2
	}
al:
	gS = m.G31
	aO = base.B2i32(p == gS)
b3:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		T = aO
		goto t
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		T = aO
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	T = aO
	goto t
b2:
	gT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aO = gT
	goto b3
bV:
	dm = 3
	bL = R & dm
	dn = bK & dm
	if !(uint32(bL) <= uint32(dn)) {
		aP = -1
		goto s
	}
	if !(uint32(dn) <= uint32(bL)) {
		aP = 1
		goto s
	}
	do = 3
	dp = int32(uint32(R) >> (uint(do) % 32))
	dq = (dp - int32(uint32(bK)>>(uint(do)%32))) * (1 - bL)
	if dq != 0 {
		aP = dq
		goto s
	}
	S = dp
	goto bW
bS:
	dt = 0 - U
	goto bT
G:
	dT = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[19])))
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[28])))
	hj = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bV, hj)
	a = m.M
	if X == 0 {
		goto b4
	}
	dU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dU {
		r = X
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dU + 1
	r = X
am:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+52))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if dZ == 0 {
		goto an
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 == 0 {
		goto an
	}
	hn = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, g, r)
	a = m.M
	i = hn
ao:
	if i != 0 {
		goto b5
	}
	ae = r
	af = g
	ag = 0
	ah = 51
	goto T
bP:
	dS = 44
	aR = 0
	if v == aR {
		aT = aR
		aU = b
		aV = aR
		aW = y
		aX = dS
		goto P
	}
	ae = v
	af = aR
	ag = y
	ah = dS
	goto T
r:
	dO = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[19])))
	bU = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[29])))
	he = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bU, he)
	a = m.M
	if W == 0 {
		goto b6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		g = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dP + 1
	g = W
	goto G
bM:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ap
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dx, g5)
	a = m.M
	if g6 != 0 {
		goto b7
	}
	f = 44
	goto b
ap:
	dy = Fn3735(m, bQ)
	a = m.M
	if dy != 0 {
		q = dy
		goto ah
	}
	f = 44
	goto b
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bN:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dz + 1
b8:
	dA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dA {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dA + 1
b9:
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	v = bS
	dD = 3
	y = bR
	dE = b + 96
	goto bO
bR:
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dM {
		goto r
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dN
	if dN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto r
b6:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ar
	}
	hf = m.G11
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, dQ, hg)
	a = m.M
	if hh != 0 {
		goto ca
	}
	f = 51
	goto b
ar:
	dR = Fn3735(m, bU)
	a = m.M
	if dR != 0 {
		g = dR
		goto G
	}
	f = 51
	goto b
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
b4:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto cb
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dV, hl)
	a = m.M
	if hm == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	dW = Fn3735(m, bV)
	a = m.M
	if dW == 0 {
		goto Y
	}
	r = dW
	goto am
an:
	if dY == 0 {
		goto cc
	}
	ho = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	if ho != 0 {
		hp = Fn3736(m, g, r)
		a = m.M
		i = hp
		goto ao
	}
cc:
	hq = Fn3737(m, g, r)
	a = m.M
	i = hq
	goto ao
b5:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	hr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hs = m.G43
	if hr == hs {
		goto cd
	}
	d9 = b + 100
	D = 0
	Y = i
	ea = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	w = Fn3726(m, Y, d9, ea)
	a = m.M
	if D == 0 {
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto H
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	ed = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	if w != 0 {
		goto cf
	}
	f = 51
	goto b
cd:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
cg:
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d6 + 1
ch:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	d9 = b + 96
	D = bX
	Y = bW
	ea = 2
	goto ce
cf:
	ef = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[19])))
	bY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[30])))
	hu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ht, bY, hu)
	a = m.M
	if Z == 0 {
		goto ci
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		s = Z
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg + 1
	s = Z
aw:
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hz = m.G43
	if hy == hz {
		goto cj
	}
	aa = s
	en = b + 100
	E = 0
	eo = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	ab = Fn3726(m, aa, en, eo)
	a = m.M
	if E == 0 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ep {
		goto I
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eq
	if eq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	er = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < er {
		goto ax
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = es
	if es != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ax:
	if ab == 0 {
		goto B
	}
	et = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[19])))
	b1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
	hB = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hA, b1, hB)
	a = m.M
	if ac == 0 {
		goto cl
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eu {
		t = ac
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu + 1
	t = ac
ay:
	hF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hG = m.G43
	if hF == hG {
		goto cm
	}
	ad = t
	eB = -2147483647
	eC = b + 100
	F = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	b4 = Fn3726(m, ad, eC, eB)
	a = m.M
	if F == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	eF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	eH = 52
	if b4 != 0 {
		goto co
	}
	G = ab
	H = w
	I = 0
	J = eH
	goto q
ci:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto cp
	}
	hv = m.G11
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, eh, hw)
	a = m.M
	if hx == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	ei = Fn3735(m, bY)
	a = m.M
	if ei == 0 {
		goto B
	}
	s = ei
	goto aw
cj:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ej {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ej + 1
cq:
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ek {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ek + 1
cr:
	el = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	aa = bZ
	en = b + 96
	E = b0
	eo = 2
	goto ck
cl:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cs
	}
	hC = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, ev, hD)
	a = m.M
	if hE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	ew = Fn3735(m, b1)
	a = m.M
	if ew == 0 {
		goto Z
	}
	t = ew
	goto ay
cm:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ex {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ex + 1
ct:
	ey = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ey {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ey + 1
cu:
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto aB
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	ad = b2
	eB = 2
	eC = b + 96
	F = b3
	goto cn
co:
	aS = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aS == 0 {
		G = ab
		H = w
		I = b4
		J = eH
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = ab
	au = aS
	av = b
	aw = w
	goto y
aQ:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eJ
	eK = 0
	if eJ != 0 {
		aj = af
		ak = b
		al = eK
		am = ag
		an = ah
		goto p
	}
	eY = af
	eZ = ae
	e0 = eK
	e1 = ag
	e2 = ah
	goto R
}
func Fn6551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, fh, b, c, fi, fj, bC, fk, fl, fm, bD, bE, fn, a2, fo, aj int32
	var bF, bG, fp, fq, fr, a3, a4, a5, bH, bI, bJ, bK, bL, fs, ft, bM int32
	var fu, a6, a7, a8, bN, bO, bP, D, fv, fw, aA, aB, bQ, bR, bS, bT int32
	var bU, ak, Y, bV, bW, Z, bX, bY, bZ, b0, b1, a9, fx, b2, b3, O int32
	var fy, b4, b5, b6, E, b7, fz, b8, b9, P, ba, ca, cb, bb, fA, F int32
	var bc, fB, aC, bd, cc, cd, ce, cf, al, cg, ch, ci, cj, fC, aD, ck int32
	var cl, cm, cn, am, co, cp, cq, fD, fE, fF, aE, cr, cs, be, an, d int32
	var ct, cu, fG, bf, Q, fH, cv, bg, cw, bh, cx, fI, g, h, i, bi int32
	var cy, cz, fJ, fK, fL, fM, G, cA, fN, fO, fP, bj, fQ, cB, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, ao, e, f4, f5, f6 int32
	var aa, f7, f8, r, cC, cD, cE, cF, cG, ap, cH, f9, ga, cI, cJ, cK int32
	var cL, cM, cN, cO, bk, gb, j, R, cP, cQ, gc, aF, aG, bl, A, bm int32
	var cR, gd, cS, cT, bn, ge, aq, bo, cU, gf, cV, cW, gg, cX, aH, aI int32
	var bp, cY, gh, cZ, c0, gi, c1, gj, gk, gl, c2, c3, c4, gm, gn, S int32
	var bq, c5, c6, gp, gq, c7, c8, c9, da, db, dc, gr, br, gs, ar, dd int32
	var de, gt, gu, gv, df, bs, H, gw, gx, ab, as, dg, dh, bt, bu, di int32
	var dj, T, I, aJ, aK, dk, J, dl, dm, dn, do, bv, dp, gy, dq, gz int32
	var dr, gA, gB, ds, dt, du, dv, dw, dx, gC, dy, K, dz, gD, gE, gF int32
	var dA, gG, gH, gI, dB, at, dC, dD, dE, dF, U, dG, bw, gJ, gK, ac int32
	var dH, dI, dJ, dK, dL, dM, aL, dN, dO, bx, dP, dQ, au, av, aw, ax int32
	var dR, dS, dT, dU, dV, dW, aM, s, t, u, v, w, x, aN, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, p, l, n, k, o, y, d6, aO, d7 int32
	var d8, d9, aP, ea, eb, ec, ed, ee, ef, gL, gM, gN, ad, gO, eg, gP int32
	var gQ, gR, eh, gS, gT, gU, gV, V, ei, ej, ek, el, em, en, eo, gW int32
	var ep, gX, gY, eq, gZ, z, L, ay, ae, N, g0, g1, g2, g3, g4, by int32
	var er, es, g5, g6, g7, g8, bz, B, af, C, et, aQ, eu, ev, ew, ex int32
	var aR, ey, ez, aS, eA, eB, eC, aT, eD, eE, eF, aU, eG, eH, eI, aV int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, q, g9, eS, ha, eT, hb, hc int32
	var hd, eU, he, hf, hg, hh, W, eV, eW, eX, eY, eZ, e0, e1, hi, aW int32
	var e2, e3, bA, bB, e4, ag, X, e5, e6, hj, f, aX, e7, e8, aY, e9 int32
	var fa, aZ, fb, fc, hk, fd, az, a0, ah, hl, fe, ff int32
	var fg, a1 int64
	_, _, _ = fL, fP, gF
	ai = 0
	fh = m.G0
	b = fh - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fi {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	default:
		fe = b
		ff = ai
	}
aH:
	m.G0 = fe + 64
	return ff
f:
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	fe = ah
	ff = hl
	goto aH
i:
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = -1
	Fn6332(m, az)
	a = m.M
	ah = a0
	goto f
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aZ == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hk == 0 {
		az = l0
		a0 = b
		goto i
	}
	fd = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, fd+55972, f, fd+2662)
	a = m.M
	az = l0
	a0 = b
	goto i
g:
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		az = ag
		a0 = X
		goto i
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = e6 + 1
	az = ag
	a0 = X
	goto i
O:
	if 1073741823 < bB {
		ag = l0
		X = b
		goto g
	}
	e4 = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = e4
	if e4 != 0 {
		ag = l0
		X = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	ag = l0
	X = b
	goto g
c:
	if q == 0 {
		ag = l0
		X = b
		goto g
	}
	g9 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[32])))
	ha = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ha)+64))
	if eT != 0 {
		goto aI
	}
	hb = m.Env.PyObject_Call(m, q, eS, int32(0))
	a = m.M
	W = hb
P:
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto Q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	eX = 629
	if W == 0 {
		f = eX
		goto a
	}
	eY = Fn6494(m, l0, W, b+60)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if eY == 1 {
		goto aJ
	}
	if eY != 0 {
		f = eX
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(e1)))
	bA = e1
	bB = hi
	goto O
S:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	q = eQ
	goto c
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aS == 0 {
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eC
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == eC {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eF
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU == eF {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ay
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	if aV == eJ {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if N == 0 {
		q = ae
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eO {
		q = ae
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eP
	if eP != 0 {
		q = ae
		goto c
	}
	eQ = ae
	eR = N
	goto S
e:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = af
	if aQ == 0 {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto u
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ev
	if ev != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto v
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	aR = 629
	if C == 0 {
		f = aR
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ey {
		f = aR
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ez
	if ez != 0 {
		f = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = aR
	goto a
w:
	g0 = m.G31
	if z == g0 {
		goto T
	}
	g1 = m.G30
	if z == g1 {
		goto T
	}
	g2 = m.G5
	if z != g2 {
		goto aL
	}
T:
	g3 = m.G31
	by = base.B2i32(z == g3)
aM:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto U
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if by < 0 {
		B = L
		af = ay
		C = N
		goto e
	}
	if by != 0 {
		goto aK
	}
	g5 = m.Env.PyThreadState_Get(m)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6349(m, g5, g6, g7, g8)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	B = L
	af = ay
	C = N
	goto e
b:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO == d6 {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto x
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8
	if d8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aP == d9 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		goto y
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb
	if eb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	if p == ec {
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	ef = m.G1
	Fn6319(m, ef+55932, y, ef+2662)
	a = m.M
	Fn6478(m, l1, b+48, b+56, b+52)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	ad = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if ad == 0 {
		B = l
		af = n
		C = o
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(gO)+64))
	if eg != 0 {
		goto aN
	}
	gP = m.Env.PyObject_Call(m, k, ad, int32(0))
	a = m.M
	V = gP
V:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	ek = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if V == 0 {
		B = l
		af = n
		C = o
		goto e
	}
	em = Fn6494(m, l0, V, b+60)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if em == 1 {
		goto aO
	}
	if em != 0 {
		B = l
		af = n
		C = o
		goto e
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	z = gW
	L = l
	ay = n
	ae = ep
	N = o
	goto w
Z:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	p = dZ
	l = d0
	n = d1
	k = d2
	o = d3
	y = d4
	goto b
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		p = s
		l = t
		n = u
		k = v
		o = w
		y = x
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dX {
		p = s
		l = t
		n = u
		k = v
		o = w
		y = x
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dY
	if dY != 0 {
		p = s
		l = t
		n = u
		k = v
		o = w
		y = x
		goto b
	}
	dZ = s
	d0 = t
	d1 = u
	d2 = v
	d3 = w
	d4 = x
	d5 = aN
	goto Z
j:
	s = aM
	t = g
	u = h
	v = d
	w = i
	x = 631
	goto d
aa:
	aM = 0
	goto j
ab:
	if au == 0 {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if av == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto B
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	if ax == 0 {
		q = aw
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		q = aw
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW
	if dW == 0 {
		eQ = aw
		eR = ax
		goto S
	}
	q = aw
	goto c
ac:
	K = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	if K != 0 {
		goto aP
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dz + 74687
	gD = m.G15
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dz+76502, b+32)
	a = m.M
	s = 0
	t = g
	u = h
	v = d
	w = i
	x = 633
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = db
	dc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33])))
	br = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[34])))
	gs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gr, br, gs)
	a = m.M
	if ar == db {
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dd + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	H = ar
aS:
	gw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gx = m.G43
	if gw == gx {
		goto aT
	}
	T = H
	I = 0
	aJ = -2147483648
	aK = b + 40
C:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	J = Fn6312(m, T, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	if I == dk {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto af
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	dp = 631
	if J == bv {
		s = bv
		t = g
		u = h
		v = d
		w = i
		x = dp
		goto d
	}
	gy = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[35])))
	gz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gz)+76))
	if dr == 0 {
		goto aU
	}
	gA = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, J, dq, j)
	a = m.M
	ds = gA
aV:
	dt = 0
	if ds < dt {
		s = dt
		t = g
		u = h
		v = d
		w = i
		x = dp
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = gC
	goto ac
aW:
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetObject(m, gq, b3)
	a = m.M
	f = a9
	goto a
h:
	bq = 629
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		f = bq
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		f = bq
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	f = bq
	goto a
aX:
	gm = m.G4
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetObject(m, gn, b9)
	a = m.M
	S = E
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bf = fG
aY:
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if Q == 0 {
		goto aZ
	}
	fH = m.G5
	if Q != fH {
		goto a0
	}
aZ:
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if cv != 0 {
		bf = cv
		goto aY
	}
	bg = 0
	g = bg
	h = bg
	i = bg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if cy != 0 {
		goto a2
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cz + 79023
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, cz+76502, b)
	a = m.M
	s = 0
	t = g
	u = h
	v = d
	w = i
	x = 630
	goto d
aj:
	fv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fw = m.G43
	if fv == fw {
		goto a3
	}
	bU = b + 40
	ak = D
	Y = 0
	bV = -2147483648
a4:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = Fn6312(m, ak, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	if Y == bW {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bZ {
		goto ak
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b0
	if b0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	a9 = 629
	if Z == b1 {
		f = a9
		goto a
	}
	fx = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[36])))
	O = m.Env.X_PyType_Lookup(m, b2, b3)
	a = m.M
	if O == 0 {
		goto aW
	}
	fy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fy)+136))
	if b4 != 0 {
		goto a5
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		E = O
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b5 + 1
	E = O
al:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	fz = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[37])))
	P = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if P == b7 {
		goto aX
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if ca != 0 {
		goto a6
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		F = P
		bc = ba
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cb + 1
	F = P
	bc = ba
am:
	fB = m.G43
	if bc == fB {
		goto a7
	}
	al = F
	cg = 0
	ch = b + 40
	ci = -2147483648
a8:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	fC = Fn6312(m, al, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == cj {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto an
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am == 0 {
		S = E
		goto h
	}
	co = Fn6494(m, l0, am, b+60)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if co == 1 {
		goto a9
	}
	if co != 0 {
		S = E
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = fD
	an = fE
	d = E
	goto E
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 != 0 {
		goto ba
	}
	f = 629
	goto a
aF:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fu
	if l2 == 0 {
		B = a7
		af = a6
		C = a8
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bN {
		z = l2
		L = a7
		ay = a6
		ae = bM
		N = a8
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bN + 1
	z = l2
	L = a7
	ay = a6
	ae = bM
	N = a8
	goto w
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fg
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fg
	if l2 != 0 {
		au = bI
		av = bL
		aw = bJ
		ax = bK
		goto ab
	}
	s = 0
	t = bI
	u = bL
	v = bJ
	w = bK
	x = 634
	goto d
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	if l2 == 0 {
		S = a4
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		be = l2
		an = a5
		d = a4
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	be = l2
	an = a5
	d = a4
	goto E
aC:
	fj = m.G5
	if l2 == fj {
		goto bb
	}
	bC = 628
	if l2 == 0 {
		f = bC
		goto a
	}
	fk = m.G1
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetString(m, fm, fk+77816)
	a = m.M
	f = bC
	goto a
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	bE = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[33])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[38])))
	fo = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a2, fo)
	a = m.M
	if aj == bD {
		goto bc
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	D = aj
	goto aj
bc:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto ap
	}
	fp = m.G11
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, bG, fq)
	a = m.M
	if fr != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	f = 629
	goto a
ap:
	a3 = Fn6322(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if a3 != 0 {
		D = a3
		goto aj
	}
	f = 629
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bO {
		ag = l0
		X = b
		goto g
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP
	bA = l2
	bB = bP
	goto O
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ + 1
bf:
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto aq
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	bU = b + 36
	ak = aB
	Y = aA
	bV = 1
	goto a4
a5:
	b6 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, O, Z, b2)
	a = m.M
	if b6 == 0 {
		f = a9
		goto a
	}
	E = b6
	goto al
a6:
	bb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, P, Z, b8)
	a = m.M
	if bb == 0 {
		S = E
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	F = bb
	bc = fA
	goto am
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cc {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cc + 1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cd + 1
bi:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto ar
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	al = bd
	cg = aC
	ch = b + 36
	ci = 1
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fF
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = b
	goto f
a0:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw + 1
bj:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cx + 1
bk:
	fI = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	g = bh
	h = Q
	i = fI
	goto a1
a2:
	fM = m.G5
	if cy != fM {
		dy = bi
		goto ac
	}
	G = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if G == 0 {
		cA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + 85634
		fN = m.G15
		fO = *(*int32)(unsafe.Add(a, uint32(fN)))
		fP = m.Env.PyErr_Format(m, fO, cA+76502, b+16)
		a = m.M
		aM = 0
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fQ = m.G17
	if bj != fQ {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		e = G
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cB + 1
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	ao = fS
I:
	if ao == 0 {
		goto aa
	}
	e = ao
bm:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[39])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aa = Fn6312(m, f5, b+40, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa != 0 {
		goto bn
	}
	p = e
	l = g
	n = h
	k = d
	o = i
	y = 631
	goto b
bl:
	fT = m.G36
	if bj == fT {
		fU = m.G36
		fV = *(*int32)(unsafe.Add(a, uint32(fU)+44))
		fW = m.T0[fV].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		ao = fW
		goto I
	}
	fX = m.G35
	if bj == fX {
		fY = m.G35
		fZ = *(*int32)(unsafe.Add(a, uint32(fY)+44))
		f0 = m.T0[fZ].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		ao = f0
		goto I
	}
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[40])))
	f3 = m.Env.PyObject_Format(m, G, f2)
	a = m.M
	ao = f3
	goto I
bn:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[41])))
	r = m.Env.PyObject_Format(m, aa, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if r == 0 {
		aM = e
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto as
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cG = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[42])))
	cH = 631
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cI = f9 + ga + 8
	cJ = 25
	cK = 31
	cL = 2
	cM = 7
	cN = cF<<(uint(cJ)%32)>>(uint(cK)%32) + int32(uint32(cF)>>(uint(cL)%32))&cM | (cE<<(uint(cJ)%32)>>(uint(cK)%32) + int32(uint32(cE)>>(uint(cL)%32))&cM)
	cO = 4
	if cN < cO {
		goto bo
	}
	bk = cO
bp:
	gb = *(*int32)(unsafe.Add(a, uint32(cG+388480+bk<<2)))
	j = m.Env.PyUnicode_New(m, cI, gb)
	a = m.M
	if j == 0 {
		p = e
		l = g
		n = h
		k = d
		o = i
		y = cH
		goto b
	}
	R = bk >> 1
	cP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cP&32 == 0 {
		goto bq
	}
	if cP&64 != 0 {
		goto br
	}
	cQ = 28
bs:
	aF = j + cQ
bt:
	aG = int32(base.Ui32(int32(2147483647)) >> (uint(R) % 32))
	if aG < cI {
		goto l
	}
	bl = int32(1) << (uint(R) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A == 0 {
		goto J
	}
	if aG < A {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bm&32 == 0 {
		goto bu
	}
	if bm&64 != 0 {
		goto bv
	}
	cR = 28
bw:
	cS = e + cR
bx:
	if int32(uint32(bm)>>2)&7 != bl {
		goto by
	}
	cT = A << (uint(R) % 32)
	if cT == 0 {
		goto J
	}
	base.MemoryCopy(m, aF, cS, cT)
J:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq == 0 {
		aH = A
		goto at
	}
	if aG-aq < A {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if bo&32 == 0 {
		goto bz
	}
	if bo&64 != 0 {
		goto bA
	}
	cU = 28
bB:
	cV = ap + cU
bC:
	if int32(uint32(bo)>>2)&7 == bl {
		goto bD
	}
	cW = 0
	gg = m.Env.PyUnicode_CopyCharacters(m, j, A, ap, cW, aq)
	a = m.M
	if cW <= gg {
		goto K
	}
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		p = e
		l = g
		n = h
		k = d
		o = i
		y = cH
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	c4 = 631
	if c3 != 0 {
		p = e
		l = g
		n = h
		k = d
		o = i
		y = c4
		goto b
	}
	dZ = e
	d0 = g
	d1 = h
	d2 = d
	d3 = i
	d4 = c4
	d5 = j
	goto Z
bo:
	bk = cN
	goto bp
bq:
	gc = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aF = gc
	goto bt
br:
	cQ = 20
	goto bs
l:
	gj = m.G1
	gk = m.G44
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	m.Env.PyErr_SetString(m, gl, gj+62629)
	a = m.M
	goto L
bu:
	gd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cS = gd
	goto bx
bv:
	cR = 20
	goto bw
by:
	bn = 0
	ge = m.Env.PyUnicode_CopyCharacters(m, j, bn, e, bn, A)
	a = m.M
	if ge < bn {
		goto L
	}
	goto J
at:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aI == 0 {
		goto k
	}
	if aG-aI < aH {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bp&32 == 0 {
		goto bE
	}
	if bp&64 != 0 {
		goto bF
	}
	cY = 28
bG:
	cZ = r + cY
bH:
	if int32(uint32(bp)>>2)&7 == bl {
		goto bI
	}
	c0 = 0
	gi = m.Env.PyUnicode_CopyCharacters(m, j, aH, r, c0, aI)
	a = m.M
	if gi < c0 {
		goto L
	}
	goto k
bz:
	gf = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	cV = gf
	goto bC
bA:
	cU = 20
	goto bB
K:
	aH = aq + A
	goto at
bD:
	cX = aq << (uint(R) % 32)
	if cX == 0 {
		goto K
	}
	base.MemoryCopy(m, int32(int64(aF)+int64(A<<(uint(R)%32))), cV, cX)
	goto K
bE:
	gh = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cZ = gh
	goto bH
bF:
	cY = 20
	goto bG
bI:
	c1 = aI << (uint(R) % 32)
	if c1 == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(aF)+int64(aH<<(uint(R)%32))), cZ, c1)
	goto k
aQ:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto au
	}
	gt = m.G11
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, de, gu)
	a = m.M
	if gv != 0 {
		goto bJ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df
	aM = df
	goto j
au:
	bs = Fn6322(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	if bs == 0 {
		goto aa
	}
	H = bs
	goto aS
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
aT:
	ab = *(*int32)(unsafe.Add(a, uint32(H)+8))
	as = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bK:
	dh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dh + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bt = 1
	bu = b + 36
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < di {
		T = ab
		I = as
		aJ = bt
		aK = bu
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	if dj != 0 {
		T = ab
		I = as
		aJ = bt
		aK = bu
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = ab
	I = as
	aJ = bt
	aK = bu
	goto C
aU:
	gB = m.Env.PyObject_SetAttr(m, J, dq, j)
	a = m.M
	ds = gB
	goto aV
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dA + 1
bM:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	dB = 0
	at = m.Env.PyObject_VectorcallMethod(m, gI, b+36, int32(-2147483646), dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dC {
		goto av
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dD
	if dD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if at == 0 {
		p = dB
		l = g
		n = h
		k = d
		o = i
		y = 633
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dG + 1
bN:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	ac = m.Env.PyObject_VectorcallMethod(m, gK, b+36, int32(-2147483647), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if ac == 0 {
		p = bw
		l = g
		n = h
		k = d
		o = i
		y = 634
		goto b
	}
	dJ = Fn6494(m, l0, ac, b+60)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto ay
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dM
	if dJ == 1 {
		goto bO
	}
	if dJ != 0 {
		s = dM
		t = g
		u = h
		v = d
		w = i
		x = 634
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	au = g
	av = h
	aw = d
	ax = i
	goto ab
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ah = b
	goto f
aN:
	gQ = m.G1
	gR = m.Env.Py_EnterRecursiveCall(m, gQ+19140)
	a = m.M
	if gR != 0 {
		goto aA
	}
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, k, ad, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eh != 0 {
		V = eh
		goto V
	}
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS != 0 {
		goto aA
	}
	gT = m.G1
	gU = m.G12
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetString(m, gV, gT+55227)
	a = m.M
aA:
	V = 0
	goto V
aO:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gY
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gZ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ah = b
	goto f
aL:
	g4 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	by = g4
	goto aM
aI:
	hc = m.G1
	hd = m.Env.Py_EnterRecursiveCall(m, hc+19140)
	a = m.M
	if hd != 0 {
		goto aB
	}
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, q, eS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eU != 0 {
		W = eU
		goto P
	}
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he != 0 {
		goto aB
	}
	hf = m.G1
	hg = m.G12
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	m.Env.PyErr_SetString(m, hh, hf+55227)
	a = m.M
aB:
	W = 0
	goto P
aJ:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aW == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e2 {
		goto N
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e3
	if e3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ah = b
	goto f
}
func Fn8125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, p, bc, K, L, V, N, W, bd, be, X, bf, Y, bg, Z int32
	var q, aa, bh, ab, bi, ac, r, ad, bj, ae, bk, af, s, ag, bl, ah int32
	var bm, ai, t, bn, O, bo, P, aj, Q, ak, bp, g, bq, al, br, am int32
	var bs, bt, bu, an, bv, ao, R, u, bw, bx, by, h, i, j, k, ap int32
	var v, S, T, aq, bz, ar, as, d, bA, bB, at, au, av, aw, c, ax int32
	var ay, az, aA, aB, aC, bC, l, bD, bE, bF, bG, bH, w, aD, aE, n int32
	var aF, aG, aH, aI, aJ, aK, e, x, aL, aM, y, aN, aO, z, aP, aQ int32
	var A, aR, aS, B, aT, aU, C, aV, aW, aX, D, bI, bJ, bK, E, aY int32
	var aZ, F, a0, a1, G, a2, a3, H, a4, a5, I, a6, a7, J, a8, a9 int32
	var ba, o int32
	var U, bL, bM, bN, f int64
	_, _, _ = by, bA, bK
	bb = m.G0
	b = bb - 128
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	p = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 44667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+122397, b)
	a = m.M
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	ba = m.G1
	Fn7957(m, ba+44639, 100, ba+1407)
	a = m.M
	o = 0
b:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 44667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+122397, b+32)
	a = m.M
	goto e
c:
	ap = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50])))
	if aq < 1 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bz != 60 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+944804+as<<2)+1412))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	bA = m.Env.PyObject_Init(m, d, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
F:
	bC = m.G2
	l = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	w = Fn8128(m, bD, bC+5012, bE, c, bF, bG, bH)
	a = m.M
	if w == 0 {
		n = c
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = w
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE == 0 {
		aJ = w
		aK = c
		goto v
	}
	e = w
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		o = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		o = e
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	goto b
q:
	if l2 != 2 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	bp = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	if g < 1073741824 {
		goto I
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
J:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
w:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = m.G31
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < an {
		goto K
	}
	bv = m.G31
	*(*int32)(unsafe.Add(a, uint32(bv))) = an + 1
K:
	ao = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	R = m.G5
	h = R
	i = R
	j = R
	k = ao
	goto c
r:
	bd = m.G1
	be = Fn8126(m, l3, l1+l2<<2, b+64, b+96, l2, K, bd+44667)
	a = m.M
	if be < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		q = X
		goto L
	}
	bf = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Y {
		goto M
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	q = Z
L:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		r = aa
		goto N
	}
	bh = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ab {
		goto O
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab + 1
O:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	r = ac
N:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad != 0 {
		s = ad
		goto P
	}
	bj = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ae {
		goto Q
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae + 1
Q:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	s = af
P:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		t = ag
		goto R
	}
	bl = m.G31
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ah {
		goto S
	}
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah + 1
S:
	ai = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	t = ai
R:
	if 1 < uint32(l2) {
		h = q
		i = s
		j = r
		k = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn == 0 {
		aX = l2
		goto t
	}
	O = l2 + 1
	if O == 2 {
		h = q
		i = s
		j = r
		k = t
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bo == 0 {
		aX = O
		goto t
	}
	h = q
	i = s
	j = r
	k = t
	goto c
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto r
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto s
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if 1073741821 < g {
		goto w
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = g + 3
	goto w
I:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if g != 1073741823 {
		goto V
	}
	goto J
v:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	e = aJ
	goto d
k:
	aF = m.G1
	Fn7957(m, aF+44639, 100, aF+1407)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		e = 0
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 0
	if aH != 0 {
		e = aI
		goto d
	}
	aJ = aI
	aK = n
	goto v
u:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+152))
	at = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if at != 0 {
		c = at
		goto z
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		n = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	n = aw
	goto k
}
func Fn9544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hL = *(*int64)(unsafe.Add(a, uint32(eQ)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 47664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 122975
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, aM+122397, b)
	a = m.M
e:
	eO = m.G1
	Fn9489(m, eO+47643, 44, eO+1828)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[57])))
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
	Fn9489(m, ez+47643, aF, ez+1828)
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
	bF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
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
	eS = Fn9529(m, l3, l1+l2<<2, b+64, b+60, l2, a7, eR+47664)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 47664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 122975
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, aK+122397, b+32)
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
	Fn9489(m, ek+47643, C, ek+1828)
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
	db = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[59])))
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
	Fn9489(m, ci+47643, 47, ci+1828)
	a = m.M
	R = 0
	F = b
	goto m
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5))) = a9
	e6 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[58])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	bb = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61])))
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
	bU = Fn9495(m, bb)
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
		fF = Fn9545(m, f, d)
		a = m.M
		h = fF
		goto a
	}
	fG = m.G38
	if cd != fG {
		goto g
	}
	fH = Fn9546(m, f, d)
	a = m.M
	h = fH
	goto a
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = m.G38
	if ce == fJ {
		fK = Fn9547(m, f, d)
		a = m.M
		h = fK
		goto a
	}
	fL = m.G37
	if ce != fL {
		goto g
	}
	fM = Fn9548(m, f, d)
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
	cn = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[62])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[62])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[60])))
	bk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[63])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[64])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[65])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	f6 = m.G17
	if f5 == f6 {
		X = aS
		goto W
	}
	cv = Fn9549(m, aS, f4)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[66])))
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
	cF = Fn9495(m, bk)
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
	cK = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[67])))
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
	i = Fn9488(m, aw, cR, cS)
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[68])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[65])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[60])))
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[69])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[59])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[70])))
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
	dl = Fn9495(m, br)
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
	A = Fn9488(m, ay, dt, du)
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
	dM = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[70])))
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
	q = Fn9537(m, U, -1, 1)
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
	j = Fn9537(m, q, dQ, dQ)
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
	k = Fn9537(m, q, 1, 0)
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[65])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[72])))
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
	B = Fn9539(m, b+64, 4, hG+hH+12, dZ<<(uint(d0)%32)>>(uint(d1)%32)+int32(uint32(dZ)>>(uint(d2)%32))&d3|(dY<<(uint(d0)%32)>>(uint(d1)%32)+int32(uint32(dY)>>(uint(d2)%32))&d3))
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[65])))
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
func Fn9713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az + 106022
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az + 122975
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, az+122397, c+16)
	a = m.M
e:
	d8 = m.G1
	Fn9575(m, d8+104661, 58, d8+1036)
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
	Fn9575(m, bv+104661, 59, bv+1036)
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
	br = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[74])))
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
	ec = Fn9685(m, l3, l1+l2<<2, c+72, a6, c+68, l2, a4, eb+106022, a6)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax + 106022
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax + 122975
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ax+122397, c+48)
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
	bw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[75])))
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
	Fn9575(m, dX+104661, av, dX+1036)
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
	bB = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[76])))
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
	Fn9575(m, dG+104661, r, dG+1036)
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
	cu = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[83])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[84])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[77])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[77])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[78])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[85])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[86])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[78])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[80])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[77])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[87])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[86])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[88])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[79])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[82])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[80])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[89])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[86])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[82])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[80])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[82])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[83])))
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
	U = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[92])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dw + 1
bL:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[93])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[83])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[94])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[86])))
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
	di = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[83])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[95])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[86])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[96])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[86])))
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
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = dD + 30210
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hs
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dD+29915, c)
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
func Fn10212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, fc, b, c, fd, fe, bB, aS, ff, fg, fh, fi, bC, aT, fj, bD int32
	var fk, fl, o, aU, bE, fm, fn, fo, fp, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, fq, bN, aV, fr, bO, fs, ft, C, bP, bQ, fu, fv, bR, aW, fw int32
	var bS, fx, fy, v, aX, bT, ar, bU, fz, bV, bW, ab, fA, fB, bX, bY int32
	var bZ, b0, D, b1, fC, ac, fD, fE, fF, fG, fH, r, b2, b3, b4, b5 int32
	var fI, fJ, aY, b6, fK, fL, fM, fN, b7, ad, b8, b9, ca, cb, aZ, as int32
	var fO, fP, s, cc, cd, fQ, fR, fS, fT, ce, cf, cg, ch, ci, cj, fU int32
	var ck, a0, fV, cl, fW, fX, fY, fZ, cm, cn, f0, co, f1, f2, f3, cp int32
	var a1, f4, cq, f5, f6, E, cr, cs, f7, ct, cu, f8, a2, f9, ae, cv int32
	var cw, ga, gb, gc, cx, w, gd, cy, ge, cz, gf, gg, t, a3, cA, cB int32
	var gh, gi, at, au, cC, cD, cE, cF, cG, N, af, cH, cI, F, cJ, cK int32
	var cL, cM, cN, cO, gj, cP, a4, gk, cQ, gl, gm, cR, cS, cT, cU, O int32
	var cV, a5, gn, gp, p, cW, cX, cY, cZ, c0, gq, gr, a6, c1, a7, c2 int32
	var c3, c4, a8, gs, c5, a9, gt, c6, gu, gv, f, gw, gx, ag, c7, av int32
	var c8, gy, c9, gz, gA, gB, ba, aw, da, db, dc, dd, gC, bb, G, gD int32
	var de, bc, df, bd, dg, gE, ax, ay, az, gF, dh, be, di, dj, H, I int32
	var J, gG, dk, bf, gH, dl, gI, aA, dm, dn, gJ, g, do, dp, gK, gL int32
	var gM, ah, dq, bg, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, gN, dE, bh, gO, dF, gP, gQ, gR, gS, dG, dH, dI, dJ, dK, P int32
	var Q, gT, dL, bi, gU, dM, gV, gW, u, dN, gX, gY, gZ, dO, ai, dP int32
	var dQ, dR, dS, dT, bj, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, dU int32
	var ha, hb, dV, aB, h, aC, bk, R, S, z, bl, dW, T, dX, U, dY int32
	var x, d, dZ, hc, bm, hd, aj, d0, d1, he, hf, hg, d2, y, hh, d3 int32
	var hi, d4, hj, hk, e, d5, d6, hl, hm, hn, ho, d7, hp, d8, bn, d9 int32
	var bo, bp, ea, eb, bq, ec, hq, ak, ed, br, bs, ee, hr, ef, bt, V int32
	var hs, ht, hu, aD, bu, eg, bv, eh, hv, ei, bw, ej, hw, ek, al, bx int32
	var hx, aE, el, em, hy, hz, aF, en, eo, ep, eq, er, es, W, by, et int32
	var bz, hA, eu, hB, hC, q, ev, hD, hE, hF, hG, ew, ex, ey, ez, eA int32
	var X, eB, bA, hH, hI, aG, eC, eD, eE, eF, eG, Y, aH, aI, hJ, hK int32
	var aJ, eH, eI, eJ, eK, eL, eM, aK, hL, aL, eN, hM, hN, eO, eP, Z int32
	var aa, am, an, ao, eQ, aM, eR, eS, eT, eU, eV, eW, eX, eY, aN, aO int32
	var K, L, i, j, k, l, aP, eZ, e0, ap, A, aq, B, aQ, e1, e2 int32
	var e3, e4, aR, e5, e6, e7, e8, hO, e9, hP, fa int32
	var fb int64
	_, _, _, _ = fA, fP, hz, hK
	n = 0
	fc = m.G0
	b = fc - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fd {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		fa = n
	}
aF:
	m.G0 = b + 48
	return fa
K:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fa = hP
	goto aF
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10033(m, l0)
	a = m.M
	goto K
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aQ == 0 {
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto l
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e3 {
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	if e4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aR == 0 {
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto n
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e7 {
		goto o
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e8
	if e8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	hO = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if hO == 0 {
		goto b
	}
	e9 = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, e9+75847, aq, e9+1667)
	a = m.M
	goto b
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	ap = i
	A = j
	aq = l
	B = k
	goto e
c:
	i = l1
	j = 0
	k = K
	l = L
	goto a
i:
	ap = l1
	A = aN
	aq = aO
	B = 0
	goto e
L:
	eY = 0
	i = l1
	j = eY
	k = eY
	l = 104
	goto a
M:
	i = l1
	j = 0
	k = eX
	l = 106
	goto a
N:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bk
	if aM == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if S == 0 {
		i = h
		j = am
		k = an
		l = ao
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eV {
		i = h
		j = am
		k = an
		l = ao
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eW
	if eW != 0 {
		i = h
		j = am
		k = an
		l = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = h
	j = am
	k = an
	l = ao
	goto a
d:
	am = 0
	an = Z
	ao = aa
	goto N
O:
	Z = 0
	aa = 113
	goto d
aG:
	hL = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < eN {
		goto aH
	}
	hM = m.G31
	*(*int32)(unsafe.Add(a, uint32(hM))) = eN + 1
aH:
	hN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hN
	if aL == 0 {
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto b
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eP
	if eP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if z != 0 {
		goto aI
	}
	dW = 0
	x = dW
	d = dW
t:
	dZ = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[98])))
	bm = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[99])))
	hd = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bm, hd)
	a = m.M
	if aj == 0 {
		goto aJ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d0 {
		y = aj
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0 + 1
	y = aj
P:
	hh = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[100])))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if d4 == 0 {
		goto aK
	}
	hj = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, y, d3)
	a = m.M
	e = hj
aL:
	if e != 0 {
		goto aM
	}
	Z = y
	aa = 113
	goto d
Q:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	Fn9988(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn9988(m, Q)
	a = m.M
	Fn9988(m, Q)
	a = m.M
	Fn10214(m, P, b+8, b+4, b)
	a = m.M
	Fn10204(m, P, b+20, b+16, b+12)
	a = m.M
	gT = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dM == Q {
		goto aN
	}
	gV = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, bi, dL)
	a = m.M
	u = gV
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto R
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dN + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	gX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gX
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[102])))
	dO = 0
	ai = m.Env.PyObject_VectorcallMethod(m, gZ, b+40, int32(-2147483646), dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn9988(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto S
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dR
	if ai == dR {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dS {
		goto T
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dT
	if dT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
T:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn10215(m, P, g0, g1, g2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10050(m, P, g3, g4, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	dV = 110
aQ:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	h = P
	aC = dV
	bk = dI
	R = dJ
	S = dK
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	do = 112
	if g == 0 {
		h = l1
		aC = do
		bk = H
		R = I
		S = J
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dp + 1
aR:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	ah = m.Env.PyObject_VectorcallMethod(m, gM, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if dq < 1073741824 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
u:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	if ah == du {
		h = l1
		aC = do
		bk = H
		R = I
		S = J
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto V
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	if I == dx {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	gN = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[103])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if dF == 0 {
		goto aT
	}
	gP = m.G31
	gQ = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, bh, dE, gP)
	a = m.M
	dG = gQ
aU:
	dH = 0
	if dH <= dG {
		goto aG
	}
	i = l1
	j = 0
	k = dH
	l = 124
	goto a
aV:
	gJ = m.Env.PyObject_GetAttr(m, bf, dk)
	a = m.M
	g = gJ
	goto U
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto K
W:
	gG = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[101])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dl == 0 {
		goto aV
	}
	gI = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, bf, dk)
	a = m.M
	g = gI
	goto U
X:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto Y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bK != 0 {
		goto Z
	}
	fq = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[101])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bO == 0 {
		goto aX
	}
	fs = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, aV, bN)
	a = m.M
	C = fs
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if C != 0 {
		goto aZ
	}
	ap = l1
	A = 0
	aq = bE
	B = aU
	goto e
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		H = bH
		I = bI
		J = bJ
		goto W
	}
	dI = bH
	dJ = bI
	dK = bJ
	goto Q
aD:
	fe = m.G5
	if l2 == fe {
		goto a0
	}
	bB = 90
	aS = 0
	if l2 == aS {
		K = aS
		L = bB
		goto c
	}
	ff = m.G1
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetString(m, fh, ff+77816)
	a = m.M
	K = aS
	L = bB
	goto c
a0:
	fi = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[103])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bD == 0 {
		goto a1
	}
	fk = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aT, bC)
	a = m.M
	o = fk
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	aU = 0
	bE = 98
	if o != 0 {
		goto a3
	}
	ap = l1
	A = 0
	aq = bE
	B = aU
	goto e
a1:
	fl = m.Env.PyObject_GetAttr(m, aT, bC)
	a = m.M
	o = fl
	goto a2
a3:
	fm = m.G31
	if o == fm {
		goto aa
	}
	fn = m.G30
	if o == fn {
		goto aa
	}
	fo = m.G5
	if o != fo {
		goto a4
	}
aa:
	fp = m.G31
	bK = base.B2i32(o == fp)
	goto X
a4:
	bF = 0
	bG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bF <= bG {
		bK = bG
		goto X
	}
	i = l1
	j = 0
	k = bF
	l = 98
	goto a
Z:
	f3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[101])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cq == 0 {
		goto a5
	}
	f5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, a1, cp)
	a = m.M
	E = f5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if E != 0 {
		goto a7
	}
	ap = l1
	A = 0
	aq = 103
	B = aU
	goto e
aX:
	ft = m.Env.PyObject_GetAttr(m, aV, bN)
	a = m.M
	C = ft
	goto aY
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fu = m.G5
	if C == fu {
		goto ac
	}
	fv = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[101])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if bS == 0 {
		goto a8
	}
	fx = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aW, bR)
	a = m.M
	v = fx
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aX = 99
	if v != 0 {
		goto ba
	}
	aN = 0
	aO = aX
	goto i
ac:
	fU = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[103])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if cl == 0 {
		goto bb
	}
	fW = m.G31
	fX = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, a0, ck, fW)
	a = m.M
	cm = fX
bc:
	cn = 0
	if cn <= cm {
		goto bd
	}
	i = l1
	j = 0
	k = cn
	l = 100
	goto a
a8:
	fy = m.Env.PyObject_GetAttr(m, aW, bR)
	a = m.M
	v = fy
	goto a9
ba:
	bT = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[104])))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[105])))
	if bU < 1 {
		goto ad
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if fz != 16 {
		goto ad
	}
	bV = m.G1
	bW = bU + -1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[105]))) = bW
	ab = *(*int32)(unsafe.Add(a, uint32(bV+961508+bW<<2)+1464))
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = fb
	*(*int64)(unsafe.Add(a, uint32(ab))) = fb
	fA = m.Env.PyObject_Init(m, ab, ar)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	D = ab
be:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = v
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b1 + 1
bf:
	fC = m.G2
	ac = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	fE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[107])))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[108])))
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	fH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[110])))
	r = Fn10196(m, fD, fC+6232, fE, D, fF, fG, fH)
	a = m.M
	if r == 0 {
		ad = D
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto ae
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto af
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(fJ)
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	if fI == aY {
		goto bg
	}
	b6 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[111])))
	fL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fM = m.G25
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fL == fK {
		goto bh
	}
	b7 = 61410
bi:
	m.Env.PyErr_SetString(m, fN, b6+b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aN = aY
	aO = aX
	goto i
bg:
	as = 0
	fO = m.G5
	fP = Fn10041(m, r, fO, b+40, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(as)
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s == as {
		aN = as
		aO = aX
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto ag
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fQ = m.G31
	if s == fQ {
		goto ah
	}
	fR = m.G30
	if s == fR {
		goto ah
	}
	fS = m.G5
	if s != fS {
		goto bj
	}
ah:
	fT = m.G31
	cg = base.B2i32(s == fT)
bk:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	if cg == cj {
		goto Z
	}
	goto ac
z:
	b8 = 99
	b9 = m.G1
	Fn10022(m, b9+32866, b8, b9+1667)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	i = l1
	j = aZ
	k = aZ
	l = b8
	goto a
ad:
	fB = *(*int32)(unsafe.Add(a, uint32(ar)+152))
	bX = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ar, 0)
	a = m.M
	if bX != 0 {
		D = bX
		goto be
	}
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		ad = bY
		goto z
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	ad = b0
	goto z
bh:
	b7 = 61438
	goto bi
bj:
	ce = 0
	cf = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ce <= cf {
		cg = cf
		goto bk
	}
	i = l1
	j = 0
	k = ce
	l = 99
	goto a
bb:
	fY = m.G31
	fZ = m.Env.PyObject_SetAttr(m, a0, ck, fY)
	a = m.M
	cm = fZ
	goto bc
bd:
	f0 = m.G31
	co = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < co {
		goto bl
	}
	f1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(f1))) = co + 1
bl:
	f2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f2
	goto b
a5:
	f6 = m.Env.PyObject_GetAttr(m, a1, cp)
	a = m.M
	E = f6
	goto a6
a7:
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto ak
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	f7 = m.G5
	if E != f7 {
		goto bm
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct
	cu = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[98])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	f9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f8, a2, f9)
	a = m.M
	if ae == ct {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		w = ae
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	w = ae
al:
	gd = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[113])))
	ge = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cz == 0 {
		goto bo
	}
	gf = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, w, cy)
	a = m.M
	t = gf
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	a3 = 104
	if t == 0 {
		K = w
		L = a3
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	gh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gi = m.G43
	if gh == gi {
		goto bq
	}
	cG = b + 44
	N = 0
	af = t
	cH = -2147483648
br:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	F = Fn10021(m, af, cG, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if N == cI {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	if F == cO {
		K = cL
		L = a3
		goto c
	}
	gj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[101])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cQ == 0 {
		goto bs
	}
	gl = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, a4, cP, F)
	a = m.M
	cR = gl
bt:
	cS = 0
	if cR < cS {
		K = cS
		L = a3
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
bm:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cV + 1
bu:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	p = m.Env.PyObject_VectorcallMethod(m, gp, b+40, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	cY = 105
	if p == 0 {
		K = a5
		L = cY
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ + 1
bv:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	a6 = m.Env.PyObject_VectorcallMethod(m, gr, b+40, int32(-2147483647), c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c1 < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
B:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	if a6 == a8 {
		K = a8
		L = cY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	gs = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[101])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if c6 == 0 {
		goto bx
	}
	gu = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, a9, c5)
	a = m.M
	f = gu
by:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f != 0 {
		goto bz
	}
	aN = 0
	aO = 106
	goto i
bn:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bA
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cw, gb)
	a = m.M
	if gc == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cx = Fn10029(m, a2)
	a = m.M
	if cx == 0 {
		goto L
	}
	w = cx
	goto al
bo:
	gg = m.Env.PyObject_GetAttr(m, w, cy)
	a = m.M
	t = gg
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cC + 1
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cD + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto aq
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	cG = b + 40
	N = at
	af = au
	cH = 1
	goto br
bs:
	gm = m.Env.PyObject_SetAttr(m, a4, cP, F)
	a = m.M
	cR = gm
	goto bt
bw:
	a7 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c3 = a7
bE:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bD:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2
	goto bE
bx:
	gv = m.Env.PyObject_GetAttr(m, a9, c5)
	a = m.M
	f = gv
	goto by
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gx = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gw != gx {
		goto bF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c7 <= av {
		goto ar
	}
	if av <= c7>>1 {
		goto ar
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c8 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av + 1
	gy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(gy+av<<2))) = ag
j:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = gC
bH:
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	if G == 0 {
		goto bI
	}
	gD = m.G5
	if G != gD {
		goto bJ
	}
bI:
	de = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if de != 0 {
		bb = de
		goto bH
	}
	bc = 0
	ax = bc
	ay = bc
	az = bc
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dh = Fn10201(m, l0, gF, b+36)
	a = m.M
	if dh == 1 {
		goto aW
	}
	if dh != 0 {
		dI = ax
		dJ = ay
		dK = az
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	H = ax
	I = ay
	J = az
	goto W
bF:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ba = 0
	aw = m.Env.PyObject_VectorcallMethod(m, gB, b+40, int32(-2147483646), ba)
	a = m.M
	if aw == ba {
		eX = ba
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto j
ar:
	c9 = 0
	gz = m.Env.PyList_Append(m, f, ag)
	a = m.M
	if c9 <= gz {
		goto j
	}
	eX = c9
	goto M
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = df + 1
bL:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg + 1
bM:
	gE = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	ax = G
	ay = bd
	az = gE
	goto bK
aS:
	bg = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ds = bg
bO:
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr
	goto bO
aT:
	gR = m.G31
	gS = m.Env.PyObject_SetAttr(m, bh, dE, gR)
	a = m.M
	dG = gS
	goto aU
aN:
	gW = m.Env.PyObject_GetAttr(m, bi, dL)
	a = m.M
	u = gW
	goto aO
R:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn10215(m, P, g6, g7, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9988(m, g9)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dU
	ha = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9988(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dU
	hb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9988(m, hb)
	a = m.M
	dV = 112
	goto aQ
aI:
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dX {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dX + 1
bP:
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if U == 0 {
		x = 0
		d = T
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		x = U
		d = T
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dY + 1
	x = U
	d = T
	goto t
aJ:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bQ
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, d1, hf)
	a = m.M
	if hg == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	d2 = Fn10029(m, bm)
	a = m.M
	if d2 == 0 {
		goto O
	}
	y = d2
	goto P
aK:
	hk = m.Env.PyObject_GetAttr(m, y, d3)
	a = m.M
	e = hk
	goto aL
aM:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto au
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	if d == e {
		aE = 1
		goto C
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto D
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hn&64 == 0 {
		goto D
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ho)+84))
	if -1 < d7 {
		goto av
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hp&64 == 0 {
		goto av
	}
	d8 = 1
	if d == e {
		ak = d8
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bn == 0 {
		goto bR
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if 1 <= d9 {
		goto bS
	}
	ed = 0
bT:
	aE = ed
C:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if z == 0 {
		goto ax
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if hy == x {
		goto ax
	}
	hz = m.Env.PyException_SetTraceback(m, z, x)
	a = m.M
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = z
	if aF == 0 {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	if d == 0 {
		goto F
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ep {
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eq
	if eq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if x == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if aE == W {
		Z = W
		aa = aC
		goto d
	}
	by = m.G1
	Fn10022(m, by+75707, aC, by+1667)
	a = m.M
	Fn10204(m, h, b+24, b+28, b+32)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[103])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eu == 0 {
		goto bU
	}
	hB = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, bz, et)
	a = m.M
	q = hB
bV:
	ev = 119
	if q == 0 {
		Z = W
		aa = ev
		goto d
	}
	hD = m.G31
	if q == hD {
		goto ay
	}
	hE = m.G30
	if q == hE {
		goto ay
	}
	hF = m.G5
	if q != hF {
		goto bW
	}
ay:
	hG = m.G31
	ey = base.B2i32(q == hG)
bX:
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	if ey != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eB + 1
bY:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	aG = m.Env.PyObject_VectorcallMethod(m, hI, b+40, int32(-2147483647), bA)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		goto aA
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eD
	if eD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	if aG != 0 {
		goto bZ
	}
	Z = bA
	aa = 120
	goto d
D:
	hx = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aE = hx
	goto C
av:
	if d7&67108864 == 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= br {
		goto b0
	}
	bx = 0
aB:
	aE = bx
	goto C
f:
	ed = ak
	goto bT
bR:
	bq = d
b1:
	if bq == 0 {
		goto b2
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if ec != e {
		bq = ec
		goto b1
	}
	ak = d8
	goto f
bS:
	bo = bn + 16
	bp = d9 + -1
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(bo)))
	eb = base.B2i32(ea == e)
	if ea == e {
		ak = eb
		goto f
	}
	if bp != 0 {
		bo = bo + 4
		bp = bp + -1
		goto b3
	}
	ak = eb
	goto f
b2:
	hq = m.G14
	ak = base.B2i32(e == hq)
	goto f
b0:
	bs = e + 16
	ee = br
b4:
	hr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d == hr {
		goto b5
	}
	ef = ee + -1
	if ef != 0 {
		bs = bs + 4
		ee = ef
		goto b4
	}
	bt = 0
b6:
	V = *(*int32)(unsafe.Add(a, uint32(e+16+bt<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+84))
	if -1 < ht {
		goto g
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hu&64 == 0 {
		goto g
	}
	aD = 1
	if d == V {
		al = aD
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bu == 0 {
		goto b7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if eg < 1 {
		goto g
	}
	bv = bu + 16
	eh = eg
b8:
	hv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if hv == V {
		al = aD
		goto h
	}
	ei = eh + -1
	if ei == 0 {
		goto g
	}
	bv = bv + 4
	eh = ei
	goto b8
b5:
	bx = 1
	goto aB
h:
	bx = al
	goto aB
b9:
	al = 0
	goto h
g:
	ek = bt + 1
	if ek != br {
		bt = ek
		goto b6
	}
	goto b9
b7:
	bw = d
ca:
	if bw == 0 {
		goto cb
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ej != V {
		bw = ej
		goto ca
	}
	al = aD
	goto h
cb:
	hw = m.G14
	if V == hw {
		al = aD
		goto h
	}
	goto g
bU:
	hC = m.Env.PyObject_GetAttr(m, bz, et)
	a = m.M
	q = hC
	goto bV
bW:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ex < ew {
		am = q
		an = ew
		ao = ev
		goto N
	}
	ey = ex
	goto bX
k:
	eG = m.Env.PyThreadState_Get(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aI == 0 {
		goto aC
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if hJ == Y {
		goto aC
	}
	hK = m.Env.PyException_SetTraceback(m, aI, Y)
	a = m.M
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(eG)+88))
	*(*int32)(unsafe.Add(a, uint32(eG)+88)) = aI
	if aJ == 0 {
		goto H
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto H
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	if aH == 0 {
		goto I
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto I
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	if Y == 0 {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	Z = aK
	aa = 121
	goto d
bZ:
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eE {
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eF
	if eF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto k
}
func Fn11929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	id = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30144
	gr = m.G10
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aX+122397, b)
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
	Fn11698(m, gm+99278, 574, gm+1643)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD + 30144
	ia = m.G10
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, bD+122397, b+32)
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
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[120])))
	bT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[121])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[122])))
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
	Fn11698(m, f3+99278, v, f3+1643)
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
	gv = Fn11866(m, l3, cv, b+64, bO, b+80, l2, aW, gu+102489, bO)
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
	gq = Fn11866(m, l3, cv, b+64, bK, b+80, l2, aW, gp+102489, bK)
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
	cJ = Fn11701(m, bT)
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
	y = Fn11686(m, al, cS, cT, bW)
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
	cY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[123])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[124])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[120])))
	bX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[125])))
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
	db = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[126])))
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
	da = Fn11701(m, bX)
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
	c = Fn11686(m, an, dj, dk, b0)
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
	g8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[120])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[127])))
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
	A = Fn11686(m, ap, dx, dy, b4)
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
	ds = Fn11701(m, b1)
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
	dD = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[128])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[120])))
	cb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[129])))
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
	D = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[130])))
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
	Fn11661(m, ei)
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
	ht = Fn11930(m)
	a = m.M
	if ht == 0 {
		ei = B
		goto ai
	}
	goto E
by:
	ce = 0
	hs = Fn11930(m)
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
	dU = Fn11701(m, cb)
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
	ep = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[131])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[132])))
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
	hP = Fn11930(m)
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[133])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[120])))
	ck = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[134])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[135])))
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
	eB = Fn11701(m, ck)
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
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[128])))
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
	a4 = Fn11686(m, av, eN, eM, eO)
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
	fi = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[136])))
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
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[137])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[124])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[138])))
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
func Fn12692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hg = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 44966
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 30144
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aE+122397, b+48)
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
	Fn12445(m, fz+44924, 994, fz+854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 44966
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 30144
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, a7+122397, b+80)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[141])))
	br = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[142])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[143])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f2
	ct = 0
	c = Fn12434(m, Q, aF, aG, ct)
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
	gk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[141])))
	bE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[145])))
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
	i = Fn12434(m, R, aI, aJ, dc)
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
	Fn12445(m, fg+44924, aA, fg+854)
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
	fH = Fn12564(m, l3, b4, b+128, bi, b+112, l2, aD, fG+44966, bi)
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
	fC = Fn12564(m, l3, b4, b+128, be, b+112, l2, aD, fB+44966, be)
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
	gL = m.G86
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
	gN = Fn12571(m, T, G)
	a = m.M
	bQ = gN
ak:
	if bQ == 0 {
		goto k
	}
K:
	ed = m.G1
	Fn12445(m, ed+44924, 996, ed+854)
	a = m.M
	Fn12582(m, ai, b+156, b+152, b+148)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ee + 1
bh:
	gV = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[146])))
	ef = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ef {
		ae = bR
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ef + 1
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[146])))
	ae = gX
bi:
	eg = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[141])))
	bS = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[147])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[148])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ha
	et = 0
	aQ = Fn12434(m, U, aP, aO, et)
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
	bt = Fn12448(m, br)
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
	ge = Fn12603(m)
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
	cT = 30144
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS + cT
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, cS+59132, b+32)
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
	f9 = m.Env.PyErr_Format(m, f8, f6+122481, b)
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
	cG = 30144
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	ga = m.G25
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, cF+59132, b+16)
	a = m.M
	by = bx
	goto q
by:
	cG = 122975
	goto bz
bs:
	gi = m.T0[bC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gj = Fn12606(m, gi)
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
	cT = 122975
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
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[150])))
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
	bF = Fn12448(m, bE)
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
	gy = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[141])))
	bK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[147])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[151])))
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
	dx = Fn12448(m, bK)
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gK
	dH = 0
	av = Fn12434(m, S, aK, aL, dH)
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
	ej = Fn12448(m, bS)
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
func Fn13147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	gC = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 45318
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 30144
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, av+122397, b+32)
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
	Fn13086(m, eV+45181, 66, eV+1308)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 45318
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS + 30144
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aS+122397, b+64)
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
	Fn13086(m, eG+45181, ak, eG+1308)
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
	e4 = Fn13133(m, l3, bp, b+104, a0, b+96, l2, au, e3+45318, a0)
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
	eZ = Fn13133(m, l3, bp, b+104, aX, b+96, l2, au, eY+45318, aX)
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
	bB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[155])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[156])))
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
	d = Fn13089(m, ad, bQ, bR)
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
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[158])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[155])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[156])))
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
	g = Fn13089(m, ae, cq, cr)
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[159])))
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
	Fn13086(m, c7+45181, z, c7+1308)
	a = m.M
	Fn13148(m, aE, b+120, b+124, b+116)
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
	Fn13149(m, f7, U, V, W)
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
	Fn13086(m, dL+45181, 67, dL+1308)
	a = m.M
	Fn13148(m, az, b+116, b+124, b+120)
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
	Fn13149(m, gl, Y, Z, aa)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ex + 92833
	gw = m.G27
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, ex+10998, b)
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
	en = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[160])))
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
	fT = m.Env.PyErr_Format(m, fS, fQ+11047, b+16)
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
	fI = m.Env.Py_EnterRecursiveCall(m, fH+19140)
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
	m.Env.PyErr_SetString(m, fM, fK+55227)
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
	cW = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[160])))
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
	fX = m.Env.Py_EnterRecursiveCall(m, fW+19140)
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
	m.Env.PyErr_SetString(m, f1, fZ+55227)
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
	gb = m.Env.Py_EnterRecursiveCall(m, ga+19140)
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
	m.Env.PyErr_SetString(m, gf, gd+55227)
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
	gr = m.Env.Py_EnterRecursiveCall(m, gq+19140)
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
	m.Env.PyErr_SetString(m, gv, gt+55227)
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
