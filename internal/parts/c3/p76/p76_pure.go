//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p75"
	"unsafe"
)

func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 41127
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 21592
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, at+102398, b+48)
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
	Fn359(m, eT+41100, 594, eT+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY + 41127
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY + 21592
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, aY+102398, b+80)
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
	Fn359(m, eI+41100, bM, eI+2146)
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
	e2 = Fn490(m, l3, bP, b+112, a6, b+104, l2, as, e1+41127, a6)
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
	eX = Fn490(m, l3, bP, b+112, a3, b+104, l2, as, eW+41127, a3)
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
	Fn359(m, ew+41100, U, ew+2146)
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
	Fn359(m, el+41100, r, el+2146)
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
	fg = m.G23
	if l == fg {
		goto N
	}
	fh = m.G24
	if l == fh {
		goto N
	}
	fi = m.G5
	if l != fi {
		goto aV
	}
N:
	fj = m.G23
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
	w = Fn344(m, fl)
	a = m.M
	if w == 0 {
		x = W
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G28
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
	Y = Fn345(m, X, cg, ch, 0)
	a = m.M
	Fn325(m, bc)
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
	Fn394(m, Y, bd, bd, bd)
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
	fu = m.G23
	if n == fu {
		goto Q
	}
	fv = m.G24
	if n == fv {
		goto Q
	}
	fw = m.G5
	if n != fw {
		goto a2
	}
Q:
	fx = m.G23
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
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cw, fB)
	a = m.M
	if fC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cx = Fn362(m, bf)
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
	fO = m.G28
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
	d = Fn345(m, ac, cX, cY, cZ)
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
	fP = m.G29
	if c4 == fP {
		goto bb
	}
	fQ = m.G12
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
	f6 = m.G23
	if e == f6 {
		goto aa
	}
	f7 = m.G24
	if e == f7 {
		goto aa
	}
	f8 = m.G5
	if e != f8 {
		goto bf
	}
aa:
	f9 = m.G23
	dx = base.B2i32(e == f9)
bg:
	if dx == 0 {
		goto bh
	}
	bn = 0
	Fn394(m, e, bn, bn, bn)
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
	fK = m.G17
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cR, fL)
	a = m.M
	if fM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cS = Fn362(m, bg)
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
	gv = Fn513(m)
	a = m.M
	if gv != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	gw = m.G1
	gx = m.G35
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+44210, b+32)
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
	fU = m.G35
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+102482, b)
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
	de = 21592
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd + de
	fX = m.G35
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, dd+44210, b+16)
	a = m.M
	A = d
	B = c
	C = j
	D = dc
	goto e
br:
	de = 102944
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
		bu = f0 + 21592
		aC = dp
		bv = dp
		goto t
	}
	f2 = m.G1
	R = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		bu = f2 + 102944
		aC = 0
		bv = 1
		goto t
	}
	f3 = m.G1
	ah = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		bu = f3 + 21592
		aC = R
		bv = 2
		goto t
	}
	f4 = m.T0[ay].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f5 = Fn514(m, f4, 3)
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
	gg = m.G28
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
	az = Fn345(m, aj, dG, dH, dI)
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
	gc = m.G17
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
	dB = Fn362(m, bo)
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
	gq = m.G28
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
	aA = Fn345(m, al, dX, dY, dZ)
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
	gl = m.G17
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
	dS = Fn362(m, br)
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
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, aO, es, al, bs, aP, bt, aQ, bu, aR, bv, aS, et, eu, aT int32
	var ev, ew, ex, ey, am, ez, eA, eB, aU, eC, eD, bw, bx, aV, aW, eE int32
	var aX, aY, G, H, eF, eG, eH, eI, by, x, bz, eJ, eK, eL, eM, eN int32
	var y, bA, eO, A, eP, eQ, eR, bB, eS, bC, bD, bE, bF, eT, aZ, eU int32
	var P, bG, bH, eV, eW, eX, bI, l, eY, eZ, a0, a1, bJ, bK, bL, bM int32
	var bN, Q, I, bO, bP, an, bQ, bR, bS, bT, bU, bV, J, e0, bW, e1 int32
	var bX, e2, e3, c, ao, bY, ap, e4, e5, e, bZ, b0, b1, b2, e6, a2 int32
	var e7, R, b3, b4, e8, e9, fa, b5, n, fb, fc, a3, a4, b6, b7, b8 int32
	var b9, ca, cb, K, S, fd, fe, cc, aq, cd, ce, cf, cg, ar, ch, ci int32
	var cj, ff, a5, fg, T, ck, cl, fh, fi, fj, cm, o, fk, fl, a6, a7 int32
	var cn, co, cp, cq, cr, cs, L, U, fm, fn, ct, as, cu, cv, cw, cx int32
	var a8, cy, cz, fo, cA, fp, cB, fq, fr, g, cC, fs, ft, cD, cE, cF int32
	var cG, cH, at, cI, fu, cJ, fv, a9, au, av, aw, cK, ax, d, V, fw int32
	var cL, j, f, k, fx, fy, cM, fz, ba, cN, bb, cO, bc, cP, bd, cQ int32
	var cR, fA, fB, fC, cS, cT, cU, h, B, cV, cW, cX, fD, be, fE, W int32
	var cY, cZ, fF, fG, fH, c0, p, fI, c1, c2, i, c3, c4, c5, c6, c7 int32
	var fJ, bf, fK, X, c8, c9, da, fL, fM, fN, bg, fO, bh, Y, db, dc int32
	var dd, de, fP, bi, fQ, Z, df, dg, fR, fS, fT, dh, q, fU, fV, bj int32
	var bk, di, dj, dk, dl, N, dm, aa, dn, do, ay, dp, dq, dr, ds, dt int32
	var du, z, dv, fW, bl, fX, ab, dw, dx, fY, fZ, f0, dy, r, f1, f2 int32
	var bm, bn, dz, dA, dB, dC, O, ac, dD, dE, dF, az, dG, dH, dI, dJ int32
	var dK, dL, bo, aA, aB, ad, aC, aD, dM, dN, C, D, E, F, dO, dP int32
	var bp, bq, s, t, u, v, w, dQ, dR, br, dS, dT, dU, dV, dW, dX int32
	var dY, aE, ae, af, ag, ah, ai, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, aF, d9, ea, aG, eb, ec, aH, ed, ee, aI, ef, eg, aj, aJ, f3 int32
	var f4, f5, aK, eh, ei, aL, ej, ek, aM, el, em, aN, en, eo, ep, ak int32
	var eq, f6, f7 int64
	_, _, _, _ = ey, eB, eN, f5
	er = m.G0
	b = er - 144
	m.G0 = b
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	aO = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	f6 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	if l3 == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto b
	}
	if al == 0 {
		goto J
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 17996
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 21592
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, am+102398, b+16)
	a = m.M
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL == 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ej {
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ek
	if ek != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aM == 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = em
	if em != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < en {
		goto k
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eo
	if eo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
k:
	ep = m.G1
	Fn359(m, ep+17969, 632, ep+2146)
	a = m.M
	ak = 0
f:
	m.G0 = b + 144
	return ak
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ei
	if ei != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ + 17996
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ + 21592
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aJ+102398, b+64)
	a = m.M
	goto b
ay:
	aj = H + 2
	goto d
az:
	aj = H + 3
	goto d
aA:
	aj = l2 + aW
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x != 0 {
		goto aB
	}
	bz = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 17996
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bz+94253, b+48)
	a = m.M
	goto b
M:
	bw = 3
	bx = l2 & bw
	if bx == bw {
		aY = l2
		goto aC
	}
	aV = b + 128 + l2<<2
	aW = 0
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eE == 0 {
		goto aA
	}
	aX = aW + 1
	if bx^aX != 3 {
		aV = aV + 4
		aW = aX
		goto aD
	}
	aY = l2 + aX
aC:
	if uint32(l2) < 3 {
		goto l
	}
	G = b + 128 + aY<<2
	H = aY
aE:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if eF == 0 {
		aj = H
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eG != 0 {
		goto aF
	}
	aj = H + 1
	goto d
av:
	aU = 0
	eC = m.G1
	eD = Fn490(m, l3, bs, b+96, aU, b+128, l2, al, eC+17996, aU)
	a = m.M
	if eD < aU {
		goto b
	}
	goto M
J:
	if l2 != 3 {
		goto ax
	}
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 17996
	ev = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aT+94253, b)
	a = m.M
	goto b
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = 0
	et = m.G1
	eu = Fn490(m, l3, bs, b+96, aS, b+128, l2, al, et+17996, aS)
	a = m.M
	if eu < aS {
		goto b
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto M
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bu {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bu + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	goto K
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	goto L
aF:
	eH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eH == 0 {
		goto ay
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eI == 0 {
		goto az
	}
	by = H + 4
	if by != 3 {
		G = G + 16
		H = by
		goto aE
	}
	goto l
aB:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bA + 1
aJ:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eP = m.G5
	eQ = m.G24
	eR = m.G23
	bB = base.B2i32(x == eR) | (base.B2i32(x == eQ) | base.B2i32(x == eP))
	if bB != 1 {
		goto aK
	}
	eS = m.G23
	bE = base.B2i32(x == eS)
aL:
	if bE != 0 {
		goto aM
	}
	J = y
m:
	e0 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[20])))
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bX == 0 {
		goto aN
	}
	e2 = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, A, bW)
	a = m.M
	c = e2
aO:
	if c != 0 {
		goto aP
	}
	ao = 0
	s = ao
	t = ao
	u = 637
	v = ao
	w = ao
a:
	dS = J
	dT = s
	dU = t
	dV = u
	dW = v
	dX = w
aQ:
	dY = m.G1
	Fn359(m, dY+17969, dV, dY+2146)
	a = m.M
	aE = dS
	ae = dT
	af = dU
	ag = 0
	ah = dW
	ai = dX
aR:
	if ah == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI == 0 {
		ak = ag
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ef {
		ak = ag
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eg
	if eg != 0 {
		ak = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ak = ag
	goto f
O:
	br = 0
	dS = y
	dT = br
	dU = dQ
	dV = dR
	dW = br
	dX = br
	goto aQ
aK:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aL
	}
	dQ = bC
	dR = 633
	goto O
u:
	dQ = 0
	dR = 635
	goto O
aM:
	bF = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[21])))
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aZ, eU)
	a = m.M
	if P == 0 {
		goto aS
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		l = P
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	l = P
P:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G28
	if eY == eZ {
		goto aT
	}
	bN = b + 100
	Q = l
	I = 0
	bO = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bP = 0
	an = Fn345(m, Q, bN, bO, bP)
	a = m.M
	if I == bP {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if an == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		J = an
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		J = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = an
	goto m
aS:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aV
	}
	eV = m.G17
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, bH, eW)
	a = m.M
	if eX == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bI = Fn362(m, aZ)
	a = m.M
	if bI == 0 {
		goto u
	}
	l = bI
	goto P
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
aW:
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bN = b + 96
	Q = a0
	I = a1
	bO = 2
	goto aU
aN:
	e3 = m.Env.PyObject_GetAttr(m, A, bW)
	a = m.M
	c = e3
	goto aO
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ap = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[4])))
	e = m.Env.PyObject_VectorcallMethod(m, e5, b+96, int32(-2147483646), ap)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if e == 0 {
		b1 = 0
		s = b1
		t = ap
		u = 638
		v = c
		w = b1
		goto a
	}
	b2 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[9])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a2, e7)
	a = m.M
	if R == 0 {
		goto aZ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		n = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b3 + 1
	n = R
T:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fc = m.G28
	if fb == fc {
		goto a0
	}
	ca = -2147483645
	cb = b + 96 | 4
	K = 0
	S = n
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fe
	cc = 0
	aq = Fn345(m, S, cb, ca, cc)
	a = m.M
	if K == cc {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	ar = 0
	if aq == ar {
		bq = ar
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	cj = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[9])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[12])))
	fg = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ff, a5, fg)
	a = m.M
	if T == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		o = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ck + 1
	o = T
W:
	fk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fl = m.G28
	if fk == fl {
		goto a3
	}
	cr = -2147483645
	cs = b + 96 | 4
	L = 0
	U = o
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fn
	ct = 0
	as = Fn345(m, U, cs, cr, ct)
	a = m.M
	if L == ct {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	a8 = 0
	if as == a8 {
		bp = a8
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	fo = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[22])))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cB == 0 {
		goto a5
	}
	fq = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, A, cA)
	a = m.M
	g = fq
a6:
	if g != 0 {
		goto a7
	}
	s = 0
	t = a8
	u = 641
	v = c
	w = e
	goto a
x:
	s = 0
	t = bq
	u = 639
	v = c
	w = e
	goto a
aZ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a8
	}
	e8 = m.G17
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, b4, e9)
	a = m.M
	if fa == 0 {
		bq = ap
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b5 = Fn362(m, a2)
	a = m.M
	if b5 == 0 {
		bq = ap
		goto x
	}
	n = b5
	goto T
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b6 + 1
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
ba:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ca = 4
	cb = b + 96
	K = a4
	S = a3
	goto a1
z:
	s = 0
	t = bp
	u = 640
	v = c
	w = e
	goto a
a2:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bb
	}
	fh = m.G17
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cl, fi)
	a = m.M
	if fj == 0 {
		bp = ar
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cm = Fn362(m, a5)
	a = m.M
	if cm == 0 {
		bp = ar
		goto z
	}
	o = cm
	goto W
a3:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cn + 1
bc:
	co = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < co {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = co + 1
bd:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cr = 4
	cs = b + 96
	L = a7
	U = a6
	goto a4
a5:
	fr = m.Env.PyObject_GetAttr(m, A, cA)
	a = m.M
	g = fr
	goto a6
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fs = m.G12
	if cC == fs {
		goto be
	}
	ft = m.G29
	if cC != ft {
		goto bf
	}
be:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD <= 1073741823 {
		goto bg
	}
	ax = 0
	d = g
	V = 0
A:
	fw = m.G23
	cL = 0
	j = cL
	f = cL
	k = ax
c:
	if V != 0 {
		goto bh
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = m.G12
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fx != fy {
		goto bi
	}
	if cM <= k {
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(fz+k<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cN < 1073741824 {
		bc = ba
		cP = cN
		goto ab
	}
	bd = ba
ac:
	h = bd
	B = k + 1
bj:
	if j == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	cX = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[9])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
	fE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fD, be, fE)
	a = m.M
	if W == 0 {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		p = W
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cY + 1
	p = W
ad:
	fI = m.Env.PyObject_GetOptionalAttr(m, A, h, b+96)
	a = m.M
	if fI != 0 {
		goto bl
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bm:
	i = p
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if f == 0 {
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto C
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c7 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[9])))
	bf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[23])))
	fK = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, bf, fK)
	a = m.M
	if X == 0 {
		goto bo
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c8 < 1073741824 {
		goto bp
	}
	if i == X {
		j = h
		f = i
		k = B
		goto c
	}
af:
	if bB != 0 {
		dd = base.B2i32(x == fw)
		goto ag
	}
	dc = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= dc {
		dd = dc
		goto ag
	}
	bo = 644
ah:
	C = h
	D = i
	E = bo
	F = d
h:
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		s = C
		t = D
		u = E
		v = c
		w = e
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		s = C
		t = D
		u = E
		v = c
		w = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = C
	t = D
	u = E
	v = c
	w = e
	goto a
ai:
	C = h
	D = f
	E = 642
	F = d
	goto h
D:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dM {
		goto aj
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dN
	if dN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if aD == 0 {
		s = aA
		t = aB
		u = aC
		v = c
		w = e
		goto a
	}
	C = aA
	D = aB
	E = aC
	F = aD
	goto h
ak:
	if 1073741823 < a9 {
		ax = au
		d = av
		V = aw
		goto A
	}
	cK = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		ax = au
		d = av
		V = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ax = au
	d = av
	V = aw
	goto A
bf:
	cG = 0
	cH = 641
	at = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if at != 0 {
		goto bq
	}
	cI = 0
	aA = cI
	aB = cG
	ad = g
	aC = cH
	aD = cI
	goto D
bg:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	cF = 0
	a9 = cE
	au = cF
	av = g
	aw = cF
	goto ak
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fu)+112))
	if cJ == 0 {
		aA = 0
		aB = cG
		ad = g
		aC = cH
		aD = at
		goto D
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = fv
	au = -1
	av = at
	aw = cJ
	goto ak
al:
	bo = 643
	goto ah
E:
	bo = 645
	goto ah
br:
	C = h
	D = z
	E = 646
	F = d
	goto h
g:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto am
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
bs:
	aE = J
	ae = j
	af = f
	ag = e
	ah = c
	ai = e
	goto aR
bh:
	cQ = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cQ != 0 {
		h = cQ
		B = k
		goto bj
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto g
	}
	fA = m.G30
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn383(m, cR, fB)
	a = m.M
	if fC != 0 {
		goto bt
	}
	C = j
	D = f
	E = 641
	F = d
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cP + 1
	bd = bc
	goto ac
bi:
	if cM <= k {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cO {
		bd = bb
		goto ac
	}
	bc = bb
	cP = cO
	goto ab
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bk:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bu
	}
	fF = m.G17
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cZ, fG)
	a = m.M
	if fH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	c0 = Fn362(m, be)
	a = m.M
	if c0 == 0 {
		goto ai
	}
	p = c0
	goto ad
bl:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 != 0 {
		i = c2
		goto bn
	}
	aA = h
	aB = f
	ad = p
	aC = 642
	aD = d
	goto D
an:
	if 1073741823 < bh {
		goto ao
	}
	db = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if i == Y {
		j = h
		f = i
		k = B
		goto c
	}
	goto af
bo:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bv
	}
	fL = m.G17
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, da, fM)
	a = m.M
	if fN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	bg = Fn362(m, bf)
	a = m.M
	if bg == 0 {
		goto al
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = fO
	Y = bg
	goto an
bp:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = c9
	bh = c9
	Y = X
	goto an
ao:
	if i == Y {
		j = h
		f = i
		k = B
		goto c
	}
	goto af
ag:
	if dd != 0 {
		goto bw
	}
	z = i
F:
	dv = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[9])))
	bl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[12])))
	fX = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bl, fX)
	a = m.M
	if ab == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dw {
		r = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw + 1
	r = ab
ap:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G28
	if f1 == f2 {
		goto by
	}
	O = 0
	ac = r
	dD = -2147483645
	dE = b + 96 | 4
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	dF = 0
	az = Fn345(m, ac, dE, dD, dF)
	a = m.M
	if O == dF {
		goto G
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto aq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	if az == 0 {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		j = h
		f = z
		k = B
		goto c
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dL
	if dL != 0 {
		j = h
		f = z
		k = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	j = h
	f = z
	k = B
	goto c
bw:
	de = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[9])))
	bi = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[21])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bi, fQ)
	a = m.M
	if Z == 0 {
		goto bA
	}
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		q = Z
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = df + 1
	q = Z
ar:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fV = m.G28
	if fU == fV {
		goto bB
	}
	N = 0
	dm = -2147483647
	aa = q
	dn = b + 100
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	do = 0
	ay = Fn345(m, aa, dn, dm, do)
	a = m.M
	if N == do {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	if ay == 0 {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		z = ay
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		z = ay
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = ay
	goto F
bA:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bD
	}
	fR = m.G17
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, dg, fS)
	a = m.M
	if fT == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	dh = Fn362(m, bi)
	a = m.M
	if dh == 0 {
		goto E
	}
	q = dh
	goto ar
bB:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < di {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + 1
bE:
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dj + 1
bF:
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dk {
		goto at
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	N = bk
	dm = 2
	aa = bj
	dn = b + 96
	goto bC
H:
	goto br
bx:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bG
	}
	fY = m.G17
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, dx, fZ)
	a = m.M
	if f0 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dy = Fn362(m, bl)
	a = m.M
	if dy == 0 {
		goto H
	}
	r = dy
	goto ap
by:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dz {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dz + 1
bH:
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dA + 1
bI:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	O = bn
	ac = bm
	dD = 4
	dE = b + 96
	goto bz
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	gD = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 69466
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 21592
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aF+102398, b)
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
	Fn956(m, eV+69447, 954, eV+2608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 69466
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 21592
	gA = m.G15
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, aR+102398, b+32)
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
	fa = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[26])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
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
	fg = m.G28
	if ff == fg {
		goto ay
	}
	ai = 0
	bX = -2147483647
	ap = F
	bY = b + 68
az:
	fh = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	z = Fn966(m, ap, bY, bX)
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
	fi = m.G12
	if b3 == fi {
		goto aA
	}
	fj = m.G29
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
	fm = m.G12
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
	dT = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[28])))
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
	Fn956(m, eB+69447, am, eB+2608)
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
	e4 = Fn1096(m, l3, bF, b+64, b+56, l2, aE, e3+69466)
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
	eZ = Fn1096(m, l3, bF, b+64, b+56, l2, aE, eY+69466)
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
	Fn956(m, eC+69447, bB, eC+2608)
	a = m.M
	eD = b
	eE = bC
	eF = z
	eG = bD
	goto aM
m:
	b9 = m.G1
	Fn956(m, b9+69447, 959, b9+2608)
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
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bR, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bS = Fn959(m, a2)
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
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[29])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[30])))
	if ck < 1 {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fr != 32 {
		goto Q
	}
	cl = m.G1
	cm = ck + -1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30]))) = cm
	P = *(*int32)(unsafe.Add(a, uint32(cl+866948+cm<<2)+2248))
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
	fv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	e = Fn1149(m, fv, fu+411, fw, Q, fx, fy, fz)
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
	fA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[26])))
	ba = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[36])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[37])))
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
	fo = m.G30
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = Fn981(m, cg, fp)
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
	fC = m.G17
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
	Fn956(m, cx+25812, cw, cx+2608)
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
	cD = Fn959(m, ba)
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
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[26])))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[38])))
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
	fP = m.G29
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
	fL = m.G17
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cI, fM)
	a = m.M
	if fN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cJ = Fn959(m, bb)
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
		fS = Fn960(m, A, I)
		a = m.M
		i = fS
		goto X
	}
bb:
	fT = Fn961(m, A, I)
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
	cU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[39])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[40])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[41])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[42])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[43])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[44])))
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
	gj = m.G28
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
	U = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[45])))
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
		gs = Fn960(m, z, K)
		a = m.M
		j = gs
		goto ao
	}
bC:
	gt = Fn961(m, z, K)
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
	gv = m.G12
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[46])))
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
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	es = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	gZ = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 8921
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 21592
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aA+102398, b+16)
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
	Fn1309(m, el+8885, 1024, el+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba + 8921
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba + 21592
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ba+102398, b+48)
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
	z = Fn1308(m, E, -1, 1)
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
	Fn1309(m, d0+8885, s, d0+1774)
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
	ez = Fn1520(m, l3, bK, b+80, b+96, l2, az, ey+8921)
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
	eu = Fn1520(m, l3, bK, b+80, b+96, l2, az, et+8921)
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
	fd = m.G51
	aa = Fn1298(m, fd, b+84, -2147483647, ao)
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
	e9 = m.G22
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[49])))
	ce = eR
	aD = bm
	F = C
	an = C
	goto R
aR:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = al + 4
	eN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eO = m.G25
	eP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[50])))
	if eN != eO {
		goto aO
	}
	b7 = b6
	b8 = b5
	C = al
	goto T
at:
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eG = m.G25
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
	eJ = m.G25
	if eI != eJ {
		goto aU
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[50])))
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
	eM = Fn1651(m, b+108)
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
	eT = m.G25
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+48))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eW = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, C, b7)
	a = m.M
	bn = eW
	goto C
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e0 = m.G25
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[49])))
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
	e5 = m.G25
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
	gF = m.G30
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = Fn1339(m, dD, gG)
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
	fg = m.G25
	if ff == fg {
		g = aE
		goto E
	}
	cs = 0
	fh = Fn1651(m, b+108)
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
		fl = Fn1313(m, E, g)
		a = m.M
		u = fl
		goto Y
	}
a6:
	fm = Fn1314(m, E, g)
	a = m.M
	u = fm
	goto Y
a5:
	fn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fo = m.G25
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
	fr = m.G25
	fs = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[50])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[51])))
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
	fu = m.G25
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
	fI = m.G25
	fJ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[50])))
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
	fP = m.G22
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
	fL = m.G25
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
	fY = m.G23
	if H == fY {
		goto ah
	}
	fZ = m.G24
	if H == fZ {
		goto ah
	}
	f0 = m.G5
	if H != f0 {
		goto bE
	}
ah:
	f1 = m.G23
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
	f5 = m.G25
	f6 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[51])))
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
	gd = m.G22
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
	f9 = m.G25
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
	gr = m.G42
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	if gr != dy {
		x = dy
		goto b
	}
	gs = m.G42
	dz = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < dz {
		goto r
	}
	gt = m.G42
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = dA
	if dA != 0 {
		goto r
	}
	gu = m.G42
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
	gA = m.G15
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+102789, b)
	a = m.M
	goto ac
aj:
	gn = m.G25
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
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[52])))
	ad = Fn1655(m, y, gJ, 10)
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[53])))
	v = Fn1656(m, ad, gL)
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
	gM = m.G23
	if v == gM {
		goto am
	}
	gN = m.G24
	if v == gN {
		goto am
	}
	gO = m.G5
	if v != gO {
		goto bU
	}
am:
	gP = m.G23
	dL = base.B2i32(v == gP)
bV:
	if dL != 0 {
		goto bW
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[54])))
	L = Fn1296(m, gR)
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
	dM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[55])))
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
	Fn1350(m, ae, av, av)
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
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f5 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 36093
	ew = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bC = u + 4913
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
	bE = u + 21592
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, u+102398, b)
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
	Fn4423(m, bN+36086, 1467, bN+2220)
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
	Fn4423(m, dP+36086, f, dP+2220)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[61])))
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
	eA = m.G17
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bO, eB)
	a = m.M
	if eC == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bP = Fn4447(m, aI)
	a = m.M
	if bP == 0 {
		goto t
	}
	k = bP
	goto u
v:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	aI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[60])))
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
	d7 = Fn4566(m, l3, l1+l2<<2, b+128, b+96, l2, av, d6+36093, a7)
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
	ee = m.G23
	bi = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bi {
		goto aE
	}
	ef = m.G23
	*(*int32)(unsafe.Add(a, uint32(ef))) = bi + 1
aE:
	bj = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab + 36093
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab + 102944
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ab+102398, b+64)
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
	er = m.G23
	bx = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bx {
		goto aO
	}
	es = m.G23
	*(*int32)(unsafe.Add(a, uint32(es))) = bx + 1
aO:
	by = m.G23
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
	bC = u + 5666
	goto al
am:
	bD = 1
	goto an
ao:
	bE = u + 102944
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
	eI = m.G28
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eK
	b0 = 0
	aj = Fn4448(m, J, bY, bZ, b0)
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eO
	b7 = 1483
	eP = m.G35
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	K = Fn4448(m, eQ, b+132, -2147483647, aM)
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
	aN = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[64])))
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		ak = aN
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cd + 1
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[64])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[64])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cJ {
		al = aU
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cJ + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[64])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[59])))
	a1 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[65])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[66])))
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
	f3 = m.G28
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
	t = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[67])))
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
	Fn4477(m, K, L, L, L)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[68])))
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
	e6 = m.G28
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
	aR = Fn4448(m, P, co, cp, cq)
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
	x = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[69])))
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cx + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[70])))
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
	fc = m.G11
	if cA == fc {
		goto X
	}
	fd = m.G5
	if q == fd {
		goto X
	}
	cB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, cB+21363, b+48)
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
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, ci, e3)
	a = m.M
	if e4 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cj = Fn4447(m, aO)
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
	Q = Fn4448(m, fk, b+132, -2147483647, cC)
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
	Fn4477(m, Q, aT, aT, aT)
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
	fw = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[59])))
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[71])))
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
	fC = m.G28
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
	aY = Fn4448(m, S, cU, cV, cW)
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
	fy = m.G17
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
	cP = Fn4447(m, aV)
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
	z = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[72])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c3 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[70])))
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
	fI = m.G11
	if c6 == fI {
		goto bq
	}
	fJ = m.G5
	if r != fJ {
		c7 = m.G1
		fK = *(*int32)(unsafe.Add(a, uint32(c6)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7 + 21735
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = fK
		fL = m.G15
		fM = *(*int32)(unsafe.Add(a, uint32(fL)))
		fN = m.Env.PyErr_Format(m, fM, c7+21363, b+32)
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
	T = Fn4448(m, fQ, b+132, -2147483647, c8)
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
	Fn4477(m, T, a0, a0, a0)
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
	fV = m.G17
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, dh, fW)
	a = m.M
	if fX == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	di = Fn4447(m, a1)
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
func Fn7312(m *base.Module, l0 int32) int32 {
	a := m.M
	var dO, b, dP, aZ, dQ, dR, dS, a0, a1, ac, ad, a2, a3, a4, a5, a6 int32
	var a7, ap, dT, dU, dV, dW, aq, a8, ar, a9, dX, ba, as, dY, at, dZ int32
	var bb, au, bc, bd, av, be, bf, aw, p, T, bg, bh, ax, d0, d1, D int32
	var ae, x, d2, d3, bi, bj, d4, bk, bl, ay, U, d5, d6, az, af, aA int32
	var aB, ag, ah, aC, ai, aD, aE, d7, d8, bm, bn, aj, d9, ak, bo, bp int32
	var ea, bq, br, eb, bs, bt, ec, bu, bv, bw, aF, aG, ed, ee, ef, bx int32
	var aH, eg, by, eh, bz, bA, ei, V, W, bB, bC, bD, bE, bF, ej, bG int32
	var ek, el, em, en, bH, X, bI, bJ, bK, bL, eo, ep, aI, eq, er, es int32
	var bM, bN, bO, bP, bQ, bR, bS, et, eu, ev, ew, ex, aJ, ey, ez, eA int32
	var eB, aK, eC, eD, bT, eE, eF, u, aL, eG, eH, eI, eJ, bU, eK, E int32
	var eL, y, bV, eM, bW, F, bX, eN, eO, eP, bY, bZ, b0, b1, b2, eQ int32
	var eR, z, b3, eS, b4, G, b5, eT, eU, eV, b6, b7, b8, b9, aM, eW int32
	var eX, eY, s, ca, cb, al, cc, H, cd, eZ, e0, e1, ce, cf, I, cg int32
	var e2, e3, e4, ch, ci, cj, ck, aN, e5, e6, q, aO, cl, cm, J, cn int32
	var K, co, e7, e8, e9, cp, cq, L, cr, fa, fb, fc, cs, ct, N, cu int32
	var fd, fe, ff, cv, cw, cx, cy, am, fg, fh, fi, j, an, cz, cA, cB int32
	var w, cC, O, cD, fj, fk, fl, cE, cF, P, cG, fm, fn, fo, cH, cI int32
	var Q, cJ, fp, fq, fr, cK, cL, R, cM, fs, ft, fu, cN, cO, cP, cQ int32
	var aP, fv, fw, fx, fy, cR, fz, fA, f, A, k, cS, cT, fB, fC, fD int32
	var cU, cV, fE, fF, fG, cW, cX, fH, fI, fJ, cY, cZ, fK, fL, fM, aQ int32
	var Y, fN, fO, fP, fQ, t, fR, fS, aR, c0, Z, fT, fU, fV, c1, fW int32
	var fX, c2, c3, c4, c5, B, l, c6, c7, fY, fZ, f0, c8, c9, f1, f2 int32
	var f3, da, db, f4, f5, f6, aS, dc, f7, f8, f9, aa, ga, gb, gc, gd int32
	var v, ge, ab, gf, gg, gh, dd, gi, gj, de, df, dg, dh, di, dj, gk int32
	var gl, C, gm, dk, dl, gn, gp, gq, dm, dn, do, dp, S, dq, dr, gr int32
	var gs, gt, ds, dt, n, o, du, dv, dw, c, g, d, e, dx, dy, dz int32
	var dA, dB, dC, r, aT, aU, dD, dE, gu, gv, gw, aV, aW, dF, dG, dH int32
	var dI, h, i, gx, dJ, gy, gz, aX, dK, ao, gA, dL, dM, gB, gC, gD int32
	var gE, gF, gG, dN, aY int32
	var gH, gI int64
	_, _, _, _ = dX, fR, ge, gm
	dO = m.G0
	b = dO - 256
	m.G0 = b
	dP = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[73])))
	if aZ == 0 {
		goto P
	}
	if aZ != l0 {
		goto Q
	}
	aY = 0
k:
	m.G0 = b + 256
	return aY
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0 + 1
R:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[73]))) = l0
	ac = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[74]))) = ac
	ad = 0
	if ac == ad {
		r = ad
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
S:
	a3 = m.G1
	a4 = m.Env.PyImport_AddModuleRef(m, a3+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75]))) = a4
	if a4 == 0 {
		r = ad
		goto e
	}
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[76]))) = a6
	if a6 == 0 {
		r = ad
		goto e
	}
	a7 = 0
	ap = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[73])))
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[75])))
	dV = m.Env.PyObject_SetAttrString(m, dT, ap+82552, dU)
	a = m.M
	if dV < a7 {
		r = a7
		goto e
	}
	dW = m.G7
	aq = *(*int32)(unsafe.Add(a, uint32(dW)))
	if aq&-65536 == 51314688 {
		goto T
	}
	a8 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aq)>>(uint(a8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar + 4973
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 45249
	a9 = b + 48
	dX = m.Env.PyOS_snprintf(m, a9, int32(200), ar+66868, b+a8)
	a = m.M
	ba = 1
	as = 0
	dY = m.Env.PyErr_WarnEx(m, as, a9, ba)
	a = m.M
	if dY < as {
		h = ba
		i = as
		goto b
	}
T:
	at = 0
	dZ = m.G1
	bb = m.Env.PyTuple_New(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[77]))) = bb
	if bb == at {
		r = at
		goto e
	}
	au = 0
	bc = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, bc+102944, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[78]))) = bd
	if bd == au {
		r = au
		goto e
	}
	av = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+102944, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79]))) = bf
	if bf == av {
		r = av
		goto e
	}
	aw = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aw, int32(1093))
	a = m.M
	if p == aw {
		h = 1
		i = aw
		goto b
	}
	T = p + 16
	bg = 0
	bh = bg
	ax = bg
U:
	d0 = m.G1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+455568+ax))))
	D = bh
	ae = d1 | 65280
	x = ax + 1
V:
	if ae&1 == 0 {
		goto W
	}
	d2 = m.G1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+455568+x))))
	*(*uint8)(unsafe.Add(a, uint32(T+D))) = uint8(d3)
	bi = 1
	ag = D + bi
	ah = x + bi
X:
	if 1093 <= uint32(ag) {
		goto Y
	}
	if ae&512 == 0 {
		bh = ag
		ax = ah
		goto U
	}
	D = ag
	ae = int32(uint32(ae) >> 1)
	x = ah
	goto V
Q:
	dQ = m.G1
	dR = m.G6
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+96801)
	a = m.M
	aY = -1
	goto k
f:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[73])))
	if gG != 0 {
		goto Z
	}
	dN = -1
aa:
	aY = dN
	goto k
b:
	gx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[73])))
	if dJ == 0 {
		goto ab
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[74])))
	if i^1|base.B2i32(gz == 0) != 0 {
		ao = dJ
		goto ac
	}
	aX = m.G1
	Fn7323(m, aX+4968, h, aX+768)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	if dK == 0 {
		goto f
	}
	ao = dK
ac:
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[73]))) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
l:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = dH
	i = dI
	goto b
ad:
	gu = m.G1
	gv = m.G6
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+66037)
	a = m.M
	aV = 1
	aW = 0
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		h = aV
		i = aW
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		h = aV
		i = aW
		goto b
	}
	dH = aV
	dI = aW
	goto l
m:
	aT = 1
	aU = 0
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		h = aT
		i = aU
		goto b
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE == 0 {
		dH = aT
		dI = aU
		goto l
	}
	h = aT
	i = aU
	goto b
e:
	h = 1
	i = r
	goto b
Y:
	if ah != 866 {
		goto ad
	}
	aC = 0
	ai = aC
	aD = aC
	aE = aC
ae:
	d7 = m.G1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+455200+ai))))
	bm = d8 & 63
	bn = 0
	aj = m.Env.PyUnicode_DecodeUTF8(m, T+aD, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	if aj == bn {
		ak = aj
		goto n
	}
	if uint32(aE) < 13 {
		ak = aj
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ak = d9
n:
	if ak != 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	h = 1
	i = 0
	goto b
W:
	bj = x + 2
	d4 = m.G1
	bk = d4 + 455568 + x
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ay = bl & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto ag
	}
	az = bj
	af = U
	aA = ay
p:
	aB = af + 3
	if aB == 0 {
		goto ah
	}
	base.MemoryCopy(m, T+D, T+(D-(aA+af))+-3, aB)
ah:
	ag = aB + D
	ah = az
	goto X
ag:
	if !(base.I32_extend8_s(U) < 0) {
		az = bj
		af = U & 31
		aA = U<<2&384 + ay
		goto p
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+455568+x+2))))
	az = x + 3
	af = d6
	aA = U<<7&16256 + ay
	goto p
ai:
	eb = m.G1
	bs = T + bq
	bt = m.Env.PyBytes_FromStringAndSize(m, bs, int32(134))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[80]))) = bt
	if bt == 0 {
		goto m
	}
	ec = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, bs+134, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[81]))) = bu
	if bu == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aF = 124
aj:
	aG = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed+923780+aF)))
	ef = m.Env.PyObject_Hash(m, ee)
	a = m.M
	if ef == -1 {
		r = aG
		goto e
	}
	bx = aF + 4
	if bx != 488 {
		aF = bx
		goto aj
	}
	aH = 1
	eg = m.G1
	by = m.Env.PyLong_FromLong(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[82]))) = by
	if by == 0 {
		h = aH
		i = aG
		goto b
	}
	eh = m.G1
	bz = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[83]))) = bz
	if bz == 0 {
		h = aH
		i = aG
		goto b
	}
	bA = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bA == 0 {
		goto g
	}
	ei = m.G1
	V = m.Env.PyUnicode_FromStringAndSize(m, ei+92420, int32(9))
	a = m.M
	if V == 0 {
		goto g
	}
	W = m.Env.PyObject_GetItem(m, bA, V)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if W == 0 {
		goto g
	}
	bD = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if bD == -1 {
		goto g
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[84]))) = bD
ak:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto d
	}
	en = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = en
	bH = 1
	X = m.Env.PyTuple_Pack(m, bH, b)
	a = m.M
	if X == 0 {
		goto al
	}
	bI = m.G1
	bJ = Fn7313(m, 0, bI+780800, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[85]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		aI = bJ
		goto am
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[85])))
	aI = ep
am:
	if aI != 0 {
		bM = aI
		goto ao
	}
al:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		r = bH
		goto e
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[85])))
	bM = es
ao:
	bN = m.G1
	bO = 0
	bP = Fn7313(m, bM, bN+780888, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[86]))) = bP
	if bP == bO {
		goto ap
	}
	bQ = m.G1
	bR = 0
	bS = Fn7313(m, bR, bQ+780908, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[87]))) = bS
	if bS != 0 {
		goto aq
	}
ap:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		goto d
	}
aq:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu != 0 {
		goto d
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev != 0 {
		goto d
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[88])))
	if ex == 0 {
		goto ar
	}
	aJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[73])))
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[89])))
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	eB = m.Env.PyObject_SetAttr(m, ey, ez, eA)
	a = m.M
	if eB < 0 {
		goto d
	}
ar:
	aK = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aK == 0 {
		goto d
	}
	eC = m.G1
	eD = m.Env.PyDict_GetItemString(m, aK, eC+4973)
	a = m.M
	if eD != 0 {
		goto as
	}
	bT = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	eF = m.Env.PyDict_SetItemString(m, aK, bT+4973, eE)
	a = m.M
	if eF < 0 {
		goto d
	}
as:
	u = m.G1
	aL = m.G9
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91]))) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94]))) = u + 924248
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95]))) = u + 924164
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96]))) = u + 924136
	eG = Fn7314(m)
	a = m.M
	if eG < 0 {
		goto d
	}
	eH = Fn7315(m)
	a = m.M
	if eH < 0 {
		goto d
	}
	eI = Fn7316(m)
	a = m.M
	if eI < 0 {
		goto d
	}
	eJ = Fn7317(m)
	a = m.M
	if eJ < 0 {
		goto d
	}
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	E = 1
	eL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	y = Fn7318(m, eL, b+48, E)
	a = m.M
	if y != 0 {
		goto at
	}
	h = 3
	i = E
	goto b
af:
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(ea+923780+ai+124))) = ak
	bq = aD + bm
	br = aE + 1
	if br != 89 {
		ai = ai + 4
		aD = bq
		aE = br
		goto ae
	}
	goto ai
g:
	bG = 1
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[84]))) = bG
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el != 0 {
		r = bG
		goto e
	}
	goto ak
d:
	r = 1
	goto e
at:
	bV = 3
	eM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[97])))
	F = Fn7319(m, y, bW)
	a = m.M
	if F == 0 {
		n = bV
		o = y
		goto c
	}
	bX = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[74])))
	eP = m.Env.PyDict_SetItem(m, eO, bW, F)
	a = m.M
	if eP < bX {
		c = bV
		g = y
		d = bX
		e = F
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	b2 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[100])))
	z = Fn7318(m, eR, b+48, 1)
	a = m.M
	if z != 0 {
		goto au
	}
	h = 5
	i = 1
	goto b
a:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if e == 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dz {
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	if dA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		h = c
		i = E
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		h = c
		i = E
		goto b
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		h = c
		i = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	i = E
	goto b
w:
	c = du
	g = dv
	d = dw
	e = 0
	goto a
c:
	du = n
	dv = o
	dw = 0
	goto w
au:
	b3 = 5
	eS = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[99])))
	G = Fn7319(m, z, b4)
	a = m.M
	if G == 0 {
		n = b3
		o = z
		goto c
	}
	b5 = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[74])))
	eV = m.Env.PyDict_SetItem(m, eU, b4, G)
	a = m.M
	if eV < b5 {
		c = b3
		g = z
		d = b5
		e = G
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	aM = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[103])))
	s = Fn7318(m, eY, b+48, 2)
	a = m.M
	if s == 0 {
		h = 6
		i = 1
		goto b
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[102])))
	al = 6
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[101])))
	H = Fn7319(m, s, cc)
	a = m.M
	if H == 0 {
		n = al
		o = s
		goto c
	}
	cd = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[74])))
	e1 = m.Env.PyDict_SetItem(m, e0, cc, H)
	a = m.M
	if e1 < cd {
		c = al
		g = s
		d = cd
		e = H
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	I = Fn7319(m, s, cb)
	a = m.M
	if I == 0 {
		n = al
		o = s
		goto c
	}
	cg = 0
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[74])))
	e4 = m.Env.PyDict_SetItem(m, e3, cb, I)
	a = m.M
	if e4 < cg {
		c = al
		g = s
		d = cg
		e = I
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	aN = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e5
	gH = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = gH
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
	q = Fn7318(m, e6, b+48, 3)
	a = m.M
	if q == 0 {
		h = 7
		i = 1
		goto b
	}
	aO = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[107])))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[105])))
	J = 7
	cn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[104])))
	K = Fn7319(m, q, cn)
	a = m.M
	if K == 0 {
		n = J
		o = q
		goto c
	}
	co = 0
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[74])))
	e9 = m.Env.PyDict_SetItem(m, e8, cn, K)
	a = m.M
	if e9 < co {
		c = J
		g = q
		d = co
		e = K
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	L = Fn7319(m, q, cm)
	a = m.M
	if L == 0 {
		n = J
		o = q
		goto c
	}
	cr = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[74])))
	fc = m.Env.PyDict_SetItem(m, fb, cm, L)
	a = m.M
	if fc < cr {
		c = J
		g = q
		d = cr
		e = L
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto D
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	N = Fn7319(m, q, cl)
	a = m.M
	if N == 0 {
		n = J
		o = q
		goto c
	}
	cu = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[74])))
	ff = m.Env.PyDict_SetItem(m, fe, cl, N)
	a = m.M
	if ff < cu {
		c = J
		g = q
		d = cu
		e = N
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	am = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	gI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gI
	fi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[111])))
	j = Fn7318(m, fi, b+48, 4)
	a = m.M
	if j == 0 {
		h = 8
		i = 1
		goto b
	}
	an = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[112])))
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	cB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	w = 8
	cC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[108])))
	O = Fn7319(m, j, cC)
	a = m.M
	if O == 0 {
		n = w
		o = j
		goto c
	}
	cD = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[74])))
	fl = m.Env.PyDict_SetItem(m, fk, cC, O)
	a = m.M
	if fl < cD {
		c = w
		g = j
		d = cD
		e = O
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	P = Fn7319(m, j, cB)
	a = m.M
	if P == 0 {
		n = w
		o = j
		goto c
	}
	cG = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[74])))
	fo = m.Env.PyDict_SetItem(m, fn, cB, P)
	a = m.M
	if fo < cG {
		c = w
		g = j
		d = cG
		e = P
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	Q = Fn7319(m, j, cA)
	a = m.M
	if Q == 0 {
		n = w
		o = j
		goto c
	}
	cJ = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[74])))
	fr = m.Env.PyDict_SetItem(m, fq, cA, Q)
	a = m.M
	if fr < cJ {
		c = w
		g = j
		d = cJ
		e = Q
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	R = Fn7319(m, j, cz)
	a = m.M
	if R == 0 {
		n = w
		o = j
		goto c
	}
	cM = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[74])))
	fu = m.Env.PyDict_SetItem(m, ft, cz, R)
	a = m.M
	if fu < cM {
		c = w
		g = j
		d = cM
		e = R
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	aP = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[74])))
	fw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[113])))
	fx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[114])))
	fy = m.Env.PyDict_SetItem(m, fv, fw, fx)
	a = m.M
	if !(0 <= fy) {
		h = 10
		i = 1
		goto b
	}
	cR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[115])))
	fA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[116])))
	f = Fn7320(m, fz, fA)
	a = m.M
	if f == 0 {
		h = 13
		i = 1
		goto b
	}
	A = 14
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		n = A
		o = f
		goto c
	}
	cS = 0
	cT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[117])))
	fC = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[108])))
	fD = m.Env.PyDict_SetItem(m, k, fB, fC)
	a = m.M
	if fD < cS {
		c = A
		g = f
		d = cS
		e = k
		goto a
	}
	cU = 0
	cV = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[118])))
	fF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[119])))
	fG = m.Env.PyDict_SetItem(m, k, fE, fF)
	a = m.M
	if fG < cU {
		c = A
		g = f
		d = cU
		e = k
		goto a
	}
	cW = 0
	cX = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[120])))
	fI = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[121])))
	fJ = m.Env.PyDict_SetItem(m, k, fH, fI)
	a = m.M
	if fJ < cW {
		c = A
		g = f
		d = cW
		e = k
		goto a
	}
	cY = 0
	cZ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[122])))
	fL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[123])))
	fM = m.Env.PyDict_SetItem(m, k, fK, fL)
	a = m.M
	if fM < cY {
		c = A
		g = f
		d = cY
		e = k
		goto a
	}
	aQ = 0
	Y = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
	t = Fn7321(m, Y+780768, aQ, fN, fO, fP, fQ)
	a = m.M
	if t == aQ {
		c = A
		g = f
		d = aQ
		e = k
		goto a
	}
	fR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	fS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = aR
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	if Z == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = m.G9
	fV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[127])))
	if fT != fU {
		goto aw
	}
	fW = m.Env.PyDict_SetItem(m, f, c1, t)
	a = m.M
	c2 = fW
ax:
	c3 = 0
	if c3 <= c2 {
		goto ay
	}
	c = A
	g = f
	d = t
	e = c3
	goto a
aw:
	fX = m.Env.PyObject_SetItem(m, f, c1, t)
	a = m.M
	c2 = fX
	goto ax
ay:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	B = 32
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		n = B
		o = f
		goto c
	}
	c6 = 0
	c7 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[128])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[110])))
	f0 = m.Env.PyDict_SetItem(m, l, fY, fZ)
	a = m.M
	if f0 < c6 {
		c = B
		g = f
		d = l
		e = c6
		goto a
	}
	c8 = 0
	c9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[129])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[109])))
	f3 = m.Env.PyDict_SetItem(m, l, f1, f2)
	a = m.M
	if f3 < c8 {
		c = B
		g = f
		d = l
		e = c8
		goto a
	}
	da = 0
	db = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[130])))
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[112])))
	f6 = m.Env.PyDict_SetItem(m, l, f4, f5)
	a = m.M
	if f6 < da {
		c = B
		g = f
		d = l
		e = da
		goto a
	}
	aS = 0
	dc = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[122])))
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[123])))
	f9 = m.Env.PyDict_SetItem(m, l, f7, f8)
	a = m.M
	if f9 < aS {
		c = B
		g = f
		d = l
		e = aS
		goto a
	}
	aa = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[131])))
	gb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[132])))
	v = Fn7321(m, aa+780784, 8, ga, gb, gc, gd)
	a = m.M
	if v == 0 {
		c = B
		g = f
		d = l
		e = aS
		goto a
	}
	ge = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	if ab == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gg = m.G9
	gh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[133])))
	if gf != gg {
		goto az
	}
	gi = m.Env.PyDict_SetItem(m, f, dd, v)
	a = m.M
	de = gi
aA:
	df = 0
	if df <= de {
		goto aB
	}
	c = B
	g = f
	d = df
	e = v
	goto a
az:
	gj = m.Env.PyObject_SetItem(m, f, dd, v)
	a = m.M
	de = gj
	goto aA
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto M
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	di = 13
	dj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[115])))
	gl = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[77])))
	C = Fn7322(m, gk, gl, f)
	a = m.M
	if C == 0 {
		n = di
		o = f
		goto c
	}
	gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	dk = 0
	dl = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[74])))
	gp = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[115])))
	gq = m.Env.PyDict_SetItem(m, gn, gp, C)
	a = m.M
	if gq < dk {
		c = di
		g = f
		d = dk
		e = C
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		goto d
	}
	dq = 0
	dr = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[74])))
	gs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[134])))
	gt = m.Env.PyDict_SetItem(m, gr, gs, S)
	a = m.M
	if !(dq <= gt) {
		du = 1
		dv = S
		dw = dq
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto f
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dt
	if dt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
ab:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto f
	}
	gC = m.G1
	gD = m.G3
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	m.Env.PyErr_SetString(m, gE, gC+4968)
	a = m.M
	goto f
Z:
	dN = 0
	goto aa
}
func Fn7542(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn7541(m, l0, l1, 0)
	return a
}
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eg = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eg
	f6 = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 14777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 21592
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ac+102398, b)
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
	Fn7741(m, ee+14744, 358, ee+1683)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 14777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21592
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aB+102398, b+32)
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
	bx = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[137])))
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
	Fn7741(m, dX+14744, k, dX+1683)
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
	en = Fn7951(m, l3, bn, b+88, b+64, l2, ab, em+14777)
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
	ei = Fn7951(m, l3, bn, b+88, b+64, l2, ab, eh+14777)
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
	ey = m.G11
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
	ez = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[138])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[139])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[140])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[141])))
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
	eJ = m.G28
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
	eK = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	eL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[142])))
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
	eB = m.G17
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
	aO = Fn7748(m, aN)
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
	eM = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	eN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[142])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[140])))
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
	eV = m.G11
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[143])))
	cb = Fn8016(m, b+104, eX)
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
	cf = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[137])))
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
	e3 = m.G11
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
	cm = Fn8016(m, b+108, G)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[138])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[144])))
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
	e6 = m.G17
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
	a1 = Fn7748(m, a0)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[145])))
	fg = m.G24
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
	fk = m.Env.Py_EnterRecursiveCall(m, fj+10679)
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
	cR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[146])))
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
	q = Fn7732(m, ft, b+88|4, -2147483648)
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
	fu = m.G11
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
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	c1 = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	s = Fn8008(m, b+88, 3, fH+c1, c2<<25>>31+int32(uint32(c2)>>(uint(c1)%32))&7)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[148])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[150])))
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
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetString(m, fo, fm+42561)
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
	fv = m.G25
	if a9 != fv {
		goto bg
	}
	fw = m.G25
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
	fz = m.G22
	if a9 == fz {
		fA = m.G22
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		aq = fC
		goto ab
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[151])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[148])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[150])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[148])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[150])))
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
func Fn9066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gK = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE + 36257
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE + 102944
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aE+102398, b+16)
	a = m.M
a:
	d7 = m.G1
	Fn8996(m, d7+36241, 82, d7+2734)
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
	bH = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[156])))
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
	Fn8996(m, dK+36241, S, dK+2734)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[155])))
	d = Fn8985(m, eg, a4, a4)
	a = m.M
	if d != 0 {
		goto aq
	}
	bE = m.G1
	Fn8996(m, bE+36241, 84, bE+2734)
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
	eb = Fn9058(m, l3, l1+l2<<2, b+96, a3, b+80, l2, a1, ea+36257, a3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC + 36257
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC + 102944
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, aC+102398, b+48)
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
	Fn8996(m, dR+36241, az, dR+2734)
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
	eo = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[157])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[158])))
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
	et = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[160])))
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
	eq = m.G17
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bO, er)
	a = m.M
	if es == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bP = Fn8999(m, a5)
	a = m.M
	if bP == 0 {
		goto B
	}
	ad = bP
	goto C
az:
	ev = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[161])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[157])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[158])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[162])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[165])))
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
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b7, eC)
	a = m.M
	if eD == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	a7 = Fn8999(m, a6)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[166])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[167])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[168])))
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
	eT = m.G23
	if k == eT {
		goto P
	}
	eU = m.G24
	if k == eU {
		goto P
	}
	eV = m.G5
	if k != eV {
		goto a0
	}
P:
	eW = m.G23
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
	co = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[167])))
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
	e1 = m.G11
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
	fq = m.G11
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
	fC = m.G11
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
	fO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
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
	cA = Fn9067(m, b+96, 9, fT+fU+fV+fW+328, cx<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cx)>>(uint(aL)%32))&aM|(cw<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cw)>>(uint(aL)%32))&aM)|(cy<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cy)>>(uint(aL)%32))&aM)|(cz<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(cz)>>(uint(aL)%32))&aM))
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
	ff = m.G25
	if bc != ff {
		goto bd
	}
	fg = m.G25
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
	e2 = m.G25
	if bb != e2 {
		goto be
	}
	e3 = m.G25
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
	e6 = m.G22
	if bb == e6 {
		e7 = m.G22
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)+44))
		e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		af = e9
		goto W
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[174])))
	fc = m.Env.PyObject_Format(m, e, fb)
	a = m.M
	af = fc
	goto W
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = m.G11
	if bc != fd {
		goto bc
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = fe
	cs = af
	goto a6
bd:
	fj = m.G22
	if bc == fj {
		fk = m.G22
		fl = *(*int32)(unsafe.Add(a, uint32(fk)+44))
		fm = m.T0[fl].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aG = fm
		goto V
	}
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[174])))
	fp = m.Env.PyObject_Format(m, e, fo)
	a = m.M
	aG = fp
	goto V
a8:
	fr = m.G25
	if be != fr {
		goto bg
	}
	fs = m.G25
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
	fv = m.G22
	if be == fv {
		fw = m.G22
		fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
		fy = m.T0[fx].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aH = fy
		goto X
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[174])))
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
	fD = m.G25
	if bf != fD {
		goto bh
	}
	fE = m.G25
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
	fH = m.G22
	if bf == fH {
		fI = m.G22
		fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
		fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aI = fK
		goto ad
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[174])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[175])))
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
	Fn8996(m, dG+36241, dD, dG+2734)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[162])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[162])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[163])))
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
	gj = m.G25
	if gi != gj {
		goto bv
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gk = m.G25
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[164])))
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
	gq = m.G42
	dl = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, g, j)
	a = m.M
	if gq != dl {
		bi = dl
		goto al
	}
	gr = m.G42
	dm = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < dm {
		goto o
	}
	gs = m.G42
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = dn
	if dn != 0 {
		goto o
	}
	gt = m.G42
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
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, gy+102789, b)
	a = m.M
	goto n
am:
	gp = m.G25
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
	dw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[159])))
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
func Fn9226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, d3, c, a5, d4, aB, d5, T, a6, a7, d6, d7, d8, a8, r, d9 int32
	var a9, ea, ba, eb, ec, l, bb, bc, bd, be, bf, ed, ee, b, bg, aC int32
	var bh, bi, bj, aD, bk, bl, ef, eg, eh, ei, bm, bn, ej, aE, bo, bp int32
	var ek, bq, el, aF, em, U, br, bs, en, eo, ep, bt, eq, aG, er, V int32
	var bu, bv, es, et, eu, bw, n, ev, ew, ex, ey, bx, by, bz, bA, bB int32
	var ez, bC, eA, aH, eB, W, bD, bE, eC, eD, eE, bF, eF, aI, eG, X int32
	var bG, bH, eH, eI, eJ, bI, I, P, eK, eL, bJ, bK, bL, bM, eM, aJ int32
	var eN, Y, bN, bO, eO, eP, eQ, bP, eR, aK, bQ, eS, eT, f, aL, eU int32
	var bR, bS, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, ao, e6, aM int32
	var ap, bT, i, bU, e7, aN, e8, Z, bV, bW, e9, fa, fb, bX, s, fc int32
	var bY, fd, bZ, fe, ff, g, b0, b1, b2, aO, fg, b3, b4, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, aq, fs, ar, aP, b5, p, ft, fu int32
	var b6, fv, fw, aQ, b7, b8, b9, ca, as, cb, cc, cd, ce, aa, cf, fx int32
	var aR, fy, ab, cg, ch, fz, fA, fB, ci, t, fC, cj, fD, ck, fE, fF int32
	var J, cl, cm, fG, fH, cn, co, cp, cq, fI, aS, fJ, ac, cr, cs, fK int32
	var fL, fM, ct, u, fN, cu, fO, cv, fP, fQ, v, cw, cx, fR, cy, fS int32
	var cz, fT, fU, h, cA, cB, cC, aT, fV, cD, cE, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, at, f7, au, aU, cF, D, f8, f9, Q, cG int32
	var cH, cI, cJ, cK, aV, cL, cM, cN, ga, aW, gb, ad, cO, cP, gc, gd int32
	var ge, cQ, w, gf, cR, gg, cS, gh, gi, j, cT, cU, cV, cW, cX, gj int32
	var aX, gk, ae, cY, cZ, gl, gm, gn, c0, x, gp, gq, aY, aZ, c1, c2 int32
	var c3, c4, af, c5, c6, R, gr, gs, ag, c7, c8, c9, da, gt, db, gu int32
	var gv, dc, dd, de, df, dg, dh, di, a0, dj, y, gw, dk, gx, dl, gy int32
	var gz, k, dm, dn, do, dp, gA, a1, gB, ah, dq, dr, gC, gD, gE, ds int32
	var S, dt, gF, gG, du, dv, dw, dx, dy, dz, dA, z, gH, dB, gI, dC int32
	var gJ, gK, o, dD, dE, dF, dG, dH, gL, gM, dI, dJ, a2, dK, dL, dM int32
	var dN, dO, dP, A, q, B, C, dQ, dR, a3, E, F, G, H, dS, dT int32
	var ai, aj, ak, av, aw, ax, ay, dU, dV, al, am, an, K, L, N, dW int32
	var dX, d, e, dY, O, az, aA, dZ, d0, d1, d2 int32
	a4 = 0
	d3 = m.G0
	c = d3 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a4
	a5 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[176])))
	aB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[177])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aB, d5)
	a = m.M
	if T == a4 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a6 {
		r = T
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a6 + 1
	r = T
u:
	d9 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[178])))
	ea = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if ba == 0 {
		goto ay
	}
	eb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, r, a9)
	a = m.M
	l = eb
az:
	if l != 0 {
		goto aA
	}
	bb = 0
	av = bb
	aw = r
	ax = 319
	ay = bb
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dU {
		al = av
		am = ax
		an = ay
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dV
	if dV != 0 {
		al = av
		am = ax
		an = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	al = av
	am = ax
	an = ay
f:
	if an == 0 {
		d = al
		e = am
		goto a
	}
	K = al
	L = am
	N = an
d:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		d = K
		e = L
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		d = K
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = K
	e = L
a:
	dY = m.G1
	Fn9135(m, dY+56902, e, dY+2760)
	a = m.M
	O = d
	az = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dZ {
		goto h
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d0
	if d0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	if O == 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	m.G0 = c + 32
	return az
v:
	d = 0
	e = 319
	goto a
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aC
	}
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, a7, d7)
	a = m.M
	if d8 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a8 = Fn9137(m, aB)
	a = m.M
	if a8 == 0 {
		goto v
	}
	r = a8
	goto u
ay:
	ec = m.Env.PyObject_GetAttr(m, r, a9)
	a = m.M
	l = ec
	goto az
aA:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto w
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
aD:
	bf = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	b = m.Env.PyObject_VectorcallMethod(m, ee, c, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto j
	}
	aC = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		bi = aC
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh
aE:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if b == 0 {
		d = 0
		e = 319
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		bl = aD
		goto aF
	}
	bk = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = bk
aF:
	ef = m.G23
	if b == ef {
		goto x
	}
	eg = m.G24
	if b == eg {
		goto x
	}
	eh = m.G5
	if b != eh {
		goto aG
	}
x:
	ei = m.G23
	aE = bl
	bo = base.B2i32(b != ei)
aH:
	if 1073741823 < aE {
		goto y
	}
	bp = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ek = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[176])))
	if bo != 0 {
		goto aI
	}
	el = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[177])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, bq, aF, em)
	a = m.M
	if U == 0 {
		goto aJ
	}
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		z = U
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = br + 1
	z = U
z:
	gH = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[181])))
	gI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dC == 0 {
		goto aK
	}
	gJ = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, z, dB)
	a = m.M
	o = gJ
aL:
	if o != 0 {
		goto aM
	}
	dD = 0
	E = dD
	F = 320
	G = dD
	H = z
c:
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		ai = E
		aj = F
		ak = G
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		ai = E
		aj = F
		ak = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ai = E
	aj = F
	ak = G
k:
	if ai == 0 {
		al = b
		am = aj
		an = ak
		goto f
	}
	av = b
	aw = ai
	ax = aj
	ay = ak
	goto aB
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto A
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	a3 = 0
	if C == a3 {
		ai = A
		aj = B
		ak = a3
		goto k
	}
	E = A
	F = B
	G = a3
	H = C
	goto c
B:
	A = 0
	q = dN
	B = dO
	C = dP
	goto b
aG:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if !(bm <= bn) {
		dN = b
		dO = 319
		dP = bm
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = ej
	bo = base.B2i32(bn == 0)
	goto aH
aI:
	eq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[182])))
	er = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, bq, aG, er)
	a = m.M
	if V == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		n = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bu + 1
	n = V
C:
	ev = m.G23
	if n == ev {
		goto D
	}
	ew = m.G24
	if n == ew {
		goto D
	}
	ex = m.G5
	if n != ex {
		goto aO
	}
D:
	ey = m.G23
	bz = base.B2i32(n == ey)
aP:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	ez = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[176])))
	if bz == 0 {
		goto aQ
	}
	eA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[177])))
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, bC, aH, eB)
	a = m.M
	if W == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		y = W
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bD + 1
	y = W
F:
	gw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[181])))
	gx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dl == 0 {
		goto aS
	}
	gy = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, y, dk)
	a = m.M
	k = gy
aT:
	if k != 0 {
		goto aU
	}
	K = b
	L = 323
	N = y
	goto d
aJ:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto G
	}
	en = m.G17
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bs, eo)
	a = m.M
	if ep != 0 {
		goto aV
	}
	d = b
	e = 320
	goto a
G:
	bt = Fn9137(m, aF)
	a = m.M
	if bt != 0 {
		z = bt
		goto z
	}
	d = b
	e = 320
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto H
	}
	es = m.G17
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bv, et)
	a = m.M
	if eu != 0 {
		goto aW
	}
	d = b
	e = 322
	goto a
H:
	bw = Fn9137(m, aG)
	a = m.M
	if bw != 0 {
		n = bw
		goto C
	}
	d = b
	e = 322
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aO:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bx <= by {
		bz = by
		goto aP
	}
	dN = n
	dO = 322
	dP = bx
	goto B
aQ:
	eF = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[183])))
	eG = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, bC, aI, eG)
	a = m.M
	if X == 0 {
		goto aX
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		I = X
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bG + 1
	I = X
I:
	P = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[184])))
	bJ = m.Env.PyObject_HasAttrWithError(m, I, eL)
	a = m.M
	if bJ != -1 {
		goto aY
	}
	A = P
	q = I
	B = 325
	C = 0
	goto b
aR:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto J
	}
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bE, eD)
	a = m.M
	if eE != 0 {
		goto aZ
	}
	d = b
	e = 323
	goto a
J:
	bF = Fn9137(m, aH)
	a = m.M
	if bF != 0 {
		y = bF
		goto F
	}
	d = b
	e = 323
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aX:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bH, eI)
	a = m.M
	if eJ != 0 {
		goto a0
	}
	d = b
	e = 325
	goto a
K:
	bI = Fn9137(m, aI)
	a = m.M
	if bI != 0 {
		I = bI
		goto I
	}
	d = b
	e = 325
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if bJ == 0 {
		goto a1
	}
	bM = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[176])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[185])))
	eN = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aJ, eN)
	a = m.M
	if Y == 0 {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		f = Y
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	f = Y
M:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eU = m.G11
	if aL != eU {
		goto a3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR <= 1073741823 {
		goto a4
	}
	i = f
l:
	bU = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[176])))
	aN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[183])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aN, e8)
	a = m.M
	if Z == 0 {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV + 1
	s = Z
N:
	fc = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[184])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bZ == 0 {
		goto a6
	}
	fe = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, s, bY)
	a = m.M
	g = fe
a7:
	b0 = 326
	if g == 0 {
		A = P
		q = s
		B = b0
		C = i
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G11
	if aO != fg {
		goto a8
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 <= 1073741823 {
		goto a9
	}
	p = g
m:
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	fv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = 7
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b8 = 25
	b9 = 31
	ca = 2
	as = Fn9129(m, c+16, 3, fv+fw+aQ, b7<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b7)>>(uint(ca)%32))&aQ|(b6<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b6)>>(uint(ca)%32))&aQ))
	a = m.M
	if as == 0 {
		A = P
		q = p
		B = b0
		C = i
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto P
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		aa = as
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		aa = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = as
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	cf = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[176])))
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[183])))
	fy = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fx, aR, fy)
	a = m.M
	if ab == 0 {
		goto ba
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		t = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg + 1
	t = ab
Q:
	fC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[187])))
	fD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ck == 0 {
		goto bb
	}
	fE = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, t, cj)
	a = m.M
	J = fE
bc:
	if J != 0 {
		goto bd
	}
	K = b
	L = 330
	N = t
	goto d
R:
	dj = 0
	E = dj
	F = 326
	G = dj
	H = i
	goto c
a1:
	eR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[188])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bQ {
		aa = aK
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bQ + 1
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[188])))
	aa = eT
	goto e
a2:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto S
	}
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bO, eP)
	a = m.M
	if eQ != 0 {
		goto be
	}
	d = b
	e = 326
	goto a
S:
	bP = Fn9137(m, aJ)
	a = m.M
	if bP != 0 {
		f = bP
		goto M
	}
	d = b
	e = 326
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
T:
	if 1073741823 < aM {
		i = ap
		goto l
	}
	bT = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		i = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = ap
	goto l
a3:
	eV = m.G25
	if aL != eV {
		goto bf
	}
	eW = m.G25
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+44))
	eY = m.T0[eX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ao = eY
U:
	if ao != 0 {
		goto bg
	}
	A = P
	q = f
	B = 326
	C = 0
	goto b
a4:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	aM = bS
	ap = f
	goto T
bf:
	eZ = m.G22
	if aL == eZ {
		e0 = m.G22
		e1 = *(*int32)(unsafe.Add(a, uint32(e0)+44))
		e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ao = e2
		goto U
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[189])))
	e5 = m.Env.PyObject_Format(m, f, e4)
	a = m.M
	ao = e5
	goto U
bg:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = e6
	ap = ao
	goto T
a5:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto bh
	}
	e9 = m.G17
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bW, fa)
	a = m.M
	if fb == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	bX = Fn9137(m, aN)
	a = m.M
	if bX == 0 {
		goto R
	}
	s = bX
	goto N
a6:
	ff = m.Env.PyObject_GetAttr(m, s, bY)
	a = m.M
	g = ff
	goto a7
V:
	if 1073741823 < aP {
		p = ar
		goto m
	}
	b5 = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		p = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = ar
	goto m
a8:
	fh = m.G25
	if aO != fh {
		goto bi
	}
	fi = m.G25
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aq = fk
W:
	if aq != 0 {
		goto bj
	}
	E = 0
	F = 326
	G = g
	H = i
	goto c
a9:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	ar = g
	aP = b4
	goto V
bi:
	fl = m.G22
	if aO == fl {
		fm = m.G22
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aq = fo
		goto W
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[189])))
	fr = m.Env.PyObject_Format(m, g, fq)
	a = m.M
	aq = fr
	goto W
bj:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = aq
	aP = fs
	goto V
ba:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto X
	}
	fz = m.G17
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, ch, fA)
	a = m.M
	if fB != 0 {
		goto bk
	}
	d = b
	e = 330
	goto a
X:
	ci = Fn9137(m, aR)
	a = m.M
	if ci != 0 {
		t = ci
		goto Q
	}
	d = b
	e = 330
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bb:
	fF = m.Env.PyObject_GetAttr(m, t, cj)
	a = m.M
	J = fF
	goto bc
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[190])))
	cn = m.Env.PyObject_HasAttrWithError(m, J, fH)
	a = m.M
	if cn == -1 {
		A = P
		q = J
		B = 330
		C = 0
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if cn == 0 {
		goto n
	}
	cq = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[176])))
	aS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[183])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fI, aS, fJ)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		u = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr + 1
	u = ac
aa:
	fN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[187])))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cv == 0 {
		goto bm
	}
	fP = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, u, cu)
	a = m.M
	v = fP
bn:
	if v == 0 {
		a0 = u
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	fR = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[190])))
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cz == 0 {
		goto bo
	}
	fT = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, v, cy)
	a = m.M
	h = fT
bp:
	cA = 331
	if h == 0 {
		K = b
		L = cA
		N = v
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto ac
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fV = m.G11
	if aT != fV {
		goto bq
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD <= 1073741823 {
		goto br
	}
	D = h
p:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[191])))
	Q = m.Env.PyUnicode_Concat(m, f9, D)
	a = m.M
	if Q == 0 {
		K = b
		L = cA
		N = D
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cI = Fn9130(m, c+28, Q)
	a = m.M
	if cI == 0 {
		a0 = Q
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cI
	cL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cM
	if cM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
n:
	cN = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[176])))
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[177])))
	gb = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, ga, aW, gb)
	a = m.M
	if ad == 0 {
		goto bs
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		w = ad
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
	w = ad
af:
	gf = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[181])))
	gg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cS == 0 {
		goto bt
	}
	gh = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, w, cR)
	a = m.M
	j = gh
bu:
	if j != 0 {
		goto bv
	}
	cT = 0
	E = cT
	F = 333
	G = cT
	H = w
	goto c
o:
	A = P
	q = a0
	B = 331
	C = 0
	goto b
bl:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ag
	}
	fK = m.G17
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cs, fL)
	a = m.M
	if fM != 0 {
		goto bw
	}
	d = b
	e = 331
	goto a
ag:
	ct = Fn9137(m, aS)
	a = m.M
	if ct != 0 {
		u = ct
		goto aa
	}
	d = b
	e = 331
	goto a
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bm:
	fQ = m.Env.PyObject_GetAttr(m, u, cu)
	a = m.M
	v = fQ
	goto bn
bo:
	fU = m.Env.PyObject_GetAttr(m, v, cy)
	a = m.M
	h = fU
	goto bp
ah:
	if 1073741823 < aU {
		D = au
		goto p
	}
	cF = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		D = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = au
	goto p
bq:
	fW = m.G25
	if aT != fW {
		goto bx
	}
	fX = m.G25
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	at = fZ
ai:
	if at == 0 {
		a0 = h
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	au = at
	aU = f7
	goto ah
br:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	au = h
	aU = cE
	goto ah
bx:
	f0 = m.G22
	if aT == f0 {
		f1 = m.G22
		f2 = *(*int32)(unsafe.Add(a, uint32(f1)+44))
		f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		at = f3
		goto ai
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[189])))
	f6 = m.Env.PyObject_Format(m, h, f5)
	a = m.M
	at = f6
	goto ai
q:
	A = j
	q = j
	B = 333
	C = 0
	goto b
r:
	d = b
	e = 333
	goto a
bs:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto by
	}
	gc = m.G17
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cP, gd)
	a = m.M
	if ge == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cQ = Fn9137(m, aW)
	a = m.M
	if cQ == 0 {
		goto r
	}
	w = cQ
	goto af
bt:
	gi = m.Env.PyObject_GetAttr(m, w, cR)
	a = m.M
	j = gi
	goto bu
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cW + 1
bz:
	cX = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[176])))
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[192])))
	gk = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gj, aX, gk)
	a = m.M
	if ae == 0 {
		goto bA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		x = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
	x = ae
ak:
	gp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gq = m.G28
	if gp == gq {
		goto bB
	}
	af = x
	c5 = -2147483647
	c6 = c + 4
	R = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gs
	ag = Fn9127(m, af, c6, c5)
	a = m.M
	if R == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	if ag == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	gt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gt
	db = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	dc = m.Env.PyObject_VectorcallMethod(m, gv, c, int32(-2147483644), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if dc != 0 {
		O = b
		az = dc
		goto g
	}
	goto r
bA:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bD
	}
	gl = m.G17
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cZ, gm)
	a = m.M
	if gn == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c0 = Fn9137(m, aX)
	a = m.M
	if c0 == 0 {
		goto q
	}
	x = c0
	goto ak
bB:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c1 + 1
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2 + 1
bF:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto ap
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	af = aY
	c5 = 2
	c6 = c
	R = aZ
	goto bC
aS:
	gz = m.Env.PyObject_GetAttr(m, y, dk)
	a = m.M
	k = gz
	goto aT
aU:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < do {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = do + 1
bG:
	dp = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[176])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[196])))
	gB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gA, a1, gB)
	a = m.M
	if ah == 0 {
		goto bH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		S = ah
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dq + 1
	S = ah
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	dt = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	du = m.Env.PyObject_VectorcallMethod(m, gG, c, int32(-2147483645), int32(0))
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if du != 0 {
		O = b
		az = du
		goto g
	}
	d = b
	e = 323
	goto a
av:
	E = k
	F = 323
	G = 0
	H = k
	goto c
bH:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bI
	}
	gC = m.G17
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dr, gD)
	a = m.M
	if gE == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	ds = Fn9137(m, a1)
	a = m.M
	if ds == 0 {
		goto av
	}
	S = ds
	goto ar
aK:
	gK = m.Env.PyObject_GetAttr(m, z, dB)
	a = m.M
	o = gK
	goto aL
aM:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	dH = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	dI = m.Env.PyObject_VectorcallMethod(m, gM, c, int32(-2147483645), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto t
	}
	a2 = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		dL = a2
		goto bK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK
bK:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if dI != 0 {
		O = b
		az = dI
		goto g
	}
	d = b
	e = 320
	goto a
}
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fW = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 33825
	d9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	bo = B + 4913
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
	bq = B + 21592
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, B+102398, b)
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
	Fn9284(m, bv+33795, 509, bv+2460)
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
	Fn9284(m, dP+33795, e, dP+2460)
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
	bm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[199])))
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
	d1 = Fn9409(m, l3, l1+l2<<2, b+64, b+88, l2, ax, d0+33825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 33825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 102944
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, W+102398, b+32)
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
	bo = B + 5666
	goto at
au:
	bp = 1
	goto av
aw:
	bq = B + 102944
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
	ee = m.G23
	if g == ee {
		goto O
	}
	ef = m.G24
	if g == ef {
		goto O
	}
	eg = m.G5
	if g != eg {
		goto aO
	}
O:
	eh = m.G23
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
	bA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[199])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bB == 0 {
		goto aQ
	}
	ek = m.G23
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
	em = m.G23
	en = m.Env.PyObject_SetAttr(m, c, bA, em)
	a = m.M
	bC = en
	goto aR
aS:
	eo = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[200])))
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
	Fn9285(m, E, b+100, b+104, b+108)
	a = m.M
	fl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[201])))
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
	fp = m.G23
	if l == fp {
		goto R
	}
	fq = m.G24
	if l == fq {
		goto R
	}
	fr = m.G5
	if l != fr {
		goto a1
	}
R:
	fs = m.G23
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
	ft = m.G23
	if f == ft {
		goto T
	}
	fu = m.G24
	if f == fu {
		goto T
	}
	fv = m.G5
	if f != fv {
		goto a3
	}
T:
	fw = m.G23
	c4 = base.B2i32(f == fw)
a4:
	if c4 == 0 {
		goto a5
	}
	fx = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[202])))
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
	fB = m.G23
	if n == fB {
		goto U
	}
	fC = m.G24
	if n == fC {
		goto U
	}
	fD = m.G5
	if n != fD {
		goto a8
	}
U:
	fE = m.G23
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
	df = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[203])))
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
	fN = m.G28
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
	am = Fn9278(m, Q, dl, dm)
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
	Fn9259(m, dt)
	a = m.M
	fO = m.G63
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn9283(m, H, fP)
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
	Fn9286(m, H, ak, aj, al)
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
	es = m.G23
	if h == es {
		goto Z
	}
	et = m.G24
	if h == et {
		goto Z
	}
	eu = m.G5
	if h != eu {
		goto bm
	}
Z:
	ev = m.G23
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
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[200])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if bL == 0 {
		goto bo
	}
	ey = m.G23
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
	bX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[201])))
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
	eM = m.G23
	if j == eM {
		goto ab
	}
	eN = m.G24
	if j == eN {
		goto ab
	}
	eO = m.G5
	if j != eO {
		goto bt
	}
ab:
	eP = m.G23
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
	eQ = m.G23
	if f == eQ {
		goto ad
	}
	eR = m.G24
	if f == eR {
		goto ad
	}
	eS = m.G5
	if f != eS {
		goto bv
	}
ad:
	eT = m.G23
	b4 = base.B2i32(f == eT)
bw:
	if b4 == 0 {
		goto bx
	}
	eU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[202])))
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
	eY = m.G23
	if k == eY {
		goto ae
	}
	eZ = m.G24
	if k == eZ {
		goto ae
	}
	e0 = m.G5
	if k != e0 {
		goto bA
	}
ae:
	e1 = m.G23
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
	cf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[203])))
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
	fa = m.G28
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
	ag = Fn9278(m, N, cl, cm)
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
	eA = m.G23
	eB = m.Env.PyObject_SetAttr(m, c, bK, eA)
	a = m.M
	bM = eB
	goto bp
bq:
	eC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[204])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[205])))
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
	Fn9286(m, t, w, v, x)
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
	Fn9286(m, t, w, v, x)
	a = m.M
	e = 521
	goto a
bS:
	fc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if cD&67108864 == 0 {
		goto bW
	}
	fd = Fn9302(m, q, o)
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
	fi = m.G20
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
	Fn9286(m, E, G, aZ, F)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9259(m, fT)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	fU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9259(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	fV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9259(m, fV)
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
	Fn9286(m, H, ak, aj, al)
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
	Fn9259(m, ak)
	a = m.M
	Fn9259(m, aj)
	a = m.M
	Fn9259(m, al)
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
func Fn9958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fk = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[206])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 102944
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, Z+102398, b)
	a = m.M
c:
	a4 = m.G1
	Fn9710(m, a4+78162, 1530, a4+2355)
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
	Fn9710(m, dB+78162, q, dB+2355)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[209])))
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
	dY = m.G28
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
	dZ = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	bf = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	k = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[211])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[212])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[213])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[207])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[214])))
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
	ed = m.G28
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
	u = Fn9722(m, L, bM, bN)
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
	bW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[215])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[207])))
	aB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[216])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[215])))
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
	es = m.G28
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
	v = Fn9722(m, O, cc, cd)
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
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[217])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[207])))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[218])))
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
	eC = m.G23
	if i == eC {
		goto G
	}
	eD = m.G24
	if i == eD {
		goto G
	}
	eE = m.G5
	if i != eE {
		goto aI
	}
G:
	eF = m.G23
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[219])))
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
	dQ = m.G17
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
	dL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[207])))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[208])))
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
	dH = Fn9802(m, l3, l1+l2<<2, b+64, ap, b+60, l2, an, dG+78734, ap)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 102944
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, X+102398, b+32)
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
	ar = Fn9729(m, aq)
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
	Fn9694(m, aO)
	a = m.M
	Fn9694(m, aP)
	a = m.M
	Fn9694(m, aQ)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9712(m, ah, fh, fi, fj)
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
	d9 = m.G17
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
	az = Fn9729(m, ay)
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
	ek = m.G17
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
	aC = Fn9729(m, aB)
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
	ez = m.G17
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, cs, eA)
	a = m.M
	if eB != 0 {
		goto a4
	}
	q = 1535
	goto b
P:
	aG = Fn9729(m, aF)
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
	eI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[207])))
	aI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[220])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[221])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[222])))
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
	eT = m.G28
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
	T = Fn9722(m, S, cV, cW)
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
	Fn9708(m, ah, b+96, b+92, b+88)
	a = m.M
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[223])))
	E = Fn9714(m, eV)
	a = m.M
	if E == 0 {
		aM = aL
		goto U
	}
	eW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[215])))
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
	Fn9694(m, E)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Fn9694(m, aM)
	a = m.M
	c9 = m.G1
	Fn9710(m, c9+78162, 1538, c9+2355)
	a = m.M
	Fn9711(m, ah, b+104, b+108, b+100)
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
	j = Fn9723(m, f, U, 0)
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
	e1 = m.G23
	if j == e1 {
		goto X
	}
	e2 = m.G24
	if j == e2 {
		goto X
	}
	e3 = m.G5
	if j != e3 {
		goto bj
	}
X:
	e4 = m.G23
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
	Fn9800(m, fb, aO, aP, aQ)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
s:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9712(m, ah, fc, fd, fe)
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
	eK = m.G17
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cF, eL)
	a = m.M
	if eM != 0 {
		goto bl
	}
	q = 1537
	goto b
Z:
	aJ = Fn9729(m, aI)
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
	Fn9694(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9694(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9694(m, e7)
	a = m.M
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[224])))
	V = Fn9723(m, f, e9, ai)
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
