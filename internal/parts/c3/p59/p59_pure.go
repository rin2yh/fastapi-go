//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p58"
	"unsafe"
)

func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eC, b, eD, a7, a8, bI, a9, eE, eF, D, ax, eG, eH, eI, ay int32
	var bJ, g, j, bK, eJ, eK, E, ba, az, eL, eM, eN, bL, bM, eO, eP int32
	var c, aA, ab, bN, bO, aB, eQ, bb, F, eR, bP, bc, bQ, bd, bR, eS int32
	var L, n, o, bS, bT, eT, eU, p, bU, bV, bW, eV, bX, eW, bY, eX int32
	var eY, q, bZ, b0, eZ, b1, e0, b2, e1, e2, b3, be, e3, e4, e5, e6 int32
	var b4, bf, bg, e, b5, b6, b7, e7, e8, b8, b9, aC, ca, e9, cb, aD int32
	var cc, cd, ac, fa, fb, fc, fd, ce, cf, fe, ff, fg, ad, cg, ae, ch int32
	var bh, bi, ci, cj, h, ck, cl, fh, bj, N, af, fi, fj, cm, cn, d int32
	var f, co, cp, cq, cr, cs, ct, cu, cv, fk, fl, O, P, cw, cx, bk int32
	var bl, cy, cz, aE, G, v, aF, cA, k, cB, cC, cD, cE, ag, fm, bm int32
	var H, fn, cF, bn, cG, bo, cH, fo, Q, bp, R, fp, fq, fr, cI, fs int32
	var ft, S, bq, fu, fv, fw, cJ, aG, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var T, cS, br, fx, cT, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var aH, l, bs, fJ, cU, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var aI, r, bt, fV, fW, fX, cV, fY, fZ, cW, cX, cY, cZ, c0, ah, c1 int32
	var c2, c3, c4, bu, f0, f1, ai, c5, c6, c7, aj, c8, c9, ak, bv, bw int32
	var aJ, U, da, db, f2, f3, f4, f5, f6, f7, V, dc, dd, de, df, dg int32
	var f8, dh, di, f9, ga, gb, I, bx, dj, dk, i, dl, aK, dm, dn, w int32
	var do, aL, dp, dq, dr, ds, dt, du, gc, aM, J, x, gd, dv, ge, gf int32
	var gg, gh, gi, by, dw, bz, dx, gj, dy, bA, dz, gk, gl, bB, dA, W int32
	var dB, bC, gm, dC, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aN int32
	var dD, s, dE, gz, gA, gB, dF, al, dG, dH, bD, gC, gD, am, dI, dJ int32
	var an, dK, dL, t, ao, K, dM, dN, dO, u, gE, gF, dP, dQ, dR, bE int32
	var dS, ap, dT, bF, dU, X, Y, bG, dV, dW, dX, aO, dY, dZ, d0, d1 int32
	var d2, d3, Z, aP, aQ, gG, gH, aR, d4, d5, d6, d7, d8, d9, aa, aq int32
	var ea, aS, eb, ec, ed, ee, ef, eg, eh, ei, aT, aU, aV, aW, aX, ej int32
	var aY, aZ, a0, a1, a2, a3, ek, el, ar, as, at, au, av, a4, em, en int32
	var a5, eo, ep, eq, y, z, A, B, C, er, es, et, eu, ev, ew, ex int32
	var ey, a6, ez, eA, eB, aw int32
	var gI int64
	_, _, _, _, _, _ = eI, eN, fd, fg, gb, gH
	bH = 0
	eC = m.G0
	b = eC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	eD = m.G1
	gI = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gI
	if l3 == bH {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto b
	}
	if a7 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az + 39320
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az + 89434
	eL = m.G13
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, az+88888, b+48)
	a = m.M
b:
	eB = m.G1
	Fn956(m, eB+39302, 122, eB+1451)
	a = m.M
	aw = 0
g:
	m.G0 = b + 176
	return aw
c:
	if z == 0 {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		aw = y
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		aw = y
		goto g
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eA
	if eA != 0 {
		aw = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aw = y
	goto g
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a4 == 0 {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < em {
		goto p
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = en
	if en != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a5 == 0 {
		goto q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		goto q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep
	if ep != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	eq = m.G1
	Fn956(m, eq+39302, au, eq+1451)
	a = m.M
	y = 0
	z = ar
	A = as
	B = at
	C = av
	goto c
T:
	ek = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ek {
		ar = aZ
		as = a0
		at = a1
		au = a2
		av = a3
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = el
	if el != 0 {
		ar = aZ
		as = a0
		at = a1
		au = a2
		av = a3
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	ar = aZ
	as = a0
	at = a1
	au = a2
	av = a3
	goto d
r:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ej == 0 {
		ar = aT
		as = aU
		at = aV
		au = aW
		av = aX
		goto d
	}
	aY = ej
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	a3 = aX
	goto T
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	c = Fn945(m, E, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c != 0 {
		goto aA
	}
	aA = 0
	aY = E
	aZ = aA
	a0 = aA
	a1 = aA
	a2 = 127
	a3 = aA
	goto T
aB:
	if D == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
s:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	bK = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[2])))
	E = Fn944(m, eK, b+112, 1)
	a = m.M
	if E != 0 {
		goto az
	}
	ba = 0
	aT = ba
	aU = j
	aV = ba
	aW = 127
	aX = ba
	goto r
R:
	if l2 != 1 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	g = ay
	goto s
S:
	a9 = 0
	eE = m.G1
	eF = Fn1094(m, l3, l1+l2<<2, b+112, a9, b+100, l2, a7, eE+39320, a9)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF < a9 {
		goto aB
	}
	if l2 != 0 {
		g = D
		goto s
	}
	if D != 0 {
		g = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 39320
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 89434
	eG = m.G13
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ax+88888, b+80)
	a = m.M
	goto b
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	goto S
aA:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
	if ab == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bb = eQ
aE:
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	if F == 0 {
		goto aF
	}
	eR = m.G5
	if F != eR {
		goto aG
	}
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bP != 0 {
		bb = bP
		goto aE
	}
	bc = 0
	L = bc
	n = bc
	o = bc
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bS + 1
aI:
	bT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	p = m.Env.PyObject_VectorcallMethod(m, eU, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if p != 0 {
		goto aJ
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	w = bW
h:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aL == do {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dq
	if dq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dr
	if w == dr {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto v
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	gc = m.G38
	aM = 130
	if du == 0 {
		aq = aM
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(du)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gc)))
	if J == x {
		goto w
	}
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if dv&67108864 == 0 {
		goto aK
	}
	ge = Fn1102(m, J, x)
	a = m.M
	bB = ge
W:
	if bB == 0 {
		aq = aM
		goto i
	}
w:
	dA = m.G1
	Fn956(m, dA+39302, 130, dA+1451)
	a = m.M
	Fn1097(m, aB, b+172, b+164, b+168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = m.G10
	if bC != gm {
		goto aM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dC + 1
	s = g
X:
	dE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	gB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	al = Fn1098(m, b+112, 3, gB+34, dF<<25>>31+int32(uint32(dF)>>2)&7)
	a = m.M
	if al != 0 {
		goto aN
	}
	t = s
e:
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if t == K {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	u = *(*int32)(unsafe.Add(a, uint32(dO)))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gE
	if u == 0 {
		goto aO
	}
	gF = m.G5
	if u != gF {
		goto aP
	}
aO:
	dP = 0
	if u == dP {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	dU = 0
	X = dU
	Y = dU
	bG = dP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Fn1097(m, ao, b+160, b+156, b+152)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	if aO == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	if Y == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if X == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ == 0 {
		goto Z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if gG == Z {
		goto Z
	}
	gH = m.Env.PyException_SetTraceback(m, aQ, Z)
	a = m.M
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = aQ
	if aR == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	if aP == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	aq = 132
i:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = L
	if aS == 0 {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	ef = 0
	if o == ef {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	ei = 0
	aT = c
	aU = ef
	aV = ei
	aW = aq
	aX = ei
	goto r
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ + 1
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aS:
	eS = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	L = F
	n = bd
	o = eS
	goto aH
aJ:
	eV = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[7])))
	eW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bY == 0 {
		goto aT
	}
	eX = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, p, bX)
	a = m.M
	q = eX
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	if q == 0 {
		I = p
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	eZ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[8])))
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e0)+64))
	if b2 == 0 {
		goto aV
	}
	e1 = m.G1
	e2 = m.Env.Py_EnterRecursiveCall(m, e1+9520)
	a = m.M
	if e2 != 0 {
		goto I
	}
	b3 = 0
	be = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, q, b1, b3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be == b3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	e = be
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G21
	if b7 == e7 {
		goto aY
	}
	e8 = m.G20
	if b7 != e8 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != 2 {
		ac = b8
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ca {
		cb = b9
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = e9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cc + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	bh = aD
	bi = aC
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = bh
	f = bi
J:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	if n == co {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a2:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G28
	if fk != fl {
		aE = -2147483647
		G = c
		v = 0
		aF = b + 116
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cx + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	bk = 2
	bl = b + 112
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		aE = bk
		G = P
		v = O
		aF = bl
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		aE = bk
		G = P
		v = O
		aF = bl
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bk
	G = P
	v = O
	aF = bl
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	cA = 0
	k = Fn949(m, G, aF, aE, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if v == cA {
		goto O
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if k != 0 {
		goto a5
	}
	ar = c
	as = 0
	at = d
	au = 134
	av = f
	goto d
aT:
	eY = m.Env.PyObject_GetAttr(m, p, bX)
	a = m.M
	q = eY
	goto aU
a:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dl
	aK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aK == dl {
		w = i
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		w = i
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dn
	if dn != 0 {
		w = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	w = i
	goto h
f:
	bx = 0
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		i = bx
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		i = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	i = bx
	goto a
aV:
	bf = 0
	bg = m.Env.PyObject_Call(m, q, b1, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bg
	if bg == bf {
		i = bf
		goto a
	}
	e = bg
	goto aX
I:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	i = b4
	goto a
aW:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		goto I
	}
	e4 = m.G1
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+36487)
	a = m.M
	goto I
ag:
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	dg = 0
	f8 = Fn1101(m)
	a = m.M
	if f8 != 0 {
		i = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dd
	dh = m.G1
	if N != 0 {
		goto a6
	}
	di = 18628
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh + di
	f9 = m.G38
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dh+37992, b+32)
	a = m.M
	i = dg
	goto a
aZ:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h == 0 {
		I = e
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	N = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto a8
	}
	dd = 0
	goto ag
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg + 1
ba:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		bh = ae
		bi = ad
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
	bh = ae
	bi = ad
	goto ad
ac:
	if ac < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fa = m.G1
	fb = m.G38
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, fa+88972, b)
	a = m.M
	I = e
	goto f
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cd == 2 {
		goto a9
	}
	ac = cd
	goto ac
bb:
	if ac < 0 {
		I = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ce = m.G1
	if ac == 1 {
		goto bc
	}
	cf = 18628
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	fe = m.G38
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, ce+37992, b+16)
	a = m.M
	I = e
	goto f
bc:
	cf = 89434
	goto bd
a8:
	af = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	if af == 0 {
		dd = 1
		goto ag
	}
	fi = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fj = Fn1095(m, fi)
	a = m.M
	if fj < 0 {
		i = h
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		d = af
		f = N
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		d = af
		f = N
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = af
	f = N
	goto J
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bm = fm
be:
	H = *(*int32)(unsafe.Add(a, uint32(bm)))
	if H == 0 {
		goto bf
	}
	fn = m.G5
	if H != fn {
		goto bg
	}
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cF != 0 {
		bm = cF
		goto be
	}
	bn = 0
	Q = bn
	bp = bn
	R = bn
bh:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+87)))
	if fq&16 == 0 {
		goto aj
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cI == 0 {
		goto aj
	}
	fs = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	S = fs
bi:
	if S != 0 {
		goto bj
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	fu = m.G4
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn1096(m, ag, fv)
	a = m.M
	if fw != 0 {
		goto bk
	}
	dc = 136
bl:
	Fn1100(m, ag, Q, bp, R)
	a = m.M
	aT = c
	aU = k
	aV = d
	aW = dc
	aX = f
	goto r
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cG + 1
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cH + 1
bn:
	fo = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	Q = bo
	bp = H
	R = fo
	goto bh
aj:
	ft = m.Env.PyObject_GetAttr(m, k, d)
	a = m.M
	S = ft
	goto bi
bk:
	cR = m.G1
	Fn956(m, cR+39302, 136, cR+1451)
	a = m.M
	Fn1097(m, ag, b+168, b+172, b+164)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cS + 1
bo:
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fx = m.G10
	if br != fx {
		goto bp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		l = f
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cT + 1
	l = f
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = m.G10
	if bs != fJ {
		goto bq
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		r = d
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
	r = d
al:
	bt = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	cV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	fY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cX = 25
	cY = 31
	cZ = 2
	c0 = 7
	ah = Fn1098(m, b+112, 5, fY+fZ+40, cW<<(uint(cX)%32)>>(uint(cY)%32)+int32(uint32(cW)>>(uint(cZ)%32))&c0|(cV<<(uint(cX)%32)>>(uint(cY)%32)+int32(uint32(cV)>>(uint(cZ)%32))&c0))
	a = m.M
	if ah == 0 {
		bv = l
		bw = r
		goto am
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto an
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	f0 = m.G3
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ai = Fn949(m, f1, b+108, -2147483647, bu)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	c7 = 0
	if ai == c7 {
		bv = bu
		bw = c7
		goto am
	}
	aj = 0
	Fn992(m, ai, aj, aj, T)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		ak = aj
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		ak = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ak = aj
j:
	bv = ak
	bw = 0
am:
	aJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	Fn926(m, bv)
	a = m.M
	Fn926(m, bw)
	a = m.M
	Fn1099(m, aJ, b+152, b+156, b+160)
	a = m.M
	Fn1097(m, aJ, b+140, b+144, b+148)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn1100(m, aJ, f2, f3, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn982(m, aJ, f5, f6, f7)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	dc = 138
	goto bl
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	if aG == cK {
		goto P
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cL {
		goto P
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if R == 0 {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = S
	z = c
	A = k
	B = d
	C = f
	goto c
bp:
	fy = m.G26
	if br != fy {
		goto br
	}
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aH = fB
ar:
	if aH != 0 {
		l = aH
		goto ak
	}
	ak = 0
	goto j
br:
	fC = m.G27
	if br == fC {
		fD = m.G27
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+44))
		fF = m.T0[fE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aH = fF
		goto ar
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[12])))
	fI = m.Env.PyObject_Format(m, f, fH)
	a = m.M
	aH = fI
	goto ar
bq:
	fK = m.G26
	if bs != fK {
		goto bs
	}
	fL = m.G26
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aI = fN
as:
	if aI == 0 {
		ak = l
		goto j
	}
	r = aI
	goto al
bs:
	fO = m.G27
	if bs == fO {
		fP = m.G27
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aI = fR
		goto as
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[12])))
	fU = m.Env.PyObject_Format(m, d, fT)
	a = m.M
	aI = fU
	goto as
a6:
	di = 89434
	goto a7
aK:
	gf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto k
	}
	if -1 < dv {
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if gh&1073741824 == 0 {
		goto k
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gi&64 == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if by == 0 {
		goto bt
	}
	dw = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dw < 1 {
		aq = aM
		goto i
	}
	bz = by + 16
	dx = dw
bu:
	gj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gj == x {
		goto w
	}
	dy = dx + -1
	if dy == 0 {
		aq = aM
		goto i
	}
	bz = bz + 4
	dx = dy
	goto bu
k:
	gl = m.Env.PyErr_GivenExceptionMatches(m, J, x)
	a = m.M
	bB = gl
	goto W
bt:
	bA = J
bv:
	if bA == 0 {
		goto bw
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dz != x {
		bA = dz
		goto bv
	}
	goto w
bw:
	gk = m.G18
	bB = base.B2i32(x == gk)
	goto W
aM:
	gn = m.G26
	if bC != gn {
		goto bx
	}
	gp = m.G26
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aN = gr
at:
	dD = 0
	if aN == dD {
		t = dD
		goto e
	}
	s = aN
	goto X
bx:
	gs = m.G27
	if bC == gs {
		gt = m.G27
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aN = gv
		goto at
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[12])))
	gy = m.Env.PyObject_Format(m, g, gx)
	a = m.M
	aN = gy
	goto at
aN:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	gC = m.G3
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	am = Fn949(m, gD, b+108, -2147483647, bD)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	if am == 0 {
		t = bD
		goto e
	}
	an = 0
	Fn992(m, am, an, an, W)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		t = an
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		t = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	t = an
	goto e
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
by:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ap != 0 {
		goto bz
	}
	bF = 0
aw:
	X = bF
	Y = bE
	bG = u
	goto aQ
bz:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		bF = ap
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dT + 1
	bF = ap
	goto aw
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fO, b, bZ, fP, aS, b0, bd, b1, be, b2, fQ, fR, bf, b3, bg, b4 int32
	var aT, fS, fT, fU, fV, fW, b5, bh, bi, b6, fX, b7, b8, bj, Z, aa int32
	var fY, fZ, f0, f1, b9, q, v, ca, f2, cb, f3, cc, f4, f5, V, aU int32
	var cd, ce, cf, f6, cg, f7, ch, f8, f9, W, ci, ga, ab, cj, ck, cl int32
	var bk, cm, cn, co, cp, c, bl, aV, cq, cr, bm, gb, cs, aj, ct, ak int32
	var cu, cv, gc, d, cw, cx, gd, ge, gf, gg, gh, cy, cz, cA, cB, cC int32
	var cD, cE, w, gi, bn, X, gj, cF, bo, cG, bp, cH, gk, ac, y, z int32
	var cI, gl, bq, gm, al, cJ, cK, gn, gp, gq, cL, x, gr, cM, gs, cN int32
	var gt, gu, A, aW, cO, gv, gw, br, bs, cP, cQ, cR, cS, ad, am, cT int32
	var cU, gx, cV, cW, cX, cY, an, cZ, c0, c1, c2, c3, c4, c5, gy, c6 int32
	var gz, c7, gA, c8, B, c9, da, ae, db, ao, dc, r, f, dd, gB, bt int32
	var gC, ap, de, df, gD, gE, gF, dg, C, gG, dh, gH, di, gI, gJ, i int32
	var dj, dk, gK, gL, gM, gN, dl, gO, dm, bu, dn, do, bv, dp, gP, dq int32
	var bw, dr, gQ, aq, ds, bx, by, dt, gR, du, bz, af, gS, gT, gU, aX int32
	var bA, dv, bB, dw, gV, dx, bC, dy, gW, dz, ar, bD, gX, aY, dA, dB int32
	var gY, gZ, aZ, dC, dD, dE, dF, dG, dH, dI, dJ, dK, s, dL, dM, g0 int32
	var dN, t, dO, R, dP, dQ, dR, dS, a0, dT, dU, dV, dW, D, S, dX int32
	var dY, dZ, g1, bE, g2, as, d0, d1, g3, g4, g5, d2, E, g6, g7, bF int32
	var bG, d3, d4, d5, d6, at, ag, d7, d8, g8, g9, au, d9, ea, eb, ec int32
	var a1, av, ed, ee, ha, u, ef, eg, eh, hb, hc, ei, aw, ej, bH, ek int32
	var el, em, en, eo, g, ep, a2, hd, he, eq, hf, hg, e, er, hh, hi int32
	var ah, hj, ax, bI, es, bJ, et, eu, ev, ew, ay, ex, bK, bL, bM, hk int32
	var hl, bN, ey, hm, ez, hn, ho, az, eA, a3, eB, ai, eC, bO, hp, eD int32
	var bP, eE, aA, hq, T, eF, eG, eH, eI, hr, eJ, hs, eK, ht, hu, U int32
	var bQ, bR, eL, eM, eN, hv, hw, hx, hy, hz, eO, hA, hB, hC, eP, eQ int32
	var eR, eS, hD, eT, hE, eU, hF, hG, F, hH, eV, eW, eX, eY, hI, hJ int32
	var hK, hL, eZ, hM, e0, hN, hO, hP, e1, e2, e3, e4, e5, e6, e7, hQ int32
	var hR, hS, hT, hU, e8, G, H, I, J, e9, a4, fa, fb, fc, fd, fe int32
	var ff, a5, fg, fh, a6, aB, aC, aD, aE, aF, aG, aH, bS, bT, aI, bU int32
	var bV, bW, bX, bY, fi, fj, aJ, fk, fl, fm, fn, fo, fp, fq, fr, j int32
	var h, k, l, n, o, p, a7, fs, ft, fu, fv, K, L, N, O, P int32
	var Q, fw, aK, aL, Y, aM, aN, aO, fx, fy, fz, fA, fB, fC, fD, fE int32
	var a8, fF, fG, a9, fH, fI, aP, ba, hV, hW, hX, bb, fJ, fK, bc, fL int32
	var fM, fN, aQ, aR int32
	var hY int64
	_, _, _, _, _, _, _ = fU, gh, gZ, hz, hM, hU, hX
	fO = m.G0
	b = fO - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bZ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fP
	hY = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hY
	if l3 == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto j
	}
	if aS == 0 {
		goto Q
	}
	b0 = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT + 18628
	fS = m.G13
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, aT+88888, b+64)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bc == 0 {
		goto r
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		goto r
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	fN = m.G1
	Fn2054(m, fN+43151, 54, fN+1208)
	a = m.M
	aQ = 0
	aR = b
l:
	m.G0 = aR + 160
	return aQ
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb == 0 {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fJ {
		goto k
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fK
	if fK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba + 18628
	hV = m.G13
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, ba+88888, b+96)
	a = m.M
	goto j
aH:
	aP = Z + 2
	goto e
aI:
	aP = Z + 3
	goto e
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + 1
aJ:
	f2 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[15])))
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cc == 0 {
		goto aK
	}
	f4 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, q, cb)
	a = m.M
	V = f4
aL:
	if V != 0 {
		goto aM
	}
	aU = 0
	j = aU
	h = b
	k = v
	l = aU
	n = aU
	o = 64
	p = aU
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if a7 == 0 {
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		goto s
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	if p == 0 {
		K = j
		L = h
		N = k
		O = l
		P = n
		Q = o
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		K = j
		L = h
		N = k
		O = l
		P = n
		Q = o
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		K = j
		L = h
		N = k
		O = l
		P = n
		Q = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	K = j
	L = h
	N = k
	O = l
	P = n
	Q = o
b:
	fw = m.G1
	Fn2054(m, fw+43151, Q, fw+1208)
	a = m.M
	aK = K
	aL = 0
	Y = L
	aM = N
	aN = O
	aO = P
aN:
	if aN == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fz {
		goto u
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fA
	if fA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	if aK == 0 {
		goto v
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fB {
		goto v
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC
	if fC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fD {
		goto w
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fE
	if fE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	if a8 == 0 {
		goto x
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fF {
		goto x
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG
	if fG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	if a9 == 0 {
		aQ = aL
		aR = Y
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fH {
		aQ = aL
		aR = Y
		goto l
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI
	if fI != 0 {
		aQ = aL
		aR = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aQ = aL
	aR = Y
	goto l
S:
	b5 = (2 - l2) & 3
	if b5 == 0 {
		bj = l2
		goto aO
	}
	bh = l2
	bi = b + 144 + l2<<2
	b6 = b5
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fX == 0 {
		aP = bh
		goto e
	}
	b7 = bh + 1
	b8 = b6 + -1
	if b8 != 0 {
		bh = b7
		bi = bi + 4
		b6 = b8
		goto aP
	}
	bj = b7
aO:
	if uint32(l2+1) < 3 {
		goto m
	}
	Z = bj
	aa = b + 144 + bj<<2
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fY == 0 {
		aP = Z
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fZ != 0 {
		goto aR
	}
	aP = Z + 1
	goto e
aE:
	fV = m.G1
	fW = Fn2100(m, l3, b0, b+128, b+144, l2, aS, fV+43508)
	a = m.M
	if fW < 0 {
		goto j
	}
	goto S
Q:
	if l2 != 2 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	goto m
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	fQ = m.G1
	fR = Fn2100(m, l3, b0, b+128, b+144, l2, aS, fQ+43508)
	a = m.M
	if fR < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto S
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	goto R
aR:
	f0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if f0 == 0 {
		goto aH
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if f1 == 0 {
		goto aI
	}
	b9 = Z + 4
	if b9 != 2 {
		Z = b9
		aa = aa + 16
		goto aQ
	}
	goto m
aK:
	f5 = m.Env.PyObject_GetAttr(m, q, cb)
	a = m.M
	V = f5
	goto aL
aM:
	cd = m.Env.PyObject_Size(m, V)
	a = m.M
	if cd != -1 {
		goto aW
	}
	fg = V
	fh = 64
aX:
	a6 = 0
	aB = a6
	aC = a6
	aD = fg
	aE = v
	aF = a6
	aG = a6
	aH = fh
n:
	bS = aB
	bT = aC
	aI = aD
	bU = aE
	bV = aF
	bW = aG
	bX = aH
	bY = 0
T:
	fi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	aJ = bT
	fk = bU
	fl = bV
	fm = bS
	fn = bW
	fo = bX
	fp = bY
aY:
	if aJ == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	j = fm
	h = b
	k = fk
	l = fl
	n = fn
	o = fo
	p = fp
	goto a
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if 1 <= cd {
		goto aZ
	}
	c = v
a0:
	bl = m.Env.PyObject_Size(m, c)
	a = m.M
	if bl != -1 {
		goto a1
	}
	aV = 0
	j = aV
	h = b
	k = c
	l = aV
	n = aV
	o = 68
	p = aV
	goto a
aZ:
	f6 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[15])))
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if ch == 0 {
		goto a2
	}
	f8 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, q, cg)
	a = m.M
	W = f8
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	ci = 0
	if W == ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	ga = m.G32
	ab = Fn2059(m, ga, b+132, -2147483647)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ab != 0 {
		goto a5
	}
a4:
	cl = 0
	K = ci
	L = b
	N = v
	O = cl
	P = cl
	Q = 65
	goto b
a2:
	f9 = m.Env.PyObject_GetAttr(m, q, cg)
	a = m.M
	W = f9
	goto a3
a5:
	bk = m.Env.PyNumber_Add(m, ab, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	if bk == 0 {
		fg = ab
		fh = 65
		goto aX
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = bk
	goto a0
a1:
	cq = base.I32_div_s(bl, int32(4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cr)+56))
	if bm == 0 {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if gb == 0 {
		goto Z
	}
	cs = 2
	aj = m.Env.PyLong_FromSsize_t(m, (cq-base.B2i32(bl < cq<<(uint(cs)%32)))<<(uint(cs)%32))
	a = m.M
	if aj == 0 {
		goto z
	}
	ct = m.G5
	ak = m.Env.PySlice_New(m, ct, aj, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if ak == 0 {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	if d != 0 {
		goto a6
	}
	cz = 0
a7:
	cA = 0
	K = cz
	L = b
	N = c
	O = cA
	P = cA
	Q = 69
	goto b
a6:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = m.Env.PyObject_Size(m, d)
	a = m.M
	if cC != -1 {
		goto a8
	}
	K = cB
	L = b
	N = c
	O = d
	P = 0
	Q = 72
	goto b
z:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = cy
	goto a7
Z:
	gd = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	ge = m.G1
	gf = m.G13
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+52105, b)
	a = m.M
	goto z
a8:
	cD = 0
	if cC < 1 {
		g = cD
		goto ac
	}
	cE = b + 132
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bn = gi
a9:
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if X == 0 {
		goto ba
	}
	gj = m.G5
	if X != gj {
		goto bb
	}
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cF != 0 {
		bn = cF
		goto a9
	}
	bo = 0
	ac = bo
	y = bo
	z = bo
bc:
	cI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[16])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[17])))
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bq, gm)
	a = m.M
	if al == 0 {
		goto bd
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		x = al
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ + 1
	x = al
ad:
	gr = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[18])))
	gs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cN == 0 {
		goto be
	}
	gt = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, x, cM)
	a = m.M
	A = gt
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if A == 0 {
		goto bg
	}
	if 1073741823 < aW {
		goto ae
	}
	cO = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	gv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gw = m.G28
	if gv == gw {
		goto bh
	}
	ad = 0
	am = A
	cT = -2147483647
	cU = cE
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	gx = Fn2059(m, am, cU, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gx
	if ad == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if an == 0 {
		goto d
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	if y == cZ {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto B
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if z == 0 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	gy = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[19])))
	gz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if c7 == 0 {
		goto bj
	}
	gA = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, q, c6)
	a = m.M
	u = gA
bk:
	ef = 78
	if u != 0 {
		goto bl
	}
	eg = 0
	j = eg
	h = b
	k = c
	l = d
	n = an
	o = ef
	p = eg
	goto a
c:
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = ac
	if a4 == 0 {
		goto E
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto E
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fb
	if fb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
E:
	if y == 0 {
		goto F
	}
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fc {
		goto F
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fd
	if fd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if z == 0 {
		goto G
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto G
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a5 = 0
	if H != 0 {
		bS = a5
		bT = G
		aI = H
		bU = c
		bV = d
		bW = a5
		bX = I
		bY = J
		goto T
	}
	aJ = G
	fk = c
	fl = d
	fm = a5
	fn = a5
	fo = I
	fp = J
	goto aY
ag:
	G = 0
	H = r
	I = 75
	J = B
	goto c
ah:
	G = 0
	H = D
	I = 76
	J = s
	goto c
ac:
	ep = m.Env.PyObject_Size(m, c)
	a = m.M
	if ep == -1 {
		e8 = cD
		goto ai
	}
	a2 = m.Env.PyLong_FromSsize_t(m, ep&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	if a2 != 0 {
		goto bm
	}
	K = 0
	L = b
	N = c
	O = d
	P = g
	Q = 81
	goto b
bb:
	cG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cG + 1
bn:
	bp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cH + 1
bo:
	gk = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ac = X
	y = bp
	z = gk
	goto bc
bj:
	ha = m.Env.PyObject_GetAttr(m, q, c6)
	a = m.M
	u = ha
	goto bk
d:
	B = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	if B != 0 {
		goto bp
	}
	da = 0
	r = da
	f = da
H:
	dd = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[16])))
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[20])))
	gC = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bt, gC)
	a = m.M
	if ap == 0 {
		goto bq
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		C = ap
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = de + 1
	C = ap
aj:
	gG = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[21])))
	gH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if di == 0 {
		goto br
	}
	gI = m.T0[di].(func(*base.Module, int32, int32) int32)(m, C, dh)
	a = m.M
	i = gI
bs:
	if i != 0 {
		goto bt
	}
	G = C
	H = r
	I = 75
	J = B
	goto c
bd:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bu
	}
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cK, gp)
	a = m.M
	if gq == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cL = Fn2056(m, bq)
	a = m.M
	if cL == 0 {
		goto d
	}
	x = cL
	goto ad
be:
	gu = m.Env.PyObject_GetAttr(m, x, cM)
	a = m.M
	A = gu
	goto bf
bg:
	if 1073741823 < aW {
		goto d
	}
	c8 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
bh:
	br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cP + 1
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cQ + 1
bw:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	ad = bs
	am = br
	cT = 2
	cU = b + 128
	goto bi
bp:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = db + 1
bx:
	ao = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ao == 0 {
		r = 0
		f = ae
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		r = ao
		f = ae
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc + 1
	r = ao
	f = ae
	goto H
bq:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto by
	}
	gD = m.G15
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, df, gE)
	a = m.M
	if gF == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dg = Fn2056(m, bt)
	a = m.M
	if dg == 0 {
		goto ag
	}
	C = dg
	goto aj
br:
	gJ = m.Env.PyObject_GetAttr(m, C, dh)
	a = m.M
	i = gJ
	goto bs
bt:
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if f == i {
		aY = 1
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if -1 < gL {
		goto I
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gM&64 == 0 {
		goto I
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gN)+84))
	if -1 < dl {
		goto am
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gO&64 == 0 {
		goto am
	}
	dm = 1
	if f == i {
		aq = dm
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bu == 0 {
		goto bz
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if do < 1 {
		aq = dn
		goto f
	}
	bv = bu + 16
	dp = do
bA:
	gP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if gP == i {
		goto bB
	}
	dq = dp + -1
	if dq == 0 {
		aq = dn
		goto f
	}
	bv = bv + 4
	dp = dq
	goto bA
o:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if B == 0 {
		goto ao
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if gY == r {
		goto ao
	}
	gZ = m.Env.PyException_SetTraceback(m, B, r)
	a = m.M
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = B
	if aZ == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dC {
		goto J
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dD
	if dD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	if f == 0 {
		goto K
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dI
	if aY != 0 {
		goto bC
	}
	dJ = 0
	G = dJ
	H = dI
	I = 74
	J = dJ
	goto c
I:
	gX = m.Env.PyErr_GivenExceptionMatches(m, f, i)
	a = m.M
	aY = gX
	goto o
am:
	if dl&67108864 == 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= bx {
		goto bD
	}
	bD = 0
ap:
	aY = bD
	goto o
aq:
	aY = ds
	goto o
f:
	ds = aq
	goto aq
bz:
	bw = f
bE:
	if bw == 0 {
		goto bF
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dr != i {
		bw = dr
		goto bE
	}
	aq = dm
	goto f
bB:
	ds = 1
	goto aq
bF:
	gQ = m.G18
	aq = base.B2i32(i == gQ)
	goto f
bD:
	by = i + 16
	dt = bx
bG:
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if f == gR {
		goto bH
	}
	du = dt + -1
	if du != 0 {
		by = by + 4
		dt = du
		goto bG
	}
	bz = 0
bI:
	af = *(*int32)(unsafe.Add(a, uint32(i+16+bz<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+84))
	if -1 < gT {
		goto g
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if gU&64 == 0 {
		goto g
	}
	aX = 1
	if f == af {
		ar = aX
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bA == 0 {
		goto bJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dv < 1 {
		goto g
	}
	bB = bA + 16
	dw = dv
bK:
	gV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gV == af {
		ar = aX
		goto h
	}
	dx = dw + -1
	if dx == 0 {
		goto g
	}
	bB = bB + 4
	dw = dx
	goto bK
bH:
	bD = 1
	goto ap
h:
	bD = ar
	goto ap
bL:
	ar = 0
	goto h
g:
	dz = bz + 1
	if dz != bx {
		bz = dz
		goto bI
	}
	goto bL
bJ:
	bC = f
bM:
	if bC == 0 {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dy != af {
		bC = dy
		goto bM
	}
	ar = aX
	goto h
bN:
	gW = m.G18
	if af == gW {
		ar = aX
		goto h
	}
	goto g
bC:
	dK = m.G1
	Fn2054(m, dK+43151, 74, dK+1208)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(w)+88))
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dL
	if s != 0 {
		goto bO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+92))
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	D = dL
	S = g0
p:
	if S == 0 {
		goto M
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto M
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dZ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[22])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bE, g2)
	a = m.M
	if as == 0 {
		goto bP
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		E = as
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d0 + 1
	E = as
ar:
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g7 = m.G28
	if g6 == g7 {
		goto bQ
	}
	at = E
	ag = 0
	d7 = -2147483647
	d8 = cE
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g9
	au = Fn2059(m, at, d8, d7)
	a = m.M
	if ag == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	eb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eb {
		goto as
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ec
	if ec != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	a1 = 76
	av = 0
	if au == av {
		G = av
		H = D
		I = a1
		J = s
		goto c
	}
	Fn2109(m, au)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		G = av
		H = D
		I = a1
		J = s
		goto c
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		G = av
		H = D
		I = a1
		J = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	G = av
	H = D
	I = a1
	J = s
	goto c
bO:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dO + 1
bS:
	R = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	if R == 0 {
		goto at
	}
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dP + 1
at:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dQ + 1
bT:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dR + 1
bU:
	dS = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if R == 0 {
		D = t
		S = a0
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dV {
		D = t
		S = a0
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dW
	if dW != 0 {
		D = t
		S = a0
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = t
	S = a0
	goto p
bP:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bV
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, d1, g4)
	a = m.M
	if g5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d2 = Fn2056(m, bE)
	a = m.M
	if d2 == 0 {
		goto ah
	}
	E = d2
	goto ar
bQ:
	bF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
bW:
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4 + 1
bX:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	at = bF
	ag = bG
	d7 = 2
	d8 = b + 128
	goto bR
bl:
	eh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eh + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	ei = 0
	aw = m.Env.PyObject_VectorcallMethod(m, hc, b+128, int32(-2147483646), ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto O
	}
	bH = ej + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		el = bH
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto O
	}
	el = ek
bZ:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = em
	if em != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if aw == 0 {
		j = ei
		h = b
		k = c
		l = d
		n = an
		o = ef
		p = 0
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g = an
	goto ac
ai:
	j = 0
	h = b
	k = c
	l = d
	n = g
	o = 81
	p = e8
	goto a
bm:
	hd = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	he = m.G26
	if hd == he {
		e = a2
		goto b0
	}
	eq = 0
	hf = Fn2110(m, b+156)
	a = m.M
	if hf < eq {
		e8 = eq
		goto ai
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e = hg
b0:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	hh = m.G5
	hi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[25])))
	if e == hh {
		goto ax
	}
	hj = m.G5
	if ah == hj {
		goto ax
	}
	if e == ah {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ax != bI {
		goto b1
	}
	ay = int32(uint32(ax) >> 3)
b2:
	if ay == 0 {
		goto q
	}
	if ay == 1 {
		goto b3
	}
	ex = ay<<2 + 8
	bK = ay
	bL = e + ex
	bM = ah + ex
b4:
	hk = *(*int32)(unsafe.Add(a, uint32(bL)))
	hl = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = hk - hl
	if uint32(bK) < 2 {
		az = bN
		goto ay
	}
	ey = -4
	if bN == 0 {
		bK = bK + -1
		bL = bL + ey
		bM = bM + ey
		goto b4
	}
	az = bN
ay:
	if az == 0 {
		goto q
	}
	if ax&2 != 0 {
		goto b5
	}
	eA = az
b6:
	a3 = eA
P:
	eB = base.B2i32(0 < a3)
b7:
	if eB == 0 {
		goto q
	}
	ai = m.Env.PyNumber_Negative(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	if ai != 0 {
		goto b8
	}
	K = e
	L = b
	N = c
	O = d
	P = g
	Q = 83
	goto b
az:
	hQ = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hQ
	hR = m.G1
	hS = m.G13
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, hR+52105, b+32)
	a = m.M
	j = e
	h = b
	k = c
	l = d
	n = g
	o = 83
	p = 0
	goto a
i:
	e4 = 88
	e5 = 0
	e6 = m.Env.PyObject_Size(m, c)
	a = m.M
	if e6 == -1 {
		j = e
		h = b
		k = c
		l = d
		n = g
		o = e4
		p = e5
		goto a
	}
	e7 = m.Env.PyLong_FromSsize_t(m, e6)
	a = m.M
	if e7 != 0 {
		aK = e
		aL = e7
		Y = b
		aM = c
		aN = d
		aO = g
		goto aN
	}
	j = e
	h = b
	k = c
	l = d
	n = g
	o = e4
	p = e5
	goto a
aA:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	goto i
q:
	hD = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[15])))
	hE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if eU == 0 {
		goto b9
	}
	hF = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, q, eT)
	a = m.M
	F = hF
ca:
	if F != 0 {
		goto cb
	}
	j = e
	h = b
	k = c
	l = d
	n = g
	o = 85
	p = 0
	goto a
b3:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	az = hn - ho
	goto ay
ax:
	hm = m.Env.PyObject_RichCompare(m, e, ah, int32(4))
	a = m.M
	ez = Fn2111(m, hm)
	a = m.M
	if 0 <= ez {
		eB = ez
		goto b7
	}
	j = e
	h = b
	k = c
	l = d
	n = g
	o = 82
	p = er
	goto a
b1:
	es = 3
	bJ = ax & es
	et = bI & es
	if !(uint32(bJ) <= uint32(et)) {
		a3 = -1
		goto P
	}
	if !(uint32(et) <= uint32(bJ)) {
		a3 = 1
		goto P
	}
	eu = 3
	ev = int32(uint32(ax) >> (uint(eu) % 32))
	ew = (ev - int32(uint32(bI)>>(uint(eu)%32))) * (1 - bJ)
	if ew != 0 {
		a3 = ew
		goto P
	}
	ay = ev
	goto b2
b5:
	eA = 0 - az
	goto b6
b8:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eC)+56))
	if bO == 0 {
		goto az
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if hp == 0 {
		goto az
	}
	eD = 83
	bP = 0
	eE = m.G5
	aA = m.Env.PySlice_New(m, ai, eE, eE)
	a = m.M
	if aA == bP {
		j = e
		h = b
		k = c
		l = d
		n = g
		o = eD
		p = bP
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	T = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	if T == 0 {
		j = e
		h = b
		k = c
		l = d
		n = g
		o = eD
		p = bP
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	hr = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[15])))
	hs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if eK == 0 {
		goto cc
	}
	ht = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, q, eJ)
	a = m.M
	U = ht
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	bQ = 0
	bR = 83
	if U == bQ {
		aB = e
		aC = bQ
		aD = T
		aE = c
		aF = d
		aG = g
		aH = bR
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+56))
	if eM == 0 {
		goto ce
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if eN != 0 {
		goto cf
	}
ce:
	hv = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hv
	hw = m.G1
	hx = m.G13
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+6439, b+48)
	a = m.M
	aB = e
	aC = bQ
	aD = T
	aE = c
	aF = d
	aG = g
	aH = bR
	goto n
cc:
	hu = m.Env.PyObject_GetAttr(m, q, eJ)
	a = m.M
	U = hu
	goto cd
cf:
	eO = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[26])))
	hC = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, U, hB, T)
	a = m.M
	if !(eO <= hC) {
		bS = e
		bT = 0
		aI = T
		bU = c
		bV = d
		bW = g
		bX = bR
		bY = eO
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eP {
		goto aD
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eQ
	if eQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS == 0 {
		e3 = T
		goto aA
	}
	goto i
b9:
	hG = m.Env.PyObject_GetAttr(m, q, eT)
	a = m.M
	F = hG
	goto ca
cb:
	hH = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[27])))
	eW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eX == 0 {
		goto cg
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if eY != 0 {
		goto ch
	}
cg:
	hI = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hI
	hJ = m.G1
	hK = m.G13
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if eV != 0 {
		goto ci
	}
	eZ = 31933
cj:
	hM = m.Env.PyErr_Format(m, hL, hJ+eZ, b+16)
	a = m.M
	aB = e
	aC = 0
	aD = F
	aE = c
	aF = d
	aG = g
	aH = 85
	goto n
ch:
	e0 = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[26])))
	hP = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, F, hO, eV)
	a = m.M
	if e0 <= hP {
		goto ck
	}
	aB = e
	aC = e0
	aD = F
	aE = c
	aF = d
	aG = g
	aH = 85
	goto n
ci:
	eZ = 6439
	goto cj
ck:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto i
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto i
	}
	e3 = F
	goto aA
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, gj, b, cL, bs, cM, bR, cN, bS, cO, bT, cP, gk, gl, bU, cQ int32
	var bV, cR, bW, cS, bt, gm, gn, gp, gq, gr, cT, cU, bX, bY, gs, bZ int32
	var b0, az, aA, gt, gu, gv, gw, cV, r, f, x, aB, cW, gx, b1, cX int32
	var gy, gz, cY, gA, gB, cZ, gC, c0, gD, c1, gE, gF, Y, gG, gH, aC int32
	var y, c2, c3, gI, gJ, bu, z, c4, c5, c6, gK, gL, c7, b2, gM, c8 int32
	var c9, gN, gO, gP, gQ, gR, gS, gT, gU, da, db, gV, d, gW, dc, gX int32
	var dd, gY, gZ, c, b3, e, de, g0, b4, g1, aR, df, dg, g2, g3, g4 int32
	var dh, o, di, g5, b5, g6, aS, dj, dk, g7, g8, g9, dl, t, ha, hb int32
	var b6, b7, dm, dn, do, dp, aD, aT, dq, dr, aE, ds, dt, du, dv, dw int32
	var b8, hc, dx, hd, dy, he, hf, aF, bv, hg, hh, b9, ca, dz, dA, dB int32
	var dC, aG, dD, dE, aU, p, dF, dG, dH, dI, dJ, dK, dL, dM, dN, hi int32
	var hj, dO, dP, dQ, bw, hk, dR, dS, cb, hl, cc, bx, by, bz, dT, g int32
	var bA, aV, dU, cd, k, j, h, u, hm, hn, dV, ho, ce, dW, cf, dX int32
	var dY, cg, ch, dZ, d0, hp, hq, hr, d1, d2, Z, hs, d3, ht, d4, hu int32
	var hv, aa, d5, d6, d7, d8, d9, ea, hw, eb, hx, ec, hy, hz, ab, hA int32
	var ed, ee, ef, eg, hB, hC, eh, aH, ei, ej, hD, ek, bB, hE, hF, hG int32
	var el, A, em, hH, hI, hJ, en, eo, ep, eq, er, ci, cj, ck, cl, es int32
	var i, bC, et, eu, ev, hK, hL, aW, aX, ew, ex, cm, cn, ey, ez, B int32
	var ac, bD, bE, l, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var hM, hN, hO, hP, ad, eM, hQ, hR, aY, aZ, eN, eO, co, cp, eP, eQ int32
	var ae, C, bF, bG, q, eR, eS, eT, eU, eV, eW, eX, eY, hS, eZ, e0 int32
	var bH, hT, hU, hV, e1, s, hW, e2, cq, bI, hX, hY, hZ, e3, D, h0 int32
	var h1, e4, h2, h3, cr, e5, e6, e7, e8, v, e9, fa, fb, fc, fd, bJ int32
	var fe, h4, h5, ff, fg, fh, fi, fj, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, fk, fl, fm, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var fn, fo, fp, af, ag, ah, ai, aj, ak, al, am, an, ao, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, E, F, G, H, I int32
	var J, K, L, N, O, ap, aq, ar, as, at, au, av, aw, aI, ax, ay int32
	var fE, fF, fG, fH, P, Q, R, S, T, U, V, W, X, fI, fJ, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, cD, fK, fL, fM, cE, cF, cG, cH, cI int32
	var cJ, ba, bb, bc, bd, be, bf, bg, bh, fN, bi, bj, fO, bk, bl, bm int32
	var fP, bn, bo, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, w, n, bK, f4, f5, bL, f6, f7, bM, f8, f9, bp, bN, h6, h7 int32
	var h8, bO, ga, gb, bP, gc, gd, bQ, ge, gf, gg, bq, br int32
	var h9, ia, ib, ic, gh, gi int64
	var id float64
	_, _ = gp, h8
	cK = 0
	gj = m.G0
	b = gj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = m.G1
	h9 = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ia
	if l3 == cK {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto h
	}
	if bs == 0 {
		goto O
	}
	cM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 8993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt + 18628
	gm = m.G13
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, bt+88888, b)
	a = m.M
i:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bP == 0 {
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gc {
		goto p
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gd
	if gd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ == 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ge {
		goto q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gf
	if gf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
q:
	gg = m.G1
	Fn2990(m, gg+8980, 156, gg+2285)
	a = m.M
	bq = 0
	br = b
j:
	m.G0 = br + 112
	return bq
h:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO == 0 {
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ga {
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gb
	if gb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 8993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN + 18628
	h6 = m.G13
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, bN+88888, b+32)
	a = m.M
	goto h
aF:
	bp = aA + 2
	goto c
aG:
	bp = aA + 3
	goto c
aH:
	bp = l2 + bY
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cW = m.Env.PyObject_Size(m, aB)
	a = m.M
	switch cW + 1 {
	case 0:
		ba = x
		bb = x
		bc = x
		bd = x
		be = x
		bf = 157
		bg = x
		bh = x
		goto l
	case 1:
		goto aI
	default:
	}
	cY = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[30])))
	cZ = Fn3084(m, r, gB)
	a = m.M
	if cY <= cZ {
		goto aJ
	}
	cD = 160
R:
	fK = cD
	fL = 0
aK:
	fM = 0
	cE = fM
	cF = fM
	cG = fK
	cH = fL
	cI = cY
S:
	cJ = 0
	ba = cE
	bb = cJ
	bc = cJ
	bd = cJ
	be = cF
	bf = cG
	bg = cH
	bh = cI
l:
	fN = m.G1
	Fn2990(m, fN+8980, bf, fN+2285)
	a = m.M
	bi = ba
	bj = bb
	fO = b
	bk = bc
	bl = bd
	bm = be
	fP = x
	bn = bg
	bo = bh
aL:
	if bn == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	if bo == 0 {
		goto s
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fS {
		goto s
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fT
	if fT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	if bm == 0 {
		goto t
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fU {
		goto t
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fV
	if fV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bi == 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fW {
		goto u
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fX
	if fX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
u:
	if bk == 0 {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fY {
		goto v
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fZ
	if fZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	if bl == 0 {
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		goto w
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bj == 0 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f2 {
		goto x
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f3
	if f3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
x:
	w = fP
	n = fO
d:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if bK == 0 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if bL == 0 {
		goto z
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f6 {
		goto z
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f7
	if f7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if bM == 0 {
		bq = w
		br = n
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f8 {
		bq = w
		br = n
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f9
	if f9 != 0 {
		bq = w
		br = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bq = w
	br = n
	goto j
T:
	cT = 3
	cU = l2 & cT
	if cU == cT {
		b0 = l2
		goto aM
	}
	bX = b + 88 + l2<<2
	bY = 0
aN:
	gs = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gs == 0 {
		goto aH
	}
	bZ = bY + 1
	if cU^bZ != 3 {
		bX = bX + 4
		bY = bZ
		goto aN
	}
	b0 = l2 + bZ
aM:
	if uint32(l2) < 3 {
		goto k
	}
	az = b + 88 + b0<<2
	aA = b0
aO:
	gt = *(*int32)(unsafe.Add(a, uint32(az)))
	if gt == 0 {
		bp = aA
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if gu != 0 {
		goto aP
	}
	bp = aA + 1
	goto c
aC:
	gq = m.G1
	gr = Fn3045(m, l3, cM, b+64, b+88, l2, bs, gq+8993)
	a = m.M
	if gr < 0 {
		goto h
	}
	goto T
O:
	if l2 != 3 {
		goto aE
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cR + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cS + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	goto k
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	gk = m.G1
	gl = Fn3045(m, l3, cM, b+64, b+88, l2, bs, gk+8993)
	a = m.M
	if gl < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto T
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cO + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	goto P
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	goto Q
aP:
	gv = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if gv == 0 {
		goto aF
	}
	gw = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if gw == 0 {
		goto aG
	}
	cV = aA + 4
	if cV != 3 {
		az = az + 16
		aA = cV
		goto aO
	}
	goto k
aI:
	gx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[31])))
	cX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cX {
		w = b1
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cX + 1
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[31])))
	w = gz
	n = b
	goto d
aJ:
	if cZ == 0 {
		goto aW
	}
	gC = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[32])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if c1 == 0 {
		goto aX
	}
	gE = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, f, c0)
	a = m.M
	Y = gE
aY:
	if Y != 0 {
		goto aZ
	}
	cD = 161
	goto R
b:
	ba = aK
	bb = aQ
	bc = aL
	bd = aM
	be = aN
	bf = aO
	bg = aP
	bh = aJ
	goto l
e:
	if W == 0 {
		aJ = P
		aK = Q
		aL = R
		aM = S
		aN = T
		aO = U
		aP = V
		aQ = X
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fI {
		aJ = P
		aK = Q
		aL = R
		aM = S
		aN = T
		aO = U
		aP = V
		aQ = X
		goto b
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fJ
	if fJ != 0 {
		aJ = P
		aK = Q
		aL = R
		aM = S
		aN = T
		aO = U
		aP = V
		aQ = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aJ = P
	aK = Q
	aL = R
	aM = S
	aN = T
	aO = U
	aP = V
	aQ = X
	goto b
m:
	fE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	if ay == 0 {
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = aw
		X = ax
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fG {
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = aw
		X = ax
		goto e
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fH
	if fH != 0 {
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = aw
		X = ax
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	P = ap
	Q = aq
	R = ar
	S = as
	T = at
	U = au
	V = av
	W = aw
	X = ax
	goto e
a:
	if K != 0 {
		goto a0
	}
	P = E
	Q = I
	R = N
	S = L
	T = F
	U = G
	V = H
	W = J
	X = O
	goto e
V:
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	E = ft
	F = fv
	G = fw
	H = fx
	I = fy
	J = fz
	K = fA
	L = fB
	N = fC
	O = fD
	goto a
f:
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fq <= 1073741823 {
		goto a1
	}
	E = af
	F = ah
	G = ai
	H = aj
	I = ak
	J = al
	K = am
	L = an
	N = ao
	O = 0
	goto a
A:
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fn <= 1073741823 {
		goto a2
	}
	E = a0
	F = a2
	G = a3
	H = a4
	I = a5
	J = 0
	K = a6
	L = a7
	N = a8
	O = a9
	goto a
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gK = m.G26
	gL = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[33])))
	if c6 != gK {
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b2&1 == 0 {
		goto a4
	}
	gM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = gM
g:
	if d != 0 {
		goto a5
	}
	cD = 162
	goto R
aX:
	gF = m.Env.PyObject_GetAttr(m, f, c0)
	a = m.M
	Y = gF
	goto aY
aZ:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[34])))
	aC = m.Env.PyNumber_Add(m, gH, Y)
	a = m.M
	if aC == 0 {
		y = 0
		af = y
		ag = Y
		ah = y
		ai = 161
		aj = y
		ak = y
		al = y
		am = y
		an = y
		ao = y
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[35])))
	bu = m.Env.PyNumber_Add(m, aC, gJ)
	a = m.M
	if bu == 0 {
		z = 0
		a0 = z
		a1 = aC
		a2 = z
		a3 = 161
		a4 = z
		a5 = z
		a6 = z
		a7 = z
		a8 = z
		a9 = z
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c4 {
		w = bu
		n = b
		goto d
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5
	if c5 != 0 {
		w = bu
		n = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	w = bu
	n = b
	goto d
a6:
	da = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c8 != 0 {
		goto a7
	}
	db = da
a8:
	gV = m.Env.PyLong_FromLong(m, db+-1)
	a = m.M
	d = gV
	goto g
a3:
	gS = m.G27
	if c6 != gS {
		goto a9
	}
	id = *(*float64)(unsafe.Add(a, uint32(r)+8))
	gT = m.Env.PyFloat_FromDouble(m, base.F64_add(id, float64(-1)))
	a = m.M
	d = gT
	goto g
a4:
	c8 = b2 & 2
	c9 = int32(uint32(b2) >> 3)
	if c9 == 1 {
		goto a6
	}
	if c9 != 2 {
		goto ba
	}
	ib = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	gh = ib<<30 | ic
	if c8 != 0 {
		goto bb
	}
	gi = gh
bc:
	gN = m.Env.PyLong_FromLongLong(m, gi+-1)
	a = m.M
	d = gN
	goto g
ba:
	gO = m.G26
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+48))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	gR = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, r, c7)
	a = m.M
	d = gR
	goto g
bb:
	gi = 0 - gh
	goto bc
a9:
	gU = m.Env.PyNumber_Subtract(m, r, c7)
	a = m.M
	d = gU
	goto g
a7:
	db = 0 - da
	goto a8
a5:
	gW = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[36])))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dd == 0 {
		goto bd
	}
	gY = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, f, dc)
	a = m.M
	c = gY
be:
	if c != 0 {
		goto bf
	}
	fK = 163
	fL = d
	goto aK
bd:
	gZ = m.Env.PyObject_GetAttr(m, f, dc)
	a = m.M
	c = gZ
	goto be
bf:
	b3 = 0
	e = m.Env.PyList_New(m, b3)
	a = m.M
	if e == 0 {
		cE = b3
		cF = 0
		cG = 164
		cH = d
		cI = c
		goto S
	}
	de = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[37])))
	b4 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[38])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b4, g1)
	a = m.M
	if aR == 0 {
		goto bg
	}
	df = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < df {
		o = aR
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = df + 1
	o = aR
X:
	di = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	b5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[39])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b5, g6)
	a = m.M
	if aS == 0 {
		goto bh
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dj {
		t = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dj + 1
	t = aS
Y:
	ha = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hb = m.G28
	if ha == hb {
		goto bi
	}
	aD = 0
	aT = t
	dq = b + 68
	dr = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = Fn2989(m, aT, dq, dr)
	a = m.M
	if aD == 0 {
		goto B
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	du = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Z:
	dw = 165
	b8 = 0
	if aE == b8 {
		fh = b8
		fi = dw
		goto aa
	}
	hc = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[40])))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dy == 0 {
		goto bk
	}
	he = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, f, dx)
	a = m.M
	aF = he
bl:
	if aF != 0 {
		goto bm
	}
	bv = 0
	ap = c
	aq = b8
	ar = bv
	as = bv
	at = e
	au = dw
	av = d
	aw = bv
	aI = o
	ax = bv
	ay = aE
	goto m
ab:
	cE = fl
	cF = e
	cG = fm
	cH = d
	cI = c
	goto S
ac:
	fl = b3
	fm = 165
	goto ab
bg:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bn
	}
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dg, g3)
	a = m.M
	if g4 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dh = Fn2997(m, b4)
	a = m.M
	if dh == 0 {
		goto ac
	}
	o = dh
	goto X
C:
	fk = 0
	ap = c
	aq = cx
	ar = cy
	as = cz
	at = e
	au = cA
	av = d
	aw = fk
	aI = cB
	ax = cC
	ay = fk
	goto m
D:
	cx = cs
	cy = ct
	cz = cu
	cA = cv
	cB = cw
	cC = 0
	goto C
aa:
	fj = 0
	cs = fh
	ct = fj
	cu = fj
	cv = fi
	cw = o
	goto D
ad:
	fh = 0
	fi = 165
	goto aa
bh:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bo
	}
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dk, g8)
	a = m.M
	if g9 == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dl = Fn2997(m, b5)
	a = m.M
	if dl == 0 {
		goto ad
	}
	t = dl
	goto Y
bi:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dm + 1
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bq:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto ae
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	aD = b7
	aT = b6
	dq = b + 64
	dr = 2
	goto bj
bk:
	hf = m.Env.PyObject_GetAttr(m, f, dx)
	a = m.M
	aF = hf
	goto bl
bm:
	hg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hh = m.G28
	if hg == hh {
		goto br
	}
	aG = 0
	dD = b + 68
	dE = -2147483646
	aU = o
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	p = Fn2989(m, aU, dD, dE)
	a = m.M
	if aG == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		goto E
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
E:
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		goto af
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	dJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dJ {
		goto ag
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dK
	if dK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto ah
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ah:
	if p != 0 {
		goto bt
	}
	fl = 0
	fm = 165
	goto ab
br:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dz + 1
bu:
	dA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dA {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dA + 1
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	aG = ca
	dD = b + 64
	dE = 3
	aU = b9
	goto bs
bt:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hi = m.G20
	if dN == hi {
		goto bw
	}
	hj = m.G21
	if dN != hj {
		goto bx
	}
bw:
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	if dO <= 1073741823 {
		goto by
	}
	g = p
	bA = 0
	aV = 0
F:
	dU = b + 104
	cd = 0
	k = cd
	j = cd
	h = cd
	u = bA
G:
	if aV != 0 {
		goto bz
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hn = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hm != hn {
		goto bA
	}
	if dV <= u {
		goto n
	}
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ho+u<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if dW < 1073741824 {
		dY = dW
		cg = ce
		goto aj
	}
	ch = ce
ak:
	i = ch
	bC = u + 1
bB:
	if k == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
bC:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G28
	if hK == hL {
		goto bD
	}
	B = 0
	ac = c
	bD = -2147483646
	bE = dU
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	l = Fn2989(m, ac, bE, bD)
	a = m.M
	if B == 0 {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eC {
		goto al
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eD
	if eD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	eE = 0
	if l != 0 {
		goto bE
	}
	cx = i
	cy = j
	cz = h
	cA = 166
	cB = g
	cC = eE
	goto C
am:
	if 1073741823 < cc {
		g = bx
		bA = by
		aV = bz
		goto F
	}
	dT = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		g = bx
		bA = by
		aV = bz
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = bx
	bA = by
	aV = bz
	goto F
bx:
	bw = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bw != 0 {
		goto bF
	}
	dS = 0
bG:
	cb = 0
	af = c
	ag = p
	ah = e
	ai = 165
	aj = d
	ak = cb
	al = 0
	am = dS
	an = cb
	ao = cb
	goto f
by:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	dQ = 0
	cc = dP
	bx = p
	by = dQ
	bz = dQ
	goto am
bH:
	hl = *(*int32)(unsafe.Add(a, uint32(p)))
	cc = hl
	bx = bw
	by = -1
	bz = dR
	goto am
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if dR != 0 {
		goto bH
	}
	dS = bw
	goto bG
n:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	Z = m.Env.PyLong_FromSsize_t(m, cW)
	a = m.M
	if Z != 0 {
		goto bI
	}
	es = 169
bJ:
	ba = k
	bb = 0
	bc = j
	bd = h
	be = e
	bf = es
	bg = d
	bh = c
	goto l
bz:
	dZ = m.T0[aV].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dZ != 0 {
		i = dZ
		bC = u
		goto bB
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto n
	}
	hp = m.G37
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = Fn3082(m, d0, hq)
	a = m.M
	if hr != 0 {
		goto bK
	}
	cs = k
	ct = j
	cu = h
	cv = 165
	cw = g
	goto D
aj:
	*(*int32)(unsafe.Add(a, uint32(cg))) = dY + 1
	ch = cg
	goto ak
bA:
	if dV <= u {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g+16+u<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		ch = cf
		goto ak
	}
	dY = dX
	cg = cf
	goto aj
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bI:
	hs = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[40])))
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d4 == 0 {
		goto bL
	}
	hu = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	aa = hu
bM:
	if aa != 0 {
		goto bN
	}
	cs = k
	ct = j
	cu = h
	cv = 169
	cw = Z
	goto D
bL:
	hv = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	aa = hv
	goto bM
bN:
	d5 = 0
	d6 = Fn3085(m, Z, aa)
	a = m.M
	if d5 <= d6 {
		goto bO
	}
	ci = aa
	cj = 169
	ck = Z
	cl = d5
ao:
	a0 = c
	a1 = ci
	a2 = e
	a3 = cj
	a4 = d
	a5 = k
	a6 = ck
	a7 = h
	a8 = j
	a9 = cl
	goto A
bO:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	if d6 == 0 {
		goto o
	}
	hw = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[32])))
	hx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ec == 0 {
		goto bP
	}
	hy = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, f, eb)
	a = m.M
	ab = hy
bQ:
	if ab != 0 {
		goto bR
	}
	es = 170
	goto bJ
o:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eg + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	eh = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hC, b+100, int32(-2147483645), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	if aH != 0 {
		goto bT
	}
	ba = k
	bb = eh
	bc = j
	bd = h
	be = e
	bf = 171
	bg = d
	bh = c
	goto l
bP:
	hz = m.Env.PyObject_GetAttr(m, f, eb)
	a = m.M
	ab = hz
	goto bQ
bR:
	hA = Fn3088(m, e, ab)
	a = m.M
	if hA == -1 {
		ed = 0
		ci = ab
		cj = 170
		ck = ed
		cl = ed
		goto ao
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto o
bT:
	hD = m.G1
	ek = 172
	bB = m.Env.PyObject_Str(m, aH)
	a = m.M
	if bB == 0 {
		aJ = c
		aK = k
		aL = j
		aM = h
		aN = e
		aO = ek
		aP = d
		aQ = aH
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[42])))
	hF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hG = m.G10
	if hF == hG {
		A = bB
		goto bU
	}
	el = Fn3072(m, bB, hE)
	a = m.M
	if el == 0 {
		aJ = c
		aK = k
		aL = j
		aM = h
		aN = e
		aO = ek
		aP = d
		aQ = aH
		goto b
	}
	A = el
bU:
	em = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	hJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	en = 2
	eo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ep = Fn3073(m, b+64, 3, hJ+en, eo<<25>>31+int32(uint32(eo)>>(uint(en)%32))&7)
	a = m.M
	if ep == 0 {
		ci = A
		cj = 172
		ck = 0
		cl = aH
		goto ao
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	bi = k
	bj = aH
	fO = b
	bk = j
	bl = h
	bm = e
	fP = ep
	bn = d
	bo = c
	goto aL
bD:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ew {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew + 1
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex + 1
bW:
	cm = 3
	cn = b + 100
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		B = aX
		ac = aW
		bD = cm
		bE = cn
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		B = aX
		ac = aW
		bD = cm
		bE = cn
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = aX
	ac = aW
	bD = cm
	bE = cn
	goto I
bE:
	if j == 0 {
		goto K
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto K
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
bX:
	eI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+52))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eK == 0 {
		goto at
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eL == 0 {
		goto at
	}
	hM = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, aB, i)
	a = m.M
	ad = hM
au:
	eM = 167
	if ad != 0 {
		goto bY
	}
	ap = c
	aq = i
	ar = l
	as = h
	at = e
	au = eM
	av = d
	aw = c
	aI = g
	ax = eE
	ay = 0
	goto m
at:
	if eJ == 0 {
		goto bZ
	}
	hN = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if hN != 0 {
		hO = Fn3061(m, aB, i)
		a = m.M
		ad = hO
		goto au
	}
bZ:
	hP = Fn3062(m, aB, i)
	a = m.M
	ad = hP
	goto au
bY:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G28
	if hQ == hR {
		goto b0
	}
	ae = c
	C = 0
	bF = dU
	bG = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	q = Fn2989(m, ae, bF, bG)
	a = m.M
	if C == 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	eV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eV {
		goto aw
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eW
	if eW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aw:
	if q != 0 {
		goto b1
	}
	cx = i
	cy = l
	cz = h
	cA = eM
	cB = g
	cC = 0
	goto C
b0:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eN {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eN + 1
b2:
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO + 1
b3:
	co = 3
	cp = b + 100
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		ae = aY
		C = aZ
		bF = cp
		bG = co
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		ae = aY
		C = aZ
		bF = cp
		bG = co
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = aY
	C = aZ
	bF = cp
	bG = co
	goto L
b1:
	if h == 0 {
		goto N
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	hS = m.G1
	eZ = 0
	e0 = 168
	bH = m.Env.PyObject_Str(m, l)
	a = m.M
	if bH == 0 {
		E = c
		F = e
		G = e0
		H = d
		I = i
		J = eZ
		K = g
		L = q
		N = l
		O = 0
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[42])))
	hU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hV = m.G10
	if hU == hV {
		s = bH
		goto ax
	}
	e1 = Fn3072(m, bH, hT)
	a = m.M
	if e1 != 0 {
		s = e1
		goto ax
	}
	E = c
	F = e
	G = e0
	H = d
	I = i
	J = eZ
	K = g
	L = q
	N = l
	O = 0
	goto a
ax:
	hW = m.G1
	e2 = 0
	cq = 168
	bI = m.Env.PyObject_Str(m, q)
	a = m.M
	if bI == 0 {
		af = c
		ag = s
		ah = e
		ai = cq
		aj = d
		ak = i
		al = e2
		am = g
		an = q
		ao = l
		goto f
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[42])))
	hY = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hZ = m.G10
	if hY == hZ {
		D = bI
		goto ay
	}
	e3 = Fn3072(m, bI, hX)
	a = m.M
	if e3 != 0 {
		D = e3
		goto ay
	}
	af = c
	ag = s
	ah = e
	ai = cq
	aj = d
	ak = i
	al = e2
	am = g
	an = q
	ao = l
	goto f
ay:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cr = 2
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e6 = 25
	e7 = 31
	e8 = 7
	v = Fn3073(m, b+64, 3, h2+h3+cr, e5<<(uint(e6)%32)>>(uint(e7)%32)+int32(uint32(e5)>>(uint(cr)%32))&e8|(e4<<(uint(e6)%32)>>(uint(e7)%32)+int32(uint32(e4)>>(uint(cr)%32))&e8))
	a = m.M
	if v == 0 {
		af = c
		ag = s
		ah = e
		ai = cq
		aj = d
		ak = i
		al = D
		am = g
		an = q
		ao = l
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		goto az
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto aA
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	fd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fd <= bJ {
		goto aB
	}
	if bJ <= fd>>1 {
		goto aB
	}
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fe + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h4+bJ<<2))) = v
b5:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		k = i
		j = l
		h = q
		u = bC
		goto G
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		k = i
		j = l
		h = q
		u = bC
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = i
	j = l
	h = q
	u = bC
	goto G
aB:
	h5 = m.Env.PyList_Append(m, e, v)
	a = m.M
	if h5 != -1 {
		goto b5
	}
	a0 = c
	a1 = v
	a2 = e
	a3 = 168
	a4 = d
	a5 = i
	a6 = g
	a7 = q
	a8 = l
	a9 = 0
	goto A
a2:
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	fp = 0
	if fo != 0 {
		E = a0
		F = a2
		G = a3
		H = a4
		I = a5
		J = fp
		K = a6
		L = a7
		N = a8
		O = a9
		goto a
	}
	ft = a0
	fu = a1
	fv = a2
	fw = a3
	fx = a4
	fy = a5
	fz = fp
	fA = a6
	fB = a7
	fC = a8
	fD = a9
	goto V
a1:
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	fs = 0
	if fr != 0 {
		E = af
		F = ah
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = fs
		goto a
	}
	ft = af
	fu = ag
	fv = ah
	fw = ai
	fx = aj
	fy = ak
	fz = al
	fA = am
	fB = an
	fC = ao
	fD = fs
	goto V
a0:
	ap = E
	aq = I
	ar = N
	as = L
	at = F
	au = G
	av = H
	aw = J
	aI = K
	ax = O
	ay = 0
	goto m
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, al, b6, I, am, R, an, S, ao, b7, b8, T, ap, U, aq int32
	var J, b9, ca, cb, cc, cd, ar, V, W, as, ce, at, au, X, l, n int32
	var cf, cg, ch, ci, av, c, aw, cj, ax, ck, Y, cl, v, ay, az, cm int32
	var cn, co, aA, f, cp, aB, cq, aC, cr, cs, d, aD, aE, aF, ct, Z int32
	var cu, w, aG, aH, cv, cw, cx, aI, g, cy, cz, aa, ab, aJ, aK, aL int32
	var aM, x, aN, o, aO, k, aP, aQ, aR, aS, aT, cA, ac, cB, y, aU int32
	var aV, cC, cD, cE, aW, h, cF, cG, ad, ae, aX, aY, aZ, a0, z, p int32
	var a1, a2, A, a3, a4, a5, a6, cH, cI, af, ag, a7, a8, a9, ba, q int32
	var B, bb, bc, r, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, cJ int32
	var ah, cK, C, bo, bp, cL, cM, cN, bq, e, br, cO, ai, cP, D, bs int32
	var bt, cQ, cR, cS, bu, s, cT, cU, aj, ak, bv, bw, bx, by, t, bz int32
	var E, bA, bB, bC, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, i, j, bT, K, F, bU, bV, L, bW, bX, N int32
	var bY, bZ, G, O, cV, cW, cX, P, b0, b1, Q, b2, b3, b4, H int32
	var cY int64
	_, _ = cb, cX
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	cY = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto p
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 36833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+88888, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	b4 = m.G1
	Fn3775(m, b4+36814, 56, b4+1996)
	a = m.M
	H = 0
e:
	m.G0 = b + 80
	return H
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 36833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 18628
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, O+88888, b+32)
	a = m.M
	goto c
S:
	G = l + 2
	goto b
T:
	G = l + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
U:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	Y = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ck, Y, cl)
	a = m.M
	if v == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		f = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
	f = v
r:
	cp = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[48])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aC == 0 {
		goto W
	}
	cr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	d = cr
X:
	if d == 0 {
		u = f
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[46])))
	Z = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[49])))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ct, Z, cu)
	a = m.M
	if w == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
t:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = m.G28
	if cy == cz {
		goto Z
	}
	x = g
	aN = b + 68
	o = 0
	aO = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	k = Fn3774(m, x, aN, aO)
	a = m.M
	if o == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if k == 0 {
		goto h
	}
	aT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[49])))
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ac, cB)
	a = m.M
	if y == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		h = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	h = y
v:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = m.G28
	if cF == cG {
		goto ac
	}
	z = h
	p = 0
	a1 = b + 68
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	A = Fn3774(m, z, a1, a2)
	a = m.M
	if p == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if A == 0 {
		u = k
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G28
	if cH == cI {
		goto ae
	}
	q = 0
	B = d
	bb = b + 68
	bc = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	r = Fn3774(m, B, bb, bc)
	a = m.M
	if q == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != 0 {
		goto ag
	}
	i = c
	j = 58
a:
	bT = m.G1
	Fn3775(m, bT+36814, j, bT+1996)
	a = m.M
	K = i
	F = 0
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		H = F
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		H = F
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = F
	goto e
B:
	ar = (2 - l2) & 3
	if ar == 0 {
		X = l2
		goto ai
	}
	V = l2
	W = b + 56 + l2<<2
	as = ar
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if ce == 0 {
		G = V
		goto b
	}
	at = V + 1
	au = as + -1
	if au != 0 {
		V = at
		W = W + 4
		as = au
		goto aj
	}
	X = at
ai:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = X
	n = b + 56 + X<<2
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if cf == 0 {
		G = l
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cg != 0 {
		goto al
	}
	G = l + 1
	goto b
P:
	cc = m.G1
	cd = Fn3859(m, l3, am, b+64, b+56, l2, I, cc+36833)
	a = m.M
	if cd < 0 {
		goto c
	}
	goto B
p:
	if l2 != 2 {
		goto R
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	b7 = m.G1
	b8 = Fn3859(m, l3, am, b+64, b+56, l2, I, b7+36833)
	a = m.M
	if b8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto q
al:
	ch = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ch == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ci == 0 {
		goto T
	}
	av = l + 4
	if av != 2 {
		l = av
		n = n + 16
		goto ak
	}
	goto f
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto C
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, az, cn)
	a = m.M
	if co != 0 {
		goto aq
	}
	i = c
	j = 58
	goto a
C:
	aA = Fn3778(m, Y)
	a = m.M
	if aA != 0 {
		f = aA
		goto r
	}
	i = c
	j = 58
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
W:
	cs = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	d = cs
	goto X
i:
	i = r
	j = 59
	goto a
D:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	i = bQ
	j = bR
	goto a
E:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = 59
	if bO != 0 {
		i = r
		j = bP
		goto a
	}
	bQ = r
	bR = bP
	bS = e
	goto D
h:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK <= 1073741823 {
		goto ar
	}
	i = c
	j = 58
	goto a
g:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if d != 0 {
		goto h
	}
	i = c
	j = 58
	goto a
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto as
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aH, cw)
	a = m.M
	if cx == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aI = Fn3778(m, Z)
	a = m.M
	if aI == 0 {
		goto h
	}
	g = aI
	goto t
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
au:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto G
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	x = aa
	aN = b + 64
	o = ab
	aO = 2
	goto aa
ab:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto av
	}
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aV, cD)
	a = m.M
	if cE == 0 {
		u = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aW = Fn3778(m, ac)
	a = m.M
	if aW == 0 {
		u = k
		goto g
	}
	h = aW
	goto v
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	z = ad
	p = ae
	a1 = b + 64
	a2 = 2
	goto ad
ae:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	q = ag
	B = af
	bb = b + 64
	bc = 3
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[50])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ah, cK)
	a = m.M
	if C == 0 {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		e = C
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
	e = C
K:
	br = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[51])))
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ai, cP)
	a = m.M
	if D == 0 {
		goto aB
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		s = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
	s = D
L:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G28
	if cT == cU {
		goto aC
	}
	t = 0
	bz = b + 68
	E = e
	bA = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bB = Fn3774(m, E, bz, bA)
	a = m.M
	if t == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if bB == 0 {
		goto i
	}
	K = r
	F = bB
	goto ah
aA:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aE
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bp, cM)
	a = m.M
	if cN == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bq = Fn3778(m, ah)
	a = m.M
	if bq == 0 {
		goto i
	}
	e = bq
	goto K
aB:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aF
	}
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bt, cR)
	a = m.M
	if cS == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bu = Fn3778(m, ai)
	a = m.M
	if bu == 0 {
		goto E
	}
	s = bu
	goto L
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	t = ak
	bz = b + 64
	E = aj
	bA = 3
	goto aD
ar:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	bM = 58
	if bL == 0 {
		bQ = c
		bR = bM
		bS = d
		goto D
	}
	i = c
	j = bM
	goto a
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, cC, gc, aX, cD, bH, cE, bI, cF, bJ, gd, ge, bK, cG, bL int32
	var cH, aY, gf, gg, gh, bM, gi, gj, cI, bN, bO, cJ, gk, cK, cL, bP int32
	var Y, Z, gl, gm, gn, gp, cM, P, cN, d, cO, gq, bQ, gr, aj, cP int32
	var cQ, gs, gt, gu, cR, y, gv, gw, bR, bS, cS, cT, cU, cV, cW, ak int32
	var aa, cX, cY, j, cZ, c0, c1, c2, aZ, c3, c4, c5, gx, bT, gy, al int32
	var c6, c7, gz, gA, gB, c8, k, bU, c9, f, bV, da, am, gC, gD, l int32
	var db, dc, dd, de, df, dg, dh, di, gE, gF, dj, dk, dl, a0, dm, gG int32
	var dn, do, gH, bW, a1, a2, a3, dp, a4, n, an, dq, p, q, Q, gI int32
	var gJ, dr, gK, bX, ds, bY, dt, du, bZ, b0, dv, dw, gL, gM, gN, b1 int32
	var dx, dy, dz, dA, dB, dC, gO, gP, ao, ap, dD, dE, b2, b3, dF, dG int32
	var R, B, a5, a6, dH, c, dI, dJ, dK, dL, dM, dN, a7, gQ, gR, gS int32
	var gT, dO, dP, dQ, dR, gU, dS, gV, dT, gW, gX, r, b4, gY, gZ, g0 int32
	var g1, dU, dV, dW, dX, dY, g2, dZ, g3, d0, g4, g5, s, d1, d2, g6 int32
	var g7, d3, v, d4, b5, d5, d6, d7, g8, g9, ha, hb, d8, d9, ea, eb int32
	var ec, ed, b6, ee, ef, eg, ab, eh, b7, ei, ej, ek, el, hc, w, em int32
	var hd, en, he, eo, hf, hg, g, a8, a9, ep, b8, hh, eq, er, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ba, ht, b9, bb, es, t, hu int32
	var hv, hw, u, et, ca, hx, eu, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, bc, z, ev, ew, hJ, hK, hL, cb, cc, cd, ce, ex, ac, ey int32
	var ez, eA, eB, eC, eD, hM, S, eE, hN, hO, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, aq, e, eP, eQ, hP, hQ, eR, eS, bd, eT, hR, eU int32
	var cf, eV, eW, ar, hS, hT, hU, hV, cg, eX, eY, hW, hX, hY, be, eZ int32
	var ch, e0, e1, ci, e2, as, at, e3, e4, o, e5, e6, hZ, cj, C, au int32
	var e7, h0, h1, e8, e9, fa, fb, fc, h, i, fd, fe, ff, fg, h2, h3 int32
	var fh, fi, fj, av, h4, h5, fk, fl, ck, bf, A, fm, h6, cl, h7, cm int32
	var fn, fo, bg, fp, fq, fr, fs, ft, fu, cn, h8, fv, fw, h9, ia, ib int32
	var bh, fx, co, cp, cq, bi, bj, bk, bl, ad, ae, af, ag, ah, ai, fy int32
	var fz, bm, bn, T, bo, bp, fA, fB, fC, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, fD, aw, ax, ay, az, aA, aB, aC, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, aD, aE, aF, aG, aH, aI, aJ, bA, aK, aL, aM, fE int32
	var fF, fG, fH, D, E, F, G, H, I, J, K, L, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, U, V, W, cA, fU, aN, aO, aP int32
	var bB, fV, cB, aQ, aR, aS, aT, fW, fX, X, x, N, O, fY, fZ, f0 int32
	var f1, bC, f2, f3, bD, f4, f5, aU, bE, ic, id, ie, bF, f6, f7, bG int32
	var f8, f9, ga, aV, aW int32
	var ig int64
	_, _, _, _, _ = gh, hV, hY, ib, ie
	gb = m.G0
	b = gb - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cC = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gc
	ig = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ig
	if l3 == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto c
	}
	if aX == 0 {
		goto M
	}
	cD = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 14018
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 18628
	gf = m.G13
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aY+88888, b+48)
	a = m.M
d:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
m:
	ga = m.G1
	Fn4649(m, ga+13989, 155, ga+1526)
	a = m.M
	aV = b
	aW = 0
e:
	m.G0 = aV + 144
	return aW
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF == 0 {
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f6 {
		goto d
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f7
	if f7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE + 14018
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE + 18628
	ic = m.G13
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bE+88888, b+80)
	a = m.M
	goto c
aN:
	aU = Y + 2
	goto b
aO:
	aU = Y + 3
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cN + 1
aP:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cO = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[54])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
	gr = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bQ, gr)
	a = m.M
	if aj == 0 {
		goto aQ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		y = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
	y = aj
O:
	gv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gw = m.G28
	if gv == gw {
		goto aR
	}
	cW = b + 132
	ak = y
	aa = 0
	cX = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	cY = 0
	j = Fn4644(m, ak, cW, cX, cY)
	a = m.M
	if aa == cY {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	aZ = 0
	if j == aZ {
		fU = aZ
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	c5 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[54])))
	bT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[56])))
	gy = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bT, gy)
	a = m.M
	if al == 0 {
		goto aT
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		k = al
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6 + 1
	k = al
S:
	bU = 157
	c9 = 0
	f = m.Env.PyList_New(m, c9)
	a = m.M
	if f != 0 {
		goto aU
	}
	bV = 0
	de = bV
	df = c9
	dg = bV
	dh = bV
aV:
	aw = de
	ax = 0
	ay = df
	az = dg
	aA = bU
	aB = k
	aC = dh
g:
	cr = aw
	cs = ax
	ct = ay
	cu = az
	cv = aA
	cw = 0
	cx = aB
	cy = aC
T:
	cz = 0
	aD = cz
	aE = cr
	aF = cs
	aG = ct
	aH = cu
	aI = cv
	aJ = cw
	bA = cx
	aK = cy
	aL = cz
	aM = cz
aW:
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
U:
	if aK == 0 {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fG {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fH
	if fH != 0 {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = aD
	E = aE
	F = aF
	G = aG
	H = aH
	I = aI
	J = aJ
	K = aL
	L = aM
h:
	if E == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if J == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if D == 0 {
		goto r
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if K == 0 {
		goto s
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto s
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if L == 0 {
		U = G
		V = H
		W = I
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fS {
		U = G
		V = H
		W = I
		goto a
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fT
	if fT != 0 {
		U = G
		V = H
		W = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	U = G
	V = H
	W = I
a:
	aN = j
	aO = U
	aP = V
	bB = W
t:
	fV = m.G1
	Fn4649(m, fV+13989, bB, fV+1526)
	a = m.M
	cB = 0
	if aO == cB {
		X = aN
		x = b
		N = aP
		O = cB
		goto i
	}
	aQ = aN
	aR = aO
	aS = aP
	aT = cB
V:
	fW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fW {
		X = aQ
		x = b
		N = aS
		O = aT
		goto i
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fX
	if fX != 0 {
		X = aQ
		x = b
		N = aS
		O = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	X = aQ
	x = b
	N = aS
	O = aT
i:
	if N == 0 {
		goto u
	}
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto u
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fZ
	if fZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	f0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f0 {
		goto W
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f1
	if f1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if bC == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+116))
	if bD == 0 {
		aV = x
		aW = O
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f4 {
		aV = x
		aW = O
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f5
	if f5 != 0 {
		aV = x
		aW = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aV = x
	aW = O
	goto e
X:
	cI = (2 - l2) & 3
	if cI == 0 {
		bP = l2
		goto aX
	}
	bN = l2
	bO = b + 112 + l2<<2
	cJ = cI
aY:
	gk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if gk == 0 {
		aU = bN
		goto b
	}
	cK = bN + 1
	cL = cJ + -1
	if cL != 0 {
		bN = cK
		bO = bO + 4
		cJ = cL
		goto aY
	}
	bP = cK
aX:
	if uint32(l2+1) < 3 {
		goto f
	}
	Y = bP
	Z = b + 112 + bP<<2
aZ:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gl == 0 {
		aU = Y
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if gm != 0 {
		goto a0
	}
	aU = Y + 1
	goto b
aK:
	bM = 0
	gi = m.G1
	gj = Fn4767(m, l3, cD, b+128, bM, b+112, l2, aX, gi+14018, bM)
	a = m.M
	if gj < bM {
		goto c
	}
	goto X
M:
	if l2 != 2 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	goto f
N:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cF + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = 0
	gd = m.G1
	ge = Fn4767(m, l3, cD, b+128, bJ, b+112, l2, aX, gd+14018, bJ)
	a = m.M
	if ge < bJ {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto X
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cE {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cE + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	goto N
a0:
	gn = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if gn == 0 {
		goto aN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if gp == 0 {
		goto aO
	}
	cM = Y + 4
	if cM != 2 {
		Y = cM
		Z = Z + 16
		goto aZ
	}
	goto f
Q:
	aN = P
	aO = 0
	aP = fU
	bB = 156
	goto t
Y:
	fU = 0
	goto Q
aQ:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto a5
	}
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cQ, gt)
	a = m.M
	if gu == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cR = Fn4652(m, bQ)
	a = m.M
	if cR == 0 {
		goto Y
	}
	y = cR
	goto O
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + 1
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cT + 1
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cW = b + 128
	ak = bR
	aa = bS
	cX = 2
	goto aS
w:
	aN = j
	aO = 0
	aP = cA
	bB = 157
	goto t
aT:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto a8
	}
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, c7, gA)
	a = m.M
	if gB == 0 {
		cA = aZ
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	c8 = Fn4652(m, bT)
	a = m.M
	if c8 == 0 {
		cA = aZ
		goto w
	}
	k = c8
	goto S
a9:
	di = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gE = m.G20
	if di == gE {
		goto ba
	}
	gF = m.G21
	if di != gF {
		goto bb
	}
ba:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if dj <= 1073741823 {
		goto bc
	}
	a4 = 0
	n = l
	an = 0
x:
	dq = 0
	p = dq
	q = dq
	Q = a4
bd:
	if an != 0 {
		goto be
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gJ = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gI != gJ {
		goto bf
	}
	if dr <= Q {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gK+Q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ds < 1073741824 {
		du = ds
		bZ = bX
		goto aa
	}
	b0 = bX
ab:
	e = b0
	eP = Q + 1
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hP = m.G21
	if eQ == hP {
		goto bh
	}
	hQ = m.G20
	if eQ != hQ {
		goto bi
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eR != 2 {
		ar = eR
		goto ac
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eT {
		eU = eS
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eU = hR
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if eV <= 1073741823 {
		e1 = bd
		ci = cf
		e2 = eV
		goto ad
	}
	as = bd
	at = cf
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		h = as
		i = at
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 == 0 {
		fa = as
		fb = e
		fc = at
		goto af
	}
	h = as
	i = at
k:
	if p == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ff {
		goto z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fg
	if fg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G10
	if h2 != h3 {
		goto bk
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fh {
		av = h
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fh + 1
	av = h
ag:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h5 = m.G10
	if h4 != h5 {
		goto bl
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		bf = i
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fk + 1
	bf = i
ah:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto bm
	}
	fm = 0
	ad = fm
	ae = av
	af = i
	ag = h
	ah = bf
	ai = fm
A:
	fy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fy {
		bm = ad
		bn = ae
		T = af
		bo = ah
		bp = ai
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fz
	if fz != 0 {
		bm = ad
		bn = ae
		T = af
		bo = ah
		bp = ai
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	bm = ad
	bn = ae
	T = af
	bo = ah
	bp = ai
B:
	fA = 0
	if T == fA {
		goto C
	}
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fB {
		goto C
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fC
	if fC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bq = bm
	br = f
	bs = bn
	bt = 0
	bu = fA
	bv = 157
	bw = n
	bx = k
	by = bo
	bz = bp
ai:
	fD = 0
	if bx == fD {
		D = bq
		E = br
		F = bs
		G = bt
		H = bu
		I = bv
		J = bw
		K = by
		L = bz
		goto h
	}
	aD = bq
	aE = br
	aF = bs
	aG = bt
	aH = bu
	aI = bv
	aJ = bw
	bA = bx
	aK = fD
	aL = by
	aM = bz
	goto aW
aU:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = da + 1
bn:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	l = m.Env.PyObject_VectorcallMethod(m, gD, b+128, int32(-2147483647), am)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if l != 0 {
		goto a9
	}
	dd = 0
	de = f
	df = am
	dg = dd
	dh = dd
	goto aV
ak:
	if 1073741823 < bW {
		a4 = a1
		n = a2
		an = a3
		goto x
	}
	dp = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		a4 = a1
		n = a2
		an = a3
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a4 = a1
	n = a2
	an = a3
	goto x
bb:
	a0 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a0 != 0 {
		goto bo
	}
	dm = 0
	aw = f
	ax = l
	ay = am
	az = dm
	aA = bU
	aB = k
	aC = dm
	goto g
bc:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	dl = 0
	bW = dk
	a1 = dl
	a2 = l
	a3 = dl
	goto ak
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gG)+112))
	if dn == 0 {
		do = 0
		cr = f
		cs = l
		ct = am
		cu = do
		cv = bU
		cw = a0
		cx = k
		cy = do
		goto T
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = gH
	a1 = -1
	a2 = a0
	a3 = dn
	goto ak
D:
	if p == 0 {
		bm = bi
		bn = bj
		T = q
		bo = bk
		bp = bl
		goto B
	}
	ad = bi
	ae = bj
	af = q
	ag = p
	ah = bk
	ai = bl
	goto A
E:
	bi = co
	bj = 0
	bk = cp
	bl = cq
	goto D
l:
	fx = 0
	bi = fx
	bj = e
	bk = bh
	bl = fx
	goto D
al:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto am
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fu
	if fu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	cn = 0
	h8 = Fn4776(m)
	a = m.M
	if h8 == cn {
		goto bp
	}
	co = C
	cp = cn
	cq = 0
	goto E
an:
	fr = 0
	ad = fp
	ae = fq
	af = i
	ag = h
	ah = fr
	ai = fr
	goto A
bq:
	fp = A
	fq = 0
	goto an
j:
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if p == 0 {
		goto F
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if q == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gP = m.G28
	if gO == gP {
		goto br
	}
	R = k
	B = 0
	a5 = -2147483647
	a6 = b + 132
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	dH = 0
	c = Fn4644(m, R, a6, a5, dH)
	a = m.M
	if B == dH {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto ap
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	a7 = 0
	if c == a7 {
		cA = a7
		goto w
	}
	gQ = m.G11
	if c == gQ {
		goto ar
	}
	gR = m.G12
	if c == gR {
		goto ar
	}
	gS = m.G5
	if c != gS {
		goto bs
	}
ar:
	gT = m.G11
	dP = base.B2i32(c == gT)
bt:
	if dP != 0 {
		goto bu
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + 1
bv:
	if c != 0 {
		aQ = j
		aR = c
		aS = dQ
		aT = d
		goto V
	}
	X = j
	x = b
	N = dQ
	O = d
	goto i
be:
	dv = m.T0[an].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if dv != 0 {
		e = dv
		eP = Q
		goto bg
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto j
	}
	gL = m.G37
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = Fn4684(m, dw, gM)
	a = m.M
	if gN != 0 {
		goto bw
	}
	b1 = 0
	co = b1
	cp = b1
	cq = b1
	goto E
aa:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = du + 1
	b0 = bZ
	goto ab
bf:
	if dr <= Q {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n+16+Q<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dt {
		b0 = bY
		goto ab
	}
	du = dt
	bZ = bY
	goto aa
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
br:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD + 1
bx:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE + 1
by:
	b2 = 2
	b3 = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		R = ao
		B = ap
		a5 = b2
		a6 = b3
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		R = ao
		B = ap
		a5 = b2
		a6 = b3
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	R = ao
	B = ap
	a5 = b2
	a6 = b3
	goto H
bs:
	dO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dO {
		dP = dO
		goto bt
	}
	aN = j
	aO = c
	aP = 0
	bB = 158
	goto t
bu:
	gU = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[58])))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dT == 0 {
		goto bz
	}
	gW = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, d, dS)
	a = m.M
	r = gW
bA:
	b4 = 160
	if r == 0 {
		U = c
		V = a7
		W = b4
		goto a
	}
	gY = m.G11
	if r == gY {
		goto as
	}
	gZ = m.G12
	if r == gZ {
		goto as
	}
	g0 = m.G5
	if r != g0 {
		goto bB
	}
as:
	g1 = m.G11
	dW = base.B2i32(r == g1)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto at
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	if dW == 0 {
		goto au
	}
	g2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[58])))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if d0 == 0 {
		goto bD
	}
	g4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	s = g4
bE:
	if s == 0 {
		U = c
		V = a7
		W = b4
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d1 + 1
bF:
	d2 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	d3 = 0
	v = m.Env.PyObject_VectorcallMethod(m, g7, b+128, int32(-2147483646), d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto J
	}
	b5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		d6 = b5
		goto bG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5
bG:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if v == 0 {
		U = c
		V = d3
		W = b4
		goto a
	}
	g8 = m.G11
	if v == g8 {
		goto av
	}
	g9 = m.G12
	if v == g9 {
		goto av
	}
	ha = m.G5
	if v != ha {
		goto bH
	}
av:
	hb = m.G11
	ea = base.B2i32(v == hb)
bI:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	if ea != 0 {
		goto au
	}
	ed = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[59])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= ee {
		w = b6
		goto ax
	}
	ej = ed + 795600
	ek = ee
	el = b6
bJ:
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	hc = *(*int32)(unsafe.Add(a, uint32(ej)))
	w = hc
ax:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bK:
	hd = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[58])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if eo == 0 {
		goto bL
	}
	hf = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	g = hf
bM:
	a8 = 161
	a9 = 0
	if g != 0 {
		goto bN
	}
	ep = 0
	aw = ep
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = ep
	goto g
bz:
	gX = m.Env.PyObject_GetAttr(m, d, dS)
	a = m.M
	r = gX
	goto bA
au:
	eh = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[61])))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		w = b7
		goto ax
	}
	ej = eh + 795552
	ek = ei
	el = b7
	goto bJ
ay:
	ab = 0
	bq = ab
	br = ab
	bs = ab
	bt = c
	bu = ab
	bv = 160
	bw = ab
	bx = ef
	by = eg
	bz = ab
	goto ai
bB:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dV < dU {
		ef = r
		eg = dU
		goto ay
	}
	dW = dV
	goto bC
bD:
	g5 = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	s = g5
	goto bE
bH:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if d9 < d8 {
		ef = v
		eg = d8
		goto ay
	}
	ea = d9
	goto bI
bL:
	hg = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	g = hg
	goto bM
bN:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hh = m.G10
	if b8 != hh {
		goto bO
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if eq <= 1073741823 {
		goto bP
	}
	t = g
K:
	hu = m.G5
	if w != hu {
		u = w
		goto bQ
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[62])))
	u = hw
bQ:
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < et {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = et + 1
bR:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = m.G10
	if ca != hx {
		goto bS
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		z = c
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eu + 1
	z = c
az:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	ev = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	ew = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	hJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cb = 25
	cc = 31
	cd = 2
	ce = 7
	ex = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ac = Fn4774(m, b+128, 3, hJ+hK+hL, ew<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ew)>>(uint(cd)%32))&ce|(ev<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ev)>>(uint(cd)%32))&ce)|(ex<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ex)>>(uint(cd)%32))&ce))
	a = m.M
	if ac != 0 {
		goto bT
	}
	cr = t
	cs = a9
	ct = c
	cu = w
	cv = a8
	cw = z
	cx = d
	cy = u
	goto T
aA:
	if 1073741823 < b9 {
		t = bb
		goto K
	}
	es = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		t = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = bb
	goto K
bO:
	hi = m.G26
	if b8 != hi {
		goto bU
	}
	hj = m.G26
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ba = hl
aB:
	if ba != 0 {
		goto bV
	}
	aw = 0
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = g
	goto g
bP:
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	b9 = er
	bb = g
	goto aA
bU:
	hm = m.G27
	if b8 == hm {
		hn = m.G27
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ba = hp
		goto aB
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[63])))
	hs = m.Env.PyObject_Format(m, g, hr)
	a = m.M
	ba = hs
	goto aB
bV:
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = ht
	bb = ba
	goto aA
bS:
	hy = m.G26
	if ca != hy {
		goto bW
	}
	hz = m.G26
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+44))
	hB = m.T0[hA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bc = hB
aC:
	if bc != 0 {
		z = bc
		goto az
	}
	aw = t
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = u
	goto g
bW:
	hC = m.G27
	if ca == hC {
		hD = m.G27
		hE = *(*int32)(unsafe.Add(a, uint32(hD)+44))
		hF = m.T0[hE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bc = hF
		goto aC
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[63])))
	hI = m.Env.PyObject_Format(m, c, hH)
	a = m.M
	bc = hI
	goto aC
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hM = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[64])))
	if S != 0 {
		goto bX
	}
	eN = ac
	eO = d
bY:
	aq = 0
	bq = eN
	br = aq
	bs = aq
	bt = c
	bu = w
	bv = 161
	bw = aq
	bx = eO
	by = aq
	bz = aq
	goto ai
bZ:
	aQ = j
	aR = c
	aS = w
	aT = eF
	goto V
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eE + 1
b0:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[65])))
	eF = m.Env.PyObject_VectorcallMethod(m, hO, b+120, int32(-2147483647), S)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	if eF != 0 {
		goto bZ
	}
	eM = 0
	eN = eM
	eO = eM
	goto bY
af:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	h = fa
	i = fc
	goto k
bi:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto b1
	}
	bh = 0
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(ci))) = e2 + 1
	as = e1
	at = ci
	goto ae
b2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eZ + 1
b3:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= e0 {
		as = be
		at = ch
		goto ae
	}
	e1 = be
	ci = ch
	e2 = e0
	goto ad
ac:
	if ar < 3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hS = m.G1
	hT = m.G38
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+88972, b)
	a = m.M
	bh = 0
	goto l
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eW == 2 {
		goto b2
	}
	ar = eW
	goto ac
b4:
	cg = 0
	if ar < cg {
		bh = cg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	eX = m.G1
	if ar == 1 {
		goto b5
	}
	eY = 18628
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX + eY
	hW = m.G38
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, eX+37992, b+16)
	a = m.M
	bh = cg
	goto l
b5:
	eY = 89434
	goto b6
b1:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hZ)+112))
	C = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C == 0 {
		fs = 0
		goto al
	}
	au = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if au == 0 {
		fs = 1
		goto al
	}
	e7 = 0
	h0 = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	h1 = Fn4773(m, h0, 2)
	a = m.M
	if !(e7 <= h1) {
		bi = C
		bj = e7
		bk = au
		bl = o
		goto D
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		h = C
		i = au
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	if e9 != 0 {
		h = C
		i = au
		goto k
	}
	fa = C
	fb = o
	fc = au
	goto af
bk:
	fi = m.Env.PyObject_Str(m, h)
	a = m.M
	if fi != 0 {
		av = fi
		goto ag
	}
	fj = 0
	fp = fj
	fq = fj
	goto an
bl:
	fl = m.Env.PyObject_Str(m, i)
	a = m.M
	if fl != 0 {
		bf = fl
		goto ah
	}
	ck = 0
	ad = ck
	ae = av
	af = i
	ag = h
	ah = ck
	ai = ck
	goto A
bm:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = av
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h6 <= cl {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cl + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+cl<<2))) = A
	bg = 0
L:
	if bg == 0 {
		p = h
		q = i
		Q = eP
		goto bd
	}
	goto bq
b7:
	cm = m.Env.PyList_Append(m, f, A)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		bg = cm
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		bg = cm
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bg = cm
	goto L
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs
	fv = m.G1
	if C != 0 {
		goto b8
	}
	fw = 18628
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv + fw
	h9 = m.G38
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fv+37992, b+32)
	a = m.M
	co = C
	cp = cn
	cq = 0
	goto E
b8:
	fw = 89434
	goto b9
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, eX, b, d, eY, eZ, bq, e0, e1, e2, ay, br, e3, e4, bs, e5 int32
	var e6, e7, f, bt, e8, U, e9, fa, az, fb, fc, fd, fe, s, ff, fg int32
	var fh, fi, fj, aA, bu, bv, bw, bx, fk, V, fl, fm, aB, fn, fo, fp int32
	var t, fq, fr, fs, ft, fu, aC, by, bz, bA, fv, W, bB, bC, bD, bE int32
	var aD, bF, fw, fx, bG, fy, fz, fA, e, fB, X, fC, fD, aE, fE, fF int32
	var fG, fH, bH, u, fI, fJ, fK, fL, fM, aF, bI, bJ, bK, bL, fN, Y int32
	var fO, fP, aG, fQ, fR, fS, bM, v, fT, fU, fV, fW, fX, aH, bN, bO int32
	var bP, fY, Z, bQ, bR, L, bS, fZ, f0, f1, f2, f3, aa, bT, bU, bV int32
	var bW, bX, bY, aI, bZ, b0, au, b1, b2, b3, b4, b5, f4, aJ, f5, ab int32
	var b6, b7, f6, f7, f8, b8, w, f9, ga, aK, aL, b9, ca, cb, cc, E int32
	var N, cd, ce, gb, gc, F, cf, ac, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, gd, cp, ge, cq, gf, gg, p, gh, gi, gj, gk, cr, cs, ct, cu int32
	var cv, cw, gl, aM, gm, ad, cx, cy, gn, gp, gq, cz, q, cA, av, cB int32
	var gr, gs, gt, aN, cC, gu, gv, gw, gx, cD, aO, gy, cE, gz, gA, G int32
	var cF, cG, cH, cI, cJ, gB, cK, aP, gC, cL, gD, gE, j, cM, gF, gG int32
	var cN, gH, gI, cO, cP, cQ, gJ, cR, aQ, gK, cS, gL, cT, cU, gM, cV int32
	var aR, gN, cW, gO, gP, aS, gQ, aT, aU, ae, cX, gR, cY, gS, gT, H int32
	var cZ, gU, gV, c0, c1, c2, c3, aV, c4, c5, gW, gX, B, gY, gZ, aW int32
	var aX, c6, c7, c8, c9, O, aw, da, db, g0, dc, g1, I, dd, af, de int32
	var df, dg, dh, di, dj, dk, aY, aZ, a0, g, h, i, dl, dm, dn, g2 int32
	var C, g3, g4, a1, a2, do, dp, dq, dr, a3, ds, ag, dt, g5, g6, g7 int32
	var ah, du, dv, dw, dx, dy, dz, a4, dA, dB, dC, dD, dE, g8, P, Q int32
	var ai, aj, dF, dG, x, g9, ha, a5, a6, dH, dI, dJ, dK, J, R, dL int32
	var dM, a7, hb, hc, K, dN, D, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var ak, al, am, an, dX, dY, dZ, d0, d1, d2, hd, he, a8, a9, d3, d4 int32
	var d5, d6, ba, ao, d7, d8, hf, hg, hh, ap, d9, ea, eb, ec, ed, ee int32
	var bb, ef, eg, eh, ei, hi, c, hj, aq, bc, hk, k, hl, l, hm, hn int32
	var ho, hp, ej, hq, ek, bd, el, be, bf, em, en, bg, eo, hr, ar, ep int32
	var bh, bi, eq, hs, er, bj, S, ht, hu, hv, ax, bk, es, bl, et, hw int32
	var eu, bm, ev, hx, ew, as, bn, hy, bo, hz, n, ex, ey, hA, ez, o int32
	var eA, r, eB, eC, eD, eE, at, eF, eG, eH, eI, y, z, A, eJ, eK int32
	var eL, eM, eN, eO, eP, hB, hC, T, eQ, eR, hD, hE, eS, eT, eU, eV int32
	var hF, eW int32
	bp = 0
	eX = m.G0
	b = eX - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eY {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	default:
		eW = bp
	}
aL:
	m.G0 = b + 48
	return eW
k:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eW = hF
	goto aL
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6076(m, l0)
	a = m.M
	goto k
a:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hj == 0 {
		goto d
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if bc != 0 {
		goto aM
	}
	k = 0
aN:
	hl = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(hl)))
	if k == l {
		n = bc
		goto aO
	}
	hm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < hn {
		goto x
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ho&64 == 0 {
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(hp)+84))
	if -1 < ej {
		goto I
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if hq&64 == 0 {
		goto I
	}
	ek = 1
	if k == l {
		ar = ek
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bd == 0 {
		goto aP
	}
	el = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if 1 <= el {
		goto aQ
	}
	ep = 0
aR:
	bo = ep
J:
	if bo == 0 {
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	n = hz
aO:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = ex
	if n != 0 {
		goto aS
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	hA = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	y = hA
	z = ez
	A = ex
g:
	if y == 0 {
		goto y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eL {
		goto z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eM
	if eM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if z == 0 {
		goto A
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eN {
		goto A
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eO
	if eO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eP + 33445
	hB = m.G6
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	T = m.Env.PyObject_CallFunction(m, hC, eP+18628, b)
	a = m.M
	if T != 0 {
		goto aT
	}
	if n == 0 {
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR == 0 {
		eU = n
		goto K
	}
e:
	eV = m.G1
	Fn6067(m, eV+79869, c, eV+854)
	a = m.M
	goto d
aU:
	Fn6086(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
l:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		goto d
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = ei + 1
	goto d
aV:
	hd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	he = m.G28
	if hd == he {
		goto aW
	}
	ba = 0
	ao = D
	d7 = b + 16 | 4
	d8 = -2147483645
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	hf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hg
	ap = Fn6093(m, ao, d7, d8)
	a = m.M
	Fn6055(m, ba)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	eb = 14
	if ap == 0 {
		c = eb
		goto a
	}
	ec = Fn6163(m, l0, ap, b+44)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ed {
		goto M
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ee
	if ee != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if ec == 1 {
		goto aU
	}
	if ec != 0 {
		c = eb
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ef = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ef {
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eg
	if eg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto l
N:
	if ak == 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if an == 0 {
		c = am
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d1 {
		c = am
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d2
	if d2 != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	c = am
	goto a
D:
	g9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ha = m.G28
	if g9 == ha {
		goto aY
	}
	J = 0
	R = x
	dL = b + 20
	dM = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	a7 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hc
	K = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[68])))
	if K == 0 {
		dV = J
		dW = R
		goto a0
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dN + 1
a1:
	D = m.Env.PyObject_Vectorcall(m, R, dL, dM, K)
	a = m.M
	if J == 0 {
		goto E
	}
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto E
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dQ {
		goto O
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dR
	if dR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	dS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dS {
		goto P
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dT
	if dT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if D != 0 {
		goto aV
	}
	dU = 0
	dV = dU
	dW = dU
a0:
	ak = dV
	al = 0
	am = 14
	an = dW
	goto N
F:
	dF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dF {
		c = aj
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dG
	if dG != 0 {
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	c = aj
	goto a
h:
	if P == 0 {
		c = Q
		goto a
	}
	ai = P
	aj = Q
	goto F
c:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < dE {
		goto d
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = dE + 1
	goto d
Q:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dn {
		C = af
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dn + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = g2
a3:
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g4 = m.G28
	if g3 == g4 {
		goto a4
	}
	a3 = 0
	ds = b + 16 | 4
	ag = C
	dt = -2147483645
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g6
	ah = Fn6093(m, ag, ds, dt)
	a = m.M
	Fn6055(m, a3)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < du {
		goto R
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	dw = 20
	if ah == 0 {
		c = dw
		goto a
	}
	dx = Fn6163(m, l0, ah, b+44)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dy {
		goto S
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	if dx == 1 {
		goto a6
	}
	if dx != 0 {
		c = dw
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dA {
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dB
	if dB == 0 {
		dC = a4
		goto Q
	}
	goto c
b:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		P = g
		Q = i
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		P = g
		Q = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	P = g
	Q = i
	goto h
m:
	b5 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[69])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[70])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aJ, f5)
	a = m.M
	if ab == 0 {
		goto a7
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		w = ab
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6 + 1
	w = ab
T:
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = m.G28
	if f9 == ga {
		goto a8
	}
	E = 0
	N = w
	cd = b + 20
	ce = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	gb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	gc = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[71])))
	if F == 0 {
		cn = E
		co = N
		goto ba
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cf + 1
bb:
	ac = m.Env.PyObject_Vectorcall(m, N, cd, ce, F)
	a = m.M
	if E == 0 {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	if ac != 0 {
		goto bc
	}
	cm = 0
	cn = cm
	co = cm
ba:
	ak = cn
	al = co
	am = 12
	an = 0
	goto N
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto m
W:
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bS + 1
bd:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f0
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	aa = m.Env.PyObject_VectorcallMethod(m, f3, b+16, int32(-2147483644), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	bV = 22
	if aa == 0 {
		c = bV
		goto a
	}
	bW = Fn6163(m, l0, aa, b+44)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto Y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	if bW == 1 {
		goto be
	}
	if bW != 0 {
		c = bV
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bZ {
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0
	if b0 != 0 {
		goto c
	}
	dC = aI
	goto Q
o:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fw = m.G9
	fx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[73])))
	if bF == fw {
		goto bf
	}
	fy = m.G22
	if bF != fy {
		goto bg
	}
bf:
	fz = Fn6162(m, aD, bG)
	a = m.M
	e = fz
bh:
	if e == 0 {
		c = bt
		goto a
	}
	fB = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[74])))
	fC = m.G5
	if X != fC {
		goto bi
	}
	fD = m.G5
	if e != fD {
		goto p
	}
	goto n
q:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto o
Z:
	g = 0
	h = f
	i = 11
	goto b
aa:
	if bx != 0 {
		goto q
	}
	fk = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[75])))
	fl = m.G5
	if V != fl {
		goto bj
	}
	fm = m.G5
	if f != fm {
		goto r
	}
	W = 1
s:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	if W == 0 {
		goto W
	}
	goto o
t:
	s = m.Env.PyObject_RichCompare(m, f, U, int32(2))
	a = m.M
	if s == 0 {
		goto Z
	}
	ff = m.G11
	if s == ff {
		goto ac
	}
	fg = m.G12
	if s == fg {
		goto ac
	}
	fh = m.G5
	if s != fh {
		goto bk
	}
ac:
	fi = m.G11
	aA = base.B2i32(s == fi)
bl:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto ad
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	bw = 0
	if bw <= aA {
		bx = aA
		goto aa
	}
	g = bw
	h = f
	i = 11
	goto b
aK:
	if l2 != 0 {
		goto c
	}
	c = 22
	goto a
aJ:
	if l2 != 0 {
		goto c
	}
	c = 20
	goto a
aI:
	if l2 != 0 {
		goto l
	}
	c = 14
	goto a
aH:
	eZ = m.G5
	if l2 == eZ {
		goto bm
	}
	bq = 10
	if l2 == 0 {
		c = bq
		goto a
	}
	e0 = m.G1
	e1 = m.G13
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.Env.PyErr_SetString(m, e2, e0+48817)
	a = m.M
	c = bq
	goto a
bm:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e3 = m.G9
	e4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[76])))
	if br == e3 {
		goto bn
	}
	e5 = m.G22
	if br != e5 {
		goto bo
	}
bn:
	e6 = Fn6162(m, ay, bs)
	a = m.M
	f = e6
bp:
	bt = 11
	if f == 0 {
		c = bt
		goto a
	}
	e8 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[74])))
	e9 = m.G5
	if U != e9 {
		goto bq
	}
	fa = m.G5
	if f != fa {
		goto t
	}
	goto q
bo:
	e7 = m.Env.PyObject_GetItem(m, ay, bs)
	a = m.M
	f = e7
	goto bp
bq:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = m.G27
	if az == fb {
		goto t
	}
	fc = m.G26
	if az != fc {
		goto br
	}
	if f == U {
		goto q
	}
	goto t
br:
	fd = m.G10
	if az != fd {
		goto t
	}
	if f == U {
		goto q
	}
	fe = m.Env.PyUnicode_Equal(m, f, U)
	a = m.M
	bx = base.B2i32(fe != 0)
	goto aa
bk:
	fj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aA = fj
	goto bl
bs:
	fv = m.Env.PyUnicode_Equal(m, f, V)
	a = m.M
	W = base.B2i32(fv != 0)
	goto s
r:
	t = m.Env.PyObject_RichCompare(m, f, V, int32(2))
	a = m.M
	if t == 0 {
		goto Z
	}
	fq = m.G11
	if t == fq {
		goto ae
	}
	fr = m.G12
	if t == fr {
		goto ae
	}
	fs = m.G5
	if t != fs {
		goto bt
	}
ae:
	ft = m.G11
	aC = base.B2i32(t == ft)
bu:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto af
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	bA = 0
	if bA <= aC {
		W = aC
		goto s
	}
	g = bA
	h = f
	i = 11
	goto b
bj:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fn = m.G27
	if aB == fn {
		goto r
	}
	fo = m.G26
	if aB != fo {
		goto bv
	}
	if f != V {
		goto r
	}
	W = 1
	goto s
bv:
	fp = m.G10
	if aB != fp {
		goto r
	}
	if f != V {
		goto bs
	}
	W = 1
	goto s
bt:
	fu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aC = fu
	goto bu
bg:
	fA = m.Env.PyObject_GetItem(m, aD, bG)
	a = m.M
	e = fA
	goto bh
ag:
	if bL != 0 {
		goto n
	}
	fN = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[77])))
	fO = m.G5
	if Y != fO {
		goto bw
	}
	fP = m.G5
	if e != fP {
		goto u
	}
	Z = 1
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto ah
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if Z != 0 {
		goto m
	}
	goto W
p:
	bH = 11
	u = m.Env.PyObject_RichCompare(m, e, X, int32(2))
	a = m.M
	if u != 0 {
		goto bx
	}
	g = 0
	h = e
	i = bH
	goto b
bi:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fE = m.G27
	if aE == fE {
		goto p
	}
	fF = m.G26
	if aE != fF {
		goto by
	}
	if e == X {
		goto n
	}
	goto p
by:
	fG = m.G10
	if aE != fG {
		goto p
	}
	if e == X {
		goto n
	}
	fH = m.Env.PyUnicode_Equal(m, e, X)
	a = m.M
	bL = base.B2i32(fH != 0)
	goto ag
bx:
	fI = m.G11
	if u == fI {
		goto ai
	}
	fJ = m.G12
	if u == fJ {
		goto ai
	}
	fK = m.G5
	if u != fK {
		goto bz
	}
ai:
	fL = m.G11
	aF = base.B2i32(u == fL)
bA:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto aj
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	bK = 0
	if aF < bK {
		g = bK
		h = e
		i = bH
		goto b
	}
	bL = aF
	goto ag
bz:
	fM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aF = fM
	goto bA
bB:
	fY = m.Env.PyUnicode_Equal(m, e, Y)
	a = m.M
	Z = base.B2i32(fY != 0)
	goto v
u:
	bM = 11
	v = m.Env.PyObject_RichCompare(m, e, Y, int32(2))
	a = m.M
	if v != 0 {
		goto bC
	}
	g = 0
	h = e
	i = bM
	goto b
bw:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = m.G27
	if aG == fQ {
		goto u
	}
	fR = m.G26
	if aG != fR {
		goto bD
	}
	if e != Y {
		goto u
	}
	Z = 1
	goto v
bD:
	fS = m.G10
	if aG != fS {
		goto u
	}
	if e != Y {
		goto bB
	}
	Z = 1
	goto v
bC:
	fT = m.G11
	if v == fT {
		goto ak
	}
	fU = m.G12
	if v == fU {
		goto ak
	}
	fV = m.G5
	if v != fV {
		goto bE
	}
ak:
	fW = m.G11
	aH = base.B2i32(v == fW)
bF:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto al
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	bP = 0
	if bP <= aH {
		Z = aH
		goto v
	}
	g = bP
	h = e
	i = bM
	goto b
bE:
	fX = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = fX
	goto bF
be:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto H
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b2
	if b2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto k
a7:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto am
	}
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b7, f7)
	a = m.M
	if f8 != 0 {
		goto bG
	}
	c = 12
	goto a
am:
	b8 = Fn6108(m, aJ)
	a = m.M
	if b8 != 0 {
		w = b8
		goto T
	}
	c = 12
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
a8:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9 + 1
bH:
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
bI:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	E = aL
	N = aK
	cd = b + 16
	ce = 1
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ac
	gd = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[78])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cq == 0 {
		goto bJ
	}
	gf = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, ac, cp)
	a = m.M
	p = gf
bK:
	if p != 0 {
		goto bL
	}
	c = 13
	goto a
bJ:
	gg = m.Env.PyObject_GetAttr(m, ac, cp)
	a = m.M
	p = gg
	goto bK
bL:
	gh = m.G11
	if p == gh {
		goto ao
	}
	gi = m.G12
	if p == gi {
		goto ao
	}
	gj = m.G5
	if p != gj {
		goto bM
	}
ao:
	gk = m.G11
	ct = base.B2i32(p == gk)
bN:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto ap
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if ct != 0 {
		goto bO
	}
	cw = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[69])))
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[79])))
	gm = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gl, aM, gm)
	a = m.M
	if ad == 0 {
		goto bP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		x = ad
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx + 1
	x = ad
	goto D
aq:
	if aZ == 0 {
		P = aY
		Q = a0
		goto h
	}
	g = aY
	h = aZ
	i = a0
	goto b
bM:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cr <= cs {
		ct = cs
		goto bN
	}
	aY = cr
	aZ = p
	a0 = 13
	goto aq
bO:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto bQ
	}
	c = 16
	goto a
bP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ar
	}
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cy, gp)
	a = m.M
	if gq != 0 {
		goto bR
	}
	c = 14
	goto a
ar:
	cz = Fn6108(m, aM)
	a = m.M
	if cz != 0 {
		x = cz
		goto D
	}
	c = 14
	goto a
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bQ:
	cA = 0
	av = 16
	cB = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[74])))
	gs = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[80])))
	gt = m.Env.PyDict_SetItem(m, q, gr, gs)
	a = m.M
	if gt < cA {
		g = cA
		h = q
		i = av
		goto b
	}
	aN = 0
	cC = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[77])))
	gv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[81])))
	gw = m.Env.PyDict_SetItem(m, q, gu, gv)
	a = m.M
	if gw < aN {
		g = aN
		h = q
		i = av
		goto b
	}
	gx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[73])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gy = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cE == 0 {
		goto bS
	}
	gz = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, aO, cD)
	a = m.M
	G = gz
bT:
	if G == 0 {
		g = aN
		h = q
		i = av
		goto b
	}
	cF = Fn6162(m, q, G)
	a = m.M
	if cF != 0 {
		goto bU
	}
	g = G
	h = q
	i = av
	goto b
bS:
	gA = m.Env.PyObject_GetAttr(m, aO, cD)
	a = m.M
	G = gA
	goto bT
bU:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto as
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto at
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cF
	gB = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[82])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cL == 0 {
		goto bV
	}
	gD = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, aP, cK)
	a = m.M
	j = gD
bW:
	if j != 0 {
		goto bX
	}
	c = 17
	goto a
bV:
	gE = m.Env.PyObject_GetAttr(m, aP, cK)
	a = m.M
	j = gE
	goto bW
bX:
	cM = 17
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[83])))
	cN = Fn6164(m, j, gG, 80)
	a = m.M
	if cN < 0 {
		ai = j
		aj = cM
		goto F
	}
	if cN != 0 {
		goto bY
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[84])))
	cO = Fn6164(m, j, gI, 443)
	a = m.M
	if cO < 0 {
		ai = j
		aj = cM
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto au
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	if cO != 0 {
		goto w
	}
	gJ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[78])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cS == 0 {
		goto bZ
	}
	gL = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, aQ, cR)
	a = m.M
	aT = gL
b0:
	if aT != 0 {
		aU = aT
		goto av
	}
	c = 17
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	ae = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cX {
		cY = aU
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cX + 1
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cY = gR
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cY
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gS
	gT = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[85])))
	if H == 0 {
		c3 = ae
		goto b2
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ + 1
b3:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[86])))
	c0 = m.Env.PyObject_VectorcallMethod(m, gV, b+16, int32(-2147483647), H)
	a = m.M
	Fn6055(m, ae)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c1 {
		goto aw
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	if c2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	if c0 != 0 {
		goto b4
	}
	c3 = 0
b2:
	P = c3
	Q = 18
	goto h
bZ:
	gQ = m.Env.PyObject_GetAttr(m, aQ, cR)
	a = m.M
	aT = gQ
	goto b0
w:
	gM = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[87])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cW == 0 {
		goto b5
	}
	gO = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, aR, cV)
	a = m.M
	aS = gO
b6:
	if aS != 0 {
		aU = aS
		goto av
	}
	c = 17
	goto a
bY:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto w
b5:
	gP = m.Env.PyObject_GetAttr(m, aR, cV)
	a = m.M
	aS = gP
	goto b6
b4:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c0
	c4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c4 {
		goto ax
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c5
	if c5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[88])))
	B = Fn6165(m, gX)
	a = m.M
	if B == 0 {
		c = 19
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gZ = m.G28
	if gY == gZ {
		goto b7
	}
	O = B
	aw = 0
	da = b + 20
	db = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	dc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	I = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[68])))
	if I == 0 {
		dj = O
		dk = aw
		goto b9
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dd + 1
ca:
	af = m.Env.PyObject_Vectorcall(m, O, da, db, I)
	a = m.M
	Fn6055(m, aw)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dg {
		goto az
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dh
	if dh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	if af != 0 {
		goto a2
	}
	di = 0
	dj = di
	dk = di
b9:
	aY = dj
	aZ = dk
	a0 = 19
	goto aq
b7:
	aW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c6 + 1
cb:
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7 + 1
cc:
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto aA
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	O = aW
	aw = aX
	da = b + 16
	db = 2
	goto b8
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
cd:
	dp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dp {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dp + 1
ce:
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto aB
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	a3 = a2
	ds = b + 16
	ag = a1
	dt = 4
	goto a5
a6:
	Fn6086(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
aY:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dH {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dH + 1
cf:
	dI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dI {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dI + 1
cg:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dJ {
		goto aC
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dK
	if dK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	J = a6
	R = a5
	dL = b + 16
	dM = 2
	goto aZ
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d3 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = d3 + 1
ch:
	d4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d4 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d4 + 1
ci:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto aD
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	ba = a9
	ao = a8
	d7 = b + 16
	d8 = 4
	goto aX
aM:
	hk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	k = hk
	goto aN
x:
	hy = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	bo = hy
	goto J
I:
	if ej&67108864 == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= bh {
		goto cj
	}
	bn = 0
aE:
	bo = bn
	goto J
f:
	ep = ar
	goto aR
aP:
	bg = k
ck:
	if bg == 0 {
		goto cl
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if eo != l {
		bg = eo
		goto ck
	}
	ar = ek
	goto f
aQ:
	be = bd + 16
	bf = el + -1
cm:
	em = *(*int32)(unsafe.Add(a, uint32(be)))
	en = base.B2i32(em == l)
	if em == l {
		ar = en
		goto f
	}
	if bf != 0 {
		be = be + 4
		bf = bf + -1
		goto cm
	}
	ar = en
	goto f
cl:
	hr = m.G18
	ar = base.B2i32(l == hr)
	goto f
cj:
	bi = l + 16
	eq = bh
cn:
	hs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if k == hs {
		goto co
	}
	er = eq + -1
	if er != 0 {
		bi = bi + 4
		eq = er
		goto cn
	}
	bj = 0
cp:
	S = *(*int32)(unsafe.Add(a, uint32(l+16+bj<<2)))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+84))
	if -1 < hu {
		goto i
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if hv&64 == 0 {
		goto i
	}
	ax = 1
	if k == S {
		as = ax
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bk == 0 {
		goto cq
	}
	es = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if es < 1 {
		goto i
	}
	bl = bk + 16
	et = es
cr:
	hw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hw == S {
		as = ax
		goto j
	}
	eu = et + -1
	if eu == 0 {
		goto i
	}
	bl = bl + 4
	et = eu
	goto cr
co:
	bn = 1
	goto aE
j:
	bn = as
	goto aE
cs:
	as = 0
	goto j
i:
	ew = bj + 1
	if ew != bh {
		bj = ew
		goto cp
	}
	goto cs
cq:
	bm = k
ct:
	if bm == 0 {
		goto cu
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if ev != S {
		bm = ev
		goto ct
	}
	as = ax
	goto j
cu:
	hx = m.G18
	if S == hx {
		as = ax
		goto j
	}
	goto i
aS:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eA + 1
cv:
	r = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	if r == 0 {
		goto aF
	}
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eB + 1
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eC {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eC + 1
cw:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eD + 1
cx:
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	at = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if r == 0 {
		y = at
		z = 0
		A = o
		goto g
	}
cy:
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		y = at
		z = r
		A = o
		goto g
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		y = at
		z = r
		A = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = at
	z = r
	A = o
	goto g
aG:
	if r != 0 {
		goto cy
	}
	y = at
	z = 0
	A = o
	goto g
K:
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	goto e
aT:
	m.Env.PyException_SetCause(m, T, n)
	a = m.M
	hD = m.G6
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetObject(m, hE, T)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto e
	}
	eU = T
	goto K
}
func Fn6571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fu, b, ca, fv, aX, cb, bw, cc, bx, cd, by, fw, fx, bz, ce, bA int32
	var cf, aY, fy, fz, fA, bB, fB, fC, cg, bC, bD, ch, fD, ci, cj, bE int32
	var aw, ax, fE, fF, fG, fH, ck, j, k, cl, cm, fI, fJ, cn, fK, fL int32
	var fM, l, fN, aI, fO, fP, bF, fQ, fR, fS, s, fT, fU, fV, fW, fX int32
	var bG, co, cp, cq, cr, cs, fY, aJ, ct, cu, cv, cw, cx, fZ, bH, f0 int32
	var aK, cy, cz, f1, f2, f3, cA, bI, x, f4, f5, aZ, a0, cB, cC, cD int32
	var cE, ay, cF, aL, cG, cH, e, cI, cJ, bJ, cK, cL, cM, cN, f6, cO int32
	var f7, cP, f8, f9, n, cQ, ga, gb, c, cR, bK, cS, cT, cU, bL, gc int32
	var gd, ge, gf, cV, cW, cX, cY, bM, gg, gh, d, cZ, c0, c1, gi, c2 int32
	var gj, gk, gl, gm, c3, gn, gp, c4, gq, c5, c6, c7, c8, U, c9, da int32
	var gr, gs, bN, bO, db, dc, gt, a1, a2, aM, bP, bQ, t, dd, de, az int32
	var f, g, bR, gu, y, df, dg, dh, aN, di, dj, dk, gv, dl, gw, dm int32
	var gx, gy, q, bS, dn, do, dp, dq, gz, gA, gB, gC, o, dr, ds, dt int32
	var du, gD, gE, aA, dv, bT, dw, dx, dy, dz, gF, dA, dB, dC, dD, dE int32
	var dF, dG, bU, aO, dH, gG, gH, aP, dI, dJ, dK, dL, dM, a3, gI, h int32
	var dN, dO, dP, gJ, gK, bV, a4, dQ, dR, dS, dT, i, gL, dU, gM, dV int32
	var gN, gO, V, bW, dW, dX, gP, gQ, gR, dY, dZ, d0, gS, gT, gU, gV int32
	var d1, gW, d2, gX, gY, p, d3, gZ, g0, g1, g2, d4, d5, d6, d7, d8 int32
	var d9, g3, g4, ea, g5, g6, g7, z, g8, eb, g9, ec, ha, hb, W, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, hc, hd, A, he, en, hf, eo int32
	var hg, hh, a5, ep, eq, a6, er, es, hi, hj, B, hk, et, hl, eu, hm int32
	var hn, a7, ev, ew, a8, ex, ey, ez, eA, eB, a9, eC, eD, aB, aC, eE int32
	var ho, bX, hp, aQ, eF, eG, hq, hr, hs, eH, u, ht, eI, hu, eJ, hv int32
	var hw, aR, ba, eK, eL, eM, eN, bY, eO, eP, eQ, eR, eS, aS, aT, bb int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, C, D, r, E, F, G int32
	var H, I, J, K, L, eT, eU, aU, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var eV, eW, b7, aD, aE, aF, aG, bc, bd, be, bf, bg, b8, ah, ai, aj int32
	var ak, al, am, an, ao, eX, v, ap, aq, ar, as, at, aH, au, av, w int32
	var bh, eY, eZ, bi, e0, e1, e2, e3, e4, e5, e6, b9, bj, bk, bl, bm int32
	var bn, bo, bp, bq, e7, e8, N, O, P, Q, R, S, T, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, br, fl, fm, bs, fn, fo, aV int32
	var bt, hx, hy, hz, bu, fp, fq, bv, fr, fs, ft, aW int32
	var hA int64
	_, _, _ = fA, gl, hz
	fu = m.G0
	b = fu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ca = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	hA = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hA
	if l3 == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto g
	}
	if aX == 0 {
		goto H
	}
	cb = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY + 18628
	fy = m.G13
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aY+88888, b+16)
	a = m.M
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	ft = m.G1
	Fn6328(m, ft+17509, 265, ft+2057)
	a = m.M
	aW = 0
i:
	m.G0 = b + 112
	return aW
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bu == 0 {
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		goto h
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fq
	if fq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 18628
	hx = m.G13
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, bt+88888, b+48)
	a = m.M
	goto g
az:
	aV = aw + 2
	goto d
aA:
	aV = aw + 3
	goto d
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fI = m.G9
	fJ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[92])))
	if cm == fI {
		goto aB
	}
	fK = m.G22
	if cm != fK {
		goto aC
	}
aB:
	fL = Fn6569(m, k, cn)
	a = m.M
	l = fL
aD:
	if l != 0 {
		goto aE
	}
	eW = 267
aF:
	b7 = 0
	aD = b7
	aE = b7
	aF = b7
	aG = eW
e:
	bc = aD
	bd = aE
	be = 0
	bf = aF
	bg = aG
p:
	b8 = 0
	ah = bc
	ai = b8
	aj = bd
	ak = be
	al = bf
	am = bg
	an = b8
	ao = b8
c:
	eX = 0
	v = eX
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	aH = am
	au = an
	av = ao
	w = eX
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eY {
		goto q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eZ
	if eZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bi == 0 {
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e0 {
		goto r
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e1
	if e1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto s
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto t
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	e6 = m.G1
	Fn6328(m, e6+17509, aH, e6+2057)
	a = m.M
	b9 = 0
	if at == b9 {
		N = ap
		O = aq
		P = ar
		Q = b9
		R = as
		S = au
		T = av
		goto k
	}
	bj = ap
	bk = aq
	bl = ar
	bm = b9
	bn = as
	bo = at
	bp = au
	bq = av
aG:
	e7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e7 {
		N = bj
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bp
		T = bq
		goto k
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e8
	if e8 != 0 {
		N = bj
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bp
		T = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	N = bj
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bp
	T = bq
k:
	if N == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto w
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		aW = Q
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fn {
		aW = Q
		goto i
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fo
	if fo != 0 {
		aW = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aW = Q
	goto i
J:
	cg = (2 - l2) & 3
	if cg == 0 {
		bE = l2
		goto aH
	}
	bC = l2
	bD = b + 80 + l2<<2
	ch = cg
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fD == 0 {
		aV = bC
		goto d
	}
	ci = bC + 1
	cj = ch + -1
	if cj != 0 {
		bC = ci
		bD = bD + 4
		ch = cj
		goto aI
	}
	bE = ci
aH:
	if uint32(l2+1) < 3 {
		goto j
	}
	aw = bE
	ax = b + 80 + bE<<2
aJ:
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fE == 0 {
		aV = aw
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if fF != 0 {
		goto aK
	}
	aV = aw + 1
	goto d
aw:
	bB = 0
	fB = m.G1
	fC = Fn6525(m, l3, cb, b+88, bB, b+80, l2, aX, fB+17533, bB)
	a = m.M
	if fC < bB {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cf + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	goto j
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cd + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = 0
	fw = m.G1
	fx = Fn6525(m, l3, cb, b+88, by, b+80, l2, aX, fw+17533, by)
	a = m.M
	if fx < by {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	goto I
aK:
	fG = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if fG == 0 {
		goto az
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if fH == 0 {
		goto aA
	}
	ck = aw + 4
	if ck != 2 {
		aw = ck
		ax = ax + 16
		goto aJ
	}
	goto j
aC:
	fM = m.Env.PyObject_GetItem(m, k, cn)
	a = m.M
	l = fM
	goto aD
aE:
	fN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[93])))
	fO = m.G5
	if aI != fO {
		goto aP
	}
	fP = m.G5
	if l != fP {
		goto l
	}
	aJ = 1
m:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if aJ != 0 {
		goto aQ
	}
	cv = 0
	aB = cv
	aC = cv
aR:
	eE = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[94])))
	bX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[95])))
	hp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bX, hp)
	a = m.M
	if aQ == 0 {
		goto aS
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		u = aQ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF + 1
	u = aQ
L:
	ht = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[96])))
	hu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if eJ == 0 {
		goto aT
	}
	hv = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, u, eI)
	a = m.M
	aR = hv
aU:
	if aR != 0 {
		goto aV
	}
	ba = 0
	bZ = u
	b0 = aB
	b1 = aC
	b2 = ba
	b3 = ba
	b4 = 281
	b5 = ba
	b6 = ba
M:
	eV = 0
	v = bZ
	ap = b0
	aq = eV
	ar = b1
	as = b2
	at = b3
	aH = b4
	au = b5
	av = b6
	w = eV
	goto f
N:
	aD = aB
	aE = aC
	aF = 0
	aG = 281
	goto e
aW:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = aR
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	N = aB
	O = aU
	P = aC
	Q = aT
	R = aU
	S = aU
	T = aU
	goto k
a:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	v = C
	ap = D
	aq = K
	ar = E
	as = F
	at = G
	aH = H
	au = I
	av = J
	w = L
	goto f
b:
	C = X
	D = Y
	r = Z
	E = aa
	F = ab
	G = ac
	H = ad
	I = ae
	J = af
	K = ag
	L = 0
	goto a
aX:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	if aT != 0 {
		goto aW
	}
	bb = 0
	X = bY
	Y = aB
	Z = aR
	aa = aC
	ab = bb
	ac = eN
	ad = eM
	ae = bb
	af = bb
	ag = bb
	goto b
P:
	aS = 0
	X = aS
	Y = eO
	Z = eP
	aa = eQ
	ab = aS
	ac = eR
	ad = eS
	ae = aS
	af = aS
	ag = aS
	goto b
aY:
	fY = m.Env.PyUnicode_Equal(m, l, aI)
	a = m.M
	aJ = base.B2i32(fY != 0)
	goto m
l:
	s = m.Env.PyObject_RichCompare(m, l, aI, int32(2))
	a = m.M
	if s != 0 {
		goto aZ
	}
	cr = 0
a0:
	cs = 0
	eO = cs
	eP = l
	eQ = cs
	eR = cr
	eS = 267
	goto P
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fQ = m.G27
	if bF == fQ {
		goto l
	}
	fR = m.G26
	if bF != fR {
		goto a1
	}
	if l != aI {
		goto l
	}
	aJ = 1
	goto m
a1:
	fS = m.G10
	if bF != fS {
		goto l
	}
	if l != aI {
		goto aY
	}
	aJ = 1
	goto m
aZ:
	fT = m.G11
	if s == fT {
		goto Q
	}
	fU = m.G12
	if s == fU {
		goto Q
	}
	fV = m.G5
	if s != fV {
		goto a2
	}
Q:
	fW = m.G11
	bG = base.B2i32(s == fW)
a3:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cq = 0
	if cq <= bG {
		aJ = bG
		goto m
	}
	cr = cq
	goto a0
a2:
	fX = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bG = fX
	goto a3
aQ:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	cx = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[94])))
	bH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[97])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bH, f0)
	a = m.M
	if aK == cw {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	x = aK
a6:
	f4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f5 = m.G28
	if f4 == f5 {
		goto a7
	}
	ay = 0
	cF = -2147483647
	aL = x
	cG = b + 92
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	cH = 0
	e = Fn6326(m, aL, cG, cF, cH)
	a = m.M
	if ay == cH {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if e != 0 {
		goto a9
	}
	cM = bJ
ba:
	cN = 0
	aD = cN
	aE = cN
	aF = cM
	aG = 268
	goto e
a9:
	f6 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[98])))
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cP == 0 {
		goto bb
	}
	f8 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, j, cO)
	a = m.M
	n = f8
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == 0 {
		eD = bJ
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	c = m.Env.PyObject_VectorcallMethod(m, gb, b+88, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if cR < 1073741824 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if c == bL {
		eD = bL
		goto T
	}
	gc = m.G11
	if c == gc {
		goto U
	}
	gd = m.G12
	if c == gd {
		goto U
	}
	ge = m.G5
	if c != ge {
		goto bf
	}
U:
	gf = m.G11
	cX = base.B2i32(c == gf)
bg:
	if cX == 0 {
		aB = e
		aC = c
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
bh:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, gh, b+88, int32(-2147483647), bM)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto bi
	}
	aD = e
	aE = c
	aF = bM
	aG = 271
	goto e
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto W
	}
	f1 = m.G15
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, cz, f2)
	a = m.M
	if f3 != 0 {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cM = cA
	goto ba
W:
	bI = Fn6335(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	if bI != 0 {
		x = bI
		goto a6
	}
	eW = 268
	goto aF
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a7:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cB {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cB + 1
bk:
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ay = aZ
	cF = 2
	aL = a0
	cG = b + 88
	goto a8
bb:
	f9 = m.Env.PyObject_GetAttr(m, j, cO)
	a = m.M
	n = f9
	goto bc
T:
	aD = e
	aE = 0
	aF = eD
	aG = 269
	goto e
be:
	bK = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cT = bK
bn:
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto C
bm:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto C
	}
	cT = cS
	goto bn
bf:
	cV = 0
	cW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cV <= cW {
		cX = cW
		goto bg
	}
	aD = e
	aE = c
	aF = cV
	aG = 270
	goto e
bi:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	gi = m.G5
	if d == gi {
		c2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = c2 + 13808
		gj = m.G4
		gk = *(*int32)(unsafe.Add(a, uint32(gj)))
		gl = m.Env.PyErr_Format(m, gk, c2+89139, b)
		a = m.M
		gm = m.G5
		bc = e
		bd = c
		be = gm
		bf = c1
		bg = 272
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G9
	gp = m.G1
	if c3 == gn {
		goto bo
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[101])))
	gq = m.G22
	if c3 != gq {
		goto bp
	}
bo:
	c5 = m.Env.PyDict_Size(m, d)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 <= 1073741823 {
		goto bq
	}
	aM = d
	bP = c5
	bQ = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	if aM != 0 {
		t = aM
		dd = bP
		de = bQ
		goto Z
	}
	bc = e
	bd = c
	be = d
	bf = 0
	bg = 272
	goto p
Z:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	f = az
	g = az
br:
	bR = 0
	gu = Fn6572(m, t, dd, b+100, b+108, b+104, de)
	a = m.M
	switch gu + 1 {
	case 0:
		C = bR
		D = e
		r = t
		E = c
		F = d
		G = az
		H = 272
		I = f
		J = g
		K = bR
		L = bR
		goto a
	case 1:
		goto bs
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == dh {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dk
	gv = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[102])))
	gw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dm == dk {
		goto bt
	}
	gx = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, j, dl)
	a = m.M
	q = gx
bu:
	bS = 273
	if q == 0 {
		goto aa
	}
	dn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(dn)+56))
	if dp == 0 {
		goto ab
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq == 0 {
		goto ab
	}
	gz = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, q, y)
	a = m.M
	o = gz
ac:
	if o != 0 {
		goto bv
	}
	dr = 0
	C = dr
	D = e
	r = t
	E = c
	F = d
	G = az
	H = bS
	I = aN
	J = y
	K = dr
	L = q
	goto a
ad:
	t = U
	dd = 0
	de = c8
	goto Z
bp:
	if c4 == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	c8 = 0
	U = m.Env.PyObject_VectorcallMethod(m, c4, b+88, int32(-2147483647), c8)
	a = m.M
	if U != 0 {
		goto bx
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	bc = e
	bd = c
	be = d
	bf = c9
	bg = 272
	goto p
bq:
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + c7
	aM = d
	bP = c5
	bQ = c7
	goto Y
n:
	aM = a1
	bP = a2
	bQ = 0
	goto Y
bw:
	gt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	a1 = gt
	a2 = 0
	goto n
bx:
	da = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gr = m.G21
	if da == gr {
		goto ad
	}
	gs = m.G20
	if da == gs {
		goto ad
	}
	bN = m.Env.PyObject_GetIter(m, U)
	a = m.M
	bO = 0
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		a1 = bN
		a2 = bO
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		a1 = bN
		a2 = bO
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a1 = bN
	a2 = bO
	goto n
aa:
	eC = 0
	X = eC
	Y = e
	Z = t
	aa = c
	ab = d
	ac = az
	ad = bS
	ae = aN
	af = y
	ag = eC
	goto b
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dG + 1
by:
	bU = 274
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto bz
	}
	ah = e
	ai = 0
	aj = c
	ak = d
	al = dF
	am = bU
	an = f
	ao = g
	goto c
bt:
	gy = m.Env.PyObject_GetAttr(m, j, dl)
	a = m.M
	q = gy
	goto bu
ab:
	if do == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if gA != 0 {
		gB = Fn6336(m, q, y)
		a = m.M
		o = gB
		goto ac
	}
bA:
	gC = Fn6337(m, q, y)
	a = m.M
	o = gC
	goto ac
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	aA = m.Env.PyObject_VectorcallMethod(m, gE, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if dv < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
F:
	if aA == 0 {
		goto aa
	}
	dz = 0
	gF = m.Env.PyObject_SetItem(m, d, y, aA)
	a = m.M
	if dz <= gF {
		goto bD
	}
	dA = 0
	X = dA
	Y = e
	Z = t
	aa = c
	ab = d
	ac = dA
	ad = bS
	ae = aN
	af = y
	ag = dz
	goto b
bC:
	bT = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dx = bT
bF:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto F
bE:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw
	goto bF
bD:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = aN
	g = y
	goto br
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	dH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aP = m.Env.PyObject_VectorcallMethod(m, gH, b+88, int32(-2147483645), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	if aP == 0 {
		dM = 0
		ah = e
		ai = dM
		aj = c
		ak = d
		al = dM
		am = bU
		an = f
		ao = g
		goto c
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	gI = m.G9
	h = Fn6326(m, gI, b+92, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	dN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	if h == 0 {
		ah = e
		ai = a3
		aj = c
		ak = d
		al = 0
		am = bU
		an = f
		ao = g
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dP + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	bV = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, gK, b+88, int32(-2147483646), bV)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto ak
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	if a4 == 0 {
		bZ = bV
		b0 = e
		b1 = c
		b2 = d
		b3 = h
		b4 = 275
		b5 = f
		b6 = g
		goto M
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dS {
		goto al
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dT
	if dT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
al:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		bZ = bV
		b0 = e
		b1 = c
		b2 = d
		b3 = h
		b4 = 276
		b5 = f
		b6 = g
		goto M
	}
	gL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[107])))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dV == 0 {
		goto bH
	}
	gN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, j, dU)
	a = m.M
	V = gN
bI:
	bW = 276
	if V != 0 {
		goto bJ
	}
	dW = 0
	X = dW
	Y = e
	Z = i
	aa = c
	ab = d
	ac = h
	ad = bW
	ae = f
	af = g
	ag = dW
	goto b
bH:
	gO = m.Env.PyObject_GetAttr(m, j, dU)
	a = m.M
	V = gO
	goto bI
bJ:
	dX = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[107])))
	gR = m.Env.PyDict_SetItem(m, i, gQ, V)
	a = m.M
	if gR < dX {
		X = V
		Y = e
		Z = i
		aa = c
		ab = d
		ac = h
		ad = bW
		ae = f
		af = g
		ag = dX
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	d0 = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[104])))
	gU = m.Env.PyDict_SetItem(m, i, gT, h)
	a = m.M
	if !(d0 <= gU) {
		X = 0
		Y = e
		Z = i
		aa = c
		ab = d
		ac = h
		ad = bW
		ae = f
		af = g
		ag = d0
		goto b
	}
	gV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[108])))
	gW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if d2 == 0 {
		goto bK
	}
	gX = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, j, d1)
	a = m.M
	p = gX
bL:
	d3 = 277
	if p == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = d3
		an = f
		ao = g
		goto c
	}
	gZ = m.G11
	if p == gZ {
		goto an
	}
	g0 = m.G12
	if p == g0 {
		goto an
	}
	g1 = m.G5
	if p != g1 {
		goto bM
	}
an:
	g2 = m.G11
	d6 = base.B2i32(p == g2)
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	if d6 == 0 {
		goto ap
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g3 = m.G9
	g4 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[109])))
	if d9 == g3 {
		goto bO
	}
	g5 = m.G22
	if d9 != g5 {
		goto bP
	}
bO:
	g6 = Fn6569(m, k, ea)
	a = m.M
	z = g6
bQ:
	if z == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = d3
		an = f
		ao = g
		goto c
	}
	g8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[108])))
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ec == 0 {
		goto bR
	}
	ha = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, j, eb)
	a = m.M
	W = ha
bS:
	ed = 277
	if W != 0 {
		goto bT
	}
	ee = 0
	C = ee
	D = e
	r = z
	E = c
	F = d
	G = h
	H = ed
	I = f
	J = g
	K = i
	L = ee
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, j, d1)
	a = m.M
	p = gY
	goto bL
bM:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bN
	}
	C = d4
	D = e
	r = p
	E = c
	F = d
	G = h
	H = 277
	I = f
	J = g
	K = i
	L = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = i
	bj = e
	bk = i
	bl = c
	bm = a9
	bn = d
	bo = h
	bp = f
	bq = g
	goto aG
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = eA + 1
	a9 = eB
	goto G
bU:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = a5
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= ez {
		a9 = a6
		goto G
	}
	eA = ez
	eB = a6
	goto aq
ap:
	es = 280
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[95])))
	B = Fn6325(m, hj)
	a = m.M
	if B == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = es
		an = f
		ao = g
		goto c
	}
	hk = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[110])))
	hl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if eu == 0 {
		goto bV
	}
	hm = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, B, et)
	a = m.M
	a7 = hm
bW:
	if a7 != 0 {
		goto bX
	}
	v = B
	ap = e
	aq = i
	ar = c
	as = d
	at = h
	aH = es
	au = f
	av = g
	w = 0
	goto f
bP:
	g7 = m.Env.PyObject_GetItem(m, k, ea)
	a = m.M
	z = g7
	goto bQ
bR:
	hb = m.Env.PyObject_GetAttr(m, j, eb)
	a = m.M
	W = hb
	goto bS
bT:
	ef = 0
	eg = m.Env.PySequence_Contains(m, W, z)
	a = m.M
	if !(ef <= eg) {
		C = W
		D = e
		r = z
		E = c
		F = d
		G = h
		H = ed
		I = f
		J = g
		K = i
		L = ef
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto as
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	if eg != 0 {
		goto ap
	}
	el = 0
	em = 278
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[95])))
	A = Fn6325(m, hd)
	a = m.M
	if A == 0 {
		v = 0
		ap = e
		aq = i
		ar = c
		as = d
		at = h
		aH = em
		au = f
		av = g
		w = el
		goto f
	}
	he = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[111])))
	hf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if eo == 0 {
		goto bY
	}
	hg = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, A, en)
	a = m.M
	a5 = hg
bZ:
	if a5 == 0 {
		v = A
		ap = e
		aq = i
		ar = c
		as = d
		at = h
		aH = em
		au = f
		av = g
		w = el
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a6 != 0 {
		goto bU
	}
	er = 0
	C = er
	D = e
	r = a5
	E = c
	F = d
	G = h
	H = 278
	I = f
	J = g
	K = i
	L = er
	goto a
bY:
	hh = m.Env.PyObject_GetAttr(m, A, en)
	a = m.M
	a5 = hh
	goto bZ
bV:
	hn = m.Env.PyObject_GetAttr(m, B, et)
	a = m.M
	a7 = hn
	goto bW
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 == 0 {
		ex = 0
		C = ex
		D = e
		r = a7
		E = c
		F = d
		G = h
		H = 280
		I = f
		J = g
		K = i
		L = ex
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if ey < 1073741824 {
		eA = ey
		eB = a8
		goto aq
	}
	a9 = a8
	goto G
aS:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b0
	}
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, eG, hr)
	a = m.M
	if hs == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eH = Fn6335(m, bX)
	a = m.M
	if eH == 0 {
		goto N
	}
	u = eH
	goto L
aT:
	hw = m.Env.PyObject_GetAttr(m, u, eI)
	a = m.M
	aR = hw
	goto aU
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	eM = 281
	eN = 0
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY != 0 {
		goto aX
	}
	eO = aB
	eP = aR
	eQ = aC
	eR = eN
	eS = eM
	goto P
}
func Fn8806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gB, b, da, gC, b4, b5, db, b6, dc, b7, gD, gE, dd, gF, bb, de int32
	var b8, gG, bc, gH, gI, gJ, bd, df, dg, be, dh, b9, ca, di, gK, bf int32
	var dj, c, d, dk, cb, gL, gM, gN, gO, dl, gP, gQ, dm, gR, gS, ay int32
	var Y, gT, dn, do, dp, gU, gV, gW, bg, dq, dr, ds, bh, dt, du, Z int32
	var dv, gX, gY, gZ, g0, dw, dx, dy, g1, cc, dz, g2, g3, dA, g4, g5 int32
	var dB, dC, g6, g7, h, g8, dD, g9, dE, cd, ha, hb, ce, dF, hc, hd int32
	var he, hf, dG, dH, bi, dI, dJ, dK, dL, az, n, dM, hg, hh, dN, dO int32
	var dP, cf, bj, dQ, hi, dR, cg, i, bk, j, t, hj, hk, dS, hl, ch int32
	var dT, ci, dU, cj, dV, ck, dW, dX, hm, hn, ho, dY, dZ, d0, d1, d2 int32
	var hp, bl, d3, d4, d5, d6, o, bm, d7, d8, hq, hr, d9, hs, cl, ea int32
	var ht, hu, eb, e, ec, ed, hv, cm, hw, aA, ee, ef, hx, hy, hz, eg int32
	var G, aB, cn, eh, ei, hA, hB, p, ej, ek, el, em, co, hC, hD, hE int32
	var hF, en, eo, bn, ep, eq, er, es, cp, hG, hH, et, eu, ev, ew, hI int32
	var cq, hJ, aC, ex, ey, hK, hL, hM, ez, u, hN, hO, cr, cs, eA, eB int32
	var eC, eD, eE, aD, aa, eF, f, eG, eH, eI, eJ, aE, bo, eK, eL, bp int32
	var ct, hP, hQ, hR, eM, eN, hS, hT, H, hU, hV, eO, bq, eP, eQ, eR int32
	var hW, cu, hX, aF, eS, eT, hY, hZ, h0, eU, v, h1, eV, h2, eW, h3 int32
	var h4, q, cv, eX, eY, aG, aH, aI, aJ, aK, cw, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, h5, h6, cx, cy, e7, e8, e9, fa, ab, aL, fb, fc, k int32
	var fd, fe, ff, fg, fh, fi, cz, g, aM, fj, h7, fk, h8, h9, cA, ia int32
	var ib, fl, ic, fm, id, ie, ig, ih, x, fn, fo, fp, fq, r, fr, ii int32
	var fs, ft, fu, fv, y, z, fw, ij, ik, il, fx, fy, im, in, fz, fA int32
	var fB, br, bs, ac, fC, cB, io, ip, aN, iq, aO, fD, fE, fF, fG, fH int32
	var bt, cC, ir, is, it, fI, fJ, iu, iv, I, fK, fL, iw, ix, J, fM int32
	var fN, iy, cD, iz, cE, fO, fP, bu, fQ, fR, cF, fS, iA, iB, iC, iD int32
	var iE, fT, fU, ad, K, ae, af, ag, fV, fW, ah, ai, aj, ak, al, am int32
	var an, ao, ap, fX, fY, aP, aQ, aR, aS, aT, aU, aV, aW, aq, ar, as int32
	var at, au, av, aw, ax, cG, fZ, f0, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, cH, cI, cJ, cK, cL, cM, f1, cN, f2, f3, f4, f5, f6, f7, aX int32
	var aY, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, f8, f9, aZ, a0, a1, a2, a3, a4, a5, a6, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, ga, gb, L, N, O, P, Q, R, S, gc int32
	var gd, bV, ge, gf, gg, gh, gi, gj, gk, gl, cY, cZ, c0, c1, c2, c3 int32
	var a7, a8, gm, A, B, C, D, E, F, gn, c4, c5, c6, c7, c8, c9 int32
	var bW, bX, bY, bZ, b0, b1, gp, gq, T, U, V, W, X, gr, gs, gt int32
	var gu, s, l, w, gv, gw, b2, gx, gy, b3, gz, gA, a9, ba int32
	var iF int64
	_, _, _, _ = gJ, gT, gW, iE
	gB = m.G0
	b = gB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	da = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gC
	iF = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iF
	if l3 == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 < 0 {
		goto s
	}
	if b4 == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 16286
	gT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dn = Y + 4318
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto aR
	}
	do = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto aT
	}
	dp = Y + 18628
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	gU = m.G13
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, Y+88888, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bg == 0 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dq {
		goto t
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr
	if dr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
t:
	ds = m.G1
	Fn8555(m, ds+16273, 1096, ds+2168)
	a = m.M
	a9 = 0
	ba = b
i:
	m.G0 = ba + 96
	return a9
b:
	gv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gv {
		goto P
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gw
	if gw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if b2 == 0 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gx {
		goto u
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gy
	if gy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if b3 == 0 {
		a9 = s
		ba = l
		goto i
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gz {
		a9 = s
		ba = l
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gA
	if gA != 0 {
		a9 = s
		ba = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	a9 = s
	ba = l
	goto i
j:
	if X == 0 {
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto v
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if T == 0 {
		s = U
		l = V
		w = W
		goto b
	}
	gt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gt {
		s = U
		l = V
		w = W
		goto b
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gu
	if gu != 0 {
		s = U
		l = V
		w = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = U
	l = V
	w = W
	goto b
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gp {
		T = bW
		U = bX
		V = bY
		W = b0
		X = b1
		goto j
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gq
	if gq != 0 {
		T = bW
		U = bX
		V = bY
		W = b0
		X = b1
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	T = bW
	U = bX
	V = bY
	W = b0
	X = b1
	goto j
R:
	if c7 == 0 {
		T = c4
		U = c5
		V = c6
		W = c8
		X = c9
		goto j
	}
	bW = c4
	bX = c5
	bY = c6
	bZ = c7
	b0 = c8
	b1 = c9
	goto Q
a:
	gn = m.G1
	Fn8555(m, gn+16273, E, gn+2168)
	a = m.M
	c4 = A
	c5 = 0
	c6 = B
	c7 = C
	c8 = D
	c9 = F
	goto R
c:
	gm = 0
	A = a7
	B = b
	C = gm
	D = c
	E = a8
	F = gm
	goto a
w:
	A = cY
	B = c0
	C = cZ
	D = c1
	E = c2
	F = c3
	goto a
S:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	cY = 0
	cZ = gg
	c0 = gh
	c1 = gi
	c2 = gj
	c3 = gl
	goto w
x:
	gX = m.G11
	if d == gX {
		goto T
	}
	gY = m.G12
	if d == gY {
		goto T
	}
	gZ = m.G5
	if d != gZ {
		goto aV
	}
T:
	g0 = m.G11
	dy = base.B2i32(d == g0)
aW:
	if dy != 0 {
		goto aX
	}
	g1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[114])))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		s = cc
		l = b
		w = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[114])))
	s = g3
	l = b
	w = c
	goto b
aY:
	bh = 0
	Fn8588(m, ay, bh, bh, bh)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		a7 = bh
		a8 = dm
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	Z = 0
	dv = 1102
	if du == Z {
		gg = Z
		gh = b
		gi = c
		gj = dv
		gk = ay
		gl = Z
		goto S
	}
	A = Z
	B = b
	C = Z
	D = c
	E = dv
	F = Z
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(cb)+84))
	gM = m.G41
	if cb == gM {
		goto x
	}
	if gL&134217728 != 0 {
		goto x
	}
	gN = m.G41
	gO = m.Env.PyType_IsSubtype(m, cb, gN)
	a = m.M
	if gO != 0 {
		goto x
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	dm = 1102
	gR = m.G13
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ay = Fn8545(m, gS, b+84, -2147483647)
	a = m.M
	if ay != 0 {
		goto aY
	}
	a7 = dl
	a8 = dm
	goto c
M:
	switch l2 + -1 {
	case 0:
		b9 = 0
		goto U
	case 1:
		goto a0
	default:
		goto aO
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg
	if dg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto h
N:
	b7 = 0
	gD = m.G1
	gE = Fn8685(m, l3, l1+l2<<2, b+80, b7, b+72, l2, b4, gD+16286, b7)
	a = m.M
	if gE < b7 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dd != 0 {
		b8 = dd
		goto a1
	}
	gF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[116])))
	de = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < de {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = de + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	b8 = bb
a1:
	if l2 != 0 {
		c = b8
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gG != 0 {
		c = b8
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 16286
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 89434
	gH = m.G13
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, bc+88888, b+48)
	a = m.M
	goto s
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	goto N
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < db {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = db + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	goto O
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	if b9 != 0 {
		c = b9
		goto k
	}
	gK = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[116])))
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	c = bf
	goto k
a0:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dh {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dh + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	b9 = be
	goto U
aP:
	dn = Y + 5029
	goto aQ
aR:
	do = 1
	goto aS
aT:
	dp = Y + 89434
	goto aU
aV:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aW
	}
	a7 = dw
	a8 = 1103
	goto c
aX:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+87)))
	if g4&16 == 0 {
		goto a8
	}
	g5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[117])))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if dC == 0 {
		goto a9
	}
	g6 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	h = g6
ba:
	if h != 0 {
		goto bb
	}
	a7 = 0
	a8 = 1107
	goto c
l:
	if S == 0 {
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto y
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	bV = 0
	if Q == bV {
		cY = bV
		cZ = L
		c0 = N
		c1 = O
		c2 = P
		c3 = R
		goto w
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ge {
		cY = bV
		cZ = L
		c0 = N
		c1 = O
		c2 = P
		c3 = R
		goto w
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gf
	if gf != 0 {
		A = bV
		B = N
		C = L
		D = O
		E = P
		F = R
		goto a
	}
	gg = L
	gh = N
	gi = O
	gj = P
	gk = Q
	gl = R
	goto S
V:
	ga = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ga {
		L = bN
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		goto l
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gb
	if gb != 0 {
		L = bN
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	L = bN
	N = bO
	O = bP
	P = bQ
	Q = bR
	R = bS
	S = bT
	goto l
m:
	if a6 == 0 {
		L = aZ
		N = a0
		O = a1
		P = a2
		Q = a3
		R = a4
		S = a5
		goto l
	}
	bN = aZ
	bO = a0
	bP = a1
	bQ = a2
	bR = a3
	bS = a4
	bT = a5
	bU = a6
	goto V
W:
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		aZ = bE
		a0 = bF
		a1 = bH
		a2 = bI
		a3 = bJ
		a4 = bK
		a5 = bL
		a6 = bM
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		aZ = bE
		a0 = bF
		a1 = bH
		a2 = bI
		a3 = bJ
		a4 = bK
		a5 = bL
		a6 = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aZ = bE
	a0 = bF
	a1 = bH
	a2 = bI
	a3 = bJ
	a4 = bK
	a5 = bL
	a6 = bM
	goto m
X:
	if cR == 0 {
		aZ = cP
		a0 = cQ
		a1 = cS
		a2 = cT
		a3 = cU
		a4 = cV
		a5 = cW
		a6 = cX
		goto m
	}
	bE = cP
	bF = cQ
	bG = cR
	bH = cS
	bI = cT
	bJ = cU
	bK = cV
	bL = cW
	bM = cX
	goto W
d:
	Fn8517(m, aX)
	a = m.M
	cO = 0
	cP = cO
	cQ = b
	cR = n
	cS = c
	cT = 1110
	cU = cO
	cV = cO
	cW = az
	cX = aY
	goto X
Y:
	aX = o
	aY = i
	goto d
Z:
	f7 = 0
	bE = f2
	bF = b
	bG = f3
	bH = e
	bI = f4
	bJ = f7
	bK = f5
	bL = f7
	bM = f6
	goto W
aa:
	cN = 0
	f2 = cN
	f3 = d
	f4 = 1111
	f5 = cN
	f6 = cN
	goto Z
z:
	f1 = 0
	A = cL
	B = b
	C = f1
	D = e
	E = cM
	F = f1
	goto a
A:
	cL = cK
	cM = 1113
	goto z
B:
	A = cI
	B = b
	C = f
	D = e
	E = cJ
	F = 0
	goto a
C:
	bW = 0
	bX = eO
	bY = b
	bZ = f
	b0 = e
	b1 = 0
	goto Q
D:
	cI = cH
	cJ = 1118
	goto B
ab:
	f2 = f
	f3 = g
	f4 = 1120
	f5 = k
	f6 = 0
	goto Z
n:
	cP = bw
	cQ = bv
	cR = bx
	cS = by
	cT = bz
	cU = bA
	cV = bB
	cW = bC
	cX = bD
	goto X
o:
	cG = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		bv = b
		bw = ar
		bx = as
		by = at
		bz = au
		bA = av
		bB = aw
		bC = ax
		bD = cG
		goto n
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		bv = b
		bw = ar
		bx = as
		by = at
		bz = au
		bA = av
		bB = aw
		bC = ax
		bD = cG
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bv = b
	bw = ar
	bx = as
	by = at
	bz = au
	bA = av
	bB = aw
	bC = ax
	bD = cG
	goto n
p:
	if aP != 0 {
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		av = aU
		aw = aV
		ax = aW
		goto o
	}
	bv = b
	bw = aQ
	bx = aR
	by = aS
	bz = aT
	bA = aU
	bB = aV
	bC = aW
	bD = 0
	goto n
q:
	fX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fX {
		aP = ai
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		goto p
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY
	if fY != 0 {
		aP = ai
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aP = ai
	aQ = aj
	aR = ak
	aS = al
	aT = am
	aU = an
	aV = ao
	aW = ap
	goto p
bc:
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h6 = m.G28
	if h5 == h6 {
		goto bd
	}
	ab = 0
	aL = q
	fb = -2147483647
	fc = b + 84
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	k = Fn8545(m, aL, fc, fb)
	a = m.M
	if ab == 0 {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	fh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fh {
		goto ad
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fi
	if fi != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	cz = 0
	if k == cz {
		cH = cz
		goto D
	}
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto bf
	}
	A = cz
	B = b
	C = f
	D = e
	E = 1119
	F = k
	goto a
ae:
	e6 = 0
	ah = eZ
	ai = e0
	aj = e1
	ak = e2
	al = e3
	am = e4
	an = e6
	ao = e5
	ap = e6
	goto q
e:
	cw = 0
	eZ = aH
	e0 = cw
	e1 = aI
	e2 = cw
	e3 = aJ
	e4 = aK
	e5 = cw
	goto ae
f:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
bg:
	ed = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[118])))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[119])))
	hw = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hv, cm, hw)
	a = m.M
	if aA == 0 {
		goto bh
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ee {
		G = aA
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee + 1
	G = aA
af:
	aB = Fn8716(m, G, e)
	a = m.M
	if aB != 0 {
		goto bi
	}
	cn = 0
	eZ = G
	e0 = cn
	e1 = cn
	e2 = d
	e3 = e
	e4 = 1111
	e5 = cn
	goto ae
ag:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = eb
	goto f
a8:
	az = 0
	n = m.Env.PyList_New(m, az)
	a = m.M
	if n == az {
		aX = az
		aY = az
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hg = m.G20
	if dM == hg {
		goto bj
	}
	hh = m.G21
	if dM != hh {
		goto bk
	}
bj:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		cg = dN
		i = c
		bk = dN
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
	dP = 0
	cg = dP
	i = c
	bk = dP
ah:
	j = 0
	t = cg
F:
	if bk != 0 {
		goto bl
	}
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hk = m.G20
	dS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hj != hk {
		goto bm
	}
	if dS <= t {
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(hl+t<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dT < 1073741824 {
		cj = ch
		dV = dT
		goto ai
	}
	ck = ch
aj:
	o = ck
	bm = t + 1
bn:
	if j == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[120])))
	d9 = Fn8743(m, o, hr)
	a = m.M
	if d9 < 0 {
		goto Y
	}
	if d9 == 0 {
		j = o
		t = bm
		goto F
	}
	hs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hs <= cl {
		goto bo
	}
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ea + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cl + 1
	ht = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(ht+cl<<2))) = o
	j = o
	t = bm
	goto F
a9:
	g7 = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	h = g7
	goto ba
bb:
	g8 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[121])))
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	if dE == 0 {
		goto bq
	}
	cd = 1107
	ha = m.G1
	hb = m.Env.Py_EnterRecursiveCall(m, ha+9520)
	a = m.M
	if hb == 0 {
		goto br
	}
	aH = h
	aI = 0
	aJ = c
	aK = cd
	goto e
ak:
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		e = bi
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL == 0 {
		eb = bi
		goto ag
	}
	e = bi
	goto f
bq:
	dG = 0
	dH = m.Env.PyObject_Call(m, h, dD, dG)
	a = m.M
	if dH != 0 {
		bi = dH
		goto ak
	}
	aH = h
	aI = dG
	aJ = c
	aK = 1107
	goto e
br:
	ce = 0
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, h, dD, ce)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		bi = dF
		goto ak
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		aH = h
		aI = ce
		aJ = c
		aK = cd
		goto e
	}
	hd = m.G1
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+36487)
	a = m.M
	aH = h
	aI = ce
	aJ = c
	aK = cd
	goto e
bk:
	cf = 0
	bj = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bj == cf {
		aX = cf
		aY = cf
		goto d
	}
	dQ = 0
	hi = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hi)+112))
	if dR == dQ {
		aX = dQ
		aY = bj
		goto d
	}
	cg = -1
	i = bj
	bk = dR
	goto ah
r:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	if j == 0 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	hp = m.G32
	bl = Fn8545(m, hp, b+84, -2147483647)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto an
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if bl != 0 {
		goto bs
	}
	a7 = d2
	a8 = 1110
	goto c
bl:
	dW = m.T0[bk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dW != 0 {
		o = dW
		bm = t
		goto bn
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto r
	}
	hm = m.G37
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn8577(m, dX, hn)
	a = m.M
	if ho != 0 {
		goto bt
	}
	aX = j
	aY = i
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dV + 1
	ck = cj
	goto aj
bm:
	if dS <= t {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i+16+t<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dU {
		ck = ci
		goto aj
	}
	cj = ci
	dV = dU
	goto ai
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		e = bl
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		e = bl
		goto f
	}
	eb = bl
	goto ag
bo:
	hu = m.Env.PyList_Append(m, n, o)
	a = m.M
	if hu == 0 {
		j = o
		t = bm
		goto F
	}
	goto Y
bh:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto bu
	}
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ef, hy)
	a = m.M
	if hz == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	eg = Fn8562(m, cm)
	a = m.M
	if eg == 0 {
		goto aa
	}
	G = eg
	goto af
bi:
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	p = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483646), int32(0))
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto ap
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	el = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < el {
		goto aq
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = em
	if em != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	co = 0
	if p == 0 {
		cL = co
		cM = 1111
		goto z
	}
	hC = m.G11
	if p == hC {
		goto ar
	}
	hD = m.G12
	if p == hD {
		goto ar
	}
	hE = m.G5
	if p != hE {
		goto bv
	}
ar:
	hF = m.G11
	ep = base.B2i32(p == hF)
bw:
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	if ep != 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = es + 1
by:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	et = m.Env.PyObject_VectorcallMethod(m, hH, b+80, int32(-2147483647), cp)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto at
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if et == 0 {
		goto bz
	}
	s = et
	l = b
	w = e
	goto b
bv:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if en <= eo {
		ep = eo
		goto bw
	}
	bn = 0
	aP = p
	aQ = en
	aR = bn
	aS = e
	aT = 1111
	aU = bn
	aV = bn
	aW = bn
	goto p
bx:
	ew = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[118])))
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[124])))
	hJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hI, cq, hJ)
	a = m.M
	if aC == 0 {
		goto bA
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		u = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex + 1
	u = aC
au:
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G28
	if hN == hO {
		goto bB
	}
	eE = b + 84
	aD = u
	aa = 0
	eF = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	f = Fn8545(m, aD, eE, eF)
	a = m.M
	if aa == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto I
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	aE = 0
	if f == aE {
		cK = aE
		goto A
	}
	bo = m.Env.PyObject_Size(m, d)
	a = m.M
	if bo != -1 {
		goto bD
	}
	cI = aE
	cJ = 1114
	goto B
bz:
	cL = cp
	cM = 1112
	goto z
bA:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bE
	}
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, ey, hL)
	a = m.M
	if hM == 0 {
		cK = co
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	ez = Fn8562(m, cq)
	a = m.M
	if ez == 0 {
		cK = co
		goto A
	}
	u = ez
	goto au
bB:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	eE = b + 80
	aD = cr
	aa = cs
	eF = 2
	goto bC
bD:
	if 199999 < bo {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eK = b + 84
	eL = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[125])))
	ct = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[126])))
	if ct != hP {
		goto bI
	}
	eM = 24
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(bp+eM)))
	if eN == 0 {
		goto ax
	}
	hS = m.T0[eN].(func(*base.Module, int32, int32, int32, int32) int32)(m, bp, eK, -2147483646, 0)
	a = m.M
	H = hS
bK:
	if H != 0 {
		goto bL
	}
	cI = 0
	cJ = 1115
	goto B
bH:
	eR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[118])))
	cu = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[127])))
	hX = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hW, cu, hX)
	a = m.M
	if aF == 0 {
		goto bM
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		v = aF
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eS + 1
	v = aF
ay:
	h1 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[128])))
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eW == 0 {
		goto bN
	}
	h3 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, v, eV)
	a = m.M
	q = h3
bO:
	if q != 0 {
		goto bP
	}
	cv = 0
	bN = f
	bO = b
	bP = e
	bQ = 1118
	bR = cv
	bS = cv
	bT = cv
	bU = v
	goto V
ax:
	hT = m.Env.PyObject_VectorcallDict(m, bp, eK, int32(-2147483646), int32(0))
	a = m.M
	H = hT
	goto bK
bI:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if hQ&8 == 0 {
		goto ax
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	eM = hR
	goto bJ
bL:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[114])))
	eO = m.Env.PyUnicode_Join(m, hV, H)
	a = m.M
	if eO == 0 {
		bq = 0
		aq = H
		ar = f
		as = bq
		at = e
		au = 1115
		av = bq
		aw = bq
		ax = bq
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eP {
		goto C
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eQ
	if eQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto C
bM:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto bQ
	}
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, eT, hZ)
	a = m.M
	if h0 == 0 {
		cH = aE
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eU = Fn8562(m, cu)
	a = m.M
	if eU == 0 {
		cH = aE
		goto D
	}
	v = eU
	goto ay
bN:
	h4 = m.Env.PyObject_GetAttr(m, v, eV)
	a = m.M
	q = h4
	goto bO
bP:
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	aG = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	if aG != 0 {
		goto bc
	}
	aH = q
	aI = f
	aJ = e
	aK = 1118
	goto e
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = e7 + 1
bR:
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e8 + 1
bS:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	ab = cy
	aL = cx
	fb = 2
	fc = b + 80
	goto be
bf:
	aM = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	if aM == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	fj = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h7
	fk = b + 80 | 4
	h8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[126])))
	h9 = m.G45
	cA = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if h8 != cA {
		goto bT
	}
	fl = 24
bU:
	ic = m.G45
	fm = *(*int32)(unsafe.Add(a, uint32(ic+fl)))
	if fm == 0 {
		goto aB
	}
	id = m.G45
	ie = m.T0[fm].(func(*base.Module, int32, int32, int32, int32) int32)(m, id, fk, -2147483645, 0)
	a = m.M
	x = ie
bV:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	if x == 0 {
		goto ab
	}
	fp = 1120
	fq = 0
	r = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if r != 0 {
		goto bW
	}
	fr = 0
	ah = x
	ai = fr
	aj = f
	ak = g
	al = e
	am = fp
	an = fq
	ao = k
	ap = fr
	goto q
aB:
	ig = m.G45
	ih = m.Env.PyObject_VectorcallDict(m, ig, fk, int32(-2147483645), int32(0))
	a = m.M
	x = ih
	goto bV
bT:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+85)))
	if ia&8 == 0 {
		goto aB
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cA)+28))
	fl = ib
	goto bU
bW:
	ii = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	if fs == 0 {
		ah = x
		ai = r
		aj = f
		ak = g
		al = e
		am = fp
		an = fq
		ao = k
		ap = 0
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	fv = b + 84
	y = 0
bX:
	z = m.T0[fs].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if z != 0 {
		goto bY
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto bZ
	}
	ij = m.G37
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = Fn8577(m, fw, ik)
	a = m.M
	if il == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto aE
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	Fn8517(m, y)
	a = m.M
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[114])))
	fz = m.Env.PyUnicode_Join(m, in, g)
	a = m.M
	if fz == 0 {
		goto b1
	}
	c4 = g
	c5 = fz
	c6 = b
	c7 = f
	c8 = e
	c9 = k
	goto R
g:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	if ad == 0 {
		aq = r
		ar = f
		as = g
		at = e
		au = ae
		av = af
		aw = k
		ax = ag
		goto o
	}
	ah = ad
	ai = r
	aj = f
	ak = g
	al = e
	am = ae
	an = af
	ao = k
	ap = ag
	goto q
aG:
	fU = 0
	ad = fU
	K = z
	ae = br
	af = fU
	ag = bs
	goto g
J:
	fT = 0
	ad = fT
	K = z
	ae = br
	af = fT
	ag = ac
	goto g
aH:
	iA = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iA
	iB = m.G1
	iC = m.G13
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+52105, b+32)
	a = m.M
	goto J
b0:
	fR = 1120
	cF = 0
	if y != 0 {
		ad = cF
		K = y
		ae = fR
		af = cF
		ag = cF
		goto g
	}
	fS = 0
	aq = r
	ar = f
	as = g
	at = e
	au = fR
	av = fS
	aw = k
	ax = fS
	goto o
b1:
	A = g
	B = b
	C = f
	D = e
	E = 1121
	F = k
	goto a
bY:
	if y == 0 {
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fA {
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fB
	if fB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	br = 1119
	bs = 0
	ac = Fn8716(m, z, k)
	a = m.M
	if ac == bs {
		goto aG
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if cB == 0 {
		goto aH
	}
	io = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if io == 0 {
		goto aH
	}
	ip = m.G5
	aN = m.Env.PySlice_New(m, z, ac, ip)
	a = m.M
	if aN == 0 {
		goto J
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aO = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	if aO == 0 {
		goto J
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fH = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[125])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[126])))
	if cC != ir {
		goto b2
	}
	fI = 24
b3:
	fJ = *(*int32)(unsafe.Add(a, uint32(bt+fI)))
	if fJ == 0 {
		goto aK
	}
	iu = m.T0[fJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, fv, -2147483646, 0)
	a = m.M
	I = iu
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fK {
		goto aL
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fL
	if fL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aL:
	if I == 0 {
		goto aG
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[114])))
	J = m.Env.PyUnicode_Join(m, ix, I)
	a = m.M
	if J != 0 {
		goto b5
	}
	ad = I
	K = z
	ae = br
	af = 0
	ag = bs
	goto g
aK:
	iv = m.Env.PyObject_VectorcallDict(m, bt, fv, int32(-2147483646), int32(0))
	a = m.M
	I = iv
	goto b4
b2:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+85)))
	if is&8 == 0 {
		goto aK
	}
	it = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	fI = it
	goto b3
b5:
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	iy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iy <= cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cD + 1
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+cD<<2))) = J
	bu = 0
L:
	fQ = 0
	if bu == fQ {
		y = z
		goto bX
	}
	ad = fQ
	K = z
	ae = br
	af = J
	ag = bs
	goto g
b6:
	cE = m.Env.PyList_Append(m, g, J)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		bu = cE
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		bu = cE
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bu = cE
	goto L
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, fc, b, fd, a3, a4, bI, fe, ff, K, ay, fg, fh, fi, az, bJ int32
	var d, a5, fj, bK, fk, a6, A, fl, a7, L, fm, bL, a8, aA, fn, fo int32
	var fp, bM, bN, bO, a9, bP, fq, N, h, p, fr, fs, ft, fu, bQ, bR int32
	var ba, fv, fw, O, bS, bT, fx, bb, bU, fy, bc, fz, ah, bV, bW, fA int32
	var fB, fC, bX, fD, bd, fE, be, fF, bY, aB, bf, fG, fH, fI, bZ, b0 int32
	var fJ, fK, x, b1, fL, fM, b2, b3, P, fN, b4, b5, fO, fP, fQ, fR int32
	var b6, b7, e, fS, b8, b9, Q, ca, cb, cc, aC, fT, R, cd, fU, aD int32
	var bg, ce, cf, cg, ch, ai, ci, W, cj, ck, g, cl, cm, cn, co, cp int32
	var cq, cr, aE, fV, bh, S, fW, cs, bi, ct, bj, cu, fX, T, i, j int32
	var bk, cv, fY, bl, fZ, aj, cw, cx, f0, f1, f2, bm, C, f3, f4, aF int32
	var aG, cy, cz, cA, cB, cC, X, cD, ak, Y, cE, cF, cG, cH, cI, f5 int32
	var cJ, f6, cK, f7, cL, cM, cN, cO, cP, cQ, cR, f8, cS, f9, cT, ga int32
	var aH, cU, cV, aI, cW, cX, cY, Z, aa, ab, ac, gb, cZ, gc, gd, ge int32
	var c0, gf, gg, gh, gi, r, c1, c2, c3, c4, gj, gk, gl, gm, gn, bn int32
	var c5, c6, gp, bo, c7, aJ, c8, c9, da, db, gq, al, aK, dc, gr, dd int32
	var gs, gt, de, df, dg, dh, di, dj, dk, dl, dm, aL, dn, do, dp, dq int32
	var dr, gu, am, ds, gv, dt, gw, gx, gy, gz, du, gA, gB, gC, gD, ad int32
	var dv, dw, bp, dx, dy, gE, gF, dz, gG, bq, br, dA, gH, gI, an, ao int32
	var ap, D, gJ, gK, aM, aN, dB, dC, dD, dE, aq, dF, dG, ae, gL, U int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, gM, gN, dP, dQ, gO, dR, gP, dS int32
	var gQ, gR, dT, ar, dU, dV, dW, dX, dY, s, t, u, dZ, d0, d1, d2 int32
	var d3, d4, d5, k, l, n, o, aO, d6, d7, v, y, z, as, aP, d8 int32
	var d9, aQ, ea, eb, E, bs, ec, af, ed, ag, ee, c, B, ef, gS, bt int32
	var gT, at, eg, eh, gU, gV, gW, ei, f, gX, bu, V, gY, gZ, g0, au int32
	var bv, bw, ej, ek, bx, by, el, bz, g1, bA, em, g2, en, bB, eo, bC int32
	var bD, ep, eq, bE, er, g3, q, aR, g4, g5, av, es, et, g6, g7, aS int32
	var eu, ev, ew, ex, ey, ez, aT, aU, eA, eB, eC, eD, aV, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, w, F, G, eN, eO, aw, eP, eQ, aW, eR int32
	var eS, eT, eU, eV, eW, eX, eY, aX, eZ, e0, aY, e1, e2, e3, g8, bF int32
	var aZ, bG, a0, a1, e4, H, I, J, e5, e6, e7, e8, a2, e9, fa, fb int32
	var ax int32
	var g9 int64
	_, _, _ = fi, fp, g7
	bH = 0
	fc = m.G0
	b = fc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	fd = m.G1
	g9 = *(*int64)(unsafe.Add(a, uint32(fd)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g9
	if l3 == bH {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto d
	}
	if a3 == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 50711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 89434
	fn = m.G13
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+88888, b)
	a = m.M
d:
	fb = m.G1
	Fn9467(m, fb+50703, 254, fb+2593)
	a = m.M
	ax = 0
g:
	m.G0 = b + 80
	return ax
Y:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[131])))
	ft = m.Env.PyObject_HasAttrWithError(m, d, fs)
	a = m.M
	fu = m.G12
	bQ = 0
	switch ft + 1 {
	case 0:
		k = fu
		l = bQ
		n = bQ
		o = 261
		goto b
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aK:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = m.Env.PyObject_VectorcallMethod(m, fw, b+56, int32(-2147483647), ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fx = m.G12
	if O != 0 {
		goto aL
	}
	an = fx
	ao = ba
	ap = 262
h:
	k = an
	l = ao
	n = 0
	o = ap
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		v = k
		y = l
		z = n
		as = o
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d6 {
		v = k
		y = l
		z = n
		as = o
		goto i
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7
	if d7 != 0 {
		v = k
		y = l
		z = n
		as = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	v = k
	y = l
	z = n
	as = o
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aQ == 0 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(A)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E != 0 {
		goto aM
	}
	ec = 0
	c = ec
	B = ec
n:
	ef = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[133])))
	bt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[134])))
	gT = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bt, gT)
	a = m.M
	if at == 0 {
		goto aN
	}
	eg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eg {
		f = at
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eg + 1
	f = at
aa:
	gX = m.G54
	bu = 0
	if c == f {
		av = bu
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(gX)))
	if c == V {
		av = bu
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto ab
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if g0&64 == 0 {
		goto ab
	}
	if V == 0 {
		goto aO
	}
	au = 1
	if c == V {
		q = au
		goto a
	}
	if c == f {
		q = au
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bv != 0 {
		goto aP
	}
	bw = c
aQ:
	if bw == 0 {
		goto aR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ej != V {
		bw = ej
		goto aQ
	}
	q = au
a:
	aR = q
o:
	av = base.B2i32(aR == 0)
j:
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		goto ac
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	if et != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if E == 0 {
		goto ad
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if g6 == B {
		goto ad
	}
	g7 = m.Env.PyException_SetTraceback(m, E, B)
	a = m.M
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = E
	if aS == 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eu {
		goto p
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ev
	if ev != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if av != 0 {
		aw = aT
		eP = as
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eA
	if aU == eA {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
s:
	eD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = N
	if aV == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if p == 0 {
		w = v
		F = y
		G = z
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eI {
		w = v
		F = y
		G = z
		goto e
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eJ
	if eJ != 0 {
		w = v
		F = y
		G = z
		goto e
	}
	eK = v
	eL = y
	eM = z
aS:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = eK
	F = eL
	G = eM
e:
	eN = *(*int32)(unsafe.Add(a, uint32(w)))
	if eN <= 1073741823 {
		goto aT
	}
	H = w
	I = F
	J = G
k:
	if J == 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e5 {
		goto v
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e6
	if e6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto w
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 == 0 {
		ax = H
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		ax = H
		goto g
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		ax = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ax = H
	goto g
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bO + 1
aV:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bP + 1
aW:
	fq = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	h = a9
	p = fq
	goto Y
aX:
	if K == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
x:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	fj = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < bK {
		goto aY
	}
	fk = m.G12
	*(*int32)(unsafe.Add(a, uint32(fk))) = bK + 1
aY:
	a6 = b + 60
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(A)+92))
	a7 = fl
aZ:
	L = *(*int32)(unsafe.Add(a, uint32(a7)))
	if L == 0 {
		goto a0
	}
	fm = m.G5
	if L != fm {
		goto aU
	}
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if bL != 0 {
		a7 = bL
		goto aZ
	}
	a8 = 0
	N = a8
	h = a8
	p = a8
	goto Y
W:
	if l2 != 1 {
		goto aI
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bJ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	d = az
	goto x
X:
	fe = m.G1
	ff = Fn9620(m, l3, l1+l2<<2, b+56, b+52, l2, a3, fe+50711)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ff < 0 {
		goto aX
	}
	if l2 != 0 {
		d = K
		goto x
	}
	if K != 0 {
		d = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 50711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 89434
	fg = m.G13
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ay+88888, b+32)
	a = m.M
	goto d
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	goto X
af:
	if 1073741823 < bF {
		H = aZ
		I = a0
		J = a1
		goto k
	}
	e4 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = e4
	if e4 != 0 {
		H = aZ
		I = a0
		J = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	H = aZ
	I = a0
	J = a1
	goto k
ae:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = N
	if aW == 0 {
		goto y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eR {
		goto y
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eS
	if eS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	if h == 0 {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		goto z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eV {
		goto A
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW
	if eW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		goto B
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	if eY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX == 0 {
		goto C
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto C
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e1 {
		goto D
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e2
	if e2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	e3 = m.G1
	Fn9467(m, e3+50703, eP, e3+2593)
	a = m.M
	if v != 0 {
		goto a3
	}
	H = 0
	I = y
	J = z
	goto k
ag:
	k = d5
	l = 0
	n = O
	o = 263
	goto b
c:
	if h == 0 {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if N == 0 {
		goto F
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto F
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if p == 0 {
		w = s
		F = t
		G = u
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d3 {
		w = s
		F = t
		G = u
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d4
	if d4 == 0 {
		eK = s
		eL = t
		eM = u
		goto aS
	}
	w = s
	F = t
	G = u
	goto e
ah:
	gJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gK = m.G28
	if gJ == gK {
		goto a4
	}
	aq = D
	dF = a6
	dG = -2147483648
	ae = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	gL = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[135])))
	if U == 0 {
		goto a6
	}
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dH + 1
a7:
	dI = m.Env.PyObject_Vectorcall(m, aq, dF, dG, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	if ae == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dL {
		goto ai
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dM
	if dM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dI != 0 {
		goto a8
	}
a6:
	gM = m.G12
	d5 = gM
	goto ag
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fF
	bY = b + 60
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[137])))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[138])))
	if bf != fG {
		goto a9
	}
	bZ = 24
ba:
	b0 = *(*int32)(unsafe.Add(a, uint32(aB+bZ)))
	if b0 == 0 {
		goto ak
	}
	fJ = m.T0[b0].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, bY, -2147483646, 0)
	a = m.M
	x = fJ
bb:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	fL = m.G12
	if x != 0 {
		goto bc
	}
	v = fL
	y = 0
	z = b1
	as = 266
	goto i
aL:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[133])))
	bc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[139])))
	fz = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fy, bc, fz)
	a = m.M
	if ah == bb {
		goto bd
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	D = ah
	goto ah
bd:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto al
	}
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, bW, fB)
	a = m.M
	if fC != 0 {
		goto bf
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	fD = m.G12
	k = fD
	l = bX
	n = O
	o = 263
	goto b
al:
	bd = Fn9486(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	fE = m.G12
	if bd != 0 {
		D = bd
		goto ah
	}
	d5 = fE
	goto ag
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
ak:
	fK = m.Env.PyObject_VectorcallDict(m, aB, bY, int32(-2147483646), int32(0))
	a = m.M
	x = fK
	goto bb
a9:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+85)))
	if fH&8 == 0 {
		goto ak
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	bZ = fI
	goto ba
bc:
	fM = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[140])))
	P = m.Env.X_PyType_Lookup(m, b2, b3)
	a = m.M
	if P == 0 {
		goto bg
	}
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fN)+136))
	if b4 != 0 {
		goto bh
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		e = P
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b5 + 1
	e = P
am:
	fS = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[141])))
	Q = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if Q == 0 {
		goto bi
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+136))
	if cb != 0 {
		goto bj
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
	cd = ca
bl:
	fU = m.G28
	if cd == fU {
		goto bm
	}
	ai = R
	ci = a6
	W = 0
	cj = -2147483648
bn:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	g = Fn9476(m, ai, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if W == ck {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		goto H
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto an
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	if g == cp {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto ao
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bh = fV
bo:
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	if S == 0 {
		goto bp
	}
	fW = m.G5
	if S != fW {
		goto bq
	}
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cs != 0 {
		bh = cs
		goto bo
	}
	bi = 0
	T = bi
	i = bi
	j = bi
br:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	cv = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	bl = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[139])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bl, fZ)
	a = m.M
	if aj == bk {
		goto bs
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	C = aj
bu:
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f4 = m.G28
	if f3 == f4 {
		goto bv
	}
	cC = -2147483647
	X = 0
	cD = a6
	ak = C
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = Fn9476(m, ak, cD, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	if X == 0 {
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto J
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto ap
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
	if cH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	if Y == cI {
		goto bx
	}
	f5 = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < cJ {
		goto aq
	}
	f6 = m.G12
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = cK
	if cK != 0 {
		goto aq
	}
	f7 = m.G12
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
aq:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	if j == cL {
		goto K
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if T == 0 {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	f8 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[142])))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+64))
	if cT != 0 {
		goto by
	}
	ga = m.Env.PyObject_Call(m, e, cS, int32(0))
	a = m.M
	ad = ga
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if ad != 0 {
		goto bz
	}
	k = Y
	l = g
	n = 0
	o = 266
	goto b
at:
	an = b7
	ao = 0
	ap = 266
	goto h
bh:
	fR = m.G12
	b6 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, P, x, b2)
	a = m.M
	if b6 != 0 {
		e = b6
		goto am
	}
	b7 = fR
	goto at
bg:
	fO = m.G4
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetObject(m, fP, b3)
	a = m.M
	fQ = m.G12
	b7 = fQ
	goto at
I:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = m.G12
	bq = 0
	br = 266
	if 1073741823 < dz {
		an = gG
		ao = bq
		ap = br
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	gH = m.G12
	if dA != 0 {
		an = gH
		ao = bq
		ap = br
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gI = m.G12
	an = gI
	ao = bq
	ap = br
	goto h
bi:
	gE = m.G4
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	m.Env.PyErr_SetObject(m, gF, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto I
bj:
	aC = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, Q, x, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		goto I
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	R = aC
	cd = fT
	goto bl
bm:
	aD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bA:
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cf {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cf + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto au
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	ai = aD
	ci = b + 56
	W = bg
	cj = 1
	goto bn
bq:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ct + 1
bC:
	bj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cu + 1
bD:
	fX = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	i = fX
	j = bj
	goto br
by:
	gy = m.G1
	gz = m.Env.Py_EnterRecursiveCall(m, gy+9520)
	a = m.M
	if gz != 0 {
		goto av
	}
	du = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, e, cS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		ad = du
		goto ar
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA != 0 {
		goto av
	}
	gB = m.G1
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+36487)
	a = m.M
av:
	ad = 0
	goto ar
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto N
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cW {
		goto N
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cX
	if cX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	cY = m.G1
	Fn9467(m, cY+50703, 267, cY+2593)
	a = m.M
	Fn9468(m, aE, b+72, b+68, b+76)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if ac == 0 {
		goto O
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gb)+64))
	if cZ != 0 {
		goto bE
	}
	gc = m.Env.PyObject_Call(m, e, ac, int32(0))
	a = m.M
	r = gc
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		goto ax
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto ay
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	if r == 0 {
		goto O
	}
	gj = m.G11
	if r == gj {
		goto az
	}
	gk = m.G12
	if r == gk {
		goto az
	}
	gl = m.G5
	if r != gl {
		goto bF
	}
az:
	gm = m.G11
	bn = base.B2i32(r == gm)
bG:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto aA
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	if bn < 0 {
		goto O
	}
	if bn != 0 {
		goto bH
	}
	gp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, gp, Z, aa, ab)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = T
	if aJ == 0 {
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c9
	if c9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	gq = m.G12
	al = 0
	aK = 266
	if i == al {
		k = gq
		l = g
		n = al
		o = aK
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	gr = m.G12
	if 1073741823 < dc {
		k = gr
		l = g
		n = al
		o = aK
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	gs = m.G12
	if dd != 0 {
		k = gs
		l = g
		n = al
		o = aK
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gt = m.G12
	k = gt
	l = g
	n = al
	o = aK
	goto b
bs:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bI
	}
	f0 = m.G15
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cx, f1)
	a = m.M
	if f2 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	bm = Fn9486(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if bm == 0 {
		goto f
	}
	C = bm
	goto bu
bv:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bJ:
	cz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cz {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cz + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cA {
		goto aB
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cB
	if cB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	cC = 2
	X = aF
	cD = b + 56
	ak = aG
	goto bw
bx:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH == 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cU {
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cV
	if cV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
bH:
	if Z == 0 {
		goto R
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	if aa == dg {
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	if ab == dj {
		goto T
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto T
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	dm = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = T
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	if aL == dn {
		goto U
	}
	do = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp
	if dp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	if j == 0 {
		goto V
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto V
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	gu = m.G12
	am = 0
	if i == am {
		s = gu
		t = g
		u = am
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	gv = m.G12
	if 1073741823 < ds {
		s = gv
		t = g
		u = am
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	gw = m.G12
	if dt != 0 {
		s = gw
		t = g
		u = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gx = m.G12
	s = gx
	t = g
	u = am
	goto c
bE:
	gd = m.G1
	ge = m.Env.Py_EnterRecursiveCall(m, gd+9520)
	a = m.M
	if ge != 0 {
		goto aC
	}
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		r = c0
		goto aw
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		goto aC
	}
	gg = m.G1
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+36487)
	a = m.M
aC:
	r = 0
	goto aw
bF:
	gn = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bn = gn
	goto bG
bz:
	bp = 0
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dx {
		s = Y
		t = g
		u = bp
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dy
	if dy != 0 {
		s = Y
		t = g
		u = bp
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	s = Y
	t = g
	u = bp
	goto c
a4:
	aM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		goto aD
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	aq = aN
	dF = b + 56
	dG = 1
	ae = aM
	goto a5
a8:
	gN = m.G12
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < dQ {
		goto aE
	}
	gO = m.G12
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = dR
	if dR != 0 {
		goto aE
	}
	gP = m.G12
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	dT = 0
	ar = m.Env.PyObject_VectorcallMethod(m, gR, b+56, int32(-2147483646), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto aF
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if ar == 0 {
		k = dP
		l = dT
		n = O
		o = 264
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		goto aG
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	s = dP
	t = dY
	u = O
	goto c
aM:
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ed = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ed {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ed + 1
bO:
	ag = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if ag == 0 {
		c = af
		B = 0
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		c = af
		B = ag
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ee + 1
	c = af
	B = ag
	goto n
aN:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bP
	}
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, eh, gV)
	a = m.M
	if gW == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	ei = Fn9486(m, bt)
	a = m.M
	if ei != 0 {
		f = ei
		goto aa
	}
bQ:
	aw = c
	eP = 268
	goto ae
ab:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, c, V)
	a = m.M
	if g4 != 0 {
		av = bu
		goto j
	}
	g5 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	av = base.B2i32(g5 == 0)
	goto j
aO:
	en = 1
	if c == f {
		q = en
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bB == 0 {
		goto bR
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 1 <= eo {
		goto bS
	}
	aR = 0
	goto o
aR:
	g1 = m.G18
	if V == g1 {
		q = au
		goto a
	}
	bA = c
bT:
	if bA == 0 {
		goto bU
	}
	em = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if em != f {
		bA = em
		goto bT
	}
	q = au
	goto a
aP:
	ek = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if !(1 <= ek) {
		aR = 0
		goto o
	}
	bx = bv + 16
	by = ek + -1
bV:
	el = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = base.B2i32(el == V) | base.B2i32(el == f)
	if bz != 0 {
		q = bz
		goto a
	}
	if by != 0 {
		bx = bx + 4
		by = by + -1
		goto bV
	}
	q = bz
	goto a
bU:
	g2 = m.G18
	aR = base.B2i32(f == g2)
	goto o
bR:
	bE = c
bW:
	if bE == 0 {
		goto bX
	}
	er = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if er != f {
		bE = er
		goto bW
	}
	q = en
	goto a
bS:
	bC = bB + 16
	bD = eo + -1
bY:
	ep = *(*int32)(unsafe.Add(a, uint32(bC)))
	eq = base.B2i32(ep == f)
	if ep == f {
		q = eq
		goto a
	}
	if bD != 0 {
		bC = bC + 4
		bD = bD + -1
		goto bY
	}
	q = eq
	goto a
bX:
	g3 = m.G18
	q = base.B2i32(f == g3)
	goto a
aT:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eO
	bF = eO
	aZ = w
	bG = w
	a0 = F
	a1 = G
	goto af
a3:
	g8 = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = g8
	aZ = 0
	bG = v
	a0 = y
	a1 = z
	goto af
}
func Fn10091(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, k, eh, bg, ei, ej, ek, bh, bi, ar, aF, bj, bk, bl, bm, bn int32
	var bo, aG, el, em, en, eo, aH, bp, aI, bq, ep, br, aJ, eq, bs, er int32
	var bt, bu, bv, bw, bx, by, bz, aK, n, T, bA, bB, aL, es, et, N int32
	var as, G, eu, ev, bC, bD, ew, bE, bF, aM, U, ex, ey, aN, at, aO int32
	var aP, au, av, aQ, aR, aw, aS, ez, eA, bG, bH, ax, eB, ay, bI, bJ int32
	var eC, bK, bL, aT, az, bM, eD, bN, bO, aU, aV, bP, bQ, bR, bS, bT int32
	var aW, bU, eE, eF, eG, bV, aX, eH, bW, bX, eI, V, W, bY, bZ, b0 int32
	var b1, b2, eJ, b3, eK, eL, eM, b4, X, b5, b6, b7, b8, eN, eO, b9 int32
	var eP, eQ, aY, eR, ca, eS, eT, eU, aZ, eV, eW, eX, eY, a0, eZ, e0 int32
	var cb, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, O, cc, cd, fb, fc int32
	var fd, ce, cf, aA, fe, ff, P, a1, cg, fg, fh, fi, ch, ci, fj, fk int32
	var v, fl, cj, fm, ck, fn, fo, q, cl, cm, fp, fq, w, cn, fr, co int32
	var fs, cp, ft, fu, o, a2, aB, cq, cr, fv, fw, cs, ct, cu, fx, aC int32
	var a3, cv, r, fy, fz, x, fA, cw, fB, cx, fC, fD, s, cy, cz, fE int32
	var fF, fG, fH, cA, cB, cC, cD, cE, fI, fJ, y, cF, Q, cG, cH, cI int32
	var cJ, R, cK, cL, cM, cN, cO, fK, fL, fM, cP, cQ, a4, fN, fO, fP int32
	var b, u, cR, cS, fQ, fR, fS, fT, fU, fV, cT, fW, fX, cU, cV, cW int32
	var t, cX, cY, fY, fZ, f0, Y, f1, f2, f3, f4, l, f5, f6, f7, cZ int32
	var c0, a5, f8, f9, c1, ga, gb, Z, gc, gd, ge, c2, gf, gg, c3, c4 int32
	var c5, c6, aa, gh, gi, gj, gk, z, gl, gm, gn, gp, c7, gq, gr, c8 int32
	var c9, da, db, ab, gs, gt, gu, gv, A, gw, gx, gy, gz, dc, gA, gB int32
	var dd, de, df, dg, ac, gC, gD, gE, gF, B, gG, gH, gI, gJ, dh, gK int32
	var gL, di, dj, dk, dl, ad, gM, gN, gO, gP, C, gQ, gR, gS, gT, dm int32
	var gU, gV, dn, do, dp, dq, ae, gW, gX, gY, gZ, D, g0, g1, g2, g3 int32
	var dr, g4, g5, ds, dt, du, dv, af, g6, g7, g8, g9, E, ha, hb, hc int32
	var hd, dw, he, hf, dx, dy, dz, dA, ag, hg, hh, hi, hj, F, hk, hl int32
	var hm, hn, dB, ho, hp, dC, dD, dE, dF, dG, hq, hr, H, hs, dH, dI int32
	var ht, hu, hv, dJ, dK, dL, dM, ah, hw, hx, hy, hz, I, hA, dN, hB int32
	var hC, hD, dO, dP, p, aD, dQ, hE, hF, hG, dR, hH, hI, hJ, dS, hK int32
	var hL, hM, dT, hN, hO, hP, dU, dV, dW, a6, a7, a8, a9, ba, dX, ai int32
	var S, aj, ak, al, dY, dZ, g, h, i, j, d0, d1, am, an, ao, J int32
	var K, L, d2, d3, ap, aq, e, f, bb, d4, d5, d6, hQ, hR, hS, bc int32
	var bd, d7, d8, d9, ea, c, d, hT, eb, hU, hV, be, ec, aE, hW, ed int32
	var ee, hX, hY, hZ, h0, h1, h2, ef, bf int32
	_, _, _, _, _, _, _, _, _, _, _ = ep, f5, gl, gw, gG, gQ, g0, ha, hk, hs, hA
	eg = m.G0
	k = eg - 256
	m.G0 = k
	eh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[144])))
	if bg == 0 {
		goto Y
	}
	if bg != l0 {
		goto Z
	}
	bf = 0
n:
	m.G0 = k + 256
	return bf
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
aa:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[144]))) = l0
	ar = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[145]))) = ar
	aF = 0
	if ar != 0 {
		goto ab
	}
	c = aF
	d = 1
a:
	hT = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[144])))
	if eb == 0 {
		goto ac
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[145])))
	if c^1|base.B2i32(hV == 0) != 0 {
		aE = eb
		goto ad
	}
	be = m.G1
	Fn10105(m, be+58633, d, be+2256)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[144])))
	if ec == 0 {
		goto e
	}
	aE = ec
ad:
	hW = m.G1
	*(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[144]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
e:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[144])))
	if h2 != 0 {
		goto ae
	}
	ef = -1
af:
	bf = ef
	goto n
Z:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+88559)
	a = m.M
	bf = -1
	goto n
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bj + 1
ag:
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[146]))) = bl
	if bl == 0 {
		c = aF
		d = 1
		goto a
	}
	bm = m.G1
	bn = m.Env.PyImport_AddModuleRef(m, bm+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[147]))) = bn
	if bn == 0 {
		c = aF
		d = 1
		goto a
	}
	bo = 0
	aG = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[144])))
	em = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[146])))
	en = m.Env.PyObject_SetAttrString(m, el, aG+71284, em)
	a = m.M
	if !(bo <= en) {
		c = bo
		d = 1
		goto a
	}
	eo = m.G7
	aH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aH&-65536 == 51314688 {
		goto ah
	}
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aH)>>(uint(bp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI + 58638
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aI + 38923
	bq = k + 48
	ep = m.Env.PyOS_snprintf(m, bq, int32(200), aI+58098, k+bp)
	a = m.M
	br = 1
	aJ = 0
	eq = m.Env.PyErr_WarnEx(m, aJ, bq, br)
	a = m.M
	if eq < aJ {
		c = aJ
		d = br
		goto a
	}
ah:
	bs = 0
	er = m.G1
	bt = m.Env.PyTuple_New(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[148]))) = bt
	if bt == 0 {
		c = bs
		d = 1
		goto a
	}
	bu = 0
	bv = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, bv+89434, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[149]))) = bw
	if bw == 0 {
		c = bu
		d = 1
		goto a
	}
	bx = 0
	by = m.G1
	bz = m.Env.PyUnicode_FromStringAndSize(m, by+89434, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[150]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	aK = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aK, int32(2373))
	a = m.M
	if n == aK {
		c = aK
		d = 1
		goto a
	}
	T = n + 16
	bA = 0
	bB = bA
	aL = bA
ai:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+586880+aL))))
	N = bB
	as = et | 65280
	G = aL + 1
aj:
	if as&1 == 0 {
		goto ak
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+586880+G))))
	*(*uint8)(unsafe.Add(a, uint32(T+N))) = uint8(ev)
	bC = 1
	au = N + bC
	av = G + bC
al:
	if 2373 <= uint32(au) {
		goto am
	}
	if as&512 == 0 {
		bB = au
		aL = av
		goto ai
	}
	N = au
	as = int32(uint32(as) >> 1)
	G = av
	goto aj
am:
	if av != 1431 {
		goto an
	}
	aQ = 0
	aR = aQ
	aw = aQ
	aS = aQ
ao:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+586432+aw))))
	bG = eA & 511
	bH = 0
	ax = m.Env.PyUnicode_DecodeUTF8(m, T+aR, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ax
	if ax == bH {
		ay = ax
		goto o
	}
	if uint32(aS) < 32 {
		ay = ax
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ay = eB
o:
	if ay != 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	c = 0
	d = 1
	goto a
ak:
	bD = G + 2
	ew = m.G1
	bE = ew + 586880 + G
	bF = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	aM = bF & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	if bF <= -1 {
		goto aq
	}
	aN = bD
	at = U
	aO = aM
q:
	aP = at + 3
	if aP == 0 {
		goto ar
	}
	base.MemoryCopy(m, T+N, T+(N-(aO+at))+-3, aP)
ar:
	au = aP + N
	av = aN
	goto al
aq:
	if !(base.I32_extend8_s(U) < 0) {
		aN = bD
		at = U & 31
		aO = U<<2&384 + aM
		goto q
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+586880+G+2))))
	aN = G + 3
	at = ey
	aO = U<<7&16256 + aM
	goto q
r:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = d9
	d = ea
	goto a
an:
	hQ = m.G1
	hR = m.G6
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+57320)
	a = m.M
	bc = 0
	bd = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d7 {
		c = bc
		d = bd
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d8
	if d8 != 0 {
		c = bc
		d = bd
		goto a
	}
	d9 = bc
	ea = bd
	goto r
as:
	aT = bK
	az = -44
at:
	bM = m.G1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bM+586832+az+44))))
	bN = eD & 127
	bO = m.Env.PyBytes_FromStringAndSize(m, T+aT, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM+843780+az+596))) = bO
	if bO != 0 {
		goto au
	}
	aU = 0
	aV = 1
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		c = aU
		d = aV
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ == 0 {
		d9 = aU
		ea = aV
		goto r
	}
	c = aU
	d = aV
	goto a
ap:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+843780+aw+152))) = ay
	bK = aR + bG
	bL = aS + 1
	if bL != 100 {
		aR = bK
		aw = aw + 4
		aS = bL
		goto ao
	}
	goto as
av:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aW = 152
aw:
	bU = 1
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE+843780+aW)))
	eG = m.Env.PyObject_Hash(m, eF)
	a = m.M
	if eG == -1 {
		goto ax
	}
	bV = aW + 4
	if bV == 596 {
		goto ay
	}
	aW = bV
	goto aw
au:
	bR = az + 4
	if bR != 0 {
		aT = aT + bN
		az = bR
		goto at
	}
	goto av
ay:
	aX = 0
	eH = m.G1
	bW = m.Env.PyLong_FromLong(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[151]))) = bW
	if bW == aX {
		c = aX
		d = bU
		goto a
	}
	bX = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bX == 0 {
		goto f
	}
	eI = m.G1
	V = m.Env.PyUnicode_FromStringAndSize(m, eI+80167, int32(9))
	a = m.M
	if V == 0 {
		goto f
	}
	W = m.Env.PyObject_GetItem(m, bX, V)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if W == 0 {
		goto f
	}
	b0 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if b0 == -1 {
		goto f
	}
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[152]))) = b0
az:
	eM = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	b4 = 1
	X = m.Env.PyTuple_Pack(m, b4, k)
	a = m.M
	if X == 0 {
		goto aA
	}
	b5 = m.G1
	b6 = Fn10092(m, 0, b5+746656, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[153]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		b9 = b6
		goto aB
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[153])))
	b9 = eO
aB:
	if b9 != 0 {
		goto v
	}
aA:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto v
	}
	c = 1
	d = b4
	goto a
ax:
	c = 0
	d = bU
	goto a
f:
	b3 = 1
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[152]))) = b3
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto az
	}
	c = 1
	d = b3
	goto a
v:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
	aY = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[153])))
	ca = Fn10092(m, eR, aY+746744, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[154]))) = ca
	if ca != 0 {
		goto aD
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto c
	}
aD:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[155])))
	if eU == 0 {
		goto aE
	}
	aZ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[144])))
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[156])))
	eX = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[157])))
	eY = m.Env.PyObject_SetAttr(m, eV, eW, eX)
	a = m.M
	if eY < 0 {
		goto c
	}
aE:
	a0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a0 == 0 {
		goto c
	}
	eZ = m.G1
	e0 = m.Env.PyDict_GetItemString(m, a0, eZ+58638)
	a = m.M
	if e0 != 0 {
		goto aF
	}
	cb = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	e2 = m.Env.PyDict_SetItemString(m, a0, cb+58638, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
aF:
	e3 = Fn10093(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn10094(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn10095(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn10096(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn10097(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn10098(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[158])))
	O = Fn10099(m, fa)
	a = m.M
	if O == 0 {
		goto c
	}
	cc = 0
	cd = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[145])))
	fc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[158])))
	fd = m.Env.PyDict_SetItem(m, fb, fc, O)
	a = m.M
	if cc <= fd {
		goto aG
	}
	a8 = 1
	a9 = O
	ba = cc
w:
	dX = 0
	ai = a8
	S = a9
	aj = dX
	ak = dX
	al = ba
h:
	dY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dY {
		goto x
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dZ
	if dZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if al == 0 {
		am = ai
		an = aj
		ao = ak
		goto i
	}
	g = ai
	h = aj
	i = ak
	j = al
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		am = g
		an = h
		ao = i
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		am = g
		an = h
		ao = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = g
	an = h
	ao = i
i:
	if an == 0 {
		ap = am
		aq = ao
		goto j
	}
	J = am
	K = an
	L = ao
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		ap = J
		aq = L
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		ap = J
		aq = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ap = J
	aq = L
j:
	if aq != 0 {
		e = ap
		f = aq
		goto b
	}
	c = 1
	d = ap
	goto a
c:
	d6 = 1
	c = d6
	d = d6
	goto a
b:
	bb = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d4 {
		c = bb
		d = e
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	if d5 != 0 {
		c = bb
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bb
	d = e
	goto a
aG:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	aA = 1
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[159])))
	P = Fn10099(m, ff)
	a = m.M
	if P == 0 {
		c = aA
		d = 2
		goto a
	}
	a1 = 0
	cg = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[145])))
	fh = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[159])))
	fi = m.Env.PyDict_SetItem(m, fg, fh, P)
	a = m.M
	if !(a1 <= fi) {
		a8 = 2
		a9 = P
		ba = a1
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[158])))
	v = Fn10100(m, fk)
	a = m.M
	if v == 0 {
		c = aA
		d = 4
		goto a
	}
	fl = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[160])))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if ck == 0 {
		goto aH
	}
	fn = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, v, cj)
	a = m.M
	q = fn
aI:
	if q != 0 {
		goto aJ
	}
	a8 = 4
	a9 = v
	ba = a1
	goto w
aH:
	fo = m.Env.PyObject_GetAttr(m, v, cj)
	a = m.M
	q = fo
	goto aI
aJ:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[158])))
	w = Fn10100(m, fq)
	a = m.M
	if w == 0 {
		cn = 0
		g = 4
		h = cn
		i = cn
		j = q
		goto d
	}
	fr = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[161])))
	fs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cp == 0 {
		goto aK
	}
	ft = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, w, co)
	a = m.M
	o = ft
aL:
	a2 = 4
	aB = 0
	if o == aB {
		a6 = w
		a7 = aB
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fw = m.G10
	if fv != fw {
		goto aM
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if cs <= 1073741823 {
		goto aN
	}
	r = o
l:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[158])))
	x = Fn10100(m, fz)
	a = m.M
	if x == 0 {
		a6 = r
		a7 = aB
		goto k
	}
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[161])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cx == 0 {
		goto aO
	}
	fC = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, x, cw)
	a = m.M
	s = fC
aP:
	if s != 0 {
		goto aQ
	}
	ai = a2
	S = r
	aj = x
	ak = aB
	al = q
	goto h
aK:
	fu = m.Env.PyObject_GetAttr(m, w, co)
	a = m.M
	o = fu
	goto aL
k:
	ai = a2
	S = a6
	aj = 0
	ak = a7
	al = q
	goto h
C:
	g = 4
	h = dW
	i = 0
	j = q
	goto d
D:
	if 1073741823 < a3 {
		r = aC
		goto l
	}
	cv = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		r = aC
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = aC
	goto l
aM:
	cu = m.Env.PyObject_Str(m, o)
	a = m.M
	if cu == 0 {
		dW = o
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = cu
	a3 = fx
	goto D
aN:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	aC = o
	a3 = ct
	goto D
aO:
	fD = m.Env.PyObject_GetAttr(m, x, cw)
	a = m.M
	s = fD
	goto aP
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	fE = m.G11
	if s == fE {
		goto F
	}
	fF = m.G12
	if s == fF {
		goto F
	}
	fG = m.G5
	if s != fG {
		goto aR
	}
F:
	fH = m.G11
	cC = base.B2i32(s == fH)
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	fI = m.G12
	fJ = m.G11
	if cC != 0 {
		goto aT
	}
	y = fI
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cF + 1
aV:
	Q = m.Env.PyNumber_Multiply(m, r, y)
	a = m.M
	if Q == 0 {
		a6 = r
		a7 = y
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	R = m.Env.PyNumber_Add(m, q, Q)
	a = m.M
	if R == 0 {
		dW = Q
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto J
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	cO = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[145])))
	fL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[162])))
	fM = m.Env.PyDict_SetItem(m, fK, fL, R)
	a = m.M
	if 0 <= fM {
		goto aW
	}
	e = 4
	f = R
	goto b
aR:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cA <= cB {
		cC = cB
		goto aS
	}
	ai = a2
	S = r
	aj = cA
	ak = s
	al = q
	goto h
aT:
	y = fJ
	goto aU
aW:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	a4 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[163])))
	fO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[164])))
	fP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[165])))
	b = Fn10101(m, fN, fO, fP)
	a = m.M
	if b == 0 {
		c = aA
		d = 7
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		e = 7
		f = b
		goto b
	}
	cR = 7
	cS = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[166])))
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[167])))
	fS = m.Env.PyDict_SetItem(m, u, fQ, fR)
	a = m.M
	if fS < 0 {
		J = cR
		K = u
		L = b
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fU = m.G9
	fV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[168])))
	if fT != fU {
		goto aX
	}
	fW = m.Env.PyDict_SetItem(m, b, cT, u)
	a = m.M
	cU = fW
aY:
	if cU < 0 {
		J = cR
		K = u
		L = b
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aZ
	}
	e = 22
	f = b
	goto b
aX:
	fX = m.Env.PyObject_SetItem(m, b, cT, u)
	a = m.M
	cU = fX
	goto aY
aZ:
	cX = 22
	cY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[166])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[167])))
	f0 = m.Env.PyDict_SetItem(m, t, fY, fZ)
	a = m.M
	if f0 < 0 {
		J = cX
		K = t
		L = b
		goto g
	}
	Y = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	f2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[164])))
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[170])))
	l = Fn10102(m, Y+746512, f1, f2, f3, f4)
	a = m.M
	if l == 0 {
		J = cX
		K = t
		L = b
		goto g
	}
	f5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[171])))
	cZ = 0
	c0 = m.Env.PyObject_CallObject(m, f7, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = c0
	a5 = 22
	if c0 == cZ {
		g = a5
		h = t
		i = b
		j = l
		goto d
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[162])))
	c1 = Fn10100(m, f9)
	a = m.M
	if c1 == 0 {
		g = a5
		h = t
		i = b
		j = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = t
	ga = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = c1
	gb = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = gb + 5570
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
	if Z == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gd = m.G9
	ge = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[172])))
	if gc != gd {
		goto a0
	}
	gf = m.Env.PyDict_SetItem(m, b, c2, l)
	a = m.M
	c3 = gf
a1:
	c4 = 0
	if c3 < c4 {
		g = a5
		h = c4
		i = b
		j = l
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	aa = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[164])))
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	z = Fn10102(m, aa+746528, gh, gi, gj, gk)
	a = m.M
	if z != 0 {
		goto a2
	}
	e = 26
	f = b
	goto b
a0:
	gg = m.Env.PyObject_SetItem(m, b, c2, l)
	a = m.M
	c3 = gg
	goto a1
a2:
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = m.G9
	gp = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[175])))
	if gm != gn {
		goto a3
	}
	gq = m.Env.PyDict_SetItem(m, b, c7, z)
	a = m.M
	c8 = gq
a4:
	c9 = 0
	if c9 <= c8 {
		goto a5
	}
	g = 26
	h = c9
	i = b
	j = z
	goto d
a3:
	gr = m.Env.PyObject_SetItem(m, b, c7, z)
	a = m.M
	c8 = gr
	goto a4
a5:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ab = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
	gv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	A = Fn10102(m, ab+746544, gs, gt, gu, gv)
	a = m.M
	if A == 0 {
		e = 32
		f = b
		goto b
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gy = m.G9
	gz = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[178])))
	if gx != gy {
		goto a6
	}
	gA = m.Env.PyDict_SetItem(m, b, dc, A)
	a = m.M
	dd = gA
a7:
	de = 0
	if de <= dd {
		goto a8
	}
	g = 32
	h = de
	i = b
	j = A
	goto d
a6:
	gB = m.Env.PyObject_SetItem(m, b, dc, A)
	a = m.M
	dd = gB
	goto a7
a8:
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ac = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[179])))
	gD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[164])))
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	gF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	B = Fn10102(m, ac+746560, gC, gD, gE, gF)
	a = m.M
	if B == 0 {
		e = 43
		f = b
		goto b
	}
	gG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = m.G9
	gJ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[181])))
	if gH != gI {
		goto a9
	}
	gK = m.Env.PyDict_SetItem(m, b, dh, B)
	a = m.M
	di = gK
ba:
	dj = 0
	if dj <= di {
		goto bb
	}
	g = 43
	h = dj
	i = b
	j = B
	goto d
a9:
	gL = m.Env.PyObject_SetItem(m, b, dh, B)
	a = m.M
	di = gL
	goto ba
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ad = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[182])))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[183])))
	C = Fn10102(m, ad+746576, gM, gN, gO, gP)
	a = m.M
	if C == 0 {
		e = 51
		f = b
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G9
	gT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[184])))
	if gR != gS {
		goto bc
	}
	gU = m.Env.PyDict_SetItem(m, b, dm, C)
	a = m.M
	dn = gU
bd:
	do = 0
	if do <= dn {
		goto be
	}
	g = 51
	h = do
	i = b
	j = C
	goto d
bc:
	gV = m.Env.PyObject_SetItem(m, b, dm, C)
	a = m.M
	dn = gV
	goto bd
be:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ae = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[185])))
	gX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	gY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[186])))
	D = Fn10102(m, ae+746592, gW, gX, gY, gZ)
	a = m.M
	if D == 0 {
		e = 66
		f = b
		goto b
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = m.G9
	g3 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[187])))
	if g1 != g2 {
		goto bf
	}
	g4 = m.Env.PyDict_SetItem(m, b, dr, D)
	a = m.M
	ds = g4
bg:
	dt = 0
	if dt <= ds {
		goto bh
	}
	g = 66
	h = dt
	i = b
	j = D
	goto d
bf:
	g5 = m.Env.PyObject_SetItem(m, b, dr, D)
	a = m.M
	ds = g5
	goto bg
bh:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	af = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[188])))
	g7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164])))
	g8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	g9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[189])))
	E = Fn10102(m, af+746608, g6, g7, g8, g9)
	a = m.M
	if E == 0 {
		e = 77
		f = b
		goto b
	}
	ha = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hc = m.G9
	hd = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[190])))
	if hb != hc {
		goto bi
	}
	he = m.Env.PyDict_SetItem(m, b, dw, E)
	a = m.M
	dx = he
bj:
	dy = 0
	if dy <= dx {
		goto bk
	}
	g = 77
	h = dy
	i = b
	j = E
	goto d
bi:
	hf = m.Env.PyObject_SetItem(m, b, dw, E)
	a = m.M
	dx = hf
	goto bj
bk:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto T
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	ag = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[191])))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[164])))
	hi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	hj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[192])))
	F = Fn10102(m, ag+746624, hg, hh, hi, hj)
	a = m.M
	if F == 0 {
		e = 91
		f = b
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = m.G9
	hn = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[193])))
	if hl != hm {
		goto bl
	}
	ho = m.Env.PyDict_SetItem(m, b, dB, F)
	a = m.M
	dC = ho
bm:
	dD = 0
	if dD <= dC {
		goto bn
	}
	g = 91
	h = dD
	i = b
	j = F
	goto d
bl:
	hp = m.Env.PyObject_SetItem(m, b, dB, F)
	a = m.M
	dC = hp
	goto bm
bn:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	dG = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[163])))
	hr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[148])))
	H = Fn10104(m, hq, hr, b)
	a = m.M
	if H == 0 {
		e = 7
		f = b
		goto b
	}
	hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	dH = 0
	dI = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[145])))
	hu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[163])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, H)
	a = m.M
	if !(dH <= hv) {
		g = 7
		h = dH
		i = b
		j = H
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	ah = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[194])))
	hx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[164])))
	hy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[145])))
	hz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[195])))
	I = Fn10102(m, ah+746640, hw, hx, hy, hz)
	a = m.M
	if I == 0 {
		c = aA
		d = 104
		goto a
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dN = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[145])))
	hC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[194])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, I)
	a = m.M
	if !(0 <= hD) {
		e = 104
		f = I
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		goto c
	}
	aD = 1
	dQ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[196])))
	hF = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[197])))
	hG = m.Env.PyDict_SetItem(m, p, hE, hF)
	a = m.M
	if hG < 0 {
		e = aD
		f = p
		goto b
	}
	dR = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[198])))
	hI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[199])))
	hJ = m.Env.PyDict_SetItem(m, p, hH, hI)
	a = m.M
	if hJ < 0 {
		e = aD
		f = p
		goto b
	}
	dS = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[200])))
	hL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[201])))
	hM = m.Env.PyDict_SetItem(m, p, hK, hL)
	a = m.M
	if hM < 0 {
		e = aD
		f = p
		goto b
	}
	dT = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[145])))
	hO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[202])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, p)
	a = m.M
	if hP < 0 {
		e = aD
		f = p
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
ac:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto e
	}
	hY = m.G1
	hZ = m.G3
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+58633)
	a = m.M
	goto e
ae:
	ef = 0
	goto af
}
