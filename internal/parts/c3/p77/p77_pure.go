//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p76"
	"unsafe"
)

func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eU, b, bO, eV, as, bP, a1, bQ, a2, bR, a3, eW, eX, a4, bS, a5 int32
	var bT, at, eY, eZ, e0, a6, e1, e2, bU, a7, a8, bV, e3, bW, bX, a9 int32
	var O, P, e4, e5, e6, e7, bY, f, i, bZ, e8, b0, e9, b1, fa, fb int32
	var s, fc, b2, fd, b3, fe, ff, l, b4, b5, b6, fg, fh, fi, fj, b7 int32
	var b8, b9, ca, cb, W, fk, fl, w, fm, fn, ba, bb, cc, cd, ce, cf int32
	var cg, ch, X, bc, fo, fp, Y, ci, cj, bd, ck, cl, fq, cm, fr, cn int32
	var fs, ft, n, be, fu, fv, fw, fx, co, cp, cq, cr, cs, ct, Z, cu int32
	var fy, bf, fz, aa, cv, cw, fA, fB, fC, cx, y, cy, fD, cz, cA, cB int32
	var cC, cD, cE, cF, cG, fE, fF, cH, cI, cJ, j, cK, cL, cM, fG, fH int32
	var c, cN, cO, cP, fI, bg, fJ, ab, cQ, cR, fK, fL, fM, cS, t, fN int32
	var fO, bh, bi, cT, cU, cV, cW, Q, ac, cX, cY, cZ, d, c0, c1, c2 int32
	var c3, c4, fP, fQ, c5, c6, au, c7, fR, bj, av, c8, fS, c9, bk, da int32
	var db, ad, fT, fU, fV, fW, dc, dd, de, fX, fY, fZ, aw, df, ax, dg int32
	var bl, dh, di, bm, dj, dk, ae, af, ag, dl, dm, k, dn, do, f0, f1 int32
	var ay, z, dp, f2, R, f3, ah, f4, f5, dq, dr, ds, dt, du, dv, g int32
	var e, h, f6, f7, f8, f9, dw, dx, bn, dy, ga, bo, gb, ai, dz, dA int32
	var gc, gd, ge, dB, u, gf, gg, bp, bq, dC, dD, dE, dF, aj, S, dG int32
	var dH, gh, gi, dI, az, dJ, dK, dL, dM, dN, dO, dP, gj, br, gk, ak int32
	var dQ, dR, gl, gm, gn, dS, v, gp, gq, bs, bt, dT, dU, dV, dW, al int32
	var T, dX, dY, gr, gs, dZ, aA, d0, d1, d2, d3, d4, d5, d6, d7, gt int32
	var gu, aB, d8, d9, ea, eb, ec, ed, bu, aC, bv, ee, ef, gv, gw, gx int32
	var gy, gz, eg, am, an, bw, bx, by, bz, bA, bB, eh, ei, A, B, C int32
	var D, ej, ek, bC, o, p, q, r, el, bD, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, em, en, E, F, G, H, I, eo, ep, eq int32
	var er, es, et, eu, ev, J, K, U, ew, ao, ex, ey, ez, bE, eA, gA int32
	var bF, bG, bH, bI, bJ, bK, bL, eB, aP, aQ, aR, aS, aT, eC, eD, L int32
	var N, aU, aV, eE, eF, eG, eH, x, bM, bN, eI, V, ap, eJ, eK, aW int32
	var eL, eM, aX, eN, eO, aq, aY, gB, gC, gD, aZ, eP, eQ, a0, eR, eS int32
	var eT, ar int32
	var gE int64
	_, _, _, _, _ = e0, fW, fZ, gz, gD
	eU = m.G0
	b = eU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bO = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	gE = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gE
	if l3 == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto w
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto x
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 41826
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 21920
	eY = m.G12
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, at+104287, b+48)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eR {
		goto k
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eS
	if eS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
k:
	eT = m.G1
	Fn269(m, eT+41799, 594, eT+2151)
	a = m.M
	ar = 0
h:
	m.G0 = b + 128
	return ar
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY + 41826
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY + 21920
	gB = m.G12
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, aY+104287, b+80)
	a = m.M
	goto f
at:
	aq = O + 2
	goto c
au:
	aq = O + 3
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
av:
	e8 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[2])))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b1 == 0 {
		goto aw
	}
	fa = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, b0)
	a = m.M
	s = fa
ax:
	if s != 0 {
		goto ay
	}
	bM = 596
	bN = i
y:
	eI = m.G1
	Fn269(m, eI+41799, bM, eI+2151)
	a = m.M
	V = 0
	ap = bN
z:
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eL {
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eM
	if eM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		ar = V
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eN {
		ar = V
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO
	if eO != 0 {
		ar = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ar = V
	goto h
B:
	bU = (2 - l2) & 3
	if bU == 0 {
		a9 = l2
		goto az
	}
	a7 = l2
	a8 = b + 104 + l2<<2
	bV = bU
aA:
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e3 == 0 {
		aq = a7
		goto c
	}
	bW = a7 + 1
	bX = bV + -1
	if bX != 0 {
		a7 = bW
		a8 = a8 + 4
		bV = bX
		goto aA
	}
	a9 = bW
az:
	if uint32(l2+1) < 3 {
		goto i
	}
	O = a9
	P = b + 104 + a9<<2
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if e4 == 0 {
		aq = O
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if e5 != 0 {
		goto aC
	}
	aq = O + 1
	goto c
aq:
	a6 = 0
	e1 = m.G1
	e2 = Fn401(m, l3, bP, b+112, a6, b+104, l2, as, e1+41826, a6)
	a = m.M
	if e2 < a6 {
		goto f
	}
	goto B
w:
	if l2 != 2 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	goto i
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = 0
	eW = m.G1
	eX = Fn401(m, l3, bP, b+112, a3, b+104, l2, as, eW+41826, a3)
	a = m.M
	if eX < a3 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto B
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	goto x
aC:
	e6 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if e6 == 0 {
		goto at
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if e7 == 0 {
		goto au
	}
	bY = O + 4
	if bY != 2 {
		O = bY
		P = P + 16
		goto aB
	}
	goto i
aw:
	fb = m.Env.PyObject_GetAttr(m, f, b0)
	a = m.M
	s = fb
	goto ax
ay:
	fc = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[3])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if b3 == 0 {
		goto aH
	}
	fe = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, s, b2)
	a = m.M
	l = fe
aI:
	if l != 0 {
		goto aJ
	}
	b4 = 0
	cz = s
	cA = b4
	cB = b4
	cC = 596
aK:
	cD = 0
	an = cz
	bw = cD
	bx = cA
	by = cB
	bz = cD
	bA = i
	bB = cC
C:
	eh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eh {
		goto D
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ei
	if ei != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	aD = bw
	aE = bx
	aF = bz
	aG = by
	aH = bA
	aI = bB
E:
	if aE == 0 {
		E = aD
		F = aF
		G = aG
		H = aH
		I = aI
		goto m
	}
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	aO = aI
aL:
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		E = aJ
		F = aL
		G = aM
		H = aN
		I = aO
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = en
	if en != 0 {
		E = aJ
		F = aL
		G = aM
		H = aN
		I = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	E = aJ
	F = aL
	G = aM
	H = aN
	I = aO
m:
	if E == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if F == 0 {
		J = G
		K = H
		U = I
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		J = G
		K = H
		U = I
		goto d
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		J = G
		K = H
		U = I
		goto d
	}
	es = F
	et = G
	eu = H
	ev = I
aM:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	J = et
	K = eu
	U = ev
d:
	ew = m.G1
	Fn269(m, ew+41799, U, ew+2151)
	a = m.M
	ao = 0
	if J == ao {
		V = ao
		ap = K
		goto z
	}
	ex = ao
	ey = ao
	ez = ao
	bE = J
	eA = K
aN:
	gA = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = ex
	bG = ey
	bH = ez
	bI = gA
	bJ = bE
	bK = 0
	bL = eA
aO:
	if 1073741823 < bI {
		goto F
	}
	eB = bI + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eB
	if eB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if bF == 0 {
		L = bG
		N = bH
		aU = bK
		aV = bL
		goto o
	}
	aP = bF
	aQ = bG
	aR = bH
	aS = bK
	aT = bL
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		L = aQ
		N = aR
		aU = aS
		aV = aT
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		L = aQ
		N = aR
		aU = aS
		aV = aT
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	L = aQ
	N = aR
	aU = aS
	aV = aT
o:
	if N == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto p
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if L == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	V = aU
	ap = aV
	goto z
aH:
	ff = m.Env.PyObject_GetAttr(m, s, b2)
	a = m.M
	l = ff
	goto aI
b:
	bM = x
	bN = i
	goto y
G:
	bD = 0
	aJ = bD
	aK = Z
	aL = bD
	aM = bD
	aN = i
	aO = 598
	goto aL
a:
	el = m.G1
	Fn269(m, el+41799, r, el+2151)
	a = m.M
	ex = o
	ey = p
	ez = q
	bE = c
	eA = j
	goto aN
r:
	bC = 0
	o = bC
	p = bC
	q = bC
	r = 600
	goto a
e:
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		J = B
		K = C
		U = D
		goto d
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		J = B
		K = C
		U = D
		goto d
	}
	es = A
	et = B
	eu = C
	ev = D
	goto aM
H:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[4])))
	c = m.Env.PyObject_VectorcallMethod(m, fH, b+112, int32(-2147483646), int32(0))
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if c != 0 {
		goto aR
	}
	bM = 599
	bN = j
	goto y
aS:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cG + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cH = m.Env.PyObject_VectorcallMethod(m, fF, b+112, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto K
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if cH == 0 {
		x = be
		goto b
	}
	j = cH
	goto H
aU:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	j = Z
	goto H
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	fg = m.G9
	if l == fg {
		goto N
	}
	fh = m.G10
	if l == fh {
		goto N
	}
	fi = m.G5
	if l != fi {
		goto aV
	}
N:
	fj = m.G9
	b9 = base.B2i32(l == fj)
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if b9 != 0 {
		goto aX
	}
	W = 597
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[6])))
	w = Fn254(m, fl)
	a = m.M
	if w == 0 {
		x = W
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G21
	if fm == fn {
		goto aY
	}
	cg = b + 116
	ch = -2147483647
	X = w
	bc = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fp
	Y = Fn255(m, X, cg, ch, 0)
	a = m.M
	Fn235(m, bc)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	if Y == 0 {
		x = W
		goto b
	}
	bd = 0
	Fn304(m, Y, bd, bd, bd)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		x = W
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		x = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	x = W
	goto b
aV:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b7 <= b8 {
		b9 = b8
		goto aW
	}
	A = l
	B = b7
	C = i
	D = 596
	goto e
aX:
	fq = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[8])))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cn == 0 {
		goto a0
	}
	fs = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, f, cm)
	a = m.M
	n = fs
a1:
	be = 598
	if n == 0 {
		x = be
		goto b
	}
	fu = m.G9
	if n == fu {
		goto Q
	}
	fv = m.G10
	if n == fv {
		goto Q
	}
	fw = m.G5
	if n != fw {
		goto a2
	}
Q:
	fx = m.G9
	cr = base.B2i32(n == fx)
a3:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if cr == 0 {
		goto aS
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		x = be
		goto b
	}
	cu = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[9])))
	bf = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[10])))
	fz = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fy, bf, fz)
	a = m.M
	if aa == 0 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		y = aa
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv + 1
	y = aa
S:
	cy = 0
	fD = m.Env.PyDict_SetItem(m, Z, y, i)
	a = m.M
	if cy <= fD {
		goto aU
	}
	cz = y
	cA = Z
	cB = cy
	cC = 598
	goto aK
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cd + 1
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cg = b + 112
	ch = 2
	X = ba
	bc = bb
	goto aZ
a0:
	ft = m.Env.PyObject_GetAttr(m, f, cm)
	a = m.M
	n = ft
	goto a1
a2:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if co <= cp {
		cr = cp
		goto a3
	}
	cq = 0
	aD = cq
	aE = n
	aF = co
	aG = cq
	aH = i
	aI = 598
	goto E
a4:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto a7
	}
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cw, fB)
	a = m.M
	if fC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cx = Fn272(m, bf)
	a = m.M
	if cx == 0 {
		goto G
	}
	y = cx
	goto S
aR:
	cP = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[9])))
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[11])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bg, fJ)
	a = m.M
	if ab == 0 {
		goto a8
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		t = ab
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
	t = ab
U:
	fN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fO = m.G21
	if fN == fO {
		goto a9
	}
	Q = 0
	ac = t
	cX = b + 116
	cY = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	cZ = 0
	d = Fn255(m, ac, cX, cY, cZ)
	a = m.M
	if Q == cZ {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	if d == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = m.G31
	if c4 == fP {
		goto bb
	}
	fQ = m.G32
	if c4 != fQ {
		goto bc
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c5 != 3 {
		ad = c5
		goto W
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		bj = c6
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c7 + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = fR
bd:
	av = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c8 {
		c9 = bj
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c8 + 1
	fS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = fS
be:
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	if da <= 1073741823 {
		di = au
		bm = bk
		dj = av
		dk = da
		goto X
	}
	ae = au
	af = bk
	ag = av
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		g = ae
		e = af
		h = ag
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm == 0 {
		ds = ae
		dt = af
		du = ag
		dv = d
		goto Z
	}
	g = ae
	e = af
	h = ag
j:
	f6 = m.G9
	if e == f6 {
		goto aa
	}
	f7 = m.G10
	if e == f7 {
		goto aa
	}
	f8 = m.G5
	if e != f8 {
		goto bf
	}
aa:
	f9 = m.G9
	dx = base.B2i32(e == f9)
bg:
	if dx == 0 {
		goto bh
	}
	bn = 0
	Fn304(m, e, bn, bn, bn)
	a = m.M
	o = g
	p = e
	q = h
	r = 602
	goto a
a8:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bi
	}
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cR, fL)
	a = m.M
	if fM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cS = Fn272(m, bg)
	a = m.M
	if cS == 0 {
		goto r
	}
	t = cS
	goto U
a9:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cT {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cT + 1
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cU + 1
bk:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	Q = bi
	ac = bh
	cX = b + 112
	cY = 3
	goto ba
t:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto ac
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	gv = Fn424(m)
	a = m.M
	if gv != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	gw = m.G1
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+45284, b+32)
	a = m.M
bl:
	eg = 600
	am = 0
	if z == am {
		aD = am
		aE = aC
		aF = am
		aG = c
		aH = j
		aI = eg
		goto E
	}
	an = z
	bw = am
	bx = aC
	by = c
	bz = am
	bA = j
	bB = eg
	goto C
Z:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	g = ds
	e = dt
	h = du
	goto j
bc:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bm
	}
	A = d
	B = c
	C = j
	D = 600
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(bm))) = dk + 1
	ae = di
	af = bm
	ag = dj
	goto Y
bn:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = df + 1
bo:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg + 1
bp:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= dh {
		ae = aw
		af = bl
		ag = ax
		goto Y
	}
	di = aw
	bm = bl
	dj = ax
	dk = dh
	goto X
W:
	if ad < 4 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fT = m.G1
	fU = m.G22
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+104371, b)
	a = m.M
	A = d
	B = c
	C = j
	D = 600
	goto e
bb:
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db == 3 {
		goto bn
	}
	ad = db
	goto W
bq:
	dc = 600
	if ad < 0 {
		A = d
		B = c
		C = j
		D = dc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	dd = m.G1
	if ad == 1 {
		goto br
	}
	de = 21920
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd + de
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, dd+45284, b+16)
	a = m.M
	A = d
	B = c
	C = j
	D = dc
	goto e
br:
	de = 104833
	goto bs
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	z = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if z == 0 {
		dp = 0
		bu = f0 + 21920
		aC = dp
		bv = dp
		goto t
	}
	f2 = m.G1
	R = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		bu = f2 + 104833
		aC = 0
		bv = 1
		goto t
	}
	f3 = m.G1
	ah = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		bu = f3 + 21920
		aC = R
		bv = 2
		goto t
	}
	f4 = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f5 = Fn425(m, f4, 3)
	a = m.M
	if !(0 <= f5) {
		an = z
		bw = ah
		bx = R
		by = c
		bz = k
		bA = j
		bB = 600
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		g = z
		e = ah
		h = R
		goto j
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		g = z
		e = ah
		h = R
		goto j
	}
	ds = z
	dt = ah
	du = R
	dv = k
	goto Z
bf:
	dw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto bg
	}
	o = g
	p = e
	q = h
	r = 601
	goto a
bh:
	dy = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[9])))
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[12])))
	gb = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bo, gb)
	a = m.M
	if ai == 0 {
		goto bt
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		u = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
	u = ai
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gg = m.G21
	if gf == gg {
		goto bu
	}
	aj = u
	S = 0
	dG = b + 112 | 4
	dH = -2147483645
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gi
	dI = 0
	az = Fn255(m, aj, dG, dH, dI)
	a = m.M
	if S == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dL {
		goto af
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dM
	if dM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	if az != 0 {
		goto bw
	}
	o = g
	p = e
	q = h
	r = 603
	goto a
bt:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto ag
	}
	gc = m.G16
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dA, gd)
	a = m.M
	if ge != 0 {
		goto bx
	}
	o = g
	p = e
	q = h
	r = 603
	goto a
ag:
	dB = Fn272(m, bo)
	a = m.M
	if dB != 0 {
		u = dB
		goto ae
	}
	o = g
	p = e
	q = h
	r = 603
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bu:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dC + 1
by:
	dD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto ah
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dF
	if dF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	aj = bp
	S = bq
	dG = b + 112
	dH = 4
	goto bv
bw:
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto ai
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ai:
	dP = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[9])))
	br = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[12])))
	gk = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gj, br, gk)
	a = m.M
	if ak == 0 {
		goto bA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dQ {
		v = ak
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ + 1
	v = ak
aj:
	gp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gq = m.G21
	if gp == gq {
		goto bB
	}
	al = v
	T = 0
	dX = b + 112 | 4
	dY = -2147483645
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gs
	dZ = 0
	aA = Fn255(m, al, dX, dY, dZ)
	a = m.M
	if T == dZ {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d2 {
		goto ak
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d3
	if d3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	if aA != 0 {
		goto bD
	}
	o = g
	p = e
	q = h
	r = 604
	goto a
bA:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto al
	}
	gl = m.G16
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dR, gm)
	a = m.M
	if gn != 0 {
		goto bE
	}
	o = g
	p = e
	q = h
	r = 604
	goto a
al:
	dS = Fn272(m, br)
	a = m.M
	if dS != 0 {
		v = dS
		goto aj
	}
	o = g
	p = e
	q = h
	r = 604
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bB:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dT + 1
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dU + 1
bG:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	al = bs
	T = bt
	dX = b + 112
	dY = 4
	goto bC
bD:
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		goto an
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d5
	if d5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
bH:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d7
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, gu, b+112, int32(-2147483647), d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if aB == 0 {
		o = g
		p = e
		q = h
		r = 605
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(ec <= 1073741823) {
		aP = g
		aQ = e
		aR = h
		aS = c
		aT = j
		goto aP
	}
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	bF = g
	bG = e
	bH = h
	bI = ed
	bJ = c
	bK = c
	bL = j
	goto aO
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bE, eX, aE, bF, aV, bG, aW, bH, eY, eZ, aX, bI, aY, bJ int32
	var aF, e0, e1, e2, e3, e4, bK, aZ, a0, bL, e5, bM, bN, a1, ag, ah int32
	var e6, e7, e8, e9, bO, bP, d, an, fa, a2, fb, ao, bQ, bR, fc, fd int32
	var fe, bS, F, ff, fg, a3, a4, bT, bU, bV, bW, ai, bX, ap, bY, fh int32
	var z, bZ, b0, b1, b2, b3, fi, fj, b4, b5, aG, b6, fk, b7, b8, b9 int32
	var ca, k, a5, c, G, fl, fm, cb, fn, a6, cc, a7, cd, a8, ce, a9 int32
	var cf, cg, fo, fp, fq, ch, ci, cj, aH, ck, fr, cl, cm, P, fs, ft int32
	var cn, co, cp, cq, Q, cr, fu, aq, fv, fw, fx, fy, fz, e, cs, ct int32
	var cu, fA, ba, fB, ar, cv, as, cw, cx, cy, cz, cA, cB, cC, fC, fD int32
	var fE, cD, f, fF, cE, fG, cF, fH, fI, g, H, R, cG, fJ, bb, fK int32
	var at, cH, cI, fL, fM, fN, cJ, A, fO, fP, cK, cL, au, I, cM, cN int32
	var cO, cP, fQ, fR, fS, fT, i, aI, cQ, cR, cS, cT, fU, cU, fV, cV int32
	var fW, fX, l, bc, fY, cW, fZ, cX, f0, f1, B, aJ, f2, cY, f3, cZ int32
	var f4, f5, C, bd, f6, c0, f7, c1, f8, f9, J, c2, ga, c3, gb, c4 int32
	var gc, gd, L, ge, c5, gf, c6, gg, gh, S, gi, gj, be, bf, c7, c8 int32
	var c9, da, db, aj, T, dc, gk, U, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var D, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aK, dL, dM, dN, dO int32
	var dP, dQ, h, aL, dR, dS, gl, dT, gm, dU, gn, gp, K, bg, dV, dW int32
	var dX, dY, dZ, gq, gr, gs, gt, j, d0, d1, gu, gv, d2, aM, d3, gw int32
	var d4, gx, gy, gz, d5, aN, d6, d7, d8, d9, ea, bh, bi, bj, bk, bl int32
	var av, bm, bn, bo, eb, ec, N, bp, bq, br, bs, bt, bu, bv, aw, bw int32
	var bx, by, bz, bA, ed, ee, n, o, p, q, r, s, t, u, v, w int32
	var x, y, ef, eg, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, ak, al, am, eB, bB, bC, bD, eC, eD, eE, eF, eG, ax int32
	var ay, az, aO, aA, eH, eI, eJ, eK, eL, eM, O, E, aP, eN, eO, aQ int32
	var eP, eQ, aB, aR, gA, gB, gC, aS, eR, eS, aT, eT, eU, eV, aC, aD int32
	var gD, aU int64
	_, _, _ = e2, fs, gC
	eW = m.G0
	b = eW - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bE = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	gD = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto e
	}
	if aE == 0 {
		goto D
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto E
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 70949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 21920
	e0 = m.G12
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aF+104287, b)
	a = m.M
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	eV = m.G1
	Fn868(m, eV+70930, 954, eV+2649)
	a = m.M
	aC = 0
	aD = b
g:
	m.G0 = aD + 112
	return aC
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto f
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 70949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 21920
	gA = m.G12
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, aR+104287, b+32)
	a = m.M
	goto e
av:
	aB = ag + 2
	goto b
aw:
	aB = ag + 3
	goto b
h:
	bP = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fa = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[19])))
	fb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a2, fb)
	a = m.M
	if ao == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bQ {
		F = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bQ + 1
	F = ao
F:
	ff = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = m.G21
	if ff == fg {
		goto ay
	}
	ai = 0
	bX = -2147483647
	ap = F
	bY = b + 68
az:
	fh = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	z = Fn878(m, ap, bY, bX)
	a = m.M
	if ai == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	if z == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fi = m.G32
	if b3 == fi {
		goto aA
	}
	fj = m.G31
	if b3 != fj {
		goto aB
	}
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		b5 = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b4 + 1
	b5 = 0
aC:
	ca = 0
	k = an
	a5 = b5
aD:
	c = 0
	G = ca
n:
	if a5 != 0 {
		goto aE
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fm = m.G32
	cb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl != fm {
		goto aF
	}
	if cb <= G {
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fn+G<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cc < 1073741824 {
		a8 = a6
		ce = cc
		goto H
	}
	a9 = a6
I:
	h = a9
	aL = G + 1
aG:
	if c == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	gl = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[20])))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if dU == 0 {
		goto aH
	}
	gn = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, h, dT)
	a = m.M
	K = gn
aI:
	bg = 961
	dV = 0
	if K != 0 {
		goto aJ
	}
	bh = k
	bi = h
	bj = bg
	bk = dV
J:
	bl = 0
	av = bh
	bm = bi
	bn = bj
	bo = bk
K:
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	N = 0
	bp = N
	bq = N
	br = N
	bs = bl
	bt = bm
	bu = 0
	bv = bn
	aw = bo
	bw = N
	bx = N
	by = N
	bz = N
	bA = N
aK:
	if aw == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if bs == 0 {
		V = bp
		W = bq
		X = br
		Y = bt
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		ad = by
		ae = bz
		af = bA
		goto q
	}
	n = bp
	o = bq
	p = br
	q = bs
	r = bt
	s = bu
	t = bv
	u = bw
	v = bx
	w = by
	x = bz
	y = bA
a:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		V = n
		W = o
		X = p
		Y = r
		Z = s
		aa = t
		ab = u
		ac = v
		ad = w
		ae = x
		af = y
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		V = n
		W = o
		X = p
		Y = r
		Z = s
		aa = t
		ab = u
		ac = v
		ad = w
		ae = x
		af = y
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	V = n
	W = o
	X = p
	Y = r
	Z = s
	aa = t
	ab = u
	ac = v
	ad = w
	ae = x
	af = y
q:
	if ab == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if W == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ep {
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eq
	if eq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		goto w
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if V == 0 {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		ak = Y
		al = Z
		am = aa
		goto c
	}
	ex = V
	ey = Y
	ez = Z
	eA = aa
aL:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	ak = ey
	al = ez
	am = eA
c:
	eB = m.G1
	Fn868(m, eB+70930, am, eB+2649)
	a = m.M
	eD = b
	eE = ak
	eF = z
	eG = al
aM:
	ax = 0
	ay = eD
	az = eE
	aO = eF
	aA = eG
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if az == 0 {
		goto y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eJ {
		goto y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eK
	if eK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	if aA == 0 {
		O = ax
		E = ay
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eL {
		O = ax
		E = ay
		goto j
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eM
	if eM != 0 {
		O = ax
		E = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	O = ax
	E = ay
j:
	aP = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if aP == 0 {
		goto z
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if aQ == 0 {
		aC = O
		aD = E
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eP {
		aC = O
		aD = E
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eQ
	if eQ != 0 {
		aC = O
		aD = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aC = O
	aD = E
	goto g
N:
	bK = (2 - l2) & 3
	if bK == 0 {
		a1 = l2
		goto aO
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bL = bK
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if e5 == 0 {
		aB = aZ
		goto b
	}
	bM = aZ + 1
	bN = bL + -1
	if bN != 0 {
		aZ = bM
		a0 = a0 + 4
		bL = bN
		goto aP
	}
	a1 = bM
aO:
	if uint32(l2+1) < 3 {
		goto h
	}
	ag = a1
	ah = b + 56 + a1<<2
aQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if e6 == 0 {
		aB = ag
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if e7 != 0 {
		goto aR
	}
	aB = ag + 1
	goto b
as:
	e3 = m.G1
	e4 = Fn1009(m, l3, bF, b+64, b+56, l2, aE, e3+70949)
	a = m.M
	if e4 < 0 {
		goto e
	}
	goto N
D:
	if l2 != 2 {
		goto au
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eY = m.G1
	eZ = Fn1009(m, l3, bF, b+64, b+56, l2, aE, eY+70949)
	a = m.M
	if eZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto N
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto E
aR:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if e8 == 0 {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if e9 == 0 {
		goto aw
	}
	bO = ag + 4
	if bO != 2 {
		ag = bO
		ah = ah + 16
		goto aQ
	}
	goto h
A:
	eC = m.G1
	Fn868(m, eC+70930, bB, eC+2649)
	a = m.M
	eD = b
	eE = bC
	eF = z
	eG = bD
	goto aM
m:
	b9 = m.G1
	Fn868(m, b9+70930, 959, b9+2649)
	a = m.M
	O = 0
	E = b
	goto j
ax:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aW
	}
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bR, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bS = Fn871(m, a2)
	a = m.M
	if bS == 0 {
		goto m
	}
	F = bS
	goto F
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	ai = a4
	bX = 2
	ap = a3
	bY = b + 64
	goto az
aB:
	aG = m.Env.PyObject_GetIter(m, an)
	a = m.M
	if aG == 0 {
		b6 = 0
		bB = 960
		bC = b6
		bD = b6
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	if b7 != 0 {
		ca = -1
		k = aG
		a5 = b7
		goto aD
	}
	b8 = 0
	bh = aG
	bi = b8
	bj = 960
	bk = b8
	goto J
i:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto P
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	cj = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[21])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[22])))
	if ck < 1 {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fr != 32 {
		goto Q
	}
	cl = m.G1
	cm = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[22]))) = cm
	P = *(*int32)(unsafe.Add(a, uint32(cl+878404+cm<<2)+2248))
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(P))) = aU
	fs = m.Env.PyObject_Init(m, P, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	Q = P
aZ:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cr + 1
a0:
	fu = m.G2
	aq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23])))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[24])))
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[25])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[26])))
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27])))
	e = Fn1062(m, fv, fu+372, fw, Q, fx, fy, fz)
	a = m.M
	if e == 0 {
		as = Q
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	cu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[28])))
	fB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fA, ba, fB)
	a = m.M
	if ar == 0 {
		goto a1
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		f = ar
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cv + 1
	f = ar
S:
	fF = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[29])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cF == 0 {
		goto a2
	}
	fH = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	g = fH
a3:
	H = 0
	if g != 0 {
		goto a4
	}
	R = 0
	n = H
	o = R
	p = R
	q = f
	r = c
	s = e
	t = 965
	u = R
	v = R
	w = R
	x = R
	y = R
	goto a
aE:
	cf = m.T0[a5].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cf != 0 {
		h = cf
		aL = G
		goto aG
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto i
	}
	fo = m.G23
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = Fn893(m, cg, fp)
	a = m.M
	if fq != 0 {
		goto a5
	}
	bh = k
	bi = c
	bj = 960
	bk = 0
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ce + 1
	a9 = a8
	goto I
aF:
	if cb <= G {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k+16+G<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cd {
		a9 = a7
		goto I
	}
	a8 = a7
	ce = cd
	goto H
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
a1:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto T
	}
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cC, fD)
	a = m.M
	if fE != 0 {
		goto a6
	}
	bB = 964
	bC = c
	bD = e
	goto A
B:
	cw = 962
	cx = m.G1
	Fn868(m, cx+26140, cw, cx+2649)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		ak = c
		al = 0
		am = cw
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	cA = 962
	cB = 0
	if cz != 0 {
		ak = c
		al = cB
		am = cA
		goto c
	}
	ex = as
	ey = c
	ez = cB
	eA = cA
	goto aL
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	cn = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if cn != 0 {
		Q = cn
		goto aZ
	}
	co = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < cp {
		as = co
		goto B
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp + 1
	as = cq
	goto B
T:
	cD = Fn871(m, ba)
	a = m.M
	if cD != 0 {
		f = cD
		goto S
	}
	bB = 964
	bC = c
	bD = e
	goto A
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a2:
	fI = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	g = fI
	goto a3
a4:
	cG = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[18])))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[30])))
	fK = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bb, fK)
	a = m.M
	if at == 0 {
		goto a7
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		A = at
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cH + 1
	A = at
U:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = m.G31
	if fO != fP {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		I = e
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
	I = e
V:
	cM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	if cO == 0 {
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cP == 0 {
		goto W
	}
	fQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, A, I)
	a = m.M
	i = fQ
X:
	if i != 0 {
		goto a9
	}
	aI = 0
	n = H
	o = I
	p = A
	q = f
	r = c
	s = e
	t = 966
	u = g
	v = aI
	w = aI
	x = aI
	y = aI
	goto a
Y:
	dQ = 0
	n = H
	o = dQ
	p = dQ
	q = f
	r = c
	s = e
	t = dL
	u = g
	v = dM
	w = dN
	x = dO
	y = dP
	goto a
Z:
	aK = 0
	dL = 966
	dM = aK
	dN = aK
	dO = aK
	dP = aK
	goto Y
a7:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ba
	}
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cI, fM)
	a = m.M
	if fN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cJ = Fn871(m, bb)
	a = m.M
	if cJ == 0 {
		goto Z
	}
	A = cJ
	goto U
a8:
	cL = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if cL != 0 {
		I = cL
		goto V
	}
	au = 0
	n = H
	o = au
	p = A
	q = f
	r = c
	s = e
	t = 966
	u = g
	v = au
	w = au
	x = au
	y = au
	goto a
W:
	if cN == 0 {
		goto bb
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if fR != 0 {
		fS = Fn872(m, A, I)
		a = m.M
		i = fS
		goto X
	}
bb:
	fT = Fn873(m, A, I)
	a = m.M
	i = fT
	goto X
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	fU = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[31])))
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cV == 0 {
		goto bc
	}
	fW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, d, cU)
	a = m.M
	l = fW
bd:
	if l != 0 {
		goto be
	}
	bc = 0
	dL = 967
	dM = bc
	dN = bc
	dO = bc
	dP = i
	goto Y
bc:
	fX = m.Env.PyObject_GetAttr(m, d, cU)
	a = m.M
	l = fX
	goto bd
be:
	fY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[32])))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cX == 0 {
		goto bf
	}
	f0 = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, cW)
	a = m.M
	B = f0
bg:
	if B != 0 {
		goto bh
	}
	aJ = 0
	n = H
	o = l
	p = aJ
	q = f
	r = c
	s = e
	t = 968
	u = g
	v = aJ
	w = aJ
	x = aJ
	y = i
	goto a
bf:
	f1 = m.Env.PyObject_GetAttr(m, d, cW)
	a = m.M
	B = f1
	goto bg
bh:
	f2 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[33])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cZ == 0 {
		goto bi
	}
	f4 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, d, cY)
	a = m.M
	C = f4
bj:
	if C != 0 {
		goto bk
	}
	bd = 0
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 969
	u = g
	v = bd
	w = bd
	x = bd
	y = i
	goto a
bi:
	f5 = m.Env.PyObject_GetAttr(m, d, cY)
	a = m.M
	C = f5
	goto bj
bk:
	f6 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[34])))
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if c1 == 0 {
		goto bl
	}
	f8 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	J = f8
bm:
	if J != 0 {
		goto bn
	}
	c2 = 0
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 970
	u = g
	v = c2
	w = c2
	x = C
	y = i
	goto a
bl:
	f9 = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	J = f9
	goto bm
bn:
	ga = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[35])))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c4 == 0 {
		goto bo
	}
	gc = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	L = gc
bp:
	if L != 0 {
		goto bq
	}
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 971
	u = g
	v = 0
	w = J
	x = C
	y = i
	goto a
bo:
	gd = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	L = gd
	goto bp
bq:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[36])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto br
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	S = gg
bs:
	if S != 0 {
		goto bt
	}
	n = H
	o = l
	p = B
	q = f
	r = c
	s = e
	t = 972
	u = g
	v = L
	w = J
	x = C
	y = i
	goto a
br:
	gh = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	S = gh
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G21
	if gi == gj {
		goto bu
	}
	db = -2147483648
	aj = f
	T = 0
	dc = b + 64 | 4
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	gk = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[37])))
	if U != 0 {
		goto bw
	}
	dB = S
	dC = l
	dD = B
	dE = aj
	dF = T
	dG = g
	dH = L
	dI = J
	dJ = C
	dK = i
bx:
	bp = dB
	bq = dC
	br = dD
	bs = dE
	bt = c
	bu = e
	bv = 964
	aw = dF
	bw = dG
	bx = dH
	by = dI
	bz = dJ
	bA = dK
	goto aK
bu:
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c7 + 1
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	db = 1
	aj = be
	T = bf
	dc = b + 64
	goto bv
bw:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dd {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dd + 1
bA:
	de = m.Env.PyObject_Vectorcall(m, aj, dc, db, U)
	a = m.M
	if T == 0 {
		goto C
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto af
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	dz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	if de != 0 {
		ax = de
		ay = b
		az = c
		aO = z
		aA = e
		goto aN
	}
	D = 0
	dB = D
	dC = D
	dD = D
	dE = D
	dF = D
	dG = D
	dH = D
	dI = D
	dJ = D
	dK = D
	goto bx
aH:
	gp = m.Env.PyObject_GetAttr(m, h, dT)
	a = m.M
	K = gp
	goto aI
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(dW)+56))
	if dY == 0 {
		goto an
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto an
	}
	gq = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, K)
	a = m.M
	j = gq
ao:
	if j != 0 {
		goto bB
	}
	bl = K
	av = k
	bm = h
	bn = bg
	bo = dV
	goto K
an:
	if dX == 0 {
		goto bC
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	if gr != 0 {
		gs = Fn872(m, z, K)
		a = m.M
		j = gs
		goto ao
	}
bC:
	gt = Fn873(m, z, K)
	a = m.M
	j = gt
	goto ao
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	gu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gv = m.G32
	if gu != gv {
		goto bD
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d2 <= aM {
		goto aq
	}
	if aM <= d2>>1 {
		goto aq
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM + 1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+aM<<2))) = h
d:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d9 {
		c = h
		G = aL
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		c = h
		G = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = h
	G = aL
	goto n
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
ar:
	bl = d6
	av = k
	bm = h
	bn = bg
	bo = j
	goto K
bD:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d5 = 0
	aN = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483646), d5)
	a = m.M
	if aN != 0 {
		goto bF
	}
	d6 = d5
	goto ar
aq:
	d4 = 0
	gx = m.Env.PyList_Append(m, j, h)
	a = m.M
	if gx < d4 {
		d6 = d4
		goto ar
	}
	goto d
	goto d
}
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bJ, es, az, bK, bd, bL, be, bM, et, eu, bf, bN, bg, bO int32
	var aA, ev, ew, ex, ey, ez, bP, bh, bi, bQ, eA, bR, bS, bj, W, X int32
	var eB, eC, eD, eE, bT, E, z, bU, eF, eG, bV, bW, bk, Y, eH, bl int32
	var aB, bX, w, aC, bY, bZ, ak, eI, eJ, eK, eL, b0, eM, b1, b2, b3 int32
	var b4, al, b5, eN, eO, eP, b6, b7, b8, C, bm, b9, eQ, eR, ca, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, bn, am, cb, N, cc, e0, e1, cd, e2 int32
	var ce, aD, F, an, e3, cf, cg, e4, e5, e6, e7, e8, e9, fa, fb, ch int32
	var ci, cj, fc, G, e, c, Z, ao, fd, aa, ck, cl, t, fe, bo, cm int32
	var cn, co, bp, cp, cq, K, aE, f, ab, cr, ff, fg, cs, fh, fi, g int32
	var ct, cu, cv, cw, cx, cy, cz, fj, fk, fl, fm, u, O, fn, fo, cA int32
	var cB, cC, fp, bq, aF, cD, r, cE, cF, cG, fq, fr, fs, cH, cI, cJ int32
	var cK, ft, fu, fv, fw, fx, fy, fz, fA, ap, D, fB, fC, fD, aG, br int32
	var cL, cM, cN, cO, cP, aq, cQ, cR, bs, bt, bu, fE, fF, cS, cT, fG int32
	var fH, P, cU, cV, cW, fI, fJ, cX, bv, cY, cZ, c0, c1, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, ar, fS, bw, aH, c2, d, fT, fU, ac, fV, as int32
	var bx, c3, by, c4, c5, c6, c7, at, c8, c9, bz, bA, bB, fW, fX, bC int32
	var da, H, fY, fZ, f0, f1, f2, bD, db, dc, f3, f4, au, dd, aI, de int32
	var df, f5, f6, dg, bE, f7, dh, di, f8, f9, ga, gb, gc, gd, ge, gf int32
	var dj, dk, gg, I, dl, dm, h, gh, gi, dn, gj, do, dp, dq, gk, dr int32
	var ds, gl, gm, dt, gn, du, dv, gp, gq, dw, dx, gr, dy, gs, dz, gt int32
	var dA, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, x, dB, dC, bF int32
	var A, y, B, dD, gF, gG, gH, dE, dF, dG, gI, gJ, ad, gK, gL, v int32
	var dH, dI, gM, gN, gO, gP, dJ, dK, dL, gQ, gR, L, gS, dM, gT, dN int32
	var gU, gV, ae, dO, dP, av, bG, dQ, dR, dS, dT, af, ag, ah, ai, aj int32
	var bH, aJ, aK, aL, aM, aN, aO, aP, aQ, dU, dV, aR, aS, aT, aU, aV int32
	var aW, aX, aY, k, j, l, n, s, o, p, q, i, aZ, dW, dX, dY int32
	var dZ, d0, bI, a0, a1, a2, a3, a4, a5, a6, a7, d1, d2, Q, J, R int32
	var S, T, U, V, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, a8, ed int32
	var ee, a9, ef, eg, aw, ba, gW, gX, gY, bb, eh, ei, bc, ej, ek, el int32
	var ax, ay int32
	var gZ, g0, g1, g2, em, en, g3, g4, g5, eo, ep int64
	var g6, eq, g7 float64
	_, _, _ = ex, gC, gY
	er = m.G0
	b = er - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bJ = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	gZ = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gZ
	if l3 == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto i
	}
	if az == 0 {
		goto L
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 9152
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 21920
	ev = m.G12
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aA+104287, b+16)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	el = m.G1
	Fn1222(m, el+9116, 1024, el+1806)
	a = m.M
	ax = b
	ay = 0
k:
	m.G0 = ax + 112
	return ay
i:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bb == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eh {
		goto j
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ei
	if ei != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba + 9152
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba + 21920
	gW = m.G12
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ba+104287, b+48)
	a = m.M
	goto i
ar:
	aw = W + 2
	goto e
as:
	aw = W + 3
	goto e
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = Fn1221(m, E, -1, 1)
	a = m.M
	if z != 0 {
		goto at
	}
	bU = 0
	b1 = bU
	b2 = 1029
	b3 = bU
au:
	b4 = 0
	af = b4
	ag = b1
	ah = b2
	ai = b3
	aj = b4
f:
	bH = 0
	k = bH
	j = b
	l = af
	n = ag
	s = ah
	o = ai
	p = bH
	q = aj
	i = bH
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if aZ == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	d0 = m.G1
	Fn1222(m, d0+9116, s, d0+1806)
	a = m.M
	bI = 0
	if n == bI {
		Q = k
		J = j
		R = l
		S = bI
		T = o
		U = p
		V = q
		goto v
	}
	a0 = k
	a1 = j
	a2 = l
	a3 = n
	a4 = bI
	a5 = o
	a6 = p
	a7 = q
av:
	d1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d1 {
		Q = a0
		J = a1
		R = a2
		S = a4
		T = a5
		U = a6
		V = a7
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d2
	if d2 != 0 {
		Q = a0
		J = a1
		R = a2
		S = a4
		T = a5
		U = a6
		V = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	Q = a0
	J = a1
	R = a2
	S = a4
	T = a5
	U = a6
	V = a7
v:
	if T == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto x
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d6
	if d6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d7 {
		goto y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d8
	if d8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eb {
		goto A
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ec
	if ec != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+96))
	if a8 == 0 {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+100))
	if a9 == 0 {
		ax = J
		ay = S
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ef {
		ax = J
		ay = S
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eg
	if eg != 0 {
		ax = J
		ay = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ax = J
	ay = S
	goto k
N:
	bP = (2 - l2) & 3
	if bP == 0 {
		bj = l2
		goto aw
	}
	bh = l2
	bi = b + 96 + l2<<2
	bQ = bP
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if eA == 0 {
		aw = bh
		goto e
	}
	bR = bh + 1
	bS = bQ + -1
	if bS != 0 {
		bh = bR
		bi = bi + 4
		bQ = bS
		goto ax
	}
	bj = bR
aw:
	if uint32(l2+1) < 3 {
		goto l
	}
	W = bj
	X = b + 96 + bj<<2
ay:
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if eB == 0 {
		aw = W
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if eC != 0 {
		goto az
	}
	aw = W + 1
	goto e
ao:
	ey = m.G1
	ez = Fn1434(m, l3, bK, b+80, b+96, l2, az, ey+9152)
	a = m.M
	if ez < 0 {
		goto i
	}
	goto N
L:
	if l2 != 2 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto l
M:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bM + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	et = m.G1
	eu = Fn1434(m, l3, bK, b+80, b+96, l2, az, et+9152)
	a = m.M
	if eu < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto N
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bL + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	goto M
az:
	eD = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if eD == 0 {
		goto ar
	}
	eE = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if eE == 0 {
		goto as
	}
	bT = W + 4
	if bT != 2 {
		W = bT
		X = X + 16
		goto ay
	}
	goto l
m:
	k = aR
	j = aS
	l = aU
	n = aT
	s = aV
	o = aW
	p = aX
	q = aY
	i = 0
	goto a
O:
	dU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dU {
		aR = aJ
		aS = b
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aP
		aY = aQ
		goto m
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dV
	if dV != 0 {
		aR = aJ
		aS = b
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aP
		aY = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aR = aJ
	aS = b
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	goto m
P:
	dT = 0
	af = aC
	ag = w
	ah = bY
	ai = dT
	aj = dT
	goto f
g:
	Z = 1032
	if G == 0 {
		af = aC
		ag = w
		ah = Z
		ai = e
		aj = c
		goto f
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	fd = m.G50
	aa = Fn1211(m, fd, b+84, -2147483647, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if aa == 0 {
		af = ao
		ag = w
		ah = Z
		ai = e
		aj = c
		goto f
	}
	t = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if t == 0 {
		af = ao
		ag = w
		ah = Z
		ai = e
		aj = c
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if bo != 0 {
		goto aE
	}
	cm = 0
	k = cm
	j = b
	l = ao
	n = w
	s = Z
	o = e
	p = cm
	q = c
	i = t
	goto a
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cf != 0 {
		goto aG
	}
	cj = ci
aH:
	fc = m.Env.PyLong_FromLong(m, cj+-1)
	a = m.M
	G = fc
	e = F
	c = an
	goto g
aI:
	e9 = m.G29
	if cc != e9 {
		goto aJ
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(N)+8))
	fa = m.Env.PyFloat_FromDouble(m, base.F64_add(g6, float64(-1)))
	a = m.M
	ch = fa
aK:
	G = ch
	e = N
	c = am
	goto g
R:
	if aD&1 == 0 {
		goto aL
	}
	e3 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	G = e3
	e = F
	c = an
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am != 0 {
		goto aM
	}
	af = aC
	ag = w
	ah = 1031
	ai = N
	aj = 0
	goto f
C:
	am = bn
	cb = b8
	N = C
	goto S
aN:
	eY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eZ = m.Env.PyLong_FromLong(m, eY&1)
	a = m.M
	bn = eZ
	goto C
aO:
	eX = m.Env.PyNumber_Remainder(m, al, b6)
	a = m.M
	am = eX
	cb = b5
	N = al
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bm&1 == 0 {
		goto aP
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[41])))
	ce = eR
	aD = bm
	F = C
	an = C
	goto R
aR:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = al + 4
	eN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eO = m.G28
	eP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[42])))
	if eN != eO {
		goto aO
	}
	b7 = b6
	b8 = b5
	C = al
	goto T
at:
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eG = m.G28
	if eF != eG {
		goto aS
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if bV <= 1073741823 {
		goto aT
	}
	w = z
D:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	bY = 1030
	bZ = m.Env.PyObject_Size(m, E)
	a = m.M
	if bZ == -1 {
		goto P
	}
	ak = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	if ak == 0 {
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eJ = m.G28
	if eI != eJ {
		goto aU
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[42])))
	b7 = eL
	b8 = ak + 4
	C = ak
	goto T
U:
	if 1073741823 < bl {
		w = aB
		goto D
	}
	bX = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		w = aB
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	w = aB
	goto D
aS:
	bk = m.Env.PyNumber_Long(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	if bk != 0 {
		goto aV
	}
	Y = 0
	aJ = Y
	aK = z
	aL = Y
	aM = Y
	aN = 1029
	aO = Y
	aP = Y
	aQ = Y
	goto O
aT:
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	bl = bW
	aB = z
	goto U
aV:
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = eH
	aB = bk
	goto U
aU:
	b0 = 0
	eM = Fn1565(m, b+108)
	a = m.M
	if b0 <= eM {
		goto aR
	}
	b1 = w
	b2 = bY
	b3 = b0
	goto au
aP:
	ca = int32(uint32(bm) >> 3)
	if ca == 1 {
		goto aN
	}
	if ca == 2 {
		g0 = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
		eS = m.Env.PyLong_FromLongLong(m, g0&1)
		a = m.M
		bn = eS
		goto C
	}
	eT = m.G28
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+48))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eW = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, C, b7)
	a = m.M
	bn = eW
	goto C
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e0 = m.G28
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[41])))
	if cc != e0 {
		goto aI
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = cd
	aD = e2
	F = N
	an = am
	goto R
aL:
	cf = aD & 2
	cg = int32(uint32(aD) >> 3)
	if cg == 1 {
		goto aF
	}
	if cg != 2 {
		goto aW
	}
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	em = g1<<30 | g2
	if cf != 0 {
		goto aX
	}
	en = em
aY:
	e4 = m.Env.PyLong_FromLongLong(m, en+-1)
	a = m.M
	G = e4
	e = F
	c = an
	goto g
aW:
	e5 = m.G28
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+48))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e8 = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, F, ce)
	a = m.M
	G = e8
	e = F
	c = an
	goto g
aX:
	en = 0 - em
	goto aY
aJ:
	fb = m.Env.PyNumber_Subtract(m, N, cd)
	a = m.M
	ch = fb
	goto aK
aG:
	cj = 0 - ci
	goto aH
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		goto aZ
	}
	cp = 0
	A = cp
	y = w
	B = cp
a0:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto W
	}
	gF = m.G23
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = Fn1252(m, dD, gG)
	a = m.M
	if gH != 0 {
		goto a1
	}
	k = A
	j = b
	l = B
	n = y
	s = Z
	o = e
	p = 0
	q = c
	i = t
	goto a
aZ:
	cq = 0
	K = cq
	aE = bp
	f = w
	ab = cq
a2:
	cr = m.G5
	if aE == cr {
		g = cr
		goto E
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fg = m.G28
	if ff == fg {
		g = aE
		goto E
	}
	cs = 0
	fh = Fn1565(m, b+108)
	a = m.M
	if cs <= fh {
		goto a3
	}
	k = K
	j = b
	l = ab
	n = f
	s = Z
	o = e
	p = cs
	q = c
	i = t
	goto a
a4:
	k = h
	j = b
	l = g
	n = f
	s = 1038
	o = e
	p = O
	q = c
	i = t
	goto a
E:
	if ab == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cy == cv {
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto X
	}
	fj = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	u = fj
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	O = 0
	if u != 0 {
		goto a5
	}
	k = K
	j = b
	l = g
	n = f
	s = 1033
	o = e
	p = O
	q = c
	i = t
	goto a
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = fi
	goto E
X:
	if cx == 0 {
		goto a6
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if fk != 0 {
		fl = Fn1226(m, E, g)
		a = m.M
		u = fl
		goto Y
	}
a6:
	fm = Fn1227(m, E, g)
	a = m.M
	u = fm
	goto Y
a5:
	fn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fo = m.G28
	if fn != fo {
		goto a7
	}
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if cA <= 1073741823 {
		goto a8
	}
	r = u
G:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	if K == cE {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto H
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	fq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fr = m.G28
	fs = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[42])))
	if fq != fr {
		goto a9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cI&1 == 0 {
		goto ba
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		D = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
	D = g
Z:
	fB = m.G5
	if D != fB {
		goto bb
	}
	fC = m.G5
	if c != fC {
		goto I
	}
	P = 0
c:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if P == 0 {
		goto bc
	}
	d = r
n:
	fT = m.G5
	fU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[43])))
	if d == fT {
		goto ab
	}
	fV = m.G5
	if ac == fV {
		goto ab
	}
	if d != ac {
		goto bd
	}
	h = d
d:
	gh = m.G5
	if f == gh {
		goto be
	}
	gi = m.G5
	if h == gi {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dn) {
		goto bf
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	do = gj * (1 - dn&3)
	if do != 0 {
		goto bg
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		x = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dp + 1
	x = h
b:
	if x == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	bF = m.T0[bo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF == 0 {
		A = h
		y = x
		B = g
		goto a0
	}
	K = h
	aE = bF
	f = x
	ab = g
	goto a2
ae:
	if 1073741823 < bq {
		r = aF
		goto G
	}
	cD = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		r = aF
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = aF
	goto G
a7:
	cC = m.Env.PyNumber_Long(m, u)
	a = m.M
	if cC != 0 {
		goto bh
	}
	k = K
	j = b
	l = g
	n = f
	s = 1033
	o = e
	p = O
	q = c
	i = t
	goto a
a8:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	bq = cB
	aF = u
	goto ae
bh:
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = fp
	aF = cC
	goto ae
o:
	if ap != 0 {
		D = ap
		goto Z
	}
	k = r
	j = b
	l = g
	n = f
	s = 1034
	o = e
	p = O
	q = c
	i = t
	goto a
bi:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fA = m.Env.PyLong_FromLong(m, fz&1)
	a = m.M
	ap = fA
	goto o
a9:
	fy = m.Env.PyNumber_Remainder(m, g, cH)
	a = m.M
	ap = fy
	goto o
ba:
	cK = int32(uint32(cI) >> 3)
	if cK == 1 {
		goto bi
	}
	if cK == 2 {
		g3 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
		ft = m.Env.PyLong_FromLongLong(m, g3&1)
		a = m.M
		ap = ft
		goto o
	}
	fu = m.G28
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+48))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	fx = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, g, cH)
	a = m.M
	ap = fx
	goto o
bj:
	fG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = base.B2i32(fG-fH != 0)
	goto c
I:
	P = 1
	goto c
bb:
	fD = m.G5
	if c == fD {
		goto I
	}
	if D == c {
		P = 0
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != br {
		goto bk
	}
	aq = int32(uint32(aG) >> 3)
bl:
	cQ = 0
	if aq == cQ {
		P = cQ
		goto c
	}
	if aq == 1 {
		goto bj
	}
	cR = aq << 2
	bs = c + 8 + cR
	bt = aq
	bu = D + cR + 8
bm:
	fE = *(*int32)(unsafe.Add(a, uint32(bu)))
	fF = *(*int32)(unsafe.Add(a, uint32(bs)))
	cS = fE - fF
	if uint32(bt) < 2 {
		goto bn
	}
	cT = -4
	if cS == 0 {
		bs = bs + cT
		bt = bt + -1
		bu = bu + cT
		goto bm
	}
bn:
	P = base.B2i32(cS != 0)
	goto c
bk:
	cL = 3
	cM = aG & cL
	if cM != br&cL {
		goto I
	}
	cN = 1
	cO = 3
	cP = int32(uint32(aG) >> (uint(cO) % 32))
	if base.B2i32(cP-int32(uint32(br)>>(uint(cO)%32)) != 0)&base.B2i32(cM != cN) != 0 {
		P = cN
		goto c
	}
	aq = cP
	goto bl
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = m.G28
	fJ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[42])))
	if cW != fI {
		goto bo
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bv&1 == 0 {
		goto bp
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if cY <= 1073741823 {
		goto bq
	}
	d = r
	goto n
af:
	if 1073741823 < bw {
		d = aH
		goto n
	}
	c2 = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		d = aH
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = aH
	goto n
p:
	if ar != 0 {
		goto br
	}
	k = r
	j = b
	l = g
	n = f
	s = 1035
	o = e
	p = O
	q = c
	i = t
	goto a
bo:
	fP = m.G29
	if cW != fP {
		goto bs
	}
	eq = *(*float64)(unsafe.Add(a, uint32(r)+8))
	fQ = m.Env.PyFloat_FromDouble(m, base.F64_add(eq, eq))
	a = m.M
	ar = fQ
	goto p
bp:
	if bv&-8 != 8 {
		goto bt
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bv&2 != 0 {
		goto bu
	}
	c1 = c0
bv:
	fK = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c1)<<1)
	a = m.M
	ar = fK
	goto p
bq:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	bw = cZ
	aH = r
	goto af
bt:
	fL = m.G28
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+48))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	fO = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, r, cX)
	a = m.M
	ar = fO
	goto p
bu:
	c1 = 0 - c0
	goto bv
bs:
	fR = m.Env.PyNumber_InPlaceMultiply(m, r, cX)
	a = m.M
	ar = fR
	goto p
br:
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	bw = fS
	aH = ar
	goto af
ag:
	if de != 0 {
		goto bw
	}
	h = d
	goto d
q:
	de = base.B2i32(0 < aI)
	goto ag
K:
	if au != 0 {
		goto bx
	}
	h = d
	goto d
by:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = f3 - f4
	goto K
ab:
	H = m.Env.PyObject_RichCompare(m, d, ac, int32(4))
	a = m.M
	if H != 0 {
		goto bz
	}
	k = d
	j = b
	l = g
	n = f
	s = 1036
	o = e
	p = O
	q = c
	i = t
	goto a
bd:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if as != bx {
		goto bA
	}
	at = int32(uint32(as) >> 3)
bB:
	if at != 0 {
		goto bC
	}
	h = d
	goto d
bA:
	c3 = 3
	by = as & c3
	c4 = bx & c3
	if !(uint32(by) <= uint32(c4)) {
		aI = -1
		goto q
	}
	if !(uint32(c4) <= uint32(by)) {
		aI = 1
		goto q
	}
	c5 = 3
	c6 = int32(uint32(as) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bx)>>(uint(c5)%32))) * (1 - by)
	if c7 != 0 {
		aI = c7
		goto q
	}
	at = c6
	goto bB
bC:
	if at == 1 {
		goto by
	}
	c8 = at << 2
	c9 = 8
	bz = d + c8 + c9
	bA = at
	bB = ac + c8 + c9
bD:
	fW = *(*int32)(unsafe.Add(a, uint32(bz)))
	fX = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = fW - fX
	if uint32(bA) < 2 {
		au = bC
		goto K
	}
	da = -4
	if bC == 0 {
		bz = bz + da
		bA = bA + -1
		bB = bB + da
		goto bD
	}
	au = bC
	goto K
bz:
	fY = m.G9
	if H == fY {
		goto ah
	}
	fZ = m.G10
	if H == fZ {
		goto ah
	}
	f0 = m.G5
	if H != f0 {
		goto bE
	}
ah:
	f1 = m.G9
	bD = base.B2i32(H == f1)
bF:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	if 0 <= bD {
		de = bD
		goto ag
	}
	k = d
	j = b
	l = g
	n = f
	s = 1036
	o = e
	p = 0
	q = c
	i = t
	goto a
bE:
	f2 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bD = f2
	goto bF
bx:
	if as&2 != 0 {
		goto bG
	}
	dd = au
bH:
	aI = dd
	goto q
bG:
	dd = 0 - au
	goto bH
bw:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G28
	f6 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[43])))
	if df != f5 {
		goto bI
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE&1 == 0 {
		goto bJ
	}
	f7 = m.Env.PyLong_FromLong(m, int32(-9))
	a = m.M
	I = f7
h:
	if I != 0 {
		goto bK
	}
	k = d
	j = b
	l = g
	n = f
	s = 1037
	o = e
	p = O
	q = c
	i = t
	goto a
bL:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dh != 0 {
		goto bM
	}
	dk = dj
bN:
	gg = m.Env.PyLong_FromLong(m, dk+-9)
	a = m.M
	I = gg
	goto h
bI:
	gd = m.G29
	if df != gd {
		goto bO
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ge = m.Env.PyFloat_FromDouble(m, base.F64_add(g7, float64(-9)))
	a = m.M
	I = ge
	goto h
bJ:
	dh = bE & 2
	di = int32(uint32(bE) >> 3)
	if di == 1 {
		goto bL
	}
	if di != 2 {
		goto bP
	}
	g4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eo = g4<<30 | g5
	if dh != 0 {
		goto bQ
	}
	ep = eo
bR:
	f8 = m.Env.PyLong_FromLongLong(m, ep+-9)
	a = m.M
	I = f8
	goto h
bP:
	f9 = m.G28
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+48))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	gc = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, d, dg)
	a = m.M
	I = gc
	goto h
bQ:
	ep = 0 - eo
	goto bR
bO:
	gf = m.Env.PyNumber_InPlaceSubtract(m, d, dg)
	a = m.M
	I = gf
	goto h
bM:
	dk = 0 - dj
	goto bN
bK:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		h = I
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		h = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = I
	goto d
ac:
	goto a4
be:
	gD = m.G5
	gE = m.Env.PyNumber_InPlaceAdd(m, gD, h)
	a = m.M
	x = gE
	goto b
J:
	gq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gq)+48))
	if dw == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto r
	}
	gr = m.G37
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	if gr != dy {
		x = dy
		goto b
	}
	gs = m.G37
	dz = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < dz {
		goto r
	}
	gt = m.G37
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = dA
	if dA != 0 {
		goto r
	}
	gu = m.G37
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15659
	gv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	gA = m.G12
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+104678, b)
	a = m.M
	goto ac
aj:
	gn = m.G28
	du = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	if du == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto J
	}
	gp = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	x = gp
	goto b
bf:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if gm&1 == 0 {
		goto aj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dt + 1
	x = f
	goto b
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dq) {
		goto aj
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dr = gk * (1 - dq&3)
	if dr != 0 {
		goto bS
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
	x = f
	goto b
bS:
	gl = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	x = gl
	goto b
W:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	dG = 1039
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[44])))
	ad = Fn1569(m, y, gJ, 10)
	a = m.M
	if ad != 0 {
		goto bT
	}
	k = A
	j = b
	l = B
	n = y
	s = dG
	o = e
	p = 0
	q = c
	i = 0
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bT:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[45])))
	v = Fn1570(m, ad, gL)
	a = m.M
	if v == 0 {
		k = A
		j = b
		l = B
		n = y
		s = dG
		o = e
		p = 0
		q = c
		i = ad
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dH {
		goto al
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dI
	if dI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	gM = m.G9
	if v == gM {
		goto am
	}
	gN = m.G10
	if v == gN {
		goto am
	}
	gO = m.G5
	if v != gO {
		goto bU
	}
am:
	gP = m.G9
	dL = base.B2i32(v == gP)
bV:
	if dL != 0 {
		goto bW
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[46])))
	L = Fn1209(m, gR)
	a = m.M
	if L != 0 {
		goto bX
	}
	aR = A
	aS = b
	aT = y
	aU = B
	aV = 1041
	aW = e
	aX = v
	aY = c
	goto m
bU:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dJ <= dK {
		dL = dK
		goto bV
	}
	k = A
	j = b
	l = B
	n = y
	s = 1040
	o = e
	p = v
	q = c
	i = dJ
	goto a
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dS + 1
bY:
	a0 = A
	a1 = b
	a2 = B
	a3 = y
	a4 = E
	a5 = e
	a6 = v
	a7 = c
	goto av
bX:
	gS = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[47])))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dN == 0 {
		goto bZ
	}
	gU = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, L, dM)
	a = m.M
	ae = gU
b0:
	if ae != 0 {
		goto b1
	}
	aJ = A
	aK = L
	aL = y
	aM = B
	aN = 1041
	aO = e
	aP = v
	aQ = c
	goto O
bZ:
	gV = m.Env.PyObject_GetAttr(m, L, dM)
	a = m.M
	ae = gV
	goto b0
b1:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	av = 0
	Fn1263(m, ae, av, av)
	a = m.M
	bG = 1041
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if !(dQ <= 1073741823) {
		k = A
		j = b
		l = B
		n = y
		s = bG
		o = e
		p = v
		q = c
		i = av
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		k = A
		j = b
		l = B
		n = y
		s = bG
		o = e
		p = v
		q = c
		i = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = A
	j = b
	l = B
	n = y
	s = bG
	o = e
	p = v
	q = c
	i = av
	goto a
}
func Fn3600(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, L, aR, aS, aT, aU, aV, W, F, aW, aX, aY, aZ int32
	var a0, a1, X, q, a2, a3, a4, a5, a6, a7, a8, a9, ba, Y, N, bb int32
	var bc, bd, be, bf, Z, n, bg, bh, bi, bj, bk, aa, bl, bm, bn, bo int32
	var ab, O, bp, bq, br, bs, bt, ac, G, bu, bv, bw, bx, by, bz, ad int32
	var P, bA, bB, bC, bD, bE, ae, y, bF, bG, bH, bI, bJ, bK, bL, af int32
	var s, bM, bN, bO, bP, bQ, bR, bS, bT, ag, k, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, ah, H, b6, b7, b8, b9, ca, cb, ai int32
	var j, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aj, z int32
	var cp, cq, cr, cs, ct, cu, cv, ak, I, cw, cx, cy, cz, cA, cB, al int32
	var r, cC, cD, cE, cF, cG, cH, cI, cJ, cK, am, e, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var an, i, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ao, dg, dh int32
	var di, dj, ap, A, dk, dl, dm, dn, do, dp, dq, aq, o, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, ar, p, dB, dC, dD, dE, dF, dG, dH int32
	var dI, as, l, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, at, B int32
	var dU, dV, dW, dX, dY, dZ, d0, au, J, d1, d2, d3, d4, d5, d6, av int32
	var g, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, aw, f, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, ax, t, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, ay, C, eP, eQ, eR, eS, eT, eU, eV, az, u, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, aA, d, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aB, Q int32
	var fs, ft, fu, fv, fw, aC, v, fx, fy, fz, fA, fB, fC, fD, fE, aD int32
	var K, fF, fG, fH, fI, fJ, fK, aE, D, fL, fM, fN, fO, fP, fQ, fR int32
	var aF, E, fS, fT, fU, fV, fW, fX, fY, aG, h, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, aH, R, gf, gg, gh int32
	var gi, gj, aI, w, gk, gl, gm, gn, gp, gq, gr, aJ, x, gs, gt, gu int32
	var gv, gw, gx, gy, gz, aK, aL, aM, T, aN, U, aO, aP, S int32
	var gA, gB, gC, gD, gE, gF int64
	aQ = m.G0
	b = aQ - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[52])))
	W = Fn3623(m, b+156, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	X = Fn3623(m, b+152, b+160, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58]))) = X
	if X == 0 {
		goto a
	}
	q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	Y = Fn3623(m, b+148, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65]))) = Y
	if Y == 0 {
		goto a
	}
	N = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	be = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	Z = Fn3623(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	ab = Fn3623(m, b+140, b+160, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))) = ab
	if ab == 0 {
		goto a
	}
	O = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	bt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	ac = Fn3623(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80]))) = ac
	if ac == 0 {
		goto a
	}
	G = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	ad = Fn3623(m, b+132, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[84]))) = ad
	if ad == 0 {
		goto a
	}
	P = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	ae = Fn3623(m, b+128, b+160, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	af = Fn3623(m, b+124, b+160, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	ag = Fn3623(m, b+120, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101]))) = ag
	if ag == 0 {
		goto a
	}
	k = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	ah = Fn3623(m, b+116, b+160, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50])))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[112])))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[113])))
	ai = Fn3623(m, b+112, b+160, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	aj = Fn3623(m, b+108, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	ak = Fn3623(m, b+104, b+160, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130]))) = ak
	if ak == 0 {
		goto a
	}
	I = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	al = Fn3623(m, b+100, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	am = Fn3623(m, b+96, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142]))) = am
	if am == 0 {
		goto a
	}
	e = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cZ
	gA = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = gA
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	an = Fn3623(m, b+92, b+160, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157]))) = an
	if an == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = df
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	ap = Fn3623(m, b+88, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	aq = Fn3623(m, b+84, b+160, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169]))) = aq
	if aq == 0 {
		goto a
	}
	o = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	ar = Fn3623(m, b+80, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177]))) = ar
	if ar == 0 {
		goto a
	}
	p = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dE
	gB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	as = Fn3623(m, b+76, b+160, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185]))) = as
	if as == 0 {
		goto a
	}
	l = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	dR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	dS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dT
	at = Fn3623(m, b+72, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	au = Fn3623(m, b+68, b+160, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195]))) = au
	if au == 0 {
		goto a
	}
	J = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[198])))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[199])))
	av = Fn3623(m, b+64, b+160, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[200]))) = av
	if av == 0 {
		goto a
	}
	g = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	aw = Fn3623(m, b+60, b+160, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ev
	gD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gD
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	ax = Fn3623(m, b+56, b+160, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222]))) = ax
	if ax == 0 {
		goto a
	}
	t = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[225])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[226])))
	ay = Fn3623(m, b+52, b+160, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[227]))) = ay
	if ay == 0 {
		goto a
	}
	C = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50])))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[229])))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[230])))
	az = Fn3623(m, b+48, b+160, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[231]))) = az
	if az == 0 {
		goto a
	}
	u = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233])))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	aA = Fn3623(m, b+44, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[235]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
	aB = Fn3623(m, b+40, b+160, fq, fp, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[103])))
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[248])))
	aC = Fn3623(m, b+36, b+160, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[249]))) = aC
	if aC == 0 {
		goto a
	}
	v = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	fD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[252])))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[253])))
	aD = Fn3623(m, b+32, b+160, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[254]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[256])))
	aE = Fn3623(m, b+28, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[257]))) = aE
	if aE == 0 {
		goto a
	}
	D = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[261])))
	aF = Fn3623(m, b+24, b+160, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262]))) = aF
	if aF == 0 {
		goto a
	}
	E = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	aG = Fn3623(m, b+20, b+160, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266]))) = aG
	if aG == 0 {
		goto a
	}
	h = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ga
	gE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gE
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	aH = Fn3623(m, b+16, b+160, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278]))) = aH
	if aH == 0 {
		goto a
	}
	R = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	gi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[281])))
	gj = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[282])))
	aI = Fn3623(m, b+12, b+160, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[283]))) = aI
	if aI == 0 {
		goto a
	}
	w = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	gk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	gq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289])))
	aJ = Fn3623(m, b+8, b+160, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[290]))) = aJ
	if aJ == 0 {
		goto a
	}
	x = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[294])))
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[295])))
	aK = Fn3623(m, b+4, b+160, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		S = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		S = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		S = U
		goto b
	}
	aP = U
	goto c
}
func Fn4618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d5, b, au, av, aw, a4, ax, a5, ay, a6, d6, a7, d7, a8, d8 int32
	var a9, d9, ba, az, bb, ea, bc, eb, bd, aA, be, ec, bf, ed, bg, aB int32
	var bh, ee, bi, ef, bj, aC, eg, ab, eh, ei, ej, ac, bk, bl, ad, bm int32
	var bn, ae, bo, aD, aE, aF, bp, ek, bq, el, br, bs, em, bt, en, bu int32
	var bv, eo, bw, ep, eq, er, bx, es, by, et, c, h, aG, aH, bz, bA int32
	var eu, aI, ev, I, bB, u, ew, bC, bD, bE, ex, ey, ez, af, bF, bG int32
	var ag, bH, bI, ah, bJ, bK, ai, bL, bM, bN, bO, eA, eB, eC, bP, k int32
	var eD, bQ, eE, bR, eF, eG, l, aJ, bS, bT, eH, eI, aK, aL, bU, bV int32
	var bW, bX, bY, v, J, bZ, eJ, eK, b0, aj, b1, b2, b3, b4, b5, b6 int32
	var eL, eM, aM, eN, eO, b7, eP, eQ, K, L, b8, b9, ca, N, cb, cc int32
	var eR, eS, aN, cd, eT, eU, ak, eV, ce, eW, cf, eX, eY, eZ, cg, e0 int32
	var aO, e1, O, ch, ci, e2, e3, e4, cj, n, e5, e6, aP, aQ, ck, cl int32
	var cm, cn, w, P, co, cp, cq, aR, cr, cs, ct, cu, cv, cw, e7, e8 int32
	var x, cx, e9, fa, q, cy, cz, aS, fb, cA, fc, fd, cB, fe, ff, fg int32
	var fh, fi, cC, fj, fk, Q, cD, cE, fl, aT, cF, fm, cG, cH, cI, g int32
	var fn, fo, aU, cJ, fp, fq, al, fr, cK, fs, cL, ft, fu, fv, cM, fw int32
	var aV, fx, R, cN, cO, fy, fz, fA, cP, o, fB, fC, aW, aX, cQ, cR int32
	var cS, cT, cU, S, y, cV, cW, aY, cX, cY, cZ, c0, c1, c2, fD, fE int32
	var z, c3, fF, fG, r, c4, c5, aZ, fH, c6, fI, fJ, c7, fK, fL, fM int32
	var fN, fO, c8, fP, fQ, T, c9, da, fR, a0, db, fS, dc, dd, de, i int32
	var df, fT, a1, fU, U, dg, dh, fV, fW, fX, di, j, fY, dj, fZ, dk int32
	var f0, f1, p, am, dl, f2, f3, a2, a3, dm, dn, do, dp, A, s, dq int32
	var dr, f4, t, ds, an, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, ao, dH, dI, dJ, dK, dL, B, C, D, E, dM, dN, V int32
	var W, X, Y, dO, d, e, f, dP, F, G, H, dQ, dR, dS, dT, ap int32
	var dU, dV, aq, dW, dX, ar, dY, dZ, as, d0, d1, at, d2, d3, Z int32
	var d4, f5, f6, f7 int64
	_, _, _, _, _ = ej, ew, ez, fh, fN
	aa = 0
	d5 = m.G0
	b = d5 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	au = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f7
	if l3 == aa {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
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
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 36716
	ew = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bC = u + 5130
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if l2 < 1 {
		goto am
	}
	bD = 3
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	if l2 < 1 {
		goto ao
	}
	bE = u + 21920
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	ex = m.G12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, u+104287, b)
	a = m.M
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	bN = m.G1
	Fn4346(m, bN+36709, 1467, bN+2225)
	a = m.M
	Z = 0
c:
	m.G0 = b + 160
	return Z
m:
	if G == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		goto r
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dZ
	if dZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto s
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		goto s
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d1
	if d1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		Z = F
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		Z = F
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		Z = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = F
	goto c
a:
	dP = m.G1
	Fn4346(m, dP+36709, f, dP+2225)
	a = m.M
	F = 0
	G = d
	H = e
	goto m
t:
	dO = 0
	d = dO
	e = dO
	f = 1480
	goto a
u:
	eD = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[302])))
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bR == 0 {
		goto aq
	}
	eF = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, k, bQ)
	a = m.M
	l = eF
ar:
	if l != 0 {
		goto as
	}
	aJ = 0
	dG = aJ
	ao = k
	dH = aJ
	dI = aJ
	dJ = 1480
at:
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL
	if dL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
F:
	B = dH
	C = dG
	D = dI
	E = dJ
G:
	if D == 0 {
		d = B
		e = C
		f = E
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		d = B
		e = C
		f = E
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		d = B
		e = C
		f = E
		goto a
	}
	V = B
	W = C
	X = D
	Y = E
d:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = V
	e = W
	f = Y
	goto a
au:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto av
	}
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bO, eB)
	a = m.M
	if eC == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bP = Fn4370(m, aI)
	a = m.M
	if bP == 0 {
		goto t
	}
	k = bP
	goto u
v:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[300])))
	aI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[301])))
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aI, ev)
	a = m.M
	if I == 0 {
		goto au
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		k = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
	k = I
	goto u
B:
	switch l2 + -1 {
	case 0:
		aD = aa
		aE = 0
		goto H
	case 1:
		bn = aa
		goto I
	case 2:
		goto aw
	default:
		goto aj
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
C:
	d6 = m.G1
	a7 = 0
	d7 = Fn4490(m, l3, l1+l2<<2, b+128, b+96, l2, av, d6+36716, a7)
	a = m.M
	if d7 < a7 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 != 0 {
		az = a8
		goto ax
	}
	d8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < a9 {
		goto ay
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = a9 + 1
ay:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	az = ba
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb != 0 {
		aA = bb
		goto az
	}
	ea = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bc {
		goto aA
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bc + 1
aA:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	aA = bd
az:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aB = be
		goto aB
	}
	ec = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bf {
		goto aC
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bf + 1
aC:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aB = bg
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		aC = bh
		goto aD
	}
	ee = m.G9
	bi = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bi {
		goto aE
	}
	ef = m.G9
	*(*int32)(unsafe.Add(a, uint32(ef))) = bi + 1
aE:
	bj = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	aC = bj
aD:
	if l2 != 0 {
		c = aA
		h = az
		aG = aB
		aH = aC
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg != 0 {
		c = aA
		h = az
		aG = aB
		aH = aC
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab + 36716
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab + 104833
	eh = m.G12
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ab+104287, b+64)
	a = m.M
	goto h
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	goto C
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	goto D
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	goto E
H:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	if aE != 0 {
		bs = aE
		goto aJ
	}
	ek = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bq {
		goto aK
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bq + 1
aK:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = br
aJ:
	if aD != 0 {
		bv = aD
		goto aL
	}
	em = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bt {
		goto aM
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bt + 1
aM:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = bu
aL:
	eo = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bw {
		goto aN
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bw + 1
aN:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq
	er = m.G9
	bx = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bx {
		goto aO
	}
	es = m.G9
	*(*int32)(unsafe.Add(a, uint32(es))) = bx + 1
aO:
	by = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	et = m.G5
	c = bv
	h = bs
	aG = et
	aH = by
	goto v
I:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	aD = bn
	aE = ae
	goto H
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bn = ad
	goto I
ak:
	bC = u + 5883
	goto al
am:
	bD = 1
	goto an
ao:
	bE = u + 104833
	goto ap
aq:
	eG = m.Env.PyObject_GetAttr(m, k, bQ)
	a = m.M
	l = eG
	goto ar
e:
	d = g
	e = i
	f = 1504
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eI = m.G21
	if eH == eI {
		goto aR
	}
	bY = b + 128 | 4
	v = 0
	J = l
	bZ = -2147483644
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bA
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eK
	b0 = 0
	aj = Fn4371(m, J, bY, bZ, b0)
	a = m.M
	if v == b0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto K
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if aj == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	eL = m.G5
	if h != eL {
		goto M
	}
	eM = m.G5
	if c != eM {
		goto M
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eO
	b7 = 1483
	eP = m.G22
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	K = Fn4371(m, eQ, b+132, -2147483647, aM)
	a = m.M
	if K != 0 {
		goto aT
	}
	d = aM
	e = 0
	f = b7
	goto a
aR:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU + 1
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bV + 1
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bY = b + 128
	v = aL
	J = aK
	bZ = 5
	goto aS
M:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cb + 1
aW:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aX:
	eR = m.G5
	if h != eR {
		goto aY
	}
	eS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[305])))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		ak = aN
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cd + 1
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[305])))
	ak = eU
aZ:
	eV = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ce {
		g = ak
		goto f
	}
	eW = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = cf
	if cf != 0 {
		g = ak
		goto f
	}
	eX = m.G5
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	g = ak
f:
	fn = m.G5
	if c != fn {
		goto a0
	}
	fo = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[305])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cJ {
		al = aU
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cJ + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[305])))
	al = fq
a1:
	fr = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < cK {
		i = al
		goto g
	}
	fs = m.G5
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = cL
	if cL != 0 {
		i = al
		goto g
	}
	ft = m.G5
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	i = al
g:
	df = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[300])))
	a1 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[306])))
	fU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a1, fU)
	a = m.M
	if U == 0 {
		goto a2
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		j = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dg + 1
	j = U
O:
	fY = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[307])))
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if dk == 0 {
		goto a3
	}
	f0 = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, j, dj)
	a = m.M
	p = f0
a4:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto a5
	}
	if 1073741823 < am {
		goto P
	}
	dl = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f3 = m.G21
	if f2 == f3 {
		goto a6
	}
	A = p
	s = 0
	dq = b + 128 | 4
	dr = -2147483645
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	f4 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[308])))
	if t == 0 {
		goto a8
	}
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ds + 1
a9:
	an = m.Env.PyObject_Vectorcall(m, A, dq, dr, t)
	a = m.M
	if s == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if an == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC <= 1073741823 {
		goto ba
	}
	F = dB
	G = g
	H = i
	goto m
aT:
	L = 0
	Fn4400(m, K, L, L, L)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		d = L
		e = L
		f = b7
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	ca = 1483
	N = 0
	if b9 == N {
		V = N
		W = N
		X = K
		Y = ca
		goto d
	}
	d = N
	e = N
	f = ca
	goto a
aY:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+87)))
	if eZ&16 == 0 {
		g = h
		goto f
	}
	cg = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[300])))
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[309])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aO, e1)
	a = m.M
	if O == 0 {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		n = O
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ch + 1
	n = O
T:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G21
	if e5 == e6 {
		goto bc
	}
	w = 0
	P = n
	co = b + 132
	cp = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	cq = 0
	aR = Fn4371(m, P, co, cp, cq)
	a = m.M
	if w == cq {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if aR == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	e7 = m.G5
	if aR != e7 {
		g = aR
		goto f
	}
	e8 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[310])))
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cx + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	q = m.Env.PyObject_VectorcallMethod(m, fa, b+128, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	aS = 1495
	fb = m.G5
	if q == 0 {
		d = fb
		e = c
		f = aS
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G27
	if cA == fc {
		goto X
	}
	fd = m.G5
	if q == fd {
		goto X
	}
	cB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	ff = m.G12
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, cB+21685, b+48)
	a = m.M
	fi = m.G5
	B = fi
	C = c
	D = q
	E = 1495
	goto G
z:
	d = h
	e = c
	f = 1493
	goto a
bb:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bf
	}
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, ci, e3)
	a = m.M
	if e4 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cj = Fn4370(m, aO)
	a = m.M
	if cj == 0 {
		goto z
	}
	n = cj
	goto T
bc:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ck {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ck + 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl + 1
bh:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	w = aQ
	P = aP
	co = b + 128
	cp = 2
	goto bd
X:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	fj = m.G69
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	Q = Fn4371(m, fk, b+132, -2147483647, cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	fl = m.G5
	if Q == 0 {
		d = fl
		e = c
		f = aS
		goto a
	}
	aT = 0
	Fn4400(m, Q, aT, aT, aT)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	fm = m.G5
	if 1073741823 < cF {
		d = fm
		e = c
		f = aS
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	cH = 1495
	cI = m.G5
	if cG == 0 {
		V = cI
		W = c
		X = Q
		Y = cH
		goto d
	}
	d = cI
	e = c
	f = cH
	goto a
a0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+87)))
	if fv&1 != 0 {
		i = c
		goto g
	}
	cM = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[300])))
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[312])))
	fx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fw, aV, fx)
	a = m.M
	if R == 0 {
		goto bi
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cN {
		o = R
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cN + 1
	o = R
aa:
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fC = m.G21
	if fB == fC {
		goto bj
	}
	cU = b + 132
	S = o
	y = 0
	cV = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	cW = 0
	aY = Fn4371(m, S, cU, cV, cW)
	a = m.M
	if y == cW {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if aY != 0 {
		goto bl
	}
	d = g
	e = c
	f = 1500
	goto a
bi:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ac
	}
	fy = m.G16
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cO, fz)
	a = m.M
	if fA != 0 {
		goto bm
	}
	d = g
	e = c
	f = 1500
	goto a
ac:
	cP = Fn4370(m, aV)
	a = m.M
	if cP != 0 {
		o = cP
		goto aa
	}
	d = g
	e = c
	f = 1500
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bj:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cQ + 1
bn:
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	cU = b + 128
	S = aW
	y = aX
	cV = 2
	goto bk
bl:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	fD = m.G5
	if aY != fD {
		i = aY
		goto g
	}
	fE = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[313])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c3 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	r = m.Env.PyObject_VectorcallMethod(m, fG, b+128, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	aZ = 1502
	fH = m.G5
	if r == 0 {
		d = g
		e = fH
		f = aZ
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = m.G27
	if c6 == fI {
		goto bq
	}
	fJ = m.G5
	if r != fJ {
		c7 = m.G1
		fK = *(*int32)(unsafe.Add(a, uint32(c6)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7 + 22063
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = fK
		fL = m.G12
		fM = *(*int32)(unsafe.Add(a, uint32(fL)))
		fN = m.Env.PyErr_Format(m, fM, c7+21685, b+32)
		a = m.M
		fO = m.G5
		B = g
		C = fO
		D = r
		E = 1502
		goto G
	}
bq:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fP = m.G69
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	T = Fn4371(m, fQ, b+132, -2147483647, c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	fR = m.G5
	if T == 0 {
		d = g
		e = fR
		f = aZ
		goto a
	}
	a0 = 0
	Fn4400(m, T, a0, a0, a0)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	fS = m.G5
	if 1073741823 < db {
		d = g
		e = fS
		f = aZ
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	dd = 1502
	de = m.G5
	if dc == 0 {
		V = g
		W = de
		X = T
		Y = dd
		goto d
	}
	d = g
	e = de
	f = dd
	goto a
a2:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto br
	}
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, dh, fW)
	a = m.M
	if fX == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	di = Fn4370(m, a1)
	a = m.M
	if di == 0 {
		goto e
	}
	j = di
	goto O
a3:
	f1 = m.Env.PyObject_GetAttr(m, j, dj)
	a = m.M
	p = f1
	goto a4
a8:
	dG = i
	ao = A
	dH = g
	dI = s
	dJ = 1504
	goto at
a5:
	if 1073741823 < am {
		goto e
	}
	dE = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	dF = 1504
	if dE == 0 {
		V = g
		W = i
		X = j
		Y = dF
		goto d
	}
	d = g
	e = i
	f = dF
	goto a
a6:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dm + 1
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dn + 1
bt:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	A = a2
	s = a3
	dq = b + 128
	dr = 4
	goto a7
ba:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	F = dD
	G = g
	H = i
	goto m
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ba, d7, b, c, bb, d8, d9, bc, ea, eb, ec, ed, bd, aA, ee, be int32
	var ef, eg, N, bf, bg, eh, aB, bh, ei, l, p, aC, bi, ej, ek, el int32
	var em, bj, aD, en, bk, eo, ep, F, eq, er, es, bl, bm, et, eu, aE int32
	var aF, bn, bo, bp, bq, br, O, V, bs, W, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, aG, bD, bE, x, P, X, bF, Y, ev, bG, ew, ex int32
	var ey, ez, eA, bH, bI, bJ, bK, bL, aH, bM, eB, i, k, aI, aJ, bN int32
	var eC, eD, eE, eF, bO, aK, eG, bP, eH, eI, G, eJ, eK, eL, bQ, bR int32
	var eM, bS, aL, eN, bT, eO, eP, H, eQ, eR, eS, bU, bV, eT, eU, aM int32
	var aN, bW, bX, bY, bZ, Z, b0, Q, b1, aa, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, aO, cc, cd, eV, ce, aP, eW, cf, eX, am, cg, ch int32
	var eY, j, an, eZ, aQ, e0, ci, cj, ck, cl, e1, e2, e3, e4, e5, cm int32
	var e6, ao, aR, cn, R, h, co, cp, aS, S, I, ab, cq, cr, cs, e7 int32
	var ap, ct, cu, e8, e9, fa, fb, cv, aT, cw, fc, y, fd, fe, cx, ac int32
	var ff, cy, fg, fh, fi, fj, fk, ad, ae, cz, cA, aU, aV, cB, cC, J int32
	var z, aq, ar, fl, af, cD, cE, cF, cG, cH, aW, cI, cJ, cK, aX, cL int32
	var cM, as, cN, cO, aY, cP, fm, n, at, q, cQ, fn, fo, fp, fq, fr int32
	var fs, ft, cR, fu, fv, fw, fx, fy, fz, ag, ah, cS, cT, aZ, a0, cU int32
	var cV, K, A, au, av, ai, cW, cX, cY, cZ, c0, c1, c2, a1, c3, c4 int32
	var c5, a2, c6, c7, c8, aw, c9, da, T, db, dc, fA, a3, dd, fB, o int32
	var ax, r, de, df, dg, fC, fD, fE, dh, di, fF, fG, fH, dj, fI, fJ int32
	var fK, fL, fM, fN, a4, a5, dk, dl, dm, dn, a6, do, dp, aj, ak, dq int32
	var dr, ds, dt, du, dv, dw, dx, a7, dy, dz, fO, dA, a8, fP, dB, fQ int32
	var fR, s, fS, fT, fU, fV, dC, dD, dE, dF, dG, U, dH, dI, fW, fX int32
	var al, dJ, dK, dL, dM, dN, dO, a9, dP, dQ, dR, dS, fY, ay, dT, dU int32
	var t, u, v, w, B, C, D, E, dV, dW, dX, dY, L, az, dZ, d0 int32
	var d, e, f, d1, d2, d3, d4, g, fZ, d5, f0, d6 int32
	_ = e5
	ba = 0
	d7 = m.G0
	b = d7 - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = b + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d8 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	default:
		d6 = ba
	}
as:
	m.G0 = b + 16
	return d6
c:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d6 = f0
	goto as
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6535(m, l0)
	a = m.M
	goto c
b:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fZ == 0 {
		goto h
	}
	Fn6705(m, 0)
	a = m.M
	d5 = m.G1
	Fn6522(m, d5+93909, g, d5+2465)
	a = m.M
	goto h
a:
	if d == 0 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d1 {
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d2
	if d2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if f == 0 {
		g = e
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		g = e
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	goto b
i:
	az = 232
	if l == 0 {
		d = p
		e = az
		f = L
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		d = p
		e = az
		f = L
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		d = p
		e = az
		f = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = p
	e = az
	f = L
	goto a
z:
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dX {
		g = an
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dY
	if dY != 0 {
		g = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = an
	goto b
e:
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		d = B
		e = C
		f = D
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		d = B
		e = C
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = B
	e = C
	f = D
	goto a
d:
	if w == 0 {
		d = t
		e = u
		f = v
		goto a
	}
	B = t
	C = u
	D = v
	E = w
	goto e
at:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto m
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	goto c
g:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		goto h
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = dS + 1
	goto h
A:
	if s != 0 {
		goto au
	}
	g = 253
	goto b
av:
	fR = m.Env.PyObject_GetAttr(m, a8, dA)
	a = m.M
	s = fR
	goto A
aw:
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
n:
	fO = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[314])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if dB == 0 {
		goto av
	}
	fQ = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, a8, dA)
	a = m.M
	s = fQ
	goto A
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fA == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dd {
		o = a3
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd + 1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = fB
ax:
	ax = 251
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto ay
	}
	de = 0
	t = de
	u = ax
	v = de
	w = o
	goto d
C:
	cp = l2
	aS = co
D:
	switch aS {
	case 0:
		goto az
	default:
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	Fn6492(m, e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+87)))
	if fb&32 == 0 {
		goto aA
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cv
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cw {
		y = aT
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cw + 1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = fc
aB:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = m.G21
	if fd == fe {
		goto aC
	}
	J = y
	z = cv
	aq = -2147483647
	ar = bb
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	af = Fn6515(m, J, ar, aq)
	a = m.M
	if z == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	cH = 246
	aW = 0
	if af == aW {
		d = h
		e = cH
		f = aW
		goto a
	}
	cI = Fn6702(m, l0, af, b+12)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	if cI == 1 {
		goto aD
	}
	if cI != 0 {
		d = h
		e = cH
		f = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cM
	if cM != 0 {
		goto k
	}
	c8 = aX
aE:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aS = 0
	goto D
f:
	h = R
	co = 0
	goto C
G:
	an = 242
	if j == 0 {
		g = an
		goto b
	}
	eZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[315])))
	if aQ != e0 {
		goto aF
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if ci <= 1073741823 {
		goto aG
	}
	R = j
	goto f
aH:
	eY = m.Env.PyObject_GetAttr(m, aP, ce)
	a = m.M
	j = eY
	goto G
aI:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	eV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[316])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cf == 0 {
		goto aH
	}
	eX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, aP, ce)
	a = m.M
	j = eX
	goto G
r:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bM {
		i = aH
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bM + 1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = eB
aJ:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aK
	}
	d = i
	e = 235
	f = 0
	goto a
ar:
	if l2 != 0 {
		goto g
	}
	g = 254
	goto b
aq:
	if l2 != 0 {
		goto n
	}
	g = 251
	goto b
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bL
	if l2 != 0 {
		R = bK
		goto f
	}
	d = bK
	e = 248
	f = bL
	goto a
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bJ
	if l2 != 0 {
		R = bI
		goto f
	}
	d = bI
	e = 246
	f = bJ
	goto a
an:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	if l2 != 0 {
		goto aL
	}
	X = 242
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bF == 0 {
		d = x
		e = X
		f = P
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if Y == 0 {
		d = x
		e = X
		f = P
		goto a
	}
	ev = m.G75
	bG = *(*int32)(unsafe.Add(a, uint32(ev)))
	if Y == bG {
		T = x
		goto j
	}
	ew = m.G23
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.G24
	if Y == ex {
		d = x
		e = X
		f = P
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if Y == ez {
		d = x
		e = X
		f = P
		goto a
	}
	eA = Fn6559(m, Y, bG)
	a = m.M
	if eA == 0 {
		d = x
		e = X
		f = P
		goto a
	}
	T = x
	goto j
am:
	if l2 != 0 {
		goto H
	}
	g = 233
	goto b
al:
	if l2 != 0 {
		goto r
	}
	g = 232
	goto b
ak:
	d9 = m.G5
	if l2 == d9 {
		goto aM
	}
	bc = 230
	if l2 == 0 {
		g = bc
		goto b
	}
	ea = m.G1
	eb = m.G12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+57674)
	a = m.M
	g = bc
	goto b
aM:
	ed = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[317])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if be == 0 {
		goto aN
	}
	ef = m.T0[be].(func(*base.Module, int32, int32) int32)(m, aA, bd)
	a = m.M
	N = ef
aO:
	if N != 0 {
		goto aP
	}
	g = 231
	goto b
aN:
	eg = m.Env.PyObject_GetAttr(m, aA, bd)
	a = m.M
	N = eg
	goto aO
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	eh = m.G5
	if N == eh {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		l = aB
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = ei
aQ:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		L = 0
		goto i
	}
	aC = 0
	bi = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[318])))
	ek = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[319])))
	el = m.Env.PyDict_SetItem(m, p, ej, ek)
	a = m.M
	if el < aC {
		L = aC
		goto i
	}
	em = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[317])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	en = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bk == 0 {
		goto aR
	}
	eo = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, aD, bj)
	a = m.M
	F = eo
aS:
	if F == 0 {
		L = aC
		goto i
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[317])))
	es = m.Env.PyDict_SetItem(m, p, er, F)
	a = m.M
	if 0 <= es {
		goto aT
	}
	L = F
	goto i
aR:
	ep = m.Env.PyObject_GetAttr(m, aD, bj)
	a = m.M
	F = ep
	goto aS
aT:
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	et = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eu = m.G21
	if et == eu {
		goto aU
	}
	br = b + 8
	O = 0
	V = l
	bs = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	W = Fn6515(m, V, br, bs)
	a = m.M
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bz = 232
	if W == 0 {
		g = bz
		goto b
	}
	bA = Fn6702(m, l0, W, b+12)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if bA == 1 {
		goto aW
	}
	if bA != 0 {
		g = bz
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto r
aU:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bn + 1
aX:
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bo + 1
aY:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	br = b + 4
	O = aF
	V = aE
	bs = 2
	goto aV
aW:
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
aZ:
	h = x
	co = 1
	goto C
aK:
	aI = 0
	aJ = 235
	bN = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[318])))
	eD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[320])))
	eE = m.Env.PyDict_SetItem(m, k, eC, eD)
	a = m.M
	if eE < aI {
		B = i
		C = aJ
		D = aI
		E = k
		goto e
	}
	eF = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[321])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bP == 0 {
		goto a0
	}
	eH = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aK, bO)
	a = m.M
	G = eH
a1:
	if G != 0 {
		goto a2
	}
	B = i
	C = 236
	D = aI
	E = k
	goto e
a0:
	eI = m.Env.PyObject_GetAttr(m, aK, bO)
	a = m.M
	G = eI
	goto a1
a2:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[322])))
	eL = m.Env.PyDict_SetItem(m, k, eK, G)
	a = m.M
	if !(0 <= eL) {
		B = i
		C = aJ
		D = G
		E = k
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	eM = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[323])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bT == 0 {
		goto a3
	}
	eO = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, aL, bS)
	a = m.M
	H = eO
a4:
	if H != 0 {
		goto a5
	}
	B = i
	C = 237
	D = 0
	E = k
	goto e
a3:
	eP = m.Env.PyObject_GetAttr(m, aL, bS)
	a = m.M
	H = eP
	goto a4
a5:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[324])))
	eS = m.Env.PyDict_SetItem(m, k, eR, H)
	a = m.M
	if eS < 0 {
		B = i
		C = aJ
		D = H
		E = k
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = m.G21
	if eT == eU {
		goto a6
	}
	Z = i
	b0 = b + 8
	Q = 0
	b1 = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	aa = Fn6515(m, Z, b0, b1)
	a = m.M
	if Q == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	b8 = 233
	if aa == 0 {
		g = b8
		goto b
	}
	b9 = Fn6702(m, l0, aa, b+12)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if b9 == 1 {
		goto aI
	}
	if b9 != 0 {
		g = b8
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto H
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bW + 1
a8:
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bX + 1
a9:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	Z = aM
	b0 = b + 4
	Q = aN
	b1 = 2
	goto a7
W:
	if 1073741823 < aR {
		R = ao
		goto f
	}
	cn = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		R = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	R = ao
	goto f
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	if ck == 0 {
		goto ba
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if cl != 0 {
		goto bb
	}
ba:
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	e2 = m.G1
	e3 = m.G12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, e2+21777, b)
	a = m.M
	goto z
aG:
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	ao = j
	aR = cj
	goto W
bb:
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cm == 0 {
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = cm
	aR = e6
	goto W
bc:
	cp = e7
	aS = 1
	goto D
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c9 {
		goto u
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = da
	if da != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cP {
		n = aY
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cP + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = fm
be:
	at = 248
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto bf
	}
	t = h
	u = at
	v = 0
	w = n
	goto d
aC:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA + 1
bh:
	aU = 2
	aV = b + 4
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		J = ad
		z = ae
		aq = aU
		ar = aV
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		J = ad
		z = ae
		aq = aU
		ar = aV
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = ad
	z = ae
	aq = aU
	ar = aV
	goto o
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		d = h
		e = S
		f = I
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if ac == 0 {
		d = h
		e = S
		f = I
		goto a
	}
	ff = m.G75
	cy = *(*int32)(unsafe.Add(a, uint32(ff)))
	if ac == cy {
		T = h
		goto j
	}
	fg = m.G23
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.G24
	if ac == fh {
		d = h
		e = S
		f = I
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if ac == fj {
		d = h
		e = S
		f = I
		goto a
	}
	fk = Fn6559(m, ac, cy)
	a = m.M
	if fk == 0 {
		d = h
		e = S
		f = I
		goto a
	}
	T = h
	goto j
az:
	S = 242
	I = 0
	ab = Fn6729(m, h)
	a = m.M
	if ab == I {
		d = h
		e = S
		f = I
		goto a
	}
	cq = Fn6702(m, l0, ab, b+12)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	if cq == 1 {
		goto bj
	}
	if cq != 0 {
		goto bi
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto bc
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
bf:
	cQ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[318])))
	fo = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[325])))
	fp = m.Env.PyDict_SetItem(m, q, fn, fo)
	a = m.M
	if fp < 0 {
		t = h
		u = at
		v = q
		w = n
		goto d
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[326])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = m.Env.PyDict_SetItem(m, q, fr, fs)
	a = m.M
	if ft < 0 {
		t = h
		u = at
		v = q
		w = n
		goto d
	}
	cR = 0
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[327])))
	fw = m.G9
	fx = m.Env.PyDict_SetItem(m, q, fv, fw)
	a = m.M
	if fx < cR {
		t = h
		u = at
		v = q
		w = n
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fz = m.G21
	if fy == fz {
		goto bk
	}
	K = n
	A = cR
	au = -2147483647
	av = bb
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	ai = Fn6515(m, K, av, au)
	a = m.M
	if A == 0 {
		goto y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto Y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c0 {
		goto Z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c1
	if c1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	c2 = 248
	a1 = 0
	if ai == a1 {
		d = h
		e = c2
		f = a1
		goto a
	}
	c3 = Fn6702(m, l0, ai, b+12)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aa:
	if c3 == 1 {
		goto bd
	}
	if c3 != 0 {
		d = h
		e = c2
		f = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c7
	if c7 != 0 {
		goto k
	}
	c8 = a2
	goto aE
bk:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS + 1
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT + 1
bm:
	aZ = 2
	a0 = b + 4
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		K = ag
		A = ah
		au = aZ
		av = a0
		goto x
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		K = ag
		A = ah
		au = aZ
		av = a0
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	K = ag
	A = ah
	au = aZ
	av = a0
	goto x
ay:
	df = 0
	dg = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[318])))
	fD = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[325])))
	fE = m.Env.PyDict_SetItem(m, r, fC, fD)
	a = m.M
	if fE < df {
		t = df
		u = ax
		v = r
		w = o
		goto d
	}
	dh = 0
	di = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[326])))
	fG = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[328])))
	fH = m.Env.PyDict_SetItem(m, r, fF, fG)
	a = m.M
	if fH < dh {
		t = dh
		u = ax
		v = r
		w = o
		goto d
	}
	dj = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[327])))
	fK = m.G10
	fL = m.Env.PyDict_SetItem(m, r, fJ, fK)
	a = m.M
	if fL < dj {
		t = dj
		u = ax
		v = r
		w = o
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fN = m.G21
	if fM == fN {
		goto bn
	}
	a6 = 0
	do = b + 8
	dp = -2147483647
	aj = o
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	ak = Fn6515(m, aj, do, dp)
	a = m.M
	Fn6492(m, a6)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto ab
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		goto ac
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	du = 251
	if ak == 0 {
		g = du
		goto b
	}
	dv = Fn6702(m, l0, ak, b+12)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto ad
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx
	if dx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	if dv == 1 {
		goto aw
	}
	if dv != 0 {
		g = du
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dy {
		goto ae
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dz
	if dz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto n
bn:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dk {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dk + 1
bp:
	dl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dl {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl + 1
bq:
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	a6 = a5
	do = b + 4
	dp = 2
	aj = a4
	goto bo
au:
	fS = m.G9
	if s == fS {
		goto ag
	}
	fT = m.G10
	if s == fT {
		goto ag
	}
	fU = m.G5
	if s != fU {
		goto br
	}
ag:
	fV = m.G9
	dE = base.B2i32(s == fV)
bs:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto ah
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if dE == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dH + 1
bt:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	al = m.Env.PyObject_VectorcallMethod(m, fX, b+4, int32(-2147483647), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto ai
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	dL = 254
	if al == 0 {
		g = dL
		goto b
	}
	dM = Fn6702(m, l0, al, b+12)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	if dM == 1 {
		goto at
	}
	if dM != 0 {
		g = dL
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dP {
		goto g
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dQ
	if dQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto g
br:
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dC <= dD {
		dE = dD
		goto bs
	}
	d = s
	e = 253
	f = dC
	goto a
}
func Fn7922(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, f, d, k, l, n, o, b, p, e, q, g, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h == 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if i&64 == 0 {
		d = c
		goto d
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		b = f
		goto a
	}
	d = f
d:
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != k+4295 {
		b = d
		goto a
	}
	n = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = o
a:
	p = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329])))
	if 7 < e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 8 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(g+939252+e<<2+1636))) = l0
	return
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
}
func Fn8380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, b, bm, eg, ab, bn, aE, bo, aF, bp, eh, ei, aG, bq, aH, br int32
	var ac, ej, ek, el, em, en, bs, aI, aJ, bt, eo, bu, bv, aK, K, L int32
	var ep, eq, er, es, bw, t, p, aL, et, bx, eu, by, ev, ew, r, ad int32
	var aM, ex, ey, bz, bA, bB, bC, bD, c, bE, bF, ez, aN, eA, U, bG int32
	var bH, eB, eC, eD, ae, aO, af, eE, bI, eF, bJ, eG, eH, u, aP, bK int32
	var aQ, eI, eJ, aR, V, bL, bM, aS, bN, bO, eK, eL, bP, eM, aT, eN int32
	var bQ, F, W, bR, bS, bT, eO, eP, bU, bV, bW, bX, bY, bZ, aU, b0 int32
	var b1, b2, d, b3, b4, eQ, b5, eR, b6, eS, eT, w, ag, N, eU, eV int32
	var b7, b8, aV, b9, ca, eW, eX, cb, aW, cc, cd, ce, eY, cf, eZ, cg int32
	var e0, e1, v, aX, e2, e3, ch, ci, G, aY, cj, ck, cl, cm, cn, aZ int32
	var co, cp, cq, cr, e, cs, ct, e4, a0, e5, X, cu, cv, e6, e7, e8 int32
	var cw, a1, ah, ai, aj, ak, cx, cy, al, am, an, ao, ap, e9, cz, fa int32
	var cA, fb, fc, h, o, a2, cB, cC, Y, cD, a3, fd, cE, a4, O, fe int32
	var ff, fg, fh, cF, cG, fi, cH, fj, fk, cI, fl, fm, fn, fo, cJ, x int32
	var cK, cL, a5, cM, cN, a6, cO, cP, cQ, fp, cR, fq, cS, fr, fs, a7 int32
	var cT, cU, ft, q, a8, cV, cW, a9, fu, cX, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, aq, cY, cZ, ba, fG, c0, fH, c1, c2, s, bb int32
	var c3, c4, c5, fI, c6, fJ, c7, fK, fL, H, c8, c9, fM, da, db, fN int32
	var fO, dc, ar, as, dd, de, bc, df, dg, bd, dh, di, fP, dj, fQ, dk int32
	var fR, fS, I, dl, dm, fT, dn, do, fU, fV, dp, at, au, dq, dr, be int32
	var ds, dt, bf, du, dv, fW, dw, fX, dx, fY, fZ, J, dy, dz, f0, dA int32
	var dB, f1, f2, dC, av, aw, dD, dE, bg, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, bh, bi, bj, bk, bl, dN, y, z, A, B, C, D, E, dO, f int32
	var i, g, j, k, l, n, ax, dP, dQ, ay, dR, dS, dT, dU, dV, dW int32
	var dX, P, Q, R, S, T, dY, dZ, d0, d1, d2, d3, d4, d5, az, d6 int32
	var d7, aA, d8, d9, Z, aB, f3, f4, f5, aC, ea, eb, aD, ec, ed, ee int32
	var aa int32
	var f6 int64
	_, _ = el, f5
	ef = m.G0
	b = ef - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bm = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eg
	f6 = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f6
	if l3 == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto y
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto z
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 15099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 21920
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ac+104287, b)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ec {
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ed
	if ed != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
j:
	ee = m.G1
	Fn8105(m, ee+15066, 358, ee+1715)
	a = m.M
	aa = 0
g:
	m.G0 = b + 112
	return aa
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eb
	if eb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 15099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21920
	f3 = m.G12
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aB+104287, b+32)
	a = m.M
	goto e
ak:
	Z = K + 2
	goto d
al:
	Z = K + 3
	goto d
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	et = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[332])))
	eu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if by == aL {
		goto am
	}
	ev = m.T0[by].(func(*base.Module, int32, int32) int32)(m, p, bx)
	a = m.M
	r = ev
an:
	ad = 0
	if r != 0 {
		goto ao
	}
	aM = 0
	A = aM
	B = aM
	C = 359
	D = ad
	E = aM
c:
	dO = 0
	f = dO
	i = A
	g = dO
	j = B
	k = C
	l = D
	n = E
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto l
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dR {
		goto l
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS
	if dS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dT {
		goto m
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dU
	if dU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto n
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	dX = m.G1
	Fn8105(m, dX+15066, k, dX+1715)
	a = m.M
	P = i
	Q = 0
	R = j
	S = l
	T = n
A:
	if T == 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dZ
	if dZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		aa = Q
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		aa = Q
		goto g
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		aa = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aa = Q
	goto g
B:
	bs = (2 - l2) & 3
	if bs == 0 {
		aK = l2
		goto ap
	}
	aI = l2
	aJ = b + 64 + l2<<2
	bt = bs
aq:
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eo == 0 {
		Z = aI
		goto d
	}
	bu = aI + 1
	bv = bt + -1
	if bv != 0 {
		aI = bu
		aJ = aJ + 4
		bt = bv
		goto aq
	}
	aK = bu
ap:
	if uint32(l2+1) < 3 {
		goto h
	}
	K = aK
	L = b + 64 + aK<<2
ar:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if ep == 0 {
		Z = K
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if eq != 0 {
		goto as
	}
	Z = K + 1
	goto d
ah:
	em = m.G1
	en = Fn8316(m, l3, bn, b+88, b+64, l2, ab, em+15099)
	a = m.M
	if en < 0 {
		goto e
	}
	goto B
y:
	if l2 != 2 {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto h
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	eh = m.G1
	ei = Fn8316(m, l3, bn, b+88, b+64, l2, ab, eh+15099)
	a = m.M
	if ei < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto B
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bo {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bo + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto z
as:
	er = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if er == 0 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if es == 0 {
		goto al
	}
	bw = K + 4
	if bw != 2 {
		K = bw
		L = L + 16
		goto ar
	}
	goto h
am:
	ew = m.Env.PyObject_GetAttr(m, p, bx)
	a = m.M
	r = ew
	goto an
ao:
	ex = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ey = m.G27
	if ex != ey {
		goto ax
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bz + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
az:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	bF = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[333])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[334])))
	eA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aN, eA)
	a = m.M
	if U == bE {
		goto aA
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	af = U
aC:
	eE = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[335])))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bJ == 0 {
		goto aD
	}
	eG = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, p, bI)
	a = m.M
	u = eG
aE:
	aP = 360
	if u != 0 {
		goto aF
	}
	bK = aP
aG:
	aQ = 0
	A = aQ
	B = aQ
	C = bK
	D = aQ
	E = c
	goto c
b:
	A = y
	B = 0
	C = z
	D = d
	E = c
	goto c
t:
	dN = 0
	f = bh
	i = bi
	g = dN
	j = dN
	k = bj
	l = bk
	n = bl
	goto a
D:
	e9 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[336])))
	fa = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cA == 0 {
		goto aH
	}
	fb = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, ap, cz)
	a = m.M
	h = fb
aI:
	o = 362
	if h == 0 {
		y = e
		z = o
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	cD = m.Env.PyUnicode_AsEncodedString(m, e, Y, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	if cD != 0 {
		goto aJ
	}
	f = 0
	i = e
	g = h
	j = Y
	k = o
	l = d
	n = c
	goto a
i:
	bh = al
	bi = 0
	bj = am
	bk = an
	bl = ao
	goto t
aK:
	al = u
	am = aP
	an = 0
	ao = c
	goto i
F:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		al = ah
		am = aj
		an = ad
		ao = ak
		goto i
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		al = ah
		am = aj
		an = ad
		ao = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	al = ah
	am = aj
	an = ad
	ao = ak
	goto i
ax:
	bA = m.Env.PyObject_Str(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		goto az
	}
	bB = 0
	ah = bB
	ai = r
	aj = 359
	ak = bB
	goto F
aF:
	eI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eJ = m.G21
	if eI != eJ {
		goto aL
	}
	aR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	V = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bL + 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	bN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bN {
		goto G
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO
	if bO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	eK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	eL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[337])))
	if bP == 0 {
		goto aO
	}
	F = bP
	W = V
	bR = b + 88
	bS = 2
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bT + 1
aQ:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eP = m.Env.PyObject_Vectorcall(m, eO, bR, bS, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	if W == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
J:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d != 0 {
		goto aR
	}
	b3 = 0
	A = b2
	B = b3
	C = aP
	D = b3
	E = c
	goto c
aA:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bH, eC)
	a = m.M
	if eD != 0 {
		goto aS
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	A = ae
	B = ae
	C = 360
	D = ae
	E = c
	goto c
K:
	aO = Fn8112(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	if aO != 0 {
		af = aO
		goto aC
	}
	bK = 360
	goto aG
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aD:
	eH = m.Env.PyObject_GetAttr(m, p, bI)
	a = m.M
	u = eH
	goto aE
aO:
	ah = u
	ai = V
	aj = 360
	ak = c
	goto F
aL:
	eM = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	eN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[337])))
	if bQ == aT {
		goto aK
	}
	F = bQ
	W = aT
	bR = b + 92
	bS = -2147483647
	goto aP
aR:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	eQ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[335])))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if b6 == b4 {
		goto aT
	}
	eS = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, p, b5)
	a = m.M
	w = eS
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ag = 0
	N = 361
	if w == ag {
		y = ag
		z = N
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eV = m.G27
	if eU != eV {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b7 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
aX:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
L:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[338])))
	cb = Fn8381(m, b+104, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	if cb == 0 {
		y = ag
		z = N
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	eY = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[332])))
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cg == ce {
		goto aY
	}
	e0 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, p, cf)
	a = m.M
	v = e0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aX = 0
	if v == aX {
		y = aX
		z = N
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e3 = m.G27
	if e2 != e3 {
		goto a0
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		G = v
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
	G = v
N:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
O:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = Fn8381(m, b+108, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	if cm != 0 {
		goto a1
	}
	cn = 0
	f = cn
	i = cl
	g = G
	j = cn
	k = N
	l = d
	n = c
	goto a
aT:
	eT = m.Env.PyObject_GetAttr(m, p, b5)
	a = m.M
	w = eT
	goto aU
aV:
	b8 = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if b8 == 0 {
		y = ag
		z = N
		goto b
	}
	goto aX
aY:
	e1 = m.Env.PyObject_GetAttr(m, p, cf)
	a = m.M
	v = e1
	goto aZ
a0:
	ci = m.Env.PyObject_Str(m, v)
	a = m.M
	if ci == 0 {
		y = aX
		z = N
		goto b
	}
	G = ci
	goto N
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		goto Q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cr
	if cr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[333])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[339])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a0, e5)
	a = m.M
	if X == cs {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	ap = X
	goto D
a2:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto R
	}
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cv, e7)
	a = m.M
	if e8 != 0 {
		goto a4
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	A = e
	B = cw
	C = 362
	D = d
	E = c
	goto c
R:
	a1 = Fn8112(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	if a1 != 0 {
		ap = a1
		goto D
	}
	A = e
	B = 0
	C = 362
	D = d
	E = c
	goto c
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aH:
	fc = m.Env.PyObject_GetAttr(m, ap, cz)
	a = m.M
	h = fc
	goto aI
aJ:
	a3 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a3 == 0 {
		f = 0
		i = e
		g = h
		j = Y
		k = o
		l = d
		n = c
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = fd
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	a4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	if a4 == 0 {
		f = 0
		i = e
		g = h
		j = cE
		k = o
		l = d
		n = c
		goto a
	}
	O = 0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[340])))
	fg = m.G10
	fh = m.Env.PyDict_SetItem(m, a4, ff, fg)
	a = m.M
	if !(O <= fh) {
		f = 0
		i = e
		g = h
		j = O
		k = o
		l = d
		n = c
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fi)+64))
	if cH == 0 {
		goto a5
	}
	fj = m.G1
	fk = m.Env.Py_EnterRecursiveCall(m, fj+11065)
	a = m.M
	if fk == 0 {
		goto a6
	}
	f = 0
	i = e
	g = h
	j = O
	k = o
	l = d
	n = c
	goto a
S:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	fp = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[341])))
	fq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cS == cQ {
		goto a7
	}
	fr = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, x, cR)
	a = m.M
	a7 = fr
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	if a7 == 0 {
		bh = x
		bi = e
		bj = o
		bk = d
		bl = c
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	q = Fn8096(m, ft, b+88|4, -2147483648)
	a = m.M
	if q == 0 {
		y = e
		z = o
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fu = m.G27
	if a9 != fu {
		goto a9
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cX + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
bb:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto Y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	fG = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	c1 = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	s = Fn8373(m, b+88, 3, fH+c1, c2<<25>>31+int32(uint32(c2)>>(uint(c1)%32))&7)
	a = m.M
	if s == 0 {
		y = e
		z = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Z:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	fI = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[343])))
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c7 == c5 {
		goto bc
	}
	fK = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, t, c6)
	a = m.M
	H = fK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	c8 = 364
	if H == 0 {
		A = e
		B = s
		C = c8
		D = d
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		da = H
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c9 + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	da = fM
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	db = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[345])))
	dc = 0
	ar = m.Env.PyObject_VectorcallMethod(m, fO, b+76, int32(-2147483645), dc)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == dc {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aa:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if ar != 0 {
		goto bf
	}
	f = 0
	i = e
	g = bd
	j = s
	k = c8
	l = d
	n = c
	goto a
a5:
	cJ = m.Env.PyObject_Call(m, h, cG, cF)
	a = m.M
	if cJ != 0 {
		x = cJ
		goto S
	}
	f = 0
	i = e
	g = h
	j = O
	k = o
	l = d
	n = c
	goto a
a6:
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, h, cG, cF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cI != 0 {
		x = cI
		goto S
	}
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl != 0 {
		f = 0
		i = e
		g = h
		j = O
		k = o
		l = d
		n = c
		goto a
	}
	fm = m.G1
	fn = m.G19
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetString(m, fo, fm+43629)
	a = m.M
	f = 0
	i = e
	g = h
	j = O
	k = o
	l = d
	n = c
	goto a
a7:
	fs = m.Env.PyObject_GetAttr(m, x, cR)
	a = m.M
	a7 = fs
	goto a8
a9:
	fv = m.G28
	if a9 != fv {
		goto bg
	}
	fw = m.G28
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aq = fy
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	if aq == 0 {
		bh = q
		bi = e
		bj = o
		bk = d
		bl = c
		goto t
	}
	goto bb
bg:
	fz = m.G29
	if a9 == fz {
		fA = m.G29
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		aq = fC
		goto ab
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[346])))
	fF = m.Env.PyObject_Format(m, q, fE)
	a = m.M
	aq = fF
	goto ab
bc:
	fL = m.Env.PyObject_GetAttr(m, t, c6)
	a = m.M
	H = fL
	goto bd
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	fP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[343])))
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if dk == 0 {
		goto bh
	}
	fR = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, t, dj)
	a = m.M
	I = fR
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	dl = 365
	if I != 0 {
		goto bj
	}
	f = 0
	i = e
	g = bd
	j = s
	k = dl
	l = d
	n = c
	goto a
bh:
	fS = m.Env.PyObject_GetAttr(m, t, dj)
	a = m.M
	I = fS
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dm {
		dn = I
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dm + 1
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dn = fT
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	do = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[345])))
	dp = 0
	at = m.Env.PyObject_VectorcallMethod(m, fV, b+76, int32(-2147483645), dp)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == dp {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ad:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	if at == 0 {
		f = 0
		i = e
		g = bf
		j = s
		k = dl
		l = d
		n = c
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	fW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[343])))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dx == 0 {
		goto bl
	}
	fY = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, t, dw)
	a = m.M
	J = fY
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	dy = 366
	if J != 0 {
		goto bn
	}
	f = 0
	i = e
	g = bf
	j = s
	k = dy
	l = d
	n = c
	goto a
bl:
	fZ = m.Env.PyObject_GetAttr(m, t, dw)
	a = m.M
	J = fZ
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		dA = J
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dz + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dA = f0
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	dB = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[345])))
	dC = 0
	av = m.Env.PyObject_VectorcallMethod(m, f2, b+76, int32(-2147483645), dC)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == dC {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	if av == 0 {
		f = 0
		i = e
		g = dH
		j = s
		k = dy
		l = d
		n = c
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto ag
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	dK = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < dL {
		P = e
		Q = dK
		R = s
		S = d
		T = c
		goto A
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL + 1
	P = e
	Q = dM
	R = s
	S = d
	T = c
	goto A
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, d8, b, d9, a1, a2, bC, a3, ea, eb, N, aC, ec, ed, ee, aD int32
	var bD, c, a4, ef, eg, d, bE, aE, eh, ei, ej, bF, bG, ek, bH, el int32
	var bI, em, en, n, bJ, bK, bL, bM, eo, a5, ep, ah, bN, bO, eq, er int32
	var es, bP, ad, bQ, et, eu, f, bR, bS, bT, bU, bV, bW, bX, ev, bY int32
	var ew, bZ, ex, ey, O, b0, ai, b1, b2, b3, b4, ez, a6, eA, aj, b5 int32
	var b6, b7, eB, eC, eD, a7, eE, ak, a8, b8, b9, eF, ca, eG, cb, eH int32
	var eI, ae, aF, eJ, eK, e, cc, cd, ce, cf, a9, eL, cg, eM, ch, eN int32
	var eO, i, eP, ci, eQ, cj, eR, eS, k, ck, eT, eU, eV, eW, cl, cm int32
	var P, cn, eX, co, eY, cp, eZ, e0, r, al, ba, h, bb, e1, cq, cr int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, af, bc, fd, fe, bd int32
	var cs, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, aG, ct, o, p int32
	var be, fq, cu, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, aH, s int32
	var bf, fC, cv, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, aI, t int32
	var am, fO, fP, fQ, fR, fS, cw, fT, fU, fV, fW, cx, aJ, aK, aL, aM int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, bg, q, u, v, w, fX, cP, fY, cQ, fZ, f0, ag, cR, cS, f1 int32
	var f2, cT, f3, cU, f4, f5, x, f6, cV, f7, cW, f8, f9, cX, cY, cZ int32
	var c0, c1, ga, c2, gb, c3, gc, gd, g, bh, c4, ge, c5, gf, c6, gg int32
	var gh, j, gi, gj, c7, gk, c8, gl, c9, da, db, gm, dc, dd, de, gn int32
	var df, gp, dg, dh, di, dj, dk, gq, dl, gr, dm, gs, dn, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, bi, bj, an, gD, bk, aN, do, y, dp int32
	var dq, gE, gF, l, dr, ds, dt, du, dv, gG, dw, gH, dx, gI, gJ, dy int32
	var dz, bl, dA, dB, dC, dD, aO, dE, dF, dG, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, aP, bw, bx, by, bz, bA, dH, dI, aQ, aR, aS, dJ int32
	var Q, R, S, T, U, dK, ao, V, W, X, Y, Z, aa, ab, ac, dL int32
	var dM, ap, aq, ar, as, at, au, av, aT, aU, aV, aW, aX, aY, aZ, dN int32
	var dO, z, A, B, C, D, E, dP, dQ, aw, ax, ay, az, aA, dR, dS int32
	var F, G, H, I, J, K, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, L, a0, d5, d6, d7, aB int32
	var gK int64
	_, _, _ = ee, ej, gB
	bB = 0
	d8 = m.G0
	b = d8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	d9 = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gK
	if l3 == bB {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto a
	}
	if a1 == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE + 36978
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE + 104833
	eh = m.G12
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aE+104287, b+16)
	a = m.M
a:
	d7 = m.G1
	Fn9364(m, d7+36962, 82, d7+2775)
	a = m.M
	aB = 0
h:
	m.G0 = b + 144
	return aB
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 == 0 {
		aB = L
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d5 {
		aB = L
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d6
	if d6 != 0 {
		aB = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aB = L
	goto h
aq:
	ek = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[351])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bI == 0 {
		goto ar
	}
	em = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	n = em
as:
	bJ = 90
	if n != 0 {
		goto at
	}
	bK = 0
	aQ = bK
	aR = bK
	aS = bJ
p:
	dJ = 0
	Q = aQ
	R = aR
	S = aS
	T = dJ
	U = dJ
b:
	dK = m.G1
	Fn9364(m, dK+36962, S, dK+2775)
	a = m.M
	F = Q
	G = 0
	H = R
	I = 0
	J = T
	K = U
i:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if F == 0 {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if H == 0 {
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		goto r
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dY
	if dY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dZ {
		goto s
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d0
	if d0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto t
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d2
	if d2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if G == 0 {
		L = I
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		L = I
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		L = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	L = I
	goto d
au:
	if N == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a
u:
	a4 = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[350])))
	d = Fn9353(m, eg, a4, a4)
	a = m.M
	if d != 0 {
		goto aq
	}
	bE = m.G1
	Fn9364(m, bE+36962, 84, bE+2775)
	a = m.M
	L = a4
	goto d
x:
	if l2 != 1 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	c = aD
	goto u
y:
	a3 = 0
	ea = m.G1
	eb = Fn9426(m, l3, l1+l2<<2, b+96, a3, b+80, l2, a1, ea+36978, a3)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eb < a3 {
		goto au
	}
	if l2 != 0 {
		c = N
		goto u
	}
	if N != 0 {
		c = N
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC + 36978
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC + 104833
	ec = m.G12
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, aC+104287, b+48)
	a = m.M
	goto a
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	goto y
ar:
	en = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	n = en
	goto as
e:
	dR = m.G1
	Fn9364(m, dR+36962, az, dR+2775)
	a = m.M
	dS = 0
	F = aw
	G = dS
	H = ax
	I = dS
	J = ay
	K = aA
	goto i
f:
	if E == 0 {
		aw = z
		ax = A
		ay = B
		az = C
		aA = D
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		aw = z
		ax = A
		ay = B
		az = C
		aA = D
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		aw = z
		ax = A
		ay = B
		az = C
		aA = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aw = z
	ax = A
	ay = B
	az = C
	aA = D
	goto e
A:
	dN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dN {
		z = aT
		A = aU
		B = aV
		C = aW
		D = aX
		E = aY
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dO
	if dO != 0 {
		z = aT
		A = aU
		B = aV
		C = aW
		D = aX
		E = aY
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	z = aT
	A = aU
	B = aV
	C = aW
	D = aX
	E = aY
	goto f
j:
	if av == 0 {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = au
		goto f
	}
	aT = ap
	aU = aq
	aV = ar
	aW = as
	aX = at
	aY = au
	aZ = av
	goto A
g:
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		ap = V
		aq = X
		ar = Y
		as = Z
		at = aa
		au = ab
		av = ac
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		ap = V
		aq = X
		ar = Y
		as = Z
		at = aa
		au = ab
		av = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ap = V
	aq = X
	ar = Y
	as = Z
	at = aa
	au = ab
	av = ac
	goto j
B:
	ao = 0
	V = ao
	W = n
	X = ao
	Y = ao
	Z = 90
	aa = ao
	ab = ao
	ac = n
	goto g
at:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bL + 1
ax:
	bM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[352])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[353])))
	ep = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eo, a5, ep)
	a = m.M
	if ah == 0 {
		goto ay
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		ad = ah
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN + 1
	ad = ah
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bQ = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	f = m.Env.PyObject_VectorcallMethod(m, eu, b+96, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto E
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	if bU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bX = 0
	if f != 0 {
		goto az
	}
	aQ = 0
	aR = bX
	aS = bJ
	goto p
ay:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aA
	}
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bO, er)
	a = m.M
	if es == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bP = Fn9367(m, a5)
	a = m.M
	if bP == 0 {
		goto B
	}
	ad = bP
	goto C
az:
	ev = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[356])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bZ == 0 {
		goto aB
	}
	ex = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, bY)
	a = m.M
	O = ex
aC:
	if O != 0 {
		goto aD
	}
	aQ = f
	aR = bX
	aS = 91
	goto p
aB:
	ey = m.Env.PyObject_GetAttr(m, d, bY)
	a = m.M
	O = ey
	goto aC
aD:
	b0 = m.Env.PyObject_IsInstance(m, f, O)
	a = m.M
	if b0 != -1 {
		goto aE
	}
	ai = 0
	bn = ai
	bo = O
	bp = ai
	bq = 91
	br = ai
	bs = ai
	bt = ai
G:
	bu = 0
	bv = bn
	aP = bo
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = bt
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if bu != 0 {
		V = f
		W = bu
		X = bv
		Y = bw
		Z = bx
		aa = by
		ab = bz
		ac = bA
		goto g
	}
	ap = f
	aq = bv
	ar = bw
	as = bx
	at = by
	au = bz
	av = bA
	goto j
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if b0 == 0 {
		goto aG
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
aH:
	bm = 0
	F = f
	G = bm
	H = 0
	I = f
	J = bm
	K = bm
	goto i
aG:
	b4 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[352])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[353])))
	eA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a6, eA)
	a = m.M
	if aj == 0 {
		goto aI
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b5 < 1073741824 {
		goto aJ
	}
	if f == aj {
		goto v
	}
J:
	bg = 0
	q = f
	u = bg
	v = bg
	w = bg
aK:
	fX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[357])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cQ == 0 {
		goto aL
	}
	fZ = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	ag = fZ
aM:
	if ag != 0 {
		goto aN
	}
	aw = q
	ax = u
	ay = v
	az = 106
	aA = w
	goto e
K:
	aQ = f
	aR = 0
	aS = 94
	goto p
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
aO:
	eF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[360])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cb == 0 {
		goto aP
	}
	eH = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	ae = eH
aQ:
	if ae != 0 {
		goto aR
	}
	aF = 0
	aT = f
	aU = aF
	aV = aF
	aW = 95
	aX = aF
	aY = aF
	aZ = d
	goto A
L:
	if 1073741823 < a8 {
		goto M
	}
	b8 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8
	if b8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	if f != ak {
		goto J
	}
	goto v
aI:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aS
	}
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b7, eC)
	a = m.M
	if eD == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	a7 = Fn9367(m, a6)
	a = m.M
	if a7 == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a7)))
	ak = a7
	a8 = eE
	goto L
aJ:
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	ak = aj
	a8 = b6
	goto L
M:
	if f != ak {
		goto J
	}
	goto v
aP:
	eI = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	ae = eI
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	e = m.Env.PyObject_VectorcallMethod(m, eK, b+96, int32(-2147483646), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	a9 = 0
	if e != 0 {
		goto aT
	}
	cN = 0
	cO = 95
aU:
	Q = f
	R = cN
	S = cO
	T = 0
	U = a9
	goto b
aT:
	eL = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[362])))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if ch == 0 {
		goto aV
	}
	eN = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	i = eN
aW:
	if i != 0 {
		goto aX
	}
	cN = e
	cO = 96
	goto aU
aV:
	eO = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	i = eO
	goto aW
aX:
	eP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[363])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cj == 0 {
		goto aY
	}
	eR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	k = eR
aZ:
	ck = 97
	if k == 0 {
		Q = f
		R = e
		S = ck
		T = i
		U = a9
		goto b
	}
	eT = m.G9
	if k == eT {
		goto P
	}
	eU = m.G10
	if k == eU {
		goto P
	}
	eV = m.G5
	if k != eV {
		goto a0
	}
P:
	eW = m.G9
	cm = base.B2i32(k == eW)
a1:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if cm != 0 {
		goto a2
	}
	if 1073741823 < P {
		goto Q
	}
	cn = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	eX = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[362])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cp == 0 {
		goto a3
	}
	eZ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	r = eZ
a4:
	if r == 0 {
		Q = f
		R = e
		S = ck
		T = i
		U = a9
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	if al == 1073741823 {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al == 0 {
		ba = r
		goto R
	}
	h = r
c:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e1 = m.G27
	if bb != e1 {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		o = e
		p = e
		goto S
	}
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	bd = cr
	cs = e
a6:
	if 1073741823 < bd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bd + 1
a7:
	o = cs
	p = e
S:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fq = m.G27
	if be != fq {
		goto a8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		s = i
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cu + 1
	s = i
T:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fC = m.G27
	if bf != fC {
		goto a9
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		t = h
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cv + 1
	t = h
U:
	am = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	cw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	fT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	cy = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = Fn9435(m, b+96, 9, fT+fU+fV+fW+328, cx<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cx)>>(uint(aL)%32))&aM|(cw<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cw)>>(uint(aL)%32))&aM)|(cy<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cy)>>(uint(aL)%32))&aM)|(cz<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cz)>>(uint(aL)%32))&aM))
	a = m.M
	if cA != 0 {
		goto ba
	}
	cB = t
	cC = 98
bb:
	bu = cB
	bv = e
	aP = o
	bw = i
	bx = cC
	by = h
	bz = p
	bA = s
	goto aF
aY:
	eS = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	k = eS
	goto aZ
a0:
	cl = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto a1
	}
	z = f
	A = e
	B = i
	C = 97
	D = 0
	E = k
	goto f
R:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	h = ba
	goto c
a2:
	if 1073741823 < P {
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	if P == 1073741823 {
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		h = k
		goto c
	}
	ba = k
	goto R
a3:
	e0 = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	r = e0
	goto a4
bc:
	ff = m.G28
	if bc != ff {
		goto bd
	}
	fg = m.G28
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+44))
	fi = m.T0[fh].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aG = fi
V:
	if aG != 0 {
		o = af
		p = aG
		goto S
	}
	ct = 0
	bn = e
	bo = af
	bp = i
	bq = 100
	br = h
	bs = ct
	bt = ct
	goto G
a5:
	e2 = m.G28
	if bb != e2 {
		goto be
	}
	e3 = m.G28
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	af = e5
W:
	if af != 0 {
		goto bf
	}
	Q = f
	R = e
	S = 99
	T = i
	U = h
	goto b
be:
	e6 = m.G29
	if bb == e6 {
		e7 = m.G29
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)+44))
		e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		af = e9
		goto W
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[369])))
	fc = m.Env.PyObject_Format(m, e, fb)
	a = m.M
	af = fc
	goto W
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = m.G27
	if bc != fd {
		goto bc
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = fe
	cs = af
	goto a6
bd:
	fj = m.G29
	if bc == fj {
		fk = m.G29
		fl = *(*int32)(unsafe.Add(a, uint32(fk)+44))
		fm = m.T0[fl].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aG = fm
		goto V
	}
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[369])))
	fp = m.Env.PyObject_Format(m, e, fo)
	a = m.M
	aG = fp
	goto V
a8:
	fr = m.G28
	if be != fr {
		goto bg
	}
	fs = m.G28
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+44))
	fu = m.T0[ft].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aH = fu
X:
	if aH != 0 {
		s = aH
		goto T
	}
	bn = e
	bo = o
	bp = i
	bq = 101
	br = h
	bs = p
	bt = 0
	goto G
bg:
	fv = m.G29
	if be == fv {
		fw = m.G29
		fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
		fy = m.T0[fx].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aH = fy
		goto X
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[369])))
	fB = m.Env.PyObject_Format(m, i, fA)
	a = m.M
	aH = fB
	goto X
ba:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto ab
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	q = cA
	u = e
	v = i
	w = h
	goto aK
a9:
	fD = m.G28
	if bf != fD {
		goto bh
	}
	fE = m.G28
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+44))
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aI = fG
ad:
	if aI != 0 {
		t = aI
		goto U
	}
	cB = 0
	cC = 102
	goto bb
bh:
	fH = m.G29
	if bf == fH {
		fI = m.G29
		fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
		fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aI = fK
		goto ad
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[369])))
	fN = m.Env.PyObject_Format(m, h, fM)
	a = m.M
	aI = fN
	goto ad
aL:
	f0 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	ag = f0
	goto aM
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	f1 = m.G5
	if ag != f1 {
		goto k
	}
	f2 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[370])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cU == 0 {
		goto bi
	}
	f4 = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, d, cT)
	a = m.M
	x = f4
bj:
	if x != 0 {
		goto bk
	}
	Q = q
	R = u
	S = 107
	T = v
	U = w
	goto b
af:
	dE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ag:
	dG = m.G1
	Fn9364(m, dG+36962, dD, dG+2775)
	a = m.M
	F = q
	G = dC
	H = u
	I = 0
	J = v
	K = w
	goto i
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
bl:
	ga = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[357])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c3 == 0 {
		goto bm
	}
	gc = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	g = gc
bn:
	bh = 108
	if g != 0 {
		goto bo
	}
	c4 = 0
	V = q
	W = d
	X = u
	Y = v
	Z = bh
	aa = w
	ab = c4
	ac = c4
	goto g
bi:
	f5 = m.Env.PyObject_GetAttr(m, d, cT)
	a = m.M
	x = f5
	goto bj
bk:
	f6 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[357])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if cW == 0 {
		goto bp
	}
	f8 = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, c, cV, x)
	a = m.M
	cX = f8
bq:
	cY = 0
	if cY <= cX {
		goto br
	}
	dC = cY
	dD = 107
	aO = x
	goto af
bp:
	f9 = m.Env.PyObject_SetAttr(m, c, cV, x)
	a = m.M
	cX = f9
	goto bq
br:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto k
bm:
	gd = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	g = gd
	goto bn
bo:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[358])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto bs
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	j = gg
bt:
	if j != 0 {
		goto bu
	}
	V = q
	W = d
	X = u
	Y = v
	Z = bh
	aa = w
	ab = 0
	ac = g
	goto g
bs:
	gh = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	j = gh
	goto bt
bu:
	gi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gj = m.G28
	if gi != gj {
		goto bv
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gk = m.G28
	if c7 != gk {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(c8) {
		goto bw
	}
	gl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c9 = gl * (1 - c8&3)
	if c9 != 0 {
		goto bx
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		an = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = da + 1
	an = j
l:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = gD
	aN = an
by:
	if 1073741823 < bk {
		y = aN
		goto m
	}
	do = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		y = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	y = aN
m:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	l = m.Env.PyObject_VectorcallMethod(m, gF, b+84, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	if l != 0 {
		goto bz
	}
	Q = q
	R = u
	S = 108
	T = v
	U = w
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	bk = bj
	aN = g
	goto by
n:
	V = q
	W = d
	X = u
	Y = v
	Z = bh
	aa = w
	ab = j
	ac = g
	goto g
al:
	if bi != 0 {
		an = bi
		goto l
	}
	goto n
bv:
	gC = m.Env.PyNumber_Or(m, g, j)
	a = m.M
	bi = gC
	goto al
w:
	dj = *(*int32)(unsafe.Add(a, uint32(c7)+48))
	if dj == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+60))
	if dk == 0 {
		goto o
	}
	gq = m.G37
	dl = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, g, j)
	a = m.M
	if gq != dl {
		bi = dl
		goto al
	}
	gr = m.G37
	dm = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < dm {
		goto o
	}
	gs = m.G37
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = dn
	if dn != 0 {
		goto o
	}
	gt = m.G37
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 124
	gu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gv
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 84
	gz = m.G12
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, gy+104678, b)
	a = m.M
	goto n
am:
	gp = m.G28
	dg = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	if dg == 0 {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+60))
	if dh == 0 {
		goto w
	}
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, g, j)
	a = m.M
	if di != 0 {
		an = di
		goto l
	}
	goto n
bw:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if gn&1 == 0 {
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if df <= 1073741823 {
		goto bA
	}
	y = g
	goto m
bx:
	db = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(db) {
		goto am
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dc = gm * (1 - db&3)
	if dc != 0 {
		goto bB
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if dd <= 1073741823 {
		goto bC
	}
	y = g
	goto m
bB:
	de = m.Env.PyLong_FromSsize_t(m, dc|c9)
	a = m.M
	if de != 0 {
		an = de
		goto l
	}
	goto n
bC:
	bj = dd + 1
	goto ak
bA:
	bj = df + 1
	goto ak
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dv + 1
bD:
	gG = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[354])))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if dx == 0 {
		goto bE
	}
	gI = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, c, dw, l)
	a = m.M
	dy = gI
bF:
	if 0 <= dy {
		goto bG
	}
	dC = l
	dD = 108
	aO = l
	goto af
bE:
	gJ = m.Env.PyObject_SetAttr(m, c, dw, l)
	a = m.M
	dy = gJ
	goto bF
bG:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto an
	}
	bl = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		dB = bl
		goto bH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA
bH:
	*(*int32)(unsafe.Add(a, uint32(l))) = dB + 1
an:
	F = q
	G = l
	H = u
	I = l
	J = v
	K = w
	goto i
}
func Fn9824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dZ, b, a6, T, ax, ay, a7, az, a8, aA, a9, d0, d1, ba, U int32
	var bb, aB, bc, V, bd, aC, d2, W, d3, d4, d5, X, be, bf, Y, bg int32
	var bh, Z, bi, aD, aE, aF, bj, aa, bk, aG, ab, bl, f, d, c, ac int32
	var d6, bm, d7, bn, d8, B, d9, bo, bp, bq, ea, eb, ec, ad, br, bs int32
	var ae, bt, bu, bv, ed, g, ee, ef, eg, eh, bw, bx, by, bz, ei, bA int32
	var ej, bB, ek, el, em, en, bC, eo, bD, ep, bE, eq, er, h, bF, es int32
	var et, eu, ev, bG, bH, bI, bJ, ew, bK, ex, bL, ey, ez, eA, eB, bM int32
	var aH, eC, bN, eD, bO, eE, eF, i, bP, bQ, aI, eG, eH, af, bR, aJ int32
	var bS, bT, bU, bV, bW, eI, bX, eJ, bY, eK, eL, j, aK, eM, eN, eO int32
	var eP, bZ, b0, b1, b2, eQ, eR, eS, eT, b3, b4, eU, b5, eV, b6, eW int32
	var eX, k, eY, eZ, e0, e1, b7, b8, b9, ca, t, e2, aL, u, e3, cb int32
	var aM, cc, aN, cd, e4, v, w, x, ce, e5, cf, e6, cg, e7, e8, C int32
	var e9, fa, aO, aP, ch, ci, cj, ck, cl, D, N, cm, ag, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aQ, fb, q int32
	var o, fc, cD, fd, fe, ff, fg, fh, cE, aR, cF, aS, aT, cG, cH, aU int32
	var cI, fi, O, cJ, fj, aV, cK, cL, ah, cM, cN, r, s, E, ai, cO int32
	var cP, cQ, p, aW, fk, cR, cS, aX, cT, P, cU, aY, cV, F, G, aZ int32
	var fl, cW, fm, cX, fn, fo, l, fp, fq, fr, fs, cY, cZ, c0, c1, ft int32
	var fu, fv, fw, c2, c3, c4, fx, c5, fy, c6, fz, fA, n, fB, fC, fD int32
	var fE, c7, c8, c9, da, H, fF, a0, y, fG, db, a1, dc, a2, dd, fH int32
	var aj, ak, al, de, fI, df, fJ, dg, fK, fL, I, fM, fN, a3, a4, dh int32
	var di, dj, dk, J, Q, dl, dm, am, dn, do, dp, dq, dr, ds, dt, fO int32
	var fP, fQ, an, du, dv, dw, dx, dy, dz, ao, dA, dB, dC, dD, dE, dF int32
	var K, ap, aq, fR, fS, ar, dG, dH, dI, dJ, dK, dL, dM, as, at, fT int32
	var a5, fU, fV, z, A, dN, dO, e, dP, dQ, dR, dS, L, au, dT, dU int32
	var av, dV, dW, aw, dX, dY, R int32
	var fW, fX int64
	_, _, _, _ = d5, d9, ec, fS
	S = 0
	dZ = m.G0
	b = dZ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = m.G1
	fW = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fX
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == S {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto m
	}
	if ax == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 34184
	d9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	bo = B + 5130
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	if l2 < 1 {
		goto au
	}
	bp = 3
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	if l2 < 1 {
		goto aw
	}
	bq = B + 21920
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	ea = m.G12
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, B+104287, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	bv = m.G1
	Fn9652(m, bv+34154, 509, bv+2501)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
K:
	if g != 0 {
		goto ay
	}
	e = 510
a:
	dP = m.G1
	Fn9652(m, dP+34154, e, dP+2501)
	a = m.M
	L = 0
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dT {
		goto p
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dU
	if dU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		R = L
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dX {
		R = L
		goto e
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dY
	if dY != 0 {
		R = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	R = L
	goto e
az:
	ed = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	g = ed
	goto K
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	d6 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[373])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bn == ac {
		goto az
	}
	d8 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	g = d8
	goto K
G:
	switch l2 + -1 {
	case 0:
		aD = 0
		aE = S
		goto M
	case 1:
		bh = S
		goto N
	case 2:
		goto aA
	default:
		goto ar
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
H:
	d0 = m.G1
	d1 = Fn9778(m, l3, l1+l2<<2, b+64, b+88, l2, ax, d0+34184)
	a = m.M
	if d1 < 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba != 0 {
		aB = ba
		goto aB
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	aB = U
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc != 0 {
		aC = bc
		goto aD
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	aC = V
aD:
	if l2 != 0 {
		f = aB
		d = aC
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d2 != 0 {
		f = aB
		d = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 34184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104833
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, W+104287, b+32)
	a = m.M
	goto m
I:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	goto H
J:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	goto I
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	goto J
M:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	if aD != 0 {
		aG = aD
		goto aJ
	}
	aa = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bk + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	aG = aa
aJ:
	if aE != 0 {
		f = aG
		d = aE
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	f = aG
	d = ab
	goto f
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	aD = Z
	aE = bh
	goto M
aA:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	bh = Y
	goto N
as:
	bo = B + 5883
	goto at
au:
	bp = 1
	goto av
aw:
	bq = B + 104833
	goto ax
b:
	dQ = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < dR {
		L = dQ
		goto L
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = dR + 1
	L = dS
	goto L
ay:
	ee = m.G9
	if g == ee {
		goto O
	}
	ef = m.G10
	if g == ef {
		goto O
	}
	eg = m.G5
	if g != eg {
		goto aO
	}
O:
	eh = m.G9
	bx = base.B2i32(g == eh)
aP:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if bx != 0 {
		goto b
	}
	ei = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[373])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bB == 0 {
		goto aQ
	}
	ek = m.G9
	el = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, ek)
	a = m.M
	bC = el
aR:
	if 0 <= bC {
		goto aS
	}
	e = 511
	goto a
g:
	if A == 0 {
		e = z
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		e = z
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = z
	goto a
aO:
	bw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aP
	}
	z = 510
	A = g
	goto g
aQ:
	em = m.G9
	en = m.Env.PyObject_SetAttr(m, c, bA, em)
	a = m.M
	bC = en
	goto aR
aS:
	eo = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[374])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bE == 0 {
		goto aT
	}
	eq = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	h = eq
aU:
	bF = 513
	if h != 0 {
		goto aV
	}
	r = bF
	s = 0
h:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	if s == ai {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aW
	if p == aW {
		goto aW
	}
	fk = m.G5
	if p != fk {
		goto aX
	}
aW:
	if p == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	cV = 0
	F = cV
	G = cV
	aZ = aW
aY:
	Fn9653(m, E, b+100, b+104, b+108)
	a = m.M
	fl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[375])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cX == 0 {
		goto aZ
	}
	fn = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	l = fn
a0:
	if l == 0 {
		goto Q
	}
	fp = m.G9
	if l == fp {
		goto R
	}
	fq = m.G10
	if l == fq {
		goto R
	}
	fr = m.G5
	if l != fr {
		goto a1
	}
R:
	fs = m.G9
	cZ = base.B2i32(l == fs)
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if cZ == 0 {
		goto t
	}
	ft = m.G9
	if f == ft {
		goto T
	}
	fu = m.G10
	if f == fu {
		goto T
	}
	fv = m.G5
	if f != fv {
		goto a3
	}
T:
	fw = m.G9
	c4 = base.B2i32(f == fw)
a4:
	if c4 == 0 {
		goto a5
	}
	fx = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[376])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if c6 == 0 {
		goto a6
	}
	fz = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	n = fz
a7:
	if n == 0 {
		goto Q
	}
	fB = m.G9
	if n == fB {
		goto U
	}
	fC = m.G10
	if n == fC {
		goto U
	}
	fD = m.G5
	if n != fD {
		goto a8
	}
U:
	fE = m.G9
	c8 = base.B2i32(n == fE)
a9:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if c8 != 0 {
		goto t
	}
a5:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a0 = fF
ba:
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	if y == 0 {
		goto bb
	}
	fG = m.G5
	if y != fG {
		goto bc
	}
bb:
	db = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if db != 0 {
		a0 = db
		goto ba
	}
	a1 = 0
	aj = a1
	ak = a1
	al = a1
bd:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
be:
	fI = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[377])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if dg == 0 {
		goto bf
	}
	fK = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	I = fK
bg:
	if I == 0 {
		dt = d
		goto bh
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G21
	if fM == fN {
		goto bi
	}
	J = 0
	Q = d
	dl = b + 68
	dm = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	am = Fn9646(m, Q, dl, dm)
	a = m.M
	if J == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto W
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dr {
		goto X
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ds
	if ds != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	if am != 0 {
		goto bk
	}
	dt = 0
bh:
	Fn9627(m, dt)
	a = m.M
	fO = m.G63
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn9651(m, H, fP)
	a = m.M
	if fQ == 0 {
		goto bl
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+88))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = du
	if an == du {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	Fn9654(m, H, ak, aj, al)
	a = m.M
t:
	dz = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aZ
	if ao == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
w:
	if G == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto Y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if fR == K {
		goto Y
	}
	fS = m.Env.PyException_SetTraceback(m, aq, K)
	a = m.M
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aq
	if ar == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	if ap == 0 {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if K == 0 {
		e = r
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dK {
		e = r
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dL
	if dL != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = r
	goto a
aT:
	er = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	h = er
	goto aU
aV:
	es = m.G9
	if h == es {
		goto Z
	}
	et = m.G10
	if h == et {
		goto Z
	}
	eu = m.G5
	if h != eu {
		goto bm
	}
Z:
	ev = m.G9
	bH = base.B2i32(h == ev)
bn:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if bH != 0 {
		goto i
	}
	ew = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[374])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if bL == 0 {
		goto bo
	}
	ey = m.G9
	ez = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, ey)
	a = m.M
	bM = ez
bp:
	aH = 0
	if aH <= bM {
		goto bq
	}
	r = 514
	s = aH
	goto h
bm:
	bG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bG < 0 {
		r = bF
		s = h
		goto h
	}
	bH = bG
	goto bn
i:
	eI = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[375])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bY == 0 {
		goto br
	}
	eK = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	j = eK
bs:
	aK = 519
	if j == 0 {
		e = aK
		goto a
	}
	eM = m.G9
	if j == eM {
		goto ab
	}
	eN = m.G10
	if j == eN {
		goto ab
	}
	eO = m.G5
	if j != eO {
		goto bt
	}
ab:
	eP = m.G9
	b0 = base.B2i32(j == eP)
bu:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto ac
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if b0 == 0 {
		goto b
	}
	eQ = m.G9
	if f == eQ {
		goto ad
	}
	eR = m.G10
	if f == eR {
		goto ad
	}
	eS = m.G5
	if f != eS {
		goto bv
	}
ad:
	eT = m.G9
	b4 = base.B2i32(f == eT)
bw:
	if b4 == 0 {
		goto bx
	}
	eU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[376])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if b6 == 0 {
		goto by
	}
	eW = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	k = eW
bz:
	if k == 0 {
		e = aK
		goto a
	}
	eY = m.G9
	if k == eY {
		goto ae
	}
	eZ = m.G10
	if k == eZ {
		goto ae
	}
	e0 = m.G5
	if k != e0 {
		goto bA
	}
ae:
	e1 = m.G9
	b8 = base.B2i32(k == e1)
bB:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto af
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if b8 != 0 {
		goto b
	}
bx:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	aL = e2
bC:
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	if u == 0 {
		goto bD
	}
	e3 = m.G5
	if u != e3 {
		goto bE
	}
bD:
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if cb != 0 {
		aL = cb
		goto bC
	}
	aM = 0
	v = aM
	w = aM
	x = aM
bF:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ce + 1
bG:
	e5 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[377])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cg == 0 {
		goto bH
	}
	e7 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	C = e7
bI:
	if C == 0 {
		goto bJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = m.G21
	if e9 == fa {
		goto bK
	}
	cl = b + 68
	D = 0
	N = d
	cm = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	ag = Fn9646(m, N, cl, cm)
	a = m.M
	if D == 0 {
		goto B
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto B
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		goto ag
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		goto ah
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cs
	if cs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if ag == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	if w == 0 {
		goto C
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	if v == 0 {
		goto D
	}
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cx {
		goto D
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cy
	if cy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if x == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
bo:
	eA = m.G9
	eB = m.Env.PyObject_SetAttr(m, c, bK, eA)
	a = m.M
	bM = eB
	goto bp
bq:
	eC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[378])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bO == 0 {
		goto bM
	}
	eE = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	i = eE
bN:
	bP = 515
	if i == 0 {
		r = bP
		s = aH
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ + 1
bO:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	af = m.Env.PyObject_VectorcallMethod(m, eH, b+64, int32(-2147483647), aI)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto E
	}
	aJ = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		bT = aJ
		goto bP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS
bP:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if af == 0 {
		r = bP
		s = aI
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto i
bM:
	eF = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	i = eF
	goto bN
br:
	eL = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	j = eL
	goto bs
bt:
	bZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bZ {
		b0 = bZ
		goto bu
	}
	z = 519
	A = j
	goto g
bv:
	b3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b3 < 0 {
		e = aK
		goto a
	}
	b4 = b3
	goto bw
by:
	eX = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	k = eX
	goto bz
bA:
	b7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto bB
	}
	z = 519
	A = k
	goto g
bE:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cc + 1
bQ:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cd + 1
bR:
	e4 = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	w = aN
	x = e4
	goto bF
bH:
	e8 = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	C = e8
	goto bI
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fb = m.G63
	if aQ == 0 {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	o = *(*int32)(unsafe.Add(a, uint32(fb)))
	if q != o {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	ah = aQ
bT:
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	Fn9654(m, t, w, v, x)
	a = m.M
	goto b
bJ:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto j
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto j
bK:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ch {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ch + 1
bU:
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ci {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ci + 1
bV:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto ak
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	cl = b + 64
	D = aP
	N = aO
	cm = 2
	goto bL
aj:
	Fn9654(m, t, w, v, x)
	a = m.M
	e = 521
	goto a
bS:
	fc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if cD&67108864 == 0 {
		goto bW
	}
	fd = Fn9670(m, q, o)
	a = m.M
	aV = fd
al:
	if aV == 0 {
		goto aj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = cL
	if cK == cL {
		goto F
	}
	ah = cK
	goto bT
bW:
	fe = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+84))
	if -1 < ff {
		goto k
	}
	if -1 < cD {
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if fg&1073741824 == 0 {
		goto k
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fh&64 == 0 {
		goto k
	}
	cE = 1
	if q == o {
		O = cE
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aR == 0 {
		goto bX
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cF {
		goto bY
	}
	cJ = 0
bZ:
	aV = cJ
	goto al
k:
	fj = m.Env.PyErr_GivenExceptionMatches(m, q, o)
	a = m.M
	aV = fj
	goto al
c:
	cJ = O
	goto bZ
bX:
	aU = q
b0:
	if aU == 0 {
		goto b1
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cI != o {
		aU = cI
		goto b0
	}
	O = cE
	goto c
bY:
	aS = aR + 16
	aT = cF + -1
b2:
	cG = *(*int32)(unsafe.Add(a, uint32(aS)))
	cH = base.B2i32(cG == o)
	if cG == o {
		O = cH
		goto c
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto b2
	}
	O = cH
	goto c
b1:
	fi = m.G18
	O = base.B2i32(o == fi)
	goto c
aX:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
b3:
	P = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if P != 0 {
		goto b4
	}
	aY = 0
am:
	F = aY
	G = aX
	aZ = p
	goto aY
b4:
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cU {
		aY = P
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cU + 1
	aY = P
	goto am
aZ:
	fo = m.Env.PyObject_GetAttr(m, c, cW)
	a = m.M
	l = fo
	goto a0
l:
	Fn9654(m, E, G, aZ, F)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9627(m, fT)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	fU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9627(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	fV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9627(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	z = as
	A = at
	goto g
an:
	as = dM
	at = 0
	goto l
Q:
	dM = 519
	goto an
a1:
	cY = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cY {
		cZ = cY
		goto a2
	}
	as = 519
	at = l
	goto l
bl:
	Fn9654(m, H, ak, aj, al)
	a = m.M
	dM = 521
	goto an
a3:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto a4
	}
	as = 519
	at = c2
	goto l
a6:
	fA = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	n = fA
	goto a7
a8:
	c7 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto a9
	}
	as = 519
	at = n
	goto l
bc:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dc + 1
b5:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dd {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dd + 1
b6:
	fH = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aj = y
	ak = a2
	al = fH
	goto bd
bf:
	fL = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	I = fL
	goto bg
bk:
	dx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	Fn9627(m, ak)
	a = m.M
	Fn9627(m, aj)
	a = m.M
	Fn9627(m, al)
	a = m.M
	goto t
bi:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dh {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dh + 1
b7:
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < di {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = di + 1
b8:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto ap
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	J = a4
	Q = a3
	dl = b + 64
	dm = 2
	goto bj
}
func Fn10252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, aZ, dK, aD, aE, a0, aF, a1, aG, dL, dM, a2, dN, af, a3 int32
	var aH, dO, ag, dP, dQ, dR, ah, a4, a5, ai, a6, aI, aJ, a7, dS, aj int32
	var a8, y, e, Q, dT, dU, a9, H, dV, ba, bb, bc, dW, dX, dY, ak int32
	var bd, be, bf, bg, dZ, d0, d1, d2, R, bh, bi, bj, d3, bk, d4, bl int32
	var d5, d6, p, d7, bm, bn, z, d8, bo, bp, d9, ea, bq, f, eb, br int32
	var bs, A, bt, bu, bv, al, ec, B, bw, ed, am, aK, bx, by, bz, bA int32
	var S, I, bB, bC, bD, T, bE, bF, bG, bH, bI, bJ, bK, bL, bM, an int32
	var ee, aL, C, ef, bN, aM, bO, aN, bP, eg, D, g, h, eh, bQ, ei int32
	var bR, ej, ek, v, bS, d, bT, bU, el, bV, em, bW, en, eo, c, U int32
	var ep, bX, eq, er, es, et, bY, eu, V, aO, bZ, aP, b0, b1, b2, b3 int32
	var W, aQ, b4, aR, aS, aT, ev, ew, aU, b5, ex, ey, ez, eA, eB, b6 int32
	var eC, eD, b7, eE, eF, eG, eH, eI, b8, eJ, eK, eL, eM, r, eN, eO int32
	var eP, eQ, eR, ao, b9, ca, J, eS, eT, aV, aW, cb, cc, eU, eV, X int32
	var cd, ap, n, ce, cf, cg, ch, ci, eW, eX, eY, eZ, Y, cj, ck, e0 int32
	var cl, e1, cm, e2, e3, w, E, cn, co, cp, e4, cq, e5, cr, e6, e7 int32
	var cs, ct, cu, cv, e8, cw, e9, cx, fa, fb, j, cy, cz, fc, fd, Z int32
	var cA, aX, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, fe int32
	var cO, ff, cP, fg, fh, fi, cQ, fj, fk, fl, fm, K, cR, cS, cT, cU int32
	var aq, ar, as, cV, cW, i, at, cX, cY, aa, au, cZ, c0, c1, L, s int32
	var N, O, fn, c2, fo, fp, fq, c3, fr, fs, ft, fu, o, c4, c5, c6 int32
	var c7, fv, fw, fx, fy, fz, aY, c8, c9, fA, av, F, da, aw, db, dc int32
	var dd, de, ax, df, dg, dh, di, dj, dk, dl, dm, dn, ay, do, dp, dq int32
	var dr, ds, dt, du, G, dv, dw, dx, k, l, az, dy, dz, t, u, q int32
	var aA, dA, dB, dC, dD, ab, ac, dE, P, x, aB, dF, dG, aC, dH, dI int32
	var ad, ae int32
	var fB int64
	var fC, fD float64
	_, _, _ = dR, dV, dY
	dJ = m.G0
	b = dJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aZ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	fB = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fB
	if l3 == 0 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto p
	}
	if aD == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 55635
	dV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aq
	}
	ba = H + 5130
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto as
	}
	bb = 2
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto au
	}
	bc = H + 21920
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	dW = m.G12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, H+104287, b)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	bf = m.G1
	Fn10080(m, bf+55580, 567, bf+2360)
	a = m.M
	ad = 0
	ae = b
k:
	m.G0 = ae + 96
	return ad
r:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if aB == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if aC == 0 {
		ad = P
		ae = x
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		ad = P
		ae = x
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		ad = P
		ae = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ad = P
	ae = x
	goto k
g:
	dE = m.G1
	Fn10080(m, dE+55580, ab, dE+2360)
	a = m.M
	P = 0
	x = ac
	goto r
d:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if aA == 0 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if u == 0 {
		ab = t
		ac = q
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		ab = t
		ac = q
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		ab = t
		ac = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ab = t
	ac = q
	goto g
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		t = k
		u = l
		q = b
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		t = k
		u = l
		q = b
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		t = k
		u = l
		q = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = k
	u = l
	q = b
	goto d
aw:
	if a9 == 0 {
		goto ax
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	R = Fn10092(m, d2, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	if R != 0 {
		goto ay
	}
	ab = 578
	ac = b
	goto g
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[383])))
	a9 = Fn10244(m, y, dU)
	a = m.M
	if Q <= a9 {
		goto aw
	}
	k = 577
	l = Q
	goto b
L:
	switch l2 + -1 {
	case 0:
		aI = 0
		goto O
	case 1:
		goto az
	default:
		goto ap
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto j
M:
	aG = 0
	dL = m.G1
	dM = Fn10172(m, l3, l1+l2<<2, b+72, aG, b+64, l2, aD, dL+55635, aG)
	a = m.M
	if dM < aG {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a2 != 0 {
		aH = a2
		goto aA
	}
	dN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[383])))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	aH = af
aA:
	if l2 != 0 {
		y = aH
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dO != 0 {
		y = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 55635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 104833
	dP = m.G12
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ag+104287, b+32)
	a = m.M
	goto p
N:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a1 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	goto M
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a0 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	if aI != 0 {
		y = aI
		goto l
	}
	dS = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[383])))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	y = aj
	goto l
az:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aI = ai
	goto O
aq:
	ba = H + 5883
	goto ar
as:
	bb = 1
	goto at
au:
	bc = H + 104833
	goto av
ax:
	d3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[384])))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bl == 0 {
		goto aH
	}
	d5 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, e, bk)
	a = m.M
	p = d5
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto aJ
	}
	t = 579
	u = 0
	q = b
	goto d
ay:
	Fn10206(m, R, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	t = 578
	u = bj
	q = b
	goto d
aH:
	d6 = m.Env.PyObject_GetAttr(m, e, bk)
	a = m.M
	p = d6
	goto aI
aJ:
	d7 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[385])))
	z = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if z == 0 {
		goto aK
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d8)+136))
	if bo != 0 {
		goto aL
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		f = z
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bp + 1
	f = z
Q:
	eb = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[386])))
	A = m.Env.X_PyType_Lookup(m, br, bs)
	a = m.M
	if A == 0 {
		goto aM
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+136))
	if bu != 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = A
	bw = bt
aP:
	ed = m.G21
	if bw == ed {
		goto aQ
	}
	S = B
	I = 0
	bB = b + 76
	bC = -2147483648
aR:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	T = Fn10092(m, S, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	if I == bD {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if T == bI {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aL = ee
aS:
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	if C == 0 {
		goto aT
	}
	ef = m.G5
	if C != ef {
		goto aU
	}
aT:
	bN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bN != 0 {
		aL = bN
		goto aS
	}
	aM = 0
	D = aM
	g = aM
	h = aM
aV:
	eh = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[387])))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bR == 0 {
		goto aW
	}
	ej = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, e, bQ)
	a = m.M
	v = ej
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	if v != 0 {
		goto aY
	}
	i = 580
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		aa = i
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		aa = i
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		aa = i
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = i
m:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	c1 = m.G1
	Fn10080(m, c1+55580, aa, c1+2360)
	a = m.M
	Fn10081(m, an, b+88, b+84, b+92)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if O == 0 {
		F = s
		goto x
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fn)+64))
	if c2 != 0 {
		goto aZ
	}
	fo = m.Env.PyObject_Call(m, f, O, int32(0))
	a = m.M
	o = fo
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto V
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c6 {
		goto W
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c7
	if c7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	if o == 0 {
		F = s
		goto x
	}
	fv = m.G9
	if o == fv {
		goto X
	}
	fw = m.G10
	if o == fw {
		goto X
	}
	fx = m.G5
	if o != fx {
		goto a0
	}
X:
	fy = m.G9
	aY = base.B2i32(o == fy)
a1:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto Y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if aY < 0 {
		F = s
		goto x
	}
	if aY != 0 {
		goto a2
	}
	fA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, fA, L, s, N)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	F = av
x:
	da = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = D
	if aw == 0 {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if h == 0 {
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ax = 579
	if g == 0 {
		k = ax
		l = F
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		k = ax
		l = F
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		k = ax
		l = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = ax
	l = F
	goto b
A:
	k = 579
	l = 0
	goto b
aL:
	bq = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, z, p, bm)
	a = m.M
	if bq == 0 {
		goto A
	}
	f = bq
	goto Q
aK:
	d9 = m.G4
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetObject(m, ea, bn)
	a = m.M
	goto A
e:
	dv = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < dw {
		P = dv
		x = G
		goto r
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw + 1
	P = dx
	x = G
	goto r
Z:
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	G = b
	goto e
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cV {
		i = as
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cW
	if cW != 0 {
		i = as
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	i = as
	goto c
n:
	ar = aq
	as = 580
	goto aa
a:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if n == 0 {
		goto a3
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	Y = Fn10092(m, eZ, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	if Y != 0 {
		goto a4
	}
	aa = 581
	goto m
h:
	n = 0
	goto a
o:
	n = base.B2i32(0 < ap)
	goto a
B:
	if X == 0 {
		n = aQ
		goto a
	}
	if V&2 != 0 {
		goto a5
	}
	cd = X
a6:
	ap = cd
	goto o
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = eU - eV
	goto B
v:
	aV = 579
	aW = 0
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		k = aV
		l = aW
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		k = aV
		l = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = aV
	l = aW
	goto b
aM:
	eS = m.G4
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetObject(m, eT, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto v
aN:
	al = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, A, p, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	if al == 0 {
		goto v
	}
	ec = *(*int32)(unsafe.Add(a, uint32(al)+4))
	B = al
	bw = ec
	goto aP
aQ:
	am = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + 1
a8:
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < by {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = by + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto ad
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	S = am
	I = aK
	bB = b + 72
	bC = 1
	goto aR
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bO + 1
ba:
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bP + 1
bb:
	eg = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	g = eg
	h = aN
	goto aV
aW:
	ek = m.Env.PyObject_GetAttr(m, e, bQ)
	a = m.M
	v = ek
	goto aX
aY:
	bS = 0
	d = Fn10237(m, v, y, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if d == bS {
		aq = v
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto ae
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	el = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[389])))
	em = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bW == 0 {
		goto bc
	}
	en = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, e, bV)
	a = m.M
	c = en
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c != 0 {
		goto be
	}
	i = 580
	goto c
bc:
	eo = m.Env.PyObject_GetAttr(m, e, bV)
	a = m.M
	c = eo
	goto bd
be:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = m.G29
	if U != ep {
		goto bf
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = m.G29
	if bX != eq {
		goto bg
	}
	fC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(fC, fD) != 0 {
		n = 1
		goto a
	}
	goto h
i:
	if J < 0 {
		aq = c
		goto n
	}
	n = J
	goto a
f:
	r = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if r == 0 {
		aq = c
		goto n
	}
	eN = m.G9
	if r == eN {
		goto af
	}
	eO = m.G10
	if r == eO {
		goto af
	}
	eP = m.G5
	if r != eP {
		goto bh
	}
af:
	eQ = m.G9
	ao = base.B2i32(r == eQ)
bi:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		J = ao
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		J = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = ao
	goto i
bf:
	et = m.G28
	if U != et {
		goto bj
	}
	if d == c {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G28
	if bY != eu {
		goto bk
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != aO {
		goto bl
	}
	W = int32(uint32(V) >> 3)
bm:
	aQ = 0
	if W == aQ {
		n = aQ
		goto a
	}
	if W == 1 {
		goto a7
	}
	b4 = W<<2 + 8
	aR = W
	aS = d + b4
	aT = c + b4
bn:
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	ew = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = ev - ew
	if uint32(aR) < 2 {
		X = aU
		goto B
	}
	b5 = -4
	if aU == 0 {
		aR = aR + -1
		aS = aS + b5
		aT = aT + b5
		goto bn
	}
	X = aU
	goto B
bg:
	er = m.G28
	if bX != er {
		goto f
	}
	es = Fn10240(m, d, c)
	a = m.M
	J = es
	goto i
bj:
	ez = m.G27
	if U != ez {
		goto bo
	}
	if d == c {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G27
	if eA != eB {
		goto f
	}
	b6 = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if b6 != -1 {
		goto bp
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		aq = c
		goto n
	}
bp:
	n = base.B2i32(0 < b6)
	goto a
bk:
	ex = m.G29
	if bY != ex {
		goto f
	}
	ey = Fn10253(m, d, c)
	a = m.M
	J = ey
	goto i
bl:
	bZ = 3
	aP = V & bZ
	b0 = aO & bZ
	if !(uint32(aP) <= uint32(b0)) {
		ap = -1
		goto o
	}
	if !(uint32(b0) <= uint32(aP)) {
		ap = 1
		goto o
	}
	b1 = 3
	b2 = int32(uint32(V) >> (uint(b1) % 32))
	b3 = (b2 - int32(uint32(aO)>>(uint(b1)%32))) * (1 - aP)
	if b3 != 0 {
		ap = b3
		goto o
	}
	W = b2
	goto bm
bo:
	eD = m.G35
	if U != eD {
		goto bq
	}
	if d == c {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G35
	if b7 != eE {
		goto br
	}
	eF = Fn10254(m, d, c)
	a = m.M
	n = eF
	goto a
bq:
	eI = m.G36
	if U != eI {
		goto f
	}
	if d == c {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = m.G36
	if b8 != eJ {
		goto bs
	}
	eK = Fn10256(m, d, c)
	a = m.M
	n = eK
	goto a
br:
	eG = m.G36
	if b7 != eG {
		goto f
	}
	eH = Fn10255(m, d, c)
	a = m.M
	n = eH
	goto a
bs:
	eL = m.G35
	if b8 != eL {
		goto f
	}
	eM = Fn10257(m, d, c)
	a = m.M
	n = eM
	goto a
bh:
	eR = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ao = eR
	goto bi
a5:
	cd = 0 - X
	goto a6
a3:
	e0 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[387])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cm == 0 {
		goto bt
	}
	e2 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, e, cl)
	a = m.M
	w = e2
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if w != 0 {
		goto bv
	}
	i = 582
	goto c
a4:
	Fn10206(m, Y, 0)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto ag
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	i = 581
	goto c
bt:
	e3 = m.Env.PyObject_GetAttr(m, e, cl)
	a = m.M
	w = e3
	goto bu
bv:
	E = Fn10237(m, w, y, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if E == 0 {
		ar = w
		as = 582
		goto aa
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cp
	e4 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[387])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e5)+76))
	if cr == cp {
		goto bw
	}
	e6 = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, e, cq, E)
	a = m.M
	cs = e6
bx:
	if 0 <= cs {
		goto by
	}
	i = 582
	goto c
bw:
	e7 = m.Env.PyObject_SetAttr(m, e, cq, E)
	a = m.M
	cs = e7
	goto bx
by:
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	e8 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[384])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cx == cv {
		goto bz
	}
	fa = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, e, cw)
	a = m.M
	j = fa
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	cy = 583
	if j == 0 {
		i = cy
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cz + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	Z = m.Env.PyObject_VectorcallMethod(m, fd, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if cA < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
C:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	if Z == cE {
		i = cy
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if h == cH {
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if D == 0 {
		goto E
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto E
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	fe = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[391])))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ff)+64))
	if cP != 0 {
		goto bD
	}
	fg = m.Env.PyObject_Call(m, f, cO, int32(0))
	a = m.M
	K = fg
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if K == 0 {
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		G = b
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		G = b
		goto e
	}
	du = K
	goto Z
bz:
	fb = m.Env.PyObject_GetAttr(m, e, cw)
	a = m.M
	j = fb
	goto bA
bC:
	aX = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = aX
bF:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto C
bE:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB
	goto bF
bD:
	fh = m.G1
	fi = m.Env.Py_EnterRecursiveCall(m, fh+11065)
	a = m.M
	if fi != 0 {
		goto am
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, f, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		K = cQ
		goto ak
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj != 0 {
		goto am
	}
	fk = m.G1
	fl = m.G19
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetString(m, fm, fk+43629)
	a = m.M
am:
	K = 0
	goto ak
a2:
	if L == 0 {
		goto G
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		goto G
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = di
	if di != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if N == 0 {
		goto I
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto I
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dn = *(*int32)(unsafe.Add(a, uint32(an)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = D
	if ay == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if g == 0 {
		G = b
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		G = b
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		G = b
		goto e
	}
	du = g
	goto Z
aZ:
	fp = m.G1
	fq = m.Env.Py_EnterRecursiveCall(m, fp+11065)
	a = m.M
	if fq != 0 {
		goto an
	}
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, f, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c3 != 0 {
		o = c3
		goto U
	}
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto an
	}
	fs = m.G1
	ft = m.G19
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetString(m, fu, fs+43629)
	a = m.M
an:
	o = 0
	goto U
a0:
	fz = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aY = fz
	goto a1
}
func Fn10328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, dE, b, dF, an, ao, aV, ap, dG, dH, r, X, dI, dJ, dK, Y int32
	var aW, c, z, aX, dL, aq, dM, H, aY, Z, dN, dO, dP, aZ, a0, a1 int32
	var dQ, dR, dS, a2, ar, a3, a4, s, dT, a5, dU, a6, dV, dW, h, as int32
	var a7, a8, dX, dY, aa, at, a9, ba, bb, bc, I, t, bd, be, dZ, bf int32
	var d0, k, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, au, bq, br, bs int32
	var d1, bt, d2, bu, d3, d4, g, bv, bw, bx, d5, d6, J, by, av, bz int32
	var bA, bB, aw, bC, bD, ax, bE, d7, ay, d8, K, bF, bG, d9, ea, eb int32
	var bH, az, l, ec, ed, ab, ac, bI, bJ, bK, bL, L, A, bM, bN, bO int32
	var u, bP, bQ, bR, bS, bT, bU, bV, ee, bW, ef, bX, eg, eh, bY, bZ int32
	var b0, b1, aA, b2, ei, aB, ej, N, b3, b4, ek, el, em, b5, aC, n int32
	var en, b6, eo, b7, ep, eq, B, aD, er, es, ad, ae, b8, b9, ca, cb int32
	var O, C, cc, cd, v, ce, cf, cg, ch, ci, cj, aE, et, ck, eu, cl int32
	var ev, ew, cm, cn, co, cp, cq, ex, aF, ey, P, cr, cs, ez, eA, eB int32
	var aG, i, eC, eD, eE, eF, ct, cu, cv, cw, cx, cy, aH, eG, eH, Q int32
	var cz, cA, cB, cC, cD, eI, aI, eJ, R, cE, cF, eK, eL, eM, aJ, o int32
	var eN, cG, cH, w, eO, cI, cJ, eP, eQ, cK, f, eR, cL, cM, x, cN int32
	var cO, cP, af, eS, y, cQ, eT, ag, aK, cR, cS, cT, cU, S, D, cV int32
	var cW, cX, T, cY, cZ, c0, c1, c2, c3, c4, aL, c5, c6, ah, eU, eV int32
	var E, eW, c7, eX, c8, eY, eZ, p, e0, aM, aN, c9, aO, aP, aQ, U int32
	var j, da, db, dc, dd, e1, e2, e3, e4, de, df, dg, dh, ai, e5, e6 int32
	var e7, e8, e9, V, di, dj, fa, aR, dk, dl, fb, aS, fc, fd, fe, dm int32
	var dn, ff, fg, aT, do, dp, F, fh, fi, fj, dq, dr, ds, d, e, aj int32
	var dt, du, dv, dw, q, ak, dx, dy, al, dz, dA, dB, G, am, dC, dD int32
	var W int32
	var fk int64
	_, _ = dK, dP
	aU = 0
	dE = m.G0
	b = dE - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	dF = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	if l3 == aU {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 104833
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, Z+104287, b)
	a = m.M
c:
	a4 = m.G1
	Fn10080(m, a4+79779, 1530, a4+2360)
	a = m.M
	W = 0
e:
	m.G0 = b + 112
	return W
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		W = G
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		W = G
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		W = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	W = G
	goto e
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if al == 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto j
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	dB = m.G1
	Fn10080(m, dB+79779, q, dB+2360)
	a = m.M
	G = 0
	goto h
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if d == 0 {
		q = e
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		q = e
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = e
	goto b
v:
	dT = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[395])))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if a6 == 0 {
		goto ag
	}
	dV = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, s, a5)
	a = m.M
	h = dV
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	as = 1531
	if h == 0 {
		F = as
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = m.G21
	if dX == dY {
		goto ai
	}
	I = h
	t = 0
	bd = b + 64 | 4
	be = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	bf = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	k = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	if k == 0 {
		d = t
		e = as
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ak:
	bh = m.Env.PyObject_Vectorcall(m, I, bd, be, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if t == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if bh == bp {
		d = bm
		e = as
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	d1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[398])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bu == bs {
		goto al
	}
	d3 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	g = d3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bv = 1532
	if g == 0 {
		F = bv
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
an:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if by < 1073741824 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
m:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	if J == aw {
		d = aw
		e = bv
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto A
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	bE = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[393])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[400])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, ay, d8)
	a = m.M
	if K == ax {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	l = K
ar:
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ed = m.G21
	if ec == ed {
		goto as
	}
	L = l
	A = 0
	bM = b + 68
	bN = -2147483648
at:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	u = Fn10092(m, L, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if A == bO {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto B
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = 1533
	if u == bU {
		d = bR
		e = bV
		goto a
	}
	ee = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[401])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ef)+76))
	if bX == 0 {
		goto au
	}
	eg = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, u)
	a = m.M
	bY = eg
av:
	bZ = 0
	if bY < bZ {
		d = bZ
		e = bV
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	b2 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[393])))
	aB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[402])))
	ej = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aB, ej)
	a = m.M
	if N == aA {
		goto aw
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	n = N
ay:
	en = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[401])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if b7 == 0 {
		goto az
	}
	ep = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	B = ep
aA:
	aD = 1534
	if B == 0 {
		F = aD
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G21
	if er == es {
		goto aB
	}
	O = n
	C = 0
	cc = b + 68
	cd = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	v = Fn10092(m, O, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if C == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if v == aE {
		d = aE
		e = aD
		goto a
	}
	et = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[403])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if cl == 0 {
		goto aD
	}
	ev = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, v)
	a = m.M
	cm = ev
aE:
	cn = 0
	if cm < cn {
		d = cn
		e = aD
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cq = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[393])))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[404])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aF, ey)
	a = m.M
	if P == 0 {
		goto aF
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cr {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cr + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	i = P
aH:
	eC = m.G9
	if i == eC {
		goto G
	}
	eD = m.G10
	if i == eD {
		goto G
	}
	eE = m.G5
	if i != eE {
		goto aI
	}
G:
	eF = m.G9
	cv = base.B2i32(i == eF)
aJ:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if cv == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aK:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, eH, b+64, int32(-2147483647), aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto I
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Q != 0 {
		goto aL
	}
	d = aH
	e = 1536
	goto a
aM:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto J
	}
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, a1, dR)
	a = m.M
	if dS != 0 {
		goto aN
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = a2
aO:
	d = a3
	e = 1531
	goto a
aP:
	if r == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
p:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	aX = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[393])))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[394])))
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aq, dM)
	a = m.M
	if H == z {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	s = H
	goto v
t:
	if l2 != 1 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto p
u:
	ap = 0
	dG = m.G1
	dH = Fn10172(m, l3, l1+l2<<2, b+64, ap, b+60, l2, an, dG+80351, ap)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dH < ap {
		goto aP
	}
	if l2 != 0 {
		c = r
		goto p
	}
	if r != 0 {
		c = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 104833
	dI = m.G12
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+104287, b+32)
	a = m.M
	goto c
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto u
J:
	ar = Fn10099(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar != 0 {
		s = ar
		goto v
	}
	a3 = 0
	goto aO
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ag:
	dW = m.Env.PyObject_GetAttr(m, s, a5)
	a = m.M
	h = dW
	goto ah
g:
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		G = dq
		goto h
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	G = ds
	goto h
aT:
	Fn10064(m, aO)
	a = m.M
	Fn10064(m, aP)
	a = m.M
	Fn10064(m, aQ)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10082(m, ah, fh, fi, fj)
	a = m.M
	goto g
d:
	d = 0
	e = F
	goto a
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a9 + 1
aU:
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	I = aa
	t = at
	bd = b + 64
	be = 2
	goto aj
al:
	d4 = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	g = d4
	goto am
ao:
	av = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bA = av
aX:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto m
aW:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz
	goto aX
ap:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	d9 = m.G16
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bG, ea)
	a = m.M
	if eb != 0 {
		goto aY
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	d = bH
	e = 1533
	goto a
L:
	az = Fn10099(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	if az != 0 {
		l = az
		goto ar
	}
	d = 0
	e = 1533
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bI + 1
aZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	L = ac
	A = ab
	bM = b + 64
	bN = 1
	goto at
au:
	eh = m.Env.PyObject_SetAttr(m, c, bW, u)
	a = m.M
	bY = eh
	goto av
aw:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto N
	}
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, b4, el)
	a = m.M
	if em != 0 {
		goto a1
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	d = b5
	e = 1534
	goto a
N:
	aC = Fn10099(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	if aC != 0 {
		n = aC
		goto ay
	}
	d = 0
	e = 1534
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
az:
	eq = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	B = eq
	goto aA
aB:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8 + 1
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	O = ae
	C = ad
	cc = b + 64
	cd = 2
	goto aC
aD:
	ew = m.Env.PyObject_SetAttr(m, c, ck, v)
	a = m.M
	cm = ew
	goto aE
aF:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto P
	}
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, cs, eA)
	a = m.M
	if eB != 0 {
		goto a4
	}
	q = 1535
	goto b
P:
	aG = Fn10099(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if aG != 0 {
		i = aG
		goto aH
	}
	q = 1535
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aI:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ct <= cu {
		cv = cu
		goto aJ
	}
	d = ct
	e = 1535
	goto a
f:
	cD = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[393])))
	aI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[406])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aI, eJ)
	a = m.M
	if R == 0 {
		goto a5
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cE + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	o = R
a7:
	eN = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[385])))
	w = m.Env.X_PyType_Lookup(m, cG, cH)
	a = m.M
	if w == 0 {
		goto a8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eO)+136))
	if cI != 0 {
		goto a9
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		f = w
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
	f = w
Q:
	eR = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[386])))
	x = m.Env.X_PyType_Lookup(m, cL, cM)
	a = m.M
	if x == 0 {
		goto ba
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+136))
	if cO != 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cP + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	y = x
	cQ = cN
bd:
	eT = m.G21
	if cQ == eT {
		goto be
	}
	S = y
	D = 0
	cV = b + 68
	cW = -2147483648
bf:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	T = Fn10092(m, S, cV, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if D == cX {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto R
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	if T == c2 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto T
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, ah, b+96, b+92, b+88)
	a = m.M
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[407])))
	E = Fn10084(m, eV)
	a = m.M
	if E == 0 {
		aM = aL
		goto U
	}
	eW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[401])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if c8 == 0 {
		goto bg
	}
	eY = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	p = eY
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	if p == 0 {
		aM = aL
		goto U
	}
	e0 = m.Env.PyObject_SetItem(m, E, p, c)
	a = m.M
	if 0 <= e0 {
		goto bi
	}
	aM = p
U:
	Fn10064(m, E)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Fn10064(m, aM)
	a = m.M
	c9 = m.G1
	Fn10080(m, c9+79779, 1538, c9+2360)
	a = m.M
	Fn10081(m, ah, b+104, b+108, b+100)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == aN {
		goto s
	}
	j = Fn10093(m, f, U, 0)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	if j == 0 {
		goto s
	}
	e1 = m.G9
	if j == e1 {
		goto X
	}
	e2 = m.G10
	if j == e2 {
		goto X
	}
	e3 = m.G5
	if j != e3 {
		goto bj
	}
X:
	e4 = m.G9
	aR = base.B2i32(j == e4)
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if aR < 0 {
		goto s
	}
	if aR != 0 {
		goto aT
	}
	fb = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, fb, aO, aP, aQ)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
s:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10082(m, ah, fc, fd, fe)
	a = m.M
	d = aN
	e = 1537
	goto a
aL:
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC
	if cC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
a5:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto Z
	}
	eK = m.G16
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cF, eL)
	a = m.M
	if eM != 0 {
		goto bl
	}
	q = 1537
	goto b
Z:
	aJ = Fn10099(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if aJ != 0 {
		o = aJ
		goto a7
	}
	q = 1537
	goto b
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a9:
	cK = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, w, o, cG)
	a = m.M
	if cK != 0 {
		f = cK
		goto Q
	}
	d = 0
	e = 1537
	goto a
a8:
	eP = m.G4
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetObject(m, eQ, cH)
	a = m.M
	d = 0
	e = 1537
	goto a
r:
	aT = 1537
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		F = aT
		goto d
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		F = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	F = aT
	goto d
ba:
	ff = m.G4
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetObject(m, fg, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto r
bb:
	af = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, x, o, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	if af == 0 {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	y = af
	cQ = eS
	goto bd
be:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR + 1
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	S = ag
	D = aK
	cV = b + 64
	cW = 1
	goto bf
bo:
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
bj:
	fa = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aR = fa
	goto bk
bi:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto ab
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto ac
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10064(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10064(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10064(m, e7)
	a = m.M
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[391])))
	V = Fn10093(m, f, e9, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if V != 0 {
		goto bo
	}
	d = 0
	e = 1537
	goto a
bg:
	eZ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	p = eZ
	goto bh
}
