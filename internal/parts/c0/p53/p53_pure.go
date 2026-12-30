//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p52"
	"unsafe"
)

func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, eO, b, eP, aY, aZ, bB, eQ, eR, G, au, eS, eT, eU, av, bC int32
	var c, z, bD, bE, eV, eW, A, bF, bG, aw, eX, eY, eZ, bH, bI, e0 int32
	var bJ, e1, bK, e2, e3, B, bL, bM, bN, e4, bO, e5, bP, e6, e7, p int32
	var e8, e9, fa, fb, bQ, bR, bS, bT, fc, bU, fd, bV, fe, ff, fg, fh int32
	var bW, H, fi, a0, I, fj, bX, a1, bY, a2, bZ, fk, J, v, w, fl int32
	var b0, fm, b1, fn, fo, q, b2, b3, fp, fq, ax, b4, a3, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, ad, cg, fr, f, fs, K, ft, r int32
	var fu, fv, fw, ae, a4, a5, ch, ci, a6, a7, cj, a8, fx, a9, ck, fy int32
	var cl, ba, cm, bb, bc, cn, co, bd, cp, fz, k, ay, fA, fB, cq, cr int32
	var cs, Y, az, aA, fC, fD, aB, ct, cu, cv, cw, aC, aD, aE, aF, cx int32
	var cy, fE, fF, fG, cz, l, cA, fH, cB, fI, cC, fJ, fK, d, cD, h int32
	var cE, cF, cG, fL, fM, fN, be, fO, fP, fQ, fR, cH, fS, cI, fT, fU int32
	var L, fV, fW, fX, cJ, cK, cL, fY, fZ, f0, f1, f2, aG, cM, cN, cO int32
	var cP, cQ, cR, bf, cS, cT, cU, cV, f3, cW, cX, f4, f5, cY, f6, cZ int32
	var f7, f8, C, c0, c1, c2, f9, c3, ga, c4, gb, gc, s, gd, ge, gf int32
	var gg, c5, c6, c7, c8, c9, gh, da, gi, db, gj, gk, gl, gm, dc, N int32
	var gn, bg, O, gp, dd, bh, de, bi, df, gq, P, x, y, gr, dg, gs int32
	var dh, gt, gu, t, di, dj, gv, gw, aH, dk, bj, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, af, dw, gx, g, gy, Q, gz, u, gA, gB int32
	var gC, ag, bk, bl, dx, dy, bm, bn, dz, bo, gD, bp, dA, gE, dB, bq int32
	var dC, br, bs, dD, dE, bt, dF, gF, n, aI, gG, gH, dG, dH, dI, Z int32
	var aJ, aK, gI, gJ, aL, dJ, dK, dL, dM, aM, aN, aO, aP, dN, dO, gK int32
	var gL, gM, dP, o, dQ, gN, dR, gO, dS, gP, gQ, e, dT, i, dU, dV int32
	var dW, gR, gS, gT, bu, gU, gV, gW, gX, dX, gY, dY, gZ, g0, R, g1 int32
	var g2, g3, dZ, d0, d1, g4, g5, g6, g7, g8, aQ, d2, d3, d4, d5, d6 int32
	var d7, bv, d8, d9, ea, eb, g9, ec, ed, ha, ee, ef, eg, D, S, T int32
	var U, aR, aa, eh, ei, hb, hc, hd, he, hf, hg, bw, ah, ai, aj, ak int32
	var bx, al, ej, aS, ek, el, em, en, eo, ep, E, V, W, X, aT, ab int32
	var eq, er, hh, hi, hj, hk, hl, hm, by, am, an, ao, ap, bz, aq, es int32
	var aU, et, eu, ev, ew, ex, ey, ez, eA, j, eB, ar, as, eC, eD, F int32
	var aV, eE, eF, aW, eG, eH, eI, ac, eJ, eK, aX, eL, eM, eN, at int32
	var hn int64
	_, _, _, _ = eU, eZ, fD, gJ
	bA = 0
	eO = m.G0
	b = eO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	eP = m.G1
	hn = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	if l3 == bA {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto h
	}
	if aY == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 51742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 98896
	eX = m.G10
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aw+98279, b)
	a = m.M
h:
	eN = m.G1
	Fn4117(m, eN+51713, 831, eN+1880)
	a = m.M
	at = 0
k:
	m.G0 = b + 112
	return at
l:
	if A == 0 {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto m
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX == 0 {
		at = ac
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eL {
		at = ac
		goto k
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eM
	if eM != 0 {
		at = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	at = ac
	goto k
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
o:
	eI = m.G1
	Fn4117(m, eI+51713, F, eI+1880)
	a = m.M
	ac = 0
	goto l
p:
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		F = as
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD
	if eD != 0 {
		F = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	F = as
	goto e
a:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eB == 0 {
		F = j
		goto e
	}
	ar = eB
	as = j
	goto p
ay:
	e0 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bK == 0 {
		goto az
	}
	e2 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	B = e2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	if B != 0 {
		goto aB
	}
	F = 833
	goto e
aC:
	if G == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto h
q:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
aD:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if A != 0 {
		goto ay
	}
	j = 832
	goto a
K:
	if l2 != 1 {
		goto ax
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	c = av
	goto q
L:
	eQ = m.G1
	eR = Fn4188(m, l3, l1+l2<<2, b+64, b+60, l2, aY, eQ+51742)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eR < 0 {
		goto aC
	}
	if l2 != 0 {
		c = G
		goto q
	}
	if G != 0 {
		c = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 51742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 98896
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, au+98279, b+32)
	a = m.M
	goto h
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	goto L
az:
	e3 = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	B = e3
	goto aA
aB:
	bL = Fn4195(m, A, B)
	a = m.M
	if !(0 <= bL) {
		ar = B
		as = 833
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if bL == 0 {
		goto O
	}
	e4 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if bP == 0 {
		goto aG
	}
	e6 = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, bO)
	a = m.M
	p = e6
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto aI
	}
	F = 833
	goto e
P:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	j = ez
	goto a
Q:
	es = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = J
	if aU == 0 {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto r
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		goto s
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		j = aq
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ex {
		j = aq
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	if ey != 0 {
		j = aq
		goto a
	}
	ez = aq
	eA = v
	goto P
i:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz
	*(*int32)(unsafe.Add(a, uint32(am))) = bz
	aq = an
	goto Q
f:
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	Fn4105(m, E)
	a = m.M
	Fn4105(m, E)
	a = m.M
	Fn4105(m, W)
	a = m.M
	Fn4105(m, X)
	a = m.M
	Fn4270(m, aT, b+84, b+80, b+76)
	a = m.M
	Fn4118(m, aT, b+96, b+92, b+88)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eq {
		goto R
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = er
	if er != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4119(m, aT, hh, hi, hj)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4186(m, aT, hk, hl, hm)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	am = b + 76
	an = V
	ao = b + 80
	ap = b + 84
	goto i
S:
	ej = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = P
	if aS == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if x == 0 {
		j = al
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		j = al
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep == 0 {
		ez = al
		eA = x
		goto P
	}
	j = al
	goto a
j:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx
	*(*int32)(unsafe.Add(a, uint32(ah))) = bx
	al = ai
	goto S
g:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn4105(m, T)
	a = m.M
	Fn4105(m, D)
	a = m.M
	Fn4105(m, D)
	a = m.M
	Fn4105(m, U)
	a = m.M
	Fn4270(m, aR, b+88, b+92, b+96)
	a = m.M
	Fn4118(m, aR, b+76, b+80, b+84)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		goto T
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ei
	if ei != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4119(m, aR, hb, hc, hd)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn4186(m, aR, he, hf, hg)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	ah = b + 96
	ai = S
	aj = b + 92
	ak = b + 88
	goto j
b:
	ee = m.G5
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ef {
		ac = ee
		goto l
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = ef + 1
	ac = eg
	goto l
O:
	f5 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[4])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cZ == 0 {
		goto aJ
	}
	f7 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	C = f7
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if C != 0 {
		goto aL
	}
	F = 846
	goto e
aG:
	e7 = m.Env.PyObject_GetAttr(m, c, bO)
	a = m.M
	p = e7
	goto aH
aI:
	e8 = m.G31
	if p == e8 {
		goto U
	}
	e9 = m.G30
	if p == e9 {
		goto U
	}
	fa = m.G5
	if p != fa {
		goto aM
	}
U:
	fb = m.G31
	bR = base.B2i32(p == fb)
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bR != 0 {
		goto O
	}
	fc = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[3])))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if bV == 0 {
		goto aO
	}
	fe = m.G31
	ff = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, c, bU, fe)
	a = m.M
	bW = ff
aP:
	if 0 <= bW {
		goto aQ
	}
	j = 834
	goto a
aM:
	bQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bQ {
		bR = bQ
		goto aN
	}
	j = 833
	goto a
aO:
	fg = m.G31
	fh = m.Env.PyObject_SetAttr(m, c, bU, fg)
	a = m.M
	bW = fh
	goto aP
aQ:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a0 = fi
aR:
	I = *(*int32)(unsafe.Add(a, uint32(a0)))
	if I == 0 {
		goto aS
	}
	fj = m.G5
	if I != fj {
		goto aT
	}
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bX != 0 {
		a0 = bX
		goto aR
	}
	a1 = 0
	J = a1
	v = a1
	w = a1
aU:
	fl = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[5])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if b1 == 0 {
		goto aV
	}
	fn = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	q = fn
aW:
	if q == 0 {
		goto W
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b2 + 1
aX:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ax = m.Env.PyObject_VectorcallMethod(m, fq, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto v
	}
	a3 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b6 = a3
aZ:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if ax == 0 {
		goto W
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b8 {
		goto X
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b9
	if b9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	if w == 0 {
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if v == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
a0:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
a1:
	fk = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	v = fk
	w = a2
	goto aU
aV:
	fo = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	q = fo
	goto aW
W:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	cg = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if cg == ad {
		f = ad
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	f = fr
a2:
	fs = m.G65
	K = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = m.G64
	if f == K {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(ft)))
	if f == r {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if -1 < fv {
		goto Y
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fw&64 == 0 {
		goto Y
	}
	if K == 0 {
		goto a3
	}
	ae = 1
	if f == K {
		k = ae
		goto c
	}
	if f == r {
		k = ae
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if a4 != 0 {
		goto a4
	}
	a5 = f
a5:
	if a5 == 0 {
		goto a6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if ch != K {
		a5 = ch
		goto a5
	}
	k = ae
c:
	ay = k
z:
	cq = ay
a7:
	if cq == 0 {
		goto a8
	}
y:
	cr = m.G1
	Fn4117(m, cr+51713, 836, cr+1880)
	a = m.M
	Fn4118(m, H, b+108, b+100, b+104)
	a = m.M
	cs = m.Env.PyThreadState_Get(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto Z
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fC == Y {
		goto Z
	}
	fD = m.Env.PyException_SetTraceback(m, aA, Y)
	a = m.M
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+88))
	*(*int32)(unsafe.Add(a, uint32(cs)+88)) = aA
	if aB == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	aC = 838
	aD = b + 104
	aE = b + 100
	aF = b + 108
	if Y == 0 {
		am = aD
		an = aC
		ao = aE
		ap = aF
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		am = aD
		an = aC
		ao = aE
		ap = aF
		goto i
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		am = aD
		an = aC
		ao = aE
		ap = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	am = aD
	an = aC
	ao = aE
	ap = aF
	goto i
aY:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5
	goto aZ
a8:
	fE = m.G71
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn4116(m, H, fF)
	a = m.M
	if fG != 0 {
		goto a9
	}
	aq = 836
	goto Q
Y:
	fA = m.Env.PyErr_GivenExceptionMatches(m, f, K)
	a = m.M
	if fA != 0 {
		goto y
	}
	fB = m.Env.PyErr_GivenExceptionMatches(m, f, r)
	a = m.M
	cq = fB
	goto a7
a3:
	cl = 1
	if f == r {
		k = cl
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ba == 0 {
		goto ba
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if 1 <= cm {
		goto bb
	}
	ay = 0
	goto z
a6:
	fx = m.G14
	if K == fx {
		k = ae
		goto c
	}
	a9 = f
bc:
	if a9 == 0 {
		goto bd
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if ck != r {
		a9 = ck
		goto bc
	}
	k = ae
	goto c
a4:
	ci = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if !(1 <= ci) {
		ay = 0
		goto z
	}
	a6 = a4 + 16
	a7 = ci + -1
be:
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = base.B2i32(cj == K) | base.B2i32(cj == r)
	if a8 != 0 {
		k = a8
		goto c
	}
	if a7 != 0 {
		a6 = a6 + 4
		a7 = a7 + -1
		goto be
	}
	k = a8
	goto c
bd:
	fy = m.G14
	ay = base.B2i32(r == fy)
	goto z
ba:
	bd = f
bf:
	if bd == 0 {
		goto bg
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if cp != r {
		bd = cp
		goto bf
	}
	k = cl
	goto c
bb:
	bb = ba + 16
	bc = cm + -1
bh:
	cn = *(*int32)(unsafe.Add(a, uint32(bb)))
	co = base.B2i32(cn == r)
	if cn == r {
		k = co
		goto c
	}
	if bc != 0 {
		bb = bb + 4
		bc = bc + -1
		goto bh
	}
	k = co
	goto c
bg:
	fz = m.G14
	k = base.B2i32(r == fz)
	goto c
a9:
	cz = m.G1
	Fn4117(m, cz+51713, 836, cz+1880)
	a = m.M
	Fn4118(m, H, b+104, b+100, b+108)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cA + 1
bi:
	fH = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[7])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cC == 0 {
		goto bj
	}
	fJ = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	d = fJ
bk:
	if d == 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
bl:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bm
	}
	cE = 0
	E = d
	V = 841
	W = cE
	X = cE
	goto f
bj:
	fK = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	d = fK
	goto bk
bn:
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4105(m, f3)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4105(m, f4)
	a = m.M
	Fn4119(m, H, w, J, v)
	a = m.M
	goto b
aa:
	bf = 0
	E = bf
	V = 840
	W = bf
	X = bf
	goto f
bm:
	cF = 0
	cG = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[8])))
	fM = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[9])))
	fN = m.Env.PyDict_SetItem(m, h, fL, fM)
	a = m.M
	if !(cF <= fN) {
		E = d
		V = 841
		W = h
		X = cF
		goto f
	}
	be = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[10])))
	fQ = m.Env.PyDict_SetItem(m, h, fP, l)
	a = m.M
	if !(be <= fQ) {
		E = d
		V = 841
		W = h
		X = be
		goto f
	}
	fR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[11])))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cI == 0 {
		goto bo
	}
	fT = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	L = fT
bp:
	if L != 0 {
		goto bq
	}
	E = d
	V = 843
	W = h
	X = be
	goto f
bo:
	fU = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	L = fU
	goto bp
bq:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[12])))
	fX = m.Env.PyDict_SetItem(m, h, fW, L)
	a = m.M
	if !(0 <= fX) {
		E = d
		V = 841
		W = h
		X = L
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	cL = 0
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[13])))
	f0 = m.Env.PyDict_SetItem(m, h, fZ, c)
	a = m.M
	if !(cL <= f0) {
		E = d
		V = 841
		W = h
		X = cL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aG = m.Env.PyObject_VectorcallMethod(m, f2, b+64, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto ag
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	if aG != 0 {
		goto bn
	}
	goto aa
aJ:
	f8 = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	C = f8
	goto aK
aL:
	c0 = Fn4297(m, A, C)
	a = m.M
	if !(0 <= c0) {
		ar = C
		as = 846
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	if c0 == 0 {
		goto b
	}
	f9 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[3])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if c4 == 0 {
		goto br
	}
	gb = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	s = gb
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto bt
	}
	F = 846
	goto e
br:
	gc = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	s = gc
	goto bs
bt:
	gd = m.G31
	if s == gd {
		goto aj
	}
	ge = m.G30
	if s == ge {
		goto aj
	}
	gf = m.G5
	if s != gf {
		goto bu
	}
aj:
	gg = m.G31
	c6 = base.B2i32(s == gg)
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	if c6 == c9 {
		goto b
	}
	gh = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[3])))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gi)+76))
	if db == 0 {
		goto bw
	}
	gj = m.G30
	gk = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c, da, gj)
	a = m.M
	dc = gk
bx:
	if 0 <= dc {
		goto by
	}
	j = 847
	goto a
bu:
	c5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= c5 {
		c6 = c5
		goto bv
	}
	j = 846
	goto a
bw:
	gl = m.G30
	gm = m.Env.PyObject_SetAttr(m, c, da, gl)
	a = m.M
	dc = gm
	goto bx
by:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bg = gn
bz:
	O = *(*int32)(unsafe.Add(a, uint32(bg)))
	if O == 0 {
		goto bA
	}
	gp = m.G5
	if O != gp {
		goto bB
	}
bA:
	dd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if dd != 0 {
		bg = dd
		goto bz
	}
	bh = 0
	P = bh
	x = bh
	y = bh
bC:
	gr = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[5])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dh == 0 {
		goto bD
	}
	gt = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	t = gt
bE:
	if t == 0 {
		goto al
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = di + 1
bF:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aH = m.Env.PyObject_VectorcallMethod(m, gw, b+64, int32(-2147483647), dj)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto C
	}
	bj = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dm = bj
bH:
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if aH == 0 {
		goto al
	}
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto am
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	if dp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if y == 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	ds = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ds {
		goto E
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dt
	if dt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if x == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
bB:
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = de + 1
bI:
	bi = *(*int32)(unsafe.Add(a, uint32(O)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < df {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = df + 1
bJ:
	gq = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	x = gq
	y = bi
	goto bC
bD:
	gu = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	t = gu
	goto bE
al:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	dw = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if dw == af {
		g = af
		goto bK
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	g = gx
bK:
	gy = m.G65
	Q = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = m.G64
	if g == Q {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(gz)))
	if g == u {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+84))
	if -1 < gB {
		goto an
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if gC&64 == 0 {
		goto an
	}
	if Q == 0 {
		goto bL
	}
	ag = 1
	if g == Q {
		n = ag
		goto d
	}
	if g == u {
		n = ag
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bk != 0 {
		goto bM
	}
	bl = g
bN:
	if bl == 0 {
		goto bO
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dx != Q {
		bl = dx
		goto bN
	}
	n = ag
d:
	aI = n
G:
	dG = aI
bP:
	if dG == 0 {
		goto bQ
	}
F:
	dH = m.G1
	Fn4117(m, dH+51713, 849, dH+1880)
	a = m.M
	Fn4118(m, N, b+108, b+104, b+100)
	a = m.M
	dI = m.Env.PyThreadState_Get(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto ao
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if gI == Z {
		goto ao
	}
	gJ = m.Env.PyException_SetTraceback(m, aK, Z)
	a = m.M
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(dI)+88))
	*(*int32)(unsafe.Add(a, uint32(dI)+88)) = aK
	if aL == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
H:
	if aJ == 0 {
		goto I
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dL {
		goto I
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	if dM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	aM = 851
	aN = b + 100
	aO = b + 104
	aP = b + 108
	if Z == 0 {
		ah = aN
		ai = aM
		aj = aO
		ak = aP
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dN {
		ah = aN
		ai = aM
		aj = aO
		ak = aP
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dO
	if dO != 0 {
		ah = aN
		ai = aM
		aj = aO
		ak = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ah = aN
	ai = aM
	aj = aO
	ak = aP
	goto j
bG:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto C
	}
	dm = dl
	goto bH
bQ:
	gK = m.G71
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = Fn4116(m, N, gL)
	a = m.M
	if gM != 0 {
		goto bR
	}
	al = 849
	goto S
an:
	gG = m.Env.PyErr_GivenExceptionMatches(m, g, Q)
	a = m.M
	if gG != 0 {
		goto F
	}
	gH = m.Env.PyErr_GivenExceptionMatches(m, g, u)
	a = m.M
	dG = gH
	goto bP
bL:
	dB = 1
	if g == u {
		n = dB
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bq == 0 {
		goto bS
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if 1 <= dC {
		goto bT
	}
	aI = 0
	goto G
bO:
	gD = m.G14
	if Q == gD {
		n = ag
		goto d
	}
	bp = g
bU:
	if bp == 0 {
		goto bV
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dA != u {
		bp = dA
		goto bU
	}
	n = ag
	goto d
bM:
	dy = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if !(1 <= dy) {
		aI = 0
		goto G
	}
	bm = bk + 16
	bn = dy + -1
bW:
	dz = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = base.B2i32(dz == Q) | base.B2i32(dz == u)
	if bo != 0 {
		n = bo
		goto d
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bW
	}
	n = bo
	goto d
bV:
	gE = m.G14
	aI = base.B2i32(u == gE)
	goto G
bS:
	bt = g
bX:
	if bt == 0 {
		goto bY
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dF != u {
		bt = dF
		goto bX
	}
	n = dB
	goto d
bT:
	br = bq + 16
	bs = dC + -1
bZ:
	dD = *(*int32)(unsafe.Add(a, uint32(br)))
	dE = base.B2i32(dD == u)
	if dD == u {
		n = dE
		goto d
	}
	if bs != 0 {
		br = br + 4
		bs = bs + -1
		goto bZ
	}
	n = dE
	goto d
bY:
	gF = m.G14
	n = base.B2i32(u == gF)
	goto d
bR:
	dP = m.G1
	Fn4117(m, dP+51713, 849, dP+1880)
	a = m.M
	Fn4118(m, N, b+100, b+104, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ + 1
b0:
	gN = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[7])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dS == 0 {
		goto b1
	}
	gP = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	e = gP
b2:
	if e == 0 {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
b3:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto b4
	}
	dU = 0
	D = e
	S = 854
	T = dU
	U = dU
	goto g
b1:
	gQ = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	e = gQ
	goto b2
b5:
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4105(m, g9)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4105(m, ha)
	a = m.M
	Fn4119(m, N, y, P, x)
	a = m.M
	goto b
J:
	bv = 0
	D = bv
	S = 853
	T = bv
	U = bv
	goto g
b4:
	dV = 0
	dW = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[8])))
	gS = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	gT = m.Env.PyDict_SetItem(m, i, gR, gS)
	a = m.M
	if !(dV <= gT) {
		D = e
		S = 854
		T = i
		U = dV
		goto g
	}
	bu = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[10])))
	gW = m.Env.PyDict_SetItem(m, i, gV, o)
	a = m.M
	if !(bu <= gW) {
		D = e
		S = 854
		T = i
		U = bu
		goto g
	}
	gX = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[11])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dY == 0 {
		goto b6
	}
	gZ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, c, dX)
	a = m.M
	R = gZ
b7:
	if R != 0 {
		goto b8
	}
	D = e
	S = 856
	T = i
	U = bu
	goto g
b6:
	g0 = m.Env.PyObject_GetAttr(m, c, dX)
	a = m.M
	R = g0
	goto b7
b8:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[12])))
	g3 = m.Env.PyDict_SetItem(m, i, g2, R)
	a = m.M
	if !(0 <= g3) {
		D = e
		S = 854
		T = i
		U = R
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	d1 = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[13])))
	g6 = m.Env.PyDict_SetItem(m, i, g5, c)
	a = m.M
	if !(d1 <= g6) {
		D = e
		S = 854
		T = i
		U = d1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	if aQ != 0 {
		goto b5
	}
	goto J
	goto J
}
func Fn6081(m *base.Module, l0 int32) int32 {
	a := m.M
	var fT, q, fU, bN, fV, fW, fX, bO, bP, aO, bd, bQ, bR, bS, bT, bU int32
	var bV, be, fY, fZ, f0, f1, bf, bW, bg, bX, f2, bY, bh, f3, bZ, f4 int32
	var b0, b1, b2, b3, b4, b5, b6, bi, u, ai, b7, b8, bj, f5, f6, ae int32
	var aP, R, f7, f8, b9, ca, f9, cb, cc, bk, aj, ga, gb, bl, aQ, bm int32
	var bn, aR, aS, bo, bp, aT, bq, gc, gd, cd, ce, aU, ge, aV, cf, cg int32
	var gf, ch, ci, br, aW, cj, ck, cl, bs, bt, cm, cn, co, cp, cq, bu int32
	var bv, gg, gh, gi, cr, aX, gj, cs, gk, ct, gl, gm, cu, ak, cv, cw int32
	var cx, cy, gn, gp, cz, gq, gr, gs, gt, bw, gu, gv, gw, gx, bx, gy int32
	var gz, cA, gA, gB, gC, gD, gE, gF, x, gG, gH, gI, af, cB, cC, gJ int32
	var gK, gL, cD, cE, gM, gN, ag, by, cF, gO, gP, gQ, cG, cH, gR, gS int32
	var B, gT, cI, gU, cJ, gV, gW, S, cK, cL, bz, cM, gX, gY, gZ, cN int32
	var cO, g0, g1, C, g2, cP, g3, cQ, g4, g5, T, cR, cS, cT, cU, r int32
	var cV, cW, cX, cY, s, cZ, c0, v, aY, bA, c1, g6, g7, p, c2, g8 int32
	var g9, c3, c4, al, ha, hb, hc, hd, D, c5, he, hf, hg, hh, c6, hi int32
	var hj, c7, c8, c9, da, db, dc, am, hk, hl, hm, hn, E, dd, ho, hp int32
	var hq, hr, de, hs, ht, df, dg, dh, di, dj, dk, an, hu, hv, hw, hx int32
	var F, dl, hy, hz, hA, hB, dm, hC, hD, dn, do, dp, dq, dr, ds, ao int32
	var hE, hF, hG, hH, G, dt, hI, hJ, hK, hL, du, hM, hN, dv, dw, dx int32
	var dy, dz, dA, hO, hP, U, hQ, dB, dC, hR, hS, hT, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, hU, hV, H, hW, dL, hX, dM, hY, hZ, V, bB, dN int32
	var dO, dP, dQ, t, aZ, a0, a1, dR, dS, dT, dU, c, dV, dW, e, dX int32
	var ap, bC, dY, h0, h1, b, dZ, h2, h3, d0, d1, bD, o, d2, aq, h4 int32
	var h5, h6, h7, I, h8, h9, ia, ib, d3, ic, id, d4, d5, d6, d7, ar int32
	var ie, ig, ih, ii, y, d8, ij, ik, bE, d9, il, im, in, ea, io, ip int32
	var eb, ec, ed, ee, as, iq, ir, is, it, z, ef, iu, iv, iw, ix, iy int32
	var eg, iz, iA, eh, ei, ej, ek, at, iB, iC, iD, iE, J, el, iF, iG int32
	var iH, iI, em, iJ, iK, en, eo, ep, eq, au, iL, iM, iN, iO, K, er int32
	var iP, iQ, iR, iS, es, iT, iU, et, eu, ev, ew, av, iV, iW, iX, iY int32
	var A, ex, iZ, i0, bF, ey, i1, i2, i3, ez, i4, i5, eA, eB, eC, eD int32
	var aw, i6, i7, i8, i9, L, eE, ja, jb, jc, jd, eF, je, jf, eG, eH int32
	var eI, eJ, ax, jg, jh, ji, jj, N, eK, jk, jl, jm, jn, eL, jo, jp int32
	var eM, eN, eO, eP, ay, jq, jr, js, jt, w, eQ, ju, bG, jv, jw, eR int32
	var jx, jy, O, jz, eS, jA, eT, jB, jC, bH, eU, eV, jD, jE, jF, jG int32
	var jH, eW, jI, jJ, eX, eY, eZ, e0, az, jK, jL, jM, jN, P, e1, jO int32
	var jP, jQ, jR, e2, jS, jT, e3, e4, e5, e6, jU, jV, Q, jW, e7, e8 int32
	var e9, fa, jX, jY, jZ, fb, fc, fd, fe, ff, fg, fh, fi, ah, fj, fk int32
	var j0, j1, j2, fl, fm, fn, fo, fp, fq, fr, fs, W, X, Y, Z, aa int32
	var ft, f, d, g, h, i, j, k, fu, fv, fw, fx, fy, fz, fA, bI int32
	var a2, a3, a4, a5, a6, a7, fB, fC, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, fD, fE, aK, aL, aM, aN, a8, a9, ba, bb, fF, fG, ab, ac int32
	var ad, fH, fI, fJ, fK, fL, j3, j4, j5, bJ, bK, fM, fN, l, n, j6 int32
	var fO, j7, j8, bL, fP, bc, j9, fQ, fR, ka, kb, kc, kd, ke, kf, fS int32
	var bM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f2, he, ho, hy, hI, hQ, h8, ij, iu, iv, iF, iP, iZ, ja, jk, ju
	_, _ = jO, jW
	fT = m.G0
	q = fT - 256
	m.G0 = q
	fU = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[17])))
	if bN == 0 {
		goto ai
	}
	if bN != l0 {
		goto aj
	}
	bM = 0
l:
	m.G0 = q + 256
	return bM
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ak:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[17]))) = l0
	aO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18]))) = aO
	bd = 0
	if aO != 0 {
		goto al
	}
	l = bd
	n = 1
b:
	j6 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[17])))
	if fO == 0 {
		goto am
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[18])))
	if l^1|base.B2i32(j8 == 0) != 0 {
		bc = fO
		goto an
	}
	bL = m.G1
	Fn6097(m, bL+21144, n, bL+1329)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[17])))
	if fP == 0 {
		goto d
	}
	bc = fP
an:
	j9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[17]))) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fQ {
		goto d
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fR
	if fR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
d:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[17])))
	if kf != 0 {
		goto ao
	}
	fS = -1
ap:
	bM = fS
	goto l
aj:
	fV = m.G1
	fW = m.G6
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+94952)
	a = m.M
	bM = -1
	goto l
al:
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ + 1
aq:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19]))) = bS
	if bS == 0 {
		l = bd
		n = 1
		goto b
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[20]))) = bU
	if bU == 0 {
		l = bd
		n = 1
		goto b
	}
	bV = 0
	be = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[17])))
	fZ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[19])))
	f0 = m.Env.PyObject_SetAttrString(m, fY, be+83040, fZ)
	a = m.M
	if !(bV <= f0) {
		l = bV
		n = 1
		goto b
	}
	f1 = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(f1)))
	if bf&-65536 == 51314688 {
		goto ar
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(q+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(q+36))) = int32(uint32(bf)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bg + 21149
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bg + 50801
	bX = q + 48
	f2 = m.Env.PyOS_snprintf(m, bX, int32(200), bg+74492, q+bW)
	a = m.M
	bY = 1
	bh = 0
	f3 = m.Env.PyErr_WarnEx(m, bh, bX, bY)
	a = m.M
	if f3 < bh {
		l = bh
		n = bY
		goto b
	}
ar:
	bZ = 0
	f4 = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[21]))) = b0
	if b0 == 0 {
		l = bZ
		n = 1
		goto b
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+98896, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[22]))) = b3
	if b3 == 0 {
		l = b1
		n = 1
		goto b
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+98896, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[23]))) = b6
	if b6 == 0 {
		l = b4
		n = 1
		goto b
	}
	bi = 0
	u = m.Env.PyBytes_FromStringAndSize(m, bi, int32(2298))
	a = m.M
	if u == bi {
		l = bi
		n = 1
		goto b
	}
	ai = u + 16
	b7 = 0
	b8 = b7
	bj = b7
as:
	f5 = m.G1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5+421392+bj))))
	ae = b8
	aP = f6 | 65280
	R = bj + 1
at:
	if aP&1 == 0 {
		goto au
	}
	f7 = m.G1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+421392+R))))
	*(*uint8)(unsafe.Add(a, uint32(ai+ae))) = uint8(f8)
	b9 = 1
	aR = ae + b9
	aS = R + b9
av:
	if 2298 <= uint32(aR) {
		goto aw
	}
	if aP&512 == 0 {
		b8 = aR
		bj = aS
		goto as
	}
	ae = aR
	aP = int32(uint32(aP) >> 1)
	R = aS
	goto at
aw:
	if aS != 1577 {
		goto ax
	}
	bo = 0
	bp = bo
	aT = bo
	bq = bo
ay:
	gc = m.G1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+420880+aT))))
	cd = gd & 127
	ce = 0
	aU = m.Env.PyUnicode_DecodeUTF8(m, ai+bp, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = aU
	if aU == ce {
		aV = aU
		goto m
	}
	if uint32(bq) < 15 {
		aV = aU
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, q+48)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(q)+48))
	aV = ge
m:
	if aV != 0 {
		goto az
	}
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	l = 0
	n = 1
	goto b
au:
	ca = R + 2
	f9 = m.G1
	cb = f9 + 421392 + R
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	bk = cc & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto aA
	}
	bl = ca
	aQ = aj
	bm = bk
o:
	bn = aQ + 3
	if bn == 0 {
		goto aB
	}
	base.MemoryCopy(m, ai+ae, ai+(ae-(bm+aQ))+-3, bn)
aB:
	aR = bn + ae
	aS = bl
	goto av
aA:
	if !(base.I32_extend8_s(aj) < 0) {
		bl = ca
		aQ = aj & 31
		bm = aj<<2&384 + bk
		goto o
	}
	ga = m.G1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+421392+R+2))))
	bl = R + 3
	aQ = gb
	bm = aj<<7&16256 + bk
	goto o
ax:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+73750)
	a = m.M
	bJ = 0
	bK = 1
	fM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fM {
		l = bJ
		n = bK
		goto b
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fN
	if fN != 0 {
		l = bJ
		n = bK
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = bJ
	n = bK
	goto b
aC:
	br = ch
	aW = -56
aD:
	cj = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+421328+aW+56))))
	cl = m.Env.PyBytes_FromStringAndSize(m, ai+br, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+820868+aW+660))) = cl
	if cl != 0 {
		goto aE
	}
	bs = 0
	bt = 1
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		l = bs
		n = bt
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	if cn != 0 {
		l = bs
		n = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = bs
	n = bt
	goto b
az:
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf+820868+aT+160))) = aV
	ch = bp + cd
	ci = bq + 1
	if ci != 111 {
		bp = ch
		aT = aT + 4
		bq = ci
		goto ay
	}
	goto aC
aF:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bu = 160
aG:
	bv = 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg+820868+bu)))
	gi = m.Env.PyObject_Hash(m, gh)
	a = m.M
	if gi == -1 {
		goto aH
	}
	cr = bu + 4
	if cr != 660 {
		bu = cr
		goto aG
	}
	aX = 0
	gj = m.G1
	cs = m.Env.PyLong_FromLong(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[24]))) = cs
	if cs == aX {
		l = aX
		n = bv
		goto b
	}
	gk = m.G1
	ct = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[25]))) = ct
	if ct == 0 {
		l = aX
		n = bv
		goto b
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		goto c
	}
	gm = m.G8
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	cu = 1
	ak = m.Env.PyTuple_Pack(m, cu, q)
	a = m.M
	if ak == 0 {
		goto aI
	}
	cv = m.G1
	cw = Fn6082(m, 0, cv+709024, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[26]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		cz = cw
		goto aJ
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[26])))
	cz = gp
aJ:
	if cz != 0 {
		goto q
	}
aI:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto q
	}
	l = 1
	n = cu
	goto b
aE:
	co = aW + 4
	if co != 0 {
		br = br + ck
		aW = co
		goto aD
	}
	goto aF
c:
	fL = 1
	l = fL
	n = fL
	goto b
f:
	if ad == 0 {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fH {
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	if ac == 0 {
		l = x
		n = ab
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		l = x
		n = ab
		goto b
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		l = x
		n = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	l = x
	n = ab
	goto b
r:
	fF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fF {
		ab = a8
		ac = a9
		ad = bb
		goto f
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fG
	if fG != 0 {
		ab = a8
		ac = a9
		ad = bb
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	ab = a8
	ac = a9
	ad = bb
	goto f
g:
	if aM == 0 {
		ab = aK
		ac = aL
		ad = aN
		goto f
	}
	a8 = aK
	a9 = aL
	ba = aM
	bb = aN
	goto r
j:
	fD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fD {
		aK = aF
		aL = aG
		aM = aH
		aN = aJ
		goto g
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fE
	if fE != 0 {
		aK = aF
		aL = aG
		aM = aH
		aN = aJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aK = aF
	aL = aG
	aM = aH
	aN = aJ
	goto g
h:
	if aD == 0 {
		aK = aA
		aL = aB
		aM = aC
		aN = aE
		goto g
	}
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	goto j
s:
	fB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fB {
		aA = a2
		aB = a4
		aC = a5
		aD = a6
		aE = a7
		goto h
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fC
	if fC != 0 {
		aA = a2
		aB = a4
		aC = a5
		aD = a6
		aE = a7
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aA = a2
	aB = a4
	aC = a5
	aD = a6
	aE = a7
	goto h
t:
	bI = 0
	a2 = fy
	a3 = fz
	a4 = bI
	a5 = bI
	a6 = fA
	a7 = bI
	goto s
u:
	fy = 9
	fz = fw
	fA = fx
	goto t
a:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto v
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		aA = f
		aB = h
		aC = i
		aD = j
		aE = k
		goto h
	}
	a2 = f
	a3 = g
	a4 = h
	a5 = i
	a6 = j
	a7 = k
	goto s
e:
	ft = 0
	f = W
	d = X
	g = Y
	h = ft
	i = Z
	j = aa
	k = ft
	goto a
w:
	W = fp
	X = fq
	Y = 0
	Z = fr
	aa = fs
	goto e
x:
	f = 39
	d = e
	g = b
	h = fn
	i = c
	j = o
	k = fo
	goto a
aH:
	l = 0
	n = bv
	goto b
q:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr != 0 {
		goto c
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[27])))
	if gt == 0 {
		goto aL
	}
	bw = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[17])))
	gv = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[28])))
	gw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29])))
	gx = m.Env.PyObject_SetAttr(m, gu, gv, gw)
	a = m.M
	if gx < 0 {
		goto c
	}
aL:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto c
	}
	gy = m.G1
	gz = m.Env.PyDict_GetItemString(m, bx, gy+21149)
	a = m.M
	if gz != 0 {
		goto aM
	}
	cA = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[17])))
	gB = m.Env.PyDict_SetItemString(m, bx, cA+21149, gA)
	a = m.M
	if gB < 0 {
		goto c
	}
aM:
	gC = Fn6083(m)
	a = m.M
	if gC < 0 {
		goto c
	}
	gD = Fn6084(m)
	a = m.M
	if gD < 0 {
		goto c
	}
	gE = Fn6085(m)
	a = m.M
	if gE < 0 {
		goto c
	}
	gF = Fn6086(m)
	a = m.M
	if gF < 0 {
		goto c
	}
	x = 1
	gG = Fn6087(m)
	a = m.M
	if !(0 <= gG) {
		l = x
		n = 1
		goto b
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[30])))
	af = Fn6088(m, gI)
	a = m.M
	if af == 0 {
		l = x
		n = 3
		goto b
	}
	cB = 0
	cC = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[18])))
	gK = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[30])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, af)
	a = m.M
	if cB <= gL {
		goto aN
	}
	aZ = 3
	a0 = af
	a1 = cB
k:
	dR = 0
	W = aZ
	X = a0
	Y = a1
	Z = dR
	aa = dR
	goto e
aO:
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dS {
		goto y
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dT
	if dT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dU + 1
aP:
	c = Fn6090(m, t)
	a = m.M
	if c != 0 {
		goto aQ
	}
	W = dP
	X = t
	Y = dQ
	Z = 0
	aa = t
	goto e
aN:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[31])))
	ag = Fn6088(m, gN)
	a = m.M
	if ag == 0 {
		l = x
		n = 4
		goto b
	}
	by = 0
	cF = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[18])))
	gP = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[31])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, ag)
	a = m.M
	if !(by <= gQ) {
		aZ = 4
		a0 = ag
		a1 = by
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[30])))
	B = Fn6089(m, gS)
	a = m.M
	if B == 0 {
		l = x
		n = 6
		goto b
	}
	gT = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[32])))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if cJ == 0 {
		goto aR
	}
	gV = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, B, cI)
	a = m.M
	S = gV
aS:
	if S != 0 {
		goto aT
	}
	aZ = 6
	a0 = B
	a1 = by
	goto k
aR:
	gW = m.Env.PyObject_GetAttr(m, B, cI)
	a = m.M
	S = gW
	goto aS
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bz = 0
	cM = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[18])))
	gY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[33])))
	gZ = m.Env.PyDict_SetItem(m, gX, gY, S)
	a = m.M
	if !(bz <= gZ) {
		fy = 6
		fz = S
		fA = bz
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[30])))
	C = Fn6089(m, g1)
	a = m.M
	if C == 0 {
		l = x
		n = 9
		goto b
	}
	g2 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[34])))
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cQ == 0 {
		goto aU
	}
	g4 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, C, cP)
	a = m.M
	T = g4
aV:
	if T == 0 {
		fw = C
		fx = bz
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = T
	cT = 9
	cU = 0
	r = m.Env.PyTuple_FromArray(m, q+48, int32(1))
	a = m.M
	if r != 0 {
		goto aW
	}
	cV = 0
	W = cT
	X = T
	Y = cV
	Z = cU
	aa = cV
	goto e
aU:
	g5 = m.Env.PyObject_GetAttr(m, C, cP)
	a = m.M
	T = g5
	goto aV
aW:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cY + 1
aX:
	s = Fn6090(m, r)
	a = m.M
	if s == 0 {
		W = cT
		X = r
		Y = r
		Z = cU
		aa = 0
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	v = Fn6091(m, s)
	a = m.M
	if v == 0 {
		fw = r
		fx = s
		goto u
	}
	aY = 9
	bA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[36])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	p = Fn6092(m, v, s, c1, c1, g6, g7)
	a = m.M
	if p == 0 {
		W = aY
		X = v
		Y = r
		Z = 0
		aa = s
		goto e
	}
	if s == r {
		goto aY
	}
	c2 = 0
	g8 = m.G1
	g9 = m.Env.PyDict_SetItemString(m, p, g8+83216, r)
	a = m.M
	if !(c2 <= g9) {
		f = aY
		d = v
		g = r
		h = 0
		i = p
		j = s
		k = c2
		goto a
	}
aY:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto G
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	al = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[38])))
	hb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[36])))
	hc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	hd = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[39])))
	D = Fn6093(m, al+708800, ha, hb, hc, hd)
	a = m.M
	if D != 0 {
		goto aZ
	}
	c5 = 0
	c9 = c5
	da = c5
a0:
	f = 12
	d = v
	g = c9
	h = 0
	i = p
	j = s
	k = da
	goto a
a1:
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	am = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	hl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	hm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	hn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
	E = Fn6093(m, am+708816, hk, hl, hm, hn)
	a = m.M
	if E != 0 {
		goto a2
	}
	dd = 0
	dh = dd
	di = dd
a3:
	f = 16
	d = v
	g = dh
	h = 0
	i = p
	j = s
	k = di
	goto a
aZ:
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hg = m.G9
	hh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[42])))
	if hf != hg {
		goto a4
	}
	hi = m.Env.PyDict_SetItem(m, p, c6, D)
	a = m.M
	c7 = hi
a5:
	c8 = 0
	if c8 <= c7 {
		goto a1
	}
	c9 = D
	da = c8
	goto a0
a4:
	hj = m.Env.PyObject_SetItem(m, p, c6, D)
	a = m.M
	c7 = hj
	goto a5
a6:
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	an = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43])))
	hv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	hw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18])))
	hx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	F = Fn6093(m, an+708832, hu, hv, hw, hx)
	a = m.M
	if F != 0 {
		goto a7
	}
	dl = 0
	dp = dl
	dq = dl
a8:
	f = 20
	d = v
	g = dp
	h = 0
	i = p
	j = s
	k = dq
	goto a
a2:
	ho = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hq = m.G9
	hr = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[45])))
	if hp != hq {
		goto a9
	}
	hs = m.Env.PyDict_SetItem(m, p, de, E)
	a = m.M
	df = hs
ba:
	dg = 0
	if dg <= df {
		goto a6
	}
	dh = E
	di = dg
	goto a3
a9:
	ht = m.Env.PyObject_SetItem(m, p, de, E)
	a = m.M
	df = ht
	goto ba
bb:
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	ao = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[46])))
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[36])))
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[47])))
	G = Fn6093(m, ao+708848, hE, hF, hG, hH)
	a = m.M
	if G != 0 {
		goto bc
	}
	dt = 0
	dx = dt
	dy = dt
bd:
	f = 24
	d = v
	g = dx
	h = 0
	i = p
	j = s
	k = dy
	goto a
a7:
	hy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hA = m.G9
	hB = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[48])))
	if hz != hA {
		goto be
	}
	hC = m.Env.PyDict_SetItem(m, p, dm, F)
	a = m.M
	dn = hC
bf:
	do = 0
	if do <= dn {
		goto bb
	}
	dp = F
	dq = do
	goto a8
be:
	hD = m.Env.PyObject_SetItem(m, p, dm, F)
	a = m.M
	dn = hD
	goto bf
bg:
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[35])))
	U = Fn6094(m, v, hP, s, p)
	a = m.M
	if U == 0 {
		fp = aY
		fq = v
		fr = p
		fs = s
		goto w
	}
	hQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	dB = 0
	dC = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[18])))
	hS = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[35])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, U)
	a = m.M
	if dB <= hT {
		goto bh
	}
	f = aY
	d = v
	g = U
	h = 0
	i = p
	j = s
	k = dB
	goto a
bc:
	hI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hK = m.G9
	hL = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[49])))
	if hJ != hK {
		goto bi
	}
	hM = m.Env.PyDict_SetItem(m, p, du, G)
	a = m.M
	dv = hM
bj:
	dw = 0
	if dw <= dv {
		goto bg
	}
	dx = G
	dy = dw
	goto bd
bi:
	hN = m.Env.PyObject_SetItem(m, p, du, G)
	a = m.M
	dv = hN
	goto bj
bh:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto L
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[30])))
	H = Fn6089(m, hV)
	a = m.M
	if H == 0 {
		l = 1
		n = 33
		goto b
	}
	hW = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[50])))
	hX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dM == 0 {
		goto bk
	}
	hY = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, H, dL)
	a = m.M
	V = hY
bl:
	if V != 0 {
		goto bm
	}
	bB = 0
	aF = 33
	aG = bB
	aH = bB
	aI = H
	aJ = bB
	goto j
bk:
	hZ = m.Env.PyObject_GetAttr(m, H, dL)
	a = m.M
	V = hZ
	goto bl
bm:
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dN {
		goto P
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = V
	dP = 33
	dQ = 0
	t = m.Env.PyTuple_FromArray(m, q+48, int32(1))
	a = m.M
	if t != 0 {
		goto aO
	}
	aZ = dP
	a0 = V
	a1 = dQ
	goto k
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto Q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dW
	if dW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	e = Fn6091(m, c)
	a = m.M
	if e == 0 {
		dX = 0
		aF = 33
		aG = dX
		aH = c
		aI = t
		aJ = dX
		goto j
	}
	ap = 33
	bC = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[51])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[36])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[52])))
	b = Fn6092(m, e, c, dY, dY, h0, h1)
	a = m.M
	if b == 0 {
		fp = ap
		fq = e
		fr = c
		fs = t
		goto w
	}
	if c == t {
		goto bn
	}
	dZ = 0
	h2 = m.G1
	h3 = m.Env.PyDict_SetItemString(m, b, h2+83216, t)
	a = m.M
	if !(dZ <= h3) {
		f = ap
		d = e
		g = b
		h = 0
		i = c
		j = t
		k = dZ
		goto a
	}
bn:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto R
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bD = 0
	o = m.Env.PyList_New(m, bD)
	a = m.M
	if o == 0 {
		d2 = 0
		f = ap
		d = e
		g = b
		h = d2
		i = c
		j = d2
		k = bD
		goto a
	}
	aq = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	h5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[18])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[54])))
	I = Fn6093(m, aq+708864, h4, h5, h6, h7)
	a = m.M
	if I == 0 {
		f = 36
		d = e
		g = b
		h = 0
		i = c
		j = o
		k = bD
		goto a
	}
	h8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = m.G9
	ib = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[55])))
	if h9 != ia {
		goto bo
	}
	ic = m.Env.PyDict_SetItem(m, b, d3, I)
	a = m.M
	d4 = ic
bp:
	d5 = 0
	if d5 <= d4 {
		goto bq
	}
	f = 36
	d = e
	g = b
	h = d5
	i = c
	j = o
	k = I
	goto a
bo:
	id = m.Env.PyObject_SetItem(m, b, d3, I)
	a = m.M
	d4 = id
	goto bp
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ar = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	ig = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	ih = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	ii = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	y = Fn6093(m, ar+708880, ie, ig, ih, ii)
	a = m.M
	if y == 0 {
		d8 = 0
		fn = d8
		fo = d8
		goto x
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	ik = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bE
	d9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d9 + 1
br:
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = m.G9
	in = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[59])))
	if il != im {
		goto bs
	}
	io = m.Env.PyDict_SetItem(m, b, ea, y)
	a = m.M
	eb = io
bt:
	ec = 0
	if eb < ec {
		fn = ec
		fo = y
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	as = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	ir = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[36])))
	is = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18])))
	it = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	z = Fn6093(m, as+708896, iq, ir, is, it)
	a = m.M
	if z != 0 {
		goto bu
	}
	ef = 0
	f = 59
	d = e
	g = b
	h = ef
	i = c
	j = o
	k = ef
	goto a
bs:
	ip = m.Env.PyObject_SetItem(m, b, ea, y)
	a = m.M
	eb = ip
	goto bt
bu:
	iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	iv = m.Env.PyList_Append(m, o, z)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ix = m.G9
	iy = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[62])))
	if iw != ix {
		goto bv
	}
	iz = m.Env.PyDict_SetItem(m, b, eg, z)
	a = m.M
	eh = iz
bw:
	ei = 0
	if ei <= eh {
		goto bx
	}
	f = 59
	d = e
	g = b
	h = ei
	i = c
	j = o
	k = z
	goto a
bv:
	iA = m.Env.PyObject_SetItem(m, b, eg, z)
	a = m.M
	eh = iA
	goto bw
bx:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto U
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	at = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	iC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[36])))
	iD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	iE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64])))
	J = Fn6093(m, at+708912, iB, iC, iD, iE)
	a = m.M
	if J == 0 {
		el = 0
		f = 63
		d = e
		g = b
		h = el
		i = c
		j = o
		k = el
		goto a
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = m.G9
	iI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[65])))
	if iG != iH {
		goto by
	}
	iJ = m.Env.PyDict_SetItem(m, b, em, J)
	a = m.M
	en = iJ
bz:
	eo = 0
	if eo <= en {
		goto bA
	}
	f = 63
	d = e
	g = b
	h = eo
	i = c
	j = o
	k = J
	goto a
by:
	iK = m.Env.PyObject_SetItem(m, b, em, J)
	a = m.M
	en = iK
	goto bz
bA:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	au = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	iM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	iN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[18])))
	iO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	K = Fn6093(m, au+708928, iL, iM, iN, iO)
	a = m.M
	if K == 0 {
		er = 0
		f = 66
		d = e
		g = b
		h = er
		i = c
		j = o
		k = er
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G9
	iS = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[68])))
	if iQ != iR {
		goto bB
	}
	iT = m.Env.PyDict_SetItem(m, b, es, K)
	a = m.M
	et = iT
bC:
	eu = 0
	if eu <= et {
		goto bD
	}
	f = 66
	d = e
	g = b
	h = eu
	i = c
	j = o
	k = K
	goto a
bB:
	iU = m.Env.PyObject_SetItem(m, b, es, K)
	a = m.M
	et = iU
	goto bC
bD:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	av = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	iW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	iX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	iY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	A = Fn6093(m, av+708944, iV, iW, iX, iY)
	a = m.M
	if A == 0 {
		ex = 0
		f = 72
		d = e
		g = b
		h = ex
		i = c
		j = o
		k = ex
		goto a
	}
	iZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	i0 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bF
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ey + 1
bE:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G9
	i3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[72])))
	if i1 != i2 {
		goto bF
	}
	i4 = m.Env.PyDict_SetItem(m, b, ez, A)
	a = m.M
	eA = i4
bG:
	eB = 0
	if eB <= eA {
		goto bH
	}
	f = 72
	d = e
	g = b
	h = eB
	i = c
	j = o
	k = A
	goto a
bF:
	i5 = m.Env.PyObject_SetItem(m, b, ez, A)
	a = m.M
	eA = i5
	goto bG
bH:
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	aw = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[73])))
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[36])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[74])))
	L = Fn6093(m, aw+708960, i6, i7, i8, i9)
	a = m.M
	if L == 0 {
		eE = 0
		f = 113
		d = e
		g = b
		h = eE
		i = c
		j = o
		k = eE
		goto a
	}
	ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jc = m.G9
	jd = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[75])))
	if jb != jc {
		goto bI
	}
	je = m.Env.PyDict_SetItem(m, b, eF, L)
	a = m.M
	eG = je
bJ:
	eH = 0
	if eH <= eG {
		goto bK
	}
	f = 113
	d = e
	g = b
	h = eH
	i = c
	j = o
	k = L
	goto a
bI:
	jf = m.Env.PyObject_SetItem(m, b, eF, L)
	a = m.M
	eG = jf
	goto bJ
bK:
	eI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	ax = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[76])))
	jh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[36])))
	ji = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[18])))
	jj = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[77])))
	N = Fn6093(m, ax+708976, jg, jh, ji, jj)
	a = m.M
	if N == 0 {
		eK = 0
		f = 124
		d = e
		g = b
		h = eK
		i = c
		j = o
		k = eK
		goto a
	}
	jk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jm = m.G9
	jn = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[78])))
	if jl != jm {
		goto bL
	}
	jo = m.Env.PyDict_SetItem(m, b, eL, N)
	a = m.M
	eM = jo
bM:
	eN = 0
	if eN <= eM {
		goto bN
	}
	f = 124
	d = e
	g = b
	h = eN
	i = c
	j = o
	k = N
	goto a
bL:
	jp = m.Env.PyObject_SetItem(m, b, eL, N)
	a = m.M
	eM = jp
	goto bM
bN:
	eO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eO {
		goto Z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eP
	if eP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ay = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	jr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[36])))
	js = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
	jt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	w = Fn6093(m, ay+708992, jq, jr, js, jt)
	a = m.M
	if w == 0 {
		eQ = 0
		f = 130
		d = e
		g = b
		h = eQ
		i = c
		j = o
		k = eQ
		goto a
	}
	ju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bG = 0
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[81])))
	eR = m.Env.PyObject_CallObject(m, jw, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = eR
	if eR == 0 {
		f = 130
		d = e
		g = b
		h = bG
		i = c
		j = o
		k = w
		goto a
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[30])))
	O = Fn6089(m, jy)
	a = m.M
	if O == 0 {
		f = 130
		d = e
		g = b
		h = bG
		i = c
		j = o
		k = w
		goto a
	}
	jz = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[82])))
	jA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eT == 0 {
		goto bO
	}
	jB = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, O, eS)
	a = m.M
	bH = jB
bP:
	if bH != 0 {
		goto bQ
	}
	f = 130
	d = e
	g = b
	h = O
	i = c
	j = o
	k = w
	goto a
bO:
	jC = m.Env.PyObject_GetAttr(m, O, eS)
	a = m.M
	bH = jC
	goto bP
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eU {
		goto aa
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eV
	if eV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	jD = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = bH
	jE = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = jE + 3460
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jG = m.G9
	jH = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[83])))
	if jF != jG {
		goto bR
	}
	jI = m.Env.PyDict_SetItem(m, b, eW, w)
	a = m.M
	eX = jI
bS:
	eY = 0
	if eY <= eX {
		goto bT
	}
	f = 130
	d = e
	g = b
	h = eY
	i = c
	j = o
	k = w
	goto a
bR:
	jJ = m.Env.PyObject_SetItem(m, b, eW, w)
	a = m.M
	eX = jJ
	goto bS
bT:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	az = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	jL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[36])))
	jM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	jN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[85])))
	P = Fn6093(m, az+709008, jK, jL, jM, jN)
	a = m.M
	if P == 0 {
		e1 = 0
		f = 160
		d = e
		g = b
		h = e1
		i = c
		j = o
		k = e1
		goto a
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G9
	jR = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[86])))
	if jP != jQ {
		goto bU
	}
	jS = m.Env.PyDict_SetItem(m, b, e2, P)
	a = m.M
	e3 = jS
bV:
	e4 = 0
	if e4 <= e3 {
		goto bW
	}
	f = 160
	d = e
	g = b
	h = e4
	i = c
	j = o
	k = P
	goto a
bU:
	jT = m.Env.PyObject_SetItem(m, b, e2, P)
	a = m.M
	e3 = jT
	goto bV
bW:
	e5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[51])))
	Q = Fn6094(m, e, jV, c, b)
	a = m.M
	if Q == 0 {
		W = ap
		X = e
		Y = b
		Z = c
		aa = o
		goto e
	}
	jW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	Fn6096(m, o, Q)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto ad
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	e9 = 0
	fa = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[18])))
	jY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[51])))
	jZ = m.Env.PyDict_SetItem(m, jX, jY, Q)
	a = m.M
	if !(e9 <= jZ) {
		f = ap
		d = e
		g = b
		h = 0
		i = c
		j = e9
		k = Q
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto af
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		goto ag
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto ah
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto c
	}
	fj = 0
	fk = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[18])))
	j1 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[87])))
	j2 = m.Env.PyDict_SetItem(m, j0, j1, ah)
	a = m.M
	if !(fj <= j2) {
		a8 = 1
		a9 = 0
		ba = ah
		bb = fj
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fl {
		goto d
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fm
	if fm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto d
am:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka != 0 {
		goto d
	}
	kb = m.G1
	kc = m.G3
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+21144)
	a = m.M
	goto d
ao:
	fS = 0
	goto ap
}
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, ge, b, c, gf, gg, bN, gh, gi, gj, gk, H, bO, gl, gm, gn int32
	var bP, ba, gp, gq, aC, bQ, bR, bS, bT, gr, V, bU, gs, gt, gu, gv int32
	var gw, gx, gy, bV, bW, bX, bY, W, bZ, gz, gA, gB, gC, gD, gE, gF int32
	var b0, b1, X, b2, gG, gH, gI, b3, gJ, gK, b4, b5, aD, gL, b6, l int32
	var b7, bb, s, gM, gN, b8, gO, bc, b9, bd, ca, cb, be, bf, cc, cd int32
	var gP, gQ, gR, ce, cf, cg, ch, ci, cj, aE, aF, ck, cl, Y, cm, cn int32
	var gS, gT, aG, co, cp, cq, cr, cs, gU, aH, ct, gV, gW, gX, cu, gY int32
	var gZ, C, g0, g1, bg, bh, cv, cw, cx, cy, cz, al, cA, Z, cB, g int32
	var cC, cD, cE, cF, h, cG, cH, aI, cI, cJ, g2, g3, g4, g5, cK, cL int32
	var cM, cN, cO, g6, o, cP, g7, g8, g9, cQ, cR, cS, cT, cU, i, cV int32
	var cW, cX, aJ, cY, cZ, ha, hb, hc, hd, c0, c1, bi, he, hf, hg, hh int32
	var hi, c2, c3, c4, hj, p, c5, hk, hl, hm, c6, aK, c7, hn, ho, hp int32
	var hq, c8, hr, c9, hs, ht, t, bj, hu, hv, da, hw, hx, hy, D, hz int32
	var bk, db, hA, hB, dc, I, dd, hC, hD, hE, hF, hG, de, df, dg, J int32
	var q, dh, di, dj, dk, hH, dl, hI, hJ, bl, dm, hK, hL, hM, hN, bm int32
	var dn, am, do, dp, dq, dr, hO, hP, aL, ds, dt, du, dv, dw, dx, hQ int32
	var dy, dz, hR, hS, hT, hU, dA, hV, aM, hW, r, dB, dC, hX, hY, hZ int32
	var dD, n, h0, E, dE, h1, h2, h3, h4, h5, dF, h6, dG, h7, h8, h9 int32
	var ia, K, dH, ib, ic, bn, bo, dI, dJ, dK, dL, an, dM, aa, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, aN, dV, dW, dX, dY, id, ie, ig, dZ, d int32
	var ih, F, d0, ii, ij, ik, il, im, d1, in, d2, io, ip, iq, ir, j int32
	var aO, L, d3, is, it, d4, iu, iv, iw, d5, ix, bp, iy, ao, d6, d7 int32
	var iz, iA, iB, d8, u, iC, d9, iD, ea, iE, iF, v, eb, ec, iG, iH int32
	var bq, br, ed, ee, ef, eg, ab, eh, ei, ap, ej, ac, ek, el, em, en int32
	var eo, iI, iJ, aq, bs, ep, eq, iK, iL, bt, bu, er, es, et, eu, ar int32
	var ev, ad, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aP, eG, eH, bv int32
	var ae, af, eI, bw, bx, by, bz, ag, ah, ai, eJ, eK, eL, eM, aQ, e int32
	var f, eN, eO, eP, eQ, eR, eS, eT, as, at, au, av, aw, eU, eV, eW int32
	var eX, eY, eZ, e0, N, O, P, aR, Q, R, S, T, G, aS, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, w, bA, iM int32
	var fg, fh, bB, fi, ax, fj, bC, fk, x, y, bD, iN, U, fl, iO, iP int32
	var iQ, fm, iR, iS, fn, fo, fp, aT, iT, fq, k, bE, aU, z, iU, iV int32
	var fr, iW, bF, fs, bG, ft, fu, bH, bI, fv, fw, iX, iY, iZ, fx, fy int32
	var fz, aV, fA, fB, fC, fD, fE, fF, aj, aW, aX, i0, i1, aY, fG, fH int32
	var fI, fJ, fK, fL, fM, aZ, a0, fN, fO, ak, fP, fQ, i2, i3, a1, fR int32
	var fS, fT, fU, fV, a2, a3, fW, a4, fX, fY, fZ, f0, f1, f2, a5, f3 int32
	var f4, f5, a6, f6, f7, f8, a7, f9, ga, bJ, bK, bL, ay, az, aA, gb int32
	var gc, A, B, bM, i4, gd, a8, a9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gn, gu, gB, gI, gX, g9, hi, hm, hp, hy, hE, hT, h3, ik, iw, iQ
	_ = i1
	aB = 0
	ge = m.G0
	b = ge - 272
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aB
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gf {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
		a9 = aB
	}
l:
	m.G0 = b + 272
	return a9
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6225(m, l0)
	a = m.M
	a9 = a8
	goto l
b:
	bM = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if i4 == bM {
		a8 = bM
		goto h
	}
	gd = m.G1
	Fn6370(m)
	a = m.M
	Fn6214(m, gd+30170, B, gd+2050)
	a = m.M
	a8 = bM
	goto h
m:
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		A = ay
		B = aA
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		A = ay
		B = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ay
	B = aA
	goto b
Z:
	if bK == 0 {
		A = bJ
		B = bL
		goto b
	}
	ay = bJ
	az = bK
	aA = bL
	goto m
i:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aS
	if N == aS {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if P == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	ff = *(*int32)(unsafe.Add(a, uint32(G)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ff)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(ff))) = bA
	if w == bA {
		goto a3
	}
	iM = m.G5
	if w != iM {
		goto a4
	}
a3:
	if w == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	fk = 0
	x = fk
	y = fk
	bD = bA
a5:
	Fn6345(m, G, b+268, b+264, b+260)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(iN)+24))
	if U != 0 {
		goto a6
	}
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fl + 22243
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, fl+63452, b)
	a = m.M
	fV = 0
a7:
	a2 = fV
	a3 = 676
v:
	fW = *(*int32)(unsafe.Add(a, uint32(G)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bD
	if a4 == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		goto y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == 0 {
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		goto z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f4
	if f4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
z:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if a6 == f5 {
		goto A
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto A
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f7
	if f7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f8
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if a7 == f8 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bJ = G
	bK = a2
	bL = a3
	goto Z
aa:
	e0 = 0
	N = e0
	O = eU
	P = eV
	aR = eW
	Q = e0
	R = eX
	S = eY
	T = eZ
	goto i
f:
	eU = as
	eV = at
	eW = au
	eX = av
	eY = aw
	eZ = 0
	goto aa
ab:
	as = eQ
	at = eR
	au = eS
	av = 0
	aw = eT
	goto f
ac:
	eQ = eN
	eR = 0
	eS = eO
	eT = eP
	goto ab
a:
	eN = e
	eO = f
	eP = 0
	goto ac
ad:
	aQ = 0
	N = eJ
	O = eK
	P = aQ
	aR = eL
	Q = aQ
	R = aQ
	S = eM
	T = aQ
	goto i
c:
	eJ = ag
	eK = ah
	eL = ai
	eM = 0
	goto ad
C:
	N = p
	O = bw
	P = bx
	aR = bj
	Q = t
	R = by
	S = bz
	T = 0
	goto i
d:
	eI = 0
	bw = ae
	bx = eI
	by = eI
	bz = af
	goto C
D:
	e = 0
	f = bv
	goto a
E:
	e = 0
	f = 672
	goto a
F:
	e = 0
	f = 674
	goto a
g:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(gr)+24))
	if V != 0 {
		goto a8
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU + 22243
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, bU+63452, b+32)
	a = m.M
	e = 0
	f = 663
	goto a
a2:
	if l2 == 0 {
		goto F
	}
	goto g
a1:
	if l2 != 0 {
		goto g
	}
	goto E
a0:
	gg = m.G5
	if l2 == gg {
		goto a9
	}
	bN = 659
	if l2 == 0 {
		A = l1
		B = bN
		goto b
	}
	gh = m.G1
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+30419)
	a = m.M
	A = l1
	B = bN
	goto b
a9:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(gk)+24))
	if H == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO + 22243
		gl = m.G15
		gm = *(*int32)(unsafe.Add(a, uint32(gl)))
		gn = m.Env.PyErr_Format(m, gm, bO+63452, b+16)
		a = m.M
		e = 0
		f = 662
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bP + 1
ba:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ba
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
	aC = m.Env.PyObject_VectorcallMethod(m, gq, b+248, int32(-2147483647), ba)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto ae
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	if aC == 0 {
		e = ba
		f = 662
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto g
a8:
	gv = m.G31
	if V == gv {
		goto af
	}
	gw = m.G30
	if V == gw {
		goto af
	}
	gx = m.G5
	if V != gx {
		goto bb
	}
af:
	gy = m.G31
	bX = base.B2i32(V == gy)
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 0 {
		goto bd
	}
	W = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if W != 0 {
		goto be
	}
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ + 55647
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, bZ+63452, b+64)
	a = m.M
	e = 0
	f = 665
	goto a
bb:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if bV <= bW {
		bX = bW
		goto bc
	}
	e = bV
	f = 663
	goto a
ag:
	if cs == 0 {
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(gU)+16))
	if aH != 0 {
		goto bf
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct + 55455
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ct+63452, b+144)
	a = m.M
	e = 0
	f = 666
	goto a
bd:
	X = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	if X != 0 {
		goto bg
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2 + 22243
	gG = m.G15
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, b2+63452, b+48)
	a = m.M
	A = l1
	B = 676
	goto b
be:
	gC = m.G31
	if W == gC {
		goto ah
	}
	gD = m.G30
	if W == gD {
		goto ah
	}
	gE = m.G5
	if W != gE {
		goto bh
	}
ah:
	gF = m.G31
	cs = base.B2i32(W == gF)
	goto ag
bh:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if b0 <= b1 {
		cs = b1
		goto ag
	}
	e = b0
	f = 665
	goto a
bg:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gJ = m.G20
	if b3 == gJ {
		goto bi
	}
	gK = m.G21
	if b3 != gK {
		goto bj
	}
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		b5 = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
	b5 = 0
bk:
	l = X
	b7 = 0
	bb = b5
bl:
	s = b7
G:
	if bb != 0 {
		goto bm
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gN = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gM != gN {
		goto bn
	}
	if b8 <= s {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(gO+s<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b9 < 1073741824 {
		cb = b9
		be = bc
		goto ai
	}
	bf = bc
aj:
	cj = bf
	aE = s + 1
bo:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj
	if aF == 0 {
		goto H
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cl
	if cl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm + 1
bp:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cn
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Y
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+248, int32(-2147483647), cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	if aG != 0 {
		goto bq
	}
	bJ = l1
	bK = l
	bL = 677
	goto Z
bj:
	aD = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if aD == 0 {
		A = l1
		B = 676
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	if b6 != 0 {
		l = aD
		b7 = -1
		bb = b6
		goto bl
	}
	ay = l1
	az = aD
	aA = 676
	goto m
j:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto al
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		a8 = cg
		goto h
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	a8 = ci
	goto h
bm:
	cc = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if cc != 0 {
		cj = cc
		aE = s
		goto bo
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto j
	}
	gP = m.G22
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = Fn6237(m, cd, gQ)
	a = m.M
	if gR != 0 {
		goto br
	}
	ay = l1
	az = l
	aA = 676
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(be))) = cb + 1
	bf = be
	goto aj
bn:
	if b8 <= s {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+16+s<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		bf = bd
		goto aj
	}
	cb = ca
	be = bd
	goto ai
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bq:
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cq {
		s = aE
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cr
	if cr != 0 {
		s = aE
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	s = aE
	goto G
e:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(hQ)+32))
	if dy != 0 {
		goto bs
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz + 5750
	hR = m.G15
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, dz+63452, b+80)
	a = m.M
	e = 0
	f = 671
	goto a
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		C = aH
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cu + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	C = gZ
bt:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g1 = m.G43
	if g0 == g1 {
		goto bu
	}
	cz = b + 252
	al = C
	cA = -2147483648
	Z = 0
bv:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	g = Fn6204(m, al, cz, cA)
	a = m.M
	if Z == cB {
		goto I
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	h = 0
	cG = 666
	if g == h {
		e = h
		f = cG
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cH + 1
bw:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if aI == 0 {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cI {
		goto J
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	g2 = m.G31
	if g == g2 {
		goto an
	}
	g3 = m.G30
	if g == g3 {
		goto an
	}
	g4 = m.G5
	if g != g4 {
		goto bx
	}
an:
	g5 = m.G31
	cM = base.B2i32(g == g5)
by:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	if cM == 0 {
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g6)+36))
	if o != 0 {
		goto bz
	}
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP + 23964
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, cP+63452, b+160)
	a = m.M
	e = h
	f = 667
	goto a
bu:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + 1
bA:
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cw + 1
bB:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ap
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	cz = b + 248
	al = bg
	cA = 1
	Z = bh
	goto bv
bx:
	cK = 0
	cL = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cK <= cL {
		cM = cL
		goto by
	}
	eJ = g
	eK = 0
	eL = cG
	eM = cK
	goto ad
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ + 1
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	if cS == 0 {
		goto bD
	}
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cT != 0 {
		i = cT
		goto aq
	}
	cU = Fn6430(m)
	a = m.M
	if cU != 0 {
		i = cU
		goto aq
	}
	ag = o
	ah = h
	ai = 667
	goto c
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto as
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	if c2 == 0 {
		goto e
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(hj)+24))
	if p != 0 {
		goto bE
	}
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5 + 22243
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, c5+63452, b+192)
	a = m.M
	e = h
	f = 669
	goto a
bD:
	he = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = he
	hf = m.G1
	hg = m.G10
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+30277, b+176)
	a = m.M
	ag = o
	ah = h
	ai = 667
	goto c
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto at
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1
bF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if aJ == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	ha = m.G31
	if i == ha {
		goto au
	}
	hb = m.G30
	if i == hb {
		goto au
	}
	hc = m.G5
	if i != hc {
		goto bG
	}
au:
	hd = m.G31
	c2 = base.B2i32(i == hd)
	goto ar
bG:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto ar
	}
	bi = 0
	eU = bi
	eV = bi
	eW = 667
	eX = bi
	eY = c0
	eZ = i
	goto aa
bE:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c6 + 1
bH:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK == 0 {
		c7 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = c7 + 29852
		hn = m.G27
		ho = *(*int32)(unsafe.Add(a, uint32(hn)))
		hp = m.Env.PyErr_Format(m, ho, c7+11032, b+208)
		a = m.M
		ag = p
		ah = h
		ai = 669
		goto c
	}
	hq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[90])))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if c9 == 0 {
		goto bI
	}
	hs = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, aK, c8)
	a = m.M
	t = hs
bJ:
	bj = 669
	if t == 0 {
		ag = p
		ah = h
		ai = bj
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	if hv != 0 {
		goto bK
	}
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = da + 43383
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, da+63452, b+224)
	a = m.M
	ae = h
	af = 0
	goto d
bI:
	ht = m.Env.PyObject_GetAttr(m, aK, c8)
	a = m.M
	t = ht
	goto bJ
bK:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		ae = h
		af = 0
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < db {
		dc = bk
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = db + 1
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	dc = hB
bL:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dc
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto bM
	}
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dd + 22016
	hC = m.G27
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, dd+11032, b+240)
	a = m.M
bN:
	dg = 0
	bw = h
	bx = dg
	by = D
	bz = dg
	goto C
L:
	q = m.Env.PyNumber_Add(m, D, J)
	a = m.M
	if q != 0 {
		goto bO
	}
	bw = h
	bx = J
	by = D
	bz = 0
	goto C
bM:
	hF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hG = m.G21
	if hF != hG {
		goto bP
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < de {
		J = I
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = de + 1
	J = I
	goto L
bP:
	df = m.Env.PySequence_Tuple(m, I)
	a = m.M
	if df != 0 {
		J = df
		goto L
	}
	goto bN
bO:
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dh {
		goto av
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = di
	if di != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if dl == 0 {
		goto bQ
	}
	hI = m.G1
	hJ = m.Env.Py_EnterRecursiveCall(m, hI+15237)
	a = m.M
	if hJ != 0 {
		ae = h
		af = q
		goto d
	}
	bl = 0
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, t, q, bl)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		am = dm
		goto ax
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK != 0 {
		ae = bl
		af = q
		goto d
	}
	hL = m.G1
	hM = m.G12
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	m.Env.PyErr_SetString(m, hN, hL+46857)
	a = m.M
	ae = bl
	af = q
	goto d
ax:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto ay
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto az
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = am
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	aL = m.Env.PyObject_VectorcallMethod(m, hP, b+248, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		goto aA
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto aB
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aB:
	if aL == 0 {
		bv = bj
		goto D
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
bQ:
	bm = 0
	dn = m.Env.PyObject_Call(m, t, q, bm)
	a = m.M
	if dn == bm {
		ae = bm
		af = q
		goto d
	}
	am = dn
	goto ax
bs:
	hU = m.G5
	dA = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[92])))
	aM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[93])))
	hW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, hV, aM, hW)
	a = m.M
	if dy != hU {
		goto bR
	}
	if r == 0 {
		goto bS
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		n = r
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dB + 1
	n = r
aC:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h0)+24))
	if E != 0 {
		goto bT
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE + 22243
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, dE+63452, b+96)
	a = m.M
	ag = n
	ah = 0
	ai = 672
	goto c
bR:
	if r == 0 {
		goto bU
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		d = r
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dX + 1
	d = r
aD:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ih)+24))
	if F != 0 {
		goto bV
	}
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d0 + 22243
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, d0+63452, b+112)
	a = m.M
	eN = 0
	eO = 674
	eP = d
	goto ac
bS:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bW
	}
	hX = m.G11
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, dC, hY)
	a = m.M
	if hZ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dD = Fn6217(m, aM)
	a = m.M
	if dD == 0 {
		goto E
	}
	n = dD
	goto aC
bT:
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h5 = m.G20
	if h4 != h5 {
		goto bX
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dF <= h6>>1 {
		goto bY
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dG
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+dG<<2)))
	K = h8
aE:
	dH = 672
	if K != 0 {
		goto bZ
	}
	ag = n
	ah = 0
	ai = dH
	goto c
bX:
	ia = Fn6379(m, E)
	a = m.M
	K = ia
	goto aE
bY:
	h9 = Fn6378(m, E)
	a = m.M
	K = h9
	goto aE
bZ:
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ic = m.G43
	if ib == ic {
		goto b0
	}
	an = n
	dM = b + 252
	aa = 0
	dN = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	dO = Fn6204(m, an, dM, dN)
	a = m.M
	if aa == 0 {
		goto M
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dT {
		goto aG
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dU
	if dU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	if dO == 0 {
		bv = dH
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a9 = dO
	goto l
b0:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dI + 1
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dJ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ + 1
b3:
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	an = bn
	dM = b + 248
	aa = bo
	dN = 2
	goto b1
bU:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto b4
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dY, ie)
	a = m.M
	if ig == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dZ = Fn6217(m, aM)
	a = m.M
	if dZ == 0 {
		goto F
	}
	d = dZ
	goto aD
bV:
	il = *(*int32)(unsafe.Add(a, uint32(F)+4))
	im = m.G20
	if il != im {
		goto b5
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	in = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if d1 <= in>>1 {
		goto b6
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d2
	io = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(io+d2<<2)))
	j = ip
aI:
	aO = 0
	L = 674
	if j != 0 {
		goto b7
	}
	d3 = 0
	as = d3
	at = d3
	au = L
	av = aO
	aw = d
	goto f
b5:
	ir = Fn6379(m, F)
	a = m.M
	j = ir
	goto aI
b6:
	iq = Fn6378(m, F)
	a = m.M
	j = iq
	goto aI
b7:
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	it = *(*int32)(unsafe.Add(a, uint32(is)+12))
	if it == 0 {
		d4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4 + 65051
		iu = m.G15
		iv = *(*int32)(unsafe.Add(a, uint32(iu)))
		iw = m.Env.PyErr_Format(m, iv, d4+63452, b+128)
		a = m.M
		as = 0
		at = j
		au = L
		av = aO
		aw = d
		goto f
	}
	d5 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[92])))
	bp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[94])))
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ix, bp, iy)
	a = m.M
	if ao == 0 {
		goto b8
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		u = ao
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6 + 1
	u = ao
aJ:
	iC = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[95])))
	iD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ea == 0 {
		goto b9
	}
	iE = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, u, d9)
	a = m.M
	v = iE
ca:
	if v != 0 {
		goto cb
	}
	as = u
	at = j
	au = L
	av = aO
	aw = d
	goto f
aK:
	as = 0
	at = j
	au = L
	av = aO
	aw = d
	goto f
b8:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto cc
	}
	iz = m.G11
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, d7, iA)
	a = m.M
	if iB == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d8 = Fn6217(m, bp)
	a = m.M
	if d8 == 0 {
		goto aK
	}
	u = d8
	goto aJ
b9:
	iF = m.Env.PyObject_GetAttr(m, u, d9)
	a = m.M
	v = iF
	goto ca
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto aL
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	iG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iH = m.G43
	if iG == iH {
		goto cd
	}
	ab = 0
	eh = b + 252
	ei = -2147483648
	ap = v
ce:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = Fn6204(m, ap, eh, ei)
	a = m.M
	if ab == ej {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ek {
		goto O
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < em {
		goto aM
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = en
	if en != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	eo = 0
	if ac != 0 {
		goto cf
	}
	eQ = eo
	eR = j
	eS = L
	eT = d
	goto ab
cd:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ed + 1
cg:
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee + 1
ch:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto aN
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	ab = br
	eh = b + 248
	ei = 1
	ap = bq
	goto ce
cf:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	aq = Fn6391(m, iJ, ac)
	a = m.M
	if aq == 0 {
		bs = 0
		N = bs
		O = eo
		P = j
		aR = L
		Q = ac
		R = bs
		S = d
		T = bs
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ep {
		goto aO
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eq
	if eq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aO:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iL = m.G43
	if iK == iL {
		goto ci
	}
	ar = d
	ev = b + 252
	ad = 0
	ew = -2147483646
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	ex = Fn6204(m, ar, ev, ew)
	a = m.M
	if ad == 0 {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto aP
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto aQ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto aR
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aR:
	if ex == 0 {
		bv = L
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a9 = ex
	goto l
ci:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er + 1
ck:
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < es {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = es + 1
cl:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	ar = bt
	ev = b + 248
	ad = bu
	ew = 3
	goto cj
a4:
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fi + 1
cm:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ax != 0 {
		goto cn
	}
	bC = 0
aT:
	x = bC
	y = bB
	bD = w
	goto a5
cn:
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fj {
		bC = ax
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj + 1
	bC = ax
	goto aT
a6:
	fm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iR = m.G20
	if fm == iR {
		goto co
	}
	iS = m.G21
	if fm != iS {
		goto cp
	}
co:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if fn <= 1073741823 {
		goto cq
	}
	k = U
	bE = 0
	aU = 0
aU:
	z = bE
R:
	if aU != 0 {
		goto cr
	}
	iU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iV = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iU != iV {
		goto cs
	}
	if fr <= z {
		goto k
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(iW+z<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if fs < 1073741824 {
		fu = fs
		bH = bF
		goto aV
	}
	bI = bF
aW:
	fM = bI
	aZ = z + 1
ct:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fM
	if a0 == 0 {
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto S
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fO
	if fO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
S:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fP + 1
cu:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fQ
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
	a1 = m.Env.PyObject_VectorcallMethod(m, i3, b+248, int32(-2147483647), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fR {
		goto aX
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fS
	if fS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	if a1 != 0 {
		goto cv
	}
	a2 = k
	a3 = 677
	goto v
cp:
	fp = 676
	aT = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aT != 0 {
		goto cw
	}
	a2 = 0
	a3 = fp
	goto v
cq:
	*(*int32)(unsafe.Add(a, uint32(U))) = fn + 1
	fo = 0
	k = U
	bE = fo
	aU = fo
	goto aU
cw:
	iT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	if fq == 0 {
		a2 = aT
		a3 = fp
		goto v
	}
	k = aT
	bE = -1
	aU = fq
	goto aU
k:
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bD
	if aV == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto V
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aX == 0 {
		goto aZ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if i0 == aj {
		goto aZ
	}
	i1 = m.Env.PyException_SetTraceback(m, aX, aj)
	a = m.M
aZ:
	aY = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aX
	if aY == 0 {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	if aW == 0 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
X:
	if aj == 0 {
		goto Y
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	A = G
	B = aR
	goto b
cr:
	fv = m.T0[aU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if fv != 0 {
		fM = fv
		aZ = z
		goto ct
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto k
	}
	iX = m.G22
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = Fn6237(m, fw, iY)
	a = m.M
	if iZ == 0 {
		fV = k
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aV:
	*(*int32)(unsafe.Add(a, uint32(bH))) = fu + 1
	bI = bH
	goto aW
cs:
	if fr <= z {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k+16+z<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ft {
		bI = bG
		goto aW
	}
	fu = ft
	bH = bG
	goto aV
cv:
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		z = aZ
		goto R
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fU
	if fU != 0 {
		z = aZ
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	z = aZ
	goto R
}
func Fn7092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, g6, b, c, g7, g8, cQ, g9, ha, hb, hc, ab, cR, hd, he, hf int32
	var cS, cT, hg, hh, N, cU, cV, cW, aL, hi, cX, cY, aw, hj, cZ, c0 int32
	var c1, h, hk, c2, c3, ax, c4, c5, c6, bp, hl, ay, c7, hm, bq, b1 int32
	var c8, c9, da, db, a3, aM, dc, dd, de, a4, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, hn, b2, az, ho, dp, b3, dq, b4, dr, hp, j, k int32
	var l, ds, dt, hq, b5, hr, a5, du, dv, hs, ht, hu, dw, b6, b7, b8 int32
	var b9, ca, cb, cc, dx, dy, ac, ad, ae, af, ag, ah, ai, aj, a6, dz int32
	var a7, hv, dA, hw, hx, hy, hz, hA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, hB, hC, cd, hD, ce, cf, dM, cg, ch, ci, cj, ck, dN int32
	var cl, cm, cn, co, dO, dP, hE, hF, dQ, dR, hG, hH, ak, hI, hJ, dS int32
	var hK, hL, hM, hN, K, dT, hO, cp, hP, dU, hQ, hR, dV, hS, hT, hU int32
	var hV, dW, a8, dX, dY, hW, hX, br, bs, dZ, d0, d1, d2, a9, aN, d3 int32
	var d4, aA, d5, d6, d7, d8, d9, ea, ba, hY, eb, ec, aB, hZ, ed, ee int32
	var ef, al, h0, eg, eh, aC, ei, ej, ek, bt, h1, el, aD, h2, bu, cq int32
	var em, en, eo, ep, aO, bb, eq, er, es, aP, et, eu, ev, ew, ex, ey int32
	var ez, eA, h3, h4, bv, eB, eC, O, aQ, bc, aR, aS, aT, aU, eD, eE int32
	var h5, cr, aE, h6, eF, cs, eG, ct, eH, h7, bd, be, bf, h8, cu, h9 int32
	var eI, eJ, eK, ia, ib, ic, id, ie, cv, ig, ih, aF, aG, aH, aI, aJ int32
	var cw, eL, eM, ii, ij, bw, z, A, B, C, D, E, F, G, aV, bg int32
	var eN, eO, eP, ik, bx, eQ, eR, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var by, eS, eT, cG, eU, il, bh, im, bz, eV, eW, in, eX, eY, eZ, e0 int32
	var e1, bi, io, e2, ip, iq, ir, is, it, iu, iv, iw, e3, e4, e5, n int32
	var o, p, q, r, s, v, t, x, e6, ix, iy, e7, iz, iA, iB, bj int32
	var bk, e8, e9, fa, fb, fc, fd, fe, iC, ff, iD, iE, fg, iF, L, am int32
	var an, bl, ao, ap, aq, aW, ar, iG, iH, iI, iJ, iK, cH, fh, fi, iL int32
	var iM, iN, iO, cI, P, Q, aX, R, S, T, U, fj, bA, fk, fl, fm int32
	var fn, bm, fo, fp, bB, fq, fr, fs, bC, ft, fu, fv, bD, fw, fx, fy int32
	var bE, fz, fA, fB, fC, fD, fE, fF, bF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, bG, fO, fP, V, W, X, Y, H, iP, fQ, iQ, fR, iR, iS, iT int32
	var fS, iU, iV, iW, iX, aK, fT, fU, cJ, fV, fW, fX, fY, iY, bH, fZ int32
	var f0, cK, cL, bI, bJ, bK, bL, f1, as, I, at, au, f2, f3, f4, f5 int32
	var f6, f7, d, g, f, i, e, bM, f8, f9, bN, ga, gb, gc, gd, bO int32
	var ge, gf, gg, iZ, i0, i1, aY, i2, gh, i3, i4, i5, gi, i6, i7, i8 int32
	var i9, J, gj, gk, gl, gm, ja, jb, jc, jd, je, cM, gn, gp, jf, jg int32
	var jh, ji, cN, gq, bP, gr, gs, gt, gu, bQ, gv, gw, bR, gx, gy, gz int32
	var bS, gA, gB, gC, bT, gD, gE, gF, bU, gG, gH, gI, gJ, gK, gL, gM int32
	var jj, gN, jk, gO, jl, jm, jn, gP, jo, jp, jq, jr, aZ, gQ, gR, gS int32
	var gT, gU, gV, gW, w, u, y, bV, gX, gY, bW, gZ, g0, bX, g1, g2 int32
	var js, g3, av, Z, g4, g5, jt, bn, bY, a0, ju, a1, a2 int32
	var cO, bZ, b0, bo, cP int64
	_, _, _ = hf, hM, ie
	aa = 0
	g6 = m.G0
	b = g6 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g7 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	case 5:
		goto aS
	default:
		a1 = b
		a2 = aa
	}
f:
	m.G0 = a1 + 64
	return a2
g:
	ju = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	a1 = a0
	a2 = ju
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = -1
	Fn6828(m, bn)
	a = m.M
	a0 = bY
	goto g
d:
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < g5 {
		bn = av
		bY = Z
		goto k
	}
	jt = m.G5
	*(*int32)(unsafe.Add(a, uint32(jt))) = g5 + 1
	bn = av
	bY = Z
	goto k
b:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if bV == 0 {
		goto l
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gX {
		goto l
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gY
	if gY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if bW == 0 {
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gZ {
		goto m
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g0
	if g0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if bX == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	js = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if js == 0 {
		bn = w
		bY = u
		goto k
	}
	Fn7084(m, 1)
	a = m.M
	g3 = m.G1
	Fn6817(m, g3+33191, y, g3+2180)
	a = m.M
	bn = w
	bY = u
	goto k
X:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	av = gU
	Z = gV
	goto d
aT:
	jj = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[96])))
	jk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(jk)+64))
	if gO != 0 {
		goto aU
	}
	jl = m.Env.PyObject_Call(m, I, gN, int32(0))
	a = m.M
	aZ = jl
Y:
	gQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gQ {
		goto Z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gR
	if gR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	if aZ != 0 {
		goto aV
	}
	w = l0
	u = b
	y = 92
	goto b
a:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bM == 0 {
		goto o
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f8 {
		goto o
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f9
	if f9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bN == 0 {
		goto p
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ga {
		goto p
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gb
	if gb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gc {
		goto q
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gd
	if gd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bO == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ge {
		goto r
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf
	if gf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
r:
	gg = m.G1
	Fn6817(m, gg+33154, 93, gg+2180)
	a = m.M
	Fn7085(m, l1, b+48, b+56, b+52)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i1
	aY = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if aY == 0 {
		goto s
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(i2)+64))
	if gh != 0 {
		goto aW
	}
	i3 = m.Env.PyObject_Call(m, f, aY, int32(0))
	a = m.M
	J = i3
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto ab
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	gl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gl {
		goto ac
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gm
	if gm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ac:
	if J == 0 {
		goto s
	}
	ja = m.G31
	if J == ja {
		goto ad
	}
	jb = m.G30
	if J == jb {
		goto ad
	}
	jc = m.G5
	if J != jc {
		goto aX
	}
ad:
	jd = m.G31
	cM = base.B2i32(J == jd)
aY:
	gn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gn {
		goto ae
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gp
	if gp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	if cM < 0 {
		goto s
	}
	if cM != 0 {
		goto aZ
	}
	jf = m.Env.PyThreadState_Get(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6845(m, jf, jg, jh, ji)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
s:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = i
	if bP == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bQ = 92
	if e == 0 {
		w = l0
		u = b
		y = bQ
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gv {
		w = l0
		u = b
		y = bQ
		goto b
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		w = l0
		u = b
		y = bQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = l0
	u = b
	y = bQ
	goto b
h:
	if as == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if at == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	if au == 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f6 {
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f7
	if f7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	if I != 0 {
		goto aT
	}
	av = l0
	Z = b
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < cL {
		as = bI
		I = bJ
		at = bK
		au = bL
		goto h
	}
	f1 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = f1
	if f1 != 0 {
		as = bI
		I = bJ
		at = bK
		au = bL
		goto h
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	as = bI
	I = bJ
	at = bK
	au = bL
	goto h
i:
	if H == 0 {
		as = V
		I = W
		at = X
		au = Y
		goto h
	}
	iP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[96])))
	iQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(iQ)+64))
	if fR != 0 {
		goto a0
	}
	iR = m.Env.PyObject_Call(m, H, fQ, int32(0))
	a = m.M
	aK = iR
ag:
	fT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	cJ = 0
	if aK == cJ {
		d = V
		g = cJ
		f = W
		i = X
		e = Y
		goto a
	}
	fV = Fn7094(m, l0, aK, b+60)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fW {
		goto ai
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fX
	if fX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ai:
	if fV == 1 {
		goto a1
	}
	if fV != 0 {
		d = V
		g = cJ
		f = W
		i = X
		e = Y
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(fY)))
	cK = fY
	cL = iY
	bI = V
	bJ = W
	bK = X
	bL = Y
	goto af
aj:
	fO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn6772(m, fH)
	a = m.M
	Fn6772(m, fI)
	a = m.M
	Fn6772(m, fN)
	a = m.M
	V = fG
	W = fJ
	X = fK
	Y = fL
	H = fM
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bh
	m.Env.PyObject_GC_Track(m, bF)
	a = m.M
	a1 = b
	a2 = bF
	goto f
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bB == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == fs {
		goto z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ft {
		goto z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fu
	if fu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bD == fv {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
A:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bl
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	if bE == fz {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
B:
	if an == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	if ar == 0 {
		V = am
		W = ao
		X = ap
		Y = aq
		H = aW
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		V = am
		W = ao
		X = ap
		Y = aq
		H = aW
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		V = am
		W = ao
		X = ap
		Y = aq
		H = aW
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	V = am
	W = ao
	X = ap
	Y = aq
	H = aW
	goto i
e:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aX
	if bA == 0 {
		goto D
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fk {
		goto D
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fl
	if fl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	bm = 0
	if U == bm {
		d = P
		g = bm
		f = R
		i = S
		e = T
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fo {
		d = P
		g = bm
		f = R
		i = S
		e = T
		goto a
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	if fp != 0 {
		d = P
		g = bm
		f = R
		i = S
		e = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = P
	g = bm
	f = R
	i = S
	e = T
	goto a
F:
	iG = m.G31
	if L == iG {
		goto am
	}
	iH = m.G30
	if L == iH {
		goto am
	}
	iI = m.G5
	if L != iI {
		goto a3
	}
am:
	iJ = m.G31
	cH = base.B2i32(L == iJ)
a4:
	fh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fh {
		goto an
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if cH < 0 {
		P = am
		Q = an
		aX = bl
		R = ao
		S = ap
		T = aq
		U = ar
		goto e
	}
	if cH != 0 {
		goto a2
	}
	iL = m.Env.PyThreadState_Get(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6845(m, iL, iM, iN, iO)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	P = am
	Q = an
	aX = bl
	R = ao
	S = ap
	T = aq
	U = ar
	goto e
c:
	e6 = 0
	Fn6772(m, e6)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6772(m, ix)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6772(m, iy)
	a = m.M
	e7 = m.G1
	Fn6817(m, e7+33154, x, e7+2180)
	a = m.M
	Fn7085(m, l1, b+52, b+56, b+48)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iB
	bj = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bj == e6 {
		P = n
		Q = o
		aX = p
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	bk = Fn6854(m, v, bj, 0)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto ao
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	fa = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fa {
		goto ap
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fb
	if fb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ap:
	if bk == 0 {
		P = n
		Q = o
		aX = p
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	fc = Fn7094(m, l0, bk, b+60)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aq:
	if fc == 1 {
		goto a5
	}
	if fc != 0 {
		P = n
		Q = o
		aX = p
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	L = iC
	am = n
	an = o
	bl = p
	ao = q
	ap = r
	aq = s
	aW = ff
	ar = t
	goto F
a6:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[97])))
	e3 = m.Env.X_PyObject_GC_New(m, iw)
	a = m.M
	if e3 != 0 {
		bF = e3
		goto al
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e4 {
		a1 = b
		a2 = aa
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e5
	if e5 != 0 {
		a1 = b
		a2 = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	a1 = b
	a2 = aa
	goto f
a7:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e1 == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	if bi == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	io = m.G82
	e2 = *(*int32)(unsafe.Add(a, uint32(io)))
	if bi == e2 {
		goto a8
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.G29
	if bi == iq {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if bi == is {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	it = Fn6851(m, bi, e2)
	a = m.M
	if it == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fG = z
	fH = A
	fI = B
	fJ = C
	fK = D
	fL = E
	fM = F
	fN = G
	bG = iu
	goto aj
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cx
	if by == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eS {
		goto H
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eT
	if eT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
H:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < eU {
		bh = cG
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = eU + 1
	il = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = il
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	im = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = im
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eV {
		goto I
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eW
	if eW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	in = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[98])))
	if eX == 0 {
		goto a6
	}
	eY = m.G1
	eZ = eX + -1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[98]))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+825892+eZ<<2+2924)))
	m.Env.X_Py_NewReference(m, e0)
	a = m.M
	bF = e0
	goto al
J:
	aV = 94
	bg = Fn7095(m, bw)
	a = m.M
	if bg == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	eN = Fn7094(m, l0, bg, b+60)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if eN == 1 {
		goto ba
	}
	if eN != 0 {
		goto a7
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cx = ik
	cy = z
	cz = A
	cA = B
	cB = C
	cC = D
	cD = E
	cE = F
	cF = G
	goto G
bb:
	ii = m.G4
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	m.Env.PyErr_SetObject(m, ij, ec)
	a = m.M
	d = j
	g = ba
	f = h
	i = k
	e = l
	goto a
j:
	cw = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		d = aF
		g = cw
		f = aG
		i = aH
		e = aI
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		d = aF
		g = cw
		f = aG
		i = aH
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aF
	g = cw
	f = aG
	i = aH
	e = aI
	goto a
bc:
	ig = m.G4
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	m.Env.PyErr_SetObject(m, ih, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aF = j
	aG = h
	aH = k
	aI = l
	aJ = al
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		goto as
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eE
	if eE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cr = h5
bd:
	aE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if aE == 0 {
		goto be
	}
	h6 = m.G5
	if aE != h6 {
		goto bf
	}
be:
	eF = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if eF != 0 {
		cr = eF
		goto bd
	}
	cs = 0
	bd = cs
	be = cs
	bf = cs
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	h8 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[99])))
	if cu != h9 {
		goto bh
	}
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eI {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eI + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	bw = O
	z = aQ
	A = bd
	B = be
	C = aR
	D = aS
	E = aT
	F = aU
	G = bf
	goto J
at:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	if hJ != 0 {
		goto bj
	}
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dS + 74698
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dS+63452, b+16)
	a = m.M
	d = j
	g = 0
	f = h
	i = k
	e = l
	goto a
bk:
	hG = m.G4
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetObject(m, hH, cY)
	a = m.M
	w = l0
	u = b
	y = aL
	goto b
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		w = l0
		u = b
		y = aL
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		w = l0
		u = b
		y = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = l0
	u = b
	y = aL
	goto b
bl:
	hE = m.G4
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	m.Env.PyErr_SetObject(m, hF, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto L
aS:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cP
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cP
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	co = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cP
	if l2 != 0 {
		goto bm
	}
	d = cl
	g = 0
	f = cm
	i = co
	e = cn
	goto a
aR:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bo
	cd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bo
	ce = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bo
	dM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bo
	if l2 == ci {
		P = cf
		Q = ch
		aX = cj
		R = cd
		S = ce
		T = cg
		U = ck
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dN {
		L = l2
		am = cf
		an = ch
		bl = cj
		ao = cd
		ap = ce
		aq = cg
		aW = dM
		ar = ck
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dN + 1
	L = l2
	am = cf
	an = ch
	bl = cj
	ao = cd
	ap = ce
	aq = cg
	aW = dM
	ar = ck
	goto F
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	dG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b0
	dI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b0
	dK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	if l2 == dD {
		goto bn
	}
	bw = dC
	z = dE
	A = dI
	B = dL
	C = dF
	D = dH
	E = dG
	F = dJ
	G = dK
	goto J
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bZ
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bZ
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	if l2 != 0 {
		goto bo
	}
	a6 = 94
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dz == 0 {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if a7 == 0 {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	hv = m.G82
	dA = *(*int32)(unsafe.Add(a, uint32(hv)))
	if a7 == dA {
		goto bp
	}
	hw = m.G22
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.G29
	if a7 == hx {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if a7 == hz {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	hA = Fn6851(m, a7, dA)
	a = m.M
	if hA == 0 {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	fG = ac
	fH = ag
	fI = aj
	fJ = ad
	fK = af
	fL = ae
	fM = ah
	fN = ai
	bG = dy
	goto aj
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cO
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cO
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8
	if l2 == 0 {
		aF = ca
		aG = b7
		aH = b9
		aI = cc
		aJ = cb
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dx {
		O = l2
		aQ = ca
		bc = b8
		aR = b7
		aS = b9
		aT = cc
		aU = cb
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dx + 1
	O = l2
	aQ = ca
	bc = b8
	aR = b7
	aS = b9
	aT = cc
	aU = cb
	goto K
aN:
	g8 = m.G5
	if l2 == g8 {
		goto bq
	}
	cQ = 91
	if l2 == 0 {
		w = l0
		u = b
		y = cQ
		goto b
	}
	g9 = m.G1
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+30511)
	a = m.M
	w = l0
	u = b
	y = cQ
	goto b
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	if ab == 0 {
		cR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cR + 55428
		hd = m.G15
		he = *(*int32)(unsafe.Add(a, uint32(hd)))
		hf = m.Env.PyErr_Format(m, he, cR+63452, b)
		a = m.M
		w = l0
		u = b
		y = 92
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS + 1
br:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	N = m.Env.PyObject_VectorcallMethod(m, hh, b+36, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto au
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	aL = 92
	if N == cW {
		w = l0
		u = b
		y = aL
		goto b
	}
	hi = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[101])))
	aw = m.Env.X_PyType_Lookup(m, cX, cY)
	a = m.M
	if aw == 0 {
		goto bk
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+136))
	if cZ != 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		h = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c0 + 1
	h = aw
av:
	hk = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[102])))
	ax = m.Env.X_PyType_Lookup(m, c2, c3)
	a = m.M
	if ax == 0 {
		goto bl
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+136))
	if c5 != 0 {
		goto bt
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = ax
	c7 = c4
bv:
	hm = m.G43
	if c7 == hm {
		goto bw
	}
	a3 = ay
	aM = 0
	dc = b + 40
	dd = -2147483648
bx:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	a4 = Fn6815(m, a3, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if aM == de {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
M:
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dh {
		goto aw
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = di
	if di != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj
	if a4 == dj {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto ax
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto ay
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	do = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b2 = hn
by:
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if az == 0 {
		goto bz
	}
	ho = m.G5
	if az != ho {
		goto bA
	}
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if dp != 0 {
		b2 = dp
		goto by
	}
	b3 = 0
	j = b3
	k = b3
	l = b3
bB:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ds
	dt = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[103])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[104])))
	hr = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, hq, b5, hr)
	a = m.M
	if a5 == ds {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = du + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	ak = a5
	goto at
bs:
	c1 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, aw, N, cX)
	a = m.M
	if c1 == 0 {
		w = l0
		u = b
		y = aL
		goto b
	}
	h = c1
	goto av
bt:
	bp = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, ax, N, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	if bp == 0 {
		goto L
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ay = bp
	c7 = hl
	goto bv
bw:
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c8 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c8 + 1
bE:
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c9 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c9 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto az
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	a3 = bq
	aM = b1
	dc = b + 36
	dd = 1
	goto bx
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dq + 1
bG:
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dr {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dr + 1
bH:
	hp = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	j = b4
	k = az
	l = hp
	goto bB
bC:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aA
	}
	hs = m.G11
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, dv, ht)
	a = m.M
	if hu != 0 {
		goto bI
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	d = j
	g = dw
	f = h
	i = k
	e = l
	goto a
aA:
	b6 = Fn6820(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	if b6 != 0 {
		ak = b6
		goto at
	}
	d = j
	g = 0
	f = h
	i = k
	e = l
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bo:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dB {
		cx = l2
		cy = ac
		cz = ag
		cA = aj
		cB = ad
		cC = af
		cD = ae
		cE = ah
		cF = ai
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dB + 1
	cx = l2
	cy = ac
	cz = ag
	cA = aj
	cB = ad
	cC = af
	cD = ae
	cE = ah
	cF = ai
	goto G
bn:
	n = dE
	o = dI
	p = dL
	q = dF
	r = dH
	s = dG
	v = dJ
	t = dK
	x = 95
	goto c
bm:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dO {
		as = cl
		I = cm
		at = co
		au = cn
		goto h
	}
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dP
	cK = l2
	cL = dP
	bI = cl
	bJ = cm
	bK = co
	bL = cn
	goto af
bj:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = m.Env.PyDict_Copy(m, hN)
	a = m.M
	if K == 0 {
		d = j
		g = 0
		f = h
		i = k
		e = l
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hP)+64))
	if dU == 0 {
		goto bJ
	}
	hQ = m.G1
	hR = m.Env.Py_EnterRecursiveCall(m, hQ+15237)
	a = m.M
	if hR != 0 {
		d = j
		g = K
		f = h
		i = k
		e = l
		goto a
	}
	dV = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, cp, dT, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dV != 0 {
		a8 = dV
		goto aB
	}
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS != 0 {
		d = j
		g = K
		f = h
		i = k
		e = l
		goto a
	}
	hT = m.G1
	hU = m.G12
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetString(m, hV, hT+46857)
	a = m.M
	d = j
	g = K
	f = h
	i = k
	e = l
	goto a
aB:
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto aC
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hX = m.G43
	if hW == hX {
		goto bK
	}
	a9 = ak
	aN = 0
	d3 = do
	d4 = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aA = Fn6815(m, a9, d3, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	if aN == 0 {
		goto N
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d5 {
		goto N
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d6
	if d6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d7 {
		goto aD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d8
	if d8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aD:
	d9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d9 {
		goto aE
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ea
	if ea != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aE:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	if aA == ba {
		d = j
		g = ba
		f = h
		i = k
		e = l
		goto a
	}
	hY = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[105])))
	aB = m.Env.X_PyType_Lookup(m, eb, ec)
	a = m.M
	if aB == 0 {
		goto bb
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hZ)+136))
	if ed != 0 {
		goto bM
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ee {
		al = aB
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee + 1
	al = aB
aF:
	h0 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[106])))
	aC = m.Env.X_PyType_Lookup(m, eg, eh)
	a = m.M
	if aC == 0 {
		goto bc
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+136))
	if ej != 0 {
		goto bN
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ek {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	el = ei
	aD = aC
bP:
	h2 = m.G43
	if el == h2 {
		goto bQ
	}
	aO = 0
	bb = aD
	eq = do
	er = -2147483648
bR:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	aP = Fn6815(m, bb, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	if aO == es {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	ev = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ev {
		goto aG
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ew
	if ew != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	if aP == ex {
		aF = j
		aG = h
		aH = k
		aI = l
		aJ = al
		goto j
	}
	ey = Fn7094(m, l0, aP, b+60)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ez {
		goto aH
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eA
	if eA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ey == 1 {
		goto bS
	}
	if ey != 0 {
		aF = j
		aG = h
		aH = k
		aI = l
		aJ = al
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = h3
	aQ = j
	bc = h4
	aR = h
	aS = k
	aT = l
	aU = al
	goto K
bJ:
	dW = m.Env.PyObject_Call(m, cp, dT, K)
	a = m.M
	if dW == 0 {
		d = j
		g = K
		f = h
		i = k
		e = l
		goto a
	}
	a8 = dW
	goto aB
bK:
	br = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dZ + 1
bT:
	d0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d0 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto aI
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aI:
	a9 = bs
	aN = br
	d3 = b + 36
	d4 = 2
	goto bL
bM:
	ef = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA, eb)
	a = m.M
	if ef == 0 {
		d = j
		g = ba
		f = h
		i = k
		e = l
		goto a
	}
	al = ef
	goto aF
bN:
	bt = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, aC, aA, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		aF = j
		aG = h
		aH = k
		aI = l
		aJ = al
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	el = h1
	aD = bt
	goto bP
bQ:
	bu = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < em {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = em + 1
bV:
	en = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < en {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = en + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	eo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	aO = cq
	bb = bu
	eq = b + 36
	er = 1
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eB {
		goto P
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eC
	if eC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a0 = b
	goto g
bf:
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eG {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eG + 1
bX:
	ct = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eH + 1
bY:
	h7 = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	bd = ct
	be = aE
	bf = h7
	goto bg
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(cu)+40))
	if eJ == 0 {
		goto bZ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK != 0 {
		goto b0
	}
bZ:
	ia = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ia
	ib = m.G1
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ib+24573, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	n = aQ
	o = bd
	p = be
	q = aR
	r = aS
	s = aT
	v = aU
	t = bf
	x = 94
	goto c
b0:
	cv = m.T0[eK].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if cv != 0 {
		bw = cv
		z = aQ
		A = bd
		B = be
		C = aR
		D = aS
		E = aT
		F = aU
		G = bf
		goto J
	}
	n = aQ
	o = bd
	p = be
	q = aR
	r = aS
	s = aT
	v = aU
	t = bf
	x = 94
	goto c
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bx == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eQ {
		goto Q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eR
	if eR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a0 = b
	goto g
a5:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iD
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	iE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iE
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	iF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	a0 = b
	goto g
a3:
	iK = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	cH = iK
	goto a4
a0:
	iS = m.G1
	iT = m.Env.Py_EnterRecursiveCall(m, iS+15237)
	a = m.M
	if iT != 0 {
		goto aK
	}
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, H, fQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		aK = fS
		goto ag
	}
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU != 0 {
		goto aK
	}
	iV = m.G1
	iW = m.G12
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	m.Env.PyErr_SetString(m, iX, iV+46857)
	a = m.M
aK:
	aK = 0
	goto ag
a1:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bH == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fZ {
		goto R
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f0
	if f0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	a0 = b
	goto g
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bR == 0 {
		goto S
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gx {
		goto S
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gy
	if gy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
S:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == gz {
		goto T
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gA {
		goto T
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gB
	if gB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == gC {
		goto U
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gD {
		goto U
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gE
	if gE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
U:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = i
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gG
	if bU == gG {
		goto V
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gH {
		goto V
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gI
	if gI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		goto W
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
	if gK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if e == 0 {
		av = l0
		Z = b
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		av = l0
		Z = b
		goto d
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		av = l0
		Z = b
		goto d
	}
	gU = l0
	gV = b
	gW = e
	goto X
aW:
	i4 = m.G1
	i5 = m.Env.Py_EnterRecursiveCall(m, i4+15237)
	a = m.M
	if i5 != 0 {
		goto aL
	}
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, f, aY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gi != 0 {
		J = gi
		goto aa
	}
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 != 0 {
		goto aL
	}
	i7 = m.G1
	i8 = m.G12
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	m.Env.PyErr_SetString(m, i9, i7+46857)
	a = m.M
aL:
	J = 0
	goto aa
aX:
	je = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cM = je
	goto aY
aU:
	jm = m.G1
	jn = m.Env.Py_EnterRecursiveCall(m, jm+15237)
	a = m.M
	if jn != 0 {
		goto aM
	}
	gP = m.T0[gO].(func(*base.Module, int32, int32, int32) int32)(m, I, gN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gP != 0 {
		aZ = gP
		goto Y
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo != 0 {
		goto aM
	}
	jp = m.G1
	jq = m.G12
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+46857)
	a = m.M
aM:
	aZ = 0
	goto Y
aV:
	gS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gS {
		av = l0
		Z = b
		goto d
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gT
	if gT != 0 {
		av = l0
		Z = b
		goto d
	}
	gU = l0
	gV = b
	gW = aZ
	goto X
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 43485
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 98896
	gX = m.G10
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98279, b+160)
	a = m.M
b:
	gN = m.G1
	Fn7966(m, gN+43458, 2337, gN+1698)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn7966(m, gE+43458, ae, gE+1698)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn7966(m, gD+43458, bw, gD+1698)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2350
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2353
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn8220(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 24710
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+49421, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2353
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2354
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2358
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2355
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G31
	if c == hI {
		goto Y
	}
	hJ = m.G30
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G31
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn8133(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[108])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[110])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2350
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2347
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn8133(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[108])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[111])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2347
	goto P
y:
	cG = m.G1
	Fn7966(m, cG+43458, 2346, cG+1698)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G43
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn7958(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G31
	if e == g5 {
		goto ah
	}
	g6 = m.G30
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G31
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn7969(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[109])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn8112(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+43485, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 43485
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 98896
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+98279, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2347
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn7969(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[108])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[112])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G43
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn7958(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G21
	if c6 == hl {
		goto bD
	}
	hm = m.G20
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G20
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2348
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn7969(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn8220(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 24710
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+49421, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2348
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2348
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G25
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+98363, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2348
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 24710
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G25
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+49421, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 98896
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn8223(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2348
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2349
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 98896
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G20
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G31
	if g == iz {
		goto aC
	}
	iA = m.G30
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G31
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn8133(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[111])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2355
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[108])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[114])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G43
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn7958(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G21
	if ev == ig {
		goto b5
	}
	ih = m.G20
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G11
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn7969(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2350
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[115])))
	z = Fn7955(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2351
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[116])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2351
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[117])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2352
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G17
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+24481, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2352
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G43
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn7958(m, ar, d8, d9)
	a = m.M
	Fn7932(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2351
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn8001(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G11
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn7969(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2353
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G25
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+98363, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2353
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 24710
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G25
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+49421, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 98896
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn8223(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2353
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2355
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G11
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn7969(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[108])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[112])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G43
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn7958(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G21
	if fv == iP {
		goto cw
	}
	iQ = m.G20
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G20
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2356
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn7969(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn8220(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 24710
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G25
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+49421, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2356
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2356
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G25
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+98363, b)
	a = m.M
	bm = 2356
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2356
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 24710
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+49421, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 98896
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn8223(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2356
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2357
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 98896
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 98896
	goto bg
}
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 58249
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 98896
	gX = m.G10
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98279, b+160)
	a = m.M
b:
	gN = m.G1
	Fn7966(m, gN+58222, 2379, gN+1698)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn7966(m, gE+58222, ae, gE+1698)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn7966(m, gD+58222, bw, gD+1698)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2392
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2395
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn8220(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 24710
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+49421, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2395
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2396
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2400
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2397
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G31
	if c == hI {
		goto Y
	}
	hJ = m.G30
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G31
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn8133(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[108])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[120])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2392
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2389
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn8133(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[108])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[111])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2389
	goto P
y:
	cG = m.G1
	Fn7966(m, cG+58222, 2388, cG+1698)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G43
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn7958(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G31
	if e == g5 {
		goto ah
	}
	g6 = m.G30
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G31
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn7969(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[119])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn8112(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+58249, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 58249
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 98896
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+98279, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2389
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn7969(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[108])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[112])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G43
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn7958(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G21
	if c6 == hl {
		goto bD
	}
	hm = m.G20
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G20
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2390
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn7969(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn8220(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 24710
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+49421, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2390
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2390
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G25
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+98363, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2390
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 24710
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G25
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+49421, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 98896
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn8223(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2390
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2391
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 98896
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G20
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G31
	if g == iz {
		goto aC
	}
	iA = m.G30
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G31
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn8133(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[111])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2397
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[108])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[121])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G43
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn7958(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G21
	if ev == ig {
		goto b5
	}
	ih = m.G20
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G11
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn7969(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2392
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[115])))
	z = Fn7955(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2393
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[116])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2393
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[117])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2394
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G17
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+24481, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2394
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G43
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn7958(m, ar, d8, d9)
	a = m.M
	Fn7932(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2393
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn8001(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G11
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn7969(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2395
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G25
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+98363, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2395
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 24710
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G25
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+49421, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 98896
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn8223(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2395
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2397
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G11
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn7969(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[108])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[112])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G43
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn7958(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G21
	if fv == iP {
		goto cw
	}
	iQ = m.G20
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G20
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2398
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn7969(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn8220(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 24710
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G25
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+49421, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2398
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2398
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G25
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+98363, b)
	a = m.M
	bm = 2398
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2398
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 24710
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+49421, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 98896
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn8223(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2398
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2399
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 98896
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 98896
	goto bg
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gK, b, gL, bw, bx, ck, by, gM, gN, R, a4, gO, gP, gQ, a5 int32
	var cl, e, cm, cn, gR, bz, gS, aA, co, a6, gT, gU, gV, cp, cq, cr int32
	var gW, gX, gY, cs, F, gZ, g0, bA, bB, ct, cu, cv, cw, ac, aB, cx int32
	var cy, cz, p, cA, cB, cC, cD, g1, g2, g3, g4, cE, cF, cG, cH, g5 int32
	var g6, K, cI, g7, cJ, g8, cK, g9, ha, G, bC, cL, cM, hb, hc, bD int32
	var bE, cN, cO, cP, cQ, bF, aC, cR, cS, hd, he, aD, cT, cU, cV, cW int32
	var bG, cX, cY, cZ, a7, hf, c0, hg, bH, hh, S, c1, hi, bI, hj, aE int32
	var c2, c3, hk, hl, hm, hn, ho, c4, T, c5, c6, hp, c7, c8, c9, da int32
	var hq, db, hr, bJ, hs, aF, dc, dd, ht, hu, hv, hw, hx, de, H, hy int32
	var hz, bK, bL, df, dg, dh, di, ad, dj, aG, dk, j, dl, dm, dn, do int32
	var hA, dp, hB, hC, dq, dr, a8, ds, hD, dt, bM, du, dv, aH, hE, hF int32
	var hG, hH, hI, bN, hJ, dw, dx, dy, hK, hL, hM, hN, a9, dz, bO, dA int32
	var dB, dC, bP, aI, aJ, dD, dE, hO, v, dF, dG, dH, hP, bQ, L, aK int32
	var dI, hQ, hR, hS, dJ, dK, dL, dM, dN, aL, aM, hT, dO, hU, dP, hV int32
	var dQ, dR, d, c, hW, hX, hY, hZ, dS, dT, dU, h0, h1, N, h2, dV int32
	var h3, dW, h4, h5, z, dX, dY, h6, ae, dZ, h7, h8, bR, O, d0, d1 int32
	var d2, d3, h9, ia, d4, ib, ic, id, ie, ig, ih, bS, bT, d5, d6, d7 int32
	var d8, bU, d9, aN, ea, aO, eb, ec, ed, ee, ef, ba, eg, eh, ei, ej int32
	var ek, el, em, bV, bW, bX, U, n, ii, en, bY, ij, ik, il, im, aP int32
	var bZ, eo, ep, in, eq, io, ip, iq, ir, is, er, it, es, iu, aQ, iv int32
	var et, af, eu, ev, iw, ew, ix, b0, iy, aR, ex, ey, iz, iA, iB, ez int32
	var iC, b1, iD, aS, eA, eB, iE, iF, iG, eC, I, iH, iI, b2, b3, eD int32
	var eE, eF, eG, eH, ag, aT, eI, k, eJ, eK, eL, eM, eN, iJ, iK, eO int32
	var eP, bb, eQ, iL, eR, b4, eS, eT, aU, iM, iN, iO, iP, b5, eU, eV int32
	var eW, iQ, iR, iS, bc, eX, b6, eY, eZ, e0, b7, aV, aW, e1, e2, w int32
	var e3, e4, iT, b8, P, aX, e5, iU, iV, e6, e7, e8, e9, fa, V, W int32
	var fb, fc, fd, fe, ff, fg, fh, iW, fi, fj, iX, iY, iZ, J, i0, i1 int32
	var b9, ca, fk, fl, fm, fn, fo, ah, aY, fp, l, fq, fr, fs, ft, fu int32
	var i2, i3, fv, fw, bd, fx, i4, fy, cb, fz, fA, aZ, i5, i6, i7, i8 int32
	var cc, fB, fC, fD, i9, ja, jb, be, fE, cd, fF, fG, fH, ce, a0, a1 int32
	var fI, fJ, x, fK, fL, jc, cf, Q, a2, fM, jd, je, fN, fO, fP, fQ int32
	var fR, X, Y, fS, fT, fU, fV, o, y, jf, Z, fW, jg, fX, fY, fZ int32
	var jh, ji, jj, jk, jl, jm, jn, jo, f0, f1, jp, jq, f2, bf, f3, jr int32
	var js, jt, ju, f4, bg, f5, f6, bh, f7, f8, f9, ga, gb, gc, gd, jv int32
	var ge, gf, jw, jx, jy, gg, gh, gi, jz, gj, gk, jA, gl, gm, jB, jC int32
	var jD, jE, cg, gn, ch, ai, aj, ak, al, aa, am, an, gp, gq, ao, ap int32
	var aq, ar, as, at, gr, gs, A, B, C, D, E, bi, bj, bk, bl, bm int32
	var gt, gu, au, av, aw, ax, ci, q, r, s, t, u, gv, gw, bn, bo int32
	var bp, bq, gx, f, g, h, i, gy, ay, br, bs, az, gz, gA, gB, gC int32
	var gD, gE, bt, bu, gF, gG, ab, bv, gH, gI, gJ, a3 int32
	var jF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gQ, gV, hH, hM, ie, iP, iS, iZ, i8, jb, jl, jy, jD
	cj = 0
	gK = m.G0
	b = gK - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	gL = m.G1
	jF = *(*int64)(unsafe.Add(a, uint32(gL)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	if l3 == cj {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto d
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6 + 57192
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 98896
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a6+98279, b+176)
	a = m.M
d:
	gJ = m.G1
	Fn7966(m, gJ+57165, 2472, gJ+1698)
	a = m.M
	a3 = 0
i:
	m.G0 = b + 240
	return a3
j:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bv == 0 {
		a3 = ab
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		a3 = ab
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		a3 = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	a3 = ab
	goto i
G:
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		ab = bt
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		ab = bt
		goto j
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ab = bt
	goto j
s:
	gz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gz {
		goto H
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gA
	if gA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if ay == 0 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gB {
		goto t
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC
	if gC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gD {
		goto u
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gE
	if gE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if bs == 0 {
		ab = br
		goto j
	}
	bt = br
	bu = bs
	goto G
a:
	gy = m.G1
	Fn7966(m, gy+57165, g, gy+1698)
	a = m.M
	ay = f
	br = 0
	bs = h
	az = i
	goto s
I:
	if cH != 0 {
		goto aT
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[115])))
	K = Fn7955(m, g6)
	a = m.M
	if K != 0 {
		goto aU
	}
	cI = 0
	f = cI
	g = 2478
	h = e
	i = cI
	goto a
v:
	cG = m.G1
	Fn7966(m, cG+57165, 2476, cG+1698)
	a = m.M
	bt = 0
	bu = e
	goto G
w:
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g0 = m.G43
	if gZ == g0 {
		goto aV
	}
	ac = 0
	aB = F
	cx = b + 236
	cy = -2147483648
aW:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	p = Fn7958(m, aB, cx, cy)
	a = m.M
	if ac == cz {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if p == 0 {
		goto v
	}
	g1 = m.G31
	if e == g1 {
		goto K
	}
	g2 = m.G30
	if e == g2 {
		goto K
	}
	g3 = m.G5
	if e != g3 {
		goto aX
	}
K:
	g4 = m.G31
	cH = base.B2i32(e == g4)
	goto I
aY:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aZ
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cr, gX)
	a = m.M
	if gY == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cs = Fn7969(m, bz)
	a = m.M
	if cs == 0 {
		goto v
	}
	F = cs
	goto w
a0:
	if R == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
y:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
a1:
	cn = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
	bz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[122])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bz, gS)
	a = m.M
	if aA == 0 {
		goto aY
	}
	co = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < co {
		F = aA
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = co + 1
	F = aA
	goto w
E:
	if l2 != 1 {
		goto aS
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cl + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a5
	e = a5
	goto y
F:
	by = 0
	gM = m.G1
	gN = Fn8112(m, l3, l1+l2<<2, b+232, by, b+228, l2, bw, gM+57192, by)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gN < by {
		goto a0
	}
	if l2 != 0 {
		e = R
		goto y
	}
	if R != 0 {
		e = R
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a4 + 57192
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a4 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4 + 98896
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+98279, b+208)
	a = m.M
	goto d
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ck {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ck + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	goto F
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cu + 1
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	ac = bB
	aB = bA
	cx = b + 232
	cy = 1
	goto aW
aX:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto I
	}
	f = cE
	g = 2477
	h = e
	i = 0
	goto a
k:
	gx = m.G1
	Fn7966(m, gx+57165, bq, gx+1698)
	a = m.M
	ay = bn
	br = 0
	bs = bo
	az = bp
	goto s
b:
	gv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gv {
		bn = q
		bo = s
		bp = t
		bq = u
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gw
	if gw != 0 {
		bn = q
		bo = s
		bp = t
		bq = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bn = q
	bo = s
	bp = t
	bq = u
	goto k
e:
	ci = 0
	if av == ci {
		bn = au
		bo = aw
		bp = ci
		bq = ax
		goto k
	}
	q = au
	r = av
	s = aw
	t = ci
	u = ax
	goto b
M:
	gt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gt {
		au = bi
		av = bj
		aw = bk
		ax = bm
		goto e
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gu
	if gu != 0 {
		au = bi
		av = bj
		aw = bk
		ax = bm
		goto e
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	au = bi
	av = bj
	aw = bk
	ax = bm
	goto e
c:
	if D == 0 {
		au = A
		av = B
		aw = C
		ax = E
		goto e
	}
	bi = A
	bj = B
	bk = C
	bl = D
	bm = E
	goto M
l:
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		A = ao
		B = ap
		C = aq
		D = ar
		E = at
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		A = ao
		B = ap
		C = aq
		D = ar
		E = at
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	A = ao
	B = ap
	C = aq
	D = ar
	E = at
	goto c
f:
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gp {
		goto N
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gq
	if gq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	if am == 0 {
		A = ai
		B = aj
		C = ak
		D = al
		E = an
		goto c
	}
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	at = an
	goto l
O:
	ch = 0
	ai = gn
	aj = ch
	ak = e
	al = ch
	aa = S
	am = ch
	an = 2480
	goto f
z:
	f = cg
	g = 2481
	h = e
	i = 0
	goto a
P:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto Q
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	jz = m.G5
	gj = 0
	gk = 2481
	jA = Fn8220(m)
	a = m.M
	if jA != 0 {
		A = jz
		B = gj
		C = e
		D = L
		E = gk
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gg
	gl = m.G1
	if L != 0 {
		goto a6
	}
	gm = 24710
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, gl+49421, b+160)
	a = m.M
	jE = m.G5
	A = jE
	B = gj
	C = e
	D = L
	E = gk
	goto c
a8:
	U = 0
	n = Fn8133(m, c, U, U)
	a = m.M
	if n != 0 {
		goto a9
	}
	f = d
	g = 2485
	h = c
	i = U
	goto a
A:
	f = bV
	g = bW
	h = bX
	i = 0
	goto a
R:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	bV = ej
	bW = ek
	bX = el
	goto A
aT:
	hf = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < c0 {
		goto ba
	}
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(hg))) = c0 + 1
ba:
	bH = 0
	hh = m.G5
	S = Fn8133(m, e, bH, bH)
	a = m.M
	if S != 0 {
		goto bb
	}
	f = hh
	g = 2480
	h = e
	i = bH
	goto a
aU:
	g7 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[116])))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cK == 0 {
		goto bc
	}
	g9 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, K, cJ)
	a = m.M
	G = g9
bd:
	if G != 0 {
		goto be
	}
	bC = 0
	ao = bC
	ap = bC
	aq = e
	ar = bC
	as = K
	at = 2478
	goto l
bc:
	ha = m.Env.PyObject_GetAttr(m, K, cJ)
	a = m.M
	G = ha
	goto bd
be:
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		goto S
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cM
	if cM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	hb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hc = m.G43
	if hb == hc {
		goto bf
	}
	bF = 0
	aC = G
	cR = b + 236
	cS = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = he
	aD = Fn7958(m, aC, cR, cS)
	a = m.M
	Fn7932(m, bF)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	cV = 2478
	if aD != 0 {
		goto bh
	}
	cW = 0
	f = cW
	g = cV
	h = e
	i = cW
	goto a
bf:
	bD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cN + 1
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cO + 1
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto U
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	bF = bE
	aC = bD
	cR = b + 232
	cS = 2
	goto bg
bh:
	bG = 0
	Fn8001(m, aD, bG, bG)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cX {
		bV = bG
		bW = cV
		bX = e
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cY
	cZ = 2478
	a7 = 0
	if cY == a7 {
		ej = a7
		ek = cZ
		el = e
		em = aD
		goto R
	}
	f = a7
	g = cZ
	h = e
	i = a7
	goto a
bb:
	c1 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[108])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[111])))
	hj = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bI, hj)
	a = m.M
	if aE == 0 {
		goto bk
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c2 {
		T = aE
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2 + 1
	T = aE
V:
	c5 = 0
	c6 = m.Env.PySequence_Contains(m, T, S)
	a = m.M
	hp = m.G5
	if c5 <= c6 {
		goto bl
	}
	ai = hp
	aj = T
	ak = e
	al = 0
	aa = S
	am = c5
	an = 2480
	goto f
bk:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bm
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.G5
	hn = m.Env.PyErr_GivenExceptionMatches(m, c3, hl)
	a = m.M
	if hn == 0 {
		gn = hm
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	ho = m.G5
	c4 = Fn7969(m, bI)
	a = m.M
	if c4 == 0 {
		gn = ho
		goto O
	}
	T = c4
	goto V
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto X
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	hq = m.G5
	if c6 != 1 {
		d = hq
		c = e
		goto bn
	}
	db = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[108])))
	bJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[112])))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bJ, hs)
	a = m.M
	if aF == 0 {
		goto bo
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		H = aF
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc + 1
	H = aF
Y:
	hy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hz = m.G43
	if hy == hz {
		goto bp
	}
	ad = 0
	dj = b + 236
	aG = H
	dk = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
	j = Fn7958(m, aG, dj, dk)
	a = m.M
	if ad == 0 {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Z:
	hA = m.G5
	if j == 0 {
		cg = hA
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hB = m.G21
	if dp == hB {
		goto br
	}
	hC = m.G20
	if dp != hC {
		goto bs
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dq != 2 {
		aH = dq
		goto aa
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ds {
		dt = dr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ds + 1
	hD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = hD
bt:
	bM = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	if du <= 1073741823 {
		dB = du
		dC = a8
		bP = bM
		goto ab
	}
	aI = a8
	aJ = bM
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dD {
		aL = aI
		aM = aJ
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE == 0 {
		dL = j
		dM = aI
		dN = aJ
		goto ad
	}
	aL = aI
	aM = aJ
m:
	hT = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dO {
		goto ae
	}
	hU = m.G5
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = dP
	if dP != 0 {
		goto ae
	}
	hV = m.G5
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto af
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	d = aL
	c = aM
bn:
	hW = m.G31
	if c == hW {
		goto ag
	}
	hX = m.G30
	if c == hX {
		goto ag
	}
	hY = m.G5
	if c != hY {
		goto bu
	}
ag:
	hZ = m.G31
	dU = base.B2i32(c == hZ)
bv:
	if dU != 0 {
		goto a8
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[115])))
	N = Fn7955(m, h1)
	a = m.M
	if N != 0 {
		goto bw
	}
	f = d
	g = 2483
	h = c
	i = 0
	goto a
bo:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	ht = m.G11
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.G5
	hw = m.Env.PyErr_GivenExceptionMatches(m, dd, hu)
	a = m.M
	if hw == 0 {
		cg = hv
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	hx = m.G5
	de = Fn7969(m, bJ)
	a = m.M
	if de == 0 {
		cg = hx
		goto z
	}
	H = de
	goto Y
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < df {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = df + 1
by:
	dg = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dg + 1
bz:
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	ad = bL
	dj = b + 232
	aG = bK
	dk = 2
	goto bq
ad:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	aL = dM
	aM = dN
	goto m
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	hP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	L = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if L != 0 {
		goto bB
	}
	gg = 0
	goto P
aj:
	q = dF
	r = j
	s = e
	t = 0
	u = 2481
	goto b
bs:
	hO = m.G5
	v = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if v != 0 {
		goto bA
	}
	dF = hO
	goto aj
ab:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dB + 1
	aI = dC
	aJ = bP
	goto ac
bC:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dz + 1
bD:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dA {
		aI = a9
		aJ = bO
		goto ac
	}
	dB = dA
	dC = a9
	bP = bO
	goto ab
aa:
	if aH < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	hE = m.G1
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+98363, b+128)
	a = m.M
	hI = m.G5
	dF = hI
	goto aj
br:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 2 {
		goto bC
	}
	aH = dv
	goto aa
bE:
	bN = 0
	hJ = m.G5
	dw = 2481
	if aH < bN {
		q = hJ
		r = j
		s = e
		t = bN
		u = dw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	dx = m.G1
	if aH == 1 {
		goto bF
	}
	dy = 24710
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx + dy
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dx+49421, b+144)
	a = m.M
	hN = m.G5
	q = hN
	r = j
	s = e
	t = bN
	u = dw
	goto b
bF:
	dy = 98896
	goto bG
bB:
	aK = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aK == 0 {
		gg = 1
		goto P
	}
	dI = 0
	hQ = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	hR = Fn8223(m, hQ, 2)
	a = m.M
	hS = m.G5
	if !(dI <= hR) {
		ai = hS
		aj = dI
		ak = e
		al = L
		aa = aK
		am = v
		an = 2481
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		aL = L
		aM = aK
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		aL = L
		aM = aK
		goto m
	}
	dL = v
	dM = L
	dN = aK
	goto ad
bu:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dS <= dT {
		dU = dT
		goto bv
	}
	f = d
	g = 2482
	h = c
	i = dS
	goto a
bw:
	h2 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[116])))
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dW == 0 {
		goto bH
	}
	h4 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, N, dV)
	a = m.M
	z = h4
bI:
	if z != 0 {
		goto bJ
	}
	bi = d
	bj = 0
	bk = c
	bl = N
	bm = 2483
	goto M
bH:
	h5 = m.Env.PyObject_GetAttr(m, N, dV)
	a = m.M
	z = h5
	goto bI
bJ:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	h6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[124])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	bR = 0
	O = m.Env.PyObject_VectorcallMethod(m, h8, b+232, int32(-2147483646), bR)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto al
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	d2 = 2484
	if O == 0 {
		ao = d
		ap = bR
		aq = c
		ar = 0
		as = z
		at = d2
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h9 = m.G17
	if d3 == h9 {
		goto bL
	}
	ia = m.G5
	if O != ia {
		d4 = m.G1
		ib = *(*int32)(unsafe.Add(a, uint32(d3)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = d4 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ib
		ic = m.G10
		id = *(*int32)(unsafe.Add(a, uint32(ic)))
		ie = m.Env.PyErr_Format(m, id, d4+24481, b)
		a = m.M
		ao = d
		ap = bR
		aq = c
		ar = O
		as = z
		at = d2
		goto l
	}
bL:
	ig = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ih = m.G43
	if ig == ih {
		goto bM
	}
	bU = 0
	d9 = b + 236
	aN = z
	ea = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = O
	aO = Fn7958(m, aN, d9, ea)
	a = m.M
	Fn7932(m, bU)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
an:
	ef = 2483
	if aO == 0 {
		bV = d
		bW = ef
		bX = c
		goto A
	}
	ba = 0
	Fn8001(m, aO, ba, ba)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		f = d
		g = ef
		h = c
		i = ba
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	ei = 2483
	if eh != 0 {
		f = d
		g = ei
		h = c
		i = ba
		goto a
	}
	ej = d
	ek = ei
	el = c
	em = aO
	goto R
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d5 + 1
bO:
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6 + 1
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	bU = bT
	d9 = b + 232
	aN = bS
	ea = 2
	goto bN
a9:
	ii = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[125])))
	if n != en {
		goto bQ
	}
	af = 1
g:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto ap
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	iw = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[108])))
	if af == 0 {
		goto bR
	}
	ix = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[126])))
	iy = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ew, b0, iy)
	a = m.M
	if aR == 0 {
		goto bS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		J = aR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex + 1
	J = aR
aq:
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i1 = m.G43
	if i0 == i1 {
		goto bT
	}
	fo = b + 236
	ah = 0
	aY = J
	fp = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	l = Fn7958(m, aY, fo, fp)
	a = m.M
	if ah == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	fs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fs {
		goto ar
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ft
	if ft != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ar:
	if l != 0 {
		goto bV
	}
	f = d
	g = 2486
	h = c
	i = 0
	goto a
bQ:
	bY = 0
	ij = m.G5
	if n == ij {
		af = bY
		goto g
	}
	ik = *(*int32)(unsafe.Add(a, uint32(n)+4))
	il = m.G17
	if ik != il {
		goto bW
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if im != 1 {
		af = bY
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bZ = aP & 32
	eo = int32(uint32(aP)>>2) & 7
	if eo == 1 {
		goto bX
	}
	if eo != 2 {
		goto bY
	}
	if bZ == 0 {
		goto bZ
	}
	if aP&64 != 0 {
		goto b0
	}
	ep = 28
b1:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(n+ep))))
	aQ = in
n:
	if aQ != 34 {
		af = bY
		goto g
	}
	af = 1
	goto g
bW:
	iv = m.Env.PyObject_RichCompare(m, n, en, int32(2))
	a = m.M
	et = Fn8148(m, iv)
	a = m.M
	if et < 0 {
		au = d
		av = n
		aw = c
		ax = 2485
		goto e
	}
	af = et
	goto g
bY:
	if bZ == 0 {
		goto b2
	}
	if aP&64 != 0 {
		goto b3
	}
	er = 28
b4:
	es = n + er
b5:
	iu = *(*int32)(unsafe.Add(a, uint32(es)))
	aQ = iu
	goto n
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+28))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	aQ = is
	goto n
bX:
	if bZ == 0 {
		goto b6
	}
	if aP&64 != 0 {
		goto b7
	}
	eq = 28
b8:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(n+eq))))
	aQ = io
	goto n
b0:
	ep = 20
	goto b1
b6:
	ip = *(*int32)(unsafe.Add(a, uint32(n)+28))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	aQ = iq
	goto n
b7:
	eq = 20
	goto b8
b2:
	it = *(*int32)(unsafe.Add(a, uint32(n)+28))
	es = it
	goto b5
b3:
	er = 20
	goto b4
as:
	ga = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	gc = 0
	gd = 2486
	jv = Fn8220(m)
	a = m.M
	if jv != 0 {
		A = d
		B = gc
		C = c
		D = Q
		E = gd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	ge = m.G1
	if Q != 0 {
		goto b9
	}
	gf = 24710
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge + gf
	jw = m.G25
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, ge+49421, b+112)
	a = m.M
	A = d
	B = gc
	C = c
	D = Q
	E = gd
	goto c
h:
	jf = m.G5
	if d == jf {
		goto o
	}
	Z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if Z != 0 {
		goto cb
	}
	f = d
	g = 2490
	h = y
	i = o
	goto a
au:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = fU
	y = fV
	goto h
bR:
	iC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[127])))
	iD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ew, b1, iD)
	a = m.M
	if aS == 0 {
		goto cc
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		I = aS
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
	I = aS
av:
	iH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iI = m.G43
	if iH == iI {
		goto cd
	}
	eH = b + 236
	ag = 0
	aT = I
	eI = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	k = Fn7958(m, aT, eH, eI)
	a = m.M
	if ag == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		goto aw
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM
	if eM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	if k != 0 {
		goto cf
	}
	f = d
	g = 2488
	h = c
	i = 0
	goto a
bS:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ax
	}
	iz = m.G11
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, ey, iA)
	a = m.M
	if iB != 0 {
		goto cg
	}
	f = d
	g = 2486
	h = c
	i = U
	goto a
ax:
	ez = Fn7969(m, b0)
	a = m.M
	if ez != 0 {
		J = ez
		goto aq
	}
	f = d
	g = 2486
	h = c
	i = U
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cc:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto ay
	}
	iE = m.G11
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eB, iF)
	a = m.M
	if iG != 0 {
		goto ch
	}
	f = d
	g = 2488
	h = c
	i = U
	goto a
ay:
	eC = Fn7969(m, b1)
	a = m.M
	if eC != 0 {
		I = eC
		goto av
	}
	f = d
	g = 2488
	h = c
	i = U
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eD + 1
ci:
	eE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eE + 1
cj:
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
	eH = b + 232
	ag = b3
	aT = b2
	eI = 2
	goto ce
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iJ = m.G21
	if eN == iJ {
		goto ck
	}
	iK = m.G20
	if eN != iK {
		goto cl
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eO != 2 {
		aU = eO
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eQ {
		eR = eP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ + 1
	iL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eR = iL
cm:
	b4 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eS <= 1073741823 {
		eZ = bb
		e0 = eS
		b7 = b4
		goto aB
	}
	aV = bb
	aW = b4
aC:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e1 {
		V = aV
		W = aW
		goto p
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e2
	if e2 == 0 {
		e8 = k
		e9 = aV
		fa = aW
		goto aD
	}
	V = aV
	W = aW
p:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		o = V
		y = W
		goto h
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		o = V
		y = W
		goto h
	}
	fU = V
	fV = W
	goto au
aE:
	fe = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fe {
		goto aF
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ff
	if ff != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	fg = 0
	fh = 2488
	iW = Fn8220(m)
	a = m.M
	if iW != 0 {
		A = d
		B = fg
		C = c
		D = P
		E = fh
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	fi = m.G1
	if P != 0 {
		goto cn
	}
	fj = 24710
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi + fj
	iX = m.G25
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, fi+49421, b+64)
	a = m.M
	A = d
	B = fg
	C = c
	D = P
	E = fh
	goto c
aD:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	V = e9
	W = fa
	goto p
cp:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	P = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if P != 0 {
		goto cq
	}
	fd = 0
	goto aE
aH:
	q = d
	r = k
	s = c
	t = 0
	u = 2488
	goto b
cl:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto cp
	}
	goto aH
aB:
	*(*int32)(unsafe.Add(a, uint32(b7))) = e0 + 1
	aV = eZ
	aW = b7
	goto aC
cr:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eX + 1
cs:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= eY {
		aV = bc
		aW = b6
		goto aC
	}
	eZ = bc
	e0 = eY
	b7 = b6
	goto aB
aA:
	if aU < 3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iM = m.G1
	iN = m.G25
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, iM+98363, b+32)
	a = m.M
	goto aH
ck:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eT == 2 {
		goto cr
	}
	aU = eT
	goto aA
ct:
	b5 = 0
	eU = 2488
	if aU < b5 {
		q = d
		r = k
		s = c
		t = b5
		u = eU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	eV = m.G1
	if aU == 1 {
		goto cu
	}
	eW = 24710
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	iQ = m.G25
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, eV+49421, b+48)
	a = m.M
	q = d
	r = k
	s = c
	t = b5
	u = eU
	goto b
cu:
	eW = 98896
	goto cv
cq:
	aX = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aX == 0 {
		fd = 1
		goto aE
	}
	e5 = 0
	iU = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	iV = Fn8223(m, iU, 2)
	a = m.M
	if !(e5 <= iV) {
		ai = d
		aj = e5
		ak = c
		al = P
		aa = w
		am = aX
		an = 2488
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e6 {
		V = P
		W = aX
		goto p
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e7
	if e7 != 0 {
		V = P
		W = aX
		goto p
	}
	e8 = w
	e9 = P
	fa = aX
	goto aD
cn:
	fj = 98896
	goto co
bT:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fk + 1
cw:
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fl {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
cx:
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto aI
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	fo = b + 232
	ah = ca
	aY = b9
	fp = 2
	goto bU
bV:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i2 = m.G21
	if fu == i2 {
		goto cy
	}
	i3 = m.G20
	if fu != i3 {
		goto cz
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fv != 2 {
		aZ = fv
		goto aJ
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		fy = fw
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fx + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fy = i4
cA:
	cb = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fz <= 1073741823 {
		fG = bd
		fH = fz
		ce = cb
		goto aK
	}
	a0 = bd
	a1 = cb
aL:
	fI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fI {
		X = a0
		Y = a1
		goto q
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ == 0 {
		fP = l
		fQ = a0
		fR = a1
		goto aM
	}
	X = a0
	Y = a1
q:
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		o = X
		y = Y
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		o = X
		y = Y
		goto h
	}
	fU = X
	fV = Y
	goto au
aM:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	X = fQ
	Y = fR
	goto q
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	jc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(jc)+112))
	Q = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Q != 0 {
		goto cC
	}
	f9 = 0
	goto as
aO:
	q = d
	r = l
	s = c
	t = 0
	u = 2486
	goto b
cz:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto cB
	}
	goto aO
aK:
	*(*int32)(unsafe.Add(a, uint32(ce))) = fH + 1
	a0 = fG
	a1 = ce
	goto aL
cD:
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fE + 1
cE:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= fF {
		a0 = be
		a1 = cd
		goto aL
	}
	fG = be
	fH = fF
	ce = cd
	goto aK
aJ:
	if aZ < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	i5 = m.G1
	i6 = m.G25
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, i5+98363, b+80)
	a = m.M
	goto aO
cy:
	fA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fA == 2 {
		goto cD
	}
	aZ = fA
	goto aJ
cF:
	cc = 0
	fB = 2486
	if aZ < cc {
		q = d
		r = l
		s = c
		t = cc
		u = fB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	fC = m.G1
	if aZ == 1 {
		goto cG
	}
	fD = 24710
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fC + fD
	i9 = m.G25
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, fC+49421, b+96)
	a = m.M
	q = d
	r = l
	s = c
	t = cc
	u = fB
	goto b
cG:
	fD = 98896
	goto cH
cC:
	a2 = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if a2 == 0 {
		f9 = 1
		goto as
	}
	fM = 0
	jd = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	je = Fn8223(m, jd, 2)
	a = m.M
	if !(fM <= je) {
		ai = d
		aj = fM
		ak = c
		al = Q
		aa = x
		am = a2
		an = 2486
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		X = Q
		Y = a2
		goto q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		X = Q
		Y = a2
		goto q
	}
	fP = x
	fQ = Q
	fR = a2
	goto aM
o:
	jp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jq = m.G20
	if jp != jq {
		goto cI
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f2 <= bf {
		goto aP
	}
	if bf <= f2>>1 {
		goto aP
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f3 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bf + 1
	jr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(jr+bf<<2))) = o
r:
	bh = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bh != 0 {
		goto cK
	}
	f = d
	g = 2492
	h = y
	i = o
	goto a
cb:
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
cL:
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(jg))) = d
	fX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+56))
	if fY == 0 {
		goto cM
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if fZ != 0 {
		goto cN
	}
cM:
	jh = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jh
	ji = m.G1
	jj = m.G10
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+11081, b+16)
	a = m.M
cO:
	q = d
	r = Z
	s = y
	t = o
	u = 2490
	goto b
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto o
cN:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[128])))
	jo = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, o, jn, Z)
	a = m.M
	if 0 <= jo {
		goto cP
	}
	goto cO
aQ:
	f = d
	g = 2491
	h = y
	i = o
	goto a
cI:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	f4 = 0
	bg = m.Env.PyObject_VectorcallMethod(m, ju, b+232, int32(-2147483646), f4)
	a = m.M
	if bg == f4 {
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto r
aP:
	js = m.Env.PyList_Append(m, p, o)
	a = m.M
	if 0 <= js {
		goto r
	}
	goto aQ
cK:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = p
	f8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f8 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f8 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = y
	ay = d
	br = bh
	bs = y
	az = o
	goto s
b9:
	gf = 98896
	goto ca
a6:
	gm = 98896
	goto a7
}
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, gI, c, gJ, b6, b7, cI, gK, gL, at, bz, gM, gN, gO, bA, cJ int32
	var h, cK, cL, gP, gQ, bB, cM, cN, bC, gR, gS, gT, cO, cP, cQ, cR int32
	var j, gU, bD, gV, gW, gX, cS, gY, cT, gZ, g0, t, cU, aY, cV, g1 int32
	var g2, cW, cX, cY, cZ, c0, c1, bE, aZ, g3, c2, c3, bF, g4, b8, bG int32
	var bH, bI, c4, bJ, g, a0, a1, c5, n, d, o, f, p, k, i, V int32
	var g5, g6, c6, g7, b9, c7, ca, c8, c9, cb, cc, da, db, g8, g9, ha int32
	var cd, dc, dd, de, hb, ce, hc, a2, df, dg, hd, he, hf, dh, B, hg int32
	var di, hh, dj, hi, hj, C, dk, dl, hk, hl, cf, cg, dm, dn, do, dp int32
	var a3, aM, dq, dr, ds, dt, du, dv, dw, l, ch, dx, hm, hn, dy, dz int32
	var bK, dA, ho, dB, ci, dC, dD, a4, hp, hq, hr, hs, dE, dF, dG, ht int32
	var hu, hv, bL, dH, cj, dI, dJ, ck, dK, a5, a6, dL, dM, u, dN, dO int32
	var hw, cl, au, a7, hx, hy, dP, dQ, dR, dS, dT, b, s, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, hz, cm, hA, a8, d2, d3, hB, hC, hD, d4, D int32
	var hE, d5, hF, d6, hG, hH, av, d7, d8, d9, ea, eb, ec, hI, ed, hJ int32
	var ee, hK, hL, v, a9, ba, hM, ef, hN, eg, hO, hP, eh, hQ, hR, hS int32
	var hT, ei, ej, aw, ek, el, em, en, hU, eo, hV, ep, hW, hX, E, eq int32
	var hY, er, hZ, es, cn, h0, h1, et, h2, h3, h4, h5, eu, ev, ew, ex int32
	var ey, ez, e, w, h6, h7, h8, h9, ia, eA, eB, eC, eD, eE, co, eF int32
	var bb, ib, ic, F, eG, eH, eI, eJ, bc, q, eK, eL, eM, cp, id, eN int32
	var ie, bd, ig, ih, cq, ii, ij, ik, G, il, im, in, io, ip, cr, eO int32
	var eP, eQ, iq, be, eR, eS, eT, bM, bN, ir, eU, is, bf, it, iu, cs int32
	var iv, iw, ix, H, iy, iz, iA, iB, iC, ct, eV, eW, eX, iD, bg, eY int32
	var eZ, e0, e1, iE, iF, iG, iH, e2, e3, e4, e5, e6, cu, bO, iI, e7 int32
	var iJ, bh, iK, iL, cv, iM, iN, iO, I, iP, iQ, iR, iS, iT, cw, e8 int32
	var e9, fa, iU, bi, fb, fc, iV, iW, iX, iY, fd, fe, ff, fg, fh, fi int32
	var iZ, cx, i0, bj, fj, fk, i1, i2, i3, fl, y, fm, bP, fn, i4, i5 int32
	var fo, fp, fq, fr, fs, i6, cy, i7, bk, ft, fu, i8, i9, ja, fv, z int32
	var fw, bQ, fx, jb, jc, fy, fz, jd, fA, je, fB, jf, fC, fD, cz, cA int32
	var A, r, jg, jh, ji, jj, fE, fF, fG, fH, fI, fJ, bl, jk, jl, J int32
	var fK, fL, fM, fN, fO, bm, W, fP, fQ, fR, fS, fT, fU, bR, fV, jm int32
	var jn, fW, fX, bn, bo, cB, ax, ay, az, fY, fZ, f0, f1, f2, f3, f4 int32
	var bS, f5, aN, aO, aP, cC, cD, cE, cF, cG, f6, f7, f8, jo, f9, ga int32
	var jp, jq, jr, K, x, L, N, O, P, Q, R, S, T, gb, gc, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, X, Y, Z, aa, ab, ac, ad, ae, af, aL int32
	var ag, ah, gd, ge, gf, gg, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var gh, gi, gj, gk, aQ, aR, aS, aT, aU, aV, aW, aX, gl, bp, bq, br int32
	var bs, bt, bu, bv, bw, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, U, as, b5, gG, gH, bx, by int32
	var js int64
	_, _, _, _, _ = gO, gT, hs, hv, jr
	cH = 0
	gI = m.G0
	c = gI - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cH
	gJ = m.G1
	js = *(*int64)(unsafe.Add(a, uint32(gJ)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = js
	if l3 == cH {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 < 0 {
		goto d
	}
	if b6 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bC + 84124
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bC + 98896
	gR = m.G10
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bC+98279, c+48)
	a = m.M
d:
	gD = m.G1
	Fn9254(m, gD+83803, 232, gD+1766)
	a = m.M
	bx = c
	by = 0
m:
	m.G0 = bx + 112
	return by
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if b5 == 0 {
		bx = U
		by = as
		goto m
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gG {
		bx = U
		by = as
		goto m
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gH
	if gH != 0 {
		bx = U
		by = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bx = U
	by = as
	goto m
W:
	gF = m.G1
	Fn9254(m, gF+83803, gE, gF+1766)
	a = m.M
	U = c
	as = 0
	goto f
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
X:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j != 0 {
		goto ba
	}
	gE = 235
	goto W
bb:
	if at == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cP
	if cP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto d
B:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cK + 1
bc:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cL
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	bB = m.Env.PyObject_VectorcallMethod(m, gQ, c+104, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	if bB != 0 {
		goto a9
	}
	gE = 234
	goto W
U:
	if l2 != 1 {
		goto a8
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cJ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bA
	h = bA
	goto B
V:
	gK = m.G1
	gL = Fn9343(m, l3, l1+l2<<2, c+104, c+100, l2, b6, gK+84124)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if gL < 0 {
		goto bb
	}
	if l2 != 0 {
		h = at
		goto B
	}
	if at != 0 {
		h = at
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bz + 84124
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bz + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz + 98896
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, bz+98279, c+80)
	a = m.M
	goto d
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < cI {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = cI + 1
be:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b7
	goto V
ba:
	gU = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < bD {
		goto Z
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = bD + 1
	if bD == 1073741823 {
		goto Z
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = bD + 2
Z:
	gX = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[131])))
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if cT == 0 {
		goto bf
	}
	gZ = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, h, cS)
	a = m.M
	t = gZ
bg:
	cU = m.G5
	if t != 0 {
		goto bh
	}
	aY = 0
	aQ = aY
	aR = cU
	aS = aY
	aT = 238
	aU = cU
	aV = aY
	aW = aY
	aX = aY
g:
	gl = m.G1
	Fn9254(m, gl+83803, aT, gl+1766)
	a = m.M
	bp = aQ
	bq = aR
	br = aS
	bs = 0
	bt = aU
	bu = aV
	bv = aW
	bw = aX
bi:
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	if bq == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	if bt == 0 {
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gr {
		goto D
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gs
	if gs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	if bp == 0 {
		goto E
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		goto E
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gu
	if gu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
E:
	if bu == 0 {
		goto F
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gv {
		goto F
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gw
	if gw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	if br == 0 {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		goto G
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if bv == 0 {
		goto H
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gz {
		goto H
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gA
	if gA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
H:
	if bw == 0 {
		U = c
		as = bs
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gB {
		U = c
		as = bs
		goto f
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gC
	if gC != 0 {
		U = c
		as = bs
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	U = c
	as = bs
	goto f
bf:
	g0 = m.Env.PyObject_GetAttr(m, h, cS)
	a = m.M
	t = g0
	goto bg
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g1 = m.G20
	if cV == g1 {
		goto bj
	}
	g2 = m.G21
	if cV != g2 {
		goto bk
	}
bj:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if cW <= 1073741823 {
		goto bl
	}
	bJ = 0
	g = t
	a0 = 0
I:
	a1 = 0
	c5 = m.G5
	n = a1
	d = c5
	o = a1
	f = c5
	p = a1
	k = a1
	i = a1
	V = bJ
ab:
	if a0 != 0 {
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g6 = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g5 != g6 {
		goto bn
	}
	if c6 <= V {
		goto n
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(g7+V<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if c7 < 1073741824 {
		c9 = c7
		cb = b9
		goto ac
	}
	cc = b9
ad:
	l = cc
	ch = V + 1
bo:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hm = m.G21
	if dx == hm {
		goto bp
	}
	hn = m.G20
	if dx != hn {
		goto bq
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dy != 2 {
		a4 = dy
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dA {
		dB = dz
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dA + 1
	ho = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dB = ho
br:
	ci = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if dC <= 1073741823 {
		dJ = dC
		ck = ci
		dK = bK
		goto af
	}
	a5 = ci
	a6 = bK
ag:
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dL {
		b = a5
		s = a6
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dM
	if dM == 0 {
		dR = l
		dS = a5
		dT = a6
		goto ah
	}
	b = a5
	s = a6
o:
	if n == 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if p == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dY + 1
bs:
	if o == 0 {
		goto L
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		goto L
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	d1 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[132])))
	cm = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[133])))
	hA = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, hz, cm, hA)
	a = m.M
	if a8 == 0 {
		goto bt
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d2 {
		D = a8
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d2 + 1
	D = a8
ai:
	hE = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[134])))
	hF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if d6 == 0 {
		goto bu
	}
	hG = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, D, d5)
	a = m.M
	av = hG
bv:
	if av != 0 {
		goto bw
	}
	K = s
	x = D
	L = d
	N = b
	O = 246
	P = f
	Q = b
	R = k
	S = i
	T = g
a:
	gb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gb {
		goto aj
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gc
	if gc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	aA = 0
	aB = K
	aC = S
	aD = Q
	aE = L
	aF = N
	aG = 0
	aH = O
	aI = P
	aJ = R
	aK = T
h:
	if aK != 0 {
		goto bx
	}
	ai = aA
	aj = aB
	ak = aE
	al = aF
	am = aH
	an = aI
	ao = aD
	ap = aJ
	aq = aC
	ar = aG
p:
	if ai == 0 {
		goto M
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gh {
		goto M
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gi
	if gi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	if ar == 0 {
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		aX = aq
		goto g
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		aX = aq
		goto g
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gk
	if gk != 0 {
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		aX = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aQ = aj
	aR = ak
	aS = al
	aT = am
	aU = an
	aV = ao
	aW = ap
	aX = aq
	goto g
i:
	gd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gd {
		goto ak
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ge
	if ge != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ak:
	if ah == 0 {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gf {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		goto p
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gg
	if gg != 0 {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ai = X
	aj = Y
	ak = Z
	al = aa
	am = ab
	an = ac
	ao = ad
	ap = ae
	aq = af
	ar = ag
	goto p
q:
	X = bT
	Y = bU
	Z = bW
	aa = bX
	ab = bY
	ac = bZ
	ad = bV
	ae = b0
	af = b1
	aL = b2
	ag = b3
	ah = b4
	goto i
al:
	if 1073741823 < b8 {
		bJ = bG
		g = bH
		a0 = bI
		goto I
	}
	c4 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		bJ = bG
		g = bH
		a0 = bI
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bJ = bG
	g = bH
	a0 = bI
	goto I
bk:
	cZ = 238
	c0 = 0
	c1 = m.G5
	bE = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bE != 0 {
		goto by
	}
	aZ = 0
	K = c0
	x = t
	L = c1
	N = aZ
	O = cZ
	P = c1
	Q = aZ
	R = aZ
	S = aZ
	T = aZ
	goto a
bl:
	cX = cW + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	cY = 0
	b8 = cX
	bG = cY
	bH = t
	bI = cY
	goto al
by:
	g3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g3)+112))
	c3 = m.G5
	if c2 == 0 {
		bF = 0
		K = c0
		x = t
		L = c3
		N = bF
		O = cZ
		P = c3
		Q = bF
		R = bF
		S = bF
		T = bE
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(t)))
	b8 = g4
	bG = -1
	bH = bE
	bI = c2
	goto al
am:
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto an
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	jo = Fn9347(m)
	a = m.M
	if jo != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f6
	f9 = m.G1
	if au != 0 {
		goto bA
	}
	ga = 24710
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f9 + ga
	jp = m.G25
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, f9+49421, c+32)
	a = m.M
bz:
	X = 0
	Y = n
	Z = d
	aa = o
	ab = 238
	ac = f
	ad = p
	ae = k
	af = i
	aL = g
	ag = 0
	ah = au
	goto i
N:
	X = cC
	Y = s
	Z = d
	aa = b
	ab = cD
	ac = f
	ad = b
	ae = cE
	af = i
	aL = g
	ag = cF
	ah = cG
	goto i
e:
	cC = aN
	cD = aO
	cE = k
	cF = aP
	cG = 0
	goto N
ao:
	f5 = 0
	aN = f5
	aO = 246
	aP = f5
	goto e
r:
	K = s
	x = E
	L = d
	N = b
	O = bS
	P = f
	Q = b
	R = aw
	S = i
	T = g
	goto a
ap:
	f4 = 0
	bT = f4
	bU = e
	bV = b
	bW = d
	bX = b
	bY = f2
	bZ = f
	b0 = w
	b1 = i
	b2 = g
	b3 = f3
	b4 = f4
	goto q
aq:
	bT = fY
	bU = e
	bV = b
	bW = d
	bX = b
	bY = fZ
	bZ = f
	b0 = w
	b1 = q
	b2 = g
	b3 = f0
	b4 = f1
	goto q
b:
	fY = ax
	fZ = ay
	f0 = az
	f1 = 0
	goto aq
O:
	ax = d
	ay = 251
	az = cB
	goto b
j:
	ax = b
	ay = bn
	az = bo
	goto b
ar:
	fX = 0
	ax = fX
	ay = 253
	az = fX
	goto b
bC:
	fW = 0
	aA = fW
	aB = e
	aC = A
	aD = b
	aE = r
	aF = r
	aG = fW
	aH = 259
	aI = W
	aJ = w
	aK = g
	goto h
n:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	de = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[132])))
	ce = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[135])))
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, hb, ce, hc)
	a = m.M
	if a2 == 0 {
		goto bD
	}
	df = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < df {
		B = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = df + 1
	B = a2
at:
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[136])))
	hh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dj == 0 {
		goto bE
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, B, di)
	a = m.M
	C = hi
bF:
	if C != 0 {
		goto bG
	}
	K = n
	x = B
	L = d
	N = o
	O = 260
	P = f
	Q = p
	R = k
	S = i
	T = 0
	goto a
bm:
	da = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if da != 0 {
		l = da
		ch = V
		goto bo
	}
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto n
	}
	g8 = m.G22
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = Fn9276(m, db, g9)
	a = m.M
	if ha != 0 {
		goto bH
	}
	cd = 0
	X = cd
	Y = n
	Z = d
	aa = o
	ab = 238
	ac = f
	ad = p
	ae = k
	af = i
	aL = g
	ag = cd
	ah = cd
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(cb))) = c9 + 1
	cc = cb
	goto ad
bn:
	if c6 <= V {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g+16+V<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c8 {
		cc = ca
		goto ad
	}
	c9 = c8
	cb = ca
	goto ac
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
P:
	aQ = n
	aR = d
	aS = o
	aT = 260
	aU = f
	aV = p
	aW = k
	aX = i
	goto g
bD:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bI
	}
	hd = m.G11
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dg, he)
	a = m.M
	if hf == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dh = Fn9257(m, ce)
	a = m.M
	if dh == 0 {
		goto P
	}
	B = dh
	goto at
bE:
	hj = m.Env.PyObject_GetAttr(m, B, di)
	a = m.M
	C = hj
	goto bF
bG:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto au
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	hk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hl = m.G43
	if hk == hl {
		goto bJ
	}
	a3 = C
	aM = 0
	dq = -2147483647
	dr = c + 108
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aM
	ds = Fn9246(m, a3, dr, dq)
	a = m.M
	if aM == 0 {
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	if ds == 0 {
		goto P
	}
	bp = n
	bq = d
	br = o
	bs = ds
	bt = f
	bu = p
	bv = k
	bw = i
	goto bi
bJ:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dm + 1
bL:
	dn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dn + 1
bM:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto aw
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	a3 = cf
	aM = cg
	dq = 2
	dr = c + 104
	goto bK
ah:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	b = dS
	s = dT
	goto o
bq:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto bN
	}
	K = n
	x = l
	L = d
	N = o
	O = 238
	P = f
	Q = p
	R = k
	S = i
	T = g
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(ck))) = dJ + 1
	a5 = ck
	a6 = dK
	goto ag
bO:
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dH + 1
bP:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= dI {
		a5 = cj
		a6 = bL
		goto ag
	}
	dJ = dI
	ck = cj
	dK = bL
	goto af
ae:
	if a4 < 3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	hp = m.G1
	hq = m.G25
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+98363, c)
	a = m.M
	K = n
	x = l
	L = d
	N = o
	O = 238
	P = f
	Q = p
	R = k
	S = i
	T = g
	goto a
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dD == 2 {
		goto bO
	}
	a4 = dD
	goto ae
bQ:
	dE = 238
	if a4 < 0 {
		K = n
		x = l
		L = d
		N = o
		O = dE
		P = f
		Q = p
		R = k
		S = i
		T = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	dF = m.G1
	if a4 == 1 {
		goto bR
	}
	dG = 24710
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dF + dG
	ht = m.G25
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dF+49421, c+16)
	a = m.M
	K = n
	x = l
	L = d
	N = o
	O = dE
	P = f
	Q = p
	R = k
	S = i
	T = g
	goto a
bR:
	dG = 98896
	goto bS
bN:
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		goto ax
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	au = m.T0[cl].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if au == 0 {
		f6 = 0
		goto am
	}
	a7 = m.T0[cl].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if a7 == 0 {
		f6 = 1
		goto am
	}
	hx = m.T0[cl].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	hy = Fn9348(m, hx, 2)
	a = m.M
	if !(0 <= hy) {
		X = a7
		Y = n
		Z = d
		aa = o
		ab = 238
		ac = f
		ad = p
		ae = k
		af = i
		aL = g
		ag = u
		ah = au
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		b = a7
		s = au
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		b = a7
		s = au
		goto o
	}
	dR = u
	dS = a7
	dT = au
	goto ah
bt:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bT
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, d3, hC)
	a = m.M
	if hD == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	d4 = Fn9257(m, cm)
	a = m.M
	if d4 == 0 {
		goto ao
	}
	D = d4
	goto ai
bu:
	hH = m.Env.PyObject_GetAttr(m, D, d5)
	a = m.M
	av = hH
	goto bv
bw:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d7 {
		goto ay
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d8
	if d8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	d9 = 0
	ea = Fn9380(m, b, av)
	a = m.M
	if !(d9 <= ea) {
		aN = av
		aO = 246
		aP = d9
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if ea != 0 {
		goto bU
	}
	e = s
	w = k
bV:
	h6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h6 != 0 {
		goto bW
	}
	A = i
	r = b
s:
	jg = m.G31
	if e == jg {
		goto aA
	}
	jh = m.G30
	if e == jh {
		goto aA
	}
	ji = m.G5
	if e != ji {
		goto bX
	}
aA:
	jj = m.G31
	fG = base.B2i32(e == jj)
bY:
	if fG != 0 {
		goto bZ
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fH {
		W = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fH + 1
	W = e
k:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto aB
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	fR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fR {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fR + 1
b0:
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	fU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fU <= bR {
		goto aD
	}
	if bR <= fU>>1 {
		goto aD
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bR + 1
	jm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(jm+bR<<2))) = e
	n = e
	d = r
	o = r
	f = W
	p = b
	k = w
	i = A
	V = ch
	goto ab
bU:
	hI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[137])))
	hJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if ee == 0 {
		goto b2
	}
	hK = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, s, ed)
	a = m.M
	v = hK
b3:
	a9 = 0
	ba = 247
	if v != 0 {
		goto b4
	}
	aN = 0
	aO = ba
	aP = a9
	goto e
b2:
	hL = m.Env.PyObject_GetAttr(m, s, ed)
	a = m.M
	v = hL
	goto b3
b4:
	hM = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[138])))
	hN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if eg == 0 {
		goto b5
	}
	hO = m.G1
	hP = m.Env.Py_EnterRecursiveCall(m, hO+15237)
	a = m.M
	if hP != 0 {
		aN = v
		aO = ba
		aP = a9
		goto e
	}
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, v, ef, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eh != 0 {
		aw = eh
		goto aE
	}
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		aN = v
		aO = ba
		aP = a9
		goto e
	}
	hR = m.G1
	hS = m.G12
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+46857)
	a = m.M
	aN = v
	aO = ba
	aP = a9
	goto e
aE:
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	if k == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[139])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ep == 0 {
		goto b6
	}
	hW = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, aw, eo)
	a = m.M
	E = hW
b7:
	if E != 0 {
		goto b8
	}
	eq = 0
	cC = eq
	cD = 248
	cE = aw
	cF = a9
	cG = eq
	goto N
b5:
	ei = 0
	ej = m.Env.PyObject_Call(m, v, ef, ei)
	a = m.M
	if ej != 0 {
		aw = ej
		goto aE
	}
	cC = v
	cD = ba
	cE = k
	cF = 0
	cG = ei
	goto N
b6:
	hX = m.Env.PyObject_GetAttr(m, aw, eo)
	a = m.M
	E = hX
	goto b7
b8:
	hY = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[140])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	es = *(*int32)(unsafe.Add(a, uint32(hZ)+64))
	if es == 0 {
		goto b9
	}
	cn = 248
	h0 = m.G1
	h1 = m.Env.Py_EnterRecursiveCall(m, h0+15237)
	a = m.M
	if h1 != 0 {
		bS = cn
		goto r
	}
	et = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, E, er, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if et != 0 {
		ev = et
		goto aG
	}
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		bS = cn
		goto r
	}
	h3 = m.G1
	h4 = m.G12
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.Env.PyErr_SetString(m, h5, h3+46857)
	a = m.M
	bS = cn
	goto r
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aH
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ey {
		goto aI
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ez
	if ez != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	e = ev
	w = aw
	goto bV
b9:
	eu = m.Env.PyObject_Call(m, E, er, int32(0))
	a = m.M
	if eu != 0 {
		ev = eu
		goto aG
	}
	bS = 248
	goto r
bW:
	h7 = m.G31
	if e == h7 {
		goto aJ
	}
	h8 = m.G30
	if e == h8 {
		goto aJ
	}
	h9 = m.G5
	if e != h9 {
		goto ca
	}
aJ:
	ia = m.G31
	eC = base.B2i32(e == ia)
cb:
	if eC != 0 {
		goto cc
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eD {
		q = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eD + 1
	q = e
l:
	if i == 0 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
cd:
	cp = 0
	id = m.G5
	eN = Fn9363(m, d, id)
	a = m.M
	if eN < cp {
		cB = cp
		goto O
	}
	if eN == 0 {
		goto ce
	}
	ie = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[141])))
	ig = m.G5
	if bd != ig {
		goto cf
	}
	ih = m.G5
	if d != ih {
		goto t
	}
	be = 0
u:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	if be == 0 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eT + 1
cg:
	bM = 0
	bN = 252
	ir = m.G5
	eU = Fn9380(m, b, ir)
	a = m.M
	if eU < bM {
		bn = bN
		bo = bM
		goto j
	}
	if eU != 0 {
		goto ch
	}
	is = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[141])))
	it = m.G5
	if bf != it {
		goto ci
	}
	iu = m.G5
	if b != iu {
		goto w
	}
	bg = 1
x:
	eY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aL:
	if bg != 0 {
		goto y
	}
c:
	A = q
	r = b
	goto s
ca:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eA <= eB {
		eC = eB
		goto cb
	}
	f2 = 250
	f3 = eA
	goto ap
cc:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
cj:
	co = 0
	eF = 250
	bb = Fn9350(m, e, co, co)
	a = m.M
	if bb == 0 {
		bT = 0
		bU = e
		bV = b
		bW = d
		bX = b
		bY = eF
		bZ = f
		b0 = w
		b1 = i
		b2 = g
		b3 = co
		b4 = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bb
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	F = m.Env.PyObject_VectorcallMethod(m, ic, c+104, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	if F == 0 {
		f2 = eF
		f3 = 0
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		q = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
	if bc == 1073741823 {
		q = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		q = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	q = F
	goto l
T:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	A = q
	r = cA
	goto s
aO:
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aP:
	jd = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < fA {
		goto ck
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = fA + 1
ck:
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	jf = m.G5
	if 1073741823 < fB {
		A = q
		r = jf
		goto s
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	fD = m.G5
	if fC != 0 {
		A = q
		r = fD
		goto s
	}
	cz = b
	cA = fD
	goto T
aQ:
	if fr != 0 {
		goto c
	}
	fs = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[132])))
	cy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[143])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, i6, cy, i7)
	a = m.M
	if bk == 0 {
		goto cl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		z = bk
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ft + 1
	z = bk
aR:
	fw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fw <= bQ {
		goto aS
	}
	if bQ <= fw>>1 {
		goto aS
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fx {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fx + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bQ + 1
	jb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(jb+bQ<<2))) = z
	goto aO
v:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e6 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e6 + 1
cn:
	cu = 0
	bO = 255
	iI = m.G5
	e7 = Fn9363(m, b, iI)
	a = m.M
	if e7 < cu {
		bn = bO
		bo = cu
		goto j
	}
	if e7 == 0 {
		goto co
	}
	iJ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[141])))
	iK = m.G5
	if bh != iK {
		goto cp
	}
	iL = m.G5
	if b != iL {
		goto z
	}
	bi = 0
A:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aT:
	if bi == 0 {
		goto c
	}
	iV = m.G31
	if f == iV {
		goto aU
	}
	iW = m.G30
	if f == iW {
		goto aU
	}
	iX = m.G5
	if f != iX {
		goto cq
	}
aU:
	iY = m.G31
	fh = base.B2i32(f == iY)
cr:
	if fh != 0 {
		goto c
	}
	fi = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[132])))
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[143])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cx, i0)
	a = m.M
	if bj == 0 {
		goto cs
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fj {
		y = bj
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fj + 1
	y = bj
aV:
	fm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fm <= bP {
		goto aW
	}
	if bP <= fm>>1 {
		goto aW
	}
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fn + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bP + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bP<<2))) = y
cu:
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp == 0 {
		cz = y
		cA = b
		goto T
	}
	goto c
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto v
cv:
	iq = m.Env.PyUnicode_Equal(m, d, bd)
	a = m.M
	be = base.B2i32(iq == 0)
	goto u
t:
	G = m.Env.PyObject_RichCompare(m, d, bd, int32(3))
	a = m.M
	if G == 0 {
		cB = cp
		goto O
	}
	il = m.G31
	if G == il {
		goto aX
	}
	im = m.G30
	if G == im {
		goto aX
	}
	in = m.G5
	if G != in {
		goto cw
	}
aX:
	io = m.G31
	cr = base.B2i32(G == io)
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	eQ = 0
	if cr < eQ {
		cB = eQ
		goto O
	}
	be = cr
	goto u
cf:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = m.G35
	if cq == ii {
		goto t
	}
	ij = m.G36
	if cq != ij {
		goto cy
	}
	if d != bd {
		goto t
	}
	be = 0
	goto u
cy:
	ik = m.G17
	if cq != ik {
		goto t
	}
	if d != bd {
		goto cv
	}
	be = 0
	goto u
cw:
	ip = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cr = ip
	goto cx
y:
	iE = m.G31
	if q == iE {
		goto aZ
	}
	iF = m.G30
	if q == iF {
		goto aZ
	}
	iG = m.G5
	if q != iG {
		goto cz
	}
aZ:
	iH = m.G31
	fr = base.B2i32(q == iH)
	goto aQ
ch:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		goto y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto y
cA:
	iD = m.Env.PyUnicode_Equal(m, b, bf)
	a = m.M
	bg = base.B2i32(iD != 0)
	goto x
w:
	H = m.Env.PyObject_RichCompare(m, b, bf, int32(2))
	a = m.M
	if H == 0 {
		bn = bN
		bo = bM
		goto j
	}
	iy = m.G31
	if H == iy {
		goto a0
	}
	iz = m.G30
	if H == iz {
		goto a0
	}
	iA = m.G5
	if H != iA {
		goto cB
	}
a0:
	iB = m.G31
	ct = base.B2i32(H == iB)
cC:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto a1
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	eX = 0
	if eX <= ct {
		bg = ct
		goto x
	}
	fY = b
	fZ = bN
	f0 = 0
	f1 = eX
	goto aq
ci:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iv = m.G35
	if cs == iv {
		goto w
	}
	iw = m.G36
	if cs != iw {
		goto cD
	}
	if b != bf {
		goto w
	}
	bg = 1
	goto x
cD:
	ix = m.G17
	if cs != ix {
		goto w
	}
	if b != bf {
		goto cA
	}
	bg = 1
	goto x
cB:
	iC = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ct = iC
	goto cC
cz:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if e2 <= e3 {
		fr = e3
		goto aQ
	}
	ax = e2
	ay = bN
	az = 0
	goto b
cq:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ff <= fg {
		fh = fg
		goto cr
	}
	ax = 0
	ay = bO
	az = ff
	goto b
co:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto c
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe == 0 {
		cz = b
		cA = b
		goto T
	}
	goto c
cE:
	iU = m.Env.PyUnicode_Equal(m, b, bh)
	a = m.M
	bi = base.B2i32(iU == 0)
	goto A
z:
	I = m.Env.PyObject_RichCompare(m, b, bh, int32(3))
	a = m.M
	if I == 0 {
		bn = bO
		bo = cu
		goto j
	}
	iP = m.G31
	if I == iP {
		goto a2
	}
	iQ = m.G30
	if I == iQ {
		goto a2
	}
	iR = m.G5
	if I != iR {
		goto cF
	}
a2:
	iS = m.G31
	cw = base.B2i32(I == iS)
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e8 {
		goto a3
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e9
	if e9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	fa = 0
	if cw < fa {
		bn = bO
		bo = fa
		goto j
	}
	bi = cw
	goto A
cp:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = m.G35
	if cv == iM {
		goto z
	}
	iN = m.G36
	if cv != iN {
		goto cH
	}
	if b != bh {
		goto z
	}
	bi = 0
	goto A
cH:
	iO = m.G17
	if cv != iO {
		goto z
	}
	if b != bh {
		goto cE
	}
	bi = 0
	goto A
cF:
	iT = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cw = iT
	goto cG
a4:
	fq = 0
	ax = fq
	ay = 256
	az = fq
	goto b
cs:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cI
	}
	i1 = m.G11
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, fk, i2)
	a = m.M
	if i3 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	fl = Fn9257(m, cx)
	a = m.M
	if fl == 0 {
		goto a4
	}
	y = fl
	goto aV
aW:
	i5 = m.Env.PyList_Append(m, j, y)
	a = m.M
	if i5 != -1 {
		goto cu
	}
	aA = y
	aB = e
	aC = q
	aD = b
	aE = d
	aF = b
	aG = 0
	aH = 256
	aI = f
	aJ = w
	aK = g
	goto h
cl:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cJ
	}
	i8 = m.G11
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, fu, i9)
	a = m.M
	if ja == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fv = Fn9257(m, cy)
	a = m.M
	if fv == 0 {
		goto ar
	}
	z = fv
	goto aR
aS:
	jc = m.Env.PyList_Append(m, j, z)
	a = m.M
	if jc != -1 {
		goto aO
	}
	ax = z
	ay = 253
	az = bM
	goto b
bX:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fE <= fF {
		fG = fF
		goto bY
	}
	aA = fE
	aB = e
	aC = A
	aD = b
	aE = d
	aF = r
	aG = 0
	aH = 257
	aI = f
	aJ = w
	aK = g
	goto h
bZ:
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fI {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fI + 1
cK:
	fJ = 257
	bl = Fn9350(m, e, -1, 1)
	a = m.M
	if bl == 0 {
		aA = 0
		aB = e
		aC = A
		aD = b
		aE = d
		aF = r
		aG = h
		aH = fJ
		aI = f
		aJ = w
		aK = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bl
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	J = m.Env.PyObject_VectorcallMethod(m, jl, c+104, int32(-2147483646), int32(0))
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto a5
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a5:
	fM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fM {
		goto a6
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fN
	if fN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a6:
	if J == 0 {
		fO = 0
		aA = fO
		aB = e
		aC = A
		aD = b
		aE = d
		aF = r
		aG = fO
		aH = fJ
		aI = f
		aJ = w
		aK = g
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		W = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm + 1
	if bm == 1073741823 {
		W = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		W = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	W = J
	goto k
aD:
	jn = m.Env.PyList_Append(m, j, e)
	a = m.M
	if jn != -1 {
		n = e
		d = r
		o = r
		f = W
		p = b
		k = w
		i = A
		V = ch
		goto ab
	}
	goto bC
bA:
	ga = 98896
	goto bB
bx:
	bT = aA
	bU = aB
	bV = aD
	bW = aE
	bX = aF
	bY = aH
	bZ = aI
	b0 = aJ
	b1 = aC
	b2 = aK
	b3 = aG
	b4 = 0
	goto q
}
