//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p76"
	"unsafe"
)

func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dT, b, dU, aI, aJ, bf, aK, dV, dW, H, aB, dX, dY, dZ, aC int32
	var bg, aL, bh, d0, aM, d1, Z, bi, aD, d2, d3, d4, bj, bk, bl, d5 int32
	var d6, d7, bm, l, d8, d9, aN, aO, bn, bo, bp, bq, Q, aa, br, bs int32
	var c, bt, bu, bv, bw, ea, eb, bx, ec, by, ed, ee, aP, bz, u, ef int32
	var bA, eg, bB, eh, ei, e, bC, bD, ej, ab, ek, el, aQ, em, en, eo int32
	var bE, n, bF, ep, eq, er, es, et, aR, bG, bH, bI, eu, ac, bJ, bK int32
	var ev, ew, ex, aS, ey, ez, eA, eB, eC, eD, eE, R, bL, bM, bN, I int32
	var bO, eF, aT, eG, ad, bP, bQ, eH, eI, eJ, bR, J, bS, bT, bU, bV int32
	var bW, aU, S, bX, v, bY, bZ, eK, b0, eL, b1, eM, eN, f, b2, b3 int32
	var b4, eO, ae, eP, eQ, aV, eR, eS, eT, b5, o, eU, eV, eW, eX, eY int32
	var aW, b6, b7, b8, eZ, af, b9, ca, cb, e0, aX, e1, ag, cc, cd, e2 int32
	var e3, e4, ce, cf, i, aY, ah, w, cg, ch, ci, e5, e6, e7, e8, e9 int32
	var fa, fb, ai, cj, ck, fc, fd, aZ, a0, cl, cm, cn, co, aj, cp, T int32
	var cq, U, cr, cs, ct, cu, cv, cw, aE, fe, cx, cy, cz, x, ff, cA int32
	var fg, cB, fh, fi, g, cC, cD, fj, ak, fk, fl, a1, fm, fn, fo, cE int32
	var p, fp, fq, fr, fs, ft, a2, cF, cG, cH, fu, al, cI, cJ, fv, fw int32
	var cK, fx, cL, fy, fz, fA, fB, V, cM, cN, K, cO, fC, a3, fD, am int32
	var cP, cQ, fE, fF, fG, cR, L, cS, cT, cU, cV, cW, W, y, cX, cY int32
	var fH, cZ, fI, c0, fJ, fK, h, c1, c2, fL, an, fM, fN, a4, fO, fP int32
	var fQ, c3, q, fR, fS, fT, fU, fV, a5, c4, c5, c6, fW, ao, c7, c8 int32
	var c9, fX, a6, fY, ap, da, db, fZ, f0, f1, dc, j, N, dd, de, df int32
	var f2, f3, f4, f5, f6, f7, f8, aq, dg, dh, f9, ga, a7, a8, di, dj int32
	var dk, dl, X, dm, dn, ar, Y, do, dp, dq, dr, ds, dt, du, gb, dv int32
	var dw, dx, gc, dy, gd, dz, ge, gf, a9, ba, bb, dA, as, at, dB, r int32
	var k, s, t, dC, dD, bc, z, A, B, C, dE, dF, au, av, aw, bd int32
	var dG, D, E, F, G, dH, dI, O, ax, ay, dJ, dK, aF, aG, dL, dM int32
	var d, dN, az, dO, dP, P, aH, dQ, dR, dS, aA int32
	var gg int64
	_, _, _, _ = dZ, d4, e9, f6
	be = 0
	dT = m.G0
	b = dT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	dU = m.G1
	gg = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gg
	if l3 == be {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto e
	}
	if aI == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 69400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 106951
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aD+106331, b+32)
	a = m.M
e:
	dS = m.G1
	Fn780(m, dS+69361, 584, dS+2244)
	a = m.M
	aA = 0
i:
	m.G0 = b + 96
	return aA
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH == 0 {
		aA = P
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		aA = P
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		aA = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aA = P
	goto i
u:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		P = az
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		P = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = az
	goto j
a:
	dN = m.G1
	Fn780(m, dN+69361, d, dN+2244)
	a = m.M
	az = 0
	goto u
G:
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dL {
		d = aF
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM
	if dM != 0 {
		d = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aF
	goto a
k:
	if O == 0 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dJ {
		goto v
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dK
	if dK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if ay == 0 {
		d = ax
		goto a
	}
	aF = ax
	aG = ay
	goto G
f:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		O = D
		ax = F
		ay = G
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		O = D
		ax = F
		ay = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	O = D
	ax = F
	ay = G
	goto k
H:
	dG = 0
	D = dG
	E = I
	F = 592
	G = dG
	goto f
l:
	bd = 0
	if av == bd {
		O = au
		ax = aw
		ay = bd
		goto k
	}
	D = au
	E = av
	F = aw
	G = bd
	goto f
g:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		au = A
		av = B
		aw = C
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		au = A
		av = B
		aw = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	au = A
	av = B
	aw = C
	goto l
b:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bc = 0
	if r == bc {
		au = bc
		av = s
		aw = t
		goto l
	}
	z = r
	A = bc
	B = s
	C = t
	goto g
h:
	dB = 0
	r = dB
	k = as
	s = dB
	t = at
	goto b
c:
	x = Fn948(m, c, -1, 1)
	a = m.M
	if x != 0 {
		goto aB
	}
	d = 595
	goto a
J:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto c
w:
	aY = 594
	ah = 0
	w = Fn948(m, c, ah, ah)
	a = m.M
	if w != 0 {
		goto aC
	}
	z = i
	A = 0
	B = ah
	C = aY
	goto g
x:
	cf = m.G1
	Fn780(m, cf+69361, 586, cf+2244)
	a = m.M
	P = 0
	goto j
y:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aD
	}
	Q = 0
	aa = l
	br = b + 92
	bs = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	c = Fn772(m, aa, br, bs)
	a = m.M
	if Q == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	if c == 0 {
		goto x
	}
	ea = m.Env.PyObject_Size(m, c)
	a = m.M
	switch ea + 1 {
	case 0:
		d = 587
		goto a
	case 1:
		goto aF
	default:
	}
	bz = 0
	u = Fn948(m, c, bz, bz)
	a = m.M
	if u != 0 {
		goto aG
	}
	d = 589
	goto a
aH:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aI
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bl, d6)
	a = m.M
	if d7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bm = Fn783(m, aM)
	a = m.M
	if bm == 0 {
		goto x
	}
	l = bm
	goto y
aJ:
	if H == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
A:
	bh = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	aM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if Z == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		l = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
	l = Z
	goto y
E:
	if l2 != 1 {
		goto aA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aL = aC
	goto A
F:
	aK = 0
	dV = m.G1
	dW = Fn927(m, l3, l1+l2<<2, b+88, aK, b+84, l2, aI, dV+69400, aK)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dW < aK {
		goto aJ
	}
	if l2 != 0 {
		aL = H
		goto A
	}
	if H != 0 {
		aL = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 69400
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB + 106951
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, aB+106331, b+64)
	a = m.M
	goto e
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto F
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	Q = aO
	aa = aN
	br = b + 88
	bs = 2
	goto aE
aF:
	eb = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[3])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if by == 0 {
		goto aO
	}
	ed = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	aP = ed
aP:
	if aP != 0 {
		az = aP
		goto u
	}
	d = 588
	goto a
aO:
	ee = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	aP = ee
	goto aP
aG:
	ef = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[4])))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bB == 0 {
		goto aQ
	}
	eh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, u, bA)
	a = m.M
	e = eh
aR:
	if e != 0 {
		goto aS
	}
	as = u
	at = 589
	goto h
aQ:
	ei = m.Env.PyObject_GetAttr(m, u, bA)
	a = m.M
	e = ei
	goto aR
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	ej = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[5])))
	ek = m.G5
	if ab != ek {
		goto aT
	}
	el = m.G5
	if e != el {
		goto m
	}
	ac = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if ac == 0 {
		goto aU
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = m.G11
	ex = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[6])))
	if ev != ew {
		goto aV
	}
	ey = Fn1014(m, c, aS)
	a = m.M
	R = ey
O:
	if R != 0 {
		goto aW
	}
	d = 590
	goto a
aX:
	eu = m.Env.PyUnicode_Equal(m, e, ab)
	a = m.M
	ac = base.B2i32(eu != 0)
	goto n
m:
	bE = 589
	n = m.Env.PyObject_RichCompare(m, e, ab, int32(2))
	a = m.M
	if n != 0 {
		goto aY
	}
	bF = 0
	D = bF
	E = e
	F = bE
	G = bF
	goto f
aT:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G25
	if aQ == em {
		goto m
	}
	en = m.G27
	if aQ != en {
		goto aZ
	}
	if e != ab {
		goto m
	}
	ac = 1
	goto n
aZ:
	eo = m.G33
	if aQ != eo {
		goto m
	}
	if e != ab {
		goto aX
	}
	ac = 1
	goto n
aY:
	ep = m.G26
	if n == ep {
		goto P
	}
	eq = m.G14
	if n == eq {
		goto P
	}
	er = m.G5
	if n != er {
		goto a0
	}
P:
	es = m.G26
	aR = base.B2i32(n == es)
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bI = 0
	if bI <= aR {
		ac = aR
		goto n
	}
	D = 0
	E = e
	F = bE
	G = bI
	goto f
a0:
	et = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aR = et
	goto a1
aU:
	bN = 0
	I = Fn948(m, c, bN, bN)
	a = m.M
	if I != 0 {
		goto a2
	}
	d = 592
	goto a
aV:
	ez = m.G5
	if aS == ez {
		eA = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		eB = Fn1015(m, c, eA)
		a = m.M
		R = eB
		goto O
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	eE = m.Env.PyObject_VectorcallMethod(m, eD, b+88, int32(-2147483646), int32(0))
	a = m.M
	R = eE
	goto O
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM == 0 {
		cz = R
		goto J
	}
	goto c
a2:
	bO = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	aT = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[2])))
	eG = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aT, eG)
	a = m.M
	if ad == 0 {
		goto a3
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		J = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bP + 1
	J = ad
R:
	bS = m.Env.PyObject_IsInstance(m, I, J)
	a = m.M
	if bS != -1 {
		goto a4
	}
	r = 0
	k = J
	s = I
	t = 592
	goto b
a3:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a5
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bR = Fn783(m, aT)
	a = m.M
	if bR == 0 {
		goto H
	}
	J = bR
	goto R
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if bS == 0 {
		goto c
	}
	aU = 0
	S = Fn948(m, c, aU, aU)
	a = m.M
	if S == 0 {
		d = 593
		goto a
	}
	bX = 0
	v = Fn948(m, S, bX, bX)
	a = m.M
	if v == 0 {
		r = 0
		k = S
		s = aU
		t = 593
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[4])))
	eL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if b1 == 0 {
		goto a6
	}
	eM = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, v, b0)
	a = m.M
	f = eM
a7:
	if f != 0 {
		goto a8
	}
	b2 = 0
	D = b2
	E = v
	F = 593
	G = b2
	goto f
a6:
	eN = m.Env.PyObject_GetAttr(m, v, b0)
	a = m.M
	f = eN
	goto a7
a8:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	eO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[5])))
	eP = m.G5
	if ae != eP {
		goto a9
	}
	eQ = m.G5
	if f != eQ {
		goto o
	}
	af = 1
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if af == 0 {
		goto c
	}
	cb = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[2])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aX, e1)
	a = m.M
	if ag == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		i = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cc + 1
	i = ag
	goto w
bb:
	eZ = m.Env.PyUnicode_Equal(m, f, ae)
	a = m.M
	af = base.B2i32(eZ != 0)
	goto p
o:
	b5 = 593
	o = m.Env.PyObject_RichCompare(m, f, ae, int32(2))
	a = m.M
	if o == 0 {
		as = f
		at = b5
		goto h
	}
	eU = m.G26
	if o == eU {
		goto X
	}
	eV = m.G14
	if o == eV {
		goto X
	}
	eW = m.G5
	if o != eW {
		goto bc
	}
X:
	eX = m.G26
	aW = base.B2i32(o == eX)
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b8 = 0
	if b8 <= aW {
		af = aW
		goto p
	}
	r = 0
	k = f
	s = b8
	t = b5
	goto b
a9:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G25
	if aV == eR {
		goto o
	}
	eS = m.G27
	if aV != eS {
		goto be
	}
	if f != ae {
		goto o
	}
	af = 1
	goto p
be:
	eT = m.G33
	if aV != eT {
		goto o
	}
	if f != ae {
		goto bb
	}
	af = 1
	goto p
bc:
	eY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aW = eY
	goto bd
ba:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Z
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cd, e3)
	a = m.M
	if e4 != 0 {
		goto bf
	}
	d = 594
	goto a
Z:
	ce = Fn783(m, aX)
	a = m.M
	if ce != 0 {
		i = ce
		goto w
	}
	d = 594
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ch == 0 {
		goto bg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci != 0 {
		goto bh
	}
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	e6 = m.G1
	e7 = m.G16
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+71358, b+16)
	a = m.M
	z = i
	A = w
	B = ah
	C = aY
	goto g
bh:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[8])))
	ai = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, fb)
	a = m.M
	if ai == 0 {
		z = i
		A = w
		B = ah
		C = aY
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fd = m.G32
	if fc == fd {
		goto bi
	}
	aj = i
	cp = b + 92
	T = 0
	cq = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = Fn772(m, aj, cp, cq)
	a = m.M
	if T == 0 {
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	if U != 0 {
		goto bk
	}
	d = 594
	goto a
bi:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cl + 1
bl:
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cm + 1
bm:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	aj = aZ
	cp = b + 88
	T = a0
	cq = 2
	goto bj
bk:
	aE = 0
	fe = Fn1016(m, c, aE, U, aE)
	a = m.M
	if !(aE <= fe) {
		r = 0
		k = U
		s = aE
		t = 594
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto c
	}
	cz = U
	goto J
aB:
	ff = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cB == 0 {
		goto bn
	}
	fh = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, x, cA)
	a = m.M
	g = fh
bo:
	if g != 0 {
		goto bp
	}
	as = x
	at = 595
	goto h
bn:
	fi = m.Env.PyObject_GetAttr(m, x, cA)
	a = m.M
	g = fi
	goto bo
bp:
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	fj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[5])))
	fk = m.G5
	if ak != fk {
		goto bq
	}
	fl = m.G5
	if g != fl {
		goto q
	}
	al = 1
r:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	if al == 0 {
		goto br
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G11
	if fv != fw {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cK <= fx>>1 {
		goto bt
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cL
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+cL<<2)))
	V = fz
ag:
	if V != 0 {
		goto bu
	}
	d = 596
	goto a
C:
	dA = 0
	z = ba
	A = dA
	B = dA
	C = bb
	goto g
bv:
	fu = m.Env.PyUnicode_Equal(m, g, ak)
	a = m.M
	al = base.B2i32(fu != 0)
	goto r
q:
	cE = 595
	p = m.Env.PyObject_RichCompare(m, g, ak, int32(2))
	a = m.M
	if p == 0 {
		ba = g
		bb = cE
		goto C
	}
	fp = m.G26
	if p == fp {
		goto ah
	}
	fq = m.G14
	if p == fq {
		goto ah
	}
	fr = m.G5
	if p != fr {
		goto bw
	}
ah:
	fs = m.G26
	a2 = base.B2i32(p == fs)
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	cH = 0
	if cH <= a2 {
		al = a2
		goto r
	}
	z = g
	A = cH
	B = 0
	C = cE
	goto g
bq:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fm = m.G25
	if a1 == fm {
		goto q
	}
	fn = m.G27
	if a1 != fn {
		goto by
	}
	if g != ak {
		goto q
	}
	al = 1
	goto r
by:
	fo = m.G33
	if a1 != fo {
		goto q
	}
	if g != ak {
		goto bv
	}
	al = 1
	goto r
bw:
	ft = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a2 = ft
	goto bx
aj:
	ba = K
	bb = 598
	goto C
d:
	gc = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[3])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dz == 0 {
		goto bz
	}
	ge = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	a9 = ge
bA:
	if a9 != 0 {
		az = a9
		goto u
	}
	d = 601
	goto a
ak:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto d
br:
	K = Fn948(m, c, -1, 1)
	a = m.M
	if K != 0 {
		goto bB
	}
	d = 598
	goto a
bs:
	fB = Fn1018(m, c)
	a = m.M
	V = fB
	goto ag
bt:
	fA = Fn1017(m, c)
	a = m.M
	V = fA
	goto ag
bu:
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN == 0 {
		dx = V
		goto ak
	}
	goto d
bB:
	cO = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a3, fD)
	a = m.M
	if am == 0 {
		goto bC
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		L = am
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cP + 1
	L = am
al:
	cS = m.Env.PyObject_IsInstance(m, K, L)
	a = m.M
	if cS != -1 {
		goto bD
	}
	r = K
	k = L
	s = 0
	t = 598
	goto b
bC:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bE
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cQ, fF)
	a = m.M
	if fG == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cR = Fn783(m, a3)
	a = m.M
	if cR == 0 {
		goto aj
	}
	L = cR
	goto al
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if cS == 0 {
		goto d
	}
	W = Fn948(m, c, -1, 1)
	a = m.M
	if W == 0 {
		d = 599
		goto a
	}
	y = Fn948(m, W, -1, 1)
	a = m.M
	if y == 0 {
		as = W
		at = 599
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	fH = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[4])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if c0 == 0 {
		goto bF
	}
	fJ = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, y, cZ)
	a = m.M
	h = fJ
bG:
	if h != 0 {
		goto bH
	}
	ba = y
	bb = 599
	goto C
bF:
	fK = m.Env.PyObject_GetAttr(m, y, cZ)
	a = m.M
	h = fK
	goto bG
bH:
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto ap
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	fL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[5])))
	fM = m.G5
	if an != fM {
		goto bI
	}
	fN = m.G5
	if h != fN {
		goto s
	}
	ao = 1
t:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if ao == 0 {
		goto d
	}
	c9 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2])))
	fY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fX, a6, fY)
	a = m.M
	if ap == 0 {
		goto bJ
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		j = ap
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = da + 1
	j = ap
ar:
	N = Fn948(m, c, -1, 1)
	a = m.M
	if N != 0 {
		goto bK
	}
	aF = 600
	aG = j
	goto G
bL:
	fW = m.Env.PyUnicode_Equal(m, h, an)
	a = m.M
	ao = base.B2i32(fW != 0)
	goto t
s:
	c3 = 599
	q = m.Env.PyObject_RichCompare(m, h, an, int32(2))
	a = m.M
	if q == 0 {
		as = h
		at = c3
		goto h
	}
	fR = m.G26
	if q == fR {
		goto as
	}
	fS = m.G14
	if q == fS {
		goto as
	}
	fT = m.G5
	if q != fT {
		goto bM
	}
as:
	fU = m.G26
	a5 = base.B2i32(q == fU)
bN:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto at
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	c6 = 0
	if c6 <= a5 {
		ao = a5
		goto t
	}
	r = 0
	k = h
	s = c6
	t = c3
	goto b
bI:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fO = m.G25
	if a4 == fO {
		goto s
	}
	fP = m.G27
	if a4 != fP {
		goto bO
	}
	if h != an {
		goto s
	}
	ao = 1
	goto t
bO:
	fQ = m.G33
	if a4 != fQ {
		goto s
	}
	if h != an {
		goto bL
	}
	ao = 1
	goto t
bM:
	fV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a5 = fV
	goto bN
bJ:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto au
	}
	fZ = m.G20
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, db, f0)
	a = m.M
	if f1 != 0 {
		goto bP
	}
	d = 600
	goto a
au:
	dc = Fn783(m, a6)
	a = m.M
	if dc != 0 {
		j = dc
		goto ar
	}
	d = 600
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	dd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	if de == 0 {
		goto bQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df != 0 {
		goto bR
	}
bQ:
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f2
	f3 = m.G1
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+71358, b)
	a = m.M
bS:
	D = 0
	E = N
	F = 600
	G = j
	goto f
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto av
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ga = m.G32
	if f9 == ga {
		goto bU
	}
	X = 0
	dm = b + 92
	dn = -2147483647
	ar = j
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = Fn772(m, ar, dm, dn)
	a = m.M
	if X == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dp
	if dp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto aw
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto ax
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	if Y != 0 {
		goto bW
	}
	d = 600
	goto a
bR:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[9])))
	aq = m.T0[df].(func(*base.Module, int32, int32) int32)(m, N, f8)
	a = m.M
	if aq != 0 {
		goto bT
	}
	goto bS
bU:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = di + 1
bX:
	dj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dj {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dj + 1
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	X = a8
	dm = b + 88
	dn = 2
	ar = a7
	goto bV
bW:
	du = 0
	gb = Fn1016(m, c, -1, Y, 1)
	a = m.M
	if !(du <= gb) {
		r = 0
		k = Y
		s = du
		t = 600
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		goto d
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dw
	if dw != 0 {
		goto d
	}
	dx = Y
	goto ak
bz:
	gf = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	a9 = gf
	goto bA
}
func Fn2796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, ek, b, c, el, em, be, en, eo, ep, F, bf, bg, eq, er, p int32
	var bh, bi, es, et, eu, ev, bj, bk, bl, aF, ew, ex, bm, bn, bo, bp int32
	var bq, ey, G, br, bs, ez, eA, q, bt, bu, bv, bw, bx, eB, eC, e int32
	var by, aG, bz, bA, bB, bC, eD, eE, bD, bE, ac, bF, eF, bG, aH, bH int32
	var bI, Q, eG, eH, eI, eJ, aI, bJ, bK, bL, eK, eL, eM, ad, bM, aJ int32
	var bN, bO, bP, aK, R, S, bQ, bR, h, bS, bT, eN, aL, s, T, eO int32
	var eP, bU, bV, bW, bX, bY, H, U, eQ, eR, bZ, eS, eT, b0, ae, b1 int32
	var eU, b2, eV, eW, aM, af, aN, b3, eX, b4, eY, V, b5, b6, eZ, b7 int32
	var b8, e0, b9, e1, e2, ca, ag, cb, aO, e3, e4, r, e5, e6, e7, e8 int32
	var cc, cd, ce, cf, e9, cg, ch, fa, fb, fc, fd, ci, ah, cj, ck, fe int32
	var ff, i, cl, fg, fh, cm, cn, co, ai, fi, cp, fj, aP, aj, ak, al int32
	var cq, W, f, A, B, fk, fl, cr, fm, aQ, cs, aR, ct, aS, cu, aT int32
	var cv, cw, fn, fo, fp, cx, cy, fq, cz, cA, fr, cB, aU, am, cC, cD int32
	var I, cE, fs, ft, fu, fv, X, cF, cG, aV, cH, cI, cJ, cK, aW, cL int32
	var cM, an, cN, cO, fw, fx, fy, cP, ao, cQ, cR, fz, cS, fA, aX, ap int32
	var aY, cT, fB, cU, fC, cV, fD, fE, J, cW, cX, fF, fG, C, cY, cZ int32
	var fH, fI, fJ, fK, c0, c1, K, c2, c3, fL, fM, j, c4, c5, c6, fN int32
	var fO, c7, c8, c9, aq, fP, da, fQ, aZ, ar, as, at, db, au, g, Y int32
	var D, fR, fS, dc, fT, a0, dd, a1, de, a2, df, a3, dg, dh, fU, fV int32
	var fW, di, dj, dk, dl, av, dm, dn, a4, do, fX, fY, Z, fZ, f0, f1 int32
	var f2, aa, f3, f4, dp, dq, f5, f6, f7, f8, f9, t, dr, ga, ds, dt int32
	var du, a5, dv, gb, dw, a6, dx, dy, dz, dA, dB, gc, L, dC, dD, gd int32
	var ge, E, dE, dF, gf, gg, gh, gi, dG, u, v, w, l, n, o, dH int32
	var dI, N, O, a7, a8, a9, aw, ax, ay, az, dJ, dK, dL, gj, dM, dN int32
	var dO, dP, dQ, aA, ba, dR, dS, gk, bb, gl, dT, P, dU, gm, dV, gn int32
	var gp, gq, ab, dW, dX, dY, dZ, d0, d1, bc, d2, d3, d4, d5, gr, aB int32
	var d6, d7, d8, d9, ea, eb, ec, gs, ed, ee, gt, gu, gv, x, y, z int32
	var ef, eg, eh, ei, d, gw, ej, k, aC, gx, aD, aE int32
	_, _, _ = eJ, eM, gv
	bd = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	el = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch el {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		aD = b
		aE = bd
	}
n:
	m.G0 = aD + 80
	return aE
o:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	aD = aC
	aE = gx
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2602(m, l0)
	a = m.M
	aC = k
	goto o
a:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gw == 0 {
		k = b
		goto b
	}
	ej = m.G1
	Fn2761(m)
	a = m.M
	Fn2591(m, ej+4358, d, ej+2886)
	a = m.M
	k = b
	goto b
f:
	if y == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if x == 0 {
		d = z
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		d = z
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = z
	goto a
y:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	eb = 0
	ec = 1024
	gs = Fn2729(m)
	a = m.M
	if gs != 0 {
		x = eb
		y = s
		z = ec
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	ed = m.G1
	if s != 0 {
		goto as
	}
	ee = 29040
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	gt = m.G34
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, ed+55460, b+48)
	a = m.M
	x = eb
	y = s
	z = ec
	goto f
au:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aC = b
	goto o
g:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < d5 {
		k = b
		goto b
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = d5 + 1
	k = b
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		dV = dT
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dU + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dV = gm
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gn
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ab = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dY = 1048
	if ab == 0 {
		d = dY
		goto a
	}
	dZ = Fn2798(m, l0, ab, b+76)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if dZ == 1 {
		goto au
	}
	if dZ != 0 {
		d = dY
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d2 {
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d3
	if d3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
D:
	if dL == 0 {
		goto aw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = 0
	dN = Fn2708(m, gj, dM, dM)
	a = m.M
	if dN != 0 {
		aA = dN
		goto r
	}
	d = 1046
	goto a
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		x = aw
		y = ax
		z = ay
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		x = aw
		y = ax
		z = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	x = aw
	y = ax
	z = ay
	goto f
s:
	aw = a7
	ax = 0
	ay = a8
	az = a9
	goto E
h:
	if O == 0 {
		d = N
		goto a
	}
	a7 = 0
	a8 = N
	a9 = O
	goto s
c:
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		N = l
		O = n
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		N = l
		O = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	N = l
	O = n
	goto h
d:
	if w == 0 {
		N = u
		O = v
		goto h
	}
	l = u
	n = v
	o = w
	goto c
F:
	fC = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cV {
		goto ax
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = cV + 1
ax:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fE
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
ay:
	cX = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	C = m.Env.PyObject_VectorcallMethod(m, fG, b+64, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if C != 0 {
		goto az
	}
	d = 1038
	goto a
aA:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13])))
	cP = m.Env.PySequence_Contains(m, fx, fy)
	a = m.M
	if 0 <= cP {
		goto aB
	}
	d = 1035
	goto a
i:
	B = W
aC:
	if A != 0 {
		goto aD
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fk != fl {
		goto aE
	}
	if cr <= B {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(fm+B<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cs < 1073741824 {
		aS = aQ
		cu = cs
		goto H
	}
	aT = aQ
I:
	cB = aT
	aU = B + 1
aF:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	if am == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cE + 1
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ft
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	X = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483645), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cF {
		goto J
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cG
	if cG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	aV = 0
	cH = 1033
	if X == aV {
		u = cH
		v = aV
		w = f
		goto d
	}
	cI = Fn2798(m, l0, X, b+76)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		goto K
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	if cI == 1 {
		goto aH
	}
	if cI != 0 {
		u = cH
		v = aV
		w = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = aU
	goto aC
aI:
	e0 = m.G1
	b9 = 1029
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14])))
	ca = Fn2797(m, e1, e2)
	a = m.M
	if ca < 0 {
		d = b9
		goto a
	}
	if ca != 0 {
		goto aJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb + 1
aK:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[15])))
	r = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483647), aO)
	a = m.M
	Fn2567(m, ag)
	a = m.M
	if r == aO {
		d = b9
		goto a
	}
	e5 = m.G26
	if r == e5 {
		goto M
	}
	e6 = m.G14
	if r == e6 {
		goto M
	}
	e7 = m.G5
	if r != e7 {
		goto aL
	}
M:
	e8 = m.G26
	cd = base.B2i32(r == e8)
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if cd != 0 {
		goto aN
	}
aJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		goto aO
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = ch + 1
aO:
	Fn2567(m, e9)
	a = m.M
	k = b
	goto b
O:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		goto aP
	}
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b6 + 1
aP:
	if V == 0 {
		k = b
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		k = b
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		k = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	k = b
	goto b
P:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if bm == 0 {
		goto aQ
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		k = b
		goto b
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = bq + 1
	k = b
	goto b
aR:
	u = 1033
	v = aF
	w = bl
	goto d
ar:
	if l2 != 0 {
		goto g
	}
	d = 1048
	goto a
aq:
	if l2 != 0 {
		goto F
	}
	d = 1036
	goto a
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aF
	if l2 == aF {
		goto aR
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = ex
	f = bl
	A = ew
	goto i
ao:
	if l2 != 0 {
		V = 0
		goto O
	}
	d = 1027
	goto a
an:
	em = m.G5
	if l2 == em {
		goto aS
	}
	be = 1021
	if l2 == 0 {
		d = be
		goto a
	}
	en = m.G1
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+38697)
	a = m.M
	d = be
	goto a
aS:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
aT:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	p = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if p == 0 {
		d = 1022
		goto a
	}
	es = m.G26
	if p == es {
		goto S
	}
	et = m.G14
	if p == et {
		goto S
	}
	eu = m.G5
	if p != eu {
		goto aU
	}
S:
	ev = m.G26
	bm = base.B2i32(p == ev)
	goto P
aU:
	bj = 0
	bk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bj <= bk {
		bm = bk
		goto P
	}
	u = 1022
	v = bj
	w = p
	goto d
aQ:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br + 1
aV:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	q = m.Env.PyObject_VectorcallMethod(m, eA, b+64, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	bv = 1024
	if q == 0 {
		d = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bw + 1
aW:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	e = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto u
	}
	aG = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		bA = aG
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz
aX:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if e == 0 {
		d = bv
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G13
	if bC == eD {
		goto aY
	}
	eE = m.G11
	if bC != eE {
		goto aZ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD != 2 {
		Q = bD
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		bG = bE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bF + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = eF
a0:
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bH <= 1073741823 {
		bO = bH
		bP = ac
		aK = aH
		goto V
	}
	R = ac
	S = aH
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		H = R
		U = S
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR == 0 {
		bW = R
		bX = S
		bY = e
		goto X
	}
	H = R
	U = S
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[20])))
	bZ = Fn2740(m, H, eR)
	a = m.M
	if 0 <= bZ {
		goto a1
	}
	d = 1025
	goto a
X:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	H = bW
	U = bX
	goto l
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto Y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	s = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s != 0 {
		goto a3
	}
	d8 = 0
	goto y
Z:
	l = 1024
	n = 0
	o = e
	goto c
aZ:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto a2
	}
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
	R = bP
	S = aK
	goto W
a4:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM + 1
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bN {
		R = ad
		S = aJ
		goto W
	}
	bO = bN
	bP = ad
	aK = aJ
	goto V
U:
	if Q < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eG = m.G1
	eH = m.G34
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+106415, b+16)
	a = m.M
	goto Z
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI == 2 {
		goto a4
	}
	Q = bI
	goto U
a6:
	aI = 0
	bJ = 1024
	if Q < aI {
		l = bJ
		n = aI
		o = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bK = m.G1
	if Q == 1 {
		goto a7
	}
	bL = 29040
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + bL
	eK = m.G34
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, bK+55460, b+32)
	a = m.M
	l = bJ
	n = aI
	o = e
	goto c
a7:
	bL = 106951
	goto a8
a3:
	T = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		d8 = 1
		goto y
	}
	eO = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eP = Fn2728(m, eO, 2)
	a = m.M
	if !(0 <= eP) {
		aw = h
		ax = s
		ay = 1024
		az = T
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		H = s
		U = T
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		H = s
		U = T
		goto l
	}
	bW = s
	bX = T
	bY = h
	goto X
a1:
	if bZ == 0 {
		goto aI
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = m.Env.PySequence_Contains(m, eS, eT)
	a = m.M
	if !(0 <= b0) {
		d = 1026
		goto a
	}
	if b0 != 1 {
		goto a9
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	b2 = 0
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[21])))
	aM = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483646), b2)
	a = m.M
	Fn2567(m, ae)
	a = m.M
	if aM != 0 {
		goto bb
	}
	d = 1027
	goto a
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = eY
	goto O
bb:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		l = 1027
		n = b2
		o = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		b4 = aN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = eX
bc:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = b4
	Fn2613(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aD = b
	aE = af
	goto n
aN:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[13])))
	ci = Fn2797(m, fc, fd)
	a = m.M
	if 0 <= ci {
		goto bd
	}
	d = 1031
	goto a
aL:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aM
	}
	N = 1029
	O = r
	goto h
bd:
	if ci == 0 {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj + 1
be:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[22])))
	i = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483647), ck)
	a = m.M
	Fn2567(m, ah)
	a = m.M
	if i == 0 {
		d = 1032
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fg = m.G11
	if cl == fg {
		goto bf
	}
	fh = m.G13
	if cl != fh {
		goto bg
	}
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if cm <= 1073741823 {
		goto bh
	}
	W = 0
	f = i
	A = 0
	goto i
aa:
	if 1073741823 < aP {
		W = aj
		f = ak
		A = al
		goto i
	}
	cq = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		W = aj
		f = ak
		A = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = aj
	f = ak
	A = al
	goto i
bg:
	ai = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ai != 0 {
		goto bi
	}
	a7 = 0
	a8 = 1032
	a9 = i
	goto s
bh:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	co = 0
	aP = cn
	aj = co
	ak = i
	al = co
	goto aa
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fi)+112))
	if cp == 0 {
		l = 1032
		n = i
		o = ai
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = fj
	aj = -1
	ak = ai
	al = cp
	goto aa
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aC = b
	goto o
k:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		goto bj
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = cA + 1
bj:
	Fn2567(m, fq)
	a = m.M
	k = b
	goto b
aD:
	cv = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cv != 0 {
		cB = cv
		aU = B
		goto aF
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto k
	}
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = Fn2615(m, cw, fo)
	a = m.M
	if fp != 0 {
		goto bk
	}
	u = 1032
	v = 0
	w = f
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cu + 1
	aT = aS
	goto I
aE:
	if cr <= B {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+16+B<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ct {
		aT = aR
		goto I
	}
	aS = aR
	cu = ct
	goto H
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aB:
	if cP != 1 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	cS = 0
	fA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[21])))
	aX = m.Env.PyObject_VectorcallMethod(m, fA, b+64, int32(-2147483646), cS)
	a = m.M
	Fn2567(m, ao)
	a = m.M
	if aX == 0 {
		d = 1036
		goto a
	}
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap == 0 {
		l = 1036
		n = cS
		o = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cT {
		cU = aY
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT + 1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = fB
bm:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = cU
	Fn2613(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aD = b
	aE = ap
	goto n
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	fH = m.G26
	if C == fH {
		goto ac
	}
	fI = m.G14
	if C == fI {
		goto ac
	}
	fJ = m.G5
	if C != fJ {
		goto bn
	}
ac:
	fK = m.G26
	c1 = base.B2i32(C == fK)
bo:
	if c1 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c2 + 1
bp:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	j = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if j != 0 {
		goto bq
	}
	d = 1040
	goto a
bn:
	c0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= c0 {
		c1 = c0
		goto bo
	}
	d = 1039
	goto a
e:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = m.G5
	if dB != gc {
		dT = dB
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
br:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	E = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483647), dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if E != 0 {
		goto bs
	}
	d = 1045
	goto a
bq:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fN = m.G11
	if c6 == fN {
		goto bt
	}
	fO = m.G13
	if c6 != fO {
		goto bu
	}
bt:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 <= 1073741823 {
		goto bv
	}
	au = 0
	g = j
	Y = 0
w:
	D = au
bw:
	if Y != 0 {
		goto bx
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fS = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fR != fS {
		goto by
	}
	if dc <= D {
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(fT+D<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dd < 1073741824 {
		a2 = a0
		df = dd
		goto af
	}
	a3 = a0
ag:
	dk = a3
	dl = D + 1
bz:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dk
	if av == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	do = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fX = m.G9
	fY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[24])))
	if do == fX {
		goto bA
	}
	fZ = m.G10
	if do != fZ {
		goto bB
	}
bA:
	f0 = m.Env.PyDict_GetItemRef(m, a4, Z, b+64)
	a = m.M
	if f0 != 0 {
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if aa == 0 {
		goto j
	}
	f3 = m.G21
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, aa)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = f5
ah:
	dr = 1041
	if t != 0 {
		goto bD
	}
	u = dr
	v = 0
	w = g
	goto d
ai:
	if 1073741823 < aZ {
		au = ar
		g = as
		Y = at
		goto w
	}
	db = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		au = ar
		g = as
		Y = at
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	au = ar
	g = as
	Y = at
	goto w
bu:
	aq = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aq != 0 {
		goto bE
	}
	a7 = 0
	a8 = 1040
	a9 = j
	goto s
bv:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	c9 = 0
	aZ = c8
	ar = c9
	as = j
	at = c9
	goto ai
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fP)+112))
	if da == 0 {
		l = 1040
		n = j
		o = aq
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = fQ
	ar = -1
	as = aq
	at = da
	goto ai
aj:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
bF:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dv {
		dw = a5
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dv + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dw = gb
bG:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto e
	}
	goto aj
m:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto e
	}
	goto aj
bx:
	dg = m.T0[Y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dg != 0 {
		dk = dg
		dl = D
		goto bz
	}
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto m
	}
	fU = m.G15
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = Fn2615(m, dh, fV)
	a = m.M
	if fW != 0 {
		goto bH
	}
	l = 1040
	n = 0
	o = g
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(a2))) = df + 1
	a3 = a2
	goto ag
by:
	if dc <= D {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+16+D<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < de {
		a3 = a1
		goto ag
	}
	a2 = a1
	df = de
	goto af
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bB:
	f9 = m.Env.PyObject_GetItem(m, a4, Z)
	a = m.M
	t = f9
	goto ah
j:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = f8
	goto ah
bC:
	f6 = m.G21
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetObject(m, f7, Z)
	a = m.M
	goto j
bD:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ds = Fn2716(m, t, ga)
	a = m.M
	if ds < 0 {
		u = dr
		v = t
		w = g
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if ds == 0 {
		D = dl
		goto bw
	}
	goto bF
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	gf = m.G26
	if E == gf {
		goto am
	}
	gg = m.G14
	if E == gg {
		goto am
	}
	gh = m.G5
	if E != gh {
		goto bI
	}
am:
	gi = m.G26
	dL = base.B2i32(E == gi)
	goto D
bI:
	dG = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= dG {
		dL = dG
		goto D
	}
	d = 1046
	goto a
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	dR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dR {
		bb = aA
		goto bJ
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dS
	if dS != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bK:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = gk
bJ:
	gl = m.G5
	if bb == gl {
		goto g
	}
	dT = bb
	goto A
aw:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		aA = dO
		goto r
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	aA = dQ
	goto r
as:
	ee = 106951
	goto at
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eM, b, bw, eN, aC, bx, aU, by, aV, bz, eO, eP, aW, bA, aX, bB int32
	var aD, eQ, eR, eS, eT, eU, bC, aY, aZ, bD, eV, bE, bF, a0, F, G int32
	var eW, eX, eY, eZ, bG, bH, f, bI, e0, a1, e1, Y, bJ, bK, e2, e3 int32
	var e4, bL, u, e5, e6, a2, a3, bM, bN, bO, bP, H, bQ, Z, bR, bS int32
	var I, bT, bU, bV, bW, e7, bX, e8, a4, e9, aa, bY, bZ, fa, fb, fc int32
	var b0, v, fd, fe, a5, a6, b1, b2, b3, b4, ab, J, b5, b6, b7, h int32
	var b8, b9, ca, cb, cc, ff, fg, cd, ce, cf, cg, ch, aE, fh, ci, fi int32
	var a7, aF, aG, aH, cj, aI, d, ac, aJ, e, g, fj, fk, ck, fl, a8 int32
	var cl, a9, cm, cn, ba, bb, co, cp, fm, fn, fo, ad, cq, cr, c, z int32
	var cs, ct, cu, fp, bc, fq, ae, cv, cw, fr, fs, ft, cx, i, cy, fu int32
	var bd, fv, af, cz, cA, fw, fx, fy, cB, ag, cC, fz, be, fA, ah, cD int32
	var cE, fB, fC, fD, cF, aK, cG, A, cH, fE, fF, bf, bg, cI, cJ, cK int32
	var cL, ai, cM, K, cN, cO, j, cP, cQ, cR, cS, cT, cU, bh, fG, fH int32
	var fI, fJ, cV, cW, cX, cY, aj, cZ, c0, fK, fL, aL, c1, c2, c3, c4 int32
	var c5, fM, bi, fN, ak, c6, c7, fO, fP, fQ, c8, k, c9, fR, bj, fS int32
	var al, da, db, fT, fU, fV, dc, L, fW, fX, bk, bl, dd, de, df, dg int32
	var am, dh, N, di, dj, l, dk, dl, dm, dn, do, dp, dq, fY, fZ, f0 int32
	var f1, dr, ds, f2, bm, f3, an, dt, du, f4, f5, f6, dv, w, f7, f8 int32
	var bn, bo, dw, dx, dy, dz, O, dA, dB, B, f9, C, dC, aM, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bp, dM, dN, dO, dP, dQ, dR, ga, bq int32
	var gb, ao, dS, dT, gc, gd, ge, dU, x, gf, gg, br, bs, dV, dW, dX int32
	var dY, dZ, D, d0, P, gh, E, d1, aN, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, bt, eb, ec, ed, ap, ee, Q, aq, ar, as, ef, eg, bu, aO int32
	var R, S, T, U, at, au, av, aw, ax, bv, n, o, p, q, r, y int32
	var s, t, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, ay, az int32
	var et, eu, ev, ew, ex, ey, V, W, X, ez, eA, eB, eC, aP, eD, eE int32
	var aQ, eF, eG, aA, aR, gi, gj, gk, aS, eH, eI, aT, eJ, eK, eL, aB int32
	var gl int64
	_, _ = eS, gk
	eM = m.G0
	b = eM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	gl = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	if l3 == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto F
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto G
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 48891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 29040
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aD+106331, b)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eJ {
		goto m
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eK
	if eK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	eL = m.G1
	Fn3552(m, eL+48872, 509, eL+3459)
	a = m.M
	aB = 0
i:
	m.G0 = b + 80
	return aB
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 48891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 29040
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, aR+106331, b+32)
	a = m.M
	goto g
aH:
	aA = F + 2
	goto d
aI:
	aA = F + 3
	goto d
j:
	bH = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[27])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[28])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a1, e1)
	a = m.M
	if Y == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		u = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
	u = Y
H:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e6 = m.G32
	if e5 == e6 {
		goto aK
	}
	H = 0
	bQ = b + 68
	Z = u
	bR = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bS = 0
	I = Fn3548(m, Z, bQ, bR, bS)
	a = m.M
	if H == bS {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto I
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	if I == 0 {
		goto o
	}
	e7 = m.G5
	if I != e7 {
		goto aM
	}
	ap = 0
p:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		V = ap
		W = f
		X = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ee + 1
	V = ap
	W = f
	X = I
J:
	if X == 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		aB = W
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		aB = W
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		aB = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aB = W
	goto i
K:
	bC = (2 - l2) & 3
	if bC == 0 {
		a0 = l2
		goto aN
	}
	aY = l2
	aZ = b + 56 + l2<<2
	bD = bC
aO:
	eV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eV == 0 {
		aA = aY
		goto d
	}
	bE = aY + 1
	bF = bD + -1
	if bF != 0 {
		aY = bE
		aZ = aZ + 4
		bD = bF
		goto aO
	}
	a0 = bE
aN:
	if uint32(l2+1) < 3 {
		goto j
	}
	F = a0
	G = b + 56 + a0<<2
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if eW == 0 {
		aA = F
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eX != 0 {
		goto aQ
	}
	aA = F + 1
	goto d
aE:
	eT = m.G1
	eU = Fn3650(m, l3, bx, b+64, b+56, l2, aC, eT+48891)
	a = m.M
	if eU < 0 {
		goto g
	}
	goto K
F:
	if l2 != 2 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bB + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto j
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	eO = m.G1
	eP = Fn3650(m, l3, bx, b+64, b+56, l2, aC, eO+48891)
	a = m.M
	if eP < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto K
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto G
aQ:
	eY = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eY == 0 {
		goto aH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eZ == 0 {
		goto aI
	}
	bG = F + 4
	if bG != 2 {
		F = bG
		G = G + 16
		goto aP
	}
	goto j
L:
	ey = m.G1
	Fn3552(m, ey+48872, ex, ey+3459)
	a = m.M
	V = ev
	W = 0
	X = ew
	goto J
M:
	ev = 0
	ew = et
	ex = eu
	goto L
o:
	et = 0
	eu = 512
	goto M
aJ:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aV
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bK, e3)
	a = m.M
	if e4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bL = Fn3555(m, a1)
	a = m.M
	if bL == 0 {
		goto o
	}
	u = bL
	goto H
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN + 1
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	H = a3
	bQ = b + 64
	Z = a2
	bR = 2
	goto aL
t:
	et = I
	eu = 514
	goto M
e:
	ev = ay
	ew = I
	ex = az
	goto L
a:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if t == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto w
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if o == 0 {
		ay = p
		az = s
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		ay = p
		az = s
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		ay = p
		az = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ay = p
	az = s
	goto e
f:
	bv = 0
	n = bv
	o = at
	p = au
	q = av
	r = bv
	y = aw
	s = ax
	t = bv
	goto a
c:
	at = R
	au = S
	av = 0
	aw = T
	ax = U
	goto f
P:
	R = 0
	S = c
	T = d
	U = 515
	goto c
Q:
	aO = 0
	n = i
	o = aO
	p = c
	q = aO
	r = aO
	y = d
	s = 515
	t = aO
	goto a
R:
	bu = 0
	n = i
	o = bu
	p = c
	q = bu
	r = ag
	y = d
	s = 515
	t = bu
	goto a
k:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if ar == 0 {
		ay = aq
		az = as
		goto e
	}
	R = 0
	S = aq
	T = ar
	U = as
	goto c
T:
	at = 0
	au = c
	av = aj
	aw = d
	ax = 518
	goto f
U:
	at = k
	au = c
	av = aj
	aw = d
	ax = 518
	goto f
V:
	R = dq
	S = c
	T = d
	U = 519
	goto c
aM:
	bX = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[27])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[29])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e8, a4, e9)
	a = m.M
	if aa == 0 {
		goto aY
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bY {
		v = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY + 1
	v = aa
W:
	fd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fe = m.G32
	if fd == fe {
		goto aZ
	}
	ab = v
	J = 0
	b5 = b + 68
	b6 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	b7 = 0
	h = Fn3548(m, ab, b5, b6, b7)
	a = m.M
	if J == b7 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	if h == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ff = m.G11
	if cc == ff {
		goto a1
	}
	fg = m.G13
	if cc != fg {
		goto a2
	}
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto a3
	}
	aI = 0
	d = h
	ac = 0
z:
	aJ = b + 68
	e = 0
	g = aI
b:
	if ac != 0 {
		goto a4
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fj != fk {
		goto a5
	}
	if ck <= g {
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fl+g<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cl < 1073741824 {
		cn = cl
		ba = a8
		goto Y
	}
	bb = a8
Z:
	c = bb
	z = g + 1
a6:
	if e == 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cu = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[27])))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[30])))
	fq = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bc, fq)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		i = ae
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	i = ae
aa:
	cy = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[27])))
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[31])))
	fv = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bd, fv)
	a = m.M
	if af == 0 {
		goto a8
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		ag = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
	ag = af
ab:
	cC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[27])))
	be = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[32])))
	fA = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fz, be, fA)
	a = m.M
	if ah == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		aK = ah
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD + 1
	aK = ah
ac:
	cG = 515
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto ba
	}
	cH = 0
	n = i
	o = cH
	p = c
	q = aK
	r = ag
	y = d
	s = cG
	t = cH
	goto a
aY:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bb
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bZ, fb)
	a = m.M
	if fc == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	b0 = Fn3555(m, a4)
	a = m.M
	if b0 == 0 {
		goto t
	}
	v = b0
	goto W
aZ:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b1 + 1
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b2 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2 + 1
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto ad
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	ab = a5
	J = a6
	b5 = b + 64
	b6 = 2
	goto a0
ae:
	if 1073741823 < a7 {
		aI = aF
		d = aG
		ac = aH
		goto z
	}
	cj = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		aI = aF
		d = aG
		ac = aH
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aI = aF
	d = aG
	ac = aH
	goto z
a2:
	cg = 514
	ch = 0
	aE = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aE != 0 {
		goto be
	}
	Q = h
	aq = ch
	ar = 0
	as = cg
	goto k
a3:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	cf = 0
	a7 = ce
	aF = cf
	aG = h
	aH = cf
	goto ae
be:
	fh = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	if ci == 0 {
		Q = h
		aq = ch
		ar = aE
		as = cg
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = fi
	aF = -1
	aG = aE
	aH = ci
	goto ae
l:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		ap = e
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		ap = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = e
	goto p
a4:
	co = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if co != 0 {
		c = co
		z = g
		goto a6
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto l
	}
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn3576(m, cp, fn)
	a = m.M
	if fo != 0 {
		goto bf
	}
	ad = 0
	n = ad
	o = ad
	p = e
	q = ad
	r = ad
	y = d
	s = 514
	t = ad
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cn + 1
	bb = ba
	goto Z
a5:
	if ck <= g {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		bb = a9
		goto Z
	}
	cn = cm
	ba = a9
	goto Y
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a7:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bg
	}
	fr = m.G20
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cw, fs)
	a = m.M
	if ft == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cx = Fn3555(m, bc)
	a = m.M
	if cx == 0 {
		goto P
	}
	i = cx
	goto aa
a8:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bh
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cA, fx)
	a = m.M
	if fy == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cB = Fn3555(m, bd)
	a = m.M
	if cB == 0 {
		goto Q
	}
	ag = cB
	goto ab
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bi
	}
	fB = m.G20
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cE, fC)
	a = m.M
	if fD == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cF = Fn3555(m, be)
	a = m.M
	if cF == 0 {
		goto R
	}
	aK = cF
	goto ac
ba:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ag
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fF = m.G32
	if fE == fF {
		goto bj
	}
	ai = i
	cM = -2147483646
	K = 0
	cN = aJ
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	cO = 0
	j = Fn3548(m, ai, cN, cM, cO)
	a = m.M
	if K == cO {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	bh = 0
	if j == bh {
		R = bh
		S = c
		T = d
		U = cG
		goto c
	}
	fG = m.G26
	if j == fG {
		goto ah
	}
	fH = m.G14
	if j == fH {
		goto ah
	}
	fI = m.G5
	if j != fI {
		goto bl
	}
ah:
	fJ = m.G26
	cW = base.B2i32(j == fJ)
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if cW == 0 {
		goto bn
	}
	aj = 0
	cZ = m.Env.PySequence_Contains(m, f, c)
	a = m.M
	if aj <= cZ {
		goto bo
	}
	at = 0
	au = c
	av = aj
	aw = d
	ax = 516
	goto f
bj:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cJ + 1
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto aj
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	ai = bf
	cM = 3
	K = bg
	cN = b + 64
	goto bk
bl:
	cV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cV {
		cW = cV
		goto bm
	}
	Q = j
	aq = c
	ar = d
	as = 515
	goto k
ak:
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	e = c
	g = z
	goto b
al:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if dO == 0 {
		e = c
		g = z
		goto b
	}
	dR = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[27])))
	bq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[33])))
	gb = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bq, gb)
	a = m.M
	if ao == 0 {
		goto br
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		x = ao
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dS + 1
	x = ao
an:
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gg = m.G32
	if gf == gg {
		goto bs
	}
	dZ = -2147483647
	D = 0
	d0 = aJ
	P = x
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	gh = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[34])))
	if E == 0 {
		d9 = D
		ea = P
		goto bu
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
bv:
	aN = m.Env.PyObject_Vectorcall(m, P, d0, dZ, E)
	a = m.M
	if D == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	if aN != 0 {
		goto bw
	}
	d8 = 0
	d9 = d8
	ea = d8
bu:
	bt = 0
	n = bt
	o = d9
	p = c
	q = bt
	r = bt
	y = d
	s = 519
	t = ea
	goto a
bn:
	ds = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[27])))
	bm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[35])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bm, f3)
	a = m.M
	if an == 0 {
		goto bx
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		w = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	w = an
aq:
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f8 = m.G32
	if f7 == f8 {
		goto by
	}
	O = w
	dA = -2147483647
	dB = aJ
	B = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	f9 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[34])))
	if C == 0 {
		dK = O
		dL = B
		goto bA
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dC + 1
bB:
	aM = m.Env.PyObject_Vectorcall(m, O, dB, dA, C)
	a = m.M
	if B == 0 {
		goto D
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto D
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	if aM != 0 {
		goto bC
	}
	dJ = 0
	dK = dJ
	dL = dJ
bA:
	bp = 0
	n = dK
	o = bp
	p = c
	q = bp
	r = bp
	y = d
	s = 521
	t = dL
	goto a
bo:
	if cZ != 0 {
		e = c
		g = z
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c0 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aL = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto at
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if aL == 0 {
		at = 0
		au = c
		av = aj
		aw = d
		ax = 517
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c3 {
		goto au
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4
	if c4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	c5 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[27])))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[30])))
	fN = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bi, fN)
	a = m.M
	if ak == 0 {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		k = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c6 + 1
	k = ak
av:
	c9 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[27])))
	bj = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[31])))
	fS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bj, fS)
	a = m.M
	if al == 0 {
		goto bF
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		L = al
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = da + 1
	L = al
aw:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fX = m.G32
	if fW == fX {
		goto bG
	}
	am = k
	dh = -2147483646
	N = 0
	di = aJ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	dj = 0
	l = Fn3548(m, am, di, dh, dj)
	a = m.M
	if N == dj {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto ay
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ay:
	dq = 0
	if l != 0 {
		goto bI
	}
	R = dq
	S = c
	T = d
	U = 518
	goto c
bE:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bJ
	}
	fO = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c7, fP)
	a = m.M
	if fQ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	c8 = Fn3555(m, bi)
	a = m.M
	if c8 == 0 {
		goto T
	}
	k = c8
	goto av
bF:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bK
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, db, fU)
	a = m.M
	if fV == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dc = Fn3555(m, bj)
	a = m.M
	if dc == 0 {
		goto U
	}
	L = dc
	goto aw
bG:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dd + 1
bL:
	de = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < de {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = de + 1
bM:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto az
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	am = bk
	dh = 3
	N = bl
	di = b + 64
	goto bH
bI:
	fY = m.G26
	if l == fY {
		goto aA
	}
	fZ = m.G14
	if l == fZ {
		goto aA
	}
	f0 = m.G5
	if l != f0 {
		goto bN
	}
aA:
	f1 = m.G26
	dO = base.B2i32(l == f1)
	goto al
bN:
	dr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dr {
		dO = dr
		goto al
	}
	Q = l
	aq = c
	ar = d
	as = 518
	goto k
aB:
	R = bh
	S = c
	T = d
	U = 521
	goto c
bx:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bO
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, du, f5)
	a = m.M
	if f6 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dv = Fn3555(m, bm)
	a = m.M
	if dv == 0 {
		goto aB
	}
	w = dv
	goto aq
by:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dw + 1
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dx + 1
bQ:
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dy {
		goto aC
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dz
	if dz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	O = bn
	dA = 2
	dB = b + 64
	B = bo
	goto bz
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		e = c
		g = z
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		e = c
		g = z
		goto b
	}
	ed = aM
	goto ak
br:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bR
	}
	gc = m.G20
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dT, gd)
	a = m.M
	if ge == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dU = Fn3555(m, bq)
	a = m.M
	if dU == 0 {
		goto V
	}
	x = dU
	goto an
bs:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dV {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dV + 1
bS:
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dW + 1
bT:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto aD
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	dZ = 2
	D = bs
	d0 = b + 64
	P = br
	goto bt
bw:
	eb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eb {
		e = c
		g = z
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ec
	if ec != 0 {
		e = c
		g = z
		goto b
	}
	ed = aN
	goto ak
}
func Fn3710(m *base.Module, l0 int32) int32 {
	a := m.M
	var fd, b, fe, cc, ff, fg, fh, cd, ce, aI, bn, cf, cg, ch, ci, cj int32
	var ck, bo, fi, fj, fk, fl, bp, cl, bq, cm, fm, cn, br, fn, co, fo int32
	var cp, cq, cr, cs, ct, cu, cv, bs, o, ai, cw, cx, bt, fp, fq, T int32
	var aJ, C, fr, fs, cy, cz, ft, cA, cB, bu, aj, fu, fv, bv, aK, bw int32
	var bx, aL, aM, by, aN, bz, bA, fw, fx, cC, cD, aO, fy, aP, cE, cF int32
	var fz, cG, cH, fA, cI, aQ, bB, bC, cJ, cK, bD, fB, fC, fD, cL, fE int32
	var cM, ak, cN, cO, cP, cQ, fF, fG, cR, fH, fI, fJ, fK, bE, fL, fM int32
	var fN, fO, bF, fP, fQ, cS, fR, fS, y, bG, fT, fU, fV, cT, fW, cU int32
	var fX, D, cV, fY, cW, U, cX, fZ, f0, f1, cY, cZ, c0, c1, c2, f2 int32
	var bH, f3, E, c3, f4, c4, V, c5, f5, f6, f7, c6, c7, c8, c9, aR int32
	var f8, f9, da, ga, i, aS, db, dc, dd, z, de, W, df, gb, gc, gd int32
	var dg, dh, X, di, ge, gf, gg, dj, dk, Y, dl, gh, gi, gj, dm, dn int32
	var Z, do, gk, gl, gm, dp, dq, dr, ds, dt, gn, bI, gp, F, du, gq int32
	var dv, aa, dw, gr, gs, gt, dx, dy, dz, dA, gu, gv, ab, bJ, dB, f int32
	var dC, dD, dE, e, al, dF, dG, g, am, bK, gw, gx, gy, gz, j, bL int32
	var dH, gA, gB, h, bM, dI, gC, gD, dJ, dK, k, bN, dL, dM, gE, gF int32
	var gG, dN, dO, gH, gI, gJ, dP, dQ, gK, gL, gM, gN, gO, gP, dR, gQ int32
	var gR, dS, dT, dU, dV, bO, gS, gT, l, dW, gU, ac, gV, gW, A, dX int32
	var gX, gY, ad, gZ, aT, dY, g0, G, dZ, an, d0, d1, d2, d3, d4, ao int32
	var d5, d6, d7, d8, bP, ae, d9, ea, eb, ec, g1, g2, g3, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bQ, g4, g5, af, g6, g7, ap int32
	var ep, ag, eq, er, es, et, eu, ev, g8, g9, ha, ew, ex, x, ey, bR int32
	var ez, hb, hc, hd, bS, eA, he, hf, hg, aU, hh, hi, hj, hk, B, hl int32
	var aq, eB, eC, hm, hn, ho, eD, eE, ah, eF, eG, hp, hq, hr, eH, eI int32
	var bT, bU, bV, bW, aV, aW, aX, aY, ar, as, bX, bY, bZ, eJ, aZ, H int32
	var I, J, K, at, L, N, eK, eL, eM, au, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, p, q, n, r, s, t, u, v, w, eN, eO, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, eP, eQ, av, aw, ax, ay, az, aA, aB, a8, a9 int32
	var ba, bb, bc, bd, be, eR, eS, aC, aD, aE, aF, aG, aH, bf, bg, bh int32
	var bi, bj, bk, eT, eU, O, P, Q, R, S, eV, eW, eX, eY, eZ, e0 int32
	var bl, e1, e2, e3, hs, ht, hu, b8, b9, e4, e5, e6, e7, c, d, hv int32
	var e8, hw, hx, ca, e9, bm, hy, fa, fb, hz, hA, hB, hC, hD, hE, fc int32
	var cb int32
	var hF int64
	_, _, _ = fm, gU, hl
	fd = m.G0
	b = fd - 256
	m.G0 = b
	fe = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[37])))
	if cc == 0 {
		goto ai
	}
	if cc != l0 {
		goto aj
	}
	cb = 0
s:
	m.G0 = b + 256
	return cb
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
ak:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37]))) = l0
	aI = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[38]))) = aI
	bn = 0
	if aI != 0 {
		goto al
	}
	c = bn
	d = 1
a:
	hv = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[37])))
	if e8 == 0 {
		goto am
	}
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[38])))
	if c^1|base.B2i32(hx == 0) != 0 {
		bm = e8
		goto an
	}
	ca = m.G1
	Fn3724(m, ca+17721, d, ca+1218)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	if e9 == 0 {
		goto c
	}
	bm = e9
an:
	hy = m.G1
	*(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[37]))) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fa {
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fb
	if fb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
c:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[37])))
	if hE != 0 {
		goto ao
	}
	fc = -1
ap:
	cb = fc
	goto s
aj:
	ff = m.G1
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetString(m, fh, ff+100578)
	a = m.M
	cb = -1
	goto s
al:
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
aq:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[39]))) = ch
	if ch == 0 {
		c = bn
		d = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40]))) = cj
	if cj == 0 {
		c = bn
		d = 1
		goto a
	}
	ck = 0
	bo = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
	fj = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	fk = m.Env.PyObject_SetAttrString(m, fi, bo+88099, fj)
	a = m.M
	if !(ck <= fk) {
		c = ck
		d = 1
		goto a
	}
	fl = m.G7
	bp = *(*int32)(unsafe.Add(a, uint32(fl)))
	if bp&-65536 == 51314688 {
		goto ar
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bp) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bp)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq + 17726
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq + 57703
	cm = b + 48
	fm = m.Env.PyOS_snprintf(m, cm, int32(200), bq+79118, b+cl)
	a = m.M
	cn = 1
	br = 0
	fn = m.Env.PyErr_WarnEx(m, br, cm, cn)
	a = m.M
	if fn < br {
		c = br
		d = cn
		goto a
	}
ar:
	co = 0
	fo = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[41]))) = cp
	if cp == 0 {
		c = co
		d = 1
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+106951, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[42]))) = cs
	if cs == 0 {
		c = cq
		d = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+106951, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43]))) = cv
	if cv == 0 {
		c = ct
		d = 1
		goto a
	}
	bs = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bs, int32(875))
	a = m.M
	if o == bs {
		c = bs
		d = 1
		goto a
	}
	ai = o + 16
	cw = 0
	cx = cw
	bt = cw
as:
	fp = m.G1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+284400+bt))))
	T = cx
	aJ = fq | 65280
	C = bt + 1
at:
	if aJ&1 == 0 {
		goto au
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+284400+C))))
	*(*uint8)(unsafe.Add(a, uint32(ai+T))) = uint8(fs)
	cy = 1
	aL = T + cy
	aM = C + cy
av:
	if 875 <= uint32(aL) {
		goto aw
	}
	if aJ&512 == 0 {
		cx = aL
		bt = aM
		goto as
	}
	T = aL
	aJ = int32(uint32(aJ) >> 1)
	C = aM
	goto at
aw:
	if aM != 613 {
		goto ax
	}
	by = 0
	aN = by
	bz = by
	bA = by
ay:
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+284176+aN))))
	cC = fx & 127
	cD = 0
	aO = m.Env.PyUnicode_DecodeUTF8(m, ai+bz, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	if aO == cD {
		aP = aO
		goto t
	}
	if uint32(bA) < 8 {
		aP = aO
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = fy
t:
	if aP != 0 {
		goto az
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	c = 0
	d = 1
	goto a
au:
	cz = C + 2
	ft = m.G1
	cA = ft + 284400 + C
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bu = cB & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aA
	}
	bv = cz
	aK = aj
	bw = bu
u:
	bx = aK + 3
	if bx == 0 {
		goto aB
	}
	base.MemoryCopy(m, ai+T, ai+(T-(bw+aK))+-3, bx)
aB:
	aL = bx + T
	aM = bv
	goto av
aA:
	if !(base.I32_extend8_s(aj) < 0) {
		bv = cz
		aK = aj & 31
		bw = aj<<2&384 + bu
		goto u
	}
	fu = m.G1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+284400+C+2))))
	bv = C + 3
	aK = fv
	bw = aj<<7&16256 + bu
	goto u
v:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = e6
	d = e7
	goto a
ax:
	hs = m.G1
	ht = m.G6
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+77622)
	a = m.M
	b8 = 0
	b9 = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e4 {
		c = b8
		d = b9
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e5
	if e5 != 0 {
		c = b8
		d = b9
		goto a
	}
	e6 = b8
	e7 = b9
	goto v
aC:
	fA = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, ai+cG, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[44]))) = cI
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI != 0 {
		goto aD
	}
	bB = 0
	bC = 1
	if 1073741823 < aQ {
		c = bB
		d = bC
		goto a
	}
	cJ = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ == 0 {
		e6 = bB
		e7 = bC
		goto v
	}
	c = bB
	d = bC
	goto a
az:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(fz+936388+aN+92))) = aP
	cG = bz + cC
	cH = bA + 1
	if cH != 54 {
		aN = aN + 4
		bz = cG
		bA = cH
		goto ay
	}
	goto aC
aD:
	if 1073741823 < aQ {
		goto w
	}
	cK = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bD = 92
aE:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB+936388+bD)))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		goto l
	}
	cL = bD + 4
	if cL != 312 {
		bD = cL
		goto aE
	}
	fE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	cM = 1
	ak = m.Env.PyTuple_Pack(m, cM, b)
	a = m.M
	if ak == 0 {
		goto aF
	}
	cN = m.G1
	cO = Fn3711(m, 0, cN+756880, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[45]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		cR = cO
		goto aG
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[45])))
	cR = fG
aG:
	if cR != 0 {
		goto aI
	}
aF:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		c = 1
		d = cM
		goto a
	}
aI:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI != 0 {
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[46])))
	if fK == 0 {
		goto aJ
	}
	bE = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	fM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[47])))
	fN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[48])))
	fO = m.Env.PyObject_SetAttr(m, fL, fM, fN)
	a = m.M
	if fO < 0 {
		goto d
	}
aJ:
	bF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bF == 0 {
		goto d
	}
	fP = m.G1
	fQ = m.Env.PyDict_GetItemString(m, bF, fP+17726)
	a = m.M
	if fQ != 0 {
		goto aK
	}
	cS = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[37])))
	fS = m.Env.PyDict_SetItemString(m, bF, cS+17726, fR)
	a = m.M
	if fS < 0 {
		goto d
	}
aK:
	y = m.G1
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52]))) = y + 936688
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))) = y + 936652
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))) = y + 936628
	fT = Fn3712(m)
	a = m.M
	if fT < 0 {
		goto d
	}
	fU = Fn3713(m)
	a = m.M
	if fU < 0 {
		goto d
	}
	fV = Fn3714(m)
	a = m.M
	if fV < 0 {
		goto d
	}
	cT = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	cU = 1
	fX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[56])))
	D = Fn3715(m, fX, b+48, cU)
	a = m.M
	if D != 0 {
		goto aL
	}
	c = 1
	d = cU
	goto a
d:
	e3 = 1
	c = e3
	d = e3
	goto a
aL:
	cV = 1
	fY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[55])))
	U = Fn3716(m, D, cW)
	a = m.M
	if U == 0 {
		L = cV
		N = D
		goto e
	}
	cX = 0
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[38])))
	f1 = m.Env.PyDict_SetItem(m, f0, cW, U)
	a = m.M
	if f1 < cX {
		H = cV
		I = D
		J = cX
		K = U
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c2 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2
	bH = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	E = Fn3715(m, f3, b+48, bH)
	a = m.M
	if E != 0 {
		goto aM
	}
	c = bH
	d = 3
	goto a
h:
	if O == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eX {
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eY
	if eY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eZ {
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e0
	if e0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	bl = 1
	if R == 0 {
		c = bl
		d = P
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e1 {
		c = bl
		d = P
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e2
	if e2 != 0 {
		c = bl
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = bl
	d = P
	goto a
z:
	eT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eT {
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eU
	if eU != 0 {
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	O = bf
	P = bg
	Q = bh
	R = bi
	S = bj
	goto h
i:
	if aH == 0 {
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		goto h
	}
	bf = aC
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	goto z
A:
	eR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eR {
		aC = a8
		aD = a9
		aE = ba
		aF = bb
		aG = bc
		aH = be
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eS
	if eS != 0 {
		aC = a8
		aD = a9
		aE = ba
		aF = bb
		aG = bc
		aH = be
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aC = a8
	aD = a9
	aE = ba
	aF = bb
	aG = bc
	aH = be
	goto i
j:
	if aA == 0 {
		aC = av
		aD = aw
		aE = ax
		aF = ay
		aG = az
		aH = aB
		goto i
	}
	a8 = av
	a9 = aw
	ba = ax
	bb = ay
	bc = az
	bd = aA
	be = aB
	goto A
B:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eP {
		av = a0
		aw = a1
		ax = a2
		ay = a3
		az = a4
		aA = a6
		aB = a7
		goto j
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eQ
	if eQ != 0 {
		av = a0
		aw = a1
		ax = a2
		ay = a3
		az = a4
		aA = a6
		aB = a7
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	av = a0
	aw = a1
	ax = a2
	ay = a3
	az = a4
	aA = a6
	aB = a7
	goto j
b:
	eN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if u == 0 {
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = v
		aB = w
		goto j
	}
	a0 = p
	a1 = q
	a2 = r
	a3 = s
	a4 = t
	a5 = u
	a6 = v
	a7 = w
	goto B
p:
	p = b0
	q = b1
	n = b2
	r = b3
	s = b4
	t = b5
	u = 0
	v = b6
	w = b7
	goto b
D:
	au = 0
	b0 = au
	b1 = eK
	b2 = eL
	b3 = au
	b4 = eM
	b5 = au
	b6 = au
	b7 = au
	goto p
e:
	eK = L
	eL = N
	eM = 0
	goto D
f:
	at = 0
	p = at
	q = H
	n = I
	r = at
	s = J
	t = at
	u = K
	v = at
	w = at
	goto b
aM:
	c3 = 3
	f4 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[57])))
	V = Fn3716(m, E, c4)
	a = m.M
	if V == 0 {
		L = c3
		N = E
		goto e
	}
	c5 = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[38])))
	f7 = m.Env.PyDict_SetItem(m, f6, c4, V)
	a = m.M
	if f7 < c5 {
		H = c3
		I = E
		J = c5
		K = V
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	aR = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f8
	hF = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = hF
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f9
	da = 4
	ga = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	i = Fn3715(m, ga, b+48, da)
	a = m.M
	if i == 0 {
		c = bH
		d = da
		goto a
	}
	aS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[61])))
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[63])))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	z = 4
	de = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	W = Fn3716(m, i, de)
	a = m.M
	if W == 0 {
		L = z
		N = i
		goto e
	}
	df = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[38])))
	gd = m.Env.PyDict_SetItem(m, gc, de, W)
	a = m.M
	if gd < df {
		H = z
		I = i
		J = df
		K = W
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto G
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	X = Fn3716(m, i, dd)
	a = m.M
	if X == 0 {
		L = z
		N = i
		goto e
	}
	di = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[38])))
	gg = m.Env.PyDict_SetItem(m, gf, dd, X)
	a = m.M
	if gg < di {
		H = z
		I = i
		J = di
		K = X
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn3716(m, i, dc)
	a = m.M
	if Y == 0 {
		L = z
		N = i
		goto e
	}
	dl = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[38])))
	gj = m.Env.PyDict_SetItem(m, gi, dc, Y)
	a = m.M
	if gj < dl {
		H = z
		I = i
		J = dl
		K = Y
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	Z = Fn3716(m, i, db)
	a = m.M
	if Z == 0 {
		L = z
		N = i
		goto e
	}
	do = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[38])))
	gm = m.Env.PyDict_SetItem(m, gl, db, Z)
	a = m.M
	if gm < do {
		H = z
		I = i
		J = do
		K = Z
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto K
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	dt = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gn
	bI = 1
	gp = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[65])))
	F = Fn3715(m, gp, b+48, bI)
	a = m.M
	if F == 0 {
		c = bI
		d = 5
		goto a
	}
	du = 5
	gq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[64])))
	aa = Fn3716(m, F, dv)
	a = m.M
	if aa == 0 {
		L = du
		N = F
		goto e
	}
	dw = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[38])))
	gt = m.Env.PyDict_SetItem(m, gs, dv, aa)
	a = m.M
	if gt < dw {
		H = du
		I = F
		J = dw
		K = aa
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[64])))
	ab = Fn3717(m, gv)
	a = m.M
	if ab == 0 {
		c = bI
		d = 9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bJ = 0
	dB = 9
	f = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if f == bJ {
		eK = dB
		eL = ab
		eM = bJ
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto N
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dE + 1
aN:
	e = Fn3718(m, f)
	a = m.M
	if e == 0 {
		al = 0
		p = al
		q = dB
		n = f
		r = al
		s = bJ
		t = al
		u = f
		v = al
		w = al
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		am = 0
		a0 = am
		a1 = 9
		a2 = am
		a3 = am
		a4 = am
		a5 = f
		a6 = e
		a7 = am
		goto B
	}
	bK = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[66])))
	gy = m.G14
	gz = m.Env.PyDict_SetItem(m, g, gx, gy)
	a = m.M
	if gz < bK {
		goto P
	}
	j = Fn3719(m, e, g)
	a = m.M
	if j == 0 {
		goto P
	}
	bL = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	gA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68])))
	gB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[69])))
	h = Fn3720(m, j, e, dH, dH, g, gA, gB)
	a = m.M
	if h != 0 {
		goto aO
	}
	bM = 0
	p = bM
	q = 9
	n = g
	r = bM
	s = bK
	t = bM
	u = f
	v = e
	w = j
	goto b
P:
	aZ = 0
	p = aZ
	q = 9
	n = g
	r = aZ
	s = bK
	t = aZ
	u = f
	v = e
	w = aZ
	goto b
aO:
	if e == f {
		goto aP
	}
	dI = 0
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, h, gC+88431, f)
	a = m.M
	if gD < dI {
		ar = dI
		as = f
		goto g
	}
aP:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto Q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aQ
	}
	bN = 0
	b0 = h
	b1 = 9
	b2 = g
	b3 = bN
	b4 = bN
	b5 = bN
	b6 = e
	b7 = j
	goto p
q:
	eJ = 0
	p = h
	q = bX
	n = g
	r = eJ
	s = bY
	t = eJ
	u = bZ
	v = e
	w = j
	goto b
g:
	bX = 9
	bY = ar
	bZ = as
	goto q
aQ:
	dL = 0
	dM = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[70])))
	gF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[71])))
	gG = m.Env.PyDict_SetItem(m, k, gE, gF)
	a = m.M
	if gG < dL {
		ar = dL
		as = k
		goto g
	}
	dN = 0
	dO = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[72])))
	gI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[73])))
	gJ = m.Env.PyDict_SetItem(m, k, gH, gI)
	a = m.M
	if gJ < dN {
		ar = dN
		as = k
		goto g
	}
	dP = 0
	dQ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[74])))
	gL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[75])))
	gM = m.Env.PyDict_SetItem(m, k, gK, gL)
	a = m.M
	if gM < dP {
		ar = dP
		as = k
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gO = m.G9
	gP = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[76])))
	if gN != gO {
		goto aR
	}
	gQ = m.Env.PyDict_SetItem(m, h, dR, k)
	a = m.M
	dS = gQ
aS:
	dT = 0
	if dS < dT {
		ar = dT
		as = k
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bO = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[67])))
	l = Fn3721(m, j, gT, e, h, g)
	a = m.M
	if l != 0 {
		goto aT
	}
	dW = 0
	b0 = h
	b1 = 9
	b2 = g
	b3 = dW
	b4 = dW
	b5 = bO
	b6 = e
	b7 = j
	goto p
aR:
	gR = m.Env.PyObject_SetItem(m, h, dR, k)
	a = m.M
	dS = gR
	goto aS
aT:
	gU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	ac = 8
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[61])))
	A = Fn3717(m, gW)
	a = m.M
	if A == 0 {
		dX = 0
		p = h
		q = ac
		n = g
		r = dX
		s = dX
		t = bO
		u = l
		v = e
		w = j
		goto b
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[59])))
	ad = Fn3717(m, gY)
	a = m.M
	if ad == 0 {
		p = h
		q = ac
		n = g
		r = A
		s = 0
		t = bO
		u = l
		v = e
		w = j
		goto b
	}
	gZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gZ
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	dY = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	G = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[78])))
	if G == aT {
		p = h
		q = ac
		n = g
		r = A
		s = ad
		t = aT
		u = l
		v = e
		w = j
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ + 1
aU:
	an = m.Env.PyObject_Vectorcall(m, ad, b+52, int32(-2147483648), G)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	if an == 0 {
		p = h
		q = ac
		n = g
		r = A
		s = 0
		t = aT
		u = l
		v = e
		w = j
		goto b
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = Fn3722(m, A, b+52, -2147483647, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if ao == 0 {
		bX = ac
		bY = 0
		bZ = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	ae = Fn3722(m, ao, b+52, -2147483647, bP)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		goto W
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if ae == 0 {
		bX = ac
		bY = bP
		bZ = l
		goto q
	}
	eb = 0
	ec = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[38])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[67])))
	g3 = m.Env.PyDict_SetItem(m, g1, g2, ae)
	a = m.M
	if !(eb <= g3) {
		p = h
		q = 9
		n = g
		r = 0
		s = eb
		t = ae
		u = l
		v = e
		w = j
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto Y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto aa
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < en {
		goto ac
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eo
	if eo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	bQ = 1
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[63])))
	af = Fn3717(m, g5)
	a = m.M
	if af == 0 {
		c = bQ
		d = 23
		goto a
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[67])))
	ap = Fn3717(m, g7)
	a = m.M
	if ap != 0 {
		goto aV
	}
	bT = 0
	bU = 23
	bV = af
ad:
	bW = 0
	bf = bT
	bg = bU
	bh = bW
	bi = bW
	bj = bW
	bk = bV
	goto z
k:
	aY = 0
	a8 = aY
	a9 = aV
	ba = aY
	bb = aW
	bc = aY
	bd = aX
	be = aY
	goto A
aV:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	ag = Fn3722(m, af, b+52, -2147483647, ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eq {
		goto ae
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = er
	if er != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	es = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < es {
		goto af
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = et
	if et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	if ag == 0 {
		c = bQ
		d = 23
		goto a
	}
	eu = 0
	ev = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[38])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[79])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, ag)
	a = m.M
	if !(eu <= ha) {
		aV = 23
		aW = eu
		aX = ag
		goto k
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ew {
		goto ag
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ex
	if ex != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bQ
		d = 26
		goto a
	}
	ey = 0
	bR = 26
	ez = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	hc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[81])))
	hd = m.Env.PyDict_SetItem(m, x, hb, hc)
	a = m.M
	if hd < ey {
		aV = bR
		aW = ey
		aX = x
		goto k
	}
	bS = 0
	eA = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[82])))
	hf = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[67])))
	hg = m.Env.PyDict_SetItem(m, x, he, hf)
	a = m.M
	if hg < bS {
		aV = bR
		aW = bS
		aX = x
		goto k
	}
	aU = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[83])))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[68])))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[38])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[84])))
	B = Fn3723(m, hh, hi, hj, hk)
	a = m.M
	if B == 0 {
		aV = bR
		aW = bS
		aX = x
		goto k
	}
	hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	if aq == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	eB = 0
	eC = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[38])))
	hn = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[83])))
	ho = m.Env.PyDict_SetItem(m, hm, hn, B)
	a = m.M
	if !(eB <= ho) {
		bT = eB
		bU = 26
		bV = B
		goto ad
	}
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto ah
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	eF = 0
	eG = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[38])))
	hq = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[85])))
	hr = m.Env.PyDict_SetItem(m, hp, hq, ah)
	a = m.M
	if !(eF <= hr) {
		bT = eF
		bU = 1
		bV = ah
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eH {
		goto c
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eI
	if eI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
am:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	hA = m.G1
	hB = m.G3
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+17721)
	a = m.M
	goto c
ao:
	fc = 0
	goto ap
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fR, c, b, fS, fT, cn, fU, fV, fW, co, ab, cp, fX, fY, cq, cr int32
	var aT, fZ, cs, ct, aU, by, aV, bz, bA, cu, cv, cw, bB, f0, f1, d int32
	var H, ac, cx, p, f2, f3, cy, f4, bC, cz, bD, cA, cB, bE, bF, cC int32
	var cD, f5, f6, f7, cE, cF, cG, f8, bG, f9, ad, cH, cI, ga, gb, gc int32
	var cJ, q, gd, ge, ae, af, cK, cL, bH, bI, cM, cN, I, D, aW, aX int32
	var gf, gg, cO, h, cP, cQ, cR, cS, cT, gh, gi, cU, cV, cW, cX, cY int32
	var aY, gj, cZ, gk, bJ, aZ, a0, a1, c0, ag, c1, a2, c2, c3, c4, gl int32
	var bK, gm, ah, c5, c6, gn, gp, gq, c7, r, gr, gs, bL, bM, c8, c9 int32
	var da, db, N, ai, dc, dd, gt, de, i, df, dg, dh, di, s, J, dj int32
	var gu, gv, dk, dl, dm, a3, bN, gw, dn, gx, bO, a4, a5, a6, do, e int32
	var a7, O, t, gy, gz, dp, gA, bP, dq, bQ, dr, ds, bR, bS, dt, du int32
	var gB, gC, gD, dv, dw, f, aj, dx, gE, gF, dy, dz, a8, dA, gG, dB int32
	var bT, dC, dD, ak, gH, gI, gJ, gK, bU, dE, dF, gL, gM, gN, a9, dG int32
	var bV, dH, bW, dI, dJ, al, am, dK, dL, j, dM, dN, gO, bX, E, an int32
	var dO, gP, gQ, dP, dQ, dR, dS, dT, ao, ap, ba, dU, dV, bb, dW, dX int32
	var gR, gS, gT, dY, gU, bY, gV, aq, dZ, d0, gW, gX, gY, d1, u, gZ int32
	var g0, bZ, b0, d2, d3, d4, d5, K, P, d6, d7, g1, g2, g3, g4, L int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bc, ej, ek, el, g5 int32
	var b1, g6, ar, em, g7, en, eo, g8, g9, ha, b2, hb, as, b3, ep, eq int32
	var at, b4, er, hc, es, b5, et, hd, eu, b6, ev, he, ew, bd, ex, ey int32
	var v, Q, au, F, R, hf, hg, ez, hh, b7, eA, b8, eB, eC, b9, ca int32
	var eD, eE, hi, hj, hk, S, eF, eG, eH, eI, eJ, g, w, eK, eL, eM int32
	var hl, hm, eN, eO, be, eP, hn, eQ, cb, eR, eS, av, ho, hp, hq, hr int32
	var cc, eT, eU, eV, hs, ht, hu, bf, eW, cd, eX, eY, ce, eZ, aw, ax int32
	var e0, e1, k, e2, e3, hv, cf, G, ay, e4, hw, hx, e5, e6, e7, e8 int32
	var e9, az, aA, bg, fa, fb, bh, fc, fd, aB, cg, fe, hy, ff, ch, fg int32
	var hz, fh, hA, fi, hB, hC, bi, fj, fk, fl, fm, fn, fo, fp, hD, fq int32
	var fr, hE, hF, hG, fs, ft, fu, bj, bk, bl, bm, fv, T, U, V, W int32
	var ci, fw, fx, fy, cj, hH, fz, fA, hI, hJ, hK, X, Y, Z, aa, fB int32
	var aC, aD, aE, fC, ck, cl, cm, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, bn, bo, bp, bq, br, bs, bt, fD, fE, x, y, z int32
	var A, B, C, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, l, n, o int32
	var hL, fP, fQ, aS, bu, bv, bw, bx int32
	_, _, _, _, _, _ = gK, gN, hr, hu, hG, hK
	fR = m.G0
	c = fR - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fS {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
		bw = c
		bx = 0
	}
q:
	m.G0 = bw + 112
	return bx
h:
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = -1
	Fn4670(m, aS)
	a = m.M
	bw = bu
	bx = bv
	goto q
a:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hL != 0 {
		goto aH
	}
	aS = l
	bu = n
	bv = 0
	goto h
b:
	if A == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if B == 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		l = l0
		n = c
		o = z
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = l0
	n = c
	o = z
	goto a
L:
	fD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fD {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE
	if fE != 0 {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	x = bn
	y = bo
	z = bp
	A = br
	B = bs
	C = bt
	goto b
i:
	if aO == 0 {
		x = aL
		y = aM
		z = aN
		A = aP
		B = aQ
		C = aR
		goto b
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	goto L
e:
	aL = aF
	aM = aG
	aN = aH
	aO = aI
	aP = 0
	aQ = aJ
	aR = aK
	goto i
v:
	cm = 0
	aF = cm
	aG = cm
	aH = ck
	aI = d
	aJ = cl
	aK = cm
	goto e
M:
	ck = 1223
	cl = 0
	goto v
f:
	fC = 0
	aL = fC
	aM = fC
	aN = J
	aO = d
	aP = aC
	aQ = aD
	aR = aE
	goto i
c:
	fB = 0
	aF = fB
	aG = fB
	aH = X
	aI = Y
	aJ = Z
	aK = aa
	goto e
N:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = 0
	hH = Fn4931(m)
	a = m.M
	if hH == cj {
		goto aI
	}
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
P:
	X = 1225
	Y = d
	Z = s
	aa = e
	goto c
Q:
	X = 1226
	Y = d
	Z = 0
	aa = e
	goto c
d:
	ci = 0
	bn = ci
	bo = T
	bp = U
	bq = V
	br = W
	bs = ci
	bt = ci
	goto L
j:
	fv = 0
	x = fv
	y = bj
	z = bk
	A = bl
	B = fv
	C = bm
	goto b
R:
	fu = 0
	bj = fu
	bk = fs
	bl = ft
	bm = fu
	goto j
S:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = m.G13
	if eM == hl {
		goto aJ
	}
	hm = m.G11
	if eM != hm {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN != 2 {
		av = eN
		goto T
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eP {
		eQ = eO
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eP + 1
	hn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eQ = hn
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eR <= 1073741823 {
		eY = eR
		ce = cb
		eZ = be
		goto U
	}
	aw = cb
	ax = be
V:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		az = aw
		aA = ax
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 == 0 {
		e7 = aw
		e8 = g
		e9 = ax
		goto W
	}
	az = aw
	aA = ax
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if bg == 0 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if bh == 0 {
		goto x
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto x
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	aB = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aB != 0 {
		goto aM
	}
	fs = 1231
	ft = w
	goto R
l:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aS = l0
		bu = c
		bv = eH
		goto h
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aS = l0
	bu = c
	bv = eJ
	goto h
aN:
	eD = m.T0[Q].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if eD != 0 {
		g = eD
		w = v
		eK = Q
		eL = au
		goto S
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		S = v
		goto l
	}
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn4694(m, eE, hj)
	a = m.M
	if hk != 0 {
		goto aO
	}
	fs = 1230
	ft = v
	goto R
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hg = m.G11
	ez = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hf != hg {
		goto aP
	}
	if ez <= R {
		S = F
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh+R<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eA < 1073741824 {
		eC = eA
		b9 = b7
		goto Z
	}
	ca = b7
aa:
	g = ca
	w = F
	eK = 0
	eL = R + 1
	goto S
m:
	if Q != 0 {
		goto aN
	}
	F = v
	R = au
	goto Y
g:
	cx = c + 100
	p = ac
y:
	if H != 0 {
		goto aQ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto aR
	}
	if cy <= p {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(f4+p<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cz < 1073741824 {
		cB = cz
		bE = bC
		goto ab
	}
	bF = bC
ac:
	ag = p + 1
	c1 = bF
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if a2 == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[86])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[87])))
	gm = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bK, gm)
	a = m.M
	if ah == 0 {
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		r = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	r = ah
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gs = m.G32
	if gr == gs {
		goto aU
	}
	N = 0
	ai = r
	dc = -2147483647
	dd = cx
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gt
	de = 0
	i = Fn4655(m, ai, dd, dc, de)
	a = m.M
	if N == de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto ae
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	s = 0
	J = 1223
	if i == s {
		ck = J
		cl = s
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gu = m.G11
	if dj == gu {
		goto aW
	}
	gv = m.G13
	if dj != gv {
		goto aX
	}
aW:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if dk <= 1073741823 {
		goto aY
	}
	e = i
	a7 = 0
	O = 0
B:
	t = a7
C:
	if O != 0 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gy != gz {
		goto a0
	}
	if dp <= t {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gA+t<<2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dq < 1073741824 {
		ds = dq
		bR = bP
		goto af
	}
	bS = bP
ag:
	f = bS
	aj = t + 1
a1:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G13
	if dx == gE {
		goto a2
	}
	gF = m.G11
	if dx != gF {
		goto a3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dy != 2 {
		ak = dy
		goto ah
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		dB = dz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	gG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dB = gG
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dC <= 1073741823 {
		bW = bT
		dI = a8
		dJ = dC
		goto ai
	}
	al = bT
	am = a8
aj:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		ao = al
		ap = am
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL == 0 {
		dR = al
		dS = am
		dT = f
		goto ak
	}
	ao = al
	ap = am
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if ba == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if bb == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gT = m.Env.PySet_Add(m, gR, gS)
	a = m.M
	if gT != -1 {
		goto a5
	}
	X = 1224
	Y = d
	Z = s
	aa = e
	goto c
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	if l2 == bB {
		goto a6
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = cw
	Q = f0
	au = f1
	goto m
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	if l2 != 0 {
		goto a7
	}
	X = 1227
	Y = aU
	Z = by
	aa = aV
	goto c
aE:
	fT = m.G5
	if l2 == fT {
		goto a8
	}
	cn = 1216
	if l2 == 0 {
		l = l0
		n = c
		o = cn
		goto a
	}
	fU = m.G1
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+38697)
	a = m.M
	l = l0
	n = c
	o = cn
	goto a
a8:
	co = m.Env.PySet_New(m, int32(0))
	a = m.M
	if co == 0 {
		l = l0
		n = c
		o = 1220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fX = m.G11
	if cp == fX {
		goto a9
	}
	fY = m.G13
	if cp != fY {
		goto ba
	}
a9:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		cr = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq + 1
	cr = 0
bb:
	d = ab
	H = cr
	ac = 0
	goto g
ba:
	aT = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if aT == 0 {
		l = l0
		n = c
		o = 1222
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	if cs != 0 {
		d = aT
		H = cs
		ac = -1
		goto g
	}
	ct = 0
	T = ct
	U = 1222
	V = aT
	W = ct
	goto d
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aU
	H = bz
	ac = bA
	goto g
a6:
	bj = bB
	bk = 1231
	bl = cw
	bm = 0
	goto j
bc:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto bd
	}
	X = 1227
	Y = d
	Z = 0
	aa = e
	goto c
n:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto al
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[86])))
	bG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[88])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bG, f9)
	a = m.M
	if ad == 0 {
		goto be
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		q = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH + 1
	q = ad
am:
	gd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = m.G32
	if gd == ge {
		goto bf
	}
	I = q
	D = 0
	aW = -2147483646
	aX = cx
F:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	gf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gg
	cO = 0
	h = Fn4655(m, I, aX, aW, cO)
	a = m.M
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto an
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	if h != 0 {
		goto bg
	}
	l = l0
	n = c
	o = 1230
	goto a
aQ:
	cC = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cC != 0 {
		ag = p
		c1 = cC
		goto aS
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto n
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn4694(m, cD, f6)
	a = m.M
	if f7 != 0 {
		goto bh
	}
	ck = 1222
	cl = 0
	goto v
ab:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cB + 1
	bF = bE
	goto ac
aR:
	if cy <= p {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cA {
		bF = bD
		goto ac
	}
	cB = cA
	bE = bD
	goto ab
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
be:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ao
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bi
	}
	l = l0
	n = c
	o = 1230
	goto a
ao:
	cJ = Fn4666(m, bG)
	a = m.M
	if cJ != 0 {
		q = cJ
		goto am
	}
	l = l0
	n = c
	o = 1230
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bf:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL + 1
bk:
	bH = 3
	bI = c + 96
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = ae
	D = af
	aW = bH
	aX = bI
	goto F
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G11
	if cT == gh {
		goto bl
	}
	gi = m.G13
	if cT != gi {
		goto bm
	}
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bn
	}
	F = h
	R = 0
	goto Y
ap:
	if 1073741823 < bJ {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	c0 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = aZ
	Q = a0
	au = a1
	goto m
bm:
	cX = 1230
	cY = 0
	aY = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aY != 0 {
		goto bo
	}
	T = cY
	U = cX
	V = h
	W = 0
	goto d
bn:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	bJ = cV
	aZ = h
	a0 = cW
	a1 = cW
	goto ap
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cZ == 0 {
		T = cY
		U = cX
		V = h
		W = aY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = gk
	aZ = aY
	a0 = cZ
	a1 = -1
	goto ap
aT:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn4666(m, bK)
	a = m.M
	if c7 == 0 {
		goto M
	}
	r = c7
	goto ad
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	N = bM
	ai = bL
	dc = 2
	dd = c + 96
	goto aV
ar:
	if 1073741823 < bO {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	do = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = a4
	a7 = a5
	O = a6
	goto B
aX:
	a3 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if a3 != 0 {
		goto bs
	}
	bN = 0
	aL = bN
	aM = bN
	aN = J
	aO = d
	aP = i
	aQ = s
	aR = bN
	goto i
aY:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	dm = 0
	bO = dl
	a4 = i
	a5 = dm
	a6 = dm
	goto ar
bs:
	gw = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	if dn == 0 {
		aC = i
		aD = s
		aE = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = gx
	a4 = a3
	a5 = -1
	a6 = dn
	goto ar
o:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		p = ag
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		p = ag
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ag
	goto y
aZ:
	dt = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dt != 0 {
		f = dt
		aj = t
		goto a1
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto o
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = Fn4694(m, du, gC)
	a = m.M
	if gD == 0 {
		X = J
		Y = d
		Z = s
		aa = e
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ds + 1
	bS = bR
	goto ag
a0:
	if dp <= t {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dr {
		bS = bQ
		goto ag
	}
	ds = dr
	bR = bQ
	goto af
ak:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	ao = dR
	ap = dS
	goto p
a3:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j == 0 {
		aC = f
		aD = s
		aE = e
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto as
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(gO)+112))
	E = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if E != 0 {
		goto bt
	}
	fw = 0
	goto N
ai:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	al = bW
	am = dI
	goto aj
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dG + 1
bv:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dH {
		al = bV
		am = a9
		goto aj
	}
	bW = bV
	dI = a9
	dJ = dH
	goto ai
ah:
	if ak < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	gH = m.G1
	gI = m.G34
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, gH+106415, c)
	a = m.M
	aC = f
	aD = s
	aE = e
	goto f
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dD == 2 {
		goto bu
	}
	ak = dD
	goto ah
bw:
	bU = 0
	if ak < bU {
		aC = f
		aD = bU
		aE = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dE = m.G1
	if ak == 1 {
		goto bx
	}
	dF = 29040
by:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE + dF
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, dE+55460, c+16)
	a = m.M
	aC = f
	aD = bU
	aE = e
	goto f
bx:
	dF = 106951
	goto by
bt:
	an = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if an == 0 {
		fw = 1
		goto N
	}
	dO = 0
	gP = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gQ = Fn4934(m, gP, 2)
	a = m.M
	if !(dO <= gQ) {
		aL = an
		aM = E
		aN = J
		aO = d
		aP = dO
		aQ = j
		aR = e
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		ao = an
		ap = E
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		ao = an
		ap = E
		goto p
	}
	dR = an
	dS = E
	dT = j
	goto ak
a5:
	dY = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[86])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[89])))
	gV = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bY, gV)
	a = m.M
	if aq == 0 {
		goto bz
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		u = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	u = aq
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g0 = m.G32
	if gZ == g0 {
		goto bA
	}
	K = 0
	P = u
	d6 = -2147483646
	d7 = c + 96 | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g3
	g4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[90])))
	if L == 0 {
		eh = K
		ei = P
		goto bC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d8 + 1
bD:
	d9 = m.Env.PyObject_Vectorcall(m, P, d7, d6, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if d9 != 0 {
		goto bE
	}
	eg = 0
	eh = eg
	ei = eg
bC:
	aF = eh
	aG = ei
	aH = 1225
	aI = d
	aJ = 0
	aK = e
	goto e
bz:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bF
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, d0, gX)
	a = m.M
	if gY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d1 = Fn4666(m, bY)
	a = m.M
	if d1 == 0 {
		goto P
	}
	u = d1
	goto at
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d2 + 1
bG:
	d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + 1
bH:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto aw
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	K = b0
	P = bZ
	d6 = 3
	d7 = c + 96
	goto bB
bE:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if bc == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	el = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[86])))
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[91])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b1, g6)
	a = m.M
	if ar == 0 {
		goto bI
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if em < 1073741824 {
		goto bJ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g7 == ar {
		t = aj
		goto C
	}
ax:
	goto bc
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 1073741823 < b3 {
		goto az
	}
	eq = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bI:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bK
	}
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, eo, g9)
	a = m.M
	if ha == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	b2 = Fn4666(m, b1)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b2
	b3 = hb
	goto ay
bJ:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	as = ar
	b3 = en
	goto ay
az:
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bd:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < er {
		es = b4
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = er + 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hc
bL:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = es
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < et {
		eu = b5
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = et + 1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eu = hd
bM:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eu
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ev {
		ew = b6
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ev + 1
	he = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = he
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bw = c
	bx = at
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	ca = b9
	goto aa
aP:
	if ez <= R {
		S = F
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F+R<<2+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eB {
		ca = b8
		goto aa
	}
	eC = eB
	b9 = b8
	goto Z
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	S = v
	goto l
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	fo = 1230
	fp = 0
	hD = Fn4931(m)
	a = m.M
	if hD != 0 {
		bj = fp
		bk = fo
		bl = w
		bm = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fl
	fq = m.G1
	if G != 0 {
		goto bO
	}
	fr = 29040
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fq + fr
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, fq+55460, c+80)
	a = m.M
	bj = fp
	bk = fo
	bl = w
	bm = G
	goto j
W:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	az = e7
	aA = e9
	goto k
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	G = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G != 0 {
		goto bR
	}
	fl = 0
	goto aA
aD:
	T = 0
	U = 1230
	V = g
	W = w
	goto d
aK:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bQ
	}
	goto aD
U:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY + 1
	aw = ce
	ax = eZ
	goto V
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eW + 1
bT:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= eX {
		aw = cd
		ax = bf
		goto V
	}
	eY = eX
	ce = cd
	eZ = bf
	goto U
T:
	if av < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106415, c+48)
	a = m.M
	goto aD
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eS == 2 {
		goto bS
	}
	av = eS
	goto T
bU:
	cc = 0
	eT = 1230
	if av < cc {
		T = cc
		U = eT
		V = g
		W = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	eU = m.G1
	if av == 1 {
		goto bV
	}
	eV = 29040
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU + eV
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, eU+55460, c+64)
	a = m.M
	T = cc
	U = eT
	V = g
	W = w
	goto d
bV:
	eV = 106951
	goto bW
bR:
	ay = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ay == 0 {
		fl = 1
		goto aA
	}
	e4 = 0
	hw = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hx = Fn4934(m, hw, 2)
	a = m.M
	if !(e4 <= hx) {
		x = e4
		y = ay
		z = 1230
		A = w
		B = k
		C = G
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		az = ay
		aA = G
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		az = ay
		aA = G
		goto k
	}
	e7 = ay
	e8 = k
	e9 = G
	goto W
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		ff = cg
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ff = hy
bX:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ff
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fg {
		fh = ch
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fg + 1
	hz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fh = hz
bY:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = fh
	hA = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < fi {
		goto bZ
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = fi + 1
bZ:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto K
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	if fk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bw = c
	bx = aB
	goto q
bO:
	fr = 106951
	goto bP
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fw
	fz = m.G1
	if E != 0 {
		goto b0
	}
	fA = 29040
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fz + fA
	hI = m.G34
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, fz+55460, c+32)
	a = m.M
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
b0:
	fA = 106951
	goto b1
aH:
	fP = 0
	Fn4949(m, fP)
	a = m.M
	fQ = m.G1
	Fn4659(m, fQ+21106, o, fQ+1823)
	a = m.M
	aS = l
	bu = n
	bv = fP
	goto h
}
func Fn6984(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, b, d6, bg, d7, d8, d9, bh, bi, aj, ax, bj, bk, bl, bm, bn int32
	var bo, ay, ea, eb, ec, ed, az, bp, aA, bq, ee, br, aB, ef, bs, eg int32
	var bt, bu, bv, bw, aC, bx, by, aD, ak, aE, aF, bz, eh, bA, bB, al int32
	var ei, am, ej, bC, aG, ek, el, em, bD, en, eo, aH, ep, eq, er, es int32
	var aI, et, eu, bE, ev, ew, aJ, ex, ey, ez, r, bF, eA, bG, L, eB int32
	var eC, eD, bH, bI, bJ, bK, aK, eE, k, eF, eG, s, bL, eH, bM, N int32
	var eI, eJ, eK, bN, bO, bP, bQ, aL, eL, eM, eN, t, bR, eO, bS, O int32
	var eP, eQ, eR, bT, bU, bV, bW, aM, eS, eT, eU, u, bX, eV, bY, P int32
	var eW, eX, eY, bZ, b0, b1, b2, aN, eZ, e0, e1, v, b3, e2, b4, Q int32
	var e3, e4, e5, b5, b6, b7, b8, aO, e6, e7, e8, w, b9, e9, ca, R int32
	var fa, fb, fc, cb, cc, cd, ce, aP, fd, fe, ff, x, cf, fg, cg, S int32
	var fh, fi, fj, ch, ci, cj, ck, aQ, fk, fl, fm, y, cl, fn, cm, T int32
	var fo, fp, fq, cn, co, cp, cq, aR, fr, fs, ft, z, cr, fu, cs, U int32
	var fv, fw, fx, ct, cu, cv, cw, aS, fy, fz, fA, A, cx, fB, cy, V int32
	var fC, fD, fE, cz, cA, cB, cC, aT, fF, fG, fH, B, cD, fI, cE, W int32
	var fJ, fK, fL, cF, cG, cH, cI, aU, fM, fN, fO, C, cJ, fP, cK, X int32
	var fQ, fR, fS, cL, cM, cN, cO, aV, fT, fU, fV, D, cP, fW, cQ, Y int32
	var fX, fY, fZ, cR, cS, cT, cU, aW, f0, f1, f2, E, cV, f3, cW, Z int32
	var f4, f5, f6, cX, cY, cZ, c0, aX, f7, f8, f9, F, c1, ga, c2, aa int32
	var gb, gc, gd, c3, c4, c5, c6, ab, c7, c8, ge, gf, gg, c9, da, i int32
	var j, e, h, f, db, dc, an, dd, de, df, d, c, gh, gi, gj, gk int32
	var gl, ae, af, gm, ao, dg, gn, ap, aY, ag, aZ, a0, a1, gp, gq, gr int32
	var gs, gt, dh, di, a2, dj, gu, aq, dk, o, a3, G, dl, n, dm, dn int32
	var a4, do, dp, dq, dr, ds, dt, gv, gw, du, dv, dw, ac, g, ad, ar int32
	var dx, dy, dz, dA, dB, dC, gx, H, as, dD, dE, gy, p, dF, gz, at int32
	var a5, ah, a6, a7, a8, gA, dG, dH, ai, a9, gB, ba, dI, dJ, dK, I int32
	var gC, gD, dL, bb, bc, gE, q, au, bd, av, dM, dN, be, J, dO, dP int32
	var dQ, dR, dS, gF, gG, dT, gH, dU, dV, l, gI, gJ, dW, K, gK, dX int32
	var dY, dZ, d0, d1, gL, aw, gM, d2, d3, gN, gO, d4, bf int32
	var gP, gQ, gR, gS, gT int64
	_, _, _ = ee, gw, gK
	d5 = m.G0
	b = d5 - 240
	m.G0 = b
	d6 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[92])))
	if bg == 0 {
		goto ab
	}
	if bg != l0 {
		goto ac
	}
	bf = 0
n:
	m.G0 = b + 240
	return bf
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
ad:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93]))) = aj
	ax = 0
	if aj != 0 {
		goto ae
	}
	d = ax
	c = 1
a:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[92])))
	if gi == 0 {
		goto af
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[93])))
	if d^1|base.B2i32(gk == 0) != 0 {
		goto e
	}
	gl = m.G1
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[94])))
	if af == 0 {
		goto h
	}
	gm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[95])))
	if ao < 1 {
		goto o
	}
	dg = ao + -1
	gn = *(*int32)(unsafe.Add(a, uint32(af+dg<<3)+4))
	if gn < c {
		goto h
	}
	if ao == 1 {
		goto o
	}
	ap = 0
	aY = dg
ag:
	ag = int32(uint32(aY-ap)>>1) + ap
	aZ = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+4))
	if c < aZ {
		a0 = ap
		a1 = ag
		goto ah
	}
	if c <= aZ {
		a2 = ag
		goto ai
	}
	a0 = ag + 1
	a1 = aY
ah:
	if a0 < a1 {
		ap = a0
		aY = a1
		goto ag
	}
	dh = ag
	di = aZ
aj:
	a2 = dh + base.B2i32(di < c)
ai:
	if ao <= a2 {
		goto h
	}
	dj = af + a2<<3
	gu = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if gu != c {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dk {
		l = aq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dk + 1
	l = aq
d:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[93])))
	dW = 0
	K = m.Env.PyFrame_New(m, ae, l, gJ, dW)
	a = m.M
	if K == dW {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c
	gK = m.Env.PyTraceBack_Here(m, K)
	a = m.M
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dX {
		goto p
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dY
	if dY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if K == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto e
	}
	d1 = K
al:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
e:
	gL = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[92])))
	if aw == 0 {
		goto f
	}
	gM = m.G1
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[92]))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto f
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3
	if d3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
f:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[92])))
	if gO != 0 {
		goto am
	}
	d4 = -1
an:
	bf = d4
	goto n
ac:
	d7 = m.G1
	d8 = m.G6
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+99182)
	a = m.M
	bf = -1
	goto n
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
ao:
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[96]))) = bl
	if bl == 0 {
		d = ax
		c = 1
		goto a
	}
	bm = m.G1
	bn = m.Env.PyImport_AddModuleRef(m, bm+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97]))) = bn
	if bn == 0 {
		d = ax
		c = 1
		goto a
	}
	bo = 0
	ay = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	eb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96])))
	ec = m.Env.PyObject_SetAttrString(m, ea, ay+88099, eb)
	a = m.M
	if !(bo <= ec) {
		d = bo
		c = 1
		goto a
	}
	ed = m.G7
	az = *(*int32)(unsafe.Add(a, uint32(ed)))
	if az&-65536 == 51314688 {
		goto ap
	}
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(b+bp))) = int32(uint32(az) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(az)>>(uint(bp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 93
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 57703
	bq = b + 32
	ee = m.Env.PyOS_snprintf(m, bq, int32(200), aA+79118, b)
	a = m.M
	br = 1
	aB = 0
	ef = m.Env.PyErr_WarnEx(m, aB, bq, br)
	a = m.M
	if ef < aB {
		d = aB
		c = br
		goto a
	}
ap:
	bs = 0
	eg = m.G1
	bt = m.Env.PyTuple_New(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[98]))) = bt
	if bt == 0 {
		d = bs
		c = 1
		goto a
	}
	bu = 0
	bv = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, bv+106951, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[99]))) = bw
	if bw == 0 {
		d = bu
		c = 1
		goto a
	}
	aC = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+106951, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[100]))) = by
	if by == aC {
		d = aC
		c = 1
		goto a
	}
	aD = 0
	ak = aD
	aE = aD
	aF = aD
aq:
	bz = m.G1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bz+417376+ak))))
	bA = eh & 31
	bB = 0
	al = m.Env.PyUnicode_DecodeUTF8(m, bz+417504+aE, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	if al == bB {
		am = al
		goto q
	}
	if uint32(aF) < 6 {
		am = al
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = ei
q:
	if am == 0 {
		goto r
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej+968276+ak+24))) = am
	bC = aF + 1
	if bC != 32 {
		ak = ak + 4
		aE = aE + bA
		aF = bC
		goto aq
	}
	aG = 24
ar:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek+968276+aG)))
	em = m.Env.PyObject_Hash(m, el)
	a = m.M
	if em == -1 {
		goto r
	}
	bD = aG + 4
	if bD != 152 {
		aG = bD
		goto ar
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[101])))
	if eo == 0 {
		goto as
	}
	aH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92])))
	eq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[102])))
	er = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[103])))
	es = m.Env.PyObject_SetAttr(m, ep, eq, er)
	a = m.M
	if es < 0 {
		goto g
	}
as:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	et = m.G1
	eu = m.Env.PyDict_GetItemString(m, aI, et+93)
	a = m.M
	if eu != 0 {
		goto at
	}
	bE = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	ew = m.Env.PyDict_SetItemString(m, aI, bE+93, ev)
	a = m.M
	if ew < 0 {
		goto g
	}
at:
	aJ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106])))
	r = Fn6985(m, ey, b+32, ez)
	a = m.M
	if r == 0 {
		goto g
	}
	bF = 1
	eA = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[104])))
	L = Fn6986(m, r, bG)
	a = m.M
	if L == 0 {
		i = bF
		j = r
		goto c
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[93])))
	eD = m.Env.PyDict_SetItem(m, eC, bG, L)
	a = m.M
	if eD < 0 {
		e = bF
		h = r
		f = L
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aK = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eE
	k = 1
	eF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	eG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
	s = Fn6985(m, eF, b+32, eG)
	a = m.M
	if s != 0 {
		goto au
	}
	d = k
	c = 2
	goto a
r:
	d = 0
	c = 1
	goto a
g:
	df = 1
	d = df
	c = df
	goto a
b:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	an = 1
	if f == 0 {
		d = an
		c = e
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		d = an
		c = e
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		d = an
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = an
	c = e
	goto a
c:
	e = i
	h = j
	f = 0
	goto b
au:
	bL = 2
	eH = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[107])))
	N = Fn6986(m, s, bM)
	a = m.M
	if N == 0 {
		i = bL
		j = s
		goto c
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[93])))
	eK = m.Env.PyDict_SetItem(m, eJ, bM, N)
	a = m.M
	if eK < 0 {
		e = bL
		h = s
		f = N
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto w
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aL = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[105])))
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[106])))
	t = Fn6985(m, eM, b+32, eN)
	a = m.M
	if t == 0 {
		d = k
		c = 3
		goto a
	}
	bR = 3
	eO = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[108])))
	O = Fn6986(m, t, bS)
	a = m.M
	if O == 0 {
		i = bR
		j = t
		goto c
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[93])))
	eR = m.Env.PyDict_SetItem(m, eQ, bS, O)
	a = m.M
	if eR < 0 {
		e = bR
		h = t
		f = O
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	aM = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[110])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[111])))
	u = Fn6985(m, eT, b+32, eU)
	a = m.M
	if u == 0 {
		d = k
		c = 4
		goto a
	}
	bX = 4
	eV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[109])))
	P = Fn6986(m, u, bY)
	a = m.M
	if P == 0 {
		i = bX
		j = u
		goto c
	}
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[93])))
	eY = m.Env.PyDict_SetItem(m, eX, bY, P)
	a = m.M
	if eY < 0 {
		e = bX
		h = u
		f = P
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aN = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[110])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[111])))
	v = Fn6985(m, e0, b+32, e1)
	a = m.M
	if v == 0 {
		d = k
		c = 5
		goto a
	}
	b3 = 5
	e2 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[112])))
	Q = Fn6986(m, v, b4)
	a = m.M
	if Q == 0 {
		i = b3
		j = v
		goto c
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[93])))
	e5 = m.Env.PyDict_SetItem(m, e4, b4, Q)
	a = m.M
	if e5 < 0 {
		e = b3
		h = v
		f = Q
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	aO = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[110])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	w = Fn6985(m, e7, b+32, e8)
	a = m.M
	if w == 0 {
		d = k
		c = 6
		goto a
	}
	b9 = 6
	e9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[113])))
	R = Fn6986(m, w, ca)
	a = m.M
	if R == 0 {
		i = b9
		j = w
		goto c
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[93])))
	fc = m.Env.PyDict_SetItem(m, fb, ca, R)
	a = m.M
	if fc < 0 {
		e = b9
		h = w
		f = R
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	aP = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[110])))
	ff = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	x = Fn6985(m, fe, b+32, ff)
	a = m.M
	if x == 0 {
		d = k
		c = 7
		goto a
	}
	cf = 7
	fg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[114])))
	S = Fn6986(m, x, cg)
	a = m.M
	if S == 0 {
		i = cf
		j = x
		goto c
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[93])))
	fj = m.Env.PyDict_SetItem(m, fi, cg, S)
	a = m.M
	if fj < 0 {
		e = cf
		h = x
		f = S
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aQ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[110])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[111])))
	y = Fn6985(m, fl, b+32, fm)
	a = m.M
	if y == 0 {
		d = k
		c = 8
		goto a
	}
	cl = 8
	fn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[115])))
	T = Fn6986(m, y, cm)
	a = m.M
	if T == 0 {
		i = cl
		j = y
		goto c
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[93])))
	fq = m.Env.PyDict_SetItem(m, fp, cm, T)
	a = m.M
	if fq < 0 {
		e = cl
		h = y
		f = T
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	aR = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	ft = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[118])))
	z = Fn6985(m, fs, b+32, ft)
	a = m.M
	if z == 0 {
		d = k
		c = 9
		goto a
	}
	cr = 9
	fu = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[116])))
	U = Fn6986(m, z, cs)
	a = m.M
	if U == 0 {
		i = cr
		j = z
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[93])))
	fx = m.Env.PyDict_SetItem(m, fw, cs, U)
	a = m.M
	if fx < 0 {
		e = cr
		h = z
		f = U
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto K
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	aS = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[117])))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	A = Fn6985(m, fz, b+32, fA)
	a = m.M
	if A == 0 {
		d = k
		c = 10
		goto a
	}
	cx = 10
	fB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[119])))
	V = Fn6986(m, A, cy)
	a = m.M
	if V == 0 {
		i = cx
		j = A
		goto c
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[93])))
	fE = m.Env.PyDict_SetItem(m, fD, cy, V)
	a = m.M
	if fE < 0 {
		e = cx
		h = A
		f = V
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	aT = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[117])))
	fH = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[118])))
	B = Fn6985(m, fG, b+32, fH)
	a = m.M
	if B == 0 {
		d = k
		c = 11
		goto a
	}
	cD = 11
	fI = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[120])))
	W = Fn6986(m, B, cE)
	a = m.M
	if W == 0 {
		i = cD
		j = B
		goto c
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[93])))
	fL = m.Env.PyDict_SetItem(m, fK, cE, W)
	a = m.M
	if fL < 0 {
		e = cD
		h = B
		f = W
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto N
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto O
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	aU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[117])))
	fO = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[118])))
	C = Fn6985(m, fN, b+32, fO)
	a = m.M
	if C == 0 {
		d = k
		c = 12
		goto a
	}
	cJ = 12
	fP = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[121])))
	X = Fn6986(m, C, cK)
	a = m.M
	if X == 0 {
		i = cJ
		j = C
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[93])))
	fS = m.Env.PyDict_SetItem(m, fR, cK, X)
	a = m.M
	if fS < 0 {
		e = cJ
		h = C
		f = X
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto P
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	aV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	fV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[118])))
	D = Fn6985(m, fU, b+32, fV)
	a = m.M
	if D == 0 {
		d = k
		c = 13
		goto a
	}
	cP = 13
	fW = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[122])))
	Y = Fn6986(m, D, cQ)
	a = m.M
	if Y == 0 {
		i = cP
		j = D
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[93])))
	fZ = m.Env.PyDict_SetItem(m, fY, cQ, Y)
	a = m.M
	if fZ < 0 {
		e = cP
		h = D
		f = Y
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto R
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto S
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	aW = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[117])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[118])))
	E = Fn6985(m, f1, b+32, f2)
	a = m.M
	if E == 0 {
		d = k
		c = 14
		goto a
	}
	cV = 14
	f3 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[123])))
	Z = Fn6986(m, E, cW)
	a = m.M
	if Z == 0 {
		i = cV
		j = E
		goto c
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[93])))
	f6 = m.Env.PyDict_SetItem(m, f5, cW, Z)
	a = m.M
	if f6 < 0 {
		e = cV
		h = E
		f = Z
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	aX = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[125])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[126])))
	F = Fn6985(m, f8, b+32, f9)
	a = m.M
	if F == 0 {
		d = k
		c = 15
		goto a
	}
	c1 = 15
	ga = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[124])))
	aa = Fn6986(m, F, c2)
	a = m.M
	if aa == 0 {
		i = c1
		j = F
		goto c
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[93])))
	gd = m.Env.PyDict_SetItem(m, gc, c2, aa)
	a = m.M
	if gd < 0 {
		e = c1
		h = F
		f = aa
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c3 {
		goto V
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	if c4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c5 {
		goto W
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c6
	if c6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto g
	}
	c7 = 0
	c8 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[93])))
	gf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[127])))
	gg = m.Env.PyDict_SetItem(m, ge, gf, ab)
	a = m.M
	if !(c7 <= gg) {
		e = 1
		h = ab
		f = c7
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = a3
	if o == a3 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dl + 1
aw:
	n = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if n == 0 {
		goto X
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dm + 1
X:
	dn = m.G1
	a4 = m.Env.PyCode_NewEmpty(m, dn+3122, dn+88, c)
	a = m.M
	if a4 != 0 {
		goto ax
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
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dq {
		goto Z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dr
	if dr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if n == 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt == 0 {
		d1 = n
		goto al
	}
	goto e
o:
	gt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dh = 0
	di = gt
	goto aj
af:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto f
	}
	gq = m.G1
	gr = m.G3
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	m.Env.PyErr_SetString(m, gs, gq+88)
	a = m.M
	goto f
i:
	ar = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = o
	if ar == 0 {
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto j
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if ad == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	if ac == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	gx = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[94])))
	if H != 0 {
		goto ay
	}
	as = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if as == 0 {
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[94]))) = as
	*(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[95]))) = 274877906945
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dE + 1
	l = g
	goto d
av:
	du = 0
	dv = m.G1
	dw = m.Env.PyCode_NewEmpty(m, dv+3122, dv+88, c)
	a = m.M
	if dw == du {
		goto e
	}
	ac = du
	g = dw
	ad = a3
	goto i
ax:
	gv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if gv == n {
		ac = n
		g = a4
		ad = G
		goto i
	}
	gw = m.Env.PyException_SetTraceback(m, o, n)
	a = m.M
	ac = n
	g = a4
	ad = G
	goto i
ay:
	gy = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[95])))
	if p < 1 {
		goto aa
	}
	dF = p + -1
	gz = *(*int32)(unsafe.Add(a, uint32(H+dF<<3)+4))
	if gz < c {
		I = p
		goto m
	}
	if p == 1 {
		goto aa
	}
	at = 0
	a5 = dF
az:
	ah = int32(uint32(a5-at)>>1) + at
	a6 = *(*int32)(unsafe.Add(a, uint32(H+ah<<3)+4))
	if c < a6 {
		a7 = at
		a8 = ah
		goto aA
	}
	if c <= a6 {
		ai = ah
		goto aB
	}
	a7 = ah + 1
	a8 = a5
aA:
	if a7 < a8 {
		at = a7
		a5 = a8
		goto az
	}
	dG = ah
	dH = a6
aC:
	ai = dG + base.B2i32(dH < c)
aB:
	if p <= ai {
		I = ai
		goto m
	}
	a9 = H + ai<<3
	gB = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if gB != c {
		I = ai
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = g
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dI + 1
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dJ {
		l = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dK
	if dK != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	l = g
	goto d
m:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[128])))
	if p != gD {
		q = p
		au = H
		goto aE
	}
	dL = p + 64
	bb = m.Env.PyMem_Realloc(m, H, dL<<3)
	a = m.M
	if bb == 0 {
		l = g
		goto d
	}
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[128]))) = dL
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[94]))) = bb
	gE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[95])))
	q = gE
	au = bb
aE:
	if q <= I {
		dT = q
		goto aF
	}
	bd = (q - I) & 3
	if bd == 0 {
		be = q
		goto aG
	}
	av = q<<3 + au + -8
	dM = bd
aH:
	gP = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = gP
	dN = dM + -1
	if dN != 0 {
		av = av + -8
		dM = dN
		goto aH
	}
	be = q - bd
aG:
	if 4294967292 < uint32(I-q) {
		goto aI
	}
	J = be<<3 + au + -32
	dO = be
aJ:
	dP = J + 24
	gQ = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(J+32))) = gQ
	dQ = J + 16
	gR = *(*int64)(unsafe.Add(a, uint32(dQ)))
	dR = J + 8
	gS = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = gS
	*(*int64)(unsafe.Add(a, uint32(dP))) = gR
	gT = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(dR))) = gT
	dS = dO + -4
	if I < dS {
		J = J + -32
		dO = dS
		goto aJ
	}
aI:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[95])))
	dT = gG
aF:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[95]))) = dT + 1
	dU = au + I<<3
	*(*int32)(unsafe.Add(a, uint32(dU))) = g
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = c
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
	l = g
	goto d
aa:
	gA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dG = 0
	dH = gA
	goto aC
am:
	d4 = 0
	goto an
}
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, ed, b, a8, a9, bB, ee, ef, W, eg, bC, eh, bD, ba, bE, ei int32
	var bF, ej, bG, bb, bH, ek, bI, el, bJ, bc, bK, em, bL, en, bM, bd int32
	var bN, eo, bO, ep, bP, eq, s, er, bQ, es, bR, et, bS, eu, bT, ev int32
	var X, ar, ew, ex, ey, bU, bV, as, bW, bX, at, bY, bZ, au, b0, b1 int32
	var av, b2, b3, b4, aw, ax, n, o, p, b5, c, b6, ez, b7, eA, be int32
	var eB, af, b8, b9, eC, eD, eE, ca, w, eF, eG, bf, bg, cb, cc, cd int32
	var ce, cf, ag, Y, cg, k, ch, ci, cj, ck, cl, eH, eI, cm, cn, co int32
	var cp, bh, ay, eJ, cq, eK, bi, az, aA, aB, cr, e, aC, ah, q, x int32
	var eL, eM, cs, eN, bj, ct, bk, cu, bl, cv, bm, cw, cx, eO, eP, eQ int32
	var cy, cz, f, aD, cA, cB, bn, eR, cC, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, aE, R, e3, e4, y, cD, cE, cF, aF, cG, e5, e6 int32
	var cH, cI, i, e7, bo, e8, cJ, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, aG, S, fk, fl, z, cK, cL, cM, aH, cN, fm, fn, cO, cP int32
	var fo, cQ, fp, bp, fq, ai, cR, cS, fr, fs, ft, cT, A, fu, fv, bq int32
	var br, cU, cV, cW, cX, Z, aj, cY, cZ, l, c0, c1, c2, c3, c4, fw int32
	var fx, c5, c6, c7, aI, fy, c8, fz, aJ, bs, aK, aL, c9, g, aM, ak int32
	var r, B, fA, fB, da, fC, bt, db, bu, dc, bv, dd, bw, de, df, fD int32
	var fE, fF, dg, dh, h, aN, di, dj, bx, fG, dk, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, aO, dl, T, dm, fS, fT, C, dn, do, dp int32
	var aP, dq, fU, fV, dr, ds, d, fW, by, fX, dt, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, aQ, U, f9, ga, D, du, dv, dw, dx, aR int32
	var dy, gb, gc, dz, dA, gd, bz, ge, dB, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, aS, V, gr, gs, E, dC, dD, dE, aT, dF, gt, gu int32
	var dG, dH, dI, aU, gv, aV, dJ, dK, gw, gx, gy, al, dL, gz, aW, dM int32
	var gA, gB, gC, gD, aa, aX, dN, dO, aY, aZ, a0, dP, t, F, G, H int32
	var I, dQ, dR, ab, ac, ad, ae, dS, dT, am, an, ao, J, K, L, dU int32
	var dV, u, v, dW, a1, a2, dX, N, O, P, dY, dZ, d0, d1, j, Q int32
	var a3, d2, d3, a4, d4, d5, a5, d6, d7, a6, d8, d9, a7, ea, eb, ap int32
	var aq int32
	var ec, gE, gF, gG int64
	_ = ey
	bA = 0
	ed = m.G0
	b = ed - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ec
	a8 = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	if l3 == bA {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 <= -1 {
		goto c
	}
	if a9 == 0 {
		goto J
	}
	if l2 != 0 {
		goto K
	}
	bB = 0
	ee = m.G1
	ef = Fn7665(m, l3, l1+l2<<2, b+32, b+64, bB, a9, ee+9583)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ef < bB {
		goto ay
	}
	if W != 0 {
		ba = W
		goto az
	}
	eg = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto aA
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
aA:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ba = bD
az:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bE != 0 {
		bb = bE
		goto aB
	}
	ei = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bF {
		goto aC
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bF + 1
aC:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bb = bG
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		bc = bH
		goto aD
	}
	ek = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bI {
		goto aE
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bI + 1
aE:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bc = bJ
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bK != 0 {
		bd = bK
		goto aF
	}
	em = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bL {
		goto aG
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bL + 1
aG:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bd = bM
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bN != 0 {
		aw = bN
		ax = ba
		n = bb
		o = bc
		p = bd
		goto L
	}
	eo = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bO {
		goto aH
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bO + 1
aH:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	aw = bP
	ax = ba
	n = bb
	o = bc
	p = bd
L:
	b5 = 0
	c = m.Env.PyList_New(m, b5)
	a = m.M
	if c != 0 {
		goto aI
	}
	b6 = m.G1
	Fn7625(m, b6+9571, 212, b6+2777)
	a = m.M
	j = b
	Q = 0
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if a3 == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if a4 == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if a5 == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if a6 == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d8 {
		goto t
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d9
	if d9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if a7 == 0 {
		ap = j
		aq = Q
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ea {
		ap = j
		aq = Q
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eb
	if eb != 0 {
		ap = j
		aq = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ap = j
	aq = Q
f:
	m.G0 = ap + 96
	return aq
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	b4 = m.G1
	Fn7625(m, b4+9571, 165, b4+2777)
	a = m.M
	ap = b
	aq = 0
	goto f
ay:
	if W == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 9583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 29040
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ar+106331, b)
	a = m.M
	goto c
J:
	if l2 != 0 {
		goto K
	}
	eq = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(eq)))
	if s < 1073741824 {
		goto aJ
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
aK:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
aL:
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = et
aM:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	aw = X
	ax = X
	n = X
	o = X
	p = X
	goto L
aN:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = s + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	if 1073741819 < s {
		goto M
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = s + 5
	goto M
aO:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = s + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	if s != 1073741821 {
		goto aN
	}
	goto aM
aP:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if s < 1073741822 {
		goto aO
	}
	goto aL
aJ:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	if s != 1073741823 {
		goto aP
	}
	goto aK
aI:
	ez = m.G5
	if aw == ez {
		i = b5
		goto g
	}
	b7 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132])))
	be = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[133])))
	eB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eA, be, eB)
	a = m.M
	if af == 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		w = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b8 + 1
	w = af
N:
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = m.G32
	if eF == eG {
		goto aR
	}
	cf = b + 36
	ag = w
	Y = 0
	cg = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	k = Fn7624(m, ag, cf, cg)
	a = m.M
	if Y == 0 {
		goto y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eH = m.G11
	if cl == eH {
		goto aT
	}
	eI = m.G13
	if cl != eI {
		goto aU
	}
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cm <= 1073741823 {
		goto aV
	}
	e = k
	aC = 0
	ah = 0
A:
	q = 0
	x = aC
B:
	if ah != 0 {
		goto aW
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eL != eM {
		goto aX
	}
	if cs <= x {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(eN+x<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ct < 1073741824 {
		bl = bj
		cv = ct
		goto P
	}
	bm = bj
Q:
	f = bm
	aD = x + 1
aY:
	if q == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G33
	if bn != eR {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		R = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
	R = f
R:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[134])))
	y = m.Env.PyUnicode_Concat(m, e4, R)
	a = m.M
	if y != 0 {
		goto a0
	}
	t = R
	F = 0
	G = f
	H = e
	I = 216
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto S
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if F == 0 {
		am = G
		an = H
		ao = I
		goto D
	}
	ab = F
	ac = G
	ad = H
	ae = I
E:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		am = ac
		an = ad
		ao = ae
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT
	if dT != 0 {
		am = ac
		an = ad
		ao = ae
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	am = ac
	an = ad
	ao = ae
D:
	if an == 0 {
		u = am
		v = ao
		goto a
	}
	J = am
	K = an
	L = ao
d:
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dU {
		u = J
		v = L
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dV
	if dV != 0 {
		u = J
		v = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = J
	v = L
a:
	dW = m.G1
	Fn7625(m, dW+9571, v, dW+2777)
	a = m.M
	N = b
	O = 0
	P = u
i:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto T
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if P == 0 {
		j = N
		Q = O
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		j = N
		Q = O
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		j = N
		Q = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = N
	Q = O
	goto e
j:
	dX = m.G1
	Fn7625(m, dX+9571, a1, dX+2777)
	a = m.M
	N = b
	O = 0
	P = a2
	goto i
z:
	a1 = 215
	a2 = 0
	goto j
k:
	dP = 0
	t = aY
	F = dP
	G = aZ
	H = dP
	I = a0
	goto b
g:
	e7 = m.G5
	if n == e7 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e8 = m.G33
	if bo != e8 {
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		S = n
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ + 1
	S = n
U:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[135])))
	z = m.Env.PyUnicode_Concat(m, fl, S)
	a = m.M
	if z != 0 {
		goto a2
	}
	J = i
	K = S
	L = 219
	goto d
aQ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b9, eD)
	a = m.M
	if eE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ca = Fn7627(m, be)
	a = m.M
	if ca == 0 {
		goto z
	}
	w = ca
	goto N
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	cf = b + 32
	ag = bf
	Y = bg
	cg = 2
	goto aS
W:
	if 1073741823 < bi {
		e = az
		aC = aA
		ah = aB
		goto A
	}
	cr = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		e = az
		aC = aA
		ah = aB
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = az
	aC = aA
	ah = aB
	goto A
aU:
	cp = 215
	bh = 0
	ay = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if ay == bh {
		aY = k
		aZ = bh
		a0 = cp
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+112))
	if cq != 0 {
		goto a6
	}
	t = k
	F = 0
	G = bh
	H = ay
	I = cp
	goto b
aV:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	co = 0
	bi = cn
	az = k
	aA = co
	aB = co
	goto W
a6:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = eK
	az = ay
	aA = -1
	aB = cq
	goto W
h:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		i = q
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cz
	if cz != 0 {
		i = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = q
	goto g
aW:
	cw = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cw != 0 {
		f = cw
		aD = x
		goto aY
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn7676(m, cx, eP)
	a = m.M
	if eQ != 0 {
		goto a7
	}
	J = q
	K = e
	L = 215
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
	bm = bl
	goto Q
aX:
	if cs <= x {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16+x<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cu {
		bm = bk
		goto Q
	}
	bl = bk
	cv = cu
	goto P
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aZ:
	eS = m.G27
	if bn != eS {
		goto a8
	}
	eT = m.G27
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+44))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aE = eV
X:
	if aE != 0 {
		R = aE
		goto R
	}
	J = f
	K = e
	L = 216
	goto d
a8:
	eW = m.G25
	if bn == eW {
		eX = m.G25
		eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
		eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = eZ
		goto X
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[136])))
	e2 = m.Env.PyObject_Format(m, f, e1)
	a = m.M
	aE = e2
	goto X
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF <= aF {
		goto Z
	}
	if aF <= cF>>1 {
		goto Z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5+aF<<2))) = y
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		q = f
		x = aD
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		q = f
		x = aD
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = f
	x = aD
	goto B
Z:
	e6 = m.Env.PyList_Append(m, c, y)
	a = m.M
	if e6 != -1 {
		goto ba
	}
	ab = y
	ac = f
	ad = e
	ae = 216
	goto E
l:
	fo = m.G5
	if ax == fo {
		d = i
		goto m
	}
	cQ = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[132])))
	bp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[133])))
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bp, fq)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		A = ai
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR + 1
	A = ai
aa:
	fu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fv = m.G32
	if fu == fv {
		goto bc
	}
	Z = 0
	aj = A
	cY = b + 36
	cZ = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	l = Fn7624(m, aj, cY, cZ)
	a = m.M
	if Z == 0 {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	if l != 0 {
		goto be
	}
	u = i
	v = 222
	goto a
a1:
	e9 = m.G27
	if bo != e9 {
		goto bf
	}
	fa = m.G27
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
	fc = m.T0[fb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aG = fc
ac:
	if aG != 0 {
		S = aG
		goto U
	}
	u = i
	v = 219
	goto a
bf:
	fd = m.G25
	if bo == fd {
		fe = m.G25
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aG = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[136])))
	fj = m.Env.PyObject_Format(m, n, fi)
	a = m.M
	aG = fj
	goto ac
a2:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM <= aH {
		goto ae
	}
	if aH <= cM>>1 {
		goto ae
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fm+aH<<2))) = z
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto l
ae:
	fn = m.Env.PyList_Append(m, c, z)
	a = m.M
	if fn != -1 {
		goto bh
	}
	ab = z
	ac = i
	ad = 0
	ae = 219
	goto E
m:
	fW = m.G5
	if o == fW {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fX = m.G33
	if by != fX {
		goto bi
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		U = o
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dt + 1
	U = o
af:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[137])))
	D = m.Env.PyUnicode_Concat(m, ga, U)
	a = m.M
	if D != 0 {
		goto bj
	}
	du = 0
	t = U
	F = du
	G = d
	H = du
	I = 226
	goto b
bb:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ag
	}
	fr = m.G20
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cS, fs)
	a = m.M
	if ft != 0 {
		goto bk
	}
	u = i
	v = 222
	goto a
ag:
	cT = Fn7627(m, bp)
	a = m.M
	if cT != 0 {
		A = cT
		goto aa
	}
	u = i
	v = 222
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bc:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
bl:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cV + 1
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	Z = br
	aj = bq
	cY = b + 32
	cZ = 2
	goto bd
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fw = m.G11
	if c4 == fw {
		goto bn
	}
	fx = m.G13
	if c4 != fx {
		goto bo
	}
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c5 <= 1073741823 {
		goto bp
	}
	g = l
	aM = 0
	ak = 0
G:
	r = i
	B = aM
H:
	if ak != 0 {
		goto bq
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fA != fB {
		goto br
	}
	if da <= B {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fC+B<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	if db < 1073741824 {
		bv = bt
		dd = db
		goto ai
	}
	bw = bt
aj:
	h = bw
	aN = B + 1
bs:
	if r == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fG = m.G33
	if bx != fG {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		T = h
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dk + 1
	T = h
ak:
	dm = 223
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[138])))
	C = m.Env.PyUnicode_Concat(m, fT, T)
	a = m.M
	if C != 0 {
		goto bu
	}
	t = g
	F = T
	G = h
	H = 0
	I = dm
	goto b
al:
	if 1073741823 < bs {
		g = aJ
		aM = aK
		ak = aL
		goto G
	}
	c9 = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		g = aJ
		aM = aK
		ak = aL
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = aJ
	aM = aK
	ak = aL
	goto G
bo:
	aI = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aI != 0 {
		goto bv
	}
	ab = l
	ac = i
	ad = 0
	ae = 222
	goto E
bp:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	c7 = 0
	aJ = l
	bs = c6
	aK = c7
	aL = c7
	goto al
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	if c8 == 0 {
		t = aI
		F = l
		G = i
		H = 0
		I = 222
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = aI
	bs = fz
	aK = -1
	aL = c8
	goto al
o:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		d = r
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		d = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = r
	goto m
bq:
	de = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if de != 0 {
		h = de
		aN = B
		goto bs
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto o
	}
	fD = m.G15
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = Fn7676(m, df, fE)
	a = m.M
	if fF != 0 {
		goto bw
	}
	aY = g
	aZ = r
	a0 = 222
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	bw = bv
	goto aj
br:
	if da <= B {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+B<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		bw = bu
		goto aj
	}
	bv = bu
	dd = dc
	goto ai
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bt:
	fH = m.G27
	if bx != fH {
		goto bx
	}
	fI = m.G27
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aO = fK
am:
	if aO != 0 {
		T = aO
		goto ak
	}
	dl = 0
	t = g
	F = dl
	G = h
	H = dl
	I = 223
	goto b
bx:
	fL = m.G25
	if bx == fL {
		fM = m.G25
		fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
		fO = m.T0[fN].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aO = fO
		goto am
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[136])))
	fR = m.Env.PyObject_Format(m, h, fQ)
	a = m.M
	aO = fR
	goto am
bu:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp <= aP {
		goto ao
	}
	if aP <= dp>>1 {
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dq + 1
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP + 1
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aP<<2))) = C
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		r = h
		B = aN
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		r = h
		B = aN
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = h
	B = aN
	goto H
ao:
	fV = m.Env.PyList_Append(m, c, C)
	a = m.M
	if fV != -1 {
		goto bz
	}
	t = g
	F = 0
	G = h
	H = C
	I = dm
	goto b
n:
	gd = m.G5
	if p == gd {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ge = m.G33
	if bz != ge {
		goto bA
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		V = p
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dB + 1
	V = p
ap:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[139])))
	E = m.Env.PyUnicode_Concat(m, gs, V)
	a = m.M
	if E != 0 {
		goto bB
	}
	J = d
	K = V
	L = 229
	goto d
bi:
	fY = m.G27
	if by != fY {
		goto bC
	}
	fZ = m.G27
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
	f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aQ = f1
aq:
	if aQ != 0 {
		U = aQ
		goto af
	}
	u = d
	v = 226
	goto a
bC:
	f2 = m.G25
	if by == f2 {
		f3 = m.G25
		f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
		f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		aQ = f5
		goto aq
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[136])))
	f8 = m.Env.PyObject_Format(m, o, f7)
	a = m.M
	aQ = f8
	goto aq
bj:
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dx <= aR {
		goto as
	}
	if aR <= dx>>1 {
		goto as
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aR<<2))) = D
bE:
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto n
as:
	gc = m.Env.PyList_Append(m, c, D)
	a = m.M
	if gc != -1 {
		goto bE
	}
	J = d
	K = D
	L = 226
	goto d
p:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gv = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[140])))
	if dI <= aU {
		goto at
	}
	if aU <= dI>>1 {
		goto at
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dJ + 1
bF:
	dK = aU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+aU<<2))) = aV
	al = dK
bG:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[140])))
	if dL <= al {
		goto au
	}
	if al <= dL>>1 {
		goto au
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dM + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gA+al<<2))) = aW
bI:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[141])))
	aa = m.Env.PyUnicode_Join(m, gD, c)
	a = m.M
	if aa != 0 {
		goto bJ
	}
	a1 = 233
	a2 = d
	goto j
bA:
	gf = m.G27
	if bz != gf {
		goto bK
	}
	gg = m.G27
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+44))
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aS = gi
av:
	if aS != 0 {
		V = aS
		goto ap
	}
	u = d
	v = 229
	goto a
bK:
	gj = m.G25
	if bz == gj {
		gk = m.G25
		gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
		gm = m.T0[gl].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aS = gm
		goto av
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[136])))
	gq = m.Env.PyObject_Format(m, p, gp)
	a = m.M
	aS = gq
	goto av
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE <= aT {
		goto ax
	}
	if aT <= dE>>1 {
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gt+aT<<2))) = E
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto p
ax:
	gu = m.Env.PyList_Append(m, c, E)
	a = m.M
	if gu != -1 {
		goto bM
	}
	aY = E
	aZ = d
	a0 = 229
	goto k
at:
	gx = m.Env.PyList_Append(m, c, aV)
	a = m.M
	if gx == -1 {
		a1 = 231
		a2 = d
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = gy
	goto bG
au:
	gB = m.Env.PyList_Append(m, c, aW)
	a = m.M
	if gB != -1 {
		goto bI
	}
	a1 = 232
	a2 = d
	goto j
bJ:
	aX = m.Env.PyUnicode_AsUTF8String(m, aa)
	a = m.M
	if aX == 0 {
		aY = aa
		aZ = d
		a0 = 233
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		N = b
		O = aX
		P = d
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		N = b
		O = aX
		P = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = b
	O = aX
	P = d
	goto i
}
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eQ, b, bF, eR, aF, bG, a7, bH, a8, bI, eS, eT, a9, bJ, ba, bK int32
	var aG, eU, eV, eW, eX, eY, bL, bb, bc, bM, eZ, bN, bO, bd, N, O int32
	var e0, e1, e2, e3, bP, e4, G, P, e5, e6, e7, bQ, bR, bS, e8, e9 int32
	var r, bT, bU, bV, bW, fa, fb, fc, bX, bY, aH, s, bZ, b0, b1, e int32
	var b2, b3, j, b4, be, fd, b5, ac, fe, f, b6, b7, ff, b8, fg, b9 int32
	var fh, fi, c, fj, ca, fk, cb, fl, fm, d, cc, cd, fn, fo, Q, bf int32
	var ce, cf, cg, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, ch, ci, fH, R, ad, cj, fI, fJ, ck, cl, cm int32
	var aI, fK, cn, co, i, aJ, bg, ae, h, l, p, fL, fM, cp, fN, bh int32
	var cq, bi, cr, bj, cs, bk, ct, cu, fO, fP, fQ, cv, cw, cx, fR, fS int32
	var af, ag, cy, cz, bl, bm, cA, cB, t, H, aK, aL, fT, fU, aM, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, bn, fV, cK, cL, ah, fW, ai, cM, cN int32
	var fX, fY, aj, ak, cO, cP, bo, bp, cQ, cR, I, u, aN, aO, aP, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, fZ, f0, al, f1, f2, f3, n, c1 int32
	var c2, f4, f5, f6, c3, c4, c5, c6, c7, c8, c9, da, f7, f8, f9, ga int32
	var gb, bq, br, bs, g, aQ, db, dc, dd, gc, gd, am, an, de, df, bt int32
	var bu, dg, dh, J, v, aR, aS, ge, gf, aT, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, bv, gg, bw, gh, ao, gi, ap, dr, ds, gj, gk, aq, ar int32
	var dt, du, bx, by, dv, dw, K, w, aU, aV, aW, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, gl, gm, as, at, dH, dI, bz, bA, dJ, dK, L int32
	var x, aX, aY, gn, gp, aZ, dL, dM, dN, dO, dP, dQ, dR, dS, gq, gr int32
	var S, bB, dT, dU, dV, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, bC, dW, dX, gF, T, au, dY, dZ, d0, a0, d1, d2, d3, d4 int32
	var d5, y, o, z, A, k, B, C, D, E, F, d6, d7, d8, d9, bD int32
	var bE, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, a1, U, V int32
	var W, X, Y, Z, aa, ab, em, av, aw, ax, ay, az, aA, aB, aC, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, q int32
	var a2, eD, eE, a3, eF, eG, aD, a4, gG, gH, gI, a5, eH, eI, a6, eJ int32
	var eK, eL, aE int32
	var gJ, gK, gL, eM, eN, gM, gN, eO, eP int64
	var gO, gP float64
	_, _, _, _, _, _ = eW, fB, fG, gb, gE, gI
	eQ = m.G0
	b = eQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	gJ = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gJ
	if l3 == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto g
	}
	if aF == 0 {
		goto M
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto N
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 15959
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 29040
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aG+106331, b+64)
	a = m.M
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	eL = m.G1
	Fn8430(m, eL+15951, 186, eL+2696)
	a = m.M
	aE = 0
i:
	m.G0 = b + 144
	return aE
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4 + 15959
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 29040
	gG = m.G16
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, a4+106331, b+96)
	a = m.M
	goto g
ay:
	aD = N + 2
	goto b
az:
	aD = N + 3
	goto b
j:
	e4 = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e4 == P {
		goto O
	}
	e5 = m.G14
	if P == e5 {
		goto O
	}
	e6 = m.G5
	if P != e6 {
		goto aA
	}
O:
	e7 = m.G26
	bS = base.B2i32(P == e7)
aB:
	if bS != 0 {
		goto aC
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[144])))
	r = m.Env.PyUnicode_Join(m, e9, G)
	a = m.M
	if r != 0 {
		goto aD
	}
	bT = 0
	bU = 188
aE:
	bV = 0
	ei = bV
	ej = bT
	ek = bU
	el = bV
aF:
	a1 = 0
	U = a1
	V = a1
	W = a1
	X = a1
	Y = ei
	Z = ej
	aa = ek
	ab = el
c:
	em = m.G1
	Fn8430(m, em+15951, aa, em+2696)
	a = m.M
	av = U
	aw = V
	ax = 0
	ay = W
	az = X
	aA = Y
	aB = Z
	aC = ab
aG:
	if aB == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < en {
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo
	if eo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	if az == 0 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eq
	if eq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	if aC == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	if aA == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < et {
		goto p
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu
	if eu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if av == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if ay == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if aw == 0 {
		q = ax
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ez {
		q = ax
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eA
	if eA != 0 {
		q = ax
		goto d
	}
	eB = aw
	eC = ax
aH:
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	q = eC
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 == 0 {
		aE = q
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eF {
		aE = q
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eG
	if eG != 0 {
		aE = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aE = q
	goto i
P:
	bL = (2 - l2) & 3
	if bL == 0 {
		bd = l2
		goto aI
	}
	bb = l2
	bc = b + 120 + l2<<2
	bM = bL
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eZ == 0 {
		aD = bb
		goto b
	}
	bN = bb + 1
	bO = bM + -1
	if bO != 0 {
		bb = bN
		bc = bc + 4
		bM = bO
		goto aJ
	}
	bd = bN
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	N = bd
	O = b + 120 + bd<<2
aK:
	e0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if e0 == 0 {
		aD = N
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if e1 != 0 {
		goto aL
	}
	aD = N + 1
	goto b
av:
	eX = m.G1
	eY = Fn8506(m, l3, bG, b+128, b+120, l2, aF, eX+15959)
	a = m.M
	if eY < 0 {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto ax
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bJ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bK {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bK + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bI + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	eS = m.G1
	eT = Fn8506(m, l3, bG, b+128, b+120, l2, aF, eS+15959)
	a = m.M
	if eT < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	goto N
aL:
	e2 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if e2 == 0 {
		goto ay
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if e3 == 0 {
		goto az
	}
	bP = N + 4
	if bP != 2 {
		N = bP
		O = O + 16
		goto aK
	}
	goto j
Q:
	ei = b1
	ej = eg
	ek = eh
	el = 0
	goto aF
R:
	eg = e
	eh = 190
	goto Q
S:
	U = eb
	V = ec
	W = 0
	X = j
	Y = ed
	Z = e
	aa = ee
	ab = ef
	goto c
t:
	ea = 0
	eb = ea
	ec = ea
	ed = b1
	ee = bD
	ef = bE
	goto S
T:
	bD = 191
	bE = 0
	goto t
a:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if k == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = y
	V = E
	W = F
	X = A
	Y = z
	Z = B
	aa = C
	ab = D
	goto c
aC:
	b1 = 0
	e = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if e != 0 {
		goto aQ
	}
	eg = 0
	eh = 189
	goto Q
aD:
	bW = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bX = 7
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aH = Fn8531(m, b+128, fc+bX, bY<<25>>31+int32(uint32(bY)>>2)&bX)
	a = m.M
	if aH != 0 {
		goto aR
	}
	s = 0
	y = s
	o = r
	z = s
	A = s
	k = s
	B = s
	C = 188
	D = s
	E = s
	F = s
	goto a
aA:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aB
	}
	bT = bQ
	bU = 187
	goto aE
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		q = aH
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		q = aH
		goto d
	}
	eB = r
	eC = aH
	goto aH
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	if b3 == 0 {
		goto aS
	}
	j = m.T0[b3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto aT
	}
	Fn8537(m)
	a = m.M
	goto R
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d4 {
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d5
	if d5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
W:
	U = d
	V = 0
	W = d3
	X = d1
	Y = d0
	Z = e
	aa = d2
	ab = f
	goto c
v:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = m.G11
	if cj == fI {
		goto aU
	}
	fJ = m.G13
	if cj != fJ {
		goto aV
	}
aU:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		i = e
		aJ = ck
		bg = ck
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
	cm = 0
	i = e
	aJ = cm
	bg = cm
X:
	ae = b + 132
	h = ad
	l = j
	p = bg
w:
	if aJ != 0 {
		goto aW
	}
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fM = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fL != fM {
		goto aX
	}
	if cp <= p {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(fN+p<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cq < 1073741824 {
		bj = bh
		cs = cq
		goto Y
	}
	bk = bh
Z:
	g = bk
	aQ = p + 1
aY:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G32
	if gc == gd {
		goto a0
	}
	J = c
	v = 0
	aR = -2147483647
	aS = ae
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gf
	aT = Fn8429(m, J, aS, aR)
	a = m.M
	if v == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto ab
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	dm = 0
	if aT != 0 {
		goto a1
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 202
	D = f
	E = dm
	F = h
	goto a
e:
	if R != 0 {
		ad = R
		goto v
	}
	eb = d
	ec = 0
	ed = c
	ee = 193
	ef = f
	goto S
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cf != 0 {
		goto a3
	}
	ci = ch
a4:
	fH = m.Env.PyLong_FromLong(m, ci+1)
	a = m.M
	R = fH
	goto e
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	fD = m.G1
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, fD+71358, b+16)
	a = m.M
	bD = 191
	bE = 0
	goto t
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = m.G1
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+38407, b)
	a = m.M
	goto R
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if be == 0 {
		goto ac
	}
	fd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if fd == 0 {
		goto ac
	}
	b5 = m.G5
	ac = m.Env.PySlice_New(m, b5, j, b5)
	a = m.M
	if ac == 0 {
		goto T
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	f = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, G, ac)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		goto ad
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if f == 0 {
		goto T
	}
	ff = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[148])))
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b9 == 0 {
		goto a5
	}
	fh = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	c = fh
a6:
	if c != 0 {
		goto a7
	}
	bD = 192
	bE = f
	goto t
a5:
	fi = m.Env.PyObject_GetAttr(m, f, b8)
	a = m.M
	c = fi
	goto a6
a7:
	fj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[149])))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cb == 0 {
		goto a8
	}
	fl = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	d = fl
a9:
	if d != 0 {
		goto ba
	}
	cc = 0
	d0 = cc
	a0 = c
	d1 = j
	d2 = 192
	d3 = cc
	goto V
a8:
	fm = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	d = fm
	goto a9
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fn = m.G27
	fo = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[150])))
	if cd != fn {
		goto bb
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bf&1 == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		ad = Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce + 1
	ad = Q
	goto v
bb:
	fu = m.G25
	if cd != fu {
		goto bd
	}
	gO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fv = m.Env.PyFloat_FromDouble(m, base.F64_add(gO, float64(1)))
	a = m.M
	R = fv
	goto e
bc:
	cf = bf & 2
	cg = int32(uint32(bf) >> 3)
	if cg == 1 {
		goto a2
	}
	if cg != 2 {
		goto be
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eM = gK<<30 | gL
	if cf != 0 {
		goto bf
	}
	eN = eM
bg:
	fp = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	R = fp
	goto e
be:
	fq = m.G27
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	R = ft
	goto e
bf:
	eN = 0 - eM
	goto bg
bd:
	fw = m.Env.PyNumber_Add(m, j, Q)
	a = m.M
	R = fw
	goto e
a3:
	ci = 0 - ch
	goto a4
aV:
	aI = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aI == 0 {
		U = d
		V = 0
		W = ad
		X = j
		Y = c
		Z = e
		aa = 194
		ab = f
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fK)+112))
	if cn != 0 {
		i = aI
		aJ = cn
		bg = -1
		goto X
	}
	co = 0
	y = d
	o = aI
	z = c
	A = j
	k = co
	B = e
	C = 194
	D = f
	E = co
	F = ad
	goto a
z:
	U = d
	V = br
	W = h
	X = l
	Y = c
	Z = e
	aa = bs
	ab = f
	goto c
A:
	av = d
	aw = al
	ax = c5
	ay = h
	az = l
	aA = c
	aB = e
	aC = f
	goto aG
B:
	d0 = c
	a0 = d
	d1 = l
	d2 = bq
	d3 = h
	goto V
ae:
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = m.G1
	f9 = m.G16
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+71358, b+48)
	a = m.M
	bq = 207
	goto B
bh:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto A
af:
	y = d
	o = c6
	z = c
	A = l
	k = 0
	B = e
	C = c7
	D = f
	E = c8
	F = h
	goto a
k:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
bi:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G32
	if fR == fS {
		goto bj
	}
	t = 0
	H = c
	aK = -2147483647
	aL = ae
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fU
	aM = Fn8429(m, H, aL, aK)
	a = m.M
	if t == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if aM != 0 {
		goto bk
	}
	br = 0
	bs = 206
	goto z
aW:
	ct = m.T0[aJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ct != 0 {
		g = ct
		aQ = p
		goto aY
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto k
	}
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn8451(m, cu, fP)
	a = m.M
	if fQ != 0 {
		goto bl
	}
	c6 = i
	c7 = 194
	c8 = 0
	goto af
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cs + 1
	bk = bj
	goto Z
aX:
	if cp <= p {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+16+p<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cr {
		bk = bi
		goto Z
	}
	bj = bi
	cs = cr
	goto Y
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bj:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy + 1
bm:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
bn:
	bl = 2
	bm = b + 128
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		t = ag
		H = af
		aK = bl
		aL = bm
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		t = ag
		H = af
		aK = bl
		aL = bm
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = ag
	H = af
	aK = bl
	aL = bm
	goto C
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
bo:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if bn == 0 {
		goto ae
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if fV == 0 {
		goto ae
	}
	cK = 207
	cL = m.G5
	ah = m.Env.PySlice_New(m, h, cL, cL)
	a = m.M
	if ah == 0 {
		bq = cK
		goto B
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ai = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	if ai == 0 {
		bq = cK
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fY = m.G32
	if fX == fY {
		goto bp
	}
	I = d
	u = 0
	aN = -2147483647
	aO = ae
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	aP = Fn8429(m, I, aO, aN)
	a = m.M
	if u == 0 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	cY = 0
	if aP != 0 {
		goto bq
	}
	br = cY
	bs = 207
	goto z
bp:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO + 1
br:
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
bs:
	bo = 2
	bp = b + 128
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		I = aj
		u = ak
		aN = bo
		aO = bp
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		I = aj
		u = ak
		aN = bo
		aO = bp
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = aj
	u = ak
	aN = bo
	aO = bp
	goto E
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[144])))
	al = m.Env.PyUnicode_Join(m, f0, f)
	a = m.M
	if al == 0 {
		br = cY
		bs = 208
		goto z
	}
	f1 = m.G5
	if al != f1 {
		n = al
		goto bt
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[152])))
	n = f3
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c1 + 1
bu:
	c2 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c3 = 7
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c5 = Fn8531(m, b+128, f6+c3, c4<<25>>31+int32(uint32(c4)>>2)&c3)
	a = m.M
	if c5 != 0 {
		goto bh
	}
	c6 = n
	c7 = 209
	c8 = al
	goto af
a0:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = de + 1
bv:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = df + 1
bw:
	bt = 2
	bu = b + 128
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		J = am
		v = an
		aR = bt
		aS = bu
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		J = am
		v = an
		aR = bt
		aS = bu
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = am
	v = an
	aR = bt
	aS = bu
	goto x
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+56))
	if bv == 0 {
		goto ao
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gg == 0 {
		goto ao
	}
	bw = 203
	gh = m.G5
	ao = m.Env.PySlice_New(m, h, g, gh)
	a = m.M
	if ao == 0 {
		bC = bw
		goto G
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ap = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, G, ao)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	if ap == 0 {
		bC = bw
		goto G
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = m.G32
	if gj == gk {
		goto by
	}
	K = d
	w = 0
	aU = -2147483647
	aV = ae
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	aW = Fn8429(m, K, aV, aU)
	a = m.M
	if w == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aq:
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if aW != 0 {
		goto bz
	}
	dD = 0
	y = d
	o = i
	z = c
	A = g
	k = dD
	B = e
	C = bw
	D = f
	E = dD
	F = h
	goto a
J:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		h = au
		l = g
		p = aQ
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		h = au
		l = g
		p = aQ
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	h = au
	l = g
	p = aQ
	goto w
f:
	if T != 0 {
		au = T
		goto J
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 205
	D = f
	E = dP
	F = h
	goto a
bA:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dU != 0 {
		goto bB
	}
	dX = dW
bC:
	gF = m.Env.PyLong_FromLong(m, dX+1)
	a = m.M
	T = gF
	goto f
G:
	y = d
	o = i
	z = c
	A = g
	k = d
	B = e
	C = bC
	D = f
	E = dm
	F = h
	goto a
ao:
	gA = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = m.G1
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+71358, b+32)
	a = m.M
	bC = 203
	goto G
by:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = du + 1
bE:
	bx = 2
	by = b + 128
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		K = aq
		w = ar
		aU = bx
		aV = by
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		K = aq
		w = ar
		aU = bx
		aV = by
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = aq
	w = ar
	aU = bx
	aV = by
	goto H
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
as:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bF:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = m.G32
	if gl == gm {
		goto bG
	}
	L = c
	x = 0
	aX = -2147483647
	aY = ae
K:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gp
	aZ = Fn8429(m, L, aY, aX)
	a = m.M
	if x == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	dP = 0
	if aZ != 0 {
		goto bH
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 204
	D = f
	E = dP
	F = h
	goto a
bG:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dH + 1
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
bJ:
	bz = 2
	bA = b + 128
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		L = as
		x = at
		aX = bz
		aY = bA
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		L = as
		x = at
		aX = bz
		aY = bA
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = as
	x = at
	aX = bz
	aY = bA
	goto K
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dQ {
		goto au
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dR
	if dR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
au:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gq = m.G27
	gr = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[150])))
	if dS != gq {
		goto bK
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bB&1 == 0 {
		goto bL
	}
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		au = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dT + 1
	au = S
	goto J
bK:
	gx = m.G25
	if dS != gx {
		goto bM
	}
	gP = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gy = m.Env.PyFloat_FromDouble(m, base.F64_add(gP, float64(1)))
	a = m.M
	T = gy
	goto f
bL:
	dU = bB & 2
	dV = int32(uint32(bB) >> 3)
	if dV == 1 {
		goto bA
	}
	if dV != 2 {
		goto bN
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	eO = gM<<30 | gN
	if dU != 0 {
		goto bO
	}
	eP = eO
bP:
	gs = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	T = gs
	goto f
bN:
	gt = m.G27
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	T = gw
	goto f
bO:
	eP = 0 - eO
	goto bP
bM:
	gz = m.Env.PyNumber_Add(m, g, S)
	a = m.M
	T = gz
	goto f
bB:
	dX = 0 - dW
	goto bC
}
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, ch, fe, aQ, ci, bo, cj, bp, ck, bq, ff, fg, br, cl, bs int32
	var cm, aR, fh, fi, fj, bt, fk, fl, cn, bu, bv, co, fm, cp, cq, bw int32
	var H, I, fn, fo, fp, fq, cr, h, fr, fs, cs, ft, fu, aS, fv, fw int32
	var W, bx, ct, cu, e, cv, cw, cx, J, fx, fy, X, K, cy, cz, fz int32
	var fA, Y, cA, cB, aT, by, cC, cD, cE, fB, fC, cF, cG, aU, cH, fD int32
	var bz, aV, cI, fE, bA, aW, cJ, fF, cK, aX, cL, cM, Z, fG, fH, fI int32
	var fJ, cN, cO, cP, fK, fL, fM, aY, cQ, aZ, cR, a0, cS, a1, cT, j int32
	var fN, fO, aa, ab, bB, fP, cU, ac, fQ, a2, fR, bC, cV, fS, fT, bD int32
	var cW, cX, a3, a4, ad, ae, cY, cZ, fU, fV, fW, fX, fY, c0, l, i int32
	var c1, c, k, f, d, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, bE int32
	var f9, ga, c2, gb, gc, af, ag, c3, c4, c5, gd, ge, gf, gg, c6, c7 int32
	var c8, L, c9, gh, bF, gi, ah, da, db, gj, gk, gl, dc, N, dd, de int32
	var df, dg, bG, gm, gn, dh, gp, gq, ai, aj, di, dj, dk, dl, dm, dn int32
	var gr, bH, gs, ak, do, dp, gt, gu, gv, dq, r, gw, gx, bI, bJ, dr int32
	var ds, dt, du, al, dv, dw, O, g, dx, dy, dz, dA, dB, gy, gz, dC int32
	var dD, a5, dE, gA, dF, bK, dG, dH, am, gB, gC, gD, gE, bL, dI, dJ int32
	var dK, gF, gG, gH, a6, dL, bM, dM, dN, dO, bN, an, ao, dP, dQ, n int32
	var dR, dS, gI, bO, w, ap, dT, gJ, gK, dU, dV, dW, dX, dY, o, p int32
	var gL, gM, dZ, d0, d1, gN, a7, bP, d2, s, gO, gP, a8, gQ, d3, gR int32
	var d4, gS, gT, gU, a9, d5, d6, d7, t, gV, gW, d8, gX, d9, gY, ea int32
	var gZ, q, g0, eb, g1, ec, g2, g3, ed, g4, ee, g5, ef, g6, g7, eg int32
	var g8, eh, g9, ei, ha, hb, ej, hc, ek, hd, el, he, hf, em, hg, en int32
	var hh, eo, hi, hj, ep, hk, eq, hl, er, hm, hn, es, et, eu, ev, ew int32
	var y, z, ex, ey, ez, eA, eB, ho, eC, eD, hp, hq, hr, bQ, bR, eE int32
	var bS, A, B, P, Q, R, S, T, U, eF, eG, bT, bU, bV, bW, bX int32
	var aq, bY, bZ, b0, b1, eH, eI, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, eJ, eK, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, eL, eM, C, D, E int32
	var F, u, v, V, eN, eO, eP, eQ, eR, G, cb, aH, cc, cd, ce, cf int32
	var cg, eS, eT, aI, aJ, aK, aL, aM, aN, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, x, bj, e4, e5, bk, e6, e7, aO, bl, hs, ht, hu, bm int32
	var e8, e9, bn, fa, fb, fc, aP int32
	var hv int64
	_, _, _, _, _, _, _, _ = fj, fJ, fM, fY, gE, gH, hr, hu
	fd = m.G0
	b = fd - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	ch = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fe
	hv = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hv
	if l3 == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto i
	}
	if aQ == 0 {
		goto H
	}
	ci = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto I
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR + 95096
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 29040
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aR+106331, b+96)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fa {
		goto p
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb
	if fb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
p:
	fc = m.G1
	Fn8845(m, fc+95078, 404, fc+1770)
	a = m.M
	aP = 0
k:
	m.G0 = b + 176
	return aP
i:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bm == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e9
	if e9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 95096
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 29040
	hs = m.G16
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, bl+106331, b+128)
	a = m.M
	goto i
au:
	aO = H + 2
	goto f
av:
	aO = H + 3
	goto f
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+87)))
	if fs&4 != 0 {
		goto aw
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	aS = 406
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	W = Fn8833(m, fw, b+156, -2147483647)
	a = m.M
	if W == cs {
		i = aS
		goto a
	}
	bx = 0
	Fn8878(m, W, bx, bx, bx)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		i = aS
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		i = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	i = aS
a:
	c1 = m.G1
	Fn8845(m, c1+95078, i, c1+1770)
	a = m.M
	x = 0
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bj == 0 {
		goto q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e4 {
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e5
	if e5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		aP = x
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e6 {
		aP = x
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e7
	if e7 != 0 {
		aP = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aP = x
	goto k
J:
	cn = (2 - l2) & 3
	if cn == 0 {
		bw = l2
		goto ax
	}
	bu = l2
	bv = b + 168 + l2<<2
	co = cn
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fm == 0 {
		aO = bu
		goto f
	}
	cp = bu + 1
	cq = co + -1
	if cq != 0 {
		bu = cp
		bv = bv + 4
		co = cq
		goto ay
	}
	bw = cp
ax:
	if uint32(l2+1) < 3 {
		goto l
	}
	H = bw
	I = b + 168 + bw<<2
az:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if fn == 0 {
		aO = H
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if fo != 0 {
		goto aA
	}
	aO = H + 1
	goto f
ar:
	bt = 0
	fk = m.G1
	fl = Fn9006(m, l3, ci, b+152, bt, b+168, l2, aQ, fk+95096, bt)
	a = m.M
	if fl < bt {
		goto i
	}
	goto J
H:
	if l2 != 2 {
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	goto l
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = 0
	ff = m.G1
	fg = Fn9006(m, l3, ci, b+152, bq, b+168, l2, aQ, ff+95096, bq)
	a = m.M
	if fg < bq {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto J
as:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bo
	goto I
aA:
	fp = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if fp == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if fq == 0 {
		goto av
	}
	cr = H + 4
	if cr != 2 {
		H = cr
		I = I + 16
		goto az
	}
	goto l
K:
	if aI == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	if aL == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	if aM == 0 {
		x = aN
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		x = aN
		goto m
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e3
	if e3 != 0 {
		x = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	x = aN
	goto m
v:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto L
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = cb
	aJ = cc
	aK = cd
	aL = ce
	aM = cg
	aN = cf
	goto K
b:
	if u == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto w
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	eP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eP {
		goto x
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ
	if eQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	eR = m.G1
	Fn8845(m, eR+95078, V, eR+1770)
	a = m.M
	G = 0
	if D == G {
		aI = C
		aJ = E
		aK = F
		aL = G
		aM = G
		aN = G
		goto K
	}
	cb = C
	aH = D
	cc = E
	cd = F
	ce = G
	cf = G
	cg = G
	goto v
y:
	eL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eL {
		C = az
		D = aA
		E = aB
		F = aC
		u = aD
		v = aE
		V = aG
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eM
	if eM != 0 {
		C = az
		D = aA
		E = aB
		F = aC
		u = aD
		v = aE
		V = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	C = az
	D = aA
	E = aB
	F = aC
	u = aD
	v = aE
	V = aG
	goto b
n:
	if ax == 0 {
		C = ar
		D = as
		E = at
		F = au
		u = av
		v = aw
		V = ay
		goto b
	}
	az = ar
	aA = as
	aB = at
	aC = au
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto y
M:
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eJ {
		ar = ba
		as = bb
		at = bc
		au = bd
		av = be
		aw = bf
		ax = bh
		ay = bi
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eK
	if eK != 0 {
		ar = ba
		as = bb
		at = bc
		au = bd
		av = be
		aw = bf
		ax = bh
		ay = bi
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ar = ba
	as = bb
	at = bc
	au = bd
	av = be
	aw = bf
	ax = bh
	ay = bi
	goto n
N:
	if b8 == 0 {
		ar = b2
		as = b3
		at = b4
		au = b5
		av = b6
		aw = b7
		ax = b9
		ay = ca
		goto n
	}
	ba = b2
	bb = b3
	bc = b4
	bd = b5
	be = b6
	bf = b7
	bg = b8
	bh = b9
	bi = ca
	goto M
z:
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	b2 = bZ
	b3 = bT
	b4 = b1
	b5 = b0
	b6 = bU
	b7 = bX
	b8 = bV
	b9 = bY
	ca = bW
	goto N
g:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if f0 == 0 {
		goto A
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto A
	}
	f3 = m.G5
	if d == f3 {
		goto aF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+87)))
	if f5&32 == 0 {
		goto A
	}
aF:
	f6 = m.G5
	if f == f6 {
		goto P
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+87)))
	if f8&32 != 0 {
		goto P
	}
A:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ga
	c2 = 413
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	af = Fn8833(m, gc, b+156, -2147483647)
	a = m.M
	if af == bE {
		A = bE
		B = c2
		goto c
	}
	ag = 0
	Fn8878(m, af, ag, ag, ag)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		A = ag
		B = c2
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	c5 = 413
	if c4 == 0 {
		dl = c5
		dm = af
		goto Q
	}
	A = ag
	B = c5
c:
	P = c
	Q = f
	R = d
	S = A
	T = B
	U = 0
h:
	eF = m.G1
	Fn8845(m, eF+95078, T, eF+1770)
	a = m.M
	cb = P
	aH = k
	cc = Q
	cd = R
	ce = S
	cf = 0
	cg = U
	goto v
aw:
	e = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cv = m.Env.PyObject_Size(m, h)
	a = m.M
	if cv == 4 {
		goto aG
	}
	if cv != -1 {
		goto aH
	}
	i = 407
	goto a
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fB = m.G13
	if cE == fB {
		goto aI
	}
	fC = m.G11
	if cE != fC {
		goto aJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF != 4 {
		Z = cF
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cH {
		bz = cG
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH + 1
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = fD
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cI {
		bA = bz
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	fE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = fE
aL:
	aW = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cJ {
		cK = bA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ + 1
	fF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cK = fF
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cL {
		c = aV
		k = aU
		f = aX
		d = aW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
	c = aV
	k = aU
	f = aX
	d = aW
	goto g
aH:
	cw = 408
	cx = m.Env.PyObject_Size(m, h)
	a = m.M
	if cx == -1 {
		i = cw
		goto a
	}
	J = Fn9082(m, cx)
	a = m.M
	if J == 0 {
		i = cw
		goto a
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[158])))
	X = m.Env.PyUnicode_Concat(m, fy, J)
	a = m.M
	if X == 0 {
		K = 0
		az = K
		aA = K
		aB = K
		aC = K
		aD = K
		aE = K
		aF = J
		aG = 408
		goto y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	Y = Fn8833(m, fA, b+156, -2147483647)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	aT = 408
	if Y == 0 {
		i = aT
		goto a
	}
	by = 0
	Fn8878(m, Y, by, by, by)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		i = aT
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = aT
	goto a
aJ:
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j != 0 {
		goto aN
	}
	i = 409
	goto a
aO:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cQ + 1
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cR + 1
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cS + 1
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		c = aZ
		k = aY
		f = a1
		d = a0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cT + 1
	c = aZ
	k = aY
	f = a1
	d = a0
	goto g
R:
	if Z < 5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	fG = m.G1
	fH = m.G34
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+106415, b+48)
	a = m.M
	i = 409
	goto a
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cM == 4 {
		goto aO
	}
	Z = cM
	goto R
aS:
	cN = 409
	if Z < 0 {
		i = cN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cO = m.G1
	if Z == 1 {
		goto aT
	}
	cP = 29040
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO + cP
	fK = m.G34
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, cO+55460, b+64)
	a = m.M
	i = cN
	goto a
aT:
	cP = 106951
	goto aU
aN:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(fO)+112))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab != 0 {
		goto aV
	}
	bB = 0
	a3 = fN + 29040
	a4 = bB
	ad = bB
	ae = bB
B:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	fU = Fn9041(m)
	a = m.M
	if fU != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	fV = m.G1
	fW = m.G34
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+55460, b+80)
	a = m.M
aW:
	c0 = 409
	l = 0
	if ab == l {
		b2 = l
		b3 = l
		b4 = l
		b5 = l
		b6 = ad
		b7 = l
		b8 = ae
		b9 = l
		ca = c0
		goto N
	}
	bT = l
	bU = ad
	bV = ae
	bW = c0
	bX = l
	aq = ab
	bY = l
	bZ = l
	b0 = l
	b1 = l
	goto z
aV:
	fP = m.G1
	cU = 0
	ac = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ac == 0 {
		a3 = fP + 106951
		a4 = 1
		ad = 0
		ae = cU
		goto B
	}
	fQ = m.G1
	a2 = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a2 == 0 {
		a3 = fQ + 29040
		a4 = 2
		ad = ac
		ae = cU
		goto B
	}
	fR = m.G1
	bC = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bC == 0 {
		a3 = fR + 29040
		a4 = 3
		ad = ac
		ae = a2
		goto B
	}
	cV = 0
	fS = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fT = Fn9039(m, fS, 4)
	a = m.M
	if !(cV <= fT) {
		bD = 0
		bT = cV
		bU = ac
		bV = a2
		bW = 409
		bX = j
		aq = ab
		bY = bC
		bZ = bD
		b0 = bD
		b1 = bD
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	c = ac
	k = ab
	f = bC
	d = a2
	goto g
W:
	eG = 0
	az = c
	aA = k
	aB = f
	aC = d
	aD = eG
	aE = eG
	aF = L
	aG = 415
	goto y
C:
	A = 0
	B = bS
	goto c
X:
	dn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[159])))
	bH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[160])))
	gs = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bH, gs)
	a = m.M
	if ak == 0 {
		goto aX
	}
	do = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < do {
		r = ak
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = do + 1
	r = ak
Y:
	gw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gx = m.G32
	if gw == gx {
		goto aY
	}
	al = r
	dv = b + 156
	dw = -2147483647
	O = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	g = Fn8833(m, al, dv, dw)
	a = m.M
	if O == 0 {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dx {
		goto D
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dy
	if dy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto Z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	if g == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gy = m.G13
	if dB == gy {
		goto a0
	}
	gz = m.G11
	if dB != gz {
		goto a1
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC != 2 {
		am = dC
		goto aa
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		dF = dD
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
	gA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dF = gA
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dG <= 1073741823 {
		dN = a5
		dO = dG
		bN = bK
		goto ab
	}
	an = a5
	ao = bK
ac:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		o = an
		p = ao
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ == 0 {
		dW = an
		dX = g
		dY = ao
		goto ad
	}
	o = an
	p = ao
o:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G13
	if gL != gM {
		goto a3
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto a4
	}
	s = c
F:
	gO = m.G5
	if d != gO {
		goto a5
	}
	gP = m.G5
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto a6
	}
	P = s
	Q = f
	R = gP
	S = o
	T = 421
	U = p
	goto h
Q:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	bS = dl
	goto C
P:
	gd = m.G26
	if c == gd {
		goto ae
	}
	ge = m.G14
	if c == ge {
		goto ae
	}
	gf = m.G5
	if c != gf {
		goto a7
	}
ae:
	gg = m.G26
	c8 = base.B2i32(c == gg)
a8:
	if c8 == 0 {
		goto X
	}
	L = Fn9043(m, c, -1, 1)
	a = m.M
	if L != 0 {
		goto a9
	}
	bS = 415
	goto C
a7:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto a8
	}
	P = c
	Q = f
	R = d
	S = c6
	T = 415
	U = 0
	goto h
a9:
	c9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[159])))
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[161])))
	gi = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bF, gi)
	a = m.M
	if ah == 0 {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < da {
		N = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = da + 1
	N = ah
af:
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if L != N {
		goto X
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gn
	dh = 416
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ai = Fn8833(m, gq, b+156, -2147483647)
	a = m.M
	if ai == bG {
		A = bG
		B = dh
		goto c
	}
	aj = 0
	Fn8878(m, ai, aj, aj, aj)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		A = aj
		B = dh
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	dk = 416
	if dj != 0 {
		A = aj
		B = dk
		goto c
	}
	dl = dk
	dm = ai
	goto Q
ba:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bb
	}
	gj = m.G20
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, db, gk)
	a = m.M
	if gl == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	dc = Fn8843(m, bF)
	a = m.M
	if dc == 0 {
		goto W
	}
	N = dc
	goto af
E:
	bS = 417
	goto C
aX:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bc
	}
	gt = m.G20
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dp, gu)
	a = m.M
	if gv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	dq = Fn8843(m, bH)
	a = m.M
	if dq == 0 {
		goto E
	}
	r = dq
	goto Y
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bd:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
be:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	al = bI
	dv = b + 152
	dw = 2
	O = bJ
	goto aZ
G:
	eE = 0
	ba = c
	bb = k
	bc = f
	bd = d
	be = bQ
	bf = eE
	bg = g
	bh = eE
	bi = bR
	goto M
aj:
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ey {
		goto ak
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ez
	if ez != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	eA = 0
	eB = 417
	ho = Fn9041(m)
	a = m.M
	if ho != 0 {
		C = c
		D = k
		E = f
		F = d
		u = w
		v = eA
		V = eB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ex
	eC = m.G1
	if w != 0 {
		goto bf
	}
	eD = 29040
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC + eD
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, eC+55460, b+32)
	a = m.M
	C = c
	D = k
	E = f
	F = d
	u = w
	v = eA
	V = eB
	goto b
ad:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	o = dW
	p = dY
	goto o
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto al
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	w = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if w != 0 {
		goto bi
	}
	ex = 0
	goto aj
am:
	bQ = 0
	bR = 417
	goto G
a1:
	n = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if n != 0 {
		goto bh
	}
	goto am
ab:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dO + 1
	an = dN
	ao = bN
	goto ac
bj:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dL + 1
bk:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741824 <= dM {
		an = a6
		ao = bM
		goto ac
	}
	dN = a6
	dO = dM
	bN = bM
	goto ab
aa:
	if am < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gB = m.G1
	gC = m.G34
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+106415, b)
	a = m.M
	goto am
a0:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH == 2 {
		goto bj
	}
	am = dH
	goto aa
bl:
	bL = 0
	dI = 417
	if am < bL {
		bQ = bL
		bR = dI
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	dJ = m.G1
	if am == 1 {
		goto bm
	}
	dK = 29040
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ + dK
	gF = m.G34
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dJ+55460, b+16)
	a = m.M
	bQ = bL
	bR = dI
	goto G
bm:
	dK = 106951
	goto bn
bi:
	ap = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		ex = 1
		goto aj
	}
	dT = 0
	gJ = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gK = Fn9039(m, gJ, 2)
	a = m.M
	if !(dT <= gK) {
		bT = k
		bU = w
		bV = 0
		bW = 417
		bX = dT
		aq = n
		bY = ap
		bZ = c
		b0 = d
		b1 = f
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		o = w
		p = ap
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		o = w
		p = ap
		goto o
	}
	dW = w
	dX = n
	dY = ap
	goto ad
an:
	if 1073741823 < bP {
		s = a7
		goto F
	}
	d2 = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		s = a7
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = a7
	goto F
a3:
	d1 = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if d1 != 0 {
		goto bo
	}
	P = c
	Q = f
	R = d
	S = o
	T = 419
	U = p
	goto h
a4:
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	a7 = c
	bP = d0
	goto an
bo:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = d1
	bP = gN
	goto an
d:
	gV = m.G5
	if f != gV {
		q = f
		goto ao
	}
	gW = m.G5
	d8 = m.Env.PyDict_New(m)
	a = m.M
	if d8 != 0 {
		goto bp
	}
	y = gW
	z = 425
e:
	P = s
	Q = y
	R = t
	S = o
	T = z
	U = p
	goto h
ap:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = d7
	goto d
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G9
	if gS != gT {
		goto bq
	}
	t = d
	goto d
a6:
	gQ = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < d3 {
		t = a8
		goto d
	}
	gR = m.G5
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = d4
	if d4 == 0 {
		d7 = a8
		goto ap
	}
	t = a8
	goto d
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gU = m.G9
	a9 = Fn8833(m, gU, b+156, -2147483647)
	a = m.M
	if a9 == 0 {
		P = s
		Q = f
		R = d
		S = o
		T = 423
		U = p
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		t = a9
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		t = a9
		goto d
	}
	d7 = a9
	goto ap
ao:
	g0 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[163])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g1)+76))
	if ec == 0 {
		goto br
	}
	g2 = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, e, eb, q)
	a = m.M
	ed = g2
bs:
	if 0 <= ed {
		goto bt
	}
	y = q
	z = 427
	goto e
bp:
	gX = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < d9 {
		goto aq
	}
	gY = m.G5
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = ea
	if ea != 0 {
		goto aq
	}
	gZ = m.G5
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
aq:
	q = d8
	goto ao
br:
	g3 = m.Env.PyObject_SetAttr(m, e, eb, q)
	a = m.M
	ed = g3
	goto bs
bt:
	g4 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[164])))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if ef == 0 {
		goto bu
	}
	g6 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, e, ee, k)
	a = m.M
	eg = g6
bv:
	if 0 <= eg {
		goto bw
	}
	y = q
	z = 428
	goto e
bu:
	g7 = m.Env.PyObject_SetAttr(m, e, ee, k)
	a = m.M
	eg = g7
	goto bv
bw:
	g8 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[165])))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ei == 0 {
		goto bx
	}
	ha = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, e, eh, s)
	a = m.M
	ej = ha
by:
	if 0 <= ej {
		goto bz
	}
	y = q
	z = 429
	goto e
bx:
	hb = m.Env.PyObject_SetAttr(m, e, eh, s)
	a = m.M
	ej = hb
	goto by
bz:
	hc = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[166])))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hd)+76))
	if el == 0 {
		goto bA
	}
	he = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, e, ek, t)
	a = m.M
	em = he
bB:
	if 0 <= em {
		goto bC
	}
	y = q
	z = 430
	goto e
bA:
	hf = m.Env.PyObject_SetAttr(m, e, ek, t)
	a = m.M
	em = hf
	goto bB
bC:
	hg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[167])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if eo == 0 {
		goto bD
	}
	hi = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, e, en, o)
	a = m.M
	ep = hi
bE:
	if 0 <= ep {
		goto bF
	}
	y = q
	z = 431
	goto e
bD:
	hj = m.Env.PyObject_SetAttr(m, e, en, o)
	a = m.M
	ep = hj
	goto bE
bF:
	hk = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[168])))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if er == 0 {
		goto bG
	}
	hm = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, e, eq, p)
	a = m.M
	es = hm
bH:
	if 0 <= es {
		goto bI
	}
	y = q
	z = 432
	goto e
bG:
	hn = m.Env.PyObject_SetAttr(m, e, eq, p)
	a = m.M
	es = hn
	goto bH
bI:
	et = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < eu {
		ew = et
		goto bJ
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu + 1
	ew = ev
bJ:
	cb = s
	aH = k
	cc = q
	cd = t
	ce = o
	cf = ew
	cg = p
	goto v
bf:
	eD = 106951
	goto bg
}
func Fn9516(m *base.Module) int32 {
	a := m.M
	var ae, b, C, c, d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, D, r, aw, ax, ay, az, aA, aB, E, k int32
	var aC, aD, aE, aF, aG, aH, aI, F, l, aJ, aK, aL, aM, aN, aO, aP int32
	var G, s, aQ, aR, aS, aT, aU, aV, H, n, aW, aX, aY, aZ, a0, a1 int32
	var a2, I, o, a3, a4, a5, a6, a7, a8, a9, J, p, ba, bb, bc, bd int32
	var be, bf, bg, K, t, bh, bi, bj, bk, bl, bm, L, u, bn, bo, bp int32
	var bq, br, bs, N, q, bt, bu, bv, bw, bx, by, bz, O, i, bA, bB int32
	var bC, bD, bE, bF, bG, bH, P, g, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, Q, j, bT, bU, bV, bW, bX, bY, bZ, b0, R, h, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, S, e, cc, cd, ce, cf int32
	var cg, ch, ci, cj, y, ck, w, T, U, cl, cm, cn, co, V, f, cp int32
	var cq, cr, cs, ct, cu, cv, cw, z, cx, x, W, X, cy, cz, cA, cB int32
	var Y, Z, aa, A, ab, B, ac, ad, v int32
	var cC, cD, cE int64
	ae = m.G0
	b = ae - 176
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = C
		goto b
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	cC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cC
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	D = Fn9530(m, b+76, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	E = Fn9530(m, b+72, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	F = Fn9530(m, b+68, b+80, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	G = Fn9530(m, b+64, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[205])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	H = Fn9530(m, b+60, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	I = Fn9530(m, b+56, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	J = Fn9530(m, b+52, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218]))) = J
	if J == 0 {
		goto a
	}
	p = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	K = Fn9530(m, b+48, b+80, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224])))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[225])))
	L = Fn9530(m, b+44, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[226]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
	N = Fn9530(m, b+40, b+80, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	O = Fn9530(m, b+36, b+80, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	cD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cD, int64(32))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	P = Fn9530(m, b+32, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	Q = Fn9530(m, b+28, b+80, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	cE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cE, int64(32))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	R = Fn9530(m, b+24, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	S = Fn9530(m, b+20, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	V = Fn9530(m, b+16, b+80, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	Y = Fn9530(m, b+12, b+80, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272]))) = Y
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		v = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	A = 0
	if aa == A {
		ad = A
		goto c
	}
	v = A
b:
	m.G0 = b + 176
	return v
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = ad
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		v = C
		goto b
	}
	B = -1
	ac = ab + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		v = B
		goto b
	}
	ad = B
	goto c
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, aU, fs, aq, bL, aV, bM, aW, bN, aX, bO, aY, bP, ft, fu int32
	var aZ, bQ, a0, bR, a1, bS, a2, bT, ar, fv, fw, fx, fy, fz, bU, bV int32
	var a3, bW, a4, fA, bX, bY, a5, L, N, fB, fC, fD, fE, bZ, b0, b1 int32
	var O, a6, a7, e, fF, a8, fG, R, b2, b3, fH, fI, fJ, b4, n, fK int32
	var fL, fM, fN, b5, b6, a9, b7, b8, b9, ca, fO, ba, fP, S, cb, cc int32
	var fQ, fR, fS, cd, A, fT, fU, fV, ce, cf, cg, ch, y, fW, bb, J int32
	var fX, ci, bc, cj, bd, ck, fY, as, h, i, cl, fZ, f0, at, cm, cn int32
	var co, cp, f1, cq, f2, cr, au, cs, ct, cu, cv, f3, cw, f4, cx, f5 int32
	var B, cy, T, cz, U, cA, c, o, cB, f6, be, f7, V, cC, cD, f8 int32
	var f9, ga, cE, C, gb, cF, gc, cG, gd, ge, f, cH, cI, gf, gg, gh int32
	var gi, cJ, gj, cK, bf, cL, bg, bh, cM, cN, bi, cO, gk, W, cP, bj int32
	var bk, cQ, gl, cR, bl, P, gm, gn, gp, av, bm, cS, bn, cT, gq, cU int32
	var bo, cV, gr, cW, X, bp, gs, aw, cX, cY, gt, gu, ax, cZ, c0, c1 int32
	var c2, c3, c4, bq, ay, c5, c6, c7, c8, az, c9, da, db, dc, dd, de int32
	var df, gv, br, gw, Y, dg, dh, gx, gy, gz, di, p, gA, gB, gC, gD int32
	var dj, dk, dl, dm, dn, gE, gF, z, gG, bs, K, gH, do, bt, dp, bu int32
	var dq, gI, aA, j, k, dr, gJ, gK, aB, ds, dt, du, dv, gL, dw, gM int32
	var dx, aC, dy, dz, dA, dB, gN, dC, gO, dD, gP, D, dE, Z, dF, aa int32
	var dG, q, d, dH, gQ, bv, gR, ab, dI, dJ, gS, gT, gU, dK, E, gV int32
	var dL, gW, dM, gX, gY, g, dN, dO, gZ, g0, g1, g2, dP, g3, dQ, bw int32
	var dR, bx, by, dS, dT, bz, dU, g4, ac, dV, bA, bB, dW, g5, dX, bC int32
	var Q, g6, g7, g8, aD, bD, dY, bE, dZ, g9, d0, bF, d1, ha, d2, ad int32
	var bG, hb, aE, d3, d4, hc, hd, aF, d5, d6, d7, d8, d9, ea, bH, aG int32
	var eb, ec, ed, ee, aH, ef, eg, eh, ei, ej, ek, el, he, hf, aI, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ae, af, ag, ah, ai, ex int32
	var aJ, ey, ez, eA, eB, bI, eC, eD, bJ, eE, eF, eG, eH, aj, ak, al int32
	var am, an, eI, aK, eJ, eK, eL, eM, bK, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, r, s, t, u, v, w, eX, eY, eZ, e0, F, G, H int32
	var I, e1, e2, e3, e4, e5, e6, x, e7, e8, hg, l, aL, e9, fa, aM int32
	var fb, fc, aN, fd, fe, aO, ff, fg, ao, aP, hh, hi, hj, aQ, fh, fi int32
	var aR, fj, fk, aS, fl, fm, aT, fn, fo, fp, ap int32
	var fq, hk, hl int64
	_, _, _, _ = fx, gu, hd, hj
	fr = m.G0
	b = fr - 112
	m.G0 = b
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fq
	aU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	hk = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	if l3 == 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto n
	}
	if aq == 0 {
		goto ab
	}
	bL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 11464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 29040
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ar+106331, b)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	fp = m.G1
	Fn9685(m, fp+11454, 110, fp+3039)
	a = m.M
	ap = 0
p:
	m.G0 = b + 112
	return ap
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 11464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 29040
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aP+106331, b+32)
	a = m.M
	goto n
aU:
	ao = N + 2
	goto e
aV:
	ao = N + 3
	goto e
q:
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[276])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[277])))
	fG = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a8, fG)
	a = m.M
	if R == 0 {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		n = R
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b2 + 1
	n = R
af:
	fK = m.G26
	if n == fK {
		goto ag
	}
	fL = m.G14
	if n == fL {
		goto ag
	}
	fM = m.G5
	if n != fM {
		goto aX
	}
ag:
	fN = m.G26
	b7 = base.B2i32(n == fN)
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto ah
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if b7 == 0 {
		goto f
	}
	ca = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[276])))
	ba = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[278])))
	fP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fO, ba, fP)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		A = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cb + 1
	A = S
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+87)))
	if fU&16 != 0 {
		goto a0
	}
	fV = m.Env.PyObject_IsInstance(m, O, A)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto aj
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if fV != 0 {
		goto r
	}
f:
	df = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[276])))
	br = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[279])))
	gw = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gv, br, gw)
	a = m.M
	if Y == 0 {
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		p = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dg + 1
	p = Y
ak:
	gA = m.G26
	if p == gA {
		goto al
	}
	gB = m.G14
	if p == gB {
		goto al
	}
	gC = m.G5
	if p != gC {
		goto a2
	}
al:
	gD = m.G26
	dl = base.B2i32(p == gD)
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto am
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if dl == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+87)))
	if gF&16 == 0 {
		goto d
	}
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bs = gG
a4:
	K = *(*int32)(unsafe.Add(a, uint32(bs)))
	if K == 0 {
		goto a5
	}
	gH = m.G5
	if K != gH {
		goto a6
	}
a5:
	do = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if do != 0 {
		bs = do
		goto a4
	}
	bt = 0
	aA = bt
	j = bt
	k = bt
a7:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dr + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aB = m.Env.PyObject_VectorcallMethod(m, gK, b+64, int32(-2147483644), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if aB == 0 {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	gL = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < dw {
		goto ba
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = dw + 1
ba:
	dx = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aA
	if aC == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	gN = m.G5
	if j == 0 {
		l = gN
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	gO = m.G5
	if 1073741823 < dC {
		l = gO
		goto b
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	gP = m.G5
	if dD == 0 {
		e8 = j
		goto ap
	}
	l = gP
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e9 {
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fa
	if fa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fb {
		goto y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fc
	if fc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		ap = l
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		ap = l
		goto p
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fg
	if fg != 0 {
		ap = l
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = l
	goto p
aq:
	bU = 0
	bV = (bU - l2) & 3
	if bV == bU {
		a5 = l2
		goto bb
	}
	a3 = b + 96 + l2<<2
	bW = bV
	a4 = l2
bc:
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fA == 0 {
		ao = a4
		goto e
	}
	bX = a4 + 1
	bY = bW + -1
	if bY != 0 {
		a3 = a3 + 4
		bW = bY
		a4 = bX
		goto bc
	}
	a5 = bX
bb:
	if uint32(l2+-1) < 3 {
		goto q
	}
	L = b + 96 + a5<<2
	N = a5
bd:
	fB = *(*int32)(unsafe.Add(a, uint32(L)))
	if fB == 0 {
		ao = N
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fC != 0 {
		goto be
	}
	ao = N + 1
	goto e
aR:
	fy = m.G1
	fz = Fn9787(m, l3, bL, b+64, b+96, l2, aq, fy+11464)
	a = m.M
	if fz < 0 {
		goto n
	}
	goto aq
ab:
	if l2 != 4 {
		goto aT
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	goto q
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	ft = m.G1
	fu = Fn9787(m, l3, bL, b+64, b+96, l2, aq, ft+11464)
	a = m.M
	if fu < 0 {
		goto n
	}
	if 3 < uint32(l2) {
		goto q
	}
	goto aq
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	goto ac
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	goto ad
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	goto ae
be:
	fD = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fD == 0 {
		goto aU
	}
	fE = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fE == 0 {
		goto aV
	}
	bZ = 4
	b0 = N + bZ
	if b0 != bZ {
		L = L + 16
		N = b0
		goto bd
	}
	goto q
ap:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	hg = m.G5
	l = hg
	goto b
a:
	e7 = m.G1
	Fn9685(m, e7+11454, x, e7+3039)
	a = m.M
	l = 0
	goto b
aW:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	fH = m.G20
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, b3, fI)
	a = m.M
	if fJ != 0 {
		goto bn
	}
	x = 111
	goto a
ar:
	b4 = Fn9697(m, a8)
	a = m.M
	if b4 != 0 {
		n = b4
		goto af
	}
	x = 111
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
g:
	if G == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if H == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if I == 0 {
		x = F
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e5 {
		x = F
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e6
	if e6 != 0 {
		x = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = F
	goto a
c:
	if r == 0 {
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if u == 0 {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = s
	G = t
	H = v
	I = w
	goto g
aX:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aY
	}
	a9 = 0
	r = n
	s = 111
	t = a9
	u = b5
	v = a9
	w = a9
	goto c
as:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	r = eQ
	s = eR
	t = eS
	u = eT
	v = eU
	w = eV
	goto c
at:
	eI = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = as
	if aK == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto E
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eM
	if eM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bK = 0
	if h == bK {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = bK
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eN {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = bK
		goto c
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eO
	eP = 0
	if eO != 0 {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = eP
		goto c
	}
	eQ = aj
	eR = ak
	eS = al
	eT = am
	eU = an
	eV = eP
	eW = h
	goto as
au:
	aj = eE
	ak = eF
	al = eG
	am = eH
	an = 0
	goto at
av:
	eE = c
	eF = 115
	eG = o
	eH = B
	goto au
aZ:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aw
	}
	fQ = m.G20
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cc, fR)
	a = m.M
	if fS != 0 {
		goto bo
	}
	x = 111
	goto a
aw:
	cd = Fn9697(m, ba)
	a = m.M
	if cd != 0 {
		A = cd
		goto ai
	}
	x = 111
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
r:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bb = fW
bp:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bq
	}
	fX = m.G5
	if J != fX {
		goto br
	}
bq:
	ci = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ci != 0 {
		bb = ci
		goto bp
	}
	bc = 0
	as = bc
	h = bc
	i = bc
bs:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	at = m.Env.PyObject_VectorcallMethod(m, f0, b+64, int32(-2147483644), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto ax
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	if at == 0 {
		goto bu
	}
	co = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < co {
		goto ay
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cp
	if cp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ay:
	f1 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < cq {
		goto bv
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = cq + 1
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = as
	if au == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	f3 = m.G5
	if h == 0 {
		l = f3
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	f4 = m.G5
	if 1073741823 < cw {
		l = f4
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	f5 = m.G5
	if cx != 0 {
		l = f5
		goto b
	}
	e8 = h
	goto ap
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto r
br:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cj + 1
bw:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ck {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ck + 1
bx:
	fY = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	as = J
	h = fY
	i = bd
	goto bs
bu:
	B = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	if B != 0 {
		goto by
	}
	cy = 0
	c = cy
	o = cy
H:
	cB = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[276])))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[277])))
	f7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f6, be, f7)
	a = m.M
	if V == 0 {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		C = V
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
	C = V
az:
	gb = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[282])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cG == 0 {
		goto bA
	}
	gd = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, C, cF)
	a = m.M
	f = gd
bB:
	if f != 0 {
		goto bC
	}
	aj = c
	ak = 115
	al = o
	am = B
	an = C
	goto at
by:
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cz + 1
bD:
	U = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if U == 0 {
		c = T
		o = 0
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		c = T
		o = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	c = T
	o = U
	goto H
bz:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bE
	}
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cD, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cE = Fn9697(m, be)
	a = m.M
	if cE == 0 {
		goto av
	}
	C = cE
	goto az
bA:
	ge = m.Env.PyObject_GetAttr(m, C, cF)
	a = m.M
	f = ge
	goto bB
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aA
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	if c == f {
		aw = 1
		goto I
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto J
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if gh&64 == 0 {
		goto J
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gi)+84))
	if -1 < cJ {
		goto aB
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gj&64 == 0 {
		goto aB
	}
	cK = 1
	if c == f {
		W = cK
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bf == 0 {
		goto bF
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= cL {
		goto bG
	}
	cP = 0
bH:
	aw = cP
I:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto aC
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	if B == 0 {
		goto aD
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if gt == o {
		goto aD
	}
	gu = m.Env.PyException_SetTraceback(m, B, o)
	a = m.M
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = B
	if ax == 0 {
		goto K
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto K
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	if c0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if c == 0 {
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if aw != 0 {
		goto bI
	}
	bq = 0
	eE = bq
	eF = 113
	eG = bq
	eH = bq
	goto au
J:
	gs = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aw = gs
	goto I
aB:
	if cJ&67108864 == 0 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bj {
		goto bJ
	}
	bp = 0
aE:
	aw = bp
	goto I
h:
	cP = W
	goto bH
bF:
	bi = c
bK:
	if bi == 0 {
		goto bL
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cO != f {
		bi = cO
		goto bK
	}
	W = cK
	goto h
bG:
	bg = bf + 16
	bh = cL + -1
bM:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	cN = base.B2i32(cM == f)
	if cM == f {
		W = cN
		goto h
	}
	if bh != 0 {
		bg = bg + 4
		bh = bh + -1
		goto bM
	}
	W = cN
	goto h
bL:
	gk = m.G23
	W = base.B2i32(f == gk)
	goto h
bJ:
	bk = f + 16
	cQ = bj
bN:
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c == gl {
		goto bO
	}
	cR = cQ + -1
	if cR != 0 {
		bk = bk + 4
		cQ = cR
		goto bN
	}
	bl = 0
bP:
	P = *(*int32)(unsafe.Add(a, uint32(f+16+bl<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+84))
	if -1 < gn {
		goto i
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if gp&64 == 0 {
		goto i
	}
	av = 1
	if c == P {
		X = av
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bm == 0 {
		goto bQ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if cS < 1 {
		goto i
	}
	bn = bm + 16
	cT = cS
bR:
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gq == P {
		X = av
		goto j
	}
	cU = cT + -1
	if cU == 0 {
		goto i
	}
	bn = bn + 4
	cT = cU
	goto bR
bO:
	bp = 1
	goto aE
j:
	bp = X
	goto aE
bS:
	X = 0
	goto j
i:
	cW = bl + 1
	if cW != bj {
		bl = cW
		goto bP
	}
	goto bS
bQ:
	bo = c
bT:
	if bo == 0 {
		goto bU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cV != P {
		bo = cV
		goto bT
	}
	X = av
	goto j
bU:
	gr = m.G23
	if P == gr {
		X = av
		goto j
	}
	goto i
bI:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+88))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = c5
	if ay == c5 {
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = as
	if az == 0 {
		goto O
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if h == 0 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto f
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto f
a1:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aF
	}
	gx = m.G20
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, dh, gy)
	a = m.M
	if gz != 0 {
		goto bV
	}
	x = 117
	goto a
aF:
	di = Fn9697(m, br)
	a = m.M
	if di != 0 {
		p = di
		goto ak
	}
	x = 117
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
a2:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dj <= dk {
		dl = dk
		goto a3
	}
	F = 117
	G = p
	H = dj
	I = 0
	goto g
aG:
	ex = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aA
	if aJ == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto R
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bI = 0
	if j == bI {
		r = ae
		s = af
		t = ag
		u = ah
		v = bI
		w = ai
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		r = ae
		s = af
		t = ag
		u = ah
		v = bI
		w = ai
		goto c
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	bJ = 0
	if eD == bJ {
		eQ = ae
		eR = af
		eS = ag
		eT = ah
		eU = bJ
		eV = ai
		eW = j
		goto as
	}
	r = ae
	s = af
	t = ag
	u = ah
	v = bJ
	w = ai
	goto c
aH:
	ae = et
	af = eu
	ag = ev
	ah = ew
	ai = 0
	goto aG
aI:
	et = q
	eu = 121
	ev = d
	ew = D
	goto aH
d:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = el + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aI = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483644), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aJ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	if aI != 0 {
		goto bX
	}
	x = 123
	goto a
a6:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dp + 1
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
bZ:
	gI = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aA = K
	j = gI
	k = bu
	goto a7
a9:
	D = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	if D != 0 {
		goto b0
	}
	dE = 0
	q = dE
	d = dE
S:
	dH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[276])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[279])))
	gR = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bv, gR)
	a = m.M
	if ab == 0 {
		goto b1
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		E = ab
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI + 1
	E = ab
aK:
	gV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[284])))
	gW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dM == 0 {
		goto b2
	}
	gX = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, E, dL)
	a = m.M
	g = gX
b3:
	if g != 0 {
		goto b4
	}
	ae = q
	af = 121
	ag = d
	ah = D
	ai = E
	goto aG
b0:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF + 1
b5:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aa == 0 {
		q = 0
		d = Z
		goto S
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		q = aa
		d = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG + 1
	q = aa
	d = Z
	goto S
b1:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto b6
	}
	gS = m.G20
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dJ, gT)
	a = m.M
	if gU == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dK = Fn9697(m, bv)
	a = m.M
	if dK == 0 {
		goto aI
	}
	E = dK
	goto aK
b2:
	gY = m.Env.PyObject_GetAttr(m, E, dL)
	a = m.M
	g = gY
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto aL
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	if d == g {
		aE = 1
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+84))
	if -1 < g0 {
		goto U
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if g1&64 == 0 {
		goto U
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g2)+84))
	if -1 < dP {
		goto aM
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if g3&64 == 0 {
		goto aM
	}
	dQ = 1
	if d == g {
		ac = dQ
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bw == 0 {
		goto b7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if 1 <= dR {
		goto b8
	}
	dV = 0
b9:
	aE = dV
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aN
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	if D == 0 {
		goto aO
	}
	hc = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if hc == q {
		goto aO
	}
	hd = m.Env.PyException_SetTraceback(m, D, q)
	a = m.M
aO:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = D
	if aF == 0 {
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto W
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d8
	if d8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if q == 0 {
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d9 {
		goto X
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ea
	if ea != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	if aE != 0 {
		goto ca
	}
	bH = 0
	et = bH
	eu = 119
	ev = bH
	ew = bH
	goto aH
U:
	hb = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	aE = hb
	goto T
aM:
	if dP&67108864 == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bA {
		goto cb
	}
	bG = 0
aP:
	aE = bG
	goto T
k:
	dV = ac
	goto b9
b7:
	bz = d
cc:
	if bz == 0 {
		goto cd
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dU != g {
		bz = dU
		goto cc
	}
	ac = dQ
	goto k
b8:
	bx = bw + 16
	by = dR + -1
ce:
	dS = *(*int32)(unsafe.Add(a, uint32(bx)))
	dT = base.B2i32(dS == g)
	if dS == g {
		ac = dT
		goto k
	}
	if by != 0 {
		bx = bx + 4
		by = by + -1
		goto ce
	}
	ac = dT
	goto k
cd:
	g4 = m.G23
	ac = base.B2i32(g == g4)
	goto k
cb:
	bB = g + 16
	dW = bA
cf:
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if d == g5 {
		goto cg
	}
	dX = dW + -1
	if dX != 0 {
		bB = bB + 4
		dW = dX
		goto cf
	}
	bC = 0
ch:
	Q = *(*int32)(unsafe.Add(a, uint32(g+16+bC<<2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+84))
	if -1 < g7 {
		goto l
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if g8&64 == 0 {
		goto l
	}
	aD = 1
	if d == Q {
		ad = aD
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bD == 0 {
		goto ci
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if dY < 1 {
		goto l
	}
	bE = bD + 16
	dZ = dY
cj:
	g9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if g9 == Q {
		ad = aD
		goto m
	}
	d0 = dZ + -1
	if d0 == 0 {
		goto l
	}
	bE = bE + 4
	dZ = d0
	goto cj
cg:
	bG = 1
	goto aP
m:
	bG = ad
	goto aP
ck:
	ad = 0
	goto m
l:
	d2 = bC + 1
	if d2 != bA {
		bC = d2
		goto ch
	}
	goto ck
ci:
	bF = d
cl:
	if bF == 0 {
		goto cm
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if d1 != Q {
		bF = d1
		goto cl
	}
	ad = aD
	goto m
cm:
	ha = m.G23
	if Q == ha {
		ad = aD
		goto m
	}
	goto l
ca:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+88))
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = eb
	if aG == eb {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aA
	if aH == 0 {
		goto Z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto Z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if k == 0 {
		goto aa
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto aa
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if j == 0 {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto d
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
bX:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		goto aQ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	eq = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		l = eq
		goto b
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = er + 1
	l = es
	goto b
}
