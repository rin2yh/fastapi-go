//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p48"
	"unsafe"
)

func Fn924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, eH, b, eI, aM, aN, by, eJ, eK, A, aC, eL, eM, eN, aD, bz int32
	var B, bA, eO, aO, eP, U, bB, aE, eQ, eR, eS, bC, bD, bE, eT, eU int32
	var eV, bF, r, eW, eX, aP, aQ, bG, bH, bI, bJ, bK, J, V, bL, c int32
	var bM, bN, bO, bP, i, bQ, eY, aR, eZ, W, bR, bS, bT, e0, e1, e2 int32
	var aS, e3, aT, X, bU, bV, e4, aU, e5, Y, bW, bX, e6, e7, e8, bY int32
	var j, bZ, e9, aV, fa, Z, b0, b1, fb, fc, fd, b2, s, fe, ff, aW int32
	var aX, b3, b4, b5, b6, b7, aa, K, b8, L, b9, ca, cb, cc, ab, cd int32
	var ce, fg, fh, aY, aZ, cf, cg, ch, ci, cj, N, ck, ac, cl, cm, cn int32
	var co, cp, cq, cr, cs, ad, ct, cu, cv, cw, cx, cy, a0, cz, fi, a1 int32
	var fj, ae, cA, cB, cC, fk, fl, fm, a2, fn, a3, af, cD, cE, fo, a4 int32
	var fp, ag, cF, cG, cH, fq, fr, fs, a5, ft, a6, ah, cI, cJ, fu, a7 int32
	var fv, ai, cK, cL, fw, fx, fy, cM, t, fz, fA, a8, a9, cN, cO, cP int32
	var cQ, aj, O, cR, cS, k, cT, cU, cV, cW, cX, fB, fC, cY, cZ, c0 int32
	var c1, c2, aF, fD, c3, fE, aG, ba, aH, aI, c4, g, aJ, ak, C, x int32
	var fF, fG, c5, fH, bb, c6, bc, c7, c8, bd, be, c9, da, fI, fJ, fK int32
	var db, dc, dd, de, df, dg, y, dh, di, dj, fL, bf, fM, al, dk, dl int32
	var fN, fO, fP, dm, u, fQ, fR, bg, bh, dn, do, dp, dq, am, dr, P int32
	var ds, q, dt, du, dv, dw, fS, fT, fU, fV, dx, dy, dz, dA, fW, dB int32
	var fX, dC, fY, dD, fZ, f0, dE, f1, bi, f2, an, dF, dG, f3, f4, f5 int32
	var dH, v, f6, f7, bj, bk, dI, dJ, dK, dL, ao, Q, dM, dN, h, dO int32
	var dP, dQ, dR, aK, f8, f9, ga, gb, dS, dT, dU, D, dV, dW, gc, bl int32
	var gd, ap, dX, dY, ge, gf, gg, dZ, bm, l, d0, gh, bn, gi, aq, d1 int32
	var d2, gj, gk, gl, d3, w, gm, gn, bo, bp, d4, d5, d6, d7, R, ar int32
	var d8, d9, as, ea, eb, ec, ed, gp, gq, bq, br, ee, ef, eg, eh, at int32
	var S, ei, ej, z, ek, el, em, en, eo, ep, bs, au, eq, er, es, et int32
	var bt, av, aw, T, ax, eu, ev, ay, az, aA, ew, ex, bu, bv, bw, ey int32
	var d, e, f, ez, E, F, G, n, o, p, eA, eB, H, I, eC, eD int32
	var aL, eE, eF, eG, aB int32
	var gr int64
	_, _ = eN, eS
	bx = 0
	eH = m.G0
	b = eH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	eI = m.G1
	gr = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gr
	if l3 == bx {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto c
	}
	if aM == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 60775
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 95378
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aE+94797, b)
	a = m.M
c:
	eG = m.G1
	Fn814(m, eG+60752, 64, eG+3294)
	a = m.M
	aB = 0
f:
	m.G0 = b + 64
	return aB
g:
	if H == 0 {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eC {
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL == 0 {
		aB = I
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		aB = I
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eF
	if eF != 0 {
		aB = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aB = I
	goto f
b:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		H = n
		I = o
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		H = n
		I = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	H = n
	I = o
	goto g
d:
	if G == 0 {
		H = E
		I = F
		goto g
	}
	n = E
	o = F
	p = G
	goto b
a:
	ez = m.G1
	Fn814(m, ez+60752, e, ez+3294)
	a = m.M
	E = d
	F = 0
	G = f
	goto d
G:
	ey = 0
	d = ey
	e = 65
	f = ey
	goto a
k:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G21
	if eW == eX {
		goto aJ
	}
	bK = b + 60
	J = 0
	V = r
	bL = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	c = Fn811(m, V, bK, bL)
	a = m.M
	if J == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	i = 0
	if c != 0 {
		goto aL
	}
	d = i
	e = 65
	f = 0
	goto a
aM:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aN
	}
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bE, eU)
	a = m.M
	if eV == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bF = Fn817(m, aO)
	a = m.M
	if bF == 0 {
		goto G
	}
	r = bF
	goto k
aO:
	if A == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
m:
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	aO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	eP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aO, eP)
	a = m.M
	if U == 0 {
		goto aM
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		r = U
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bB + 1
	r = U
	goto k
E:
	if l2 != 1 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bz {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	B = aD
	goto m
F:
	eJ = m.G1
	eK = Fn915(m, l3, l1+l2<<2, b+56, b+52, l2, aM, eJ+60775)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eK < 0 {
		goto aO
	}
	if l2 != 0 {
		B = A
		goto m
	}
	if A != 0 {
		B = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 60775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 95378
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aC+94797, b+32)
	a = m.M
	goto c
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = by + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	goto F
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bG + 1
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aS:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bK = b + 56
	J = aQ
	V = aP
	bL = 2
	goto aK
aL:
	bQ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aR, eZ)
	a = m.M
	if W == 0 {
		goto aT
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if bR < 1073741824 {
		goto aU
	}
	if c == W {
		goto n
	}
J:
	cz = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	fj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fi, a1, fj)
	a = m.M
	if ae == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cA < 1073741824 {
		goto aW
	}
	if c != ae {
		goto o
	}
e:
	cJ = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[5])))
	fv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a7, fv)
	a = m.M
	if ai == 0 {
		goto aX
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cK {
		t = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK + 1
	t = ai
K:
	fz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fA = m.G21
	if fz == fA {
		goto aY
	}
	aj = t
	O = 0
	cR = b + 60
	cS = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	k = Fn811(m, aj, cR, cS)
	a = m.M
	if O == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto L
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	if k != 0 {
		goto a0
	}
	d = 0
	e = 71
	f = c
	goto a
q:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bv
	e = bw
	f = c
	goto a
n:
	bV = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	aU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[6])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aU, e5)
	a = m.M
	if Y == 0 {
		goto a1
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		j = Y
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW + 1
	j = Y
M:
	bZ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	fa = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e9, aV, fa)
	a = m.M
	if Z == 0 {
		goto a2
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	s = Z
N:
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ff = m.G21
	if fe == ff {
		goto a3
	}
	b7 = b + 60
	aa = s
	K = 0
	b8 = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = Fn811(m, aa, b7, b8)
	a = m.M
	if K == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	if L == 0 {
		goto s
	}
	ab = Fn925(m, L)
	a = m.M
	if ab == 0 {
		ad = L
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto Q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	if ce != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	fg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fh = m.G21
	if fg == fh {
		goto a5
	}
	cj = -2147483647
	N = 0
	ck = b + 60
	ac = j
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	cl = Fn811(m, ac, ck, cj)
	a = m.M
	if N == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	cs = 0
	if cl != 0 {
		n = cs
		o = cl
		p = c
		goto b
	}
	d = cs
	e = 68
	f = c
	goto a
T:
	if 1073741823 < aT {
		goto U
	}
	bU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	if c != X {
		goto J
	}
	goto n
aT:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto V
	}
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bT, e1)
	a = m.M
	if e2 != 0 {
		goto a7
	}
	d = i
	e = 67
	f = c
	goto a
aU:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	aT = bS
	X = W
	goto T
V:
	aS = Fn817(m, aR)
	a = m.M
	if aS != 0 {
		goto a8
	}
	d = i
	e = 67
	f = c
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a8:
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = e3
	X = aS
	goto T
U:
	if c != X {
		goto J
	}
	goto n
a1:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto W
	}
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bX, e7)
	a = m.M
	if e8 != 0 {
		goto a9
	}
	d = i
	e = 68
	f = c
	goto a
W:
	bY = Fn817(m, aU)
	a = m.M
	if bY != 0 {
		j = bY
		goto M
	}
	d = i
	e = 68
	f = c
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
P:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cv = 68
	if ad == 0 {
		d = i
		e = cv
		f = c
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		d = i
		e = cv
		f = c
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	cy = 68
	a0 = 0
	if cx == a0 {
		bu = ad
		bv = a0
		bw = cy
		goto q
	}
	d = a0
	e = cy
	f = c
	goto a
s:
	ad = 0
	goto P
a2:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ba
	}
	fb = m.G15
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, b1, fc)
	a = m.M
	if fd == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b2 = Fn817(m, aV)
	a = m.M
	if b2 == 0 {
		goto s
	}
	s = b2
	goto N
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b3 + 1
bb:
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b4 + 1
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	b7 = b + 56
	aa = aW
	K = aX
	b8 = 2
	goto a4
a5:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cf + 1
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cg + 1
be:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	cj = 2
	N = aZ
	ck = b + 56
	ac = aY
	goto a6
u:
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		d = az
		e = aA
		f = c
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ex
	if ex != 0 {
		d = az
		e = aA
		f = c
		goto a
	}
	bu = ay
	bv = az
	bw = aA
	goto q
h:
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto aa
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if av == 0 {
		d = aw
		e = ax
		f = c
		goto a
	}
	ay = av
	az = aw
	aA = ax
	goto u
v:
	dE = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	bi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[7])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bi, f2)
	a = m.M
	if an == 0 {
		goto bf
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		v = an
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dF + 1
	v = an
ab:
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f7 = m.G21
	if f6 == f7 {
		goto bg
	}
	ao = v
	Q = 0
	dM = b + 60
	dN = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	h = Fn811(m, ao, dM, dN)
	a = m.M
	if Q == 0 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dO {
		goto w
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dP
	if dP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto ac
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR
	if dR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	aK = 75
	if h != 0 {
		goto bi
	}
	d = 0
	e = aK
	f = c
	goto a
o:
	cE = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[8])))
	fp = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a4, fp)
	a = m.M
	if ag == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cF < 1073741824 {
		goto bk
	}
	if c == ag {
		goto e
	}
	goto v
ad:
	if 1073741823 < a3 {
		goto ae
	}
	cD = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	if c != af {
		goto o
	}
	goto e
aV:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto af
	}
	fk = m.G15
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cC, fl)
	a = m.M
	if fm != 0 {
		goto bl
	}
	d = i
	e = 70
	f = c
	goto a
aW:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	a3 = cB
	af = ae
	goto ad
af:
	a2 = Fn817(m, a1)
	a = m.M
	if a2 != 0 {
		goto bm
	}
	d = i
	e = 70
	f = c
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = fn
	af = a2
	goto ad
ae:
	if c == af {
		goto e
	}
	goto o
ag:
	if 1073741823 < a6 {
		goto ah
	}
	cI = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto v
	}
	goto e
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto ai
	}
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cH, fr)
	a = m.M
	if fs != 0 {
		goto bn
	}
	d = i
	e = 70
	f = c
	goto a
bk:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	a6 = cG
	ah = ag
	goto ag
ai:
	a5 = Fn817(m, a4)
	a = m.M
	if a5 != 0 {
		goto bo
	}
	d = i
	e = 70
	f = c
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bo:
	ft = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ft
	ah = a5
	goto ag
ah:
	if c != ah {
		goto v
	}
	goto e
aX:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto aj
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cL, fx)
	a = m.M
	if fy != 0 {
		goto bp
	}
	d = i
	e = 71
	f = c
	goto a
aj:
	cM = Fn817(m, a7)
	a = m.M
	if cM != 0 {
		t = cM
		goto K
	}
	d = i
	e = 71
	f = c
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cN {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cN + 1
bq:
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cO {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cO + 1
br:
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	aj = a8
	O = a9
	cR = b + 56
	cS = 2
	goto aZ
a0:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fB = m.G30
	if cX == fB {
		goto bs
	}
	fC = m.G31
	if cX != fC {
		goto bt
	}
bs:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if cY <= 1073741823 {
		goto bu
	}
	g = k
	aJ = 0
	ak = 0
x:
	C = aJ
	x = 0
bv:
	if ak != 0 {
		goto bw
	}
	fF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fG = m.G30
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fF != fG {
		goto bx
	}
	if c5 <= C {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(fH+C<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c6 < 1073741824 {
		c8 = c6
		bd = bb
		goto al
	}
	be = bb
am:
	dg = C + 1
	y = be
by:
	if x == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	dj = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6])))
	fM = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fL, bf, fM)
	a = m.M
	if al == 0 {
		goto bz
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		u = al
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dk + 1
	u = al
an:
	fQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fR = m.G21
	if fQ == fR {
		goto bA
	}
	am = u
	dr = -2147483647
	P = 0
	ds = b + 60
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	q = Fn811(m, am, ds, dr)
	a = m.M
	if P == 0 {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	if q == 0 {
		goto A
	}
	fS = m.G12
	if q == fS {
		goto ap
	}
	fT = m.G11
	if q == fT {
		goto ap
	}
	fU = m.G5
	if q != fU {
		goto bC
	}
ap:
	fV = m.G12
	dy = base.B2i32(q == fV)
bD:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	if dy == 0 {
		C = dg
		x = y
		goto bv
	}
	fW = m.G12
	dB = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < dB {
		goto bE
	}
	fX = m.G12
	*(*int32)(unsafe.Add(a, uint32(fX))) = dB + 1
bE:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = m.G12
	if dC <= 1073741823 {
		goto bF
	}
	E = y
	F = fY
	G = c
	goto d
ar:
	if 1073741823 < ba {
		g = aG
		aJ = aH
		ak = aI
		goto x
	}
	c4 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		g = aG
		aJ = aH
		ak = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = aG
	aJ = aH
	ak = aI
	goto x
bt:
	c1 = 71
	c2 = 0
	aF = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aF != 0 {
		goto bG
	}
	av = 0
	aw = c2
	T = k
	ax = c1
	goto h
bu:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	c0 = 0
	aG = k
	ba = cZ
	aH = c0
	aI = c0
	goto ar
bG:
	fD = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fD)+112))
	if c3 == 0 {
		av = aF
		aw = c2
		T = k
		ax = c1
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = aF
	ba = fE
	aH = -1
	aI = c3
	goto ar
A:
	ay = g
	az = y
	aA = 72
	goto u
i:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < de {
		E = x
		F = dd
		G = c
		goto d
	}
	df = m.G11
	*(*int32)(unsafe.Add(a, uint32(df))) = de + 1
	E = x
	F = df
	G = c
	goto d
bw:
	c9 = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if c9 != 0 {
		dg = C
		y = c9
		goto by
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto i
	}
	fI = m.G25
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = Fn838(m, da, fJ)
	a = m.M
	if fK != 0 {
		goto bH
	}
	ay = g
	az = x
	aA = 71
	goto u
al:
	*(*int32)(unsafe.Add(a, uint32(bd))) = c8 + 1
	be = bd
	goto am
bx:
	if c5 <= C {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+16+C<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c7 {
		be = bc
		goto am
	}
	c8 = c7
	bd = bc
	goto al
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bz:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bI
	}
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, dl, fO)
	a = m.M
	if fP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dm = Fn817(m, bf)
	a = m.M
	if dm == 0 {
		goto A
	}
	u = dm
	goto an
bA:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dn + 1
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < do {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = do + 1
bK:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	am = bg
	dr = 2
	P = bh
	ds = b + 56
	goto bB
bC:
	dx = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dx {
		dy = dx
		goto bD
	}
	av = g
	aw = y
	T = q
	ax = 72
	goto h
bF:
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	fZ = m.G12
	if dD != 0 {
		E = y
		F = fZ
		G = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f0 = m.G12
	E = y
	F = f0
	G = c
	goto d
bf:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto au
	}
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, dG, f4)
	a = m.M
	if f5 != 0 {
		goto bL
	}
	d = i
	e = 75
	f = c
	goto a
au:
	dH = Fn817(m, bi)
	a = m.M
	if dH != 0 {
		v = dH
		goto ab
	}
	d = i
	e = 75
	f = c
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bg:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dI + 1
bM:
	dJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dJ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dJ + 1
bN:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	ao = bj
	Q = bk
	dM = b + 56
	dN = 2
	goto bh
bi:
	f8 = m.G12
	if h == f8 {
		goto aw
	}
	f9 = m.G11
	if h == f9 {
		goto aw
	}
	ga = m.G5
	if h != ga {
		goto bO
	}
aw:
	gb = m.G12
	dU = base.B2i32(h == gb)
bP:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if dU != 0 {
		goto bQ
	}
	if 1073741823 < D {
		goto ax
	}
	dV = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	dW = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	bl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[7])))
	gd = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bl, gd)
	a = m.M
	if ap == 0 {
		goto bR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dX {
		l = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX + 1
	l = ap
ay:
	d0 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	bn = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[2])))
	gi = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bn, gi)
	a = m.M
	if aq == 0 {
		goto bS
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d1 {
		w = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1 + 1
	w = aq
az:
	gm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gn = m.G21
	if gm == gn {
		goto bT
	}
	R = 0
	ar = w
	d8 = b + 60
	d9 = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	as = Fn811(m, ar, d8, d9)
	a = m.M
	if R == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aA
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aA:
	if as == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = m.G21
	if gp == gq {
		goto bV
	}
	at = l
	S = 0
	ei = b + 60
	ej = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	z = Fn811(m, at, ei, ej)
	a = m.M
	if S == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	if z != 0 {
		goto bX
	}
	d = 0
	e = aK
	f = c
	goto a
bO:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if dS <= dT {
		dU = dT
		goto bP
	}
	av = 0
	aw = dS
	T = h
	ax = 75
	goto h
aD:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	n = 0
	o = bt
	p = c
	goto b
bQ:
	bm = 0
	if 1073741823 < D {
		n = bm
		o = h
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	if D == 1073741823 {
		n = bm
		o = h
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		n = bm
		o = h
		p = c
		goto b
	}
	bt = h
	goto aD
bR:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aE
	}
	ge = m.G15
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dY, gf)
	a = m.M
	if gg != 0 {
		goto bY
	}
	d = 0
	e = aK
	f = c
	goto a
aE:
	dZ = Fn817(m, bl)
	a = m.M
	if dZ != 0 {
		l = dZ
		goto ay
	}
	d = 0
	e = aK
	f = c
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
C:
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if eq <= 1073741823 {
		goto bZ
	}
	d = 0
	e = 76
	f = c
	goto a
bS:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto b0
	}
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, d2, gk)
	a = m.M
	if gl == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	d3 = Fn817(m, bn)
	a = m.M
	if d3 == 0 {
		goto C
	}
	w = d3
	goto az
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d4 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d4 + 1
b1:
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = d5 + 1
b2:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	R = bp
	ar = bo
	d8 = b + 56
	d9 = 2
	goto bU
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ee {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ee + 1
b3:
	ef = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ef {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ef + 1
b4:
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	at = bq
	S = br
	ei = b + 56
	ej = 2
	goto bW
bX:
	bs = 0
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		n = bs
		o = z
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	if au == 1073741823 {
		n = bs
		o = z
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au == 0 {
		bt = z
		goto aD
	}
	n = bs
	o = z
	p = c
	goto b
bZ:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = er
	es = 76
	et = 0
	if er != 0 {
		d = et
		e = es
		f = c
		goto a
	}
	bu = l
	bv = et
	bw = es
	goto q
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, f7, b, c, f8, f9, ci, ga, gb, gc, ab, cj, ck, gd, ge, ac int32
	var cl, cm, cn, bq, gf, co, cp, ad, gg, cq, cr, cs, K, gh, ct, cu int32
	var ae, cv, cw, cx, aS, gi, af, cy, gj, aT, br, cz, cA, cB, cC, aL int32
	var ax, cD, cE, cF, ay, cG, cH, cI, cJ, cK, cL, cM, cN, cO, gk, aU int32
	var cP, cQ, bs, gl, cR, cS, bt, bu, aV, cT, k, bv, cU, cV, gm, bw int32
	var ag, gn, cW, bx, cX, by, cY, gp, s, t, u, gq, cZ, c0, c1, ah int32
	var gr, c2, c3, c4, L, c5, gs, c6, c7, c8, ai, c9, da, db, aW, gt int32
	var dc, aj, gu, aX, aY, dd, de, df, dg, az, aM, dh, di, dj, aA, dk int32
	var dl, dm, dn, do, dp, dq, dr, gv, aZ, ds, dt, bz, bA, bB, du, bC int32
	var bD, dv, aB, bE, bF, bG, bH, bI, gw, bJ, ak, gx, dw, bK, dx, bL int32
	var dy, gy, dz, dA, dB, dC, gz, aC, a0, dD, dE, gA, dF, dG, dH, dI int32
	var gB, gC, dJ, bM, dK, dL, v, w, x, y, z, N, A, B, a1, dM int32
	var bN, bO, bP, aN, aO, dN, dO, dP, dQ, dR, dS, dT, gD, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, bQ, bR, bS, bT, bU, bV, d2, bW, bX, bY, bZ int32
	var b0, d3, q, aD, O, P, Q, R, S, T, aP, al, am, an, gE, gF int32
	var gG, gH, gI, b1, d4, d5, gJ, b2, C, D, E, F, G, H, aE, d6 int32
	var a2, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var a3, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, i, l int32
	var n, o, p, gK, ez, gL, eA, gM, gN, gO, eB, gP, gQ, gR, gS, ao int32
	var eC, eD, eE, eF, eG, eH, gT, a4, eI, eJ, b3, b4, b5, b6, eK, eL int32
	var b7, b8, a5, a6, a7, a8, eM, gU, gV, ap, aq, ar, as, at, eN, eO int32
	var gW, gX, e, f, d, g, a9, eP, eQ, ba, eR, eS, bb, eT, eU, eV int32
	var gY, gZ, g0, aF, g1, eW, g2, g3, g4, eX, g5, g6, g7, g8, au, eY int32
	var eZ, e0, e1, e2, e3, e4, g9, e5, ha, e6, hb, hc, hd, he, e7, hf int32
	var b9, ca, cb, e8, r, aQ, U, aG, V, hg, hh, hi, hj, hk, cc, e9 int32
	var fa, hl, hm, hn, ho, cd, aH, I, J, fb, bc, fc, fd, fe, ff, bd int32
	var fg, fh, be, fi, fj, fk, bf, fl, fm, fn, bg, fo, fp, fq, bh, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, hp, hq, av, ce, fA, fB, hr, hs int32
	var W, X, Y, Z, fC, fD, fE, fF, fG, fH, fI, fJ, j, ht, fK, hu int32
	var fL, hv, hw, hx, fM, hy, hz, hA, hB, aw, fN, fO, fP, fQ, fR, fS int32
	var fT, hC, bi, fU, fV, cf, cg, fW, fX, fY, hD, h, bj, fZ, f0, bk int32
	var f1, f2, bl, f3, f4, hE, f5, bm, aa, hF, bn, aI, aJ int32
	var f6, bo, aR, ch, bp int64
	aK = 0
	f7 = m.G0
	b = f7 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch f8 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	default:
		aI = b
		aJ = aK
	}
h:
	m.G0 = aI + 32
	return aJ
W:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = aC
	m.Env.PyObject_GC_Track(m, bn)
	a = m.M
	aI = b
	aJ = bn
	goto h
c:
	hF = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aI = aa
	aJ = hF
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1328(m, l0)
	a = m.M
	aa = bm
	goto c
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bj == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bk == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bl == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
q:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hE == 0 {
		bm = b
		goto m
	}
	f5 = m.G1
	Fn1460(m)
	a = m.M
	Fn1317(m, f5+10568, h, f5+873)
	a = m.M
	bm = b
	goto m
i:
	fX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < fY {
		bm = b
		goto m
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = fY + 1
	bm = b
	goto m
X:
	if 1073741823 < cg {
		goto i
	}
	fW = cg + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fW
	if fW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto i
d:
	if j == 0 {
		goto i
	}
	ht = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[9])))
	hu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(hu)+64))
	if fL != 0 {
		goto aO
	}
	hv = m.Env.PyObject_Call(m, j, fK, int32(0))
	a = m.M
	aw = hv
Y:
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	fP = 107
	if aw == 0 {
		h = fP
		goto a
	}
	fQ = Fn1457(m, l0, aw, b+28)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	if fQ == 1 {
		goto aP
	}
	if fQ != 0 {
		h = fP
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(fT)))
	cf = fT
	cg = hC
	goto X
ab:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	j = fI
	goto d
j:
	if X == 0 {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if Z == 0 {
		j = Y
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fG {
		j = Y
		goto d
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fH
	if fH != 0 {
		j = Y
		goto d
	}
	fI = Y
	fJ = Z
	goto ab
aQ:
	hr = m.G4
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetObject(m, hs, cp)
	a = m.M
	h = bq
	goto a
k:
	ce = 107
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		h = ce
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		h = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = ce
	goto a
aR:
	hp = m.G4
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetObject(m, hq, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	av = K
	goto k
aN:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 != 0 {
		goto aS
	}
	h = 107
	goto a
aT:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if be == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
t:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf == fk {
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto u
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fn
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == fn {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aQ
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	if bh == fr {
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		goto w
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto x
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if V == 0 {
		j = aG
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fw {
		j = aG
		goto d
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fx
	if fx != 0 {
		j = aG
		goto d
	}
	fI = aG
	fJ = V
	goto ab
f:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = aH
	if bc == 0 {
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fc {
		goto y
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fd
	if fd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		goto z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	bd = 107
	if J == 0 {
		h = bd
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		h = bd
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		h = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	h = bd
	goto a
A:
	hg = m.G12
	if r == hg {
		goto ac
	}
	hh = m.G11
	if r == hh {
		goto ac
	}
	hi = m.G5
	if r != hi {
		goto aU
	}
ac:
	hj = m.G12
	cc = base.B2i32(r == hj)
aV:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e9 {
		goto ad
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fa
	if fa != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if cc < 0 {
		aH = aQ
		I = U
		J = V
		goto f
	}
	if cc != 0 {
		goto aT
	}
	hl = m.Env.PyThreadState_Get(m)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1346(m, hl, hm, hn, ho)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	aH = aQ
	I = U
	J = V
	goto f
aM:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	he = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bp
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bp
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bp
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	if l2 == 0 {
		aH = b9
		I = ca
		J = cb
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e8 {
		r = l2
		aQ = b9
		U = ca
		aG = e7
		V = cb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e8 + 1
	r = l2
	aQ = b9
	U = ca
	aG = e7
	V = cb
	goto A
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 == 0 {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eP {
		goto B
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ
	if eQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ba == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eS
	if eS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bb == 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	eV = m.G1
	Fn1317(m, eV+10548, 110, eV+873)
	a = m.M
	Fn1453(m, l1, b+20, b+24, b+16)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g0
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if aF == 0 {
		aH = e
		I = f
		J = g
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if eW != 0 {
		goto aW
	}
	g2 = m.Env.PyObject_Call(m, d, aF, int32(0))
	a = m.M
	au = g2
ae:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e0 {
		goto ag
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e1
	if e1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	if au == 0 {
		aH = e
		I = f
		J = g
		goto f
	}
	e2 = Fn1457(m, l0, au, b+28)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto ah
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	if e2 == 1 {
		goto aX
	}
	if e2 != 0 {
		aH = e
		I = f
		J = g
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e5
	r = g9
	aQ = e
	U = f
	aG = e5
	V = g
	goto A
aY:
	gW = m.G4
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.Env.PyErr_SetObject(m, gX, c1)
	a = m.M
	e = s
	f = t
	d = k
	g = u
	goto b
l:
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		e = ap
		f = aq
		d = ar
		g = as
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		e = ap
		f = aq
		d = ar
		g = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = ap
	f = aq
	d = ar
	g = as
	goto b
aZ:
	gU = m.G4
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetObject(m, gV, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ap = s
	aq = t
	ar = k
	as = u
	at = L
	goto l
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if 1073741823 < b8 {
		W = a5
		X = a6
		Y = a7
		Z = a8
		goto j
	}
	eM = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eM
	if eM != 0 {
		W = a5
		X = a6
		Y = a7
		Z = a8
		goto j
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	W = a5
	X = a6
	Y = a7
	Z = a8
	goto j
aL:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ch
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ch
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ch
	if l2 == 0 {
		e = b6
		f = b3
		d = b4
		g = b5
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eK < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	W = b6
	X = b3
	Y = b4
	Z = b5
	goto j
e:
	if i == 0 {
		W = l
		X = n
		Y = o
		Z = p
		goto j
	}
	gK = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[9])))
	gL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(gL)+64))
	if eA != 0 {
		goto a1
	}
	gM = m.Env.PyObject_Call(m, i, ez, int32(0))
	a = m.M
	ao = gM
aj:
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto ak
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eD
	if eD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	if ao == 0 {
		e = l
		f = n
		d = o
		g = p
		goto b
	}
	eE = Fn1457(m, l0, ao, b+28)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto al
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	if eE == 1 {
		goto a2
	}
	if eE != 0 {
		e = l
		f = n
		d = o
		g = p
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(eH)))
	b7 = eH
	b8 = gT
	a5 = l
	a6 = n
	a7 = o
	a8 = p
	goto ai
am:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	i = et
	l = eu
	n = ev
	o = ew
	p = ex
	goto e
a3:
	if al == 0 {
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		goto E
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ee
	if ee != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ef
	if am == ef {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ei
	if an == ei {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aP
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = em
	if a3 == em {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < en {
		goto H
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eo
	if eo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if T == 0 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ep {
		goto I
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eq
	if eq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if S == 0 {
		i = aD
		l = O
		n = P
		o = Q
		p = R
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		i = aD
		l = O
		n = P
		o = Q
		p = R
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		i = aD
		l = O
		n = P
		o = Q
		p = R
		goto e
	}
	et = aD
	eu = O
	ev = P
	ew = Q
	ex = R
	ey = S
	goto am
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aE
	if a2 == 0 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
J:
	if H == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if G == 0 {
		e = C
		f = D
		d = E
		g = F
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eb {
		e = C
		f = D
		d = E
		g = F
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ec
	if ec != 0 {
		e = C
		f = D
		d = E
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = C
	f = D
	d = E
	g = F
	goto b
L:
	gE = m.G12
	if q == gE {
		goto an
	}
	gF = m.G11
	if q == gF {
		goto an
	}
	gG = m.G5
	if q != gG {
		goto a4
	}
an:
	gH = m.G12
	b1 = base.B2i32(q == gH)
a5:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	if b1 < 0 {
		C = O
		D = P
		E = Q
		F = R
		G = S
		H = T
		aE = aP
		goto g
	}
	if b1 != 0 {
		goto a3
	}
	gJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1346(m, gJ, al, am, an)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	C = O
	D = P
	E = Q
	F = R
	G = S
	H = T
	aE = aP
	goto g
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aR
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aR
	if l2 == bY {
		C = bU
		D = bV
		E = bS
		F = bW
		G = b0
		H = bX
		aE = bZ
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d3 {
		q = l2
		aD = d2
		O = bU
		P = bV
		Q = bS
		R = bW
		S = b0
		T = bX
		aP = bZ
		al = bT
		am = bR
		an = bQ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d3 + 1
	q = l2
	aD = d2
	O = bU
	P = bV
	Q = bS
	R = bW
	S = b0
	T = bX
	aP = bZ
	al = bT
	am = bR
	an = bQ
	goto L
aJ:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bo
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bo
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bo
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bo
	if l2 != 0 {
		goto a6
	}
	a1 = 0
	Fn1301(m, a1)
	a = m.M
	Fn1301(m, a1)
	a = m.M
	Fn1301(m, a1)
	a = m.M
	dM = m.G1
	Fn1317(m, dM+10548, 111, dM+873)
	a = m.M
	Fn1453(m, l1, b+16, b+24, b+20)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if aN == a1 {
		C = y
		D = v
		E = w
		F = x
		G = A
		H = z
		aE = B
		goto g
	}
	aO = Fn1354(m, N, aN)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	dP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	if aO == 0 {
		C = y
		D = v
		E = w
		F = x
		G = A
		H = z
		aE = B
		goto g
	}
	dR = Fn1457(m, l0, aO, b+28)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	if dR == 1 {
		goto a7
	}
	if dR != 0 {
		C = y
		D = v
		E = w
		F = x
		G = A
		H = z
		aE = B
		goto g
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dU
	q = gD
	aD = dU
	O = y
	P = v
	Q = w
	R = x
	S = A
	T = z
	aP = B
	al = bN
	am = bO
	an = bP
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bJ = gw
a8:
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ak == 0 {
		goto a9
	}
	gx = m.G5
	if ak != gx {
		goto ba
	}
a9:
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if dw != 0 {
		bJ = dw
		goto a8
	}
	bK = 0
	dz = bK
	dA = bK
	dB = bK
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		aC = aB
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC + 1
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = gz
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	gA = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[10])))
	if dF == 0 {
		goto bd
	}
	dG = m.G1
	dH = dF + -1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[10]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dG+822756+dH<<2+712)))
	m.Env.X_Py_NewReference(m, dI)
	a = m.M
	bn = dI
	goto W
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = f6
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = du
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f6
	if l2 == du {
		ap = bB
		aq = bz
		ar = bA
		as = bD
		at = bC
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dv {
		aB = l2
		bE = bB
		bF = bz
		bG = bA
		bH = bD
		bI = bC
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dv + 1
	aB = l2
	bE = bB
	bF = bz
	bG = bA
	bH = bD
	bI = bC
	goto M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cU {
		goto as
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cV
	if cV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bw = gm
be:
	ag = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ag == 0 {
		goto bf
	}
	gn = m.G5
	if ag != gn {
		goto bg
	}
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cW != 0 {
		bw = cW
		goto be
	}
	bx = 0
	s = bx
	t = bx
	u = bx
bh:
	gq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[11])))
	ah = m.Env.X_PyType_Lookup(m, c0, c1)
	a = m.M
	if ah == 0 {
		goto aY
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gr)+136))
	if c2 != 0 {
		goto bi
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		L = ah
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c3 + 1
	L = ah
at:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	gs = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[12])))
	ai = m.Env.X_PyType_Lookup(m, c7, c8)
	a = m.M
	if ai == c5 {
		goto aZ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if da != 0 {
		goto bj
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = db + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dc = c9
	aj = ai
bl:
	gu = m.G21
	if dc == gu {
		goto bm
	}
	az = 0
	aM = aj
	dh = b + 8
	di = -2147483648
bn:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = Fn1313(m, aM, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	if az == dj {
		goto O
	}
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
au:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = do
	if aA == do {
		ap = s
		aq = t
		ar = k
		as = u
		at = L
		goto l
	}
	dp = Fn1457(m, l0, aA, b+28)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if dp == 1 {
		goto bo
	}
	if dp != 0 {
		ap = s
		aq = t
		ar = k
		as = u
		at = L
		goto l
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = gv
	bE = s
	bF = t
	bG = k
	bH = u
	bI = L
	goto M
aw:
	if 1073741823 < bu {
		k = aV
		goto n
	}
	cT = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cT
	if cT != 0 {
		k = aV
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	k = aV
	goto n
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gl
	if l2 == 0 {
		av = bs
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cR {
		k = bs
		goto n
	}
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS
	bt = l2
	bu = cS
	aV = bs
	goto aw
aG:
	f9 = m.G5
	if l2 == f9 {
		goto bp
	}
	ci = 102
	if l2 == 0 {
		h = ci
		goto a
	}
	ga = m.G1
	gb = m.G10
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+33026)
	a = m.M
	h = ci
	goto a
bp:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj + 1
bq:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = m.Env.PyObject_VectorcallMethod(m, ge, b+4, int32(-2147483647), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto ax
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	bq = 107
	if ac == cn {
		h = bq
		goto a
	}
	gf = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[11])))
	ad = m.Env.X_PyType_Lookup(m, co, cp)
	a = m.M
	if ad == 0 {
		goto aQ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gg)+136))
	if cq != 0 {
		goto br
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		K = ad
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr + 1
	K = ad
ay:
	gh = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[12])))
	ae = m.Env.X_PyType_Lookup(m, ct, cu)
	a = m.M
	if ae == 0 {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+136))
	if cw != 0 {
		goto bs
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = ae
	cy = cv
bu:
	gj = m.G21
	if cy == gj {
		goto bv
	}
	aL = af
	ax = 0
	cD = b + 8
	cE = -2147483648
bw:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = Fn1313(m, aL, cD, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ax == cF {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	cI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cI {
		goto az
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ
	if cJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	if ay == cK {
		av = K
		goto k
	}
	cL = Fn1457(m, l0, ay, b+28)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cM {
		goto aA
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if cL == 1 {
		goto bx
	}
	if cL != 0 {
		av = K
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(cO)))
	bt = cO
	bu = gk
	aV = K
	goto aw
br:
	cs = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac, co)
	a = m.M
	if cs == 0 {
		h = bq
		goto a
	}
	K = cs
	goto ay
bs:
	aS = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, ae, ac, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	if aS == 0 {
		av = K
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	af = aS
	cy = gi
	goto bu
bv:
	aT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	br = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cz + 1
by:
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		goto aB
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	aL = aT
	ax = br
	cD = b + 4
	cE = 1
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto Q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cQ
	if cQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aa = b
	goto c
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX + 1
bA:
	by = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cY + 1
bB:
	gp = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	s = ag
	t = by
	u = gp
	goto bh
bi:
	c4 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, ah, cZ, c0)
	a = m.M
	if c4 == 0 {
		e = s
		f = t
		d = k
		g = u
		goto b
	}
	L = c4
	goto at
bj:
	aW = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, ai, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	if aW == 0 {
		ap = s
		aq = t
		ar = k
		as = u
		at = L
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dc = gt
	aj = aW
	goto bl
bm:
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dd {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dd + 1
bC:
	de = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < de {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = de + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < df {
		goto aC
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg
	if dg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	az = aX
	aM = aY
	dh = b + 4
	di = 1
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ds {
		goto R
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dt
	if dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aa = b
	goto c
ba:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx + 1
bE:
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dy {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dy + 1
bF:
	gy = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	dz = ak
	dA = bL
	dB = gy
	goto bb
bd:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[14])))
	dJ = m.Env.X_PyObject_GC_New(m, gC)
	a = m.M
	if dJ != 0 {
		bn = dJ
		goto W
	}
	bM = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		aI = b
		aJ = bM
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		aI = b
		aJ = bM
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aI = b
	aJ = bM
	goto h
a7:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aa = b
	goto c
a6:
	if z == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if B == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if A == 0 {
		i = N
		l = y
		n = v
		o = w
		p = x
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		i = N
		l = y
		n = v
		o = w
		p = x
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 == 0 {
		et = N
		eu = y
		ev = v
		ew = w
		ex = x
		ey = A
		goto am
	}
	i = N
	l = y
	n = v
	o = w
	p = x
	goto e
a4:
	gI = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	b1 = gI
	goto a5
a1:
	gN = m.G1
	gO = m.Env.Py_EnterRecursiveCall(m, gN+12646)
	a = m.M
	if gO != 0 {
		goto aD
	}
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, i, ez, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eB != 0 {
		ao = eB
		goto aj
	}
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP != 0 {
		goto aD
	}
	gQ = m.G1
	gR = m.G14
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetString(m, gS, gQ+45831)
	a = m.M
aD:
	ao = 0
	goto aj
a2:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eI {
		goto U
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eJ
	if eJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aa = b
	goto c
a0:
	eL = eK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eL
	b7 = l2
	b8 = eL
	a5 = b6
	a6 = b3
	a7 = b4
	a8 = b5
	goto ai
aW:
	g3 = m.G1
	g4 = m.Env.Py_EnterRecursiveCall(m, g3+12646)
	a = m.M
	if g4 != 0 {
		goto aE
	}
	eX = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, d, aF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eX != 0 {
		au = eX
		goto ae
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 != 0 {
		goto aE
	}
	g6 = m.G1
	g7 = m.G14
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+45831)
	a = m.M
aE:
	au = 0
	goto ae
aX:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ha
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e6
	hb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	hc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aa = b
	goto c
aU:
	hk = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	cc = hk
	goto aV
aS:
	fy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fy {
		goto i
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fz
	cf = l2
	cg = fz
	goto X
aO:
	hw = m.G1
	hx = m.Env.Py_EnterRecursiveCall(m, hw+12646)
	a = m.M
	if hx != 0 {
		goto aF
	}
	fM = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, j, fK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fM != 0 {
		aw = fM
		goto Y
	}
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto aF
	}
	hz = m.G1
	hA = m.G14
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+45831)
	a = m.M
aF:
	aw = 0
	goto Y
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto V
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aa = b
	goto c
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, fh, b, bD, aD, bE, aT, bF, aU, bG, aV, bH, fi, fj, aW, bI int32
	var aX, bJ, aY, bK, aE, fk, fl, fm, fn, fo, bL, bM, aZ, a0, fp, a1 int32
	var a2, R, S, fq, fr, fs, ft, bN, bO, bP, f, L, fu, a3, fv, ae int32
	var bQ, bR, fw, fx, fy, bS, t, fz, fA, a4, a5, bT, bU, bV, bW, bX int32
	var T, af, bY, bZ, o, b0, b1, b2, b3, a6, fB, fC, fD, fE, b4, b5 int32
	var b6, b7, b8, b9, fF, a7, fG, ag, ca, cb, fH, fI, fJ, cc, k, fK int32
	var cd, fL, ce, fM, fN, u, cf, cg, ch, fO, ci, fP, cj, fQ, fR, U int32
	var ck, cl, fS, fT, a8, a9, cm, cn, co, cp, cq, ah, V, cr, cs, p int32
	var ct, cu, cv, cw, cx, cy, ba, fU, fV, fW, fX, cz, cA, cB, cC, cD int32
	var cE, fY, bb, fZ, ai, cF, cG, f0, f1, f2, cH, N, cI, f3, bc, f4 int32
	var aj, cJ, cK, f5, f6, f7, cL, W, f8, f9, cM, cN, cO, cP, cQ, cR int32
	var ga, gb, cS, g, cT, cU, cV, gc, bd, gd, ak, cW, cX, ge, gf, gg int32
	var cY, O, cZ, c0, c1, l, c2, gh, gi, c3, c4, c5, c6, c7, aF, gj int32
	var c8, h, be, aG, j, v, gk, gl, c9, gm, bf, da, bg, db, dc, bh int32
	var bi, dd, de, gn, gp, gq, df, dg, dh, di, dj, dk, bj, i, aH, dl int32
	var dm, dn, gr, bk, gs, al, do, dp, gt, gu, gv, dq, w, gw, gx, bl int32
	var bm, dr, ds, dt, du, dv, am, X, dw, dx, q, dy, dz, dA, dB, bn int32
	var gy, gz, gA, gB, dC, dD, dE, dF, gC, bo, dG, gD, gE, C, D, bp int32
	var dH, dI, an, ao, ap, aI, aJ, aK, dJ, dK, gF, gG, gH, dL, dM, dN int32
	var c, gI, dO, gJ, bq, gK, aq, dP, dQ, gL, gM, gN, dR, P, dS, dT int32
	var dU, aL, gO, gP, gQ, ar, gR, gS, gT, gU, dV, x, gV, gW, gX, gY int32
	var gZ, br, dW, dX, dY, dZ, g0, bs, g1, as, d0, d1, g2, g3, g4, d2 int32
	var y, g5, g6, bt, bu, d3, d4, d5, d6, d7, at, Y, d8, d9, r, ea int32
	var eb, ec, ed, g7, g8, g9, ha, ee, ef, eg, eh, ei, ej, hb, bv, hc int32
	var au, ek, el, hd, he, hf, em, n, hg, en, hh, eo, hi, hj, z, ep int32
	var eq, hk, er, hl, es, hm, hn, Z, et, eu, ho, hp, bw, bx, ev, ew int32
	var ex, ey, ez, av, aa, eA, eB, s, eC, eD, eE, eF, eG, eH, hq, hr int32
	var hs, ht, eI, eJ, eK, eL, eM, hu, eN, hv, by, hw, aw, eO, eP, hx int32
	var hy, hz, eQ, eR, bz, bA, bB, ab, ax, ay, az, aA, eS, eT, eU, E int32
	var Q, F, G, H, eV, eW, eX, eY, I, J, K, eZ, e0, ac, ad, d int32
	var e, e1, A, B, e2, e3, aM, e4, e5, aN, e6, e7, aO, e8, e9, aB int32
	var aP, hA, hB, hC, aQ, fa, fb, aR, fc, fd, aS, fe, ff, fg, aC int32
	var hD, hE int64
	_, _ = fm, hC
	bC = 0
	fh = m.G0
	b = fh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bD = m.G1
	hD = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hE
	if l3 == bC {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto i
	}
	if aD == 0 {
		goto G
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 52081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 24961
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, aE+94797, b)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
s:
	fg = m.G1
	Fn1806(m, fg+52054, 949, fg+2056)
	a = m.M
	aC = 0
k:
	m.G0 = b + 96
	return aC
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ == 0 {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto j
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fb
	if fb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 52081
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 24961
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aP+94797, b+32)
	a = m.M
	goto i
aV:
	aB = S + 2
	goto d
aW:
	aB = S + 3
	goto d
aX:
	aB = l2 + a0
	goto d
l:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fu = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[18])))
	fv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a3, fv)
	a = m.M
	if ae == 0 {
		goto aY
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bQ {
		t = ae
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ + 1
	t = ae
J:
	fz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fA = m.G21
	if fz == fA {
		goto aZ
	}
	bX = b + 68
	T = 0
	af = t
	bY = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bZ = 0
	o = Fn1802(m, af, bX, bY, bZ)
	a = m.M
	if T == bZ {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	a6 = 0
	if o != 0 {
		goto a1
	}
	d = a6
	e = 953
a:
	e1 = m.G1
	Fn1806(m, e1+52054, e, e1+2056)
	a = m.M
	A = 0
	B = d
e:
	if B == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aM == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN == 0 {
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e6 {
		goto w
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e7
	if e7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		aC = A
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e8 {
		aC = A
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e9
	if e9 != 0 {
		aC = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aC = A
	goto k
L:
	bL = 3
	bM = l2 & bL
	if bM == bL {
		a2 = l2
		goto a2
	}
	aZ = b + 80 + l2<<2
	a0 = 0
a3:
	fp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fp == 0 {
		goto aX
	}
	a1 = a0 + 1
	if bM^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto a3
	}
	a2 = l2 + a1
a2:
	if uint32(l2) < 3 {
		goto l
	}
	R = b + 80 + a2<<2
	S = a2
a4:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if fq == 0 {
		aB = S
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if fr != 0 {
		goto a5
	}
	aB = S + 1
	goto d
aS:
	fn = m.G1
	fo = Fn2072(m, l3, bE, b+64, b+80, l2, aD, fn+52081)
	a = m.M
	if fo < 0 {
		goto i
	}
	goto L
G:
	if l2 != 3 {
		goto aU
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bI {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bI + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bJ + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bK + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	goto l
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	fi = m.G1
	fj = Fn2072(m, l3, bE, b+64, b+80, l2, aD, fi+52081)
	a = m.M
	if fj < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto L
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	goto H
aT:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	goto I
a5:
	fs = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if fs == 0 {
		goto aV
	}
	ft = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if ft == 0 {
		goto aW
	}
	bN = S + 4
	if bN != 3 {
		R = R + 16
		S = bN
		goto a4
	}
	goto l
M:
	d = 0
	e = 953
	goto a
aY:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto bc
	}
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, bR, fx)
	a = m.M
	if fy == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	bS = Fn1813(m, a3)
	a = m.M
	if bS == 0 {
		goto M
	}
	t = bS
	goto J
aZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bX = b + 64
	T = a5
	af = a4
	bY = 2
	goto a0
a1:
	fB = m.G12
	if o == fB {
		goto O
	}
	fC = m.G11
	if o == fC {
		goto O
	}
	fD = m.G5
	if o != fD {
		goto bf
	}
O:
	fE = m.G12
	b6 = base.B2i32(o == fE)
bg:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if b6 != 0 {
		goto x
	}
	b9 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[17])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[19])))
	fG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a7, fG)
	a = m.M
	if ag == 0 {
		goto bh
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		k = ag
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca + 1
	k = ag
Q:
	fK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[20])))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if ce == 0 {
		goto bi
	}
	fM = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, L, cd)
	a = m.M
	u = fM
bj:
	cf = 0
	cg = 954
	if u != 0 {
		goto bk
	}
	ch = 0
	E = ch
	Q = k
	F = cg
	G = cf
	H = ch
m:
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		goto R
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eW
	if eW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	if E == 0 {
		I = F
		J = G
		K = H
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		I = F
		J = G
		K = H
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		I = F
		J = G
		K = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	I = F
	J = G
	K = H
n:
	if J == 0 {
		ac = I
		ad = K
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		ac = I
		ad = K
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		ac = I
		ad = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ac = I
	ad = K
f:
	d = ad
	e = ac
	goto a
o:
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	eU = 0
	if ax == eU {
		I = ay
		J = az
		K = aA
		goto n
	}
	E = eU
	Q = ax
	F = ay
	G = az
	H = aA
	goto m
g:
	gI = m.G5
	if c == gI {
		goto b
	}
	dO = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[17])))
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[21])))
	gK = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bq, gK)
	a = m.M
	if aq == 0 {
		goto bl
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		P = aq
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
	P = aq
T:
	dS = m.Env.PyObject_IsInstance(m, f, P)
	a = m.M
	if dS != -1 {
		goto bm
	}
	bz = P
	bA = 0
	bB = 965
U:
	ab = bz
	ax = bA
	ay = bB
	az = 0
	aA = c
	goto o
x:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bn:
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dL = m.Env.PyObject_VectorcallMethod(m, gH, b+64, int32(-2147483645), int32(0))
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto V
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if dL != 0 {
		c = dL
		goto g
	}
	d = 0
	e = 961
	goto a
p:
	dJ = 0
	ab = aI
	ax = dJ
	ay = aJ
	az = dJ
	aA = aK
	goto o
bf:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto bg
	}
	aI = o
	aJ = 953
	aK = b4
	goto p
bh:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto W
	}
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cb, fI)
	a = m.M
	if fJ != 0 {
		goto bo
	}
	d = a6
	e = 954
	goto a
W:
	cc = Fn1813(m, a7)
	a = m.M
	if cc != 0 {
		k = cc
		goto Q
	}
	d = a6
	e = 954
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bi:
	fN = m.Env.PyObject_GetAttr(m, L, cd)
	a = m.M
	u = fN
	goto bj
bk:
	fO = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[23])))
	fP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cj == 0 {
		goto bp
	}
	fQ = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, u, ci)
	a = m.M
	U = fQ
bq:
	if U != 0 {
		goto br
	}
	E = u
	Q = k
	F = cg
	G = cf
	H = 0
	goto m
bp:
	fR = m.Env.PyObject_GetAttr(m, u, ci)
	a = m.M
	U = fR
	goto bq
br:
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	fS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fT = m.G21
	if fS == fT {
		goto bs
	}
	cq = b + 68
	ah = k
	V = 0
	cr = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cs = 0
	p = Fn1802(m, ah, cq, cr, cs)
	a = m.M
	if V == cs {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	ba = 0
	if p != 0 {
		goto bu
	}
	d = ba
	e = 954
	goto a
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cm + 1
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn + 1
bw:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cq = b + 64
	ah = a8
	V = a9
	cr = 2
	goto bt
bu:
	fU = m.G12
	if p == fU {
		goto ab
	}
	fV = m.G11
	if p == fV {
		goto ab
	}
	fW = m.G5
	if p != fW {
		goto bx
	}
ab:
	fX = m.G12
	cB = base.B2i32(p == fX)
by:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	if cB == 0 {
		goto x
	}
	cE = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[17])))
	bb = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[24])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bb, fZ)
	a = m.M
	if ai == 0 {
		goto bz
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		N = ai
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF + 1
	N = ai
ad:
	cI = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[17])))
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[25])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bc, f4)
	a = m.M
	if aj == 0 {
		goto bA
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		W = aj
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	W = aj
ae:
	f8 = m.Env.PyObject_IsInstance(m, f, N)
	a = m.M
	if f8 != 0 {
		cM = 0
		goto bB
	}
	f9 = m.Env.PyObject_IsInstance(m, f, W)
	a = m.M
	cM = base.B2i32(f9 == 0)
bB:
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if cM != 0 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cS = 0
	g = m.Env.PyObject_VectorcallMethod(m, gb, b+64, int32(-2147483646), cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto ah
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	if g != 0 {
		goto bD
	}
	d = cS
	e = 957
	goto a
bx:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cz <= cA {
		cB = cA
		goto by
	}
	aI = p
	aJ = 954
	aK = cz
	goto p
bz:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ai
	}
	f0 = m.G15
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cG, f1)
	a = m.M
	if f2 != 0 {
		goto bE
	}
	d = ba
	e = 955
	goto a
ai:
	cH = Fn1813(m, bb)
	a = m.M
	if cH != 0 {
		N = cH
		goto ad
	}
	d = ba
	e = 955
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aj:
	aI = N
	aJ = 955
	aK = 0
	goto p
bA:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bF
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cK, f6)
	a = m.M
	if f7 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cL = Fn1813(m, bc)
	a = m.M
	if cL == 0 {
		goto aj
	}
	W = cL
	goto ae
bD:
	cV = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[17])))
	bd = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[21])))
	gd = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bd, gd)
	a = m.M
	if ak == 0 {
		goto bG
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cW {
		O = ak
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW + 1
	O = ak
ak:
	cZ = m.Env.PyObject_IsInstance(m, f, O)
	a = m.M
	if cZ != -1 {
		goto bH
	}
	aI = O
	aJ = 958
	aK = g
	goto p
al:
	ac = 958
	ad = g
	goto f
bG:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bI
	}
	ge = m.G15
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cX, gf)
	a = m.M
	if gg == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cY = Fn1813(m, bd)
	a = m.M
	if cY == 0 {
		goto al
	}
	O = cY
	goto ak
bH:
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if cZ == 0 {
		c = g
		goto g
	}
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		ac = 959
		ad = g
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G30
	if c2 == gh {
		goto bJ
	}
	gi = m.G31
	if c2 != gi {
		goto bK
	}
bJ:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		h = g
		be = c3
		aG = c3
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + 1
	c5 = 0
	h = g
	be = c5
	aG = c5
an:
	j = 0
	v = be
z:
	if aG != 0 {
		goto bL
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gl = m.G30
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gk != gl {
		goto bM
	}
	if c9 <= v {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(gm+v<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bf)))
	if da < 1073741824 {
		dc = da
		bh = bf
		goto ao
	}
	bi = bf
ap:
	i = bi
	aH = v + 1
bN:
	if j == 0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	dn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[17])))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[27])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bk, gs)
	a = m.M
	if al == 0 {
		goto bO
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		w = al
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = do + 1
	w = al
aq:
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G21
	if gw == gx {
		goto bP
	}
	dv = -2147483647
	am = w
	X = 0
	dw = b + 68
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	dx = 0
	q = Fn1802(m, am, dw, dv, dx)
	a = m.M
	if X == dx {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	dA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dA {
		goto ar
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ar:
	bn = 0
	if q == bn {
		C = i
		D = bn
		goto c
	}
	gy = m.G12
	if q == gy {
		goto as
	}
	gz = m.G11
	if q == gz {
		goto as
	}
	gA = m.G5
	if q != gA {
		goto bR
	}
as:
	gB = m.G12
	dD = base.B2i32(q == gB)
bS:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto at
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	if dD != 0 {
		j = i
		v = aH
		goto z
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gC <= bo {
		goto bT
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bo + 1
	gD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(gD+bo<<2))) = i
	j = i
	v = aH
	goto z
h:
	ab = l
	ax = an
	ay = ao
	az = ap
	aA = g
	goto o
bK:
	c6 = 959
	c7 = 0
	aF = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aF == 0 {
		ab = l
		ax = 0
		ay = c6
		az = c7
		aA = g
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if c8 == 0 {
		an = aF
		ao = c6
		ap = c7
		goto h
	}
	h = aF
	be = -1
	aG = c8
	goto an
c:
	bp = 959
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		an = h
		ao = bp
		ap = D
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		an = h
		ao = bp
		ap = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = h
	ao = bp
	ap = D
	goto h
bV:
	C = i
	D = bn
	goto c
bW:
	bj = 0
	if j == bj {
		goto bX
	}
	C = j
	D = bj
	goto c
q:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto au
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	if j == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		c = l
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		c = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = l
	goto g
bL:
	dd = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dd != 0 {
		i = dd
		aH = v
		goto bN
	}
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto q
	}
	gn = m.G25
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn1841(m, de, gp)
	a = m.M
	if gq == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ao:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dc + 1
	bi = bh
	goto ap
bM:
	if c9 <= v {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < db {
		bi = bg
		goto ap
	}
	dc = db
	bh = bg
	goto ao
bX:
	an = h
	ao = 959
	ap = bj
	goto h
bO:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto av
	}
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dp, gu)
	a = m.M
	if gv != 0 {
		goto bY
	}
	C = i
	D = 0
	goto c
av:
	dq = Fn1813(m, bk)
	a = m.M
	if dq != 0 {
		w = dq
		goto aq
	}
	C = i
	D = 0
	goto c
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bP:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dr {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dr + 1
bZ:
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ds + 1
b0:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto aw
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	dv = 2
	am = bl
	X = bm
	dw = b + 64
	goto bQ
bR:
	dC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dC {
		dD = dC
		goto bS
	}
	C = i
	D = q
	goto c
bT:
	gE = m.Env.PyList_Append(m, l, i)
	a = m.M
	if gE == 0 {
		j = i
		v = aH
		goto z
	}
	goto bV
ax:
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if eR <= 1073741823 {
		goto b1
	}
	A = c
	B = c
	goto e
b:
	eN = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[17])))
	by = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[28])))
	hw = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hv, by, hw)
	a = m.M
	if aw == 0 {
		goto b2
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		A = aw
		B = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
	A = aw
	B = c
	goto e
bl:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ay
	}
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dQ, gM)
	a = m.M
	if gN != 0 {
		goto b3
	}
	d = c
	e = 965
	goto a
ay:
	dR = Fn1813(m, bq)
	a = m.M
	if dR != 0 {
		P = dR
		goto T
	}
	d = c
	e = 965
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto az
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	if dS == 0 {
		goto aA
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if gO&16 == 0 {
		goto b4
	}
	gP = m.G33
	gQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[29])))
	if aL == gP {
		goto D
	}
	gR = m.G5
	if ar == gR {
		goto D
	}
	gS = m.G34
	if aL != gS {
		goto b5
	}
	if c == ar {
		goto b
	}
D:
	dV = 967
	x = m.Env.PyObject_RichCompare(m, c, ar, int32(2))
	a = m.M
	if x == 0 {
		d = c
		e = dV
		goto a
	}
	gV = m.G12
	if x == gV {
		goto aB
	}
	gW = m.G11
	if x == gW {
		goto aB
	}
	gX = m.G5
	if x != gX {
		goto b6
	}
aB:
	gY = m.G12
	br = base.B2i32(x == gY)
b7:
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	if br < 0 {
		d = c
		e = dV
		goto a
	}
	dY = br
b8:
	if dY != 0 {
		goto b
	}
b4:
	dZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[17])))
	bs = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[27])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bs, g1)
	a = m.M
	if as == 0 {
		goto b9
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		y = as
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d0 + 1
	y = as
aD:
	g5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g6 = m.G21
	if g5 == g6 {
		goto ca
	}
	d7 = b + 68
	at = y
	Y = 0
	d8 = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	d9 = 0
	r = Fn1802(m, at, d7, d8, d9)
	a = m.M
	if Y == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ec {
		goto aE
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ed
	if ed != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	if r != 0 {
		goto cc
	}
	d = c
	e = 967
	goto a
aA:
	ej = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[17])))
	bv = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[19])))
	hc = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bv, hc)
	a = m.M
	if au == 0 {
		goto cd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		n = au
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ek + 1
	n = au
aF:
	hg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[20])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if eo == 0 {
		goto ce
	}
	hi = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, L, en)
	a = m.M
	z = hi
cf:
	ep = 0
	eq = 971
	if z != 0 {
		goto cg
	}
	E = 0
	Q = n
	F = eq
	G = ep
	H = c
	goto m
b5:
	gT = m.G20
	if aL != gT {
		goto D
	}
	if c == ar {
		goto b
	}
	gU = m.Env.PyUnicode_Equal(m, c, ar)
	a = m.M
	dY = base.B2i32(gU != 0)
	goto b8
b6:
	gZ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	br = gZ
	goto b7
b9:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aG
	}
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, d1, g3)
	a = m.M
	if g4 != 0 {
		goto ch
	}
	d = c
	e = 967
	goto a
aG:
	d2 = Fn1813(m, bs)
	a = m.M
	if d2 != 0 {
		y = d2
		goto aD
	}
	d = c
	e = 967
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
ca:
	bt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d3 + 1
ci:
	d4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = d4 + 1
cj:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto aH
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	d7 = b + 64
	at = bt
	Y = bu
	d8 = 2
	goto cb
cc:
	g7 = m.G12
	if r == g7 {
		goto aI
	}
	g8 = m.G11
	if r == g8 {
		goto aI
	}
	g9 = m.G5
	if r != g9 {
		goto ck
	}
aI:
	ha = m.G12
	eg = base.B2i32(r == ha)
cl:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	if eg != 0 {
		goto b
	}
	goto aA
ck:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ee <= ef {
		eg = ef
		goto cl
	}
	bz = r
	bA = ee
	bB = 967
	goto U
cd:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aK
	}
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, el, he)
	a = m.M
	if hf != 0 {
		goto cm
	}
	d = c
	e = 971
	goto a
aK:
	em = Fn1813(m, bv)
	a = m.M
	if em != 0 {
		n = em
		goto aF
	}
	d = c
	e = 971
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
ce:
	hj = m.Env.PyObject_GetAttr(m, L, en)
	a = m.M
	z = hj
	goto cf
cg:
	hk = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[23])))
	hl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	es = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if es == 0 {
		goto cn
	}
	hm = m.T0[es].(func(*base.Module, int32, int32) int32)(m, z, er)
	a = m.M
	Z = hm
co:
	if Z != 0 {
		goto cp
	}
	E = z
	Q = n
	F = eq
	G = ep
	H = c
	goto m
cn:
	hn = m.Env.PyObject_GetAttr(m, z, er)
	a = m.M
	Z = hn
	goto co
cp:
	et = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < et {
		goto aL
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eu
	if eu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	ho = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hp = m.G21
	if ho == hp {
		goto cq
	}
	ez = b + 68
	av = n
	aa = 0
	eA = -2147483647
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	eB = 0
	s = Fn1802(m, av, ez, eA, eB)
	a = m.M
	if aa == eB {
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eC {
		goto F
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eD
	if eD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	eE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	if s != 0 {
		goto cs
	}
	d = c
	e = 971
	goto a
cq:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ev {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ev + 1
ct:
	ew = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ew {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ew + 1
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	ez = b + 64
	av = bw
	aa = bx
	eA = 2
	goto cr
cs:
	hq = m.G12
	if s == hq {
		goto aP
	}
	hr = m.G11
	if s == hr {
		goto aP
	}
	hs = m.G5
	if s != hs {
		goto cv
	}
aP:
	ht = m.G12
	eK = base.B2i32(s == ht)
cw:
	eL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eL {
		goto aQ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eM
	if eM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	if eK == 0 {
		goto ax
	}
	hu = m.Env.PyObject_Size(m, c)
	a = m.M
	switch hu + 1 {
	case 0:
		d = c
		e = 972
		goto a
	case 1:
		goto b
	default:
		goto ax
	}
cv:
	eI = 0
	eJ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if eI <= eJ {
		eK = eJ
		goto cw
	}
	bz = s
	bA = eI
	bB = 971
	goto U
b2:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto aR
	}
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, eP, hy)
	a = m.M
	if hz != 0 {
		goto cx
	}
	d = c
	e = 976
	goto a
aR:
	eQ = Fn1813(m, by)
	a = m.M
	if eQ != 0 {
		A = eQ
		B = c
		goto e
	}
	d = c
	e = 976
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
	A = c
	B = c
	goto e
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, gj, b, ct, bG, cu, gk, gl, d, cv, O, bH, cw, gm, gn, gp int32
	var gq, gr, cx, cy, bI, gs, gt, gu, gv, bJ, e, gw, cz, gx, cA, gy int32
	var gz, t, h, gA, gB, gC, gD, cB, cC, aT, gE, gF, gG, cD, cE, cF int32
	var gH, cG, gI, cH, gJ, gK, U, cI, gL, gM, gN, cJ, cK, cL, gO, bK int32
	var gP, aA, cM, cN, gQ, gR, gS, cO, C, gT, gU, bL, bM, cP, cQ, cR int32
	var cS, V, cT, ao, cU, gV, W, cV, ap, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, aU, c5, gW, gX, gY, c6, c7, gZ, c8, g0, c9, g1, g2, u int32
	var aV, g3, g4, g5, g6, da, db, dc, dd, de, g7, df, g8, dg, g9, ha int32
	var X, dh, hb, hc, hd, di, dj, he, dk, hf, dl, hg, hh, i, dm, hi int32
	var hj, hk, hl, dn, do, bN, dp, Y, dq, hm, dr, hn, ds, ho, hp, D int32
	var bO, aB, bP, c, dt, du, dv, hq, dw, hr, dx, hs, ht, Z, dy, dz int32
	var aW, hu, hv, dA, dB, f, dC, dD, bQ, hw, dE, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, aX, v, bR, hI, dF, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, aY, A, bS, hU, hV, dG, hW, hX, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, bT, hY, E, aZ, dP, dQ, hZ, dR, dS, dT int32
	var bU, aq, aC, aD, bV, dU, h0, dV, dW, dX, h1, dY, dZ, d0, d1, d2 int32
	var d3, h2, d4, h3, d5, h4, h5, h6, h7, d6, d7, h8, P, Q, h9, ia int32
	var ib, d8, d9, ea, B, eb, ec, ed, ee, ef, eg, ic, id, g, eh, bW int32
	var ei, ej, ek, ie, ig, ih, ii, el, em, bX, ij, en, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, a0, aa, iv, iw, j, eo, ep, w, a1 int32
	var eq, er, a2, es, ix, iy, iz, iA, iB, iC, iD, bY, iE, iF, et, eu int32
	var ev, ew, iG, iH, ex, iI, bZ, ey, iJ, iK, b0, a3, a4, iL, a5, b1 int32
	var ez, a6, b2, eA, eB, eC, iM, b3, iN, aE, eD, eE, iO, iP, iQ, eF int32
	var F, iR, eG, iS, eH, iT, iU, G, eI, eJ, iV, iW, b4, b5, eK, eL int32
	var eM, eN, ab, ar, eO, eP, iX, eQ, iY, ac, eR, a7, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, b6, b7, b8, b9, ca, cb, cc, a8, a9, ba, bb int32
	var bc, bd, be, e1, e2, e3, e4, x, y, e5, iZ, i0, bf, e6, e7, e8 int32
	var e9, i1, i2, i3, i4, fa, i5, fb, i6, i7, z, i8, i9, ja, jb, fc int32
	var fd, fe, ff, jc, fg, jd, fh, je, jf, ad, jg, jh, ji, fi, fj, fk int32
	var fl, aF, aG, aH, aI, fm, fn, fo, fp, fq, as, at, fr, cd, ce, cf int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, cg, ch, ci, cj, ck, bg, au int32
	var av, aw, ax, ay, az, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, H int32
	var I, J, K, L, N, bh, bi, bj, bk, bl, bm, fL, fM, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, bn, bo, bp, bq, br, bs, bt, bu, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, k, l, n, o, p, q, r, ae, af int32
	var ag, ah, R, ai, aj, fX, jj, cl, cm, cn, co, cp, cq, cr, fY, bv int32
	var bw, bx, by, bz, fZ, f0, ak, al, am, an, f1, f2, f3, S, s, T int32
	var bA, f4, f5, f6, f7, bB, f8, f9, bC, ga, gb, bD, gc, gd, bE, ge int32
	var gf, bF, gg, gh, gi, aR, aS int32
	var jk, jl int64
	_, _, _ = gr, gv, gG
	cs = 0
	gj = m.G0
	b = gj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ct = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jl
	if l3 == cs {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto e
	}
	if bG == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cu = 0
	gk = m.G1
	gl = Fn2959(m, l3, l1+l2<<2, b+80, b+56, cu, bG, gk+67111)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gl < cu {
		goto aK
	}
	if d != 0 {
		goto aL
	}
	bH = b + 80
H:
	cw = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bH)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw + 67111
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	gp = m.G10
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, cw+84514, b+48)
	a = m.M
aK:
	if d == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bE == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		goto r
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF == 0 {
		goto s
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto s
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
s:
	gi = m.G1
	Fn2863(m, gi+67089, 279, gi+2139)
	a = m.M
	aR = b
	aS = 0
i:
	m.G0 = aR + 112
	return aS
h:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if bA == 0 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f4 {
		goto t
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f5
	if f5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto u
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bB = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if bB == 0 {
		goto v
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f8 {
		goto v
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f9
	if f9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
v:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if bC == 0 {
		goto w
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ga {
		goto w
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gb
	if gb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
w:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if bD == 0 {
		aR = s
		aS = T
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		aR = s
		aS = T
		goto i
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		aR = s
		aS = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aR = s
	aS = T
	goto i
aM:
	f3 = m.G1
	Fn2863(m, f3+67089, 282, f3+2139)
	a = m.M
	S = bJ
	s = b
	T = 0
	goto h
j:
	if an == 0 {
		S = ak
		s = al
		T = am
		goto h
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		S = ak
		s = al
		T = am
		goto h
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		S = ak
		s = al
		T = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	S = ak
	s = al
	T = am
	goto h
I:
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		ak = bv
		al = bw
		am = by
		an = bz
		goto j
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		ak = bv
		al = bw
		am = by
		an = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ak = bv
	al = bw
	am = by
	an = bz
	goto j
J:
	if 1073741823 < cl {
		goto K
	}
	fY = cl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fY
	if fY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
K:
	if co == 0 {
		ak = cm
		al = cn
		am = cq
		an = cr
		goto j
	}
	bv = cm
	bw = cn
	bx = co
	by = cq
	bz = cr
	goto I
d:
	fX = m.G1
	Fn2863(m, fX+67089, ae, fX+2139)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(R)))
	cl = jj
	cm = af
	cn = ag
	co = ah
	cp = R
	cq = ai
	cr = aj
	goto J
a:
	ae = k
	af = l
	ag = n
	ah = r
	R = o
	ai = p
	aj = q
	goto d
L:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	k = fP
	l = fR
	n = fS
	o = fT
	p = fU
	q = fV
	r = fW
	goto a
M:
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		ae = bn
		af = bp
		ag = bq
		ah = br
		R = bs
		ai = bt
		aj = bu
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		ae = bn
		af = bp
		ag = bq
		ah = br
		R = bs
		ai = bt
		aj = bu
		goto d
	}
	fP = bn
	fQ = bo
	fR = bp
	fS = bq
	fT = bs
	fU = bt
	fV = bu
	fW = br
	goto L
k:
	if aK == 0 {
		ae = aJ
		af = aL
		ag = aM
		ah = aN
		R = aO
		ai = aP
		aj = aQ
		goto d
	}
	bn = aJ
	bo = aK
	bp = aL
	bq = aM
	br = aN
	bs = aO
	bt = aP
	bu = aQ
	goto M
N:
	fL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fL {
		aJ = bh
		aK = bi
		aL = bj
		aM = b
		aN = bk
		aO = e
		aP = h
		aQ = bm
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fM
	if fM != 0 {
		aJ = bh
		aK = bi
		aL = bj
		aM = b
		aN = bk
		aO = e
		aP = h
		aQ = bm
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aJ = bh
	aK = bi
	aL = bj
	aM = b
	aN = bk
	aO = e
	aP = h
	aQ = bm
	goto k
b:
	if L == 0 {
		aJ = H
		aK = I
		aL = J
		aM = b
		aN = K
		aO = e
		aP = h
		aQ = N
		goto k
	}
	bh = H
	bi = I
	bj = J
	bk = K
	bl = L
	bm = N
	goto N
O:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	H = fE
	I = fF
	J = fG
	K = fH
	L = fJ
	N = fK
	goto b
l:
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fB <= 1073741823 {
		goto aN
	}
	H = au
	I = 0
	J = av
	K = aw
	L = ay
	N = az
	goto b
P:
	bg = 0
	if ci == bg {
		H = cg
		I = bg
		J = bg
		K = ch
		L = cj
		N = ck
		goto b
	}
	au = cg
	av = bg
	aw = ch
	ax = ci
	ay = cj
	az = ck
	goto l
Q:
	fA = 0
	cg = fx
	ch = fA
	ci = fy
	cj = fz
	ck = fA
	goto P
R:
	fw = 0
	au = fs
	av = fw
	aw = ft
	ax = fu
	ay = fw
	az = fv
	goto l
x:
	fs = cd
	ft = ce
	fu = cf
	fv = 0
	goto R
f:
	fr = 0
	ae = as
	af = at
	ag = b
	ah = fr
	R = e
	ai = h
	aj = fr
	goto d
S:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if cD == 0 {
		goto m
	}
	gH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[32])))
	gI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cH == 0 {
		goto aO
	}
	gJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, cG)
	a = m.M
	U = gJ
aP:
	if U != 0 {
		goto aQ
	}
	as = 284
	at = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 67111
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 24961
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aT+94797, b+16)
	a = m.M
	goto e
aR:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == bJ {
		goto aM
	}
	gw = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[32])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cA == 0 {
		goto aS
	}
	gy = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, d, cz)
	a = m.M
	t = gy
aT:
	h = 0
	if t != 0 {
		goto aU
	}
	as = 283
	at = 0
	goto f
F:
	if l2 != 0 {
		goto G
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 67111
	gs = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	gt = m.G10
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, bI+84514, b)
	a = m.M
	goto e
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cv == 0 {
		bH = b + 80 | 4
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O != 0 {
		goto aR
	}
	bH = b + 80 | 8
	goto H
aS:
	gz = m.Env.PyObject_GetAttr(m, d, cz)
	a = m.M
	t = gz
	goto aT
aU:
	gA = m.G12
	if t == gA {
		goto U
	}
	gB = m.G11
	if t == gB {
		goto U
	}
	gC = m.G5
	if t != gC {
		goto aV
	}
U:
	gD = m.G12
	cD = base.B2i32(t == gD)
	goto S
aV:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cB <= cC {
		cD = cC
		goto S
	}
	fx = 283
	fy = t
	fz = cB
	goto Q
m:
	cL = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
	bK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[35])))
	gP = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bK, gP)
	a = m.M
	if aA == 0 {
		goto aW
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cM {
		C = aA
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cM + 1
	C = aA
V:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gU = m.G21
	if gT == gU {
		goto aX
	}
	V = 0
	cT = b + 84
	ao = C
	cU = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	gV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[36])))
	if W != 0 {
		goto aZ
	}
	c3 = V
	c4 = ao
a0:
	aU = 0
	b6 = 285
	b7 = aU
	b8 = aU
	b9 = aU
	ca = c3
	cb = c4
	cc = aU
a1:
	if ca == 0 {
		H = b6
		I = b7
		J = b8
		K = b9
		L = cb
		N = cc
		goto b
	}
	a8 = b6
	a9 = b7
	ba = b8
	bb = b9
	bc = ca
	bd = cb
	be = cc
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		H = a8
		I = a9
		J = ba
		K = bb
		L = bd
		N = be
		goto b
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 == 0 {
		fE = a8
		fF = a9
		fG = ba
		fH = bb
		fI = bc
		fJ = bd
		fK = be
		goto O
	}
	H = a8
	I = a9
	J = ba
	K = bb
	L = bd
	N = be
	goto b
aO:
	gK = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	U = gK
	goto aP
aQ:
	cI = 0
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[32])))
	gN = m.Env.PyDict_SetItem(m, e, gM, U)
	a = m.M
	if !(cI <= gN) {
		cd = 284
		ce = cI
		cf = U
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto m
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
W:
	as = 285
	at = 0
	goto f
aW:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto a3
	}
	gQ = m.G15
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cN, gR)
	a = m.M
	if gS == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cO = Fn2866(m, bK)
	a = m.M
	if cO == 0 {
		goto W
	}
	C = cO
	goto V
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cP + 1
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cQ + 1
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto X
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cS
	if cS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	V = bM
	cT = b + 80
	ao = bL
	cU = 1
	goto aY
Y:
	fq = 0
	bh = fo
	bi = fq
	bj = fq
	bk = c
	bl = fp
	bm = f
	goto N
y:
	fm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fm {
		k = aF
		l = aH
		n = b
		o = e
		p = h
		q = aI
		r = c
		goto a
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fn
	if fn == 0 {
		fP = aF
		fQ = aG
		fR = aH
		fS = b
		fT = e
		fU = h
		fV = aI
		fW = c
		goto L
	}
	ae = aF
	af = aH
	ag = b
	ah = c
	R = e
	ai = h
	aj = aI
	goto d
Z:
	k = 295
	l = g
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
n:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = e5 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bf = m.Env.PyObject_VectorcallMethod(m, i0, b+68, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if bf != 0 {
		goto a7
	}
	k = 296
	l = x
	n = b
	o = e
	p = h
	q = y
	r = c
	goto a
a8:
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e3 {
		x = g
		y = f
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e4
	if e4 != 0 {
		x = g
		y = f
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	x = g
	y = f
	goto n
a9:
	c5 = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[38])))
	gY = m.Env.PyDict_SetItem(m, e, gX, ap)
	a = m.M
	if c5 <= gY {
		goto ba
	}
	cd = 285
	ce = c5
	cf = ap
	goto x
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cV + 1
bb:
	ap = m.Env.PyObject_Vectorcall(m, ao, cT, cU, W)
	a = m.M
	if V == 0 {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	if ap != 0 {
		goto a9
	}
	c2 = 0
	c3 = c2
	c4 = c2
	goto a0
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto ad
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	gZ = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[39])))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if c9 == 0 {
		goto bc
	}
	g1 = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, d, c8)
	a = m.M
	u = g1
bd:
	aV = 0
	if u != 0 {
		goto be
	}
	as = 286
	at = aV
	goto f
bc:
	g2 = m.Env.PyObject_GetAttr(m, d, c8)
	a = m.M
	u = g2
	goto bd
be:
	g3 = m.G12
	if u == g3 {
		goto ae
	}
	g4 = m.G11
	if u == g4 {
		goto ae
	}
	g5 = m.G5
	if u != g5 {
		goto bf
	}
ae:
	g6 = m.G12
	dc = base.B2i32(u == g6)
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if dc == 0 {
		goto o
	}
	g7 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[39])))
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dg == 0 {
		goto bh
	}
	g9 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, d, df)
	a = m.M
	X = g9
bi:
	if X != 0 {
		goto bj
	}
	as = 287
	at = aV
	goto f
bf:
	da = 0
	db = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if da <= db {
		dc = db
		goto bg
	}
	fx = 286
	fy = u
	fz = da
	goto Q
o:
	he = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[40])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dl == 0 {
		goto bk
	}
	hg = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, d, dk)
	a = m.M
	i = hg
bl:
	dm = 288
	if i == 0 {
		as = dm
		at = aV
		goto f
	}
	hi = m.G12
	if i == hi {
		goto ag
	}
	hj = m.G11
	if i == hj {
		goto ag
	}
	hk = m.G5
	if i != hk {
		goto bm
	}
ag:
	hl = m.G12
	dp = base.B2i32(i == hl)
bn:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp != 0 {
		goto bo
	}
	if 1073741823 < Y {
		goto ah
	}
	dq = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	hm = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[41])))
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if ds == 0 {
		goto bp
	}
	ho = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	D = ho
bq:
	bO = 0
	if D == bO {
		ae = dm
		af = aV
		ag = b
		ah = bO
		R = e
		ai = h
		aj = bO
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		c = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
	if aB == 1073741823 {
		c = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	if aB == 0 {
		bP = D
		goto ai
	}
	c = D
g:
	dt = 0
	du = m.Env.PySequence_Contains(m, O, c)
	a = m.M
	if dt <= du {
		goto br
	}
	k = 289
	l = dt
	n = b
	o = e
	p = h
	q = 0
	r = c
	goto a
bh:
	ha = m.Env.PyObject_GetAttr(m, d, df)
	a = m.M
	X = ha
	goto bi
bj:
	dh = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[39])))
	hd = m.Env.PyDict_SetItem(m, e, hc, X)
	a = m.M
	if !(dh <= hd) {
		cd = 287
		ce = dh
		cf = X
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto o
bk:
	hh = m.Env.PyObject_GetAttr(m, d, dk)
	a = m.M
	i = hh
	goto bl
bm:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dn <= do {
		dp = do
		goto bn
	}
	bN = 0
	H = 288
	I = dn
	J = bN
	K = bN
	L = i
	N = bN
	goto b
ai:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	c = bP
	goto g
bo:
	if 1073741823 < Y {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	if Y == 1073741823 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		c = i
		goto g
	}
	bP = i
	goto ai
bp:
	hp = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	D = hp
	goto bq
br:
	dv = 0
	if du != 1 {
		x = dv
		y = dv
		goto n
	}
	hq = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[42])))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dx == 0 {
		goto bs
	}
	hs = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, d, dw)
	a = m.M
	Z = hs
bt:
	dy = 0
	if Z != 0 {
		goto bu
	}
	k = 290
	l = dy
	n = b
	o = e
	p = h
	q = 0
	r = c
	goto a
bs:
	ht = m.Env.PyObject_GetAttr(m, d, dw)
	a = m.M
	Z = ht
	goto bt
bu:
	dz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[43])))
	hu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[44])))
	hv = m.Env.PyObject_GetOptionalAttr(m, Z, hu, b+80)
	a = m.M
	if hv != 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dA {
		f = aW
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dA + 1
	f = aW
aj:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = m.G20
	if bQ != hw {
		goto bw
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		v = c
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
	v = c
al:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G20
	if bR != hI {
		goto bx
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		A = f
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dF + 1
	A = f
am:
	bS = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	dG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	hW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dH = hW + hX + 37
	dI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	dN = dI<<(uint(dJ)%32)>>(uint(dK)%32) + int32(uint32(dI)>>(uint(dL)%32))&dM | (dG<<(uint(dJ)%32)>>(uint(dK)%32) + int32(uint32(dG)>>(uint(dL)%32))&dM)
	dO = 4
	if dN < dO {
		goto by
	}
	bT = dO
bz:
	hY = *(*int32)(unsafe.Add(a, uint32(bS+180160+bT<<2)))
	E = m.Env.PyUnicode_New(m, dH, hY)
	a = m.M
	if E != 0 {
		goto bA
	}
	au = 291
	av = 0
	aw = c
	ax = A
	ay = v
	az = f
	goto l
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		f = dB
		goto aj
	}
	fs = 290
	ft = c
	fu = Z
	fv = 0
	goto R
bw:
	hx = m.G34
	if bQ != hx {
		goto bB
	}
	hy = m.G34
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	hA = m.T0[hz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aX = hA
an:
	if aX != 0 {
		v = aX
		goto al
	}
	k = 291
	l = dy
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
bB:
	hB = m.G33
	if bQ == hB {
		hC = m.G33
		hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
		hE = m.T0[hD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aX = hE
		goto an
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[47])))
	hH = m.Env.PyObject_Format(m, c, hG)
	a = m.M
	aX = hH
	goto an
bx:
	hJ = m.G34
	if bR != hJ {
		goto bC
	}
	hK = m.G34
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+44))
	hM = m.T0[hL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aY = hM
ao:
	if aY != 0 {
		A = aY
		goto am
	}
	fo = 291
	fp = v
	goto Y
bC:
	hN = m.G33
	if bR == hN {
		hO = m.G33
		hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
		hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aY = hQ
		goto ao
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[47])))
	hT = m.Env.PyObject_Format(m, f, hS)
	a = m.M
	aY = hT
	goto ao
bA:
	aZ = bT >> 1
	dP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dP&32 == 0 {
		goto bD
	}
	if dP&64 != 0 {
		goto bE
	}
	dQ = 28
bF:
	dR = E + dQ
bG:
	dS = int32(base.Ui32(int32(2147483647)) >> (uint(aZ) % 32))
	if dS < dH {
		goto ap
	}
	dT = 0
	bU = dT
	aq = dT
bH:
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+bU)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		dY = aq
		goto bI
	}
	if dS-aD < aq {
		goto ap
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if bV&32 == 0 {
		goto bJ
	}
	if bV&64 != 0 {
		goto bK
	}
	dU = 28
bL:
	dV = aC + dU
bM:
	if int32(uint32(bV)>>2)&7 != int32(1)<<(uint(aZ)%32) {
		goto bN
	}
	dW = aD << (uint(aZ) % 32)
	if dW == 0 {
		goto aq
	}
	base.MemoryCopy(m, int32(int64(dR)+int64(aq<<(uint(aZ)%32))), dV, dW)
aq:
	dY = aD + aq
bI:
	dZ = bU + 4
	if dZ != 16 {
		bU = dZ
		aq = dY
		goto bH
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d0 {
		goto ar
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d1
	if d1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	h2 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[42])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if d5 == 0 {
		goto bO
	}
	h4 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, d, d4)
	a = m.M
	P = h4
bP:
	if P != 0 {
		goto bQ
	}
	k = 292
	l = 0
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
by:
	bT = dN
	goto bz
bD:
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	dR = hZ
	goto bG
bE:
	dQ = 20
	goto bF
bO:
	h8 = m.Env.PyObject_GetAttr(m, d, d4)
	a = m.M
	P = h8
	goto bP
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	cg = 291
	ch = c
	ci = A
	cj = v
	ck = f
	goto P
ap:
	h5 = m.G1
	h6 = m.G28
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	m.Env.PyErr_SetString(m, h7, h5+50295)
	a = m.M
	goto at
bJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	dV = h0
	goto bM
bK:
	dU = 20
	goto bL
bN:
	dX = 0
	h1 = m.Env.PyUnicode_CopyCharacters(m, E, aq, aC, dX, aD)
	a = m.M
	if h1 < dX {
		goto at
	}
	goto aq
bQ:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		fo = 292
		fp = P
		goto Y
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[48])))
	ib = m.Env.PyObject_GetOptionalAttr(m, P, ia, b+68)
	a = m.M
	if ib != 0 {
		goto bR
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d8 + 1
bS:
	B = Q
bT:
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto av
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ef + 1
bU:
	eg = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	g = m.Env.PyObject_VectorcallMethod(m, id, b+68, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto A
	}
	bW = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		ej = bW
		goto bV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei
bV:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if g != 0 {
		goto bW
	}
	k = 292
	l = 0
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
bR:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d9 != 0 {
		B = d9
		goto bT
	}
	ea = 0
	a8 = 292
	a9 = ea
	ba = ea
	bb = c
	bc = Q
	bd = P
	be = f
	goto a2
bW:
	ie = m.G12
	if g == ie {
		goto ax
	}
	ig = m.G11
	if g == ig {
		goto ax
	}
	ih = m.G5
	if g != ih {
		goto bX
	}
ax:
	ii = m.G12
	em = base.B2i32(g == ii)
bY:
	if em == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ij = m.G20
	if bX != ij {
		goto bZ
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		aa = g
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = en + 1
	aa = g
ay:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[51])))
	j = m.Env.PyUnicode_Concat(m, iw, aa)
	a = m.M
	if j != 0 {
		goto b0
	}
	aF = 294
	aG = aa
	aH = g
	aI = f
	goto y
bX:
	el = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= el {
		em = el
		goto bY
	}
	k = 293
	l = g
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
p:
	eC = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[34])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[52])))
	iN = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iM, b3, iN)
	a = m.M
	if aE == 0 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eD {
		F = aE
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eD + 1
	F = aE
az:
	iR = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[53])))
	iS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if eH == 0 {
		goto b2
	}
	iT = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, F, eG)
	a = m.M
	G = iT
b3:
	if G != 0 {
		goto b4
	}
	au = 295
	av = g
	aw = c
	ax = F
	ay = 0
	az = f
	goto l
bZ:
	ik = m.G34
	if bX != ik {
		goto b5
	}
	il = m.G34
	im = *(*int32)(unsafe.Add(a, uint32(il)+44))
	in = m.T0[im].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a0 = in
aA:
	if a0 != 0 {
		aa = a0
		goto ay
	}
	k = 294
	l = g
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
b5:
	io = m.G33
	if bX == io {
		ip = m.G33
		iq = *(*int32)(unsafe.Add(a, uint32(ip)+44))
		ir = m.T0[iq].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a0 = ir
		goto aA
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[47])))
	iu = m.Env.PyObject_Format(m, g, it)
	a = m.M
	a0 = iu
	goto aA
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if a1 != 0 {
		goto b6
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if eq <= 1073741823 {
		goto b7
	}
	a6 = j
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto p
aC:
	if 1073741823 < b1 {
		a6 = a5
		goto B
	}
	ez = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		a6 = a5
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a6 = a5
	goto B
b6:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a2 != 0 {
		goto b8
	}
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		a4 = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = es + 1
	a4 = w
C:
	iL = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = a4
	b1 = iL
	goto aC
b7:
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	a5 = j
	b1 = er
	goto aC
b8:
	if a1 <= a2^2147483647 {
		goto b9
	}
	ix = m.G1
	iy = m.G28
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	m.Env.PyErr_SetString(m, iz, ix+13424)
	a = m.M
	a3 = 294
D:
	bn = a3
	bo = j
	bp = g
	bq = b
	br = c
	bs = e
	bt = h
	bu = f
	goto M
b9:
	if w == j {
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(w)))
	if iA != 1 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if iB != -1 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iD = m.G20
	if iC != iD {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bY&3 != 0 {
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iF = m.G20
	if iE != iF {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eu = 2
	ev = 7
	if uint32(int32(uint32(bY)>>(uint(eu)%32))&ev) < uint32(int32(uint32(et)>>(uint(eu)%32))&ev) {
		goto c
	}
	if bY&64 == 0 {
		goto ca
	}
	if et&64 == 0 {
		goto c
	}
ca:
	ew = 294
	iG = m.Env.PyUnicode_Resize(m, b+108, a2+a1)
	a = m.M
	if iG != 0 {
		a3 = ew
		goto D
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ex = 0
	iI = m.Env.PyUnicode_CopyCharacters(m, iH, a1, j, ex, a2)
	a = m.M
	if iI < ex {
		a3 = ew
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ey {
		a4 = bZ
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ey + 1
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = iJ
cb:
	if b0 != 0 {
		a4 = b0
		goto C
	}
	a3 = 294
	goto D
c:
	iK = m.Env.PyUnicode_Concat(m, w, j)
	a = m.M
	b0 = iK
	goto cb
b1:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto cc
	}
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, eE, iP)
	a = m.M
	if iQ == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eF = Fn2866(m, b3)
	a = m.M
	if eF == 0 {
		goto Z
	}
	F = eF
	goto az
b2:
	iU = m.Env.PyObject_GetAttr(m, F, eG)
	a = m.M
	G = iU
	goto b3
b4:
	eI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	iV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iW = m.G21
	if iV == iW {
		goto cd
	}
	ab = 0
	ar = G
	eO = -2147483647
	eP = b + 72
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	iX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	eQ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iY
	ac = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[55])))
	if ac != 0 {
		goto cf
	}
	eZ = ab
	e0 = ar
cg:
	b6 = 295
	b7 = eZ
	b8 = g
	b9 = c
	ca = e0
	cb = 0
	cc = f
	goto a1
cd:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eK {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eK + 1
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	ab = b5
	ar = b4
	eO = 2
	eP = b + 68
	goto ce
cf:
	eR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eR {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eR + 1
cj:
	a7 = m.Env.PyObject_Vectorcall(m, ar, eP, eO, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto E
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	eU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eU {
		goto aF
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eV
	if eV != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	eW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eW {
		goto aG
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eX
	if eX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	if a7 != 0 {
		goto a8
	}
	eY = 0
	eZ = eY
	e0 = eY
	goto cg
a7:
	e8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aH:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[56])))
	i3 = m.Env.PyDict_SetItem(m, e, i2, c)
	a = m.M
	if !(0 <= i3) {
		k = 297
		l = x
		n = b
		o = e
		p = h
		q = y
		r = c
		goto a
	}
	i4 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[57])))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if fb == 0 {
		goto ck
	}
	i6 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	z = i6
cl:
	if z != 0 {
		goto cm
	}
	k = 298
	l = x
	n = b
	o = e
	p = h
	q = y
	r = c
	goto a
ck:
	i7 = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	z = i7
	goto cl
cm:
	i8 = m.G12
	if z == i8 {
		goto aI
	}
	i9 = m.G11
	if z == i9 {
		goto aI
	}
	ja = m.G5
	if z != ja {
		goto cn
	}
aI:
	jb = m.G12
	fd = base.B2i32(z == jb)
co:
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto aJ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	if fd == 0 {
		goto q
	}
	jc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[57])))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fh == 0 {
		goto cp
	}
	je = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	ad = je
cq:
	if ad != 0 {
		goto cr
	}
	k = 299
	l = x
	n = b
	o = e
	p = h
	q = y
	r = c
	goto a
cn:
	fc = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fc {
		fd = fc
		goto co
	}
	aF = 298
	aG = z
	aH = x
	aI = y
	goto y
q:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if fk <= 1073741823 {
		goto cs
	}
	bv = x
	bw = b
	bx = c
	by = e
	bz = y
	goto I
cp:
	jf = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	ad = jf
	goto cq
cr:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[57])))
	ji = m.Env.PyDict_SetItem(m, e, jh, ad)
	a = m.M
	if !(0 <= ji) {
		aF = 299
		aG = ad
		aH = x
		aI = y
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto q
cs:
	fl = fk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	cl = fl
	cm = x
	cn = b
	co = c
	cp = e
	cq = e
	cr = y
	goto J
aN:
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	fD = 0
	if fC != 0 {
		H = au
		I = fD
		J = av
		K = aw
		L = ay
		N = az
		goto b
	}
	fE = au
	fF = fD
	fG = av
	fH = aw
	fI = ax
	fJ = ay
	fK = az
	goto O
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fx, e, fy, bq, br, bT, fz, fA, aq, aX, fB, fC, fD, aY, bU int32
	var bs, bV, F, bW, aZ, fE, fF, fG, bX, bY, g, bZ, O, a0, Z, bt int32
	var b0, fH, bu, fI, aJ, b1, b2, fJ, fK, fL, b3, P, fM, b4, fN, b5 int32
	var fO, fP, Q, a1, b6, b7, fQ, fR, bv, bw, b8, b9, ca, cb, ay, aK int32
	var cc, cd, w, ce, cf, cg, ch, ci, fS, fT, cj, ck, cl, cm, cn, a2 int32
	var a3, fU, co, bx, fV, a4, by, a5, a6, cp, a7, c, aL, bz, bA, cq int32
	var cr, d, cs, aa, o, v, fW, fX, ct, fY, bB, cu, bC, cv, cw, bD int32
	var bE, cx, cy, fZ, f0, f1, cz, cA, az, cB, x, cC, cD, f2, f3, f4 int32
	var cE, cF, cG, f5, bF, a8, cH, ab, aM, cI, cJ, cK, a9, f, cL, cM int32
	var cN, f6, bG, f7, aN, cO, cP, f8, f9, ga, cQ, R, gb, gc, bH, bI int32
	var cR, cS, cT, cU, cV, aO, aA, cW, b, cX, cY, cZ, c0, aB, c1, c2 int32
	var gd, ge, c3, gf, c4, gg, gh, C, gi, gj, gk, gl, c5, c6, c7, c8 int32
	var c9, gm, da, gn, db, gp, gq, D, gr, gs, gt, gu, dc, dd, de, df int32
	var dg, gv, gw, gx, dh, gy, di, gz, gA, ac, dj, gB, gC, aC, dk, dl int32
	var dm, dn, do, gD, gE, dp, gF, gG, gH, dq, gI, dr, gJ, gK, G, ds int32
	var ba, dt, gL, gM, du, dv, gN, dw, gO, dx, gP, gQ, y, H, gR, gS int32
	var gT, gU, dy, dz, dA, dB, dC, gV, dD, gW, dE, gX, gY, I, dF, bb int32
	var dG, gZ, g0, dH, dI, g1, dJ, g2, dK, g3, g4, z, g5, g6, g7, g8 int32
	var dL, dM, dN, dO, dP, g9, dQ, ha, dR, hb, hc, E, dS, dT, dU, hd int32
	var he, aD, dV, bJ, dW, dX, dY, hf, dZ, d0, hg, d1, hh, d2, hi, hj int32
	var A, hk, hl, hm, hn, d3, d4, d5, d6, d7, ho, d8, hp, d9, hq, hr int32
	var J, ea, bc, eb, hs, ht, ec, ed, hu, ee, hv, ef, hw, hx, B, hy int32
	var hz, hA, hB, eg, eh, ei, ej, ek, el, hC, bK, hD, aP, em, en, hE int32
	var hF, hG, eo, K, hH, ep, hI, eq, hJ, hK, aE, hL, hM, bL, bM, er int32
	var es, et, eu, aQ, ev, aF, ew, aG, ex, ey, ez, eA, eB, eC, hN, eD int32
	var eE, eF, hO, bN, hP, aR, eG, eH, hQ, hR, hS, eI, L, hT, eJ, hU int32
	var eK, hV, hW, aH, eL, hX, hY, bO, bP, eM, eN, eO, eP, eQ, aS, aI int32
	var eR, bd, eS, eT, eU, eV, eW, eX, bQ, eY, eZ, hZ, ad, S, ae, af int32
	var ag, ah, ai, e0, e1, aT, aU, e2, p, q, r, s, t, u, e3, e4 int32
	var T, U, V, W, X, h, i, j, k, l, n, aj, ak, al, am, an int32
	var ao, e5, e6, be, bf, bg, bh, ar, e7, e8, e9, bR, fa, fb, fc, bi int32
	var bj, bk, bl, bm, bn, bo, fd, N, as, at, au, av, aw, ax, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ap, Y int32
	var bp, fu, fv, fw, aV, aW int32
	var h0 int64
	_, _ = fD, fG
	bS = 0
	fx = m.G0
	e = fx - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bS
	fy = m.G1
	h0 = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = h0
	if l3 == bS {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto e
	}
	if bq == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 20676
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ + 4379
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ + 95378
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aZ+94797, e)
	a = m.M
e:
	fw = m.G1
	Fn2863(m, fw+20654, 543, fw+2139)
	a = m.M
	aV = 0
	aW = e
h:
	m.G0 = aW + 64
	return aV
f:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if bp == 0 {
		aV = ap
		aW = Y
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fu {
		aV = ap
		aW = Y
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fv
	if fv != 0 {
		aV = ap
		aW = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aV = ap
	aW = Y
	goto h
aL:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aM
	}
	fb = 547
	fc = bV
aN:
	bi = 0
	bj = fb
	bk = bi
	bl = fc
	bm = bi
	bn = bi
	bo = bi
p:
	fd = m.G1
	Fn2863(m, fd+20654, bj, fd+2139)
	a = m.M
	N = 0
	as = bk
	at = e
	au = bl
	av = bm
	aw = bn
	ax = bo
q:
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if av == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	if aw == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if N != 0 {
		goto aO
	}
	ap = 0
	Y = at
	goto f
aP:
	if aq == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	if bY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
x:
	bV = 0
	F = m.Env.PyList_New(m, bV)
	a = m.M
	if F != 0 {
		goto aL
	}
	bW = m.G1
	Fn2863(m, bW+20654, 546, bW+2139)
	a = m.M
	ap = 0
	Y = e
	goto f
L:
	if l2 != 1 {
		goto aK
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aY
	bs = aY
	goto x
M:
	fz = m.G1
	fA = Fn2959(m, l3, l1+l2<<2, e+56, e+52, l2, bq, fz+20676)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fA < 0 {
		goto aP
	}
	if l2 != 0 {
		bs = aq
		goto x
	}
	if aq != 0 {
		bs = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aX + 20676
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aX + 4379
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aX + 95378
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aX+94797, e+32)
	a = m.M
	goto e
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = br
	goto M
aM:
	bZ = 0
	O = m.Env.PyList_New(m, bZ)
	a = m.M
	if O == 0 {
		fb = 548
		fc = bZ
		goto aN
	}
	a0 = 0
	Z = m.Env.PyList_New(m, a0)
	a = m.M
	if Z == 0 {
		bt = 0
		bj = 549
		bk = bt
		bl = a0
		bm = O
		bn = bt
		bo = bt
		goto p
	}
	b0 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	bu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[59])))
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bu, fI)
	a = m.M
	if aJ == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		P = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
	P = aJ
O:
	fM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[60])))
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if b5 == 0 {
		goto aT
	}
	fO = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, P, b4)
	a = m.M
	Q = fO
aU:
	if Q != 0 {
		goto aV
	}
	a1 = 0
	p = a1
	q = P
	r = a1
	s = a1
	t = a1
	u = 550
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = p
	U = r
	V = s
	W = t
	X = u
c:
	h = T
	i = U
	j = V
	k = W
	l = X
	n = 0
a:
	if j == 0 {
		be = i
		bf = k
		bg = h
		bh = l
		ar = n
		goto y
	}
	aj = i
	ak = j
	al = k
	am = h
	an = l
	ao = n
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e5 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e6
	if e6 != 0 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	be = aj
	bf = al
	bg = am
	bh = an
	ar = ao
y:
	if ar == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	e9 = m.G1
	Fn2863(m, e9+20654, bh, e9+2139)
	a = m.M
	N = 0
	as = be
	at = e
	au = bf
	av = O
	aw = Z
	ax = bg
	goto q
A:
	fa = 0
	bj = 550
	bk = fa
	bl = bR
	bm = O
	bn = Z
	bo = fa
	goto p
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, b2, fK)
	a = m.M
	if fL == 0 {
		bR = a0
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn2866(m, bu)
	a = m.M
	if b3 == 0 {
		bR = a0
		goto A
	}
	P = b3
	goto O
aT:
	fP = m.Env.PyObject_GetAttr(m, P, b4)
	a = m.M
	Q = fP
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fR = m.G21
	if fQ == fR {
		goto aX
	}
	ay = 0
	aK = Q
	cc = e + 60
	cd = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ay
	w = Fn2861(m, aK, cc, cd)
	a = m.M
	if ay == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if w != 0 {
		goto aZ
	}
	bR = 0
	goto A
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b8 + 1
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	ay = bw
	aK = bv
	cc = e + 56
	cd = 2
	goto aY
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fS = m.G30
	if ci == fS {
		goto a2
	}
	fT = m.G31
	if ci != fT {
		goto a3
	}
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if cj <= 1073741823 {
		goto a4
	}
	a7 = 0
	c = w
	aL = 0
C:
	bz = e + 60
	bA = 0
	cq = a7
	cr = bA
	d = bA
	cs = bA
a5:
	aa = cq
	o = cr
	v = cs
S:
	if aL != 0 {
		goto a6
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G30
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fW != fX {
		goto a7
	}
	if ct <= aa {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fY+aa<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cu < 1073741824 {
		cw = cu
		bD = bB
		goto T
	}
	bE = bB
U:
	a9 = aa + 1
	f = bE
a8:
	if v == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cN = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[34])))
	bG = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[61])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bG, f7)
	a = m.M
	if aN == 0 {
		goto a9
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cO {
		R = aN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO + 1
	R = aN
V:
	gb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gc = m.G21
	if gb == gc {
		goto ba
	}
	cV = -2147483647
	aO = R
	aA = 0
	cW = bz
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aA
	b = Fn2861(m, aO, cW, cV)
	a = m.M
	if aA == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cZ {
		goto W
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c0
	if c0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	aB = 0
	if b == aB {
		e2 = aB
		goto X
	}
	if o == 0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	gd = m.G5
	if b == gd {
		aa = a9
		o = b
		v = f
		goto S
	}
	ge = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[62])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c4 == 0 {
		goto bc
	}
	gg = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, b, c3)
	a = m.M
	C = gg
bd:
	if C != 0 {
		goto be
	}
	aT = 554
	aU = aB
j:
	aj = f
	ak = c
	al = d
	am = b
	an = aT
	ao = aU
	goto g
X:
	aj = f
	ak = c
	al = d
	am = o
	an = 551
	ao = e2
	goto g
Y:
	e2 = 0
	goto X
d:
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e0 {
		goto Z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e1
	if e1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ae != 0 {
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	T = ad
	U = af
	V = ag
	W = ah
	X = ai
	goto c
aa:
	if 1073741823 < by {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	cp = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a7 = a4
	c = a5
	aL = a6
	goto C
a3:
	cm = 550
	cn = 0
	a2 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if a2 != 0 {
		goto bf
	}
	a3 = 0
	ad = a3
	S = w
	ae = a3
	af = cn
	ag = a3
	ah = a3
	ai = cm
	goto d
a4:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 0
	a4 = cl
	by = ck
	a5 = w
	a6 = cl
	goto aa
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	if co == 0 {
		bx = 0
		ad = bx
		S = w
		ae = bx
		af = cn
		ag = a2
		ah = bx
		ai = cm
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = -1
	by = fV
	a5 = a2
	a6 = co
	goto aa
ab:
	h = b
	i = f
	j = c
	k = d
	l = 567
	n = H
	goto a
ac:
	h = b
	i = f
	j = c
	k = d
	l = 568
	n = H
	goto a
bg:
	h = b
	i = f
	j = c
	k = bd
	l = 569
	n = bQ
	goto a
bh:
	gm = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[63])))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if db == 0 {
		goto bi
	}
	gp = m.T0[db].(func(*base.Module, int32, int32) int32)(m, b, da)
	a = m.M
	D = gp
bj:
	if D != 0 {
		goto bk
	}
	aT = 555
	aU = aB
	goto j
i:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	az = m.Env.PyNumber_Add(m, F, g)
	a = m.M
	if az != 0 {
		goto bl
	}
	bj = 572
	bk = v
	bl = d
	bm = O
	bn = Z
	bo = o
	goto p
a6:
	cx = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cx != 0 {
		a9 = aa
		f = cx
		goto a8
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto i
	}
	fZ = m.G25
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn2885(m, cy, f0)
	a = m.M
	if f1 != 0 {
		goto bm
	}
	aj = v
	ak = c
	al = d
	am = o
	an = 550
	ao = 0
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
	bE = bD
	goto U
a7:
	if ct <= aa {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+16+aa<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cv {
		bE = bC
		goto U
	}
	cw = cv
	bD = bC
	goto T
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bl:
	cB = 0
	x = m.Env.PyNumber_Add(m, az, O)
	a = m.M
	if x == 0 {
		aj = v
		ak = az
		al = d
		am = o
		an = 572
		ao = cB
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = m.G30
	if f2 != f3 {
		goto af
	}
	f4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if f4 == 0 {
		goto af
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if cE <= 1073741823 {
		goto bn
	}
	ab = x
G:
	aM = m.Env.PyNumber_Add(m, Z, ab)
	a = m.M
	if aM != 0 {
		goto bo
	}
	aj = v
	ak = ab
	al = d
	am = o
	an = 571
	ao = cB
	goto g
ag:
	if 1073741823 < bF {
		ab = a8
		goto G
	}
	cH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		ab = a8
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ab = a8
	goto G
af:
	cG = m.Env.PySequence_List(m, x)
	a = m.M
	if cG != 0 {
		goto bp
	}
	p = o
	q = x
	r = v
	s = 0
	t = d
	u = 571
	goto b
bn:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	bF = cF
	a8 = x
	goto ag
bp:
	f5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bF = f5
	a8 = cG
	goto ag
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		N = aM
		as = v
		at = e
		au = d
		av = O
		aw = Z
		ax = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
	N = aM
	as = v
	at = e
	au = d
	av = O
	aw = Z
	ax = o
	goto q
a9:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bq
	}
	f8 = m.G15
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cP, f9)
	a = m.M
	if ga == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cQ = Fn2866(m, bG)
	a = m.M
	if cQ == 0 {
		goto Y
	}
	R = cQ
	goto V
ba:
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cR + 1
br:
	cS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cS + 1
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	cV = 2
	aO = bH
	aA = bI
	cW = e + 56
	goto bb
bc:
	gh = m.Env.PyObject_GetAttr(m, b, c3)
	a = m.M
	C = gh
	goto bd
be:
	gi = m.G12
	if C == gi {
		goto aj
	}
	gj = m.G11
	if C == gj {
		goto aj
	}
	gk = m.G5
	if C != gk {
		goto bt
	}
aj:
	gl = m.G12
	c7 = base.B2i32(C == gl)
bu:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	if c7 == 0 {
		aa = a9
		o = b
		v = f
		goto S
	}
	goto bh
bt:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto bu
	}
	ad = b
	S = C
	ae = c5
	af = f
	ag = c
	ah = d
	ai = 554
	goto d
bi:
	gq = m.Env.PyObject_GetAttr(m, b, da)
	a = m.M
	D = gq
	goto bj
bk:
	gr = m.G12
	if D == gr {
		goto al
	}
	gs = m.G11
	if D == gs {
		goto al
	}
	gt = m.G5
	if D != gt {
		goto bv
	}
al:
	gu = m.G12
	de = base.B2i32(D == gu)
bw:
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	if de == 0 {
		goto k
	}
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[64])))
	if gw == 0 {
		goto an
	}
	gx = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[63])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if di == 0 {
		goto bx
	}
	gz = m.T0[di].(func(*base.Module, int32, int32) int32)(m, b, dh)
	a = m.M
	ac = gz
by:
	if ac != 0 {
		goto bz
	}
	aT = 556
	aU = aB
	goto j
bv:
	dc = 0
	dd = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dc <= dd {
		de = dd
		goto bw
	}
	ad = b
	S = D
	ae = dc
	af = f
	ag = c
	ah = d
	ai = 555
	goto d
k:
	gN = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[65])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dx == 0 {
		goto bA
	}
	gP = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, b, dw)
	a = m.M
	y = gP
bB:
	H = 0
	if y != 0 {
		goto bC
	}
	h = b
	i = f
	j = c
	k = d
	l = 560
	n = H
	goto a
an:
	gH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[63])))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dr == 0 {
		goto bD
	}
	gJ = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, b, dq)
	a = m.M
	G = gJ
bE:
	if G != 0 {
		goto bF
	}
	aT = 559
	aU = aB
	goto j
bx:
	gA = m.Env.PyObject_GetAttr(m, b, dh)
	a = m.M
	ac = gA
	goto by
bz:
	dj = 556
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[66])))
	aC = Fn2858(m, gC)
	a = m.M
	if aC == 0 {
		ad = b
		S = ac
		ae = 0
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dk = m.Env.PyObject_IsInstance(m, ac, aC)
	a = m.M
	if dk == -1 {
		ad = b
		S = ac
		ae = aC
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto ap
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = do
	if do != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	if dk != 0 {
		goto an
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[67])))
	dp = 0
	gF = m.G51
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	Fn2896(m, gG, gE, dp)
	a = m.M
	aT = 556
	aU = dp
	goto j
bD:
	gK = m.Env.PyObject_GetAttr(m, b, dq)
	a = m.M
	G = gK
	goto bE
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ds <= ba {
		goto aq
	}
	if ba <= ds>>1 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ba + 1
	gL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+ba<<2))) = G
bH:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto k
aq:
	gM = m.Env.PyList_Append(m, F, G)
	a = m.M
	if gM != -1 {
		goto bH
	}
	p = b
	q = G
	r = f
	s = c
	t = d
	u = 559
	goto b
bA:
	gQ = m.Env.PyObject_GetAttr(m, b, dw)
	a = m.M
	y = gQ
	goto bB
bC:
	gR = m.G12
	if y == gR {
		goto ar
	}
	gS = m.G11
	if y == gS {
		goto ar
	}
	gT = m.G5
	if y != gT {
		goto bI
	}
ar:
	gU = m.G12
	dA = base.B2i32(y == gU)
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if dA == 0 {
		goto l
	}
	gV = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[65])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dE == 0 {
		goto bK
	}
	gX = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	I = gX
bL:
	if I != 0 {
		goto bM
	}
	h = b
	i = f
	j = c
	k = d
	l = 561
	n = H
	goto a
bI:
	dy = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= dy {
		dA = dy
		goto bJ
	}
	dz = 560
	if y != 0 {
		p = b
		q = y
		r = f
		s = c
		t = d
		u = dz
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dz
	goto c
l:
	g1 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[68])))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dK == 0 {
		goto bN
	}
	g3 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	z = g3
bO:
	if z != 0 {
		goto bP
	}
	h = b
	i = f
	j = c
	k = d
	l = 562
	n = H
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	I = gY
	goto bL
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dF <= bb {
		goto at
	}
	if bb <= dF>>1 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dG + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bb<<2))) = I
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dH {
		goto l
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dI
	if dI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto l
at:
	g0 = m.Env.PyList_Append(m, g, I)
	a = m.M
	if g0 != -1 {
		goto bR
	}
	p = b
	q = I
	r = f
	s = c
	t = d
	u = 561
	goto b
bN:
	g4 = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	z = g4
	goto bO
bP:
	g5 = m.G12
	if z == g5 {
		goto au
	}
	g6 = m.G11
	if z == g6 {
		goto au
	}
	g7 = m.G5
	if z != g7 {
		goto bS
	}
au:
	g8 = m.G12
	dN = base.B2i32(z == g8)
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto av
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if dN == 0 {
		goto m
	}
	g9 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[68])))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dR == 0 {
		goto bU
	}
	hb = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b, dQ)
	a = m.M
	E = hb
bV:
	dS = 563
	if E == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dT + 1
bW:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dU
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	aD = m.Env.PyObject_VectorcallMethod(m, he, e+56, int32(-2147483647), dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto H
	}
	bJ = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		dX = bJ
		goto bX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW
bX:
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if aD == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	hf = m.Env.PyList_Extend(m, g, aD)
	a = m.M
	if hf != -1 {
		goto bY
	}
	p = b
	q = aD
	r = f
	s = c
	t = d
	u = 563
	goto b
bS:
	dL = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= dL {
		dN = dL
		goto bT
	}
	dM = 562
	if z != 0 {
		p = b
		q = z
		r = f
		s = c
		t = d
		u = dM
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dM
	goto c
m:
	hg = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[70])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if d2 == 0 {
		goto bZ
	}
	hi = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, b, d1)
	a = m.M
	A = hi
b0:
	if A != 0 {
		goto b1
	}
	h = b
	i = f
	j = c
	k = d
	l = 564
	n = H
	goto a
bU:
	hc = m.Env.PyObject_GetAttr(m, b, dQ)
	a = m.M
	E = hc
	goto bV
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto m
bZ:
	hj = m.Env.PyObject_GetAttr(m, b, d1)
	a = m.M
	A = hj
	goto b0
b1:
	hk = m.G12
	if A == hk {
		goto aw
	}
	hl = m.G11
	if A == hl {
		goto aw
	}
	hm = m.G5
	if A != hm {
		goto b2
	}
aw:
	hn = m.G12
	d5 = base.B2i32(A == hn)
b3:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if d5 == 0 {
		goto n
	}
	ho = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[70])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if d9 == 0 {
		goto b4
	}
	hq = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, b, d8)
	a = m.M
	J = hq
b5:
	if J != 0 {
		goto b6
	}
	h = b
	i = f
	j = c
	k = d
	l = 565
	n = H
	goto a
b2:
	d3 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= d3 {
		d5 = d3
		goto b3
	}
	d4 = 564
	if A != 0 {
		p = b
		q = A
		r = f
		s = c
		t = d
		u = d4
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = d4
	goto c
n:
	hu = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[71])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ef == 0 {
		goto b7
	}
	hw = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, b, ee)
	a = m.M
	B = hw
b8:
	if B != 0 {
		goto b9
	}
	h = b
	i = f
	j = c
	k = d
	l = 566
	n = H
	goto a
b4:
	hr = m.Env.PyObject_GetAttr(m, b, d8)
	a = m.M
	J = hr
	goto b5
b6:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea <= bc {
		goto ay
	}
	if bc <= ea>>1 {
		goto ay
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eb + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hs+bc<<2))) = J
cb:
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto n
ay:
	ht = m.Env.PyList_Append(m, g, J)
	a = m.M
	if ht != -1 {
		goto cb
	}
	p = b
	q = J
	r = f
	s = c
	t = d
	u = 565
	goto b
b7:
	hx = m.Env.PyObject_GetAttr(m, b, ee)
	a = m.M
	B = hx
	goto b8
b9:
	hy = m.G12
	if B == hy {
		goto az
	}
	hz = m.G11
	if B == hz {
		goto az
	}
	hA = m.G5
	if B != hA {
		goto cc
	}
az:
	hB = m.G12
	ei = base.B2i32(B == hB)
cd:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	if ei == 0 {
		goto o
	}
	el = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[34])))
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[72])))
	hD = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bK, hD)
	a = m.M
	if aP == 0 {
		goto ce
	}
	em = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < em {
		K = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = em + 1
	K = aP
aB:
	hH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[71])))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if eq == 0 {
		goto cf
	}
	hJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	aE = hJ
cg:
	if aE != 0 {
		goto ch
	}
	ad = b
	S = K
	ae = 0
	af = f
	ag = c
	ah = d
	ai = 567
	goto d
cc:
	eg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= eg {
		ei = eg
		goto cd
	}
	eh = 566
	if B != 0 {
		p = b
		q = B
		r = f
		s = c
		t = d
		u = eh
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = eh
	goto c
o:
	eF = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[34])))
	bN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[73])))
	hP = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bN, hP)
	a = m.M
	if aR == 0 {
		goto ci
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		L = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	L = aR
aC:
	hT = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[74])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if eK == 0 {
		goto cj
	}
	hV = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, b, eJ)
	a = m.M
	aH = hV
ck:
	eL = 568
	if aH != 0 {
		goto cl
	}
	h = b
	i = f
	j = c
	k = d
	l = eL
	n = L
	goto a
ce:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cm
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, en, hF)
	a = m.M
	if hG == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eo = Fn2866(m, bK)
	a = m.M
	if eo == 0 {
		goto ab
	}
	K = eo
	goto aB
cf:
	hK = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	aE = hK
	goto cg
ch:
	hL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hM = m.G21
	if hL == hM {
		goto cn
	}
	aQ = K
	ev = -2147483647
	aF = 0
	ew = bz
co:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aF
	aG = Fn2861(m, aQ, ew, ev)
	a = m.M
	if aF == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	if aG != 0 {
		goto cp
	}
	T = b
	U = f
	V = c
	W = d
	X = 567
	goto c
cn:
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = er + 1
cq:
	es = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < es {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = es + 1
cr:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aF
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	aQ = bL
	ev = 2
	aF = bM
	ew = e + 56
	goto co
cp:
	hN = m.Env.PyList_Extend(m, Z, aG)
	a = m.M
	if hN == -1 {
		p = b
		q = aG
		r = f
		s = c
		t = d
		u = 567
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto o
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
ci:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cs
	}
	hQ = m.G15
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, eH, hR)
	a = m.M
	if hS == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eI = Fn2866(m, bN)
	a = m.M
	if eI == 0 {
		goto ac
	}
	L = eI
	goto aC
cj:
	hW = m.Env.PyObject_GetAttr(m, b, eJ)
	a = m.M
	aH = hW
	goto ck
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hY = m.G21
	if hX == hY {
		goto ct
	}
	eQ = -2147483647
	aS = L
	aI = 0
	eR = bz
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aI
	bd = Fn2861(m, aS, eR, eQ)
	a = m.M
	if aI == 0 {
		goto J
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eS {
		goto J
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eT
	if eT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	bQ = 0
	if bd == bQ {
		h = b
		i = f
		j = c
		k = d
		l = eL
		n = bQ
		goto a
	}
	if d == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	hZ = m.Env.PyList_Extend(m, O, bd)
	a = m.M
	if hZ != -1 {
		cq = a9
		cr = b
		d = bd
		cs = f
		goto a5
	}
	goto bg
ct:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
cv:
	eN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eN + 1
cw:
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eO {
		goto aI
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eP
	if eP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eQ = 2
	aS = bO
	aI = bP
	eR = e + 56
	goto cu
aO:
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fs {
		ap = N
		Y = at
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ft
	if ft != 0 {
		ap = N
		Y = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ap = N
	Y = at
	goto f
}
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, e7, b, e8, a1, a2, bA, e9, fa, V, aG, fb, fc, fd, aH, bB int32
	var i, a3, bC, fe, a4, ff, am, bD, aI, fg, fh, fi, bE, bF, bG, fj int32
	var fk, fl, bH, a5, bI, J, fm, fn, aJ, a6, bJ, bK, bL, bM, bN, an int32
	var W, bO, fo, X, bP, E, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var fp, fq, j, b0, a7, b1, b2, b3, fr, ao, fs, a8, Y, ft, b4, a9 int32
	var b5, ba, b6, fu, Z, k, l, b7, fv, bb, fw, ap, b8, b9, fx, fy int32
	var fz, bc, K, fA, fB, ae, fC, fD, aK, bd, ca, cb, cc, cd, ce, aq int32
	var af, cf, c, cg, ch, ci, cj, ck, cl, cm, fE, cn, fF, co, fG, fH int32
	var d, fI, cp, fJ, cq, fK, fL, s, be, cr, cs, ct, cu, cv, cw, fM int32
	var cx, fN, cy, fO, cz, cA, cB, fP, aa, ag, ar, cC, cD, fQ, fR, cE int32
	var fS, cF, fT, fU, v, fV, fW, fX, fY, cG, cH, cI, cJ, fZ, f0, aL int32
	var e, cK, cL, f1, as, at, f2, f3, f4, f5, cM, cN, f6, au, cO, cP int32
	var ab, cQ, f7, bf, cR, f8, f9, bg, f, cS, ga, gb, cT, cU, bh, cV int32
	var gc, cW, bi, cX, cY, av, gd, ge, gf, gg, gh, bj, gi, cZ, c0, gj int32
	var gk, gl, gm, bk, c1, bl, c2, c3, c4, gn, gp, gq, t, aw, c5, c6 int32
	var bm, gr, bn, ah, ax, c7, c8, c9, gs, bo, gt, da, gu, gv, gw, aM int32
	var db, dc, aN, aO, bp, dd, de, gx, gy, gz, gA, ay, az, aA, df, dg int32
	var dh, gB, di, gC, dj, gD, gE, w, gF, gG, gH, gI, dk, dl, dm, dn int32
	var do, gJ, dp, gK, dq, gL, gM, x, gN, gO, gP, gQ, dr, ds, dt, du int32
	var dv, dw, bq, dx, gR, F, gS, ai, dy, dz, gT, gU, gV, gW, dA, dB int32
	var gX, gY, gZ, g0, dC, dD, g1, g2, g3, g4, aP, dE, g5, g6, g7, g8 int32
	var g9, dF, ha, dG, hb, hc, ac, hd, he, hf, aj, hg, dH, dI, aB, hh int32
	var dJ, dK, dL, dM, dN, hi, dO, hj, dP, hk, G, H, u, aC, hl, hm int32
	var dQ, hn, dR, dS, ho, hp, hq, ak, dT, hr, hs, ht, hu, dU, dV, dW int32
	var dX, dY, dZ, br, d0, n, o, p, q, r, d1, aQ, aR, d2, d3, L int32
	var N, d4, aS, d5, d6, al, I, d7, aT, d8, d9, ea, eb, hv, ad, O int32
	var hw, ec, hx, hy, hz, hA, hB, bs, ed, bt, ee, hC, ef, bu, eg, hD int32
	var hE, bv, eh, ei, aD, ej, aU, ek, el, em, en, bw, eo, ep, bx, eq int32
	var er, by, es, et, eu, aV, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, aW, eG, eH, eI, eJ, aE, y, z, g, A, B, C, h, D, aX int32
	var eK, eL, aY, eM, eN, eO, eP, eQ, eR, aZ, eS, eT, eU, P, Q, R int32
	var S, T, U, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, a0, e5, e6 int32
	var aF int32
	var hF int64
	_, _, _, _, _ = fd, fi, gg, gl, gz
	bz = 0
	e7 = m.G0
	b = e7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	e8 = m.G1
	hF = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hF
	if l3 == bz {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto c
	}
	if a1 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 20825
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 95378
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aI+94797, b+48)
	a = m.M
c:
	bI = m.G1
	Fn4144(m, bI+20801, 129, bI+2989)
	a = m.M
	aF = 0
g:
	m.G0 = b + 128
	return aF
d:
	if R == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if Q == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		aF = S
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		aF = S
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		aF = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aF = S
	goto g
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto w
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		goto w
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	eU = m.G1
	Fn4144(m, eU+20801, D, eU+2989)
	a = m.M
	P = y
	Q = z
	R = A
	S = 0
	T = B
	U = C
	goto d
Q:
	aE = 0
	y = aE
	z = aE
	g = eH
	A = aE
	B = aE
	C = aE
	h = eI
	D = eJ
	goto b
R:
	eH = eG
	eI = 0
	eJ = 132
	goto Q
S:
	eG = 0
	goto R
T:
	fm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fn = m.G21
	if fm == fn {
		goto aH
	}
	bN = b + 108
	an = J
	W = 0
	bO = -2147483648
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	fo = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[76])))
	if X == 0 {
		bX = W
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bP + 1
aK:
	E = m.Env.PyObject_Vectorcall(m, an, bN, bO, X)
	a = m.M
	if W == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	if E != 0 {
		goto aL
	}
	bX = bW
aJ:
	eH = bX
	eI = 0
	eJ = 132
	goto Q
aM:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, bG, fk)
	a = m.M
	if fl != 0 {
		goto aN
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	eG = bH
	goto R
aO:
	if V == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	bC = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[77])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[78])))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fe, a4, ff)
	a = m.M
	if am == a3 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	J = am
	goto T
O:
	if l2 != 1 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	i = aH
	goto y
P:
	e9 = m.G1
	fa = Fn4275(m, l3, l1+l2<<2, b+104, b+100, l2, a1, e9+20825)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fa < 0 {
		goto aO
	}
	if l2 != 0 {
		i = V
		goto y
	}
	if V != 0 {
		i = V
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 20825
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG + 95378
	fb = m.G10
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, aG+94797, b+80)
	a = m.M
	goto c
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	goto P
W:
	a5 = Fn4147(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if a5 != 0 {
		J = a5
		goto T
	}
	goto S
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bJ + 1
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto X
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	bN = b + 104
	an = aJ
	W = a6
	bO = 1
	goto aI
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bY + 1
aU:
	bZ = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	j = m.Env.PyObject_VectorcallMethod(m, fq, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b0 < 1073741824 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
z:
	if j == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fr = m.G5
	if j == fr {
		goto aW
	}
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	a8 = fs
aX:
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if Y == 0 {
		goto aY
	}
	ft = m.G5
	if Y != ft {
		goto aZ
	}
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if b4 != 0 {
		a8 = b4
		goto aX
	}
	a9 = 0
	Z = a9
	k = a9
	l = a9
a0:
	b7 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[77])))
	bb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[81])))
	fw = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bb, fw)
	a = m.M
	if ap == 0 {
		goto a1
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	K = ap
a3:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[82])))
	ae = m.Env.PyNumber_Add(m, fB, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	if ae != 0 {
		goto a4
	}
	cB = 135
a5:
	L = 0
	N = cB
h:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == d4 {
		al = L
		I = N
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		al = L
		I = N
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d6
	if d6 != 0 {
		al = L
		I = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	al = L
	I = N
i:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == d7 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	hv = m.G24
	if eb == ea {
		aD = I
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	O = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ad == O {
		goto B
	}
	hw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hw)+84))
	if ec&67108864 == 0 {
		goto a6
	}
	hx = Fn4295(m, ad, O)
	a = m.M
	bv = hx
Y:
	if bv == 0 {
		aD = I
		goto j
	}
B:
	eh = m.G1
	Fn4144(m, eh+20801, I, eh+2989)
	a = m.M
	Fn4290(m, ao, b+120, b+124, b+116)
	a = m.M
	ei = m.Env.PyDict_New(m)
	a = m.M
	if ei != 0 {
		goto a7
	}
	aD = 139
j:
	ej = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = Z
	if aU == 0 {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ek {
		goto C
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = el
	if el != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto D
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if l != 0 {
		goto a8
	}
E:
	aW = 0
	y = al
	z = aW
	g = 0
	A = j
	B = aW
	C = aW
	h = aW
	D = aD
	goto b
aV:
	a7 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b2 = a7
ba:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto z
a9:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1
	goto ba
Z:
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d2 {
		L = c
		N = aR
		goto h
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d3
	if d3 != 0 {
		L = c
		N = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	L = c
	N = aR
	goto h
a:
	d1 = 0
	y = n
	z = d1
	g = o
	A = j
	B = p
	C = q
	h = d1
	D = r
	goto b
F:
	d0 = 0
	y = c
	z = d0
	g = d0
	A = j
	B = d
	C = s
	h = br
	D = ar
	goto b
aa:
	n = dW
	o = 0
	p = dX
	q = dY
	r = dZ
	goto a
ab:
	n = c
	o = aP
	p = d
	q = dV
	r = 144
	goto a
e:
	aC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	hl = m.G5
	if H != hl {
		goto bb
	}
	hm = m.G5
	if aC != 0 {
		goto bc
	}
	n = G
	o = 0
	p = hm
	q = u
	r = 149
	goto a
bd:
	gR = m.G5
	if s != gR {
		G = c
		H = d
		u = s
		goto e
	}
	F = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	gS = m.G5
	ai = 143
	if F == 0 {
		dW = c
		dX = d
		dY = gS
		dZ = ai
		goto aa
	}
	dy = 0
	dz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[83])))
	gU = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[84])))
	gV = m.Env.PyDict_SetItem(m, F, gT, gU)
	a = m.M
	gW = m.G5
	if gV < dy {
		n = c
		o = dy
		p = d
		q = gW
		r = ai
		goto a
	}
	dA = 0
	dB = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[85])))
	gY = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[86])))
	gZ = m.Env.PyDict_SetItem(m, F, gX, gY)
	a = m.M
	g0 = m.G5
	if gZ < dA {
		n = c
		o = dA
		p = d
		q = g0
		r = ai
		goto a
	}
	dC = 0
	dD = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[87])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[84])))
	g3 = m.Env.PyDict_SetItem(m, F, g1, g2)
	a = m.M
	g4 = m.G5
	if g3 < dC {
		n = c
		o = dC
		p = d
		q = g4
		r = ai
		goto a
	}
	aP = 0
	dE = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[88])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[86])))
	g7 = m.Env.PyDict_SetItem(m, F, g5, g6)
	a = m.M
	g8 = m.G5
	if g7 < aP {
		n = c
		o = aP
		p = d
		q = g8
		r = ai
		goto a
	}
	g9 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[80])))
	ha = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dG == 0 {
		goto be
	}
	hb = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, i, dF)
	a = m.M
	ac = hb
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	hd = m.G5
	if ac == 0 {
		dV = hd
		goto ab
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[89])))
	aj = Fn4181(m, ac, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	hg = m.G5
	if aj == 0 {
		dV = hg
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dH {
		goto ac
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dI
	if dI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	aB = Fn4294(m, F, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	hh = m.G5
	if aB != 0 {
		goto bg
	}
	dJ = 0
	y = c
	z = dJ
	g = aP
	A = j
	B = d
	C = hh
	h = dJ
	D = ai
	goto b
k:
	bq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	if bq != 0 {
		goto bh
	}
	n = c
	o = ag
	p = d
	q = s
	r = 141
	goto a
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if df != 0 {
		goto k
	}
	gB = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[90])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dj == 0 {
		goto bi
	}
	gD = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	w = gD
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	gF = m.G12
	if w == gF {
		goto af
	}
	gG = m.G11
	if w == gG {
		goto af
	}
	gH = m.G5
	if w != gH {
		goto bk
	}
af:
	gI = m.G12
	dm = base.B2i32(w == gI)
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	if dm != 0 {
		goto k
	}
	gJ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[91])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dq == 0 {
		goto bm
	}
	gL = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	x = gL
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	gN = m.G12
	if x == gN {
		goto ah
	}
	gO = m.G11
	if x == gO {
		goto ah
	}
	gP = m.G5
	if x != gP {
		goto bo
	}
ah:
	gQ = m.G12
	dt = base.B2i32(x == gQ)
bp:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	if dt == dw {
		goto bd
	}
	goto k
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if cP != 0 {
		goto bq
	}
	if 1073741823 < ab {
		goto ak
	}
	cQ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[92])))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cR {
		bg = bf
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cR + 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[92])))
	bg = f9
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	f = bg
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ga = m.G31
	if cS == ga {
		goto bt
	}
	gb = m.G30
	if cS != gb {
		goto bu
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cT != 2 {
		av = cT
		goto al
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		cW = cU
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
	gc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = gc
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aN = gp
	aO = gn
G:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	G = bp
	H = aN
	u = aO
	goto e
ao:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	al = cO
	I = 135
	goto i
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bx:
	cJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aL = 0
	e = m.Env.PyObject_VectorcallMethod(m, f0, b+104, int32(-2147483646), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto ap
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	f1 = m.G5
	as = 147
	if e != 0 {
		goto by
	}
	at = 0
	y = at
	z = at
	g = aL
	A = f1
	B = at
	C = at
	h = at
	D = as
	goto b
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
bz:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b6 + 1
bA:
	fu = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	k = ba
	l = fu
	goto a0
a1:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bB
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, b9, fy)
	a = m.M
	if fz == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	bc = Fn4147(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	if bc == 0 {
		goto ao
	}
	K = bc
	goto a3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	ag = 0
	ar = 140
	if aa == ag {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	fQ = m.G5
	if aa != fQ {
		goto k
	}
	fR = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[94])))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cF == 0 {
		goto bC
	}
	fT = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	v = fT
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if v == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	fV = m.G12
	if v == fV {
		goto as
	}
	fW = m.G11
	if v == fW {
		goto as
	}
	fX = m.G5
	if v != fX {
		goto bE
	}
as:
	fY = m.G12
	df = base.B2i32(v == fY)
	goto ad
bF:
	fP = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	aa = fP
	goto aq
a4:
	fC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fD = m.G21
	if fC == fD {
		goto bG
	}
	ce = -2147483647
	aq = K
	af = 0
	cf = b + 108
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	c = Fn4143(m, aq, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if af == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		goto at
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cj
	if cj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto au
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	if c == cm {
		goto bI
	}
	fE = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[95])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if co == 0 {
		goto bJ
	}
	fG = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = fG
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto bL
	}
	L = c
	N = 136
	goto h
bG:
	aK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ca + 1
bM:
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cb {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cb + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto av
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ce = 2
	aq = aK
	af = bd
	cf = b + 104
	goto bH
bI:
	cz = 135
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cA != 0 {
		aQ = cA
		aR = cz
		goto Z
	}
	cB = cz
	goto a5
bJ:
	fH = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = fH
	goto bK
bL:
	fI = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[96])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cq == 0 {
		goto bO
	}
	fK = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	s = fK
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto bQ
	}
	aQ = d
	aR = 136
	goto Z
bO:
	fL = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	s = fL
	goto bP
bQ:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	if k == be {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if Z == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	if l == 0 {
		goto K
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto K
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	fM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[97])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cy == 0 {
		goto bF
	}
	fO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	aa = fO
	goto aq
bC:
	fU = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	v = fU
	goto bD
bE:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cG <= cH {
		df = cH
		goto ad
	}
	br = cG
	goto F
by:
	f2 = m.G12
	if e == f2 {
		goto aw
	}
	f3 = m.G11
	if e == f3 {
		goto aw
	}
	f4 = m.G5
	if e != f4 {
		goto bR
	}
aw:
	f5 = m.G12
	cP = base.B2i32(e == f5)
	goto aj
bR:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	f6 = m.G5
	if cM <= cN {
		cP = cN
		goto aj
	}
	au = 0
	y = au
	z = au
	g = au
	A = f6
	B = au
	C = au
	h = cM
	D = as
	goto b
bq:
	if ab < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f = e
	goto bs
bS:
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if ab == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto L
f:
	aA = 0
	y = aA
	z = aA
	g = ay
	A = az
	B = aA
	C = aA
	h = aA
	D = as
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	dd = m.G1
	if ah != 0 {
		goto bU
	}
	de = 24961
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	gx = m.G24
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dd+48057, b+32)
	a = m.M
	gA = m.G5
	ay = bo
	az = gA
	goto f
bu:
	gq = m.G5
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto bW
	}
	aw = 0
	y = aw
	z = aw
	g = aL
	A = gq
	B = aw
	C = aw
	h = aw
	D = as
	goto b
bX:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c1 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c1 + 1
bY:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c2 + 1
	goto am
al:
	if av < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gd = m.G1
	ge = m.G24
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+94881, b)
	a = m.M
	gh = m.G5
	ay = aL
	az = gh
	goto f
bt:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cY == 2 {
		goto bX
	}
	av = cY
	goto al
bZ:
	bj = 0
	gi = m.G5
	if av < bj {
		ay = bj
		az = gi
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cZ = m.G1
	if av == 1 {
		goto b0
	}
	c0 = 24961
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + c0
	gj = m.G24
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cZ+48057, b+16)
	a = m.M
	gm = m.G5
	ay = bj
	az = gm
	goto f
b0:
	c0 = 95378
	goto b1
bW:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto ax
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	gr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(gr)+112))
	ah = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah == bm {
		c7 = bm
		goto b2
	}
	ax = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if ax != 0 {
		goto b3
	}
	c7 = 1
b2:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ay
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	gs = m.G5
	bo = 0
	gt = Fn4292(m)
	a = m.M
	if gt == bo {
		goto bT
	}
	ay = bo
	az = gs
	goto f
b3:
	da = 0
	gu = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	gv = Fn4293(m, gu)
	a = m.M
	gw = m.G5
	if !(da <= gv) {
		aM = 0
		y = aM
		z = aM
		g = da
		A = gw
		B = aM
		C = aM
		h = t
		D = as
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		aN = ah
		aO = ax
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		aN = ah
		aO = ax
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aN = ah
	aO = ax
	goto G
bU:
	de = 95378
	goto bV
bi:
	gE = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	w = gE
	goto bj
bk:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dl < dk {
		br = dk
		goto F
	}
	dm = dl
	goto bl
bm:
	gM = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	x = gM
	goto bn
bo:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if ds < dr {
		br = dr
		goto F
	}
	dt = ds
	goto bp
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	P = c
	Q = dx
	R = j
	S = bq
	T = d
	U = s
	goto d
be:
	hc = m.Env.PyObject_GetAttr(m, i, dF)
	a = m.M
	ac = hc
	goto bf
bg:
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hi = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < dO {
		G = c
		H = d
		u = aB
		goto e
	}
	hj = m.G5
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = dP
	if dP != 0 {
		G = c
		H = d
		u = aB
		goto e
	}
	hk = m.G5
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	G = c
	H = d
	u = aB
	goto e
bb:
	dR = 150
	if aC == 0 {
		dW = G
		dX = H
		dY = u
		dZ = dR
		goto aa
	}
	dS = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[98])))
	hq = m.Env.PyDict_SetItem(m, aC, hp, H)
	a = m.M
	if hq < dS {
		n = G
		o = dS
		p = H
		q = u
		r = dR
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dT
	hr = m.G5
	if u == hr {
		goto aB
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[99])))
	hu = m.Env.PyDict_SetItem(m, ak, ht, u)
	a = m.M
	if 0 <= hu {
		goto aB
	}
	y = G
	z = ak
	g = dT
	A = j
	B = H
	C = u
	h = 0
	D = 152
	goto b
bc:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	hn = m.G5
	P = G
	Q = dQ
	R = j
	S = aC
	T = hn
	U = u
	goto d
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dU + 1
b4:
	P = G
	Q = ak
	R = j
	S = ak
	T = H
	U = u
	goto d
l:
	eF = 0
	P = al
	Q = eA
	R = j
	S = ei
	T = eF
	U = eF
	goto d
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto E
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	es = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = Z
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	if aV == ev {
		goto M
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
M:
	if k == 0 {
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	eA = 0
	if l == eA {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto l
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
a6:
	hy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+84))
	if -1 < hz {
		goto m
	}
	if -1 < ec {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if hA&1073741824 == 0 {
		goto m
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if hB&64 == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if bs == 0 {
		goto b5
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if ed < 1 {
		aD = I
		goto j
	}
	bt = bs + 16
	ee = ed
b6:
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hC == O {
		goto B
	}
	ef = ee + -1
	if ef == 0 {
		aD = I
		goto j
	}
	bt = bt + 4
	ee = ef
	goto b6
m:
	hE = m.Env.PyErr_GivenExceptionMatches(m, ad, O)
	a = m.M
	bv = hE
	goto Y
b5:
	bu = ad
b7:
	if bu == 0 {
		goto b8
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if eg != O {
		bu = eg
		goto b7
	}
	goto B
b8:
	hD = m.G18
	bv = base.B2i32(O == hD)
	goto Y
}
func Fn4710(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, e, d6, a3, d7, d8, d9, a4, a5, al, aC, a6, a7, a8, a9, ba int32
	var bb, aD, ea, eb, ec, ed, aE, bc, aF, bd, ee, be, aG, ef, bf, eg int32
	var bg, bh, bi, bj, bk, bl, bm, aH, h, Z, bn, bo, aI, eh, ei, J int32
	var am, r, ej, ek, bp, bq, el, br, bs, aJ, aa, em, en, aK, an, aL int32
	var aM, ao, ap, aN, aq, aO, aP, eo, ep, bt, bu, ar, eq, as, bv, bw int32
	var er, bx, by, es, i, bz, et, bA, eu, bB, ev, bC, ew, bD, ex, bE int32
	var ey, bF, ez, bG, eA, bH, bI, bJ, aQ, aR, eB, eC, eD, bK, j, eE int32
	var bL, eF, bM, K, eG, bN, eH, bO, eI, bP, eJ, bQ, eK, bR, eL, bS int32
	var eM, ab, ac, bT, bU, bV, bW, bX, eN, bY, eO, eP, eQ, bZ, ad, b0 int32
	var b1, b2, b3, eR, eS, b4, eT, eU, aS, eV, b5, eW, eX, eY, aT, eZ int32
	var e0, e1, e2, aU, e3, e4, b6, e5, e6, k, aV, e7, e8, e9, d, fa int32
	var fb, fc, L, b7, fd, fe, ff, b8, b9, fg, fh, N, ca, fi, fj, fk int32
	var cb, cc, fl, fm, O, cd, fn, fo, fp, ce, cf, fq, fr, P, cg, fs int32
	var ft, fu, ch, ci, fv, fw, Q, cj, fx, fy, fz, ck, cl, aW, fA, R int32
	var cm, fB, fC, fD, cn, co, at, cp, fE, fF, s, fG, cq, fH, fI, fJ int32
	var cr, cs, fK, fL, l, fM, ct, fN, cu, fO, fP, t, cv, cw, cx, fQ int32
	var cy, fR, u, cz, S, cA, cB, cC, cD, ae, fS, fT, fU, fV, T, fW int32
	var U, cE, cF, cG, cH, cI, fX, fY, fZ, cJ, cK, af, f0, f1, f2, f3 int32
	var v, f4, cL, f5, f6, f7, cM, cN, ag, f8, f9, ga, gb, w, gc, cO int32
	var gd, ge, gf, cP, cQ, ah, gg, gh, gi, gj, x, gk, cR, gl, gm, gn int32
	var cS, cT, ai, gp, gq, gr, gs, y, gt, cU, gu, gv, gw, cV, cW, gx int32
	var gy, n, gz, cX, gA, cY, gB, gC, V, cZ, c0, gD, gE, o, c1, c2 int32
	var gF, c3, gG, c4, gH, gI, z, c5, c6, c7, gJ, gK, gL, c8, c9, gM int32
	var gN, p, gO, da, gP, db, gQ, gR, A, dc, dd, de, df, gS, B, dg int32
	var C, dh, di, dj, dk, dl, dm, gT, gU, q, gV, dn, gW, do, gX, gY int32
	var W, dp, dq, X, dr, ds, dt, du, dv, gZ, g0, g1, dw, dx, aj, g2 int32
	var g3, g4, g5, D, g6, dy, g7, g8, g9, dz, dA, ak, ha, hb, hc, hd int32
	var E, he, dB, hf, hg, hh, dC, dD, Y, dE, hi, hj, hk, dF, dG, au int32
	var av, dH, dI, F, G, dJ, dK, dL, dM, aw, ax, ay, dN, dO, H, I int32
	var dP, dQ, az, aA, dR, dS, f, g, dT, dU, dV, aX, aY, dW, dX, hl int32
	var hm, hn, aZ, a0, dY, dZ, b, c, ho, d0, hp, hq, a1, d1, aB, hr int32
	var d2, d3, hs, ht, hu, hv, hw, hx, d4, a2 int32
	var hy, hz int64
	_, _, _, _, _, _, _, _, _ = ee, fG, fW, f4, gc, gk, gt, g6, he
	d5 = m.G0
	e = d5 - 256
	m.G0 = e
	d6 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[100])))
	if a3 == 0 {
		goto X
	}
	if a3 != l0 {
		goto Y
	}
	a2 = 0
i:
	m.G0 = e + 256
	return a2
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a4 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
Z:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[100]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[101]))) = al
	aC = 0
	if al != 0 {
		goto aa
	}
	b = aC
	c = 1
a:
	ho = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[100])))
	if d0 == 0 {
		goto ab
	}
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[101])))
	if b^1|base.B2i32(hq == 0) != 0 {
		aB = d0
		goto ac
	}
	a1 = m.G1
	Fn4721(m, a1+49279, c, a1+3023)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[100])))
	if d1 == 0 {
		goto e
	}
	aB = d1
ac:
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[100]))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
e:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[100])))
	if hx != 0 {
		goto ad
	}
	d4 = -1
ae:
	a2 = d4
	goto i
Y:
	d7 = m.G1
	d8 = m.G6
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+92731)
	a = m.M
	a2 = -1
	goto i
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
af:
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[102]))) = a8
	if a8 == 0 {
		b = aC
		c = 1
		goto a
	}
	a9 = m.G1
	ba = m.Env.PyImport_AddModuleRef(m, a9+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[103]))) = ba
	if ba == 0 {
		b = aC
		c = 1
		goto a
	}
	bb = 0
	aD = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	ec = m.Env.PyObject_SetAttrString(m, ea, aD+76223, eb)
	a = m.M
	if !(bb <= ec) {
		b = bb
		c = 1
		goto a
	}
	ed = m.G7
	aE = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aE&-65536 == 51314688 {
		goto ag
	}
	bc = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aE)>>(uint(bc)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF + 49284
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF + 49329
	bd = e + 48
	ee = m.Env.PyOS_snprintf(m, bd, int32(200), aF+66380, e+bc)
	a = m.M
	be = 1
	aG = 0
	ef = m.Env.PyErr_WarnEx(m, aG, bd, be)
	a = m.M
	if ef < aG {
		b = aG
		c = be
		goto a
	}
ag:
	bf = 0
	eg = m.G1
	bg = m.Env.PyTuple_New(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[104]))) = bg
	if bg == 0 {
		b = bf
		c = 1
		goto a
	}
	bh = 0
	bi = m.G1
	bj = m.Env.PyBytes_FromStringAndSize(m, bi+95378, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[105]))) = bj
	if bj == 0 {
		b = bh
		c = 1
		goto a
	}
	bk = 0
	bl = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, bl+95378, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[106]))) = bm
	if bm == 0 {
		b = bk
		c = 1
		goto a
	}
	aH = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aH, int32(1863))
	a = m.M
	if h == aH {
		b = aH
		c = 1
		goto a
	}
	Z = h + 16
	bn = 0
	bo = bn
	aI = bn
ah:
	eh = m.G1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+233712+aI))))
	J = bo
	am = ei | 65280
	r = aI + 1
ai:
	if am&1 == 0 {
		goto aj
	}
	ej = m.G1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+233712+r))))
	*(*uint8)(unsafe.Add(a, uint32(Z+J))) = uint8(ek)
	bp = 1
	ao = J + bp
	ap = r + bp
ak:
	if 1863 <= uint32(ao) {
		goto al
	}
	if am&512 == 0 {
		bo = ao
		aI = ap
		goto ah
	}
	J = ao
	am = int32(uint32(am) >> 1)
	r = ap
	goto ai
al:
	if ap != 1487 {
		goto am
	}
	aN = 0
	aq = aN
	aO = aN
	aP = aN
an:
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+233296+aq))))
	bt = ep & 31
	bu = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, Z+aO, bt, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ar
	if ar == bu {
		as = ar
		goto j
	}
	if uint32(aP) < 28 {
		as = ar
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	as = eq
j:
	if as != 0 {
		goto ao
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	b = 0
	c = 1
	goto a
aj:
	bq = r + 2
	el = m.G1
	br = el + 233712 + r
	bs = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	aJ = bs & 255
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(br+1))))
	if bs <= -1 {
		goto ap
	}
	aK = bq
	an = aa
	aL = aJ
l:
	aM = an + 3
	if aM == 0 {
		goto aq
	}
	base.MemoryCopy(m, Z+J, Z+(J-(aL+an))+-3, aM)
aq:
	ao = aM + J
	ap = aK
	goto ak
ap:
	if !(base.I32_extend8_s(aa) < 0) {
		aK = bq
		an = aa & 31
		aL = aa<<2&384 + aJ
		goto l
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+233712+r+2))))
	aK = r + 3
	an = en
	aL = aa<<7&16256 + aJ
	goto l
am:
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+64509)
	a = m.M
	aZ = 0
	a0 = 1
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		b = aZ
		c = a0
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		b = aZ
		c = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aZ
	c = a0
	goto a
ar:
	es = m.G1
	i = Z + bx
	bz = m.Env.PyBytes_FromStringAndSize(m, i, int32(156))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[107]))) = bz
	if bz == 0 {
		goto d
	}
	et = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, i+156, int32(654))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[108]))) = bA
	if bA == 0 {
		goto d
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, i+810, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[109]))) = bB
	if bB == 0 {
		goto d
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, i+876, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[110]))) = bC
	if bC == 0 {
		goto d
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, i+976, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[111]))) = bD
	if bD == 0 {
		goto d
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, i+1080, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[112]))) = bE
	if bE == 0 {
		goto d
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, i+1111, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[113]))) = bF
	if bF == 0 {
		goto d
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, i+1138, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[114]))) = bG
	if bG == 0 {
		goto d
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, i+1179, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[115]))) = bH
	if bH == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aQ = 152
as:
	aR = 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+852884+aQ)))
	eD = m.Env.PyObject_Hash(m, eC)
	a = m.M
	if eD == -1 {
		goto at
	}
	bK = aQ + 4
	if bK == 600 {
		goto au
	}
	aQ = bK
	goto as
ao:
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(er+852884+aq+152))) = as
	bx = aO + bt
	by = aP + 1
	if by != 103 {
		aq = aq + 4
		aO = bx
		aP = by
		goto an
	}
	goto ar
d:
	aX = 0
	aY = 1
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		b = aX
		c = aY
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		b = aX
		c = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aX
	c = aY
	goto a
au:
	j = 0
	eE = m.G1
	bL = m.Env.PyLong_FromLong(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[116]))) = bL
	if bL == j {
		b = j
		c = aR
		goto a
	}
	eF = m.G1
	bM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[117]))) = bM
	if bM == 0 {
		b = j
		c = aR
		goto a
	}
	K = 1
	eG = m.G1
	bN = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[118]))) = bN
	if bN == 0 {
		b = j
		c = K
		goto a
	}
	eH = m.G1
	bO = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[119]))) = bO
	if bO == 0 {
		b = j
		c = K
		goto a
	}
	eI = m.G1
	bP = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[120]))) = bP
	if bP == 0 {
		b = j
		c = K
		goto a
	}
	eJ = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[121]))) = bQ
	if bQ == 0 {
		b = j
		c = K
		goto a
	}
	eK = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(32768))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[122]))) = bR
	if bR == 0 {
		b = j
		c = K
		goto a
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto c
	}
	bS = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bS == 0 {
		goto g
	}
	eM = m.G1
	ab = m.Env.PyUnicode_FromStringAndSize(m, eM+82819, int32(9))
	a = m.M
	if ab == 0 {
		goto g
	}
	ac = m.Env.PyObject_GetItem(m, bS, ab)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if ac == 0 {
		goto g
	}
	bV = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	if bV == -1 {
		goto g
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[123]))) = bV
av:
	eQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	bZ = 1
	ad = m.Env.PyTuple_Pack(m, bZ, e)
	a = m.M
	if ad == 0 {
		goto aw
	}
	b0 = m.G1
	b1 = Fn4711(m, 0, b0+706080, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[124]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		b4 = b1
		goto ax
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[124])))
	b4 = eS
ax:
	if b4 != 0 {
		goto p
	}
aw:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto p
	}
	b = 1
	c = bZ
	goto a
at:
	b = 0
	c = aR
	goto a
c:
	dV = 1
	b = dV
	c = dV
	goto a
g:
	bY = 1
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123]))) = bY
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto av
	}
	b = 1
	c = bY
	goto a
p:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto c
	}
	aS = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[124])))
	b5 = Fn4711(m, eV, aS+706168, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[125]))) = b5
	if b5 != 0 {
		goto az
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW != 0 {
		goto c
	}
az:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[126])))
	if eY == 0 {
		goto aA
	}
	aT = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[100])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[127])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[128])))
	e2 = m.Env.PyObject_SetAttr(m, eZ, e0, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
aA:
	aU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aU == 0 {
		goto c
	}
	e3 = m.G1
	e4 = m.Env.PyDict_GetItemString(m, aU, e3+49284)
	a = m.M
	if e4 != 0 {
		goto aB
	}
	b6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[100])))
	e6 = m.Env.PyDict_SetItemString(m, aU, b6+49284, e5)
	a = m.M
	if e6 < 0 {
		goto c
	}
aB:
	k = m.G1
	aV = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = k + 853444
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))) = k + 853368
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134]))) = k + 853296
	e7 = Fn4712(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn4713(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = Fn4714(m)
	a = m.M
	if e9 < 0 {
		goto c
	}
	d = 1
	fa = Fn4715(m)
	a = m.M
	if !(0 <= fa) {
		b = d
		c = 1
		goto a
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[135])))
	L = Fn4716(m, fc)
	a = m.M
	if L == 0 {
		b = d
		c = 13
		goto a
	}
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[101])))
	fe = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[135])))
	ff = m.Env.PyDict_SetItem(m, fd, fe, L)
	a = m.M
	if 0 <= ff {
		goto aC
	}
	f = 13
	g = L
b:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		b = d
		c = f
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		b = d
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = d
	c = f
	goto a
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[136])))
	N = Fn4716(m, fh)
	a = m.M
	if N == 0 {
		b = d
		c = 14
		goto a
	}
	ca = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[101])))
	fj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[136])))
	fk = m.Env.PyDict_SetItem(m, fi, fj, N)
	a = m.M
	if !(0 <= fk) {
		f = 14
		g = N
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[137])))
	O = Fn4716(m, fm)
	a = m.M
	if O == 0 {
		b = d
		c = 15
		goto a
	}
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[101])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[137])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, O)
	a = m.M
	if !(0 <= fp) {
		f = 15
		g = O
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[138])))
	P = Fn4716(m, fr)
	a = m.M
	if P == 0 {
		b = d
		c = 16
		goto a
	}
	cg = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[101])))
	ft = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[138])))
	fu = m.Env.PyDict_SetItem(m, fs, ft, P)
	a = m.M
	if !(0 <= fu) {
		f = 16
		g = P
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[139])))
	Q = Fn4716(m, fw)
	a = m.M
	if Q == 0 {
		b = d
		c = 17
		goto a
	}
	cj = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[101])))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[139])))
	fz = m.Env.PyDict_SetItem(m, fx, fy, Q)
	a = m.M
	if !(0 <= fz) {
		f = 17
		g = Q
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aW = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hz
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fA
	R = Fn4717(m, e+48)
	a = m.M
	if R == 0 {
		b = d
		c = 19
		goto a
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[101])))
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[143])))
	fD = m.Env.PyDict_SetItem(m, fB, fC, R)
	a = m.M
	if !(0 <= fD) {
		f = 19
		g = R
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	at = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[141])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[101])))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	s = Fn4718(m, at+705952, cp, cp, fE, fF)
	a = m.M
	if s == 0 {
		b = d
		c = 22
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[101])))
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[141])))
	fJ = m.Env.PyDict_SetItem(m, fH, fI, s)
	a = m.M
	if !(0 <= fJ) {
		f = 22
		g = s
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[135])))
	l = Fn4719(m, fL)
	a = m.M
	if l == 0 {
		b = d
		c = 42
		goto a
	}
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[145])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cu == 0 {
		goto aD
	}
	fO = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	t = fO
aE:
	if t != 0 {
		goto aF
	}
	az = 42
	aA = l
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dR {
		b = d
		c = az
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dS
	if dS != 0 {
		b = d
		c = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	b = d
	c = az
	goto a
aD:
	fP = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	t = fP
	goto aE
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cx
	fQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fQ
	cy = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fR
	u = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[146])))
	if u == cx {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cz + 1
aI:
	S = m.Env.PyObject_Vectorcall(m, t, e+52, int32(-2147483648), u)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if S != 0 {
		goto aJ
	}
	b = d
	c = 42
	goto a
h:
	if I == 0 {
		b = d
		c = H
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		b = d
		c = H
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		b = d
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = d
	c = H
	goto a
A:
	dN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dN {
		H = aw
		I = ax
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO
	if dO != 0 {
		H = aw
		I = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = aw
	I = ax
	goto h
B:
	aw = dL
	ax = 0
	ay = dM
	goto A
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		b = d
		c = F
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		b = d
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	b = d
	c = F
	goto a
C:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		b = d
		c = au
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		b = d
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	b = d
	c = au
	goto a
aH:
	au = 42
	av = t
	goto C
aJ:
	ae = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[147])))
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[141])))
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[101])))
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[148])))
	T = Fn4718(m, ae+705968, fS, fT, fU, fV)
	a = m.M
	if T == 0 {
		dL = 42
		dM = S
		goto B
	}
	fW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	U = Fn4720(m, S, e+52, -2147483647)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if U == 0 {
		b = d
		c = 42
		goto a
	}
	cI = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[101])))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[147])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, U)
	a = m.M
	if !(0 <= fZ) {
		f = 42
		g = U
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	af = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[141])))
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[149])))
	v = Fn4718(m, af+705984, f0, f1, f2, f3)
	a = m.M
	if v == 0 {
		b = d
		c = 53
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cL = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[101])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[140])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, v)
	a = m.M
	if !(0 <= f7) {
		f = 53
		g = v
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	ag = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[150])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[141])))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[101])))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[151])))
	w = Fn4718(m, ag+706000, f8, f9, ga, gb)
	a = m.M
	if w == 0 {
		b = d
		c = 70
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[101])))
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[150])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, w)
	a = m.M
	if !(0 <= gf) {
		f = 70
		g = w
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	ah = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[152])))
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[141])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[101])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[153])))
	x = Fn4718(m, ah+706016, gg, gh, gi, gj)
	a = m.M
	if x == 0 {
		b = d
		c = 85
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cR = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[101])))
	gm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[152])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, x)
	a = m.M
	if !(0 <= gn) {
		f = 85
		g = x
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	ai = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[142])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[141])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[101])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[154])))
	y = Fn4718(m, ai+706032, gp, gq, gr, gs)
	a = m.M
	if y == 0 {
		b = d
		c = 95
		goto a
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cU = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[101])))
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[142])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, y)
	a = m.M
	if !(0 <= gw) {
		f = 95
		g = y
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[139])))
	n = Fn4719(m, gy)
	a = m.M
	if n == 0 {
		b = d
		c = 105
		goto a
	}
	gz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[155])))
	gA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cY == 0 {
		goto aK
	}
	gB = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, n, cX)
	a = m.M
	V = gB
aL:
	if V != 0 {
		goto aM
	}
	au = 105
	av = n
	goto C
aK:
	gC = m.Env.PyObject_GetAttr(m, n, cX)
	a = m.M
	V = gC
	goto aL
aM:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto K
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gE
	o = Fn4720(m, V, e+52, -2147483647)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	if o == 0 {
		b = d
		c = 105
		goto a
	}
	gF = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[157])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c4 == 0 {
		goto aN
	}
	gH = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	z = gH
aO:
	if z != 0 {
		goto aP
	}
	f = 105
	g = o
	goto b
aN:
	gI = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	z = gI
	goto aO
aP:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c7 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[101])))
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[158])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, z)
	a = m.M
	if !(0 <= gL) {
		F = 105
		G = z
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto N
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[135])))
	p = Fn4719(m, gN)
	a = m.M
	if p == 0 {
		b = d
		c = 106
		goto a
	}
	gO = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[145])))
	gP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if db == 0 {
		goto aQ
	}
	gQ = m.T0[db].(func(*base.Module, int32, int32) int32)(m, p, da)
	a = m.M
	A = gQ
aR:
	if A != 0 {
		goto aS
	}
	az = 106
	aA = p
	goto aG
aQ:
	gR = m.Env.PyObject_GetAttr(m, p, da)
	a = m.M
	A = gR
	goto aR
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	df = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gS
	B = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[159])))
	if B == de {
		dl = A
		goto aT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dg + 1
aU:
	C = m.Env.PyObject_Vectorcall(m, A, e+52, int32(-2147483648), B)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto P
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if C != 0 {
		goto aV
	}
	dl = 0
aT:
	H = 106
	I = dl
	goto h
aV:
	dm = 106
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[139])))
	q = Fn4719(m, gU)
	a = m.M
	if q == 0 {
		dL = dm
		dM = C
		goto B
	}
	gV = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[160])))
	gW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if do == 0 {
		goto aW
	}
	gX = m.T0[do].(func(*base.Module, int32, int32) int32)(m, q, dn)
	a = m.M
	W = gX
aX:
	if W == 0 {
		aw = dm
		ax = q
		ay = C
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	X = Fn4720(m, C, e+52, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if X != 0 {
		goto aY
	}
	b = d
	c = 106
	goto a
aW:
	gY = m.Env.PyObject_GetAttr(m, q, dn)
	a = m.M
	W = gY
	goto aX
aY:
	dv = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[101])))
	g0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[161])))
	g1 = m.Env.PyDict_SetItem(m, gZ, g0, X)
	a = m.M
	if !(0 <= g1) {
		F = 106
		G = X
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		goto U
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dx
	if dx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	aj = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[162])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[141])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[101])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[163])))
	D = Fn4718(m, aj+706048, g2, g3, g4, g5)
	a = m.M
	if D == 0 {
		b = d
		c = 109
		goto a
	}
	g6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	dy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[101])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[162])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, D)
	a = m.M
	if !(0 <= g9) {
		F = 109
		G = D
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto V
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	ak = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164])))
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[141])))
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101])))
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[165])))
	E = Fn4718(m, ak+706064, ha, hb, hc, hd)
	a = m.M
	if E == 0 {
		b = d
		c = 186
		goto a
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[101])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[164])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, E)
	a = m.M
	if !(0 <= hh) {
		F = 186
		G = E
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		goto c
	}
	dE = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[101])))
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[166])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, Y)
	a = m.M
	if !(0 <= hk) {
		F = 1
		G = Y
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dG
	if dG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
ab:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs != 0 {
		goto e
	}
	ht = m.G1
	hu = m.G3
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	m.Env.PyErr_SetString(m, hv, ht+49279)
	a = m.M
	goto e
ad:
	d4 = 0
	goto ae
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e0, b, e1, aT, aU, bs, aV, e2, e3, w, an, e4, e5, e6, ao int32
	var bt, j, ap, bu, e7, aW, e8, ab, bv, aq, e9, fa, fb, bw, bx, by int32
	var fc, fd, fe, aX, bz, r, ff, fg, ar, as, bA, bB, bC, bD, O, bE int32
	var ac, bF, fh, fi, bG, o, bH, bI, bJ, bK, bL, k, fj, bM, bN, x int32
	var fk, bO, bP, fl, fm, bQ, e, bR, fn, bS, bT, y, bU, bV, bW, at int32
	var fo, z, bX, fp, au, av, bY, bZ, b0, b1, ad, P, b2, b3, aY, ae int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aZ, af, fq, a0, A, fr, cd int32
	var a1, ce, a2, cf, fs, aw, f, g, cg, ch, ft, a3, fu, ag, ci, cj int32
	var fv, fw, fx, a4, B, fy, ck, fz, cl, fA, fB, h, cm, cn, co, fC int32
	var cp, fD, cq, fE, fF, d, fG, fH, fI, fJ, cr, cs, C, ct, fK, a5 int32
	var cu, fL, fM, a6, s, fN, fO, Q, R, cv, cw, a7, a8, cx, cy, t int32
	var D, ax, ay, cz, ah, cA, cB, cC, cD, cE, cF, cG, cH, az, cI, cJ int32
	var cK, cL, cM, cN, cO, fP, cP, fQ, cQ, fR, aA, cR, cS, cT, cU, fS int32
	var fT, cV, fU, fV, fW, fX, S, cW, cX, cY, cZ, fY, fZ, c0, c1, c2 int32
	var c3, T, c4, c5, aB, c6, c7, aC, c8, c9, da, U, V, W, E, f0 int32
	var db, f1, f2, f3, dc, f4, f5, f6, f7, l, dd, de, df, dg, dh, f8 int32
	var f9, ga, gb, gc, a9, di, dj, gd, ba, dk, aD, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aE, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, ge, bb, gf, ai, dJ, dK, gg, gh, gi, bc, u, gj int32
	var gk, X, Y, dL, dM, bd, be, dN, dO, v, aF, F, aG, gl, gm, dP int32
	var p, dQ, dR, dS, dT, gn, dU, dV, G, gp, dW, dX, gq, gr, dY, i int32
	var dZ, gs, d0, d1, H, d2, d3, d4, aH, gt, I, d5, gu, aI, aJ, d6 int32
	var d7, d8, d9, aj, Z, ea, eb, bf, ak, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, al, gv, bg, J, gw, el, bh, em, bi, en, gx, aK, K, L int32
	var eo, ep, gy, gz, aL, eq, er, es, et, aM, eu, ev, ew, ex, ey, ez int32
	var eA, gA, gB, aN, eB, eC, eD, bj, bk, bl, aa, q, eE, eF, eG, eH int32
	var eI, gC, gD, gE, gF, gG, bm, eJ, eK, gH, bn, eL, eM, gI, gJ, bo int32
	var eN, eO, bp, bq, c, aO, eP, eQ, N, aP, eR, eS, aQ, eT, eU, aR int32
	var eV, eW, eX, n, aS, eY, eZ, am int32
	var gK int64
	_, _ = e6, fb
	br = 0
	e0 = m.G0
	b = e0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	e1 = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	if l3 == br {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 43644
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 95378
	e9 = m.G10
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, aq+94797, b)
	a = m.M
d:
	bz = m.G1
	Fn7008(m, bz+43616, 845, bz+4278)
	a = m.M
	am = 0
f:
	m.G0 = b + 96
	return am
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS == 0 {
		am = n
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		am = n
		goto f
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		am = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	am = n
	goto f
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eS
	if eS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ == 0 {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eT {
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eU
	if eU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eV {
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eW
	if eW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eX = m.G1
	Fn7008(m, eX+43616, N, eX+4278)
	a = m.M
	n = 0
	goto b
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO == 0 {
		N = c
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eP {
		N = c
		goto c
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eQ
	if eQ != 0 {
		N = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	N = c
	goto c
R:
	ff = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fg = m.G21
	if ff == fg {
		goto aE
	}
	O = 0
	bE = b + 68
	ac = r
	bF = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	fh = m.G15
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	bG = 0
	o = Fn7000(m, ac, bE, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if O == bG {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	k = 846
	if o == bL {
		c = k
		goto a
	}
	fj = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[168])))
	x = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if x == 0 {
		goto aG
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fk)+136))
	if bO != 0 {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		e = x
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bP + 1
	e = x
T:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	fn = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[169])))
	y = m.Env.X_PyType_Lookup(m, bS, bT)
	a = m.M
	if y == bR {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+136))
	if bV != 0 {
		goto aJ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = y
	bX = bU
aL:
	fp = m.G21
	if bX == fp {
		goto aM
	}
	ad = z
	P = 0
	b2 = b + 68
	b3 = -2147483648
aN:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ae = Fn7000(m, ad, b2, b3, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if P == aY {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	if ae == b8 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	aZ = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(af)+92))
	a0 = fq
aO:
	A = *(*int32)(unsafe.Add(a, uint32(a0)))
	if A == 0 {
		goto aP
	}
	fr = m.G5
	if A != fr {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cd != 0 {
		a0 = cd
		goto aO
	}
	a1 = 0
	aw = a1
	f = a1
	g = a1
aR:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[170])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[171])))
	fu = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a3, fu)
	a = m.M
	if ag == cg {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	B = ag
aU:
	fy = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[172])))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cl == 0 {
		goto aV
	}
	fA = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, B, ck)
	a = m.M
	h = fA
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aC == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	da = m.G1
	Fn7008(m, da+43616, 847, da+4278)
	a = m.M
	Fn7209(m, af, b+92, b+88, b+80)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	E = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	if E == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if db != 0 {
		goto aY
	}
	f1 = m.Env.PyObject_Call(m, e, E, int32(0))
	a = m.M
	l = f1
X:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto Z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	if l == dh {
		goto q
	}
	f8 = m.G12
	if l == f8 {
		goto aa
	}
	f9 = m.G11
	if l == f9 {
		goto aa
	}
	ga = m.G5
	if l != ga {
		goto aZ
	}
aa:
	gb = m.G12
	a9 = base.B2i32(l == gb)
a0:
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	if a9 < 0 {
		goto q
	}
	if a9 != 0 {
		goto a1
	}
	gd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7032(m, gd, U, V, W)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
q:
	dk = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aw
	if aD == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		c = k
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		c = k
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = k
	goto a
a2:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ac
	}
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, by, fd)
	a = m.M
	if fe != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = 846
	goto a
a4:
	if w == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
t:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	bu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[170])))
	aW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[173])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aW, e8)
	a = m.M
	if ab == ap {
		goto a2
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	r = ab
	goto R
P:
	if l2 != 1 {
		goto aD
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bt {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	j = ao
	goto t
Q:
	aV = 0
	e2 = m.G1
	e3 = Fn7196(m, l3, l1+l2<<2, b+64, aV, b+60, l2, aT, e2+43644, aV)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e3 < aV {
		goto a4
	}
	if l2 != 0 {
		j = w
		goto t
	}
	if w != 0 {
		j = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 43644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 95378
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, an+94797, b+32)
	a = m.M
	goto d
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto Q
ac:
	aX = Fn7015(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	if aX != 0 {
		r = aX
		goto R
	}
	c = 846
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA + 1
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto ad
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	O = ar
	bE = b + 64
	ac = as
	bF = 2
	goto aF
aH:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, x, o, bM)
	a = m.M
	if bQ == 0 {
		c = k
		goto a
	}
	e = bQ
	goto T
aG:
	fl = m.G4
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetObject(m, fm, bN)
	a = m.M
	c = k
	goto a
g:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
u:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c3 == c2 {
		goto e
	}
	T = c3
	goto g
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		c = k
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = k
	goto a
aI:
	fY = m.G4
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetObject(m, fZ, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto n
aJ:
	at = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, y, o, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if at == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	z = at
	bX = fo
	goto aL
aM:
	au = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bY + 1
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto ae
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	ad = av
	P = au
	b2 = b + 64
	b3 = 1
	goto aN
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ce + 1
bc:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cf + 1
bd:
	fs = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aw = A
	f = a2
	g = fs
	goto aR
aS:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto af
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cj, fw)
	a = m.M
	if fx != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto u
af:
	a4 = Fn7015(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	if a4 == 0 {
		goto u
	}
	B = a4
	goto aU
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aV:
	fB = m.Env.PyObject_GetAttr(m, B, ck)
	a = m.M
	h = fB
	goto aW
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	fC = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[174])))
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cq == co {
		goto bf
	}
	fE = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, j, cp)
	a = m.M
	d = fE
bg:
	if d == 0 {
		goto u
	}
	fG = m.G12
	if d == fG {
		goto ah
	}
	fH = m.G11
	if d == fH {
		goto ah
	}
	fI = m.G5
	if d != fI {
		goto bh
	}
ah:
	fJ = m.G12
	cs = base.B2i32(d == fJ)
bi:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if cs != 0 {
		goto bj
	}
	if 1073741823 < C {
		goto ai
	}
	ct = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	fK = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[175])))
	cu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cu {
		a6 = a5
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cu + 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[175])))
	a6 = fM
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	s = a6
h:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fO = m.G21
	if fN == fO {
		goto bl
	}
	t = 0
	D = h
	ax = aZ
	ay = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	cz = 0
	ah = Fn7000(m, D, ax, ay, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if t == cz {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	if ah == cG {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aw
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	if az == cI {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	fP = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[176])))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cQ != 0 {
		goto bn
	}
	fR = m.Env.PyObject_Call(m, e, cP, int32(0))
	a = m.M
	S = fR
al:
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
	if S == 0 {
		c = k
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		n = ah
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		n = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = ah
	goto b
bf:
	fF = m.Env.PyObject_GetAttr(m, j, cp)
	a = m.M
	d = fF
	goto bg
bn:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12646)
	a = m.M
	if fT != 0 {
		goto an
	}
	cV = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV != 0 {
		S = cV
		goto al
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto an
	}
	fV = m.G1
	fW = m.G14
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+45831)
	a = m.M
an:
	S = 0
	goto al
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		T = h
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		T = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = h
	goto g
bh:
	cr = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cr < 0 {
		goto bo
	}
	cs = cr
	goto bi
bj:
	if !(C < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if C == 1073741823 {
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		s = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = d
	goto h
bl:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv + 1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	a7 = 2
	a8 = b + 64
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		t = Q
		D = R
		ax = a8
		ay = a7
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		t = Q
		D = R
		ax = a8
		ay = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = Q
	D = R
	ax = a8
	ay = a7
	goto v
bm:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto e
a1:
	if U == 0 {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dt
	if V == dt {
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	if W == dw {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dx {
		goto D
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dy
	if dy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	dz = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aw
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	if aE == dA {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[170])))
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[173])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ai == dH {
		goto br
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	u = ai
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gk = m.G21
	if gj == gk {
		goto bu
	}
	v = 0
	aF = -2147483647
	F = u
	aG = aZ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	dP = 0
	p = Fn7000(m, F, aG, aF, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	if v == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if p != 0 {
		goto bv
	}
	N = 848
	goto c
aY:
	f2 = m.G1
	f3 = m.Env.Py_EnterRecursiveCall(m, f2+12646)
	a = m.M
	if f3 != 0 {
		goto ap
	}
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, e, E, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dc != 0 {
		l = dc
		goto X
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto ap
	}
	f5 = m.G1
	f6 = m.G14
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+45831)
	a = m.M
ap:
	l = 0
	goto X
aZ:
	gc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	a9 = gc
	goto a0
br:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto aq
	}
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, dK, gh)
	a = m.M
	if gi != 0 {
		goto bw
	}
	N = 848
	goto c
aq:
	bc = Fn7015(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc != 0 {
		u = bc
		goto bt
	}
	N = 848
	goto c
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bu:
	X = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dL + 1
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	bd = 2
	be = b + 64
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		v = X
		aF = bd
		F = Y
		aG = be
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		v = X
		aF = bd
		F = Y
		aG = be
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = X
	aF = bd
	F = Y
	aG = be
	goto H
bv:
	gn = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[168])))
	G = m.Env.X_PyType_Lookup(m, dU, dV)
	a = m.M
	if G == 0 {
		goto bz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gp)+136))
	if dW != 0 {
		goto bA
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		i = G
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
	i = G
ar:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dZ
	gs = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[169])))
	H = m.Env.X_PyType_Lookup(m, d0, d1)
	a = m.M
	if H == dZ {
		goto bB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+136))
	if d3 != 0 {
		goto bC
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d4 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = d4 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = H
	d5 = d2
bE:
	gu = m.G21
	if d5 == gu {
		goto bF
	}
	aj = I
	Z = 0
	ea = -2147483648
	eb = aZ
bG:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ak = Fn7000(m, aj, eb, ea, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if Z == bf {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eg
	if ak == eg {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bg = gv
bH:
	J = *(*int32)(unsafe.Add(a, uint32(bg)))
	if J == 0 {
		goto bI
	}
	gw = m.G5
	if J != gw {
		goto bJ
	}
bI:
	el = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if el != 0 {
		bg = el
		goto bH
	}
	bh = 0
	aK = bh
	K = bh
	L = bh
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
bL:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	if aL == es {
		goto bM
	}
	et = *(*int32)(unsafe.Add(a, uint32(al)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aK
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eu
	if aM == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
L:
	if K == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[176])))
	aN = Fn7043(m, i, gB, 0)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	if aN != 0 {
		goto bN
	}
	c = 848
	goto a
bA:
	dY = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, G, p, dU)
	a = m.M
	if dY != 0 {
		i = dY
		goto ar
	}
	c = 848
	goto a
bz:
	gq = m.G4
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetObject(m, gr, dV)
	a = m.M
	c = 848
	goto a
bO:
	Fn6965(m, bj)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn6965(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	Fn6965(m, bl)
	a = m.M
	Fn7245(m, al, K, aK, L)
	a = m.M
	bq = m.Env.PyList_New(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	if bq != 0 {
		n = bq
		goto b
	}
	c = 850
	goto a
K:
	bo = 848
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		c = bo
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		c = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = bo
	goto a
bB:
	gI = m.G4
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetObject(m, gJ, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto K
bC:
	aH = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, H, p, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	if aH == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	I = aH
	d5 = gt
	goto bE
bF:
	aI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6 + 1
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	aj = aJ
	Z = aI
	ea = 1
	eb = b + 64
	goto bG
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = em + 1
bR:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	en = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = en + 1
bS:
	gx = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aK = J
	K = bi
	L = gx
	goto bK
bN:
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eL {
		n = aL
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM
	if eM != 0 {
		n = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n = aL
	goto b
bM:
	eD = m.G1
	Fn7008(m, eD+43616, 849, eD+4278)
	a = m.M
	Fn7209(m, al, b+80, b+92, b+84)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if aa == 0 {
		goto O
	}
	q = Fn7043(m, i, aa, 0)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	if q == eI {
		goto O
	}
	gC = m.G12
	if q == gC {
		goto aA
	}
	gD = m.G11
	if q == gD {
		goto aA
	}
	gE = m.G5
	if q != gE {
		goto bT
	}
aA:
	gF = m.G12
	bm = base.B2i32(q == gF)
bU:
	eJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	if bm < 0 {
		goto O
	}
	if bm != 0 {
		goto bO
	}
	gH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7032(m, gH, bj, bk, bl)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
O:
	Fn7245(m, al, K, aK, L)
	a = m.M
	c = 848
	goto a
bT:
	gG = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bm = gG
	goto bU
}
func Fn11164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g9, b, cV, ha, bk, cW, cb, cX, cc, cY, hb, hc, cd, cZ, ce, c0 int32
	var bl, hd, he, hf, hg, hh, c1, cf, cg, c2, hi, c3, c4, ch, ap, aq int32
	var hj, hk, hl, hm, c5, aw, c, ar, k, c6, hn, ho, c7, c8, bm, hp int32
	var c9, ax, e, ci, da, ay, az, t, q, y, u, v, w, hq, hr, db int32
	var hs, cj, dc, ck, dd, de, cl, cm, df, dg, ht, hu, hv, dh, di, dj int32
	var hw, as, hx, cn, hy, dk, hz, co, hA, hB, hC, hD, hE, hF, hG, hH int32
	var aA, hI, dl, dm, hJ, hK, hL, dn, hM, do, r, aB, dp, dq, dr, ds int32
	var hN, hO, cp, cq, dt, du, dv, dw, at, dx, aC, dy, dz, dA, dB, dC int32
	var dD, dE, dF, bn, f, dG, dH, dI, dJ, hP, hQ, o, dK, dL, bo, dM int32
	var hR, hS, dN, dO, dP, bp, dQ, hT, dR, hU, cr, bq, br, bs, dS, d int32
	var bt, aD, x, F, n, i, j, hV, hW, dT, hX, cs, dU, ct, dV, cu int32
	var dW, cv, dX, dY, hY, hZ, h0, dZ, d0, s, cw, d1, d2, d3, d4, h1 int32
	var h2, h, d5, d6, d7, d8, h3, h4, h5, h6, d9, ea, eb, ec, h7, cx int32
	var h8, aE, ed, ee, h9, ia, ib, ef, z, ic, eg, id, eh, ie, ig, A int32
	var ei, ej, ek, ih, ii, cy, cz, el, em, en, eo, ep, aF, au, eq, g int32
	var er, es, et, eu, ev, ew, ex, ij, ik, il, im, ey, ez, eA, eB, in int32
	var cA, io, aG, eC, eD, ip, iq, ir, eE, B, is, eF, it, eG, iu, iv int32
	var C, eH, eI, eJ, iw, ix, cB, cC, eK, eL, eM, eN, aH, av, eO, eP int32
	var iy, iz, bu, eQ, eR, eS, eT, eU, eV, eW, iA, iB, aI, aJ, eX, eY int32
	var cD, cE, eZ, e0, G, K, bv, bw, e1, bx, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, iC, iD, l, fc, fd, aK, fe, iE, iF, ff, fg, by int32
	var fh, iG, fi, cF, fj, fk, aL, iH, iI, iJ, iK, fl, fm, fn, iL, iM int32
	var iN, bz, fo, cG, fp, cH, fq, fr, aM, aN, fs, ft, p, fu, fv, iO int32
	var cI, L, aO, fw, iP, iQ, fx, fy, fz, fA, fB, H, D, fC, fD, fE int32
	var fF, fG, fH, fI, iR, iS, aP, aQ, fJ, fK, cJ, cK, fL, fM, I, N int32
	var bA, bB, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, iT, cL, cM int32
	var fY, fZ, f0, iU, f1, f2, iV, iW, iX, f3, f4, cN, cO, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, cP, cQ, cR, cS, cT, cU, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, gq, O, P, Q, R, S int32
	var J, T, U, V, W, X, Y, gr, gs, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, gt, gu, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var gv, gw, gx, gy, gz, gA, gB, gC, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, gD, a0, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, gO, gP, aj int32
	var ak, E, al, am, an, ao, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var b6, g0, g1, b7, g2, g3, bh, b8, iY, iZ, i0, b9, g4, g5, ca, g6 int32
	var g7, g8, bi, bj int32
	var i1 int64
	_, _, _, _, _ = hf, iK, iN, iX, i0
	g9 = m.G0
	b = g9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ha
	i1 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i1
	if l3 == 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto d
	}
	if bk == 0 {
		goto R
	}
	cW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto S
	case 2:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 38995
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl + 24961
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, bl+94797, b+48)
	a = m.M
e:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto o
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g6 {
		goto o
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g7
	if g7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	g8 = m.G1
	Fn11033(m, g8+38959, 381, g8+2830)
	a = m.M
	bi = b
	bj = 0
f:
	m.G0 = bi + 128
	return bj
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 == 0 {
		goto e
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g4 {
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g5
	if g5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 38995
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8 + 24961
	iY = m.G10
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, b8+94797, b+80)
	a = m.M
	goto d
aV:
	bh = ap + 2
	goto a
aW:
	bh = ap + 3
	goto a
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = 0
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aX
	}
	gD = 398
aY:
	a0 = 0
	gE = a0
	gF = a0
	gG = b
	gH = ar
	gI = k
	gJ = gD
	gK = a0
	gL = a0
	gM = a0
aZ:
	gN = m.G1
	Fn11033(m, gN+38959, gJ, gN+2830)
	a = m.M
	a1 = gE
	a2 = gF
	a3 = gG
	a4 = gH
	a5 = gI
	a6 = gK
	a7 = gL
	a8 = gM
p:
	if a5 == 0 {
		aj = a1
		ak = a2
		E = a3
		al = a4
		am = a6
		an = a7
		ao = a8
		goto q
	}
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	bd = a5
	be = a6
	bf = a7
	bg = a8
T:
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		aj = a9
		ak = ba
		E = bb
		al = bc
		am = be
		an = bf
		ao = bg
		goto q
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gP
	if gP != 0 {
		aj = a9
		ak = ba
		E = bb
		al = bc
		am = be
		an = bf
		ao = bg
		goto q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aj = a9
	ak = ba
	E = bb
	al = bc
	am = be
	an = bf
	ao = bg
q:
	if ao == 0 {
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gQ {
		goto r
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gR
	if gR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gU {
		goto t
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gV
	if gV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if an == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if b6 == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if b7 == 0 {
		bi = E
		bj = al
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g2 {
		bi = E
		bj = al
		goto f
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g3
	if g3 != 0 {
		bi = E
		bj = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bi = E
	bj = al
	goto f
U:
	c1 = (2 - l2) & 3
	if c1 == 0 {
		ch = l2
		goto a0
	}
	cf = l2
	cg = b + 104 + l2<<2
	c2 = c1
a1:
	hi = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hi == 0 {
		bh = cf
		goto a
	}
	c3 = cf + 1
	c4 = c2 + -1
	if c4 != 0 {
		cf = c3
		cg = cg + 4
		c2 = c4
		goto a1
	}
	ch = c3
a0:
	if uint32(l2+1) < 3 {
		goto g
	}
	ap = ch
	aq = b + 104 + ch<<2
a2:
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if hj == 0 {
		bh = ap
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if hk != 0 {
		goto a3
	}
	bh = ap + 1
	goto a
aS:
	hg = m.G1
	hh = Fn11118(m, l3, cW, b+112, b+104, l2, bk, hg+38995)
	a = m.M
	if hh < 0 {
		goto d
	}
	goto U
R:
	if l2 != 2 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	goto g
S:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = cY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	hb = m.G1
	hc = Fn11118(m, l3, cW, b+112, b+104, l2, bk, hb+38995)
	a = m.M
	if hc < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto U
aT:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cX + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	goto S
a3:
	hl = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if hl == 0 {
		goto aV
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if hm == 0 {
		goto aW
	}
	c5 = ap + 4
	if c5 != 2 {
		ap = c5
		aq = aq + 16
		goto a2
	}
	goto g
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hn = m.G30
	if c6 == hn {
		goto a8
	}
	ho = m.G31
	if c6 != ho {
		goto a9
	}
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		c8 = 0
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c7 + 1
	c8 = 0
ba:
	e = aw
	ci = c8
	da = 0
bb:
	ay = b + 116
	az = 0
	t = az
	q = az
	y = da
	u = az
	v = az
	w = az
x:
	if ci != 0 {
		goto bc
	}
	hq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hr = m.G30
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hq != hr {
		goto bd
	}
	if db <= y {
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(hs+y<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if dc < 1073741824 {
		de = dc
		cl = cj
		goto V
	}
	cm = cj
W:
	bn = y + 1
	f = cm
be:
	if q == 0 {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dI + 1
bf:
	dJ = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	o = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto X
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bo = 0
	if o != 0 {
		goto bg
	}
	dQ = 0
bh:
	cP = 0
	cQ = t
	cR = dQ
	cS = u
	cT = v
	cU = w
Y:
	gg = 0
	O = cP
	P = cQ
	Q = f
	R = cR
	S = gg
	J = e
	T = 400
	U = cS
	V = cT
	W = cU
	X = gg
	Y = bo
b:
	gr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gr {
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if R == 0 {
		Z = O
		aa = P
		ab = Q
		ac = S
		ad = T
		ae = U
		af = V
		ag = W
		ah = X
		ai = Y
		goto z
	}
	bV = O
	bW = P
	bX = Q
	bY = R
	bZ = S
	b0 = T
	b1 = U
	b2 = V
	b3 = W
	b4 = X
	b5 = Y
bi:
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gt {
		Z = bV
		aa = bW
		ab = bX
		ac = bZ
		ad = b0
		ae = b1
		af = b2
		ag = b3
		ah = b4
		ai = b5
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gu
	if gu != 0 {
		Z = bV
		aa = bW
		ab = bX
		ac = bZ
		ad = b0
		ae = b1
		af = b2
		ag = b3
		ah = b4
		ai = b5
		goto z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	Z = bV
	aa = bW
	ab = bX
	ac = bZ
	ad = b0
	ae = b1
	af = b2
	ag = b3
	ah = b4
	ai = b5
z:
	if Z == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ah == 0 {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gB {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	if gC != 0 {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aR = aa
	aS = b
	aT = ab
	aU = ar
	aV = k
	aW = ad
	aX = ae
	aY = af
	aZ = ag
i:
	gE = aX
	gF = aR
	gG = aS
	gH = aU
	gI = aV
	gJ = aW
	gK = aY
	gL = aZ
	gM = aT
	goto aZ
j:
	gq = 0
	O = bL
	P = bM
	Q = bN
	R = bO
	S = gq
	J = bP
	T = bQ
	U = bR
	V = bS
	W = bT
	X = gq
	Y = bU
	goto b
k:
	bL = bC
	bM = bD
	bN = bE
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = 0
	goto j
aa:
	gp = 0
	bC = gp
	bD = gh
	bE = gi
	bF = gp
	bG = gj
	bH = gk
	bI = gl
	bJ = gm
	bK = gn
	goto k
a9:
	bm = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if bm == 0 {
		gD = 399
		goto aY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hp)+112))
	if c9 != 0 {
		e = bm
		ci = c9
		da = -1
		goto bb
	}
	ax = 0
	gh = ax
	gi = ax
	gj = bm
	gk = 399
	gl = ax
	gm = ax
	gn = ax
	goto aa
ab:
	bL = d
	bM = h
	bN = f
	bO = 0
	bP = e
	bQ = 406
	bR = n
	bS = i
	bT = j
	bU = bo
	goto j
ac:
	gf = 0
	O = d
	P = h
	Q = f
	R = gf
	S = gb
	J = e
	T = gc
	U = gd
	V = i
	W = j
	X = gf
	Y = ge
	goto b
ad:
	ga = 0
	O = d
	P = h
	Q = f
	R = f7
	S = ev
	J = e
	T = f8
	U = f9
	V = i
	W = j
	X = ga
	Y = ga
	goto b
ae:
	f7 = 0
	f8 = f5
	f9 = f6
	goto ad
D:
	bC = d
	bD = h
	bE = f
	bF = cN
	bG = e
	bH = cO
	bI = g
	bJ = i
	bK = j
	goto k
af:
	f5 = f4
	f6 = g
	goto ae
ag:
	f4 = 408
	goto af
ah:
	bL = d
	bM = h
	bN = f
	bO = l
	bP = e
	bQ = aK
	bR = g
	bS = i
	bT = j
	bU = fl
	goto j
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		goto aj
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	iU = Fn11148(m)
	a = m.M
	if iU != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fY
	f1 = m.G1
	if L != 0 {
		goto bk
	}
	f2 = 24961
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1 + f2
	iV = m.G24
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, f1+48057, b+32)
	a = m.M
bj:
	f3 = 0
	O = d
	P = h
	Q = f
	R = 0
	S = f3
	J = e
	T = aK
	U = g
	V = i
	W = j
	X = L
	Y = f3
	goto b
E:
	bC = d
	bD = h
	bE = f
	bF = cL
	bG = e
	bH = cM
	bI = g
	bJ = D
	bK = H
	goto k
F:
	a9 = g
	ba = h
	bb = b
	bc = fO
	bd = k
	be = D
	bf = H
	bg = f
	goto T
bm:
	cL = fX
	cM = 417
	goto E
h:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
bn:
	hw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[182])))
	if as == 0 {
		goto al
	}
	hx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[183])))
	if cn == 4 {
		goto bo
	}
	switch cn + -128 {
	case 0:
		goto bp
	case 1:
		goto al
	case 2:
		goto bq
	default:
	}
	switch cn + -1 {
	case 0:
		goto br
	default:
	case 2:
		goto bs
	}
al:
	hH = m.G0
	aA = hH - 16
	m.G0 = aA
	hI = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[184])))
	if dl != 0 {
		dn = dl
		goto bt
	}
	dm = 0
	hJ = Fn11166(m)
	a = m.M
	if hJ < dm {
		do = dm
		goto bu
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[184])))
	dn = hL
bt:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	hM = Fn11022(m, dn, aA+12, -2147483647)
	a = m.M
	do = hM
bu:
	m.G0 = aA + 16
	r = do
c:
	if r != 0 {
		goto bv
	}
	dp = 0
bw:
	dq = 0
	bV = dq
	bW = t
	bX = q
	bY = c
	bZ = 0
	b0 = 418
	b1 = u
	b2 = v
	b3 = w
	b4 = dp
	b5 = dq
	goto bi
bc:
	df = m.T0[ci].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if df != 0 {
		bn = y
		f = df
		goto be
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto h
	}
	ht = m.G25
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = Fn11057(m, dg, hu)
	a = m.M
	if hv != 0 {
		goto bx
	}
	gh = t
	gi = q
	gj = e
	gk = 399
	gl = u
	gm = v
	gn = w
	goto aa
V:
	*(*int32)(unsafe.Add(a, uint32(cl))) = de + 1
	cm = cl
	goto W
bd:
	if db <= y {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dd {
		cm = ck
		goto W
	}
	de = dd
	cl = ck
	goto V
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
br:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[185])))
	hG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, hF)
	a = m.M
	r = hG
	goto c
bs:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[185])))
	hD = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, k, hC, 0)
	a = m.M
	r = hD
	goto c
bq:
	co = 0
	hA = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, co, co, co)
	a = m.M
	r = hA
	goto c
bp:
	dk = 0
	hz = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, k, dk, dk)
	a = m.M
	r = hz
	goto c
bo:
	hy = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	r = hy
	goto c
by:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hO = m.G21
	if hN == hO {
		goto bz
	}
	at = 0
	dx = -2147483647
	aC = c
	dy = ay
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	dz = Fn11022(m, aC, dy, dx)
	a = m.M
	if at == 0 {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
an:
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ao:
	if dz == 0 {
		goto bB
	}
	a9 = u
	ba = t
	bb = b
	bc = dz
	bd = k
	be = v
	bf = w
	bg = q
	goto T
bv:
	aB = m.Env.PySequence_List(m, r)
	a = m.M
	if aB != 0 {
		goto by
	}
	dp = r
	goto bw
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dt {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dt + 1
bC:
	du = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = du + 1
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	at = cq
	dx = 2
	aC = cp
	dy = b + 112
	goto bA
bB:
	aR = t
	aS = b
	aT = q
	aU = ar
	aV = k
	aW = 418
	aX = u
	aY = v
	aZ = w
	goto i
l:
	x = t
	F = bt
	n = u
	i = v
	j = w
aq:
	if aD != 0 {
		goto bE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = m.G30
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hV != hW {
		goto bF
	}
	if dT <= F {
		goto m
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(hX+F<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if dU < 1073741824 {
		cu = cs
		dW = dU
		goto ar
	}
	cv = cs
as:
	s = cv
	cw = F + 1
bG:
	if x == 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d3 + 1
bH:
	d4 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	h = m.Env.PyObject_VectorcallMethod(m, h2, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if h != 0 {
		goto bI
	}
	bL = d
	bM = s
	bN = f
	bO = 0
	bP = e
	bQ = 402
	bR = n
	bS = i
	bT = j
	bU = bo
	goto j
au:
	if 1073741823 < cr {
		d = bq
		bt = br
		aD = bs
		goto l
	}
	dS = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		d = bq
		bt = br
		aD = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = bq
	bt = br
	aD = bs
	goto l
bJ:
	hT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dR != 0 {
		goto bK
	}
	cP = bp
	cQ = t
	cR = o
	cS = u
	cT = v
	cU = w
	goto Y
bg:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hR = m.G30
	if dM == hR {
		goto bL
	}
	hS = m.G31
	if dM != hS {
		goto bM
	}
bL:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if dN <= 1073741823 {
		goto bN
	}
	d = o
	bt = 0
	aD = 0
	goto l
bM:
	bp = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if bp != 0 {
		goto bJ
	}
	dQ = o
	goto bh
bN:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	dP = 0
	cr = dO
	bq = o
	br = dP
	bs = dP
	goto au
bK:
	hU = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = hU
	bq = bp
	br = -1
	bs = dR
	goto au
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		t = x
		q = f
		y = bn
		u = n
		v = i
		w = j
		goto x
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		t = x
		q = f
		y = bn
		u = n
		v = i
		w = j
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = x
	q = f
	y = bn
	u = n
	v = i
	w = j
	goto x
bE:
	dX = m.T0[aD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dX != 0 {
		s = dX
		cw = F
		goto bG
	}
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto m
	}
	hY = m.G25
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn11057(m, dY, hZ)
	a = m.M
	if h0 != 0 {
		goto bO
	}
	cP = d
	cQ = x
	cR = 0
	cS = n
	cT = i
	cU = j
	goto Y
ar:
	*(*int32)(unsafe.Add(a, uint32(cu))) = dW + 1
	cv = cu
	goto as
bF:
	if dT <= F {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dV {
		cv = ct
		goto as
	}
	cu = ct
	dW = dV
	goto ar
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bI:
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	h3 = m.G12
	if h == h3 {
		goto aw
	}
	h4 = m.G11
	if h == h4 {
		goto aw
	}
	h5 = m.G5
	if h != h5 {
		goto bP
	}
aw:
	h6 = m.G12
	eb = base.B2i32(h == h6)
bQ:
	if eb == 0 {
		x = h
		F = cw
		goto aq
	}
	ec = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[188])))
	cx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[189])))
	h8 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h7, cx, h8)
	a = m.M
	if aE == 0 {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		z = aE
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed + 1
	z = aE
ax:
	ic = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[190])))
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if eh == 0 {
		goto bS
	}
	ie = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, z, eg)
	a = m.M
	A = ie
bT:
	ei = 406
	if A != 0 {
		goto bU
	}
	gb = z
	gc = ei
	gd = n
	ge = bo
	goto ac
bP:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto bQ
	}
	bC = d
	bD = h
	bE = f
	bF = d9
	bG = e
	bH = 404
	bI = n
	bJ = i
	bK = j
	goto k
bR:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bV
	}
	h9 = m.G15
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ee, ia)
	a = m.M
	if ib == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ef = Fn11036(m, cx)
	a = m.M
	if ef == 0 {
		goto ab
	}
	z = ef
	goto ax
bS:
	ig = m.Env.PyObject_GetAttr(m, z, eg)
	a = m.M
	A = ig
	goto bT
bU:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G21
	if ih == ii {
		goto bW
	}
	ep = -2147483647
	aF = A
	au = 0
	eq = ay
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	g = Fn11022(m, aF, eq, ep)
	a = m.M
	if au == 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		goto I
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
az:
	ev = 0
	if g != 0 {
		goto bY
	}
	f5 = ei
	f6 = n
	goto ae
bW:
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < el {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = el + 1
bZ:
	em = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < em {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = em + 1
b0:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	ep = 2
	aF = cy
	au = cz
	eq = b + 112
	goto bX
bY:
	if n == 0 {
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ew {
		goto J
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	ij = m.G12
	if g == ij {
		goto aB
	}
	ik = m.G11
	if g == ik {
		goto aB
	}
	il = m.G5
	if g != il {
		goto b1
	}
aB:
	im = m.G12
	eA = base.B2i32(g == im)
b2:
	if eA != 0 {
		goto b3
	}
	eB = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[188])))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[191])))
	io = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, in, cA, io)
	a = m.M
	if aG == 0 {
		goto b4
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eC {
		B = aG
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC + 1
	B = aG
aC:
	is = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[192])))
	it = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eG == 0 {
		goto b5
	}
	iu = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, B, eF)
	a = m.M
	C = iu
b6:
	eH = 408
	if C != 0 {
		goto b7
	}
	gb = ev
	gc = eH
	gd = g
	ge = B
	goto ac
b1:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ey <= ez {
		eA = ez
		goto b2
	}
	cN = ey
	cO = 407
	goto D
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fa + 1
b8:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	l = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	aK = 413
	if l == 0 {
		f4 = aK
		goto af
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iE = m.G31
	if fe == iE {
		goto b9
	}
	iF = m.G30
	if fe != iF {
		goto ca
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ff != 2 {
		aL = ff
		goto aE
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fh {
		fi = fg
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fh + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fi = iG
cb:
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fj <= 1073741823 {
		cH = cF
		fq = fj
		fr = by
		goto aF
	}
	aM = cF
	aN = by
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		H = aM
		D = aN
		goto n
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft == 0 {
		fz = l
		fA = aM
		fB = aN
		goto aH
	}
	H = aM
	D = aN
n:
	if i == 0 {
		goto K
	}
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto K
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fE {
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fF
	if fF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	fG = 0
	fH = m.Env.PyDict_Contains(m, k, D)
	a = m.M
	if fG <= fH {
		goto cc
	}
	cL = fG
	cM = 415
	goto E
b4:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cd
	}
	ip = m.G15
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, eD, iq)
	a = m.M
	if ir == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	eE = Fn11036(m, cA)
	a = m.M
	if eE == 0 {
		goto ag
	}
	B = eE
	goto aC
b5:
	iv = m.Env.PyObject_GetAttr(m, B, eF)
	a = m.M
	C = iv
	goto b6
b7:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ix = m.G21
	if iw == ix {
		goto ce
	}
	aH = C
	av = 0
	eO = -2147483646
	eP = ay
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iz
	bu = Fn11022(m, aH, eP, eO)
	a = m.M
	if av == 0 {
		goto M
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	if bu != 0 {
		goto cg
	}
	cN = 0
	cO = eH
	goto D
ce:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eK {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eK + 1
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	aH = cB
	av = cC
	eO = 3
	eP = b + 112
	goto cf
cg:
	eU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eU {
		goto aL
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eV
	if eV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aL:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cj:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iB = m.G21
	if iA == iB {
		goto ck
	}
	G = 0
	K = c
	bv = -2147483648
	bw = ay
N:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	bx = Fn11022(m, K, bw, bv)
	a = m.M
	if G == e1 {
		goto O
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto O
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	if bx != 0 {
		goto cl
	}
	cN = 0
	cO = 412
	goto D
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cm:
	eY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eY {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY + 1
cn:
	cD = 1
	cE = b + 112
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		G = aJ
		K = aI
		bv = cD
		bw = cE
		goto N
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		G = aJ
		K = aI
		bv = cD
		bw = cE
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = aJ
	K = aI
	bv = cD
	bw = cE
	goto N
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto aN
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(e8 <= 1073741823) {
		a1 = g
		a2 = h
		a3 = b
		a4 = bx
		a5 = k
		a6 = i
		a7 = j
		a8 = f
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		a1 = g
		a2 = h
		a3 = b
		a4 = bx
		a5 = k
		a6 = i
		a7 = j
		a8 = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a1 = g
	a2 = h
	a3 = b
	a4 = bx
	a5 = k
	a6 = i
	a7 = j
	a8 = f
	goto p
aH:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	H = fA
	D = fB
	goto n
co:
	fu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aO:
	iO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	L = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if L != 0 {
		goto cp
	}
	fY = 0
	goto ai
aP:
	f7 = l
	f8 = aK
	f9 = g
	goto ad
ca:
	p = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if p != 0 {
		goto co
	}
	goto aP
aF:
	*(*int32)(unsafe.Add(a, uint32(cH))) = fq + 1
	aM = cH
	aN = fr
	goto aG
cq:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fo {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fo + 1
cr:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= fp {
		aM = cG
		aN = bz
		goto aG
	}
	cH = cG
	fq = fp
	fr = bz
	goto aF
aE:
	if aL < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iH = m.G1
	iI = m.G24
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+94881, b)
	a = m.M
	goto aP
b9:
	fk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fk == 2 {
		goto cq
	}
	aL = fk
	goto aE
cs:
	fl = 0
	if aL < fl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	fm = m.G1
	if aL == 1 {
		goto ct
	}
	fn = 24961
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm + fn
	iL = m.G24
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, fm+48057, b+16)
	a = m.M
	goto ah
ct:
	fn = 95378
	goto cu
cp:
	aO = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aO == 0 {
		fY = 1
		goto ai
	}
	fw = 0
	iP = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iQ = Fn11147(m, iP)
	a = m.M
	if !(fw <= iQ) {
		O = d
		P = h
		Q = f
		R = fw
		S = aO
		J = e
		T = aK
		U = g
		V = i
		W = j
		X = L
		Y = p
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		H = aO
		D = L
		goto n
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		H = aO
		D = L
		goto n
	}
	fz = p
	fA = aO
	fB = L
	goto aH
cc:
	if fH != 1 {
		goto cv
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fI + 1
cw:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iS = m.G21
	if iR == iS {
		goto cx
	}
	I = 0
	N = c
	bA = -2147483648
	bB = ay
P:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	fO = Fn11022(m, N, bB, bA)
	a = m.M
	if I == fN {
		goto Q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fP {
		goto Q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fQ
	if fQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	fR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	if fO != 0 {
		goto cy
	}
	cL = 0
	cM = 416
	goto E
cv:
	fX = 0
	iT = m.Env.PyDict_SetItem(m, k, D, H)
	a = m.M
	if fX <= iT {
		x = h
		F = cw
		n = g
		i = D
		j = H
		goto aq
	}
	goto bm
cx:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ + 1
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cA:
	cJ = 1
	cK = b + 112
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		I = aQ
		N = aP
		bA = cJ
		bB = cK
		goto P
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		I = aQ
		N = aP
		bA = cJ
		bB = cK
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aQ
	N = aP
	bA = cJ
	bB = cK
	goto P
cy:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto aR
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto F
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto F
bk:
	f2 = 95378
	goto bl
}
