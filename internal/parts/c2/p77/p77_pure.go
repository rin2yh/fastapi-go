//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p76"
	"unsafe"
)

func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, bn, eq, az, bo, aX, bp, aY, bq, er, es, aZ, br, a0, bs int32
	var aA, et, eu, ev, ew, ex, bt, a1, a2, bu, ey, bv, bw, a3, S, T int32
	var ez, eA, eB, eC, bx, a4, d, by, bz, eD, bA, eE, bB, eF, eG, c int32
	var aB, eH, eI, eJ, eK, bC, bD, bE, eL, eM, eN, eO, bF, bG, h, bH int32
	var eP, bI, eQ, eR, eS, bJ, eT, eU, bK, eV, bL, bM, bN, bO, G, bP int32
	var bQ, bR, eW, eX, a5, a6, bS, bT, eY, aC, aD, a7, Z, a8, bU, v int32
	var bV, bW, aE, f, a9, ba, i, j, eZ, w, bX, bY, bZ, o, b0, b1 int32
	var e0, b2, b3, e1, bb, e2, aa, b4, b5, e3, e4, e5, b6, p, e6, b7 int32
	var e7, b8, e8, e9, q, b9, ca, cb, fa, fb, aF, bc, cc, cd, ce, cf int32
	var ab, cg, ch, ci, fc, aG, cj, ck, cl, cm, H, cn, co, cp, aH, cq int32
	var cr, fd, cs, fe, ct, cu, cv, cw, ff, fg, cx, g, cy, cz, cA, fh int32
	var fi, fj, fk, cB, cC, cD, I, cE, cF, cG, fl, bd, aI, cH, e, fm int32
	var fn, fo, fp, cI, cJ, cK, cL, fq, fr, fs, be, bf, ft, fu, r, fv int32
	var fw, x, fx, cM, fy, cN, fz, fA, U, cO, cP, fB, fC, V, ac, cQ int32
	var cR, bg, bh, cS, cT, J, ad, aJ, aK, cU, cV, cW, cX, cY, ae, af int32
	var ag, ah, ai, aj, ak, al, cZ, c0, c1, c2, c3, c4, c5, fD, bi, fE int32
	var am, c6, c7, fF, fG, fH, c8, s, fI, c9, fJ, da, fK, fL, t, db int32
	var dc, dd, fM, fN, aL, bj, de, df, dg, dh, di, dj, dk, W, fO, K int32
	var dl, fP, aM, dm, dn, do, dp, dq, dr, ds, dt, an, du, fQ, bk, fR int32
	var ao, dv, dw, fS, fT, fU, dx, u, fV, dy, fW, dz, fX, fY, k, dA int32
	var dB, dC, dD, aN, dE, dF, fZ, f0, aO, bl, dG, dH, dI, dJ, ap, X int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, f1, dT, aq, dU, y, z, A int32
	var aP, B, C, D, l, E, n, L, F, aQ, dV, dW, aR, dX, dY, dZ int32
	var d0, d1, d2, d3, bm, ar, as, at, au, av, aw, d4, d5, N, O, Y int32
	var P, Q, R, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aS, eg, eh int32
	var aT, ei, ej, ax, aU, f2, f3, f4, aV, ek, el, aW, em, en, eo, ay int32
	var f5 int64
	_, _, _ = ev, eS, f4
	ep = m.G0
	b = ep - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bn = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	f5 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f5
	if l3 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto e
	}
	if az == 0 {
		goto F
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto G
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 56639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 27635
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aA+124861, b+16)
	a = m.M
f:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	eo = m.G1
	Fn4518(m, eo+56598, 203, eo+3249)
	a = m.M
	ay = 0
g:
	m.G0 = b + 112
	return ay
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ek {
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = el
	if el != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 56639
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU + 27635
	f2 = m.G15
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aU+124861, b+48)
	a = m.M
	goto e
ay:
	ax = S + 2
	goto c
az:
	ax = S + 3
	goto c
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aA:
	eD = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[2])))
	eE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bB == 0 {
		goto aB
	}
	eF = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, a4, bA)
	a = m.M
	c = eF
aC:
	aB = 0
	if c != 0 {
		goto aD
	}
	y = 0
	z = aB
	A = 214
a:
	aP = 0
	B = y
	C = aP
	D = d
	l = aP
	E = z
	n = aP
	L = A
	F = aP
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	d3 = m.G1
	Fn4518(m, d3+56598, L, d3+3249)
	a = m.M
	bm = 0
	if c == bm {
		N = B
		O = C
		Y = D
		P = bm
		Q = E
		R = F
		goto p
	}
	ar = B
	as = C
	at = D
	au = bm
	av = E
	aw = F
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		N = ar
		O = as
		Y = at
		P = au
		Q = av
		R = aw
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	if d5 != 0 {
		N = ar
		O = as
		Y = at
		P = au
		Q = av
		R = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = ar
	O = as
	Y = at
	P = au
	Q = av
	R = aw
p:
	if Q == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	ee = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ee {
		goto I
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ef
	if ef != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eg {
		goto u
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eh
	if eh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		ay = P
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ei {
		ay = P
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ej
	if ej != 0 {
		ay = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ay = P
	goto g
J:
	bt = (2 - l2) & 3
	if bt == 0 {
		a3 = l2
		goto aE
	}
	a1 = l2
	a2 = b + 80 + l2<<2
	bu = bt
aF:
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ey == 0 {
		ax = a1
		goto c
	}
	bv = a1 + 1
	bw = bu + -1
	if bw != 0 {
		a1 = bv
		a2 = a2 + 4
		bu = bw
		goto aF
	}
	a3 = bv
aE:
	if uint32(l2+1) < 3 {
		goto h
	}
	S = a3
	T = b + 80 + a3<<2
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	if ez == 0 {
		ax = S
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if eA != 0 {
		goto aH
	}
	ax = S + 1
	goto c
av:
	ew = m.G1
	ex = Fn4602(m, l3, bo, b+88, b+80, l2, az, ew+56639)
	a = m.M
	if ex < 0 {
		goto e
	}
	goto J
F:
	if l2 != 2 {
		goto ax
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = br + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	goto h
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bq + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	er = m.G1
	es = Fn4602(m, l3, bo, b+88, b+80, l2, az, er+56639)
	a = m.M
	if es < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto G
aH:
	eB = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if eB == 0 {
		goto ay
	}
	eC = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if eC == 0 {
		goto az
	}
	bx = S + 4
	if bx != 2 {
		S = bx
		T = T + 16
		goto aG
	}
	goto h
aB:
	eG = m.Env.PyObject_GetAttr(m, a4, bA)
	a = m.M
	c = eG
	goto aC
aD:
	eH = m.G18
	if c == eH {
		goto K
	}
	eI = m.G17
	if c == eI {
		goto K
	}
	eJ = m.G5
	if c != eJ {
		goto aM
	}
K:
	eK = m.G18
	bE = base.B2i32(c == eK)
aN:
	if bE != 0 {
		goto aO
	}
	eL = m.G18
	if d == eL {
		goto L
	}
	eM = m.G17
	if d == eM {
		goto L
	}
	eN = m.G5
	if d != eN {
		goto aP
	}
L:
	eO = m.G18
	c3 = base.B2i32(d == eO)
aQ:
	if c3 == 0 {
		goto aR
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[4])))
	fE = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bi, fE)
	a = m.M
	if am == c4 {
		goto aS
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		s = am
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c6 + 1
	s = am
M:
	fI = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[5])))
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if da == 0 {
		goto aT
	}
	fK = m.T0[da].(func(*base.Module, int32, int32) int32)(m, s, c9)
	a = m.M
	t = fK
aU:
	db = 218
	if t != 0 {
		goto aV
	}
	dB = s
	dC = 0
	dD = db
aW:
	aN = 0
	B = aN
	C = aN
	D = d
	l = dB
	E = dC
	n = aN
	L = dD
	F = aN
	goto b
N:
	y = c1
	z = 0
	A = c2
	goto a
aM:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aN
	}
	c1 = bC
	c2 = 216
	goto N
aO:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto aX
	}
	y = 0
	z = aB
	A = 220
	goto a
aP:
	bF = 0
	bG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bF <= bG {
		c3 = bG
		goto aQ
	}
	c1 = bF
	c2 = 218
	goto N
aX:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	eP = m.G5
	if c != eP {
		goto aY
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 20102
	eQ = m.G4
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, bI+125025, b)
	a = m.M
	bQ = bH
aZ:
	y = bQ
	z = h
	A = 221
	goto a
O:
	bW = b + 92
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	f = aE
	a9 = aE
	ba = aE
P:
	i = a9
	j = ba
a0:
	eZ = Fn4624(m, v, bV, b+100, b+108, b+104, bU)
	a = m.M
	switch eZ + 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == bZ {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e0 = m.G5
	if o == e0 {
		i = o
		j = w
		goto a0
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[6])))
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e1, bb, e2)
	a = m.M
	if aa == b2 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		p = aa
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4 + 1
	p = aa
Q:
	e6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[7])))
	e7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b8 == 0 {
		goto a4
	}
	e8 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, p, b7)
	a = m.M
	q = e8
a5:
	b9 = 222
	if q == 0 {
		ah = p
		ai = b9
		aj = o
		ak = w
		al = f
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	fa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fb = m.G12
	if fa == fb {
		goto a6
	}
	ab = q
	cg = 0
	ch = -2147483647
	ci = bW
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	fc = Fn4517(m, ab, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fc
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H != 0 {
		goto a8
	}
	ah = 0
	ai = b9
	aj = o
	ak = w
	al = f
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto T
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	B = ak
	C = aj
	D = d
	l = 0
	E = h
	n = ah
	L = ai
	F = al
	goto b
U:
	bU = bO
	v = G
	bV = 0
	goto O
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	if Z != 0 {
		bU = a7
		v = Z
		bV = a8
		goto O
	}
	y = 0
	z = h
	A = 221
	goto a
j:
	a7 = 0
	Z = aC
	a8 = aD
	goto y
a9:
	eY = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aC = eY
	aD = 0
	goto j
ba:
	bR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eW = m.G13
	if bR == eW {
		goto U
	}
	eX = m.G14
	if bR == eX {
		goto U
	}
	a5 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	a6 = 0
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		aC = a5
		aD = a6
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		aC = a5
		aD = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aC = a5
	aD = a6
	goto j
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G16
	eU = m.G1
	if bJ == eT {
		goto bb
	}
	bK = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[8])))
	eV = m.G35
	if bJ != eV {
		goto bc
	}
bb:
	bL = m.Env.PyDict_Size(m, c)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM <= 1073741823 {
		goto bd
	}
	a7 = 1
	Z = c
	a8 = bL
	goto y
bc:
	if bK == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bO = 0
	G = m.Env.PyObject_VectorcallMethod(m, bK, b+88, int32(-2147483647), bO)
	a = m.M
	if G != 0 {
		goto ba
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	bQ = bP
	goto aZ
bd:
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + bN
	a7 = bN
	Z = c
	a8 = bL
	goto y
V:
	ah = 0
	ai = 222
	aj = o
	ak = w
	al = f
	goto i
d:
	B = j
	C = i
	D = ae
	l = af
	E = h
	n = 0
	L = ag
	F = f
	goto b
W:
	if cK == 0 {
		goto X
	}
	cL = 0
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[9])))
	fs = m.Env.PyDict_SetItem(m, h, fr, e)
	a = m.M
	if cL <= fs {
		goto X
	}
	ae = e
	af = cL
	ag = 226
	goto d
a1:
	ah = 0
	ai = 221
	aj = i
	ak = j
	al = f
	goto i
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
be:
	cw = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cx = 0
	g = m.Env.PyObject_VectorcallMethod(m, fg, b+88, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cA = 224
	if g == 0 {
		ae = d
		af = cx
		ag = cA
		goto d
	}
	fh = m.G18
	if g == fh {
		goto aa
	}
	fi = m.G17
	if g == fi {
		goto aa
	}
	fj = m.G5
	if g != fj {
		goto bf
	}
aa:
	fk = m.G18
	cD = base.B2i32(g == fk)
bg:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if cD != 0 {
		goto bh
	}
	if 1073741823 < I {
		goto ab
	}
	cE = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cF <= 1073741823 {
		goto bi
	}
	e = d
z:
	fm = m.G18
	if e == fm {
		goto ac
	}
	fn = m.G17
	if e == fn {
		goto ac
	}
	fo = m.G5
	if e != fo {
		goto bj
	}
ac:
	fp = m.G18
	cK = base.B2i32(e == fp)
	goto W
bk:
	ah = cs
	ai = 223
	aj = o
	ak = w
	al = H
	goto i
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bl
	}
	e3 = m.G22
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b5, e4)
	a = m.M
	if e5 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b6 = Fn4521(m, bb)
	a = m.M
	if b6 == 0 {
		goto V
	}
	p = b6
	goto Q
a4:
	e9 = m.Env.PyObject_GetAttr(m, p, b7)
	a = m.M
	q = e9
	goto a5
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
bm:
	cd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cd {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cd + 1
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto ad
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	ab = bc
	cg = aF
	ch = 2
	ci = b + 88
	goto a7
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cn {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cn + 1
bo:
	if f == 0 {
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fd = m.G5
	if aH == fd {
		f = H
		a9 = o
		ba = w
		goto P
	}
	cs = 0
	fe = m.Env.PyDict_SetItem(m, h, H, o)
	a = m.M
	if cs <= fe {
		f = H
		a9 = o
		ba = w
		goto P
	}
	goto bk
bf:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cC < cB {
		ae = d
		af = cB
		ag = cA
		goto d
	}
	cD = cC
	goto bg
af:
	if 1073741823 < bd {
		e = aI
		goto z
	}
	cH = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		e = aI
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aI
	goto z
bh:
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	if I == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = fl
	aI = g
	goto af
bi:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	bd = cG
	aI = d
	goto af
bj:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cI <= cJ {
		cK = cJ
		goto W
	}
	ae = e
	af = cI
	ag = 225
	goto d
X:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bf = 228
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[10])))
	r = Fn4512(m, fu)
	a = m.M
	if r == 0 {
		B = j
		C = i
		D = e
		l = 0
		E = h
		n = be
		L = bf
		F = f
		goto b
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[4])))
	x = Fn4512(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x == 0 {
		goto ag
	}
	fx = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[5])))
	fy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cN == 0 {
		goto bp
	}
	fz = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, x, cM)
	a = m.M
	U = fz
bq:
	if U == 0 {
		goto ag
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G12
	if fB == fC {
		goto br
	}
	J = r
	ad = 0
	aJ = bW
	aK = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	cU = Fn4517(m, J, aJ, aK)
	a = m.M
	Fn4501(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	if cU == 0 {
		goto bs
	}
	ar = j
	as = i
	at = e
	au = cU
	av = h
	aw = f
	goto H
ag:
	B = j
	C = i
	D = e
	l = r
	E = h
	n = be
	L = bf
	F = f
	goto b
bp:
	fA = m.Env.PyObject_GetAttr(m, x, cM)
	a = m.M
	U = fA
	goto bq
br:
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR + 1
bu:
	bg = 3
	bh = b + 88
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		J = ac
		ad = V
		aJ = bh
		aK = bg
		goto C
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		J = ac
		ad = V
		aJ = bh
		aK = bg
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = ac
	ad = V
	aJ = bh
	aK = bg
	goto C
bs:
	ae = e
	af = 0
	ag = bf
	goto d
ak:
	dU = 0
	y = dU
	z = dU
	A = 218
	goto a
al:
	y = 0
	z = aB
	A = 218
	goto a
am:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	ar = aq
	as = aq
	at = d
	au = dT
	av = aq
	aw = aq
	goto H
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = m.G12
	if fZ == f0 {
		goto bw
	}
	ap = k
	X = 0
	dK = b + 92
	dL = -2147483648
bx:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	dN = Fn4517(m, ap, dK, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	if X == dM {
		goto D
	}
	dO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dO {
		goto D
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dP
	if dP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	if dN != 0 {
		goto by
	}
	y = 0
	z = dS
	A = dA
	goto a
aR:
	du = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[4])))
	fR = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bk, fR)
	a = m.M
	if ao == 0 {
		goto bz
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dv {
		u = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv + 1
	u = ao
ap:
	fV = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[5])))
	fW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dz == 0 {
		goto bA
	}
	fX = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, u, dy)
	a = m.M
	k = fX
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	dA = 218
	if k != 0 {
		goto bv
	}
	dB = u
	dC = aB
	dD = dA
	goto aW
aS:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bC
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, c7, fG)
	a = m.M
	if fH == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	c8 = Fn4521(m, bi)
	a = m.M
	if c8 == 0 {
		goto ak
	}
	s = c8
	goto M
aT:
	fL = m.Env.PyObject_GetAttr(m, s, c9)
	a = m.M
	t = fL
	goto aU
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G12
	if fM == fN {
		goto bD
	}
	di = 0
	dj = b + 92
	dk = -2147483648
	W = t
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	fO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[11])))
	if K == 0 {
		dt = W
		goto bF
	}
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dl + 1
bG:
	fP = m.Env.PyObject_Vectorcall(m, W, dj, dk, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fP
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ds != 0 {
		dT = ds
		goto am
	}
	dt = 0
bF:
	an = 0
	B = an
	C = an
	D = d
	l = an
	E = an
	n = dt
	L = db
	F = an
	goto b
bD:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < de {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = de + 1
bH:
	df = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < df {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = df + 1
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto at
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	di = aL
	dj = b + 88
	dk = 1
	W = bj
	goto bE
bz:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dw, fT)
	a = m.M
	if fU == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn4521(m, bk)
	a = m.M
	if dx == 0 {
		goto al
	}
	u = dx
	goto ap
bA:
	fY = m.Env.PyObject_GetAttr(m, u, dy)
	a = m.M
	k = fY
	goto bB
bw:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dG {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dG + 1
bK:
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	ap = aO
	X = bl
	dK = b + 88
	dL = 1
	goto bx
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dT = f1
	goto am
}
func Fn4740(m *base.Module, l0 int32) int32 {
	a := m.M
	var ei, d, ej, bq, ek, el, em, br, bs, ax, aU, bt, bu, bv, bw, bx int32
	var by, aV, en, eo, ep, eq, aW, bz, aX, bA, er, bB, aY, es, bC, et int32
	var bD, bE, bF, bG, bH, bI, bJ, aZ, v, ae, bK, bL, a0, eu, ev, R int32
	var ay, J, ew, ex, bM, bN, ey, bO, bP, a1, af, ez, eA, a2, az, a3 int32
	var a4, aA, aB, a5, aC, a6, a7, eB, eC, bQ, bR, aD, eD, aE, bS, bT int32
	var eE, bU, bV, eF, bW, aF, a8, a9, bX, bY, ba, eG, eH, eI, bZ, eJ int32
	var eK, b0, ag, b1, b2, b3, b4, eL, eM, b5, eN, eO, eP, eQ, bb, eR int32
	var eS, eT, eU, bc, eV, eW, b6, eX, eY, y, bd, eZ, e0, ah, e1, e2 int32
	var e3, e4, be, ai, e5, n, aG, b7, b8, b9, A, ca, S, cb, e6, e7 int32
	var e8, cc, cd, T, ce, e9, fa, fb, cf, cg, U, ch, fc, fd, fe, ci int32
	var cj, V, ck, ff, fg, fh, cl, cm, cn, co, cp, fi, bf, fj, K, cq int32
	var fk, cr, W, cs, fl, fm, fn, ct, cu, cv, cw, fo, fp, w, fq, fr int32
	var fs, ft, cx, cy, cz, cA, cB, bg, fu, cC, fv, x, cD, cE, aH, cF int32
	var X, cG, fw, fx, fy, cH, cI, Y, cJ, fz, fA, fB, cK, cL, cM, cN int32
	var bh, fC, fD, cO, fE, L, cP, fF, cQ, Z, cR, fG, fH, fI, cS, cT int32
	var cU, cV, fJ, fK, aa, bi, cW, j, cX, cY, cZ, e, c0, c1, c2, f int32
	var c3, t, fL, fM, fN, fO, i, bj, c4, fP, fQ, g, fR, fS, c5, c6 int32
	var h, c7, fT, fU, fV, c8, fW, fX, fY, c9, fZ, f0, f1, da, f2, f3 int32
	var f4, db, f5, f6, f7, dc, f8, f9, ga, dd, gb, gc, gd, ge, gf, gg int32
	var de, gh, gi, df, dg, dh, gj, gk, N, gl, di, gm, gn, gp, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, k, dt, aj, gq, gr, gs, gt, du int32
	var gu, gv, gw, gx, dv, gy, gz, gA, gB, bk, gC, gD, gE, gF, u, dw int32
	var dx, gG, gH, gI, dy, dz, gJ, gK, gL, dA, dB, gM, gN, gO, dC, dD int32
	var gP, gQ, gR, dE, dF, gS, gT, gU, bl, dG, gV, gW, gX, aI, gY, gZ int32
	var g0, g1, z, g2, dH, dI, dJ, dK, dL, dM, dN, dO, g3, g4, g5, dP int32
	var dQ, ab, dR, dS, g6, g7, g8, dT, dU, O, dV, ac, ad, B, C, D int32
	var E, dW, ak, al, am, dX, aJ, aK, aL, aM, aN, o, p, q, l, r int32
	var s, dY, dZ, aO, aP, aQ, aR, aS, d0, d1, an, ao, ap, aq, F, G int32
	var H, I, d2, d3, ar, as, at, au, av, aw, d4, d5, P, Q, d6, d7 int32
	var d8, g9, ha, hb, bm, bn, d9, ea, eb, ec, b, c, hc, ed, hd, he int32
	var bo, ee, aT, hf, ef, eg, hg, hh, hi, hj, hk, hl, eh, bp int32
	var hm int64
	_, _, _ = er, gl, g2
	ei = m.G0
	d = ei - 256
	m.G0 = d
	ej = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[12])))
	if bq == 0 {
		goto Y
	}
	if bq != l0 {
		goto Z
	}
	bp = 0
q:
	m.G0 = d + 256
	return bp
Y:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < br {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = br + 1
aa:
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12]))) = l0
	ax = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13]))) = ax
	aU = 0
	if ax != 0 {
		goto ab
	}
	b = aU
	c = 1
a:
	hc = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[12])))
	if ed == 0 {
		goto ac
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[13])))
	if b^1|base.B2i32(he == 0) != 0 {
		aT = ed
		goto ad
	}
	bo = m.G1
	Fn4752(m, bo+74721, c, bo+3688)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	if ee == 0 {
		goto c
	}
	aT = ee
ad:
	hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[12]))) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ef {
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eg
	if eg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[12])))
	if hl != 0 {
		goto ae
	}
	eh = -1
af:
	bp = eh
	goto q
Z:
	ek = m.G1
	el = m.G6
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+124379)
	a = m.M
	bp = -1
	goto q
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bt + 1
ag:
	bu = m.G1
	bv = m.Env.PyImport_AddModuleRef(m, bu+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14]))) = bv
	if bv == 0 {
		b = aU
		c = 1
		goto a
	}
	bw = m.G1
	bx = m.Env.PyImport_AddModuleRef(m, bw+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15]))) = bx
	if bx == 0 {
		b = aU
		c = 1
		goto a
	}
	by = 0
	aV = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	eo = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	ep = m.Env.PyObject_SetAttrString(m, en, aV+95811, eo)
	a = m.M
	if !(by <= ep) {
		b = by
		c = 1
		goto a
	}
	eq = m.G7
	aW = *(*int32)(unsafe.Add(a, uint32(eq)))
	if aW&-65536 == 51314688 {
		goto ah
	}
	bz = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aW)>>(uint(bz)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 74726
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aX + 54375
	bA = d + 48
	er = m.Env.PyOS_snprintf(m, bA, int32(200), aX+72655, d+bz)
	a = m.M
	bB = 1
	aY = 0
	es = m.Env.PyErr_WarnEx(m, aY, bA, bB)
	a = m.M
	if es < aY {
		b = aY
		c = bB
		goto a
	}
ah:
	bC = 0
	et = m.G1
	bD = m.Env.PyTuple_New(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[16]))) = bD
	if bD == 0 {
		b = bC
		c = 1
		goto a
	}
	bE = 0
	bF = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, bF+125320, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[17]))) = bG
	if bG == 0 {
		b = bE
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyUnicode_FromStringAndSize(m, bI+125320, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[18]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	aZ = 0
	v = m.Env.PyBytes_FromStringAndSize(m, aZ, int32(3299))
	a = m.M
	if v == aZ {
		b = aZ
		c = 1
		goto a
	}
	ae = v + 16
	bK = 0
	bL = bK
	a0 = bK
ai:
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+345424+a0))))
	R = bL
	ay = ev | 65280
	J = a0 + 1
aj:
	if ay&1 == 0 {
		goto ak
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+345424+J))))
	*(*uint8)(unsafe.Add(a, uint32(ae+R))) = uint8(ex)
	bM = 1
	aA = R + bM
	aB = J + bM
al:
	if 3299 <= uint32(aA) {
		goto am
	}
	if ay&512 == 0 {
		bL = aA
		a0 = aB
		goto ai
	}
	R = aA
	ay = int32(uint32(ay) >> 1)
	J = aB
	goto aj
am:
	if aB != 1979 {
		goto an
	}
	a5 = 0
	aC = a5
	a6 = a5
	a7 = a5
ao:
	eB = m.G1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(eB+345152+aC))))
	bQ = eC & 2047
	bR = 0
	aD = m.Env.PyUnicode_DecodeUTF8(m, ae+a6, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aD
	if aD == bR {
		aE = aD
		goto r
	}
	if uint32(a7) < 13 {
		aE = aD
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aE = eD
r:
	if aE != 0 {
		goto ap
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	b = 0
	c = 1
	goto a
ak:
	bN = J + 2
	ey = m.G1
	bO = ey + 345424 + J
	bP = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	a1 = bP & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bO+1))))
	if bP <= -1 {
		goto aq
	}
	a2 = bN
	az = af
	a3 = a1
s:
	a4 = az + 3
	if a4 == 0 {
		goto ar
	}
	base.MemoryCopy(m, ae+R, ae+(R-(a3+az))+-3, a4)
ar:
	aA = a4 + R
	aB = a2
	goto al
aq:
	if !(base.I32_extend8_s(af) < 0) {
		a2 = bN
		az = af & 31
		a3 = af<<2&384 + a1
		goto s
	}
	ez = m.G1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+345424+J+2))))
	a2 = J + 3
	az = eA
	a3 = af<<7&16256 + a1
	goto s
t:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = eb
	c = ec
	goto a
an:
	g9 = m.G1
	ha = m.G6
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+71636)
	a = m.M
	bm = 1
	bn = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d9 {
		b = bn
		c = bm
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ea
	if ea != 0 {
		b = bn
		c = bm
		goto a
	}
	eb = bn
	ec = bm
	goto t
as:
	eF = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, ae+bU, int32(272))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[19]))) = bW
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if bW != 0 {
		goto at
	}
	a8 = 1
	a9 = 0
	if 1073741823 < aF {
		b = a9
		c = a8
		goto a
	}
	bX = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX == 0 {
		eb = a9
		ec = a8
		goto t
	}
	b = a9
	c = a8
	goto a
ap:
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(eE+991412+aC+88))) = aE
	bU = a6 + bQ
	bV = a7 + 1
	if bV != 68 {
		aC = aC + 4
		a6 = bU
		a7 = bV
		goto ao
	}
	goto as
at:
	if 1073741823 < aF {
		goto u
	}
	bY = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	ba = 88
au:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG+991412+ba)))
	eI = m.Env.PyObject_Hash(m, eH)
	a = m.M
	if eI == -1 {
		goto o
	}
	bZ = ba + 4
	if bZ != 364 {
		ba = bZ
		goto au
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		goto d
	}
	eK = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	b0 = 1
	ag = m.Env.PyTuple_Pack(m, b0, d)
	a = m.M
	if ag == 0 {
		goto av
	}
	b1 = m.G1
	b2 = Fn4741(m, 0, b1+836480, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[20]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		b5 = b2
		goto aw
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b4
	if b4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[20])))
	b5 = eM
aw:
	if b5 != 0 {
		goto v
	}
av:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto v
	}
	b = b0
	c = 1
	goto a
d:
	d8 = 1
	b = d8
	c = d8
	goto a
v:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO != 0 {
		goto d
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[21])))
	if eQ == 0 {
		goto ay
	}
	bb = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[12])))
	eS = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[22])))
	eT = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	eU = m.Env.PyObject_SetAttr(m, eR, eS, eT)
	a = m.M
	if eU < 0 {
		goto d
	}
ay:
	bc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bc == 0 {
		goto d
	}
	eV = m.G1
	eW = m.Env.PyDict_GetItemString(m, bc, eV+74726)
	a = m.M
	if eW != 0 {
		goto az
	}
	b6 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[12])))
	eY = m.Env.PyDict_SetItemString(m, bc, b6+74726, eX)
	a = m.M
	if eY < 0 {
		goto d
	}
az:
	y = m.G1
	bd = m.G16
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26]))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27]))) = y + 991760
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28]))) = y + 991700
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29]))) = y + 991688
	eZ = Fn4742(m)
	a = m.M
	if eZ < 0 {
		goto d
	}
	e0 = Fn4743(m)
	a = m.M
	if e0 < 0 {
		goto d
	}
	ah = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = e4
	be = 0
	ai = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	n = Fn4744(m, e5, d+48, 4, be, be)
	a = m.M
	if n == 0 {
		b = ai
		c = 3
		goto a
	}
	aG = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[33])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[31])))
	A = 3
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[30])))
	S = Fn4745(m, n, ca)
	a = m.M
	if S == 0 {
		ak = A
		al = be
		am = n
		goto i
	}
	cb = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[13])))
	e8 = m.Env.PyDict_SetItem(m, e7, ca, S)
	a = m.M
	if e8 < cb {
		B = S
		C = A
		D = cb
		E = n
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = Fn4745(m, n, b9)
	a = m.M
	if T == 0 {
		ac = A
		ad = n
		goto g
	}
	ce = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[13])))
	fb = m.Env.PyDict_SetItem(m, fa, b9, T)
	a = m.M
	if fb < ce {
		B = T
		C = A
		D = ce
		E = n
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	U = Fn4745(m, n, b8)
	a = m.M
	if U == 0 {
		ac = A
		ad = n
		goto g
	}
	ch = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[13])))
	fe = m.Env.PyDict_SetItem(m, fd, b8, U)
	a = m.M
	if fe < ch {
		B = U
		C = A
		D = ch
		E = n
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	V = Fn4745(m, n, b7)
	a = m.M
	if V == 0 {
		ac = A
		ad = n
		goto g
	}
	ck = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[13])))
	fh = m.Env.PyDict_SetItem(m, fg, b7, V)
	a = m.M
	if fh < ck {
		B = V
		C = A
		D = ck
		E = n
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cp = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fi
	bf = 0
	fj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
	K = Fn4744(m, fj, d+48, 1, bf, bf)
	a = m.M
	if K != 0 {
		goto aA
	}
	b = 1
	c = 4
	goto a
j:
	if Q == 0 {
		b = ai
		c = P
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		b = ai
		c = P
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		b = ai
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	b = ai
	c = P
	goto a
p:
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		P = au
		Q = av
		goto j
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		P = au
		Q = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	P = au
	Q = av
	goto j
k:
	if at == 0 {
		P = ar
		Q = as
		goto j
	}
	au = ar
	av = as
	aw = at
	goto p
h:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d2 {
		ar = F
		as = G
		at = I
		goto k
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d3
	if d3 != 0 {
		ar = F
		as = G
		at = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ar = F
	as = G
	at = I
	goto k
l:
	if ap == 0 {
		ar = an
		as = ao
		at = aq
		goto k
	}
	F = an
	G = ao
	H = ap
	I = aq
	goto h
B:
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	an = aP
	ao = aQ
	ap = aR
	aq = aS
	goto l
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if o == 0 {
		an = p
		ao = q
		ap = r
		aq = s
		goto l
	}
	aO = o
	aP = p
	aQ = q
	aR = r
	aS = s
	goto B
m:
	o = 0
	p = aJ
	q = aK
	l = aL
	r = aM
	s = aN
	goto b
i:
	dX = 0
	aJ = ak
	aK = al
	aL = am
	aM = dX
	aN = dX
	goto m
e:
	dW = 0
	o = B
	p = C
	q = D
	l = E
	r = dW
	s = dW
	goto b
g:
	ak = ac
	al = 0
	am = ad
	goto i
aA:
	cq = 4
	fk = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[35])))
	W = Fn4745(m, K, cr)
	a = m.M
	if W == 0 {
		ak = cq
		al = bf
		am = K
		goto i
	}
	cs = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[13])))
	fn = m.Env.PyDict_SetItem(m, fm, cr, W)
	a = m.M
	if fn < cs {
		B = W
		C = cq
		D = cs
		E = K
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[30])))
	w = Fn4746(m, fp)
	a = m.M
	if w == 0 {
		b = 1
		c = 6
		goto a
	}
	fq = m.G18
	if w == fq {
		goto F
	}
	fr = m.G17
	if w == fr {
		goto F
	}
	fs = m.G5
	if w != fs {
		goto aB
	}
F:
	ft = m.G18
	cz = base.B2i32(w == ft)
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto G
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if cz == 0 {
		goto n
	}
	bg = m.G1
	hm = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hm
	fu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38])))
	cC = 2
	fv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	x = Fn4744(m, fu, d+48, cC, fv, cC)
	a = m.M
	if x != 0 {
		goto aD
	}
	b = 1
	c = 7
	goto a
aB:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cx <= cy {
		cz = cy
		goto aC
	}
	ak = 6
	al = cx
	am = w
	goto i
n:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[32])))
	aa = Fn4746(m, fK)
	a = m.M
	if aa != 0 {
		goto aE
	}
	b = 1
	c = 13
	goto a
aD:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[40])))
	aH = 7
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[37])))
	X = Fn4745(m, x, cF)
	a = m.M
	if X == 0 {
		ac = aH
		ad = x
		goto g
	}
	cG = 0
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13])))
	fy = m.Env.PyDict_SetItem(m, fx, cF, X)
	a = m.M
	if fy < cG {
		B = X
		C = aH
		D = cG
		E = x
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn4745(m, x, cE)
	a = m.M
	if Y == 0 {
		ac = aH
		ad = x
		goto g
	}
	cJ = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[13])))
	fB = m.Env.PyDict_SetItem(m, fA, cE, Y)
	a = m.M
	if fB < cJ {
		B = Y
		C = aH
		D = cJ
		E = x
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto J
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bh = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
	cO = 1
	fE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[43])))
	L = Fn4744(m, fD, d+48, cO, fE, cO)
	a = m.M
	if L == 0 {
		b = 1
		c = 8
		goto a
	}
	cP = 8
	fF = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[41])))
	Z = Fn4745(m, L, cQ)
	a = m.M
	if Z == 0 {
		ac = cP
		ad = L
		goto g
	}
	cR = 0
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[13])))
	fI = m.Env.PyDict_SetItem(m, fH, cQ, Z)
	a = m.M
	if fI < cR {
		B = Z
		C = cP
		D = cR
		E = L
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto n
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto n
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aa
	bi = 0
	cW = 13
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == bi {
		ak = cW
		al = bi
		am = aa
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cX {
		goto L
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cY
	if cY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ + 1
aF:
	e = Fn4747(m, j)
	a = m.M
	if e == 0 {
		c0 = 0
		o = j
		p = cW
		q = bi
		l = j
		r = c0
		s = c0
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c1 {
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c3 = 0
		aO = j
		aP = 13
		aQ = c3
		aR = e
		aS = c3
		goto B
	}
	t = 13
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[44])))
	fN = m.G17
	fO = m.Env.PyDict_SetItem(m, f, fM, fN)
	a = m.M
	if fO < 0 {
		goto N
	}
	i = Fn4748(m, e, f)
	a = m.M
	if i == 0 {
		goto N
	}
	bj = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	fP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[46])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[47])))
	g = Fn4749(m, i, e, c4, c4, f, fP, fQ)
	a = m.M
	if g != 0 {
		goto aG
	}
	o = j
	p = t
	q = 0
	l = f
	r = e
	s = i
	goto b
N:
	dV = 0
	o = j
	p = t
	q = dV
	l = f
	r = e
	s = dV
	goto b
aG:
	if e == j {
		goto aH
	}
	fR = m.G1
	fS = m.Env.PyDict_SetItemString(m, g, fR+96764, j)
	a = m.M
	if fS < 0 {
		o = j
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		aJ = t
		aK = g
		aL = f
		aM = e
		aN = i
		goto m
	}
	c7 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48])))
	fU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[49])))
	fV = m.Env.PyDict_SetItem(m, h, fT, fU)
	a = m.M
	if fV < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	c8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[50])))
	fX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[49])))
	fY = m.Env.PyDict_SetItem(m, h, fW, fX)
	a = m.M
	if fY < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	c9 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[51])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	f1 = m.Env.PyDict_SetItem(m, h, fZ, f0)
	a = m.M
	if f1 < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	da = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[53])))
	f3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[37])))
	f4 = m.Env.PyDict_SetItem(m, h, f2, f3)
	a = m.M
	if f4 < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	db = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[54])))
	f6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[55])))
	f7 = m.Env.PyDict_SetItem(m, h, f5, f6)
	a = m.M
	if f7 < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dc = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[56])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[57])))
	ga = m.Env.PyDict_SetItem(m, h, f8, f9)
	a = m.M
	if ga < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dd = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	gc = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[57])))
	gd = m.Env.PyDict_SetItem(m, h, gb, gc)
	a = m.M
	if gd < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G16
	gg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[59])))
	if ge != gf {
		goto aI
	}
	gh = m.Env.PyDict_SetItem(m, g, de, h)
	a = m.M
	df = gh
aJ:
	if df < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[45])))
	N = Fn4750(m, i, gk, e, g, f)
	a = m.M
	if N == 0 {
		aJ = t
		aK = g
		aL = f
		aM = e
		aN = i
		goto m
	}
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	di = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[13])))
	gn = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45])))
	gp = m.Env.PyDict_SetItem(m, gm, gn, N)
	a = m.M
	if gp < 0 {
		o = N
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto R
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto S
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto U
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ds
	if ds != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aK
	}
	b = 1
	c = 47
	goto a
aI:
	gi = m.Env.PyObject_SetItem(m, g, de, h)
	a = m.M
	df = gi
	goto aJ
aK:
	dt = 0
	aj = 47
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[48])))
	gs = m.G5
	gt = m.Env.PyDict_SetItem(m, k, gr, gs)
	a = m.M
	if !(dt <= gt) {
		F = aj
		G = dt
		H = k
		I = 0
		goto h
	}
	du = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[50])))
	gw = m.G5
	gx = m.Env.PyDict_SetItem(m, k, gv, gw)
	a = m.M
	if !(du <= gx) {
		F = aj
		G = du
		H = k
		I = 0
		goto h
	}
	dv = 0
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[53])))
	gA = m.G5
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if !(dv <= gB) {
		F = aj
		G = dv
		H = k
		I = 0
		goto h
	}
	bk = 0
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[54])))
	gE = m.G5
	gF = m.Env.PyDict_SetItem(m, k, gD, gE)
	a = m.M
	if !(bk <= gF) {
		F = aj
		G = bk
		H = k
		I = 0
		goto h
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		F = aj
		G = bk
		H = k
		I = 0
		goto h
	}
	dw = 0
	dx = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[60])))
	gH = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	gI = m.Env.PyDict_SetItem(m, u, gG, gH)
	a = m.M
	if gI < dw {
		O = dw
		goto f
	}
	dy = 0
	dz = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[48])))
	gK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[61])))
	gL = m.Env.PyDict_SetItem(m, u, gJ, gK)
	a = m.M
	if gL < dy {
		O = dy
		goto f
	}
	dA = 0
	dB = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[50])))
	gN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[61])))
	gO = m.Env.PyDict_SetItem(m, u, gM, gN)
	a = m.M
	if gO < dA {
		O = dA
		goto f
	}
	dC = 0
	dD = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[53])))
	gQ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[62])))
	gR = m.Env.PyDict_SetItem(m, u, gP, gQ)
	a = m.M
	if gR < dC {
		O = dC
		goto f
	}
	dE = 0
	dF = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[54])))
	gT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[63])))
	gU = m.Env.PyDict_SetItem(m, u, gS, gT)
	a = m.M
	if gU < dE {
		O = dE
		goto f
	}
	bl = 0
	dG = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[64])))
	gW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[65])))
	gX = m.Env.PyDict_SetItem(m, u, gV, gW)
	a = m.M
	if gX < bl {
		O = bl
		goto f
	}
	aI = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[66])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[46])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	z = Fn4751(m, gY, gZ, g0, g1)
	a = m.M
	if z == 0 {
		O = bl
		goto f
	}
	g2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = k
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = u
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dI {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dI + 1
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	dN = 0
	dO = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[13])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[66])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, z)
	a = m.M
	if dN <= g5 {
		goto aN
	}
	au = 47
	av = dN
	aw = z
	goto p
f:
	aJ = 47
	aK = O
	aL = u
	aM = k
	aN = 0
	goto m
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto d
	}
	dR = 0
	dS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[13])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[68])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, ab)
	a = m.M
	if !(dR <= g8) {
		au = 1
		av = dR
		aw = ab
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dU
	if dU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto c
ac:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg != 0 {
		goto c
	}
	hh = m.G1
	hi = m.G3
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	m.Env.PyErr_SetString(m, hj, hh+74721)
	a = m.M
	goto c
ae:
	eh = 0
	goto af
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, d0, b, aw, d1, Z, ax, a4, a5, ay, d2, d3, a6, az, aA, aB int32
	var a7, aC, a8, aD, d4, a9, ba, bb, bc, aE, bd, d5, aF, be, bf, d6 int32
	var bg, d7, bh, d8, bi, aG, bj, d9, bk, ea, bl, aH, bm, eb, bn, ec int32
	var bo, aI, bp, ed, bq, ee, br, aJ, bs, ef, E, eg, bt, bu, eh, bv int32
	var ei, ej, bw, aK, ek, el, N, aa, em, en, eo, r, u, l, v, s int32
	var bx, aL, ep, eq, er, F, by, es, et, n, bz, O, bA, bB, bC, eu int32
	var aM, ev, P, bD, bE, ew, ex, ey, bF, k, bG, ez, aN, eA, Q, bH int32
	var bI, eB, eC, eD, bJ, G, eE, eF, aO, aP, bK, bL, bM, bN, R, bO int32
	var H, bP, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, eG, eH, eI, eJ int32
	var bZ, b0, aQ, aR, b1, b2, b3, b4, S, T, b5, eK, eL, o, b6, b7 int32
	var b8, b9, ca, cb, eM, eN, cc, ab, cd, aS, ce, cf, cg, ch, ci, eO int32
	var eP, eQ, eR, cj, ck, aT, cl, cm, ac, ad, cn, co, cp, U, cq, eS int32
	var eT, p, cr, cs, ct, cu, cv, cw, eU, eV, cx, ae, cy, aU, cz, cA int32
	var cB, cC, cD, eW, eX, eY, eZ, cE, cF, cG, cH, cI, cJ, cK, aV, cL int32
	var cM, e0, e1, aW, d, cN, cO, V, e2, e3, e4, e5, e6, cP, aX, e7 int32
	var cQ, q, e8, e9, fa, fb, fc, aY, cR, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, cS, fm, fn, fo, cT, cU, cV, fp, fq, fr, cW, i, fs, cX int32
	var cY, ft, fu, cZ, j, c0, c1, fv, fw, fx, fy, fz, c2, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, c3, aZ, fJ, c4, w, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, c5, c6, fX, fY, c7, fZ, f0, x int32
	var f1, f2, a0, a1, c8, c9, da, db, W, a2, dc, dd, f3, f4, af, de int32
	var df, dg, dh, f5, f6, f7, f8, f9, ag, di, dj, dk, t, y, B, z int32
	var A, dl, dm, dn, do, dp, dq, ah, ai, e, f, g, h, dr, ds, dt int32
	var du, I, J, K, L, dv, dw, aj, ak, C, D, dx, dy, dz, dA, X int32
	var al, dB, dC, am, dD, dE, an, dF, dG, ao, dH, dI, ap, dJ, dK, aq int32
	var dL, dM, dN, ga, gb, gc, ar, dO, dP, as, dQ, dR, at, dS, dT, au int32
	var dU, dV, av, dW, dX, dY, Y int32
	var dZ, gd, ge int64
	_, _, _, _ = eo, fl, fT, gc
	a3 = 0
	d0 = m.G0
	b = d0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	aw = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d1
	gd = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	if l3 == a3 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto F
	}
	if l2 != 1 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	a5 = 4
	ay = b + 112 | a5
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+87)))
	if d3&a5 == 0 {
		goto ao
	}
	a6 = l1 + l2<<2
	az = 0
ap:
	aA = az << 2
	aB = *(*int32)(unsafe.Add(a, uint32(l3+16+aA)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 == 0 {
		goto aq
	}
	aC = ay
	a8 = a7
	aD = b + 80 | 4
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if d4 == aB {
		goto as
	}
	a9 = 4
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ba != 0 {
		aC = aC + a9
		a8 = ba
		aD = aD + a9
		goto ar
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bb = b + 80
	bc = Fn4792(m, aB, bb, bb, b+140)
	a = m.M
	if bc != 1 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(a6+aA)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
au:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ay+d5<<2))) = aE
av:
	bf = az + 1
	if bf != Z {
		az = bf
		goto ap
	}
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg != 0 {
		aG = bg
		goto ax
	}
	d7 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bh {
		goto ay
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bh + 1
ay:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	aG = bi
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		aH = bj
		goto az
	}
	d9 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bk {
		goto aA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bk + 1
aA:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	aH = bl
az:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		aI = bm
		goto aB
	}
	eb = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bn {
		goto aC
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bn + 1
aC:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	aI = bo
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp != 0 {
		r = bp
		u = aG
		l = aI
		v = aH
		goto H
	}
	ed = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bq {
		goto aD
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bq + 1
aD:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	r = br
	u = aG
	l = aI
	v = aH
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 1
aE:
	aL = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[73])))
	er = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[74])))
	F = Fn4744(m, eq, b+80, 1, er, 2)
	a = m.M
	if F != 0 {
		goto aF
	}
	by = m.G1
	Fn4752(m, by+74666, 56, by+3688)
	a = m.M
	X = 0
	al = s
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq == 0 {
		Y = X
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		Y = X
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		Y = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = X
g:
	m.G0 = b + 144
	return Y
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	dY = m.G1
	Fn4752(m, dY+74666, 47, dY+3688)
	a = m.M
	Y = 0
	goto g
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto c
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dN + 74700
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, dN+125276, b+64)
	a = m.M
	goto f
at:
	if bc != -1 {
		goto aH
	}
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 74700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 125320
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aa+124861, b+32)
	a = m.M
	goto c
F:
	if l2 != 1 {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	ef = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ef)))
	if E < 1073741824 {
		goto aJ
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
aK:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	eh = *(*int32)(unsafe.Add(a, uint32(bu)))
	aK = eh
aL:
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	if 1073741823 < aK {
		goto J
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = aK + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	r = N
	u = N
	l = N
	v = N
	goto H
ao:
	d6 = Fn4793(m, l3, b+80, ay, Z)
	a = m.M
	if d6 < 0 {
		goto f
	}
	goto aw
as:
	aF = *(*int32)(unsafe.Add(a, uint32(a6+aA)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
	goto av
aN:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	if E < 1073741822 {
		goto aO
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	goto J
aJ:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto aK
aO:
	ej = m.G5
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(ej))) = bw
	aK = bw
	goto aL
aF:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[72])))
	n = Fn4745(m, F, et)
	a = m.M
	if n != 0 {
		goto aP
	}
	bz = 0
	t = F
	y = s
	B = 56
	z = bz
	A = bz
b:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dn = m.G1
	Fn4752(m, dn+74666, B, dn+3688)
	a = m.M
	do = 0
	if n != 0 {
		I = do
		J = y
		K = z
		L = A
		goto h
	}
	aj = do
	ak = y
	C = z
	D = A
u:
	if D == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	X = aj
	al = ak
	goto aG
h:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		aj = I
		ak = J
		C = K
		D = L
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aj = I
		ak = J
		C = K
		D = L
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aj = I
	ak = J
	C = K
	D = L
	goto u
L:
	I = 0
	J = ds
	K = dt
	L = du
	goto h
a:
	dr = m.G1
	Fn4752(m, dr+74666, h, dr+3688)
	a = m.M
	ds = e
	dt = f
	du = g
	goto L
i:
	e = s
	f = ah
	g = 0
	h = ai
	goto a
x:
	ah = 0
	ai = 67
	goto i
M:
	dq = 0
	e = c
	f = dq
	g = dq
	h = dp
	goto a
aP:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	if O == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	ev = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aM, ev)
	a = m.M
	if P == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		k = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
	k = P
O:
	bG = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[13])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[45])))
	eA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aN, eA)
	a = m.M
	if Q == 0 {
		goto aR
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		G = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH + 1
	G = Q
P:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G12
	if eE == eF {
		goto aS
	}
	R = k
	bO = b + 84
	H = 0
	bP = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	bQ = 0
	c = Fn4754(m, R, bO, bP, bQ)
	a = m.M
	if H == bQ {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if c == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	eG = m.G18
	if u == eG {
		goto T
	}
	eH = m.G17
	if u == eH {
		goto T
	}
	eI = m.G5
	if u != eI {
		goto aU
	}
T:
	eJ = m.G18
	b3 = base.B2i32(u == eJ)
aV:
	if b3 == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aW:
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T == S {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	o = m.Env.PyObject_VectorcallMethod(m, eL, b+80, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	ca = 70
	if o == 0 {
		dp = ca
		goto M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	cc = 0
	ab = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483646), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	aS = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		cf = aS
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if ab == 0 {
		ac = cc
		ad = ca
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	eO = m.G18
	if v == eO {
		goto W
	}
	eP = m.G17
	if v == eP {
		goto W
	}
	eQ = m.G5
	if v != eQ {
		goto a0
	}
W:
	eR = m.G18
	cn = base.B2i32(v == eR)
a1:
	if cn == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
a2:
	cp = 0
	U = m.Env.PyList_New(m, cp)
	a = m.M
	if U == cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	cq = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, eT, b+80, int32(-2147483645), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	cv = 73
	if p == 0 {
		dp = cv
		goto M
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	cx = 0
	ae = m.Env.PyObject_VectorcallMethod(m, eV, b+80, int32(-2147483646), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto C
	}
	aU = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		cA = aU
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz
a5:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if ae != 0 {
		goto a6
	}
	e = c
	f = 0
	g = cx
	h = cv
	goto a
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto a7
	}
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bE, ex)
	a = m.M
	if ey == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bF = Fn4753(m, aM)
	a = m.M
	if bF == 0 {
		goto x
	}
	k = bF
	goto O
Z:
	aQ = 0
	aR = 67
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		ah = aQ
		ai = aR
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		ah = aQ
		ai = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ah = aQ
	ai = aR
	goto i
aR:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a8
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bI, eC)
	a = m.M
	if eD == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bJ = Fn4753(m, aN)
	a = m.M
	if bJ == 0 {
		goto Z
	}
	G = bJ
	goto P
aS:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
a9:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
ba:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	R = aO
	bO = b + 80
	H = aP
	bP = 3
	goto aT
aU:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bZ <= b0 {
		b3 = b0
		goto aV
	}
	e = c
	f = bZ
	g = 0
	h = 69
	goto a
j:
	e = c
	f = ac
	g = 0
	h = ad
	goto a
aX:
	aT = 70
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		ac = S
		ad = aT
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		ac = S
		ad = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = S
	ad = aT
	goto j
a0:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cj <= ck {
		cn = ck
		goto a1
	}
	e = c
	f = cj
	g = 0
	h = 72
	goto a
ab:
	aV = 0
	if cK == aV {
		i = aV
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bb:
	cM = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aW = 0
	d = m.Env.PyObject_VectorcallMethod(m, e1, b+80, int32(-2147483646), aW)
	a = m.M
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
	if d != 0 {
		goto bc
	}
	e = c
	f = 0
	g = aW
	h = 76
	goto a
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cI = m.G1
	Fn4752(m, cI+74666, 73, cI+3688)
	a = m.M
	cJ = 0
	ds = c
	dt = cJ
	du = cJ
	goto L
k:
	eW = m.G18
	if l == eW {
		goto ae
	}
	eX = m.G17
	if l == eX {
		goto ae
	}
	eY = m.G5
	if l != eY {
		goto bd
	}
ae:
	eZ = m.G18
	cK = base.B2i32(l == eZ)
	goto ab
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto k
bd:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cE <= cF {
		cK = cF
		goto ab
	}
	e = c
	f = cE
	g = 0
	h = 75
	goto a
d:
	fs = m.G5
	if r == fs {
		ag = aV
		goto D
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
be:
	cY = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cZ = 0
	j = m.Env.PyObject_VectorcallMethod(m, fu, b+80, int32(-2147483646), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if j != 0 {
		goto bf
	}
	e = c
	f = i
	g = cZ
	h = 82
	goto a
bc:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 1073741824 {
		goto bg
	}
	e2 = m.G5
	if d != e2 {
		goto E
	}
ag:
	cV = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[53])))
	fr = m.Env.PyObject_SetItem(m, c, fq, l)
	a = m.M
	cW = m.G5
	if cV <= fr {
		i = cW
		goto d
	}
	e = c
	f = cW
	g = cV
	h = 79
	goto a
E:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G16
	if e5 != e6 {
		goto bh
	}
	cP = m.Env.PyDict_Copy(m, d)
	a = m.M
	if cP != 0 {
		q = cP
		goto ah
	}
	e = c
	f = d
	g = aW
	h = 77
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
	if V == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e3 = m.G5
	if d == e3 {
		goto ag
	}
	goto E
ai:
	e4 = m.G5
	if d == e4 {
		goto ag
	}
	goto E
ah:
	e8 = m.G5
	if l != e8 {
		goto bi
	}
	e9 = m.G1
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+62604)
	a = m.M
	t = q
	y = c
	B = 77
	z = d
	A = 0
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	e7 = m.G16
	cQ = Fn4754(m, e7, b+84, -2147483647, aX)
	a = m.M
	if cQ != 0 {
		q = cQ
		goto ah
	}
	e = c
	f = d
	g = aX
	h = 77
	goto a
bi:
	fc = m.Env.PyDict_Update(m, q, l)
	a = m.M
	if -1 < fc {
		goto bj
	}
	aY = 0
	cR = 77
	fd = m.G4
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_ExceptionMatches(m, fe)
	a = m.M
	if ff == aY {
		t = q
		y = c
		B = cR
		z = d
		A = aY
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = m.G1
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, fi+55495, b+16)
	a = m.M
	t = q
	y = c
	B = cR
	z = d
	A = aY
	goto b
bj:
	cS = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[53])))
	fo = m.Env.PyObject_SetItem(m, c, fn, q)
	a = m.M
	if !(cS <= fo) {
		t = q
		y = c
		B = 77
		z = d
		A = cS
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		i = d
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
aj:
	e = c
	f = i
	g = j
	h = 87
	goto a
D:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj <= 1073741823 {
		goto bk
	}
	I = di
	J = c
	K = i
	L = ag
	goto h
bf:
	fv = m.G5
	if j != fv {
		goto bl
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[54])))
	fy = m.Env.PyObject_SetItem(m, c, fx, r)
	a = m.M
	fz = m.G5
	if !(0 <= fy) {
		e = c
		f = i
		g = fz
		h = 84
		goto a
	}
bl:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+87)))
	if fA&32 == 0 {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+87)))
	if fC&32 == 0 {
		goto l
	}
	fD = m.G5
	if j != fD {
		goto bm
	}
	fE = m.G1
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetString(m, fG, fE+62604)
	a = m.M
	fH = m.G5
	e = c
	f = i
	g = fH
	h = 87
	goto a
e:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+64))
	if f6 == 0 {
		ag = j
		goto D
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[54])))
	f9 = m.Env.PyObject_SetItem(m, c, f8, r)
	a = m.M
	if 0 <= f9 {
		ag = j
		goto D
	}
	e = c
	f = i
	g = j
	h = 97
	goto a
l:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if fY == 0 {
		goto e
	}
	c7 = 89
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[35])))
	x = Fn4746(m, f0)
	a = m.M
	if x != 0 {
		goto bn
	}
	e = c
	f = i
	g = j
	h = c7
	goto a
bm:
	fI = m.G16
	if c2 != fI {
		goto bo
	}
	c3 = m.Env.PyDict_Copy(m, j)
	a = m.M
	if c3 != 0 {
		w = c3
		goto ak
	}
	goto aj
ak:
	fK = m.Env.PyDict_Update(m, w, r)
	a = m.M
	if -1 < fK {
		goto bp
	}
	fL = m.G4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_ExceptionMatches(m, fM)
	a = m.M
	if fN == 0 {
		goto bq
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = m.G1
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+55495, b)
	a = m.M
bq:
	t = w
	y = c
	B = 87
	z = i
	A = j
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	fJ = m.G16
	c4 = Fn4754(m, fJ, b+84, -2147483647, aZ)
	a = m.M
	if c4 == aZ {
		goto aj
	}
	w = c4
	goto ak
bp:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[54])))
	fW = m.Env.PyObject_SetItem(m, c, fV, w)
	a = m.M
	if !(0 <= fW) {
		t = w
		y = c
		B = 87
		z = i
		A = j
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c5 {
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	if c6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
bn:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f2 = m.G12
	if f1 == f2 {
		goto br
	}
	W = x
	a2 = 0
	dc = b + 84
	dd = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f4
	af = Fn4754(m, W, dc, dd, 0)
	a = m.M
	Fn4739(m, a2)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	if af != 0 {
		goto bt
	}
	e = c
	f = i
	g = j
	h = c7
	goto a
br:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	W = a0
	a2 = a1
	dc = b + 80
	dd = 3
	goto bs
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
bk:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	I = dk
	J = c
	K = i
	L = ag
	goto h
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fE, b, be, fF, aE, ca, bf, cb, bg, cc, bh, cd, bi, ce, fG, fH int32
	var bj, cf, bk, cg, bl, ch, bm, ci, aF, fI, fJ, fK, fL, fM, cj, ck int32
	var bn, cl, bo, fN, cm, cn, bp, P, Q, fO, fP, fQ, fR, co, cp, fS int32
	var c, cq, R, cr, fT, fU, f, cs, ct, cu, cv, fV, fW, cw, cx, aG int32
	var cy, fX, cz, bq, cA, cB, V, fY, fZ, f0, f1, cC, cD, f2, f3, f4 int32
	var aH, cE, br, cF, cG, cH, bs, W, X, cI, cJ, k, cK, cL, f5, bt int32
	var y, Y, cM, f6, f7, w, cN, cO, cP, cQ, cR, q, r, cS, f8, bu int32
	var f9, Z, cT, cU, ga, gb, gc, cV, s, gd, cW, ge, cX, gf, gg, d int32
	var bv, cY, cZ, gh, c0, gi, c1, gj, gk, h, z, gl, c2, gm, c3, gn int32
	var gp, g, c4, bw, gq, gr, gs, gt, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, A, df, dg, dh, di, e, gu, dj, gv, dk, gw, gx, l, dl int32
	var gy, gz, gA, gB, dm, dn, do, dp, dq, bx, dr, by, ds, dt, bz, i int32
	var gC, du, gD, dv, gE, gF, j, dw, gG, bA, gH, aa, dx, dy, gI, gJ int32
	var gK, dz, n, gL, dA, gM, dB, gN, gO, S, dC, gP, gQ, bB, bC, dD int32
	var dE, dF, dG, ab, dH, dI, T, t, dJ, dK, dL, dM, dN, dO, aI, gR int32
	var dP, gS, dQ, gT, gU, u, gV, dR, gW, dS, gX, gY, x, gZ, dT, g0 int32
	var dU, g1, g2, B, g3, g4, bD, bE, dV, dW, dX, dY, dZ, U, d0, C int32
	var g5, D, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, o, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, aJ, aK, aL, aM, aN int32
	var aO, aP, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var g6, eS, eT, g7, g8, g9, p, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, eU, eV, ap, aq, ar, as, at, au, av, aw, ax, ay, az, E, eW int32
	var eX, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, eY, eZ, F, G int32
	var aA, H, aB, I, a1, J, K, L, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, b9, a2, a3, a4, ff, fg, N, O, fh int32
	var fi, fj, fk, fl, v, a5, fm, fn, a6, fo, fp, a7, fq, fr, a8, fs int32
	var ft, aC, a9, ha, hb, hc, ba, fu, fv, bb, fw, fx, bc, fy, fz, bd int32
	var fA, fB, fC, aD int32
	var fD, hd, he int64
	_, _, _, _, _ = fK, f1, f4, g9, hc
	fE = m.G0
	b = fE - 176
	m.G0 = b
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fD
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fF
	hd = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = he
	if l3 == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto d
	}
	if aE == 0 {
		goto D
	}
	ca = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 85133
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 27635
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aF+124861, b+48)
	a = m.M
e:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto j
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fw {
		goto j
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fx
	if fx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto k
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == 0 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fB
	if fB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
l:
	fC = m.G1
	Fn5700(m, fC+85082, 1319, fC+3818)
	a = m.M
	aD = 0
f:
	m.G0 = b + 176
	return aD
d:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fu {
		goto e
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fv
	if fv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9 + 85133
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9 + 27635
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, a9+124861, b+80)
	a = m.M
	goto d
aB:
	aC = Q + 2
	goto a
aC:
	aC = Q + 3
	goto a
g:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	f = m.Env.PyObject_VectorcallMethod(m, fU, b+128, int32(-2147483644), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if f != 0 {
		goto aE
	}
	cu = m.G1
	Fn5700(m, cu+85082, 1326, cu+3818)
	a = m.M
	v = 0
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto m
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fn
	if fn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fo {
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fp
	if fp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a8 == 0 {
		aD = v
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fs {
		aD = v
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ft
	if ft != 0 {
		aD = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aD = v
	goto f
I:
	cj = 0
	ck = (cj - l2) & 3
	if ck == cj {
		bp = l2
		goto aF
	}
	bn = b + 112 + l2<<2
	cl = ck
	bo = l2
aG:
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fN == 0 {
		aC = bo
		goto a
	}
	cm = bo + 1
	cn = cl + -1
	if cn != 0 {
		bn = bn + 4
		cl = cn
		bo = cm
		goto aG
	}
	bp = cm
aF:
	if uint32(l2+-1) < 3 {
		goto g
	}
	P = b + 112 + bp<<2
	Q = bp
aH:
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if fO == 0 {
		aC = Q
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fP != 0 {
		goto aI
	}
	aC = Q + 1
	goto a
ay:
	fL = m.G1
	fM = Fn5903(m, l3, ca, b+128, b+112, l2, aE, fL+85133)
	a = m.M
	if fM < 0 {
		goto d
	}
	goto I
D:
	if l2 != 4 {
		goto aA
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cf + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ci {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ci + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	goto g
E:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	fG = m.G1
	fH = Fn5903(m, l3, ca, b+128, b+112, l2, aE, fG+85133)
	a = m.M
	if fH < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
F:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cd + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	goto E
G:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	goto F
az:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	goto G
aI:
	fQ = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fQ == 0 {
		goto aB
	}
	fR = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fR == 0 {
		goto aC
	}
	co = 4
	cp = Q + co
	if cp != co {
		P = P + 16
		Q = cp
		goto aH
	}
	goto g
aE:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = m.G13
	if cv == fV {
		goto aR
	}
	fW = m.G14
	if cv != fW {
		goto aS
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cw != 2 {
		V = cw
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		cz = cx
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy + 1
	fX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = fX
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cA <= 1073741823 {
		cG = cA
		cH = aG
		bs = bq
		goto K
	}
	W = aG
	X = bq
L:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		q = W
		r = X
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ == 0 {
		cP = f
		cQ = W
		cR = X
		goto M
	}
	q = W
	r = X
h:
	cS = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[83])))
	bu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[84])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bu, f9)
	a = m.M
	if Z == 0 {
		goto aU
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT + 1
	s = Z
N:
	gd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[85])))
	ge = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cX == 0 {
		goto aV
	}
	gf = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, s, cW)
	a = m.M
	d = gf
aW:
	if d != 0 {
		goto aX
	}
	bv = 0
	c7 = s
	c8 = bv
	c9 = bv
	da = 1327
	db = bv
aY:
	dc = 0
	aJ = c7
	aK = dc
	aL = dc
	aM = c8
	aN = c9
	aO = da
	aP = db
p:
	bF = aJ
	bG = aK
	bH = aL
	bI = aM
	bJ = aN
	bK = aO
	bL = aP
	bM = 0
O:
	bN = 0
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
P:
	eF = bN
	eG = bO
	eH = bP
	eI = bQ
	eJ = bR
	eK = bS
	eL = bT
	eM = bU
	eN = bV
	eO = 0
aZ:
	ac = eF
	ad = eG
	ae = eH
	af = q
	ag = eI
	ah = eJ
	ai = r
	aj = eK
	ak = eL
	al = eM
	am = eN
	an = eO
	ao = 0
Q:
	eU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eU {
		ap = ac
		aq = ae
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = al
		ay = am
		az = an
		E = ao
		goto q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eV
	if eV != 0 {
		ap = ac
		aq = ae
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = al
		ay = am
		az = an
		E = ao
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ap = ac
	aq = ae
	ar = af
	as = ag
	at = ah
	au = ai
	av = aj
	aw = ak
	ax = al
	ay = am
	az = an
	E = ao
q:
	if E == 0 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eW {
		goto r
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eX
	if eX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if at == 0 {
		F = ap
		G = aq
		aA = ar
		H = as
		aB = au
		I = av
		a1 = aw
		J = ax
		K = ay
		L = az
		goto s
	}
	aQ = ap
	aR = aq
	aS = ar
	aT = as
	aU = at
	aV = au
	aW = av
	aX = aw
	aY = ax
	aZ = ay
	a0 = az
a0:
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		F = aQ
		G = aR
		aA = aS
		H = aT
		aB = aV
		I = aW
		a1 = aX
		J = aY
		K = aZ
		L = a0
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		F = aQ
		G = aR
		aA = aS
		H = aT
		aB = aV
		I = aW
		a1 = aX
		J = aY
		K = aZ
		L = a0
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	F = aQ
	G = aR
	aA = aS
	H = aT
	aB = aV
	I = aW
	a1 = aX
	J = aY
	K = aZ
	L = a0
s:
	if I == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e6 {
		goto w
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e7
	if e7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto x
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if L == 0 {
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fc {
		goto z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fd
	if fd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	fe = m.G1
	Fn5700(m, fe+85082, a1, fe+3818)
	a = m.M
	b9 = 0
	if aA == b9 {
		N = b9
		O = aB
		goto A
	}
	a2 = b9
	a3 = aA
	a4 = aB
a1:
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ff {
		N = a2
		O = a4
		goto A
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fg
	if fg != 0 {
		N = a2
		O = a4
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	N = a2
	O = a4
A:
	if O == 0 {
		v = N
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		v = N
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		v = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	v = N
	goto b
i:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	fl = m.G1
	Fn5700(m, fl+85082, 1326, fl+3818)
	a = m.M
	v = 0
	goto b
S:
	if bX == 0 {
		ap = bW
		aq = bY
		ar = bZ
		as = b0
		at = b1
		au = b2
		av = b3
		aw = b4
		ax = b5
		ay = b6
		az = b7
		E = b8
		goto q
	}
	ac = bW
	ad = bX
	ae = bY
	af = bZ
	ag = b0
	ah = b1
	ai = b2
	aj = b3
	ak = b4
	al = b5
	am = b6
	an = b7
	ao = b8
	goto Q
T:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	g6 = Fn5919(m)
	a = m.M
	if g6 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eP
	eS = m.G1
	if y != 0 {
		goto a3
	}
	eT = 27635
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eS + eT
	g7 = m.G9
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, eS+53039, b+32)
	a = m.M
a2:
	p = 0
	bW = p
	bX = y
	bY = p
	bZ = 0
	b0 = p
	b1 = p
	b2 = p
	b3 = p
	b4 = 1326
	b5 = p
	b6 = p
	b7 = p
	b8 = p
	goto S
M:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	q = cQ
	r = cR
	goto h
aS:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(f5)+112))
	y = m.T0[bt].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if y != 0 {
		goto a5
	}
	eP = 0
	goto T
K:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cG + 1
	W = cH
	X = bs
	goto L
a6:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cE + 1
a7:
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cF {
		W = aH
		X = br
		goto L
	}
	cG = cF
	cH = aH
	bs = br
	goto K
J:
	if V < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fY = m.G1
	fZ = m.G9
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, fY+124945, b)
	a = m.M
	goto i
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB == 2 {
		goto a6
	}
	V = cB
	goto J
a8:
	if V < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	cC = m.G1
	if V == 1 {
		goto a9
	}
	cD = 27635
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC + cD
	f2 = m.G9
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, cC+53039, b+16)
	a = m.M
	goto i
a9:
	cD = 125320
	goto ba
a5:
	Y = m.T0[bt].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Y == 0 {
		eP = 1
		goto T
	}
	cM = 0
	f6 = m.T0[bt].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f7 = Fn5922(m, f6, 2)
	a = m.M
	if !(cM <= f7) {
		w = 0
		ac = w
		ad = y
		ae = w
		af = w
		ag = w
		ah = k
		ai = w
		aj = cM
		ak = 1326
		al = w
		am = w
		an = w
		ao = Y
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		q = y
		r = Y
		goto h
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		q = y
		r = Y
		goto h
	}
	cP = k
	cQ = y
	cR = Y
	goto M
W:
	aJ = h
	aK = 0
	aL = bw
	aM = d
	aN = eC
	aO = eD
	aP = eE
	goto p
X:
	eC = eA
	eD = eB
	eE = 0
	goto W
Y:
	aJ = h
	aK = j
	aL = bw
	aM = d
	aN = e
	aO = 1334
	aP = i
	goto p
Z:
	a2 = ez
	a3 = q
	a4 = r
	goto a1
aa:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if de != 0 {
		goto bb
	}
	if 1073741823 < A {
		goto ab
	}
	df = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	dg = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < dh {
		e = dg
		goto c
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	e = di
c:
	gu = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[86])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dk == 0 {
		goto bc
	}
	gw = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	l = gw
bd:
	dl = 1332
	if l != 0 {
		goto be
	}
	eA = e
	eB = dl
	goto X
ac:
	dd = m.G1
	Fn5700(m, dd+85082, 1327, dd+3818)
	a = m.M
	ez = 0
	goto Z
aU:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bf
	}
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cU, gb)
	a = m.M
	if gc == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cV = Fn5703(m, bu)
	a = m.M
	if cV == 0 {
		goto ac
	}
	s = cV
	goto N
aV:
	gg = m.Env.PyObject_GetAttr(m, s, cW)
	a = m.M
	d = gg
	goto aW
aX:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	gh = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[87])))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if c1 == 0 {
		goto bg
	}
	gj = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	h = gj
bh:
	if h != 0 {
		goto bi
	}
	z = 0
	aQ = z
	aR = z
	aS = q
	aT = z
	aU = d
	aV = r
	aW = z
	aX = 1330
	aY = z
	aZ = z
	a0 = z
	goto a0
bg:
	gk = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	h = gk
	goto bh
bi:
	gl = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[88])))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c3 == 0 {
		goto bj
	}
	gn = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	g = gn
bk:
	c4 = 1331
	bw = 0
	if g != 0 {
		goto bl
	}
	eA = 0
	eB = c4
	goto X
bj:
	gp = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	g = gp
	goto bk
bl:
	gq = m.G18
	if g == gq {
		goto ae
	}
	gr = m.G17
	if g == gr {
		goto ae
	}
	gs = m.G5
	if g != gs {
		goto bm
	}
ae:
	gt = m.G18
	de = base.B2i32(g == gt)
	goto aa
bm:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if c5 <= c6 {
		de = c6
		goto aa
	}
	c7 = h
	c8 = d
	c9 = c5
	da = c4
	db = g
	goto aY
bb:
	if 1073741823 < A {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	if A == 1073741823 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		e = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto c
bc:
	gx = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	l = gx
	goto bd
be:
	gy = m.G18
	if l == gy {
		goto af
	}
	gz = m.G17
	if l == gz {
		goto af
	}
	gA = m.G5
	if l != gA {
		goto bn
	}
af:
	gB = m.G18
	do = base.B2i32(l == gB)
bo:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if do == 0 {
		goto bp
	}
	bx = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dr < 1073741824 {
		dt = dr
		bz = bx
		goto ah
	}
	i = bx
ai:
	gC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[89])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dv == 0 {
		goto bq
	}
	gE = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, du)
	a = m.M
	j = gE
br:
	if j != 0 {
		goto bs
	}
	eC = e
	eD = 1333
	eE = i
	goto W
bn:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dm <= dn {
		do = dn
		goto bo
	}
	aJ = h
	aK = l
	aL = 0
	aM = d
	aN = e
	aO = dl
	aP = dm
	goto p
ah:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
	i = bz
	goto ai
bp:
	by = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ds {
		i = by
		goto ai
	}
	dt = ds
	bz = by
	goto ah
bq:
	gF = m.Env.PyObject_GetAttr(m, c, du)
	a = m.M
	j = gF
	goto br
bs:
	dw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[83])))
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[90])))
	gH = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bA, gH)
	a = m.M
	if aa == 0 {
		goto bt
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dx {
		n = aa
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx + 1
	n = aa
aj:
	gL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[91])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dB == 0 {
		goto bu
	}
	gN = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	S = gN
bv:
	dC = 1334
	if S != 0 {
		goto bw
	}
	bN = n
	bO = h
	bP = j
	bQ = bw
	bR = d
	bS = e
	bT = dC
	bU = i
	bV = 0
	goto P
bt:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bx
	}
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, dy, gJ)
	a = m.M
	if gK == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dz = Fn5703(m, bA)
	a = m.M
	if dz == 0 {
		goto Y
	}
	n = dz
	goto aj
bu:
	gO = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	S = gO
	goto bv
bw:
	gP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gQ = m.G12
	if gP == gQ {
		goto by
	}
	ab = n
	dH = b + 132
	dI = -2147483647
	T = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	t = Fn5687(m, ab, dH, dI)
	a = m.M
	if T == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	aI = 0
	if t != 0 {
		goto bA
	}
	bF = h
	bG = j
	bH = 0
	bI = d
	bJ = e
	bK = dC
	bL = i
	bM = aI
	goto O
by:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dD + 1
bB:
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dE + 1
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	ab = bB
	dH = b + 128
	dI = 2
	T = bC
	goto bz
bA:
	gR = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[92])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dQ == 0 {
		goto bD
	}
	gT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	u = gT
bE:
	if u != 0 {
		goto bF
	}
	bF = h
	bG = j
	bH = t
	bI = d
	bJ = e
	bK = 1335
	bL = i
	bM = aI
	goto O
bD:
	gU = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	u = gU
	goto bE
bF:
	gV = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[93])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dS == 0 {
		goto bG
	}
	gX = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	x = gX
bH:
	if x != 0 {
		goto bI
	}
	bN = u
	bO = h
	bP = j
	bQ = t
	bR = d
	bS = e
	bT = 1336
	bU = i
	bV = aI
	goto P
bG:
	gY = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	x = gY
	goto bH
bI:
	gZ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[94])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dU == 0 {
		goto bJ
	}
	g1 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	B = g1
bK:
	if B != 0 {
		goto bL
	}
	eF = u
	eG = h
	eH = j
	eI = t
	eJ = d
	eK = e
	eL = 1337
	eM = i
	eN = aI
	eO = x
	goto aZ
bJ:
	g2 = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	B = g2
	goto bK
bL:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g4 = m.G12
	if g3 == g4 {
		goto bM
	}
	dZ = b + 128 | 4
	U = d
	d0 = -2147483646
	C = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	g5 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[95])))
	if D != 0 {
		goto bO
	}
	ep = u
	eq = h
	er = j
	es = t
	et = U
	eu = e
	ev = i
	ew = B
	ex = x
	ey = C
bP:
	bW = ep
	bX = eq
	bY = er
	bZ = q
	b0 = es
	b1 = et
	b2 = r
	b3 = eu
	b4 = 1327
	b5 = ev
	b6 = ew
	b7 = ex
	b8 = ey
	goto S
bM:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV + 1
bQ:
	dW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dW {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dW + 1
bR:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	dZ = b + 128
	U = bD
	d0 = 3
	C = bE
	goto bN
bO:
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d1 + 1
bS:
	d2 = m.Env.PyObject_Vectorcall(m, U, dZ, d0, D)
	a = m.M
	if C == 0 {
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto C
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d5 {
		goto ao
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	if d6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto ar
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto au
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	if d2 != 0 {
		ez = d2
		goto Z
	}
	o = 0
	ep = o
	eq = o
	er = o
	es = o
	et = o
	eu = o
	ev = o
	ew = o
	ex = o
	ey = o
	goto bP
a3:
	eT = 125320
	goto a4
}
func Fn8065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, ek, b, el, aO, aP, bi, em, en, G, ax, eo, ep, eq, ay, bj int32
	var i, bk, az, bl, er, bm, bn, aA, es, aB, et, eu, ev, bo, bp, ew int32
	var bq, br, bs, bt, bu, bv, e, c, aQ, aR, bw, ex, bx, ey, by, ez int32
	var eA, s, t, af, bz, bA, bB, bC, eB, eC, eD, eE, eF, eG, eH, f int32
	var bD, bE, bF, eI, eJ, bG, bH, bI, aC, eK, bJ, eL, aD, aS, aE, aF int32
	var bK, d, aG, ag, bL, H, j, eM, eN, bM, eO, aT, bN, aU, bO, bP int32
	var aV, aW, bQ, bR, eP, eQ, eR, bS, bT, bU, bV, eS, bW, eT, bX, eU int32
	var eV, u, bY, eW, bZ, eX, b0, eY, eZ, U, b1, b2, b3, b4, b5, e0 int32
	var b6, e1, aX, e2, ah, b7, b8, e3, e4, e5, b9, k, e6, ca, e7, cb int32
	var e8, e9, v, cc, fa, cd, fb, ce, fc, fd, V, cf, cg, fe, ff, aY int32
	var aZ, ch, ci, cj, ck, cl, W, ai, cm, w, cn, co, cp, cq, cr, cs int32
	var ct, aH, cu, fg, fh, cv, cw, cx, aI, cy, fi, cz, cA, aj, fj, fk int32
	var cB, cC, cD, cE, I, cF, fl, ak, fm, fn, fo, fp, fq, x, cG, cH int32
	var fr, fs, a0, ft, fu, fv, al, cI, cJ, cK, cL, cM, fw, fx, cN, X int32
	var cO, cP, cQ, fy, fz, cR, cS, cT, cU, aJ, cV, fA, cW, cX, am, fB int32
	var fC, cY, cZ, c0, c1, J, c2, fD, an, fE, fF, fG, fH, fI, y, c3 int32
	var c4, fJ, fK, a1, fL, fM, fN, ao, c5, c6, c7, c8, c9, fO, fP, da int32
	var q, db, dc, dd, fQ, fR, fS, fT, de, df, dg, dh, di, aK, a2, dj int32
	var fU, dk, dl, Y, fV, fW, dm, dn, do, dp, D, dq, dr, fX, ap, fY int32
	var fZ, f0, f1, f2, r, ds, dt, f3, f4, a3, f5, f6, f7, aq, du, dv int32
	var dw, dx, dy, a4, a5, f8, f9, dz, Z, dA, dB, ga, gb, a6, dC, dD int32
	var a7, dE, dF, gc, aL, gd, a8, ge, gf, gg, gh, a9, g, dG, dH, K int32
	var dI, dJ, dK, gi, ba, gj, ar, dL, dM, gk, gl, gm, dN, z, gn, gp int32
	var bb, bc, dO, dP, dQ, dR, as, aa, dS, dT, L, dU, dV, dW, dX, gq int32
	var bd, gr, be, dY, dZ, aM, N, O, bf, d0, d1, l, h, n, o, p int32
	var d2, d3, P, Q, R, S, d4, d5, ab, ac, ad, A, B, E, C, d6 int32
	var d7, d8, d9, ae, at, ea, bg, au, av, eb, ec, F, T, ed, ee, aN int32
	var ef, eg, aw int32
	var gs, eh, ei, ej int64
	_, _, _, _, _, _, _, _, _, _ = eq, es, ev, eF, fj, fx, fB, fP, fV, f9
	bh = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	el = m.G1
	gs = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gs
	if l3 == bh {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 5734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 125320
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aB+124861, b+16)
	a = m.M
c:
	bv = m.G1
	Fn7921(m, bv+5682, 139, bv+2740)
	a = m.M
	aw = 0
f:
	m.G0 = b + 80
	return aw
e:
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		aw = F
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		aw = F
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		aw = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aw = F
	goto f
ap:
	ex = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[97])))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if by == 0 {
		goto aq
	}
	ez = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, bx)
	a = m.M
	s = ez
ar:
	t = 148
	af = 0
	if s != 0 {
		goto as
	}
	bz = 0
	l = bz
	h = c
	n = af
	o = t
	p = bz
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if l == 0 {
		ab = n
		ac = o
		ad = p
		goto g
	}
	P = l
	Q = n
	R = o
	S = p
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d5
	if d5 != 0 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ab = Q
	ac = R
	ad = S
g:
	if ad != 0 {
		goto at
	}
	ae = ab
	at = ac
i:
	ea = m.G1
	Fn7921(m, ea+5682, at, ea+2740)
	a = m.M
	bg = 0
	if ae == bg {
		F = bg
		T = e
		goto e
	}
	au = ae
	av = bg
D:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		F = av
		T = e
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ec
	if ec != 0 {
		F = av
		T = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	F = av
	T = e
	goto e
m:
	bw = m.G1
	Fn7921(m, bw+5682, aQ, bw+2740)
	a = m.M
	F = 0
	T = aR
	goto e
E:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ap
	}
	aQ = 148
	aR = e
	goto m
F:
	ew = *(*int32)(unsafe.Add(a, uint32(az)+152))
	bq = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, az, 0)
	a = m.M
	if bq != 0 {
		e = bq
		goto E
	}
	br = 139
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		aQ = br
		aR = bs
		goto m
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	aQ = br
	aR = bu
	goto m
au:
	if G == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
n:
	bk = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[98])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[99])))
	if bl < 1 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if er != 12 {
		goto F
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[99]))) = bn
	aA = *(*int32)(unsafe.Add(a, uint32(bm+1023236+bn<<2)+3124))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	es = m.Env.PyObject_Init(m, aA, az)
	a = m.M
	e = aA
	goto E
z:
	if l2 != 1 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	i = ay
	goto n
A:
	em = m.G1
	en = Fn8050(m, l3, l1+l2<<2, b+72, b+68, l2, aO, em+5734)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if en < 0 {
		goto au
	}
	if l2 != 0 {
		i = G
		goto n
	}
	if G != 0 {
		i = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 5734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 125320
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ax+124861, b+48)
	a = m.M
	goto c
an:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto A
aq:
	eA = m.Env.PyObject_GetAttr(m, i, bx)
	a = m.M
	s = eA
	goto ar
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if B == 0 {
		ae = A
		at = C
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		ae = A
		at = C
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		ae = A
		at = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ae = A
	at = C
	goto i
as:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bB == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 0 {
		goto ay
	}
ax:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = m.G1
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, eC+65850, b)
	a = m.M
	l = s
	h = c
	n = af
	o = t
	p = 0
	goto b
ay:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[100])))
	f = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, s, eH)
	a = m.M
	if f == 0 {
		l = s
		h = c
		n = af
		o = t
		p = 0
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eI = m.G14
	if bF == eI {
		goto az
	}
	eJ = m.G13
	if bF != eJ {
		goto aA
	}
az:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto aB
	}
	d = f
	aG = 0
	ag = 0
o:
	bL = b + 76
	H = aG
	j = 0
aC:
	if ag != 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G14
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM != eN {
		goto aE
	}
	if bM <= H {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eO+H<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bN < 1073741824 {
		bP = bN
		aV = aT
		goto I
	}
	aW = aT
J:
	dH = H + 1
	K = aW
aF:
	if j == 0 {
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto p
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	dK = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[101])))
	ba = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[102])))
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gi, ba, gj)
	a = m.M
	if ar == 0 {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		z = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	z = ar
K:
	gn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gp = m.G12
	if gn == gp {
		goto aH
	}
	as = z
	aa = 0
	dS = -2147483647
	dT = bL
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	L = Fn7914(m, as, dT, dS)
	a = m.M
	if aa == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if L != 0 {
		goto aJ
	}
	N = K
	O = 0
k:
	bf = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = d
	h = c
	n = bf
	o = t
	p = O
	goto b
M:
	if 1073741823 < aS {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	bK = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aD
	aG = aE
	ag = aF
	goto o
aA:
	aC = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aC != 0 {
		goto aK
	}
	l = 0
	h = c
	n = af
	o = t
	p = f
	goto b
aB:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	bI = 0
	aD = f
	aS = bH
	aE = bI
	aF = bI
	goto M
aK:
	eK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if bJ == 0 {
		l = aC
		h = c
		n = af
		o = t
		p = f
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = aC
	aS = eL
	aE = -1
	aF = bJ
	goto M
aL:
	N = K
	O = L
	goto k
a:
	dG = m.G1
	Fn7921(m, dG+5682, g, dG+2740)
	a = m.M
	au = c
	av = 0
	goto D
aM:
	eW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[103])))
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if b0 == 0 {
		goto aN
	}
	eY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, u, bZ)
	a = m.M
	U = eY
aO:
	if U != 0 {
		goto aP
	}
	b1 = 0
	l = b1
	h = u
	n = c
	o = 149
	p = b1
	goto b
aQ:
	bY = 0
	if j != 0 {
		N = j
		O = bY
		goto k
	}
	l = d
	h = c
	n = 0
	o = t
	p = bY
	goto b
j:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if j == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	eS = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[97])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bX == 0 {
		goto aR
	}
	eU = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, i, bW)
	a = m.M
	u = eU
aS:
	if u != 0 {
		goto aM
	}
	g = 149
	goto a
aD:
	bQ = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bQ != 0 {
		dH = H
		K = bQ
		goto aF
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto j
	}
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn7948(m, bR, eQ)
	a = m.M
	if eR == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
	aW = aV
	goto J
aE:
	if bM <= H {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		aW = aU
		goto J
	}
	bP = bO
	aV = aU
	goto I
aR:
	eV = m.Env.PyObject_GetAttr(m, i, bW)
	a = m.M
	u = eV
	goto aS
aN:
	eZ = m.Env.PyObject_GetAttr(m, u, bZ)
	a = m.M
	U = eZ
	goto aO
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	e0 = m.G5
	if U == e0 {
		goto l
	}
	b6 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[101])))
	aX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[102])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e1, aX, e2)
	a = m.M
	if ah == 0 {
		goto aT
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b7 {
		k = ah
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7 + 1
	k = ah
Q:
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[97])))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cb == 0 {
		goto aU
	}
	e8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, i, ca)
	a = m.M
	v = e8
aV:
	cc = 150
	if v != 0 {
		goto aW
	}
	A = c
	B = 0
	E = k
	C = cc
	goto d
l:
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[104])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[105])))
	if cy < 1 {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fi != 16 {
		goto R
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[105]))) = cA
	aj = *(*int32)(unsafe.Add(a, uint32(cz+1023236+cA<<2)+3160))
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = eh
	*(*int64)(unsafe.Add(a, uint32(aj))) = eh
	fj = m.Env.PyObject_Init(m, aj, aI)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	I = aj
aX:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
aY:
	fl = m.G2
	ak = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[106])))
	fn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
	fo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[108])))
	fp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110])))
	x = Fn8067(m, fm, fl+4287, fn, I, fo, fp, fq)
	a = m.M
	if x == 0 {
		al = I
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto S
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(fs)
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if fr == a0 {
		goto aZ
	}
	ft = m.G1
	fu = m.G9
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+54900)
	a = m.M
	cO = a0
a0:
	P = x
	Q = c
	R = 152
	S = cO
	goto h
aT:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto T
	}
	e3 = m.G22
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b8, e4)
	a = m.M
	if e5 != 0 {
		goto a1
	}
	g = 150
	goto a
T:
	b9 = Fn7926(m, aX)
	a = m.M
	if b9 != 0 {
		k = b9
		goto Q
	}
	g = 150
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	e9 = m.Env.PyObject_GetAttr(m, i, ca)
	a = m.M
	v = e9
	goto aV
aW:
	fa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[103])))
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ce == 0 {
		goto a2
	}
	fc = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, v, cd)
	a = m.M
	V = fc
a3:
	if V == 0 {
		A = c
		B = v
		E = k
		C = cc
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ff = m.G12
	if fe == ff {
		goto a4
	}
	cl = -2147483647
	W = 0
	ai = k
	cm = bL
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	w = Fn7914(m, ai, cm, cl)
	a = m.M
	if W == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	if w != 0 {
		goto a6
	}
	g = 150
	goto a
a2:
	fd = m.Env.PyObject_GetAttr(m, v, cd)
	a = m.M
	V = fd
	goto a3
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ch {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ch + 1
a7:
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ci + 1
a8:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	cl = 2
	W = aZ
	ai = aY
	cm = b + 72
	goto a5
a6:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct <= aH {
		goto Y
	}
	if aH <= ct>>1 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cu + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+aH<<2))) = w
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
Y:
	fh = m.Env.PyList_Append(m, c, w)
	a = m.M
	if fh != -1 {
		goto ba
	}
	P = w
	Q = c
	R = 150
	S = 0
	goto h
Z:
	gd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[111])))
	ge = m.G5
	if a8 == ge {
		goto bb
	}
	gf = m.G5
	if aL != gf {
		goto bc
	}
bb:
	gg = m.Env.PyNumber_Add(m, a8, aL)
	a = m.M
	a9 = gg
bd:
	if a9 != 0 {
		au = c
		av = a9
		goto D
	}
	g = 155
	goto a
u:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = gc
	goto Z
be:
	f8 = m.G5
	f9 = Fn7942(m, r, f8, b+72)
	a = m.M
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(dz)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		goto bf
	}
	A = c
	B = dz
	E = r
	C = 154
	goto d
v:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	g = a4
	goto a
bg:
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[112])))
	cR = m.Env.PyUnicode_Join(m, fz, X)
	a = m.M
	if cR != 0 {
		goto bh
	}
	A = c
	B = 0
	E = X
	C = 152
	goto d
aZ:
	fw = m.G5
	fx = Fn7942(m, x, fw, b+72)
	a = m.M
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(cN)
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		goto bg
	}
	cO = cN
	goto a0
s:
	cI = 152
	cJ = m.G1
	Fn7921(m, cJ+32789, cI, cJ+2740)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		g = cI
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	cM = 152
	if cL != 0 {
		g = cM
		goto a
	}
	a4 = cM
	a5 = al
	goto v
R:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	cB = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if cB != 0 {
		I = cB
		goto aX
	}
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		al = cC
		goto s
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	al = cE
	goto s
bh:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cR
	cU = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[113])))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114])))
	if cV < 1 {
		goto ac
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if fA != 16 {
		goto ac
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[114]))) = cX
	am = *(*int32)(unsafe.Add(a, uint32(cW+1023236+cX<<2)+3196))
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(am))) = ei
	fB = m.Env.PyObject_Init(m, am, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	J = am
bi:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bj:
	fD = m.G2
	an = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[106])))
	fF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
	fG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[108])))
	fH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	y = Fn8067(m, fE, fD+4288, fF, J, fG, fH, fI)
	a = m.M
	if y == 0 {
		ao = J
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fK)
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if fJ == a1 {
		goto bk
	}
	fL = m.G1
	fM = m.G9
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+54900)
	a = m.M
	db = a1
bl:
	P = y
	Q = c
	R = 153
	S = db
	goto h
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	fQ = m.G18
	if q == fQ {
		goto af
	}
	fR = m.G17
	if q == fR {
		goto af
	}
	fS = m.G5
	if q != fS {
		goto bn
	}
af:
	fT = m.G18
	df = base.B2i32(q == fT)
bo:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	if df == 0 {
		goto u
	}
	di = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[116])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[117])))
	if dj < 1 {
		goto ah
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if fU != 20 {
		goto ah
	}
	dk = m.G1
	dl = dj + -1
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[117]))) = dl
	Y = *(*int32)(unsafe.Add(a, uint32(dk+1023236+dl<<2)+3232))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(Y))) = ej
	fV = m.Env.PyObject_Init(m, Y, aK)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	D = Y
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr + 1
br:
	fX = m.G2
	ap = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[106])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[108])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110])))
	r = Fn8067(m, fY, fX+4289, fZ, D, f0, f1, f2)
	a = m.M
	if r == 0 {
		aq = D
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(f4)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if f3 == a3 {
		goto be
	}
	f5 = m.G1
	f6 = m.G9
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+54900)
	a = m.M
	A = c
	B = a3
	E = r
	C = 154
	goto d
bk:
	fO = m.G5
	fP = Fn7942(m, y, fO, b+72)
	a = m.M
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(da)
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		goto bm
	}
	db = da
	goto bl
w:
	c5 = 153
	c6 = m.G1
	Fn7921(m, c6+32789, c5, c6+2740)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		g = c5
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	c9 = 153
	if c8 == 0 {
		a4 = c9
		a5 = ao
		goto v
	}
	g = c9
	goto a
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cY = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cY != 0 {
		J = cY
		goto bi
	}
	cZ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < c0 {
		ao = cZ
		goto w
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 + 1
	ao = c1
	goto w
bn:
	de = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= de {
		df = de
		goto bo
	}
	ab = c
	ac = 153
	ad = q
	goto g
x:
	du = 154
	dv = m.G1
	Fn7921(m, dv+32789, du, dv+2740)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		g = du
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	dy = 154
	if dx != 0 {
		g = dy
		goto a
	}
	a4 = dy
	a5 = aq
	goto v
ah:
	fW = *(*int32)(unsafe.Add(a, uint32(aK)+152))
	dm = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aK, 0)
	a = m.M
	if dm != 0 {
		D = dm
		goto bp
	}
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		aq = dn
		goto x
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	aq = dp
	goto x
bf:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto aj
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[112])))
	a6 = m.Env.PyUnicode_Join(m, gb, Z)
	a = m.M
	if a6 == 0 {
		P = Z
		Q = c
		R = 154
		S = 0
		goto h
	}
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
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dE {
		aL = a6
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto u
bc:
	gh = m.Env.PyUnicode_Concat(m, a8, aL)
	a = m.M
	a9 = gh
	goto bd
aG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	gk = m.G22
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dM, gl)
	a = m.M
	if gm != 0 {
		goto bs
	}
	N = K
	O = 0
	goto k
al:
	dN = Fn7926(m, ba)
	a = m.M
	if dN != 0 {
		z = dN
		goto K
	}
	N = K
	O = 0
	goto k
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + 1
bt:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	as = bb
	aa = bc
	dS = 2
	dT = b + 72
	goto aI
aJ:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gq <= bd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd + 1
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gr+bd<<2))) = L
	aM = 0
y:
	if aM == 0 {
		H = dH
		j = K
		goto aC
	}
	goto aL
bv:
	be = m.Env.PyList_Append(m, c, L)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		aM = be
		goto y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		aM = be
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aM = be
	goto y
at:
	A = ab
	B = 0
	E = ad
	C = ac
	goto d
}
func Fn8677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, eN, b, bE, ax, bF, aR, bG, aS, bH, aT, bI, eO, eP, aU, bJ int32
	var aV, bK, aW, bL, ay, eQ, eR, eS, eT, eU, bM, bN, aX, aY, eV, aZ int32
	var a0, H, I, eW, eX, eY, eZ, bO, h, bP, e0, i, e1, e2, a1, a2 int32
	var bQ, bR, bS, bT, Z, J, bU, bV, K, bW, bX, bY, bZ, b0, e3, a3 int32
	var e4, aa, b1, b2, e5, e6, e7, b3, f, e8, b4, e9, b5, fa, fb, r int32
	var az, fc, fd, a4, a5, b6, b7, b8, b9, L, s, ca, cb, a6, fe, ff int32
	var t, cc, c, cd, ce, cf, cg, ch, ci, cj, ck, a7, cl, cm, cn, co int32
	var fg, fh, fi, fj, cp, cq, cr, cs, ct, fk, aA, fl, g, cu, cv, fm int32
	var fn, fo, cw, d, cx, fp, a8, fq, ab, cy, cz, fr, fs, ft, cA, j int32
	var fu, cB, fv, cC, fw, fx, u, cD, cE, fy, cF, fz, cG, fA, fB, N int32
	var cH, fC, fD, a9, ba, cI, cJ, cK, cL, O, ac, cM, cN, v, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, fE, bb, fF, ad, cX, cY, fG, fH, fI int32
	var cZ, c0, c1, fJ, fK, fL, c2, e, c3, fM, bc, fN, ae, c4, c5, fO int32
	var fP, fQ, c6, k, fR, c7, fS, c8, fT, fU, w, c9, da, fV, db, fW int32
	var dc, fX, fY, P, dd, fZ, f0, bd, be, de, df, dg, dh, af, Q, di int32
	var dj, x, dk, dl, dm, dn, do, dp, dq, dr, ds, f1, bf, f2, ag, dt int32
	var du, f3, f4, f5, dv, l, f6, dw, f7, dx, f8, f9, n, dy, dz, ga int32
	var gb, bg, bh, dA, dB, dC, dD, y, R, dE, dF, gc, z, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, bi, bj, bk, bl, bm, bn, ah, bo int32
	var bp, bq, br, bs, dR, dS, dT, dU, dV, dW, dX, dY, o, gd, dZ, ge int32
	var d0, gf, gg, p, d1, d2, gh, gi, bt, bu, d3, d4, d5, d6, d7, A int32
	var S, d8, gj, B, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, bv int32
	var bw, bx, by, bz, bA, aB, aC, aD, aE, aF, aG, ek, el, ai, aj, ak int32
	var al, am, C, D, E, F, G, em, en, an, ao, ap, aq, ar, as, at int32
	var au, eo, ep, aH, aI, aJ, eq, bB, bC, T, U, V, er, es, et, W int32
	var X, Y, eu, ev, ew, ex, ey, ez, q, aK, eA, eB, aL, eC, eD, aM int32
	var eE, eF, av, aN, gk, gl, gm, aO, eG, eH, aP, eI, eJ, aQ, eK, eL int32
	var eM, aw int32
	var gn, gp int64
	_, _ = eS, gm
	bD = 0
	eN = m.G0
	b = eN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bE = m.G1
	gn = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gp
	if l3 == bD {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto A
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 27635
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, ay+124861, b)
	a = m.M
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto i
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eJ
	if eJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto j
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	eM = m.G1
	Fn8573(m, eM+108231, 75, eM+1635)
	a = m.M
	aw = 0
e:
	m.G0 = b + 96
	return aw
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 27635
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aN+124861, b+32)
	a = m.M
	goto c
ay:
	av = I + 2
	goto b
az:
	av = I + 3
	goto b
aA:
	av = l2 + aY
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
aB:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = m.G12
	if e1 == e2 {
		goto aC
	}
	Z = h
	J = 0
	bU = b + 84
	bV = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = Fn8566(m, Z, bU, bV)
	a = m.M
	if J == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto D
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if K == 0 {
		goto aE
	}
	b0 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[121])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[122])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a3, e4)
	a = m.M
	if aa == 0 {
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		f = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1 + 1
	f = aa
E:
	e8 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[123])))
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b5 == 0 {
		goto aG
	}
	fa = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, i, b4)
	a = m.M
	r = fa
aH:
	if r != 0 {
		goto aI
	}
	az = 0
	ah = f
	bo = az
	bp = az
	bq = az
	br = 77
	bs = az
F:
	dR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	dT = bo
	dU = bp
	dV = bq
	dW = br
	dX = bs
aJ:
	bv = dT
	bw = 0
	bx = dU
	by = dV
	bz = dW
	bA = dX
aK:
	if bx == 0 {
		ai = bv
		aj = bw
		ak = by
		al = bz
		am = bA
		goto l
	}
	aB = bv
	aC = bw
	aD = bx
	aE = by
	aF = bz
	aG = bA
aL:
	ek = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ek {
		ai = aB
		aj = aC
		ak = aE
		al = aF
		am = aG
		goto l
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = el
	if el != 0 {
		ai = aB
		aj = aC
		ak = aE
		al = aF
		am = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ai = aB
	aj = aC
	ak = aE
	al = aF
	am = aG
l:
	if ai == 0 {
		an = aj
		ao = ak
		ap = al
		aq = am
		goto m
	}
	C = ai
	D = aj
	E = ak
	F = al
	G = am
g:
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		an = D
		ao = E
		ap = F
		aq = G
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		an = D
		ao = E
		ap = F
		aq = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = D
	ao = E
	ap = F
	aq = G
m:
	if an == 0 {
		aH = ao
		aI = ap
		aJ = aq
		goto n
	}
	ar = an
	as = ao
	at = ap
	au = aq
H:
	eo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eo {
		aH = as
		aI = at
		aJ = au
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ep
	if ep != 0 {
		aH = as
		aI = at
		aJ = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aH = as
	aI = at
	aJ = au
n:
	eq = m.G1
	Fn8573(m, eq+108231, aI, eq+1635)
	a = m.M
	es = aH
	et = aJ
aM:
	W = es
	X = 0
	Y = et
I:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if W == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if Y == 0 {
		q = X
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		q = X
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez
	if ez != 0 {
		q = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	q = X
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aK == 0 {
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aL == 0 {
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM == 0 {
		aw = q
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		aw = q
		goto e
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		aw = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aw = q
	goto e
K:
	bM = 3
	bN = l2 & bM
	if bN == bM {
		a0 = l2
		goto aN
	}
	aX = b + 64 + l2<<2
	aY = 0
aO:
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eV == 0 {
		goto aA
	}
	aZ = aY + 1
	if bN^aZ != 3 {
		aX = aX + 4
		aY = aZ
		goto aO
	}
	a0 = l2 + aZ
aN:
	if uint32(l2) < 3 {
		goto f
	}
	H = b + 64 + a0<<2
	I = a0
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(H)))
	if eW == 0 {
		av = I
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if eX != 0 {
		goto aQ
	}
	av = I + 1
	goto b
av:
	eT = m.G1
	eU = Fn8678(m, l3, bF, b+80, b+64, l2, ax, eT+109833)
	a = m.M
	if eU < 0 {
		goto c
	}
	goto K
A:
	if l2 != 3 {
		goto ax
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto f
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	eO = m.G1
	eP = Fn8678(m, l3, bF, b+80, b+64, l2, ax, eO+109833)
	a = m.M
	if eP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto K
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	goto B
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	goto C
aQ:
	eY = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eY == 0 {
		goto ay
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if eZ == 0 {
		goto az
	}
	bO = I + 4
	if bO != 3 {
		H = H + 16
		I = bO
		goto aP
	}
	goto f
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bQ + 1
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bR {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bR + 1
aY:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	Z = a1
	J = a2
	bU = b + 80
	bV = 2
	goto aD
a:
	er = m.G1
	Fn8573(m, er+108231, T, er+1635)
	a = m.M
	es = U
	et = V
	goto aM
r:
	T = bB
	U = bC
	V = 0
	goto a
M:
	bB = 77
	bC = 0
	goto r
s:
	bB = 79
	bC = c
	goto r
N:
	ar = d
	as = c
	at = 79
	au = 0
	goto H
t:
	gd = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[124])))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if d0 == 0 {
		goto aZ
	}
	gf = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, o, dZ)
	a = m.M
	p = gf
a0:
	if p != 0 {
		goto a1
	}
	C = o
	D = 0
	E = c
	F = 80
	G = v
	goto g
u:
	bB = 82
	bC = c
	goto r
O:
	dY = 0
	C = e
	D = dY
	E = c
	F = 82
	G = dY
	goto g
P:
	if bj == 0 {
		dT = bi
		dU = bk
		dV = bl
		dW = bm
		dX = bn
		goto aJ
	}
	ah = bj
	bo = bi
	bp = bk
	bq = bl
	br = bm
	bs = bn
	goto F
Q:
	ct = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[121])))
	aA = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[125])))
	fl = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, fk, aA, fl)
	a = m.M
	if cs == 0 {
		goto a2
	}
	if g == 0 {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		d = g
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
	d = g
R:
	cx = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[121])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[126])))
	fq = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a8, fq)
	a = m.M
	if ab == 0 {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		j = ab
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy + 1
	j = ab
S:
	fu = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[127])))
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cC == 0 {
		goto a5
	}
	fw = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, j, cB)
	a = m.M
	u = fw
a6:
	if u != 0 {
		goto a7
	}
	C = j
	D = d
	E = c
	F = 79
	G = 0
	goto g
aE:
	cr = m.G1
	Fn8573(m, cr+108231, 76, cr+1635)
	a = m.M
	q = 0
	goto h
aF:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a8
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b2, e6)
	a = m.M
	if e7 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b3 = Fn8576(m, a3)
	a = m.M
	if b3 == 0 {
		goto M
	}
	f = b3
	goto E
aG:
	fb = m.Env.PyObject_GetAttr(m, i, b4)
	a = m.M
	r = fb
	goto aH
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G12
	if fc == fd {
		goto a9
	}
	L = f
	s = 0
	ca = b + 80 | 4
	cb = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	a6 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ff
	t = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[130])))
	if t == 0 {
		cl = r
		cm = L
		cn = s
		goto bb
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
bc:
	c = m.Env.PyObject_Vectorcall(m, L, ca, cb, t)
	a = m.M
	if s == 0 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if c != 0 {
		goto bd
	}
	a7 = 0
	cl = a7
	cm = a7
	cn = a7
bb:
	co = 0
	bi = cl
	bj = cm
	bk = cn
	bl = co
	bm = 77
	bn = co
	goto P
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b6 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b6 + 1
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b7 + 1
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	L = a4
	s = a5
	ca = b + 80
	cb = 2
	goto ba
bd:
	fg = m.G18
	if c == fg {
		goto X
	}
	fh = m.G17
	if c == fh {
		goto X
	}
	fi = m.G5
	if c != fi {
		goto bg
	}
X:
	fj = m.G18
	cs = base.B2i32(c == fj)
	goto Q
bg:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cp <= cq {
		cs = cq
		goto Q
	}
	T = 78
	U = c
	V = cp
	goto a
a2:
	if g == 0 {
		goto bh
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		e = g
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c0 + 1
	e = g
Y:
	c3 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[121])))
	bc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[126])))
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bc, fN)
	a = m.M
	if ae == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		k = ae
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4 + 1
	k = ae
Z:
	fR = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[131])))
	fS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if c8 == 0 {
		goto bj
	}
	fT = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, k, c7)
	a = m.M
	w = fT
bk:
	if w != 0 {
		goto bl
	}
	C = e
	D = k
	E = c
	F = 82
	G = 0
	goto g
a3:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bm
	}
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cv, fn)
	a = m.M
	if fo == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cw = Fn8576(m, aA)
	a = m.M
	if cw == 0 {
		goto s
	}
	d = cw
	goto R
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bn
	}
	fr = m.G22
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cz, fs)
	a = m.M
	if ft == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cA = Fn8576(m, a8)
	a = m.M
	if cA == 0 {
		goto N
	}
	j = cA
	goto S
a5:
	fx = m.Env.PyObject_GetAttr(m, j, cB)
	a = m.M
	u = fx
	goto a6
a7:
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	fy = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[123])))
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cG == 0 {
		goto bo
	}
	fA = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, i, cF)
	a = m.M
	N = fA
bp:
	if N != 0 {
		goto bq
	}
	cH = 0
	aB = cH
	aC = d
	aD = u
	aE = c
	aF = 79
	aG = cH
	goto aL
bo:
	fB = m.Env.PyObject_GetAttr(m, i, cF)
	a = m.M
	N = fB
	goto bp
bq:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = m.G12
	if fC == fD {
		goto br
	}
	O = 0
	ac = d
	cM = b + 84
	cN = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	v = Fn8566(m, ac, cM, cN)
	a = m.M
	if O == 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		goto ac
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto ad
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if v == 0 {
		goto s
	}
	cW = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[121])))
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[126])))
	fF = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fE, bb, fF)
	a = m.M
	if ad == 0 {
		goto bt
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		o = ad
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
	o = ad
	goto t
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cI + 1
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cJ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cJ + 1
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	O = ba
	ac = a9
	cM = b + 80
	cN = 3
	goto bs
bt:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	fG = m.G22
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cY, fH)
	a = m.M
	if fI != 0 {
		goto bw
	}
	T = 80
	U = c
	V = v
	goto a
af:
	cZ = Fn8576(m, bb)
	a = m.M
	if cZ != 0 {
		o = cZ
		goto t
	}
	T = 80
	U = c
	V = v
	goto a
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bh:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bx
	}
	fJ = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c1, fK)
	a = m.M
	if fL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c2 = Fn8576(m, aA)
	a = m.M
	if c2 == 0 {
		goto u
	}
	e = c2
	goto Y
bi:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto by
	}
	fO = m.G22
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c5, fP)
	a = m.M
	if fQ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c6 = Fn8576(m, bc)
	a = m.M
	if c6 == 0 {
		goto O
	}
	k = c6
	goto Z
bj:
	fU = m.Env.PyObject_GetAttr(m, k, c7)
	a = m.M
	w = fU
	goto bk
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	fV = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[123])))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dc == 0 {
		goto bz
	}
	fX = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, i, db)
	a = m.M
	P = fX
bA:
	if P != 0 {
		goto bB
	}
	dd = 0
	ah = w
	bo = e
	bp = dd
	bq = c
	br = 82
	bs = dd
	goto F
bz:
	fY = m.Env.PyObject_GetAttr(m, i, db)
	a = m.M
	P = fY
	goto bA
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f0 = m.G12
	if fZ == f0 {
		goto bC
	}
	af = e
	Q = 0
	di = b + 84
	dj = -2147483646
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	x = Fn8566(m, af, di, dj)
	a = m.M
	if Q == 0 {
		goto x
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		goto x
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl
	if dl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ai:
	dq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	if x == 0 {
		goto u
	}
	ds = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[121])))
	bf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[126])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bf, f2)
	a = m.M
	if ag == 0 {
		goto bE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		l = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dt + 1
	l = ag
ak:
	f6 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[132])))
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if dx == 0 {
		goto bF
	}
	f8 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, l, dw)
	a = m.M
	n = f8
bG:
	if n != 0 {
		goto bH
	}
	ar = l
	as = c
	at = 83
	au = x
	goto H
bC:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < de {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = de + 1
bI:
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < df {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = df + 1
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	af = bd
	Q = be
	di = b + 80
	dj = 3
	goto bD
bE:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto am
	}
	f3 = m.G22
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, du, f4)
	a = m.M
	if f5 != 0 {
		goto bK
	}
	T = 83
	U = c
	V = x
	goto a
am:
	dv = Fn8576(m, bf)
	a = m.M
	if dv != 0 {
		l = dv
		goto ak
	}
	T = 83
	U = c
	V = x
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bF:
	f9 = m.Env.PyObject_GetAttr(m, l, dw)
	a = m.M
	n = f9
	goto bG
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gb = m.G12
	if ga == gb {
		goto bL
	}
	y = 0
	R = n
	dE = b + 84
	dF = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	gc = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[133])))
	if z == 0 {
		dP = y
		dQ = R
		goto bN
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dG + 1
bO:
	dH = m.Env.PyObject_Vectorcall(m, R, dE, dF, z)
	a = m.M
	if y == 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto ap
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	if dH != 0 {
		W = c
		X = dH
		Y = x
		goto I
	}
	dO = 0
	dP = dO
	dQ = dO
bN:
	bi = dP
	bj = dQ
	bk = 0
	bl = c
	bm = 83
	bn = x
	goto P
bL:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dA + 1
bP:
	dB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dB {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dB + 1
bQ:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		goto aq
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dD
	if dD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	y = bh
	R = bg
	dE = b + 80
	dF = 2
	goto bM
aZ:
	gg = m.Env.PyObject_GetAttr(m, o, dZ)
	a = m.M
	p = gg
	goto a0
a1:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gi = m.G12
	if gh == gi {
		goto bR
	}
	d7 = b + 84
	A = 0
	S = p
	d8 = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	gj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[133])))
	if B == 0 {
		ei = A
		ej = S
		goto bT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d9 + 1
bU:
	ea = m.Env.PyObject_Vectorcall(m, S, d7, d8, B)
	a = m.M
	if A == 0 {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eb {
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ec
	if ec != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	if ea != 0 {
		W = c
		X = ea
		Y = v
		goto I
	}
	eh = 0
	ei = eh
	ej = eh
bT:
	bv = 0
	bw = ei
	bx = ej
	by = c
	bz = 80
	bA = v
	goto aK
bR:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d3 + 1
bV:
	d4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < d4 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = d4 + 1
bW:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto au
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	d7 = b + 80
	A = bu
	S = bt
	d8 = 2
	goto bS
}
func Fn9827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, fC, b, fD, a7, a8, ca, fE, fF, t, am, fG, fH, fI, an, cb int32
	var a9, N, ao, cc, fJ, fK, fL, ap, fM, fN, fO, cd, ce, fP, cf, fQ int32
	var cg, fR, fS, g, fT, fU, fV, fW, fX, ch, fY, fZ, f0, aq, ci, cj int32
	var ck, f1, ar, cl, as, cm, cn, co, e, f2, f3, f4, cp, f5, ba, f6 int32
	var V, cq, cr, f7, f8, f9, cs, l, ga, ct, gb, cu, gc, gd, h, cv int32
	var cw, ge, cx, gf, gg, gh, u, gi, gj, bb, bc, cy, cz, cA, cB, W int32
	var cC, cD, O, gk, c, cE, cF, cG, cH, cI, gl, bd, gm, X, cJ, cK int32
	var gn, gp, gq, cL, cM, cN, cO, n, gr, cP, gs, cQ, gt, gu, d, cR int32
	var cS, cT, cU, cV, cW, cX, gv, be, gw, Y, cY, cZ, gx, gy, gz, c0 int32
	var o, gA, c1, gB, c2, gC, gD, f, c3, c4, c5, c6, c7, gE, bf, gF int32
	var Z, c8, c9, gG, gH, gI, da, p, gJ, db, gK, dc, gL, gM, i, aa int32
	var dd, de, gN, df, gO, gP, gQ, bg, gR, gS, bh, bi, dg, dh, di, dj int32
	var dk, dl, P, ab, gT, bj, dm, dn, do, dp, bk, dq, q, dr, ds, gU int32
	var dt, at, du, gV, gW, gX, gY, dv, gZ, dw, g0, g1, v, dx, g2, g3 int32
	var bl, bm, dy, dz, dA, dB, dC, w, Q, dD, g4, x, dE, j, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, au, dP, dQ, dR, dS, dT, g5, bn int32
	var g6, ac, dU, dV, g7, g8, g9, dW, r, ha, dX, hb, dY, hc, hd, k int32
	var dZ, d0, d1, d2, he, bo, hf, ad, d3, d4, hg, hh, hi, d5, y, hj int32
	var hk, bp, bq, d6, d7, d8, d9, ea, R, eb, z, hl, ec, hm, A, ed int32
	var S, ee, ef, eg, eh, ei, ej, ek, el, br, em, en, eo, ep, hn, ho int32
	var bs, bt, eq, er, es, et, B, eu, T, ev, hp, C, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, av, eI, eJ, eK, eL, bu, bv, bw int32
	var bx, by, bz, bA, D, aw, bB, eM, eN, eO, bC, eP, eQ, eR, eS, eT int32
	var eU, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bD, aM int32
	var aN, aO, U, aP, aQ, aR, aS, aT, aU, e9, fa, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ae, bN, bO, af, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var fb, fc, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, fd, fe, E, ag, F, ah, G, a5, H, I int32
	var J, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, b7 int32
	var b8, ft, ai, aj, ak, fu, fv, K, L, fw, fx, fy, fz, s, a6, fA int32
	var fB, al int32
	var hq int64
	_, _, _, _, _, _ = fI, fL, fO, gh, gQ, gX
	b9 = 0
	fC = m.G0
	b = fC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	fD = m.G1
	hq = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hq
	if l3 == b9 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto a
	}
	if a7 == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap + 76109
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap + 125320
	fM = m.G15
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, ap+124861, b+64)
	a = m.M
a:
	fy = m.G1
	Fn9657(m, fy+76052, 1780, fy+2429)
	a = m.M
	al = 0
d:
	m.G0 = b + 144
	return al
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		al = s
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fA {
		al = s
		goto d
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fB
	if fB != 0 {
		al = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	al = s
	goto d
B:
	s = 0
	goto b
C:
	fz = m.G1
	Fn9657(m, fz+76052, 1781, fz+2429)
	a = m.M
	goto B
av:
	fP = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[135])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cg == 0 {
		goto aw
	}
	fR = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, ao, cf)
	a = m.M
	g = fR
ax:
	if g == 0 {
		goto C
	}
	fT = m.G5
	if g != fT {
		goto ay
	}
	fU = m.G1
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+62604)
	a = m.M
	fX = m.G5
	ch = 0
	cR = fX
	cS = ch
	cT = ch
	cU = 1781
az:
	eW = 0
	eX = cR
	eY = cS
	eZ = cT
	e0 = cU
aA:
	e1 = 0
	e2 = e1
	e3 = e1
	e4 = eW
	e5 = eX
	e6 = eY
	e7 = eZ
	e8 = e0
aB:
	bD = 0
	aM = e2
	aN = e3
	aO = e4
	U = e5
	aP = e6
	aQ = e7
	aR = bD
	aS = e8
	aT = bD
	aU = bD
g:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto D
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	bE = aM
	bF = aN
	bG = aO
	bH = aP
	bI = aR
	bJ = aQ
	bK = aS
	bL = aT
	bM = aU
aC:
	ae = 0
	if bG == ae {
		bX = bE
		bY = bF
		bZ = bH
		b0 = bI
		b1 = bJ
		b2 = ae
		b3 = bK
		b4 = bL
		b5 = bM
		b6 = ae
		goto aD
	}
	bN = bE
	bO = bF
	af = bG
	bP = ae
	bQ = bH
	bR = bI
	bS = bJ
	bT = ae
	bU = bK
	bV = bL
	bW = bM
E:
	fb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fc
	if fc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	bX = bN
	bY = bO
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
	b5 = bW
	b6 = bP
aD:
	if bX == 0 {
		E = bY
		ag = bZ
		F = b0
		ah = b1
		G = b2
		a5 = b3
		H = b4
		I = b5
		J = b6
		goto h
	}
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = b1
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	a4 = b6
aE:
	fd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fd {
		E = aW
		ag = aX
		F = aY
		ah = aZ
		G = a0
		a5 = a1
		H = a2
		I = a3
		J = a4
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fe
	if fe != 0 {
		E = aW
		ag = aX
		F = aY
		ah = aZ
		G = a0
		a5 = a1
		H = a2
		I = a3
		J = a4
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	E = aW
	ag = aX
	F = aY
	ah = aZ
	G = a0
	a5 = a1
	H = a2
	I = a3
	J = a4
h:
	if G == 0 {
		goto i
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ff {
		goto i
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fg
	if fg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto j
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if H == 0 {
		goto k
	}
	fj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fj {
		goto k
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fk
	if fk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if I == 0 {
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	fr = m.G1
	Fn9657(m, fr+76052, a5, fr+2429)
	a = m.M
	fs = 0
	if ag != 0 {
		ai = fs
		aj = ag
		ak = ah
		goto o
	}
	K = fs
	L = ah
p:
	if L == 0 {
		s = K
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fw {
		s = K
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fx
	if fx != 0 {
		s = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = K
	goto b
aF:
	if t == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ao != 0 {
		goto av
	}
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 20971
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, cc+62705, b)
	a = m.M
	goto C
z:
	if l2 != 1 {
		goto au
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cb + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	a9 = an
	goto q
A:
	fE = m.G1
	fF = Fn9762(m, l3, l1+l2<<2, b+128, b+124, l2, a7, fE+76109)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fF < 0 {
		goto aF
	}
	if l2 != 0 {
		a9 = t
		goto q
	}
	if t != 0 {
		a9 = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 76109
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 125320
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, am+124861, b+96)
	a = m.M
	goto a
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	goto A
aw:
	fS = m.Env.PyObject_GetAttr(m, ao, cf)
	a = m.M
	g = fS
	goto ax
o:
	fu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fu {
		K = ai
		L = ak
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fv
	if fv != 0 {
		K = ai
		L = ak
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	K = ai
	L = ak
	goto p
r:
	ft = m.G1
	Fn9657(m, ft+76052, b7, ft+2429)
	a = m.M
	ai = 0
	aj = e
	ak = b8
	goto o
s:
	b7 = 1782
	b8 = 0
	goto r
e:
	eV = 0
	bN = aE
	bO = aF
	af = aG
	bP = eV
	bQ = e
	bR = aH
	bS = aI
	bT = aJ
	bU = aK
	bV = aL
	bW = eV
	goto E
f:
	aE = ax
	aF = ay
	aG = az
	aH = 0
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	goto e
G:
	ax = eP
	ay = eQ
	az = eR
	aA = eS
	aB = eT
	aC = eU
	aD = 0
	goto f
H:
	bC = 0
	eP = bC
	eQ = bC
	eR = eM
	eS = eN
	eT = bC
	eU = eO
	goto G
I:
	eM = d
	eN = c
	eO = 1787
	goto H
J:
	bB = 0
	ax = bB
	ay = bB
	az = d
	aA = c
	aB = bB
	aC = 1789
	aD = f
	goto f
K:
	eW = d
	eX = j
	eY = e
	eZ = c
	e0 = 1795
	goto aA
L:
	aw = 0
	aM = aw
	aN = aw
	aO = d
	U = j
	aP = e
	aQ = c
	aR = k
	aS = 1796
	aT = aw
	aU = aw
	goto g
M:
	D = 0
	if bw == D {
		bE = bu
		bF = D
		bG = bv
		bH = bx
		bI = D
		bJ = by
		bK = bz
		bL = bA
		bM = D
		goto aC
	}
	aM = bu
	aN = D
	aO = bv
	U = bw
	aP = bx
	aQ = by
	aR = D
	aS = bz
	aT = bA
	aU = D
	goto g
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	cX = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[137])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[138])))
	gw = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gv, be, gw)
	a = m.M
	if Y == 0 {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		o = Y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
	o = Y
O:
	gA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[139])))
	gB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if c2 == 0 {
		goto aK
	}
	gC = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, o, c1)
	a = m.M
	f = gC
aL:
	c3 = 1787
	if f != 0 {
		goto aM
	}
	c4 = 0
	eP = c4
	eQ = o
	eR = d
	eS = c
	eT = c4
	eU = c3
	goto G
ay:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fZ = m.G16
	if fY != fZ {
		goto aN
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if f0 != 1 {
		goto aO
	}
	e = g
c:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[136])))
	f4 = m.Env.PyDict_SetItem(m, e, f3, a9)
	a = m.M
	if f4 < 0 {
		goto aP
	}
	cp = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[137])))
	ba = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[138])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f5, ba, f6)
	a = m.M
	if V == 0 {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		l = V
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	l = V
P:
	ga = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[140])))
	gb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cu == 0 {
		goto aR
	}
	gc = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	h = gc
aS:
	if h != 0 {
		goto aT
	}
	eM = l
	eN = 0
	eO = 1782
	goto H
Q:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = co
	goto c
aU:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		e = ar
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		e = ar
		goto c
	}
	co = ar
	goto Q
R:
	as = 0
	bu = as
	bv = as
	bw = g
	bx = as
	by = as
	bz = 1781
	bA = cl
	goto M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	f1 = m.G16
	ar = Fn9643(m, f1, b+132, -2147483647)
	a = m.M
	if ar != 0 {
		goto aU
	}
	cl = ck
	goto R
aO:
	aq = m.Env.PyDict_Copy(m, g)
	a = m.M
	if aq == 0 {
		cl = 0
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		e = aq
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj == 0 {
		co = aq
		goto Q
	}
	e = aq
	goto c
t:
	gr = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[141])))
	gs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cQ == 0 {
		goto aV
	}
	gt = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, n, cP)
	a = m.M
	d = gt
aW:
	if d != 0 {
		goto aI
	}
	cR = n
	cS = e
	cT = c
	cU = 1786
	goto az
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cO = m.G1
	Fn9657(m, cO+76052, 1781, cO+2429)
	a = m.M
	goto B
aQ:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aX
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cr, f8)
	a = m.M
	if f9 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cs = Fn9660(m, ba)
	a = m.M
	if cs == 0 {
		goto s
	}
	l = cs
	goto P
aR:
	gd = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	h = gd
	goto aS
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto T
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	ge = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ge == 0 {
		cx = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx + 67547
		gf = m.G11
		gg = *(*int32)(unsafe.Add(a, uint32(gf)))
		gh = m.Env.PyErr_Format(m, gg, cx+62705, b+16)
		a = m.M
		u = 0
		aV = h
		aW = u
		aX = e
		aY = u
		aZ = u
		a0 = u
		a1 = 1783
		a2 = u
		a3 = u
		a4 = u
		goto aE
	}
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = m.G12
	if gi == gj {
		goto aY
	}
	W = h
	cC = b + 132
	cD = -2147483646
	O = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	gk = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gk
	c = Fn9643(m, W, cC, cD)
	a = m.M
	if O == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if c == 0 {
		goto s
	}
	cI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[137])))
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[138])))
	gm = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bd, gm)
	a = m.M
	if X == 0 {
		goto a0
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		n = X
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	n = X
	goto t
aY:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cy + 1
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cz + 1
a2:
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	W = bb
	cC = b + 128
	cD = 3
	O = bc
	goto aZ
a0:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto W
	}
	gn = m.G22
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cK, gp)
	a = m.M
	if gq != 0 {
		goto a3
	}
	b7 = 1786
	b8 = c
	goto r
W:
	cL = Fn9660(m, bd)
	a = m.M
	if cL != 0 {
		n = cL
		goto t
	}
	b7 = 1786
	b8 = c
	goto r
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aV:
	gu = m.Env.PyObject_GetAttr(m, n, cP)
	a = m.M
	d = gu
	goto aW
aJ:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto a4
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cZ, gy)
	a = m.M
	if gz == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	c0 = Fn9660(m, be)
	a = m.M
	if c0 == 0 {
		goto I
	}
	o = c0
	goto O
aK:
	gD = m.Env.PyObject_GetAttr(m, o, c1)
	a = m.M
	f = gD
	goto aL
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	c7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[137])))
	bf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[138])))
	gF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bf, gF)
	a = m.M
	if Z == 0 {
		goto a5
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		p = Z
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8 + 1
	p = Z
Y:
	gJ = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[142])))
	gK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dc == 0 {
		goto a6
	}
	gL = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, p, db)
	a = m.M
	i = gL
a7:
	if i != 0 {
		goto a8
	}
	aa = 0
	bN = aa
	bO = aa
	af = d
	bP = p
	bQ = e
	bR = aa
	bS = c
	bT = aa
	bU = 1789
	bV = f
	bW = aa
	goto E
a5:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto a9
	}
	gG = m.G22
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, c9, gH)
	a = m.M
	if gI == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	da = Fn9660(m, bf)
	a = m.M
	if da == 0 {
		goto J
	}
	p = da
	goto Y
a6:
	gM = m.Env.PyObject_GetAttr(m, p, db)
	a = m.M
	i = gM
	goto a7
a8:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	gN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if gN == 0 {
		df = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = df + 67547
		gO = m.G11
		gP = *(*int32)(unsafe.Add(a, uint32(gO)))
		gQ = m.Env.PyErr_Format(m, gP, df+62705, b+32)
		a = m.M
		bg = 0
		aE = bg
		aF = bg
		aG = d
		aH = i
		aI = c
		aJ = bg
		aK = 1789
		aL = f
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G12
	if gR == gS {
		goto ba
	}
	dk = -2147483647
	dl = b + 132
	P = 0
	ab = i
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	gT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gT
	bj = Fn9643(m, ab, dl, dk)
	a = m.M
	if P == 0 {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto v
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto aa
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	bk = 0
	if bj != 0 {
		goto bc
	}
	dq = 0
	ax = bk
	ay = dq
	az = d
	aA = c
	aB = dq
	aC = 1789
	aD = f
	goto f
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dg + 1
bd:
	dh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dh {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dh + 1
be:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	dk = 2
	dl = b + 128
	P = bi
	ab = bh
	goto bb
bc:
	q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if q == 0 {
		ax = bk
		ay = bj
		az = d
		aA = c
		aB = 0
		aC = 1788
		aD = f
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bj
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		dt = dr
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
	gU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dt = gU
bf:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = c
	at = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if at != 0 {
		goto bg
	}
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du + 20971
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, du+62705, b+48)
	a = m.M
bh:
	dx = 0
	aE = bk
	aF = dx
	aG = d
	aH = q
	aI = c
	aJ = dx
	aK = 1792
	aL = f
	goto e
bi:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g3 = m.G12
	if g2 == g3 {
		goto bj
	}
	dC = b + 132
	w = 0
	Q = f
	dD = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	g4 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[143])))
	if x == 0 {
		dP = v
		dQ = q
		dR = w
		dS = Q
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dE + 1
bm:
	j = m.Env.PyObject_Vectorcall(m, Q, dC, dD, x)
	a = m.M
	if w == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto ac
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto ad
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if j != 0 {
		goto bn
	}
	au = 0
	dP = au
	dQ = au
	dR = au
	dS = au
bl:
	aE = 0
	aF = dP
	aG = d
	aH = dQ
	aI = c
	aJ = dR
	aK = c3
	aL = dS
	goto e
bg:
	gY = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[144])))
	gZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dw == 0 {
		goto bo
	}
	g0 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, at, dv)
	a = m.M
	v = g0
bp:
	if v != 0 {
		goto bi
	}
	goto bh
bo:
	g1 = m.Env.PyObject_GetAttr(m, at, dv)
	a = m.M
	v = g1
	goto bp
bj:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dy {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dy + 1
bq:
	dz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dz + 1
br:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto ag
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	if dB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	dC = b + 128
	w = bm
	Q = bl
	dD = 2
	goto bk
bn:
	dT = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[138])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bn, g6)
	a = m.M
	if ac == 0 {
		goto bs
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		r = ac
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	r = ac
ah:
	ha = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[145])))
	hb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dY == 0 {
		goto bt
	}
	hc = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, r, dX)
	a = m.M
	k = hc
bu:
	dZ = 1795
	if k != 0 {
		goto bv
	}
	e2 = 0
	e3 = r
	e4 = d
	e5 = j
	e6 = e
	e7 = c
	e8 = dZ
	goto aB
bs:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bw
	}
	g7 = m.G22
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dV, g8)
	a = m.M
	if g9 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dW = Fn9660(m, bn)
	a = m.M
	if dW == 0 {
		goto K
	}
	r = dW
	goto ah
bt:
	hd = m.Env.PyObject_GetAttr(m, r, dX)
	a = m.M
	k = hd
	goto bu
bv:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	d2 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[137])))
	bo = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[146])))
	hf = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, he, bo, hf)
	a = m.M
	if ad == 0 {
		goto bx
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d3 {
		y = ad
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3 + 1
	y = ad
aj:
	hj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hk = m.G12
	if hj == hk {
		goto by
	}
	ea = b + 128 | 4
	R = k
	eb = -2147483647
	z = 0
bz:
	hl = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	ec = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hm
	A = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[148])))
	if A == 0 {
		em = y
		en = R
		eo = z
		goto bA
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ed + 1
bB:
	S = m.Env.PyObject_Vectorcall(m, R, ea, eb, A)
	a = m.M
	if z == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ei {
		goto al
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ej
	if ej != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		goto am
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	if S != 0 {
		goto bC
	}
	br = 0
	em = br
	en = br
	eo = br
bA:
	ep = 0
	aM = ep
	aN = em
	aO = d
	U = j
	aP = e
	aQ = c
	aR = en
	aS = dZ
	aT = ep
	aU = eo
	goto g
bx:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bD
	}
	hg = m.G22
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d4, hh)
	a = m.M
	if hi == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	d5 = Fn9660(m, bo)
	a = m.M
	if d5 == 0 {
		goto L
	}
	y = d5
	goto aj
by:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d6 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = d6 + 1
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d7 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d7 + 1
bF:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	ea = b + 128
	R = bp
	eb = 2
	z = bq
	goto bz
bC:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ho = m.G12
	if hn == ho {
		goto bG
	}
	B = 0
	eu = b + 128 | 4
	T = d
	ev = -2147483648
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	hp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[149])))
	if C == 0 {
		eI = B
		eJ = T
		eK = j
		eL = S
		goto bI
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ew + 1
bJ:
	ex = m.Env.PyObject_Vectorcall(m, T, eu, ev, C)
	a = m.M
	if B == 0 {
		goto y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	if ex != 0 {
		ai = ex
		aj = e
		ak = c
		goto o
	}
	av = 0
	eI = av
	eJ = av
	eK = av
	eL = av
bI:
	bu = eI
	bv = eJ
	bw = eK
	bx = e
	by = c
	bz = 1786
	bA = eL
	goto M
bG:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eq {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eq + 1
bK:
	er = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < er {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = er + 1
bL:
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto as
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	B = bt
	eu = b + 128
	T = bs
	ev = 1
	goto bH
}
func Fn9930(m *base.Module, l0 int32) int32 {
	a := m.M
	var do, d, dp, aY, dq, dr, ds, aZ, a0, ac, aq, a1, a2, a3, a4, a5 int32
	var a6, ar, dt, du, dv, dw, as, a7, at, a8, dx, a9, au, dy, ba, dz int32
	var bb, bc, bd, be, bf, bg, bh, av, i, P, bi, bj, aw, dA, dB, C int32
	var ad, y, dC, dD, bk, bl, dE, bm, bn, ax, Q, dF, dG, ay, ae, az int32
	var aA, af, ag, aB, ah, aC, aD, dH, bo, bp, ai, dI, aj, bq, br, dJ int32
	var bs, bt, dK, R, bu, dL, bv, dM, bw, dN, bx, dO, by, bz, bA, aE int32
	var aF, aG, dP, dQ, dR, bB, dS, bC, dT, bD, dU, dV, bE, S, bF, bG int32
	var bH, bI, dW, dX, bJ, dY, dZ, aH, d0, bK, d1, d2, d3, aI, d4, d5 int32
	var d6, d7, aJ, d8, d9, bL, ea, eb, s, aK, ec, ed, ee, ef, ak, eg int32
	var eh, D, bM, ei, ej, ek, bN, bO, E, el, em, en, eo, ep, F, T int32
	var eq, er, es, et, aL, bP, G, eu, ev, ew, bQ, bR, bS, bT, bU, bV int32
	var ex, o, ey, z, bW, ez, bX, H, eA, eB, eC, bY, bZ, b0, b1, aM int32
	var eD, eE, eF, p, b2, b3, al, b4, I, eG, eH, eI, b5, b6, J, eJ int32
	var eK, eL, b7, b8, b9, ca, cb, eM, q, cc, cd, am, ce, K, eN, eO int32
	var eP, cf, cg, L, eQ, eR, eS, ch, ci, cj, ck, eT, eU, r, eV, eW int32
	var eX, eY, cl, cm, cn, co, cp, cq, eZ, e0, A, cr, e1, cs, N, e2 int32
	var e3, e4, ct, cu, cv, cw, e5, e6, t, e7, cx, e8, cy, e9, fa, B int32
	var cz, cA, fb, fc, cB, fd, cC, cD, cE, h, aN, cF, fe, ff, fg, cG int32
	var fh, fi, fj, U, fk, fl, fm, fn, u, fo, V, cH, cI, fp, fq, fr int32
	var cJ, cK, cL, aO, cM, fs, ft, fu, aP, cN, fv, fw, fx, W, fy, fz int32
	var fA, fB, v, fC, X, cO, fD, fE, fF, cP, cQ, cR, l, an, cS, fG int32
	var fH, fI, cT, fJ, fK, fL, cU, fM, fN, fO, Y, fP, fQ, fR, fS, w int32
	var fT, Z, cV, cW, fU, fV, fW, cX, cY, n, cZ, ao, c0, fX, fY, fZ int32
	var c1, c2, f0, f1, f2, aQ, c3, f3, f4, f5, aa, f6, f7, f8, f9, x int32
	var ga, ab, c4, gb, gc, gd, c5, c6, O, c7, ge, gf, gg, c8, c9, f int32
	var g, e, da, db, j, k, aR, dc, dd, de, aS, aT, df, dg, gh, gi int32
	var gj, aU, aV, dh, di, b, c, gk, dj, gl, gm, aW, dk, ap, gn, dl int32
	var dm, gp, gq, gr, gs, gt, gu, dn, aX int32
	var gv, gw, gx int64
	_, _, _, _, _ = dx, fo, fC, fT, ga
	do = m.G0
	d = do - 256
	m.G0 = d
	dp = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[150])))
	if aY == 0 {
		goto O
	}
	if aY != l0 {
		goto P
	}
	aX = 0
m:
	m.G0 = d + 256
	return aX
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
Q:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[150]))) = l0
	ac = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[151]))) = ac
	aq = 0
	if ac != 0 {
		goto R
	}
	b = aq
	c = 1
a:
	gk = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[150])))
	if dj == 0 {
		goto S
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[151])))
	if b^1|base.B2i32(gm == 0) != 0 {
		ap = dj
		goto T
	}
	aW = m.G1
	Fn9941(m, aW+24849, c, aW+2356)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[150])))
	if dk == 0 {
		goto e
	}
	ap = dk
T:
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[150]))) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[150])))
	if gu != 0 {
		goto U
	}
	dn = -1
V:
	aX = dn
	goto m
P:
	dq = m.G1
	dr = m.G6
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+120821)
	a = m.M
	aX = -1
	goto m
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
W:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[152]))) = a3
	if a3 == 0 {
		b = aq
		c = 1
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[153]))) = a5
	if a5 == 0 {
		b = aq
		c = 1
		goto a
	}
	a6 = 0
	ar = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[150])))
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[152])))
	dv = m.Env.PyObject_SetAttrString(m, dt, ar+95811, du)
	a = m.M
	if !(a6 <= dv) {
		b = a6
		c = 1
		goto a
	}
	dw = m.G7
	as = *(*int32)(unsafe.Add(a, uint32(dw)))
	if as&-65536 == 51314688 {
		goto X
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(as) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(as)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at + 24854
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at + 54375
	a8 = d + 48
	dx = m.Env.PyOS_snprintf(m, a8, int32(200), at+72655, d+a7)
	a = m.M
	a9 = 1
	au = 0
	dy = m.Env.PyErr_WarnEx(m, au, a8, a9)
	a = m.M
	if dy < au {
		b = au
		c = a9
		goto a
	}
X:
	ba = 0
	dz = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[154]))) = bb
	if bb == 0 {
		b = ba
		c = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+125320, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155]))) = be
	if be == 0 {
		b = bc
		c = 1
		goto a
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, bg+125320, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156]))) = bh
	if bh == 0 {
		b = bf
		c = 1
		goto a
	}
	av = 0
	i = m.Env.PyBytes_FromStringAndSize(m, av, int32(1412))
	a = m.M
	if i == av {
		b = av
		c = 1
		goto a
	}
	P = i + 16
	bi = 0
	bj = bi
	aw = bi
Y:
	dA = m.G1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+702512+aw))))
	C = bj
	ad = dB | 65280
	y = aw + 1
Z:
	if ad&1 == 0 {
		goto aa
	}
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+702512+y))))
	*(*uint8)(unsafe.Add(a, uint32(P+C))) = uint8(dD)
	bk = 1
	af = C + bk
	ag = y + bk
ab:
	if 1412 <= uint32(af) {
		goto ac
	}
	if ad&512 == 0 {
		bj = af
		aw = ag
		goto Y
	}
	C = af
	ad = int32(uint32(ad) >> 1)
	y = ag
	goto Z
ac:
	if ag != 975 {
		goto ad
	}
	aB = 0
	ah = aB
	aC = aB
	aD = aB
ae:
	dH = m.G1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dH+702208+ah))))
	bp = 0
	ai = m.Env.PyUnicode_DecodeUTF8(m, P+aC, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	if ai == bp {
		aj = ai
		goto n
	}
	if uint32(aD) < 12 {
		aj = ai
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = dI
n:
	if aj != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	b = 0
	c = 1
	goto a
aa:
	bl = y + 2
	dE = m.G1
	bm = dE + 702512 + y
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	ax = bn & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bn <= -1 {
		goto ag
	}
	ay = bl
	ae = Q
	az = ax
p:
	aA = ae + 3
	if aA == 0 {
		goto ah
	}
	base.MemoryCopy(m, P+C, P+(C-(az+ae))+-3, aA)
ah:
	af = aA + C
	ag = ay
	goto ab
ag:
	if !(base.I32_extend8_s(Q) < 0) {
		ay = bl
		ae = Q & 31
		az = Q<<2&384 + ax
		goto p
	}
	dF = m.G1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+702512+y+2))))
	ay = y + 3
	ae = dG
	az = Q<<7&16256 + ax
	goto p
ad:
	gh = m.G1
	gi = m.G6
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+71636)
	a = m.M
	aU = 0
	aV = 1
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		b = aU
		c = aV
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		b = aU
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = aU
	c = aV
	goto a
ai:
	dK = m.G1
	R = P + bs
	bu = m.Env.PyBytes_FromStringAndSize(m, R, int32(123))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[157]))) = bu
	if bu == 0 {
		goto f
	}
	dL = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, R+123, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[158]))) = bv
	if bv == 0 {
		goto f
	}
	dM = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, R+125, int32(88))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[159]))) = bw
	if bw == 0 {
		goto f
	}
	dN = m.G1
	bx = m.Env.PyBytes_FromStringAndSize(m, R+213, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[160]))) = bx
	if bx == 0 {
		goto f
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, R+225, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[161]))) = by
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aE = 116
aj:
	aF = 0
	aG = 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+1048852+aE)))
	dR = m.Env.PyObject_Hash(m, dQ)
	a = m.M
	if dR == -1 {
		b = aF
		c = aG
		goto a
	}
	bB = aE + 4
	if bB != 428 {
		aE = bB
		goto aj
	}
	dS = m.G1
	bC = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[162]))) = bC
	if bC == 0 {
		b = aF
		c = aG
		goto a
	}
	dT = m.G1
	bD = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[163]))) = bD
	if bD == 0 {
		b = aF
		c = aG
		goto a
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU != 0 {
		goto c
	}
	dV = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	bE = 1
	S = m.Env.PyTuple_Pack(m, bE, d)
	a = m.M
	if S == 0 {
		goto ak
	}
	bF = m.G1
	bG = Fn9931(m, 0, bF+915760, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[164]))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		bJ = bG
		goto al
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[164])))
	bJ = dX
al:
	if bJ != 0 {
		goto r
	}
ak:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto r
	}
	b = 1
	c = bE
	goto a
af:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ+1048852+ah+116))) = aj
	bs = aC + bo
	bt = aD + 1
	if bt != 73 {
		ah = ah + 4
		aC = bs
		aD = bt
		goto ae
	}
	goto ai
f:
	aS = 0
	aT = 1
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		b = aS
		c = aT
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		b = aS
		c = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = aS
	c = aT
	goto a
c:
	de = 1
	b = de
	c = de
	goto a
r:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto c
	}
	aH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[164])))
	bK = Fn9931(m, d0, aH+915848, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[165]))) = bK
	if bK != 0 {
		goto an
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto c
	}
an:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[166])))
	if d3 == 0 {
		goto ao
	}
	aI = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[150])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[167])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[168])))
	d7 = m.Env.PyObject_SetAttr(m, d4, d5, d6)
	a = m.M
	if d7 < 0 {
		goto c
	}
ao:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		goto c
	}
	d8 = m.G1
	d9 = m.Env.PyDict_GetItemString(m, aJ, d8+24854)
	a = m.M
	if d9 != 0 {
		goto ap
	}
	bL = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[150])))
	eb = m.Env.PyDict_SetItemString(m, aJ, bL+24854, ea)
	a = m.M
	if eb < 0 {
		goto c
	}
ap:
	s = m.G1
	aK = m.G16
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171]))) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172]))) = s + 1049252
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173]))) = s + 1049188
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174]))) = s + 1049164
	ec = Fn9932(m)
	a = m.M
	if ec < 0 {
		goto c
	}
	ed = Fn9933(m)
	a = m.M
	if ed < 0 {
		goto c
	}
	ee = Fn9934(m)
	a = m.M
	if ee < 0 {
		goto c
	}
	ef = Fn9935(m)
	a = m.M
	if ef < 0 {
		goto c
	}
	ak = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[175])))
	D = Fn9936(m, eh, ak, ak)
	a = m.M
	if D == ak {
		goto c
	}
	bM = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[151])))
	ej = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[175])))
	ek = m.Env.PyDict_SetItem(m, ei, ej, D)
	a = m.M
	if 0 <= ek {
		goto aq
	}
	f = ak
	g = 1
	e = D
b:
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto ar
	}
	j = g
	k = f
d:
	aR = 1
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		b = aR
		c = j
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	if dd != 0 {
		b = aR
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = aR
	c = j
	goto a
ar:
	b = 1
	c = g
	goto a
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = em
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = en
	gv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = gv
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	F = Fn9936(m, ep, d+48, 6)
	a = m.M
	if F == 0 {
		b = 1
		c = 2
		goto a
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = er
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = es
	gw = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = gw
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = et
	aL = 0
as:
	bP = *(*int32)(unsafe.Add(a, uint32(d+48+aL)))
	G = Fn9937(m, F, bP)
	a = m.M
	if G == 0 {
		goto u
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[151])))
	ew = m.Env.PyDict_SetItem(m, ev, bP, G)
	a = m.M
	if ew < 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	bS = aL + 4
	if bS != 24 {
		aL = bS
		goto as
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	bV = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	o = 1
	ey = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[183])))
	z = Fn9936(m, ey, d+48, o)
	a = m.M
	if z != 0 {
		goto at
	}
	b = o
	c = 4
	goto a
x:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if cn == 0 {
		goto h
	}
	cq = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[185])))
	A = Fn9936(m, e0, d+48, 1)
	a = m.M
	if A != 0 {
		goto au
	}
	b = 1
	c = 9
	goto a
u:
	f = G
	g = 2
	e = F
	goto b
at:
	bW = 4
	ez = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[182])))
	H = Fn9937(m, z, bX)
	a = m.M
	if H == 0 {
		f = 0
		g = bW
		e = z
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[151])))
	eC = m.Env.PyDict_SetItem(m, eB, bX, H)
	a = m.M
	if eC < 0 {
		f = H
		g = bW
		e = z
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aM = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[188])))
	p = Fn9936(m, eF, d+48, 2)
	a = m.M
	if p == 0 {
		b = o
		c = 5
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[187])))
	al = 5
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[186])))
	I = Fn9937(m, p, b4)
	a = m.M
	if I == 0 {
		f = 0
		g = al
		e = p
		goto b
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[151])))
	eI = m.Env.PyDict_SetItem(m, eH, b4, I)
	a = m.M
	if eI < 0 {
		f = I
		g = al
		e = p
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	J = Fn9937(m, p, b3)
	a = m.M
	if J == 0 {
		f = 0
		g = al
		e = p
		goto b
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[151])))
	eL = m.Env.PyDict_SetItem(m, eK, b3, J)
	a = m.M
	if eL < 0 {
		f = J
		g = al
		e = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cb = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = gx
	eM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[190])))
	q = Fn9936(m, eM, d+48, 2)
	a = m.M
	if q == 0 {
		b = o
		c = 6
		goto a
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[191])))
	am = 6
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[189])))
	K = Fn9937(m, q, ce)
	a = m.M
	if K == 0 {
		f = 0
		g = am
		e = q
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[151])))
	eP = m.Env.PyDict_SetItem(m, eO, ce, K)
	a = m.M
	if eP < 0 {
		f = K
		g = am
		e = q
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	L = Fn9937(m, q, cd)
	a = m.M
	if L == 0 {
		f = 0
		g = am
		e = q
		goto b
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[151])))
	eS = m.Env.PyDict_SetItem(m, eR, cd, L)
	a = m.M
	if eS < 0 {
		f = L
		g = am
		e = q
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[176])))
	r = Fn9938(m, eU)
	a = m.M
	if r == 0 {
		b = o
		c = 8
		goto a
	}
	eV = m.G18
	if r == eV {
		goto H
	}
	eW = m.G17
	if r == eW {
		goto H
	}
	eX = m.G5
	if r != eX {
		goto av
	}
H:
	eY = m.G18
	cn = base.B2i32(r == eY)
	goto x
av:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cl <= cm {
		cn = cm
		goto x
	}
	f = cl
	g = 8
	e = r
	goto b
h:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[175])))
	t = Fn9938(m, e6)
	a = m.M
	if t != 0 {
		goto aw
	}
	b = o
	c = 11
	goto a
au:
	cr = 9
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[184])))
	N = Fn9937(m, A, cs)
	a = m.M
	if N == 0 {
		f = 0
		g = cr
		e = A
		goto b
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[151])))
	e4 = m.Env.PyDict_SetItem(m, e3, cs, N)
	a = m.M
	if e4 < 0 {
		f = N
		g = cr
		e = A
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto I
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
aw:
	e7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[192])))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cy == 0 {
		goto ax
	}
	e9 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, t, cx)
	a = m.M
	B = e9
ay:
	if B != 0 {
		goto az
	}
	f = 0
	g = 11
	e = t
	goto b
ax:
	fa = m.Env.PyObject_GetAttr(m, t, cx)
	a = m.M
	B = fa
	goto ay
az:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[193])))
	cB = 0
	fd = m.Env.PyObject_RichCompare(m, B, fc, cB)
	a = m.M
	cC = Fn9939(m, fd)
	a = m.M
	if !(cB <= cC) {
		j = 11
		k = B
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto K
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	h = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		goto aA
	}
	if h != 0 {
		goto aB
	}
	b = o
	c = 13
	goto a
g:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aC
	}
	b = o
	c = 22
	goto a
L:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto g
aA:
	if h != 0 {
		goto aD
	}
	b = o
	c = 18
	goto a
aB:
	aN = 13
	cF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[194])))
	ff = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[195])))
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < 0 {
		j = aN
		k = h
		goto d
	}
	cG = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[196])))
	fi = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[197])))
	fj = m.Env.PyDict_SetItem(m, h, fh, fi)
	a = m.M
	if fj < 0 {
		j = aN
		k = h
		goto d
	}
	U = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[198])))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[199])))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[151])))
	fn = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
	u = Fn9940(m, U+915696, fk, fl, fm, fn)
	a = m.M
	if u == 0 {
		j = aN
		k = h
		goto d
	}
	fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	if V == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cH = 0
	cI = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[151])))
	fq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[198])))
	fr = m.Env.PyDict_SetItem(m, fp, fq, u)
	a = m.M
	if !(cH <= fr) {
		f = cH
		g = 13
		e = u
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK == 0 {
		cR = u
		goto L
	}
	goto g
aD:
	cL = 0
	aO = 18
	cM = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[201])))
	ft = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[177])))
	fu = m.Env.PyDict_SetItem(m, h, fs, ft)
	a = m.M
	if !(cL <= fu) {
		f = cL
		g = aO
		e = h
		goto b
	}
	aP = 0
	cN = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[196])))
	fw = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[177])))
	fx = m.Env.PyDict_SetItem(m, h, fv, fw)
	a = m.M
	if !(aP <= fx) {
		f = aP
		g = aO
		e = h
		goto b
	}
	W = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[198])))
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[199])))
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151])))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[202])))
	v = Fn9940(m, W+915712, fy, fz, fA, fB)
	a = m.M
	if v == 0 {
		f = aP
		g = aO
		e = h
		goto b
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	if X == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	cO = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[151])))
	fE = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[198])))
	fF = m.Env.PyDict_SetItem(m, fD, fE, v)
	a = m.M
	if !(0 <= fF) {
		j = 18
		k = v
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto g
	}
	cR = v
	goto L
aC:
	an = 22
	cS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[194])))
	fH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[195])))
	fI = m.Env.PyDict_SetItem(m, l, fG, fH)
	a = m.M
	if fI < 0 {
		j = an
		k = l
		goto d
	}
	cT = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[203])))
	fK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[177])))
	fL = m.Env.PyDict_SetItem(m, l, fJ, fK)
	a = m.M
	if fL < 0 {
		j = an
		k = l
		goto d
	}
	cU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[196])))
	fN = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[204])))
	fO = m.Env.PyDict_SetItem(m, l, fM, fN)
	a = m.M
	if fO < 0 {
		j = an
		k = l
		goto d
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[205])))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[199])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[151])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[206])))
	w = Fn9940(m, Y+915728, fP, fQ, fR, fS)
	a = m.M
	if w == 0 {
		j = an
		k = l
		goto d
	}
	fT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	if Z == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cV = 0
	cW = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[151])))
	fV = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[205])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, w)
	a = m.M
	if !(cV <= fW) {
		f = cV
		g = 22
		e = w
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = o
		c = 58
		goto a
	}
	cZ = 0
	ao = 58
	c0 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[207])))
	fY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[208])))
	fZ = m.Env.PyDict_SetItem(m, n, fX, fY)
	a = m.M
	if fZ < cZ {
		f = cZ
		g = ao
		e = n
		goto b
	}
	c1 = 0
	c2 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[203])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[177])))
	f2 = m.Env.PyDict_SetItem(m, n, f0, f1)
	a = m.M
	if f2 < c1 {
		f = c1
		g = ao
		e = n
		goto b
	}
	aQ = 0
	c3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[196])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[204])))
	f5 = m.Env.PyDict_SetItem(m, n, f3, f4)
	a = m.M
	if f5 < aQ {
		f = aQ
		g = ao
		e = n
		goto b
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[209])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[199])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[210])))
	x = Fn9940(m, aa+915744, f6, f7, f8, f9)
	a = m.M
	if x == 0 {
		f = aQ
		g = ao
		e = n
		goto b
	}
	ga = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	if ab == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	c4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	gc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[209])))
	gd = m.Env.PyDict_SetItem(m, gb, gc, x)
	a = m.M
	if !(0 <= gd) {
		j = 58
		k = x
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		goto c
	}
	c7 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[151])))
	gf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[211])))
	gg = m.Env.PyDict_SetItem(m, ge, gf, O)
	a = m.M
	if !(0 <= gg) {
		j = 1
		k = O
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c8 {
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	if c9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
S:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto e
	}
	gq = m.G1
	gr = m.G3
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	m.Env.PyErr_SetString(m, gs, gq+24849)
	a = m.M
	goto e
U:
	dn = 0
	goto V
}
func Fn10431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, ek, b, el, aO, aP, bi, em, en, G, ax, eo, ep, eq, ay, bj int32
	var i, bk, az, bl, er, bm, bn, aA, es, aB, et, eu, ev, bo, bp, ew int32
	var bq, br, bs, bt, bu, bv, e, c, aQ, aR, bw, ex, bx, ey, by, ez int32
	var eA, s, t, af, bz, bA, bB, bC, eB, eC, eD, eE, eF, eG, eH, f int32
	var bD, bE, bF, eI, eJ, bG, bH, bI, aC, eK, bJ, eL, aD, aS, aE, aF int32
	var bK, d, aG, ag, bL, H, j, eM, eN, bM, eO, aT, bN, aU, bO, bP int32
	var aV, aW, bQ, bR, eP, eQ, eR, bS, bT, bU, bV, eS, bW, eT, bX, eU int32
	var eV, u, bY, eW, bZ, eX, b0, eY, eZ, U, b1, b2, b3, b4, b5, e0 int32
	var b6, e1, aX, e2, ah, b7, b8, e3, e4, e5, b9, k, e6, ca, e7, cb int32
	var e8, e9, v, cc, fa, cd, fb, ce, fc, fd, V, cf, cg, fe, ff, aY int32
	var aZ, ch, ci, cj, ck, cl, W, ai, cm, w, cn, co, cp, cq, cr, cs int32
	var ct, aH, cu, fg, fh, cv, cw, cx, aI, cy, fi, cz, cA, aj, fj, fk int32
	var cB, cC, cD, cE, I, cF, fl, ak, fm, fn, fo, fp, fq, x, cG, cH int32
	var fr, fs, a0, ft, fu, fv, al, cI, cJ, cK, cL, cM, fw, fx, cN, X int32
	var cO, cP, cQ, fy, fz, cR, cS, cT, cU, aJ, cV, fA, cW, cX, am, fB int32
	var fC, cY, cZ, c0, c1, J, c2, fD, an, fE, fF, fG, fH, fI, y, c3 int32
	var c4, fJ, fK, a1, fL, fM, fN, ao, c5, c6, c7, c8, c9, fO, fP, da int32
	var q, db, dc, dd, fQ, fR, fS, fT, de, df, dg, dh, di, aK, a2, dj int32
	var fU, dk, dl, Y, fV, fW, dm, dn, do, dp, D, dq, dr, fX, ap, fY int32
	var fZ, f0, f1, f2, r, ds, dt, f3, f4, a3, f5, f6, f7, aq, du, dv int32
	var dw, dx, dy, a4, a5, f8, f9, dz, Z, dA, dB, ga, gb, a6, dC, dD int32
	var a7, dE, dF, gc, aL, gd, a8, ge, gf, gg, gh, a9, g, dG, dH, K int32
	var dI, dJ, dK, gi, ba, gj, ar, dL, dM, gk, gl, gm, dN, z, gn, gp int32
	var bb, bc, dO, dP, dQ, dR, as, aa, dS, dT, L, dU, dV, dW, dX, gq int32
	var bd, gr, be, dY, dZ, aM, N, O, bf, d0, d1, l, h, n, o, p int32
	var d2, d3, P, Q, R, S, d4, d5, ab, ac, ad, A, B, E, C, d6 int32
	var d7, d8, d9, ae, at, ea, bg, au, av, eb, ec, F, T, ed, ee, aN int32
	var ef, eg, aw int32
	var gs, eh, ei, ej int64
	_, _, _, _, _, _, _, _, _, _ = eq, es, ev, eF, fj, fx, fB, fP, fV, f9
	bh = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	el = m.G1
	gs = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gs
	if l3 == bh {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 5734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 125320
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aB+124861, b+16)
	a = m.M
c:
	bv = m.G1
	Fn10282(m, bv+5710, 105, bv+2765)
	a = m.M
	aw = 0
f:
	m.G0 = b + 80
	return aw
e:
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		aw = F
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		aw = F
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		aw = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aw = F
	goto f
ap:
	ex = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[213])))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if by == 0 {
		goto aq
	}
	ez = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, bx)
	a = m.M
	s = ez
ar:
	t = 110
	af = 0
	if s != 0 {
		goto as
	}
	bz = 0
	l = bz
	h = c
	n = af
	o = t
	p = bz
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if l == 0 {
		ab = n
		ac = o
		ad = p
		goto g
	}
	P = l
	Q = n
	R = o
	S = p
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d5
	if d5 != 0 {
		ab = Q
		ac = R
		ad = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ab = Q
	ac = R
	ad = S
g:
	if ad != 0 {
		goto at
	}
	ae = ab
	at = ac
i:
	ea = m.G1
	Fn10282(m, ea+5710, at, ea+2765)
	a = m.M
	bg = 0
	if ae == bg {
		F = bg
		T = e
		goto e
	}
	au = ae
	av = bg
D:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		F = av
		T = e
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ec
	if ec != 0 {
		F = av
		T = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	F = av
	T = e
	goto e
m:
	bw = m.G1
	Fn10282(m, bw+5710, aQ, bw+2765)
	a = m.M
	F = 0
	T = aR
	goto e
E:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto ap
	}
	aQ = 110
	aR = e
	goto m
F:
	ew = *(*int32)(unsafe.Add(a, uint32(az)+152))
	bq = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, az, 0)
	a = m.M
	if bq != 0 {
		e = bq
		goto E
	}
	br = 105
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		aQ = br
		aR = bs
		goto m
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	aQ = br
	aR = bu
	goto m
au:
	if G == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
n:
	bk = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[214])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[215])))
	if bl < 1 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if er != 12 {
		goto F
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[215]))) = bn
	aA = *(*int32)(unsafe.Add(a, uint32(bm+1051076+bn<<2)+2992))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	es = m.Env.PyObject_Init(m, aA, az)
	a = m.M
	e = aA
	goto E
z:
	if l2 != 1 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	i = ay
	goto n
A:
	em = m.G1
	en = Fn10416(m, l3, l1+l2<<2, b+72, b+68, l2, aO, em+5734)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if en < 0 {
		goto au
	}
	if l2 != 0 {
		i = G
		goto n
	}
	if G != 0 {
		i = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 5734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 125320
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ax+124861, b+48)
	a = m.M
	goto c
an:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto A
aq:
	eA = m.Env.PyObject_GetAttr(m, i, bx)
	a = m.M
	s = eA
	goto ar
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if B == 0 {
		ae = A
		at = C
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		ae = A
		at = C
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		ae = A
		at = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ae = A
	at = C
	goto i
as:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bB == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 0 {
		goto ay
	}
ax:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = m.G1
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, eC+65850, b)
	a = m.M
	l = s
	h = c
	n = af
	o = t
	p = 0
	goto b
ay:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[216])))
	f = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, s, eH)
	a = m.M
	if f == 0 {
		l = s
		h = c
		n = af
		o = t
		p = 0
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eI = m.G14
	if bF == eI {
		goto az
	}
	eJ = m.G13
	if bF != eJ {
		goto aA
	}
az:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= 1073741823 {
		goto aB
	}
	d = f
	aG = 0
	ag = 0
o:
	bL = b + 76
	H = aG
	j = 0
aC:
	if ag != 0 {
		goto aD
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G14
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM != eN {
		goto aE
	}
	if bM <= H {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eO+H<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bN < 1073741824 {
		bP = bN
		aV = aT
		goto I
	}
	aW = aT
J:
	dH = H + 1
	K = aW
aF:
	if j == 0 {
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto p
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	dK = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[217])))
	ba = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[218])))
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gi, ba, gj)
	a = m.M
	if ar == 0 {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		z = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	z = ar
K:
	gn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gp = m.G12
	if gn == gp {
		goto aH
	}
	as = z
	aa = 0
	dS = -2147483647
	dT = bL
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	L = Fn10275(m, as, dT, dS)
	a = m.M
	if aa == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if L != 0 {
		goto aJ
	}
	N = K
	O = 0
k:
	bf = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		l = d
		h = c
		n = bf
		o = t
		p = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = d
	h = c
	n = bf
	o = t
	p = O
	goto b
M:
	if 1073741823 < aS {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	bK = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aD
		aG = aE
		ag = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aD
	aG = aE
	ag = aF
	goto o
aA:
	aC = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aC != 0 {
		goto aK
	}
	l = 0
	h = c
	n = af
	o = t
	p = f
	goto b
aB:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	bI = 0
	aD = f
	aS = bH
	aE = bI
	aF = bI
	goto M
aK:
	eK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	if bJ == 0 {
		l = aC
		h = c
		n = af
		o = t
		p = f
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = aC
	aS = eL
	aE = -1
	aF = bJ
	goto M
aL:
	N = K
	O = L
	goto k
a:
	dG = m.G1
	Fn10282(m, dG+5710, g, dG+2765)
	a = m.M
	au = c
	av = 0
	goto D
aM:
	eW = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[219])))
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if b0 == 0 {
		goto aN
	}
	eY = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, u, bZ)
	a = m.M
	U = eY
aO:
	if U != 0 {
		goto aP
	}
	b1 = 0
	l = b1
	h = u
	n = c
	o = 111
	p = b1
	goto b
aQ:
	bY = 0
	if j != 0 {
		N = j
		O = bY
		goto k
	}
	l = d
	h = c
	n = 0
	o = t
	p = bY
	goto b
j:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if j == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	eS = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[213])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bX == 0 {
		goto aR
	}
	eU = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, i, bW)
	a = m.M
	u = eU
aS:
	if u != 0 {
		goto aM
	}
	g = 111
	goto a
aD:
	bQ = m.T0[ag].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bQ != 0 {
		dH = H
		K = bQ
		goto aF
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto j
	}
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn10309(m, bR, eQ)
	a = m.M
	if eR == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
	aW = aV
	goto J
aE:
	if bM <= H {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		aW = aU
		goto J
	}
	bP = bO
	aV = aU
	goto I
aR:
	eV = m.Env.PyObject_GetAttr(m, i, bW)
	a = m.M
	u = eV
	goto aS
aN:
	eZ = m.Env.PyObject_GetAttr(m, u, bZ)
	a = m.M
	U = eZ
	goto aO
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	e0 = m.G5
	if U == e0 {
		goto l
	}
	b6 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[217])))
	aX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[218])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e1, aX, e2)
	a = m.M
	if ah == 0 {
		goto aT
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b7 {
		k = ah
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7 + 1
	k = ah
Q:
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[213])))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cb == 0 {
		goto aU
	}
	e8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, i, ca)
	a = m.M
	v = e8
aV:
	cc = 112
	if v != 0 {
		goto aW
	}
	A = c
	B = 0
	E = k
	C = cc
	goto d
l:
	cx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[220])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[221])))
	if cy < 1 {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fi != 16 {
		goto R
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[221]))) = cA
	aj = *(*int32)(unsafe.Add(a, uint32(cz+1051076+cA<<2)+3028))
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = eh
	*(*int64)(unsafe.Add(a, uint32(aj))) = eh
	fj = m.Env.PyObject_Init(m, aj, aI)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	I = aj
aX:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
aY:
	fl = m.G2
	ak = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[222])))
	fn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[223])))
	fo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[224])))
	fp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[225])))
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[226])))
	x = Fn10433(m, fm, fl+5697, fn, I, fo, fp, fq)
	a = m.M
	if x == 0 {
		al = I
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto S
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(fs)
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if fr == a0 {
		goto aZ
	}
	ft = m.G1
	fu = m.G9
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+54900)
	a = m.M
	cO = a0
a0:
	P = x
	Q = c
	R = 114
	S = cO
	goto h
aT:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto T
	}
	e3 = m.G22
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b8, e4)
	a = m.M
	if e5 != 0 {
		goto a1
	}
	g = 112
	goto a
T:
	b9 = Fn10285(m, aX)
	a = m.M
	if b9 != 0 {
		k = b9
		goto Q
	}
	g = 112
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	e9 = m.Env.PyObject_GetAttr(m, i, ca)
	a = m.M
	v = e9
	goto aV
aW:
	fa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[219])))
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ce == 0 {
		goto a2
	}
	fc = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, v, cd)
	a = m.M
	V = fc
a3:
	if V == 0 {
		A = c
		B = v
		E = k
		C = cc
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ff = m.G12
	if fe == ff {
		goto a4
	}
	cl = -2147483647
	W = 0
	ai = k
	cm = bL
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	w = Fn10275(m, ai, cm, cl)
	a = m.M
	if W == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	if w != 0 {
		goto a6
	}
	g = 112
	goto a
a2:
	fd = m.Env.PyObject_GetAttr(m, v, cd)
	a = m.M
	V = fd
	goto a3
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ch {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ch + 1
a7:
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ci + 1
a8:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	cl = 2
	W = aZ
	ai = aY
	cm = b + 72
	goto a5
a6:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct <= aH {
		goto Y
	}
	if aH <= ct>>1 {
		goto Y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cu + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+aH<<2))) = w
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
Y:
	fh = m.Env.PyList_Append(m, c, w)
	a = m.M
	if fh != -1 {
		goto ba
	}
	P = w
	Q = c
	R = 112
	S = 0
	goto h
Z:
	gd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[227])))
	ge = m.G5
	if a8 == ge {
		goto bb
	}
	gf = m.G5
	if aL != gf {
		goto bc
	}
bb:
	gg = m.Env.PyNumber_Add(m, a8, aL)
	a = m.M
	a9 = gg
bd:
	if a9 != 0 {
		au = c
		av = a9
		goto D
	}
	g = 117
	goto a
u:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = gc
	goto Z
be:
	f8 = m.G5
	f9 = Fn10303(m, r, f8, b+72)
	a = m.M
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(dz)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		goto bf
	}
	A = c
	B = dz
	E = r
	C = 116
	goto d
v:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	g = a4
	goto a
bg:
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[228])))
	cR = m.Env.PyUnicode_Join(m, fz, X)
	a = m.M
	if cR != 0 {
		goto bh
	}
	A = c
	B = 0
	E = X
	C = 114
	goto d
aZ:
	fw = m.G5
	fx = Fn10303(m, x, fw, b+72)
	a = m.M
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(cN)
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		goto bg
	}
	cO = cN
	goto a0
s:
	cI = 114
	cJ = m.G1
	Fn10282(m, cJ+32825, cI, cJ+2765)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		g = cI
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	cM = 114
	if cL != 0 {
		g = cM
		goto a
	}
	a4 = cM
	a5 = al
	goto v
R:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	cB = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if cB != 0 {
		I = cB
		goto aX
	}
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		al = cC
		goto s
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	al = cE
	goto s
bh:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cR
	cU = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[229])))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[230])))
	if cV < 1 {
		goto ac
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if fA != 16 {
		goto ac
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[230]))) = cX
	am = *(*int32)(unsafe.Add(a, uint32(cW+1051076+cX<<2)+3064))
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(am))) = ei
	fB = m.Env.PyObject_Init(m, am, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	J = am
bi:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bj:
	fD = m.G2
	an = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[222])))
	fF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[231])))
	fG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[224])))
	fH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[225])))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[226])))
	y = Fn10433(m, fE, fD+5698, fF, J, fG, fH, fI)
	a = m.M
	if y == 0 {
		ao = J
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fK)
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if fJ == a1 {
		goto bk
	}
	fL = m.G1
	fM = m.G9
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+54900)
	a = m.M
	db = a1
bl:
	P = y
	Q = c
	R = 115
	S = db
	goto h
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	fQ = m.G18
	if q == fQ {
		goto af
	}
	fR = m.G17
	if q == fR {
		goto af
	}
	fS = m.G5
	if q != fS {
		goto bn
	}
af:
	fT = m.G18
	df = base.B2i32(q == fT)
bo:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	if df == 0 {
		goto u
	}
	di = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[232])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[233])))
	if dj < 1 {
		goto ah
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if fU != 20 {
		goto ah
	}
	dk = m.G1
	dl = dj + -1
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[233]))) = dl
	Y = *(*int32)(unsafe.Add(a, uint32(dk+1051076+dl<<2)+3100))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(Y))) = ej
	fV = m.Env.PyObject_Init(m, Y, aK)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	D = Y
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr + 1
br:
	fX = m.G2
	ap = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[222])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[234])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[224])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[225])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[226])))
	r = Fn10433(m, fY, fX+5699, fZ, D, f0, f1, f2)
	a = m.M
	if r == 0 {
		aq = D
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(f4)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if f3 == a3 {
		goto be
	}
	f5 = m.G1
	f6 = m.G9
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+54900)
	a = m.M
	A = c
	B = a3
	E = r
	C = 116
	goto d
bk:
	fO = m.G5
	fP = Fn10303(m, y, fO, b+72)
	a = m.M
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(da)
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q != 0 {
		goto bm
	}
	db = da
	goto bl
w:
	c5 = 115
	c6 = m.G1
	Fn10282(m, c6+32825, c5, c6+2765)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		g = c5
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	c9 = 115
	if c8 == 0 {
		a4 = c9
		a5 = ao
		goto v
	}
	g = c9
	goto a
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cY = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cY != 0 {
		J = cY
		goto bi
	}
	cZ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < c0 {
		ao = cZ
		goto w
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 + 1
	ao = c1
	goto w
bn:
	de = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= de {
		df = de
		goto bo
	}
	ab = c
	ac = 115
	ad = q
	goto g
x:
	du = 116
	dv = m.G1
	Fn10282(m, dv+32825, du, dv+2765)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		g = du
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	dy = 116
	if dx != 0 {
		g = dy
		goto a
	}
	a4 = dy
	a5 = aq
	goto v
ah:
	fW = *(*int32)(unsafe.Add(a, uint32(aK)+152))
	dm = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aK, 0)
	a = m.M
	if dm != 0 {
		D = dm
		goto bp
	}
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		aq = dn
		goto x
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	aq = dp
	goto x
bf:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto aj
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[228])))
	a6 = m.Env.PyUnicode_Join(m, gb, Z)
	a = m.M
	if a6 == 0 {
		P = Z
		Q = c
		R = 116
		S = 0
		goto h
	}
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
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dE {
		aL = a6
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto u
bc:
	gh = m.Env.PyUnicode_Concat(m, a8, aL)
	a = m.M
	a9 = gh
	goto bd
aG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	gk = m.G22
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dM, gl)
	a = m.M
	if gm != 0 {
		goto bs
	}
	N = K
	O = 0
	goto k
al:
	dN = Fn10285(m, ba)
	a = m.M
	if dN != 0 {
		z = dN
		goto K
	}
	N = K
	O = 0
	goto k
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + 1
bt:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	as = bb
	aa = bc
	dS = 2
	dT = b + 72
	goto aI
aJ:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gq <= bd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd + 1
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gr+bd<<2))) = L
	aM = 0
y:
	if aM == 0 {
		H = dH
		j = K
		goto aC
	}
	goto aL
bv:
	be = m.Env.PyList_Append(m, c, L)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		aM = be
		goto y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		aM = be
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aM = be
	goto y
at:
	A = ab
	B = 0
	E = ad
	C = ac
	goto d
}
func Fn10577(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, k, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var P, q, aQ, aR, aS, aT, aU, aV, aW, Q, p, aX, aY, aZ, J, K int32
	var a0, a1, a2, a3, R, r, a4, a5, a6, a7, a8, a9, ba, S, n, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, T, E, bl, bm, bn, bo, bp int32
	var U, v, bq, br, bs, bt, bu, bv, V, s, bw, bx, by, bz, bA, bB int32
	var bC, W, F, bD, bE, bF, bG, bH, X, w, bI, bJ, bK, bL, bM, bN int32
	var Y, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var Z, e, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, aa, h, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var ab, g, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var ac, d, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ad, cU int32
	var cV, cW, cX, ae, x, cY, cZ, c0, c1, c2, c3, af, t, c4, c5, c6 int32
	var c7, c8, c9, da, ag, y, db, dc, dd, de, df, dg, ah, u, dh, di int32
	var dj, dk, dl, dm, dn, ai, z, do, dp, dq, dr, ds, dt, aj, G, du int32
	var dv, dw, dx, dy, ak, A, dz, dA, dB, dC, dD, dE, al, i, dF, dG int32
	var dH, dI, dJ, am, dK, an, ao, dL, dM, dN, dO, ap, B, dP, dQ, dR int32
	var dS, dT, dU, aq, j, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ar int32
	var C, d5, d6, d7, d8, d9, ea, as, D, eb, ec, ed, ee, ef, eg, at int32
	var l, eh, ei, ej, ek, el, au, av, em, en, eo, ep, aw, o, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, ax, H, eA, eB, eC, eD, eE, ay int32
	var az, aA, L, aB, N, aC, aD, I int32
	var eF, eG int64
	aE = m.G0
	b = aE - 192
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = O
		goto b
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	P = Fn10602(m, b+124, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[246]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	Q = Fn10602(m, b+120, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[258])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[259])))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	R = Fn10602(m, b+116, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	S = Fn10602(m, b+112, b+128, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	T = Fn10602(m, b+108, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272]))) = T
	if T == 0 {
		goto a
	}
	E = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[274])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[275])))
	U = Fn10602(m, b+104, b+128, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[276]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279])))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	V = Fn10602(m, b+100, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[281]))) = V
	if V == 0 {
		goto a
	}
	s = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	W = Fn10602(m, b+96, b+128, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[285]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
	X = Fn10602(m, b+92, b+128, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[289]))) = X
	if X == 0 {
		goto a
	}
	w = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[292])))
	Y = Fn10602(m, b+88, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[293]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	Z = Fn10602(m, b+84, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	aa = Fn10602(m, b+80, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = aa
	if aa == 0 {
		goto a
	}
	h = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	ab = Fn10602(m, b+76, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313]))) = ab
	if ab == 0 {
		goto a
	}
	g = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	ac = Fn10602(m, b+72, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	ae = Fn10602(m, b+68, b+128, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320]))) = ae
	if ae == 0 {
		goto a
	}
	x = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[322])))
	af = Fn10602(m, b+64, b+128, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[323]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[325])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[326])))
	ag = Fn10602(m, b+60, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[327]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	df = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[330])))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[331])))
	ah = Fn10602(m, b+56, b+128, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[332]))) = ah
	if ah == 0 {
		goto a
	}
	u = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[336])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[337])))
	ai = Fn10602(m, b+52, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[338]))) = ai
	if ai == 0 {
		goto a
	}
	z = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[341])))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[342])))
	aj = Fn10602(m, b+48, b+128, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[343]))) = aj
	if aj == 0 {
		goto a
	}
	G = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[345])))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[346])))
	ak = Fn10602(m, b+44, b+128, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[347]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[350])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	al = Fn10602(m, b+40, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[352]))) = al
	if al == 0 {
		goto a
	}
	i = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	ap = Fn10602(m, b+36, b+128, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[359])))
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[360])))
	aq = Fn10602(m, b+32, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[361]))) = aq
	if aq == 0 {
		goto a
	}
	j = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	eF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eF
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	eG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(eG, int64(32))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d4
	ar = Fn10602(m, b+28, b+128, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	d9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[373])))
	ea = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[374])))
	as = Fn10602(m, b+24, b+128, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[375]))) = as
	if as == 0 {
		goto a
	}
	D = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[242])))
	ef = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[373])))
	eg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[377])))
	at = Fn10602(m, b+20, b+128, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[378]))) = at
	if at == 0 {
		goto a
	}
	l = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[384])))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	aw = Fn10602(m, b+16, b+128, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[386]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	es = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[390])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[391])))
	ax = Fn10602(m, b+12, b+128, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[392]))) = ax
	if ax == 0 {
		goto a
	}
	H = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[242])))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[394])))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[395])))
	ay = Fn10602(m, b+8, b+128, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[396]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		I = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	I = L
b:
	m.G0 = b + 192
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		I = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		I = N
		goto b
	}
	aD = N
	goto c
}
func Fn11366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, eG, b, c, eH, eI, bH, eJ, eK, eL, aa, bI, eM, eN, bJ, bK int32
	var at, eO, bL, ab, bM, bN, bO, bP, bQ, bR, aS, eP, eQ, aT, d, v int32
	var aU, t, eR, eS, bS, eT, aV, bT, aW, bU, bV, aX, aY, bW, bX, eU int32
	var eV, eW, bY, bZ, b0, b1, eX, T, b2, au, b3, b4, b5, eY, aZ, eZ int32
	var ac, b6, b7, e0, e1, e2, b8, w, e3, b9, ca, cb, ad, e4, e5, e6 int32
	var e7, cc, cd, x, av, e8, ce, e9, a0, fa, ae, cf, cg, fb, fc, fd int32
	var ch, n, fe, ff, a1, a2, ci, cj, ck, cl, U, cm, cn, y, fg, fh int32
	var z, co, af, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var a3, cC, cD, aw, cE, cF, fi, cG, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, ag, V, ah, fv, fw, ai, a4, cH, cI, a5, fx, fy int32
	var aj, cJ, cK, ak, cL, cM, cN, j, ax, cO, fz, fA, e, cP, cQ, A int32
	var W, f, cR, fB, ay, fC, fD, fE, cS, fF, cT, cU, fG, fH, fI, fJ int32
	var cV, cW, fK, cX, cY, fL, cZ, c0, a6, a7, fM, c1, fN, c2, fO, c3 int32
	var az, aA, fP, fQ, fR, fS, fT, fU, fV, fW, fX, a8, fY, c4, fZ, c5 int32
	var c6, c7, f0, c8, c9, f1, f2, da, f3, db, dc, f4, f5, dd, f6, de int32
	var df, f7, f8, dg, dh, f9, di, dj, a9, ba, ga, dk, gb, dl, gc, dm int32
	var aB, aC, gd, ge, gf, gg, gh, gi, gj, gk, gl, l, dn, gm, gn, do int32
	var dp, dq, aD, dr, ds, bb, dt, gp, bc, aE, bd, du, al, aF, dv, dw int32
	var dx, gq, dy, be, gr, dz, gs, gt, u, B, bf, dA, gu, bg, gv, am int32
	var dB, dC, gw, gx, gy, dD, C, dE, bh, dF, dG, dH, dI, dJ, gz, bi int32
	var gA, an, dK, dL, gB, gC, gD, dM, k, gE, dN, bj, gF, dO, gG, gH int32
	var o, aG, bk, gI, dP, gJ, dQ, gK, gL, X, dR, dS, dT, gM, gN, bl int32
	var bm, dU, dV, dW, dX, dY, ao, dZ, Y, gO, gP, d0, ap, d1, d2, d3 int32
	var d4, d5, d6, bn, d7, d8, d9, bo, ea, eb, ec, aH, ed, ee, bp, gQ int32
	var gR, p, gS, ef, bq, gT, eg, gU, gV, Z, gW, gX, aq, ar, eh, ei int32
	var br, bs, ej, ek, aI, D, as, aJ, gY, gZ, el, em, en, eo, ep, bt int32
	var eq, q, r, s, bu, g, h, i, bv, bw, bx, by, bz, bA, bB, E int32
	var F, G, H, I, J, K, aK, aL, aM, aN, aO, aP, aQ, er, es, L int32
	var N, O, P, Q, R, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, S int32
	var g0, eD, aR, g1, bC, bD int32
	var g2 int64
	var g3, g4, eE, bE, g5, eF, bF, g6 float64
	_, _ = fW, gk
	bG = 0
	eG = m.G0
	b = eG - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eH {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	default:
		bC = b
		bD = bG
	}
J:
	m.G0 = bC + 64
	return bD
m:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	bC = aR
	bD = g1
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11249(m, l0)
	a = m.M
	aR = b
	goto m
d:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if g0 == 0 {
		goto g
	}
	eD = m.G1
	Fn11358(m)
	a = m.M
	Fn11235(m, eD+17921, S, eD+1772)
	a = m.M
	goto g
h:
	if L == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if R == 0 {
		S = N
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		S = N
		goto d
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		S = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = N
	goto d
K:
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < er {
		L = aK
		N = aL
		O = aN
		P = aO
		Q = aP
		R = aQ
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = es
	if es != 0 {
		L = aK
		N = aL
		O = aN
		P = aO
		Q = aP
		R = aQ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aK
	N = aL
	O = aN
	P = aO
	Q = aP
	R = aQ
	goto h
e:
	if G == 0 {
		L = E
		N = F
		O = H
		P = I
		Q = J
		R = K
		goto h
	}
	aK = E
	aL = F
	aM = G
	aN = H
	aO = I
	aP = J
	aQ = K
	goto K
r:
	E = 0
	F = bw
	G = bx
	H = by
	I = bz
	J = bA
	K = bB
	goto e
a:
	bv = 0
	bw = g
	bx = h
	by = bv
	bz = bv
	bA = bv
	bB = i
	goto r
s:
	aU = b + 32 | 4
	t = aT
L:
	if v != 0 {
		goto aA
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G14
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eR != eS {
		goto aB
	}
	if bS <= t {
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eT+t<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bT < 1073741824 {
		bV = bT
		aX = aV
		goto M
	}
	aY = aV
N:
	T = t + 1
	b2 = aY
aC:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	if au == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	b5 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[397])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[398])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aZ, eZ)
	a = m.M
	if ac == 0 {
		goto aD
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		w = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6 + 1
	w = ac
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = m.Env.PyObject_IsInstance(m, e3, w)
	a = m.M
	if b9 != -1 {
		goto aE
	}
	q = w
	r = 103
	s = 0
b:
	bu = 0
	E = q
	F = r
	G = d
	H = bu
	I = bu
	J = bu
	K = s
	goto e
u:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = eQ
	d = aS
	v = eP
	goto s
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	if l2 != 0 {
		aS = bQ
		goto u
	}
	g = 114
	h = bQ
	i = bR
	goto a
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	if l2 != 0 {
		aS = bO
		goto u
	}
	g = 112
	h = bO
	i = bP
	goto a
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	if l2 != 0 {
		aS = bM
		goto u
	}
	g = 110
	h = bM
	i = bN
	goto a
aw:
	eI = m.G5
	if l2 == eI {
		goto aF
	}
	bH = 99
	if l2 == 0 {
		S = bH
		goto d
	}
	eJ = m.G1
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+36591)
	a = m.M
	S = bH
	goto d
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eM = m.G14
	if bI == eM {
		goto aG
	}
	eN = m.G13
	if bI != eN {
		goto aH
	}
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		bK = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
	bK = 0
aI:
	aT = 0
	d = aa
	v = bK
	goto s
aH:
	at = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if at == 0 {
		S = 102
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	if bL != 0 {
		aT = -1
		d = at
		v = bL
		goto s
	}
	ab = 0
	aK = ab
	aL = 102
	aM = at
	aN = ab
	aO = ab
	aP = ab
	aQ = ab
	goto K
P:
	g = 103
	h = d
	i = 0
	goto a
Q:
	q = B
	r = eq
	s = 0
	goto b
R:
	bt = 0
	E = B
	F = bf
	G = d
	H = u
	I = bt
	J = bt
	K = bt
	goto e
aJ:
	q = B
	r = 110
	s = 0
	goto b
i:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		goto g
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = b1 + 1
	goto g
aA:
	bW = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bW != 0 {
		T = t
		b2 = bW
		goto aC
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto i
	}
	eU = m.G25
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = Fn11262(m, bX, eV)
	a = m.M
	if eW != 0 {
		goto aK
	}
	g = 102
	h = d
	i = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
	aY = aX
	goto N
aB:
	if bS <= t {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bU {
		aY = aW
		goto N
	}
	bV = bU
	aX = aW
	goto M
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aD:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aL
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b7, e1)
	a = m.M
	if e2 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	b8 = Fn11238(m, aZ)
	a = m.M
	if b8 == 0 {
		goto P
	}
	w = b8
	goto O
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if b9 == 0 {
		goto aM
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e4 = m.G18
	if ad == e4 {
		goto U
	}
	e5 = m.G17
	if ad == e5 {
		goto U
	}
	e6 = m.G5
	if ad != e6 {
		goto aN
	}
U:
	e7 = m.G18
	cN = base.B2i32(ad == e7)
aO:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if cN == 0 {
		goto aP
	}
	if 1073741823 < ax {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
aQ:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = m.Env.PyObject_VectorcallMethod(m, fA, b+32, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	A = 0
	W = 105
	if e == A {
		g = W
		h = d
		i = A
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = m.G10
	if cR != fB {
		goto aR
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = m.G10
	if ay != fC {
		goto aS
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fD = m.Env.PyFloat_FromDouble(m, base.F64_add(g3, g4))
	a = m.M
	l = fD
c:
	if l == 0 {
		q = e
		r = W
		s = A
		goto b
	}
	dt = l
aT:
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = dt
	bd = gp
aU:
	if 1073741823 < bd {
		al = aE
		goto j
	}
	du = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		al = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = aE
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	if aF == 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto f
	}
	dx = aF
aV:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
f:
	gq = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[400])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dz == 0 {
		goto aW
	}
	gs = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, be, dy)
	a = m.M
	u = gs
aX:
	B = 0
	bf = 109
	if u == B {
		eq = bf
		goto Q
	}
	dA = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[397])))
	bg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[401])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bg, gv)
	a = m.M
	if am == 0 {
		goto aY
	}
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		C = am
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
	C = am
W:
	dE = m.Env.PyObject_IsInstance(m, u, C)
	a = m.M
	if dE != -1 {
		goto aZ
	}
	bh = 0
	E = C
	F = bf
	G = d
	H = u
	I = bh
	J = bh
	K = bh
	goto e
X:
	goto aJ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = T
	goto L
a0:
	bp = 112
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[402])))
	p = Fn11227(m, gR)
	a = m.M
	if p == 0 {
		eq = bp
		goto Q
	}
	gS = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[400])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if eg == 0 {
		goto a1
	}
	gU = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bq, ef)
	a = m.M
	Z = gU
a2:
	if Z == 0 {
		q = B
		r = bp
		s = p
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gX = m.G12
	if gW == gX {
		goto a3
	}
	aI = -2147483645
	D = p
	as = 0
	aJ = aU
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	el = Fn11241(m, D, aJ, aI, 0)
	a = m.M
	Fn11215(m, as)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < em {
		goto Y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = en
	if en != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto Z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	if el != 0 {
		goto a4
	}
	g = bp
	h = d
	i = 0
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto w
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aR = b
	goto m
aa:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = T
	goto L
aM:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if e8&2 == 0 {
		goto a6
	}
	ce = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[397])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[403])))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a0, fa)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		n = ae
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf + 1
	n = ae
ab:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G12
	if fe == ff {
		goto a8
	}
	U = n
	cm = -2147483646
	cn = aU
	y = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotl(g2, int64(32))
	fh = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[404])))
	if z == 0 {
		cw = U
		cx = y
		goto ba
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = co + 1
bb:
	af = m.Env.PyObject_Vectorcall(m, U, cn, cm, z)
	a = m.M
	if y == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	if af != 0 {
		goto bc
	}
	cv = 0
	cw = cv
	cx = cv
ba:
	cy = 0
	bw = 114
	bx = d
	by = cw
	bz = cy
	bA = cy
	bB = cx
	goto r
aN:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if cc <= cd {
		cN = cd
		goto aO
	}
	g = 104
	h = d
	i = cc
	goto a
y:
	g = 114
	h = d
	i = 0
	goto a
a6:
	fi = m.G27
	if av != fi {
		goto bd
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		V = x
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = fj
z:
	if ag != 0 {
		V = ag
		goto ae
	}
	g = 116
	h = d
	i = 0
	goto a
a7:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto be
	}
	fb = m.G22
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cg, fc)
	a = m.M
	if fd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ch = Fn11238(m, a0)
	a = m.M
	if ch == 0 {
		goto y
	}
	n = ch
	goto ab
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci + 1
bf:
	cj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cj {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cj + 1
bg:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	U = a1
	cm = 3
	cn = b + 32
	y = a2
	goto a9
bc:
	cz = Fn11367(m, l0, af, b+60)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if cz == 1 {
		goto bh
	}
	if cz != 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cD
	if cD == 0 {
		ec = a3
		goto aa
	}
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cE {
		goto A
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF
	if cF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aR = b
	goto m
ae:
	ah = 116
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[405])))
	ai = m.Env.PyUnicode_Concat(m, fw, V)
	a = m.M
	if ai != 0 {
		goto bi
	}
	a4 = 0
	bw = ah
	bx = d
	by = a4
	bz = V
	bA = a4
	bB = a4
	goto r
bd:
	fk = m.G26
	if av == fk {
		fl = m.G26
		fm = *(*int32)(unsafe.Add(a, uint32(fl)+44))
		fn = m.T0[fm].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ag = fn
		goto z
	}
	fo = m.G10
	if av == fo {
		fp = m.G10
		fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
		fr = m.T0[fq].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ag = fr
		goto z
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[406])))
	fu = m.Env.PyObject_Format(m, x, ft)
	a = m.M
	ag = fu
	goto z
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		goto ah
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	fx = m.G6
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aj = Fn11241(m, fy, b+36, -2147483647, a5)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	if aj == 0 {
		g = ah
		h = d
		i = a5
		goto a
	}
	ak = 0
	Fn11273(m, aj, ak, ak)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		g = ah
		h = d
		i = ak
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		g = ah
		h = d
		i = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	g = ah
	h = d
	i = ak
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	aE = e
	bd = bc
	goto aU
l:
	dt = f
	goto aT
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
	goto l
aP:
	if 1073741823 < ax {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
bj:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	do = m.Env.PyObject_VectorcallMethod(m, gn, b+32, int32(-2147483647), dn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if do != 0 {
		goto bk
	}
	g = 107
	h = d
	i = 0
	goto a
aR:
	fX = m.G26
	if cR != fX {
		goto bl
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = m.G26
	if a8 != fY {
		goto bm
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(c4) {
		goto bn
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = fZ * (1 - c4&3)
	if c5 != 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c6 <= 1073741823 {
		goto bp
	}
	al = e
	goto j
aS:
	fE = m.G26
	if ay != fE {
		goto bq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cS) {
		goto br
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = fF * (1 - cS&3)
	if cT != 0 {
		goto bs
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU < 1073741824 {
		bb = cU
		goto B
	}
	goto l
bq:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if fI&1 == 0 {
		goto C
	}
	fJ = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+48))
	if cV == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == 0 {
		goto C
	}
	fK = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	l = fK
	goto c
D:
	g5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fH = m.Env.PyFloat_FromDouble(m, base.F64_add(bE, g5))
	a = m.M
	l = fH
	goto c
bs:
	bE = base.F64_convert_i32_s(cT)
	goto D
br:
	eE = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eE, float64(-1)) != 0 {
		bE = eE
		goto D
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		bE = float64(-1)
		goto D
	}
	q = e
	r = W
	s = A
	goto b
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if cX == 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		goto al
	}
	fL = m.G33
	cZ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fL != cZ {
		l = cZ
		goto c
	}
	c0 = 4
	a6 = e + c0
	a7 = f + c0
	fM = m.G33
	c1 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < c1 {
		az = a7
		aA = a6
		goto E
	}
	fN = m.G33
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = c2
	if c2 != 0 {
		az = a7
		aA = a6
		goto E
	}
	fO = m.G33
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
	az = a7
	aA = a6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	fU = m.G15
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+125165, b)
	a = m.M
	q = e
	r = W
	s = A
	goto b
al:
	c3 = 4
	az = f + c3
	aA = e + c3
	goto E
bl:
	gl = m.Env.PyNumber_Add(m, f, e)
	a = m.M
	l = gl
	goto c
F:
	dg = *(*int32)(unsafe.Add(a, uint32(a8)+48))
	if dg == 0 {
		goto am
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto am
	}
	f9 = m.G33
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if f9 != di {
		l = di
		goto c
	}
	dj = 4
	a9 = e + dj
	ba = f + dj
	ga = m.G33
	dk = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < dk {
		aB = ba
		aC = a9
		goto G
	}
	gb = m.G33
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = dl
	if dl != 0 {
		aB = ba
		aC = a9
		goto G
	}
	gc = m.G33
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	aB = ba
	aC = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	gd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(aB)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ge
	gh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	gi = m.G15
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+125165, b+16)
	a = m.M
	q = e
	r = W
	s = A
	goto b
bm:
	f5 = m.G10
	if a8 != f5 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dd) {
		goto bt
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	de = f6 * (1 - dd&3)
	if de != 0 {
		goto bu
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if df <= 1073741823 {
		goto bv
	}
	al = e
	goto j
an:
	f3 = m.G26
	db = *(*int32)(unsafe.Add(a, uint32(f3)+48))
	if db == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc == 0 {
		goto F
	}
	f4 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	l = f4
	goto c
bn:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if f2&1 == 0 {
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if da < 1073741824 {
		bb = da
		goto B
	}
	goto l
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(c7) {
		goto an
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c8 = f0 * (1 - c7&3)
	if c8 != 0 {
		goto bw
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= c9 {
		goto l
	}
	bb = c9
	goto B
bp:
	bc = c6 + 1
	goto aj
bw:
	f1 = m.Env.PyLong_FromSsize_t(m, c8+c5)
	a = m.M
	l = f1
	goto c
H:
	g6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f8 = m.Env.PyFloat_FromDouble(m, base.F64_add(bF, g6))
	a = m.M
	l = f8
	goto c
bu:
	bF = base.F64_convert_i32_s(de)
	goto H
bt:
	eF = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(eF, float64(-1)) != 0 {
		bF = eF
		goto H
	}
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		bF = float64(-1)
		goto H
	}
	q = e
	r = W
	s = A
	goto b
bv:
	bc = df + 1
	goto aj
am:
	dm = 4
	aB = f + dm
	aC = e + dm
	goto G
bk:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = do
	if aD == 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dr {
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ds
	if ds != 0 {
		goto f
	}
	dx = aD
	goto aV
aW:
	gt = m.Env.PyObject_GetAttr(m, be, dy)
	a = m.M
	u = gt
	goto aX
aY:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bx
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dC, gx)
	a = m.M
	if gy == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dD = Fn11238(m, bg)
	a = m.M
	if dD == 0 {
		goto R
	}
	C = dD
	goto W
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto ao
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if dE == 0 {
		goto a0
	}
	dJ = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[397])))
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[403])))
	gA = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bi, gA)
	a = m.M
	if an == 0 {
		goto by
	}
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		k = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dK + 1
	k = an
aq:
	gE = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[400])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dO == 0 {
		goto bz
	}
	gG = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, bj, dN)
	a = m.M
	o = gG
bA:
	aG = 110
	if o != 0 {
		goto bB
	}
	bk = 0
	E = B
	F = aG
	G = d
	H = bk
	I = k
	J = bk
	K = bk
	goto e
by:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bC
	}
	gB = m.G22
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dL, gC)
	a = m.M
	if gD == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dM = Fn11238(m, bi)
	a = m.M
	if dM == 0 {
		goto X
	}
	k = dM
	goto aq
bz:
	gH = m.Env.PyObject_GetAttr(m, bj, dN)
	a = m.M
	o = gH
	goto bA
bB:
	gI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[407])))
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dQ == 0 {
		goto bD
	}
	gK = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, o, dP)
	a = m.M
	X = gK
bE:
	if X != 0 {
		goto bF
	}
	dR = 0
	E = B
	F = aG
	G = d
	H = dR
	I = k
	J = o
	K = dR
	goto e
bD:
	gL = m.Env.PyObject_GetAttr(m, o, dP)
	a = m.M
	X = gL
	goto bE
bF:
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gN = m.G12
	if gM == gN {
		goto bG
	}
	dY = -2147483645
	ao = k
	dZ = aU
	Y = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gP
	d0 = 0
	ap = Fn11241(m, ao, dZ, dY, d0)
	a = m.M
	if Y == d0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	bn = 0
	if ap == bn {
		g = aG
		h = d
		i = bn
		goto a
	}
	d7 = Fn11367(m, l0, ap, b+60)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	if d7 == 1 {
		goto a5
	}
	if d7 != 0 {
		g = aG
		h = d
		i = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ea {
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eb
	if eb != 0 {
		goto k
	}
	ec = bo
	goto aa
bG:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
bI:
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dV + 1
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dY = 4
	ao = bl
	dZ = b + 32
	Y = bm
	goto bH
a1:
	gV = m.Env.PyObject_GetAttr(m, bq, ef)
	a = m.M
	Z = gV
	goto a2
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eh + 1
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei + 1
bL:
	br = 4
	bs = b + 32
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ej {
		aI = br
		D = aq
		as = ar
		aJ = bs
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ek
	if ek != 0 {
		aI = br
		D = aq
		as = ar
		aJ = bs
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aI = br
	D = aq
	as = ar
	aJ = bs
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	Fn11260(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bC = b
	bD = el
	goto J
}
