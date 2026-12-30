//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p61"
	"unsafe"
)

func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, ek, b, el, aS, aT, bs, em, en, F, ax, eo, ep, eq, ay, bt int32
	var az, bu, er, aU, es, ad, bv, aA, et, eu, ev, bw, bx, by, ew, ex int32
	var ey, bz, v, ez, eA, aV, aW, bA, bB, bC, bD, P, ae, bE, bF, bG int32
	var s, bH, bI, bJ, bK, bL, eB, aX, eC, af, bM, bN, eD, eE, eF, bO int32
	var G, bP, aY, bQ, bR, bS, bT, eG, aZ, eH, ag, bU, bV, eI, eJ, eK int32
	var bW, H, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aB, c, b7, eL int32
	var a0, eM, ah, b8, b9, eN, eO, eP, ca, w, eQ, eR, a1, a2, cb, cc int32
	var cd, ce, Q, ai, cf, cg, ch, g, ci, cj, ck, cl, cm, eS, eT, cn int32
	var co, cp, cq, cr, aC, cs, eU, ct, eV, a3, aD, aE, aF, cu, aG, d int32
	var aj, a4, f, x, eW, eX, cv, eY, a5, cw, a6, cx, cy, a7, a8, cz int32
	var cA, eZ, e0, e1, cB, cC, cD, cE, cF, cG, cH, cI, h, aH, cJ, cK int32
	var e2, e3, cL, e4, a9, e5, ak, cM, cN, e6, e7, e8, cO, y, e9, fa int32
	var ba, bb, cP, cQ, cR, cS, R, al, cT, cU, cV, S, cW, cX, cY, cZ int32
	var aI, c0, fb, bc, fc, am, c1, c2, fd, fe, ff, c3, T, c4, c5, c6 int32
	var c7, c8, fg, bd, fh, an, c9, da, fi, fj, fk, db, z, fl, fm, be int32
	var bf, dc, dd, de, df, dg, U, ao, dh, di, V, dj, dk, dl, dm, dn int32
	var bg, aJ, do, dp, dq, dr, e, ds, fn, bh, fo, ap, dt, du, fp, fq int32
	var fr, dv, t, dw, fs, bi, ft, aq, dx, dy, fu, fv, fw, dz, W, fx int32
	var fy, bj, bk, dA, dB, dC, dD, dE, ar, X, dF, dG, u, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, fz, fA, fB, fC, dP, dQ, dR, dS, dT, aK, dU int32
	var dV, dW, aL, dX, fD, fE, dY, bl, bm, dZ, d0, aM, aN, aO, d1, Y int32
	var Z, I, aa, ab, ac, d2, d3, bn, l, n, o, p, q, r, d4, d5 int32
	var J, K, L, N, O, d6, d7, d8, d9, ea, i, j, k, eb, as, at int32
	var au, ec, ed, bo, fF, aP, bp, aQ, bq, ee, B, C, D, ef, eg, E int32
	var A, aR, eh, ei, ej, av, aw int32
	var fG int64
	_, _ = eq, ev
	br = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	el = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == br {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto c
	}
	if aS == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 19047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 95378
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aA+94797, b)
	a = m.M
c:
	ej = m.G1
	Fn1806(m, ej+19020, 1107, ej+2056)
	a = m.M
	av = 0
	aw = b
g:
	m.G0 = aw + 80
	return av
d:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if aR == 0 {
		av = E
		aw = A
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		av = E
		aw = A
		goto g
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		av = E
		aw = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	av = E
	aw = A
	goto g
e:
	if B == 0 {
		E = C
		A = D
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		E = C
		A = D
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		E = C
		A = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = C
	A = D
	goto d
C:
	if 1073741823 < bp {
		B = aP
		C = aQ
		D = b
		goto e
	}
	ee = bp + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee
	if ee != 0 {
		B = aP
		C = aQ
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	B = aP
	C = aQ
	D = b
	goto e
D:
	fF = *(*int32)(unsafe.Add(a, uint32(bo)))
	aP = ec
	bp = fF
	aQ = ed
	bq = bo
	goto C
h:
	if au == 0 {
		B = as
		C = at
		D = b
		goto e
	}
	ec = as
	ed = at
	bo = au
	goto D
a:
	eb = m.G1
	Fn1806(m, eb+19020, k, eb+2056)
	a = m.M
	as = i
	at = 0
	au = j
	goto h
m:
	ea = 0
	i = ea
	j = ea
	k = 1108
	goto a
n:
	ez = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eA = m.G21
	if ez == eA {
		goto ax
	}
	P = 0
	ae = v
	bE = b + 68
	bF = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	bG = 0
	s = Fn1802(m, ae, bE, bF, bG)
	a = m.M
	if P == bG {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if s == 0 {
		goto m
	}
	bL = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	aX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[2])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if af == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bM {
		G = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bM + 1
	G = af
F:
	bP = 0
	aY = 1108
	bQ = Fn2159(m, s, G)
	a = m.M
	if bQ < bP {
		aM = G
		aN = bP
		aO = aY
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if bQ == 0 {
		goto aA
	}
	bT = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3])))
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aZ, eH)
	a = m.M
	if ag == 0 {
		goto aB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		H = ag
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
	H = ag
H:
	bX = 0
	bY = Fn2159(m, s, H)
	a = m.M
	if bY < bX {
		aM = H
		aN = bX
		aO = aY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if bY == 0 {
		goto j
	}
	b3 = 0
	b4 = m.Env.PyList_New(m, b3)
	a = m.M
	if b4 != 0 {
		E = b4
		A = b
		goto d
	}
	i = b3
	j = 0
	k = 1109
	goto a
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aD
	}
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, by, ex)
	a = m.M
	if ey == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bz = Fn1813(m, aU)
	a = m.M
	if bz == 0 {
		goto m
	}
	v = bz
	goto n
aE:
	if F == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
p:
	bu = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	aU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	es = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, er, aU, es)
	a = m.M
	if ad == 0 {
		goto aC
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		v = ad
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 1
	v = ad
	goto n
A:
	if l2 != 1 {
		goto aw
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = ay
	goto p
B:
	em = m.G1
	en = Fn2072(m, l3, l1+l2<<2, b+64, b+60, l2, aS, em+19047)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en < 0 {
		goto aE
	}
	if l2 != 0 {
		az = F
		goto p
	}
	if F != 0 {
		az = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 19047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 95378
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ax+94797, b+32)
	a = m.M
	goto c
av:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto B
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bB + 1
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	P = aW
	ae = aV
	bE = b + 64
	bF = 2
	goto ay
k:
	if K == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if O == 0 {
		i = J
		j = L
		k = N
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d8 {
		i = J
		j = L
		k = N
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d9
	if d9 != 0 {
		i = J
		j = L
		k = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = J
	j = L
	k = N
	goto a
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		J = l
		K = n
		L = p
		N = q
		O = r
		goto k
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		J = l
		K = n
		L = p
		N = q
		O = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = l
	K = n
	L = p
	N = q
	O = r
	goto k
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bn = 0
	if aa == bn {
		J = Y
		K = Z
		L = ab
		N = ac
		O = bn
		goto k
	}
	l = Y
	n = Z
	o = aa
	p = ab
	q = ac
	r = bn
	goto b
i:
	d1 = 0
	Y = d1
	Z = aM
	I = s
	aa = aN
	ab = d1
	ac = aO
	goto f
M:
	d0 = 0
	aM = d0
	aN = d0
	aO = 1108
	goto i
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aJ
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bN, eE)
	a = m.M
	if eF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bO = Fn1813(m, aX)
	a = m.M
	if bO == 0 {
		goto M
	}
	G = bO
	goto F
N:
	dZ = 0
	aM = dZ
	aN = dZ
	aO = aY
	goto i
j:
	aB = 0
	c = m.Env.PyList_New(m, aB)
	a = m.M
	if c != 0 {
		goto aK
	}
	i = aB
	j = 0
	k = 1110
	goto a
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto j
aB:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aL
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, bV, eJ)
	a = m.M
	if eK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bW = Fn1813(m, aZ)
	a = m.M
	if bW == 0 {
		goto N
	}
	H = bW
	goto H
aK:
	b7 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[5])))
	eM = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eL, a0, eM)
	a = m.M
	if ah == 0 {
		goto aM
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		w = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b8 + 1
	w = ah
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eR = m.G21
	if eQ == eR {
		goto aN
	}
	Q = 0
	ai = w
	cf = b + 68
	cg = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ch = 0
	g = Fn1802(m, ai, cf, cg, ch)
	a = m.M
	if Q == ch {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto r
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	if g != 0 {
		goto aP
	}
	i = 0
	j = c
	k = 1111
	goto a
aM:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto Q
	}
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b9, eO)
	a = m.M
	if eP != 0 {
		goto aQ
	}
	i = aB
	j = c
	k = 1111
	goto a
Q:
	ca = Fn1813(m, a0)
	a = m.M
	if ca != 0 {
		w = ca
		goto O
	}
	i = aB
	j = c
	k = 1111
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb + 1
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cc + 1
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	Q = a2
	ai = a1
	cf = b + 64
	cg = 2
	goto aO
aP:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = m.G30
	if cm == eS {
		goto aT
	}
	eT = m.G31
	if cm != eT {
		goto aU
	}
aT:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if cn <= 1073741823 {
		goto aV
	}
	aG = 0
	d = g
	aj = 0
s:
	a4 = b + 68
	f = 0
	x = aG
t:
	if aj != 0 {
		goto aW
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eX = m.G30
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eW != eX {
		goto aX
	}
	if cv <= x {
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(eY+x<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cw < 1073741824 {
		cy = cw
		a7 = a5
		goto S
	}
	a8 = a5
T:
	h = a8
	aH = x + 1
aY:
	if f == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	e2 = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	if h == e3 {
		f = h
		x = aH
		goto t
	}
	cL = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[4])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a9, e5)
	a = m.M
	if ak == 0 {
		goto aZ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		y = ak
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM + 1
	y = ak
U:
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fa = m.G21
	if e9 == fa {
		goto a0
	}
	R = 0
	al = y
	cT = -2147483647
	cU = a4
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	cV = 0
	S = Fn1802(m, al, cU, cT, cV)
	a = m.M
	if R == cV {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	aI = 0
	if S == aI {
		dY = aI
		goto W
	}
	c0 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[6])))
	fc = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bc, fc)
	a = m.M
	if am == 0 {
		goto a2
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		T = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c1 + 1
	T = am
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c6 {
		goto Z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c7
	if c7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if S == T {
		goto a3
	}
	e = h
w:
	ds = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	bh = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[7])))
	fo = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fn, bh, fo)
	a = m.M
	if ap == 0 {
		goto a4
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		t = ap
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dt + 1
	t = ap
aa:
	dw = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	bi = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[8])))
	ft = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bi, ft)
	a = m.M
	if aq == 0 {
		goto a5
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dx {
		W = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx + 1
	W = aq
ab:
	fx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fy = m.G21
	if fx == fy {
		goto a6
	}
	dE = -2147483646
	ar = t
	X = 0
	dF = a4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	dG = 0
	u = Fn1802(m, ar, dF, dE, dG)
	a = m.M
	if X == dG {
		goto x
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dJ {
		goto ac
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	if dK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	dN = 0
	dO = 1116
	if u != 0 {
		goto a8
	}
	l = e
	n = 0
	o = d
	p = c
	q = dO
	r = dN
	goto b
ae:
	if 1073741823 < a3 {
		aG = aD
		d = aE
		aj = aF
		goto s
	}
	cu = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		aG = aD
		d = aE
		aj = aF
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aG = aD
	d = aE
	aj = aF
	goto s
aU:
	cq = 0
	cr = 1111
	aC = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aC != 0 {
		goto a9
	}
	cs = 0
	Y = cs
	Z = cq
	I = g
	aa = cs
	ab = c
	ac = cr
	goto f
aV:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	cp = 0
	a3 = co
	aD = cp
	aE = g
	aF = cp
	goto ae
a9:
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eU)+112))
	if ct == 0 {
		Y = 0
		Z = cq
		I = g
		aa = aC
		ab = c
		ac = cr
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = eV
	aD = -1
	aE = aC
	aF = ct
	goto ae
y:
	l = h
	n = 0
	o = d
	p = c
	q = bl
	r = bm
	goto b
W:
	bl = 1114
	bm = dY
	goto y
af:
	dY = 0
	goto W
ag:
	Y = h
	Z = 0
	I = S
	aa = d
	ab = c
	ac = 1114
	goto f
ah:
	bl = 1115
	bm = aI
	goto y
ai:
	l = e
	n = 0
	o = d
	p = c
	q = 1116
	r = aI
	goto b
aj:
	Y = e
	Z = 0
	I = t
	aa = d
	ab = c
	ac = 1116
	goto f
ak:
	l = e
	n = 0
	o = d
	p = c
	q = 1118
	r = dN
	goto b
l:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cE = 1120
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF == -1 {
		i = f
		j = c
		k = cE
		goto a
	}
	if cF < 2 {
		goto ba
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if cG <= 1073741823 {
		goto bb
	}
	B = f
	C = c
	D = b
	goto e
aW:
	cz = m.T0[aj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cz != 0 {
		h = cz
		aH = x
		goto aY
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto l
	}
	eZ = m.G25
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn1841(m, cA, e0)
	a = m.M
	if e1 != 0 {
		goto bc
	}
	cB = 0
	l = f
	n = cB
	o = d
	p = c
	q = 1111
	r = cB
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
	a8 = a7
	goto T
aX:
	if cv <= x {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cx {
		a8 = a6
		goto T
	}
	cy = cx
	a7 = a6
	goto S
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ba:
	cI = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cI != 0 {
		ec = f
		ed = cI
		bo = c
		goto D
	}
	i = f
	j = c
	k = cE
	goto a
bb:
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	aP = f
	bp = cH
	aQ = c
	bq = c
	goto C
aZ:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bd
	}
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cN, e7)
	a = m.M
	if e8 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cO = Fn1813(m, a9)
	a = m.M
	if cO == 0 {
		goto af
	}
	y = cO
	goto U
a0:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cP + 1
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cQ + 1
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	R = bb
	al = ba
	cT = 2
	cU = b + 64
	goto a1
a2:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bg
	}
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, c2, fe)
	a = m.M
	if ff == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	c3 = Fn1813(m, bc)
	a = m.M
	if c3 == 0 {
		goto ag
	}
	T = c3
	goto X
a3:
	c8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[5])))
	fh = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bd, fh)
	a = m.M
	if an == 0 {
		goto bh
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		z = an
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c9 + 1
	z = an
an:
	fl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fm = m.G21
	if fl == fm {
		goto bi
	}
	dg = -2147483647
	U = 0
	ao = z
	dh = a4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	di = 0
	V = Fn1802(m, ao, dh, dg, di)
	a = m.M
	if U == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	dn = 1115
	if V != 0 {
		goto bk
	}
	bl = dn
	bm = 0
	goto y
bh:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bl
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, da, fj)
	a = m.M
	if fk == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	db = Fn1813(m, bd)
	a = m.M
	if db == 0 {
		goto ah
	}
	z = db
	goto an
bi:
	be = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dc + 1
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dd {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dd + 1
bn:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	dg = 2
	U = bf
	ao = be
	dh = b + 64
	goto bj
bk:
	bg = 0
	aJ = Fn2111(m, V, bg, bg)
	a = m.M
	if aJ == 0 {
		l = h
		n = bg
		o = d
		p = c
		q = dn
		r = V
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto aq
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		e = aJ
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		e = aJ
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aJ
	goto w
a4:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bo
	}
	fp = m.G15
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, du, fq)
	a = m.M
	if fr == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dv = Fn1813(m, bh)
	a = m.M
	if dv == 0 {
		goto ai
	}
	t = dv
	goto aa
a5:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bp
	}
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, dy, fv)
	a = m.M
	if fw == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	dz = Fn1813(m, bi)
	a = m.M
	if dz == 0 {
		goto aj
	}
	W = dz
	goto ab
a6:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dA + 1
bq:
	dB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dB + 1
br:
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	dE = 3
	ar = bj
	X = bk
	dF = b + 64
	goto a7
a8:
	fz = m.G12
	if u == fz {
		goto as
	}
	fA = m.G11
	if u == fA {
		goto as
	}
	fB = m.G5
	if u != fB {
		goto bs
	}
as:
	fC = m.G12
	dQ = base.B2i32(u == fC)
bt:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if dQ != 0 {
		goto bu
	}
	dT = 0
	aK = m.Env.PyList_New(m, dT)
	a = m.M
	if aK != 0 {
		goto bv
	}
	l = e
	n = 0
	o = d
	p = c
	q = 1117
	r = dT
	goto b
bs:
	dP = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dP {
		dQ = dP
		goto bt
	}
	l = e
	n = u
	o = d
	p = c
	q = dO
	r = 0
	goto b
bu:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dW <= aL {
		goto au
	}
	if aL <= dW>>1 {
		goto au
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 1
	fD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fD+aL<<2))) = e
	f = e
	x = aH
	goto t
bv:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		as = e
		at = aK
		au = c
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		as = e
		at = aK
		au = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = e
	at = aK
	au = c
	goto h
au:
	fE = m.Env.PyList_Append(m, c, e)
	a = m.M
	if fE != -1 {
		f = e
		x = aH
		goto t
	}
	goto ak
	goto ak
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, ca, b, cb, c, w, x, at, cc, cd, ce, cf, au, cg, ch, ci int32
	var y, av, cj, z, aw, ck, A, ax, cl, B, ay, cm, C, az, cn, D int32
	var aA, co, E, aB, cp, cq, aC, cr, cs, ct, cu, aD, cv, cw, cx, cy int32
	var aE, cz, cA, cB, cC, aF, cD, cE, cF, cG, aG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, cO, aI, cP, cQ, cR, cS, aJ, cT, cU, cV, F, aK, cW int32
	var G, aL, cX, H, aM, cY, I, aN, cZ, J, aO, c0, K, aP, c1, L int32
	var aQ, c2, N, aR, c3, O, aS, c4, P, aT, c5, Q, aU, c6, c7, aV int32
	var c8, c9, da, R, aW, db, dc, aX, dd, de, aY, o, aZ, p, a0, df int32
	var a1, a2, a3, S, T, a4, dg, U, a5, dh, V, a6, di, W, a7, dj int32
	var X, a8, dk, Y, a9, dl, Z, ba, dm, dn, bb, do, dp, dq, dr, bc int32
	var ds, dt, du, dv, bd, dw, dx, dy, dz, be, dA, dB, dC, dD, bf, dE int32
	var dF, dG, dH, bg, dI, dJ, dK, dL, bh, dM, dN, dO, dP, bi, dQ, dR int32
	var dS, aa, bj, dT, ab, bk, dU, ac, bl, dV, ad, bm, dW, ae, bn, dX int32
	var af, bo, dY, ag, bp, dZ, ah, bq, d0, ai, br, d1, aj, bs, d2, ak int32
	var bt, d3, d4, bu, d5, d6, d7, al, bv, d8, d9, bw, ea, eb, bx, q int32
	var by, i, ec, bz, bA, ed, ee, ef, am, r, bB, bC, bD, bE, j, an int32
	var bF, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ao, eL, k, bG, bH, eM, eN, eO, bI, e, eP, bJ, eQ, bK, eR, eS int32
	var g, s, bL, eT, eU, l, n, bM, bN, ap, aq, bO, bP, f, d, t int32
	var u, eV, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, ar, v, b6, b7, b8, b9 int32
	_ = ef
	as = 0
	ca = m.G0
	b = ca - 288
	m.G0 = b
	base.MemoryFill(m, b+32, as, int32(124))
	cb = m.G1
	base.MemoryCopy(m, b+160, cb+679216, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto k
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 48946
	ec = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	if -1 < l2 {
		goto v
	}
	bz = i + 7675
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if -1 < l2 {
		goto x
	}
	bA = i + 24961
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, i+94797, b)
	a = m.M
k:
	am = 0
z:
	r = *(*int32)(unsafe.Add(a, uint32(b+32+am)))
	if r == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	bD = am + 4
	if bD != 124 {
		am = bD
		goto z
	}
	bE = m.G1
	Fn3024(m, bE+48922, 14, bE+1802)
	a = m.M
	b9 = 0
A:
	m.G0 = b + 288
	return b9
d:
	bF = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+132))
	el = *(*int32)(unsafe.Add(a, uint32(b)+128))
	em = *(*int32)(unsafe.Add(a, uint32(b)+124))
	en = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	er = *(*int32)(unsafe.Add(a, uint32(b)+104))
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[10])))
	eL = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eK, ao, eL)
	a = m.M
	if k == 0 {
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
	e = k
m:
	eP = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[11])))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bK == 0 {
		goto C
	}
	eR = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, e, bJ)
	a = m.M
	g = eR
D:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto E
	}
	if 1073741823 < s {
		goto n
	}
	bL = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eU = m.G21
	if eT == eU {
		goto F
	}
	f = g
	d = 0
	t = b + 160 | 4
	u = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eV = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[12])))
	if h == 0 {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + 1
H:
	bR = m.Env.PyObject_Vectorcall(m, f, t, u, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bR == 0 {
		goto a
	}
	b5 = bR
I:
	ar = 0
J:
	v = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if v == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	b8 = ar + 4
	if b8 != 124 {
		ar = b8
		goto J
	}
	b9 = b5
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	an = j
	goto d
j:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto u
	}
l:
	cc = m.G1
	cd = Fn3079(m, l3, l1+l2<<2, b+160, b+32, l2, w, cc+48946)
	a = m.M
	if cd < 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ce != 0 {
		goto M
	}
	cf = m.G50
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < au {
		goto N
	}
	cg = m.G50
	*(*int32)(unsafe.Add(a, uint32(cg))) = au + 1
N:
	ch = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ci != 0 {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
O:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cj != 0 {
		goto Q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ck != 0 {
		goto S
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
S:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cl != 0 {
		goto U
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
U:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm != 0 {
		goto W
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
W:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cn != 0 {
		goto Y
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != 0 {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cp != 0 {
		goto ac
	}
	cq = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aC {
		goto ad
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
ad:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ct != 0 {
		goto ae
	}
	cu = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aD {
		goto af
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD + 1
af:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cx != 0 {
		goto ag
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto ah
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
ah:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cB != 0 {
		goto ai
	}
	cC = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aF {
		goto aj
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aF + 1
aj:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cF != 0 {
		goto ak
	}
	cG = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aG {
		goto al
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aG + 1
al:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cJ != 0 {
		goto am
	}
	cK = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aH {
		goto an
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH + 1
an:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
am:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cN != 0 {
		goto ao
	}
	cO = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aI {
		goto ap
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aI + 1
ap:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cR != 0 {
		goto aq
	}
	cS = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aJ {
		goto ar
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aJ + 1
ar:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cV != 0 {
		goto as
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
as:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cW != 0 {
		goto au
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
au:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		goto aw
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto ay
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ay:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ != 0 {
		goto aA
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 != 0 {
		goto aC
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c1 != 0 {
		goto aE
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c2 != 0 {
		goto aG
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c3 != 0 {
		goto aI
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c4 != 0 {
		goto aK
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c5 != 0 {
		goto aM
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c6 != 0 {
		goto aO
	}
	c7 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aV {
		goto aP
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aV + 1
aP:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
aO:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da != 0 {
		goto aQ
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aQ:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db != 0 {
		goto aS
	}
	dc = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aX {
		goto aT
	}
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(dd))) = aX + 1
aT:
	de = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = de
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY != 0 {
		an = aY
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
	j = o
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	goto l
q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dg != 0 {
		goto aV
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dh != 0 {
		goto aX
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
aX:
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if di != 0 {
		goto aZ
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dj != 0 {
		goto a1
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dk != 0 {
		goto a3
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dl != 0 {
		goto a5
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
a5:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != 0 {
		goto a7
	}
	dn = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bb {
		goto a8
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bb + 1
a8:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp
a7:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dq != 0 {
		goto a9
	}
	dr = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bc {
		goto ba
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = bc + 1
ba:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
a9:
	du = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if du != 0 {
		goto bb
	}
	dv = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bd {
		goto bc
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bd + 1
bc:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
bb:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dy != 0 {
		goto bd
	}
	dz = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < be {
		goto be
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = be + 1
be:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dC != 0 {
		goto bf
	}
	dD = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bf {
		goto bg
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf + 1
bg:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
bf:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dG != 0 {
		goto bh
	}
	dH = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bg {
		goto bi
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bg + 1
bi:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
bh:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dK != 0 {
		goto bj
	}
	dL = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bh {
		goto bk
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bh + 1
bk:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
bj:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dO != 0 {
		goto bl
	}
	dP = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bi {
		goto bm
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bi + 1
bm:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dR
bl:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dS != 0 {
		goto bn
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
bn:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dT != 0 {
		goto bp
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bk + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dU != 0 {
		goto br
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
br:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dV != 0 {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
bt:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dW != 0 {
		goto bv
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
bv:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dX != 0 {
		goto bx
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bo {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bo + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dY != 0 {
		goto bz
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dZ != 0 {
		goto bB
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d0 != 0 {
		goto bD
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+68))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d1 != 0 {
		goto bF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bs + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
bF:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d2 != 0 {
		goto bH
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
bH:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d3 != 0 {
		goto bJ
	}
	d4 = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bu {
		goto bK
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bu + 1
bK:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d6
bJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d7 != 0 {
		goto bL
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
bL:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d8 != 0 {
		goto bN
	}
	d9 = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bw {
		goto bO
	}
	ea = m.G12
	*(*int32)(unsafe.Add(a, uint32(ea))) = bw + 1
bO:
	eb = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eb
bN:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		an = bx
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
	j = q
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	goto r
K:
	a1 = m.G50
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		S = a1
		goto h
	}
	a3 = m.G50
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	S = a3
	goto h
L:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= a0 {
		S = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	df = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if df == 0 {
		goto r
	}
	goto q
v:
	bz = i + 7248
	goto w
x:
	bA = i + 95378
	goto y
a:
	b4 = m.G1
	Fn3024(m, b4+48922, 340, b4+1802)
	a = m.M
	b5 = 0
	goto I
B:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto bQ
	}
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bH, eN)
	a = m.M
	if eO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bI = Fn3031(m, ao)
	a = m.M
	if bI == 0 {
		goto a
	}
	e = bI
	goto m
C:
	eS = m.Env.PyObject_GetAttr(m, e, bJ)
	a = m.M
	g = eS
	goto D
s:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto a
E:
	if 1073741823 < s {
		goto a
	}
	b2 = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto a
	}
	b3 = e
	goto s
F:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
bR:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
bS:
	ap = 1
	aq = b + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		f = l
		d = n
		t = aq
		u = ap
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		f = l
		d = n
		t = aq
		u = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	t = aq
	u = ap
	goto e
G:
	if d == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b3 = f
		goto s
	}
	goto a
	goto a
}
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ce, b, cf, c, v, w, aw, cg, ch, ci, x, ax, cj, y, ay int32
	var ck, z, az, cl, A, aA, cm, B, aB, cn, C, aC, co, cp, aD, cq int32
	var cr, cs, D, aE, ct, E, aF, cu, cv, aG, cw, cx, cy, cz, aH, cA int32
	var cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM, cN int32
	var cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ, c0 int32
	var F, aO, c1, G, aP, c2, H, aQ, c3, I, aR, c4, J, aS, c5, K int32
	var aT, c6, L, aU, c7, N, aV, c8, O, aW, c9, P, aX, da, Q, aY int32
	var db, dc, aZ, dd, de, df, R, a0, dg, dh, a1, di, dj, a2, o, a3 int32
	var S, a4, T, a5, U, a6, V, dk, W, a7, dl, X, a8, dm, Y, a9 int32
	var dn, Z, ba, do, aa, bb, dp, dq, bc, dr, ds, dt, ab, bd, du, ac int32
	var be, dv, dw, bf, dx, dy, dz, dA, bg, dB, dC, dD, dE, bh, dF, dG int32
	var dH, dI, bi, dJ, dK, dL, dM, bj, dN, dO, dP, dQ, bk, dR, dS, dT int32
	var dU, bl, dV, dW, dX, dY, bm, dZ, d0, d1, ad, bn, d2, ae, bo, d3 int32
	var af, bp, d4, ag, bq, d5, ah, br, d6, ai, bs, d7, aj, bt, d8, ak int32
	var bu, d9, al, bv, ea, am, bw, eb, an, bx, ec, ed, by, ee, ef, eg int32
	var ao, bz, eh, ei, bA, ej, ek, bB, p, bC, i, el, bD, bE, em, en int32
	var eo, ap, q, bF, bG, bH, bI, j, aq, bJ, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ar, eV, k, bK, bL, eW int32
	var eX, eY, bM, e, eZ, bN, e0, bO, e1, e2, g, r, bP, e3, e4, l int32
	var n, bQ, bR, as, at, bS, bT, f, d, s, t, e5, h, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, au, u, ca int32
	var cb, cc, cd int32
	_ = eo
	av = 0
	ce = m.G0
	b = ce - 304
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(128))
	cf = m.G1
	base.MemoryCopy(m, b+160, cf+679072, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 39031
	el = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	if -1 < l2 {
		goto u
	}
	bD = i + 7675
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if -1 < l2 {
		goto w
	}
	bE = i + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, i+94797, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bH = ap + 4
	if bH != 128 {
		ap = bH
		goto y
	}
	bI = m.G1
	Fn3024(m, bI+39007, 734, bI+1802)
	a = m.M
	cd = 0
z:
	m.G0 = b + 304
	return cd
d:
	bJ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	er = *(*int32)(unsafe.Add(a, uint32(b)+144))
	es = *(*int32)(unsafe.Add(a, uint32(b)+140))
	et = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[9])))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[10])))
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eU, ar, eV)
	a = m.M
	if k == 0 {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bK + 1
	e = k
m:
	eZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[13])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bO == 0 {
		goto B
	}
	e1 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, bN)
	a = m.M
	g = e1
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bP = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G21
	if e3 == e4 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e5 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[14])))
	if h == 0 {
		goto F
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
G:
	bV = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bV == 0 {
		goto a
	}
	b9 = bV
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cc = au + 4
	if cc != 128 {
		au = cc
		goto I
	}
	cd = b9
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	cg = m.G1
	ch = Fn3079(m, l3, l1+l2<<2, b+160, b+32, l2, v, cg+39031)
	a = m.M
	if ch < 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ci != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ck != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cl != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cm != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if co != 0 {
		goto X
	}
	cp = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aD {
		goto Y
	}
	cq = m.G12
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD + 1
Y:
	cr = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aG {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aG + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aZ {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = aZ + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a1 {
		goto aU
	}
	di = m.G12
	*(*int32)(unsafe.Add(a, uint32(di))) = a1 + 1
aU:
	dj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a2 != 0 {
		aq = a2
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a3 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dm != 0 {
		goto a0
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dn != 0 {
		goto a2
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a2:
	do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if do != 0 {
		goto a4
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dp != 0 {
		goto a6
	}
	dq = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bc {
		goto a7
	}
	dr = m.G12
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc + 1
a7:
	ds = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
a6:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt != 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
a8:
	du = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if du != 0 {
		goto ba
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dv != 0 {
		goto bc
	}
	dw = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bf {
		goto bd
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bf + 1
bd:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
bc:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dz != 0 {
		goto be
	}
	dA = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bg {
		goto bf
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = bg + 1
bf:
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
be:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dD != 0 {
		goto bg
	}
	dE = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bh {
		goto bh
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = bh + 1
bh:
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dH != 0 {
		goto bi
	}
	dI = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < bi {
		goto bj
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bi + 1
bj:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dL != 0 {
		goto bk
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto bl
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
bl:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
bk:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dP != 0 {
		goto bm
	}
	dQ = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bk {
		goto bn
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk + 1
bn:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dT != 0 {
		goto bo
	}
	dU = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bl {
		goto bp
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = bl + 1
bp:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dX != 0 {
		goto bq
	}
	dY = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bm {
		goto br
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bm + 1
br:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d1 != 0 {
		goto bs
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
bs:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 != 0 {
		goto bu
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
bu:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d3 != 0 {
		goto bw
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
bw:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d4 != 0 {
		goto by
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
by:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d5 != 0 {
		goto bA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
bA:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d6 != 0 {
		goto bC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d7 != 0 {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
bE:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d8 != 0 {
		goto bG
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
bG:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d9 != 0 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
bI:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ea != 0 {
		goto bK
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eb != 0 {
		goto bM
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
bM:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ec != 0 {
		goto bO
	}
	ed = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < by {
		goto bP
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = by + 1
bP:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ef
bO:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eg != 0 {
		goto bQ
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
bQ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eh != 0 {
		goto bS
	}
	ei = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bA {
		goto bT
	}
	ej = m.G12
	*(*int32)(unsafe.Add(a, uint32(ej))) = bA + 1
bT:
	ek = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bB != 0 {
		aq = bB
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a6 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		V = T
		goto h
	}
	U = T
	a6 = a5
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a4 < 1073741824 {
		U = S
		a6 = a4
		goto q
	}
	V = S
	goto h
u:
	bD = i + 7248
	goto v
w:
	bE = i + 95378
	goto x
a:
	b8 = m.G1
	Fn3024(m, b8+39007, 1030, b8+1802)
	a = m.M
	b9 = 0
	goto H
A:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto bU
	}
	eW = m.G15
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, bL, eX)
	a = m.M
	if eY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bM = Fn3031(m, ar)
	a = m.M
	if bM == 0 {
		goto a
	}
	e = bM
	goto m
B:
	e2 = m.Env.PyObject_GetAttr(m, e, bN)
	a = m.M
	g = e2
	goto C
r:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b6 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto a
	}
	b7 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ + 1
bV:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
bW:
	as = 1
	at = b + 160
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == 0 {
		b7 = f
		goto r
	}
	goto a
	goto a
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, ch, c, v, w, ay, ci, cj, ck, x, az, cl, y, aA int32
	var cm, cn, z, aB, co, A, aC, cp, B, aD, cq, C, aE, cr, D, aF int32
	var cs, E, aG, ct, F, aH, cu, cv, aI, cw, cx, cy, cz, aJ, cA, cB int32
	var cC, cD, aK, cE, cF, cG, cH, aL, cI, cJ, cK, cL, aM, cM, cN, cO int32
	var cP, aN, cQ, cR, cS, cT, aO, cU, cV, cW, cX, aP, cY, cZ, c0, G int32
	var aQ, c1, H, aR, c2, I, aS, c3, J, aT, c4, K, aU, c5, L, aV int32
	var c6, N, aW, c7, O, aX, c8, P, aY, c9, Q, aZ, da, R, a0, db int32
	var dc, a1, dd, de, df, S, a2, dg, dh, a3, di, dj, a4, o, a5, T int32
	var a6, U, a7, V, a8, W, dk, X, a9, dl, dm, Y, ba, dn, Z, bb int32
	var do, aa, bc, dp, ab, bd, dq, ac, be, dr, ad, bf, ds, ae, bg, dt int32
	var du, bh, dv, dw, dx, dy, bi, dz, dA, dB, dC, bj, dD, dE, dF, dG int32
	var bk, dH, dI, dJ, dK, bl, dL, dM, dN, dO, bm, dP, dQ, dR, dS, bn int32
	var dT, dU, dV, dW, bo, dX, dY, dZ, af, bp, d0, ag, bq, d1, ah, br int32
	var d2, ai, bs, d3, aj, bt, d4, ak, bu, d5, al, bv, d6, am, bw, d7 int32
	var an, bx, d8, ao, by, d9, ap, bz, ea, eb, bA, ec, ed, ee, aq, bB int32
	var ef, eg, bC, eh, ei, bD, p, bE, i, ej, bF, bG, ek, el, em, ar int32
	var q, bH, bI, bJ, bK, j, as, bL, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, at, eT, k, bM, bN, eU, eV, eW int32
	var bO, e, eX, bP, eY, bQ, eZ, e0, g, r, bR, e1, e2, l, n, bS int32
	var bT, au, av, bU, bV, f, d, s, t, e3, h, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aw, u, cc, cd, ce int32
	var cf int32
	_ = em
	ax = 0
	cg = m.G0
	b = cg - 304
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(128))
	ch = m.G1
	base.MemoryCopy(m, b+160, ch+679488, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 44674
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 7675
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+94797, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bJ = ar + 4
	if bJ != 128 {
		ar = bJ
		goto y
	}
	bK = m.G1
	Fn3024(m, bK+44650, 1731, bK+1802)
	a = m.M
	cf = 0
z:
	m.G0 = b + 304
	return cf
d:
	bL = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(b)+136))
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[9])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eS, at, eT)
	a = m.M
	if k == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
	e = k
m:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[16])))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bQ == 0 {
		goto B
	}
	eZ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	g = eZ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bR = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G21
	if e1 == e2 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[17])))
	if h == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
G:
	bX = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bX == 0 {
		goto a
	}
	cb = bX
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ce = aw + 4
	if ce != 128 {
		aw = ce
		goto I
	}
	cf = cb
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ci = m.G1
	cj = Fn3079(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+44674)
	a = m.M
	if cj < 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 0 {
		goto P
	}
	cn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[15])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if co != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cp != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cq != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aI {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aJ {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aJ + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aL {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aP {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a1 {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1 + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G12
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 != 0 {
		as = a4
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	dm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[15])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dn != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
a0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
a6:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr != 0 {
		goto a8
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
a8:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != 0 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bh {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bi {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bi + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bj {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bj + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bl {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bm {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dR != 0 {
		goto bo
	}
	dS = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bn {
		goto bp
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn + 1
bp:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dV != 0 {
		goto bq
	}
	dW = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bo {
		goto br
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bo + 1
br:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
bq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d0 != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
bw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d3 != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
bA:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d4 != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d5 != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d6 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d7 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d8 != 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d9 != 0 {
		goto bM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
bM:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ea != 0 {
		goto bO
	}
	eb = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bA {
		goto bP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA + 1
bP:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee != 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef != 0 {
		goto bS
	}
	eg = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G12
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bD != 0 {
		as = bD
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		W = U
		goto h
	}
	V = U
	a8 = a7
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a6 < 1073741824 {
		V = T
		a8 = a6
		goto q
	}
	W = T
	goto h
u:
	bF = i + 7248
	goto v
w:
	bG = i + 95378
	goto x
a:
	ca = m.G1
	Fn3024(m, ca+44650, 2025, ca+1802)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn3031(m, at)
	a = m.M
	if bO == 0 {
		goto a
	}
	e = bO
	goto m
B:
	e0 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	g = e0
	goto C
r:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
bW:
	au = 1
	av = b + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == 0 {
		b9 = f
		goto r
	}
	goto a
	goto a
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, ch, c, v, w, ay, ci, cj, ck, x, az, cl, y, aA int32
	var cm, cn, z, aB, co, A, aC, cp, B, aD, cq, C, aE, cr, D, aF int32
	var cs, E, aG, ct, F, aH, cu, cv, aI, cw, cx, cy, cz, aJ, cA, cB int32
	var cC, cD, aK, cE, cF, cG, cH, aL, cI, cJ, cK, cL, aM, cM, cN, cO int32
	var cP, aN, cQ, cR, cS, cT, aO, cU, cV, cW, cX, aP, cY, cZ, c0, G int32
	var aQ, c1, H, aR, c2, I, aS, c3, J, aT, c4, K, aU, c5, L, aV int32
	var c6, N, aW, c7, O, aX, c8, P, aY, c9, Q, aZ, da, R, a0, db int32
	var dc, a1, dd, de, df, S, a2, dg, dh, a3, di, dj, a4, o, a5, T int32
	var a6, U, a7, V, a8, W, dk, X, a9, dl, dm, Y, ba, dn, Z, bb int32
	var do, aa, bc, dp, ab, bd, dq, ac, be, dr, ad, bf, ds, ae, bg, dt int32
	var du, bh, dv, dw, dx, dy, bi, dz, dA, dB, dC, bj, dD, dE, dF, dG int32
	var bk, dH, dI, dJ, dK, bl, dL, dM, dN, dO, bm, dP, dQ, dR, dS, bn int32
	var dT, dU, dV, dW, bo, dX, dY, dZ, af, bp, d0, ag, bq, d1, ah, br int32
	var d2, ai, bs, d3, aj, bt, d4, ak, bu, d5, al, bv, d6, am, bw, d7 int32
	var an, bx, d8, ao, by, d9, ap, bz, ea, eb, bA, ec, ed, ee, aq, bB int32
	var ef, eg, bC, eh, ei, bD, p, bE, i, ej, bF, bG, ek, el, em, ar int32
	var q, bH, bI, bJ, bK, j, as, bL, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, at, eT, k, bM, bN, eU, eV, eW int32
	var bO, e, eX, bP, eY, bQ, eZ, e0, g, r, bR, e1, e2, l, n, bS int32
	var bT, au, av, bU, bV, f, d, s, t, e3, h, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aw, u, cc, cd, ce int32
	var cf int32
	_ = em
	ax = 0
	cg = m.G0
	b = cg - 304
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(128))
	ch = m.G1
	base.MemoryCopy(m, b+160, ch+679488, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57934
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 7675
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 24961
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+94797, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bJ = ar + 4
	if bJ != 128 {
		ar = bJ
		goto y
	}
	bK = m.G1
	Fn3024(m, bK+57910, 2061, bK+1802)
	a = m.M
	cf = 0
z:
	m.G0 = b + 304
	return cf
d:
	bL = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(b)+136))
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[9])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eS, at, eT)
	a = m.M
	if k == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
	e = k
m:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bQ == 0 {
		goto B
	}
	eZ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	g = eZ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bR = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G21
	if e1 == e2 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[17])))
	if h == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
G:
	bX = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bX == 0 {
		goto a
	}
	cb = bX
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ce = aw + 4
	if ce != 128 {
		aw = ce
		goto I
	}
	cf = cb
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ci = m.G1
	cj = Fn3079(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+57934)
	a = m.M
	if cj < 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 0 {
		goto P
	}
	cn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[18])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if co != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cp != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cq != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aI {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aJ {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aJ + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aL {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aP {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a1 {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1 + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G12
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 != 0 {
		as = a4
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	dm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[18])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dn != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
a0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
a6:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr != 0 {
		goto a8
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
a8:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != 0 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bh {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bi {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bi + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bj {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bj + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bl {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bm {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dR != 0 {
		goto bo
	}
	dS = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bn {
		goto bp
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn + 1
bp:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dV != 0 {
		goto bq
	}
	dW = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bo {
		goto br
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bo + 1
br:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
bq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d0 != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
bw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d3 != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
bA:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d4 != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d5 != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d6 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d7 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d8 != 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d9 != 0 {
		goto bM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
bM:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ea != 0 {
		goto bO
	}
	eb = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bA {
		goto bP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA + 1
bP:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee != 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef != 0 {
		goto bS
	}
	eg = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G12
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bD != 0 {
		as = bD
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		W = U
		goto h
	}
	V = U
	a8 = a7
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a6 < 1073741824 {
		V = T
		a8 = a6
		goto q
	}
	W = T
	goto h
u:
	bF = i + 7248
	goto v
w:
	bG = i + 95378
	goto x
a:
	ca = m.G1
	Fn3024(m, ca+57910, 2355, ca+1802)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn3031(m, at)
	a = m.M
	if bO == 0 {
		goto a
	}
	e = bO
	goto m
B:
	e0 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	g = e0
	goto C
r:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
bW:
	au = 1
	av = b + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == 0 {
		b9 = f
		goto r
	}
	goto a
	goto a
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var df, b, aP, dg, U, aQ, ap, aR, aq, aS, dh, di, ar, aT, as, aU int32
	var V, dj, dk, dl, dm, dn, aV, at, au, aW, do, aX, aY, av, z, A int32
	var dp, dq, dr, ds, aZ, k, g, aw, a0, t, dt, ax, du, H, a1, a2 int32
	var dv, dw, dx, a3, ay, a4, u, dy, a5, dz, a6, dA, dB, v, a7, a8 int32
	var a9, ba, bb, bc, bd, be, W, bf, dC, dD, dE, bg, dF, h, bh, dG int32
	var az, dH, I, bi, bj, dI, dJ, dK, bk, aA, bl, dL, aB, dM, J, bm int32
	var bn, dN, dO, dP, bo, aC, w, dQ, bp, dR, bq, dS, dT, x, br, bs int32
	var bt, bu, bv, bw, bx, by, X, bz, dU, dV, dW, bA, dX, f, dY, dZ int32
	var bB, aD, d0, d1, bC, d2, B, bD, d3, d4, d5, d6, d7, d8, d9, bE int32
	var bF, bG, bH, ea, aE, eb, K, bI, bJ, ec, ed, ee, bK, p, ef, bL int32
	var eg, bM, eh, ei, y, bN, bO, bP, bQ, bR, bS, Y, bT, ej, ek, el int32
	var bU, em, q, en, C, eo, ep, bV, aF, bW, eq, er, aG, es, et, eu int32
	var Z, aH, bX, bY, bZ, b0, L, D, b1, b2, aa, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ev, ab, ce, ew, ex, cf, aI, cg, ey, ez int32
	var ch, eA, eB, eC, ac, aJ, ci, cj, ck, cl, N, E, cm, cn, ad, ae int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, s, eD, eE, af, aK, cy int32
	var cz, cA, cB, cC, O, F, cD, P, cE, cF, cG, cH, aL, cI, eF, eG int32
	var eH, ag, aM, cJ, cK, cL, cM, G, cN, Q, cO, aN, cP, cQ, cR, cS int32
	var cT, cU, aO, i, j, c, d, e, ah, cV, cW, l, n, o, ai, cX int32
	var cY, cZ, c0, c1, c2, R, aj, c3, c4, c5, r, ak, c6, c7, al, c8 int32
	var c9, S, am, eI, eJ, eK, an, da, db, ao, dc, dd, de, T int32
	var eL int64
	_, _, _, _, _, _ = dl, dE, dW, d5, el, eK
	df = m.G0
	b = df - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aP = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	eL = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eL
	if l3 == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto v
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto w
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V + 53928
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V + 24961
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, V+94797, b+64)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	de = m.G1
	Fn4859(m, de+53889, 711, de+1878)
	a = m.M
	T = 0
h:
	m.G0 = b + 160
	return T
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 53928
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 24961
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, am+94797, b+96)
	a = m.M
	goto f
af:
	S = z + 2
	goto d
ag:
	S = z + 3
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	a0 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ax, du)
	a = m.M
	if H == aw {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	u = H
aj:
	dy = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[24])))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if a6 == 0 {
		goto ak
	}
	dA = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, u, a5)
	a = m.M
	v = dA
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if v != 0 {
		goto am
	}
	i = 0
	j = 712
a:
	c = i
	d = 0
	e = j
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		l = c
		n = d
		o = e
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		l = c
		n = d
		o = e
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		l = c
		n = d
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	l = c
	n = d
	o = e
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		R = o
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		R = o
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		R = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	R = o
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	c5 = m.G1
	Fn4859(m, c5+53889, R, c5+1878)
	a = m.M
	r = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		T = r
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		T = r
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		T = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = r
	goto h
x:
	aV = (2 - l2) & 3
	if aV == 0 {
		av = l2
		goto an
	}
	at = l2
	au = b + 128 + l2<<2
	aW = aV
ao:
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if do == 0 {
		S = at
		goto d
	}
	aX = at + 1
	aY = aW + -1
	if aY != 0 {
		at = aX
		au = au + 4
		aW = aY
		goto ao
	}
	av = aX
an:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = av
	A = b + 128 + av<<2
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if dp == 0 {
		S = z
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dq != 0 {
		goto aq
	}
	S = z + 1
	goto d
ac:
	dm = m.G1
	dn = Fn4959(m, l3, aQ, b+136, b+128, l2, U, dm+53928)
	a = m.M
	if dn < 0 {
		goto f
	}
	goto x
v:
	if l2 != 2 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	goto i
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq
	dh = m.G1
	di = Fn4959(m, l3, aQ, b+136, b+128, l2, U, dh+53928)
	a = m.M
	if di < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	goto w
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dr == 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if ds == 0 {
		goto ag
	}
	aZ = z + 4
	if aZ != 2 {
		z = aZ
		A = A + 16
		goto ap
	}
	goto i
av:
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	if ba == be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if W != 0 {
		goto ax
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 32681
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, bf+55760, b+48)
	a = m.M
	i = 0
	j = 714
	goto a
z:
	l = 0
	n = bb
	o = 712
	goto c
ah:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto A
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, a2, dw)
	a = m.M
	if dx != 0 {
		goto ay
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	bb = a3
	goto z
A:
	ay = Fn4855(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	if ay != 0 {
		u = ay
		goto aj
	}
	a4 = 0
	l = a4
	n = a4
	o = 712
	goto c
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	dB = m.Env.PyObject_GetAttr(m, u, a5)
	a = m.M
	v = dB
	goto al
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	ba = m.Env.PyObject_IsInstance(m, k, v)
	a = m.M
	if ba != -1 {
		goto av
	}
	bb = a9
	goto z
p:
	i = 0
	j = aO
	goto a
C:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G21
	if eD == eE {
		goto az
	}
	cC = b + 140
	O = s
	F = 0
	cD = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	P = Fn4845(m, O, cC, cD)
	a = m.M
	if F == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	cI = 714
	if P == aL {
		c = aL
		d = h
		e = cI
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = m.G21
	if eF == eG {
		goto aB
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	G = eH
	cN = -2147483646
	Q = h
	cO = b + 140
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	aN = Fn4845(m, Q, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	if G == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	if aN != 0 {
		r = aN
		goto e
	}
	aO = cI
	goto p
aw:
	bl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aB, dM)
	a = m.M
	if J == 0 {
		goto aD
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	w = J
aF:
	dQ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[25])))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bq == 0 {
		goto aG
	}
	dS = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, w, bp)
	a = m.M
	x = dS
aH:
	br = 715
	if x == 0 {
		aO = br
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = m.Env.PyObject_IsInstance(m, k, x)
	a = m.M
	if bv == -1 {
		c = bu
		d = x
		e = br
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bv == 0 {
		goto aI
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	X = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if X != 0 {
		goto aJ
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 32663
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bz+55760, b+32)
	a = m.M
	i = by
	j = 716
	goto a
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		h = W
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	dF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	h = dF
aK:
	bh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[22])))
	az = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[26])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dG, az, dH)
	a = m.M
	if I == 0 {
		goto aL
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	s = I
	goto C
aL:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bj, dJ)
	a = m.M
	if dK != 0 {
		goto aN
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	c = bk
	d = h
	e = 714
	goto b
I:
	aA = Fn4855(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	if aA != 0 {
		s = aA
		goto C
	}
	c = 0
	d = h
	e = 714
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aD:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto J
	}
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bn, dO)
	a = m.M
	if dP != 0 {
		goto aO
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	i = bo
	j = 715
	goto a
J:
	aC = Fn4855(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	if aC != 0 {
		w = aC
		goto aF
	}
	i = 0
	j = 715
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aG:
	dT = m.Env.PyObject_GetAttr(m, w, bp)
	a = m.M
	x = dT
	goto aH
s:
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ex = m.G33
	if ew != ex {
		goto aP
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
K:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eC = m.G21
	if eB == eC {
		goto aR
	}
	N = f
	E = 0
	cm = b + 140
	cn = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	co = Fn4845(m, N, cm, cn)
	a = m.M
	if E == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if co != 0 {
		r = co
		goto e
	}
	c = 0
	d = cv
	e = 716
	goto b
aI:
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if B != 0 {
		goto aT
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 5531
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, bD+55760, b)
	a = m.M
O:
	i = 0
	j = 717
	goto a
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	if bA <= 1073741823 {
		goto aU
	}
	f = X
aV:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G33
	if dY != dZ {
		goto aW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	goto s
aU:
	*(*int32)(unsafe.Add(a, uint32(X))) = bA + 1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f = dX
	goto aV
aW:
	aD = Fn5045(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
	if aD == 0 {
		l = f
		n = 0
		o = 716
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d1 = m.G33
	if d0 == d1 {
		goto s
	}
	bC = 0
	d2 = Fn5046(m, b+156)
	a = m.M
	if bC <= d2 {
		goto s
	}
	c = f
	d = bC
	e = 716
	goto b
P:
	ev = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[27])))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		r = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
	r = ab
	goto e
aT:
	d6 = m.G12
	if B == d6 {
		goto Q
	}
	d7 = m.G11
	if B == d7 {
		goto Q
	}
	d8 = m.G5
	if B != d8 {
		goto aY
	}
Q:
	d9 = m.G12
	bG = base.B2i32(B == d9)
aZ:
	if bG == 0 {
		goto P
	}
	bH = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[22])))
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[23])))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aE, eb)
	a = m.M
	if K == 0 {
		goto a0
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		p = K
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bI + 1
	p = K
R:
	ef = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bM == 0 {
		goto a1
	}
	eh = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, p, bL)
	a = m.M
	y = eh
a2:
	bN = 717
	if y != 0 {
		goto a3
	}
	c = 0
	d = p
	e = bN
	goto b
aY:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aZ
	}
	i = bE
	j = 717
	goto a
a0:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto a4
	}
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bJ, ed)
	a = m.M
	if ee == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bK = Fn4855(m, aE)
	a = m.M
	if bK == 0 {
		goto O
	}
	p = bK
	goto R
a1:
	ei = m.Env.PyObject_GetAttr(m, p, bL)
	a = m.M
	y = ei
	goto a2
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bQ = m.Env.PyObject_IsInstance(m, k, y)
	a = m.M
	if bQ == -1 {
		i = y
		j = bN
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	if bQ == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Y != 0 {
		goto a5
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 32663
	ej = m.G16
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, bT+55760, b+16)
	a = m.M
	cd = 0
a6:
	i = cd
	j = 718
	goto a
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		q = Y
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU + 1
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	q = em
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	en = m.G66
	C = Fn4845(m, en, b+140, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	if C == 0 {
		R = 718
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ep = m.G33
	if eo != ep {
		goto a8
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
U:
	et = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eu = m.G21
	if et == eu {
		goto ba
	}
	L = q
	D = 0
	b1 = b + 140
	b2 = -2147483646
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	b3 = Fn4845(m, L, b1, b2)
	a = m.M
	if D == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	if b3 != 0 {
		r = b3
		goto e
	}
	cd = cc
	goto a6
a8:
	aF = Fn5045(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	bW = 718
	if aF == 0 {
		aO = bW
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	er = m.G33
	if eq == er {
		goto U
	}
	aG = 0
	es = Fn5046(m, b+152)
	a = m.M
	if es < aG {
		c = aG
		d = aG
		e = bW
		goto b
	}
	goto U
ba:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	L = Z
	D = aH
	b1 = b + 136
	b2 = 3
	goto bb
aP:
	aI = Fn5045(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	cg = 716
	if aI == 0 {
		i = f
		j = cg
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ez = m.G33
	if ey == ez {
		goto K
	}
	ch = 0
	eA = Fn5046(m, b+148)
	a = m.M
	if eA < ch {
		c = f
		d = ch
		e = cg
		goto b
	}
	goto K
aR:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci + 1
be:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	N = aJ
	E = ac
	cm = b + 136
	cn = 3
	goto aS
az:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy + 1
bg:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	cC = b + 136
	O = af
	F = aK
	cD = 2
	goto aA
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	G = ag
	cN = 3
	Q = aM
	cO = b + 136
	goto aC
}
func Fn8247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eN, b, eO, aQ, aR, bI, eP, eQ, H, at, eR, eS, eT, au, bJ int32
	var R, bK, q, eU, aS, I, eV, bL, aT, av, eW, eX, eY, bM, bN, bO int32
	var aU, bP, eZ, aw, i, j, bQ, bR, e0, aV, e1, S, bS, bT, e2, e3 int32
	var e4, bU, y, e5, e6, ax, aW, bV, bW, bX, bY, bZ, T, b0, b1, U int32
	var ay, b2, b3, b4, b5, b6, az, b7, b8, b9, ca, cb, cc, aA, cd, ce int32
	var F, cf, cg, V, ch, K, ci, c, z, cj, e7, aX, e8, W, ck, cl int32
	var e9, fa, fb, cm, g, cn, fc, aY, fd, X, co, cp, fe, ff, fg, cq int32
	var e, aZ, fh, fi, fj, Y, a0, a1, cr, cs, a2, a3, ct, a4, fk, a5 int32
	var cu, fl, cv, a6, cw, a7, a8, cx, cy, a9, cz, fm, n, aB, fn, fo int32
	var Z, cA, cB, cC, cD, fp, fq, aC, cE, cF, cG, cH, cI, cJ, ba, cK int32
	var aD, cL, cM, cN, cO, aE, cP, cQ, cR, cS, cT, cU, r, fr, bb, J int32
	var fs, cV, bc, cW, bd, cX, ft, aF, k, l, cY, fu, be, fv, aa, cZ int32
	var c0, fw, fx, fy, c1, A, fz, fA, bf, bg, c2, c3, c4, c5, L, ab int32
	var c6, c7, fB, c8, c9, da, db, ac, dc, aG, dd, de, df, dg, dh, di int32
	var G, dj, dk, N, dl, ad, dm, s, d, dn, fC, bh, fD, ae, do, dp int32
	var fE, fF, fG, dq, h, dr, fH, bi, fI, af, ds, dt, fJ, fK, fL, du int32
	var f, bj, fM, fN, fO, ag, bk, bl, dv, dw, bm, bn, dx, bo, fP, bp int32
	var dy, fQ, dz, bq, dA, br, bs, dB, dC, bt, dD, fR, o, aH, fS, fT int32
	var ah, dE, dF, dG, dH, fU, fV, aI, dI, dJ, dK, dL, dM, dN, bu, dO int32
	var aJ, dP, dQ, dR, dS, aK, dT, dU, dV, dW, dX, dY, fW, aL, fX, fY int32
	var fZ, dZ, bv, f0, f1, ai, bw, bx, d0, d1, by, f2, f3, aj, d2, d3 int32
	var d4, O, d5, d6, d7, P, bz, ak, al, am, an, d8, aM, d9, ea, eb int32
	var ec, bA, ed, ee, ef, bB, ao, ap, aq, ar, eg, aN, eh, ei, ej, ek int32
	var bC, el, em, en, eo, ep, eq, er, es, et, t, u, v, w, x, eu int32
	var ev, ew, ex, ey, ez, eA, bD, bE, bF, bG, B, C, D, E, aO, eB int32
	var eC, eD, eE, eF, eG, eH, eI, Q, eJ, p, aP, eK, eL, eM, as int32
	var f4 int64
	_, _, _, _ = eT, eY, fq, fV
	bH = 0
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eO = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == bH {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto d
	}
	if aQ == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 15934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 95378
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, av+94797, b)
	a = m.M
d:
	eM = m.G1
	Fn8063(m, eM+15924, 25, eM+1558)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	bR = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[30])))
	aV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aV, e1)
	a = m.M
	if S == bQ {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		y = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bS + 1
	y = S
X:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G21
	if e5 == e6 {
		goto ax
	}
	bZ = 0
	T = y
	b0 = bK
	b1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	U = Fn8056(m, T, b0, b1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if U == 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	if az == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		p = U
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		p = U
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		as = p
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		as = p
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	as = p
	goto i
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
aC:
	eZ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aw = I
	i = eZ
	j = aU
	goto W
aD:
	if H == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
o:
	bK = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aS = eU
aE:
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	if I == 0 {
		goto aF
	}
	eV = m.G5
	if I != eV {
		goto aA
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bL != 0 {
		aS = bL
		goto aE
	}
	aT = 0
	aw = aT
	i = aT
	j = aT
	goto W
U:
	if l2 != 1 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto o
V:
	eP = m.G1
	eQ = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, aQ, eP+15934)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eQ < 0 {
		goto aD
	}
	if l2 != 0 {
		R = H
		goto o
	}
	if H != 0 {
		R = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 15934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 95378
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+94797, b+32)
	a = m.M
	goto d
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto V
e:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	if F != 0 {
		goto aI
	}
	cg = 0
	c = cg
	z = cg
p:
	cj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aX, e8)
	a = m.M
	if W == 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	g = W
Z:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30])))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[33])))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aY, fd)
	a = m.M
	if X == 0 {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	e = X
aa:
	aZ = 0
	if c == g {
		Z = aZ
		goto j
	}
	if c == e {
		Z = aZ
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto ab
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fj&64 == 0 {
		goto ab
	}
	if g == 0 {
		goto aL
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 != 0 {
		goto aM
	}
	a1 = c
aN:
	if a1 == 0 {
		goto aO
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cr != g {
		a1 = cr
		goto aN
	}
	n = Y
a:
	aB = n
q:
	Z = base.B2i32(aB == 0)
j:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if F == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fp == z {
		goto ae
	}
	fq = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if Z == ba {
		goto aP
	}
	cK = 0
	ao = cK
	ap = ba
	aq = cK
	ar = 42
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aw
	if aN == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bC = 0
	if i == bC {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	en = 0
	if em != 0 {
		t = ao
		u = ap
		v = en
		w = aq
		x = ar
		goto f
	}
	eo = ao
	ep = ap
	eq = en
	er = i
	es = aq
	et = ar
aR:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = eo
	u = ep
	v = eq
	w = es
	x = et
f:
	if u == 0 {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		B = v
		C = t
		D = w
		E = x
		goto g
	}
	ew = t
	ex = u
	ey = v
	ez = w
	eA = x
aS:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bD = ew
	bE = ey
	bF = ez
	bG = eA
af:
	B = bE
	C = bD
	D = bF
	E = bG
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		Q = E
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		Q = E
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		Q = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = E
h:
	eJ = m.G1
	Fn8063(m, eJ+15924, Q, eJ+1558)
	a = m.M
	p = 0
	goto c
aw:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aT
	}
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bT, e3)
	a = m.M
	if e4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bU = Fn8070(m, aV)
	a = m.M
	if bU == 0 {
		goto e
	}
	y = bU
	goto X
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bW + 1
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = ax
	T = aW
	b0 = b + 64
	b1 = 2
	goto ay
az:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
aW:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		c = V
		z = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ci + 1
	c = V
	z = K
	goto p
z:
	ao = F
	ap = c
	aq = bB
	ar = 43
	goto aQ
ah:
	bB = 0
	goto z
aJ:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aX
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cl, fa)
	a = m.M
	if fb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cm = Fn8070(m, aX)
	a = m.M
	if cm == 0 {
		goto ah
	}
	g = cm
	goto Z
aK:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aY
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		bB = g
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cq = Fn8070(m, aY)
	a = m.M
	if cq == 0 {
		bB = g
		goto z
	}
	e = cq
	goto aa
ab:
	fn = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fn != 0 {
		Z = aZ
		goto j
	}
	fo = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fo == 0)
	goto j
aL:
	cv = 1
	if c == e {
		n = cv
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cw {
		goto a0
	}
	aB = 0
	goto q
aO:
	fk = m.G18
	if g == fk {
		n = Y
		goto a
	}
	a5 = c
a1:
	if a5 == 0 {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cu != e {
		a5 = cu
		goto a1
	}
	n = Y
	goto a
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if !(1 <= cs) {
		aB = 0
		goto q
	}
	a2 = a0 + 16
	a3 = cs + -1
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = base.B2i32(ct == g) | base.B2i32(ct == e)
	if a4 != 0 {
		n = a4
		goto a
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto a3
	}
	n = a4
	goto a
a2:
	fl = m.G18
	aB = base.B2i32(e == fl)
	goto q
aZ:
	a9 = c
a4:
	if a9 == 0 {
		goto a5
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cz != e {
		a9 = cz
		goto a4
	}
	n = cv
	goto a
a0:
	a7 = a6 + 16
	a8 = cw + -1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = base.B2i32(cx == e)
	if cx == e {
		n = cy
		goto a
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a6
	}
	n = cy
	goto a
a5:
	fm = m.G18
	n = base.B2i32(e == fm)
	goto a
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cL
	if aD == cL {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aw
	if aE == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bb = fr
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto a8
	}
	fs = m.G5
	if J != fs {
		goto a9
	}
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cV != 0 {
		bb = cV
		goto a7
	}
	bc = 0
	aF = bc
	k = bc
	l = bc
ba:
	cY = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[30])))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[34])))
	fv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fu, be, fv)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		A = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ + 1
	A = aa
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fA = m.G21
	if fz == fA {
		goto bc
	}
	L = 0
	ab = A
	c6 = -2147483647
	c7 = bK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fB = Fn8056(m, ab, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	if L == 0 {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	if aG == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		p = ac
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		p = ac
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cX + 1
bf:
	ft = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aF = J
	k = ft
	l = bd
	goto ba
F:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if G != 0 {
		goto bg
	}
	dk = 0
	s = dk
	d = dk
I:
	dn = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[30])))
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[32])))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bh, fD)
	a = m.M
	if ae == 0 {
		goto bh
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		h = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
	h = ae
ak:
	dr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33])))
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bi, fI)
	a = m.M
	if af == 0 {
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		f = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ds + 1
	f = af
al:
	bj = 0
	if d == h {
		ah = bj
		goto k
	}
	if d == f {
		ah = bj
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if -1 < fN {
		goto am
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fO&64 == 0 {
		goto am
	}
	if h == 0 {
		goto bj
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bk != 0 {
		goto bk
	}
	bl = d
bl:
	if bl == 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dv != h {
		bl = dv
		goto bl
	}
	o = ag
b:
	aH = o
J:
	ah = base.B2i32(aH == 0)
k:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if G == 0 {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if fU == s {
		goto ap
	}
	fV = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aI == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if ah == bu {
		goto bn
	}
	dO = 0
	ak = dO
	al = bu
	am = dO
	an = 47
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aF
	if aM == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bA = 0
	if k == bA {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	ef = 0
	if ee != 0 {
		t = ak
		u = al
		v = am
		w = ef
		x = an
		goto f
	}
	eo = ak
	ep = al
	eq = am
	er = k
	es = ef
	et = an
	goto aR
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bp
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c0, fx)
	a = m.M
	if fy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c1 = Fn8070(m, be)
	a = m.M
	if c1 == 0 {
		goto F
	}
	A = c1
	goto ai
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bq:
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	L = bg
	ab = bf
	c6 = 2
	c7 = b + 64
	goto bd
bg:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dl + 1
bs:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		s = ad
		d = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm + 1
	s = ad
	d = N
	goto I
P:
	ak = s
	al = G
	am = bz
	an = 48
	goto bo
ar:
	bz = 0
	goto P
bh:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bt
	}
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, dp, fF)
	a = m.M
	if fG == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	dq = Fn8070(m, bh)
	a = m.M
	if dq == 0 {
		goto ar
	}
	h = dq
	goto ak
bi:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bu
	}
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dt, fK)
	a = m.M
	if fL == 0 {
		bz = h
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	du = Fn8070(m, bi)
	a = m.M
	if du == 0 {
		bz = h
		goto P
	}
	f = du
	goto al
am:
	fS = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if fS != 0 {
		ah = bj
		goto k
	}
	fT = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(fT == 0)
	goto k
bj:
	dz = 1
	if d == f {
		o = dz
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bq == 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dA {
		goto bw
	}
	aH = 0
	goto J
bm:
	fP = m.G18
	if h == fP {
		o = ag
		goto b
	}
	bp = d
bx:
	if bp == 0 {
		goto by
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dy != f {
		bp = dy
		goto bx
	}
	o = ag
	goto b
bk:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dw) {
		aH = 0
		goto J
	}
	bm = bk + 16
	bn = dw + -1
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dx == h) | base.B2i32(dx == f)
	if bo != 0 {
		o = bo
		goto b
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bz
	}
	o = bo
	goto b
by:
	fQ = m.G18
	aH = base.B2i32(f == fQ)
	goto J
bv:
	bt = d
bA:
	if bt == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dD != f {
		bt = dD
		goto bA
	}
	o = dz
	goto b
bw:
	br = bq + 16
	bs = dA + -1
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = base.B2i32(dB == f)
	if dB == f {
		o = dC
		goto b
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bC
	}
	o = dC
	goto b
bB:
	fR = m.G18
	o = base.B2i32(f == fR)
	goto b
bn:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dP
	if aJ == dP {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF
	if aK == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fW = m.G1
	aL = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 51
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[35])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fZ = m.G20
	if fY != fZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
bE:
	bv = 51
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[36])))
	ai = Fn8250(m, b+76, f1)
	a = m.M
	if ai != 0 {
		goto bF
	}
	bw = 0
	B = bw
	C = bw
	D = bw
	E = bv
	goto g
bD:
	dZ = Fn8249(m, aL, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ != 0 {
		goto bE
	}
	Q = 51
	goto h
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	f2 = m.G24
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aj = Fn8056(m, f3, b+68, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	if aj == 0 {
		d4 = 0
		B = by
		C = d4
		D = d4
		E = bv
		goto g
	}
	O = 0
	Fn8097(m, aj, O, O, O)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		B = O
		C = O
		D = O
		E = bv
		goto g
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	d7 = 51
	P = 0
	if d6 != 0 {
		B = P
		C = P
		D = P
		E = d7
		goto g
	}
	ew = P
	ex = aj
	ey = P
	ez = P
	eA = d7
	goto aS
}
func Fn8258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eN, b, eO, aQ, aR, bI, eP, eQ, H, at, eR, eS, eT, au, bJ int32
	var R, bK, q, eU, aS, I, eV, bL, aT, av, eW, eX, eY, bM, bN, bO int32
	var aU, bP, eZ, aw, i, j, bQ, bR, e0, aV, e1, S, bS, bT, e2, e3 int32
	var e4, bU, y, e5, e6, ax, aW, bV, bW, bX, bY, bZ, T, b0, b1, U int32
	var ay, b2, b3, b4, b5, b6, az, b7, b8, b9, ca, cb, cc, aA, cd, ce int32
	var F, cf, cg, V, ch, K, ci, c, z, cj, e7, aX, e8, W, ck, cl int32
	var e9, fa, fb, cm, g, cn, fc, aY, fd, X, co, cp, fe, ff, fg, cq int32
	var e, aZ, fh, fi, fj, Y, a0, a1, cr, cs, a2, a3, ct, a4, fk, a5 int32
	var cu, fl, cv, a6, cw, a7, a8, cx, cy, a9, cz, fm, n, aB, fn, fo int32
	var Z, cA, cB, cC, cD, fp, fq, aC, cE, cF, cG, cH, cI, cJ, ba, cK int32
	var aD, cL, cM, cN, cO, aE, cP, cQ, cR, cS, cT, cU, r, fr, bb, J int32
	var fs, cV, bc, cW, bd, cX, ft, aF, k, l, cY, fu, be, fv, aa, cZ int32
	var c0, fw, fx, fy, c1, A, fz, fA, bf, bg, c2, c3, c4, c5, L, ab int32
	var c6, c7, fB, c8, c9, da, db, ac, dc, aG, dd, de, df, dg, dh, di int32
	var G, dj, dk, N, dl, ad, dm, s, d, dn, fC, bh, fD, ae, do, dp int32
	var fE, fF, fG, dq, h, dr, fH, bi, fI, af, ds, dt, fJ, fK, fL, du int32
	var f, bj, fM, fN, fO, ag, bk, bl, dv, dw, bm, bn, dx, bo, fP, bp int32
	var dy, fQ, dz, bq, dA, br, bs, dB, dC, bt, dD, fR, o, aH, fS, fT int32
	var ah, dE, dF, dG, dH, fU, fV, aI, dI, dJ, dK, dL, dM, dN, bu, dO int32
	var aJ, dP, dQ, dR, dS, aK, dT, dU, dV, dW, dX, dY, fW, aL, fX, fY int32
	var fZ, dZ, bv, f0, f1, ai, bw, bx, d0, d1, by, f2, f3, aj, d2, d3 int32
	var d4, O, d5, d6, d7, P, bz, ak, al, am, an, d8, aM, d9, ea, eb int32
	var ec, bA, ed, ee, ef, bB, ao, ap, aq, ar, eg, aN, eh, ei, ej, ek int32
	var bC, el, em, en, eo, ep, eq, er, es, et, t, u, v, w, x, eu int32
	var ev, ew, ex, ey, ez, eA, bD, bE, bF, bG, B, C, D, E, aO, eB int32
	var eC, eD, eE, eF, eG, eH, eI, Q, eJ, p, aP, eK, eL, eM, as int32
	var f4 int64
	_, _, _, _ = eT, eY, fq, fV
	bH = 0
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eO = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == bH {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto d
	}
	if aQ == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 61171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 95378
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, av+94797, b)
	a = m.M
d:
	eM = m.G1
	Fn8063(m, eM+61161, 83, eM+1558)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
W:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	bR = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[30])))
	aV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[37])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aV, e1)
	a = m.M
	if S == bQ {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		y = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bS + 1
	y = S
X:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G21
	if e5 == e6 {
		goto ax
	}
	bZ = 0
	T = y
	b0 = bK
	b1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	U = Fn8056(m, T, b0, b1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if U == 0 {
		goto az
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw
	if az == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		p = U
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		p = U
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		as = p
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		as = p
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	as = p
	goto i
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
aC:
	eZ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aw = I
	i = eZ
	j = aU
	goto W
aD:
	if H == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
o:
	bK = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aS = eU
aE:
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	if I == 0 {
		goto aF
	}
	eV = m.G5
	if I != eV {
		goto aA
	}
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bL != 0 {
		aS = bL
		goto aE
	}
	aT = 0
	aw = aT
	i = aT
	j = aT
	goto W
U:
	if l2 != 1 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	R = au
	goto o
V:
	eP = m.G1
	eQ = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, aQ, eP+61171)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eQ < 0 {
		goto aD
	}
	if l2 != 0 {
		R = H
		goto o
	}
	if H != 0 {
		R = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 61171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 95378
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+94797, b+32)
	a = m.M
	goto d
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto V
e:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	if F != 0 {
		goto aI
	}
	cg = 0
	c = cg
	z = cg
p:
	cj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aX, e8)
	a = m.M
	if W == 0 {
		goto aJ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	g = W
Z:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30])))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[33])))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aY, fd)
	a = m.M
	if X == 0 {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = co + 1
	e = X
aa:
	aZ = 0
	if c == g {
		Z = aZ
		goto j
	}
	if c == e {
		Z = aZ
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto ab
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fj&64 == 0 {
		goto ab
	}
	if g == 0 {
		goto aL
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a0 != 0 {
		goto aM
	}
	a1 = c
aN:
	if a1 == 0 {
		goto aO
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cr != g {
		a1 = cr
		goto aN
	}
	n = Y
a:
	aB = n
q:
	Z = base.B2i32(aB == 0)
j:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if F == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fp == z {
		goto ae
	}
	fq = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aC == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if Z == ba {
		goto aP
	}
	cK = 0
	ao = cK
	ap = ba
	aq = cK
	ar = 105
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aw
	if aN == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bC = 0
	if i == bC {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		t = ao
		u = ap
		v = bC
		w = aq
		x = ar
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	en = 0
	if em != 0 {
		t = ao
		u = ap
		v = en
		w = aq
		x = ar
		goto f
	}
	eo = ao
	ep = ap
	eq = en
	er = i
	es = aq
	et = ar
aR:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	t = eo
	u = ep
	v = eq
	w = es
	x = et
f:
	if u == 0 {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		bD = t
		bE = v
		bF = w
		bG = x
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		B = v
		C = t
		D = w
		E = x
		goto g
	}
	ew = t
	ex = u
	ey = v
	ez = w
	eA = x
aS:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	bD = ew
	bE = ey
	bF = ez
	bG = eA
af:
	B = bE
	C = bD
	D = bF
	E = bG
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if B == 0 {
		Q = E
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		Q = E
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		Q = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = E
h:
	eJ = m.G1
	Fn8063(m, eJ+61161, Q, eJ+1558)
	a = m.M
	p = 0
	goto c
aw:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aT
	}
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bT, e3)
	a = m.M
	if e4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bU = Fn8070(m, aV)
	a = m.M
	if bU == 0 {
		goto e
	}
	y = bU
	goto X
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bW {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bW + 1
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = ax
	T = aW
	b0 = b + 64
	b1 = 2
	goto ay
az:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
aW:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ci {
		c = V
		z = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ci + 1
	c = V
	z = K
	goto p
z:
	ao = F
	ap = c
	aq = bB
	ar = 106
	goto aQ
ah:
	bB = 0
	goto z
aJ:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aX
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cl, fa)
	a = m.M
	if fb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cm = Fn8070(m, aX)
	a = m.M
	if cm == 0 {
		goto ah
	}
	g = cm
	goto Z
aK:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aY
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		bB = g
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cq = Fn8070(m, aY)
	a = m.M
	if cq == 0 {
		bB = g
		goto z
	}
	e = cq
	goto aa
ab:
	fn = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fn != 0 {
		Z = aZ
		goto j
	}
	fo = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fo == 0)
	goto j
aL:
	cv = 1
	if c == e {
		n = cv
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aZ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cw {
		goto a0
	}
	aB = 0
	goto q
aO:
	fk = m.G18
	if g == fk {
		n = Y
		goto a
	}
	a5 = c
a1:
	if a5 == 0 {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cu != e {
		a5 = cu
		goto a1
	}
	n = Y
	goto a
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if !(1 <= cs) {
		aB = 0
		goto q
	}
	a2 = a0 + 16
	a3 = cs + -1
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = base.B2i32(ct == g) | base.B2i32(ct == e)
	if a4 != 0 {
		n = a4
		goto a
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto a3
	}
	n = a4
	goto a
a2:
	fl = m.G18
	aB = base.B2i32(e == fl)
	goto q
aZ:
	a9 = c
a4:
	if a9 == 0 {
		goto a5
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cz != e {
		a9 = cz
		goto a4
	}
	n = cv
	goto a
a0:
	a7 = a6 + 16
	a8 = cw + -1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = base.B2i32(cx == e)
	if cx == e {
		n = cy
		goto a
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a6
	}
	n = cy
	goto a
a5:
	fm = m.G18
	n = base.B2i32(e == fm)
	goto a
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cL
	if aD == cL {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aw
	if aE == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bb = fr
a7:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto a8
	}
	fs = m.G5
	if J != fs {
		goto a9
	}
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cV != 0 {
		bb = cV
		goto a7
	}
	bc = 0
	aF = bc
	k = bc
	l = bc
ba:
	cY = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[30])))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[38])))
	fv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fu, be, fv)
	a = m.M
	if aa == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		A = aa
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ + 1
	A = aa
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fA = m.G21
	if fz == fA {
		goto bc
	}
	L = 0
	ab = A
	c6 = -2147483647
	c7 = bK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fB = Fn8056(m, ab, c7, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	if L == 0 {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	if aG == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		p = ac
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		p = ac
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cX + 1
bf:
	ft = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aF = J
	k = ft
	l = bd
	goto ba
F:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if G != 0 {
		goto bg
	}
	dk = 0
	s = dk
	d = dk
I:
	dn = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[30])))
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[32])))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bh, fD)
	a = m.M
	if ae == 0 {
		goto bh
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		h = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
	h = ae
ak:
	dr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33])))
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bi, fI)
	a = m.M
	if af == 0 {
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		f = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ds + 1
	f = af
al:
	bj = 0
	if d == h {
		ah = bj
		goto k
	}
	if d == f {
		ah = bj
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if -1 < fN {
		goto am
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fO&64 == 0 {
		goto am
	}
	if h == 0 {
		goto bj
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bk != 0 {
		goto bk
	}
	bl = d
bl:
	if bl == 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dv != h {
		bl = dv
		goto bl
	}
	o = ag
b:
	aH = o
J:
	ah = base.B2i32(aH == 0)
k:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if G == 0 {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if fU == s {
		goto ap
	}
	fV = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aI == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if ah == bu {
		goto bn
	}
	dO = 0
	ak = dO
	al = bu
	am = dO
	an = 110
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aF
	if aM == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bA = 0
	if k == bA {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		t = ak
		u = al
		v = am
		w = bA
		x = an
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	ef = 0
	if ee != 0 {
		t = ak
		u = al
		v = am
		w = ef
		x = an
		goto f
	}
	eo = ak
	ep = al
	eq = am
	er = k
	es = ef
	et = an
	goto aR
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bp
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c0, fx)
	a = m.M
	if fy == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c1 = Fn8070(m, be)
	a = m.M
	if c1 == 0 {
		goto F
	}
	A = c1
	goto ai
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bq:
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	L = bg
	ab = bf
	c6 = 2
	c7 = b + 64
	goto bd
bg:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dl + 1
bs:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		s = ad
		d = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm + 1
	s = ad
	d = N
	goto I
P:
	ak = s
	al = G
	am = bz
	an = 111
	goto bo
ar:
	bz = 0
	goto P
bh:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bt
	}
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, dp, fF)
	a = m.M
	if fG == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	dq = Fn8070(m, bh)
	a = m.M
	if dq == 0 {
		goto ar
	}
	h = dq
	goto ak
bi:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bu
	}
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dt, fK)
	a = m.M
	if fL == 0 {
		bz = h
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	du = Fn8070(m, bi)
	a = m.M
	if du == 0 {
		bz = h
		goto P
	}
	f = du
	goto al
am:
	fS = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if fS != 0 {
		ah = bj
		goto k
	}
	fT = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(fT == 0)
	goto k
bj:
	dz = 1
	if d == f {
		o = dz
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bq == 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dA {
		goto bw
	}
	aH = 0
	goto J
bm:
	fP = m.G18
	if h == fP {
		o = ag
		goto b
	}
	bp = d
bx:
	if bp == 0 {
		goto by
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dy != f {
		bp = dy
		goto bx
	}
	o = ag
	goto b
bk:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dw) {
		aH = 0
		goto J
	}
	bm = bk + 16
	bn = dw + -1
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dx == h) | base.B2i32(dx == f)
	if bo != 0 {
		o = bo
		goto b
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bz
	}
	o = bo
	goto b
by:
	fQ = m.G18
	aH = base.B2i32(f == fQ)
	goto J
bv:
	bt = d
bA:
	if bt == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dD != f {
		bt = dD
		goto bA
	}
	o = dz
	goto b
bw:
	br = bq + 16
	bs = dA + -1
bC:
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = base.B2i32(dB == f)
	if dB == f {
		o = dC
		goto b
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bC
	}
	o = dC
	goto b
bB:
	fR = m.G18
	o = base.B2i32(f == fR)
	goto b
bn:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dP
	if aJ == dP {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF
	if aK == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fW = m.G1
	aL = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aL == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 114
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[35])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fZ = m.G20
	if fY != fZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
bE:
	bv = 114
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[39])))
	ai = Fn8250(m, b+76, f1)
	a = m.M
	if ai != 0 {
		goto bF
	}
	bw = 0
	B = bw
	C = bw
	D = bw
	E = bv
	goto g
bD:
	dZ = Fn8249(m, aL, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ != 0 {
		goto bE
	}
	Q = 114
	goto h
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	f2 = m.G24
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aj = Fn8056(m, f3, b+68, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	if aj == 0 {
		d4 = 0
		B = by
		C = d4
		D = d4
		E = bv
		goto g
	}
	O = 0
	Fn8097(m, aj, O, O, O)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		B = O
		C = O
		D = O
		E = bv
		goto g
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	d7 = 114
	P = 0
	if d6 != 0 {
		B = P
		C = P
		D = P
		E = d7
		goto g
	}
	ew = P
	ex = aj
	ey = P
	ez = P
	eA = d7
	goto aS
}
func Fn8422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, a0, dH, aa, a1, ax, a2, ay, a3, dI, dJ, az, a4, aA, a5 int32
	var ab, dK, dL, dM, dN, dO, a6, aB, aC, a7, dP, a8, a9, aD, C, D int32
	var dQ, dR, dS, dT, ba, e, c, aE, dU, bb, dV, bc, dW, dX, y, bd int32
	var be, bf, bg, bh, aF, dY, dZ, bi, bj, d0, d1, bk, d2, bl, d3, bm int32
	var d4, d5, q, bn, bo, bp, bq, br, d6, d7, bs, K, bt, bu, bv, bw int32
	var r, d8, aG, z, d9, bx, aH, by, aI, bz, ea, h, A, i, bA, eb int32
	var ec, L, bB, bC, bD, bE, bF, bG, bH, bI, bJ, s, aJ, bK, E, bL int32
	var F, bM, p, f, bN, ed, aK, ee, N, bO, bP, ef, eg, eh, bQ, g int32
	var ei, ej, ek, el, bR, em, bS, aL, bT, aM, aN, bU, bV, aO, bW, en int32
	var O, bX, aP, aQ, bY, eo, bZ, aR, G, ep, eq, er, ac, aS, b0, aT int32
	var b1, es, b2, aU, b3, et, b4, P, aV, eu, ad, b5, b6, ev, ew, ae int32
	var b7, b8, b9, ca, cb, cc, aW, cd, ce, ex, ey, Q, cf, cg, af, ch int32
	var ci, cj, ag, ck, cl, cm, ah, cn, co, cp, ai, cq, cr, cs, ct, cu int32
	var cv, cw, cx, d, cy, cz, ez, aX, eA, R, cA, cB, eB, eC, eD, cC int32
	var aY, cD, t, cE, eE, eF, cF, S, cG, cH, cI, eG, eH, aj, ak, cJ int32
	var cK, cL, cM, T, cN, H, cO, j, cP, cQ, cR, cS, cT, cU, u, cV int32
	var cW, eI, cX, eJ, cY, eK, eL, B, cZ, eM, c0, c1, c2, c3, I, J int32
	var eN, c4, eO, c5, eP, eQ, o, c6, c7, c8, c9, eR, eS, eT, eU, U int32
	var da, db, dc, aZ, dd, al, de, df, dg, dh, di, dj, dk, k, l, n int32
	var dl, am, an, ao, ap, dm, dn, v, w, x, aq, do, dp, ar, dq, dr int32
	var ds, V, W, X, dt, du, dv, dw, as, dx, dy, at, dz, dA, Y, au int32
	var eV, eW, eX, av, dB, dC, aw, dD, dE, dF, Z int32
	var eY int64
	_, _, _ = dM, ew, eX
	dG = m.G0
	b = dG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dH
	eY = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY
	if l3 == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto K
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto L
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 47603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 24961
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ab+94797, b)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	dF = m.G1
	Fn8063(m, dF+47585, 1153, dF+1558)
	a = m.M
	Z = 0
j:
	m.G0 = b + 96
	return Z
h:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 47603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 24961
	eV = m.G10
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, au+94797, b+32)
	a = m.M
	goto h
am:
	Y = C + 2
	goto d
an:
	Y = C + 3
	goto d
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	dU = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[42])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bc == aE {
		goto ao
	}
	dW = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	y = dW
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y != 0 {
		goto aq
	}
	bd = 0
	v = bd
	w = bd
	x = 1162
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	ds = m.G1
	Fn8063(m, ds+47585, x, ds+1558)
	a = m.M
	V = 0
	W = v
	X = w
ar:
	if X == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		Z = V
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		Z = V
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		Z = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = V
	goto j
M:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aD = l2
		goto as
	}
	aB = l2
	aC = b + 72 + l2<<2
	a7 = a6
at:
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dP == 0 {
		Y = aB
		goto d
	}
	a8 = aB + 1
	a9 = a7 + -1
	if a9 != 0 {
		aB = a8
		aC = aC + 4
		a7 = a9
		goto at
	}
	aD = a8
as:
	if uint32(l2+1) < 3 {
		goto k
	}
	C = aD
	D = b + 72 + aD<<2
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if dQ == 0 {
		Y = C
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dR != 0 {
		goto av
	}
	Y = C + 1
	goto d
aj:
	dN = m.G1
	dO = Fn8248(m, l3, a1, b+56, b+72, l2, aa, dN+47603)
	a = m.M
	if dO < 0 {
		goto h
	}
	goto M
K:
	if l2 != 2 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto k
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	dI = m.G1
	dJ = Fn8248(m, l3, a1, b+56, b+72, l2, aa, dI+47603)
	a = m.M
	if dJ < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto L
av:
	dS = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dS == 0 {
		goto am
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dT == 0 {
		goto an
	}
	ba = C + 4
	if ba != 2 {
		C = ba
		D = D + 16
		goto au
	}
	goto k
ao:
	dX = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	y = dX
	goto ap
aq:
	be = 0
	bf = m.Env.PySequence_Contains(m, y, e)
	a = m.M
	if be <= bf {
		goto aA
	}
	k = be
	l = 0
	n = 1162
a:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dl == 0 {
		v = k
		w = l
		x = n
		goto c
	}
	am = dl
	an = k
	ao = l
	ap = n
aB:
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		v = an
		w = ao
		x = ap
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		v = an
		w = ao
		x = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = an
	w = ao
	x = ap
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if bf != 0 {
		I = aF
		J = aF
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+87)))
	if dZ&1 == 0 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
aD:
	bj = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[43])))
	bk = Fn8341(m, d1, e)
	a = m.M
	if bj <= bk {
		goto aE
	}
	k = bj
	l = e
	n = 1165
	goto a
s:
	dd = *(*int32)(unsafe.Add(a, uint32(r)+92))
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = A
	if al == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	di = 0
	if i == di {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	k = di
	l = 0
	n = aZ
	goto a
l:
	eN = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[42])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if c5 == 0 {
		goto aF
	}
	eP = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	o = eP
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto aH
	}
	v = I
	w = J
	x = 1177
	goto c
b:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[31])))
	eA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aX, eA)
	a = m.M
	if R == cy {
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	t = R
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cF = 0
	S = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto O
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cI = 1175
	if S == 0 {
		k = cF
		l = d
		n = cI
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eH = m.G21
	if eG == eH {
		goto aM
	}
	T = t
	cN = b + 60
	H = 0
	cO = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	j = Fn8056(m, T, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if H == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if j != 0 {
		goto aO
	}
	k = 0
	l = d
	n = cI
	goto a
aC:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aG = d8
aP:
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	if z == 0 {
		goto aQ
	}
	d9 = m.G5
	if z != d9 {
		goto aR
	}
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bx != 0 {
		aG = bx
		goto aP
	}
	aH = 0
	h = aH
	A = aH
	i = aH
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ec, b+56, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if L == 0 {
		goto aU
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	if h == bD {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if i == 0 {
		d = L
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		d = L
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ == 0 {
		cx = L
		goto S
	}
	d = L
	goto b
aE:
	if bk == 0 {
		goto T
	}
	d2 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[46])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bm == 0 {
		goto aV
	}
	d4 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	q = d4
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aX
	}
	v = 0
	w = e
	x = 1165
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bs = 0
	K = m.Env.PyObject_VectorcallMethod(m, d7, b+56, int32(-2147483646), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if K != 0 {
		goto aZ
	}
	k = bs
	l = e
	n = 1166
	goto a
aV:
	d5 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	q = d5
	goto aW
aX:
	bn = 0
	bo = Fn8294(m, e, q)
	a = m.M
	if !(bn <= bo) {
		am = q
		an = bn
		ao = e
		ap = 1165
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if bo != 0 {
		d = e
		goto b
	}
	goto T
aZ:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d = e
	goto b
aR:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = by + 1
a0:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bz + 1
a1:
	ea = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	h = aI
	A = z
	i = ea
	goto aS
S:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = cx
	goto b
aU:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto a2
	}
	bK = 0
	p = bK
	f = bK
z:
	bN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[30])))
	aK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aK, ee)
	a = m.M
	if N == 0 {
		goto a3
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		g = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
	g = N
X:
	if f == g {
		ad = 1
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+84))
	if -1 < ej {
		goto B
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ek&64 == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < bR {
		goto Y
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if em&64 == 0 {
		goto Y
	}
	bS = 1
	if f == g {
		O = bS
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aL == 0 {
		goto a4
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if 1 <= bT {
		goto a5
	}
	bX = 0
a6:
	ad = bX
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if s == 0 {
		goto aa
	}
	ev = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ev == p {
		goto aa
	}
	ew = m.Env.PyException_SetTraceback(m, s, p)
	a = m.M
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if ae == 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	if ad != 0 {
		goto a7
	}
	aZ = 1170
	goto s
a2:
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
a8:
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	if F == 0 {
		p = 0
		f = E
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		p = F
		f = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bM + 1
	p = F
	f = E
	goto z
a3:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto a9
	}
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bP, eg)
	a = m.M
	if eh == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bQ = Fn8070(m, aK)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto X
	}
ba:
	aZ = 1171
	goto s
B:
	eu = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ad = eu
	goto A
Y:
	if bR&67108864 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aP {
		goto bb
	}
	aV = 0
ab:
	ad = aV
	goto A
e:
	bX = O
	goto a6
a4:
	aO = f
bc:
	if aO == 0 {
		goto bd
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if bW != g {
		aO = bW
		goto bc
	}
	O = bS
	goto e
a5:
	aM = aL + 16
	aN = bT + -1
be:
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = base.B2i32(bU == g)
	if bU == g {
		O = bV
		goto e
	}
	if aN != 0 {
		aM = aM + 4
		aN = aN + -1
		goto be
	}
	O = bV
	goto e
bd:
	en = m.G18
	O = base.B2i32(g == en)
	goto e
bb:
	aQ = g + 16
	bY = aP
bf:
	eo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f == eo {
		goto bg
	}
	bZ = bY + -1
	if bZ != 0 {
		aQ = aQ + 4
		bY = bZ
		goto bf
	}
	aR = 0
bh:
	G = *(*int32)(unsafe.Add(a, uint32(g+16+aR<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if -1 < eq {
		goto f
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if er&64 == 0 {
		goto f
	}
	ac = 1
	if f == G {
		P = ac
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aS == 0 {
		goto bi
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if b0 < 1 {
		goto f
	}
	aT = aS + 16
	b1 = b0
bj:
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if es == G {
		P = ac
		goto g
	}
	b2 = b1 + -1
	if b2 == 0 {
		goto f
	}
	aT = aT + 4
	b1 = b2
	goto bj
bg:
	aV = 1
	goto ab
g:
	aV = P
	goto ab
bk:
	P = 0
	goto g
f:
	b4 = aR + 1
	if b4 != aP {
		aR = b4
		goto bh
	}
	goto bk
bi:
	aU = f
bl:
	if aU == 0 {
		goto bm
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if b3 != G {
		aU = b3
		goto bl
	}
	P = ac
	goto g
bm:
	et = m.G18
	if G == et {
		P = ac
		goto g
	}
	goto f
a7:
	cd = m.G1
	Fn8063(m, cd+47585, 1170, cd+1558)
	a = m.M
	Fn8261(m, r, b+84, b+88, b+92)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if Q == 0 {
		aZ = 1174
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == cj {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == cm {
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = A
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if ai == cq {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		d = Q
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		d = Q
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		d = Q
		goto b
	}
	cx = Q
	goto S
aI:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ad
	}
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cB, eC)
	a = m.M
	if eD != 0 {
		goto bo
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	cD = cC
bp:
	k = cD
	l = d
	n = 1175
	goto a
ad:
	aY = Fn8070(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	if aY != 0 {
		t = aY
		goto aK
	}
	cD = 0
	goto bp
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aM:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	T = ak
	cN = b + 56
	H = aj
	cO = 2
	goto aN
aO:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u == 0 {
		v = j
		w = d
		x = 1176
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	eI = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[42])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cY == 0 {
		goto bu
	}
	eK = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	B = eK
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	cZ = 1176
	if B == 0 {
		k = j
		l = d
		n = cZ
		goto a
	}
	eM = m.Env.PyObject_SetItem(m, B, e, u)
	a = m.M
	if eM < 0 {
		k = j
		l = d
		n = cZ
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		I = j
		J = d
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		I = j
		J = d
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	I = j
	J = d
	goto l
bu:
	eL = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	B = eL
	goto bv
aF:
	eQ = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	o = eQ
	goto aG
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+56))
	if c8 == 0 {
		goto ag
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == 0 {
		goto ag
	}
	eR = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	U = eR
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U != 0 {
		goto bw
	}
	k = I
	l = J
	n = 1177
	goto a
ag:
	if c7 == 0 {
		goto bx
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if eS != 0 {
		eT = Fn8423(m, o, e)
		a = m.M
		U = eT
		goto ah
	}
bx:
	eU = Fn8424(m, o, e)
	a = m.M
	U = eU
	goto ah
bw:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	V = U
	W = I
	X = J
	goto ar
}
func Fn9930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a0, b, a1, D, E, L, a2, a3, i, w, a4, a5, a6, x, N int32
	var f, O, a7, F, a8, q, P, y, a9, ba, bb, Q, R, S, bc, bd int32
	var be, T, c, bf, U, bg, V, bh, bi, d, z, W, bj, G, bk, r int32
	var X, Y, bl, bm, bn, Z, e, bo, bp, H, I, aa, ab, ac, ad, o int32
	var s, ae, af, ag, j, ah, ai, aj, ak, bq, br, A, k, al, am, an int32
	var ao, bs, ap, J, bt, aq, ar, l, t, u, as, at, g, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, bu, aE, bv, aF, bw, bx, aG, B, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, h, n, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, p, C, aX, aY, aZ, v int32
	var by int64
	_, _ = a6, bb
	K = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a1 = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == K {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 95378
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+94797, b)
	a = m.M
b:
	aZ = m.G1
	Fn9890(m, aZ+69751, 18, aZ+981)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		v = p
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		v = p
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		v = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto c
a:
	aW = m.G1
	Fn9890(m, aW+69751, 19, aW+981)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[52])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if V == 0 {
		goto A
	}
	bh = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	d = bh
B:
	z = 0
	if d == z {
		h = z
		n = c
		goto d
	}
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bj, G, bk)
	a = m.M
	if r == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	e = r
m:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = m.G21
	if bo == bp {
		goto D
	}
	o = 0
	s = e
	ae = b + 68
	af = -2147483648
E:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	j = Fn9893(m, s, ae, af)
	a = m.M
	if o == ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if j != 0 {
		goto F
	}
	h = 0
	n = c
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if d == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if h == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto a
	}
	aV = h
G:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto a
H:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto I
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, S, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	T = Fn9892(m, F)
	a = m.M
	if T == 0 {
		goto a
	}
	c = T
	goto f
J:
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
i:
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	F = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if q == 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		c = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	c = q
	goto f
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	f = x
	goto i
l:
	a2 = m.G1
	a3 = Fn9931(m, l3, l1+l2<<2, b+64, b+60, l2, D, a2+74495)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		f = i
		goto i
	}
	if i != 0 {
		f = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 95378
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+94797, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
A:
	bi = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	d = bi
	goto B
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto M
	}
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, Y, bm)
	a = m.M
	if bn == 0 {
		h = z
		n = c
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Z = Fn9892(m, G)
	a = m.M
	if Z == 0 {
		h = z
		n = c
		goto d
	}
	e = Z
	goto m
D:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	o = I
	s = H
	ae = b + 64
	af = 1
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G21
	if bq != br {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[54])))
	if ap == 0 {
		goto S
	}
	ar = b + 64
	l = ap
	t = A
	u = k
	as = 2
T:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
U:
	g = m.Env.PyObject_Vectorcall(m, t, ar, as, l)
	a = m.M
	if u == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if g == 0 {
		goto a
	}
	bu = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if aF == 0 {
		goto V
	}
	bw = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, f, aE, g)
	a = m.M
	aG = bw
W:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG < 0 {
		goto X
	}
	if 1073741823 < B {
		goto v
	}
	aH = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		p = aI
		goto e
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	p = aK
	goto e
w:
	h = j
	n = aO
	goto d
S:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aO = A
	goto w
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[54])))
	if aq == J {
		aO = c
		goto w
	}
	ar = b + 68
	l = aq
	t = c
	u = J
	as = -2147483647
	goto T
V:
	bx = m.Env.PyObject_SetAttr(m, f, aE, g)
	a = m.M
	aG = bx
	goto W
X:
	if 1073741823 < B {
		goto a
	}
	aL = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL == 0 {
		aV = g
		goto G
	}
	goto a
	goto a
}
func Fn10183(m *base.Module) int32 {
	a := m.M
	var aU, b, X, c, R, aV, aW, aX, aY, aZ, Y, S, a0, a1, a2, a3 int32
	var a4, Z, E, a5, aa, a6, a7, a8, a9, ab, F, ba, ac, bb, bc, bd int32
	var be, ad, T, bf, bg, bh, bi, bj, ae, G, bk, bl, bm, bn, bo, bp int32
	var af, n, bq, br, bs, bt, bu, bv, bw, bx, ag, o, by, bz, bA, bB int32
	var bC, bD, bE, bF, ah, f, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ai int32
	var H, bP, bQ, bR, bS, bT, bU, aj, I, bV, bW, bX, bY, bZ, b0, ak int32
	var d, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, al, g, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, am, p, ck, cl, cm, cn, co, cp, cq, cr int32
	var an, q, cs, ct, cu, cv, cw, cx, cy, cz, ao, r, cA, cB, cC, cD int32
	var cE, cF, cG, cH, ap, s, cI, cJ, cK, cL, cM, cN, cO, cP, aq, J int32
	var cQ, cR, cS, cT, cU, cV, ar, t, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var as, u, c4, c5, c6, c7, c8, c9, da, db, at, v, dc, dd, de, df int32
	var dg, dh, di, dj, au, w, dk, dl, dm, dn, do, dp, dq, dr, av, K int32
	var ds, dt, du, dv, dw, dx, aw, h, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, ax, L, dH, dI, dJ, dK, dL, dM, ay, i, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, az, N, dW, dX, dY, dZ, d0, d1, aA, j, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, aB, x, eb, ec, ed, ee, ef, eg, eh int32
	var ei, aC, k, ej, ek, el, em, en, eo, ep, eq, er, aD, y, es, et int32
	var eu, ev, ew, ex, ey, ez, aE, e, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, aF, z, eK, eL, eM, eN, eO, eP, eQ, eR, aG, O, eS, eT int32
	var eU, eV, eW, eX, aH, l, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aI int32
	var P, e7, e8, e9, fa, fb, fc, aJ, A, fd, fe, ff, fg, fh, fi, fj int32
	var fk, aK, B, fl, fm, fn, fo, fp, fq, fr, fs, aL, C, ft, fu, fv int32
	var fw, fx, fy, fz, fA, aM, D, fB, fC, fD, fE, fF, fG, fH, fI, aN int32
	var Q, fJ, fK, fL, fM, fN, fO, aO, aP, aQ, V, aR, W, aS, aT, U int32
	aU = m.G0
	b = aU - 208
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		U = X
		goto b
	}
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	aY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
	Y = Fn10201(m, b+172, b+176, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[61]))) = Y
	if Y == 0 {
		goto a
	}
	S = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[58])))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	Z = Fn10201(m, b+168, b+176, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63]))) = Z
	if Z == 0 {
		goto a
	}
	E = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	aa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	ab = Fn10201(m, b+164, b+176, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68]))) = ab
	if ab == 0 {
		goto a
	}
	F = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	ac = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	ad = Fn10201(m, b+160, b+176, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73]))) = ad
	if ad == 0 {
		goto a
	}
	T = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[75])))
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	ae = Fn10201(m, b+156, b+176, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	af = Fn10201(m, b+152, b+176, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81]))) = af
	if af == 0 {
		goto a
	}
	n = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	ag = Fn10201(m, b+148, b+176, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	ah = Fn10201(m, b+144, b+176, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	ai = Fn10201(m, b+140, b+176, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = ai
	if ai == 0 {
		goto a
	}
	H = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
	aj = Fn10201(m, b+136, b+176, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103]))) = aj
	if aj == 0 {
		goto a
	}
	I = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	ak = Fn10201(m, b+132, b+176, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	al = Fn10201(m, b+128, b+176, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111]))) = al
	if al == 0 {
		goto a
	}
	g = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	am = Fn10201(m, b+124, b+176, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	an = Fn10201(m, b+120, b+176, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121]))) = an
	if an == 0 {
		goto a
	}
	q = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	ao = Fn10201(m, b+116, b+176, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	ap = Fn10201(m, b+112, b+176, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	aq = Fn10201(m, b+108, b+176, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130]))) = aq
	if aq == 0 {
		goto a
	}
	J = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	cV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	ar = Fn10201(m, b+104, b+176, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	as = Fn10201(m, b+100, b+176, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	at = Fn10201(m, b+96, b+176, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))) = at
	if at == 0 {
		goto a
	}
	v = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = de
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	au = Fn10201(m, b+92, b+176, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139]))) = au
	if au == 0 {
		goto a
	}
	w = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	av = Fn10201(m, b+88, b+176, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141]))) = av
	if av == 0 {
		goto a
	}
	K = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	aw = Fn10201(m, b+84, b+176, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144]))) = aw
	if aw == 0 {
		goto a
	}
	h = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	ax = Fn10201(m, b+80, b+176, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	dL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105])))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149])))
	ay = Fn10201(m, b+76, b+176, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150]))) = ay
	if ay == 0 {
		goto a
	}
	i = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	az = Fn10201(m, b+72, b+176, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	aA = Fn10201(m, b+68, b+176, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155]))) = aA
	if aA == 0 {
		goto a
	}
	j = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	aB = Fn10201(m, b+64, b+176, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))) = aB
	if aB == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	eh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	aC = Fn10201(m, b+60, b+176, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161]))) = aC
	if aC == 0 {
		goto a
	}
	k = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	er = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	aD = Fn10201(m, b+56, b+176, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	aE = Fn10201(m, b+52, b+176, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167]))) = aE
	if aE == 0 {
		goto a
	}
	e = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	aF = Fn10201(m, b+48, b+176, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = aF
	if aF == 0 {
		goto a
	}
	z = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	aG = Fn10201(m, b+44, b+176, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	aH = Fn10201(m, b+40, b+176, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176]))) = aH
	if aH == 0 {
		goto a
	}
	l = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	aI = Fn10201(m, b+36, b+176, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178]))) = aI
	if aI == 0 {
		goto a
	}
	P = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	fb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	fc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	aJ = Fn10201(m, b+32, b+176, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181]))) = aJ
	if aJ == 0 {
		goto a
	}
	A = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	fj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	aK = Fn10201(m, b+28, b+176, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[184]))) = aK
	if aK == 0 {
		goto a
	}
	B = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[123])))
	aL = Fn10201(m, b+24, b+176, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[186]))) = aL
	if aL == 0 {
		goto a
	}
	C = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	aM = Fn10201(m, b+20, b+176, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188]))) = aM
	if aM == 0 {
		goto a
	}
	D = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	fI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	aN = Fn10201(m, b+16, b+176, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[190]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	fN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	fO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[192])))
	aO = Fn10201(m, b+12, b+176, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[193]))) = aO
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		U = 0
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	V = 0
	if aQ == V {
		aT = V
		goto c
	}
	U = V
b:
	m.G0 = b + 208
	return U
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = aT
	goto b
a:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		U = X
		goto b
	}
	W = -1
	aS = aR + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		U = W
		goto b
	}
	aT = W
	goto c
}
func Fn11671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, b, aO, dx, aa, aP, ar, aQ, as, aR, dy, dz, at, aS, au, aT int32
	var ab, dA, dB, dC, dD, dE, aU, av, aw, aV, dF, aW, aX, ax, F, G int32
	var dG, dH, dI, dJ, aY, dK, aZ, r, j, dL, a0, dM, dN, k, dO, dP int32
	var dQ, dR, ay, a1, a2, a3, a4, a5, a6, a7, a8, a9, dS, ba, dT, bb int32
	var dU, dV, q, az, dW, bc, bd, B, dX, be, bf, dY, dZ, bg, c, d0 int32
	var bh, bi, C, aA, bj, bk, aB, d1, t, aC, d2, aD, aE, bl, bm, bn int32
	var bo, N, H, bp, bq, br, ac, bs, bt, bu, bv, bw, bx, by, bz, u int32
	var d3, aF, D, d4, bA, aG, bB, aH, bC, d5, v, d, e, d6, bD, d7 int32
	var bE, d8, d9, i, ad, ea, eb, ec, ed, bF, bG, bH, bI, bJ, ee, ef int32
	var O, P, bK, bL, aI, aJ, bM, bN, w, E, ae, af, bO, ag, bP, bQ int32
	var bR, bS, bT, bU, eg, bV, eh, bW, ei, ej, ek, el, bX, em, bY, en int32
	var bZ, ah, b0, b1, b2, b3, b4, b5, eo, b6, ep, b7, eq, b8, b9, ca int32
	var cb, cc, cd, er, ce, es, cf, et, cg, ch, I, ci, f, cj, ck, eu int32
	var cl, l, cm, n, cn, co, cp, cq, Q, cr, cs, ct, cu, g, h, s int32
	var cv, cw, J, ev, cx, ew, ex, ey, cy, ez, eA, eB, eC, o, cz, cA int32
	var cB, cC, eD, eE, eF, eG, eH, aK, cD, cE, eI, aL, R, S, T, cF int32
	var ai, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aj int32
	var cU, cV, cW, cX, cY, cZ, eJ, eK, c0, eL, eM, eN, eO, K, c1, c2 int32
	var c3, c4, c5, eP, eQ, c6, eR, eS, eT, eU, L, c7, c8, c9, eV, da int32
	var eW, eX, eY, eZ, aM, aN, db, dc, ak, al, U, V, W, X, dd, de int32
	var x, y, z, df, dg, dh, di, A, dj, dk, dl, dm, p, am, dn, do int32
	var an, dp, dq, Y, ao, e0, e1, e2, ap, dr, ds, aq, dt, du, dv, Z int32
	var e3 int64
	_, _ = dC, e2
	dw = m.G0
	b = dw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	e3 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	if l3 == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto M
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto N
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 60590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 24961
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ab+94797, b)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto m
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	dv = m.G1
	Fn11625(m, dv+60560, 18, dv+3212)
	a = m.M
	Z = 0
j:
	m.G0 = b + 80
	return Z
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 60590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 24961
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+94797, b+32)
	a = m.M
	goto h
as:
	Y = F + 2
	goto d
at:
	Y = F + 3
	goto d
k:
	dK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[196])))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if a0 == 0 {
		goto au
	}
	dM = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	k = dM
av:
	if k != 0 {
		goto aw
	}
	A = 28
a:
	dj = m.G1
	Fn11625(m, dj+60560, A, dj+3212)
	a = m.M
	p = 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		Z = p
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dp {
		Z = p
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dq
	if dq != 0 {
		Z = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Z = p
	goto j
O:
	aU = (2 - l2) & 3
	if aU == 0 {
		ax = l2
		goto ax
	}
	av = l2
	aw = b + 56 + l2<<2
	aV = aU
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dF == 0 {
		Y = av
		goto d
	}
	aW = av + 1
	aX = aV + -1
	if aX != 0 {
		av = aW
		aw = aw + 4
		aV = aX
		goto ay
	}
	ax = aW
ax:
	if uint32(l2+1) < 3 {
		goto k
	}
	F = ax
	G = b + 56 + ax<<2
az:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if dG == 0 {
		Y = F
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dH != 0 {
		goto aA
	}
	Y = F + 1
	goto d
ap:
	dD = m.G1
	dE = Fn11665(m, l3, aP, b+64, b+56, l2, aa, dD+60590)
	a = m.M
	if dE < 0 {
		goto h
	}
	goto O
M:
	if l2 != 2 {
		goto ar
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto k
N:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	dy = m.G1
	dz = Fn11665(m, l3, aP, b+64, b+56, l2, aa, dy+60590)
	a = m.M
	if dz < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto O
aq:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto N
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dI == 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dJ == 0 {
		goto at
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto az
	}
	goto k
au:
	dN = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	k = dN
	goto av
c:
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		p = dk
		goto b
	}
	dm = m.G11
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	p = dm
	goto b
aw:
	dO = m.G12
	if k == dO {
		goto P
	}
	dP = m.G11
	if k == dP {
		goto P
	}
	dQ = m.G5
	if k != dQ {
		goto aF
	}
P:
	dR = m.G12
	a4 = base.B2i32(k == dR)
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto Q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if a4 == 0 {
		goto aH
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		p = a7
		goto b
	}
	a9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	p = a9
	goto b
e:
	if y == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if x == 0 {
		A = z
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		A = z
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		A = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = z
	goto a
p:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		x = V
		y = W
		z = X
		goto e
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = de
	if de != 0 {
		x = V
		y = W
		z = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = V
	y = W
	z = X
	goto e
aF:
	ay = 0
	a1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ay <= a1 {
		a4 = a1
		goto aG
	}
	a2 = 28
	a3 = 0
	if k != 0 {
		U = k
		V = a3
		W = ay
		X = a2
		goto p
	}
	x = a3
	y = ay
	z = a2
	goto e
aH:
	dS = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[197])))
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bb == 0 {
		goto aI
	}
	dU = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, j, ba)
	a = m.M
	q = dU
aJ:
	az = 31
	if q == 0 {
		A = az
		goto a
	}
	dW = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[198])))
	B = m.Env.X_PyType_Lookup(m, bc, bd)
	a = m.M
	if B == 0 {
		goto aK
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dX)+136))
	if be != 0 {
		goto aL
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		c = B
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	c = B
R:
	d0 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[199])))
	C = m.Env.X_PyType_Lookup(m, bh, bi)
	a = m.M
	if C == 0 {
		goto aM
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	if bj != 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		t = C
		aC = aA
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bk + 1
	t = C
	aC = aA
S:
	d2 = m.G21
	if aC == d2 {
		goto aO
	}
	N = t
	H = 0
	bp = b + 68
	bq = -2147483648
aP:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	ac = Fn11645(m, N, bp, bq)
	a = m.M
	if H == br {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if ac == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aF = d3
aQ:
	D = *(*int32)(unsafe.Add(a, uint32(aF)))
	if D == 0 {
		goto aR
	}
	d4 = m.G5
	if D != d4 {
		goto aS
	}
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bA != 0 {
		aF = bA
		goto aQ
	}
	aG = 0
	v = aG
	d = aG
	e = aG
aT:
	d6 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[196])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bE == 0 {
		goto aU
	}
	d8 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	i = d8
aV:
	ad = 32
	if i == 0 {
		I = ad
		goto f
	}
	ea = m.G12
	if i == ea {
		goto W
	}
	eb = m.G11
	if i == eb {
		goto W
	}
	ec = m.G5
	if i != ec {
		goto aW
	}
W:
	ed = m.G12
	bG = base.B2i32(i == ed)
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if bG != 0 {
		goto aY
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
aZ:
	ee = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ef = m.G21
	if ee == ef {
		goto a0
	}
	w = 0
	E = r
	ae = -2147483648
	af = b + 68
s:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ag = Fn11645(m, E, af, ae)
	a = m.M
	if w == bO {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if ag != 0 {
		goto a1
	}
	I = 33
f:
	ci = m.G1
	Fn11625(m, ci+60560, I, ci+3212)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(u)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = cj
	if f != 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	g = cj
	h = cl
	s = eu
g:
	if s == 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if J == 0 {
		R = g
		S = f
		T = h
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if cx != 0 {
		goto a3
	}
	ew = m.Env.PyObject_Call(m, c, J, int32(0))
	a = m.M
	o = ew
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	if o == 0 {
		R = g
		S = f
		T = h
		goto v
	}
	eD = m.G12
	if o == eD {
		goto ac
	}
	eE = m.G11
	if o == eE {
		goto ac
	}
	eF = m.G5
	if o != eF {
		goto a4
	}
ac:
	eG = m.G12
	aK = base.B2i32(o == eG)
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if aK < 0 {
		R = g
		S = f
		T = h
		goto v
	}
	if aK != 0 {
		goto a6
	}
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11672(m, eI, g, f, h)
	a = m.M
	aL = 0
	R = aL
	S = aL
	T = aL
v:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = v
	if ai == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto w
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cK = 31
	if d == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if R != 0 {
		U = R
		V = S
		W = T
		X = cK
		goto p
	}
	x = S
	y = T
	z = cK
	goto e
aI:
	dV = m.Env.PyObject_GetAttr(m, j, ba)
	a = m.M
	q = dV
	goto aJ
l:
	U = q
	V = ak
	W = 0
	X = al
	goto p
ae:
	ak = 0
	al = 31
	goto l
aL:
	bg = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, B, q, bc)
	a = m.M
	if bg != 0 {
		c = bg
		goto R
	}
	goto ae
aK:
	dY = m.G4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.Env.PyErr_SetObject(m, dZ, bd)
	a = m.M
	goto ae
r:
	aM = 0
	aN = 31
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		ak = aM
		al = aN
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		ak = aM
		al = aN
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = aM
	al = aN
	goto l
aM:
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.Env.PyErr_SetObject(m, eZ, bi)
	a = m.M
	goto r
aN:
	aB = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, C, q, bh)
	a = m.M
	if aB == 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	t = aB
	aC = d1
	goto S
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bm + 1
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto af
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	N = aD
	H = aE
	bp = b + 64
	bq = 1
	goto aP
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB + 1
a9:
	aH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bC {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bC + 1
ba:
	d5 = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	v = D
	d = d5
	e = aH
	goto aT
aU:
	d9 = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	i = d9
	goto aV
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if L == 0 {
		A = az
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	eV = m.G12
	if 1073741823 < c9 {
		p = eV
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	eW = m.G12
	if da != 0 {
		p = eW
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	eX = m.G12
	p = eX
	goto b
bb:
	eP = m.G1
	eQ = m.Env.Py_EnterRecursiveCall(m, eP+12646)
	a = m.M
	if eQ != 0 {
		goto ah
	}
	c6 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		L = c6
		goto z
	}
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto ah
	}
	eS = m.G1
	eT = m.G14
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+45831)
	a = m.M
ah:
	L = 0
	goto z
ai:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	goto c
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if K == 0 {
		A = az
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto c
	}
	c5 = K
	goto ai
bc:
	eJ = m.G1
	eK = m.Env.Py_EnterRecursiveCall(m, eJ+12646)
	a = m.M
	if eK != 0 {
		goto ak
	}
	c0 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		K = c0
		goto A
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto ak
	}
	eM = m.G1
	eN = m.G14
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetString(m, eO, eM+45831)
	a = m.M
ak:
	K = 0
	goto A
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		I = ad
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		I = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = ad
	goto f
aW:
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bF < 0 {
		goto bd
	}
	bG = bF
	goto aX
aY:
	if e == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if d == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	er = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[200])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(es)+64))
	if cf != 0 {
		goto bc
	}
	et = m.Env.PyObject_Call(m, c, ce, int32(0))
	a = m.M
	K = et
	goto A
a0:
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
be:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
bf:
	aI = 1
	aJ = b + 64
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		w = P
		E = O
		ae = aI
		af = aJ
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		w = P
		E = O
		ae = aI
		af = aJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = P
	E = O
	ae = aI
	af = aJ
	goto s
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto al
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	eg = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[196])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if bW == 0 {
		goto bg
	}
	ei = m.G12
	ej = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, j, bV, ei)
	a = m.M
	bX = ej
bh:
	if 0 <= bX {
		goto bi
	}
	I = 34
	goto f
bg:
	ek = m.G12
	el = m.Env.PyObject_SetAttr(m, j, bV, ek)
	a = m.M
	bX = el
	goto bh
bi:
	em = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bY {
		goto bj
	}
	en = m.G12
	*(*int32)(unsafe.Add(a, uint32(en))) = bY + 1
bj:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ah == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if d == 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto G
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	eo = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[200])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ep)+64))
	if b7 != 0 {
		goto bb
	}
	eq = m.Env.PyObject_Call(m, c, b6, int32(0))
	a = m.M
	L = eq
	goto z
a2:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cm + 1
bk:
	n = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if n == 0 {
		goto am
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
am:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = f
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if n == 0 {
		g = l
		h = 0
		s = Q
		goto g
	}
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		g = l
		h = n
		s = Q
		goto g
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		g = l
		h = n
		s = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	h = n
	s = Q
	goto g
an:
	if n != 0 {
		goto bn
	}
	g = l
	h = 0
	s = Q
	goto g
a6:
	if g == 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	cT = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = v
	if aj == 0 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cU {
		goto K
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV
	if cV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if e == 0 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if d == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ == 0 {
		c5 = d
		goto ai
	}
	goto c
a3:
	ex = m.G1
	ey = m.Env.Py_EnterRecursiveCall(m, ex+12646)
	a = m.M
	if ey != 0 {
		goto ao
	}
	cy = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cy != 0 {
		o = cy
		goto Z
	}
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez != 0 {
		goto ao
	}
	eA = m.G1
	eB = m.G14
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+45831)
	a = m.M
ao:
	o = 0
	goto Z
a4:
	eH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aK = eH
	goto a5
}
func Fn11970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dW, b, bz, dX, aU, aV, bA, aW, bB, aX, dY, dZ, bC, d0, as, bD int32
	var aY, d1, at, d2, d3, d4, au, bE, bF, av, bG, aZ, a0, bH, d5, aw int32
	var bI, e, ax, d6, d7, bJ, d8, bK, d9, T, ea, bL, bM, bN, eb, ec int32
	var ed, ay, bO, bP, bQ, ee, h, ef, a1, eg, bR, eh, ei, ej, ek, t int32
	var az, bS, a2, bT, el, em, X, a3, bU, a4, u, en, a5, v, eo, bV int32
	var a6, bW, a7, bX, ep, w, x, aA, bY, Y, bZ, aB, b0, b1, b2, b3 int32
	var b4, b5, eq, er, es, aC, b6, b7, b8, U, et, a8, y, eu, b9, a9 int32
	var ca, ba, cb, ev, z, A, B, ew, cc, bb, ex, cd, ey, ez, c, eA int32
	var eB, eC, aD, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, C, eD, bc int32
	var D, eE, co, bd, cp, be, cq, eF, E, i, j, cr, eG, eH, Z, aa int32
	var cs, ct, bf, bg, cu, cv, aE, F, aF, r, cw, d, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, eI, eJ, cH, ab, eK, G, s, eL, cI, eM int32
	var eN, eO, eP, eQ, bh, cJ, bi, cK, eR, cL, bj, cM, eS, eT, bk, eU int32
	var aG, cN, aH, cO, cP, cQ, cR, aI, cS, cT, cU, cV, ac, cW, cX, cY int32
	var V, eV, eW, cZ, eX, c0, eY, eZ, k, e0, bl, e1, c1, e2, e3, e4 int32
	var e5, H, aJ, c2, bm, c3, e6, e7, ad, c4, c5, c6, c7, e8, l, e9 int32
	var fa, bn, fb, c8, n, fc, fd, fe, ff, fg, aK, c9, da, fh, ae, bo int32
	var db, bp, dc, dd, de, df, af, dg, bq, br, bs, fi, fj, bt, dh, fk int32
	var fl, ag, di, dj, ah, dk, dl, dm, dn, do, dp, dq, ai, aj, ak, dr int32
	var ds, aL, dt, du, dv, dw, dx, dy, I, J, K, L, dz, bu, bv, al int32
	var am, an, dA, dB, dC, fm, fn, ao, dD, aM, dE, dF, fo, bw, dG, fp int32
	var fq, aN, aO, fr, fs, ap, dH, dI, dJ, dK, aP, aQ, aR, bx, dL, dM int32
	var o, p, q, dN, by, N, O, P, dO, dP, Q, R, S, dQ, dR, f int32
	var g, aS, dS, dT, aT, dU, dV, aq, ar int32
	var ft int64
	var W float64
	_, _, _ = d4, ea, ed
	dW = m.G0
	b = dW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bz = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	ft = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ft
	if l3 == 0 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto q
	}
	if aU == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 7955
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	bL = T + 7248
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if l2 < 1 {
		goto al
	}
	bM = 2
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	if l2 < 1 {
		goto an
	}
	bN = T + 24961
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, T+94797, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	bQ = m.G1
	Fn11778(m, bQ+7946, 193, bQ+2537)
	a = m.M
	aq = b
	ar = 0
j:
	m.G0 = aq + 80
	return ar
a:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if aS == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT
	if dT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if aT == 0 {
		aq = f
		ar = g
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		aq = f
		ar = g
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		aq = f
		ar = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = f
	ar = g
	goto j
k:
	if Q == 0 {
		f = R
		g = S
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		f = R
		g = S
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		f = R
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
	g = S
	goto a
e:
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		Q = O
		R = b
		S = P
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		Q = O
		R = b
		S = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	Q = O
	R = b
	S = P
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(by))) = dN + 1
	N = c
	O = d
	P = by
	goto e
b:
	if o == 0 {
		Q = p
		R = b
		S = q
		goto k
	}
	N = o
	O = p
	P = q
	goto e
P:
	bx = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		o = aP
		p = aQ
		q = bx
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		o = aP
		p = aQ
		q = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	o = aP
	p = aQ
	q = bx
	goto b
f:
	fo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[203])))
	dG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dG {
		aN = bw
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dG + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[203])))
	aN = fq
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	fr = m.G24
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ap = Fn11805(m, fs, b+60, -2147483647, aO)
	a = m.M
	if ap == aO {
		goto t
	}
	dH = 0
	Fn11813(m, ap, dH, dH)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	dK = m.G1
	Fn11778(m, dK+7946, 229, dK+2537)
	a = m.M
	if aN == 0 {
		N = c
		O = d
		P = aO
		goto e
	}
	aP = c
	aQ = d
	aR = aN
	goto P
c:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if dF < 1073741824 {
		dN = dF
		by = d
		goto O
	}
	N = c
	O = d
	P = d
	goto e
Q:
	if dE != 0 {
		goto f
	}
	goto c
l:
	dE = int32(uint32(aM) >> 31)
	goto Q
u:
	if ao == 0 {
		goto c
	}
	if ae&2 != 0 {
		goto aq
	}
	dD = ao
ar:
	aM = dD
	goto l
as:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = fm - fn
	goto u
R:
	o = dB
	p = dC
	q = 0
	goto b
g:
	dA = m.G1
	Fn11778(m, dA+7946, an, dA+2537)
	a = m.M
	dB = al
	dC = am
	goto R
v:
	al = 0
	am = bu
	an = bv
	goto g
at:
	Fn11777(m, u, x, aA, w)
	a = m.M
	bu = 0
	bv = 208
	goto v
d:
	dz = m.G1
	Fn11778(m, dz+7946, K, dz+2537)
	a = m.M
	aP = I
	aQ = J
	aR = L
	goto P
S:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	I = dy
	J = du
	K = dw
	L = dx
	goto d
au:
	ds = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	aL = 0
	dt = 205
	if ds != 0 {
		I = aL
		J = aL
		K = dt
		L = t
		goto d
	}
	du = aL
	dv = X
	dw = dt
	dx = t
	dy = aL
	goto S
h:
	dr = m.G1
	Fn11778(m, dr+7946, ak, dr+2537)
	a = m.M
	dB = ai
	dC = aj
	goto R
T:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ai = dq
	aj = dn
	ak = dp
	goto h
av:
	if aJ <= 1073741823 {
		goto aw
	}
	ai = c
	aj = d
	ak = 224
	goto h
ax:
	if az <= 1073741823 {
		goto ay
	}
	di = 0
	ai = di
	aj = di
	ak = 203
	goto h
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(u)+92))
	a5 = en
aA:
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	if v == 0 {
		goto aB
	}
	eo = m.G5
	if v != eo {
		goto aC
	}
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if bV != 0 {
		a5 = bV
		goto aA
	}
	a6 = 0
	w = a6
	x = a6
	aA = a6
aD:
	bY = m.Env.PyObject_Size(m, a4)
	a = m.M
	if bY == -1 {
		goto U
	}
	Y = m.Env.PyLong_FromSsize_t(m, bY)
	a = m.M
	if Y == 0 {
		goto U
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	if aB == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if w != 0 {
		goto aE
	}
	f = b
	g = Y
	goto a
V:
	if h != 0 {
		goto aF
	}
	bu = 0
	bv = 204
	goto v
aG:
	ee = m.Env.PyObject_GetAttr(m, ax, bJ)
	a = m.M
	h = ee
	goto V
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if d6&1 != 0 {
		goto az
	}
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[204])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aG
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ax, bJ)
	a = m.M
	h = d9
	goto V
L:
	switch l2 + -1 {
	case 0:
		aZ = 0
		goto W
	case 1:
		goto aH
	default:
		goto ai
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto i
M:
	aX = 0
	dY = m.G1
	dZ = Fn11892(m, l3, l1+l2<<2, b+56, aX, b+72, l2, aU, dY+7955, aX)
	a = m.M
	if dZ < aX {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC != 0 {
		aY = bC
		goto aI
	}
	d0 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[205])))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bD {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bD + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	aY = as
aI:
	if l2 != 0 {
		e = aY
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d1 != 0 {
		e = aY
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 7955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 95378
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, at+94797, b+32)
	a = m.M
	goto q
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto M
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto N
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if aZ != 0 {
		e = aZ
		goto m
	}
	d5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[205])))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	e = aw
	goto m
aH:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aZ = av
	goto W
aj:
	bL = T + 7675
	goto ak
al:
	bM = 1
	goto am
an:
	bN = T + 95378
	goto ao
aF:
	ef = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[206])))
	eg = m.G5
	if a1 == eg {
		goto aP
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	ei = m.G20
	if bR == ei {
		goto X
	}
	if eh&268435456 == 0 {
		goto X
	}
aP:
	ej = m.Env.PyNumber_Remainder(m, a1, h)
	a = m.M
	t = ej
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto ax
	}
	if 1073741823 < az {
		goto Y
	}
	bS = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	bT = 205
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = Fn11805(m, em, b+60, -2147483647, a2)
	a = m.M
	if X != 0 {
		goto aR
	}
	I = 0
	J = a2
	K = bT
	L = t
	goto d
X:
	ek = m.Env.PyUnicode_Format(m, a1, h)
	a = m.M
	t = ek
	goto aQ
aR:
	a3 = 0
	Fn11813(m, X, a3, a3)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if bU <= 1073741823 {
		goto au
	}
	I = 0
	J = a3
	K = bT
	L = t
	goto d
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bW + 1
aS:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
aT:
	ep = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = ep
	x = a7
	aA = v
	goto aD
U:
	eq = m.G10
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn11776(m, u, er)
	a = m.M
	if es == 0 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+88))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b6
	if aC == b6 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	Fn11777(m, u, x, aA, w)
	a = m.M
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(U)+92))
	a8 = et
aU:
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if y == 0 {
		goto aV
	}
	eu = m.G5
	if y != eu {
		goto aW
	}
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if b9 != 0 {
		a8 = b9
		goto aU
	}
	a9 = 0
	z = a9
	A = a9
	B = a9
aX:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[207])))
	bb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto aY
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, bb, cc)
	a = m.M
	c = ey
aZ:
	if c != 0 {
		goto a0
	}
	eA = m.G4
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn11776(m, U, eB)
	a = m.M
	if eC == 0 {
		goto a1
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U)+88))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = ce
	if aD == ce {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
a2:
	Fn11777(m, U, z, A, B)
	a = m.M
	f = b
	g = e
	goto a
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(b4 <= 1073741823) {
		f = b
		g = Y
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		f = b
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = b
	g = Y
	goto a
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a3:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cb + 1
a4:
	ev = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = ba
	A = y
	B = ev
	goto aX
aY:
	ez = m.Env.PyObject_GetAttr(m, bb, cc)
	a = m.M
	c = ez
	goto aZ
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
a5:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = m.G21
	if eG == eH {
		goto a6
	}
	aE = -2147483647
	F = c
	aF = b + 60
	r = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cw = 0
	d = Fn11805(m, F, aF, aE, cw)
	a = m.M
	if r == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if d == 0 {
		goto a7
	}
	if i == 0 {
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if E == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[208])))
	if d != eJ {
		goto a8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cH {
		N = c
		O = d
		P = e
		goto e
	}
	dN = cH
	by = e
	goto O
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cp + 1
ba:
	be = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + 1
bb:
	eF = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	E = D
	i = be
	j = eF
	goto Z
a1:
	Fn11777(m, U, z, A, B)
	a = m.M
	bu = 0
	bv = 213
	goto v
a0:
	if z == 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ci {
		goto F
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cj
	if cj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto H
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bc = eD
bc:
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	if D == 0 {
		goto bd
	}
	eE = m.G5
	if D != eE {
		goto a9
	}
bd:
	co = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if co != 0 {
		bc = co
		goto bc
	}
	bd = 0
	E = bd
	i = bd
	j = bd
	goto Z
a6:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
be:
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct + 1
bf:
	bf = 2
	bg = b + 56
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		aE = bf
		F = Z
		aF = bg
		r = aa
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		aE = bf
		F = Z
		aF = bg
		r = aa
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bf
	F = Z
	aF = bg
	r = aa
	goto A
a8:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if eV&1 != 0 {
		goto bg
	}
	eW = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[204])))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if c0 == 0 {
		goto bh
	}
	eY = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, V, cZ)
	a = m.M
	k = eY
bi:
	if k != 0 {
		goto bj
	}
	al = c
	am = d
	an = 225
	goto g
a7:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+88))
	eK = m.G10
	if ab == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eK)))
	if G != s {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = 0
	aH = ab
bl:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cO {
		goto I
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = E
	if aI == 0 {
		goto J
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto K
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	ac = 0
	if j == ac {
		o = c
		p = ac
		q = e
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		o = c
		p = ac
		q = e
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		o = c
		p = ac
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = c
	p = ac
	q = e
	goto b
n:
	if d != 0 {
		goto bn
	}
	cY = 218
bo:
	Fn11777(m, C, i, E, j)
	a = m.M
	al = c
	am = 0
	an = cY
	goto g
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if cI&67108864 == 0 {
		goto bp
	}
	eM = Fn11786(m, G, s)
	a = m.M
	bk = eM
ab:
	if bk == 0 {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aG = eU
ac:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = cN
	if aG == cN {
		goto I
	}
	aH = aG
	goto bl
bp:
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	if -1 < eO {
		goto o
	}
	if -1 < cI {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if eP&1073741824 == 0 {
		goto o
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eQ&64 == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if bh == 0 {
		goto bq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cJ < 1 {
		goto n
	}
	bi = bh + 16
	cK = cJ
br:
	eR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if eR == s {
		aG = ab
		goto ac
	}
	cL = cK + -1
	if cL == 0 {
		goto n
	}
	bi = bi + 4
	cK = cL
	goto br
o:
	eT = m.Env.PyErr_GivenExceptionMatches(m, G, s)
	a = m.M
	bk = eT
	goto ab
bq:
	bj = G
bs:
	if bj == 0 {
		goto bt
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cM != s {
		bj = cM
		goto bs
	}
	aG = ab
	goto ac
bt:
	eS = m.G18
	bk = base.B2i32(s == eS)
	goto ab
bn:
	cY = 208
	goto bo
bg:
	e8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[205])))
	e9 = m.G5
	if l == e9 {
		goto ad
	}
	if d == l {
		goto c
	}
	fa = m.G33
	if V != fa {
		goto bu
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(bn) {
		goto bv
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if base.F64_lt(W, base.F64_convert_i32_s(fb*(1-bn&3))) == 0 {
		goto c
	}
	goto f
bh:
	eZ = m.Env.PyObject_GetAttr(m, V, cZ)
	a = m.M
	k = eZ
	goto bi
bj:
	e0 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[209])))
	e1 = m.G5
	if bl == e1 {
		goto bw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	e3 = m.G20
	if c1 == e3 {
		goto ae
	}
	if e2&268435456 == 0 {
		goto ae
	}
bw:
	e4 = m.Env.PyNumber_Remainder(m, bl, k)
	a = m.M
	H = e4
bx:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == 0 {
		goto av
	}
	if 1073741823 < aJ {
		goto af
	}
	c2 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	c3 = 226
	e6 = m.G10
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	ad = Fn11805(m, e7, b+60, -2147483647, bm)
	a = m.M
	if ad == bm {
		I = c
		J = d
		K = c3
		L = H
		goto d
	}
	c4 = 0
	Fn11813(m, ad, c4, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		I = c
		J = d
		K = c3
		L = H
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	c7 = 226
	if c6 == 0 {
		du = d
		dv = ad
		dw = c7
		dx = H
		dy = c
		goto S
	}
	I = c
	J = d
	K = c7
	L = H
	goto d
ae:
	e5 = m.Env.PyUnicode_Format(m, bl, k)
	a = m.M
	H = e5
	goto bx
p:
	if 0 <= ag {
		dE = ag
		goto Q
	}
	al = c
	am = d
	an = 227
	goto g
ad:
	fk = m.Env.PyObject_RichCompare(m, d, l, int32(0))
	a = m.M
	fl = Fn11960(m, fk)
	a = m.M
	ag = fl
	goto p
bu:
	fh = m.G34
	if V != fh {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ae != bo {
		goto by
	}
	af = int32(uint32(ae) >> 3)
bz:
	if af == 0 {
		goto c
	}
	if af == 1 {
		goto as
	}
	dg = af<<2 + 8
	bq = af
	br = d + dg
	bs = l + dg
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	fj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = fi - fj
	if uint32(bq) < 2 {
		ao = bt
		goto u
	}
	dh = -4
	if bt == 0 {
		bq = bq + -1
		br = br + dh
		bs = bs + dh
		goto bA
	}
	ao = bt
	goto u
bv:
	if uint64(base.I64_reinterpret_f64(W)<<1) < 18437736874454810624 {
		goto bB
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto f
	}
	goto c
bB:
	c8 = bn & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto bC
	}
	if 1 < uint32(c8) {
		goto c
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		goto f
	}
bD:
	n = m.Env.PyObject_RichCompare(m, d, l, int32(0))
	a = m.M
	if n != 0 {
		goto bE
	}
	al = c
	am = d
	an = 227
	goto g
bC:
	if c8 == 0 {
		goto f
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bD
bE:
	fc = m.G12
	if n == fc {
		goto ag
	}
	fd = m.G11
	if n == fd {
		goto ag
	}
	fe = m.G5
	if n != fe {
		goto bF
	}
ag:
	ff = m.G12
	aK = base.B2i32(n == ff)
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		ag = aK
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		ag = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ag = aK
	goto p
bF:
	fg = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aK = fg
	goto bG
by:
	db = 3
	bp = ae & db
	dc = bo & db
	if !(uint32(bp) <= uint32(dc)) {
		aM = -1
		goto l
	}
	if !(uint32(dc) <= uint32(bp)) {
		aM = 1
		goto l
	}
	dd = 3
	de = int32(uint32(ae) >> (uint(dd) % 32))
	df = (de - int32(uint32(bo)>>(uint(dd)%32))) * (1 - bp)
	if df != 0 {
		aM = df
		goto l
	}
	af = de
	goto bz
ay:
	dj = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	ah = 0
	dk = 203
	if dj == ah {
		dn = ah
		do = h
		dp = dk
		dq = ah
		goto T
	}
	ai = ah
	aj = ah
	ak = dk
	goto h
aw:
	dl = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	dm = 224
	if dl != 0 {
		ai = c
		aj = d
		ak = dm
		goto h
	}
	dn = d
	do = k
	dp = dm
	dq = c
	goto T
aq:
	dD = 0 - ao
	goto ar
}
