//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p67"
	"unsafe"
)

func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bs, eT, aV, aW, bt, aX, eU, eV, bu, eW, bv, eX, bw, aY int32
	var eY, an, eZ, e0, e1, ao, bx, by, aZ, bz, e2, bA, e3, bB, ap, R int32
	var p, S, e4, a0, B, e5, bC, a1, aq, e6, e7, e8, ar, bD, bE, bF int32
	var bG, a2, bH, e9, as, e, g, bI, bJ, bK, bL, fa, a3, fb, X, bM int32
	var bN, fc, fd, fe, bO, q, ff, bP, fg, bQ, fh, fi, n, Y, bR, bS int32
	var fj, bT, fk, bU, fl, fm, C, bV, fn, fo, at, au, bW, bX, bY, bZ int32
	var T, Z, b0, b1, fp, D, b2, f, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, fq, fr, ce, cf, cg, av, a4, fs, ch, ft, a5, aw, ax int32
	var ay, ci, az, aA, aa, h, r, E, fu, fv, cj, fw, a6, ck, a7, cl int32
	var a8, cm, a9, cn, co, fx, fy, fz, cp, cq, cr, cs, ct, cu, aB, aC int32
	var cv, cw, cx, cy, cz, cA, U, cB, s, cC, cD, cE, cF, fA, ba, fB int32
	var ab, cG, cH, fC, fD, fE, cI, t, fF, cJ, fG, cK, fH, fI, o, aD int32
	var cL, cM, cN, fJ, cO, fK, cP, fL, fM, F, fN, fO, aE, bb, cQ, cR int32
	var cS, cT, ac, G, cU, cV, fP, H, cW, bc, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, bd, c5, c6, be, c7, fQ, y, ad, fR, bf, fS, fT, c8, c9 int32
	var fU, aF, aG, da, V, aH, I, aI, aJ, db, dc, dd, de, df, i, j int32
	var k, aK, dg, dh, di, dj, dk, z, u, aL, dl, dm, dn, do, dp, aM int32
	var dq, dr, ds, dt, fV, J, A, fW, du, fX, fY, fZ, f0, f1, bg, dv int32
	var dw, bh, f2, dx, bi, dy, f3, f4, bj, dz, d, dA, f5, dB, f6, dC int32
	var f7, f8, c, K, dD, dE, f9, bk, ga, ae, dF, dG, gb, gc, gd, dH int32
	var L, dI, dJ, dK, dL, ge, bl, gf, af, dM, dN, gg, gh, gi, dO, N int32
	var dP, dQ, dR, dS, gj, bm, gk, ag, dT, dU, gl, gm, gn, dV, O, dW int32
	var dX, dY, dZ, gp, bn, gq, ah, d0, d1, gr, gs, gt, d2, P, d3, d4 int32
	var d5, d6, gu, bo, gv, ai, d7, d8, gw, gx, gy, d9, Q, ea, eb, ec int32
	var ed, ee, gz, gA, gB, aj, ef, eg, eh, ak, v, w, x, aN, W, ei int32
	var ej, gC, gD, gE, gF, gG, gH, al, ek, aO, el, em, en, eo, ep, eq int32
	var aP, er, es, aQ, et, eu, aR, ev, ew, ex, bp, ey, ez, bq, eA, eB int32
	var eC, br, eD, eE, eF, eG, aS, eH, eI, eJ, eK, eL, eM, eN, l, aT int32
	var eO, eP, aU, eQ, eR, am int32
	var gI int64
	_, _ = e1, e8
	eS = m.G0
	b = eS - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bs = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	gI = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	if l3 == 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto m
	}
	if aV == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 12058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 104795
	e6 = m.G13
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aq+104387, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	bF = m.G1
	Fn225(m, bF+12044, 748, bF+2828)
	a = m.M
	am = 0
f:
	m.G0 = b + 128
	return am
Q:
	bI = 0
	bJ = m.Env.PyList_New(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	if bJ != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	z = bI
	u = 752
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dn
	if z == dn {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dq {
		goto q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dr
	if dr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(S)+88))
	fV = m.G41
	if dt == ds {
		al = u
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	A = *(*int32)(unsafe.Add(a, uint32(fV)))
	if J == A {
		goto r
	}
	fW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if du&67108864 == 0 {
		goto aE
	}
	fX = Fn242(m, J, A)
	a = m.M
	bj = fX
R:
	if bj == 0 {
		al = u
		goto h
	}
r:
	dz = m.G1
	Fn225(m, dz+12044, u, dz+2828)
	a = m.M
	Fn226(m, S, b+124, b+116, b+120)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dA + 1
aF:
	f5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[2])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dC == 0 {
		goto aG
	}
	f7 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, d, dB)
	a = m.M
	c = f7
aH:
	K = 756
	if c != 0 {
		goto aI
	}
	dD = 0
	v = dD
	w = dD
	x = K
b:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	Fn206(m, w)
	a = m.M
	Fn206(m, v)
	a = m.M
	Fn467(m, aN, b+100, b+96, b+92)
	a = m.M
	Fn226(m, aN, b+112, b+108, b+104)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn227(m, aN, gC, gD, gE)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn264(m, aN, gF, gG, gH)
	a = m.M
	al = x
h:
	ek = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = as
	if aO == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ == 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		goto x
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew
	if ew != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	ex = m.G1
	Fn225(m, ex+12044, al, ex+2828)
	a = m.M
	l = 0
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eO {
		goto y
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eP
	if eP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		am = l
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eQ {
		am = l
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eR
	if eR != 0 {
		am = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	am = l
	goto f
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH + 1
aL:
	e9 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	as = B
	e = a2
	g = e9
	goto Q
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	a0 = e4
aM:
	B = *(*int32)(unsafe.Add(a, uint32(a0)))
	if B == 0 {
		goto aN
	}
	e5 = m.G5
	if B != e5 {
		goto aJ
	}
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bC != 0 {
		a0 = bC
		goto aM
	}
	a1 = 0
	as = a1
	e = a1
	g = a1
	goto Q
O:
	if l2 != 1 {
		goto aC
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bz {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bz + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	e2 = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < bA {
		goto aP
	}
	e3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(e3))) = bA + 1
aP:
	bB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	ap = bB
	goto z
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
P:
	aX = 0
	eU = m.G1
	eV = Fn351(m, l3, l1+l2<<2, b+64, aX, b+56, l2, aV, eU+12058, aX)
	a = m.M
	if eV < aX {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu != 0 {
		aY = bu
		goto aQ
	}
	eW = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bv {
		goto aR
	}
	eX = m.G12
	*(*int32)(unsafe.Add(a, uint32(eX))) = bv + 1
aR:
	bw = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	aY = bw
aQ:
	if l2 != 0 {
		ap = aY
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eY != 0 {
		ap = aY
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 12058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 104795
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, an+104387, b+32)
	a = m.M
	goto m
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	goto P
T:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = eN
	goto c
aD:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a3, fb)
	a = m.M
	if X == bK {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		q = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	q = X
U:
	ff = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[5])))
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if bQ == 0 {
		goto aU
	}
	fh = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	n = fh
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	Y = 754
	if n != 0 {
		goto aW
	}
	i = q
	j = Y
	k = 0
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dg {
		goto A
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dh
	if dh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
A:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if k == di {
		z = i
		u = j
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		z = i
		u = j
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		z = i
		u = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = i
	u = j
	goto g
V:
	df = 0
	i = df
	j = 754
	k = df
	goto d
aT:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aX
	}
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bN, fd)
	a = m.M
	if fe == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bO = Fn244(m, a3)
	a = m.M
	if bO == 0 {
		goto V
	}
	q = bO
	goto U
aU:
	fi = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	n = fi
	goto aV
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	fj = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[6])))
	fk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if bU == 0 {
		goto aY
	}
	fl = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, R, bT)
	a = m.M
	C = fl
aZ:
	if C != 0 {
		goto a0
	}
	bV = 0
	i = bV
	j = Y
	k = bV
	goto d
aY:
	fm = m.Env.PyObject_GetAttr(m, R, bT)
	a = m.M
	C = fm
	goto aZ
a0:
	fn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fo = m.G22
	if fn == fo {
		goto a1
	}
	T = 0
	Z = n
	b0 = b + 68
	b1 = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	fp = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[7])))
	if D == 0 {
		cc = C
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b2 + 1
a4:
	f = m.Env.PyObject_Vectorcall(m, Z, b0, b1, D)
	a = m.M
	if T == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto X
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	if f != 0 {
		goto a5
	}
	cc = cb
a3:
	i = cc
	j = Y
	k = 0
	goto d
a1:
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bW + 1
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bX + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	T = at
	Z = au
	b0 = b + 64
	b1 = 2
	goto a2
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fq = m.G37
	if cd == fq {
		goto a8
	}
	fr = m.G32
	if cd != fr {
		goto a9
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce <= 1073741823 {
		goto ba
	}
	az = f
	aA = 0
	aa = 0
C:
	h = 0
	r = az
	E = aA
bb:
	if aa != 0 {
		goto bc
	}
	fu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fv = m.G37
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fu != fv {
		goto bd
	}
	if cj <= E {
		goto i
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fw+E<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ck < 1073741824 {
		a8 = a6
		cm = ck
		goto ab
	}
	a9 = a6
ac:
	s = a9
	cC = E + 1
be:
	if h == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cF = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	fB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fA, ba, fB)
	a = m.M
	if ab == 0 {
		goto bf
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		t = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cG + 1
	t = ab
ad:
	fF = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[8])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cK == 0 {
		goto bg
	}
	fH = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, t, cJ)
	a = m.M
	o = fH
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	aD = 753
	if o != 0 {
		goto bi
	}
	cL = 0
	V = s
	aH = t
	I = cL
	aI = aD
	aJ = cL
E:
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if I == 0 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto F
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	i = aH
	j = aI
	k = aJ
	goto d
af:
	if 1073741823 < a5 {
		az = aw
		aA = ax
		aa = ay
		goto C
	}
	ci = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		az = aw
		aA = ax
		aa = ay
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = aw
	aA = ax
	aa = ay
	goto C
a9:
	av = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	a4 = 0
	if av == a4 {
		i = a4
		j = Y
		k = f
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fs)+112))
	if ch == 0 {
		i = a4
		j = Y
		k = f
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = ft
	aw = av
	ax = -1
	ay = ch
	goto af
ba:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	cg = 0
	a5 = cf
	aw = f
	ax = cg
	ay = cg
	goto af
j:
	da = 0
	V = s
	aH = da
	I = da
	aI = aF
	aJ = aG
	goto E
bj:
	aF = 753
	aG = 0
	goto j
bk:
	U = 0
	cB = 754
	if h == U {
		i = U
		j = cB
		k = U
		goto d
	}
	V = h
	aH = U
	I = U
	aI = cB
	aJ = U
	goto E
i:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ag
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	if h == cr {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	cu = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = as
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if g == 0 {
		l = aC
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		l = aC
		goto c
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA == 0 {
		eN = aC
		goto T
	}
	l = aC
	goto c
bc:
	cn = m.T0[aa].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cn != 0 {
		s = cn
		cC = E
		goto be
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto i
	}
	fx = m.G27
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn263(m, co, fy)
	a = m.M
	if fz == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm + 1
	a9 = a8
	goto ac
bd:
	if cj <= E {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r+E<<2+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cl {
		a9 = a7
		goto ac
	}
	a8 = a7
	cm = cl
	goto ab
ah:
	goto bj
bf:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bl
	}
	fC = m.G17
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cH, fD)
	a = m.M
	if fE == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cI = Fn244(m, ba)
	a = m.M
	if cI == 0 {
		goto ah
	}
	t = cI
	goto ad
bg:
	fI = m.Env.PyObject_GetAttr(m, t, cJ)
	a = m.M
	o = fI
	goto bh
bi:
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	fJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[6])))
	fK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cP == 0 {
		goto bm
	}
	fL = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, R, cO)
	a = m.M
	F = fL
bn:
	if F != 0 {
		goto bo
	}
	aF = aD
	aG = 0
	goto j
bm:
	fM = m.Env.PyObject_GetAttr(m, R, cO)
	a = m.M
	F = fM
	goto bn
bo:
	fN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fO = m.G22
	if fN == fO {
		goto bp
	}
	ac = o
	G = 0
	cU = -2147483646
	cV = b + 64 | 4
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	fP = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[7])))
	if H == 0 {
		c5 = F
		c6 = G
		goto br
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cW + 1
bs:
	bc = m.Env.PyObject_Vectorcall(m, ac, cV, cU, H)
	a = m.M
	if G == 0 {
		goto J
	}
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto J
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	if bc != 0 {
		goto bt
	}
	c5 = bd
	c6 = bd
br:
	V = s
	aH = c5
	I = c6
	aI = aD
	aJ = 0
	goto E
bp:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cQ + 1
bu:
	cR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto am
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ac = aE
	G = bb
	cU = 3
	cV = b + 64
	goto bq
bt:
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if be == 0 {
		aF = aD
		aG = bc
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		y = be
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	y = fQ
bw:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if fR <= bf {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bf + 1
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(fS+bf<<2))) = y
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = s
	r = fU
	E = cC
	goto bb
bx:
	fT = m.Env.PyList_Append(m, ad, y)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto an
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	if fT == 0 {
		goto by
	}
	aF = 752
	aG = 0
	goto j
bz:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ey = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eA {
		goto ap
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eB
	if eB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ap:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto K
	}
	br = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		eE = br
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto K
	}
	eE = eD
bA:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = as
	if aS == 0 {
		goto L
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto L
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		goto M
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		l = ak
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		l = ak
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eM
	if eM != 0 {
		l = ak
		goto c
	}
	eN = ak
	goto T
aE:
	fY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+84))
	if -1 < fZ {
		goto k
	}
	if -1 < du {
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if f0&1073741824 == 0 {
		goto k
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if f1&64 == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bg == 0 {
		goto bB
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if dv < 1 {
		al = u
		goto h
	}
	dw = dv
	bh = bg + 16
bC:
	f2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if f2 == A {
		goto r
	}
	dx = dw + -1
	if dx == 0 {
		al = u
		goto h
	}
	dw = dx
	bh = bh + 4
	goto bC
k:
	f4 = m.Env.PyErr_GivenExceptionMatches(m, J, A)
	a = m.M
	bj = f4
	goto R
bB:
	bi = J
bD:
	if bi == 0 {
		goto bE
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if dy != A {
		bi = dy
		goto bD
	}
	goto r
bE:
	f3 = m.G19
	bj = base.B2i32(A == f3)
	goto R
aG:
	f8 = m.Env.PyObject_GetAttr(m, d, dB)
	a = m.M
	c = f8
	goto aH
aI:
	dE = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[9])))
	ga = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bk, ga)
	a = m.M
	if ae == 0 {
		goto bF
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		L = ae
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF + 1
	L = ae
aq:
	dI = Fn466(m, c, L)
	a = m.M
	if dI < 0 {
		v = c
		w = L
		x = K
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto ar
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if dI == 0 {
		goto l
	}
	dL = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[10])))
	gf = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bl, gf)
	a = m.M
	if af == 0 {
		goto bG
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		N = af
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	N = af
as:
	dP = Fn466(m, c, N)
	a = m.M
	if dP < 0 {
		v = c
		w = N
		x = K
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	if dP == 0 {
		goto l
	}
	dS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[11])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bm, gk)
	a = m.M
	if ag == 0 {
		goto bH
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		O = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT + 1
	O = ag
au:
	dW = Fn466(m, c, O)
	a = m.M
	if dW < 0 {
		v = c
		w = O
		x = K
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dX {
		goto av
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dY
	if dY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if dW == 0 {
		goto l
	}
	dZ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[3])))
	bn = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[12])))
	gq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bn, gq)
	a = m.M
	if ah == 0 {
		goto bI
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d0 {
		P = ah
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0 + 1
	P = ah
aw:
	d3 = Fn466(m, c, P)
	a = m.M
	if d3 < 0 {
		v = c
		w = P
		x = K
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if d3 == 0 {
		goto l
	}
	d6 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[13])))
	gv = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bo, gv)
	a = m.M
	if ai == 0 {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d7 {
		Q = ai
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d7 + 1
	Q = ai
ay:
	ea = Fn466(m, c, Q)
	a = m.M
	if ea < 0 {
		v = c
		w = Q
		x = K
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
az:
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if ea != 0 {
		gz = m.Env.PyThreadState_Get(m)
		a = m.M
		gA = *(*int32)(unsafe.Add(a, uint32(b)+124))
		gB = *(*int32)(unsafe.Add(a, uint32(b)+120))
		Fn264(m, gz, gA, d, gB)
		a = m.M
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
		v = aj
		w = aj
		x = 757
		goto b
	}
N:
	eh = 0
	ak = m.Env.PyList_New(m, eh)
	a = m.M
	if ak != 0 {
		goto bz
	}
	v = 0
	w = eh
	x = 758
	goto b
l:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		goto N
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto N
a:
	v = c
	w = 0
	x = K
	goto b
bF:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto bK
	}
	gb = m.G17
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, dG, gc)
	a = m.M
	if gd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dH = Fn244(m, bk)
	a = m.M
	if dH == 0 {
		goto a
	}
	L = dH
	goto aq
bG:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bL
	}
	gg = m.G17
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, dN, gh)
	a = m.M
	if gi == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dO = Fn244(m, bl)
	a = m.M
	if dO == 0 {
		goto a
	}
	N = dO
	goto as
bH:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bM
	}
	gl = m.G17
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dU, gm)
	a = m.M
	if gn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dV = Fn244(m, bm)
	a = m.M
	if dV == 0 {
		goto a
	}
	O = dV
	goto au
bI:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bN
	}
	gr = m.G17
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, d1, gs)
	a = m.M
	if gt == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	d2 = Fn244(m, bn)
	a = m.M
	if d2 == 0 {
		goto a
	}
	P = d2
	goto aw
bJ:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto bO
	}
	gw = m.G17
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, d8, gx)
	a = m.M
	if gy == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	d9 = Fn244(m, bo)
	a = m.M
	if d9 != 0 {
		Q = d9
		goto ay
	}
	goto a
	goto a
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, eK, b, aO, aP, aQ, bn, aR, bo, aS, bp, aT, bq, aU, br, aV int32
	var eL, eM, bs, eN, bt, eO, bu, ag, bv, eP, bw, eQ, bx, ah, by, eR int32
	var bz, eS, bA, ai, eT, aW, eU, aX, aj, bB, bC, ak, bD, bE, bF, al int32
	var bG, aY, aZ, a0, a1, bH, a2, bI, eV, bJ, eW, bK, a3, eX, bL, eY int32
	var bM, a4, eZ, bN, e0, bO, U, e1, bP, bQ, e2, e3, e4, V, l, W int32
	var am, e5, bR, bS, bT, e6, a5, e7, X, bU, bV, e8, e9, fa, bW, a6 int32
	var q, fb, fc, an, ao, bX, bY, bZ, b0, Y, F, b1, b2, b3, d, b4 int32
	var b5, b6, b7, b8, a7, b9, ca, cb, fd, cc, fe, cd, ce, ff, fg, o int32
	var a8, cf, fh, cg, fi, ch, fj, fk, p, ci, cj, fl, a9, fm, ck, fn int32
	var fo, fp, fq, w, cl, cm, cn, ap, fr, fs, G, co, cp, cq, ba, cr int32
	var cs, ct, cu, cv, ft, bb, fu, Z, cw, cx, fv, fw, fx, cy, bc, r int32
	var fy, fz, aq, ar, cz, cA, cB, cC, H, aa, cD, cE, cF, fA, x, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, fB, y, cP, cQ, z, fC, cR, cS int32
	var fD, fE, cT, e, fF, cU, cV, A, cW, cX, cY, as, fG, cZ, B, fH int32
	var at, bd, c0, c1, c2, c3, I, ab, c4, c5, be, c, c6, c7, c8, c9 int32
	var da, db, dc, ac, fI, bf, C, fJ, dd, bg, de, bh, df, fK, au, f int32
	var g, dg, fL, fM, av, dh, di, dj, dk, aw, dl, dm, dn, do, dp, dq int32
	var dr, fN, ds, fO, dt, fP, du, J, K, L, N, fQ, dv, fR, fS, fT int32
	var dw, fU, fV, fW, fX, n, dx, dy, dz, dA, fY, fZ, f0, f1, f2, bi int32
	var dB, dC, f3, bj, dD, ax, dE, dF, dG, dH, ad, ay, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, az, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, f4, f5, d3, f6, f7, f8, f9, O, d4, d5, d6, d7, ga, gb int32
	var bk, bl, d8, d9, P, Q, h, i, j, k, aA, ea, eb, ae, R, S int32
	var s, aB, ec, ed, aC, ee, ef, eg, eh, ei, bm, t, u, v, ej, ek int32
	var D, E, el, em, aD, en, eo, aE, ep, eq, aF, er, es, aG, et, eu int32
	var aH, ev, ew, ex, aI, gc, gd, ge, aJ, ey, ez, aK, eA, eB, aL, eC int32
	var eD, aM, eE, eF, aN, eG, eH, eI, af int32
	var eJ, gf, gg, gh int64
	_, _, _ = e1, e4, ge
	T = 0
	eK = m.G0
	b = eK - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	aO = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	if l3 == T {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto M
	}
	switch l2 {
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
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 4352
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 21106
	e1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aA
	}
	bP = U + 4536
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	if l2 < 2 {
		goto aC
	}
	bQ = 5
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	e2 = m.G13
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, U+104387, b)
	a = m.M
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	eI = m.G1
	Fn702(m, eI+4300, 440, eI+1578)
	a = m.M
	af = 0
g:
	m.G0 = b + 144
	return af
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 4352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 21106
	gc = m.G13
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, aI+104387, b+32)
	a = m.M
	goto i
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aE:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a5, e7)
	a = m.M
	if X == bS {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	q = X
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G22
	if fb == fc {
		goto aI
	}
	Y = q
	F = 0
	b1 = b + 100
	b2 = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	b3 = 0
	d = Fn701(m, Y, b1, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if F == b3 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if d != 0 {
		goto aK
	}
	a7 = b6
U:
	h = 446
	i = 0
	j = l
	k = a7
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA == 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ea {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eb
	if eb != 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ae = h
	R = i
	S = j
	s = k
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto o
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		goto p
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ei = m.G1
	Fn702(m, ei+4300, ae, ei+1578)
	a = m.M
	bm = 0
	if R == bm {
		D = S
		E = bm
		goto r
	}
	t = R
	u = S
	v = bm
d:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		D = u
		E = v
		goto r
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		D = u
		E = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = u
	E = v
r:
	if D == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		af = E
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		af = E
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		af = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	af = E
	goto g
M:
	aX = 0
	switch l2 + -2 {
	case 0:
		aY = T
		aZ = aX
		a0 = aX
		goto V
	case 1:
		bE = aX
		bF = T
		goto W
	case 2:
		bC = T
		goto X
	case 3:
		goto aL
	default:
		goto az
	}
N:
	aV = 0
	eL = m.G1
	eM = Fn785(m, l3, l1+l2<<2, b+96, aV, b+64, l2, aP, eL+4352, aV)
	a = m.M
	if eM < aV {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bs != 0 {
		ag = bs
		goto aM
	}
	eN = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bt {
		goto aN
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ag = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv != 0 {
		ah = bv
		goto aO
	}
	eP = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bw {
		goto aP
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bw + 1
aP:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	ah = bx
aO:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		ai = by
		goto aQ
	}
	eR = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bz {
		goto aR
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bz + 1
aR:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ai = bA
aQ:
	if 1 < uint32(l2) {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eT == 0 {
		ex = l2
		goto S
	}
	aW = l2 + 1
	if aW == 2 {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if eU == 0 {
		ex = aW
		goto S
	}
	V = ai
	l = ag
	W = ah
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bo + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	if aZ != 0 {
		a3 = aZ
		goto aZ
	}
	eV = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bJ {
		goto a0
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bJ + 1
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	a3 = bK
aZ:
	if a0 != 0 {
		a4 = a0
		goto a1
	}
	eX = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bL {
		goto a2
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = bL + 1
a2:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	a4 = bM
a1:
	if aY != 0 {
		V = aY
		l = a3
		W = a4
		goto c
	}
	eZ = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bN {
		goto a3
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bN + 1
a3:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	V = bO
	l = a3
	W = a4
	goto c
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aY = bF
	aZ = al
	a0 = bE
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bD + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	bE = ak
	bF = bC
	goto W
aL:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	bC = aj
	goto X
aA:
	bP = U + 5039
	goto aB
aC:
	bQ = 2
	goto aD
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if fd&16 != 0 {
		goto a7
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	fe = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[19])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == cc {
		goto a8
	}
	ff = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, am, cd)
	a = m.M
	o = ff
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	a8 = 0
	cf = 449
	if o != 0 {
		goto ba
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
aF:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Z
	}
	e8 = m.G17
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bV, e9)
	a = m.M
	if fa != 0 {
		goto bb
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	a7 = bW
	goto U
Z:
	a6 = Fn709(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a6 != 0 {
		q = a6
		goto aH
	}
	a7 = 0
	goto U
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	Y = ao
	F = an
	b1 = b + 96
	b2 = 2
	goto aJ
b:
	h = P
	i = 0
	j = d
	k = Q
	goto a
a7:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[17])))
	bb = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[20])))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bb, fu)
	a = m.M
	if Z == cu {
		goto be
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	r = Z
bg:
	fy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fz = m.G22
	if fy == fz {
		goto bh
	}
	H = 0
	aa = r
	cD = b + 96 | 4
	cE = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cF = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	x = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
	if x == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
bj:
	cH = m.Env.PyObject_Vectorcall(m, aa, cD, cE, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	if H == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	if cH == cO {
		goto e
	}
	fB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[23])))
	z = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if z == 0 {
		goto bk
	}
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fC)+136))
	if cR != 0 {
		goto bl
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		e = z
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cS + 1
	e = z
ad:
	fF = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[24])))
	A = m.Env.X_PyType_Lookup(m, cU, cV)
	a = m.M
	if A == 0 {
		goto bm
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+136))
	if cX != 0 {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	cZ = cW
	B = A
bp:
	fH = m.G22
	if cZ == fH {
		goto bq
	}
	I = 0
	ab = B
	c4 = -2147483648
	c5 = b + 100
br:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	c = Fn701(m, ab, c5, c4, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	if I == be {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	if c == da {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bf = fI
bs:
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C == 0 {
		goto bt
	}
	fJ = m.G5
	if C != fJ {
		goto bu
	}
bt:
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if dd != 0 {
		bf = dd
		goto bs
	}
	bg = 0
	au = bg
	f = bg
	g = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, fM, b+96, int32(-2147483646), int32(0))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	if av == dj {
		goto bx
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = au
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	if aw == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[26])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if dt != 0 {
		goto by
	}
	fP = m.Env.PyObject_Call(m, e, ds, int32(0))
	a = m.M
	O = fP
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if O != 0 {
		goto bz
	}
	h = 450
	i = c
	j = d
	k = 0
	goto a
a8:
	fg = m.Env.PyObject_GetAttr(m, am, cd)
	a = m.M
	o = fg
	goto a9
ba:
	fh = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[27])))
	fi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if ch == 0 {
		goto bA
	}
	fj = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, cg)
	a = m.M
	p = fj
bB:
	if p != 0 {
		goto bC
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
bA:
	fk = m.Env.PyObject_GetAttr(m, o, cg)
	a = m.M
	p = fk
	goto bB
bC:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto aj
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	fl = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[28])))
	fm = m.G5
	if a9 == fm {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	fo = m.G25
	if ck == fo {
		goto ak
	}
	if fn&268435456 == 0 {
		goto ak
	}
bD:
	fp = m.Env.PyNumber_Remainder(m, a9, p)
	a = m.M
	w = fp
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	cl = 448
	if w == 0 {
		h = cl
		i = a8
		j = d
		k = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	fr = m.G13
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	G = Fn701(m, fs, b+100, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto am
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cq
	if G == cq {
		P = cl
		Q = ap
		goto b
	}
	ba = 0
	Fn735(m, G, ba, ba)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	ae = 448
	R = ba
	S = d
	s = ct
	goto h
ak:
	fq = m.Env.PyUnicode_Format(m, a9, p)
	a = m.M
	w = fq
	goto bE
e:
	P = 450
	Q = 0
	goto b
be:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto ao
	}
	fv = m.G17
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cx, fw)
	a = m.M
	if fx != 0 {
		goto bF
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	P = 450
	Q = cy
	goto b
ao:
	bc = Fn709(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	if bc == 0 {
		goto e
	}
	r = bc
	goto bg
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bh:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz + 1
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto ap
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	H = aq
	aa = ar
	cD = b + 96
	cE = 2
	goto bi
bl:
	cT = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, z, y, cP)
	a = m.M
	if cT == 0 {
		goto e
	}
	e = cT
	goto ad
bk:
	fD = m.G4
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetObject(m, fE, cQ)
	a = m.M
	goto e
z:
	bk = 0
	bl = 450
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		P = bl
		Q = bk
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		P = bl
		Q = bk
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = bl
	Q = bk
	goto b
bm:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto z
bn:
	as = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, A, y, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	if as == 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cZ = fG
	B = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c0 + 1
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto aq
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	I = bd
	ab = at
	c4 = 1
	c5 = b + 96
	goto br
bu:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = de + 1
bK:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	fK = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	au = C
	f = bh
	g = fK
	goto bv
by:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+8445)
	a = m.M
	if f5 != 0 {
		goto ar
	}
	d3 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, e, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		O = d3
		goto ah
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto ar
	}
	f7 = m.G1
	f8 = m.G18
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+40250)
	a = m.M
ar:
	O = 0
	goto ah
bx:
	du = m.G1
	Fn702(m, du+4300, 451, du+1578)
	a = m.M
	Fn810(m, ac, b+136, b+140, b+132)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if dv != 0 {
		goto bM
	}
	fR = m.Env.PyObject_Call(m, e, N, int32(0))
	a = m.M
	n = fR
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if n == 0 {
		goto D
	}
	fY = m.G12
	if n == fY {
		goto av
	}
	fZ = m.G11
	if n == fZ {
		goto av
	}
	f0 = m.G5
	if n != f0 {
		goto bN
	}
av:
	f1 = m.G12
	bi = base.B2i32(n == f1)
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aw:
	if bi < 0 {
		goto D
	}
	if bi != 0 {
		goto bP
	}
	f3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn725(m, f3, J, K, L)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
D:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = au
	if ax == 0 {
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ad = 0
	ay = 450
	if g == ad {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ay
	i = c
	j = d
	k = ad
	goto a
bP:
	if J == 0 {
		goto G
	}
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dL
	if dL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dM
	if K == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	if L == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = au
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dT
	if az == dT {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if f == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		t = c
		u = d
		v = d0
		goto d
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	t = c
	u = d
	v = d2
	goto d
bM:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+8445)
	a = m.M
	if fT != 0 {
		goto ax
	}
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		n = dw
		goto as
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto ax
	}
	fV = m.G1
	fW = m.G18
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+40250)
	a = m.M
ax:
	n = 0
	goto as
bN:
	f2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bi = f2
	goto bO
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		t = c
		u = d
		v = av
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		t = c
		u = d
		v = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = c
	u = d
	v = av
	goto d
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, e1, b, e2, bj, bk, bP, e3, e4, S, aI, e5, e6, e7, aJ, bQ int32
	var u, bR, bS, e8, bl, e9, at, bT, aK, fa, fb, fc, bU, bV, bW, fd int32
	var fe, ff, bX, bm, bY, A, fg, fh, aL, bn, bZ, b0, b1, b2, aj, au int32
	var b3, b4, b5, o, b6, b7, b8, b9, bo, bp, ak, ca, cb, e, al, bq int32
	var l, av, cc, fi, fj, cd, ce, aM, aN, fk, cf, aw, j, br, cg, aO int32
	var f, g, h, i, fl, fm, ch, am, fn, bs, ci, bt, cj, ck, bu, fo int32
	var bv, aP, bw, cl, fp, fq, fr, cm, cn, B, co, cp, cq, fs, cr, v int32
	var w, ft, bx, cs, fu, ax, by, ct, fv, bz, cu, cv, fw, an, cw, cx int32
	var fx, fy, fz, cy, cz, fA, fB, fC, ay, az, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, aQ, cN, cO, c, cP, cQ, cR, fD, bA int32
	var fE, aA, cS, cT, fF, fG, fH, cU, bB, aB, bC, cV, cW, cX, cY, fI int32
	var cZ, fJ, c0, fK, fL, T, fM, aR, c1, c2, c3, c4, bD, c5, fN, k int32
	var c6, c7, c8, c9, fO, bE, fP, aC, da, db, fQ, fR, fS, dc, x, fT int32
	var fU, aS, bF, dd, de, df, dg, dh, aD, di, dj, bG, d, aT, dk, dl int32
	var dm, dn, do, dp, dq, dr, bH, fV, ds, dt, du, dv, dw, dx, dy, fW int32
	var fX, fY, fZ, p, dz, dA, dB, f0, f1, f2, dC, f3, f4, U, dD, dE int32
	var f5, dF, dG, f6, f7, dH, f8, bI, f9, aE, dI, dJ, ga, gb, gc, dK int32
	var V, dL, dM, dN, W, q, C, gd, ge, n, gf, dO, gg, gh, gi, dP int32
	var gj, gk, dQ, gl, dR, dS, dT, X, dU, dV, gm, gn, bJ, bK, dW, dX int32
	var gp, aU, aV, aF, bL, bM, dY, aW, dZ, gq, gr, ao, d0, d1, d2, d3 int32
	var aX, y, z, gs, r, d4, d5, ap, d6, d7, d8, d9, gt, gu, s, ea int32
	var eb, ec, gv, gw, gx, gy, ed, ee, ef, eg, gz, eh, ei, gA, aY, aq int32
	var aZ, ej, ek, aG, el, em, en, eo, ep, eq, Y, Z, aa, er, es, et int32
	var eu, a0, a1, ev, ew, ex, ey, ez, D, E, F, G, H, I, J, ab int32
	var a2, a3, a4, a5, a6, a7, ar, eA, eB, eC, eD, t, ac, K, L, N int32
	var O, P, Q, R, a8, eE, eF, eG, eH, a9, eI, eJ, eK, bN, ba, bb int32
	var bc, bd, be, bf, bg, bh, eL, eM, ad, as, ae, af, ag, ah, ai, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bi, eZ, e0, aH int32
	var gB int64
	_, _, _ = e7, fc, gi
	bO = 0
	e1 = m.G0
	b = e1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	e2 = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(e2)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gB
	if l3 == bO {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 59063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK + 104795
	fa = m.G13
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, aK+104387, b+16)
	a = m.M
e:
	bY = m.G1
	Fn3004(m, bY+59018, 351, bY+2604)
	a = m.M
	aH = 0
f:
	m.G0 = b + 112
	return aH
g:
	if ai == 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eN {
		goto l
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eO
	if eO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	if ah == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if ag == 0 {
		goto n
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if af == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eT {
		goto o
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eU
	if eU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eV {
		goto p
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eW
	if eW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aH = ad
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eZ {
		aH = ad
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0
	if e0 != 0 {
		aH = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aH = ad
	goto f
O:
	eL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eL {
		ad = ba
		as = bb
		ae = bc
		af = bd
		ag = be
		ah = bf
		ai = bg
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eM
	if eM != 0 {
		ad = ba
		as = bb
		ae = bc
		af = bd
		ag = be
		ah = bf
		ai = bg
		goto g
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ad = ba
	as = bb
	ae = bc
	af = bd
	ag = be
	ah = bf
	ai = bg
	goto g
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		goto s
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eI {
		goto s
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eJ
	if eJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	eK = m.G1
	Fn3004(m, eK+59018, ac, eK+2604)
	a = m.M
	bN = 0
	if R == bN {
		ad = bN
		as = K
		ae = L
		af = N
		ag = O
		ah = P
		ai = Q
		goto g
	}
	ba = bN
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = Q
	bh = R
	goto O
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aK
	}
	al = 0
	t = bo
	ac = 372
	K = o
	L = al
	N = al
	O = al
	P = al
	Q = al
	R = al
	goto b
t:
	ak = 0
	t = bp
	ac = 370
	K = u
	L = ak
	N = ak
	O = ak
	P = ak
	Q = ak
	R = ak
	goto b
Q:
	fg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fh = m.G22
	if fg == fh {
		goto aL
	}
	aj = 0
	au = A
	b3 = b + 84
	b4 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	b5 = 0
	o = Fn2997(m, au, b3, b4, b5)
	a = m.M
	if aj == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	if o != 0 {
		goto aJ
	}
	bp = bo
	goto t
aN:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto S
	}
	fd = m.G17
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bW, fe)
	a = m.M
	if ff != 0 {
		goto aO
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bp = bX
	goto t
aP:
	if S == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bR + 1
aQ:
	bS = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[30])))
	bl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, e8, bl, e9)
	a = m.M
	if at == 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	A = at
	goto Q
L:
	if l2 != 1 {
		goto aI
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	u = aJ
	goto v
M:
	e3 = m.G1
	e4 = Fn3099(m, l3, l1+l2<<2, b+80, b+76, l2, bj, e3+59063)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e4 < 0 {
		goto aP
	}
	if l2 != 0 {
		u = S
		goto v
	}
	if S != 0 {
		u = S
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 59063
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 104795
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aI+104387, b+48)
	a = m.M
	goto e
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto M
S:
	bm = Fn3007(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		A = bm
		goto Q
	}
	bp = 0
	goto t
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aL:
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	aj = bn
	au = aL
	b3 = b + 80
	b4 = 2
	goto aM
aK:
	bq = 0
	l = m.Env.PyList_New(m, bq)
	a = m.M
	if l == 0 {
		av = 0
		t = bq
		ac = 373
		K = o
		L = av
		N = av
		O = av
		P = av
		Q = av
		R = e
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fi = m.G37
	if cc == fi {
		goto aW
	}
	fj = m.G32
	if cc != fj {
		goto aX
	}
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cd + 1
aY:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	j = o
	br = ce
aZ:
	cg = b + 84
	aO = 0
	f = aO
	g = aO
	h = aO
	i = aO
a:
	if br != 0 {
		goto a0
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fm = m.G37
	ch = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fl != fm {
		goto a1
	}
	if ch <= am {
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(fn+am<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ci < 1073741824 {
		ck = ci
		bu = bs
		goto U
	}
	bv = am
	aP = bs
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv + 1
	c = aP
a2:
	if i == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cR = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[30])))
	bA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[32])))
	fE = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bA, fE)
	a = m.M
	if aA == 0 {
		goto a3
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = aA
a5:
	bC = 0
	cV = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if cV != -1 {
		goto a6
	}
	D = bC
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
c:
	ab = D
	a2 = 0
	a3 = E
	a4 = F
	a5 = G
	a6 = H
	a7 = I
	ar = J
x:
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
W:
	if ab == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	t = a2
	ac = a3
	K = o
	L = a4
	N = a5
	O = a6
	P = a7
	Q = l
	R = e
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	aM = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aM == 0 {
		aN = 0
		t = bq
		ac = 375
		K = o
		L = aN
		N = aN
		O = aN
		P = aN
		Q = l
		R = e
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	if cf != 0 {
		j = aM
		br = cf
		goto aZ
	}
	aw = 0
	D = aw
	E = 375
	F = aw
	G = aw
	H = aw
	I = aw
	J = aM
	goto c
X:
	D = bC
	E = 378
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
Y:
	D = ey
	E = ez
	F = f
	G = k
	H = h
	I = c
	J = j
	goto c
Z:
	ey = bC
	ez = 380
	goto Y
aa:
	D = ev
	E = ew
	F = d
	G = k
	H = ex
	I = c
	J = j
	goto c
i:
	ev = a0
	ew = a1
	ex = h
	goto aa
ab:
	a0 = 0
	a1 = 383
	goto i
ac:
	ab = er
	a2 = es
	a3 = et
	a4 = d
	a5 = k
	a6 = eu
	a7 = c
	ar = j
	goto x
d:
	er = Y
	es = Z
	et = aa
	eu = h
	goto ac
a7:
	ab = q
	a2 = ao
	a3 = W
	a4 = d
	a5 = k
	a6 = h
	a7 = c
	ar = j
	goto x
h:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto a8
	}
	t = 0
	ac = 392
	K = o
	L = f
	N = g
	O = h
	P = i
	Q = l
	R = e
	goto b
a0:
	bw = m.T0[br].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if bw != 0 {
		c = bw
		goto a2
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto h
	}
	fp = m.G27
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = Fn2999(m, cl, fq)
	a = m.M
	if fr != 0 {
		goto a9
	}
	D = 0
	E = 375
	F = f
	G = g
	H = h
	I = i
	J = j
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bv = fo
	aP = bu
	goto V
a1:
	if ch <= am {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+16+am<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		bv = am
		aP = bt
		goto V
	}
	ck = cj
	bu = bt
	goto U
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a8:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = m.Env.PyDict_Size(m, e)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
ba:
	fs = m.Env.PyDict_Size(m, e)
	a = m.M
	if cp != fs {
		cy = 0
		cz = co
		goto bb
	}
	cr = 0
	v = cr
	w = cr
bc:
	ft = m.Env.PyDict_Next(m, e, b+100, b+80, b+108)
	a = m.M
	if ft == 0 {
		goto bd
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cs = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cs {
		ax = bx
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cs + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ax = fu
be:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		bz = by
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = fv
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if v == 0 {
		an = bz
		goto bg
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = fw
bg:
	if w == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fx = m.G5
	if an == fx {
		goto bh
	}
	fy = m.Env.PyDict_SetItem(m, B, ax, an)
	a = m.M
	if fy != 0 {
		ay = ax
		az = an
		goto bi
	}
bh:
	fz = m.Env.PyDict_Size(m, e)
	a = m.M
	if cp == fz {
		v = ax
		w = an
		goto bc
	}
	cy = ax
	cz = an
bb:
	fA = m.G1
	fB = m.G6
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+38454)
	a = m.M
	ay = cy
	az = cz
bi:
	if ay == 0 {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	cC = 0
	if az == cC {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	ab = cC
	a2 = e
	a3 = 392
	a4 = f
	a5 = g
	a6 = h
	a7 = i
	ar = B
	goto x
bd:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if v == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto C
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	aQ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aQ == 0 {
		t = 0
		ac = 393
		K = o
		L = f
		N = g
		O = h
		P = i
		Q = l
		R = B
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cN + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = B
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = l
	ba = aQ
	bb = o
	bc = f
	bd = g
	be = h
	bf = i
	bg = l
	bh = B
	goto O
a3:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ah
	}
	fF = m.G17
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cT, fG)
	a = m.M
	if fH != 0 {
		goto bl
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	D = cU
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
ah:
	bB = Fn3007(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	if bB != 0 {
		aB = bB
		goto a5
	}
	D = 0
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	if cV == cY {
		goto bm
	}
	fI = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[33])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c0 == 0 {
		goto bn
	}
	fK = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	T = fK
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T == 0 {
		goto X
	}
	fM = m.G1
	aR = Fn3008(m, fM+814364, e, T)
	a = m.M
	if aR == 0 {
		goto X
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c3 {
		i = c
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c4
	if c4 != 0 {
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	i = c
	goto a
bm:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c5 {
		k = bD
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c5 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = fN
bp:
	if g == 0 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[30])))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[34])))
	fP = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, fO, bE, fP)
	a = m.M
	if aC == c8 {
		goto bq
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		x = aC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = da + 1
	x = aC
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fU = m.G22
	if fT == fU {
		goto br
	}
	dh = 0
	aD = x
	di = -2147483648
	dj = cg
bs:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	d = Fn2997(m, aD, dj, di, bG)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == bG {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	do = 380
	if d != 0 {
		goto bt
	}
	ey = 0
	ez = do
	goto Y
bn:
	fL = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	T = fL
	goto bo
bq:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bu
	}
	fQ = m.G17
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, db, fR)
	a = m.M
	if fS == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dc = Fn3007(m, bE)
	a = m.M
	if dc == 0 {
		goto Z
	}
	x = dc
	goto ak
br:
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dd + 1
bv:
	de = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = de + 1
bw:
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	dh = aS
	aD = bF
	di = 1
	dj = b + 80
	goto bs
bt:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	if f == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bH = 0
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.Env.PySequence_Contains(m, d, fV)
	a = m.M
	if !(bH <= ds) {
		Y = d
		Z = bH
		aa = do
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if ds != 1 {
		goto by
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto ao
	}
	fW = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	p = fW
ap:
	dz = 0
	if p != 0 {
		goto bz
	}
	a0 = dz
	a1 = 381
	goto i
by:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+84))
	if -1 < f7 {
		goto aq
	}
	dH = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[30])))
	bI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[32])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bI, f9)
	a = m.M
	if aE == 0 {
		goto bA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		V = aE
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI + 1
	V = aE
ar:
	dL = m.Env.PyObject_IsSubclass(m, c, V)
	a = m.M
	if dL != -1 {
		goto bB
	}
	Y = V
	Z = bH
	aa = 383
	goto d
ao:
	if dw == 0 {
		goto bC
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if fX != 0 {
		fY = Fn3011(m, d, k)
		a = m.M
		p = fY
		goto ap
	}
bC:
	fZ = Fn3012(m, d, k)
	a = m.M
	p = fZ
	goto ap
bz:
	if h == 0 {
		goto H
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+87)))
	if f1&16 == 0 {
		goto as
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dC == 0 {
		goto as
	}
	f3 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	U = f3
bD:
	dD = 382
	if U != 0 {
		goto bE
	}
	ev = dz
	ew = dD
	ex = p
	goto aa
as:
	f4 = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	U = f4
	goto bD
bE:
	dE = 0
	f5 = m.Env.PyDict_SetItem(m, e, p, U)
	a = m.M
	if !(dE <= f5) {
		er = U
		es = dE
		et = dD
		eu = p
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		f = d
		g = k
		h = p
		i = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		f = d
		g = k
		h = p
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = d
	g = k
	h = p
	i = c
	goto a
j:
	goto a7
at:
	f = d
	g = k
	i = c
	goto a
au:
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	y = aX
	z = aX
aw:
	gs = Fn3115(m, ao, d0, b+96, b+92, b+104, d1)
	a = m.M
	switch gs + 1 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d8 + 1
bH:
	d9 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ea {
		goto ax
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eb
	if eb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	if s == ec {
		aq = r
		aZ = ap
		goto K
	}
	gv = m.G12
	if s == gv {
		goto ay
	}
	gw = m.G11
	if s == gw {
		goto ay
	}
	gx = m.G5
	if s != gx {
		goto bI
	}
ay:
	gy = m.G12
	ee = base.B2i32(s == gy)
bJ:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ee != 0 {
		y = r
		z = ap
		goto aw
	}
	gz = m.Env.PyDict_SetItem(m, q, r, ap)
	a = m.M
	if gz == 0 {
		y = r
		z = ap
		goto aw
	}
	aq = r
	aZ = ap
K:
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	aG = aZ
bK:
	if aG == 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = em
	if em != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto j
aB:
	ao = X
	d0 = 0
	d1 = 0
	goto au
aq:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dY <= aW {
		goto aC
	}
	if aW <= dY>>1 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW + 1
	gq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(gq+aW<<2))) = c
	goto at
bA:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bM
	}
	ga = m.G17
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dJ, gb)
	a = m.M
	if gc == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dK = Fn3007(m, bI)
	a = m.M
	if dK == 0 {
		goto ab
	}
	V = dK
	goto ar
bB:
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto aD
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	if dL == 0 {
		goto aq
	}
	W = 386
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		a0 = 0
		a1 = W
		goto i
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[37])))
	n = Fn2997(m, ge, cg, -2147483647, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == C {
		Y = q
		Z = C
		aa = W
		goto d
	}
	gf = m.G5
	if n == gf {
		dO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 14935
		gg = m.G4
		gh = *(*int32)(unsafe.Add(a, uint32(gg)))
		gi = m.Env.PyErr_Format(m, gh, dO+104551, b)
		a = m.M
		Y = q
		Z = C
		aa = W
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gj = m.G10
	gk = m.G1
	if dP == gj {
		goto bN
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[38])))
	gl = m.G38
	if dP != gl {
		goto bO
	}
bN:
	dR = m.Env.PyDict_Size(m, n)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if dS <= 1073741823 {
		goto bP
	}
	aF = n
	bL = dR
	bM = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if aF == 0 {
		Y = q
		Z = C
		aa = W
		goto d
	}
	ao = aF
	d0 = bL
	d1 = bM
	goto au
bO:
	if dQ == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	X = m.Env.PyObject_VectorcallMethod(m, dQ, b+80, int32(-2147483647), int32(0))
	a = m.M
	if X != 0 {
		goto bR
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	Y = q
	Z = dU
	aa = W
	goto d
bP:
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS + dT
	aF = n
	bL = dR
	bM = dT
	goto aE
k:
	aF = aU
	bL = aV
	bM = 0
	goto aE
bQ:
	gp = m.Env.PyObject_GetIter(m, n)
	a = m.M
	aU = gp
	aV = 0
	goto k
bR:
	dV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gm = m.G32
	if dV == gm {
		goto aB
	}
	gn = m.G37
	if dV == gn {
		goto aB
	}
	bJ = m.Env.PyObject_GetIter(m, X)
	a = m.M
	bK = 0
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		aU = bJ
		aV = bK
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		aU = bJ
		aV = bK
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aU = bJ
	aV = bK
	goto k
aC:
	gr = m.Env.PyList_Append(m, l, c)
	a = m.M
	if gr != -1 {
		f = d
		g = k
		i = c
		goto a
	}
	a0 = 0
	a1 = 388
	goto i
bS:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ep {
		f = d
		g = k
		i = c
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eq
	if eq != 0 {
		f = d
		g = k
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto at
bF:
	if y == 0 {
		aG = z
		goto bK
	}
	aq = y
	aZ = z
	goto K
bG:
	eh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	Fn2984(m, y)
	a = m.M
	Fn2984(m, z)
	a = m.M
	gA = m.G1
	aY = Fn3008(m, gA+814364, e, q)
	a = m.M
	if aY != 0 {
		goto bS
	}
	Y = q
	Z = 0
	aa = W
	goto d
bI:
	ed = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ed < 0 {
		aq = r
		aZ = ap
		goto K
	}
	ee = ed
	goto bJ
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, eg, b, eh, aW, aX, bp, aY, ei, ej, L, au, ek, el, em, av int32
	var bq, h, aw, en, br, eo, bs, ep, ax, eq, er, es, bt, bu, et, c int32
	var bv, ay, eu, bw, ev, ew, ex, aZ, ey, ez, bx, by, eA, a0, v, bz int32
	var eB, bA, bB, bC, bD, eC, eD, a1, a2, bE, bF, eE, w, N, O, s int32
	var a3, bG, bH, a4, x, l, j, bI, d, g, eF, eG, aa, bJ, bK, bL int32
	var P, bM, bN, eH, bO, eI, bP, eJ, eK, k, bQ, bR, bS, az, bT, bU int32
	var eL, bV, bW, eM, a5, eN, ab, bX, bY, eO, eP, eQ, a6, bZ, b0, b1 int32
	var eR, b2, eS, b3, eT, eU, y, a7, a8, eV, b4, eW, eX, eY, a9, eZ int32
	var e0, n, b5, b6, ba, b7, b8, o, b9, t, u, p, aA, e1, e2, e3 int32
	var z, ca, cb, cc, e, cd, ce, e4, cf, e5, cg, e6, e7, f, ch, ci int32
	var cj, aB, ck, cl, e8, cm, cn, e9, bb, fa, ac, co, cp, fb, fc, fd int32
	var bc, cq, cr, cs, ct, cu, A, fe, cv, ff, cw, fg, fh, Q, bd, fi int32
	var fj, aC, aD, cx, cy, cz, cA, ad, cB, R, cC, cD, S, cE, cF, cG int32
	var cH, cI, cJ, ae, fk, fl, cK, cL, cM, cN, cO, fm, be, fn, af, cP int32
	var cQ, fo, fp, fq, cR, q, fr, cS, fs, cT, ft, fu, aE, cU, fv, fw int32
	var aF, bf, cV, cW, cX, cY, ag, cZ, c0, c1, c2, fx, aG, c3, c4, bg int32
	var c5, c6, c7, c8, bh, r, c9, da, db, fy, fz, ah, dc, dd, de, df int32
	var dg, fA, dh, di, aH, aI, ai, aj, ak, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, B, fB, fC, aJ, aK, ds, dt, du, dv, dw, al, T, dx, dy int32
	var i, dz, dA, dB, dC, dD, dE, dF, dG, fD, fE, am, dH, dI, dJ, dK int32
	var dL, dM, fF, dN, fG, dO, dP, dQ, dR, bi, bj, bk, bl, bm, C, D int32
	var E, F, G, H, I, J, dS, dT, bn, aL, aM, aN, aO, aP, aQ, aR int32
	var an, ao, ap, aq, ar, as, K, aS, dU, dV, aT, dW, dX, aU, dY, dZ int32
	var d0, d1, d2, U, V, W, X, Y, Z, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, aV, ed, ee, ef, at int32
	var fH int64
	_, _, _, _ = em, es, ex, eY
	bo = 0
	eg = m.G0
	b = eg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	eh = m.G1
	fH = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fH
	if l3 == bo {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto a
	}
	if aW == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 12105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 104795
	eq = m.G13
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ax+104387, b+32)
	a = m.M
a:
	ef = m.G1
	Fn3304(m, ef+12066, 685, ef+2006)
	a = m.M
	at = 0
d:
	m.G0 = b + 128
	return at
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bv = 687
	ay = 0
	if c == ay {
		bn = ay
		goto H
	}
	eu = m.G5
	if c != eu {
		goto aq
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 14935
	ev = m.G4
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, bw+104551, b)
	a = m.M
	bn = ay
H:
	aL = 0
	aM = bn
	aN = aL
	aO = aL
	aP = bv
	aQ = aL
	aR = aL
h:
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	K = 0
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
k:
	if K == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	d2 = m.G1
	Fn3304(m, d2+12066, aq, d2+2006)
	a = m.M
	U = an
	V = ao
	W = 0
	X = ap
	Y = ar
	Z = as
I:
	if U == 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if Y == 0 {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if Z == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		at = W
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		at = W
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		at = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	at = W
	goto d
ar:
	et = m.Env.PyObject_GetAttr(m, h, br)
	a = m.M
	c = et
	goto G
as:
	if L == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
r:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	en = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[40])))
	eo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bs == aw {
		goto ar
	}
	ep = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, h, br)
	a = m.M
	c = ep
	goto G
E:
	if l2 != 1 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	h = av
	goto r
F:
	aY = 0
	ei = m.G1
	ej = Fn3405(m, l3, l1+l2<<2, b+88, aY, b+84, l2, aW, ei+12105, aY)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ej < aY {
		goto as
	}
	if l2 != 0 {
		h = L
		goto r
	}
	if L != 0 {
		h = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au + 12105
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au + 104795
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, au+104387, b+64)
	a = m.M
	goto a
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto F
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = m.G10
	ez = m.G1
	if aZ == ey {
		goto av
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[41])))
	by = m.G38
	eA = base.B2i32(aZ == by)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	if aZ == by {
		goto J
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	if bx == a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bx, b+88, int32(-2147483647), int32(0))
	a = m.M
	if v != 0 {
		goto ax
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	bn = bz
	goto H
s:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a4 = b + 92
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	l = x
	j = x
	bI = a3
	d = x
	g = x
ay:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eG = Fn3422(m, s, eF, b+124, b+108, b+112, bI)
	a = m.M
	switch eG + 1 {
	case 0:
		C = l
		D = 0
		E = j
		F = s
		G = 687
		H = d
		I = g
		J = x
		goto c
	case 1:
		goto az
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	eH = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[42])))
	eI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bP == 0 {
		goto aA
	}
	eJ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, P, bO)
	a = m.M
	k = eJ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	if k != 0 {
		goto aC
	}
	dQ = j
	dR = 688
aD:
	bi = 0
	bj = dQ
	bk = dR
	bl = g
	bm = x
L:
	C = aa
	D = bi
	E = bj
	F = s
	G = bk
	H = P
	I = bl
	J = bm
c:
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		an = C
		ao = D
		ap = E
		aq = G
		ar = H
		as = I
		K = J
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		an = C
		ao = D
		ap = E
		aq = G
		ar = H
		as = I
		K = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = C
	ao = D
	ap = E
	aq = G
	ar = H
	as = I
	K = J
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	O = 0
	if w == O {
		an = ay
		ao = O
		ap = O
		aq = bv
		ar = O
		as = O
		K = O
		goto e
	}
	s = w
	a3 = N
	goto s
aw:
	eE = m.Env.PyObject_GetIter(m, c)
	a = m.M
	w = eE
	N = a0
	goto b
ax:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eC = m.G32
	if bD != eC {
		goto aE
	}
	s = v
	a3 = bC
	goto s
J:
	eB = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		w = c
		N = 1
		goto b
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + bB
	w = c
	N = bB
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	goto J
aE:
	eD = m.G37
	if bD == eD {
		s = v
		a3 = bC
		goto s
	}
	a1 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	a2 = 0
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		w = a1
		N = a2
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		w = a1
		N = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = a1
	N = a2
	goto b
M:
	bi = dO
	bj = k
	bk = dP
	bl = i
	bm = 0
	goto L
aF:
	dO = dM
	dP = 691
	goto M
N:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = aa
	j = k
	bI = fG
	d = P
	g = dN
	goto ay
O:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fC = m.G22
	if fB == fC {
		goto aG
	}
	dw = -2147483647
	al = B
	T = 0
	dx = a4
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	dy = 0
	i = Fn3295(m, al, dx, dw, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	if T == dy {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	if i != 0 {
		goto aI
	}
	bi = dD
	bj = k
	bk = 689
	bl = g
	bm = 0
	goto L
Q:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = dr
	C = dj
	D = dk
	E = dl
	F = dm
	G = do
	H = dp
	I = dq
	J = dr
	goto c
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	eR = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[43])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b3 == b1 {
		goto aJ
	}
	eT = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, h, b2)
	a = m.M
	y = eT
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a7 = 693
	a8 = 0
	if y == a8 {
		aM = l
		aN = a8
		aO = j
		aP = a7
		aQ = d
		aR = g
		goto h
	}
	eV = m.G5
	if y != eV {
		goto aL
	}
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 14935
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, b4+104551, b+16)
	a = m.M
	aM = l
	aN = a8
	aO = j
	aP = a7
	aQ = d
	aR = g
	goto h
aA:
	eK = m.Env.PyObject_GetAttr(m, P, bO)
	a = m.M
	k = eK
	goto aB
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ + 1
aM:
	if j == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eL = m.G5
	if az == eL {
		dN = g
		goto N
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bW = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[44])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[45])))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a5, eN)
	a = m.M
	if ab == bV {
		goto aN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	B = ab
	goto O
aN:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto T
	}
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bY, eP)
	a = m.M
	if eQ != 0 {
		goto aP
	}
	dj = aa
	dk = 0
	dl = k
	dm = s
	dn = b + 104
	do = 689
	dp = P
	dq = g
	goto Q
T:
	a6 = Fn3307(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 != 0 {
		B = a6
		goto O
	}
	dQ = k
	dR = 689
	goto aD
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aJ:
	eU = m.Env.PyObject_GetAttr(m, h, b2)
	a = m.M
	y = eU
	goto aK
aL:
	a9 = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[41])))
	n = Fn3421(m, y, a9, e0, b+124, b+116)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == a9 {
		aM = l
		aN = a9
		aO = j
		aP = a7
		aQ = d
		aR = g
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	b7 = j
	b8 = ba
	o = g
	b9 = l
aQ:
	t = b9
	u = b8
	p = b7
V:
	aA = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e3 = Fn3422(m, n, e1, b+120, b+104, b+112, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		C = t
		D = u
		E = p
		F = n
		G = 693
		H = d
		I = o
		J = aA
		goto c
	case 1:
		goto aR
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == cc {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	e4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[42])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cg == 0 {
		goto aS
	}
	e6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	f = e6
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	if f != 0 {
		goto aU
	}
	ai = p
	aj = 695
	ak = aA
f:
	C = z
	D = e
	E = ai
	F = n
	G = aj
	H = d
	I = o
	J = ak
	goto c
g:
	ai = f
	aj = aH
	ak = aI
	goto f
W:
	ai = f
	aj = 703
	ak = ae
	goto f
aV:
	C = z
	D = e
	E = f
	F = n
	G = dh
	H = d
	I = r
	J = di
	goto c
aW:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44])))
	be = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[45])))
	fn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fm, be, fn)
	a = m.M
	if af == cN {
		goto aX
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		q = af
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cP + 1
	q = af
X:
	fr = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[46])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cT == 0 {
		goto aY
	}
	ft = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, e, cS)
	a = m.M
	aE = ft
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	cU = 703
	if aE != 0 {
		goto a0
	}
	ai = f
	aj = cU
	ak = q
	goto f
Y:
	fe = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[46])))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cw == 0 {
		goto a1
	}
	fg = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, e, cv)
	a = m.M
	Q = fg
a2:
	bd = 701
	if Q == 0 {
		aH = bd
		aI = aA
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fj = m.G22
	if fi == fj {
		goto a3
	}
	ad = A
	cB = -2147483647
	R = 0
	cC = a4
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	cD = 0
	S = Fn3295(m, ad, cC, cB, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if R == cD {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if S == ae {
		aH = bd
		aI = ae
		goto g
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[47])))
	cK = m.Env.PyObject_HasAttrWithError(m, S, fl)
	a = m.M
	if cK == -1 {
		aH = bd
		aI = ae
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if cK != 0 {
		t = z
		u = e
		p = f
		goto V
	}
	goto aW
aR:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		U = t
		V = u
		W = cs
		X = p
		Y = d
		Z = o
		goto I
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	U = t
	V = u
	W = cu
	X = p
	Y = d
	Z = o
	goto I
aS:
	e7 = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	f = e7
	goto aT
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
a5:
	if p == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e8 = m.G5
	if aB == e8 {
		t = z
		u = e
		p = f
		goto V
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[44])))
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[48])))
	fa = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bb, fa)
	a = m.M
	if ac == cm {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = co + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	A = ac
	goto Y
a6:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ae
	}
	fb = m.G17
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cp, fc)
	a = m.M
	if fd != 0 {
		goto a8
	}
	dj = z
	dk = e
	dl = f
	dm = n
	dn = b + 108
	do = 701
	dp = d
	dq = o
	goto Q
ae:
	bc = Fn3307(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		A = bc
		goto Y
	}
	ai = f
	aj = 701
	ak = aA
	goto f
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a1:
	fh = m.Env.PyObject_GetAttr(m, e, cv)
	a = m.M
	Q = fh
	goto a2
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cx {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cx + 1
a9:
	cy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cy + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	ad = aD
	cB = 2
	R = aC
	cC = b + 88
	goto a4
aX:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bb
	}
	fo = m.G17
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cQ, fp)
	a = m.M
	if fq == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cR = Fn3307(m, be)
	a = m.M
	if cR == 0 {
		goto W
	}
	q = cR
	goto X
aY:
	fu = m.Env.PyObject_GetAttr(m, e, cS)
	a = m.M
	aE = fu
	goto aZ
a0:
	fv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fw = m.G22
	if fv == fw {
		goto bc
	}
	ag = q
	cZ = 0
	c0 = -2147483646
	c1 = a4
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	c2 = 0
	fx = Fn3295(m, ag, c1, c0, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fx
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	bh = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == bh {
		aH = cU
		aI = bh
		goto g
	}
	if o == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = db + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	ah = m.Env.PyObject_VectorcallMethod(m, fz, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if ah != 0 {
		goto bf
	}
	dh = 704
	di = bh
bg:
	goto aV
bc:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cW {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cW + 1
bi:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	ag = bf
	cZ = aF
	c0 = 3
	c1 = b + 88
	goto bd
bf:
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	fA = m.Env.PyObject_SetAttr(m, h, z, r)
	a = m.M
	if fA != -1 {
		b7 = f
		b8 = e
		o = r
		b9 = z
		goto aQ
	}
	dh = 705
	di = dg
	goto bg
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ds {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ds + 1
bj:
	dt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dt {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	dw = 2
	al = aK
	T = aJ
	dx = b + 88
	goto aH
aI:
	if g == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fE, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto am
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if am == 0 {
		dO = dJ
		dP = 690
		goto M
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		goto an
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dM
	fF = m.Env.PyObject_SetAttr(m, h, aa, i)
	a = m.M
	if fF == -1 {
		goto aF
	}
	dN = i
	goto N
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, b, bL, e2, aA, bM, aV, bN, aW, bO, e3, e4, aX, bP, aY, bQ int32
	var aB, e5, e6, e7, e8, e9, bR, aZ, a0, bS, fa, bT, bU, a1, S, T int32
	var fb, fc, fd, fe, bV, a2, i, bW, bX, ad, ff, a3, F, fg, bY, a4 int32
	var bZ, a5, b0, fh, a6, z, A, b1, fi, a7, fj, ae, b2, b3, fk, fl int32
	var fm, a8, a9, b4, C, fn, fo, aC, ba, b5, b6, b7, b8, b9, af, U int32
	var ca, h, cb, cc, cd, ce, ag, d, cf, fp, fq, cg, ch, ah, ci, fr int32
	var cj, bb, ck, cl, ai, fs, ft, fu, fv, bc, cm, cn, fw, fx, fy, aj int32
	var co, bd, cp, be, cq, cr, ak, al, cs, q, ct, cu, bf, fz, bg, V int32
	var am, cv, cw, cx, bh, fA, cy, cz, fB, fC, fD, cA, fE, fF, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, c, f, an, cK, fG, fH, cL, cM, bi int32
	var cN, fI, cO, bj, cP, cQ, ao, fJ, fK, fL, fM, bk, cR, cS, fN, fO int32
	var fP, bl, cT, bm, cU, cV, bn, bo, cW, cX, fQ, r, ap, cY, cZ, bp int32
	var fR, bq, aD, br, c0, c1, c2, c3, fS, c4, c5, fT, fU, fV, c6, fW int32
	var fX, c7, c8, w, e, c9, fY, fZ, da, db, bs, dc, f0, dd, bt, de int32
	var df, aq, f1, f2, f3, f4, bu, dg, dh, f5, f6, f7, aE, di, bv, dj int32
	var ar, dk, dl, s, dm, dn, f8, bw, D, do, dp, f9, ga, dq, dr, ds int32
	var dt, o, du, dv, x, bx, dw, dx, aF, dy, gb, gc, B, dz, G, dA int32
	var gd, ge, gf, gg, gh, aG, by, dB, dC, dD, dE, bz, as, dF, dG, gi int32
	var gj, W, dH, dI, dJ, dK, dL, bA, dM, dN, dO, dP, aH, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, gk, d0, d1, gl, gm, gn, bB, X, Y int32
	var Z, at, aa, d2, d3, au, d4, d5, t, u, v, d6, j, g, k, l int32
	var n, aI, d7, d8, d9, ea, eb, bC, bD, ab, bE, aJ, ec, ed, H, aK int32
	var ee, ef, eg, eh, gp, I, E, gq, ei, gr, gs, gt, gu, gv, bF, ej int32
	var ek, bG, gw, el, bH, em, gx, gy, bI, en, bJ, gz, eo, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, aL, J, av, gL, gM, aw, ep, eq int32
	var er, gN, gO, ax, es, et, ac, eu, ev, p, y, ew, aM, ex, ey, ez int32
	var eA, eB, eC, aN, eD, eE, aO, eF, eG, aP, eH, eI, eJ, eK, eL, bK int32
	var K, L, N, O, eM, eN, P, Q, R, eO, eP, eQ, eR, aQ, eS, eT int32
	var aR, eU, eV, ay, aS, gP, gQ, gR, aT, eW, eX, aU, eY, eZ, e0, az int32
	var gS int64
	_, _, _, _, _, _, _, _, _, _, _ = e7, fv, fy, fD, fM, fP, fV, f4, f7, gn, gR
	e1 = m.G0
	b = e1 - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	bL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e2
	gS = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gS
	if l3 == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto I
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto J
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB + 30186
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB + 21106
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aB+104387, b+144)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aU == 0 {
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto n
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	e0 = m.G1
	Fn4242(m, e0+30155, 388, e0+919)
	a = m.M
	az = 0
h:
	m.G0 = b + 240
	return az
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aT == 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eW {
		goto g
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eX
	if eX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS + 30186
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS + 21106
	gP = m.G13
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aS+104387, b+176)
	a = m.M
	goto f
ax:
	ay = S + 2
	goto d
ay:
	ay = S + 3
	goto d
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	i = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bW
	bX = b + 220
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	a3 = ff
az:
	F = *(*int32)(unsafe.Add(a, uint32(a3)))
	if F == 0 {
		goto aA
	}
	fg = m.G5
	if F != fg {
		goto aB
	}
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bY != 0 {
		a3 = bY
		goto az
	}
	a4 = 0
	a6 = a4
	z = a4
	A = a4
aC:
	b1 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[52])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[53])))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fi, a7, fj)
	a = m.M
	if ae == 0 {
		goto aD
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	C = ae
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fo = m.G22
	if fn == fo {
		goto aG
	}
	b9 = -2147483647
	af = C
	U = 0
	ca = bX
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	h = Fn4239(m, af, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	if U == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	d = 390
	if h == ag {
		ap = ag
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G32
	if cf == fp {
		goto aI
	}
	fq = m.G37
	if cf != fq {
		goto aJ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cg != 2 {
		ai = cg
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		cj = ch
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ci + 1
	fr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = fr
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ck <= 1073741823 {
		be = bb
		cq = ah
		cr = ck
		goto M
	}
	ak = bb
	al = ah
N:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if cs <= 1073741823 {
		goto aL
	}
	c = ak
	f = al
	an = b + 236
j:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = m.G32
	if cK == fG {
		goto aM
	}
	fH = m.G37
	if cK != fH {
		goto aN
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		ao = cL
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cN {
		cO = cM
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cN + 1
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = fI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cP <= 1073741823 {
		cV = cP
		bn = bj
		goto P
	}
	bo = bj
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	w = fQ
	e = bo
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G32
	if c9 == fY {
		goto aQ
	}
	fZ = m.G37
	if c9 != fZ {
		goto aR
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if da != 2 {
		aq = da
		goto S
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dc {
		dd = db
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = f0
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < de {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = de + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	ar = bs
T:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		o = ar
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		ds = c
		dt = ar
		goto U
	}
	o = ar
k:
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	x = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	dw = 391
	dx = Fn4367(m, e, a2)
	a = m.M
	if bx <= dx {
		goto aU
	}
	j = o
	g = bx
	k = e
	l = x
	n = dw
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aI == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d9
	if g == d9 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bC = k
	bD = l
	ab = n
	bE = j
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	aK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aK == H {
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto s
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	gp = m.G13
	if eh == eg {
		p = H
		y = ab
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	E = *(*int32)(unsafe.Add(a, uint32(gp)))
	if I == E {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gq)+84))
	if ei&67108864 == 0 {
		goto aW
	}
	gr = Fn4339(m, I, E)
	a = m.M
	bI = gr
W:
	if bI == 0 {
		p = H
		y = ab
		goto c
	}
t:
	en = m.G1
	Fn4242(m, en+30155, ab, en+919)
	a = m.M
	Fn4340(m, ad, b+236, b+232, b+228)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gz = m.G25
	if bJ != gz {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		J = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eo + 1
	J = i
X:
	av = 398
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[54])))
	aw = m.Env.PyUnicode_Concat(m, gM, J)
	a = m.M
	if aw != 0 {
		goto aY
	}
	p = J
	y = av
c:
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = a6
	if aM == 0 {
		goto u
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ex {
		goto u
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ey
	if ey != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eA
	if eA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aN == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aO == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aP == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eH {
		goto z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eI
	if eI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	eL = m.G1
	Fn4242(m, eL+30155, y, eL+919)
	a = m.M
	bK = 0
	if bE == bK {
		P = bK
		Q = bC
		R = bD
		goto B
	}
	K = bK
	L = bC
	N = bD
	O = bE
l:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		P = K
		Q = L
		R = N
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		P = K
		Q = L
		R = N
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = K
	Q = L
	R = N
B:
	if Q == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eO {
		goto C
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eP
	if eP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aQ == 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto E
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aR == 0 {
		az = P
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		az = P
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		az = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = P
	goto h
Y:
	bR = (2 - l2) & 3
	if bR == 0 {
		a1 = l2
		goto aZ
	}
	aZ = l2
	a0 = b + 208 + l2<<2
	bS = bR
a0:
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fa == 0 {
		ay = aZ
		goto d
	}
	bT = aZ + 1
	bU = bS + -1
	if bU != 0 {
		aZ = bT
		a0 = a0 + 4
		bS = bU
		goto a0
	}
	a1 = bT
aZ:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = a1
	T = b + 208 + a1<<2
a1:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if fb == 0 {
		ay = S
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fc != 0 {
		goto a2
	}
	ay = S + 1
	goto d
au:
	e8 = m.G1
	e9 = Fn4333(m, l3, bM, b+216, b+208, l2, aA, e8+30186)
	a = m.M
	if e9 < 0 {
		goto f
	}
	goto Y
I:
	if l2 != 2 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	goto i
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	e3 = m.G1
	e4 = Fn4333(m, l3, bM, b+216, b+208, l2, aA, e3+30186)
	a = m.M
	if e4 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto Y
av:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aV
	goto J
a2:
	fd = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fd == 0 {
		goto ax
	}
	fe = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fe == 0 {
		goto ay
	}
	bV = S + 4
	if bV != 2 {
		S = bV
		T = T + 16
		goto a1
	}
	goto i
aB:
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ + 1
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b0 + 1
a8:
	fh = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	a6 = F
	z = a5
	A = fh
	goto aC
b:
	d6 = 0
	j = d6
	g = t
	k = d6
	l = u
	n = v
	goto a
aD:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b3, fl)
	a = m.M
	if fm != 0 {
		goto a9
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a8
	t = a8
	u = a8
	v = 390
	goto b
Z:
	a9 = Fn4249(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a9
	if a9 != 0 {
		C = a9
		goto aF
	}
	b4 = 0
	t = b4
	u = b4
	v = 390
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b5 + 1
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aC
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	b9 = 2
	af = aC
	U = ba
	ca = b + 216
	goto aH
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto ab
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	au = 0
	if aa == au {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d4 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5
	if d5 != 0 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	j = X
	g = Y
	k = Z
	l = au
	n = d
	goto a
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	fR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	aD = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aD
	if aD == bp {
		c0 = bp
		goto bd
	}
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if br != 0 {
		goto be
	}
	c0 = 1
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	c3 = 0
	fS = Fn4350(m)
	a = m.M
	if fS != 0 {
		t = c
		u = c3
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	c4 = m.G1
	if aD != 0 {
		goto bf
	}
	c5 = 21106
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c4 + c5
	fT = m.G26
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, c4+41674, b+80)
	a = m.M
	t = c
	u = c3
	v = d
	goto b
e:
	t = ap
	u = 0
	v = d
	goto b
ae:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	c = cH
	f = cI
	an = cJ
	goto j
aL:
	cE = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	cF = b + 236
	if cE != 0 {
		c = ak
		f = al
		an = cF
		goto j
	}
	cG = h
	cH = ak
	cI = al
	cJ = cF
	goto ae
aJ:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	if q == 0 {
		ap = ag
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	V = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	if V == bf {
		cv = bf
		goto bh
	}
	am = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if am != 0 {
		goto bi
	}
	cv = 1
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	fA = Fn4350(m)
	a = m.M
	if fA != 0 {
		ap = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cy = m.G1
	if V != 0 {
		goto bj
	}
	cz = 21106
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy + cz
	fB = m.G26
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, cy+41674, b+128)
	a = m.M
	t = bh
	u = 0
	v = d
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
	ak = be
	al = cq
	goto N
bl:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = co + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cp {
		ak = bd
		al = aj
		goto N
	}
	be = bd
	cq = aj
	cr = cp
	goto M
L:
	if ai < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	fs = m.G1
	ft = m.G26
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+104471, b+96)
	a = m.M
	t = ag
	u = 0
	v = d
	goto b
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl == 2 {
		goto bl
	}
	ai = cl
	goto L
bn:
	bc = 0
	if ai < bc {
		ap = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	cm = m.G1
	if ai != 0 {
		goto bo
	}
	cn = 21106
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm + cn
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cm+41674, b+112)
	a = m.M
	t = bc
	u = 0
	v = d
	goto b
bo:
	cn = 104795
	goto bp
bi:
	cA = 0
	fE = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	fF = Fn4348(m, fE)
	a = m.M
	if fF < cA {
		t = am
		u = cA
		v = d
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if cB <= 1073741823 {
		goto bq
	}
	c = am
	f = V
	an = b + 228
	goto j
bj:
	cz = 104795
	goto bk
bq:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	cD = b + 228
	if cC == 0 {
		cG = q
		cH = am
		cI = V
		cJ = cD
		goto ae
	}
	c = am
	f = V
	an = cD
	goto j
aN:
	r = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if r != 0 {
		goto bc
	}
	ap = c
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV + 1
	bo = bn
	goto Q
br:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bl
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + 1
bs:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cU {
		bo = bm
		goto Q
	}
	cV = cU
	bn = bm
	goto P
O:
	if ao < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fJ = m.G1
	fK = m.G26
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+104471, b+48)
	a = m.M
	t = c
	u = 0
	v = d
	goto b
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto br
	}
	ao = cQ
	goto O
bt:
	bk = 0
	if ao < bk {
		t = c
		u = bk
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	if ao != 0 {
		goto bu
	}
	cS = 21106
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR + cS
	fN = m.G26
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cR+41674, b+64)
	a = m.M
	t = c
	u = bk
	v = d
	goto b
bu:
	cS = 104795
	goto bv
be:
	c6 = 0
	fW = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	fX = Fn4348(m, fW)
	a = m.M
	if c6 <= fX {
		goto bw
	}
	X = 0
	Y = c
	Z = c6
	at = br
	aa = r
	goto F
bf:
	c5 = 104795
	goto bg
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	w = aD
	e = br
	goto aP
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto aj
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	gk = Fn4350(m)
	a = m.M
	if gk != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX
	d0 = m.G1
	if D != 0 {
		goto by
	}
	d1 = 21106
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0 + d1
	gl = m.G26
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, d0+41674, b+32)
	a = m.M
bx:
	bB = 0
	if D != 0 {
		X = w
		Y = bB
		Z = e
		at = D
		aa = bB
		goto F
	}
	j = w
	g = bB
	k = e
	l = 0
	n = d
	goto a
U:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	o = dt
	goto k
aR:
	s = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if s != 0 {
		goto bA
	}
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
bB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = di + 1
bC:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	dj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dj {
		ar = aE
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dj + 1
	ar = aE
	goto T
S:
	if aq < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f1 = m.G1
	f2 = m.G26
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, f1+104471, b)
	a = m.M
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df == 2 {
		goto bB
	}
	aq = df
	goto S
bD:
	bu = 0
	if aq < bu {
		j = w
		g = c
		k = e
		l = bu
		n = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	dg = m.G1
	if aq != 0 {
		goto bE
	}
	dh = 21106
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg + dh
	f5 = m.G26
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, dg+41674, b+16)
	a = m.M
	j = w
	g = c
	k = e
	l = bu
	n = d
	goto a
bE:
	dh = 104795
	goto bF
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f8)+112))
	D = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if D == 0 {
		dX = 0
		goto ai
	}
	do = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = do
	if do == 0 {
		dX = 1
		goto ai
	}
	dp = 0
	f9 = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ga = Fn4348(m, f9)
	a = m.M
	if ga < dp {
		X = w
		Y = dp
		Z = e
		at = D
		aa = s
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dq {
		o = D
		goto k
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dr
	if dr != 0 {
		o = D
		goto k
	}
	ds = s
	dt = D
	goto U
aU:
	if dx == 0 {
		goto al
	}
	aF = 0
	dy = Fn4367(m, x, a2)
	a = m.M
	if aF <= dy {
		goto bG
	}
	j = o
	g = aF
	k = e
	l = x
	n = dw
	goto a
am:
	j = o
	g = dW
	k = e
	l = x
	n = 394
	goto a
al:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dO + 1
bH:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a6
	if aH == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	if z == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if A == 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = i
	L = e
	N = x
	O = o
	goto l
bG:
	if dy == 0 {
		goto al
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[55])))
	B = Fn4238(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
	dz = 392
	if B == 0 {
		j = o
		g = aF
		k = e
		l = x
		n = dz
		goto a
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = G
	if G == 0 {
		dW = aF
		goto am
	}
	dA = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[56])))
	gf = m.Env.PyDict_SetItem(m, G, ge, a2)
	a = m.M
	if gf < dA {
		dW = dA
		goto am
	}
	gg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gh = m.G22
	if gg == gh {
		goto bI
	}
	bz = 0
	as = B
	dF = -2147483646
	dG = bX
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = G
	W = Fn4239(m, as, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn4225(m, bz)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if W != 0 {
		goto bK
	}
	j = o
	g = dJ
	k = e
	l = x
	n = dz
	goto a
bI:
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	bz = by
	as = aG
	dF = 3
	dG = b + 216
	goto bJ
bK:
	bA = 0
	Fn4275(m, W, bA, bA, bA)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	bC = e
	bD = x
	ab = 392
	bE = o
	goto aV
by:
	d1 = 104795
	goto bz
aW:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+84))
	if -1 < gt {
		goto m
	}
	if -1 < ei {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gu&1073741824 == 0 {
		goto m
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if gv&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bF == 0 {
		goto bN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ej < 1 {
		p = H
		y = ab
		goto c
	}
	ek = ej
	bG = bF + 16
bO:
	gw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gw == E {
		goto t
	}
	el = ek + -1
	if el == 0 {
		p = H
		y = ab
		goto c
	}
	ek = el
	bG = bG + 4
	goto bO
m:
	gy = m.Env.PyErr_GivenExceptionMatches(m, I, E)
	a = m.M
	bI = gy
	goto W
bN:
	bH = I
bP:
	if bH == 0 {
		goto bQ
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if em != E {
		bH = em
		goto bP
	}
	goto t
bQ:
	gx = m.G19
	bI = base.B2i32(E == gx)
	goto W
aX:
	gA = m.G24
	if bJ != gA {
		goto bR
	}
	gB = m.G24
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aL = gD
ar:
	if aL == 0 {
		p = H
		y = 398
		goto c
	}
	J = aL
	goto X
bR:
	gE = m.G23
	if bJ == gE {
		gF = m.G23
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aL = gH
		goto ar
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[58])))
	gK = m.Env.PyObject_Format(m, i, gJ)
	a = m.M
	aL = gK
	goto ar
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto as
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aw
	gN = m.G13
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ax = Fn4239(m, gO, b+220, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < es {
		goto at
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = et
	if et != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if ax == 0 {
		p = er
		y = av
		goto c
	}
	ac = 0
	Fn4275(m, ax, ac, ac, ac)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eu {
		p = ac
		y = av
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ev
	if ev != 0 {
		p = ac
		y = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	p = ac
	y = av
	goto c
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, eU, b, by, aw, bz, aY, bA, aZ, bB, a0, bC, eV, eW, a1, bD int32
	var a2, bE, a3, bF, ax, eX, eY, eZ, e0, e1, bG, bH, a4, a5, e2, a6 int32
	var a7, J, K, e3, e4, e5, e6, bI, c, e7, L, u, bJ, e8, bK, e9 int32
	var N, O, fa, fb, d, v, ab, bL, bM, bN, bO, fc, bP, fd, bQ, fe int32
	var ff, P, bR, fg, fh, Q, ac, bS, bT, a8, a9, bU, bV, q, ay, w int32
	var az, x, bW, bX, bY, bZ, b0, b1, ba, b2, b3, fi, bb, fj, ad, b4 int32
	var b5, fk, fl, fm, b6, i, fn, b7, fo, b8, fp, fq, g, b9, ca, cb int32
	var fr, cc, fs, cd, ft, fu, y, fv, fw, aA, bc, ce, cf, cg, ch, z int32
	var ae, ci, cj, fx, r, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, bd, A, af, fy, be, B, fz, cy, bf, cz, bg, cA, fA int32
	var C, f, e, cB, fB, fC, aB, aC, cC, cD, cE, cF, R, ag, cG, cH int32
	var ah, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, s, aD, cT, D int32
	var fD, cU, fE, fF, fG, fH, fI, bh, cV, bi, cW, fJ, cX, bj, cY, fK int32
	var fL, bk, aE, fM, bl, fN, ai, cZ, c0, fO, fP, fQ, c1, j, fR, c2 int32
	var fS, c3, fT, fU, k, c4, c5, c6, fV, fW, aj, ak, c7, c8, bm, bn int32
	var c9, da, t, aF, E, aG, db, al, dc, dd, de, df, aH, dg, dh, aI int32
	var di, dj, aJ, dk, dl, dm, aK, dn, do, dp, dq, dr, ds, dt, F, G int32
	var du, aL, dv, dw, dx, dy, dz, dA, dB, dC, dD, l, dE, dF, fX, bo int32
	var fY, am, dG, dH, fZ, f0, f1, bp, bq, dI, H, f2, dJ, f3, dK, f4 int32
	var f5, h, br, dL, dM, dN, bs, an, f6, f7, f8, f9, bt, ga, gb, aM int32
	var bu, dO, dP, dQ, dR, S, dS, dT, dU, gc, I, dV, gd, aN, dW, dX int32
	var bv, dY, dZ, d0, d1, d2, d3, ao, d4, d5, ge, gf, gg, d6, d7, d8 int32
	var T, U, V, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var bw, n, o, W, X, Y, p, Z, aa, aO, em, en, aP, eo, ep, eq int32
	var er, es, et, aQ, eu, ev, ew, ex, ey, ap, aq, ar, as, at, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aR, eH, eI, aS, eJ, eK, aT, eL, eM, au int32
	var aU, gh, gi, gj, aV, eN, eO, aW, eP, eQ, aX, eR, eS, eT, av int32
	var gk, gl int64
	_, _ = eZ, gj
	bx = 0
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	by = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	if l3 == bx {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto f
	}
	if aw == 0 {
		goto R
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 21106
	eX = m.G13
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ax+104387, b)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW == 0 {
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eP {
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eQ
	if eQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto l
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
l:
	eT = m.G1
	Fn5325(m, eT+89922, 899, eT+878)
	a = m.M
	av = 0
h:
	m.G0 = b + 112
	return av
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto g
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU + 21106
	gh = m.G13
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aU+104387, b+32)
	a = m.M
	goto f
ax:
	au = K + 2
	goto c
ay:
	au = K + 3
	goto c
az:
	au = l2 + a5
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bJ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	bK = 901
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[62])))
	N = Fn5310(m, e9, b+64, 1, u, u)
	a = m.M
	if N != 0 {
		goto aA
	}
	O = 0
	n = O
	o = O
	W = O
	X = O
	Y = O
	p = u
	Z = bK
	aa = O
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < em {
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = en
	if en != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto o
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = er
	if er != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aQ == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ey = m.G1
	Fn5325(m, ey+89922, Z, ey+878)
	a = m.M
	ap = 0
	aq = W
	ar = X
	as = Y
	at = aa
aB:
	if at == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if aq == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if ar == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto x
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK
	if eK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		av = ap
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		av = ap
		goto h
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM
	if eM != 0 {
		av = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	av = ap
	goto h
U:
	bG = 3
	bH = l2 & bG
	if bH == bG {
		a7 = l2
		goto aC
	}
	a4 = b + 88 + l2<<2
	a5 = 0
aD:
	e2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e2 == 0 {
		goto az
	}
	a6 = a5 + 1
	if bH^a6 != 3 {
		a4 = a4 + 4
		a5 = a6
		goto aD
	}
	a7 = l2 + a6
aC:
	if uint32(l2) < 3 {
		goto i
	}
	J = b + 88 + a7<<2
	K = a7
aE:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e3 == 0 {
		au = K
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if e4 != 0 {
		goto aF
	}
	au = K + 1
	goto c
au:
	e0 = m.G1
	e1 = Fn5429(m, l3, bz, b+64, b+88, l2, aw, e0+91764)
	a = m.M
	if e1 < 0 {
		goto f
	}
	goto U
R:
	if l2 != 3 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bD + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	goto i
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	eV = m.G1
	eW = Fn5429(m, l3, bz, b+64, b+88, l2, aw, eV+91764)
	a = m.M
	if eW < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto U
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto S
av:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	goto T
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if e5 == 0 {
		goto ax
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if e6 == 0 {
		goto ay
	}
	bI = K + 4
	if bI != 3 {
		J = J + 16
		K = bI
		goto aE
	}
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[61])))
	d = Fn5311(m, N, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	v = 0
	if d == v {
		n = v
		o = v
		W = v
		X = v
		Y = v
		p = u
		Z = bK
		aa = v
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	if ab == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aM:
	fc = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[63])))
	fd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bQ == 0 {
		goto aN
	}
	fe = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, L, bP)
	a = m.M
	P = fe
aO:
	if P != 0 {
		goto aP
	}
	bR = 0
	ej = bR
	ek = c
	el = bR
aQ:
	bw = 0
	n = ej
	o = ek
	W = bw
	X = bw
	Y = bw
	p = el
	Z = 903
	aa = d
	goto d
aN:
	ff = m.Env.PyObject_GetAttr(m, L, bP)
	a = m.M
	P = ff
	goto aO
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G22
	if fg == fh {
		goto aR
	}
	q = 0
	ay = b + 68
	w = c
	az = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	x = Fn5318(m, w, ay, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if q == 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto aS
	}
	ba = 0
	ej = ba
	ek = ba
	el = ba
	goto aQ
aR:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS + 1
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT + 1
aU:
	a8 = 2
	a9 = b + 64
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		q = Q
		ay = a9
		w = ac
		az = a8
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		q = Q
		ay = a9
		w = ac
		az = a8
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = Q
	ay = a9
	w = ac
	az = a8
	goto z
aS:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[64])))
	bb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[65])))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fi, bb, fj)
	a = m.M
	if ad == b2 {
		goto aV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		i = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
	i = ad
Y:
	fn = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[66])))
	fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if b8 == 0 {
		goto aW
	}
	fp = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, i, b7)
	a = m.M
	g = fp
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	b9 = 904
	if g != 0 {
		goto aY
	}
	eb = i
	ec = 0
	ed = b9
aZ:
	ee = eb
	ef = 0
	eg = ec
	eh = ed
a0:
	ei = 0
	n = ee
	o = ef
	W = x
	X = ei
	Y = ei
	p = eg
	Z = eh
	aa = d
	goto d
Z:
	eb = 0
	ec = d9
	ed = ea
	goto aZ
aa:
	d9 = 0
	ea = 904
	goto Z
aV:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a1
	}
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b5, fl)
	a = m.M
	if fm == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	b6 = Fn5328(m, bb)
	a = m.M
	if b6 == 0 {
		goto aa
	}
	i = b6
	goto Y
aW:
	fq = m.Env.PyObject_GetAttr(m, i, b7)
	a = m.M
	g = fq
	goto aX
aY:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	fr = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[67])))
	fs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cd == 0 {
		goto a2
	}
	ft = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, L, cc)
	a = m.M
	y = ft
a3:
	if y != 0 {
		goto a4
	}
	d9 = 0
	ea = 905
	goto Z
a2:
	fu = m.Env.PyObject_GetAttr(m, L, cc)
	a = m.M
	y = fu
	goto a3
a4:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fw = m.G22
	if fv == fw {
		goto a5
	}
	z = 0
	ae = g
	ci = -2147483647
	cj = b + 68
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	fx = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == 0 {
		cw = y
		cx = z
		goto a7
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
a8:
	cl = m.Env.PyObject_Vectorcall(m, ae, cj, ci, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	if z == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	if cl != 0 {
		goto a9
	}
	cw = cs
	cx = cv
a7:
	ee = cw
	ef = cx
	eg = 0
	eh = b9
	goto a0
a5:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce + 1
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto af
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	z = bc
	ae = aA
	ci = 2
	cj = b + 64
	goto a6
a9:
	bd = b + 68
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(af)+92))
	be = fy
bc:
	B = *(*int32)(unsafe.Add(a, uint32(be)))
	if B == 0 {
		goto bd
	}
	fz = m.G5
	if B != fz {
		goto be
	}
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cy != 0 {
		be = cy
		goto bc
	}
	bf = 0
	C = bf
	f = bf
	e = bf
bf:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bg:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = m.G22
	if fB == fC {
		goto bh
	}
	R = 0
	ag = c
	cG = bd
	cH = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	ah = Fn5318(m, ag, cG, cH)
	a = m.M
	if R == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	if ah == cM {
		goto bj
	}
	if e == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if f == 0 {
		l = ah
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		l = ah
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		l = ah
		goto a
	}
	dD = ah
bk:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = dD
a:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	dF = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[64])))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65])))
	fY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bo, fY)
	a = m.M
	if am == dE {
		goto bl
	}
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dG + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	H = am
bn:
	f2 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[69])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if dK == 0 {
		goto bo
	}
	f4 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, H, dJ)
	a = m.M
	h = f4
bp:
	br = 917
	if h != 0 {
		goto bq
	}
	dL = 0
	T = dL
	U = dL
	V = br
e:
	n = T
	o = 0
	W = x
	X = A
	Y = l
	p = U
	Z = V
	aa = d
	goto d
be:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cz + 1
br:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cA {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cA + 1
bs:
	fA = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	f = fA
	e = bg
	goto bf
bh:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cC + 1
bt:
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	R = aB
	ag = aC
	cG = b + 64
	cH = 2
	goto bi
bj:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	aD = 909
	cT = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if cT == s {
		F = s
		G = aD
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if D == d {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if cU&67108864 == 0 {
		goto bv
	}
	fE = Fn5438(m, D, d)
	a = m.M
	bk = fE
ai:
	if bk == 0 {
		F = s
		G = aD
		goto b
	}
F:
	aE = m.G1
	Fn5325(m, aE+89922, 909, aE+878)
	a = m.M
	Fn5458(m, af, b+108, b+100, b+104)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[64])))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[65])))
	fN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bl, fN)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		j = ai
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ + 1
	j = ai
aj:
	fR = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[70])))
	fS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if c3 == 0 {
		goto bx
	}
	fT = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, j, c2)
	a = m.M
	k = fT
by:
	c4 = 911
	if k != 0 {
		goto bz
	}
	F = j
	G = c4
b:
	du = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = C
	if aL == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	dz = 0
	if f == dz {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dC = 0
	n = dz
	o = dC
	W = x
	X = A
	Y = dC
	p = F
	Z = G
	aa = d
	goto d
bv:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+84))
	if -1 < fG {
		goto j
	}
	if -1 < cU {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fH&1073741824 == 0 {
		goto j
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fI&64 == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bh == 0 {
		goto bA
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cV < 1 {
		F = s
		G = aD
		goto b
	}
	bi = bh + 16
	cW = cV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fJ == d {
		goto F
	}
	cX = cW + -1
	if cX == 0 {
		F = s
		G = aD
		goto b
	}
	bi = bi + 4
	cW = cX
	goto bB
j:
	fL = m.Env.PyErr_GivenExceptionMatches(m, D, d)
	a = m.M
	bk = fL
	goto ai
bA:
	bj = D
bC:
	if bj == 0 {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cY != d {
		bj = cY
		goto bC
	}
	goto F
bD:
	fK = m.G19
	bk = base.B2i32(d == fK)
	goto ai
ak:
	F = s
	G = 911
	goto b
bw:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bE
	}
	fO = m.G17
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c0, fP)
	a = m.M
	if fQ == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	c1 = Fn5328(m, bl)
	a = m.M
	if c1 == 0 {
		goto ak
	}
	j = c1
	goto aj
bx:
	fU = m.Env.PyObject_GetAttr(m, j, c2)
	a = m.M
	k = fU
	goto by
bz:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fW = m.G22
	if fV == fW {
		goto bF
	}
	t = 0
	aF = -2147483648
	E = k
	aG = bd
J:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	al = Fn5318(m, E, aG, aF)
	a = m.M
	if t == db {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto am
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if al != 0 {
		goto bG
	}
	F = 0
	G = c4
	goto b
bF:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7 + 1
bH:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8 + 1
bI:
	bm = 1
	bn = b + 64
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		t = ak
		aF = bm
		E = aj
		aG = bn
		goto J
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		t = ak
		aF = bm
		E = aj
		aG = bn
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = ak
	aF = bm
	E = aj
	aG = bn
	goto J
bG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		goto L
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI == 0 {
		goto M
	}
	di = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ == 0 {
		goto N
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = C
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dn
	if aK == dn {
		goto O
	}
	do = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	if e == 0 {
		goto P
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if f == 0 {
		l = al
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		l = al
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt == 0 {
		dD = al
		goto bk
	}
	l = al
	goto a
bl:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto an
	}
	fZ = m.G17
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dH, f0)
	a = m.M
	if f1 != 0 {
		goto bJ
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	T = bp
	U = bp
	V = 917
	goto e
an:
	bq = Fn5328(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	if bq != 0 {
		H = bq
		goto bn
	}
	dI = 0
	T = dI
	U = dI
	V = 917
	goto e
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bo:
	f5 = m.Env.PyObject_GetAttr(m, H, dJ)
	a = m.M
	h = f5
	goto bp
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	bs = 0
	an = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71])))
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[72])))
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[64])))
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	bt = Fn5315(m, an+721648, bs, f6, bs, f7, f8, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	if bt == 0 {
		T = h
		U = bs
		V = 918
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = m.G22
	if ga == gb {
		goto bK
	}
	S = h
	dS = 0
	dT = -2147483648
	dU = bd
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	gc = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[74])))
	if I == 0 {
		d4 = S
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dV + 1
bN:
	gd = m.Env.PyObject_Vectorcall(m, S, dU, dT, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gd
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto Q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		goto Q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dX
	if dX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto bO
	}
	d4 = 0
bM:
	T = d4
	U = 0
	V = br
	goto e
bK:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dO + 1
bP:
	dP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dP {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dP + 1
bQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	S = bu
	dS = aM
	dT = 1
	dU = b + 64
	goto bL
bO:
	d5 = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[75])))
	gg = m.Env.PyObject_SetItem(m, A, gf, ao)
	a = m.M
	if !(d5 <= gg) {
		T = 0
		U = d5
		V = br
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d8 + 1
bR:
	ap = A
	aq = x
	ar = A
	as = l
	at = d
	goto aB
}
func Fn5705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, d7, b, d8, aT, aU, bn, d9, ea, T, ax, eb, ec, ed, ay, bo int32
	var j, ee, az, bp, ef, aA, bq, eg, eh, ei, br, aB, ej, ek, el, bs int32
	var bt, em, bu, en, bv, eo, ep, l, bw, bx, eq, ag, er, es, aV, et int32
	var eu, ev, by, ew, x, ex, ey, ez, eA, eB, aW, bz, bA, bB, eC, eD int32
	var ah, bC, bD, aX, eE, eF, bE, bF, eG, eH, bG, eI, eJ, eK, c, bH int32
	var U, bI, eL, eM, eN, bJ, eO, eP, bK, e, bL, bM, eQ, bN, eR, bO int32
	var eS, eT, bP, bQ, eU, eV, f, bR, bS, eW, ai, eX, eY, aY, eZ, e0 int32
	var e1, e2, bT, y, e3, e4, e5, e6, e7, aZ, bU, bV, bW, e8, aj, e9 int32
	var fa, a0, fb, fc, fd, bX, z, fe, ff, fg, fh, fi, a1, bY, bZ, fj int32
	var ak, b0, b1, b2, b3, b4, fk, a2, fl, al, b5, b6, fm, fn, fo, b7 int32
	var A, fp, fq, a3, a4, b8, b9, ca, cb, ab, am, cc, cd, r, ce, cf int32
	var cg, ch, fr, fs, ft, fu, ci, cj, ck, cl, n, cm, fv, fw, fx, cn int32
	var aC, ac, co, fy, fz, fA, V, cp, cq, fB, cr, fC, fD, a5, cs, ct int32
	var cu, cv, cw, cx, fE, cy, cz, d, cA, fF, a6, fG, an, cB, cC, fH int32
	var fI, fJ, cD, B, fK, cE, fL, cF, fM, fN, C, fO, cG, cH, fP, fQ int32
	var a7, a8, cI, cJ, cK, cL, ao, cM, ad, cN, s, cO, cP, cQ, cR, D int32
	var W, fR, fS, fT, fU, cS, fV, cT, cU, cV, cW, fW, a9, fX, ap, cX int32
	var cY, fY, fZ, f0, cZ, t, f1, c0, f2, c1, f3, f4, E, aD, c2, f5 int32
	var f6, ba, bb, c3, c4, c5, c6, ae, aq, c7, c8, u, c9, da, db, dc int32
	var f7, f8, f9, ga, dd, gb, de, df, dg, dh, aE, di, gc, gd, ge, gf int32
	var dj, gg, dk, gh, gi, o, dl, gj, gk, dm, gl, gm, gn, F, dn, gp int32
	var do, dp, dq, dr, gq, gr, gs, gt, k, gu, ds, dt, du, dv, dw, gv int32
	var gw, ar, as, dx, dy, bc, bd, dz, dA, X, aF, K, aG, aH, dB, dC int32
	var dD, dE, gx, dF, gy, dG, gz, Y, v, Z, dH, be, gA, dI, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, aI, dJ, aa, gM, gN, gO, at int32
	var dK, dL, dM, gP, gQ, au, dN, dO, aJ, af, dP, dQ, g, h, i, dR int32
	var gR, L, N, O, P, bf, bg, bh, bi, aK, aL, av, aM, aN, dS, dT int32
	var G, H, I, J, dU, dV, p, q, w, dW, aO, dX, bj, dY, gS, aP int32
	var bk, bl, aQ, aR, dZ, Q, R, S, d0, d1, d2, d3, aS, d4, d5, d6 int32
	var aw int32
	var gT int64
	_, _, _, _, _, _ = ed, ei, el, eN, fx, ge
	bm = 0
	d7 = m.G0
	b = d7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	d8 = m.G1
	gT = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gT
	if l3 == bm {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto e
	}
	if aT == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 57839
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB + 104795
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aB+104387, b+64)
	a = m.M
e:
	d6 = m.G1
	Fn5516(m, d6+57784, 488, d6+2659)
	a = m.M
	aw = 0
h:
	m.G0 = b + 128
	return aw
g:
	if S == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS == 0 {
		aw = R
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		aw = R
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		aw = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aw = R
	goto h
D:
	if 1073741823 < bk {
		Q = aP
		R = aQ
		S = aR
		goto g
	}
	dZ = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dZ
	if dZ != 0 {
		Q = aP
		R = aQ
		S = aR
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	Q = aP
	R = aQ
	S = aR
	goto g
E:
	gS = *(*int32)(unsafe.Add(a, uint32(bj)))
	aP = dX
	bk = gS
	bl = bj
	aQ = 0
	aR = dY
	goto D
b:
	dW = m.G1
	Fn5516(m, dW+57784, w, dW+2659)
	a = m.M
	aO = 0
	if p == aO {
		Q = aO
		R = aO
		S = q
		goto g
	}
	dX = aO
	bj = p
	dY = q
	goto E
c:
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		p = H
		q = I
		w = J
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		p = H
		q = I
		w = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = H
	q = I
	w = J
	goto b
p:
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if aK == 0 {
		p = aL
		q = aM
		w = aN
		goto b
	}
	G = aK
	H = aL
	I = aM
	J = aN
	goto c
q:
	aK = 0
	aL = bf
	av = bg
	aM = bh
	aN = bi
	goto p
d:
	if N == 0 {
		p = L
		q = O
		w = P
		goto b
	}
	bf = L
	bg = N
	bh = O
	bi = P
	goto q
a:
	dR = m.G1
	Fn5516(m, dR+57784, i, dR+2659)
	a = m.M
	gR = m.G5
	dX = g
	bj = gR
	dY = h
	goto E
aC:
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[77])))
	en = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bv == 0 {
		goto aD
	}
	eo = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, aA, bu)
	a = m.M
	l = eo
aE:
	bw = 502
	if l != 0 {
		goto aF
	}
	bx = 0
	g = bx
	h = bx
	i = bw
	goto a
aG:
	if T == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
r:
	ee = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bp {
		goto aH
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bp + 1
aH:
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aA != 0 {
		goto aC
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq + 44986
	eg = m.G14
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, bq+50000, b)
	a = m.M
	br = 0
	g = br
	h = br
	i = 502
	goto a
B:
	if l2 != 1 {
		goto aB
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	j = ay
	goto r
C:
	d9 = m.G1
	ea = Fn5653(m, l3, l1+l2<<2, b+120, b+116, l2, aT, d9+57839)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ea < 0 {
		goto aG
	}
	if l2 != 0 {
		j = T
		goto r
	}
	if T != 0 {
		j = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax + 57839
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 104795
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ax+104387, b+96)
	a = m.M
	goto e
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bn + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	goto C
aD:
	ep = m.Env.PyObject_GetAttr(m, aA, bu)
	a = m.M
	l = ep
	goto aE
aF:
	eq = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[78])))
	er = m.G5
	if ag != er {
		goto aK
	}
	es = m.G5
	if l != es {
		goto i
	}
	ah = 1
j:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ah == 0 {
		goto H
	}
	aX = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[78])))
	bE = m.Env.PySequence_Contains(m, j, eF)
	a = m.M
	if bE < aX {
		g = aX
		h = aX
		i = bw
		goto a
	}
	if bE != 1 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G10
	eH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[78])))
	if bF == eG {
		goto aL
	}
	eI = m.G38
	if bF != eI {
		goto aM
	}
aL:
	eJ = Fn5674(m, j, bG)
	a = m.M
	c = eJ
aN:
	bH = 0
	if c != 0 {
		goto aO
	}
	g = bH
	h = 0
	i = 506
	goto a
aP:
	eD = m.Env.PyUnicode_Equal(m, l, ag)
	a = m.M
	ah = base.B2i32(eD != 0)
	goto j
i:
	by = 502
	ew = m.G5
	x = m.Env.PyObject_RichCompare(m, l, ag, int32(2))
	a = m.M
	if x != 0 {
		goto aQ
	}
	bf = ew
	bg = l
	bh = 0
	bi = by
	goto q
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	et = m.G23
	if aV == et {
		goto i
	}
	eu = m.G24
	if aV != eu {
		goto aR
	}
	if l != ag {
		goto i
	}
	ah = 1
	goto j
aR:
	ev = m.G25
	if aV != ev {
		goto i
	}
	if l != ag {
		goto aP
	}
	ah = 1
	goto j
aQ:
	ex = m.G12
	if x == ex {
		goto I
	}
	ey = m.G11
	if x == ey {
		goto I
	}
	ez = m.G5
	if x != ez {
		goto aS
	}
I:
	eA = m.G12
	aW = base.B2i32(x == eA)
aT:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bB = 0
	eC = m.G5
	if bB <= aW {
		ah = aW
		goto j
	}
	aK = bB
	aL = eC
	av = l
	aM = 0
	aN = by
	goto p
aS:
	eB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aW = eB
	goto aT
K:
	g = 0
	h = d
	i = 519
	goto a
s:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[79])))
	gO = m.G5
	at = m.Env.PyUnicode_Concat(m, gN, aa)
	a = m.M
	if at != 0 {
		goto aU
	}
	G = aa
	H = gO
	I = d
	J = 523
	goto c
aV:
	dJ = dH + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	aP = Y
	bk = dJ
	bl = v
	aQ = v
	aR = Z
	goto D
aW:
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gA = m.G25
	if be != gA {
		goto aX
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		aa = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dI + 1
	aa = j
	goto s
f:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if dH <= 1073741823 {
		goto aV
	}
	Q = Y
	R = v
	S = Z
	goto g
t:
	cA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[80])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[81])))
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a6, fG)
	a = m.M
	if an == 0 {
		goto aY
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		B = an
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cB + 1
	B = an
L:
	fK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[82])))
	fL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cF == 0 {
		goto aZ
	}
	fM = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, B, cE)
	a = m.M
	C = fM
a0:
	fO = m.G5
	if C != 0 {
		goto a1
	}
	G = B
	H = fO
	I = d
	J = 519
	goto c
H:
	d = 0
	goto t
aM:
	eK = m.Env.PyObject_GetItem(m, j, bG)
	a = m.M
	c = eK
	goto aN
aO:
	U = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if U == 0 {
		bI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 44986
		eL = m.G14
		eM = *(*int32)(unsafe.Add(a, uint32(eL)))
		eN = m.Env.PyErr_Format(m, eM, bI+50000, b+32)
		a = m.M
		g = bH
		h = c
		i = 507
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	bK = 0
	e = m.Env.PyObject_VectorcallMethod(m, eP, b+120, int32(-2147483646), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	if e == 0 {
		g = bK
		h = c
		i = 507
		goto a
	}
	eQ = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < bN {
		goto N
	}
	eR = m.G5
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = bO
	if bO != 0 {
		goto N
	}
	eS = m.G5
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
N:
	eT = m.G5
	if e == eT {
		d = c
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
a3:
	bQ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	f = m.Env.PyObject_VectorcallMethod(m, eV, b+120, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if f == 0 {
		p = e
		q = c
		w = 514
		goto b
	}
	eW = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[86])))
	eX = m.G5
	if ai != eX {
		goto a4
	}
	eY = m.G5
	if f != eY {
		goto k
	}
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	b4 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[87])))
	fl = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a2, fl)
	a = m.M
	if al == 0 {
		goto a5
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		A = al
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5 + 1
	A = al
P:
	fp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fq = m.G22
	if fp == fq {
		goto a6
	}
	ab = 0
	am = A
	cc = b + 124
	cd = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	r = Fn5509(m, am, cc, cd)
	a = m.M
	if ab == 0 {
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if r != 0 {
		goto a8
	}
	p = e
	q = c
	w = 515
	goto b
R:
	if bW != 0 {
		goto u
	}
	e8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[88])))
	e9 = m.G5
	if aj != e9 {
		goto a9
	}
	fa = m.G5
	if f != fa {
		goto l
	}
	ak = 1
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	if ak != 0 {
		goto v
	}
	Y = 0
	v = e
	Z = c
	goto f
k:
	bT = 514
	y = m.Env.PyObject_RichCompare(m, f, ai, int32(2))
	a = m.M
	if y == 0 {
		L = e
		N = f
		O = c
		P = bT
		goto d
	}
	e3 = m.G12
	if y == e3 {
		goto T
	}
	e4 = m.G11
	if y == e4 {
		goto T
	}
	e5 = m.G5
	if y != e5 {
		goto ba
	}
T:
	e6 = m.G12
	aZ = base.B2i32(y == e6)
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if aZ < 0 {
		L = e
		N = f
		O = c
		P = bT
		goto d
	}
	bW = aZ
	goto R
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = m.G23
	if aY == eZ {
		goto k
	}
	e0 = m.G24
	if aY != e0 {
		goto bc
	}
	if f == ai {
		goto u
	}
	goto k
bc:
	e1 = m.G25
	if aY != e1 {
		goto k
	}
	if f == ai {
		goto u
	}
	e2 = m.Env.PyUnicode_Equal(m, f, ai)
	a = m.M
	bW = base.B2i32(e2 != 0)
	goto R
ba:
	e7 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aZ = e7
	goto bb
bd:
	fj = m.Env.PyUnicode_Equal(m, f, aj)
	a = m.M
	ak = base.B2i32(fj != 0)
	goto m
l:
	bX = 514
	z = m.Env.PyObject_RichCompare(m, f, aj, int32(2))
	a = m.M
	if z == 0 {
		L = e
		N = f
		O = c
		P = bX
		goto d
	}
	fe = m.G12
	if z == fe {
		goto V
	}
	ff = m.G11
	if z == ff {
		goto V
	}
	fg = m.G5
	if z != fg {
		goto be
	}
V:
	fh = m.G12
	a1 = base.B2i32(z == fh)
bf:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	if 0 <= a1 {
		ak = a1
		goto m
	}
	L = e
	N = f
	O = c
	P = bX
	goto d
a9:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = m.G23
	if a0 == fb {
		goto l
	}
	fc = m.G24
	if a0 != fc {
		goto bg
	}
	if f != aj {
		goto l
	}
	ak = 1
	goto m
bg:
	fd = m.G25
	if a0 != fd {
		goto l
	}
	if f != aj {
		goto bd
	}
	ak = 1
	goto m
be:
	fi = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a1 = fi
	goto bf
a5:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto X
	}
	fm = m.G17
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, b6, fn)
	a = m.M
	if fo != 0 {
		goto bh
	}
	p = e
	q = c
	w = 515
	goto b
X:
	b7 = Fn5519(m, a2)
	a = m.M
	if b7 != 0 {
		A = b7
		goto P
	}
	p = e
	q = c
	w = 515
	goto b
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a6:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
bi:
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
bj:
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	ab = a4
	am = a3
	cc = b + 120
	cd = 2
	goto a7
a8:
	fr = m.G12
	if r == fr {
		goto Z
	}
	fs = m.G11
	if r == fs {
		goto Z
	}
	ft = m.G5
	if r != ft {
		goto bk
	}
Z:
	fu = m.G12
	cj = base.B2i32(r == fu)
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	if cj != 0 {
		goto bm
	}
	Y = 0
	v = e
	Z = c
	goto f
bk:
	ci = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= ci {
		cj = ci
		goto bl
	}
	L = e
	N = r
	O = c
	P = 515
	goto d
bm:
	n = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if n != 0 {
		goto bn
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm + 44986
	fv = m.G14
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, cm+50000, b+48)
	a = m.M
bo:
	p = e
	q = c
	w = 517
	goto b
bn:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
bp:
	aC = 517
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		G = n
		H = e
		I = c
		J = aC
		goto c
	}
	co = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[89])))
	fz = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[90])))
	fA = m.Env.PyDict_SetItem(m, ac, fy, fz)
	a = m.M
	if fA < 0 {
		goto ab
	}
	V = m.Env.PyList_New(m, int32(2))
	a = m.M
	if V == 0 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ac
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		cr = cp
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
	fB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cr = fB
bq:
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	a5 = m.Env.PyObject_VectorcallMethod(m, fD, b+120, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	if a5 == 0 {
		goto bo
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	fE = m.G5
	if a5 == fE {
		d = c
		goto t
	}
	Y = 0
	v = a5
	Z = c
	goto f
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		G = n
		H = e
		I = c
		J = aC
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		G = n
		H = e
		I = c
		J = aC
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = n
	H = e
	I = c
	J = aC
	goto c
aY:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto br
	}
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cC, fI)
	a = m.M
	if fJ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cD = Fn5519(m, a6)
	a = m.M
	if cD == 0 {
		goto K
	}
	B = cD
	goto L
aZ:
	fN = m.Env.PyObject_GetAttr(m, B, cE)
	a = m.M
	C = fN
	goto a0
a1:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	fP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fQ = m.G22
	if fP == fQ {
		goto bs
	}
	ao = C
	cM = -2147483647
	ad = 0
	cN = b + 124
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	s = Fn5509(m, ao, cN, cM)
	a = m.M
	if ad == 0 {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto x
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	D = 0
	W = 519
	if s == D {
		g = D
		h = d
		i = W
		goto a
	}
	fR = m.G12
	if s == fR {
		goto ah
	}
	fS = m.G11
	if s == fS {
		goto ah
	}
	fT = m.G5
	if s != fT {
		goto bu
	}
ah:
	fU = m.G12
	cT = base.B2i32(s == fU)
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if cT != 0 {
		goto aj
	}
	cW = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[80])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[81])))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a9, fX)
	a = m.M
	if ap == 0 {
		goto bw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		t = ap
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX + 1
	t = ap
ak:
	f1 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[92])))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if c1 == 0 {
		goto bx
	}
	f3 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, t, c0)
	a = m.M
	E = f3
by:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if E == 0 {
		goto bz
	}
	if 1073741823 < aD {
		goto al
	}
	c2 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f6 = m.G22
	if f5 == f6 {
		goto bA
	}
	ae = 0
	aq = E
	c7 = b + 124
	c8 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	u = Fn5509(m, aq, c7, c8)
	a = m.M
	if ae == 0 {
		goto y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c9 {
		goto y
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = da
	if da != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	db = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	if u != 0 {
		goto bC
	}
	g = 0
	h = d
	i = W
	goto a
bs:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cI + 1
bD:
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cJ + 1
bE:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	ao = a7
	cM = 2
	ad = a8
	cN = b + 120
	goto bt
bu:
	cS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	fV = m.G5
	if 0 <= cS {
		cT = cS
		goto bv
	}
	L = fV
	N = s
	O = d
	P = 519
	goto d
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aE != 0 {
		goto bF
	}
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = di + 44986
	gc = m.G14
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, di+50000, b+16)
	a = m.M
	g = D
	h = d
	i = 520
	goto a
bw:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bG
	}
	fY = m.G17
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cY, fZ)
	a = m.M
	if f0 == 0 {
		g = D
		h = d
		i = W
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cZ = Fn5519(m, a9)
	a = m.M
	if cZ == 0 {
		g = D
		h = d
		i = W
		goto a
	}
	t = cZ
	goto ak
bx:
	f4 = m.Env.PyObject_GetAttr(m, t, c0)
	a = m.M
	E = f4
	goto by
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		goto ap
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if df == 0 {
		goto aW
	}
	goto aj
bz:
	if 1073741823 < aD {
		g = D
		h = d
		i = W
		goto a
	}
	de = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		g = D
		h = d
		i = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = D
	h = d
	i = W
	goto a
bA:
	ba = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c3 + 1
bH:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c4 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c4 + 1
bI:
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	ae = bb
	aq = ba
	c7 = b + 120
	c8 = 2
	goto bB
bC:
	f7 = m.G12
	if u == f7 {
		goto ar
	}
	f8 = m.G11
	if u == f8 {
		goto ar
	}
	f9 = m.G5
	if u != f9 {
		goto bJ
	}
ar:
	ga = m.G12
	df = base.B2i32(u == ga)
	goto ao
bJ:
	dd = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	gb = m.G5
	if 0 <= dd {
		df = dd
		goto ao
	}
	L = gb
	N = u
	O = d
	P = 519
	goto d
bF:
	gf = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[93])))
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dk == 0 {
		goto bK
	}
	gh = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, aE, dj)
	a = m.M
	o = gh
bL:
	if o != 0 {
		goto bM
	}
	g = D
	h = d
	i = 520
	goto a
bK:
	gi = m.Env.PyObject_GetAttr(m, aE, dj)
	a = m.M
	o = gi
	goto bL
bM:
	dl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gj = m.G10
	gk = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[89])))
	if dl == gj {
		goto bN
	}
	gl = m.G38
	if dl != gl {
		goto bO
	}
bN:
	gm = Fn5674(m, j, dm)
	a = m.M
	F = gm
bP:
	dn = 520
	gp = m.G5
	if F == 0 {
		bf = gp
		bg = o
		bh = d
		bi = dn
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+52))
	dq = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dq == 0 {
		goto as
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto as
	}
	gq = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, F)
	a = m.M
	k = gq
at:
	gu = m.G5
	if k == 0 {
		aK = F
		aL = gu
		av = o
		aM = d
		aN = dn
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto av
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dw + 1
bQ:
	gv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gw = m.G22
	if gv == gw {
		goto bR
	}
	X = k
	aF = b + 124
	K = 0
	aG = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	aH = Fn5509(m, X, aF, aG)
	a = m.M
	if K == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if aH != 0 {
		goto bS
	}
	g = k
	h = d
	i = 521
	goto a
bO:
	gn = m.Env.PyObject_GetItem(m, j, dm)
	a = m.M
	F = gn
	goto bP
as:
	if dp == 0 {
		goto bT
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if gr != 0 {
		gs = Fn5520(m, o, F)
		a = m.M
		k = gs
		goto at
	}
bT:
	gt = Fn5521(m, o, F)
	a = m.M
	k = gt
	goto at
bR:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dx + 1
bU:
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy + 1
bV:
	bc = 2
	bd = b + 120
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		X = ar
		aF = bd
		K = as
		aG = bc
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		X = ar
		aF = bd
		K = as
		aG = bc
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	X = ar
	aF = bd
	K = as
	aG = bc
	goto z
bS:
	gx = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < dF {
		Y = k
		v = aH
		Z = d
		goto f
	}
	gy = m.G5
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = dG
	if dG != 0 {
		Y = k
		v = aH
		Z = d
		goto f
	}
	gz = m.G5
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
	Y = k
	v = aH
	Z = d
	goto f
aX:
	gB = m.G24
	if be != gB {
		goto bW
	}
	gC = m.G24
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+44))
	gE = m.T0[gD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aI = gE
ax:
	if aI != 0 {
		aa = aI
		goto s
	}
	g = 0
	h = d
	i = 523
	goto a
bW:
	gF = m.G23
	if be == gF {
		gG = m.G23
		gH = *(*int32)(unsafe.Add(a, uint32(gG)+44))
		gI = m.T0[gH].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aI = gI
		goto ax
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[94])))
	gL = m.Env.PyObject_Format(m, j, gK)
	a = m.M
	aI = gL
	goto ax
aU:
	dK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dK {
		goto ay
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dL
	if dL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	gP = m.G13
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	au = Fn5509(m, gQ, b+124, -2147483647)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	aJ = 523
	if au == 0 {
		g = dM
		h = d
		i = aJ
		goto a
	}
	af = 0
	Fn5551(m, au, af, af, af)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		g = af
		h = d
		i = aJ
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dQ
	if dQ != 0 {
		g = af
		h = d
		i = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	g = af
	h = d
	i = aJ
	goto a
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, do, c, d, ag, dp, ah, Z, aa, ai, ab, aj, dq, dr, ak, Q int32
	var al, ac, ds, R, dt, du, dv, S, am, an, T, ao, ad, ae, ap, U int32
	var aq, K, dw, ar, b, dx, as, dy, I, dz, at, au, av, dA, dB, dC int32
	var dD, aw, ax, dE, dF, dG, dH, ay, dI, dJ, az, i, dK, aA, dL, aB int32
	var dM, dN, aC, aD, aE, dO, dP, dQ, dR, aF, dS, dT, aG, j, dU, aH int32
	var dV, aI, dW, dX, aJ, aK, aL, dY, aM, dZ, aN, d0, d1, J, aO, aP int32
	var aQ, d2, d3, af, aR, d4, d5, aS, aT, aU, h, d6, aV, d7, aW, aX int32
	var k, aY, aZ, d8, a0, d9, a1, ea, eb, a2, a3, a4, ec, ed, ee, ef int32
	var a5, eg, eh, a6, a7, L, N, a8, a9, ei, ej, l, ek, ba, el, bb int32
	var em, en, bc, bd, be, eo, ep, eq, er, bf, es, et, bg, n, eu, bh int32
	var ev, bi, ew, ex, bj, bk, bl, ey, ez, eA, eB, bm, eC, eD, bn, o int32
	var eE, bo, eF, bp, eG, eH, bq, br, bs, eI, eJ, eK, eL, bt, eM, eN int32
	var bu, p, eO, bv, eP, bw, eQ, eR, bx, by, bz, eS, eT, eU, eV, bA int32
	var eW, eX, bB, q, eY, bC, eZ, bD, e0, e1, bE, bF, bG, e2, e3, e4 int32
	var r, e5, bH, e6, bI, e7, e8, bJ, bK, bL, e9, fa, fb, s, fc, bM int32
	var fd, bN, fe, ff, bO, bP, bQ, fg, fh, fi, t, fj, bR, fk, bS, fl int32
	var fm, bT, bU, bV, fn, fo, fp, u, fq, bW, fr, bX, fs, ft, bY, bZ int32
	var b0, fu, fv, fw, v, fx, b1, fy, b2, fz, fA, b3, b4, b5, fB, fC int32
	var fD, w, fE, b6, fF, b7, fG, fH, b8, b9, ca, fI, fJ, fK, x, fL int32
	var cb, fM, cc, fN, fO, cd, ce, cf, fP, fQ, fR, y, fS, cg, fT, ch int32
	var fU, fV, ci, cj, ck, fW, fX, fY, z, fZ, cl, f0, cm, f1, f2, cn int32
	var co, cp, f3, f4, f5, A, f6, cq, f7, cr, f8, f9, cs, ct, cu, ga int32
	var gb, gc, B, gd, cv, ge, cw, gf, gg, cx, cy, cz, gh, gi, gj, C int32
	var gk, cA, gl, cB, gm, gn, cC, cD, cE, gp, gq, gr, D, gs, cF, gt int32
	var cG, gu, gv, cH, cI, cJ, gw, gx, gy, E, gz, cK, gA, cL, gB, gC int32
	var cM, cN, cO, gD, gE, gF, F, gG, cP, gH, cQ, gI, gJ, cR, cS, cT int32
	var gK, gL, gM, G, gN, cU, gO, cV, gP, gQ, cW, cX, cY, gR, gS, gT int32
	var H, gU, cZ, gV, c0, gW, gX, c1, c2, c3, gY, c4, gZ, c5, g0, g1 int32
	var c6, c7, c8, c9, f, g, da, db, e, dc, O, V, dd, de, W, df int32
	var dg, dh, di, X, dj, dk, dl, dm, dn, P int32
	var g2 int64
	_, _, _ = dv, dz, dC
	Y = 0
	do = m.G0
	c = do - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == Y {
		P = Y
		goto c
	}
	ag = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	g2 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 77019
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	at = I + 4536
X:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	if l2 < 1 {
		goto Y
	}
	au = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	if l2 < 1 {
		goto aa
	}
	av = I + 21106
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, I+104387, c)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if X == 0 {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dl {
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	dn = m.G1
	Fn8287(m, dn+75362, 151, dn+1665)
	a = m.M
	P = Y
c:
	m.G0 = c + 80
	return P
o:
	ax = 0
	if ax <= aw {
		goto ac
	}
	e = 152
a:
	dc = m.G1
	Fn8287(m, dc+75362, e, dc+1665)
	a = m.M
	O = ax
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dh {
		P = O
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		P = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = O
	goto c
ad:
	dD = m.Env.PyObject_SetAttr(m, b, ar, K)
	a = m.M
	aw = dD
	goto o
e:
	dw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[97])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if as == 0 {
		goto ad
	}
	dy = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, ar, K)
	a = m.M
	aw = dy
	goto o
k:
	switch l2 + -1 {
	case 0:
		ad = 0
		goto q
	case 1:
		goto ae
	default:
		goto V
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if S == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
l:
	dq = m.G1
	dr = Fn8405(m, l3, l1+l2<<2, c+56, d, c+72, l2, Z, dq+77019, 1)
	a = m.M
	if dr < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ak != 0 {
		ac = ak
		goto af
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	ac = Q
af:
	if l2 != 0 {
		K = ac
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ds != 0 {
		K = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 77019
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 5039
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 104795
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, R+104387, c+32)
	a = m.M
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	goto l
U:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ai + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto m
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ae
	if ad != 0 {
		K = ad
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	K = U
	goto e
ae:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	ad = T
	goto q
W:
	at = I + 5039
	goto X
Y:
	au = 1
	goto Z
aa:
	av = I + 104795
	goto ab
ac:
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[98])))
	dG = m.Env.PyDict_Pop(m, d, dF, c+56)
	a = m.M
	if dG != 0 {
		goto am
	}
	dH = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ay {
		goto an
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = ay + 1
an:
	dJ = m.G5
	i = dJ
ao:
	dK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[98])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if aB == 0 {
		goto ap
	}
	dM = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, i)
	a = m.M
	aC = dM
aq:
	if 0 <= aC {
		goto ar
	}
	L = 153
	N = i
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		e = L
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = L
	goto a
am:
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az != 0 {
		i = az
		goto ao
	}
	e = 153
	goto a
ap:
	dN = m.Env.PyObject_SetAttr(m, b, aA, i)
	a = m.M
	aC = dN
	goto aq
b:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		e = g
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto a
s:
	ek = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[102])))
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(el)+76))
	if bb == 0 {
		goto as
	}
	em = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, b, ba, l)
	a = m.M
	bc = em
at:
	if 0 <= bc {
		goto au
	}
	f = l
	g = 156
	goto b
av:
	ei = m.G51
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetObject(m, ej, aV)
	a = m.M
	e = aO
	goto a
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[99])))
	dQ = m.Env.PyDict_Pop(m, d, dP, c+56)
	a = m.M
	if dQ != 0 {
		goto aw
	}
	dR = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aF {
		goto ax
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF + 1
ax:
	dT = m.G5
	j = dT
ay:
	dU = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[99])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if aI == 0 {
		goto az
	}
	dW = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, j)
	a = m.M
	aJ = dW
aA:
	if 0 <= aJ {
		goto aB
	}
	L = 154
	N = j
	goto r
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aG != 0 {
		j = aG
		goto ay
	}
	e = 154
	goto a
az:
	dX = m.Env.PyObject_SetAttr(m, b, aH, j)
	a = m.M
	aJ = dX
	goto aA
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	dY = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[99])))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if aN == 0 {
		goto aC
	}
	d0 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	J = d0
aD:
	aO = 155
	if J == 0 {
		e = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	d2 = m.G5
	if J == d2 {
		goto aE
	}
	d3 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[100])))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		h = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[100])))
	h = d5
j:
	d6 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[101])))
	d7 = m.Env.PyDict_Pop(m, d, aV, c+56)
	a = m.M
	if d7 != 0 {
		goto aF
	}
	if h == 0 {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
aG:
	k = h
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	d8 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[101])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if a1 == 0 {
		goto aI
	}
	ea = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, b, a0, k)
	a = m.M
	a2 = ea
aJ:
	if 0 <= a2 {
		goto aK
	}
	f = k
	g = 155
	goto b
aC:
	d1 = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	J = d1
	goto aD
aE:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		h = aS
		goto j
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	h = aU
	goto j
aL:
	a7 = 155
	if h == 0 {
		e = a7
		goto a
	}
	L = a7
	N = h
	goto r
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aX == 0 {
		goto aL
	}
	k = aX
	goto aH
aI:
	eb = m.Env.PyObject_SetAttr(m, b, a0, k)
	a = m.M
	a2 = eb
	goto aJ
aK:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[102])))
	ee = m.Env.PyDict_Pop(m, d, ed, c+56)
	a = m.M
	if ee != 0 {
		goto aM
	}
	ef = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < a5 {
		goto aN
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = a5 + 1
aN:
	eh = m.G5
	l = eh
	goto s
aM:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a6 != 0 {
		l = a6
		goto s
	}
	e = 156
	goto a
as:
	en = m.Env.PyObject_SetAttr(m, b, ba, l)
	a = m.M
	bc = en
	goto at
au:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[103])))
	eq = m.Env.PyDict_Pop(m, d, ep, c+56)
	a = m.M
	if eq != 0 {
		goto aO
	}
	er = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bf {
		goto aP
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bf + 1
aP:
	et = m.G5
	n = et
aQ:
	eu = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[103])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if bi == 0 {
		goto aR
	}
	ew = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, b, bh, n)
	a = m.M
	bj = ew
aS:
	if 0 <= bj {
		goto aT
	}
	f = n
	g = 157
	goto b
aO:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bg != 0 {
		n = bg
		goto aQ
	}
	e = 157
	goto a
aR:
	ex = m.Env.PyObject_SetAttr(m, b, bh, n)
	a = m.M
	bj = ex
	goto aS
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[104])))
	eA = m.Env.PyDict_Pop(m, d, ez, c+56)
	a = m.M
	if eA != 0 {
		goto aU
	}
	eB = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bm {
		goto aV
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bm + 1
aV:
	eD = m.G5
	o = eD
aW:
	eE = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[104])))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eF)+76))
	if bp == 0 {
		goto aX
	}
	eG = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, b, bo, o)
	a = m.M
	bq = eG
aY:
	if 0 <= bq {
		goto aZ
	}
	f = o
	g = 158
	goto b
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bn != 0 {
		o = bn
		goto aW
	}
	e = 158
	goto a
aX:
	eH = m.Env.PyObject_SetAttr(m, b, bo, o)
	a = m.M
	bq = eH
	goto aY
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto A
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[105])))
	eK = m.Env.PyDict_Pop(m, d, eJ, c+56)
	a = m.M
	if eK != 0 {
		goto a0
	}
	eL = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bt {
		goto a1
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt + 1
a1:
	eN = m.G5
	p = eN
a2:
	eO = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[105])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bw == 0 {
		goto a3
	}
	eQ = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, b, bv, p)
	a = m.M
	bx = eQ
a4:
	if 0 <= bx {
		goto a5
	}
	f = p
	g = 159
	goto b
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bu != 0 {
		p = bu
		goto a2
	}
	e = 159
	goto a
a3:
	eR = m.Env.PyObject_SetAttr(m, b, bv, p)
	a = m.M
	bx = eR
	goto a4
a5:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[106])))
	eU = m.Env.PyDict_Pop(m, d, eT, c+56)
	a = m.M
	if eU != 0 {
		goto a6
	}
	eV = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bA {
		goto a7
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bA + 1
a7:
	eX = m.G5
	q = eX
a8:
	eY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[106])))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if bD == 0 {
		goto a9
	}
	e0 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, b, bC, q)
	a = m.M
	bE = e0
ba:
	if 0 <= bE {
		goto bb
	}
	f = q
	g = 160
	goto b
a6:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bB != 0 {
		q = bB
		goto a8
	}
	e = 160
	goto a
a9:
	e1 = m.Env.PyObject_SetAttr(m, b, bC, q)
	a = m.M
	bE = e1
	goto ba
bb:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[107])))
	e4 = m.G5
	r = Fn8420(m, d, e3, e4)
	a = m.M
	if r == 0 {
		e = 161
		goto a
	}
	e5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[107])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if bI == 0 {
		goto bc
	}
	e7 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, b, bH, r)
	a = m.M
	bJ = e7
bd:
	if 0 <= bJ {
		goto be
	}
	f = r
	g = 161
	goto b
bc:
	e8 = m.Env.PyObject_SetAttr(m, b, bH, r)
	a = m.M
	bJ = e8
	goto bd
be:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[108])))
	fb = m.G5
	s = Fn8420(m, d, fa, fb)
	a = m.M
	if s == 0 {
		e = 162
		goto a
	}
	fc = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[108])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if bN == 0 {
		goto bf
	}
	fe = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, b, bM, s)
	a = m.M
	bO = fe
bg:
	if 0 <= bO {
		goto bh
	}
	f = s
	g = 162
	goto b
bf:
	ff = m.Env.PyObject_SetAttr(m, b, bM, s)
	a = m.M
	bO = ff
	goto bg
bh:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[109])))
	fi = m.G5
	t = Fn8420(m, d, fh, fi)
	a = m.M
	if t == 0 {
		e = 163
		goto a
	}
	fj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[109])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if bS == 0 {
		goto bi
	}
	fl = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, b, bR, t)
	a = m.M
	bT = fl
bj:
	if 0 <= bT {
		goto bk
	}
	f = t
	g = 163
	goto b
bi:
	fm = m.Env.PyObject_SetAttr(m, b, bR, t)
	a = m.M
	bT = fm
	goto bj
bk:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto F
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[110])))
	fp = m.G5
	u = Fn8420(m, d, fo, fp)
	a = m.M
	if u == 0 {
		e = 164
		goto a
	}
	fq = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[110])))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if bX == 0 {
		goto bl
	}
	fs = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, u)
	a = m.M
	bY = fs
bm:
	if 0 <= bY {
		goto bn
	}
	f = u
	g = 164
	goto b
bl:
	ft = m.Env.PyObject_SetAttr(m, b, bW, u)
	a = m.M
	bY = ft
	goto bm
bn:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[111])))
	fw = m.G5
	v = Fn8420(m, d, fv, fw)
	a = m.M
	if v == 0 {
		e = 165
		goto a
	}
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[111])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if b2 == 0 {
		goto bo
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b, b1, v)
	a = m.M
	b3 = fz
bp:
	if 0 <= b3 {
		goto bq
	}
	f = v
	g = 165
	goto b
bo:
	fA = m.Env.PyObject_SetAttr(m, b, b1, v)
	a = m.M
	b3 = fA
	goto bp
bq:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto H
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[112])))
	fD = m.G5
	w = Fn8420(m, d, fC, fD)
	a = m.M
	if w == 0 {
		e = 166
		goto a
	}
	fE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[112])))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fF)+76))
	if b7 == 0 {
		goto br
	}
	fG = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b, b6, w)
	a = m.M
	b8 = fG
bs:
	if 0 <= b8 {
		goto bt
	}
	f = w
	g = 166
	goto b
br:
	fH = m.Env.PyObject_SetAttr(m, b, b6, w)
	a = m.M
	b8 = fH
	goto bs
bt:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[113])))
	fK = m.G5
	x = Fn8420(m, d, fJ, fK)
	a = m.M
	if x == 0 {
		e = 167
		goto a
	}
	fL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[113])))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fM)+76))
	if cc == 0 {
		goto bu
	}
	fN = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, b, cb, x)
	a = m.M
	cd = fN
bv:
	if 0 <= cd {
		goto bw
	}
	f = x
	g = 167
	goto b
bu:
	fO = m.Env.PyObject_SetAttr(m, b, cb, x)
	a = m.M
	cd = fO
	goto bv
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[114])))
	fR = m.G5
	y = Fn8420(m, d, fQ, fR)
	a = m.M
	if y == 0 {
		e = 168
		goto a
	}
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[114])))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if ch == 0 {
		goto bx
	}
	fU = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, y)
	a = m.M
	ci = fU
by:
	if 0 <= ci {
		goto bz
	}
	f = y
	g = 168
	goto b
bx:
	fV = m.Env.PyObject_SetAttr(m, b, cg, y)
	a = m.M
	ci = fV
	goto by
bz:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto K
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[115])))
	fY = m.G5
	z = Fn8420(m, d, fX, fY)
	a = m.M
	if z == 0 {
		e = 169
		goto a
	}
	fZ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[115])))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if cm == 0 {
		goto bA
	}
	f1 = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, b, cl, z)
	a = m.M
	cn = f1
bB:
	if 0 <= cn {
		goto bC
	}
	f = z
	g = 169
	goto b
bA:
	f2 = m.Env.PyObject_SetAttr(m, b, cl, z)
	a = m.M
	cn = f2
	goto bB
bC:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto L
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[116])))
	f5 = m.G5
	A = Fn8420(m, d, f4, f5)
	a = m.M
	if A == 0 {
		e = 170
		goto a
	}
	f6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[116])))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if cr == 0 {
		goto bD
	}
	f8 = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, b, cq, A)
	a = m.M
	cs = f8
bE:
	if 0 <= cs {
		goto bF
	}
	f = A
	g = 170
	goto b
bD:
	f9 = m.Env.PyObject_SetAttr(m, b, cq, A)
	a = m.M
	cs = f9
	goto bE
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[117])))
	gc = m.G5
	B = Fn8420(m, d, gb, gc)
	a = m.M
	if B == 0 {
		e = 171
		goto a
	}
	gd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[117])))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ge)+76))
	if cw == 0 {
		goto bG
	}
	gf = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, b, cv, B)
	a = m.M
	cx = gf
bH:
	if 0 <= cx {
		goto bI
	}
	f = B
	g = 171
	goto b
bG:
	gg = m.Env.PyObject_SetAttr(m, b, cv, B)
	a = m.M
	cx = gg
	goto bH
bI:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[118])))
	gj = m.G5
	C = Fn8420(m, d, gi, gj)
	a = m.M
	if C == 0 {
		e = 172
		goto a
	}
	gk = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[118])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gl)+76))
	if cB == 0 {
		goto bJ
	}
	gm = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, C)
	a = m.M
	cC = gm
bK:
	if 0 <= cC {
		goto bL
	}
	f = C
	g = 172
	goto b
bJ:
	gn = m.Env.PyObject_SetAttr(m, b, cA, C)
	a = m.M
	cC = gn
	goto bK
bL:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[119])))
	gr = m.G5
	D = Fn8420(m, d, gq, gr)
	a = m.M
	if D == 0 {
		e = 173
		goto a
	}
	gs = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[119])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if cG == 0 {
		goto bM
	}
	gu = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, b, cF, D)
	a = m.M
	cH = gu
bN:
	if 0 <= cH {
		goto bO
	}
	f = D
	g = 173
	goto b
bM:
	gv = m.Env.PyObject_SetAttr(m, b, cF, D)
	a = m.M
	cH = gv
	goto bN
bO:
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto P
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[120])))
	gy = m.G12
	E = Fn8420(m, d, gx, gy)
	a = m.M
	if E == 0 {
		e = 174
		goto a
	}
	gz = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[120])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cL == 0 {
		goto bP
	}
	gB = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, b, cK, E)
	a = m.M
	cM = gB
bQ:
	if 0 <= cM {
		goto bR
	}
	f = E
	g = 174
	goto b
bP:
	gC = m.Env.PyObject_SetAttr(m, b, cK, E)
	a = m.M
	cM = gC
	goto bQ
bR:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[121])))
	gF = m.G5
	F = Fn8420(m, d, gE, gF)
	a = m.M
	if F == 0 {
		e = 175
		goto a
	}
	gG = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[121])))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if cQ == 0 {
		goto bS
	}
	gI = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, b, cP, F)
	a = m.M
	cR = gI
bT:
	if 0 <= cR {
		goto bU
	}
	f = F
	g = 175
	goto b
bS:
	gJ = m.Env.PyObject_SetAttr(m, b, cP, F)
	a = m.M
	cR = gJ
	goto bT
bU:
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto R
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[122])))
	gM = m.G5
	G = Fn8420(m, d, gL, gM)
	a = m.M
	if G == 0 {
		e = 176
		goto a
	}
	gN = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[122])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if cV == 0 {
		goto bV
	}
	gP = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, b, cU, G)
	a = m.M
	cW = gP
bW:
	if 0 <= cW {
		goto bX
	}
	f = G
	g = 176
	goto b
bV:
	gQ = m.Env.PyObject_SetAttr(m, b, cU, G)
	a = m.M
	cW = gQ
	goto bW
bX:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[123])))
	gT = m.G12
	H = Fn8420(m, d, gS, gT)
	a = m.M
	if H == 0 {
		e = 177
		goto a
	}
	gU = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[123])))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gV)+76))
	if c0 == 0 {
		goto bY
	}
	gW = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, b, cZ, H)
	a = m.M
	c1 = gW
bZ:
	if 0 <= c1 {
		goto b0
	}
	f = H
	g = 177
	goto b
bY:
	gX = m.Env.PyObject_SetAttr(m, b, cZ, H)
	a = m.M
	c1 = gX
	goto bZ
b0:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	gY = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[124])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if c5 == 0 {
		goto b1
	}
	g0 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, b, c4, d)
	a = m.M
	c6 = g0
b2:
	if 0 <= c6 {
		goto b3
	}
	e = 178
	goto a
b1:
	g1 = m.Env.PyObject_SetAttr(m, b, c4, d)
	a = m.M
	c6 = g1
	goto b2
b3:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		O = c7
		goto p
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	O = c9
	goto p
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eN, b, aj, eO, ak, bM, aU, bN, aV, bO, aW, bP, aX, bQ, aY, bR int32
	var aZ, bS, a0, eP, eQ, a1, bT, a2, bU, a3, bV, a4, bW, a5, bX, a6 int32
	var bY, al, eR, eS, eT, a7, eU, eV, bZ, a8, b0, a9, eW, b1, b2, ba int32
	var H, I, eX, eY, eZ, e0, b3, O, e1, e2, e3, am, P, J, b4, b5 int32
	var e4, e5, b6, b7, an, e6, b8, b9, f, bb, i, c, j, e7, e8, ca int32
	var e9, bc, cb, bd, cc, be, cd, ao, bf, ce, fa, fb, fc, cf, cg, ap int32
	var ch, fd, ci, fe, ff, d, Q, cj, ck, x, fg, bg, y, fh, cl, bh int32
	var cm, bi, cn, fi, z, g, h, co, fj, cp, fk, cq, fl, fm, A, fn int32
	var fo, bj, R, cr, cs, bk, bl, ct, cu, q, aq, ar, as, cv, K, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var at, cN, cO, cP, cQ, cR, cS, au, fp, L, B, r, fq, cT, fr, fs int32
	var ft, fu, fv, bm, cU, bn, cV, fw, cW, bo, cX, fx, fy, bp, fz, bq int32
	var av, fA, C, s, fB, cY, fC, fD, fE, fF, fG, br, cZ, bs, c0, fH int32
	var c1, bt, c2, fI, fJ, bu, fK, bv, c3, fL, D, t, fM, c4, fN, fO int32
	var fP, fQ, fR, bw, c5, bx, c6, fS, c7, by, c8, fT, fU, bz, c9, k int32
	var da, db, fV, bA, fW, S, dc, dd, fX, fY, fZ, de, l, f0, f1, T int32
	var U, df, dg, bB, bC, dh, di, u, E, aw, ax, dj, V, dk, dl, dm int32
	var dn, F, do, dp, dq, bD, dr, ds, bE, dt, du, bF, dv, dw, dx, dy int32
	var dz, ay, dA, dB, dC, dD, dE, dF, f2, bG, dG, dH, v, dI, n, bH int32
	var f3, dJ, dK, bI, dL, W, dM, bJ, dN, X, Y, dO, dP, dQ, dR, az int32
	var dS, dT, dU, dV, dW, dX, N, aA, aB, f4, f5, aC, dY, dZ, d0, d1 int32
	var d2, d3, bK, G, d4, aD, d5, d6, d7, d8, d9, ea, Z, aa, ab, ac int32
	var eb, ec, ad, ae, af, aE, ed, ee, aF, ef, eg, aG, eh, ei, ej, o int32
	var w, e, p, ek, el, em, en, aH, eo, ep, aI, eq, er, aJ, es, et int32
	var aK, eu, ev, aL, ew, ex, aM, ey, ez, ag, aN, f6, f7, f8, aO, eA int32
	var eB, aP, eC, eD, aQ, eE, eF, aR, eG, eH, aS, eI, eJ, aT, eK, eL int32
	var eM, ah, ai int32
	var bL, f9, ga, gb int64
	_, _, _ = eT, f5, f8
	eN = m.G0
	b = eN - 144
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	aj = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
	f9 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
	if l3 == 0 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto aa
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 12198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21106
	eR = m.G13
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, al+104387, b)
	a = m.M
g:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aP == 0 {
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		goto q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ == 0 {
		goto r
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == 0 {
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto s
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == 0 {
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eK {
		goto u
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	eM = m.G1
	Fn8287(m, eM+12168, 1149, eM+1665)
	a = m.M
	ah = b
	ai = 0
h:
	m.G0 = ah + 144
	return ai
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aO == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eA {
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eB
	if eB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 12198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 21106
	f6 = m.G13
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, aN+104387, b+32)
	a = m.M
	goto f
aE:
	ag = I + 2
	goto d
aF:
	ag = I + 3
	goto d
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b4 + 1
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e4 = m.G37
	if b5 == e4 {
		goto aH
	}
	e5 = m.G32
	if b5 != e5 {
		goto aI
	}
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		b7 = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b6 + 1
	b7 = 0
aJ:
	b9 = 0
	f = O
	bb = b7
aK:
	i = 0
	c = P
	j = b9
j:
	if bb != 0 {
		goto aL
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = m.G37
	ca = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e7 != e8 {
		goto aM
	}
	if ca <= j {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e9+j<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cb < 1073741824 {
		be = bc
		cd = cb
		goto ag
	}
	ao = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	d = ao
	Q = j + 1
aN:
	if i == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(x)+92))
	bg = fg
aO:
	y = *(*int32)(unsafe.Add(a, uint32(bg)))
	if y == 0 {
		goto aP
	}
	fh = m.G5
	if y != fh {
		goto aQ
	}
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cl != 0 {
		bg = cl
		goto aO
	}
	bh = 0
	z = bh
	g = bh
	h = bh
aR:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	fj = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[129])))
	fk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cq == 0 {
		goto aT
	}
	fl = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, am, cp)
	a = m.M
	A = fl
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	if A == 0 {
		goto aV
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = m.G22
	if fn == fo {
		goto aW
	}
	q = 0
	aq = -2147483643
	ar = b + 64 | 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cv = 0
	K = Fn8274(m, as, ar, aq, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if q == cv {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	if K == cC {
		goto aX
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if g == cF {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if h == 0 {
		i = d
		c = K
		j = Q
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		i = d
		c = K
		j = Q
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		i = d
		c = K
		j = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	c = K
	j = Q
	goto j
al:
	bZ = (2 - l2) & 3
	if bZ == 0 {
		ba = l2
		goto aY
	}
	a8 = b + 96 + l2<<2
	b0 = bZ
	a9 = l2
aZ:
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eW == 0 {
		ag = a9
		goto d
	}
	b1 = a9 + 1
	b2 = b0 + -1
	if b2 != 0 {
		a8 = a8 + 4
		b0 = b2
		a9 = b1
		goto aZ
	}
	ba = b1
aY:
	if uint32(l2+-3) < 3 {
		goto i
	}
	H = b + 96 + ba<<2
	I = ba
a0:
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if eX == 0 {
		ag = I
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if eY != 0 {
		goto a1
	}
	ag = I + 1
	goto d
aB:
	a7 = 0
	eU = m.G1
	eV = Fn8405(m, l3, bM, b+64, a7, b+96, l2, ak, eU+12198, a7)
	a = m.M
	if eV < a7 {
		goto f
	}
	goto al
aa:
	if l2 != 6 {
		goto aD
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	goto i
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bS {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bS + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = 0
	eP = m.G1
	eQ = Fn8405(m, l3, bM, b+64, a0, b+96, l2, ak, eP+12198, a0)
	a = m.M
	if eQ < a0 {
		goto f
	}
	if 5 < uint32(l2) {
		goto i
	}
	goto al
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto ab
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bQ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bQ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto ac
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto ad
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	goto ae
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	goto af
a1:
	eZ = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eZ == 0 {
		goto aE
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if e0 == 0 {
		goto aF
	}
	b3 = I + 4
	if b3 != 6 {
		H = H + 16
		I = b3
		goto a0
	}
	goto i
c:
	if o == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto am
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	if en != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aH == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		goto B
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ep
	if ep != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aI == 0 {
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eq {
		goto C
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if aJ == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if aK == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aL == 0 {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if aM == 0 {
		ah = e
		ai = p
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ey {
		ah = e
		ai = p
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez
	if ez != 0 {
		ah = e
		ai = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ah = e
	ai = p
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF == 0 {
		goto H
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto H
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	ej = m.G1
	Fn8287(m, ej+12168, af, ej+1665)
	a = m.M
	o = ad
	w = ae
	e = b
	p = 0
	goto c
J:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		ad = Z
		ae = aa
		af = ac
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		ad = Z
		ae = aa
		af = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ad = Z
	ae = aa
	af = ac
	goto e
aI:
	an = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if an == 0 {
		ad = 0
		ae = P
		af = 1152
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	if b8 != 0 {
		b9 = -1
		f = an
		bb = b8
		goto aK
	}
	Z = 0
	aa = P
	ab = an
	ac = 1152
	goto J
l:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cS
	au = *(*int32)(unsafe.Add(a, uint32(x)+88))
	fp = m.G26
	L = 1154
	if au == cS {
		G = L
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = *(*int32)(unsafe.Add(a, uint32(fp)))
	if B == r {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fq)+84))
	if cT&67108864 == 0 {
		goto be
	}
	fr = Fn8443(m, B, r)
	a = m.M
	bp = fr
an:
	if bp != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bq = fz
bf:
	if bq == 0 {
		G = L
		goto b
	}
	av = bq
bg:
	fA = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(av)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fA)))
	if C == s {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fB)+84))
	if cY&67108864 == 0 {
		goto bh
	}
	fC = Fn8443(m, C, s)
	a = m.M
	bu = fC
ao:
	if bu != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bv = fK
bi:
	if bv == 0 {
		G = L
		goto b
	}
	c3 = bv
bj:
	fL = m.G52
	D = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fL)))
	if D == t {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if c4&67108864 == 0 {
		goto bk
	}
	fN = Fn8443(m, D, t)
	a = m.M
	bz = fN
ap:
	if bz == 0 {
		G = L
		goto b
	}
a:
	c9 = m.G1
	Fn8287(m, c9+12168, 1154, c9+1665)
	a = m.M
	Fn8433(m, x, b+140, b+136, b+132)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = da + 1
bl:
	db = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[130])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[131])))
	fW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bA, fW)
	a = m.M
	if S == 0 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		l = S
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dc + 1
	l = S
aq:
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G22
	if f0 == f1 {
		goto bn
	}
	u = 0
	E = l
	aw = -2147483646
	ax = b + 68
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dj = 0
	V = Fn8274(m, E, ax, aw, dj)
	a = m.M
	if u == dj {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto ar
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	if V == 0 {
		goto M
	}
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F == 0 {
		goto bo
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = c
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto as
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dt = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dt {
		goto au
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = du
	if du != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto aw
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dz = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = z
	if ay == 0 {
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto N
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto O
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if h != 0 {
		goto bq
	}
	o = d
	w = c
	e = b
	p = F
	goto c
aX:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cR
	goto l
aV:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cM
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if at == cM {
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cO
	if cO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto l
k:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto ax
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap != 0 {
		goto br
	}
	ad = i
	ae = c
	af = 1157
	goto e
aL:
	bf = m.T0[bb].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	if bf != 0 {
		d = bf
		Q = j
		goto aN
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto k
	}
	fa = m.G27
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = Fn8311(m, ce, fb)
	a = m.M
	if fc != 0 {
		goto bs
	}
	Z = i
	aa = c
	ab = f
	ac = 1152
	goto J
ag:
	*(*int32)(unsafe.Add(a, uint32(be))) = cd + 1
	ao = be
	goto ah
aM:
	if ca <= j {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+16+j<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		ao = bd
		goto ah
	}
	be = bd
	cd = cc
	goto ag
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
br:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = c
	fd = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ci {
		goto bu
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = ci + 1
bu:
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ff
	o = i
	w = c
	e = b
	p = ap
	goto c
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cm + 1
bv:
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bw:
	fi = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	g = bi
	h = fi
	goto aR
aT:
	fm = m.Env.PyObject_GetAttr(m, am, cp)
	a = m.M
	A = fm
	goto aU
aW:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cs + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = 6
	bl = b + 64
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		q = R
		aq = bk
		ar = bl
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		q = R
		aq = bk
		ar = bl
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = R
	aq = bk
	ar = bl
	goto w
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = z
	if aD == 0 {
		goto Q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto S
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	Z = d
	aa = c
	ab = f
	ac = G
	goto J
be:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+84))
	if -1 < ft {
		goto m
	}
	if -1 < cT {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fu&1073741824 == 0 {
		goto m
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if fv&64 == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bm == 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if cU < 1 {
		av = au
		goto bg
	}
	bn = bm + 16
	cV = cU
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fw == r {
		goto a
	}
	cW = cV + -1
	if cW == 0 {
		bq = au
		goto bf
	}
	bn = bn + 4
	cV = cW
	goto bA
m:
	fy = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	bp = fy
	goto an
bz:
	bo = B
bB:
	if bo == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cX != r {
		bo = cX
		goto bB
	}
	goto a
bC:
	fx = m.G19
	bp = base.B2i32(r == fx)
	goto an
bh:
	fD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if -1 < fE {
		goto n
	}
	if -1 < cY {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fF&1073741824 == 0 {
		goto n
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fG&64 == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if br == 0 {
		goto bD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if cZ < 1 {
		c3 = av
		goto bj
	}
	bs = br + 16
	c0 = cZ
bE:
	fH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fH == s {
		goto a
	}
	c1 = c0 + -1
	if c1 == 0 {
		bv = av
		goto bi
	}
	bs = bs + 4
	c0 = c1
	goto bE
n:
	fJ = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	bu = fJ
	goto ao
bD:
	bt = C
bF:
	if bt == 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if c2 != s {
		bt = c2
		goto bF
	}
	goto a
bG:
	fI = m.G19
	bu = base.B2i32(s == fI)
	goto ao
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto o
	}
	if -1 < c4 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fQ&1073741824 == 0 {
		goto o
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fR&64 == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bw == 0 {
		goto bH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if c5 < 1 {
		G = L
		goto b
	}
	bx = bw + 16
	c6 = c5
bI:
	fS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fS == t {
		goto a
	}
	c7 = c6 + -1
	if c7 == 0 {
		G = L
		goto b
	}
	bx = bx + 4
	c6 = c7
	goto bI
o:
	fU = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	bz = fU
	goto ap
bH:
	by = D
bJ:
	if by == 0 {
		goto bK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if c8 != t {
		by = c8
		goto bJ
	}
	goto a
bK:
	fT = m.G19
	bz = base.B2i32(t == fT)
	goto ap
p:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+92))
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(dI))) = bH
	if n == bH {
		goto bL
	}
	f3 = m.G5
	if n != f3 {
		goto bM
	}
bL:
	if n == 0 {
		goto T
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	dN = 0
	X = dN
	Y = dN
	dO = bH
bN:
	Fn8433(m, v, b+128, b+124, b+120)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(v)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dO
	if az == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	if Y == 0 {
		goto V
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dU {
		goto V
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if X == 0 {
		goto W
	}
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto W
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto az
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if f4 == N {
		goto az
	}
	f5 = m.Env.PyException_SetTraceback(m, aB, N)
	a = m.M
az:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aB
	if aC == 0 {
		goto X
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto X
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	if aA == 0 {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto Y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	if N == 0 {
		goto Z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	G = 1156
	goto b
bo:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dG {
		v = bG
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dH
	if dH != 0 {
		v = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	v = bG
	goto p
M:
	f2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v = f2
	goto p
bm:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bO
	}
	fX = m.G17
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dd, fY)
	a = m.M
	if fZ == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	de = Fn8290(m, bA)
	a = m.M
	if de == 0 {
		goto M
	}
	l = de
	goto aq
bn:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = df + 1
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
bQ:
	bB = 3
	bC = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dh {
		u = U
		E = T
		aw = bB
		ax = bC
		goto K
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		u = U
		E = T
		aw = bB
		ax = bC
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = U
	E = T
	aw = bB
	ax = bC
	goto K
bq:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(dE <= 1073741823) {
		o = d
		w = c
		e = b
		p = F
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		o = d
		w = c
		e = b
		p = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = d
	w = c
	e = b
	p = F
	goto c
bM:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dL {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL + 1
bR:
	W = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if W != 0 {
		goto bS
	}
	bJ = 0
aA:
	X = bJ
	Y = bI
	dO = n
	goto bN
bS:
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		bJ = W
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dM + 1
	bJ = W
	goto aA
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fp, b, aJ, fq, a9, fr, ba, bS, fs, ft, bT, fu, bU, fv, bV, bW int32
	var bX, fw, bY, fx, bZ, b0, b1, aK, b2, b3, b4, fy, b5, fz, b6, o int32
	var fA, b7, b8, fB, fC, fD, fE, fF, bb, fG, fH, fI, fJ, aL, fK, fL int32
	var fM, aM, fN, fO, fP, aN, b9, ca, aO, cb, cc, aP, cd, ce, aQ, cf int32
	var cg, aR, ch, ci, aS, cj, ck, cl, cm, bc, fQ, bd, fR, aj, cn, co int32
	var fS, fT, fU, cp, r, fV, fW, be, bf, cq, cr, cs, ct, cu, ak, P int32
	var cv, g, cw, cx, cy, cz, cA, fX, fY, cB, cC, aT, cD, fZ, cE, bg int32
	var cF, cG, al, f0, f1, f2, f3, bh, cH, cI, cJ, f4, f5, f6, aU, cK int32
	var bi, cL, bj, cM, cN, am, an, cO, cP, l, cQ, cR, f7, bk, D, ao int32
	var cS, f8, f9, bl, cT, cU, cV, cW, cX, n, c, cY, ga, bm, gb, ap int32
	var cZ, c0, gc, gd, ge, c1, s, gf, gg, bn, bo, c2, c3, c4, c5, c6 int32
	var aq, Q, c7, d, c8, c9, da, db, dc, gh, gi, gj, gk, dd, de, df int32
	var dg, dh, gl, gm, di, aV, dj, dk, dl, dm, gn, dn, gp, do, gq, dp int32
	var gr, gs, f, dq, gt, bp, gu, ar, dr, ds, gv, gw, gx, dt, p, gy int32
	var gz, gA, gB, du, dv, dw, dx, bq, t, as, q, gC, gD, br, bs, dy int32
	var dz, dA, dB, R, dC, dD, E, gE, F, dE, e, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, bt, dN, dO, dP, dQ, gF, gG, dR, dS, aW, dT, gH, bu int32
	var aX, dU, gI, dV, bv, dW, dX, at, gJ, gK, gL, gM, dY, dZ, d0, gN int32
	var gO, gP, aY, d1, aZ, d2, bw, d3, d4, d5, d6, bx, au, av, aw, d7 int32
	var d8, k, d9, ea, gQ, gR, a0, S, eb, gS, T, gT, ax, gU, gV, ec int32
	var ed, ee, ef, eg, eh, i, h, j, gW, gX, ei, ay, ej, ek, el, em int32
	var gY, gZ, a1, en, eo, ep, eq, az, er, es, et, aA, by, bz, bA, eu int32
	var ev, g0, g1, g2, g3, g4, bB, bC, bD, bE, ew, ex, ey, U, V, W int32
	var X, Y, Z, aa, ab, ez, eA, eB, eC, eD, eE, bF, bG, bH, bI, eF int32
	var ac, ad, ae, af, ag, ah, eG, eH, eI, eJ, g5, eK, eL, g6, g7, g8 int32
	var a2, v, w, x, y, z, A, B, eM, eN, eO, eP, eQ, eR, bJ, bK int32
	var eS, G, H, I, J, K, eT, eU, eV, eW, eX, eY, eZ, L, N, ai int32
	var O, e0, u, bL, bM, aB, bN, bO, bP, bQ, e1, e2, aC, aD, aE, aF int32
	var aG, aH, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, C, a3, fd, fe int32
	var a4, ff, fg, a5, fh, fi, a6, fj, fk, a7, fl, fm, a8, fn, fo, aI int32
	var bR, g9, ha, hb int64
	_, _, _, _, _, _, _, _, _, _ = fF, fJ, fM, fP, f3, f6, gM, gP, g4, g8
	fp = m.G0
	b = fp - 256
	m.G0 = b
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	aJ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fq
	g9 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hb
	if l3 == 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto b
	}
	if a9 == 0 {
		goto K
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 70241
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 104795
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aL+104387, b+16)
	a = m.M
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aO == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aP == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aQ == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aR == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aS == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	cl = m.G1
	Fn9234(m, cl+70222, 222, cl+2736)
	a = m.M
	aI = 0
h:
	m.G0 = b + 256
	return aI
aC:
	cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[137])))
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[138])))
	fR = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bd, fR)
	a = m.M
	if aj == 0 {
		goto aD
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cn {
		r = aj
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cn + 1
	r = aj
M:
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fW = m.G22
	if fV == fW {
		goto aE
	}
	cu = -2147483647
	ak = r
	P = 0
	cv = b + 228
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = P
	g = Fn9244(m, ak, cv, cu)
	a = m.M
	if P == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	if g == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fX = m.G32
	if cA == fX {
		goto aG
	}
	fY = m.G37
	if cA != fY {
		goto aH
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cB != 2 {
		al = cB
		goto O
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cD {
		cE = cC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cD + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = fZ
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cF <= 1073741823 {
		bj = bg
		cM = cF
		cN = aT
		goto P
	}
	am = bg
	an = aT
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		n = am
		c = an
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP == 0 {
		cV = am
		cW = an
		cX = g
		goto R
	}
	n = am
	c = an
i:
	cY = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[137])))
	bm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[139])))
	gb = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bm, gb)
	a = m.M
	if ap == 0 {
		goto aJ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		s = ap
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cZ + 1
	s = ap
S:
	gf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gg = m.G22
	if gf == gg {
		goto aK
	}
	c6 = b + 228
	aq = s
	Q = 0
	c7 = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Q
	d = Fn9244(m, aq, c6, c7)
	a = m.M
	if Q == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto u
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	dc = 0
	if d != 0 {
		goto aM
	}
	bF = 0
	bG = 250
	bH = dc
	bI = n
U:
	eF = 0
	ac = bF
	ad = bG
	ae = bH
	af = eF
	ag = eF
	ah = bI
c:
	eG = m.G1
	Fn9234(m, eG+70222, ad, eG+2736)
	a = m.M
	bL = 0
	bM = ac
	aB = c
	bN = ae
	bO = af
	bP = ag
	bQ = ah
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e1 {
		goto W
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e2
	if e2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	aC = bO
	aD = bM
	aE = bL
	aF = bN
	aG = bP
	aH = bQ
aN:
	if aH == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if aD == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aC == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if aG == 0 {
		C = aE
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		C = aE
		goto j
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		C = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	C = aE
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if a3 == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a4 == 0 {
		goto A
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ff {
		goto A
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fg
	if fg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a5 == 0 {
		goto B
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fh {
		goto B
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fi
	if fi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if a6 == 0 {
		goto C
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fj {
		goto C
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fk
	if fk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a7 == 0 {
		goto D
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fl {
		goto D
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm
	if fm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if a8 == 0 {
		aI = C
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fn {
		aI = C
		goto h
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fo
	if fo != 0 {
		aI = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aI = C
	goto h
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aN == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto g
aO:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 70241
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 104795
	fN = m.G13
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aM+104387, b+48)
	a = m.M
	goto b
K:
	if l2 != 1 {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 70241
	fG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, bb+91793, b)
	a = m.M
	goto b
L:
	fs = m.G1
	ft = Fn9374(m, l3, l1+l2<<2, b+224, b+192, l2, a9, fs+70241)
	a = m.M
	if ft < 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT != 0 {
		bW = bT
		goto aP
	}
	fu = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bU {
		goto aQ
	}
	fv = m.G12
	*(*int32)(unsafe.Add(a, uint32(fv))) = bU + 1
aQ:
	bV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = bV
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bX != 0 {
		b0 = bX
		goto aR
	}
	fw = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bY {
		goto aS
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bY + 1
aS:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bZ
	b0 = bZ
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if b1 != 0 {
		b3 = b1
		goto aT
	}
	aK = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	b3 = aK
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b4 != 0 {
		o = b4
		goto aV
	}
	fy = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < b5 {
		goto aW
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = b5 + 1
aW:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b6
	o = b6
aV:
	if l2 != 0 {
		goto aX
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fA == 0 {
		goto aO
	}
aX:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b7 != 0 {
		goto aC
	}
	b8 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 70241
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fC
	fD = m.G13
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, b8+91793, b+80)
	a = m.M
	goto b
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bS + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ba
	goto L
a:
	e0 = m.G1
	Fn9234(m, e0+70222, ai, e0+2736)
	a = m.M
	u = 0
	if N == u {
		aC = u
		aD = L
		aE = u
		aF = u
		aG = u
		aH = O
		goto aN
	}
	bL = u
	bM = L
	aB = N
	bN = u
	bO = u
	bP = u
	bQ = O
	goto V
X:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	L = eV
	N = eW
	ai = eY
	O = eZ
	goto a
d:
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		L = G
		N = H
		ai = J
		O = K
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		L = G
		N = H
		ai = J
		O = K
		goto a
	}
	eV = G
	eW = H
	eX = I
	eY = J
	eZ = K
	goto X
E:
	eS = 0
	G = eS
	H = bJ
	I = g
	J = bK
	K = eS
	goto d
e:
	if A == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if z == 0 {
		goto G
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto G
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if x == 0 {
		L = v
		N = w
		ai = y
		O = B
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		L = v
		N = w
		ai = y
		O = B
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR == 0 {
		eV = v
		eW = w
		eX = x
		eY = y
		eZ = B
		goto X
	}
	L = v
	N = w
	ai = y
	O = B
	goto a
Y:
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto Z
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	g5 = Fn9383(m)
	a = m.M
	if g5 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eH
	eK = m.G1
	if D != 0 {
		goto a0
	}
	eL = 21106
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eK + eL
	g6 = m.G26
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eK+41674, b+176)
	a = m.M
aZ:
	a2 = 0
	v = a2
	w = a2
	x = 0
	y = 248
	z = a2
	A = D
	B = a2
	goto e
aa:
	eE = 0
	bF = eE
	bG = 250
	bH = eE
	bI = n
	goto U
ab:
	eD = 0
	ac = d
	ad = eB
	ae = eD
	af = eC
	ag = eD
	ah = n
	goto c
ac:
	bF = d
	bG = 255
	bH = dc
	bI = f
	goto U
k:
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		v = V
		w = W
		x = X
		y = Y
		z = Z
		A = aa
		B = ab
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		v = V
		w = W
		x = X
		y = Y
		z = Z
		A = aa
		B = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = V
	w = W
	x = X
	y = Y
	z = Z
	A = aa
	B = ab
	goto e
ad:
	if dg != 0 {
		goto a2
	}
	f = n
H:
	dq = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[137])))
	bp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[140])))
	gu = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bp, gu)
	a = m.M
	if ar == 0 {
		goto a3
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		p = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr + 1
	p = ar
ae:
	gy = m.G12
	if o == gy {
		goto af
	}
	gz = m.G11
	if o == gz {
		goto af
	}
	gA = m.G5
	if o != gA {
		goto a4
	}
af:
	gB = m.G12
	dw = base.B2i32(o == gB)
a5:
	if dw == 0 {
		goto a6
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dx {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dx + 1
	q = o
f:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G22
	if gC == gD {
		goto a7
	}
	R = p
	dC = b + 224 | 4
	dD = -2147483647
	E = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	gE = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[141])))
	if F != 0 {
		goto a9
	}
	dN = R
	dO = q
	dP = E
ba:
	bB = dN
	bC = 0
	bD = dO
	bE = dP
bb:
	ew = 255
	if bB == 0 {
		v = d
		w = c
		x = bC
		y = ew
		z = bD
		A = bE
		B = f
		goto e
	}
	U = bB
	V = d
	W = c
	X = bC
	Y = ew
	Z = bD
	aa = bE
	ab = f
	goto k
t:
	df = m.G1
	Fn9234(m, df+70222, 248, df+2736)
	a = m.M
	C = 0
	goto j
aD:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bc
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, co, fT)
	a = m.M
	if fU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cp = Fn9237(m, bd)
	a = m.M
	if cp == 0 {
		goto t
	}
	r = cp
	goto M
aE:
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cq + 1
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cr {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
be:
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	cu = 2
	ak = be
	P = bf
	cv = b + 224
	goto aF
R:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	n = cV
	c = cW
	goto i
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f7)+112))
	D = m.T0[bk].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if D != 0 {
		goto bg
	}
	eH = 0
	goto Y
ai:
	bJ = 0
	bK = 248
	goto E
aH:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto bf
	}
	goto ai
P:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM + 1
	am = bj
	an = cN
	goto Q
bh:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cK + 1
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cL {
		am = bi
		an = aU
		goto Q
	}
	bj = bi
	cM = cL
	cN = aU
	goto P
O:
	if al < 3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	f0 = m.G1
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+104471, b+144)
	a = m.M
	goto ai
aG:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cG == 2 {
		goto bh
	}
	al = cG
	goto O
bj:
	bh = 0
	cH = 248
	if al < bh {
		bJ = bh
		bK = cH
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	cI = m.G1
	if al == 1 {
		goto bk
	}
	cJ = 21106
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cI + cJ
	f4 = m.G26
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, cI+41674, b+160)
	a = m.M
	bJ = bh
	bK = cH
	goto E
bk:
	cJ = 104795
	goto bl
bg:
	ao = m.T0[bk].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ao == 0 {
		eH = 1
		goto Y
	}
	cS = 0
	f8 = m.T0[bk].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	f9 = Fn9381(m, f8, 2)
	a = m.M
	if !(cS <= f9) {
		bl = 0
		U = ao
		V = bl
		W = bl
		X = cS
		Y = 248
		Z = l
		aa = D
		ab = bl
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		n = ao
		c = D
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		n = ao
		c = D
		goto i
	}
	cV = ao
	cW = D
	cX = l
	goto R
aJ:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bm
	}
	gc = m.G17
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, c0, gd)
	a = m.M
	if ge == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c1 = Fn9237(m, bm)
	a = m.M
	if c1 == 0 {
		goto aa
	}
	s = c1
	goto S
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c2 + 1
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c3 + 1
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	c6 = b + 224
	aq = bn
	Q = bo
	c7 = 2
	goto aL
aM:
	gh = m.G12
	if d == gh {
		goto ak
	}
	gi = m.G11
	if d == gi {
		goto ak
	}
	gj = m.G5
	if d != gj {
		goto bp
	}
ak:
	gk = m.G12
	dg = base.B2i32(d == gk)
	goto ad
bp:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dd <= de {
		dg = de
		goto ad
	}
	eB = 251
	eC = dd
	goto ab
a2:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	di = 0
	aV = m.Env.PyObject_VectorcallMethod(m, gm, b+224, int32(-2147483646), di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aV == 0 {
		eB = 252
		eC = di
		goto ab
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	gn = m.G12
	dn = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < dn {
		goto br
	}
	gp = m.G12
	*(*int32)(unsafe.Add(a, uint32(gp))) = dn + 1
br:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = m.G12
	if 1073741823 < do {
		f = gq
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	gr = m.G12
	if dp != 0 {
		f = gr
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	gs = m.G12
	f = gs
	goto H
a3:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bs
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ds, gw)
	a = m.M
	if gx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dt = Fn9237(m, bp)
	a = m.M
	if dt == 0 {
		goto ac
	}
	p = dt
	goto ae
an:
	ey = 0
	U = p
	V = d
	W = c
	X = ex
	Y = 262
	Z = ey
	aa = ey
	ab = f
	goto k
a4:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dv < du {
		ex = du
		goto an
	}
	dw = dv
	goto a5
a6:
	bq = 0
	t = m.Env.PySet_New(m, bq)
	a = m.M
	if t == bq {
		ex = bq
		goto an
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		q = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	if as == 1073741823 {
		q = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		q = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = t
	goto f
a7:
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dy + 1
bt:
	dz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dz + 1
bu:
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	R = br
	dC = b + 224
	dD = 2
	E = bs
	goto a8
bv:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G32
	if dQ == gF {
		goto bw
	}
	gG = m.G37
	if dQ != gG {
		goto bx
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dR != 3 {
		at = dR
		goto ap
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dT {
		bu = dS
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dT + 1
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = gH
by:
	aX = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		dV = bu
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU + 1
	gI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dV = gI
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dW <= 1073741823 {
		d4 = dW
		d5 = aW
		d6 = aX
		bx = bv
		goto aq
	}
	au = aW
	av = aX
	aw = bv
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		i = au
		h = av
		j = aw
		goto l
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 == 0 {
		ee = e
		ef = au
		eg = av
		eh = aw
		goto as
	}
	i = au
	h = av
	j = aw
l:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[143])))
	ei = m.Env.PySequence_Contains(m, i, gX)
	a = m.M
	if 0 <= ei {
		goto bA
	}
	ac = d
	ad = 266
	ae = i
	af = h
	ag = j
	ah = f
	goto c
a9:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dE + 1
bB:
	e = m.Env.PyObject_Vectorcall(m, R, dC, dD, F)
	a = m.M
	if E == 0 {
		goto I
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto I
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	if dG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		goto au
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto av
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	if e != 0 {
		goto bv
	}
	bt = 0
	dN = bt
	dO = bt
	dP = bt
	goto ba
J:
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto aw
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	g0 = Fn9383(m)
	a = m.M
	if g0 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	g1 = m.G1
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+41674, b+128)
	a = m.M
bC:
	bB = S
	bC = bA
	bD = 0
	bE = 0
	goto bb
as:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	i = ef
	h = eg
	j = eh
	goto l
bx:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto bD
	}
	G = d
	H = c
	I = e
	J = 255
	K = f
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(bx))) = d4 + 1
	au = d5
	av = d6
	aw = bx
	goto ar
bE:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = d1 + 1
bF:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d2 + 1
bG:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= d3 {
		au = aY
		av = aZ
		aw = bw
		goto ar
	}
	d4 = d3
	d5 = aY
	d6 = aZ
	bx = bw
	goto aq
ap:
	if at < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	gJ = m.G1
	gK = m.G26
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+104471, b+96)
	a = m.M
	G = d
	H = c
	I = e
	J = 255
	K = f
	goto d
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dX == 3 {
		goto bE
	}
	at = dX
	goto ap
bH:
	dY = 255
	if at < 0 {
		G = d
		H = c
		I = e
		J = dY
		K = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	dZ = m.G1
	if at == 1 {
		goto bI
	}
	d0 = 21106
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ + d0
	gN = m.G26
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, dZ+41674, b+112)
	a = m.M
	G = d
	H = c
	I = e
	J = dY
	K = f
	goto d
bI:
	d0 = 104795
	goto bJ
bD:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	S = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if S == 0 {
		eb = 0
		by = eb
		bz = gQ + 21106
		bA = eb
		goto J
	}
	gS = m.G1
	T = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		by = 1
		bz = gS + 104795
		bA = 0
		goto J
	}
	gT = m.G1
	ax = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ax == 0 {
		by = 2
		bz = gT + 21106
		bA = T
		goto J
	}
	gU = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gV = Fn9381(m, gU, 3)
	a = m.M
	if !(0 <= gV) {
		U = S
		V = d
		W = c
		X = T
		Y = 255
		Z = ax
		aa = k
		ab = f
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		i = S
		h = T
		j = ax
		goto l
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ed
	if ed != 0 {
		i = S
		h = T
		j = ax
		goto l
	}
	ee = k
	ef = S
	eg = T
	eh = ax
	goto as
bA:
	if ei != 1 {
		goto bK
	}
	ay = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ay != 0 {
		goto bL
	}
	ac = d
	ad = 267
	ae = i
	af = h
	ag = j
	ah = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = j
	bL = aA
	bM = d
	aB = c
	bN = i
	bO = h
	bP = j
	bQ = f
	goto V
bK:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = em + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, gZ, b+224, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	if a1 != 0 {
		goto bN
	}
	ac = d
	ad = 269
	ae = i
	af = h
	ag = j
	ah = f
	goto c
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ej + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = i
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ek {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ek + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = h
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		aA = ay
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = el + 1
	aA = ay
	goto m
bN:
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
az:
	az = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if az == 0 {
		ac = d
		ad = 270
		ae = i
		af = h
		ag = j
		ah = f
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = c
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = es + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = h
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		aA = az
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = et + 1
	aA = az
	goto m
a0:
	eL = 104795
	goto a1
}
