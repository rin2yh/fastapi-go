//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p56"
	"unsafe"
)

func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, o, p, t, S, T, d, k, U, V, W, l, u int32
	var c, v, X, q, Y, i, w, n, Z, aa, ab, x, y, z, ac, ad int32
	var ae, A, B, e, C, D, E, F, G, H, r, I, J, K, L, af int32
	var ag, ah, ai, j, N, f, g, O, P, h int32
	var aj int64
	_, _ = W, ab
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	R = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == s {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 60874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, n+94797, b)
	a = m.M
a:
	B = m.G1
	Fn814(m, B+60851, 80, B+3294)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		h = f
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+84))
	ah = m.G12
	ai = m.G11
	if ag&402653184 != 0 {
		goto m
	}
	j = ah
n:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = j
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	f = j
	g = c
	goto c
h:
	Fn796(m, I)
	a = m.M
	J = m.G1
	Fn814(m, J+60851, 81, J+3294)
	a = m.M
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		f = K
		g = L
		goto c
	}
	h = K
	goto b
d:
	C = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	if C == -1 {
		I = e
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if C != 0 {
		goto l
	}
	F = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		r = F
		goto o
	}
	H = m.G11
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	r = H
o:
	if c != 0 {
		f = r
		g = c
		goto c
	}
	h = r
	goto b
p:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto q
	}
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_GivenExceptionMatches(m, z, ad)
	a = m.M
	if ae == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	A = Fn817(m, q)
	a = m.M
	if A != 0 {
		e = A
		goto d
	}
r:
	I = 0
	goto h
s:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	v = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, X, q, Y)
	a = m.M
	if i == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	e = i
	goto d
f:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
g:
	S = m.G1
	T = Fn915(m, l3, l1+l2<<2, b+64, b+76, l2, o, S+60874)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto s
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 60874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+94797, b+32)
	a = m.M
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto g
m:
	j = ai
	goto n
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eo, b, bq, ep, aS, br, eq, er, h, bs, bt, bu, es, et, eu, ev int32
	var ew, bv, bw, aT, ex, ey, ez, eA, bx, eB, aU, eC, Z, by, bz, eD int32
	var eE, eF, bA, k, eG, bB, eH, bC, eI, eJ, l, eK, bD, eL, bE, eM int32
	var eN, O, bF, bG, eO, eP, aV, aW, bH, bI, bJ, bK, aa, P, bL, bM int32
	var bN, e, bO, bP, bQ, bR, bS, bT, Q, bU, eQ, eR, eS, eT, bV, bW int32
	var bX, bY, bZ, ab, au, b0, b1, av, eU, eV, eW, b2, F, b3, eX, b4 int32
	var eY, b5, eZ, e0, w, e1, b6, e2, b7, e3, e4, x, aX, b8, b9, ac int32
	var aY, c, ca, e5, aZ, e6, ad, cb, cc, cd, e7, e8, e9, a0, fa, a1 int32
	var ae, ce, cf, fb, a2, fc, af, cg, ch, ci, fd, fe, ff, a3, fg, a4 int32
	var ag, cj, ck, fh, a5, fi, ah, cl, cm, fj, fk, fl, cn, r, fm, co int32
	var fn, cp, fo, fp, y, cq, cr, fq, cs, fr, ct, fs, ft, R, cu, cv int32
	var fu, fv, a6, a7, cw, cx, cy, cz, cA, S, ai, cB, cC, f, cD, cE int32
	var cF, cG, cH, cI, a8, cJ, fw, fx, cK, cL, cM, aw, fy, cN, cO, g int32
	var a9, ax, G, B, fz, fA, cP, fB, ba, cQ, bb, cR, bc, cS, bd, cT int32
	var cU, fC, fD, fE, cV, cW, cX, j, cY, cZ, fF, fG, c0, fH, be, fI int32
	var aj, c1, c2, fJ, fK, fL, c3, z, fM, fN, ak, al, c4, c5, bf, bg int32
	var c6, c7, C, H, ay, az, c8, d, c9, da, db, dc, dd, fO, fP, fQ int32
	var fR, de, df, I, dg, dh, D, di, dj, dk, dl, dm, dn, do, bh, dp int32
	var s, t, i, fS, fT, fU, fV, E, fW, dq, fX, dr, fY, fZ, J, ds int32
	var dt, du, dv, dw, f0, f1, dx, dy, f2, bi, f3, am, dz, dA, f4, f5 int32
	var f6, dB, A, f7, dC, f8, dD, f9, ga, u, dE, dF, dG, dH, dI, dJ int32
	var gb, gc, gd, ge, v, dK, dL, gf, gg, bj, bk, dM, dN, dO, dP, T int32
	var dQ, an, dR, dS, dT, dU, dV, dW, dX, dY, K, U, V, W, X, Y int32
	var dZ, d0, aA, aB, aC, aD, aE, d1, d2, d3, d4, bl, bm, bn, bo, bp int32
	var aF, aG, ao, aH, aI, aJ, d5, d6, aK, aL, aM, aN, aO, d7, d8, L int32
	var N, d9, n, o, p, q, ea, ap, aq, ar, as, eb, ec, ed, ee, ef int32
	var eg, aP, eh, ei, aQ, ej, ek, aR, el, em, en, at int32
	var gh int64
	_, _, _ = ew, eA, eW
	eo = m.G0
	b = eo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bq = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	gh = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	if l3 == 0 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto d
	}
	if aS == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	br = 0
	eq = m.G1
	er = Fn1066(m, l3, l1+l2<<2, b+56, b+72, br, aS, eq+52278)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if er < br {
		goto aC
	}
	if h != 0 {
		goto aD
	}
	bt = b + 56
aE:
	bu = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 52278
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bu+84514, b+48)
	a = m.M
aC:
	if h == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < el {
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = em
	if em != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	en = m.G1
	Fn969(m, en+52259, 396, en+4316)
	a = m.M
	at = 0
i:
	m.G0 = b + 80
	return at
E:
	if ar == 0 {
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eb {
		goto m
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec
	if ec != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	if as == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	if aq == 0 {
		goto o
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		at = ap
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		at = ap
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ek
	if ek != 0 {
		at = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	at = ap
	goto i
a:
	ea = m.G1
	Fn969(m, ea+52259, q, ea+4316)
	a = m.M
	ap = 0
	aq = n
	ar = o
	as = p
	goto E
b:
	d9 = 0
	n = L
	o = d9
	p = d9
	q = N
	goto a
F:
	L = 0
	N = 397
	goto b
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		n = aL
		o = aM
		p = aN
		q = aO
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		n = aL
		o = aM
		p = aN
		q = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = aL
	o = aM
	p = aN
	q = aO
	goto a
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d5 {
		goto H
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6
	if d6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if aF == 0 {
		n = aG
		o = aH
		p = aI
		q = aJ
		goto a
	}
	aK = aF
	aL = aG
	aM = aH
	aN = aI
	aO = aJ
	goto G
r:
	aF = 0
	aG = bl
	ao = bm
	aH = bn
	aI = bo
	aJ = bp
	goto q
I:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if b2 != 0 {
		goto aF
	}
	if 1073741823 < F {
		goto J
	}
	b3 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	eX = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[5])))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b5 == 0 {
		goto aG
	}
	eZ = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, h, b4)
	a = m.M
	w = eZ
aH:
	if w == 0 {
		L = Q
		N = bU
		goto b
	}
	e1 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[6])))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if b7 == 0 {
		goto aI
	}
	e3 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, b6)
	a = m.M
	x = e3
aJ:
	if x != 0 {
		goto aK
	}
	aX = 0
	bl = aX
	bm = w
	bn = aX
	bo = aX
	bp = 397
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av + 52278
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av + 24961
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, av+94797, b+16)
	a = m.M
	goto d
aL:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	aU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	eC = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aU, eC)
	a = m.M
	if Z == 0 {
		goto aM
	}
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < by {
		k = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = by + 1
	k = Z
K:
	eG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[5])))
	eH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bC == 0 {
		goto aN
	}
	eI = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, h, bB)
	a = m.M
	l = eI
aO:
	if l == 0 {
		goto L
	}
	eK = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[6])))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bE == 0 {
		goto aP
	}
	eM = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	O = eM
aQ:
	if O == 0 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = m.G21
	if eO == eP {
		goto aR
	}
	aa = k
	P = 0
	bL = b + 60
	bM = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bN = 0
	e = Fn965(m, aa, bL, bM, bN)
	a = m.M
	if P == bN {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	Q = 0
	bU = 397
	if e == Q {
		L = Q
		N = bU
		goto b
	}
	eQ = m.G12
	if e == eQ {
		goto P
	}
	eR = m.G11
	if e == eR {
		goto P
	}
	eS = m.G5
	if e != eS {
		goto aT
	}
P:
	eT = m.G12
	b2 = base.B2i32(e == eT)
	goto I
C:
	if l2 != 0 {
		goto D
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 52278
	ex = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = m.G10
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aT+84514, b)
	a = m.M
	goto d
aD:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bs != 0 {
		goto aL
	}
	bt = b + 56 | 4
	goto aE
aM:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aU
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bz, eE)
	a = m.M
	if eF == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bA = Fn972(m, aU)
	a = m.M
	if bA == 0 {
		goto F
	}
	k = bA
	goto K
aN:
	eJ = m.Env.PyObject_GetAttr(m, h, bB)
	a = m.M
	l = eJ
	goto aO
L:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ab = 0
	au = 397
	if l == ab {
		L = ab
		N = au
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		L = ab
		N = au
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		L = ab
		N = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = ab
	N = au
	goto b
aP:
	eN = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	O = eN
	goto aQ
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aV:
	bI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bI + 1
aW:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	aa = aV
	P = aW
	bL = b + 56
	bM = 2
	goto aS
aT:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bV <= bW {
		b2 = bW
		goto I
	}
	bX = 0
	bl = bX
	bm = e
	bn = bV
	bo = bX
	bp = 397
	goto r
c:
	ca = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[7])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[10])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aZ, e6)
	a = m.M
	if ad == 0 {
		goto aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb < 1073741824 {
		goto aY
	}
	if c != ad {
		goto t
	}
e:
	ck = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[7])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[11])))
	fi = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a5, fi)
	a = m.M
	if ah == 0 {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		r = ah
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl + 1
	r = ah
S:
	fm = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[5])))
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cp == 0 {
		goto a0
	}
	fo = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, h, co)
	a = m.M
	y = fo
a1:
	cq = 399
	cr = 0
	if y != 0 {
		goto a2
	}
	bl = 0
	bm = r
	bn = c
	bo = cr
	bp = cq
	goto r
T:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	c = aY
	goto c
aI:
	e4 = m.Env.PyObject_GetAttr(m, w, b6)
	a = m.M
	x = e4
	goto aJ
aF:
	if 1073741823 < F {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	if F == 1073741823 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == 0 {
		aY = e
		goto T
	}
	c = e
	goto c
aG:
	e0 = m.Env.PyObject_GetAttr(m, h, b4)
	a = m.M
	w = e0
	goto aH
aK:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		c = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
	if ac == 1073741823 {
		c = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	if ac != 0 {
		c = x
		goto c
	}
	aY = x
	goto T
V:
	n = d3
	o = c
	p = 0
	q = d4
	goto a
j:
	d3 = Q
	d4 = 398
	goto V
W:
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d1 {
		n = aA
		o = aB
		p = aD
		q = aE
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d2
	if d2 != 0 {
		n = aA
		o = aB
		p = aD
		q = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	n = aA
	o = aB
	p = aD
	q = aE
	goto a
f:
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto X
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	if W == 0 {
		n = U
		o = V
		p = X
		q = Y
		goto a
	}
	aA = U
	aB = V
	aC = W
	aD = X
	aE = Y
	goto W
g:
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[12])))
	if fT == 0 {
		goto Y
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[13])))
	E = Fn959(m, fV)
	a = m.M
	if E == 0 {
		goto Z
	}
	fW = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[14])))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dr == 0 {
		goto a3
	}
	fY = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, E, dq)
	a = m.M
	J = fY
a4:
	if J != 0 {
		goto a5
	}
	K = E
	U = s
	V = i
	W = 0
	X = t
	Y = 405
	goto f
u:
	dp = 0
	s = dp
	t = dp
	i = c
	goto g
t:
	cf = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[7])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[15])))
	fc = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fb, a2, fc)
	a = m.M
	if af == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg < 1073741824 {
		goto a7
	}
	if c == af {
		goto e
	}
	goto u
aa:
	if 1073741823 < a1 {
		goto ab
	}
	ce = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	if c != ae {
		goto t
	}
	goto e
aX:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a8
	}
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cd, e8)
	a = m.M
	if e9 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	a0 = Fn972(m, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = fa
	ae = a0
	goto aa
aY:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	a1 = cc
	ae = ad
	goto aa
ab:
	if c == ae {
		goto e
	}
	goto t
ac:
	if 1073741823 < a4 {
		goto ad
	}
	cj = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	if c != ag {
		goto u
	}
	goto e
a6:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a9
	}
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, ci, fe)
	a = m.M
	if ff == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	a3 = Fn972(m, a2)
	a = m.M
	if a3 == 0 {
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = fg
	ag = a3
	goto ac
a7:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	a4 = ch
	ag = af
	goto ac
ad:
	if c != ag {
		goto u
	}
	goto e
v:
	d3 = bh
	d4 = 399
	goto V
aZ:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto ba
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cm, fk)
	a = m.M
	if fl == 0 {
		bh = Q
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cn = Fn972(m, a5)
	a = m.M
	if cn == 0 {
		bh = Q
		goto v
	}
	r = cn
	goto S
a0:
	fp = m.Env.PyObject_GetAttr(m, h, co)
	a = m.M
	y = fp
	goto a1
a2:
	fq = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[6])))
	fr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if ct == 0 {
		goto bb
	}
	fs = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, y, cs)
	a = m.M
	R = fs
bc:
	if R != 0 {
		goto bd
	}
	aF = y
	aG = 0
	ao = r
	aH = c
	aI = cr
	aJ = cq
	goto q
bb:
	ft = m.Env.PyObject_GetAttr(m, y, cs)
	a = m.M
	R = ft
	goto bc
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	fu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fv = m.G21
	if fu == fv {
		goto be
	}
	cA = b + 60
	S = 0
	ai = r
	cB = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cC = 0
	f = Fn965(m, ai, cA, cB, cC)
	a = m.M
	if S == cC {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto ag
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	a8 = 0
	if f == a8 {
		bh = a8
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fw = m.G30
	if cJ == fw {
		goto bg
	}
	fx = m.G31
	if cJ != fx {
		goto bh
	}
bg:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		g = f
		a9 = cK
		ax = cK
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cL + 1
	cM = 0
	g = f
	a9 = cM
	ax = cM
ah:
	G = a9
	B = 0
bi:
	if ax != 0 {
		goto bj
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fA = m.G30
	cP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fz != fA {
		goto bk
	}
	if cP <= G {
		goto k
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(fB+G<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cQ < 1073741824 {
		bc = ba
		cS = cQ
		goto ai
	}
	bd = ba
aj:
	cX = G + 1
	j = bd
bl:
	if B == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	fF = m.G5
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if j == fG {
		G = cX
		B = j
		goto bi
	}
	c0 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[7])))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[8])))
	fI = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fH, be, fI)
	a = m.M
	if aj == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		z = aj
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1 + 1
	z = aj
ak:
	fM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fN = m.G21
	if fM == fN {
		goto bn
	}
	C = 0
	H = z
	ay = -2147483647
	az = b + 60
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	c8 = 0
	d = Fn965(m, H, az, ay, c8)
	a = m.M
	if C == c8 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	dd = 403
	if d == 0 {
		do = dd
		goto am
	}
	fO = m.G12
	if d == fO {
		goto an
	}
	fP = m.G11
	if d == fP {
		goto an
	}
	fQ = m.G5
	if d != fQ {
		goto bo
	}
an:
	fR = m.G12
	df = base.B2i32(d == fR)
bp:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if df != 0 {
		goto bq
	}
	if 1073741823 < I {
		goto ao
	}
	dg = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		D = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
	D = j
h:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		s = j
		t = f
		i = D
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		s = j
		t = f
		i = D
		goto g
	}
	dm = j
	dn = D
br:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = dm
	t = f
	i = dn
	goto g
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cw {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cw + 1
bs:
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto aq
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	cA = b + 56
	S = a7
	ai = a6
	cB = 2
	goto bf
bh:
	aw = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aw == 0 {
		n = a8
		o = c
		p = f
		q = 400
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	if cN != 0 {
		g = aw
		a9 = -1
		ax = cN
		goto ah
	}
	cO = 0
	K = aw
	U = cO
	V = c
	W = cO
	X = f
	Y = 400
	goto f
am:
	K = g
	U = j
	V = c
	W = 0
	X = f
	Y = do
	goto f
ar:
	do = 403
	goto am
k:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto bu
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW == 0 {
		dm = B
		dn = c
		goto br
	}
bu:
	s = B
	t = f
	i = c
	goto g
bj:
	cT = m.T0[ax].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cT != 0 {
		cX = G
		j = cT
		goto bl
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto k
	}
	fC = m.G25
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = Fn993(m, cU, fD)
	a = m.M
	if fE != 0 {
		goto bv
	}
	K = g
	U = B
	V = c
	W = 0
	X = f
	Y = 400
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cS + 1
	bd = bc
	goto aj
bk:
	if cP <= G {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+16+G<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cR {
		bd = bb
		goto aj
	}
	bc = bb
	cS = cR
	goto ai
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bw
	}
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c2, fK)
	a = m.M
	if fL == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c3 = Fn972(m, be)
	a = m.M
	if c3 == 0 {
		goto ar
	}
	z = c3
	goto ak
bn:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	al = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c4 + 1
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c5 + 1
by:
	bf = 2
	bg = b + 56
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c6 {
		C = al
		H = ak
		ay = bf
		az = bg
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c7
	if c7 != 0 {
		C = al
		H = ak
		ay = bf
		az = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = al
	H = ak
	ay = bf
	az = bg
	goto y
bo:
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= de {
		df = de
		goto bp
	}
	K = g
	U = j
	V = c
	W = d
	X = f
	Y = dd
	goto f
bq:
	if 1073741823 < I {
		D = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	if I == 1073741823 {
		D = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		D = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = d
	goto h
as:
	n = s
	o = i
	p = t
	q = dY
	goto a
Z:
	dY = 405
	goto as
Y:
	dy = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[7])))
	bi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[13])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if am == 0 {
		goto bz
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		A = am
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dz + 1
	A = am
at:
	f7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[16])))
	f8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dD == 0 {
		goto bA
	}
	f9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, A, dC)
	a = m.M
	u = f9
bB:
	if u != 0 {
		goto bC
	}
	aA = s
	aB = i
	aC = A
	aD = t
	aE = 406
	goto W
a3:
	fZ = m.Env.PyObject_GetAttr(m, E, dq)
	a = m.M
	J = fZ
	goto a4
a5:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	du = m.Env.PyObject_IsSubclass(m, i, J)
	a = m.M
	if du == -1 {
		aF = 0
		aG = s
		ao = J
		aH = i
		aI = t
		aJ = 405
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if du != 0 {
		goto Y
	}
	f0 = m.G51
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	dx = 0
	Fn1004(m, f1, dx, dx)
	a = m.M
	goto Z
A:
	dY = 406
	goto as
bz:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bD
	}
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dA, f5)
	a = m.M
	if f6 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	dB = Fn972(m, bi)
	a = m.M
	if dB == 0 {
		goto A
	}
	A = dB
	goto at
bA:
	ga = m.Env.PyObject_GetAttr(m, A, dC)
	a = m.M
	u = ga
	goto bB
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ax
	}
	gb = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, u, i)
	a = m.M
	v = gb
ay:
	if v != 0 {
		goto bE
	}
	aK = u
	aL = s
	aM = i
	aN = t
	aO = 406
	goto G
ax:
	if dH == 0 {
		goto bF
	}
	gc = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if gc != 0 {
		gd = Fn977(m, u, i)
		a = m.M
		v = gd
		goto ay
	}
bF:
	ge = Fn978(m, u, i)
	a = m.M
	v = ge
	goto ay
bE:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	gf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gg = m.G21
	if gf == gg {
		goto bG
	}
	T = 0
	dQ = b + 60
	an = v
	dR = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	dS = 0
	dT = Fn965(m, an, dQ, dR, dS)
	a = m.M
	if T == dS {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto aA
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aA:
	if dT == 0 {
		goto A
	}
	ap = dT
	aq = s
	ar = i
	as = t
	goto E
bG:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dM + 1
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dN + 1
bJ:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	T = bk
	dQ = b + 56
	an = bj
	dR = 2
	goto bH
}
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eB, b, bo, eC, bp, eD, eE, eF, bJ, eG, bK, eH, bL, bM, h, bN int32
	var bO, eI, eJ, eK, eL, bq, eM, eN, eO, eP, bP, aW, eQ, eR, eS, bQ int32
	var bR, bS, bT, eT, eU, eV, eW, ah, bU, ai, bV, bW, eX, eY, bX, bY int32
	var eZ, br, e0, at, bZ, b0, e1, e2, e3, b1, w, e4, e5, bs, bt, b2 int32
	var b3, b4, b5, y, b6, b7, I, e6, J, b8, i, b9, ca, cb, cc, cd int32
	var ce, cf, e7, bu, e8, au, cg, ch, e9, fa, fb, ci, r, cj, fc, bv int32
	var fd, av, ck, cl, fe, ff, fg, cm, K, fh, cn, fi, co, fj, fk, aj int32
	var ak, fl, fm, bw, bx, cp, cq, cr, cs, ct, aw, al, cu, c, cv, cw int32
	var cx, cy, cz, cA, cB, cC, aX, fn, cD, fo, cE, fp, fq, f, by, fr int32
	var cF, fs, cG, ft, fu, s, cH, ax, fv, fw, d, cI, bz, cJ, cK, cL int32
	var e, fx, fy, fz, fA, cM, cN, j, cO, fB, fC, fD, g, cP, fE, fF int32
	var fG, fH, cQ, fI, cR, fJ, fK, t, fL, fM, fN, fO, cS, cT, cU, cV int32
	var cW, fP, bA, fQ, ay, cX, cY, fR, fS, fT, cZ, u, fU, c0, fV, c1 int32
	var fW, fX, am, fY, fZ, bB, bC, c2, c3, c4, c5, az, an, c6, c7, ao int32
	var c8, c9, da, db, dc, dd, f0, f1, f2, de, df, f3, dg, f4, dh, f5 int32
	var f6, L, di, f7, bD, f8, aA, dj, dk, f9, ga, gb, dl, ap, dm, dn int32
	var do, dp, gc, gd, x, ge, dq, gf, dr, gg, gh, aq, ds, gi, gj, bE int32
	var bF, dt, du, dv, dw, aB, bG, dx, dy, ar, dz, dA, dB, dC, gk, gl int32
	var gm, dD, dE, dF, z, dG, gn, gp, gq, gr, dH, dI, dJ, aY, aC, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, dK, dL, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, dM, dN, aD, aE, aF, aG, aH, aI, aJ, aK, dO, dP, aL, A int32
	var B, C, D, E, F, G, H, dQ, dR, dS, bg, k, l, n, o, p int32
	var q, dT, aM, dU, N, O, P, Q, R, S, T, U, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, V, W, X, as, Y, Z, aa, d5, bH, aN int32
	var aO, aP, aQ, aR, aS, aT, d6, d7, ab, ac, ad, ae, af, ag, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, v, bh, ei, ej, bi, ek, el, bj int32
	var em, en, bk, eo, ep, bI, eq, gs, gt, gu, gv, gw, aU, er, es, bl int32
	var et, eu, bm, ev, ew, bn, ex, ey, ez, aV int32
	var eA, gx, gy int64
	_, _, _ = eP, eS, gw
	eB = m.G0
	b = eB - 112
	m.G0 = b
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	bo = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	gx = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	if l3 == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto c
	}
	if bp == 0 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	eD = m.G1
	eE = Fn2959(m, l3, l1+l2<<2, b+80, b+64, 0, bp, eD+4957)
	a = m.M
	if -1 < eE {
		goto aw
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aU = eF
ax:
	if aU == 0 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bl == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < et {
		goto l
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eu
	if eu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
m:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn == 0 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ex {
		goto n
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ey
	if ey != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
n:
	ez = m.G1
	Fn2863(m, ez+4935, 223, ez+2139)
	a = m.M
	aV = 0
i:
	m.G0 = b + 112
	return aV
o:
	eq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bI)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 4957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	gu = m.G10
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, eq+84514, b+48)
	a = m.M
	aU = h
	goto ax
b:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bh == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bi == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj == 0 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk == 0 {
		aV = v
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		aV = v
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		aV = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aV = v
	goto i
j:
	if ab == 0 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if af == 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto t
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eb
	if eb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ec {
		goto u
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ed
	if ed != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ae == 0 {
		v = ac
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eg {
		v = ac
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eh
	if eh != 0 {
		v = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	v = ac
	goto b
w:
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aS
		ag = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aS
		ag = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aS
	ag = aT
	goto j
d:
	d5 = m.G1
	Fn2863(m, d5+4935, as, d5+2139)
	a = m.M
	bH = 0
	if Y == bH {
		ab = V
		ac = bH
		ad = W
		ae = X
		af = Z
		ag = aa
		goto j
	}
	aN = V
	aO = bH
	aP = W
	aQ = X
	aR = Y
	aS = Z
	aT = aa
	goto w
F:
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	V = dX
	W = dZ
	X = d0
	as = d1
	Y = d2
	Z = d3
	aa = d4
	goto d
g:
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		V = N
		W = P
		X = Q
		as = R
		Y = S
		Z = T
		aa = U
		goto d
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dW
	if dW != 0 {
		V = N
		W = P
		X = Q
		as = R
		Y = S
		Z = T
		aa = U
		goto d
	}
	dX = N
	dY = O
	dZ = P
	d0 = Q
	d1 = R
	d2 = S
	d3 = T
	d4 = U
	goto F
h:
	dU = m.G1
	Fn2863(m, dU+4935, aM, dU+2139)
	a = m.M
	v = 0
	goto b
G:
	if bQ != 0 {
		goto ay
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		v = bR
		goto b
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	v = bT
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW + 4957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW + 24961
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aW+94797, b+16)
	a = m.M
	goto c
az:
	bP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto G
	}
	aM = 232
	goto h
D:
	if l2 != 0 {
		goto E
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq + 4957
	eM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, bq+84514, b)
	a = m.M
	goto c
aw:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ != 0 {
		bM = bJ
		goto aA
	}
	eG = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < bK {
		goto aB
	}
	eH = m.G12
	*(*int32)(unsafe.Add(a, uint32(eH))) = bK + 1
aB:
	bL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	bM = bL
aA:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == 0 {
		bI = b + 80
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bN == 0 {
		bI = b + 80 | 4
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == 0 {
		bI = b + 80 | 8
		goto o
	}
	eI = m.G12
	if h == eI {
		goto H
	}
	eJ = m.G11
	if h == eJ {
		goto H
	}
	eK = m.G5
	if h != eK {
		goto az
	}
H:
	eL = m.G12
	bQ = base.B2i32(h == eL)
	goto G
ay:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[21])))
	if eU == 0 {
		goto I
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[22])))
	ah = Fn2858(m, eW)
	a = m.M
	if ah == 0 {
		goto J
	}
	bU = m.Env.PyObject_IsInstance(m, h, ah)
	a = m.M
	if bU != -1 {
		goto aC
	}
	ai = 0
	N = ai
	O = ah
	P = ai
	Q = ai
	R = 234
	S = ai
	T = ai
	U = ai
	goto g
I:
	bY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[23])))
	br = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[24])))
	e0 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, br, e0)
	a = m.M
	if at == 0 {
		goto aD
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bZ {
		w = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ + 1
	w = at
K:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e5 = m.G21
	if e4 == e5 {
		goto aE
	}
	y = 0
	b6 = b + 80 | 4
	b7 = -2147483648
	I = w
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	e6 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[25])))
	if J == 0 {
		goto aG
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b8 + 1
aH:
	i = m.Env.PyObject_Vectorcall(m, I, b6, b7, J)
	a = m.M
	if y == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	if i != 0 {
		goto aI
	}
	aM = 235
	goto h
J:
	aM = 234
	goto h
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	if bU != 0 {
		goto I
	}
	eX = m.G51
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bX = 0
	Fn2896(m, eY, bX, bX)
	a = m.M
	goto J
aD:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto O
	}
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, b0, e2)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	aM = 235
	goto h
O:
	b1 = Fn2866(m, br)
	a = m.M
	if b1 != 0 {
		w = b1
		goto K
	}
	aM = 235
	goto h
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	bs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b2 + 1
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b3 + 1
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	y = bt
	b6 = b + 80
	b7 = 1
	I = bs
	goto aF
a:
	dT = m.G1
	Fn2863(m, dT+4935, l, dT+2139)
	a = m.M
	aN = k
	aO = 0
	aP = n
	aQ = o
	aR = i
	aS = p
	aT = q
	goto w
Q:
	bg = 0
	k = bg
	l = 241
	n = bg
	o = dS
	p = bg
	q = bg
	goto a
R:
	dS = 0
	goto Q
e:
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		V = A
		W = C
		X = D
		as = E
		Y = F
		Z = G
		aa = H
		goto d
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		V = A
		W = C
		X = D
		as = E
		Y = F
		Z = G
		aa = H
		goto d
	}
	dX = A
	dY = B
	dZ = C
	d0 = D
	d1 = E
	d2 = F
	d3 = G
	d4 = H
	goto F
S:
	aL = 0
	A = aL
	B = r
	C = aL
	D = aL
	E = 241
	F = i
	G = aL
	H = aL
	goto e
T:
	dP = 0
	k = c
	l = 243
	n = dP
	o = dO
	p = f
	q = dP
	goto a
y:
	k = c
	l = 249
	n = d
	o = g
	p = f
	q = e
	goto a
U:
	N = c
	O = L
	P = d
	Q = g
	R = 252
	S = i
	T = f
	U = e
	goto g
V:
	k = c
	l = 253
	n = d
	o = g
	p = f
	q = e
	goto a
W:
	aN = c
	aO = e
	aP = d
	aQ = g
	aR = i
	aS = f
	aT = e
	goto w
k:
	if aE == 0 {
		V = aD
		W = aF
		X = aG
		as = aH
		Y = aI
		Z = aJ
		aa = aK
		goto d
	}
	A = aD
	B = aE
	C = aF
	D = aG
	E = aH
	F = aI
	G = aJ
	H = aK
	goto e
X:
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dM {
		aD = a7
		aE = a8
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		aJ = bd
		aK = be
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN
	if dN != 0 {
		aD = a7
		aE = a8
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		aJ = bd
		aK = be
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aD = a7
	aE = a8
	aF = a9
	aG = ba
	aH = bb
	aI = bc
	aJ = bd
	aK = be
	goto k
z:
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto Y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	if a6 == 0 {
		aD = aY
		aE = aZ
		aF = a0
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		aK = a5
		goto k
	}
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto X
Z:
	if cO == 0 {
		goto aa
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[26])))
	fD = m.Env.PyDict_SetItem(m, e, fC, d)
	a = m.M
	if 0 <= fD {
		goto aa
	}
	k = c
	l = 246
	n = d
	o = 0
	p = f
	q = e
	goto a
aG:
	cN = 235
	j = 0
	if y == j {
		a7 = j
		a8 = j
		a9 = j
		ba = j
		bb = cN
		bc = j
		bd = j
		be = j
		bf = I
		goto X
	}
	aY = j
	aC = y
	aZ = j
	a0 = j
	a1 = j
	a2 = cN
	a3 = j
	a4 = j
	a5 = j
	a6 = I
	goto z
aI:
	cf = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[23])))
	bu = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[27])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bu, e8)
	a = m.M
	if au == 0 {
		goto aM
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		r = au
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
	r = au
ab:
	cj = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[23])))
	bv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[28])))
	fd = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bv, fd)
	a = m.M
	if av == 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ck {
		K = av
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ck + 1
	K = av
ac:
	fh = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[29])))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if co == 0 {
		goto aO
	}
	fj = m.T0[co].(func(*base.Module, int32, int32) int32)(m, h, cn)
	a = m.M
	aj = fj
aP:
	if aj != 0 {
		goto aQ
	}
	ak = 0
	aY = ak
	aC = K
	aZ = r
	a0 = ak
	a1 = ak
	a2 = 241
	a3 = i
	a4 = ak
	a5 = ak
	a6 = ak
	goto z
aM:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto aR
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, ch, fa)
	a = m.M
	if fb == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	ci = Fn2866(m, bu)
	a = m.M
	if ci == 0 {
		goto R
	}
	r = ci
	goto ab
aN:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aS
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cl, ff)
	a = m.M
	if fg == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cm = Fn2866(m, bv)
	a = m.M
	if cm == 0 {
		goto S
	}
	K = cm
	goto ac
aO:
	fk = m.Env.PyObject_GetAttr(m, h, cn)
	a = m.M
	aj = fk
	goto aP
aQ:
	fl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fm = m.G21
	if fl == fm {
		goto aT
	}
	ct = b + 84
	aw = r
	al = 0
	cu = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	c = Fn2861(m, aw, ct, cu)
	a = m.M
	if al == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	aX = 0
	if c == aX {
		dS = aX
		goto Q
	}
	fn = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[30])))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cE == 0 {
		goto aV
	}
	fp = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	f = fp
aW:
	if f != 0 {
		goto aX
	}
	by = 0
	k = c
	l = 242
	n = by
	o = aX
	p = by
	q = by
	goto a
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cp {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cp + 1
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cq + 1
aZ:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	ct = b + 80
	aw = bw
	al = bx
	cu = 3
	goto aU
aV:
	fq = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	f = fq
	goto aW
aX:
	fr = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[29])))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cG == 0 {
		goto a0
	}
	ft = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, h, cF)
	a = m.M
	s = ft
a1:
	if s == 0 {
		dO = aX
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
a2:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	d = m.Env.PyObject_VectorcallMethod(m, fw, b+80, int32(-2147483647), ax)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto B
	}
	bz = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		cK = bz
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ
a3:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if d == 0 {
		dO = ax
		goto T
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto a4
	}
	k = c
	l = 244
	n = d
	o = ax
	p = f
	q = 0
	goto a
a0:
	fu = m.Env.PyObject_GetAttr(m, h, cF)
	a = m.M
	s = fu
	goto a1
a4:
	fx = m.G12
	if d == fx {
		goto ah
	}
	fy = m.G11
	if d == fy {
		goto ah
	}
	fz = m.G5
	if d != fz {
		goto a5
	}
ah:
	fA = m.G12
	cO = base.B2i32(d == fA)
	goto Z
a5:
	cM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cM {
		cO = cM
		goto Z
	}
	k = c
	l = 245
	n = d
	o = 0
	p = f
	q = e
	goto a
aa:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		k = c
		l = 247
		n = d
		o = ax
		p = f
		q = e
		goto a
	}
	cP = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[32])))
	fG = m.Env.PyDict_SetItem(m, g, fF, i)
	a = m.M
	if !(cP <= fG) {
		N = c
		O = g
		P = d
		Q = cP
		R = 247
		S = i
		T = f
		U = e
		goto g
	}
	fH = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[33])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cR == 0 {
		goto a6
	}
	fJ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	t = fJ
a7:
	if t != 0 {
		goto a8
	}
	k = c
	l = 248
	n = d
	o = g
	p = f
	q = e
	goto a
a6:
	fK = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	t = fK
	goto a7
a8:
	fL = m.G12
	if t == fL {
		goto ai
	}
	fM = m.G11
	if t == fM {
		goto ai
	}
	fN = m.G5
	if t != fN {
		goto a9
	}
ai:
	fO = m.G12
	cT = base.B2i32(t == fO)
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	if cT == 0 {
		goto bb
	}
	cW = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[23])))
	bA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[34])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bA, fQ)
	a = m.M
	if ay == 0 {
		goto bc
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		u = ay
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cX + 1
	u = ay
ak:
	fU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[33])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c1 == 0 {
		goto bd
	}
	fW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	am = fW
be:
	if am != 0 {
		goto bf
	}
	A = c
	B = u
	C = d
	D = g
	E = 250
	F = i
	G = f
	H = e
	goto e
a9:
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto ba
	}
	N = c
	O = t
	P = d
	Q = g
	R = 248
	S = i
	T = f
	U = e
	goto g
f:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto bg
	}
	k = c
	l = 254
	n = d
	o = g
	p = f
	q = e
	goto a
al:
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	goto f
bb:
	f3 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[35])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dh == 0 {
		goto bh
	}
	f5 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	L = f5
bi:
	if L != 0 {
		goto bj
	}
	k = c
	l = 252
	n = d
	o = g
	p = f
	q = e
	goto a
bc:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bk
	}
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cY, fS)
	a = m.M
	if fT == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cZ = Fn2866(m, bA)
	a = m.M
	if cZ == 0 {
		goto y
	}
	u = cZ
	goto ak
bd:
	fX = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	am = fX
	goto be
bf:
	fY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fZ = m.G21
	if fY == fZ {
		goto bl
	}
	az = u
	an = 0
	c6 = -2147483647
	c7 = b + 84
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = Fn2861(m, az, c7, c6)
	a = m.M
	if an == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	if ao == 0 {
		goto y
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[36])))
	f2 = m.Env.PyDict_SetItem(m, g, f1, ao)
	a = m.M
	if 0 <= f2 {
		goto bn
	}
	N = c
	O = ao
	P = d
	Q = g
	R = 249
	S = i
	T = f
	U = e
	goto g
bl:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2 + 1
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c3 + 1
bp:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	az = bB
	an = bC
	c6 = 2
	c7 = b + 80
	goto bm
bn:
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df == 0 {
		dF = ao
		goto al
	}
	goto f
bh:
	f6 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	L = f6
	goto bi
bj:
	di = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[23])))
	bD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bD, f8)
	a = m.M
	if aA == 0 {
		goto bq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dj {
		ap = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dj + 1
	ap = aA
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	if L == ap {
		goto f
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[34])))
	x = Fn2858(m, gd)
	a = m.M
	if x == 0 {
		goto V
	}
	ge = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[35])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dr == 0 {
		goto br
	}
	gg = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	aq = gg
bs:
	if aq != 0 {
		goto bt
	}
	ds = 0
	aY = c
	aC = x
	aZ = ds
	a0 = d
	a1 = g
	a2 = 253
	a3 = i
	a4 = f
	a5 = e
	a6 = ds
	goto z
bq:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bu
	}
	f9 = m.G15
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, dk, ga)
	a = m.M
	if gb == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dl = Fn2866(m, bD)
	a = m.M
	if dl == 0 {
		goto U
	}
	ap = dl
	goto ap
br:
	gh = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	aq = gh
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G21
	if gi == gj {
		goto bv
	}
	aB = x
	bG = 0
	dx = -2147483647
	dy = b + 84
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = Fn2861(m, aB, dy, dx)
	a = m.M
	Fn2844(m, bG)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if ar == 0 {
		goto V
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[35])))
	gm = m.Env.PyDict_SetItem(m, g, gl, ar)
	a = m.M
	if 0 <= gm {
		goto bx
	}
	A = c
	B = ar
	C = d
	D = g
	E = 253
	F = i
	G = f
	H = e
	goto e
bv:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dt + 1
by:
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	aB = bE
	bG = bF
	dx = 2
	dy = b + 80
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto f
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto f
	}
	dF = ar
	goto al
bg:
	dG = 254
	gn = m.Env.PyDict_SetItem(m, z, f, g)
	a = m.M
	if !(0 <= gn) {
		A = c
		B = z
		C = d
		D = g
		E = dG
		F = i
		G = f
		H = e
		goto e
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[38])))
	gr = m.Env.PyDict_SetItem(m, e, gq, z)
	a = m.M
	if !(0 <= gr) {
		A = c
		B = z
		C = d
		D = g
		E = dG
		F = i
		G = f
		H = e
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ + 1
	goto W
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, cm, b, cn, c, v, w, aw, x, ax, co, cp, cq, y, ay, cr int32
	var z, az, cs, ct, aA, cu, cv, cw, A, aB, cx, B, aC, cy, C, aD int32
	var cz, D, aE, cA, cB, aF, cC, cD, cE, E, aG, cF, F, aH, cG, cH int32
	var aI, cI, cJ, cK, cL, aJ, cM, cN, cO, cP, aK, cQ, cR, cS, cT, aL int32
	var cU, cV, cW, cX, aM, cY, cZ, c0, c1, aN, c2, c3, c4, c5, aO, c6 int32
	var c7, c8, c9, aP, da, db, dc, G, aQ, dd, H, aR, de, I, aS, df int32
	var J, aT, dg, K, aU, dh, L, aV, di, N, aW, dj, O, aX, dk, P int32
	var aY, dl, Q, aZ, dm, R, a0, dn, do, a1, dp, dq, dr, S, a2, ds int32
	var dt, a3, du, dv, a4, j, a5, T, dw, k, dx, dy, dz, l, a6, a7 int32
	var U, a8, dA, a9, V, ba, dB, W, bb, dC, dD, bc, dE, dF, dG, X int32
	var bd, dH, Y, be, dI, Z, bf, dJ, aa, bg, dK, dL, bh, dM, dN, dO int32
	var ab, bi, dP, ac, bj, dQ, dR, bk, dS, dT, dU, dV, bl, dW, dX, dY int32
	var dZ, bm, d0, d1, d2, d3, bn, d4, d5, d6, d7, bo, d8, d9, ea, eb int32
	var bp, ec, ed, ee, ef, bq, eg, eh, ei, ej, br, ek, el, em, ad, bs int32
	var en, ae, bt, eo, af, bu, ep, ag, bv, eq, ah, bw, er, ai, bx, es int32
	var aj, by, et, ak, bz, eu, al, bA, ev, am, bB, ew, an, bC, ex, ey int32
	var bD, ez, eA, eB, ao, bE, eC, eD, bF, eE, eF, bG, n, bH, o, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, bI, e5, e6, e7, e8, e9, fa, fb int32
	var bJ, p, fc, bK, fd, h, fe, bL, bM, bN, ff, fg, fh, ap, q, bO int32
	var bP, bQ, bR, fi, bS, bT, f, fj, fk, fl, bU, bV, bW, r, aq, fm int32
	var fn, fo, bX, bY, fp, fq, d, bZ, b0, i, ar, b1, as, fr, g, b2 int32
	var fs, ft, s, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, at, ce int32
	var cf, cg, e, ch, au, av, t, ci, cj, ck, cl int32
	_, _, _ = dz, fe, fh
	u = 0
	cm = m.G0
	b = cm - 352
	m.G0 = b
	base.MemoryFill(m, b+208, u, int32(136))
	cn = m.G1
	base.MemoryCopy(m, b+64, cn+681104, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74495
	fe = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	bL = h + 7248
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if l2 < 1 {
		goto v
	}
	bM = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	if l2 < 1 {
		goto x
	}
	bN = h + 24961
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	ff = m.G10
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, h+94797, b)
	a = m.M
c:
	ap = 0
z:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+ap)))
	if q == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	bQ = ap + 4
	if bQ != 136 {
		ap = bQ
		goto z
	}
	bR = m.G1
	Fn3123(m, bR+72065, 324, bR+1898)
	a = m.M
	cl = 0
A:
	m.G0 = b + 352
	return cl
i:
	bT = 0
	if bT <= bS {
		goto B
	}
	e = 374
a:
	ch = m.G1
	Fn3123(m, ch+72065, e, ch+1898)
	a = m.M
	au = bT
j:
	av = 0
C:
	t = *(*int32)(unsafe.Add(a, uint32(b+208+av)))
	if t == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ck = av + 4
	if ck != 136 {
		av = ck
		goto C
	}
	cl = au
	goto A
D:
	fi = m.Env.PyObject_SetAttr(m, p, bJ, bI)
	a = m.M
	bS = fi
	goto i
b:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bJ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[39])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if bK == 0 {
		goto D
	}
	fd = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, p, bJ, bI)
	a = m.M
	bS = fd
	goto i
f:
	switch l2 + -1 {
	case 0:
		a7 = u
		goto k
	case 1:
		goto E
	default:
		goto s
	}
g:
	co = m.G1
	cp = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, v, co+74495)
	a = m.M
	if cp < 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cq != 0 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cr != 0 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
H:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs != 0 {
		goto J
	}
	ct = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aA {
		goto K
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aA + 1
K:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cv
J:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cw != 0 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = A
L:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cx != 0 {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
N:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cy != 0 {
		goto P
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
P:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cz != 0 {
		goto R
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aE + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
R:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cA != 0 {
		goto T
	}
	cB = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aF {
		goto U
	}
	cC = m.G12
	*(*int32)(unsafe.Add(a, uint32(cC))) = aF + 1
U:
	cD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
T:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cE != 0 {
		goto V
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
V:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF != 0 {
		goto X
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
X:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cG != 0 {
		goto Z
	}
	cH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aI {
		goto aa
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aI + 1
aa:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cJ
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cK != 0 {
		goto ab
	}
	cL = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aJ {
		goto ac
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aJ + 1
ac:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cN
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cO != 0 {
		goto ad
	}
	cP = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aK {
		goto ae
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aK + 1
ae:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cR
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cS != 0 {
		goto af
	}
	cT = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aL {
		goto ag
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aL + 1
ag:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cV
af:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cW != 0 {
		goto ah
	}
	cX = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aM {
		goto ai
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM + 1
ai:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cZ
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if c0 != 0 {
		goto aj
	}
	c1 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aN {
		goto ak
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aN + 1
ak:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c3
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if c4 != 0 {
		goto al
	}
	c5 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aO {
		goto am
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aO + 1
am:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c7
al:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if c8 != 0 {
		goto an
	}
	c9 = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aP {
		goto ao
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = aP + 1
ao:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = db
an:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dc != 0 {
		goto ap
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dd != 0 {
		goto ar
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
ar:
	de = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if de != 0 {
		goto at
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = I
at:
	df = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if df != 0 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
av:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dg != 0 {
		goto ax
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dh != 0 {
		goto az
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = L
az:
	di = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if di != 0 {
		goto aB
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = N
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dj != 0 {
		goto aD
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = O
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dk != 0 {
		goto aF
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = P
aF:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dl != 0 {
		goto aH
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Q
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dm != 0 {
		goto aJ
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = R
aJ:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dn != 0 {
		goto aL
	}
	do = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a1 {
		goto aM
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a1 + 1
aM:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dr != 0 {
		goto aN
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ds != 0 {
		goto aP
	}
	dt = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a3 {
		goto aQ
	}
	du = m.G12
	*(*int32)(unsafe.Add(a, uint32(du))) = a3 + 1
aQ:
	dv = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dv
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if a4 != 0 {
		T = a4
		goto aR
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	T = j
aR:
	if l2 != 0 {
		o = T
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dw != 0 {
		o = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, k+94797, b+32)
	a = m.M
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	goto g
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	goto h
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		a9 = a7
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a9 = dA
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	if a9 != 0 {
		goto aW
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = V
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dB != 0 {
		goto aY
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
aY:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dC != 0 {
		goto a0
	}
	dD = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bc {
		goto a1
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bc + 1
a1:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dF
a0:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dG != 0 {
		goto a2
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
a2:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dH != 0 {
		goto a4
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < be {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = be + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Y
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dI != 0 {
		goto a6
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Z
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dJ != 0 {
		goto a8
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
a8:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dK != 0 {
		goto ba
	}
	dL = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bh {
		goto bb
	}
	dM = m.G12
	*(*int32)(unsafe.Add(a, uint32(dM))) = bh + 1
bb:
	dN = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dN
ba:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dO != 0 {
		goto bc
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
bc:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dP != 0 {
		goto be
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ac
be:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dQ != 0 {
		goto bg
	}
	dR = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bk {
		goto bh
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bk + 1
bh:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
bg:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dU != 0 {
		goto bi
	}
	dV = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bl {
		goto bj
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bl + 1
bj:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dX
bi:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dY != 0 {
		goto bk
	}
	dZ = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bm {
		goto bl
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bm + 1
bl:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d1
bk:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d2 != 0 {
		goto bm
	}
	d3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bn {
		goto bn
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bn + 1
bn:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d5
bm:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d6 != 0 {
		goto bo
	}
	d7 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bo {
		goto bp
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bo + 1
bp:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d9
bo:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ea != 0 {
		goto bq
	}
	eb = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bp {
		goto br
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bp + 1
br:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ed
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ee != 0 {
		goto bs
	}
	ef = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bq {
		goto bt
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bq + 1
bt:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eh
bs:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ei != 0 {
		goto bu
	}
	ej = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < br {
		goto bv
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = br + 1
bv:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = el
bu:
	em = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if em != 0 {
		goto bw
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ad
bw:
	en = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if en != 0 {
		goto by
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ae
by:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if eo != 0 {
		goto bA
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = af
bA:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ep != 0 {
		goto bC
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ag
bC:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eq != 0 {
		goto bE
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ah
bE:
	er = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if er != 0 {
		goto bG
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ai
bG:
	es = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if es != 0 {
		goto bI
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aj
bI:
	et = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if et != 0 {
		goto bK
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ak
bK:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if eu != 0 {
		goto bM
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = al
bM:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ev != 0 {
		goto bO
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = am
bO:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ew != 0 {
		goto bQ
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bC {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bC + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = an
bQ:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ex != 0 {
		goto bS
	}
	ey = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bD {
		goto bT
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bD + 1
bT:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eA
bS:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if eB != 0 {
		goto bU
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bE {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bE + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ao
bU:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if eC != 0 {
		goto bW
	}
	eD = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bF {
		goto bX
	}
	eE = m.G12
	*(*int32)(unsafe.Add(a, uint32(eE))) = bF + 1
bX:
	eF = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eF
bW:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bG != 0 {
		o = bG
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bH + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = n
	o = n
	goto b
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l
	a7 = l
	goto k
t:
	bL = h + 7675
	goto u
v:
	bM = 1
	goto w
x:
	bN = h + 95378
	goto y
B:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		fj = m.G1
		fk = m.G6
		fl = *(*int32)(unsafe.Add(a, uint32(fk)))
		m.Env.PyErr_SetString(m, fl, fj+45664)
		a = m.M
		e = 375
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bV = b + 68
	bW = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[41])))
	if aq != fm {
		goto b1
	}
	bX = 24
b2:
	bY = *(*int32)(unsafe.Add(a, uint32(r+bX)))
	if bY == 0 {
		goto l
	}
	fp = m.T0[bY].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, bV, -2147483646, 0)
	a = m.M
	d = fp
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	i = 375
	if d == 0 {
		e = i
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		as = ar
		goto b4
	}
	b1 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	as = b1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fr = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[42])))
	if g == 0 {
		goto b5
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b2 + 1
b6:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[43])))
	s = m.Env.PyObject_VectorcallMethod(m, ft, b+64, int32(-2147483647), g)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if s == 0 {
		e = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		au = cb
		goto j
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc + 1
	au = cd
	goto j
l:
	fq = m.Env.PyObject_VectorcallDict(m, r, bV, int32(-2147483646), int32(0))
	a = m.M
	d = fq
	goto b3
b1:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if fn&8 == 0 {
		goto l
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bX = fo
	goto b2
b5:
	if 1073741823 < as {
		e = i
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		cf = at
		goto b7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		e = i
		goto a
	}
	cf = ce
b7:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto a
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, d6, b, bA, aV, aW, bB, aX, bC, aY, bD, aZ, d7, d8, d9, ea int32
	var bE, eb, ec, ed, a0, ee, a1, bF, bG, a2, bH, a3, bI, ef, bJ, eg int32
	var eh, aa, ei, bK, bL, ej, ek, el, c, v, a4, em, bM, en, bN, eo int32
	var bO, ep, eq, w, bP, bQ, er, a5, es, et, eu, ev, O, al, am, bR int32
	var bS, an, ew, a6, x, ex, bT, a7, bU, a8, bV, ey, P, Q, R, ez int32
	var bW, eA, bX, eB, eC, d, eD, eE, eF, bY, bZ, b0, b1, b2, b3, b4 int32
	var eG, b5, eH, b6, eI, a9, b7, ba, eJ, b8, eK, eL, y, ao, eM, ap int32
	var eN, eO, eP, b9, g, ca, cb, eQ, cc, eR, cd, eS, eT, z, eU, aq int32
	var eV, eW, eX, ce, j, cf, cg, bb, eY, eZ, e0, ch, e1, e2, ci, cj int32
	var ck, cl, cm, ar, cn, co, cp, cq, bc, e3, e4, S, bd, e5, cr, cs int32
	var ct, e6, A, be, bf, as, cu, e7, bg, e8, ab, cv, cw, e9, fa, fb int32
	var cx, bh, ac, fc, fd, e, cy, cz, cA, cB, bi, cC, cD, bj, bk, bl int32
	var cE, fe, bm, ff, ad, cF, cG, cH, fg, fh, fi, cI, at, cJ, fj, ae int32
	var bn, cK, cL, fk, fl, cM, k, cN, cO, cP, cQ, au, fm, bo, B, fn int32
	var cR, bp, cS, bq, cT, fo, T, U, V, fp, cU, fq, cV, fr, fs, C int32
	var ft, cW, cX, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, av, fu, fv int32
	var fw, br, c7, bs, fx, c8, fy, fz, D, aw, fA, ax, fB, fC, fD, c9 int32
	var h, da, db, fE, dc, fF, dd, fG, fH, E, fI, ay, fJ, fK, fL, de int32
	var l, df, dg, bt, fM, fN, fO, dh, fP, fQ, di, dj, dk, dl, dm, az int32
	var dn, do, dp, dq, bu, fR, fS, W, bv, fT, dr, ds, dt, du, aA, bw int32
	var aB, aC, aD, aE, dv, dw, dx, dy, aF, bx, aG, aH, aI, aJ, F, G int32
	var H, I, J, aK, dz, dA, n, o, p, q, r, s, aL, dB, dC, X int32
	var Y, Z, af, t, u, aM, dD, dE, aN, dF, dG, dH, dI, dJ, dK, dL int32
	var by, ag, ah, ai, aj, dM, dN, K, L, N, dO, dP, dQ, dR, i, aO int32
	var dS, dT, aP, dU, dV, aQ, dW, dX, dY, aR, fU, fV, fW, aS, dZ, d0 int32
	var aT, d1, d2, aU, d3, d4, d5, ak int32
	var fX, fY int64
	_, _, _ = ei, el, fW
	bz = 0
	d6 = m.G0
	b = d6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bA = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == bz {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto m
	}
	if aV == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 24961
	ei = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ap
	}
	bK = aa + 7248
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto ar
	}
	bL = 3
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aa+94797, b)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	d5 = m.G1
	Fn5134(m, d5+74767, 1153, d5+2003)
	a = m.M
	ak = 0
e:
	m.G0 = b + 128
	return ak
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dZ {
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0
	if d0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 74926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 24961
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aR+94797, b+32)
	a = m.M
	goto m
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	em = m.G5
	if v != em {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
	i = c
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ == 0 {
		ak = i
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dW {
		ak = i
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dX
	if dX != 0 {
		ak = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ak = i
	goto e
F:
	switch l2 + -2 {
	case 0:
		bG = 1
		goto K
	case 1:
		goto au
	default:
		goto ao
	}
G:
	aZ = 0
	d7 = m.G1
	d8 = Fn5294(m, l3, l1+l2<<2, b+80, aZ, b+56, l2, aV, d7+74926, aZ)
	a = m.M
	if d8 < aZ {
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		goto av
	}
	ea = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bE {
		goto aw
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bE + 1
aw:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
av:
	if 1 < uint32(l2) {
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b+56+l2<<2)))
	if ed == 0 {
		dY = l2
		goto J
	}
	a0 = l2 + 1
	if a0 == 2 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+56+a0<<2)))
	if ee == 0 {
		dY = a0
		goto J
	}
	goto b
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	goto G
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto H
an:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	goto I
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bI + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	if bG == 0 {
		goto b
	}
	ef = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bJ {
		goto aC
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bJ + 1
aC:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	goto b
au:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bG = 0
	goto K
ap:
	bK = aa + 7675
	goto aq
ar:
	bL = 2
	goto as
at:
	en = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[46])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bO == 0 {
		goto aE
	}
	ep = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	w = ep
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	if w != 0 {
		goto aG
	}
	be = 0
	bf = 1156
L:
	as = 0
	n = be
	o = as
	p = as
	q = bf
	r = as
	s = as
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	X = n
	Y = o
	Z = p
	af = q
	t = r
	u = s
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if u == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	dL = m.G1
	Fn5134(m, dL+74767, af, dL+2003)
	a = m.M
	by = 0
	if X == by {
		K = by
		L = Y
		N = Z
		goto v
	}
	ag = X
	ah = by
	ai = Y
	aj = Z
M:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		K = ah
		L = ai
		N = aj
		goto v
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		K = ah
		L = ai
		N = aj
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = ah
	L = ai
	N = aj
v:
	if N == 0 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		goto w
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if L == 0 {
		i = K
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		i = K
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		i = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = K
	goto c
aE:
	eq = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	w = eq
	goto aF
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = d
	o = F
	p = G
	q = H
	r = I
	s = J
	goto f
i:
	Fn5125(m, an, Q, P, R)
	a = m.M
	F = 0
	G = aG
	H = aH
	I = aI
	J = aJ
	goto h
j:
	bx = 0
	aG = bx
	aH = aF
	aI = bx
	aJ = bx
	goto i
x:
	dy = 0
	aG = dy
	aH = 1164
	aI = g
	aJ = dy
	goto i
aH:
	cu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[47])))
	bg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bg, e8)
	a = m.M
	if ab == 0 {
		goto aI
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = ab
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, fd, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if e != 0 {
		goto aL
	}
	bj = 1167
	bk = bi
Q:
	bl = 0
	F = bl
	G = bl
	H = bj
	I = bk
	J = bl
	goto h
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	er = m.G5
	if w != er {
		goto aM
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = et
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	O = Fn5122(m, ev, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O != 0 {
		goto aN
	}
	al = 0
	X = al
	Y = al
	Z = al
	af = 1157
	t = a5
	u = al
	goto g
aM:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a6 = ew
aO:
	x = *(*int32)(unsafe.Add(a, uint32(a6)))
	if x == 0 {
		goto aP
	}
	ex = m.G5
	if x != ex {
		goto aQ
	}
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bT != 0 {
		a6 = bT
		goto aO
	}
	a7 = 0
	P = a7
	Q = a7
	R = a7
aR:
	ez = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[51])))
	eA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bX == 0 {
		goto aS
	}
	eB = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, v, bW)
	a = m.M
	d = eB
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = Fn5124(m, an, eE)
	a = m.M
	if eF != 0 {
		goto aV
	}
	aF = 1160
	goto j
aN:
	am = 0
	Fn5167(m, O, am, am, am)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = am
	bf = 1157
	goto L
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bU + 1
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aX:
	ey = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	P = x
	Q = a8
	R = ey
	goto aR
aS:
	eC = m.Env.PyObject_GetAttr(m, v, bW)
	a = m.M
	d = eC
	goto aT
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if A != 0 {
		goto aH
	}
	be = d
	bf = 1167
	goto L
aY:
	e6 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	A = e6
	goto T
aV:
	a9 = m.G1
	Fn5134(m, a9+74767, 1160, a9+2003)
	a = m.M
	Fn5345(m, an, b+124, b+120, b+116)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b8 == 0 {
		goto aZ
	}
	eK = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ba, b7)
	a = m.M
	y = eK
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ao = 1163
	if y == 0 {
		aF = ao
		goto j
	}
	eM = m.G1
	ap = m.Env.PyObject_Repr(m, y)
	a = m.M
	if ap == 0 {
		aF = ao
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[53])))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eP = m.G20
	if eO == eP {
		g = ap
		goto a1
	}
	b9 = Fn5356(m, ap, eN)
	a = m.M
	if b9 == 0 {
		aF = ao
		goto j
	}
	g = b9
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[46])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cd == 0 {
		goto a2
	}
	eS = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	z = eS
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	if z == 0 {
		goto x
	}
	eU = m.G1
	aq = m.Env.PyObject_Repr(m, z)
	a = m.M
	if aq == 0 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[53])))
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eX = m.G20
	if eW == eX {
		j = aq
		goto a4
	}
	ce = Fn5356(m, aq, eV)
	a = m.M
	if ce == 0 {
		goto x
	}
	j = ce
a4:
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	bb = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ch = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	ar = Fn5348(m, b+80, 5, e1+e2+56, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	if ar != 0 {
		goto a5
	}
	aG = 0
	aH = ao
	aI = g
	aJ = j
	goto i
aU:
	if Q == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a6:
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[46])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b6 == 0 {
		goto aY
	}
	eI = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	A = eI
	goto T
aZ:
	eL = m.Env.PyObject_GetAttr(m, ba, b7)
	a = m.M
	y = eL
	goto a0
a2:
	eT = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	z = eT
	goto a3
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	S = Fn5122(m, e4, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if S == bc {
		ct = bc
		goto a7
	}
	bd = 0
	e5 = m.G5
	Fn5167(m, S, bd, bd, e5)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ct = bd
a7:
	aG = ar
	aH = 1166
	aI = ct
	aJ = 0
	goto i
aL:
	cE = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
	bm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	ff = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bm, ff)
	a = m.M
	if ad == 0 {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cF < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ad {
		goto B
	}
	f = e
a:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto ba
	}
	ag = d
	ah = f
	ai = f
	aj = c5
	goto M
aI:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto Z
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cw, fa)
	a = m.M
	if fb != 0 {
		goto bb
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	bj = 1167
	bk = cx
	goto Q
Z:
	bh = Fn5132(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	if bh != 0 {
		ac = bh
		goto aK
	}
	bj = 1167
	bk = 0
	goto Q
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aa:
	dx = 0
	F = e
	G = dx
	H = dv
	I = dw
	J = dx
	goto h
k:
	Fn5125(m, au, U, T, V)
	a = m.M
	F = k
	G = aB
	H = aC
	I = aD
	J = aE
	goto h
l:
	bw = 0
	aB = bw
	aC = aA
	aD = bw
	aE = bw
	goto k
C:
	du = 0
	aB = du
	aC = 1175
	aD = du
	aE = h
	goto k
ba:
	*(*int32)(unsafe.Add(a, uint32(f))) = c6 + 1
	ag = d
	ah = f
	ai = f
	aj = c5
	goto M
ab:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	Fn5093(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn5124(m, au, fv)
	a = m.M
	if fw != 0 {
		goto bc
	}
	aA = 1171
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cM = 0
	k = m.Env.PyObject_VectorcallMethod(m, fl, b+80, int32(-2147483646), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if k != 0 {
		goto be
	}
	dv = 1169
	dw = cM
	goto aa
ad:
	if 1073741823 < bn {
		goto ae
	}
	cK = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ae {
		goto B
	}
	f = e
	goto a
a8:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto af
	}
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cH, fh)
	a = m.M
	if fi != 0 {
		goto bf
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = cI
bg:
	dv = 1168
	dw = cJ
	goto aa
a9:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	ae = ad
	bn = cG
	goto ad
bh:
	fj = *(*int32)(unsafe.Add(a, uint32(at)))
	ae = at
	bn = fj
	goto ad
af:
	at = Fn5132(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if at != 0 {
		goto bh
	}
	cJ = bi
	goto bg
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ae {
		goto B
	}
	f = e
	goto a
be:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(au)+92))
	bo = fm
bi:
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	if B == 0 {
		goto bj
	}
	fn = m.G5
	if B != fn {
		goto bk
	}
bj:
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cR != 0 {
		bo = cR
		goto bi
	}
	bp = 0
	T = bp
	U = bp
	V = bp
bl:
	fp = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[46])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cV == 0 {
		goto bm
	}
	fr = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, cU)
	a = m.M
	C = fr
bn:
	if C == 0 {
		goto ab
	}
	ft = m.Env.PyObject_SetItem(m, d, C, k)
	a = m.M
	if ft < 0 {
		goto ab
	}
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	if U == cY {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if T == 0 {
		goto E
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if V == 0 {
		f = k
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		f = k
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = k
	goto a
bk:
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cS + 1
bo:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cT + 1
bp:
	fo = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	T = B
	U = bq
	V = fo
	goto bl
bm:
	fs = m.Env.PyObject_GetAttr(m, c, cU)
	a = m.M
	C = fs
	goto bn
bc:
	br = m.G1
	Fn5134(m, br+74767, 1171, br+2003)
	a = m.M
	Fn5345(m, au, b+116, b+112, b+124)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[52])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if c8 == 0 {
		goto bq
	}
	fy = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, bs, c7)
	a = m.M
	D = fy
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	aw = 1174
	if D == 0 {
		aA = aw
		goto l
	}
	fA = m.G1
	ax = m.Env.PyObject_Repr(m, D)
	a = m.M
	if ax == 0 {
		aA = aw
		goto l
	}
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[53])))
	fC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fD = m.G20
	if fC == fD {
		h = ax
		goto bs
	}
	c9 = Fn5356(m, ax, fB)
	a = m.M
	if c9 == 0 {
		aA = aw
		goto l
	}
	h = c9
bs:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	fE = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[46])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if dd == 0 {
		goto bt
	}
	fG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	E = fG
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E == 0 {
		goto C
	}
	fI = m.G1
	ay = m.Env.PyObject_Repr(m, E)
	a = m.M
	if ay == 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[53])))
	fK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fL = m.G20
	if fK == fL {
		l = ay
		goto bv
	}
	de = Fn5356(m, ay, fJ)
	a = m.M
	if de == 0 {
		goto C
	}
	l = de
bv:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	bt = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	fP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = 25
	dk = 31
	dl = 2
	dm = 7
	az = Fn5348(m, b+80, 5, fP+fQ+93, di<<(uint(dj)%32)>>(uint(dk)%32)+int32(uint32(di)>>(uint(dl)%32))&dm|(dh<<(uint(dj)%32)>>(uint(dk)%32)+int32(uint32(dh)>>(uint(dl)%32))&dm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	if az != 0 {
		goto bw
	}
	aB = 0
	aC = aw
	aD = l
	aE = h
	goto k
bq:
	fz = m.Env.PyObject_GetAttr(m, bs, c7)
	a = m.M
	D = fz
	goto br
bt:
	fH = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	E = fH
	goto bu
bw:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	W = Fn5122(m, fS, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == bu {
		dt = bu
		goto bx
	}
	bv = 0
	fT = m.G5
	Fn5167(m, W, bv, bv, fT)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = bv
bx:
	aB = az
	aC = 1177
	aD = dt
	aE = 0
	goto k
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, ev, b, ew, aW, aX, br, ex, ey, K, aC, ez, eA, eB, aD, bs int32
	var c, bt, eC, aY, eD, ae, bu, aE, eE, eF, eG, bv, bw, bx, eH, eI int32
	var eJ, by, L, bz, bA, bB, eK, bC, eL, bD, eM, eN, l, eO, eP, bE int32
	var bF, bG, eQ, aZ, aF, bH, bI, eR, a0, eS, af, bJ, bK, eT, eU, eV int32
	var bL, N, bM, bN, bO, bP, eW, bQ, eX, bR, eY, eZ, n, e0, e1, bS int32
	var bT, bU, e2, a1, aG, bV, bW, e3, bX, e4, bY, e5, e6, T, e7, e8 int32
	var bZ, b0, b1, b2, b3, a2, a3, a4, aH, b4, b5, e, b6, e9, fa, a5 int32
	var f, b7, b8, b9, fb, a6, fc, ca, fd, fe, ff, fg, d, cb, h, aI int32
	var fh, a7, cc, cd, ce, a8, cf, fi, cg, ch, ci, cj, a9, y, fj, ba int32
	var fk, ck, cl, fl, aJ, cm, bb, bc, aK, fm, aL, cn, bd, co, cp, fn int32
	var cq, cr, cs, G, fo, be, fp, bf, ct, cu, aM, cv, cw, cx, aN, fq int32
	var fr, g, cy, cz, cA, cB, fs, bg, ft, ag, cC, cD, fu, fv, fw, cE int32
	var O, cF, cG, cH, fx, fy, fz, i, cI, fA, cJ, fB, cK, fC, fD, j int32
	var cL, fE, cM, cN, cO, aO, fF, fG, cP, cQ, fH, fI, fJ, fK, fL, cR int32
	var fM, cS, fN, fO, r, fP, fQ, fR, fS, cT, cU, cV, cW, cX, fT, fU int32
	var fV, o, cY, fW, cZ, fX, c0, fY, fZ, P, bh, f0, aP, f1, f2, f3 int32
	var c1, H, c2, c3, f4, f5, c4, f6, f7, c5, c6, c7, c8, c9, aQ, da int32
	var db, dc, dd, de, df, k, dg, f8, bi, f9, ah, dh, di, ga, gb, gc int32
	var dj, Q, dk, dl, dm, dn, gd, ge, gf, p, do, gg, dp, gh, dq, gi int32
	var gj, q, dr, ds, gk, dt, du, dv, aR, gl, gm, dw, gn, gp, gq, gr int32
	var dx, R, gs, gt, I, dy, dz, dA, dB, gu, gv, dC, gw, gx, dD, dE int32
	var dF, dG, dH, bj, dI, dJ, dK, dL, bk, bl, bm, bn, bo, bp, S, gy int32
	var gz, J, dM, dN, dO, dP, gA, gB, dQ, gC, gD, dR, dS, dT, dU, dV int32
	var aS, dW, dX, dY, dZ, U, V, d0, d1, d2, d3, d4, d5, aT, d6, d7 int32
	var d8, d9, ea, eb, ec, z, A, x, B, C, D, E, F, ed, ee, W int32
	var X, Y, Z, aa, ab, ac, ef, eg, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, eh, ei, au, aU, s, t, u, v, w, ej, av, ad int32
	var aw, ax, ay, az, ek, el, em, en, eo, ep, eq, er, aV, es, et, eu int32
	var aA, aB int32
	var gE int64
	_, _ = eB, eG
	bq = 0
	ev = m.G0
	b = ev - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ew = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	if l3 == bq {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto d
	}
	if aW == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 50151
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 95378
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aE+94797, b)
	a = m.M
d:
	eu = m.G1
	Fn8063(m, eu+50086, 1861, eu+1558)
	a = m.M
	aA = b
	aB = 0
g:
	m.G0 = aA + 80
	return aB
A:
	if ay == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
j:
	if az == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	if aw == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if av == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	if aV == 0 {
		aA = ad
		aB = ax
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		aA = ad
		aB = ax
		goto g
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = et
	if et != 0 {
		aA = ad
		aB = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aA = ad
	aB = ax
	goto g
a:
	ej = m.G1
	Fn8063(m, ej+50086, u, ej+1558)
	a = m.M
	av = s
	ad = b
	aw = t
	ax = 0
	ay = v
	az = w
	goto A
f:
	aU = 0
	s = aU
	t = aU
	u = au
	v = aU
	w = aU
	goto a
B:
	au = 1868
	goto f
n:
	bz = m.Env.PyObject_IsInstance(m, c, L)
	a = m.M
	if bz != -1 {
		goto at
	}
	d4 = L
	d5 = 1868
au:
	aT = 0
	d6 = aT
	d7 = d4
	d8 = aT
	d9 = d5
	ea = aT
	eb = aT
av:
	ec = 0
	z = ec
	A = d6
	x = d7
	B = d8
	C = ec
	D = d9
	E = ea
	F = eb
c:
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto C
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if z == 0 {
		ai = A
		aj = B
		ak = C
		al = D
		am = E
		an = F
		goto o
	}
	W = z
	X = A
	Y = B
	Z = C
	aa = D
	ab = E
	ac = F
p:
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ef {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eg
	if eg != 0 {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ai = X
	aj = Y
	ak = Z
	al = aa
	am = ab
	an = ac
o:
	if ak == 0 {
		s = ai
		t = aj
		u = al
		v = am
		w = an
		goto a
	}
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	at = an
D:
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eh {
		s = ao
		t = ap
		u = ar
		v = as
		w = at
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei
	if ei != 0 {
		s = ao
		t = ap
		u = ar
		v = as
		w = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s = ao
	t = ap
	u = ar
	v = as
	w = at
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto ax
	}
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bx, eI)
	a = m.M
	if eJ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	by = Fn8070(m, aY)
	a = m.M
	if by == 0 {
		goto B
	}
	L = by
	goto n
ay:
	if K == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
q:
	bt = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	aY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[62])))
	eD = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aY, eD)
	a = m.M
	if ae == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		L = ae
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu + 1
	L = ae
	goto n
y:
	if l2 != 1 {
		goto as
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bs + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	c = aD
	goto q
z:
	ex = m.G1
	ey = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, aW, ex+50151)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ey < 0 {
		goto ay
	}
	if l2 != 0 {
		c = K
		goto q
	}
	if K != 0 {
		c = K
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 50151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 95378
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, aC+94797, b+32)
	a = m.M
	goto d
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < br {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = br + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto z
at:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	if bz == 0 {
		goto aB
	}
	eK = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[63])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bD == 0 {
		goto aC
	}
	eM = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	l = eM
aD:
	if l != 0 {
		goto aE
	}
	au = 1869
	goto f
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = 0
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483646), a5)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if f != 0 {
		goto aG
	}
	b9 = 0
	s = b9
	t = a5
	u = 1875
	v = e
	w = b9
	goto a
G:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	e = b5
	goto b
aB:
	bI = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[65])))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a0, eS)
	a = m.M
	if af == 0 {
		goto aH
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		N = af
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ + 1
	N = af
H:
	bM = 0
	bN = m.Env.PyObject_IsInstance(m, c, N)
	a = m.M
	if bN != -1 {
		goto aI
	}
	a2 = N
	a3 = bM
	a4 = 1870
I:
	aH = 0
	W = a2
	X = aH
	Y = aH
	Z = a3
	aa = a4
	ab = aH
	ac = aH
	goto p
aC:
	eN = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	l = eN
	goto aD
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G20
	if eO != eP {
		goto aJ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE <= 1073741823 {
		goto aK
	}
	e = l
	goto b
J:
	if 1073741823 < aZ {
		e = aF
		goto b
	}
	bH = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		e = aF
		goto b
	}
	b4 = l
	b5 = aF
	goto G
aJ:
	bG = m.Env.PyObject_Str(m, l)
	a = m.M
	if bG != 0 {
		goto aL
	}
	d4 = l
	d5 = 1869
	goto au
aK:
	bF = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	aZ = bF
	aF = l
	goto J
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = eQ
	aF = bG
	goto J
K:
	au = 1870
	goto f
aH:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bK, eU)
	a = m.M
	if eV == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn8070(m, a0)
	a = m.M
	if bL == 0 {
		goto K
	}
	N = bL
	goto H
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	if bN == 0 {
		goto aN
	}
	eW = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[66])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bR == 0 {
		goto aO
	}
	eY = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	n = eY
aP:
	if n != 0 {
		goto aQ
	}
	au = 1871
	goto f
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aR:
	e3 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[67])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bY == 0 {
		goto aS
	}
	e5 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	T = e5
aT:
	if T != 0 {
		goto aU
	}
	a2 = c
	a3 = bM
	a4 = 1873
	goto I
aO:
	eZ = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	n = eZ
	goto aP
aQ:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e1 = m.G20
	if e0 != e1 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if bS <= 1073741823 {
		goto aW
	}
	e = n
	goto b
M:
	if 1073741823 < a1 {
		e = aG
		goto b
	}
	bV = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV == 0 {
		b4 = n
		b5 = aG
		goto G
	}
	e = aG
	goto b
aV:
	bU = m.Env.PyObject_Str(m, n)
	a = m.M
	if bU != 0 {
		goto aX
	}
	a2 = n
	a3 = 0
	a4 = 1871
	goto I
aW:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	a1 = bT
	aG = n
	goto M
aX:
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = e2
	aG = bU
	goto M
aS:
	e6 = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	T = e6
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bZ = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483646), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if bZ != 0 {
		e = bZ
		goto b
	}
	au = 1873
	goto f
aG:
	fb = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[69])))
	fc = m.G5
	if a6 == fc {
		goto aY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	fe = m.G20
	if ca == fe {
		goto P
	}
	if fd&268435456 == 0 {
		goto P
	}
aY:
	ff = m.Env.PyNumber_Remainder(m, a6, f)
	a = m.M
	d = ff
aZ:
	if d != 0 {
		goto a0
	}
	s = 0
	t = a5
	u = 1876
	v = e
	w = f
	goto a
P:
	fg = m.Env.PyUnicode_Format(m, a6, f)
	a = m.M
	d = fg
	goto aZ
a0:
	cb = 0
	h = m.Env.PyList_New(m, cb)
	a = m.M
	if h == 0 {
		s = cb
		t = d
		u = 1877
		v = e
		w = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aI {
		goto a1
	}
	fh = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[70])))
	cc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cc < 1073741824 {
		cj = cc
		a9 = a7
		goto Q
	}
	y = a7
r:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba < fj {
		goto a2
	}
	fk = m.Env.PyList_Append(m, h, y)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if fk == 0 {
		goto S
	}
	cw = y
	cx = 1877
a3:
	d0 = 0
	d1 = h
	d2 = cw
	d3 = cx
a4:
	z = 0
	A = d0
	x = d1
	B = d
	C = d2
	D = d3
	E = e
	F = f
	goto c
T:
	d6 = 0
	d7 = h
	d8 = d
	d9 = 1877
	ea = e
	eb = f
	goto av
Q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
	y = a9
	goto r
a1:
	if uint32(aI) < 5 {
		goto a5
	}
	cd = 4
	if aI < cd {
		goto a6
	}
	ce = cd
a7:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a8&32 == 0 {
		goto a8
	}
	if a8&64 != 0 {
		goto a9
	}
	cf = 28
ba:
	cg = d + cf
bb:
	ch = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(a8)>>2)&7, cg, ce)
	a = m.M
	if ch != 0 {
		y = ch
		goto r
	}
	goto T
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		y = d
		goto r
	}
	cj = ci
	a9 = d
	goto Q
a6:
	ce = aI
	goto a7
a8:
	fi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cg = fi
	goto bb
a9:
	cf = 20
	goto ba
bc:
	aN = 0
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[71])))
	g = m.Env.PyUnicode_Join(m, fr, h)
	a = m.M
	if g != 0 {
		goto bd
	}
	cy = 0
	z = aN
	A = cy
	x = h
	B = d
	C = cy
	D = cv
	E = e
	F = f
	goto c
S:
	aJ = 8
	cm = 0
	bb = -4
be:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = cm + 4
	if aK < bc {
		goto bf
	}
	fm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[70])))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		G = aL
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
	G = aL
U:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fo <= be {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = be + 1
	fp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(fp+be<<2))) = G
	aM = 0
s:
	cv = 1877
	if aM != 0 {
		cw = G
		cx = cv
		goto a3
	}
	if 27 < uint32(aK) {
		goto bc
	}
	aJ = aJ + 4
	cm = aK
	bb = bb + -4
	goto be
a2:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba + 1
	fl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(fl+ba<<2))) = y
	goto S
bf:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	co = int32(uint32(bd)>>2) & 7
	if bd&32 == 0 {
		goto bh
	}
	if bd&64 != 0 {
		goto bi
	}
	cp = 28
bj:
	cq = d + cp
bk:
	if bc < aJ {
		goto bl
	}
	cr = aJ
bm:
	cs = m.Env.PyUnicode_FromKindAndData(m, co, cq+co*aK, cr+bb)
	a = m.M
	if cs == 0 {
		goto T
	}
	G = cs
	goto U
bh:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cq = fn
	goto bk
bi:
	cp = 20
	goto bj
bl:
	cr = bc
	goto bm
bg:
	bf = m.Env.PyList_Append(m, h, G)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ct {
		aM = bf
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cu
	if cu != 0 {
		aM = bf
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aM = bf
	goto s
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	cB = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[61])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[72])))
	ft = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bg, ft)
	a = m.M
	if ag == 0 {
		goto bn
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		O = ag
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC + 1
	O = ag
W:
	cF = m.Env.PyObject_IsInstance(m, c, O)
	a = m.M
	if cF != -1 {
		goto bo
	}
	ao = g
	ap = d
	aq = O
	ar = 1878
	as = e
	at = f
	goto D
X:
	s = g
	t = d
	u = 1878
	v = e
	w = f
	goto a
bn:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bp
	}
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cD, fv)
	a = m.M
	if fw == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cE = Fn8070(m, bg)
	a = m.M
	if cE == 0 {
		goto X
	}
	O = cE
	goto W
bo:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if cF == 0 {
		goto bq
	}
	fx = m.G5
	if g != fx {
		i = g
		goto br
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[73])))
	i = fz
br:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bs:
	fA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[74])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cK == 0 {
		goto bt
	}
	fC = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	j = fC
bu:
	if j != 0 {
		goto bv
	}
	ao = g
	ap = d
	aq = i
	ar = 1879
	as = e
	at = f
	goto D
e:
	av = U
	ad = b
	aw = d
	ax = V
	ay = e
	az = f
	goto A
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto Z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		U = g
		V = aS
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		U = g
		V = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	U = g
	V = aS
	goto e
aa:
	z = aN
	A = g
	x = j
	B = d
	C = i
	D = 1879
	E = e
	F = f
	goto c
h:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[75])))
	J = m.Env.PyObject_Format(m, S, gz)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dM {
		goto ab
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dN
	if dN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if J == 0 {
		goto aa
	}
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dO {
		goto ac
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	if dP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dS = 25
	dT = 31
	dU = 2
	dV = 7
	aS = Fn8292(m, b+64, 3, gC+gD+1, dR<<(uint(dS)%32)>>(uint(dT)%32)+int32(uint32(dR)>>(uint(dU)%32))&dV|(dQ<<(uint(dS)%32)>>(uint(dT)%32)+int32(uint32(dQ)>>(uint(dU)%32))&dV))
	a = m.M
	if aS != 0 {
		goto bw
	}
	W = J
	X = g
	Y = d
	Z = i
	aa = 1879
	ab = e
	ac = f
	goto p
t:
	z = aN
	A = g
	x = bn
	B = d
	C = bo
	D = bp
	E = e
	F = f
	goto c
bq:
	fL = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[77])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cS == 0 {
		goto bx
	}
	fN = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	r = fN
by:
	if r != 0 {
		goto bz
	}
	s = g
	t = d
	u = 1880
	v = e
	w = f
	goto a
bt:
	fD = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	j = fD
	goto bu
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+87)))
	if fE&1 == 0 {
		goto bA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		S = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cM + 1
	S = j
	goto h
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(cL)+48))
	if cN == 0 {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	if cO == 0 {
		goto u
	}
	aO = m.T0[cO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aO == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fG = m.G34
	if fF == fG {
		S = aO
		goto h
	}
	cP = Fn8374(m, aO)
	a = m.M
	if cP != 0 {
		S = cP
		goto h
	}
	goto aa
u:
	cQ = 1879
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		bn = j
		bo = i
		bp = cQ
		goto t
	}
	fI = m.G1
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+64035)
	a = m.M
	bn = j
	bo = i
	bp = cQ
	goto t
bx:
	fO = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	r = fO
	goto by
bz:
	fP = m.G12
	if r == fP {
		goto ad
	}
	fQ = m.G11
	if r == fQ {
		goto ad
	}
	fR = m.G5
	if r != fR {
		goto bB
	}
ad:
	fS = m.G12
	cV = base.B2i32(r == fS)
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if cV != 0 {
		goto bD
	}
	k = g
v:
	dg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[61])))
	bi = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[65])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bi, f9)
	a = m.M
	if ah == 0 {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		Q = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dh + 1
	Q = ah
af:
	dk = 0
	dl = m.Env.PyObject_IsInstance(m, c, Q)
	a = m.M
	if dl != -1 {
		goto bF
	}
	bk = Q
	bl = dk
	bm = 1882
ag:
	W = bk
	X = k
	Y = d
	Z = bl
	aa = bm
	ab = e
	ac = f
	goto p
bB:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cT <= cU {
		cV = cU
		goto bC
	}
	d0 = g
	d1 = r
	d2 = cT
	d3 = 1880
	goto a4
ah:
	z = P
	A = g
	x = o
	B = d
	C = 0
	D = bh
	E = e
	F = f
	goto c
bD:
	fT = m.G5
	if g != fT {
		o = g
		goto bG
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[73])))
	o = fV
bG:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cY + 1
bH:
	fW = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[77])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c0 == 0 {
		goto bI
	}
	fY = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	P = fY
bJ:
	bh = 1881
	if P != 0 {
		goto bK
	}
	z = aN
	A = g
	x = o
	B = d
	C = 0
	D = bh
	E = e
	F = f
	goto c
bI:
	fZ = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	P = fZ
	goto bJ
bK:
	f0 = m.G1
	aP = m.Env.PyObject_Str(m, P)
	a = m.M
	if aP == 0 {
		goto ah
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[70])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	f3 = m.G20
	if f2 == f3 {
		H = aP
		goto bL
	}
	c1 = Fn8249(m, aP, f1)
	a = m.M
	if c1 == 0 {
		goto ah
	}
	H = c1
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ai:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c6 = 25
	c7 = 31
	c8 = 2
	c9 = 7
	aQ = Fn8292(m, b+64, 3, f6+f7+1, c5<<(uint(c6)%32)>>(uint(c7)%32)+int32(uint32(c5)>>(uint(c8)%32))&c9|(c4<<(uint(c6)%32)>>(uint(c7)%32)+int32(uint32(c4)>>(uint(c8)%32))&c9))
	a = m.M
	if aQ == 0 {
		bn = o
		bo = H
		bp = bh
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		k = aQ
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	if df != 0 {
		k = aQ
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = aQ
	goto v
al:
	s = k
	t = d
	u = 1882
	v = e
	w = f
	goto a
bE:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bM
	}
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, di, gb)
	a = m.M
	if gc == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dj = Fn8070(m, bi)
	a = m.M
	if dj == 0 {
		goto al
	}
	Q = dj
	goto af
bF:
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dm {
		goto am
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	if dn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	if dl == 0 {
		goto bN
	}
	gd = m.G5
	if k != gd {
		p = k
		goto bO
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[73])))
	p = gf
bO:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = do + 1
bP:
	gg = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[74])))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if dq == 0 {
		goto bQ
	}
	gi = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	q = gi
bR:
	dr = 1883
	if q == 0 {
		bk = p
		bl = dk
		bm = dr
		goto ag
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+87)))
	if gk&1 == 0 {
		goto bS
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dt {
		R = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dt + 1
	R = q
w:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[75])))
	I = m.Env.PyObject_Format(m, R, gt)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	if I == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	dC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	gw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dE = 25
	dF = 31
	dG = 2
	dH = 7
	bj = Fn8292(m, b+64, 3, gw+gx+1, dD<<(uint(dE)%32)>>(uint(dF)%32)+int32(uint32(dD)>>(uint(dG)%32))&dH|(dC<<(uint(dE)%32)>>(uint(dF)%32)+int32(uint32(dC)>>(uint(dG)%32))&dH))
	a = m.M
	if bj == 0 {
		z = p
		A = k
		x = I
		B = d
		C = 0
		D = 1883
		E = e
		F = f
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dK {
		goto aq
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dL
	if dL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	U = k
	V = bj
	goto e
i:
	bk = p
	bl = q
	bm = dr
	goto ag
bN:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dx + 1
bT:
	U = k
	V = k
	goto e
bQ:
	gj = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	q = gj
	goto bR
bS:
	du = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if du == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+64))
	if dv == 0 {
		goto x
	}
	aR = m.T0[dv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aR == 0 {
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gm = m.G34
	if gl == gm {
		R = aR
		goto w
	}
	dw = Fn8374(m, aR)
	a = m.M
	if dw != 0 {
		R = dw
		goto w
	}
	goto i
x:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn != 0 {
		goto i
	}
	gp = m.G1
	gq = m.G10
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+64035)
	a = m.M
	goto i
aq:
	U = k
	V = bj
	goto e
}
func Fn8586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, d2, c, d3, aE, aF, a9, aG, d4, d5, z, aq, d6, d7, d8, ar int32
	var ba, f, d9, bb, ea, bc, eb, as, ec, ed, ee, bd, be, ef, b, bf int32
	var bg, eg, aH, eh, Q, bh, bi, ei, ej, ek, bj, q, el, bk, em, bl int32
	var en, eo, R, aI, bm, bn, bo, ep, aJ, eq, S, bp, bq, er, es, et int32
	var br, r, eu, bs, ev, bt, ew, ex, at, bu, bv, A, ey, ez, T, U int32
	var bw, bx, aK, aL, by, bz, au, B, w, av, bA, h, bB, bC, bD, bE int32
	var bF, bG, eA, eB, eC, eD, bH, bI, bJ, bK, bL, eE, aM, bM, eF, eG int32
	var bN, bO, eH, aN, eI, V, bP, bQ, eJ, eK, eL, bR, s, eM, bS, eN int32
	var bT, eO, eP, W, bU, bV, bW, bX, bY, eQ, aO, eR, X, bZ, b0, eS int32
	var eT, eU, b1, t, eV, b2, eW, b3, eX, eY, aw, b4, b5, C, eZ, e0 int32
	var Y, Z, b6, b7, aP, aQ, b8, b9, ax, D, x, ay, ca, i, cb, cc int32
	var cd, ce, cf, cg, e1, e2, e3, e4, ch, ci, cj, ck, e5, aR, cl, e6 int32
	var e7, cm, cn, e8, aS, e9, aa, co, cp, fa, fb, fc, cq, u, fd, cr int32
	var fe, cs, ff, fg, J, ct, cu, fh, fi, ab, ac, cv, cw, aT, aU, cx int32
	var cy, az, E, y, aA, cz, j, cA, cB, cC, cD, cE, cF, fj, fk, fl int32
	var fm, cG, cH, cI, cJ, fn, aV, cK, fo, fp, cL, k, fq, fr, fs, ft int32
	var cM, fu, l, fv, fw, fx, fy, cN, cO, cP, cQ, fz, aW, cR, fA, fB int32
	var n, fC, fD, fE, fF, cS, cT, cU, cV, fG, aX, cW, fH, fI, cX, cY int32
	var cZ, e, fJ, fK, fL, fM, c0, c1, fN, fO, fP, fQ, c2, c3, c4, c5 int32
	var c6, o, fR, fS, fT, fU, c7, c8, fV, aY, c9, fW, fX, da, db, dc int32
	var p, fY, fZ, f0, f1, dd, de, df, dg, dh, di, aZ, dj, dk, a0, dl int32
	var dm, dn, do, f2, dp, dq, dr, ds, dt, du, a1, dv, dw, a2, dx, dy int32
	var dz, dA, f3, dB, ad, ae, af, ag, aB, a3, a4, a5, a6, dC, dD, a7 int32
	var dE, dF, v, F, dG, dH, dI, g, dJ, dK, dL, dM, dN, K, L, N int32
	var O, P, dO, dP, ah, ai, aj, ak, al, am, an, ao, dQ, dR, G, H int32
	var aC, dS, dT, dU, dV, dW, d, dX, dY, I, aD, dZ, d0, d1, ap int32
	var f4 int64
	_, _ = d8, ee
	a8 = 0
	d2 = m.G0
	c = d2 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a8
	d3 = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f4
	if l3 == a8 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto d
	}
	if aE == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 50758
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as + 95378
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, as+94797, c)
	a = m.M
d:
	d1 = m.G1
	Fn8530(m, d1+50753, 247, d1+3810)
	a = m.M
	ap = 0
e:
	m.G0 = c + 64
	return ap
w:
	if b == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 1
aA:
	bg = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[81])))
	aH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	eh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aH, eh)
	a = m.M
	if Q == 0 {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		q = Q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
	q = Q
x:
	el = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[83])))
	em = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bl == 0 {
		goto aC
	}
	en = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, q, bk)
	a = m.M
	R = en
aD:
	aI = 249
	if R == 0 {
		dL = q
		dM = aI
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto z
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[81])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[82])))
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aJ, eq)
	a = m.M
	if S == 0 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bp {
		r = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bp + 1
	r = S
A:
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[84])))
	ev = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bt == 0 {
		goto aF
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, r, bs)
	a = m.M
	at = ew
aG:
	if at == 0 {
		dK = r
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto aH
	}
	K = 0
	L = R
	N = at
	O = aI
	P = b
g:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dO {
		ah = K
		ai = L
		aj = N
		ak = O
		goto h
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dP
	if dP != 0 {
		ah = K
		ai = L
		aj = N
		ak = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ah = K
	ai = L
	aj = N
	ak = O
h:
	if ah == 0 {
		G = ai
		H = aj
		aC = ak
		goto i
	}
	al = ah
	am = ai
	an = aj
	ao = ak
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		G = am
		H = an
		aC = ao
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		G = am
		H = an
		aC = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	G = am
	H = an
	aC = ao
i:
	if G == 0 {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	if H == 0 {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		goto k
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	dW = m.G1
	Fn8530(m, dW+50753, aC, dW+3810)
	a = m.M
	d = 0
a:
	dX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dX {
		I = d
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	if dY != 0 {
		I = d
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	I = d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aD == 0 {
		ap = I
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		ap = I
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		ap = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ap = I
	goto e
aI:
	ef = m.Env.PyObject_GetAttr(m, f, bb)
	a = m.M
	b = ef
	goto w
aJ:
	if z == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
m:
	d9 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[80])))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bc == 0 {
		goto aI
	}
	eb = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, f, bb)
	a = m.M
	b = eb
	goto w
u:
	if l2 != 1 {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	f = ar
	goto m
v:
	aG = 0
	d4 = m.G1
	d5 = Fn8570(m, l3, l1+l2<<2, c+56, aG, c+52, l2, aE, d4+50758, aG)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d5 < aG {
		goto aJ
	}
	if l2 != 0 {
		f = z
		goto m
	}
	if z != 0 {
		f = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq + 50758
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq + 95378
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aq+94797, c+32)
	a = m.M
	goto d
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	goto v
y:
	dN = 0
	K = dL
	L = dN
	N = dN
	O = dM
	P = b
	goto g
E:
	dL = 0
	dM = 249
	goto y
B:
	K = dK
	L = R
	N = 0
	O = aI
	P = b
	goto g
F:
	dK = 0
	goto B
b:
	dJ = m.G1
	Fn8530(m, dJ+50753, g, dJ+3810)
	a = m.M
	d = 0
	goto a
c:
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	dI = m.G1
	Fn8530(m, dI+50753, F, dI+3810)
	a = m.M
	d = 0
	goto a
H:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if bJ == 0 {
		goto aM
	}
	eE = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[85])))
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bM {
		d = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[85])))
	d = eG
	goto a
az:
	bI = m.G1
	Fn8530(m, bI+50753, 248, bI+3810)
	a = m.M
	I = 0
	goto l
aB:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aN
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bi, ej)
	a = m.M
	if ek == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bj = Fn8532(m, aH)
	a = m.M
	if bj == 0 {
		goto E
	}
	q = bj
	goto x
aC:
	eo = m.Env.PyObject_GetAttr(m, q, bk)
	a = m.M
	R = eo
	goto aD
aE:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aO
	}
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bq, es)
	a = m.M
	if et == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	br = Fn8532(m, aJ)
	a = m.M
	if br == 0 {
		goto F
	}
	r = br
	goto A
aF:
	ex = m.Env.PyObject_GetAttr(m, r, bs)
	a = m.M
	at = ex
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = R
	ey = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ez = m.G21
	if ey == ez {
		goto aP
	}
	au = c + 60
	B = b
	w = 0
	av = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	bA = 0
	h = Fn8529(m, B, au, av, bA)
	a = m.M
	if w == bA {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if h != 0 {
		goto aQ
	}
	g = 249
	goto b
aP:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bw + 1
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
aS:
	aK = 2
	aL = c + 56
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		au = aL
		B = T
		w = U
		av = aK
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		au = aL
		B = T
		w = U
		av = aK
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = aL
	B = T
	w = U
	av = aK
	goto n
aQ:
	eA = m.G12
	if h == eA {
		goto L
	}
	eB = m.G11
	if h == eB {
		goto L
	}
	eC = m.G5
	if h != eC {
		goto aT
	}
L:
	eD = m.G12
	bJ = base.B2i32(h == eD)
	goto H
aT:
	bH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bH {
		bJ = bH
		goto H
	}
	v = h
	F = 249
	goto c
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 1
aU:
	bO = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[82])))
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aN, eI)
	a = m.M
	if V == 0 {
		goto aV
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		s = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bP + 1
	s = V
M:
	eM = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[86])))
	eN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bT == 0 {
		goto aW
	}
	eO = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, s, bS)
	a = m.M
	W = eO
aX:
	bU = 251
	bV = 0
	if W != 0 {
		goto aY
	}
	ad = s
	ae = b
	af = bU
	ag = bV
f:
	aB = ad
	a3 = ae
	a4 = 0
	a5 = af
	a6 = ag
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto N
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	a7 = 0
	if a6 == a7 {
		ah = a3
		ai = a7
		aj = a4
		ak = a5
		goto h
	}
	K = a3
	L = a7
	N = a4
	O = a5
	P = a6
	goto g
O:
	dF = 0
	al = b
	am = dF
	an = dF
	ao = 251
	goto D
aV:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a0
	}
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bQ, eK)
	a = m.M
	if eL == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bR = Fn8532(m, aN)
	a = m.M
	if bR == 0 {
		goto O
	}
	s = bR
	goto M
aW:
	eP = m.Env.PyObject_GetAttr(m, s, bS)
	a = m.M
	W = eP
	goto aX
P:
	al = b
	am = dE
	an = W
	ao = 251
	goto D
Q:
	dE = 0
	goto P
aY:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	bY = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[81])))
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[82])))
	eR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aO, eR)
	a = m.M
	if X == 0 {
		goto a1
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		t = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ + 1
	t = X
S:
	eV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[87])))
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if b3 == 0 {
		goto a2
	}
	eX = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, t, b2)
	a = m.M
	aw = eX
a3:
	if aw != 0 {
		goto a4
	}
	aB = t
	a3 = b
	a4 = W
	a5 = bU
	a6 = bV
	goto aZ
a1:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto a5
	}
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, b0, eT)
	a = m.M
	if eU == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	b1 = Fn8532(m, aO)
	a = m.M
	if b1 == 0 {
		goto Q
	}
	t = b1
	goto S
a2:
	eY = m.Env.PyObject_GetAttr(m, t, b2)
	a = m.M
	aw = eY
	goto a3
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C == 0 {
		dE = aw
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = W
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = m.G21
	if eZ == e0 {
		goto a6
	}
	ax = c + 60
	D = b
	x = 0
	ay = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	ca = 0
	i = Fn8529(m, D, ax, ay, ca)
	a = m.M
	if x == ca {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if i != 0 {
		goto a7
	}
	g = 251
	goto b
a6:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6 + 1
a8:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7 + 1
a9:
	aP = 2
	aQ = c + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		ax = aQ
		D = Y
		x = Z
		ay = aP
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		ax = aQ
		D = Y
		x = Z
		ay = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ax = aQ
	D = Y
	x = Z
	ay = aP
	goto p
a7:
	e1 = m.G12
	if i == e1 {
		goto W
	}
	e2 = m.G11
	if i == e2 {
		goto W
	}
	e3 = m.G5
	if i != e3 {
		goto ba
	}
W:
	e4 = m.G12
	ci = base.B2i32(i == e4)
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if ci == 0 {
		goto bc
	}
	e5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[88])))
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cl {
		d = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl + 1
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[88])))
	d = e7
	goto a
ba:
	ch = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bb
	}
	v = i
	F = 251
	goto c
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 1
bd:
	cn = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[81])))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[82])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aS, e9)
	a = m.M
	if aa == 0 {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		u = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = co + 1
	u = aa
Y:
	fd = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[89])))
	fe = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cs == 0 {
		goto bf
	}
	ff = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, u, cr)
	a = m.M
	J = ff
bg:
	if J != 0 {
		goto bh
	}
	ad = b
	ae = 0
	af = 253
	ag = u
	goto f
Z:
	dB = 0
	ad = b
	ae = dB
	af = 253
	ag = dB
	goto f
be:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bi
	}
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cp, fb)
	a = m.M
	if fc == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cq = Fn8532(m, aS)
	a = m.M
	if cq == 0 {
		goto Z
	}
	u = cq
	goto Y
bf:
	fg = m.Env.PyObject_GetAttr(m, u, cr)
	a = m.M
	J = fg
	goto bg
bh:
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = m.G21
	if fh == fi {
		goto bj
	}
	az = c + 60
	E = b
	y = 0
	aA = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	cz = 0
	j = Fn8529(m, E, az, aA, cz)
	a = m.M
	if y == cz {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto ab
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if j != 0 {
		goto bk
	}
	g = 253
	goto b
bj:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv + 1
bl:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw + 1
bm:
	aT = 2
	aU = c + 56
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cx {
		az = aU
		E = ab
		y = ac
		aA = aT
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	if cy != 0 {
		az = aU
		E = ab
		y = ac
		aA = aT
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	az = aU
	E = ab
	y = ac
	aA = aT
	goto r
bk:
	fj = m.G12
	if j == fj {
		goto ad
	}
	fk = m.G11
	if j == fk {
		goto ad
	}
	fl = m.G5
	if j != fl {
		goto bn
	}
ad:
	fm = m.G12
	cH = base.B2i32(j == fm)
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if cH == 0 {
		goto bp
	}
	fn = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[90])))
	cK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cK {
		d = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cK + 1
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[90])))
	d = fp
	goto a
bn:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto bo
	}
	v = j
	F = 253
	goto c
bp:
	cL = m.Env.PyObject_Size(m, f)
	a = m.M
	if cL == -1 {
		g = 256
		goto b
	}
	if cL < 4 {
		goto bq
	}
	k = Fn8587(m, f, 0)
	a = m.M
	if k != 0 {
		goto br
	}
	g = 257
	goto b
af:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto ag
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if dr == 0 {
		goto bs
	}
	du = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[91])))
	dv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= dv {
		d = a1
		goto a
	}
	dy = dv
	dz = a1
	dA = du + 902348
bt:
	*(*int32)(unsafe.Add(a, uint32(dz))) = dy + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	d = f3
	goto a
ah:
	ad = dp
	ae = 0
	af = 265
	ag = dq
	goto f
ai:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	if da != 0 {
		goto bu
	}
	p = Fn8587(m, f, 3)
	a = m.M
	if p == 0 {
		g = c6
		goto b
	}
	fY = m.G12
	if p == fY {
		goto ak
	}
	fZ = m.G11
	if p == fZ {
		goto ak
	}
	f0 = m.G5
	if p != f0 {
		goto bv
	}
ak:
	f1 = m.G12
	df = base.B2i32(p == f1)
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	if df == 0 {
		goto bx
	}
bu:
	di = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= dj {
		d = aZ
		goto a
	}
	dm = dj
	dn = aZ
	do = di + 902352
by:
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(do)))
	d = f2
	goto a
t:
	fV = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[93])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c9 {
		d = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c9 + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[93])))
	d = fX
	goto a
am:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto an
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	e = Fn8587(m, f, 1)
	a = m.M
	if cX != 0 {
		goto bz
	}
	if e != 0 {
		goto bA
	}
	g = 260
	goto b
bq:
	fu = m.Env.PyObject_Size(m, f)
	a = m.M
	switch fu + 1 {
	case 0:
		g = 266
		goto b
	default:
		goto t
	case 3:
		goto bB
	}
br:
	fq = m.G12
	if k == fq {
		goto ao
	}
	fr = m.G11
	if k == fr {
		goto ao
	}
	fs = m.G5
	if k != fs {
		goto bC
	}
ao:
	ft = m.G12
	cX = base.B2i32(k == ft)
	goto am
bC:
	cM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cM {
		cX = cM
		goto am
	}
	v = k
	F = 257
	goto c
bB:
	l = Fn8587(m, f, 0)
	a = m.M
	if l == 0 {
		g = 267
		goto b
	}
	fv = m.G12
	if l == fv {
		goto ap
	}
	fw = m.G11
	if l == fw {
		goto ap
	}
	fx = m.G5
	if l != fx {
		goto bD
	}
ap:
	fy = m.G12
	cO = base.B2i32(l == fy)
bE:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto aq
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	if cO != 0 {
		goto bF
	}
	fz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[91])))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[91])))
	d = fB
	goto a
bD:
	cN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cN {
		cO = cN
		goto bE
	}
	v = l
	F = 267
	goto c
bF:
	n = Fn8587(m, f, 1)
	a = m.M
	if n == 0 {
		g = 270
		goto b
	}
	fC = m.G12
	if n == fC {
		goto ar
	}
	fD = m.G11
	if n == fD {
		goto ar
	}
	fE = m.G5
	if n != fE {
		goto bG
	}
ar:
	fF = m.G12
	cT = base.B2i32(n == fF)
bH:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto as
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if cT != 0 {
		goto t
	}
	fG = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[92])))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cW {
		d = aX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cW + 1
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[92])))
	d = fI
	goto a
bG:
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto bH
	}
	v = n
	F = 270
	goto c
bz:
	if e != 0 {
		goto bI
	}
	g = 261
	goto b
bA:
	fJ = m.G12
	if e == fJ {
		goto at
	}
	fK = m.G11
	if e == fK {
		goto at
	}
	fL = m.G5
	if e != fL {
		goto bJ
	}
at:
	fM = m.G12
	dr = base.B2i32(e == fM)
	goto af
bJ:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c0 <= c1 {
		dr = c1
		goto af
	}
	ad = e
	ae = 0
	af = 260
	ag = c0
	goto f
bI:
	fN = m.G12
	if e == fN {
		goto au
	}
	fO = m.G11
	if e == fO {
		goto au
	}
	fP = m.G5
	if e != fP {
		goto bK
	}
au:
	fQ = m.G12
	c3 = base.B2i32(e == fQ)
bL:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	if c3 != 0 {
		goto t
	}
	c6 = 265
	o = Fn8587(m, f, 2)
	a = m.M
	if o == 0 {
		g = c6
		goto b
	}
	fR = m.G12
	if o == fR {
		goto aw
	}
	fS = m.G11
	if o == fS {
		goto aw
	}
	fT = m.G5
	if o != fT {
		goto bM
	}
aw:
	fU = m.G12
	da = base.B2i32(o == fU)
	goto ai
bK:
	c2 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= c2 {
		c3 = c2
		goto bL
	}
	v = e
	F = 261
	goto c
bM:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if c7 <= c8 {
		da = c8
		goto ai
	}
	dp = o
	dq = c7
	goto ah
bx:
	dk = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[94])))
	dl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dl {
		d = a0
		goto a
	}
	dm = dl
	dn = a0
	do = dk + 902364
	goto by
bv:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if de < dd {
		dp = p
		dq = dd
		goto ah
	}
	df = de
	goto bw
bs:
	dw = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[95])))
	dx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dx {
		d = a2
		goto a
	}
	dy = dx
	dz = a2
	dA = dw + 902360
	goto bt
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, ej, b, ek, aZ, a0, bA, el, em, E, as, en, eo, ep, at, bB int32
	var P, bC, eq, a1, er, Z, bD, au, es, et, eu, bE, bF, bG, ev, ew int32
	var ex, bH, s, ey, ez, a2, a3, bI, bJ, bK, bL, Q, aa, bM, bN, j int32
	var bO, bP, bQ, bR, eA, eB, bS, eC, bT, eD, bU, eE, eF, t, eG, bV int32
	var eH, bW, a4, eI, eJ, a5, bX, eK, eL, eM, eN, bY, bZ, k, b0, b1 int32
	var b2, eO, eP, b3, b4, av, b5, eQ, b6, a6, b7, b8, ab, eR, eS, eT int32
	var eU, b9, ca, cb, eV, eW, eX, aw, cc, a7, cd, ce, cf, a8, ac, ad int32
	var cg, ch, n, ci, cj, ck, eY, a9, B, ae, cl, eZ, e0, cm, cn, co int32
	var cp, cq, r, l, cr, cs, e1, af, e2, e3, ba, e4, e5, e6, e7, e8 int32
	var bb, ct, e9, fa, cu, u, fb, fc, fd, fe, ff, bc, cv, cw, cx, cy int32
	var bd, fg, fh, cz, fi, fj, be, ax, fk, bf, cA, fl, fm, cB, ay, az int32
	var c, d, aA, fn, fo, cC, cD, cE, fp, fq, cF, F, cG, cH, cI, cJ int32
	var cK, fr, fs, ft, fu, fv, fw, fx, i, cL, cM, cN, fy, fz, cO, cP int32
	var aB, cQ, fA, cR, bg, cS, cT, ag, fB, fC, fD, fE, bh, cU, cV, cW int32
	var fF, fG, fH, aC, cX, bi, cY, cZ, bj, c0, ah, ai, c1, c2, o, c3 int32
	var c4, fI, bk, C, aj, fJ, fK, c5, c6, c7, c8, c9, p, q, da, db int32
	var fL, fM, fN, fO, dc, fP, dd, fQ, fR, fS, fT, ak, bl, de, df, fU int32
	var dg, fV, fW, fX, fY, fZ, dh, f0, di, f1, al, f2, dj, dk, f3, bm int32
	var dl, f4, f5, f6, dm, f7, f8, dn, do, G, bn, f9, ga, gb, gc, aD int32
	var dp, v, gd, ge, gf, gg, gh, bo, dq, dr, ds, gi, bp, gj, dt, gk int32
	var gl, gm, gn, R, bq, du, gp, gq, am, dv, dw, aE, dx, dy, br, dz int32
	var dA, gr, bs, dB, gs, gt, dC, gu, gv, S, aF, dD, dE, dF, dG, D int32
	var aG, dH, dI, dJ, dK, dL, dM, dN, dO, gw, dP, dQ, gx, gy, gz, w int32
	var x, y, z, A, dR, dS, dT, dU, dV, gA, dW, dX, gB, gC, gD, T int32
	var dY, aH, aI, dZ, aJ, aK, U, aL, aM, aN, d0, d1, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, d2, d3, H, I, J, K, d4, d5, d6, bt int32
	var bu, bv, bw, bx, d7, d8, by, e, f, g, h, d9, V, W, X, Y int32
	var an, ao, ap, aq, ea, eb, L, N, O, ec, ed, ee, ef, aY, eg, eh int32
	var ei, ar int32
	var gE int64
	_, _, _, _, _, _, _, _, _ = ep, eu, eU, eX, fv, fE, fH, gz, gD
	bz = 0
	ej = m.G0
	b = ej - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	ek = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	if l3 == bz {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto c
	}
	if aZ == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au + 56953
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au + 95378
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+94797, b+112)
	a = m.M
c:
	ei = m.G1
	Fn8838(m, ei+56946, 471, ei+3178)
	a = m.M
	ar = 0
e:
	m.G0 = b + 176
	return ar
f:
	if N == 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aY == 0 {
		ar = O
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eg {
		ar = O
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eh
	if eh != 0 {
		ar = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	ar = O
	goto e
s:
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ea {
		L = an
		N = ap
		O = aq
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eb
	if eb != 0 {
		L = an
		N = ap
		O = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	L = an
	N = ap
	O = aq
	goto f
d:
	if W == 0 {
		L = V
		N = X
		O = Y
		goto f
	}
	an = V
	ao = W
	ap = X
	aq = Y
	goto s
a:
	d9 = m.G1
	Fn8838(m, d9+56946, h, d9+3178)
	a = m.M
	V = e
	W = f
	X = g
	Y = 0
	goto d
t:
	by = 0
	e = by
	f = by
	g = by
	h = 485
	goto a
u:
	ey = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = m.G21
	if ey == ez {
		goto av
	}
	Q = 0
	aa = s
	bM = b + 172
	bN = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	j = Fn8842(m, aa, bM, bN)
	a = m.M
	if Q == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bQ {
		goto F
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if j == 0 {
		goto t
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[99])))
	bS = m.Env.PySequence_Contains(m, j, eB)
	a = m.M
	if 0 <= bS {
		goto ax
	}
	d7 = 486
ay:
	d8 = 0
	e = d8
	f = j
	g = d8
	h = d7
	goto a
az:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aA
	}
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bG, ew)
	a = m.M
	if ex == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bH = Fn8858(m, a1)
	a = m.M
	if bH == 0 {
		goto t
	}
	s = bH
	goto u
aB:
	if E == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
w:
	bC = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[97])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[98])))
	er = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eq, a1, er)
	a = m.M
	if Z == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bD {
		s = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD + 1
	s = Z
	goto u
D:
	if l2 != 1 {
		goto au
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bB + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	P = at
	goto w
E:
	el = m.G1
	em = Fn8934(m, l3, l1+l2<<2, b+168, b+164, l2, aZ, el+56953)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if em < 0 {
		goto aB
	}
	if l2 != 0 {
		P = E
		goto w
	}
	if E != 0 {
		P = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as + 56953
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as + 95378
	en = m.G10
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, as+94797, b+144)
	a = m.M
	goto c
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	goto E
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bI + 1
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bJ + 1
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	Q = a3
	aa = a2
	bM = b + 168
	bN = 2
	goto aw
ax:
	if bS != 1 {
		goto aG
	}
	eC = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[100])))
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bU == 0 {
		goto aH
	}
	eE = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	t = eE
aI:
	if t != 0 {
		goto aJ
	}
	d7 = 488
	goto ay
x:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	e = bu
	f = bv
	g = bw
	h = bx
	goto a
g:
	if H != 0 {
		goto aK
	}
	e = 0
	f = I
	g = J
	h = K
	goto a
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d2 {
		H = aT
		I = aU
		J = aV
		K = aX
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3
	if d3 != 0 {
		H = aT
		I = aU
		J = aV
		K = aX
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	H = aT
	I = aU
	J = aV
	K = aX
	goto g
y:
	if aR == 0 {
		H = aO
		I = aP
		J = aQ
		K = aS
		goto g
	}
	aT = aO
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
	goto H
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	aO = aN
	aP = aK
	aQ = aJ
	aR = aL
	aS = aM
	goto y
i:
	dZ = 0
	aJ = aH
	aK = j
	U = t
	aL = dZ
	aM = aI
	aN = dZ
	goto h
J:
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	gA = Fn8845(m)
	a = m.M
	if gA != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dT
	dW = m.G1
	if B != 0 {
		goto aM
	}
	dX = 24961
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW + dX
	gB = m.G24
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, dW+48057, b+96)
	a = m.M
aL:
	T = 0
	dY = 488
	if B == T {
		e = T
		f = j
		g = T
		h = dY
		goto a
	}
	aJ = T
	aK = j
	U = B
	aL = T
	aM = dY
	aN = T
	goto h
b:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		e = x
		f = y
		g = z
		h = A
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS == 0 {
		bt = w
		bu = x
		bv = y
		bw = z
		bx = A
		goto x
	}
	e = x
	f = y
	g = z
	h = A
	goto a
z:
	aA = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[101])))
	cC = m.Env.PySequence_Contains(m, c, fo)
	a = m.M
	if aA <= cC {
		goto aO
	}
	e = aA
	f = c
	g = d
	h = 497
	goto a
L:
	c = r
	d = l
	goto z
j:
	e = ay
	f = r
	g = l
	h = az
	goto a
k:
	bd = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[101])))
	cz = m.Env.PySequence_Contains(m, r, fh)
	a = m.M
	if bd <= cz {
		goto aP
	}
	ay = bd
	az = 489
	goto j
M:
	if cy == 0 {
		goto L
	}
	goto k
l:
	cu = 489
	u = m.Env.PyObject_RichCompare(m, l, af, int32(2))
	a = m.M
	if u != 0 {
		goto aQ
	}
	ay = 0
	az = cu
	goto j
aG:
	e8 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[102])))
	ct = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ct {
		c = j
		d = bb
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ct + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[102])))
	c = j
	d = fa
	goto z
aH:
	eF = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	t = eF
	goto aI
aJ:
	eG = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[103])))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eH)+64))
	if bW == 0 {
		goto aR
	}
	a4 = 488
	eI = m.G1
	eJ = m.Env.Py_EnterRecursiveCall(m, eI+12646)
	a = m.M
	if eJ == 0 {
		goto aS
	}
	aH = 0
	aI = a4
	goto i
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eO = m.G31
	if b2 == eO {
		goto aT
	}
	eP = m.G30
	if b2 != eP {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b3 != 2 {
		ab = b3
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b5 {
		b6 = b4
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b5 + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = eQ
aV:
	a6 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b7 <= 1073741823 {
		ce = b7
		cf = av
		a8 = a6
		goto Q
	}
	ac = av
	ad = a6
R:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		r = ac
		l = ad
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch == 0 {
		co = k
		cp = ac
		cq = ad
		goto S
	}
	r = ac
	l = ad
m:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto T
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	e1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[104])))
	e2 = m.G5
	if af != e2 {
		goto aW
	}
	e3 = m.G5
	if l != e3 {
		goto l
	}
	goto k
aR:
	bY = 0
	bZ = m.Env.PyObject_Call(m, t, bV, bY)
	a = m.M
	if bZ != 0 {
		k = bZ
		goto N
	}
	aH = bY
	aI = 488
	goto i
aS:
	a5 = 0
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, t, bV, a5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bX != 0 {
		k = bX
		goto N
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK != 0 {
		aH = a5
		aI = a4
		goto i
	}
	eL = m.G1
	eM = m.G14
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	m.Env.PyErr_SetString(m, eN, eL+45831)
	a = m.M
	aH = a5
	aI = a4
	goto i
S:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	r = cp
	l = cq
	goto m
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(eY)+112))
	B = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if B != 0 {
		goto aY
	}
	dT = 0
	goto J
V:
	ci = 0
	w = k
	x = ci
	y = j
	z = ci
	A = 488
	goto b
aU:
	n = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if n != 0 {
		goto aX
	}
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ce + 1
	ac = cf
	ad = a8
	goto R
aZ:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc + 1
a0:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741824 <= cd {
		ac = aw
		ad = a7
		goto R
	}
	ce = cd
	cf = aw
	a8 = a7
	goto Q
P:
	if ab < 3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	eR = m.G1
	eS = m.G24
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+94881, b+64)
	a = m.M
	goto V
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b8 == 2 {
		goto aZ
	}
	ab = b8
	goto P
a1:
	b9 = 0
	if ab < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ca = m.G1
	if ab == 1 {
		goto a3
	}
	cb = 24961
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + cb
	eV = m.G24
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, ca+48057, b+80)
	a = m.M
a2:
	w = k
	x = 0
	y = j
	z = b9
	A = 488
	goto b
a3:
	cb = 95378
	goto a4
aY:
	ae = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ae == 0 {
		dT = 1
		goto J
	}
	cl = 0
	eZ = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e0 = Fn8846(m, eZ, 2)
	a = m.M
	if !(cl <= e0) {
		aJ = cl
		aK = j
		U = B
		aL = ae
		aM = 488
		aN = n
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		r = B
		l = ae
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		r = B
		l = ae
		goto m
	}
	co = n
	cp = B
	cq = ae
	goto S
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e4 = m.G33
	if ba == e4 {
		goto l
	}
	e5 = m.G34
	if ba != e5 {
		goto a5
	}
	if l == af {
		goto k
	}
	goto l
a5:
	e6 = m.G20
	if ba != e6 {
		goto l
	}
	if l == af {
		goto k
	}
	e7 = m.Env.PyUnicode_Equal(m, l, af)
	a = m.M
	cy = base.B2i32(e7 != 0)
	goto M
aQ:
	fb = m.G12
	if u == fb {
		goto W
	}
	fc = m.G11
	if u == fc {
		goto W
	}
	fd = m.G5
	if u != fd {
		goto a6
	}
W:
	fe = m.G12
	bc = base.B2i32(u == fe)
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cx = 0
	if bc < cx {
		ay = cx
		az = cu
		goto j
	}
	cy = bc
	goto M
a6:
	ff = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bc = ff
	goto a7
aP:
	if cz != 0 {
		goto L
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[105])))
	be = m.Env.PyNumber_Add(m, r, fj)
	a = m.M
	if be == 0 {
		ay = bd
		az = 493
		goto j
	}
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		w = be
		x = 0
		y = r
		z = l
		A = 493
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = be
	fk = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[106])))
	cA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cA {
		cB = bf
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cA + 1
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[106])))
	cB = fm
a8:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cB
	an = 0
	ao = r
	ap = l
	aq = ax
	goto s
aO:
	if cC != 1 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
ba:
	cE = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cF = 0
	F = m.Env.PyObject_VectorcallMethod(m, fq, b+168, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if F != 0 {
		goto bb
	}
	e = cF
	f = c
	g = d
	h = 498
	goto a
Z:
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto aa
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	dN = 498
	dO = 0
	gw = Fn8845(m)
	a = m.M
	if gw != 0 {
		aO = dO
		aP = c
		aQ = d
		aR = C
		aS = dN
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dP = m.G1
	if C != 0 {
		goto bc
	}
	dQ = 24961
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP + dQ
	gx = m.G24
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dP+48057, b+48)
	a = m.M
	aO = dO
	aP = c
	aQ = d
	aR = C
	aS = dN
	goto y
ab:
	e = p
	f = q
	g = d
	h = dJ
	goto a
ac:
	if dC != 0 {
		goto be
	}
	D = q
A:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto bf
	}
	e = p
	f = D
	g = d
	h = 501
	goto a
a9:
	fP = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[107])))
	if c == dd {
		goto B
	}
	fQ = m.G5
	if c == fQ {
		goto bg
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G20
	if fR != fS {
		goto bh
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fT != 1 {
		goto ad
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = ak & 32
	de = int32(uint32(ak)>>2) & 7
	if de == 1 {
		goto bi
	}
	if de != 2 {
		goto bj
	}
	if bl == 0 {
		goto bk
	}
	if ak&64 != 0 {
		goto bl
	}
	df = 28
bm:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c+df))))
	al = fU
n:
	if al == 67 {
		goto B
	}
ad:
	f8 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[108])))
	do = m.G5
	if dn == do {
		aD = do
		goto C
	}
	G = dn
bn:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = m.G33
	if bn != f9 {
		goto bo
	}
	aD = G
C:
	dp = 504
	v = m.Env.PyObject_RichCompare(m, c, aD, int32(2))
	a = m.M
	if v == 0 {
		e = aA
		f = c
		g = d
		h = dp
		goto a
	}
	gd = m.G12
	if v == gd {
		goto ae
	}
	ge = m.G11
	if v == ge {
		goto ae
	}
	gf = m.G5
	if v != gf {
		goto bp
	}
ae:
	gg = m.G12
	bo = base.B2i32(v == gg)
bq:
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		goto af
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if 0 <= bo {
		ds = bo
		goto ag
	}
	e = 0
	f = c
	g = d
	h = dp
	goto a
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	if cJ == 0 {
		goto br
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK != 0 {
		goto bs
	}
br:
	fr = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = m.G1
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+58379, b)
	a = m.M
bt:
	aT = 0
	aU = c
	aV = d
	aW = F
	aX = 498
	goto H
bu:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fy = m.G31
	if cN == fy {
		goto bv
	}
	fz = m.G30
	if cN != fz {
		goto bw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cO != 2 {
		ag = cO
		goto ai
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cQ {
		cR = cP
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cQ + 1
	fA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cR = fA
bx:
	bg = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cS <= 1073741823 {
		cZ = cS
		bj = bg
		c0 = aB
		goto aj
	}
	ah = bg
	ai = aB
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		p = ah
		q = ai
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 == 0 {
		c7 = i
		c8 = ah
		c9 = ai
		goto al
	}
	p = ah
	q = ai
o:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	fL = m.G12
	if d == fL {
		goto an
	}
	fM = m.G11
	if d == fM {
		goto an
	}
	fN = m.G5
	if d != fN {
		goto by
	}
an:
	fO = m.G12
	dC = base.B2i32(d == fO)
	goto ac
bs:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[109])))
	i = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, F, fx)
	a = m.M
	if i != 0 {
		goto bu
	}
	goto bt
al:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	p = c8
	q = c9
	goto o
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	C = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C != 0 {
		goto bA
	}
	dK = 0
	goto Z
ap:
	w = i
	x = 0
	y = c
	z = d
	A = 498
	goto b
bw:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bz
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cZ + 1
	ah = bj
	ai = c0
	goto ak
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cX {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX + 1
bC:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cY {
		ah = bi
		ai = aC
		goto ak
	}
	cZ = cY
	bj = bi
	c0 = aC
	goto aj
ai:
	if ag < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	fB = m.G1
	fC = m.G24
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+94881, b+16)
	a = m.M
	goto ap
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cT == 2 {
		goto bB
	}
	ag = cT
	goto ai
bD:
	bh = 0
	cU = 498
	if ag < bh {
		w = i
		x = bh
		y = c
		z = d
		A = cU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	cV = m.G1
	if ag == 1 {
		goto bE
	}
	cW = 24961
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV + cW
	fF = m.G24
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, cV+48057, b+32)
	a = m.M
	w = i
	x = bh
	y = c
	z = d
	A = cU
	goto b
bE:
	cW = 95378
	goto bF
bA:
	aj = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aj == 0 {
		dK = 1
		goto Z
	}
	fJ = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fK = Fn8846(m, fJ, 2)
	a = m.M
	if !(0 <= fK) {
		aJ = d
		aK = c
		U = aj
		aL = C
		aM = 498
		aN = o
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		p = aj
		q = C
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		p = aj
		q = C
		goto o
	}
	c7 = o
	c8 = aj
	c9 = C
	goto al
by:
	dc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dc {
		dC = dc
		goto ac
	}
	dJ = 499
	goto ab
p:
	dA = 0
	gr = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[110])))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dB {
		V = dA
		W = c
		X = d
		Y = bs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dB + 1
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[110])))
	V = dA
	W = c
	X = d
	Y = gt
	goto d
ag:
	if ds != 0 {
		goto p
	}
	gi = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[111])))
	gj = m.G5
	if bp == gj {
		goto bG
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	gl = m.G20
	if dt == gl {
		goto aq
	}
	if gk&268435456 == 0 {
		goto aq
	}
bG:
	gm = m.Env.PyNumber_Remainder(m, bp, P)
	a = m.M
	R = gm
bH:
	bq = 508
	if R == 0 {
		e = aA
		f = c
		g = d
		h = bq
		goto a
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	gp = m.G24
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	am = Fn8842(m, gq, b+172, -2147483647)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	if am == 0 {
		e = du
		f = c
		g = d
		h = bq
		goto a
	}
	aE = 0
	Fn8883(m, am, aE, aE, aE)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dx {
		e = aE
		f = c
		g = d
		h = bq
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dy
	br = 0
	dz = 508
	if dy == br {
		bt = am
		bu = br
		bv = c
		bw = d
		bx = dz
		goto x
	}
	e = br
	f = c
	g = d
	h = dz
	goto a
bg:
	f6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[108])))
	f7 = m.G5
	if dm == f7 {
		goto p
	}
	G = dm
	goto bn
B:
	dk = 0
	f3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[112])))
	dl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dl {
		V = dk
		W = c
		X = d
		Y = bm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dl + 1
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[112])))
	V = dk
	W = c
	X = d
	Y = f5
	goto d
bh:
	f2 = m.Env.PyObject_RichCompare(m, c, dd, int32(2))
	a = m.M
	dj = Fn8951(m, f2)
	a = m.M
	if 0 <= dj {
		goto bI
	}
	e = 0
	f = c
	g = d
	h = 502
	goto a
bj:
	if bl == 0 {
		goto bJ
	}
	if ak&64 != 0 {
		goto bK
	}
	dh = 28
bL:
	di = c + dh
bM:
	f1 = *(*int32)(unsafe.Add(a, uint32(di)))
	al = f1
	goto n
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	al = fZ
	goto n
bi:
	if bl == 0 {
		goto bN
	}
	if ak&64 != 0 {
		goto bO
	}
	dg = 28
bP:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c+dg))))
	al = fV
	goto n
bl:
	df = 20
	goto bm
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	al = fX
	goto n
bO:
	dg = 20
	goto bP
bJ:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = f0
	goto bM
bK:
	dh = 20
	goto bL
bI:
	if dj == 0 {
		goto ad
	}
	goto B
bo:
	ga = m.G34
	if bn != ga {
		goto bQ
	}
	if c != G {
		aD = G
		goto C
	}
	goto p
bQ:
	gb = m.G20
	if bn != gb {
		aD = G
		goto C
	}
	if c == G {
		goto p
	}
	gc = m.Env.PyUnicode_Equal(m, c, G)
	a = m.M
	ds = base.B2i32(gc != 0)
	goto ag
bp:
	gh = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bo = gh
	goto bq
aq:
	gn = m.Env.PyUnicode_Format(m, bp, P)
	a = m.M
	R = gn
	goto bH
be:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[99])))
	S = m.Env.PyNumber_Add(m, gv, d)
	a = m.M
	if S == 0 {
		dJ = 500
		goto ab
	}
	aF = Fn8967(m, q, S, 1)
	a = m.M
	if aF == 0 {
		w = S
		x = p
		y = q
		z = d
		A = 500
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		D = aF
		goto A
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		D = aF
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	D = aF
	goto A
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dH + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = D
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dI + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = p
	an = p
	ao = D
	ap = d
	aq = aG
	goto s
bc:
	dQ = 95378
	goto bd
aM:
	dX = 95378
	goto aN
aK:
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(d4 <= 1073741823) {
		e = 0
		f = I
		g = J
		h = K
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d5
	d6 = 0
	if d5 != 0 {
		e = d6
		f = I
		g = J
		h = K
		goto a
	}
	bt = H
	bu = d6
	bv = I
	bw = J
	bx = K
	goto x
}
func Fn9877(m *base.Module, l0 int32) int32 {
	a := m.M
	var dS, k, dT, bf, dU, dV, dW, bg, bh, aj, aH, bi, bj, bk, bl, bm int32
	var bn, aI, dX, dY, dZ, d0, aJ, bo, aK, bp, d1, bq, aL, d2, br, d3 int32
	var bs, bt, bu, bv, bw, bx, by, aM, p, Q, bz, bA, aN, d4, d5, H int32
	var ak, B, d6, d7, bB, bC, d8, bD, bE, aO, R, d9, ea, aP, al, aQ int32
	var aR, am, an, aS, ao, aT, aU, eb, bF, bG, ap, ec, aq, bH, bI, ed int32
	var bJ, bK, ee, ar, bL, ef, bM, eg, bN, eh, bO, bP, bQ, aV, ei, ej int32
	var ek, bR, el, bS, S, bT, bU, bV, bW, em, en, bX, eo, ep, eq, er int32
	var aW, es, et, eu, ev, aX, ew, ex, bY, ey, ez, q, aY, eA, bZ, b0 int32
	var eB, eC, aZ, eD, eE, C, eF, t, b1, b2, as, b3, I, b4, eG, eH int32
	var eI, b5, b6, J, b7, eJ, eK, eL, b8, b9, ca, cb, a0, eM, eN, eO int32
	var u, cc, cd, at, ce, K, cf, eP, eQ, eR, cg, ch, L, ci, eS, eT int32
	var eU, cj, ck, cl, cm, eV, eW, N, a1, cn, o, co, cp, cq, c, cr int32
	var cs, ct, d, cu, au, a2, cv, eX, eY, b, cw, cx, eZ, e0, cy, cz int32
	var e1, e2, cA, cB, cC, e3, e4, cD, a3, v, a4, cE, e5, e6, e7, T int32
	var e8, e9, fa, fb, w, fc, U, fd, fe, ff, cF, fg, fh, cG, cH, cI int32
	var cJ, r, cK, cL, cM, fi, fj, fk, a5, cN, fl, fm, fn, V, fo, fp int32
	var fq, fr, x, fs, W, ft, fu, fv, cO, fw, fx, cP, cQ, cR, cS, y int32
	var cT, a6, cU, fy, fz, fA, X, fB, fC, fD, fE, z, fF, Y, fG, fH int32
	var fI, cV, fJ, fK, cW, cX, cY, cZ, s, c0, c1, c2, fL, fM, fN, a7 int32
	var c3, fO, fP, fQ, Z, fR, fS, fT, fU, A, fV, aa, fW, fX, fY, c4 int32
	var fZ, f0, c5, c6, c7, c8, f1, f2, D, c9, f3, da, db, f4, f5, f6 int32
	var dc, dd, de, df, dg, dh, di, dj, f7, f8, O, dk, dl, f9, ga, gb int32
	var dm, dn, P, do, dp, gc, gd, ge, dq, dr, av, aw, ax, ay, ds, az int32
	var aA, dt, du, dv, a8, f, g, h, e, i, j, dw, dx, aB, aC, aD int32
	var aE, aF, dy, dz, ab, ac, ad, ae, af, ag, ah, ai, dA, dB, E, F int32
	var G, dC, dD, dE, dF, dG, a9, ba, dH, dI, gf, gg, gh, bb, bc, dJ int32
	var dK, dL, dM, l, n, gi, dN, gj, gk, bd, dO, aG, gl, dP, dQ, gm int32
	var gn, gp, gq, gr, gs, dR, be int32
	_, _, _, _, _, _ = d1, fc, fs, fF, fV, f3
	dS = m.G0
	k = dS - 256
	m.G0 = k
	dT = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[113])))
	if bf == 0 {
		goto R
	}
	if bf != l0 {
		goto S
	}
	be = 0
q:
	m.G0 = k + 256
	return be
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bg {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg + 1
T:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[113]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114]))) = aj
	aH = 0
	if aj != 0 {
		goto U
	}
	l = aH
	n = 1
b:
	gi = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[113])))
	if dN == 0 {
		goto V
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[114])))
	if l^1|base.B2i32(gk == 0) != 0 {
		aG = dN
		goto W
	}
	bd = m.G1
	Fn9890(m, bd+6142, n, bd+981)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	if dO == 0 {
		goto c
	}
	aG = dO
W:
	gl = m.G1
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[113]))) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
c:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[113])))
	if gs != 0 {
		goto X
	}
	dR = -1
Y:
	be = dR
	goto q
S:
	dU = m.G1
	dV = m.G6
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+87338)
	a = m.M
	be = -1
	goto q
U:
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
Z:
	bj = m.G1
	bk = m.Env.PyImport_AddModuleRef(m, bj+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[115]))) = bk
	if bk == 0 {
		l = aH
		n = 1
		goto b
	}
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116]))) = bm
	if bm == 0 {
		l = aH
		n = 1
		goto b
	}
	bn = 0
	aI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[113])))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[115])))
	dZ = m.Env.PyObject_SetAttrString(m, dX, aI+76223, dY)
	a = m.M
	if !(bn <= dZ) {
		l = bn
		n = 1
		goto b
	}
	d0 = m.G7
	aJ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if aJ&-65536 == 51314688 {
		goto aa
	}
	bo = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aJ)>>(uint(bo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aK + 6147
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aK + 49329
	bp = k + 48
	d1 = m.Env.PyOS_snprintf(m, bp, int32(200), aK+66380, k+bo)
	a = m.M
	bq = 1
	aL = 0
	d2 = m.Env.PyErr_WarnEx(m, aL, bp, bq)
	a = m.M
	if d2 < aL {
		l = aL
		n = bq
		goto b
	}
aa:
	br = 0
	d3 = m.G1
	bs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[117]))) = bs
	if bs == 0 {
		l = br
		n = 1
		goto b
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, bu+95378, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118]))) = bv
	if bv == 0 {
		l = bt
		n = 1
		goto b
	}
	bw = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+95378, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119]))) = by
	if by == 0 {
		l = bw
		n = 1
		goto b
	}
	aM = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aM, int32(923))
	a = m.M
	if p == aM {
		l = aM
		n = 1
		goto b
	}
	Q = p + 16
	bz = 0
	bA = bz
	aN = bz
ab:
	d4 = m.G1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+540832+aN))))
	H = bA
	ak = d5 | 65280
	B = aN + 1
ac:
	if ak&1 == 0 {
		goto ad
	}
	d6 = m.G1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+540832+B))))
	*(*uint8)(unsafe.Add(a, uint32(Q+H))) = uint8(d7)
	bB = 1
	am = H + bB
	an = B + bB
ae:
	if 923 <= uint32(am) {
		goto af
	}
	if ak&512 == 0 {
		bA = am
		aN = an
		goto ab
	}
	H = am
	ak = int32(uint32(ak) >> 1)
	B = an
	goto ac
af:
	if an != 599 {
		goto ag
	}
	aS = 0
	ao = aS
	aT = aS
	aU = aS
ah:
	eb = m.G1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(eb+540608+ao))))
	bG = 0
	ap = m.Env.PyUnicode_DecodeUTF8(m, Q+aT, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ap
	if ap == bG {
		aq = ap
		goto r
	}
	if uint32(aU) < 5 {
		aq = ap
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aq = ec
r:
	if aq != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	l = 0
	n = 1
	goto b
ad:
	bC = B + 2
	d8 = m.G1
	bD = d8 + 540832 + B
	bE = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	aO = bE & 255
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bD+1))))
	if bE <= -1 {
		goto aj
	}
	aP = bC
	al = R
	aQ = aO
s:
	aR = al + 3
	if aR == 0 {
		goto ak
	}
	base.MemoryCopy(m, Q+H, Q+(H-(aQ+al))+-3, aR)
ak:
	am = aR + H
	an = aP
	goto ae
aj:
	if !(base.I32_extend8_s(R) < 0) {
		aP = bC
		al = R & 31
		aQ = R<<2&384 + aO
		goto s
	}
	d9 = m.G1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9+540832+B+2))))
	aP = B + 3
	al = ea
	aQ = R<<7&16256 + aO
	goto s
t:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = dL
	n = dM
	goto b
ag:
	gf = m.G1
	gg = m.G6
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetString(m, gh, gf+64509)
	a = m.M
	bb = 1
	bc = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dJ {
		l = bc
		n = bb
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dK
	if dK != 0 {
		l = bc
		n = bb
		goto b
	}
	dL = bc
	dM = bb
	goto t
al:
	ee = m.G1
	ar = Q + bJ
	bL = m.Env.PyBytes_FromStringAndSize(m, ar, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[120]))) = bL
	if bL == 0 {
		goto e
	}
	ef = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, ar+25, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[121]))) = bM
	if bM == 0 {
		goto e
	}
	eg = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, ar+47, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[122]))) = bN
	if bN == 0 {
		goto e
	}
	eh = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, ar+64, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[123]))) = bO
	if bO == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aV = 104
am:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei+921268+aV)))
	ek = m.Env.PyObject_Hash(m, ej)
	a = m.M
	if ek == -1 {
		goto j
	}
	bR = aV + 4
	if bR != 332 {
		aV = bR
		goto am
	}
	el = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	bS = 1
	S = m.Env.PyTuple_Pack(m, bS, k)
	a = m.M
	if S == 0 {
		goto an
	}
	bT = m.G1
	bU = Fn9878(m, 0, bT+783024, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[124]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		bX = bU
		goto ao
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[124])))
	bX = en
ao:
	if bX != 0 {
		goto v
	}
an:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto v
	}
	l = bS
	n = 1
	goto b
ai:
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed+921268+ao+104))) = aq
	bJ = aT + bF
	bK = aU + 1
	if bK != 53 {
		ao = ao + 4
		aT = bJ
		aU = bK
		goto ah
	}
	goto al
e:
	a9 = 1
	ba = 0
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		l = ba
		n = a9
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI == 0 {
		dL = ba
		dM = a9
		goto t
	}
	l = ba
	n = a9
	goto b
v:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		goto d
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[125])))
	if er == 0 {
		goto aq
	}
	aW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[113])))
	et = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[126])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[127])))
	ev = m.Env.PyObject_SetAttr(m, es, et, eu)
	a = m.M
	if ev < 0 {
		goto d
	}
aq:
	aX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aX == 0 {
		goto d
	}
	ew = m.G1
	ex = m.Env.PyDict_GetItemString(m, aX, ew+6147)
	a = m.M
	if ex != 0 {
		goto ar
	}
	bY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[113])))
	ez = m.Env.PyDict_SetItemString(m, aX, bY+6147, ey)
	a = m.M
	if ez < 0 {
		goto d
	}
ar:
	q = m.G1
	aY = m.G9
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = q + 921580
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = q + 921552
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133]))) = q + 921540
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eA
	bZ = 1
	b0 = m.Env.PyTuple_FromArray(m, k+48, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135]))) = b0
	if b0 != 0 {
		goto as
	}
	l = bZ
	n = 1
	goto b
d:
	dG = 1
	l = dG
	n = dG
	goto b
as:
	eB = Fn9879(m)
	a = m.M
	if eB < 0 {
		goto d
	}
	eC = Fn9880(m)
	a = m.M
	if eC < 0 {
		goto d
	}
	aZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eE
	C = 1
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[138])))
	t = Fn9881(m, eF, k+48)
	a = m.M
	if t == 0 {
		l = C
		n = 6
		goto b
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[137])))
	as = 6
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[136])))
	I = Fn9882(m, t, b3)
	a = m.M
	if I == 0 {
		az = as
		aA = t
		goto f
	}
	b4 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[114])))
	eI = m.Env.PyDict_SetItem(m, eH, b3, I)
	a = m.M
	if eI < b4 {
		av = I
		aw = as
		ax = b4
		ay = t
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	J = Fn9882(m, t, b2)
	a = m.M
	if J == 0 {
		az = as
		aA = t
		goto f
	}
	b7 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[114])))
	eL = m.Env.PyDict_SetItem(m, eK, b2, J)
	a = m.M
	if eL < b7 {
		av = J
		aw = as
		ax = b7
		ay = t
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	a0 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[141])))
	u = Fn9881(m, eO, k+48)
	a = m.M
	if u != 0 {
		goto at
	}
	l = C
	n = 8
	goto b
h:
	if G == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	if F == 0 {
		l = C
		n = E
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		l = C
		n = E
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		l = C
		n = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = C
	n = E
	goto b
l:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		E = af
		F = ag
		G = ah
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		E = af
		F = ag
		G = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	E = af
	F = ag
	G = ah
	goto h
i:
	if ae == 0 {
		E = ab
		F = ac
		G = ad
		goto h
	}
	af = ab
	ag = ac
	ah = ad
	ai = ae
	goto l
z:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ab = aC
	ac = aD
	ad = aE
	ae = aF
	goto i
a:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		ab = g
		ac = h
		ad = i
		ae = j
		goto i
	}
	aB = f
	aC = g
	aD = h
	aE = i
	aF = j
	goto z
B:
	a8 = 0
	f = a8
	g = dt
	h = du
	e = dv
	i = a8
	j = a8
	goto a
f:
	dt = az
	du = 0
	dv = aA
	goto B
g:
	ds = 0
	f = av
	g = aw
	h = ax
	e = ay
	i = ds
	j = ds
	goto a
at:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[140])))
	at = 8
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[139])))
	K = Fn9882(m, u, ce)
	a = m.M
	if K == 0 {
		az = at
		aA = u
		goto f
	}
	cf = 0
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[114])))
	eR = m.Env.PyDict_SetItem(m, eQ, ce, K)
	a = m.M
	if eR < cf {
		av = K
		aw = at
		ax = cf
		ay = u
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	L = Fn9882(m, u, cd)
	a = m.M
	if L == 0 {
		az = at
		aA = u
		goto f
	}
	ci = 0
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[114])))
	eU = m.Env.PyDict_SetItem(m, eT, cd, L)
	a = m.M
	if eU < ci {
		av = L
		aw = at
		ax = ci
		ay = u
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[140])))
	N = Fn9883(m, eW)
	a = m.M
	if N == 0 {
		l = C
		n = 11
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = N
	a1 = 0
	cn = 11
	o = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if o == a1 {
		dt = cn
		du = a1
		dv = N
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cq + 1
au:
	c = Fn9884(m, o)
	a = m.M
	if c == 0 {
		cr = 0
		f = o
		g = cn
		h = a1
		e = o
		i = cr
		j = cr
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	d = Fn9885(m, c)
	a = m.M
	if d == 0 {
		cu = 0
		aB = o
		aC = 11
		aD = cu
		aE = cu
		aF = c
		goto z
	}
	au = 11
	a2 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[142])))
	eX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	eY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	b = Fn9886(m, d, c, cv, cv, eX, eY)
	a = m.M
	if b == 0 {
		cw = 0
		f = o
		g = au
		h = cw
		e = d
		i = cw
		j = c
		goto a
	}
	if c == o {
		goto av
	}
	cx = 0
	eZ = m.G1
	e0 = m.Env.PyDict_SetItemString(m, b, eZ+76538, o)
	a = m.M
	if e0 < cx {
		f = o
		g = au
		h = cx
		e = d
		i = b
		j = c
		goto a
	}
av:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto H
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = m.G9
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[145])))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[146])))
	if e1 != e2 {
		goto aw
	}
	e3 = m.Env.PyDict_SetItem(m, b, cC, cB)
	a = m.M
	cD = e3
ax:
	a3 = 0
	if a3 <= cD {
		goto ay
	}
	f = 0
	g = 16
	h = a3
	e = d
	i = b
	j = c
	goto a
aw:
	e4 = m.Env.PyObject_SetItem(m, b, cC, cB)
	a = m.M
	cD = e4
	goto ax
ay:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = 0
		g = 18
		h = a3
		e = d
		i = b
		j = c
		goto a
	}
	a4 = 0
	cE = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[147])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[148])))
	e7 = m.Env.PyDict_SetItem(m, v, e5, e6)
	a = m.M
	if !(a4 <= e7) {
		f = v
		g = 18
		h = a4
		e = d
		i = b
		j = c
		goto a
	}
	T = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143])))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[150])))
	w = Fn9887(m, T+782960, e8, e9, fa, fb)
	a = m.M
	if w == 0 {
		f = v
		g = 18
		h = a4
		e = d
		i = b
		j = c
		goto a
	}
	fc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	if U == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = m.G9
	ff = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[151])))
	if fd != fe {
		goto az
	}
	fg = m.Env.PyDict_SetItem(m, b, cF, w)
	a = m.M
	cG = fg
aA:
	cH = 0
	if cH <= cG {
		goto aB
	}
	f = cH
	g = 18
	h = w
	e = d
	i = b
	j = c
	goto a
az:
	fh = m.Env.PyObject_SetItem(m, b, cF, w)
	a = m.M
	cG = fh
	goto aA
aB:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		cK = 0
		f = cK
		g = 21
		h = cK
		e = d
		i = b
		j = c
		goto a
	}
	cL = 0
	cM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[152])))
	fj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[139])))
	fk = m.Env.PyDict_SetItem(m, r, fi, fj)
	a = m.M
	if !(cL <= fk) {
		f = cL
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	a5 = 0
	cN = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[147])))
	fm = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[153])))
	fn = m.Env.PyDict_SetItem(m, r, fl, fm)
	a = m.M
	if !(a5 <= fn) {
		f = a5
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	V = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[143])))
	fq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[114])))
	fr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	x = Fn9887(m, V+782976, fo, fp, fq, fr)
	a = m.M
	if x == 0 {
		f = a5
		g = 21
		h = r
		e = d
		i = b
		j = c
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = r
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
	if W == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = m.G9
	fv = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[156])))
	if ft != fu {
		goto aC
	}
	fw = m.Env.PyDict_SetItem(m, b, cO, x)
	a = m.M
	cP = fw
aD:
	cQ = 0
	if cQ <= cP {
		goto aE
	}
	f = x
	g = 21
	h = cQ
	e = d
	i = b
	j = c
	goto a
aC:
	fx = m.Env.PyObject_SetItem(m, b, cO, x)
	a = m.M
	cP = fx
	goto aD
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		cT = 0
		f = cT
		g = 30
		h = cT
		e = d
		i = b
		j = c
		goto a
	}
	a6 = 0
	cU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[147])))
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[139])))
	fA = m.Env.PyDict_SetItem(m, y, fy, fz)
	a = m.M
	if !(a6 <= fA) {
		f = y
		g = 30
		h = a6
		e = d
		i = b
		j = c
		goto a
	}
	X = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157])))
	fC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[143])))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[158])))
	z = Fn9887(m, X+782992, fB, fC, fD, fE)
	a = m.M
	if z == 0 {
		f = y
		g = 30
		h = a6
		e = d
		i = b
		j = c
		goto a
	}
	fF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	if Y == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fH = m.G9
	fI = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[159])))
	if fG != fH {
		goto aF
	}
	fJ = m.Env.PyDict_SetItem(m, b, cV, z)
	a = m.M
	cW = fJ
aG:
	cX = 0
	if cX <= cW {
		goto aH
	}
	f = cX
	g = 30
	h = z
	e = d
	i = b
	j = c
	goto a
aF:
	fK = m.Env.PyObject_SetItem(m, b, cV, z)
	a = m.M
	cW = fK
	goto aG
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c0 = 0
		f = c0
		g = 34
		h = c0
		e = d
		i = b
		j = c
		goto a
	}
	c1 = 0
	c2 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[160])))
	fM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[153])))
	fN = m.Env.PyDict_SetItem(m, s, fL, fM)
	a = m.M
	if !(c1 <= fN) {
		f = c1
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	a7 = 0
	c3 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[147])))
	fP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[148])))
	fQ = m.Env.PyDict_SetItem(m, s, fO, fP)
	a = m.M
	if !(a7 <= fQ) {
		f = a7
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	Z = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[161])))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[143])))
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162])))
	A = Fn9887(m, Z+783008, fR, fS, fT, fU)
	a = m.M
	if A == 0 {
		f = a7
		g = 34
		h = s
		e = d
		i = b
		j = c
		goto a
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[163])))
	if fW != fX {
		goto aI
	}
	fZ = m.Env.PyDict_SetItem(m, b, c4, A)
	a = m.M
	c5 = fZ
aJ:
	c6 = 0
	if c6 <= c5 {
		goto aK
	}
	f = A
	g = 34
	h = c6
	e = d
	i = b
	j = c
	goto a
aI:
	f0 = m.Env.PyObject_SetItem(m, b, c4, A)
	a = m.M
	c5 = f0
	goto aJ
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[142])))
	D = Fn9888(m, d, f2, c, b)
	a = m.M
	if D == 0 {
		c9 = 0
		f = c9
		g = au
		h = c9
		e = d
		i = b
		j = c
		goto a
	}
	f3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	da = 0
	db = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[114])))
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[142])))
	f6 = m.Env.PyDict_SetItem(m, f4, f5, D)
	a = m.M
	if f6 < da {
		f = D
		g = au
		h = da
		e = d
		i = b
		j = c
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = f8
	O = Fn9889(m, k+48, 1)
	a = m.M
	if O == 0 {
		l = 1
		n = 43
		goto b
	}
	dk = 0
	dl = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[114])))
	ga = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[164])))
	gb = m.Env.PyDict_SetItem(m, f9, ga, O)
	a = m.M
	if !(dk <= gb) {
		af = 43
		ag = dk
		ah = 0
		ai = O
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dn
	if dn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto d
	}
	do = 0
	dp = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[114])))
	gd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[165])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, P)
	a = m.M
	if !(do <= ge) {
		af = 1
		ag = do
		ah = 0
		ai = P
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dr
	if dr != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
V:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto c
	}
	gn = m.G1
	gp = m.G3
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetString(m, gq, gn+6142)
	a = m.M
	goto c
X:
	dR = 0
	goto Y
}
func Fn10340(m *base.Module, l0 int32) int32 {
	a := m.M
	var dG, c, dH, a2, dI, dJ, dK, a3, a4, ak, ax, a5, a6, a7, a8, a9 int32
	var ba, ay, dL, dM, dN, dO, az, bb, aA, bc, dP, bd, aB, dQ, be, dR int32
	var bf, bg, bh, bi, bj, bk, bl, aC, k, O, bm, bn, aD, dS, dT, I int32
	var al, w, dU, dV, bo, bp, dW, bq, br, aE, P, dX, dY, aF, am, aG int32
	var aH, an, ao, aI, ap, aJ, aK, dZ, d0, bs, bt, aq, d1, ar, bu, bv int32
	var d2, bw, bx, d3, J, by, d4, bz, bA, d5, bB, d6, bC, d7, bD, d8 int32
	var bE, bF, bG, aL, d9, ea, eb, bH, ec, bI, Q, bJ, bK, bL, bM, ed int32
	var ee, bN, ef, eg, eh, ei, aM, ej, ek, el, em, aN, en, eo, bO, ep int32
	var eq, er, bP, bQ, es, et, bR, eu, x, ev, y, bS, ew, bT, K, bU int32
	var ex, ey, ez, bV, bW, bX, bY, bZ, eA, eB, z, b0, eC, b1, L, b2 int32
	var eD, eE, eF, b3, b4, b5, b6, aO, eG, eH, eI, b, A, j, b7, b8 int32
	var eJ, eK, eL, b9, ca, eM, eN, eO, cb, cc, eP, eQ, eR, aP, cd, eS int32
	var eT, eU, R, eV, eW, eX, eY, n, eZ, e0, aQ, ce, S, e1, e2, e3 int32
	var cf, e4, e5, cg, ch, ci, cj, as, u, ck, cl, e6, e7, e8, T, e9 int32
	var fa, fb, fc, B, fd, U, cm, fe, ff, C, cn, co, fg, fh, fi, cp int32
	var fj, fk, cq, cr, cs, ct, V, o, aR, cu, fl, fm, fn, W, fo, fp int32
	var fq, fr, D, fs, X, cv, ft, fu, E, cw, cx, fv, fw, fx, cy, fy int32
	var fz, cz, cA, cB, cC, at, v, cD, cE, fA, fB, fC, Y, fD, fE, fF int32
	var fG, F, fH, Z, cF, fI, fJ, G, cG, cH, fK, fL, fM, cI, fN, fO int32
	var cJ, cK, cL, cM, aa, l, cN, cO, fP, fQ, fR, aS, cP, fS, fT, fU int32
	var ab, fV, fW, fX, fY, p, fZ, ac, f0, f1, f2, cQ, f3, f4, cR, cS int32
	var cT, cU, au, q, aT, cV, f5, f6, f7, ad, f8, f9, ga, gb, r, gc int32
	var ae, gd, ge, gf, cW, gg, gh, cX, cY, cZ, c0, c1, c2, gi, gj, H int32
	var gk, c3, c4, gl, gm, gn, c5, c6, c7, c8, N, c9, da, gp, gq, gr int32
	var db, dc, dd, aU, aV, s, t, de, d, e, f, g, df, dg, dh, di int32
	var dj, af, ag, ah, av, ai, aj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, aW, aX, dv, dw, gs, gt, gu, aY, aZ, dx, dy, dz, dA, h int32
	var i, gv, dB, gw, gx, a0, dC, aw, gy, dD, dE, gz, gA, gB, gC, gD int32
	var gE, dF, a1 int32
	var gF int64
	_, _, _, _, _, _, _, _ = dP, eZ, fd, fs, fH, fZ, gc, gk
	dG = m.G0
	c = dG - 256
	m.G0 = c
	dH = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[166])))
	if a2 == 0 {
		goto R
	}
	if a2 != l0 {
		goto S
	}
	a1 = 0
r:
	m.G0 = c + 256
	return a1
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
T:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[166]))) = l0
	ak = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[167]))) = ak
	ax = 0
	if ak != 0 {
		goto U
	}
	h = ax
	i = 1
b:
	gv = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[166])))
	if dB == 0 {
		goto V
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[167])))
	if h^1|base.B2i32(gx == 0) != 0 {
		aw = dB
		goto W
	}
	a0 = m.G1
	Fn10351(m, a0+42212, i, a0+2776)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[166])))
	if dC == 0 {
		goto e
	}
	aw = dC
W:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[166]))) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
e:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[166])))
	if gE != 0 {
		goto X
	}
	dF = -1
Y:
	a1 = dF
	goto r
S:
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+91913)
	a = m.M
	a1 = -1
	goto r
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
Z:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[168]))) = a7
	if a7 == 0 {
		h = ax
		i = 1
		goto b
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[169]))) = a9
	if a9 == 0 {
		h = ax
		i = 1
		goto b
	}
	ba = 0
	ay = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[166])))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[168])))
	dN = m.Env.PyObject_SetAttrString(m, dL, ay+76223, dM)
	a = m.M
	if !(ba <= dN) {
		h = ba
		i = 1
		goto b
	}
	dO = m.G7
	az = *(*int32)(unsafe.Add(a, uint32(dO)))
	if az&-65536 == 51314688 {
		goto aa
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(az) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(az)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA + 42217
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA + 49329
	bc = c + 48
	dP = m.Env.PyOS_snprintf(m, bc, int32(200), aA+66380, c+bb)
	a = m.M
	bd = 1
	aB = 0
	dQ = m.Env.PyErr_WarnEx(m, aB, bc, bd)
	a = m.M
	if dQ < aB {
		h = aB
		i = bd
		goto b
	}
aa:
	be = 0
	dR = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[170]))) = bf
	if bf == 0 {
		h = be
		i = 1
		goto b
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+95378, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[171]))) = bi
	if bi == 0 {
		h = bg
		i = 1
		goto b
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyUnicode_FromStringAndSize(m, bk+95378, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[172]))) = bl
	if bl == 0 {
		h = bj
		i = 1
		goto b
	}
	aC = 0
	k = m.Env.PyBytes_FromStringAndSize(m, aC, int32(1114))
	a = m.M
	if k == aC {
		h = aC
		i = 1
		goto b
	}
	O = k + 16
	bm = 0
	bn = bm
	aD = bm
ab:
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+575808+aD))))
	I = bn
	al = dT | 65280
	w = aD + 1
ac:
	if al&1 == 0 {
		goto ad
	}
	dU = m.G1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+575808+w))))
	*(*uint8)(unsafe.Add(a, uint32(O+I))) = uint8(dV)
	bo = 1
	an = I + bo
	ao = w + bo
ae:
	if 1114 <= uint32(an) {
		goto af
	}
	if al&512 == 0 {
		bn = an
		aD = ao
		goto ab
	}
	I = an
	al = int32(uint32(al) >> 1)
	w = ao
	goto ac
af:
	if ao != 747 {
		goto ag
	}
	aI = 0
	ap = aI
	aJ = aI
	aK = aI
ah:
	dZ = m.G1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ+575568+ap))))
	bs = d0 & 511
	bt = 0
	aq = m.Env.PyUnicode_DecodeUTF8(m, O+aJ, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	if aq == bt {
		ar = aq
		goto s
	}
	if uint32(aK) < 10 {
		ar = aq
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = d1
s:
	if ar != 0 {
		goto ai
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	h = 0
	i = 1
	goto b
ad:
	bp = w + 2
	dW = m.G1
	bq = dW + 575808 + w
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aE = br & 255
	P = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br <= -1 {
		goto aj
	}
	aF = bp
	am = P
	aG = aE
t:
	aH = am + 3
	if aH == 0 {
		goto ak
	}
	base.MemoryCopy(m, O+I, O+(I-(aG+am))+-3, aH)
ak:
	an = aH + I
	ao = aF
	goto ae
aj:
	if !(base.I32_extend8_s(P) < 0) {
		aF = bp
		am = P & 31
		aG = P<<2&384 + aE
		goto t
	}
	dX = m.G1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+575808+w+2))))
	aF = w + 3
	am = dY
	aG = P<<7&16256 + aE
	goto t
u:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = dz
	i = dA
	goto b
ag:
	gs = m.G1
	gt = m.G6
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	m.Env.PyErr_SetString(m, gu, gs+64509)
	a = m.M
	aY = 1
	aZ = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		h = aZ
		i = aY
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		h = aZ
		i = aY
		goto b
	}
	dz = aZ
	dA = aY
	goto u
al:
	d3 = m.G1
	J = O + bw
	by = m.Env.PyBytes_FromStringAndSize(m, J, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[173]))) = by
	if by == 0 {
		goto f
	}
	d4 = m.G1
	bz = 12
	bA = m.Env.PyBytes_FromStringAndSize(m, J+bz, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[174]))) = bA
	if bA == 0 {
		goto f
	}
	d5 = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+24, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[175]))) = bB
	if bB == 0 {
		goto f
	}
	d6 = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+36, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[176]))) = bC
	if bC == 0 {
		goto f
	}
	d7 = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, J+75, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[177]))) = bD
	if bD == 0 {
		goto f
	}
	d8 = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, J+109, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[178]))) = bE
	if bE == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aL = 112
am:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9+926212+aL)))
	eb = m.Env.PyObject_Hash(m, ea)
	a = m.M
	if eb == -1 {
		goto g
	}
	bH = aL + 4
	if bH != 368 {
		aL = bH
		goto am
	}
	ec = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	bI = 1
	Q = m.Env.PyTuple_Pack(m, bI, c)
	a = m.M
	if Q == 0 {
		goto an
	}
	bJ = m.G1
	bK = Fn10341(m, 0, bJ+790400, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[179]))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		bN = bK
		goto ao
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[179])))
	bN = ee
ao:
	if bN != 0 {
		goto w
	}
an:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto w
	}
	h = bI
	i = 1
	goto b
ai:
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d2+926212+ap+112))) = ar
	bw = aJ + bs
	bx = aK + 1
	if bx != 58 {
		ap = ap + 4
		aJ = bw
		aK = bx
		goto ah
	}
	goto al
f:
	aW = 1
	aX = 0
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		h = aX
		i = aW
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw == 0 {
		dz = aX
		dA = aW
		goto u
	}
	h = aX
	i = aW
	goto b
w:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg != 0 {
		goto c
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[180])))
	if ei == 0 {
		goto aq
	}
	aM = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[166])))
	ek = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[181])))
	el = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[182])))
	em = m.Env.PyObject_SetAttr(m, ej, ek, el)
	a = m.M
	if em < 0 {
		goto c
	}
aq:
	aN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aN == 0 {
		goto c
	}
	en = m.G1
	eo = m.Env.PyDict_GetItemString(m, aN, en+42217)
	a = m.M
	if eo != 0 {
		goto ar
	}
	bO = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[166])))
	eq = m.Env.PyDict_SetItemString(m, aN, bO+42217, ep)
	a = m.M
	if eq < 0 {
		goto c
	}
ar:
	er = Fn10342(m)
	a = m.M
	if er < 0 {
		goto c
	}
	bP = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gF
	bQ = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[184]))) = bQ
	if bQ == 0 {
		goto c
	}
	es = Fn10343(m)
	a = m.M
	if es < 0 {
		goto c
	}
	et = Fn10344(m)
	a = m.M
	if et < 0 {
		goto c
	}
	bR = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eu
	x = 1
	ev = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[186])))
	y = Fn10345(m, ev, c+48)
	a = m.M
	if y != 0 {
		goto as
	}
	h = x
	i = 5
	goto b
c:
	du = 1
	h = du
	i = du
	goto b
as:
	bS = 5
	ew = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[185])))
	K = Fn10346(m, y, bT)
	a = m.M
	if K == 0 {
		s = bS
		t = y
		goto d
	}
	bU = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[167])))
	ez = m.Env.PyDict_SetItem(m, ey, bT, K)
	a = m.M
	if ez < bU {
		d = K
		e = bS
		f = bU
		g = y
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	bZ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[188])))
	z = Fn10345(m, eB, c+48)
	a = m.M
	if z != 0 {
		goto at
	}
	h = x
	i = 6
	goto b
z:
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto A
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	if af == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	if ah == 0 {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	if ai == 0 {
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dq {
		goto j
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dr
	if dr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	if aj == 0 {
		h = x
		i = ag
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		h = x
		i = ag
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		h = x
		i = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	h = x
	i = ag
	goto b
B:
	af = df
	ag = dg
	ah = dh
	av = di
	ai = dj
	aj = 0
	goto z
a:
	df = d
	dg = e
	dh = f
	di = g
	dj = 0
	goto B
d:
	de = 0
	d = de
	e = s
	f = de
	g = t
	goto a
at:
	b0 = 6
	eC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[187])))
	L = Fn10346(m, z, b1)
	a = m.M
	if L == 0 {
		s = b0
		t = z
		goto d
	}
	b2 = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[167])))
	eF = m.Env.PyDict_SetItem(m, eE, b1, L)
	a = m.M
	if eF < b2 {
		d = L
		e = b0
		f = b2
		g = z
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto C
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto D
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	aO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[189])))
	eH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[190])))
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[191])))
	b = Fn10347(m, eG, eH, eI)
	a = m.M
	if b == 0 {
		h = x
		i = 9
		goto b
	}
	A = 20
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		s = A
		t = b
		goto d
	}
	b7 = 0
	b8 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[192])))
	eK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[193])))
	eL = m.Env.PyDict_SetItem(m, j, eJ, eK)
	a = m.M
	if eL < b7 {
		d = j
		e = A
		f = b7
		g = b
		goto a
	}
	b9 = 0
	ca = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[194])))
	eN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[187])))
	eO = m.Env.PyDict_SetItem(m, j, eM, eN)
	a = m.M
	if eO < b9 {
		d = j
		e = A
		f = b9
		g = b
		goto a
	}
	cb = 0
	cc = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[195])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[196])))
	eR = m.Env.PyDict_SetItem(m, j, eP, eQ)
	a = m.M
	if eR < cb {
		d = j
		e = A
		f = cb
		g = b
		goto a
	}
	aP = 0
	cd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[197])))
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[198])))
	eU = m.Env.PyDict_SetItem(m, j, eS, eT)
	a = m.M
	if eU < aP {
		d = j
		e = A
		f = aP
		g = b
		goto a
	}
	R = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	eW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[190])))
	eX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	eY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	n = Fn10348(m, R+790304, eV, eW, eX, eY)
	a = m.M
	if n == 0 {
		d = j
		e = A
		f = aP
		g = b
		goto a
	}
	eZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	e0 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = aQ
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ce {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ce + 1
au:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = j
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	if S == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = m.G9
	e3 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[201])))
	if e1 != e2 {
		goto av
	}
	e4 = m.Env.PyDict_SetItem(m, b, cf, n)
	a = m.M
	cg = e4
aw:
	ch = 0
	if ch <= cg {
		goto ax
	}
	d = ch
	e = A
	f = n
	g = b
	goto a
av:
	e5 = m.Env.PyObject_SetItem(m, b, cf, n)
	a = m.M
	cg = e5
	goto aw
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	as = 30
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		s = as
		t = b
		goto d
	}
	ck = 0
	cl = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[197])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[202])))
	e8 = m.Env.PyDict_SetItem(m, u, e6, e7)
	a = m.M
	if e8 < ck {
		goto F
	}
	T = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[203])))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[167])))
	fc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	B = Fn10348(m, T+790320, e9, fa, fb, fc)
	a = m.M
	if B == 0 {
		goto F
	}
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = u
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	if U == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cm
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	C = Fn10349(m, ff, c+52, -2147483647)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if C == 0 {
		aU = cm
		aV = as
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fh = m.G9
	fi = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[192])))
	if fg != fh {
		goto ay
	}
	fj = m.Env.PyDict_SetItem(m, b, cp, C)
	a = m.M
	cq = fj
az:
	cr = 0
	if cq < cr {
		d = cr
		e = as
		f = C
		g = b
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	V = 34
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		s = V
		t = b
		goto d
	}
	aR = 0
	cu = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[197])))
	fm = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[187])))
	fn = m.Env.PyDict_SetItem(m, o, fl, fm)
	a = m.M
	if fn < aR {
		d = o
		e = V
		f = aR
		g = b
		goto a
	}
	W = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[206])))
	fp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[190])))
	fq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167])))
	fr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[207])))
	D = Fn10348(m, W+790336, fo, fp, fq, fr)
	a = m.M
	if D == 0 {
		d = o
		e = V
		f = aR
		g = b
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = o
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	if X == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cv
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	E = Fn10349(m, fu, c+52, -2147483647)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	if E == 0 {
		aU = cv
		aV = V
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fw = m.G9
	fx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[194])))
	if fv != fw {
		goto aA
	}
	fy = m.Env.PyDict_SetItem(m, b, cy, E)
	a = m.M
	cz = fy
aB:
	cA = 0
	if cz < cA {
		d = cA
		e = V
		f = E
		g = b
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto J
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	at = 38
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		s = at
		t = b
		goto d
	}
	cD = 0
	cE = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[197])))
	fB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[196])))
	fC = m.Env.PyDict_SetItem(m, v, fA, fB)
	a = m.M
	if fC < cD {
		goto K
	}
	Y = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[208])))
	fE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[190])))
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[167])))
	fG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[209])))
	F = Fn10348(m, Y+790352, fD, fE, fF, fG)
	a = m.M
	if F == 0 {
		goto K
	}
	fH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	if Z == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cF
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	G = Fn10349(m, fJ, c+52, -2147483647)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto L
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if G == 0 {
		aU = cF
		aV = at
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fL = m.G9
	fM = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[195])))
	if fK != fL {
		goto aC
	}
	fN = m.Env.PyDict_SetItem(m, b, cI, G)
	a = m.M
	cJ = fN
aD:
	cK = 0
	if cJ < cK {
		d = cK
		e = at
		f = G
		g = b
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	aa = 42
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		s = aa
		t = b
		goto d
	}
	cN = 0
	cO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[210])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[211])))
	fR = m.Env.PyDict_SetItem(m, l, fP, fQ)
	a = m.M
	if fR < cN {
		d = cN
		e = aa
		f = l
		g = b
		goto a
	}
	aS = 0
	cP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[197])))
	fT = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[212])))
	fU = m.Env.PyDict_SetItem(m, l, fS, fT)
	a = m.M
	if fU < aS {
		d = aS
		e = aa
		f = l
		g = b
		goto a
	}
	ab = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[213])))
	fW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[190])))
	fX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[167])))
	fY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[214])))
	p = Fn10348(m, ab+790368, fV, fW, fX, fY)
	a = m.M
	if p == 0 {
		d = aS
		e = aa
		f = l
		g = b
		goto a
	}
	fZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = l
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	if ac == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = m.G9
	f2 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[215])))
	if f0 != f1 {
		goto aE
	}
	f3 = m.Env.PyDict_SetItem(m, b, cQ, p)
	a = m.M
	cR = f3
aF:
	cS = 0
	if cS <= cR {
		goto aG
	}
	d = p
	e = aa
	f = cS
	g = b
	goto a
F:
	df = ck
	dg = as
	dh = 0
	di = b
	dj = u
	goto B
m:
	d = aU
	e = aV
	f = 0
	g = b
	goto a
ay:
	fk = m.Env.PyObject_SetItem(m, b, cp, C)
	a = m.M
	cq = fk
	goto az
aA:
	fz = m.Env.PyObject_SetItem(m, b, cy, E)
	a = m.M
	cz = fz
	goto aB
K:
	dd = 0
	af = cD
	ag = at
	ah = dd
	av = b
	ai = dd
	aj = v
	goto z
aC:
	fO = m.Env.PyObject_SetItem(m, b, cI, G)
	a = m.M
	cJ = fO
	goto aD
aE:
	f4 = m.Env.PyObject_SetItem(m, b, cQ, p)
	a = m.M
	cR = f4
	goto aF
aG:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	au = 50
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		s = au
		t = b
		goto d
	}
	aT = 0
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[197])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[216])))
	f7 = m.Env.PyDict_SetItem(m, q, f5, f6)
	a = m.M
	if f7 < aT {
		d = q
		e = au
		f = aT
		g = b
		goto a
	}
	ad = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[217])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[190])))
	ga = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[167])))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[218])))
	r = Fn10348(m, ad+790384, f8, f9, ga, gb)
	a = m.M
	if r == 0 {
		d = q
		e = au
		f = aT
		g = b
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	if ae == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = m.G9
	gf = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[219])))
	if gd != ge {
		goto aH
	}
	gg = m.Env.PyDict_SetItem(m, b, cW, r)
	a = m.M
	cX = gg
aI:
	cY = 0
	if cY <= cX {
		goto aJ
	}
	d = cY
	e = au
	f = r
	g = b
	goto a
aH:
	gh = m.Env.PyObject_SetItem(m, b, cW, r)
	a = m.M
	cX = gh
	goto aI
aJ:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	c1 = 9
	c2 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[189])))
	gj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[170])))
	H = Fn10350(m, gi, gj, b)
	a = m.M
	if H == 0 {
		s = c1
		t = b
		goto d
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c3 = 0
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[167])))
	gm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[189])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, H)
	a = m.M
	if gn < c3 {
		d = c3
		e = c1
		f = H
		g = b
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto P
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	if c8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Q:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto c
	}
	c9 = 0
	da = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[167])))
	gq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[220])))
	gr = m.Env.PyDict_SetItem(m, gp, gq, N)
	a = m.M
	if !(c9 <= gr) {
		d = c9
		e = 1
		f = 0
		g = N
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
V:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz != 0 {
		goto e
	}
	gA = m.G1
	gB = m.G3
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	m.Env.PyErr_SetString(m, gC, gA+42212)
	a = m.M
	goto e
X:
	dF = 0
	goto Y
}
func Fn10807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, r, dV, aZ, z, R, ae, a0, af, a1, ag, a2, ah, a3, ai int32
	var a4, aj, a5, ak, a6, al, a7, am, a8, dW, dX, an, a9, ao, ap, aq int32
	var ba, bb, ar, as, bc, dY, bd, be, dZ, d0, at, bf, au, bg, d1, bh int32
	var d2, d3, bi, d4, bj, d5, bk, S, d6, av, bl, d7, d8, bm, d9, ea int32
	var eb, ec, bn, ed, ee, ef, eg, bo, eh, ei, ej, ek, bp, el, em, en int32
	var eo, bq, ep, eq, er, es, br, et, eu, bs, aw, bt, ax, ev, bu, bv int32
	var ay, s, t, ew, ex, ey, ez, bw, c, az, bx, by, aA, bz, bA, bB int32
	var aB, bC, bD, bE, bF, aC, bG, bH, bI, bJ, bK, aD, bL, bM, bN, bO int32
	var bP, bQ, aE, bR, bS, bT, bU, bV, bW, bX, T, bY, aF, bZ, b0, b1 int32
	var b2, b3, b4, aG, b5, aH, b6, eA, b7, eB, b8, b9, aI, ca, eC, cb int32
	var eD, eE, eF, cc, eG, eH, eI, cd, eJ, eK, eL, ce, eM, eN, eO, cf int32
	var eP, eQ, eR, cg, eS, eT, U, ch, eU, aJ, eV, A, ci, B, eW, cj int32
	var ck, eX, eY, eZ, cl, e0, e1, e2, cm, j, e3, e4, aK, aL, cn, co int32
	var cp, cq, cr, u, C, cs, e, ct, cu, cv, cw, cx, e5, aM, e6, D int32
	var cy, cz, e7, e8, e9, cA, o, cB, cC, cD, V, cE, cF, fa, fb, d int32
	var cG, cH, fc, cI, fd, aN, fe, E, cJ, cK, ff, fg, fh, cL, cM, p int32
	var cN, cO, cP, cQ, fi, aO, fj, F, cR, cS, fk, fl, fm, cT, cU, fn int32
	var aP, fo, G, cV, cW, fp, fq, fr, cX, k, fs, ft, aQ, aR, cY, cZ int32
	var c0, c1, c2, n, c3, h, fu, q, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, i, fv, dh, fw, di, fx, fy, l, W, dj, fz int32
	var fA, aS, aT, dk, dl, dm, dn, H, v, do, dp, fB, fC, X, dq, dr int32
	var ds, dt, du, dv, dw, fD, aU, fE, I, dx, dy, fF, fG, fH, dz, dA int32
	var dB, Y, Z, aa, dC, dD, dE, dF, dG, w, x, dH, f, g, dI, aV int32
	var J, K, fI, L, N, aW, dJ, dK, dL, y, aX, ab, dM, dN, dO, O int32
	var ac, fJ, fK, fL, P, aY, ad, dP, dQ, dR, dS, dT int32
	var Q, fM, fN, fO, fP, fQ int64
	_, _, _ = eW, eZ, fL
	dU = m.G0
	b = dU - 160
	m.G0 = b
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	r = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	fM = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto s
	}
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < z {
		P = z
		goto f
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24961
	eW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	cj = B + 7248
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if l2 < 2 {
		goto an
	}
	ck = 9
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	eX = m.G10
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, B+94797, b)
	a = m.M
	P = 0
f:
	aY = P
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(b+112+aY)))
	if ad == 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dQ
	if dQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	dR = aY + 4
	if dR != 40 {
		aY = dR
		goto ap
	}
	dS = m.G1
	Fn10677(m, dS+44079, 475, dS+4210)
	a = m.M
	dT = 0
aq:
	m.G0 = b + 160
	return dT
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 44148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 24961
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, ac+94797, b+32)
	a = m.M
	P = z
	goto f
ar:
	O = s + 2
	goto d
as:
	O = s + 3
	goto d
b:
	aX = 0
at:
	ab = *(*int32)(unsafe.Add(a, uint32(b+112+aX)))
	if ab == 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	dO = aX + 4
	if dO != 40 {
		aX = dO
		goto at
	}
	dT = y
	goto aq
C:
	if 1073741823 < aW {
		goto D
	}
	dJ = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if N == 0 {
		y = L
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		y = L
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		y = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = L
	goto b
e:
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	L = J
	N = K
	aW = fI
	goto C
j:
	J = 0
	K = aV
	goto e
a:
	dI = m.G1
	Fn10677(m, dI+44079, g, dI+4210)
	a = m.M
	aV = f
	goto j
E:
	f = 0
	g = 490
	goto a
c:
	dH = m.G1
	Fn10677(m, dH+44079, w, dH+4210)
	a = m.M
	aV = x
	goto j
F:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	w = dE
	x = dF
	goto c
G:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		w = Y
		x = Z
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		w = Y
		x = Z
		goto c
	}
	dE = Y
	dF = Z
	dG = aa
	goto F
k:
	fv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[227])))
	fw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if di == 0 {
		goto au
	}
	fx = m.T0[di].(func(*base.Module, int32, int32) int32)(m, i, dh)
	a = m.M
	l = fx
av:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aw
	}
	if 1073741823 < W {
		goto H
	}
	dj = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	fz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fA = m.G21
	if fz == fA {
		goto ax
	}
	H = l
	v = 0
	do = b + 64 | 4
	dp = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	X = Fn10663(m, H, do, dp)
	a = m.M
	if v == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if X != 0 {
		goto az
	}
	f = d
	g = 494
	goto a
J:
	cU = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[229])))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[230])))
	fo = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, fn, aP, fo)
	a = m.M
	if G == 0 {
		goto aA
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		k = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cV + 1
	k = G
K:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ft = m.G21
	if fs == ft {
		goto aB
	}
	c2 = b + 68
	n = k
	c3 = -2147483648
	h = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	fu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[231])))
	if q == 0 {
		goto aD
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c4 + 1
aE:
	c5 = m.Env.PyObject_Vectorcall(m, n, c2, c3, q)
	a = m.M
	if h == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto M
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if c5 != 0 {
		J = c5
		K = d
		goto e
	}
	w = 501
	x = d
	goto c
n:
	cN = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if cN != -1 {
		goto aF
	}
	Y = 493
	Z = d
	aa = p
	goto G
o:
	cM = m.G1
	Fn10677(m, cM+44079, 489, cM+4210)
	a = m.M
	y = 0
	goto b
p:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = m.G21
	if e3 == e4 {
		goto aG
	}
	cr = b + 68
	u = 0
	C = j
	cs = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	e = Fn10663(m, C, cr, cs)
	a = m.M
	if u == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if e == 0 {
		goto o
	}
	cx = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[229])))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[230])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aM, e6)
	a = m.M
	if D == 0 {
		goto aI
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		o = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cy + 1
	o = D
O:
	cB = m.Env.PyObject_IsInstance(m, e, o)
	a = m.M
	if cB != -1 {
		goto aJ
	}
	Y = 490
	Z = 0
	aa = o
	goto G
aK:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aL
	}
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cl, e1)
	a = m.M
	if e2 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	cm = Fn10680(m, aJ)
	a = m.M
	if cm == 0 {
		goto o
	}
	j = cm
	goto p
g:
	ch = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[229])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[232])))
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aJ, eV)
	a = m.M
	if A == 0 {
		goto aK
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		j = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ci + 1
	j = A
	goto p
s:
	c = 1
	switch l2 + -2 {
	case 0:
		aF = 0
		bZ = c
		b0 = c
		b1 = c
		b2 = c
		b3 = c
		b4 = c
		goto P
	case 1:
		bS = c
		bT = c
		bU = c
		bV = c
		bW = c
		bX = c
		goto Q
	case 2:
		bM = c
		bN = c
		bO = c
		bP = c
		bQ = c
		goto R
	case 3:
		bH = c
		bI = c
		bJ = c
		bK = c
		goto S
	case 4:
		bD = c
		bE = c
		bF = c
		goto T
	case 5:
		bA = c
		bB = c
		goto U
	case 6:
		by = c
		goto V
	case 7:
		goto aM
	default:
		goto ak
	}
t:
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+87)))
	if dX&4 == 0 {
		goto aN
	}
	an = l2 << 2
	a9 = l1 + an
	ao = b + 64 + an
	ap = 0
aO:
	aq = ap << 2
	ba = *(*int32)(unsafe.Add(a, uint32(l3+16+aq)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bb == 0 {
		goto aP
	}
	ar = ao + 4
	as = b + 112 + an
	bc = bb
aQ:
	dY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dY == ba {
		goto aR
	}
	bd = 4
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	if be != 0 {
		ar = ar + bd
		as = as + bd
		bc = be
		goto aQ
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dZ = m.G1
	d0 = Fn10780(m, ba, b+64, ao, b+156, dZ+44148)
	a = m.M
	switch d0 + 1 {
	case 0:
		P = z
		goto f
	default:
	case 2:
		goto aS
	}
W:
	bh = ap + 1
	if bh != R {
		ap = bh
		goto aO
	}
aT:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi != 0 {
		S = bi
		goto aU
	}
	d4 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bj {
		goto aV
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bj + 1
aV:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	S = bk
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d6 != 0 {
		goto aW
	}
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bl + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d7 != 0 {
		goto aY
	}
	d8 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bm {
		goto aZ
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm + 1
aZ:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ea
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eb != 0 {
		goto a0
	}
	ec = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bn {
		goto a1
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bn + 1
a1:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ee
a0:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ef != 0 {
		goto a2
	}
	eg = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bo {
		goto a3
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bo + 1
a3:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
a2:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ej != 0 {
		goto a4
	}
	ek = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bp {
		goto a5
	}
	el = m.G12
	*(*int32)(unsafe.Add(a, uint32(el))) = bp + 1
a5:
	em = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = em
a4:
	en = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if en != 0 {
		goto a6
	}
	eo = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bq {
		goto a7
	}
	ep = m.G12
	*(*int32)(unsafe.Add(a, uint32(ep))) = bq + 1
a7:
	eq = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eq
a6:
	er = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if er != 0 {
		goto a8
	}
	es = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < br {
		goto a9
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = br + 1
a9:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eu
a8:
	if 1 < l2 {
		U = S
		goto g
	}
	bs = (2 - l2) & 3
	if bs == 0 {
		ay = l2
		goto ba
	}
	aw = l2
	bt = bs
	ax = b + 112 + l2<<2
bb:
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ev == 0 {
		O = aw
		goto d
	}
	bu = aw + 1
	bv = bt + -1
	if bv != 0 {
		aw = bu
		bt = bv
		ax = ax + 4
		goto bb
	}
	ay = bu
ba:
	if uint32(l2+1) < 3 {
		U = S
		goto g
	}
	s = ay
	t = b + 112 + ay<<2
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(t)))
	if ew == 0 {
		O = s
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ex != 0 {
		goto bd
	}
	O = s + 1
	goto d
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	goto t
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	goto u
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	goto v
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto w
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto x
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto A
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	goto B
aN:
	d2 = m.G1
	d3 = Fn10782(m, l3, b+64, b+112, l2, R, d2+44148, 1)
	a = m.M
	if d3 < 0 {
		P = z
		goto f
	}
	goto aT
aS:
	au = *(*int32)(unsafe.Add(a, uint32(a9+aq)))
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+d1<<2))) = au
	goto W
aR:
	at = *(*int32)(unsafe.Add(a, uint32(a9+aq)))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	goto W
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ey == 0 {
		goto ar
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if ez == 0 {
		goto as
	}
	bw = s + 4
	if bw != 2 {
		s = bw
		t = t + 16
		goto bc
	}
	U = S
	goto g
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	if aF != 0 {
		b9 = aF
		goto br
	}
	eA = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < b7 {
		goto bs
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = b7 + 1
bs:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = b8
br:
	if b1 == 0 {
		goto bt
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ca {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ca + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
bt:
	if b3 == 0 {
		goto bv
	}
	eC = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < cb {
		goto bw
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = cb + 1
bw:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eE
bv:
	if b2 == 0 {
		goto bx
	}
	eF = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < cc {
		goto by
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = cc + 1
by:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
bx:
	if bZ == 0 {
		goto bz
	}
	eI = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < cd {
		goto bA
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cd + 1
bA:
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eK
bz:
	if b0 == 0 {
		goto bB
	}
	eL = m.G12
	ce = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ce {
		goto bC
	}
	eM = m.G12
	*(*int32)(unsafe.Add(a, uint32(eM))) = ce + 1
bC:
	eN = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eN
bB:
	if b4 == 0 {
		goto bD
	}
	eO = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < cf {
		goto bE
	}
	eP = m.G12
	*(*int32)(unsafe.Add(a, uint32(eP))) = cf + 1
bE:
	eQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eQ
bD:
	eR = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < cg {
		goto bF
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = cg + 1
bF:
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eT
	U = b9
	goto g
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bY + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	aF = T
	bZ = bV
	b0 = bT
	b1 = bW
	b2 = bS
	b3 = bU
	b4 = bX
	goto P
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	bS = bP
	bT = bM
	bU = bQ
	bV = bO
	bW = 0
	bX = bN
	goto Q
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bL {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bL + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	bM = bI
	bN = bH
	bO = bJ
	bP = bK
	bQ = 0
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bH = bD
	bI = bE
	bJ = bF
	bK = 0
	goto S
U:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	bD = bA
	bE = bB
	bF = 0
	goto T
V:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	bA = by
	bB = 0
	goto U
aM:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bx {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	by = 0
	goto V
al:
	cj = B + 7675
	goto am
an:
	ck = 2
	goto ao
aG:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
bN:
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = co + 1
bO:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cr = b + 64
	u = aL
	C = aK
	cs = 2
	goto aH
aI:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bP
	}
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cz, e8)
	a = m.M
	if e9 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	cA = Fn10680(m, aM)
	a = m.M
	if cA == 0 {
		goto E
	}
	o = cA
	goto O
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if cB == 0 {
		goto bQ
	}
	if V <= 1073741823 {
		goto bR
	}
	y = e
	goto b
bQ:
	if 1073741823 < V {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
bS:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fb, b+64, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if d != 0 {
		goto bT
	}
	f = 0
	g = 492
	goto a
bR:
	cE = V + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	L = e
	N = 0
	aW = cE
	goto C
bT:
	fc = m.G5
	if d == fc {
		goto J
	}
	cI = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[229])))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[234])))
	fe = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aN, fe)
	a = m.M
	if E == 0 {
		goto bU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		p = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ + 1
	p = E
	goto n
bU:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto aa
	}
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cK, fg)
	a = m.M
	if fh != 0 {
		goto bV
	}
	f = d
	g = 493
	goto a
aa:
	cL = Fn10680(m, aN)
	a = m.M
	if cL != 0 {
		p = cL
		goto n
	}
	f = d
	g = 493
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	if cN != 0 {
		goto J
	}
	cQ = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[229])))
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[235])))
	fj = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aO, fj)
	a = m.M
	if F == 0 {
		goto bW
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		i = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cR + 1
	i = F
	goto k
bW:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ac
	}
	fk = m.G15
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cS, fl)
	a = m.M
	if fm != 0 {
		goto bX
	}
	f = d
	g = 494
	goto a
ac:
	cT = Fn10680(m, aO)
	a = m.M
	if cT != 0 {
		i = cT
		goto k
	}
	f = d
	g = 494
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aA:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ad
	}
	fp = m.G15
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cW, fq)
	a = m.M
	if fr != 0 {
		goto bY
	}
	f = d
	g = 501
	goto a
ad:
	cX = Fn10680(m, aP)
	a = m.M
	if cX != 0 {
		k = cX
		goto K
	}
	f = d
	g = 501
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aB:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cY + 1
bZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cZ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cZ + 1
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	c2 = b + 64
	n = aQ
	c3 = 1
	h = aR
	goto aC
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	if h == 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto r
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	dg = m.G1
	Fn10677(m, dg+44079, 501, dg+4210)
	a = m.M
	aV = d
	goto j
au:
	fy = m.Env.PyObject_GetAttr(m, i, dh)
	a = m.M
	l = fy
	goto av
aw:
	if W <= 1073741823 {
		goto b1
	}
	w = 494
	x = d
	goto c
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dk + 1
b2:
	dl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dl {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dl + 1
b3:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	H = aS
	v = aT
	do = b + 64
	dp = 4
	goto ay
az:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto ah
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	dw = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[229])))
	aU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[236])))
	fE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, fD, aU, fE)
	a = m.M
	if I == 0 {
		goto b4
	}
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		J = I
		K = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dx + 1
	J = I
	K = d
	goto e
b4:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto ai
	}
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, dy, fG)
	a = m.M
	if fH != 0 {
		goto b5
	}
	f = d
	g = 499
	goto a
ai:
	dz = Fn10680(m, aU)
	a = m.M
	if dz != 0 {
		J = dz
		K = d
		goto e
	}
	f = d
	g = 499
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
b1:
	dA = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	dB = 494
	if dA != 0 {
		w = dB
		x = d
		goto c
	}
	dE = dB
	dF = d
	dG = i
	goto F
}
func Fn11157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dL, b, a4, ac, a5, aw, a6, ax, a7, ay, a8, dM, dN, az, a9 int32
	var aA, ba, aB, bb, ad, dO, dP, dQ, dR, dS, bc, bd, aC, aD, dT, aE int32
	var aF, A, B, dU, dV, dW, dX, be, bf, H, t, c, dY, aG, dZ, I int32
	var bg, bh, d0, d1, d2, bi, k, d3, d4, aH, aI, bj, bk, bl, bm, bn int32
	var J, C, bo, h, bp, bq, br, bs, d5, d6, d7, d8, bt, bu, bv, bw int32
	var bx, by, d9, aJ, ea, K, bz, bA, eb, ec, ed, bB, bC, bD, u, bE int32
	var ee, aK, ef, L, bF, bG, eg, eh, ei, bH, v, bI, bJ, bK, bL, bM int32
	var bN, bO, ej, aL, ek, N, bP, bQ, el, em, en, bR, eo, bS, ep, bT int32
	var eq, er, w, bU, bV, bW, bX, es, aM, et, O, bY, bZ, eu, ev, ew int32
	var b0, P, b1, b2, i, ex, ey, b3, ez, b4, eA, eB, g, aN, b5, aO int32
	var eC, eD, f, b6, aP, b7, b8, b9, eE, eF, eG, ca, cb, cc, eH, ae int32
	var aQ, cd, s, Q, ce, cf, cg, ch, ci, eI, aR, eJ, R, cj, ck, eK int32
	var eL, eM, cl, l, eN, eO, aS, aT, cm, cn, co, cp, S, cq, D, cr int32
	var cs, ct, cu, cv, cw, cx, af, cy, cz, n, eP, cA, eQ, cB, eR, eS int32
	var o, cC, cD, eT, eU, aU, aV, cE, cF, cG, cH, E, T, cI, cJ, eV int32
	var eW, ag, cK, cL, cM, cN, cO, cP, cQ, p, eX, cR, eY, cS, eZ, e0 int32
	var q, cT, cU, e1, e2, aW, aX, cV, cW, cX, cY, U, F, cZ, c0, e3 int32
	var e4, ah, c1, c2, c3, c4, c5, c6, c7, ai, aj, ak, al, aY, aZ, a0 int32
	var c8, c9, x, y, z, da, db, V, W, X, Y, dc, dd, am, de, j int32
	var e5, df, e6, dg, e7, e8, r, an, dh, e9, fa, a1, a2, di, dj, dk int32
	var dl, G, Z, dm, dn, fb, fc, ao, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, d, dx, e, ap, dy, dz, aq, dA, dB, ar, dC, dD, aa, as, fd int32
	var fe, ff, at, dE, dF, au, dG, dH, av, dI, dJ, dK, ab int32
	var fg, fh int64
	_, _ = dQ, ff
	a3 = 0
	dL = m.G0
	b = dL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	if l3 == a3 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto e
	}
	if ac == 0 {
		goto y
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 65972
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 24961
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ad+94797, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	dK = m.G1
	Fn11033(m, dK+65936, 284, dK+2830)
	a = m.M
	ab = 0
g:
	m.G0 = b + 96
	return ab
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 65972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 24961
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+94797, b+32)
	a = m.M
	goto e
at:
	aa = B + 2
	goto c
au:
	aa = B + 3
	goto c
av:
	aa = l2 + aD
	goto c
h:
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[239])))
	aG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[240])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aG, dZ)
	a = m.M
	if I == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		k = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	k = I
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d4 = m.G21
	if d3 == d4 {
		goto ax
	}
	bn = b + 84
	J = k
	C = 0
	bo = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	h = Fn11022(m, J, bn, bo)
	a = m.M
	if C == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if h == 0 {
		goto o
	}
	d5 = m.G12
	if h == d5 {
		goto D
	}
	d6 = m.G11
	if h == d6 {
		goto D
	}
	d7 = m.G5
	if h != d7 {
		goto az
	}
D:
	d8 = m.G12
	bv = base.B2i32(h == d8)
aA:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if bv != 0 {
		goto aB
	}
	by = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[239])))
	aJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[241])))
	ea = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aJ, ea)
	a = m.M
	if K == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		j = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
	j = K
F:
	e5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[242])))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if dg == 0 {
		goto aD
	}
	e7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	r = e7
aE:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		goto aF
	}
	if 1073741823 < an {
		goto G
	}
	dh = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fa = m.G21
	if e9 == fa {
		goto aG
	}
	G = 0
	Z = r
	dm = b + 80 | 4
	dn = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc
	ao = Fn11022(m, Z, dm, dn)
	a = m.M
	if G == 0 {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ao != 0 {
		goto aI
	}
	d = 300
a:
	dx = m.G1
	Fn11033(m, dx+65936, d, dx+2830)
	a = m.M
I:
	e = 0
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		ab = e
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		ab = e
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		ab = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ab = e
	goto g
J:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aF = l2
		goto aJ
	}
	aC = b + 64 + l2<<2
	aD = 0
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dT == 0 {
		goto av
	}
	aE = aD + 1
	if bd^aE != 3 {
		aC = aC + 4
		aD = aE
		goto aK
	}
	aF = l2 + aE
aJ:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 64 + aF<<2
	B = aF
aL:
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU == 0 {
		aa = B
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dV != 0 {
		goto aM
	}
	aa = B + 1
	goto c
aq:
	dR = m.G1
	dS = Fn11118(m, l3, a5, b+80, b+64, l2, ac, dR+65972)
	a = m.M
	if dS < 0 {
		goto e
	}
	goto J
y:
	if l2 != 3 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto h
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dM = m.G1
	dN = Fn11118(m, l3, a5, b+80, b+64, l2, ac, dM+65972)
	a = m.M
	if dN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto J
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto z
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a6 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	goto A
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dW == 0 {
		goto at
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dX == 0 {
		goto au
	}
	be = B + 4
	if be != 3 {
		A = A + 16
		B = be
		goto aL
	}
	goto h
o:
	d = 299
	goto a
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aT
	}
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bh, d1)
	a = m.M
	if d2 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bi = Fn11036(m, aG)
	a = m.M
	if bi == 0 {
		goto o
	}
	k = bi
	goto B
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bn = b + 80
	J = aH
	C = aI
	bo = 3
	goto ay
i:
	de = m.G1
	Fn11033(m, de+65936, am, de+2830)
	a = m.M
	goto I
s:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		am = Y
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		am = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	am = Y
	goto i
j:
	if V == 0 {
		am = W
		goto i
	}
	X = V
	Y = W
	goto s
d:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		V = x
		W = z
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		V = x
		W = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	V = x
	W = z
	goto j
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	if aZ == 0 {
		V = aY
		W = a0
		goto j
	}
	x = aY
	y = aZ
	z = a0
	goto d
k:
	al = ai
	aY = 0
	aZ = aj
	a0 = ak
	goto L
az:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bt <= bu {
		bv = bu
		goto aA
	}
	ai = h
	aj = bt
	ak = 299
	goto k
aB:
	bC = 303
	bD = m.Env.PyObject_Size(m, c)
	a = m.M
	if bD == -1 {
		d = bC
		goto a
	}
	u = m.Env.PyLong_FromSsize_t(m, bD)
	a = m.M
	if u == 0 {
		d = bC
		goto a
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[239])))
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[244])))
	ef = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aK, ef)
	a = m.M
	if L == 0 {
		goto aW
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		v = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	v = L
N:
	bI = 0
	bJ = Fn11158(m, u, v)
	a = m.M
	if bI <= bJ {
		goto aX
	}
	al = u
	aY = v
	aZ = bI
	a0 = 303
	goto L
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto O
	}
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bA, ec)
	a = m.M
	if ed != 0 {
		goto aY
	}
	d = 300
	goto a
O:
	bB = Fn11036(m, aJ)
	a = m.M
	if bB != 0 {
		j = bB
		goto F
	}
	d = 300
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
P:
	ai = u
	aj = 0
	ak = 303
	goto k
aW:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aZ
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bH = Fn11036(m, aK)
	a = m.M
	if bH == 0 {
		goto P
	}
	v = bH
	goto N
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if bJ == 0 {
		goto a0
	}
	bO = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[239])))
	aL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[241])))
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aL, ek)
	a = m.M
	if N == 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		p = N
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
	p = N
S:
	eX = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[242])))
	eY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cS == 0 {
		goto a2
	}
	eZ = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, p, cR)
	a = m.M
	q = eZ
a3:
	if q != 0 {
		goto a4
	}
	x = 0
	y = p
	z = 304
	goto d
a0:
	eo = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[245])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bT == 0 {
		goto a5
	}
	eq = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	w = eq
a6:
	if w != 0 {
		goto a7
	}
	d = 307
	goto a
a1:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto T
	}
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en != 0 {
		goto a8
	}
	d = 304
	goto a
T:
	bR = Fn11036(m, aL)
	a = m.M
	if bR != 0 {
		p = bR
		goto S
	}
	d = 304
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a5:
	er = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	w = er
	goto a6
a7:
	bU = m.Env.PySequence_Contains(m, w, t)
	a = m.M
	if !(0 <= bU) {
		X = w
		Y = 307
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if bU != 1 {
		goto a9
	}
	bX = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[239])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[241])))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, aM, et)
	a = m.M
	if O == 0 {
		goto ba
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	n = O
V:
	eP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[242])))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cB == 0 {
		goto bb
	}
	eR = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = eR
bc:
	if o != 0 {
		goto bd
	}
	ai = n
	aj = 0
	ak = 308
	goto k
a9:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto be
	}
	d = 310
	goto a
ba:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto W
	}
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto bf
	}
	d = 308
	goto a
W:
	b0 = Fn11036(m, aM)
	a = m.M
	if b0 != 0 {
		n = b0
		goto V
	}
	d = 308
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = t
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b2 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = H
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i == 0 {
		X = P
		Y = 310
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = P
	ey = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[245])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b4 == 0 {
		goto bi
	}
	eA = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	g = eA
bj:
	aN = 310
	if g != 0 {
		goto bk
	}
	x = 0
	y = i
	z = aN
	goto d
bi:
	eB = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	g = eB
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b5 + 1
bl:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	f = m.Env.PyObject_VectorcallMethod(m, eD, b+80, int32(-2147483647), aO)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto t
	}
	aP = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		b8 = aP
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7
bm:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		x = aO
		y = i
		z = aN
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G30
	if eE != eF {
		goto X
	}
	eG = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if eG == 0 {
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca <= 1073741823 {
		goto bn
	}
	s = f
u:
	Q = m.Env.PyNumber_Add(m, i, s)
	a = m.M
	if Q != 0 {
		goto bo
	}
	ai = s
	aj = i
	ak = 310
	goto k
Y:
	if 1073741823 < aQ {
		s = ae
		goto u
	}
	cd = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		s = ae
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = ae
	goto u
X:
	cc = m.Env.PySequence_List(m, f)
	a = m.M
	if cc != 0 {
		goto bp
	}
	x = f
	y = i
	z = aN
	goto d
bn:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	ae = f
	aQ = cb
	goto Y
bp:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cc
	aQ = eH
	goto Y
bo:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ci = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[239])))
	aR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[247])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aR, eJ)
	a = m.M
	if R == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		l = R
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	l = R
ab:
	eN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eO = m.G21
	if eN == eO {
		goto br
	}
	S = l
	cq = b + 84
	D = 0
	cr = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	cs = Fn11022(m, S, cq, cr)
	a = m.M
	if D == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if cs != 0 {
		af = cs
		goto bt
	}
ad:
	cx = m.G1
	Fn11033(m, cx+65936, 311, cx+2830)
	a = m.M
	af = 0
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		e = af
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		e = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = af
	goto b
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bu
	}
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, ck, eL)
	a = m.M
	if eM == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cl = Fn11036(m, aR)
	a = m.M
	if cl == 0 {
		goto ad
	}
	l = cl
	goto ab
br:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cm + 1
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bw:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	S = aS
	cq = b + 80
	D = aT
	cr = 2
	goto bs
bb:
	eS = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = eS
	goto bc
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G21
	if eT == eU {
		goto bx
	}
	E = 0
	T = o
	cI = b + 84
	cJ = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	ag = Fn11022(m, T, cI, cJ)
	a = m.M
	if E == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if ag != 0 {
		goto bz
	}
	d = 308
	goto a
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cE {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cE + 1
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
bB:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	E = aV
	T = aU
	cI = b + 80
	cJ = 3
	goto by
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
	e = c
	goto b
a2:
	e0 = m.Env.PyObject_GetAttr(m, p, cR)
	a = m.M
	q = e0
	goto a3
a4:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e2 = m.G21
	if e1 == e2 {
		goto bC
	}
	U = q
	F = 0
	cZ = b + 84
	c0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	ah = Fn11022(m, U, cZ, c0)
	a = m.M
	if F == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	if ah != 0 {
		goto bE
	}
	d = 304
	goto a
bC:
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cV + 1
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cW + 1
bG:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	U = aW
	F = aX
	cZ = b + 80
	c0 = 2
	goto bD
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
	e = c
	goto b
aD:
	e8 = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	r = e8
	goto aE
aF:
	if 1073741823 < an {
		goto an
	}
	dv = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dw = m.G1
	Fn11033(m, dw+65936, 300, dw+2830)
	a = m.M
	goto I
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < di {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = di + 1
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	G = a2
	Z = a1
	dm = b + 80
	dn = 4
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	e = c
	goto b
}
