//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p69"
	"unsafe"
)

func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dj, c, a9, ai, ba, aH, bb, aI, bc, aJ, bd, aK, dk, dl, aL int32
	var be, aM, bf, aN, bg, aj, dm, dn, do, aO, dp, dq, bh, bi, aP, aQ int32
	var dr, aR, aS, v, w, ds, dt, du, dv, bj, H, I, k, bk, dw, dx int32
	var bl, dy, dz, dA, x, bm, dB, dC, bn, dD, dE, dF, r, bo, bp, bq int32
	var br, aT, y, bs, s, bt, bu, bv, bw, z, bx, A, by, bz, bA, bB int32
	var bC, d, bD, bE, bF, dG, dH, bG, dI, dJ, dK, b, dL, bH, dM, dN int32
	var dO, dP, J, aU, bI, bJ, dQ, bK, dR, dS, dT, dU, dV, bL, dW, bM int32
	var dX, K, dY, bN, bO, B, ak, bP, bQ, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, bR, d8, bS, d9, ea, eb, L, aV, bT, bU, ec, bV, ed, ee int32
	var ef, eg, eh, bW, ei, bX, ej, N, ek, bY, C, al, bZ, b0, el, b1 int32
	var em, en, eo, O, aW, b2, b3, ep, b4, eq, er, es, et, eu, b5, ev int32
	var b6, ew, P, ex, b7, b8, D, am, b9, ca, ey, cb, ez, eA, eB, Q int32
	var aX, cc, cd, eC, ce, eD, eE, eF, eG, eH, cf, eI, cg, eJ, R, eK int32
	var ch, aY, ci, cj, aZ, eL, a0, ck, S, cl, T, cm, cn, eM, E, co int32
	var cp, cq, F, cr, cs, ct, i, cu, cv, cw, a1, eN, a2, U, cx, V int32
	var cy, cz, eO, G, cA, cB, cC, an, cD, cE, cF, cG, ao, ap, h, cH int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, cI, cJ, eZ, e0, aq, e1 int32
	var e2, W, cK, cL, cM, e, f, g, cN, cO, X, Y, Z, aa, ab, a3 int32
	var ar, a4, a5, a6, a7, cP, cQ, as, at, au, av, aw, cR, cS, ac, ad int32
	var ae, af, l, n, o, p, cT, cU, ax, ay, az, cV, t, j, u, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, q, aA, c6, c7, aB, c8, c9 int32
	var aC, da, db, ag, aD, e3, e4, e5, aE, dc, dd, aF, de, df, aG, dg int32
	var dh, di, ah int32
	var e6, e7 int64
	_, _, _, _ = do, eT, eY, e5
	a8 = 0
	dj = m.G0
	c = dj - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	a9 = m.G1
	e6 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e7
	if l3 == a8 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
		goto H
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj + 52261
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj + 30796
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aj+124823, c+32)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aF == 0 {
		goto v
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aG == 0 {
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dg {
		goto w
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dh
	if dh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	di = m.G1
	Fn389(m, di+52250, 6344, di+2451)
	a = m.M
	ah = 0
h:
	m.G0 = c + 128
	return ah
f:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aE == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dc {
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dd
	if dd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD + 52261
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aD + 30796
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aD+124823, c+64)
	a = m.M
	goto f
ah:
	ag = w + 2
	goto d
ai:
	ag = w + 3
	goto d
aj:
	ag = l2 + aQ
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+116))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dw = m.G9
	dx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	if bk == dw {
		goto ak
	}
	dy = m.G28
	if bk != dy {
		goto al
	}
ak:
	dz = Fn784(m, k, bl)
	a = m.M
	x = dz
am:
	if x == 0 {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dB = m.G9
	dC = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[3])))
	if bm == dB {
		goto ao
	}
	dD = m.G28
	if bm != dD {
		goto ap
	}
ao:
	dE = Fn784(m, k, bn)
	a = m.M
	r = dE
aq:
	if r != 0 {
		goto ar
	}
	bq = 6353
as:
	br = 0
	e = br
	f = br
	g = bq
a:
	cN = m.G1
	Fn389(m, cN+52250, g, cN+2451)
	a = m.M
	t = e
	j = 0
	u = f
x:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if r == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if t == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if j != 0 {
		goto at
	}
	q = 0
j:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aA == 0 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aB == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aC == 0 {
		ah = q
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		ah = q
		goto h
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		ah = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ah = q
	goto h
L:
	bh = 3
	bi = l2 & bh
	if bi == bh {
		aS = l2
		goto au
	}
	aP = c + 112 + l2<<2
	aQ = 0
av:
	dr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dr == 0 {
		goto aj
	}
	aR = aQ + 1
	if bi^aR != 3 {
		aP = aP + 4
		aQ = aR
		goto av
	}
	aS = l2 + aR
au:
	if uint32(l2) < 3 {
		goto i
	}
	v = c + 112 + aS<<2
	w = aS
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if ds == 0 {
		ag = w
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dt != 0 {
		goto ax
	}
	ag = w + 1
	goto d
ae:
	aO = 0
	dp = m.G1
	dq = Fn526(m, l3, ba, c+96, aO, c+112, l2, ai, dp+52261, aO)
	a = m.M
	if dq < aO {
		goto f
	}
	goto L
H:
	if l2 != 3 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aN
	goto i
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aJ
	aK = 0
	dk = m.G1
	dl = Fn526(m, l3, ba, c+96, aK, c+112, l2, ai, dk+52261, aK)
	a = m.M
	if dl < aK {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto L
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aI
	goto I
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bb + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aH
	goto J
ax:
	du = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if du == 0 {
		goto ah
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dv == 0 {
		goto ai
	}
	bj = w + 4
	if bj != 3 {
		v = v + 16
		w = bj
		goto aw
	}
	goto i
al:
	dA = m.Env.PyObject_GetItem(m, k, bl)
	a = m.M
	x = dA
	goto am
k:
	cV = m.G1
	Fn389(m, cV+52250, az, cV+2451)
	a = m.M
	t = ax
	j = 0
	u = ay
	goto x
c:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		ax = l
		ay = n
		az = o
		goto k
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		ax = l
		ay = n
		az = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = l
	ay = n
	az = o
	goto k
l:
	if af == 0 {
		ax = ac
		ay = ad
		az = ae
		goto k
	}
	l = ac
	n = ad
	o = ae
	p = af
	goto c
M:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cR {
		ac = as
		ad = at
		ae = av
		af = aw
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cS
	if cS != 0 {
		ac = as
		ad = at
		ae = av
		af = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ac = as
	ad = at
	ae = av
	af = aw
	goto l
N:
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cP {
		goto O
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cQ
	if cQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	if a5 == 0 {
		ac = a3
		ad = a4
		ae = a6
		af = a7
		goto l
	}
	as = a3
	at = a4
	au = a5
	av = a6
	aw = a7
	goto M
e:
	a3 = X
	ar = Y
	a4 = Z
	a5 = aa
	a6 = ab
	a7 = 0
	goto N
P:
	cO = 0
	as = 0
	at = cO
	au = s
	av = 6354
	aw = cO
	goto M
m:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cJ
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e0
	aq = 6367
	e1 = m.G25
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	W = Fn400(m, e2, c+100, -2147483647)
	a = m.M
	if W == cJ {
		e = b
		f = d
		g = aq
		goto a
	}
	cK = 0
	Fn402(m, W, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		e = b
		f = d
		g = aq
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	if cM != 0 {
		e = b
		f = d
		g = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = b
	f = d
	g = aq
	goto a
Q:
	l = b
	n = d
	o = 6365
	p = cI
	goto c
R:
	eU = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eU
	eV = m.G1
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, eV+82676, c+16)
	a = m.M
	cI = i
	goto Q
S:
	eP = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	eQ = m.G1
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, eQ+82676, c)
	a = m.M
	e = b
	f = d
	g = 6365
	goto a
b:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		t = b
		j = h
		u = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cH + 1
	t = b
	j = h
	u = d
	goto x
n:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	h = ao
	goto b
o:
	aY = m.Env.PyObject_Size(m, d)
	a = m.M
	if aY != -1 {
		goto aE
	}
	e = b
	f = d
	g = 6364
	goto a
D:
	ey = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[5])))
	if b == cb {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eA = m.G17
	if ez != eA {
		goto aF
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eB != 1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = Q & 32
	cc = int32(uint32(Q)>>2) & 7
	if cc == 1 {
		goto aG
	}
	if cc != 2 {
		goto aH
	}
	if aX == 0 {
		goto aI
	}
	if Q&64 != 0 {
		goto aJ
	}
	cd = 28
aK:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(b+cd))))
	R = eC
p:
	if R == 94 {
		goto o
	}
	goto m
q:
	b8 = 0
	D = Fn592(m, I, d, b8)
	a = m.M
	if D != 0 {
		goto aL
	}
	e = b
	f = d
	g = 6362
	goto a
E:
	el = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[6])))
	if b == b1 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = m.G17
	if em != en {
		goto aM
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eo != 1 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aW = O & 32
	b2 = int32(uint32(O)>>2) & 7
	if b2 == 1 {
		goto aN
	}
	if b2 != 2 {
		goto aO
	}
	if aW == 0 {
		goto aP
	}
	if O&64 != 0 {
		goto aQ
	}
	b3 = 28
aR:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(b+b3))))
	P = ep
r:
	if P == 61 {
		goto q
	}
	goto D
s:
	C = Fn592(m, d, I, 0)
	a = m.M
	if C != 0 {
		goto aS
	}
	e = b
	f = d
	g = 6360
	goto a
F:
	d8 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[7])))
	if b == bS {
		goto s
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ea = m.G17
	if d9 != ea {
		goto aT
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eb != 1 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = L & 32
	bT = int32(uint32(L)>>2) & 7
	if bT == 1 {
		goto aU
	}
	if bT != 2 {
		goto aV
	}
	if aV == 0 {
		goto aW
	}
	if L&64 != 0 {
		goto aX
	}
	bU = 28
aY:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b+bU))))
	N = ec
t:
	if N == 62 {
		goto s
	}
	goto E
an:
	bR = m.G1
	Fn389(m, bR+52250, 6352, bR+2451)
	a = m.M
	q = 0
	goto j
ap:
	dF = m.Env.PyObject_GetItem(m, k, bn)
	a = m.M
	r = dF
	goto aq
aZ:
	aT = 0
	y = m.Env.PyLong_FromSsize_t(m, bp)
	a = m.M
	if y == aT {
		e = aT
		f = aT
		g = bo
		goto a
	}
	bs = 0
	s = Fn628(m, x, y, bs)
	a = m.M
	if s != 0 {
		goto a0
	}
	bt = 0
	X = bs
	Y = y
	Z = bt
	aa = bt
	ab = 6354
	goto e
ar:
	bo = 6354
	bp = m.Env.PyObject_Size(m, I)
	a = m.M
	if bp != -1 {
		goto aZ
	}
	bq = bo
	goto as
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	bw = m.Env.PyObject_Size(m, H)
	a = m.M
	if bw == -1 {
		goto P
	}
	z = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	if z == 0 {
		goto P
	}
	bx = 0
	A = Fn628(m, s, z, bx)
	a = m.M
	if A == 0 {
		X = bx
		Y = z
		Z = 0
		aa = s
		ab = 6354
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	bC = 0
	d = Fn574(m, r, A, bC)
	a = m.M
	if d == 0 {
		l = bC
		n = 0
		o = 6354
		p = A
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dG = m.G9
	dH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[8])))
	if bF == dG {
		goto a1
	}
	dI = m.G28
	if bF != dI {
		goto a2
	}
a1:
	dJ = Fn784(m, k, bG)
	a = m.M
	b = dJ
a3:
	if b != 0 {
		goto a4
	}
	e = 0
	f = d
	g = 6356
	goto a
a2:
	dK = m.Env.PyObject_GetItem(m, k, bG)
	a = m.M
	b = dK
	goto a3
a4:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[9])))
	if b == bH {
		goto G
	}
	dM = m.G5
	if b == dM {
		goto a5
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = m.G17
	if dN != dO {
		goto a6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dP != 1 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = J & 32
	bI = int32(uint32(J)>>2) & 7
	if bI == 1 {
		goto a7
	}
	if bI != 2 {
		goto a8
	}
	if aU == 0 {
		goto a9
	}
	if J&64 != 0 {
		goto ba
	}
	bJ = 28
bb:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+bJ))))
	K = dQ
u:
	if K == 60 {
		goto G
	}
	goto F
a5:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[7])))
	d1 = m.G5
	if d0 == d1 {
		goto s
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[6])))
	d4 = m.G5
	if d3 == d4 {
		goto q
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[5])))
	d7 = m.G5
	if d6 != d7 {
		goto m
	}
	goto o
G:
	bO = 0
	B = Fn592(m, I, H, bO)
	a = m.M
	if B != 0 {
		goto bc
	}
	e = b
	f = d
	g = 6358
	goto a
a6:
	dY = m.Env.PyObject_RichCompare(m, b, bH, int32(2))
	a = m.M
	bN = Fn424(m, dY)
	a = m.M
	if 0 <= bN {
		goto bd
	}
	e = b
	f = d
	g = 6357
	goto a
a8:
	if aU == 0 {
		goto be
	}
	if J&64 != 0 {
		goto bf
	}
	bL = 28
bg:
	bM = b + bL
bh:
	dX = *(*int32)(unsafe.Add(a, uint32(bM)))
	K = dX
	goto u
a9:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	K = dV
	goto u
a7:
	if aU == 0 {
		goto bi
	}
	if J&64 != 0 {
		goto bj
	}
	bK = 28
bk:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+bK))))
	K = dR
	goto u
ba:
	bJ = 20
	goto bb
bi:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	K = dT
	goto u
bj:
	bK = 20
	goto bk
be:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = dW
	goto bh
bf:
	bL = 20
	goto bg
bd:
	if bN == 0 {
		goto F
	}
	goto G
bc:
	ak = Fn592(m, B, d, 0)
	a = m.M
	if ak == 0 {
		X = b
		Y = B
		Z = d
		aa = bO
		ab = 6358
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		h = ak
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ == 0 {
		ao = ak
		ap = B
		goto n
	}
	h = ak
	goto b
aT:
	ek = m.Env.PyObject_RichCompare(m, b, bS, int32(2))
	a = m.M
	bY = Fn424(m, ek)
	a = m.M
	if 0 <= bY {
		goto bl
	}
	e = b
	f = d
	g = 6359
	goto a
aV:
	if aV == 0 {
		goto bm
	}
	if L&64 != 0 {
		goto bn
	}
	bW = 28
bo:
	bX = b + bW
bp:
	ej = *(*int32)(unsafe.Add(a, uint32(bX)))
	N = ej
	goto t
aW:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	N = eh
	goto t
aU:
	if aV == 0 {
		goto bq
	}
	if L&64 != 0 {
		goto br
	}
	bV = 28
bs:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b+bV))))
	N = ed
	goto t
aX:
	bU = 20
	goto aY
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	N = ef
	goto t
br:
	bV = 20
	goto bs
bm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bX = ei
	goto bp
bn:
	bW = 20
	goto bo
bl:
	if bY == 0 {
		goto E
	}
	goto s
aS:
	al = Fn592(m, C, H, 0)
	a = m.M
	if al == 0 {
		l = b
		n = d
		o = 6360
		p = C
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		h = al
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 == 0 {
		ao = al
		ap = C
		goto n
	}
	h = al
	goto b
aM:
	ex = m.Env.PyObject_RichCompare(m, b, b1, int32(2))
	a = m.M
	b7 = Fn424(m, ex)
	a = m.M
	if 0 <= b7 {
		goto bt
	}
	e = b
	f = d
	g = 6361
	goto a
aO:
	if aW == 0 {
		goto bu
	}
	if O&64 != 0 {
		goto bv
	}
	b5 = 28
bw:
	b6 = b + b5
bx:
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	P = ew
	goto r
aP:
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	P = eu
	goto r
aN:
	if aW == 0 {
		goto by
	}
	if O&64 != 0 {
		goto bz
	}
	b4 = 28
bA:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b+b4))))
	P = eq
	goto r
aQ:
	b3 = 20
	goto aR
by:
	er = *(*int32)(unsafe.Add(a, uint32(b)+28))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	P = es
	goto r
bz:
	b4 = 20
	goto bA
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = ev
	goto bx
bv:
	b5 = 20
	goto bw
bt:
	if b7 == 0 {
		goto D
	}
	goto q
aL:
	am = Fn592(m, D, H, 0)
	a = m.M
	if am == 0 {
		X = b
		Y = D
		Z = d
		aa = b8
		ab = 6362
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		h = am
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca == 0 {
		ao = am
		ap = D
		goto n
	}
	h = am
	goto b
aF:
	eK = m.Env.PyObject_RichCompare(m, b, cb, int32(2))
	a = m.M
	ch = Fn424(m, eK)
	a = m.M
	if 0 <= ch {
		goto bB
	}
	e = b
	f = d
	g = 6363
	goto a
aH:
	if aX == 0 {
		goto bC
	}
	if Q&64 != 0 {
		goto bD
	}
	cf = 28
bE:
	cg = b + cf
bF:
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	R = eJ
	goto p
aI:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	R = eH
	goto p
aG:
	if aX == 0 {
		goto bG
	}
	if Q&64 != 0 {
		goto bH
	}
	ce = 28
bI:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b+ce))))
	R = eD
	goto p
aJ:
	cd = 20
	goto aK
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	R = eF
	goto p
bH:
	ce = 20
	goto bI
bC:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = eI
	goto bF
bD:
	cf = 20
	goto bE
bB:
	if ch == 0 {
		goto m
	}
	goto o
aE:
	ci = base.I32_div_s(aY, int32(2))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj)+56))
	if aZ == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if eL == 0 {
		goto S
	}
	a0 = 6365
	ck = ci - base.B2i32(aY < ci<<1)
	S = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if S == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	cl = m.G5
	T = m.Env.PySlice_New(m, cl, S, cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	if T == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	if E == 0 {
		e = b
		f = d
		g = a0
		goto a
	}
	cq = 0
	F = Fn592(m, E, I, cq)
	a = m.M
	if F == cq {
		cI = E
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	ct = 0
	i = Fn592(m, F, H, ct)
	a = m.M
	if i == 0 {
		X = b
		Y = F
		Z = d
		aa = ct
		ab = 6365
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if a1 == 0 {
		goto R
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if eN == 0 {
		goto R
	}
	a2 = 6365
	U = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if U == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	cx = m.G5
	V = m.Env.PySlice_New(m, U, cx, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	if V == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	G = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if G == 0 {
		l = b
		n = d
		o = a2
		p = i
		goto c
	}
	cC = 0
	an = Fn592(m, i, G, cC)
	a = m.M
	if an == 0 {
		a3 = b
		ar = G
		a4 = d
		a5 = cC
		a6 = 6365
		a7 = i
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cF {
		h = an
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cG
	if cG != 0 {
		h = an
		goto b
	}
	ao = an
	ap = G
	goto n
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		q = j
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		q = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = j
	goto j
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, dq, b, c, dr, ds, aT, dt, du, dv, aU, aV, aW, dw, ar, dx int32
	var L, aX, aY, dy, dz, dA, as, at, au, aZ, dB, dC, a0, dD, av, aw int32
	var ax, a1, a2, a3, o, dE, dF, X, ay, a4, a5, a6, a7, D, N, a8 int32
	var a9, ba, v, bb, bc, bd, be, bf, az, dG, bg, bh, w, dH, bi, bj int32
	var dI, dJ, bk, p, dK, bl, bm, x, bn, bo, bp, Y, dL, bq, y, dM int32
	var Z, aA, br, bs, bt, bu, E, O, bv, bw, bx, F, by, bz, bA, bB int32
	var bC, bD, bE, bF, dN, dO, aa, bG, bH, aB, P, f, bI, bJ, dP, aC int32
	var z, dQ, bK, aD, bL, aE, bM, dR, g, h, i, bN, ab, aF, bO, dS int32
	var bP, bQ, A, dT, dU, bR, bS, bT, bU, dV, dW, B, aG, bV, bW, q int32
	var bX, bY, dX, Q, dY, dZ, d0, d1, d2, G, bZ, b0, d3, d4, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, R, ca, aH, cb, cc, ac, d5, d6, cd int32
	var d7, d8, d9, S, T, ce, cf, cg, ch, ci, cj, ck, ea, cl, eb, cm int32
	var ec, ed, j, U, H, r, s, ee, ef, eg, eh, ei, aI, cn, co, ej int32
	var ek, el, em, aJ, I, k, l, cp, ad, cq, cr, cs, ct, ae, cu, cv int32
	var af, cw, cx, cy, ag, cz, cA, cB, ah, cC, cD, cE, ai, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, e, en, cO, eo, cP, ep, eq, er, cQ, es int32
	var et, eu, ev, C, cR, cS, cT, cU, cV, cW, aK, ew, aj, cX, cY, aL int32
	var aM, cZ, c0, t, c1, n, aN, c2, c3, ex, c4, aO, c5, ey, aP, c6 int32
	var ak, c7, c8, ez, c9, aQ, eA, da, eB, eC, u, eD, aR, eE, eF, db int32
	var dc, dd, eG, eH, aS, de, al, df, dg, d, am, dh, di, V, an, dj int32
	var dk, ao, dl, dm, eI, dn, J, W, eJ, do, dp int32
	var ap, aq int64
	_ = dT
	K = 0
	dq = m.G0
	b = dq - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dr {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	default:
		do = b
		dp = K
	}
ai:
	m.G0 = do + 32
	return dp
h:
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+28))
	do = W
	dp = eJ
	goto ai
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1649(m, l0)
	a = m.M
	W = J
	goto h
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eI == 0 {
		J = b
		goto c
	}
	Fn1822(m, 0)
	a = m.M
	dn = m.G1
	Fn1638(m, dn+45698, V, dn+1586)
	a = m.M
	J = b
	goto c
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am == 0 {
		V = d
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dh {
		V = d
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = di
	if di != 0 {
		V = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = d
	goto e
f:
	c0 = 0
	t = m.Env.PyList_New(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	c1 = 156
	if t == c0 {
		d = c1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		c3 = aN
		goto aj
	}
	c2 = aN + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	c3 = c2
aj:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ex < 1 {
		aS = c3
		goto ak
	}
	c4 = 0
	aO = c4
	c5 = c4
al:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ey+aO)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c6 + 1
am:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	if ak == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	ez = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[10])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	da = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if da == 0 {
		goto an
	}
	eB = m.T0[da].(func(*base.Module, int32, int32) int32)(m, aQ, c9)
	a = m.M
	u = eB
ao:
	if u == 0 {
		goto C
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eD <= aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aR + 1
	eE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(eE+aR<<2))) = u
D:
	dd = c5 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dd < eG {
		aO = aO + 4
		c5 = dd
		goto al
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = eH
ak:
	if 1073741823 < aS {
		goto E
	}
	de = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if al == 0 {
		J = b
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		J = b
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg != 0 {
		J = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	J = b
	goto c
F:
	if 1073741823 < aM {
		goto f
	}
	cZ = aM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cZ
	if cZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto f
b:
	if e == 0 {
		goto f
	}
	en = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[11])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	if cP != 0 {
		goto aq
	}
	ep = m.Env.PyObject_Call(m, e, cO, int32(0))
	a = m.M
	C = ep
G:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	cT = 153
	if C == 0 {
		d = cT
		goto a
	}
	cU = Fn1836(m, l0, C, b+28)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if cU == 1 {
		goto ar
	}
	if cU != 0 {
		d = cT
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = ew
	goto F
J:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	e = cM
	goto b
as:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == cy {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == cB {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = U
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	if ai == cF {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto p
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		e = H
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		e = H
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		e = H
		goto b
	}
	cM = H
	cN = s
	goto J
d:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = I
	if ad == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ae = 153
	if l == 0 {
		d = ae
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		d = ae
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = ae
	goto a
t:
	ee = m.G31
	if j == ee {
		goto K
	}
	ef = m.G30
	if j == ef {
		goto K
	}
	eg = m.G5
	if j != eg {
		goto at
	}
K:
	eh = m.G31
	aI = base.B2i32(j == eh)
au:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto L
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if aI < 0 {
		I = U
		k = r
		l = s
		goto d
	}
	if aI != 0 {
		goto as
	}
	ej = m.Env.PyThreadState_Get(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+16))
	el = *(*int32)(unsafe.Add(a, uint32(b)+24))
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1667(m, ej, ek, el, em)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	I = U
	k = r
	l = s
	goto d
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1613(m, d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1613(m, d6)
	a = m.M
	Fn1613(m, ac)
	a = m.M
	cd = m.G1
	Fn1638(m, cd+45667, 154, cd+1586)
	a = m.M
	Fn1823(m, l1, b+16, b+24, b+20)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	S = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if S == 0 {
		I = g
		k = h
		l = i
		goto d
	}
	T = Fn1676(m, f, S)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
N:
	if T == 0 {
		I = g
		k = h
		l = i
		goto d
	}
	ci = Fn1836(m, l0, T, b+28)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if ci == 1 {
		goto av
	}
	if ci != 0 {
		I = g
		k = h
		l = i
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	j = ea
	U = g
	H = cl
	r = h
	s = i
	goto t
u:
	ca = m.G1
	Fn1638(m, ca+33225, 154, ca+1586)
	a = m.M
	aH = 0
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		ac = aH
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		ac = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ac = aH
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + 1
ax:
	dX = m.G2
	Q = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	G = Fn1821(m, dY, dX+860, dZ, q, d0, d1, d2)
	a = m.M
	if G == 0 {
		R = q
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d4 = m.Env.PyList_Extend(m, d3, G)
	a = m.M
	if d4 == -1 {
		ac = G
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if h == b3 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if i == 0 {
		e = f
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		e = f
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 == 0 {
		cM = f
		cN = i
		goto J
	}
	e = f
	goto b
g:
	aG = 153
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		d = aG
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		d = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = aG
	goto a
ay:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	B = p
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aC = dP
az:
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	if z == 0 {
		goto aA
	}
	dQ = m.G5
	if z != dQ {
		goto aB
	}
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bK != 0 {
		aC = bK
		goto az
	}
	aD = 0
	g = aD
	h = aD
	i = aD
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[17])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[18])))
	if bO < 1 {
		goto T
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dS != 32 {
		goto T
	}
	bP = m.G1
	bQ = bO + -1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18]))) = bQ
	A = *(*int32)(unsafe.Add(a, uint32(bP+929412+bQ<<2)+1284))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(A))) = aq
	dT = m.Env.PyObject_Init(m, A, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	q = A
	goto P
U:
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dF = m.G43
	if dE == dF {
		goto aD
	}
	D = 0
	N = o
	a8 = b + 8
	a9 = -2147483648
aE:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	v = Fn1636(m, N, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if D == ba {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto V
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	az = 153
	if v == bf {
		d = az
		goto a
	}
	dG = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[19])))
	w = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if w == 0 {
		goto aF
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+136))
	if bi != 0 {
		goto aG
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		p = w
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
	p = w
W:
	dK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[20])))
	x = m.Env.X_PyType_Lookup(m, bl, bm)
	a = m.M
	if x == 0 {
		goto ay
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+136))
	if bo != 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bq = bn
	y = x
aJ:
	dM = m.G43
	if bq == dM {
		goto aK
	}
	E = 0
	O = y
	bv = -2147483648
	bw = b + 8
aL:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = Fn1636(m, O, bw, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if E == bx {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto X
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	if F == bC {
		B = p
		goto g
	}
	bD = Fn1836(m, l0, F, b+28)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto Y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bD == 1 {
		goto aM
	}
	if bD != 0 {
		B = p
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = dN
	P = dO
	f = p
	goto x
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto aN
	}
	d = 153
	goto a
ag:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	av = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ap
	ax = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dD
	if l2 == 0 {
		I = av
		k = aw
		l = ax
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a1 {
		j = l2
		U = av
		H = a0
		r = aw
		s = ax
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 + 1
	j = l2
	U = av
	H = a0
	r = aw
	s = ax
	goto t
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	if l2 == 0 {
		B = at
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aZ {
		aB = l2
		P = au
		f = at
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ + 1
	aB = l2
	P = au
	f = at
	goto x
ae:
	ds = m.G5
	if l2 == ds {
		goto aO
	}
	aT = 141
	if l2 == 0 {
		d = aT
		goto a
	}
	dt = m.G1
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+79133)
	a = m.M
	d = aT
	goto a
aO:
	aU = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aU == 0 {
		V = 152
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[21])))
	ar = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[22])))
	dx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dw, ar, dx)
	a = m.M
	if L == aV {
		goto aP
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	o = L
	goto U
aP:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto Z
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, aY, dz)
	a = m.M
	if dA != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 153
	goto a
Z:
	as = Fn1641(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	if as != 0 {
		o = as
		goto U
	}
	d = 153
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3
	aL = l2
	aM = a3
	goto F
aD:
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a4 + 1
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto aa
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	D = ay
	N = X
	a8 = b + 4
	a9 = 1
	goto aE
aG:
	bk = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, w, v, bg)
	a = m.M
	if bk == 0 {
		d = az
		goto a
	}
	p = bk
	goto W
aF:
	dI = m.G4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetObject(m, dJ, bh)
	a = m.M
	d = az
	goto a
aH:
	Y = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, x, v, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if Y == 0 {
		B = p
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bq = dL
	y = Y
	goto aJ
aK:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aU:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bs + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto ab
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	E = aA
	O = Z
	bv = 1
	bw = b + 4
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = b
	goto h
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bL + 1
aW:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
aX:
	dR = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	g = z
	h = aE
	i = dR
	goto aC
T:
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	bR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if bR != 0 {
		q = bR
		goto P
	}
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		R = bS
		goto u
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	R = bU
	goto u
av:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eb
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cm
	ec = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	ed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	W = b
	goto h
at:
	ei = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aI = ei
	goto au
aq:
	eq = m.G1
	er = m.Env.Py_EnterRecursiveCall(m, eq+19531)
	a = m.M
	if er != 0 {
		goto ac
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, e, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		C = cQ
		goto G
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es != 0 {
		goto ac
	}
	et = m.G1
	eu = m.G12
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	m.Env.PyErr_SetString(m, ev, et+56327)
	a = m.M
ac:
	C = 0
	goto G
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	W = b
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	d = c1
	goto a
an:
	eC = m.Env.PyObject_GetAttr(m, aQ, c9)
	a = m.M
	u = eC
	goto ao
ap:
	eF = m.Env.PyList_Append(m, t, u)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	if eF != 0 {
		goto C
	}
	goto D
	goto D
}
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, dr, b, g, ds, dt, au, aS, du, dv, dw, aT, dx, av, dy, N int32
	var aU, aV, dz, dA, dB, aW, k, dC, dD, aw, ax, aX, aY, aZ, a0, a1 int32
	var A, a2, H, dE, dF, O, a3, dG, a4, a5, ay, a6, a7, a8, a9, ba int32
	var P, bb, bc, dH, bd, be, B, dI, bf, bg, dJ, dK, bh, c, bi, dL int32
	var bj, bk, C, az, bl, bm, aA, dM, aB, s, dN, Y, aC, bn, bo, bp int32
	var bq, Q, br, bs, bt, bu, Z, aa, bv, bw, bx, by, bz, bA, aD, bB int32
	var bC, dO, aE, D, dP, bD, aF, bE, aG, bF, dQ, d, e, f, bG, dR int32
	var aH, dS, R, bH, bI, dT, dU, dV, bJ, l, dW, bK, dX, bL, dY, dZ int32
	var i, bM, bN, d0, bO, aI, d1, bP, d2, d3, n, d4, bQ, d5, bR, d6 int32
	var d7, o, bS, bT, d8, bU, aJ, d9, bV, ea, eb, p, bW, ec, ed, ab int32
	var aK, bX, bY, bZ, b0, S, b1, E, b2, ee, t, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, u, cg, ch, ci, cj, aL, ck, cl int32
	var ac, cm, cn, co, cp, cq, cr, cs, ct, aM, ad, cu, cv, ef, eg, aN int32
	var aO, cw, cx, T, U, v, V, cy, cz, cA, cB, cC, cD, eh, cE, ei int32
	var cF, ej, ek, el, cG, em, en, eo, ep, I, cH, cI, cJ, cK, ae, af int32
	var ag, ah, ai, aj, ak, al, am, cL, w, q, J, j, r, x, an, cM int32
	var cN, cO, cP, cQ, cR, cS, ao, cT, cU, cV, eq, er, es, K, et, cW int32
	var eu, ev, ew, cX, ex, ey, ez, eA, h, cY, cZ, c0, c1, eB, eC, eD int32
	var eE, eF, aP, c2, c3, eG, eH, eI, eJ, aQ, c4, ap, c5, c6, c7, c8 int32
	var W, aq, c9, da, eK, aR, eL, eM, db, dc, eN, dd, F, G, X, y int32
	var z, ar, de, df, dg, dh, di, dj, as, dk, dl, at, dm, dn, eO, do int32
	var eP, dp int32
	var dq int64
	L = 0
	dr = m.G0
	b = dr - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ds {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		dp = L
	}
al:
	m.G0 = b + 32
	return dp
D:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dp = eP
	goto al
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto D
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	if y == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto k
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as == 0 {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dk {
		goto l
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dl
	if dl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if at == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eO == 0 {
		goto f
	}
	Fn2890(m, 0)
	a = m.M
	do = m.G1
	Fn2382(m, do+73993, X, do+2328)
	a = m.M
	goto f
a:
	X = F
	y = 0
	z = G
	goto b
c:
	dd = 0
	X = 118
	y = dd
	z = dd
	goto b
d:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		goto f
	}
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN))) = dc + 1
	goto f
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if w == cO {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	cV = m.G1
	Fn2382(m, cV+73921, 119, cV+2328)
	a = m.M
	Fn2892(m, l1, b+24, b+20, b+16)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	es = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = es
	K = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if K == 0 {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(et)+64))
	if cW != 0 {
		goto am
	}
	eu = m.Env.PyObject_Call(m, j, K, int32(0))
	a = m.M
	h = eu
E:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if h == 0 {
		goto r
	}
	eB = m.G31
	if h == eB {
		goto H
	}
	eC = m.G30
	if h == eC {
		goto H
	}
	eD = m.G5
	if h != eD {
		goto an
	}
H:
	eE = m.G31
	aP = base.B2i32(h == eE)
ao:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if aP < 0 {
		goto r
	}
	if aP != 0 {
		goto ap
	}
	eG = m.Env.PyThreadState_Get(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2412(m, eG, eH, eI, eJ)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
r:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	if ap == 0 {
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c8
	if c8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	W = 0
	aq = 118
	if r == W {
		F = aq
		G = W
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		F = aq
		G = W
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		F = aq
		G = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	X = aq
	y = 0
	z = W
	goto b
g:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	w = ai
	q = aj
	J = ak
	j = al
	r = am
	x = cL
	goto e
h:
	ai = 0
	aj = ae
	ak = af
	al = ag
	am = ah
	goto g
J:
	if T == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if V == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if v == 0 {
		goto d
	}
	eh = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[23])))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ei)+64))
	if cF != 0 {
		goto aq
	}
	ej = m.Env.PyObject_Call(m, v, cE, int32(0))
	a = m.M
	I = ej
K:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if I == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
x:
	aN = 0
	aO = 118
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		F = aO
		G = aN
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		F = aO
		G = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = aO
	y = 0
	z = aN
	goto b
ar:
	ef = m.G4
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, bk)
	a = m.M
	goto x
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		w = p
		q = d
		J = e
		j = c
		r = f
		x = ad
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		w = p
		q = d
		J = e
		j = c
		r = f
		x = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = p
	q = d
	J = e
	j = c
	r = f
	x = ad
	goto e
as:
	if u == 0 {
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	w = aM
	q = d
	J = e
	j = c
	r = f
	x = aM
	goto e
ak:
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = dq
	cq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = dq
	if l2 == 0 {
		ae = co
		af = cr
		ag = cp
		ah = cq
		goto h
	}
	T = co
	U = cr
	v = cp
	V = cq
	goto J
aj:
	dt = m.G5
	if l2 == dt {
		goto at
	}
	au = 0
	aS = 117
	if l2 == au {
		F = aS
		G = au
		goto a
	}
	du = m.G1
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetString(m, dw, du+79133)
	a = m.M
	F = aS
	G = au
	goto a
at:
	aT = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
	av = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	dy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dx, av, dy)
	a = m.M
	if N == 0 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		k = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
	k = N
N:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dD = m.G43
	if dC == dD {
		goto av
	}
	a1 = b + 8
	A = 0
	a2 = -2147483648
	H = k
aw:
	dE = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	dF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	if O != 0 {
		goto ax
	}
	bb = A
	bc = H
ay:
	X = 118
	y = bb
	z = bc
	goto b
au:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto az
	}
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, aV, dA)
	a = m.M
	if dB == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aW = Fn2385(m, av)
	a = m.M
	if aW == 0 {
		goto c
	}
	k = aW
	goto N
av:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
aB:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	a1 = b + 4
	A = ax
	a2 = 1
	H = aw
	goto aw
aC:
	dH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[27])))
	B = m.Env.X_PyType_Lookup(m, bd, be)
	a = m.M
	if B == 0 {
		goto aD
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dI)+136))
	if bf != 0 {
		goto aE
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		c = B
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bg + 1
	c = B
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	dL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[28])))
	C = m.Env.X_PyType_Lookup(m, bj, bk)
	a = m.M
	if C == bi {
		goto ar
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(az)+136))
	if bl != 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		aB = az
		s = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bm + 1
	aB = az
	s = C
Q:
	dN = m.G43
	if aB == dN {
		goto aG
	}
	Q = s
	br = b + 8
	bs = 0
	bt = -2147483648
aH:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	Z = Fn2378(m, Q, br, bt)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == bu {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	if Z == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = dO
aI:
	D = *(*int32)(unsafe.Add(a, uint32(aE)))
	if D == 0 {
		goto aJ
	}
	dP = m.G5
	if D != dP {
		goto aK
	}
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bD != 0 {
		aE = bD
		goto aI
	}
	aF = 0
	d = aF
	e = aF
	f = aF
aL:
	bG = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[24])))
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[29])))
	dS = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aH, dS)
	a = m.M
	if R == 0 {
		goto aM
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		l = R
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH + 1
	l = R
U:
	dW = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[30])))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bL == 0 {
		goto aN
	}
	dY = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	i = dY
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		ai = l
		aj = d
		ak = e
		al = c
		am = f
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	d0 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[31])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bP == 0 {
		goto aP
	}
	d2 = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aI, bO)
	a = m.M
	n = d2
aQ:
	if n == 0 {
		ae = d
		af = e
		ag = c
		ah = f
		goto h
	}
	d4 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[32])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bR == 0 {
		goto aR
	}
	d6 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, n, bQ)
	a = m.M
	o = d6
aS:
	if o == 0 {
		ai = n
		aj = d
		ak = e
		al = c
		am = f
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	d8 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[33])))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bV == 0 {
		goto aT
	}
	ea = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aJ, bU)
	a = m.M
	p = ea
aU:
	bW = 0
	if p == bW {
		ad = bW
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = m.G43
	if ec == ed {
		goto aV
	}
	S = i
	b1 = b + 8
	E = 0
	b2 = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ee = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t == 0 {
		ad = E
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b3 + 1
aX:
	b4 = m.Env.PyObject_Vectorcall(m, S, b1, b2, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	if E == 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto aa
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b4 == cf {
		goto as
	}
	cg = Fn2889(m, l0, u, b+28)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto ab
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cj
	if cg == 1 {
		goto aY
	}
	if cg != 0 {
		ai = cj
		aj = d
		ak = e
		al = c
		am = f
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	T = d
	U = e
	v = c
	V = f
	goto J
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a3 + 1
aZ:
	dG = m.Env.PyObject_Vectorcall(m, H, a1, a2, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	if A == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto ad
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7
	if a7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto ae
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 0 {
		goto aC
	}
	bb = 0
	bc = a8
	goto ay
aE:
	bh = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, B, P, bd)
	a = m.M
	if bh == 0 {
		goto c
	}
	c = bh
	goto P
aD:
	dJ = m.G4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetObject(m, dK, be)
	a = m.M
	goto c
aF:
	aA = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, C, P, bj)
	a = m.M
	if aA == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = dM
	s = aA
	goto Q
aG:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto af
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	Q = aC
	br = b + 4
	bs = Y
	bt = 1
	goto aH
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bE + 1
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bF + 1
a3:
	dQ = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	d = aG
	e = D
	f = dQ
	goto aL
aM:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a4
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bI, dU)
	a = m.M
	if dV == 0 {
		ae = d
		af = e
		ag = c
		ah = f
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bJ = Fn2385(m, aH)
	a = m.M
	if bJ == 0 {
		ae = d
		af = e
		ag = c
		ah = f
		goto h
	}
	l = bJ
	goto U
aN:
	dZ = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	i = dZ
	goto aO
aP:
	d3 = m.Env.PyObject_GetAttr(m, aI, bO)
	a = m.M
	n = d3
	goto aQ
aR:
	d7 = m.Env.PyObject_GetAttr(m, n, bQ)
	a = m.M
	o = d7
	goto aS
aT:
	eb = m.Env.PyObject_GetAttr(m, aJ, bU)
	a = m.M
	p = eb
	goto aU
aV:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto ag
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	S = ab
	b1 = b + 4
	E = aK
	b2 = 2
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto D
aq:
	ek = m.G1
	el = m.Env.Py_EnterRecursiveCall(m, ek+19531)
	a = m.M
	if el != 0 {
		goto ah
	}
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, v, cE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG != 0 {
		I = cG
		goto K
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto ah
	}
	en = m.G1
	eo = m.G12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+56327)
	a = m.M
ah:
	I = 0
	goto K
ap:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2287(m, eK)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2287(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2287(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn2896(m, l1, q, J, r)
	a = m.M
	goto d
am:
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+19531)
	a = m.M
	if ew != 0 {
		goto ai
	}
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, j, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cX != 0 {
		h = cX
		goto E
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex != 0 {
		goto ai
	}
	ey = m.G1
	ez = m.G12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+56327)
	a = m.M
ai:
	h = 0
	goto E
an:
	eF = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aP = eF
	goto ao
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, aU, aV, P, aW, aX, aY, aZ, Q, c, R, a0, d, a1, a2 int32
	var a3, a4, S, a5, T, z, U, A, B, V, W, C, X, a6, i, Y int32
	var D, E, Z, a7, aa, F, f, a8, a9, ba, r, G, ab, H, ac, bb int32
	var ad, I, ae, bc, af, j, J, bd, K, be, ag, ah, ai, s, aj, ak int32
	var bf, al, bg, am, bh, bi, bj, an, bk, bl, bm, k, ao, ap, bn, aq int32
	var ar, as, t, at, au, g, av, aw, bo, L, u, ax, ay, bp, bq, l int32
	var az, aA, aB, aC, aD, aE, br, aF, bs, bt, bu, bv, bw, v, bx, N int32
	var aG, aH, by, bz, bA, bB, w, aI, aJ, bC, bD, bE, bF, aK, aL, bG int32
	var O, h, n, aM, aN, aO, bH, bI, bJ, bK, bL, bM, bN, bO, o, p int32
	var x, bP, y, aP, aQ, q, aR, aS, e int32
	_, _, _, _ = bm, bq, bL, bP
	aT = m.G0
	b = aT - 64
	m.G0 = b
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aV)
	if aU == 0 {
		goto y
	}
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aW {
		goto z
	}
	Q = 62585
A:
	m.Env.PyErr_SetString(m, aZ, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	a0 = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l1 == d {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a3&64 == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if -1 < S {
		goto o
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a5&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	be = Fn5284(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= be {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aR = Fn5273(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aR != 1 {
		goto H
	}
	e = aS
	goto b
z:
	Q = 62613
	goto A
g:
	br = m.G5
	if l3 == br {
		v = 0
		goto j
	}
	aF = 0
	if l3 == aF {
		v = aF
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bt = m.G26
	if bs == bt {
		v = l3
		goto j
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+78761)
	a = m.M
	goto a
G:
	bf = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	if al != bg {
		goto I
	}
	am = Fn5278(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bo)
	e = g
	goto b
h:
	bd = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bd
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a6 = m.G14
	i = base.B2i32(d == a6)
	goto c
K:
	E = d + 16
	Z = D
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a7 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	if -1 < a9 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ba&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bc = m.G14
	if f == bc {
		j = r
		goto e
	}
	goto d
W:
	Fn5274(m, l0)
	a = m.M
	goto g
I:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	if al == bi {
		bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5278(m, bj, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	bm = m.Env.PyObject_GetOptionalAttr(m, c, bl, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	as = 0
	t = Fn5244(m, k, b+32|4, ar+base.B2i32(l3 != as)|-2147483648, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		g = t
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = Fn5285(m, bp, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = 0
	aA = Fn5273(m, l0, l, b+60, az)
	a = m.M
	if l == az {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 1 {
		e = aE
		goto b
	}
	Fn5276(m, aA, aE, 0)
	a = m.M
	e = aD
	goto b
j:
	bx = m.G5
	if l2 == bx {
		goto aa
	}
	N = l2
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if aH&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aG
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bP = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aH {
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bB&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aI&1073741824 == 0 {
		aK = aI
		goto v
	}
	aJ = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aJ
	x = l1
	goto m
ad:
	by = m.G1
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+70582)
	a = m.M
	goto a
u:
	bM = m.G1
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+50422)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if bH&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aK&67108864 == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aL {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	h = l2
	goto n
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	aK = bF
	goto v
ag:
	bD = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bD
	goto x
ah:
	bC = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bC + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aJ
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bG = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bG
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	bI = m.G1
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, bI+115525, b)
	a = m.M
	y = n
	goto af
H:
	Fn5276(m, aR, aS, 0)
	a = m.M
	e = q
	goto b
}
func Fn7749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c8, b, g, c9, da, aR, db, dc, dd, de, q, df, s, aS, dg int32
	var aq, dh, aT, r, di, dj, dk, dl, dm, Z, aU, aV, dn, H, ar, aW int32
	var as, aX, aY, aZ, a0, I, a1, at, au, av, do, dp, aw, a2, dq, dr int32
	var J, a3, a4, a5, a6, ds, dt, K, a7, aa, a8, du, a9, ax, dv, ba int32
	var dw, dx, j, dy, dz, dA, dB, bb, bc, bd, be, bf, ab, dC, dD, L int32
	var ay, bg, bh, dE, bi, az, dF, bj, dG, dH, k, dI, dJ, dK, dL, bk int32
	var bl, bm, bn, bo, N, dM, ac, dN, bp, dO, dP, o, O, bq, aA, dQ int32
	var dR, br, P, dS, Q, bs, bt, bu, bv, dT, bw, bx, by, dU, bz, aB int32
	var dV, bA, dW, dX, p, bB, aC, dY, dZ, bC, bD, R, bE, d0, d1, bF int32
	var bG, bH, bI, aD, bJ, d2, bK, d3, bL, d4, d5, t, bM, d6, aE, d7 int32
	var S, bN, bO, d8, d9, ea, bP, u, bQ, bR, bS, bT, bU, eb, bV, aF int32
	var ec, bW, ed, ee, l, aG, bX, ef, eg, eh, T, bY, aH, bZ, b0, b1 int32
	var b2, b3, b4, ad, b5, b6, ei, ej, ek, el, em, b7, b8, en, eo, ep int32
	var eq, er, aI, aJ, aK, i, ae, aL, es, b9, aM, et, ca, eu, ev, n int32
	var aN, cb, cc, ew, ex, U, cd, aO, ce, cf, cg, ch, ci, cj, ck, ey int32
	var af, cl, cm, ag, cn, co, ez, eA, eB, eC, cp, cq, cr, cs, ct, cu int32
	var eD, eE, eF, cv, cw, x, eG, cx, cy, cz, eH, cA, aP, eI, cB, eJ int32
	var eK, h, cC, cD, cE, eL, eM, eN, cF, cG, V, cH, eO, eP, ah, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, eQ, eR, eS, cS, ai, cT, eT int32
	var eU, eV, cU, eW, cV, y, z, A, B, W, C, D, cW, cX, cY, cZ int32
	var E, F, aj, ak, al, am, an, c0, c1, c2, eX, eY, ao, eZ, e0, X int32
	var aQ, c3, c4, c, e, d, f, e1, c5, v, w, ap, e2, c6, c7 int32
	var G float64
	_, _, _, _, _, _ = em, er, eF, eN, eS, eV
	Y = 0
	c8 = m.G0
	b = c8 - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c9 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
		c6 = b
		c7 = Y
	}
Z:
	m.G0 = c6 + 96
	return c7
i:
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	c6 = ap
	c7 = e2
	goto Z
c:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	Fn7624(m, v)
	a = m.M
	ap = w
	goto i
a:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if e1 == 0 {
		v = c
		w = d
		goto c
	}
	c5 = m.G1
	Fn7742(m)
	a = m.M
	Fn7613(m, c5+70083, f, c5+2708)
	a = m.M
	v = c
	w = d
	goto c
e:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eY
	ao = 69
	eZ = m.G25
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	X = Fn7610(m, e0, b+88, -2147483647)
	a = m.M
	if X == c2 {
		c = l0
		e = l1
		d = b
		f = ao
		goto a
	}
	aQ = 0
	Fn7645(m, X, aQ, aQ, aQ)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		c = l0
		e = l1
		d = b
		f = ao
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		c = l0
		e = l1
		d = b
		f = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = l0
	e = l1
	d = b
	f = ao
	goto a
t:
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c0 {
		c = aj
		e = ak
		d = am
		f = an
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c1
	if c1 != 0 {
		c = aj
		e = ak
		d = am
		f = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = aj
	e = ak
	d = am
	f = an
	goto a
f:
	if E == 0 {
		c = l0
		e = l1
		d = b
		f = F
		goto a
	}
	aj = l0
	ak = l1
	al = E
	am = b
	an = F
	goto t
j:
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if D == 0 {
		E = B
		F = C
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		E = B
		F = C
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		E = B
		F = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
	F = C
	goto f
d:
	B = 0
	W = y
	C = z
	D = A
	goto j
v:
	y = t
	z = 78
	A = 0
	goto d
k:
	i = aI
	ae = aJ
	aL = aK
l:
	switch ae {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	if ag == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ez = m.G31
	if i == ez {
		goto w
	}
	eA = m.G30
	if i == eA {
		goto w
	}
	eB = m.G5
	if i != eB {
		goto ac
	}
w:
	eC = m.G31
	cq = base.B2i32(i == eC)
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if cq == 0 {
		goto ae
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ct != 0 {
		goto af
	}
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu + 59025
	eD = m.G27
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cu+11197, b)
	a = m.M
	c = l0
	e = l1
	d = b
	f = 87
	goto a
b:
	du = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[39])))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if ba == 0 {
		goto ag
	}
	dw = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ax, a9)
	a = m.M
	j = dw
ah:
	if j != 0 {
		goto ai
	}
	c = l0
	e = l1
	d = b
	f = 71
	goto a
y:
	if a8 != 0 {
		goto e
	}
	goto b
g:
	a8 = int32(uint32(aa) >> 31)
	goto y
n:
	if K == 0 {
		goto b
	}
	if H&2 != 0 {
		goto aj
	}
	a7 = K
ak:
	aa = a7
	goto g
al:
	aI = l2
	aJ = 2
	aK = Y
	goto k
am:
	ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = ds - dt
	goto n
Y:
	if l2 != 0 {
		goto an
	}
	c = l0
	e = l1
	d = b
	f = 84
	goto a
X:
	if l2 != 0 {
		goto ao
	}
	c = l0
	e = l1
	d = b
	f = 79
	goto a
W:
	da = m.G5
	if l2 == da {
		goto ap
	}
	aR = 67
	if l2 == 0 {
		c = l0
		e = l1
		d = b
		f = aR
		goto a
	}
	db = m.G1
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+79133)
	a = m.M
	c = l0
	e = l1
	d = b
	f = aR
	goto a
ap:
	de = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[40])))
	df = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == df {
		goto z
	}
	if s == q {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dg = m.G35
	if aS != dg {
		goto aq
	}
	G = *(*float64)(unsafe.Add(a, uint32(s)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 15 < uint32(aq) {
		goto ar
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.F64_lt(G, base.F64_convert_i32_s(dh*(1-aq&3))) == 0 {
		goto b
	}
	goto e
h:
	if 0 <= J {
		a8 = J
		goto y
	}
	c = l0
	e = l1
	d = b
	f = 68
	goto a
z:
	dq = m.Env.PyObject_RichCompare(m, s, q, int32(0))
	a = m.M
	dr = Fn7605(m, dq)
	a = m.M
	J = dr
	goto h
aq:
	dn = m.G36
	if aS != dn {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H != ar {
		goto as
	}
	I = int32(uint32(H) >> 3)
at:
	if I == 0 {
		goto b
	}
	if I == 1 {
		goto am
	}
	a1 = I<<2 + 8
	at = I
	au = s + a1
	av = q + a1
au:
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = do - dp
	if uint32(at) < 2 {
		K = aw
		goto n
	}
	a2 = -4
	if aw == 0 {
		at = at + -1
		au = au + a2
		av = av + a2
		goto au
	}
	K = aw
	goto n
ar:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto av
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto e
	}
	goto b
av:
	aT = aq & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aw
	}
	if 1 < uint32(aT) {
		goto b
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto e
	}
ax:
	r = m.Env.PyObject_RichCompare(m, s, q, int32(0))
	a = m.M
	if r != 0 {
		goto ay
	}
	c = l0
	e = l1
	d = b
	f = 68
	goto a
aw:
	if aT == 0 {
		goto e
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ax
ay:
	di = m.G31
	if r == di {
		goto A
	}
	dj = m.G30
	if r == dj {
		goto A
	}
	dk = m.G5
	if r != dk {
		goto az
	}
A:
	dl = m.G31
	Z = base.B2i32(r == dl)
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		J = Z
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		J = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = Z
	goto h
az:
	dm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	Z = dm
	goto aA
as:
	aW = 3
	as = H & aW
	aX = ar & aW
	if !(uint32(as) <= uint32(aX)) {
		aa = -1
		goto g
	}
	if !(uint32(aX) <= uint32(as)) {
		aa = 1
		goto g
	}
	aY = 3
	aZ = int32(uint32(H) >> (uint(aY) % 32))
	a0 = (aZ - int32(uint32(ar)>>(uint(aY)%32))) * (1 - as)
	if a0 != 0 {
		aa = a0
		goto g
	}
	I = aZ
	goto at
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	v = l0
	w = b
	goto c
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		goto al
	}
	a5 = 1
	a6 = a4 + a5
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	aI = l2
	aJ = a5
	aK = a6
	goto k
aj:
	a7 = 0 - K
	goto ak
ag:
	dx = m.Env.PyObject_GetAttr(m, ax, a9)
	a = m.M
	j = dx
	goto ah
ai:
	dy = m.G31
	if j == dy {
		goto B
	}
	dz = m.G30
	if j == dz {
		goto B
	}
	dA = m.G5
	if j != dA {
		goto aC
	}
B:
	dB = m.G31
	bd = base.B2i32(j == dB)
aD:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if bd == 0 {
		goto aE
	}
	ab = 72
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[41])))
	L = Fn7604(m, dD)
	a = m.M
	if L == 0 {
		c = l0
		e = l1
		d = b
		f = ab
		goto a
	}
	ay = 0
	Fn7645(m, L, ay, ay, ay)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		c = l0
		e = l1
		d = b
		f = ab
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		c = l0
		e = l1
		d = b
		f = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = l0
	e = l1
	d = b
	f = ab
	goto a
aC:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bb <= bc {
		bd = bc
		goto aD
	}
	y = j
	z = 71
	A = bb
	goto d
aE:
	dE = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[42])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bj == 0 {
		goto aF
	}
	dG = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, az, bi)
	a = m.M
	k = dG
aG:
	if k != 0 {
		goto aH
	}
	c = l0
	e = l1
	d = b
	f = 74
	goto a
aF:
	dH = m.Env.PyObject_GetAttr(m, az, bi)
	a = m.M
	k = dH
	goto aG
aH:
	dI = m.G31
	if k == dI {
		goto D
	}
	dJ = m.G30
	if k == dJ {
		goto D
	}
	dK = m.G5
	if k != dK {
		goto aI
	}
D:
	dL = m.G31
	bm = base.B2i32(k == dL)
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bm == 0 {
		goto aK
	}
	dN = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[42])))
	if ac == 0 {
		goto aL
	}
	dO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, N, bp)
	a = m.M
	o = dO
aM:
	O = 75
	if o == 0 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if aA == 0 {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dQ == 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = m.G5
	P = m.Env.PySlice_New(m, br, dR, br)
	a = m.M
	if P == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Q = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, o, P)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if Q == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	dT = m.G37
	bw = Fn7610(m, dT, b+88, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	if bw == 0 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bw
	dU = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[42])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bA == 0 {
		goto aN
	}
	dW = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aB, bz)
	a = m.M
	p = dW
aO:
	if p != 0 {
		goto aP
	}
	c = l0
	e = l1
	d = b
	f = 76
	goto a
aI:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aJ
	}
	y = k
	z = 74
	A = bk
	goto d
aQ:
	aI = u
	aJ = 0
	aK = Y
	goto k
J:
	en = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = en
	eo = m.G1
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, eo+50570, b+80)
	a = m.M
	y = p
	z = 76
	A = 0
	goto d
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		c = l0
		e = l1
		d = b
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = l0
	e = l1
	d = b
	f = O
	goto a
F:
	ei = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = m.G1
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ej+82676, b+64)
	a = m.M
	goto o
aK:
	d3 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[43])))
	if ac == 0 {
		goto aR
	}
	d4 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, N, bL)
	a = m.M
	t = d4
aS:
	if t != 0 {
		goto aT
	}
	c = l0
	e = l1
	d = b
	f = 78
	goto a
aL:
	dP = m.Env.PyObject_GetAttr(m, N, bp)
	a = m.M
	o = dP
	goto aM
aN:
	dX = m.Env.PyObject_GetAttr(m, aB, bz)
	a = m.M
	p = dX
	goto aO
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if aC == 0 {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if dY == 0 {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = 76
	bD = m.G5
	R = m.Env.PySlice_New(m, bD, dZ, bD)
	a = m.M
	if R == 0 {
		y = p
		z = bC
		A = 0
		goto d
	}
	bE = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, p, R, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	if d1 < 0 {
		y = p
		z = bC
		A = bE
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		bK = aD
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = d2
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	v = l0
	w = b
	goto c
aR:
	d5 = m.Env.PyObject_GetAttr(m, N, bL)
	a = m.M
	t = d5
	goto aS
aT:
	bM = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[44])))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[45])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aE, d7)
	a = m.M
	if S == 0 {
		goto aV
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		u = S
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bN + 1
	u = S
M:
	bQ = m.Env.PyObject_IsInstance(m, t, u)
	a = m.M
	if bQ != -1 {
		goto aW
	}
	B = u
	W = t
	C = 78
	D = 0
	goto j
aV:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aX
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bO, d9)
	a = m.M
	if ea == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bP = Fn7616(m, aE)
	a = m.M
	if bP == 0 {
		goto v
	}
	u = bP
	goto M
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if bQ == 0 {
		goto aQ
	}
	eb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[43])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bW == 0 {
		goto aY
	}
	ed = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, aF, bV)
	a = m.M
	l = ed
aZ:
	aG = 79
	if l == 0 {
		c = l0
		e = l1
		d = b
		f = aG
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bX + 1
a0:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	T = m.Env.PyObject_VectorcallMethod(m, eh, b+84, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto p
	}
	aH = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		b0 = aH
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ
a1:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if T == 0 {
		c = l0
		e = l1
		d = b
		f = aG
		goto a
	}
	b2 = Fn7741(m, l0, T, b+92)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if b2 == 1 {
		goto a2
	}
	if b2 != 0 {
		c = l0
		e = l1
		d = b
		f = aG
		goto a
	}
	v = l0
	w = b
	goto c
aY:
	ee = m.Env.PyObject_GetAttr(m, aF, bV)
	a = m.M
	l = ee
	goto aZ
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ap = b
	goto i
a3:
	i = ck
	ae = 1
	aL = ey
	goto l
ab:
	if 1073741823 < aL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
a4:
	ae = 2
	goto l
aa:
	es = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[43])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if ca == 0 {
		goto a5
	}
	eu = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aM, b9)
	a = m.M
	n = eu
a6:
	aN = 84
	if n == 0 {
		c = l0
		e = l1
		d = b
		f = aN
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cb + 1
a7:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	U = m.Env.PyObject_VectorcallMethod(m, ex, b+84, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto r
	}
	aO = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		cf = aO
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce
a8:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if U == 0 {
		c = l0
		e = l1
		d = b
		f = aN
		goto a
	}
	ch = Fn7741(m, l0, U, b+92)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if ch == 1 {
		goto a9
	}
	if ch != 0 {
		c = l0
		e = l1
		d = b
		f = aN
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(ck)))
	goto a3
a5:
	ev = m.Env.PyObject_GetAttr(m, aM, b9)
	a = m.M
	n = ev
	goto a6
a9:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ap = b
	goto i
ae:
	ae = 0
	goto l
af:
	cv = 87
	cw = m.Env.PyObject_Size(m, ct)
	a = m.M
	if cw == -1 {
		c = l0
		e = l1
		d = b
		f = cv
		goto a
	}
	x = m.Env.PyLong_FromSsize_t(m, cw)
	a = m.M
	if x == 0 {
		c = l0
		e = l1
		d = b
		f = cv
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = Fn7750(m, x, eG)
	a = m.M
	if 0 <= cx {
		goto ba
	}
	aj = l0
	ak = l1
	al = x
	am = b
	an = 87
	goto t
bb:
	E = i
	F = 84
	goto f
ac:
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cp < 0 {
		goto bb
	}
	cq = cp
	goto ad
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if cx == 0 {
		goto bc
	}
	eH = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[42])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cB == 0 {
		goto bd
	}
	eJ = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, aP, cA)
	a = m.M
	h = eJ
be:
	if h != 0 {
		goto bf
	}
	c = l0
	e = l1
	d = b
	f = 89
	goto a
bc:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai != 0 {
		goto bg
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT + 59025
	eT = m.G27
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, cT+11197, b+16)
	a = m.M
	c = l0
	e = l1
	d = b
	f = 92
	goto a
bd:
	eK = m.Env.PyObject_GetAttr(m, aP, cA)
	a = m.M
	h = eK
	goto be
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cC + 1
bh:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD != 0 {
		goto bi
	}
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE + 59025
	eL = m.G27
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cE+11197, b+32)
	a = m.M
	cH = 0
bj:
	B = cH
	W = h
	C = 89
	D = h
	goto j
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, eP, b+84, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	cK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if ah != 0 {
		goto bl
	}
	c = l0
	e = l1
	d = b
	f = 89
	goto a
bi:
	cF = 0
	cG = g + 12
	V = Fn7751(m, cD, cG, cF)
	a = m.M
	if V != 0 {
		goto bk
	}
	cH = cF
	goto bj
bl:
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cQ == 0 {
		cR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR + 59025
		eQ = m.G27
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
		eS = m.Env.PyErr_Format(m, eR, cR+11197, b+48)
		a = m.M
		c = l0
		e = l1
		d = b
		f = 90
		goto a
	}
	cS = Fn7751(m, cQ, 0, cG)
	a = m.M
	if cS == 0 {
		c = l0
		e = l1
		d = b
		f = 90
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	Fn7588(m, 0)
	a = m.M
	v = l0
	w = b
	goto c
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		cV = ai
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU + 1
	eW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cV = eW
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	Fn7588(m, 0)
	a = m.M
	v = l0
	w = b
	goto c
}
func Fn9544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, r, cY, V, W, aD, X, aE, Y, aF, Z, aG, aa, aH, ab int32
	var aI, ac, aJ, ad, aK, ae, cZ, c0, aL, c1, aM, c2, aN, g, c3, af int32
	var c4, ag, c5, ah, c6, ai, c7, aj, c8, ak, c9, z, aO, al, am, aP int32
	var an, aQ, ao, aR, ap, aS, aq, aT, ar, aU, as, aV, da, aW, db, aX int32
	var s, dc, aY, aZ, dd, de, df, e, dg, a0, a1, a2, a3, a4, a5, a6 int32
	var c, dh, a7, di, dj, a8, a9, dk, ba, dl, bb, dm, dn, bc, bd, do int32
	var at, dp, t, be, bf, dq, dr, ds, bg, f, dt, bh, du, bi, dv, dw int32
	var h, A, bj, dx, dy, au, av, bk, bl, bm, bn, bo, u, p, bp, aw int32
	var k, bq, br, bs, bt, dz, bu, dA, bv, dB, dC, bw, bx, by, l, dD int32
	var bz, dE, bA, dF, dG, bB, bC, bD, dH, bE, dI, bF, dJ, dK, bG, dL int32
	var bH, dM, bI, dN, dO, bJ, dP, bK, dQ, bL, dR, dS, bM, dT, bN, dU int32
	var bO, dV, dW, bP, dX, bQ, dY, bR, dZ, d0, bS, d1, bT, d2, bU, d3 int32
	var d4, d5, d6, bV, d7, bW, d8, bX, d9, ea, eb, ec, bY, ax, ed, ee int32
	var i, ef, bZ, eg, b0, eh, ei, j, B, b1, ej, ek, ay, az, b2, b3 int32
	var b4, b5, b6, v, aA, b7, b8, n, b9, ca, el, cb, em, cc, en, eo int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, w, x, cn, co, aB, aC int32
	var d, cp, q, C, cq, cr, D, cs, ct, E, cu, cv, F, cw, cx, G int32
	var cy, cz, H, cA, cB, I, cC, cD, J, cE, cF, o, K, ep, eq, er int32
	var L, cG, cH, N, cI, cJ, O, cK, cL, P, cM, cN, Q, cO, cP, R int32
	var cQ, cR, S, cS, cT, T, cU, cV, cW, y int32
	var U, es, et, eu, ev int64
	_, _, _ = dc, df, er
	cX = m.G0
	b = cX - 144
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	r = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY
	es = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30796
	dc = base.B2i32(l2 < 7)
	if l2 < 7 {
		goto V
	}
	aY = s + 6360
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 7 {
		goto X
	}
	aZ = 8
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, s+124823, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cI {
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ
	if cJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if P == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Q == 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP
	if cP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if R == 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto k
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	if cR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if S == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if T == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	cW = m.G1
	Fn9193(m, cW+101408, 279, cW+967)
	a = m.M
	y = 0
e:
	m.G0 = b + 144
	return y
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30796
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, K+124823, b+32)
	a = m.M
	goto f
b:
	dg = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if a7 == 0 {
		goto Z
	}
	di = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, a6)
	a = m.M
	a8 = di
aa:
	a9 = 0
	if a9 <= a8 {
		goto ab
	}
	d = 281
a:
	cp = m.G1
	Fn9193(m, cp+101408, d, cp+967)
	a = m.M
	q = a9
G:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if J == 0 {
		y = q
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		y = q
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		y = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = q
	goto e
x:
	switch l2 + -7 {
	case 0:
		al = 0
		goto H
	case 1:
		goto ac
	default:
		goto U
	}
y:
	ae = 0
	cZ = m.G1
	c0 = Fn9492(m, l3, l1+l2<<2, b+64, ae, b+112, l2, V, cZ+104311, ae)
	a = m.M
	if c0 < ae {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aL != 0 {
		g = aL
		goto ad
	}
	c1 = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aM {
		goto ae
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aM + 1
ae:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	g = aN
ad:
	if 6 < uint32(l2) {
		e = g
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if c3 != 0 {
		goto af
	}
	o = l2
	goto c
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	goto y
A:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto z
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto A
C:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto B
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Z
	goto C
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	goto D
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	goto E
T:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	goto F
af:
	af = l2 + 1
	if af == 7 {
		e = g
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+112+af<<2)))
	if c4 == 0 {
		o = af
		goto c
	}
	ag = l2 + 2
	if ag == 7 {
		e = g
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+112+ag<<2)))
	if c5 == 0 {
		o = ag
		goto c
	}
	ah = l2 + 3
	if ah == 7 {
		e = g
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+112+ah<<2)))
	if c6 == 0 {
		o = ah
		goto c
	}
	ai = l2 + 4
	if ai == 7 {
		e = g
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+112+ai<<2)))
	if c7 == 0 {
		o = ai
		goto c
	}
	aj = l2 + 5
	if aj == 7 {
		e = g
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+112+aj<<2)))
	if c8 == 0 {
		o = aj
		goto c
	}
	ak = l2 + 6
	if ak == 7 {
		e = g
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+112+ak<<2)))
	if c9 == 0 {
		o = ak
		goto c
	}
	e = g
	goto b
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if al != 0 {
		e = al
		goto b
	}
	da = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aW {
		goto av
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	e = aX
	goto b
ac:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	al = z
	goto H
V:
	aY = s + 7330
	goto W
X:
	aZ = 7
	goto Y
Z:
	dj = m.Env.PyObject_SetAttr(m, c, a0, a6)
	a = m.M
	a8 = dj
	goto aa
ab:
	dk = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[54])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bb == 0 {
		goto ax
	}
	dm = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a5)
	a = m.M
	bc = dm
ay:
	if 0 <= bc {
		goto az
	}
	d = 282
	goto a
ax:
	dn = m.Env.PyObject_SetAttr(m, c, ba, a5)
	a = m.M
	bc = dn
	goto ay
az:
	bd = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	at = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if t == 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		f = t
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
	f = t
I:
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[57])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bi == 0 {
		goto aB
	}
	dv = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	h = dv
aC:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aD
	}
	if 1073741823 < A {
		goto J
	}
	bj = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dy = m.G43
	if dx == dy {
		goto aE
	}
	bo = b + 68
	u = h
	p = 0
	bp = -2147483648
aF:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	k = Fn9203(m, u, bo, bp, aw)
	a = m.M
	if p == aw {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if k != 0 {
		goto aG
	}
	d = 285
	goto a
aA:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto L
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bf, dr)
	a = m.M
	if ds != 0 {
		goto aH
	}
	d = 285
	goto a
L:
	bg = Fn9213(m, at)
	a = m.M
	if bg != 0 {
		f = bg
		goto I
	}
	d = 285
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aB:
	dw = m.Env.PyObject_GetAttr(m, f, bh)
	a = m.M
	h = dw
	goto aC
v:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
w:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		d = w
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		d = w
		goto a
	}
	aB = w
	aC = x
	goto v
aD:
	if A <= 1073741823 {
		goto aI
	}
	d = 285
	goto a
aE:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bk + 1
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bl + 1
aK:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bo = b + 64
	u = au
	p = av
	bp = 1
	goto aF
aG:
	dz = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[58])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bv == 0 {
		goto aL
	}
	dB = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, k)
	a = m.M
	bw = dB
aM:
	if 0 <= bw {
		goto aN
	}
	w = 285
	x = k
	goto w
aL:
	dC = m.Env.PyObject_SetAttr(m, c, bu, k)
	a = m.M
	bw = dC
	goto aM
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		d = 286
		goto a
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[59])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bA == 0 {
		goto aO
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, l)
	a = m.M
	bB = dF
aP:
	if 0 <= bB {
		goto aQ
	}
	w = 286
	x = l
	goto w
aO:
	dG = m.Env.PyObject_SetAttr(m, c, bz, l)
	a = m.M
	bB = dG
	goto aP
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	dH = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[60])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if bF == 0 {
		goto aR
	}
	dJ = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, a4)
	a = m.M
	bG = dJ
aS:
	if 0 <= bG {
		goto aT
	}
	d = 287
	goto a
aR:
	dK = m.Env.PyObject_SetAttr(m, c, bE, a4)
	a = m.M
	bG = dK
	goto aS
aT:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[61])))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+76))
	if bI == 0 {
		goto aU
	}
	dN = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, a2)
	a = m.M
	bJ = dN
aV:
	if 0 <= bJ {
		goto aW
	}
	d = 288
	goto a
aU:
	dO = m.Env.PyObject_SetAttr(m, c, bH, a2)
	a = m.M
	bJ = dO
	goto aV
aW:
	dP = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[62])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bL == 0 {
		goto aX
	}
	dR = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, a3)
	a = m.M
	bM = dR
aY:
	if 0 <= bM {
		goto aZ
	}
	d = 289
	goto a
aX:
	dS = m.Env.PyObject_SetAttr(m, c, bK, a3)
	a = m.M
	bM = dS
	goto aY
aZ:
	dT = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bO == 0 {
		goto a0
	}
	dV = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, a1)
	a = m.M
	bP = dV
a1:
	if 0 <= bP {
		goto a2
	}
	d = 290
	goto a
a0:
	dW = m.Env.PyObject_SetAttr(m, c, bN, a1)
	a = m.M
	bP = dW
	goto a1
a2:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[64])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if bR == 0 {
		goto a3
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, e)
	a = m.M
	bS = dZ
a4:
	if 0 <= bS {
		goto a5
	}
	d = 291
	goto a
a3:
	d0 = m.Env.PyObject_SetAttr(m, c, bQ, e)
	a = m.M
	bS = d0
	goto a4
a5:
	d1 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[65])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if bU == 0 {
		goto a6
	}
	d3 = m.G30
	d4 = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, d3)
	a = m.M
	bV = d4
a7:
	if 0 <= bV {
		goto a8
	}
	d = 292
	goto a
a6:
	d5 = m.G30
	d6 = m.Env.PyObject_SetAttr(m, c, bT, d5)
	a = m.M
	bV = d6
	goto a7
a8:
	d7 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[66])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if bX == 0 {
		goto a9
	}
	d9 = m.G5
	ea = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, d9)
	a = m.M
	bY = ea
ba:
	if 0 <= bY {
		goto bb
	}
	d = 293
	goto a
a9:
	eb = m.G5
	ec = m.Env.PyObject_SetAttr(m, c, bW, eb)
	a = m.M
	bY = ec
	goto ba
bb:
	ax = 294
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[67])))
	i = Fn9197(m, ee)
	a = m.M
	if i == 0 {
		d = ax
		goto a
	}
	ef = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[68])))
	eg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b0 == 0 {
		goto bc
	}
	eh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, i, bZ)
	a = m.M
	j = eh
bd:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto be
	}
	if 1073741823 < B {
		goto P
	}
	b1 = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G43
	if ej == ek {
		goto bf
	}
	b6 = b + 68
	v = j
	aA = 0
	b7 = -2147483648
bg:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	n = Fn9203(m, v, b6, b7, b8)
	a = m.M
	Fn9145(m, aA)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if n == 0 {
		d = ax
		goto a
	}
	el = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[69])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cc == 0 {
		goto bh
	}
	en = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, n)
	a = m.M
	cd = en
bi:
	if 0 <= cd {
		goto bj
	}
	w = 294
	x = n
	goto w
bc:
	ei = m.Env.PyObject_GetAttr(m, i, bZ)
	a = m.M
	j = ei
	goto bd
be:
	if 1073741823 < B {
		d = ax
		goto a
	}
	cj = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	ck = 294
	if cj == 0 {
		aB = ck
		aC = i
		goto v
	}
	d = ck
	goto a
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b2 + 1
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
bl:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	b6 = b + 64
	v = ay
	aA = az
	b7 = 1
	goto bg
bh:
	eo = m.Env.PyObject_SetAttr(m, c, cb, n)
	a = m.M
	cd = eo
	goto bi
bj:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		q = cg
		goto G
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	q = ci
	goto G
aI:
	cl = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	cm = 285
	if cl != 0 {
		d = cm
		goto a
	}
	aB = cm
	aC = f
	goto v
}
func Fn11007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, dX, b, dY, aY, aZ, bn, dZ, d0, K, aE, d1, d2, d3, aF, bo int32
	var e, bp, d4, a0, d5, af, bq, aG, d6, d7, d8, br, bs, bt, d9, ea int32
	var eb, bu, s, ec, bv, ed, bw, ee, ef, t, ag, bx, by, eg, eh, a1 int32
	var a2, bz, bA, bB, bC, bD, ah, T, bE, c, bF, bG, bH, bI, a3, ei int32
	var ej, ek, el, bJ, bK, bL, bM, bN, bO, bP, em, en, bQ, bR, bS, aH int32
	var eo, bT, a4, j, aI, u, f, ep, eq, bU, er, a5, bV, a6, bW, a7 int32
	var bX, a8, bY, bZ, es, et, eu, b0, b1, b2, b3, ev, a9, ew, ai, b4 int32
	var b5, ex, ey, ez, b6, v, eA, b7, eB, b8, eC, eD, h, L, b9, ca int32
	var cb, cc, eE, eF, cd, ce, cf, i, k, U, eG, eH, eI, eJ, eK, cg int32
	var eL, eM, ch, eN, eO, eP, eQ, ci, aj, cj, ck, cl, cm, cn, co, eR int32
	var eS, aJ, cp, cq, cr, cs, ct, cu, cv, eT, eU, cw, cx, cy, aK, eV int32
	var cz, g, ba, aL, l, n, eW, eX, cA, eY, bb, cB, bc, cC, cD, bd int32
	var be, cE, cF, eZ, e0, e1, cG, cH, cI, cJ, cK, d, V, cL, cM, cN int32
	var cO, e2, e3, p, cP, cQ, cR, bf, e4, e5, e6, e7, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, e8, e9, ak, c0, c1, c2, c3, fa, c4, aM, q, bg int32
	var c5, fb, fc, fd, c6, c7, fe, ff, W, c8, c9, da, fg, fh, fi, db int32
	var dc, dd, fj, fk, fl, fm, fn, aN, de, df, dg, dh, di, dj, bh, bi int32
	var dk, dl, dm, aO, o, dn, do, dp, dq, fo, fp, aP, dr, ds, dt, du int32
	var bj, bk, bl, al, am, an, ao, dv, dw, dx, dy, dz, dA, ap, aq, X int32
	var ar, as, at, au, dB, dC, dD, w, x, y, r, z, A, B, dE, dF int32
	var av, aw, ax, ay, az, aA, aB, dG, dH, Y, Z, aa, ab, ac, ad, ae int32
	var aQ, aR, aS, aT, aU, aV, aW, dI, dJ, N, O, P, Q, R, S, dK int32
	var dL, dM, dN, dO, C, D, E, F, dP, H, I, G, J, dQ, dR, dS int32
	var dT, aX, dU, dV, dW, aC, aD int32
	var fq int64
	_, _ = d3, d8
	bm = 0
	dX = m.G0
	b = dX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	dY = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	if l3 == bm {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto c
	}
	if aY == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 26371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 125401
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aG+124823, b)
	a = m.M
c:
	dW = m.G1
	Fn10888(m, dW+26355, 208, dW+1175)
	a = m.M
	aC = 0
	aD = b
f:
	m.G0 = aD + 64
	return aC
d:
	if J == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aX == 0 {
		aC = I
		aD = G
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		aC = I
		aD = G
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV
	if dV != 0 {
		aC = I
		aD = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aC = I
	aD = G
	goto f
a:
	dP = m.G1
	Fn10888(m, dP+26355, E, dP+1175)
	a = m.M
	H = C
	I = 0
	G = D
	J = F
	goto d
y:
	C = dO
	D = b
	E = 209
	F = 0
	goto a
z:
	dO = 0
	goto y
m:
	ec = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[71])))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bw == 0 {
		goto ao
	}
	ee = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, s, bv)
	a = m.M
	t = ee
ap:
	if t != 0 {
		goto aq
	}
	ag = 0
	av = ag
	aw = ag
	ax = s
	ay = ag
	az = 209
	aA = ag
	aB = ag
A:
	dG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dG {
		Y = av
		Z = aw
		aa = b
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dH
	if dH != 0 {
		Y = av
		Z = aw
		aa = b
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	Y = av
	Z = aw
	aa = b
	ab = ay
	ac = az
	ad = aA
	ae = aB
g:
	if ab == 0 {
		N = Y
		O = Z
		P = aa
		Q = ac
		R = ad
		S = ae
		goto n
	}
	aQ = Y
	aR = Z
	aS = aa
	aT = ab
	aU = ac
	aV = ad
	aW = ae
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dI {
		N = aQ
		O = aR
		P = aS
		Q = aU
		R = aV
		S = aW
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dJ
	if dJ != 0 {
		N = aQ
		O = aR
		P = aS
		Q = aU
		R = aV
		S = aW
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	N = aQ
	O = aR
	P = aS
	Q = aU
	R = aV
	S = aW
n:
	if S == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if N == 0 {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = O
	D = P
	E = Q
	F = R
	goto a
as:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto at
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bt, ea)
	a = m.M
	if eb == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bu = Fn10890(m, a0)
	a = m.M
	if bu == 0 {
		goto z
	}
	s = bu
	goto m
au:
	if K == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
p:
	bp = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d4, a0, d5)
	a = m.M
	if af == 0 {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bq {
		s = af
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + 1
	s = af
	goto m
w:
	if l2 != 1 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bo + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	e = aF
	goto p
x:
	dZ = m.G1
	d0 = Fn10977(m, l3, l1+l2<<2, b+56, b+52, l2, aY, dZ+26371)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d0 < 0 {
		goto au
	}
	if l2 != 0 {
		e = K
		goto p
	}
	if K != 0 {
		e = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 26371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 125401
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aE+124823, b+32)
	a = m.M
	goto c
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	goto x
ao:
	ef = m.Env.PyObject_GetAttr(m, s, bv)
	a = m.M
	t = ef
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eh = m.G43
	if eg == eh {
		goto ax
	}
	bD = b + 60
	ah = t
	T = 0
	bE = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	c = Fn10891(m, ah, bD, bE)
	a = m.M
	if T == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	a3 = 0
	if c == a3 {
		dO = a3
		goto y
	}
	ei = m.G31
	if c == ei {
		goto D
	}
	ej = m.G30
	if c == ej {
		goto D
	}
	ek = m.G5
	if c != ek {
		goto az
	}
D:
	el = m.G31
	bK = base.B2i32(c == el)
aA:
	if bK != 0 {
		goto aB
	}
	bL = 0
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		H = bL
		I = bM
		G = b
		J = c
		goto d
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	H = bL
	I = bO
	G = b
	J = c
	goto d
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bz + 1
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bA + 1
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	bD = b + 56
	ah = a1
	T = a2
	bE = 2
	goto ay
az:
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aA
	}
	C = 0
	D = b
	E = 210
	F = c
	goto a
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = m.G20
	if bP == em {
		goto aE
	}
	en = m.G21
	if bP != en {
		goto aF
	}
aE:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		a4 = bQ
		j = c
		aI = bQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	bS = 0
	a4 = bS
	j = c
	aI = bS
F:
	u = a4
	f = 0
r:
	if aI != 0 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != eq {
		goto aH
	}
	if bU <= u {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(er+u<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bV < 1073741824 {
		a7 = a5
		bX = bV
		goto G
	}
	a8 = a5
H:
	aO = u + 1
	o = a8
aI:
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
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dp + 1
aJ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aP = m.Env.PyObject_VectorcallMethod(m, fp, b+56, int32(-2147483647), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if aP != 0 {
		goto aK
	}
	al = o
	am = j
	an = 0
	ao = 214
i:
	dv = al
	dw = am
	dx = an
	dy = 0
	dz = ao
aL:
	dA = 0
	ap = dA
	aq = dv
	X = dw
	ar = dx
	as = dy
	at = dz
	au = dA
t:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dB {
		goto J
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	dD = 0
	if ar == dD {
		Y = ap
		Z = aq
		aa = b
		ab = as
		ac = at
		ad = c
		ae = au
		goto g
	}
	w = ap
	x = aq
	y = dD
	r = ar
	z = as
	A = at
	B = au
b:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if y == 0 {
		Y = w
		Z = x
		aa = b
		ab = z
		ac = A
		ad = c
		ae = B
		goto g
	}
	av = w
	aw = x
	ax = y
	ay = z
	az = A
	aA = c
	aB = B
	goto A
u:
	al = bj
	am = bk
	an = 0
	ao = bl
	goto i
aF:
	aH = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aH == 0 {
		C = a3
		D = b
		E = 213
		F = c
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	if bT != 0 {
		a4 = -1
		j = aH
		aI = bT
		goto F
	}
	bj = 0
	bk = aH
	bl = 213
	goto u
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aM:
	b3 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[72])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[73])))
	ew = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a9, ew)
	a = m.M
	if ai == 0 {
		goto aN
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		v = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4 + 1
	v = ai
M:
	eA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[75])))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b8 == 0 {
		goto aO
	}
	eC = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, v, b7)
	a = m.M
	h = eC
aP:
	L = 216
	b9 = 0
	if h != 0 {
		goto aQ
	}
	ca = 0
	w = b9
	x = f
	y = ca
	r = v
	z = e
	A = L
	B = ca
	goto b
aG:
	bY = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bY != 0 {
		aO = u
		o = bY
		goto aI
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	es = m.G22
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = Fn10921(m, bZ, et)
	a = m.M
	if eu != 0 {
		goto aR
	}
	bj = f
	bk = j
	bl = 213
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
	a8 = a7
	goto H
aH:
	if bU <= u {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+16+u<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		a8 = a6
		goto H
	}
	a7 = a6
	bX = bW
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
N:
	dm = 0
	aQ = dm
	aR = f
	aS = b
	aT = e
	aU = 216
	aV = c
	aW = dm
	goto ar
aN:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aS
	}
	ex = m.G11
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, b5, ey)
	a = m.M
	if ez == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b6 = Fn10890(m, a9)
	a = m.M
	if b6 == 0 {
		goto N
	}
	v = b6
	goto M
aO:
	eD = m.Env.PyObject_GetAttr(m, v, b7)
	a = m.M
	h = eD
	goto aP
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = m.G21
	if eE != eF {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		i = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
	i = c
P:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aU
	}
	w = b9
	x = f
	y = h
	r = i
	z = e
	A = L
	B = 0
	goto b
aT:
	ce = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ce != 0 {
		i = ce
		goto P
	}
	cf = 0
	av = cf
	aw = f
	ax = h
	ay = e
	az = 216
	aA = c
	aB = cf
	goto A
aU:
	U = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[76])))
	eI = m.G31
	eJ = m.Env.PyDict_SetItem(m, k, eH, eI)
	a = m.M
	if eJ < U {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	if cg == 0 {
		goto aV
	}
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+19531)
	a = m.M
	if eM != 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, h, i, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ch != 0 {
		aj = ch
		goto Q
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	eO = m.G1
	eP = m.G12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+56327)
	a = m.M
	w = U
	x = f
	y = h
	r = i
	z = e
	A = L
	B = k
	goto b
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aJ = m.Env.PyObject_VectorcallMethod(m, eS, b+56, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	if aJ != 0 {
		goto aW
	}
	C = f
	D = b
	E = 216
	F = c
	goto a
aV:
	ci = m.Env.PyObject_Call(m, h, i, k)
	a = m.M
	if ci == 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	aj = ci
	goto Q
aW:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G20
	if cv == eT {
		goto aX
	}
	eU = m.G21
	if cv != eU {
		goto aY
	}
aX:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		g = c
		ba = cw
		aL = cw
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
	cy = 0
	g = c
	ba = cy
	aL = cy
X:
	l = f
	n = ba
e:
	if aL != 0 {
		goto aZ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eW != eX {
		goto a0
	}
	if cA <= n {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eY+n<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cB < 1073741824 {
		cD = cB
		bd = bb
		goto Y
	}
	be = bb
Z:
	d = be
	V = n + 1
a1:
	if l == 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto v
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cN + 1
a2:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, e3, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cR = 219
	bf = 0
	if p != 0 {
		goto a3
	}
	al = d
	am = g
	an = bf
	ao = cR
	goto i
ab:
	bj = dk
	bk = dl
	bl = 218
	goto u
aY:
	aK = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aK == 0 {
		C = f
		D = b
		E = 218
		F = c
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eV)+112))
	if cz == 0 {
		dk = f
		dl = aK
		goto ab
	}
	g = aK
	ba = -1
	aL = cz
	goto X
a4:
	ap = 0
	aq = d
	X = g
	ar = bh
	as = e
	at = bi
	au = q
	goto t
j:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		H = l
		I = cI
		G = b
		J = c
		goto d
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	H = l
	I = cK
	G = b
	J = c
	goto d
aZ:
	cE = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cE != 0 {
		d = cE
		V = n
		goto a1
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto j
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn10921(m, cF, e0)
	a = m.M
	if e1 == 0 {
		dk = l
		dl = g
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cD + 1
	be = bd
	goto Z
a0:
	if cA <= n {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+16+n<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		be = bc
		goto Z
	}
	cD = cC
	bd = bc
	goto Y
a3:
	e4 = m.G31
	if p == e4 {
		goto ad
	}
	e5 = m.G30
	if p == e5 {
		goto ad
	}
	e6 = m.G5
	if p != e6 {
		goto a5
	}
ad:
	e7 = m.G31
	cV = base.B2i32(p == e7)
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if cV != 0 {
		l = d
		n = V
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
a7:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, e9, b+56, int32(-2147483647), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if ak != 0 {
		goto a8
	}
	al = d
	am = g
	an = bf
	ao = 221
	goto i
a5:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cS <= cT {
		cV = cT
		goto a6
	}
	cU = 0
	ap = p
	aq = d
	X = g
	ar = cU
	as = cU
	at = cR
	au = cS
	goto t
a8:
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	fa = m.G5
	if ak == fa {
		l = d
		n = V
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c4 + 1
a9:
	aM = 223
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		dv = d
		dw = g
		dx = bf
		dy = e
		dz = aM
		goto aL
	}
	bg = 0
	c5 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	fc = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
	fd = m.Env.PyDict_SetItem(m, q, fb, fc)
	a = m.M
	if fd < bg {
		bh = bg
		bi = aM
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + 1
ba:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	W = m.Env.PyObject_VectorcallMethod(m, ff, b+56, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if W != 0 {
		goto bb
	}
	bh = bg
	bi = 224
ah:
	goto a4
bb:
	da = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[79])))
	fi = m.Env.PyDict_SetItem(m, q, fh, W)
	a = m.M
	if !(da <= fi) {
		ap = da
		aq = d
		X = g
		ar = W
		as = e
		at = aM
		au = q
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	dd = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[82])))
	fl = m.Env.PyDict_SetItem(m, q, fk, d)
	a = m.M
	if fl < dd {
		bh = dd
		bi = aM
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aN = m.Env.PyObject_VectorcallMethod(m, fn, b+56, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if aN == 0 {
		al = d
		am = g
		an = 0
		ao = 222
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < di {
		l = d
		n = V
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dj
	if dj != 0 {
		l = d
		n = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	l = d
	n = V
	goto e
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dt {
		u = aO
		f = o
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = du
	if du != 0 {
		u = aO
		f = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aO
	f = o
	goto r
}
func Fn12161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, b, aL, c1, O, aM, am, aN, an, aO, ao, c2, c3, ap, aP, aq int32
	var aQ, P, c4, c5, c6, ar, c7, c8, aR, as, at, aS, c9, aT, aU, au int32
	var v, w, da, db, dc, dd, aV, n, c, B, aW, aX, aY, de, av, df int32
	var C, aZ, a0, dg, dh, di, dj, dk, a1, a2, i, dl, a3, dm, a4, dn int32
	var do, g, dp, a5, a6, dq, dr, Q, R, a7, a8, a9, ba, D, x, bb int32
	var bc, bd, y, be, bf, bg, bh, bi, ds, bj, bk, bl, E, dt, aw, p int32
	var du, bm, ax, bn, ay, bo, dv, q, d, e, bp, bq, dw, dx, z, br int32
	var bs, dy, bt, bu, bv, bw, dz, dA, F, bx, by, dB, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, az, dC, bI, dD, S, T, r, o, dE, bJ, dF int32
	var dG, dH, dI, dJ, aA, dK, bK, bL, aB, dL, bM, aC, bN, dM, dN, aD int32
	var dO, f, bO, bP, dP, dQ, U, bQ, bR, bS, bT, bU, bV, V, bW, bX int32
	var bY, bZ, W, b0, b1, b2, X, b3, b4, b5, b6, b7, b8, G, b9, j int32
	var aE, dR, ca, cb, aF, cc, H, cd, aG, ce, I, J, cf, cg, ch, ci int32
	var Y, cj, ck, cl, cm, cn, co, A, Z, aa, dS, dT, ab, cp, cq, cr int32
	var cs, ct, cu, aH, dU, k, l, cv, ac, cw, cx, cy, cz, K, cA, cB int32
	var h, s, t, ad, cC, cD, ae, cE, cF, cG, cH, af, cI, cJ, dV, dW int32
	var dX, cK, dY, cL, cM, cN, cO, aI, cP, aJ, ag, aK, cQ, u, ah, cR int32
	var cS, ai, cT, cU, L, aj, dZ, d0, d1, ak, cV, cW, al, cX, cY, cZ int32
	var N int32
	var d2 int64
	_, _, _ = c6, dT, d1
	c0 = m.G0
	b = c0 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aL = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	d2 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	if l3 == 0 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto H
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 43122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 30796
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, P+124823, b)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cZ = m.G1
	Fn11952(m, cZ+43103, 368, cZ+1743)
	a = m.M
	N = 0
g:
	m.G0 = b + 112
	return N
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		goto f
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 43122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 30796
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aj+124823, b+32)
	a = m.M
	goto e
ah:
	L = v + 2
	goto c
ai:
	L = v + 3
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
aj:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	av = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[87])))
	df = *(*int32)(unsafe.Add(a, uint32(av)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, de, av, df)
	a = m.M
	if C == aX {
		goto ak
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		i = C
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	i = C
J:
	dl = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[88])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a4 == 0 {
		goto al
	}
	dn = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, i, a3)
	a = m.M
	g = dn
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	dp = m.G1
	if g != 0 {
		goto an
	}
	h = i
	s = 369
	t = dp + 1743
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	dV = m.G1
	Fn11952(m, dV+43103, s, t)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = dW
	ag = 0
	aK = c
ao:
	if 1073741823 < aJ {
		u = ag
		goto p
	}
	cQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cQ
	if cQ != 0 {
		u = ag
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	u = ag
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		N = u
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		N = u
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		N = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = u
	goto g
K:
	aR = (2 - l2) & 3
	if aR == 0 {
		au = l2
		goto ap
	}
	as = l2
	at = b + 64 + l2<<2
	aS = aR
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c9 == 0 {
		L = as
		goto c
	}
	aT = as + 1
	aU = aS + -1
	if aU != 0 {
		as = aT
		at = at + 4
		aS = aU
		goto aq
	}
	au = aT
ap:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = au
	w = b + 64 + au<<2
ar:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if da == 0 {
		L = v
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if db != 0 {
		goto as
	}
	L = v + 1
	goto c
ae:
	ar = 0
	c7 = m.G1
	c8 = Fn12121(m, l3, aM, b+72, ar, b+64, l2, O, c7+43122, ar)
	a = m.M
	if c8 < ar {
		goto e
	}
	goto K
H:
	if l2 != 2 {
		goto ag
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	goto h
I:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = 0
	c2 = m.G1
	c3 = Fn12121(m, l3, aM, b+72, ao, b+64, l2, O, c2+43122, ao)
	a = m.M
	if c3 < ao {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto K
af:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto I
as:
	dc = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dc == 0 {
		goto ah
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dd == 0 {
		goto ai
	}
	aV = v + 4
	if aV != 2 {
		v = aV
		w = w + 16
		goto ar
	}
	goto h
a:
	dX = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < cK {
		goto ax
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = cK + 1
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		u = cN
		goto p
	}
	aI = m.G5
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cP
	aJ = cP
	ag = aI
	aK = aI
	goto ao
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
ak:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto N
	}
	dg = m.G1
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a0, di)
	a = m.M
	if dj != 0 {
		goto ay
	}
	a2 = dg + 1743
az:
	h = 0
	s = 369
	t = a2
	goto b
N:
	dk = m.G1
	a1 = Fn11955(m, av)
	a = m.M
	if a1 != 0 {
		i = a1
		goto J
	}
	a2 = dk + 1743
	goto az
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
al:
	do = m.Env.PyObject_GetAttr(m, i, a3)
	a = m.M
	g = do
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto O
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = m.G43
	if dq == dr {
		goto aA
	}
	D = g
	x = 0
	bb = b + 76
	bc = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	bd = 0
	y = Fn11940(m, D, bb, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if x == bd {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ds = m.G1
	if y != 0 {
		goto aC
	}
	h = bg
	s = 369
	t = ds + 1743
	goto b
aA:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7 + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a8 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto Q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	D = R
	x = Q
	bb = b + 72
	bc = 3
	goto aB
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if y != 0 {
		goto aF
	}
	bl = 369
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aw = dt
aH:
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	if p == 0 {
		goto aI
	}
	du = m.G5
	if p != du {
		goto aJ
	}
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bm != 0 {
		aw = bm
		goto aH
	}
	ax = 0
	q = ax
	d = ax
	e = ax
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bp + 1
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	z = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	dy = m.G1
	if z == 0 {
		goto aM
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aN:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	F = m.Env.PyObject_VectorcallMethod(m, dA, b+72, int32(-2147483647), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dB = m.G1
	if F != 0 {
		goto aO
	}
	k = 382
	l = dB + 1743
d:
	cv = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = q
	if ac == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto t
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	K = 0
	if e == K {
		h = K
		s = k
		t = l
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		h = K
		s = k
		t = l
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		h = K
		s = k
		t = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = K
	s = k
	t = l
	goto b
aF:
	bl = 0
	goto aG
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aQ:
	dv = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	d = ay
	e = dv
	goto aK
aM:
	bH = 371
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	dC = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(E)+88))
	dD = m.G70
	if bI != 0 {
		goto aR
	}
	k = bH
	l = dC + 1743
	goto d
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto V
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if d == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if q == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if e == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto a
	}
	goto M
aR:
	if z != 0 {
		goto aS
	}
	S = 371
aT:
	if z != 0 {
		goto aU
	}
	T = dy + 1743
aV:
	r = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	o = *(*int32)(unsafe.Add(a, uint32(dD)))
	if r == o {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if bJ&67108864 == 0 {
		goto aW
	}
	dF = Fn11960(m, r, o)
	a = m.M
	aD = dF
W:
	if aD != 0 {
		goto i
	}
	k = S
	l = T
	goto d
aS:
	S = bl
	goto aT
aU:
	T = 0
	goto aV
i:
	dO = m.G1
	Fn11952(m, dO+43103, S, T)
	a = m.M
	Fn12132(m, E, b+108, b+100, b+104)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	U = m.Env.PyObject_VectorcallMethod(m, dQ, b+72, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if U == 0 {
		goto aZ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto Y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto Z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	X = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = q
	if X == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 == 0 {
		goto M
	}
	goto a
aW:
	dG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	if -1 < dH {
		goto j
	}
	if -1 < bJ {
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if dI&1073741824 == 0 {
		goto j
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dJ&64 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aA == 0 {
		goto a0
	}
	dK = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if 1 <= bK {
		goto a1
	}
	k = bH
	l = dK + 1743
	goto d
j:
	dN = m.Env.PyErr_GivenExceptionMatches(m, r, o)
	a = m.M
	aD = dN
	goto W
a0:
	aC = r
a2:
	if aC == 0 {
		goto a3
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bN == o {
		goto i
	}
	aC = bN
	goto a2
a1:
	bL = bK
	aB = aA + 16
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dL == o {
		goto i
	}
	bM = bL + -1
	if bM != 0 {
		bL = bM
		aB = aB + 4
		goto a4
	}
	k = S
	l = T
	goto d
a3:
	dM = m.G14
	aD = base.B2i32(o == dM)
	goto W
aZ:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+92))
	j = *(*int32)(unsafe.Add(a, uint32(b9)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b9))) = aE
	if j == aE {
		goto a5
	}
	dR = m.G5
	if j != dR {
		goto a6
	}
a5:
	if j == 0 {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto A
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	ce = 0
	I = ce
	J = ce
	cf = aE
a7:
	Fn12132(m, G, b+96, b+92, b+88)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf
	if Y == 0 {
		goto B
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if J == 0 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if I == 0 {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto ac
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if dS == A {
		goto ac
	}
	dT = m.Env.PyException_SetTraceback(m, aa, A)
	a = m.M
ac:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aa
	if ab == 0 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto E
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto G
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	dU = m.G1
	k = 374
	l = dU + 1743
	goto d
a6:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
a8:
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if H != 0 {
		goto a9
	}
	aG = 0
ad:
	I = aG
	J = aF
	cf = j
	goto a7
a9:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cd {
		aG = H
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cd + 1
	aG = H
	goto ad
}
func Fn12215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, dB, b, p, a0, F, dC, at, t, dD, a1, au, a2, av, a3, dE int32
	var G, j, k, a4, dF, aw, dG, P, a5, a6, dH, dI, dJ, a7, ax, q int32
	var dK, a8, dL, a9, dM, dN, ay, ba, bb, bc, bd, dO, az, dP, Q, be int32
	var bf, dQ, dR, dS, bg, i, dT, bh, dU, dV, dW, dX, bi, dY, dZ, d0 int32
	var d1, d2, aA, aB, bj, bk, bl, bm, bn, H, u, bo, d3, d4, d5, v int32
	var bp, d6, bq, br, bs, bt, bu, bv, I, bw, bx, by, d7, bz, d8, d9 int32
	var ea, w, eb, ec, J, R, bA, bB, aC, aD, bC, bD, X, r, x, Y int32
	var ed, bE, S, bF, bG, bH, bI, bJ, bK, bL, Z, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, aa, bY, y, z, A, ab, bZ, b0, b1 int32
	var b2, b3, b4, ac, b5, b6, b7, b8, b9, ca, cb, cc, ee, c, ef, B int32
	var eg, g, eh, ei, ej, T, aE, aF, cd, ce, aG, aH, cf, aI, ek, aJ int32
	var cg, el, ch, aK, ci, aL, aM, cj, ck, aN, cl, em, d, ad, en, eo int32
	var cm, cn, co, K, ae, af, ep, eq, ag, cp, cq, cr, cs, ct, cu, aO int32
	var cv, er, ah, C, s, es, cw, et, eu, ev, ew, ex, aP, cx, aQ, cy int32
	var ey, cz, aR, cA, ez, eA, aS, cB, l, cC, D, cD, eB, eC, eD, eE int32
	var cE, cF, eF, eG, e, cG, cH, eH, eI, eJ, eK, eL, cI, cJ, cK, cL int32
	var E, cM, eM, eN, eO, eP, cN, eQ, eR, ai, cO, cP, eS, cQ, cR, cS int32
	var aj, eT, L, eU, ak, cT, cU, cV, cW, cX, cY, aT, eV, aU, aV, cZ int32
	var c0, f, h, c1, n, aW, eW, c2, c3, aX, c4, U, c5, aY, c6, V int32
	var W, c7, c8, c9, da, al, db, dc, dd, de, df, dg, N, am, an, eX int32
	var eY, ao, dh, di, dj, dk, dl, dm, o, dn, ap, do, dp, dq, dr, ds int32
	var dt, aq, du, dv, ar, dw, dx, as, dy, dz, dA, aZ int32
	_, _, _, _, _, _, _, _ = dW, d0, ea, eq, eD, eO, eU, eY
	O = 0
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 80
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(F)+92))
	at = dC
ai:
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto aj
	}
	dD = m.G5
	if t != dD {
		goto ak
	}
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if a1 != 0 {
		at = a1
		goto ai
	}
	au = 0
	G = au
	j = au
	k = au
al:
	a4 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[87])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aw, dG)
	a = m.M
	if P == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a5 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	q = P
ao:
	dK = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[91])))
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if a9 == 0 {
		goto ap
	}
	dM = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, q, a8)
	a = m.M
	ay = dM
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ay == 0 {
		aa = q
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[86])))
	az = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[92])))
	dP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dO, az, dP)
	a = m.M
	if Q == bc {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < be {
		i = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = be + 1
	i = Q
P:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dT != 0 {
		goto as
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 47621
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bh+77819, b+32)
	a = m.M
at:
	bX = 0
	y = bX
	z = i
	A = bX
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	if y == b1 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == b4 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	if A == b7 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if cc != 0 {
		goto au
	}
	c = 0
av:
	ef = m.G75
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = m.G76
	if c == B {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(eg)))
	if c == g {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+84))
	if -1 < ei {
		goto Q
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ej&64 == 0 {
		goto Q
	}
	if B == 0 {
		goto aw
	}
	T = 1
	if c == B {
		d = T
		goto a
	}
	if c == g {
		d = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aE != 0 {
		goto ax
	}
	aF = c
ay:
	if aF == 0 {
		goto az
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if cd != B {
		aF = cd
		goto ay
	}
	d = T
a:
	ad = d
n:
	cm = ad
aA:
	if cm == 0 {
		goto aB
	}
m:
	cn = m.G1
	Fn11952(m, cn+61242, 1030, cn+1743)
	a = m.M
	Fn12132(m, F, b+108, b+100, b+104)
	a = m.M
	co = m.Env.PyThreadState_Get(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		goto R
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ep == K {
		goto R
	}
	eq = m.Env.PyException_SetTraceback(m, af, K)
	a = m.M
R:
	ag = *(*int32)(unsafe.Add(a, uint32(co)+88))
	*(*int32)(unsafe.Add(a, uint32(co)+88)) = af
	if ag == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	o = 1032
b:
	dn = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = G
	if ap == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	dA = m.G1
	Fn11952(m, dA+61242, o, dA+1743)
	a = m.M
	aZ = 0
S:
	m.G0 = b + 112
	return aZ
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a2 + 1
aC:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aD:
	dE = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	G = t
	j = av
	k = dE
	goto al
d:
	bY = 0
	y = aa
	z = bY
	A = bY
	goto g
x:
	aa = 0
	goto d
am:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto T
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, a6, dI)
	a = m.M
	if dJ != 0 {
		goto aE
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	aa = a7
	goto d
T:
	ax = Fn11955(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ax == 0 {
		goto x
	}
	q = ax
	goto ao
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ap:
	dN = m.Env.PyObject_GetAttr(m, q, a8)
	a = m.M
	ay = dN
	goto aq
ar:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bf, dR)
	a = m.M
	if dS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn11955(m, az)
	a = m.M
	if bg == 0 {
		goto x
	}
	i = bg
	goto P
as:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if dX == 0 {
		bi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 43780
		dY = m.G15
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		d0 = m.Env.PyErr_Format(m, dZ, bi+77819, b+48)
		a = m.M
		goto at
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d2 = m.G43
	if d1 == d2 {
		goto aG
	}
	bn = a0
	H = i
	u = 0
	bo = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	d5 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[93])))
	if v == 0 {
		bx = H
		by = u
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
aJ:
	d6 = m.Env.PyObject_Vectorcall(m, H, bn, bo, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d6
	if u == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto U
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I != 0 {
		goto aK
	}
	bw = 0
	bx = bw
	by = bw
aI:
	y = 0
	z = bx
	A = by
	goto g
aG:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bk + 1
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	bn = b + 76
	H = aA
	u = aB
	bo = 2
	goto aH
aK:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d7 == 0 {
		bz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz + 76004
		d8 = m.G15
		d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
		ea = m.Env.PyErr_Format(m, d9, bz+77819, b+64)
		a = m.M
		aa = I
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ec = m.G43
	if eb == ec {
		goto aN
	}
	X = a0
	r = 0
	x = w
	Y = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	ed = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ed
	bE = 0
	S = Fn11940(m, x, X, Y, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	if r == bE {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if S == Z {
		y = bJ
		z = Z
		A = Z
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if j == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		aZ = bU
		goto S
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	aZ = bW
	goto S
aN:
	J = *(*int32)(unsafe.Add(a, uint32(w)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aC = 3
	aD = b + 76
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		X = aD
		r = R
		x = J
		Y = aC
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		X = aD
		r = R
		x = J
		Y = aC
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	X = aD
	r = R
	x = J
	Y = aC
	goto z
au:
	ee = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	c = ee
	goto av
aB:
	cv = *(*int32)(unsafe.Add(a, uint32(F)+88))
	er = m.G70
	ah = 1030
	if cv == 0 {
		o = ah
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	s = *(*int32)(unsafe.Add(a, uint32(er)))
	if C == s {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if cw&67108864 == 0 {
		goto aQ
	}
	et = Fn11960(m, C, s)
	a = m.M
	aS = et
aa:
	if aS == 0 {
		o = ah
		goto b
	}
E:
	cB = m.G1
	Fn11952(m, cB+61242, 1030, cB+1743)
	a = m.M
	Fn12132(m, F, b+104, b+100, b+108)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
aR:
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if D != 0 {
		goto aS
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 76004
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cD+77819, b)
	a = m.M
	eE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eE
	h = 1034
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = aW
	if n == aW {
		goto aT
	}
	eW = m.G5
	if n != eW {
		goto aU
	}
aT:
	if n == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	c6 = 0
	V = c6
	W = c6
	c7 = aW
aV:
	Fn12132(m, f, b+96, b+92, b+88)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(f)+92))
	al = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c7
	if al == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	if V == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		goto ac
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if eX == N {
		goto ac
	}
	eY = m.Env.PyException_SetTraceback(m, an, N)
	a = m.M
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = an
	if ao == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		goto K
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	if N == 0 {
		o = h
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		o = h
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		o = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	o = h
	goto b
Q:
	en = m.Env.PyErr_GivenExceptionMatches(m, c, B)
	a = m.M
	if en != 0 {
		goto m
	}
	eo = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	cm = eo
	goto aA
aw:
	ch = 1
	if c == g {
		d = ch
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aK == 0 {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if 1 <= ci {
		goto aX
	}
	ad = 0
	goto n
az:
	ek = m.G14
	if B == ek {
		d = T
		goto a
	}
	aJ = c
aY:
	if aJ == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cg != g {
		aJ = cg
		goto aY
	}
	d = T
	goto a
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if !(1 <= ce) {
		ad = 0
		goto n
	}
	aG = aE + 16
	aH = ce + -1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = base.B2i32(cf == B) | base.B2i32(cf == g)
	if aI != 0 {
		d = aI
		goto a
	}
	if aH != 0 {
		aG = aG + 4
		aH = aH + -1
		goto a0
	}
	d = aI
	goto a
aZ:
	el = m.G14
	ad = base.B2i32(g == el)
	goto n
aW:
	aN = c
a1:
	if aN == 0 {
		goto a2
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cl != g {
		aN = cl
		goto a1
	}
	d = ch
	goto a
aX:
	aL = aK + 16
	aM = ci + -1
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	ck = base.B2i32(cj == g)
	if cj == g {
		d = ck
		goto a
	}
	if aM != 0 {
		aL = aL + 4
		aM = aM + -1
		goto a3
	}
	d = ck
	goto a
a2:
	em = m.G14
	d = base.B2i32(g == em)
	goto a
aQ:
	eu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	if -1 < cw {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if ew&1073741824 == 0 {
		goto e
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if ex&64 == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aP == 0 {
		goto a4
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if cx < 1 {
		o = ah
		goto b
	}
	aQ = aP + 16
	cy = cx
a5:
	ey = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ey == s {
		goto E
	}
	cz = cy + -1
	if cz == 0 {
		o = ah
		goto b
	}
	aQ = aQ + 4
	cy = cz
	goto a5
e:
	eA = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	aS = eA
	goto aa
a4:
	aR = C
a6:
	if aR == 0 {
		goto a7
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aR)+128))
	if cA != s {
		aR = cA
		goto a6
	}
	goto E
a7:
	ez = m.G14
	aS = base.B2i32(s == ez)
	goto aa
aS:
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cE + 1
a8:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	e = m.Env.PyObject_VectorcallMethod(m, eG, b+76, int32(-2147483647), cF)
	a = m.M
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
	if e == 0 {
		eH = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = eH
		h = 1034
		goto c
	}
	eI = m.G31
	if e == eI {
		goto ae
	}
	eJ = m.G30
	if e == eJ {
		goto ae
	}
	eK = m.G5
	if e != eK {
		goto a9
	}
ae:
	eL = m.G31
	cJ = base.B2i32(e == eL)
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if cJ == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if E != 0 {
		goto bb
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM + 76004
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, cM+77819, b+16)
	a = m.M
	eP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eP
	h = 1035
	goto c
bc:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = 1034
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		f = aU
		h = aV
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		f = aU
		h = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aU
	h = aV
	goto c
a9:
	cI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cI < 0 {
		goto bc
	}
	cJ = cI
	goto ba
f:
	cS = m.Env.PyThreadState_Get(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eT == L {
		goto bd
	}
	eU = m.Env.PyException_SetTraceback(m, l, L)
	a = m.M
bd:
	ak = *(*int32)(unsafe.Add(a, uint32(cS)+88))
	*(*int32)(unsafe.Add(a, uint32(cS)+88)) = l
	if ak == 0 {
		goto L
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	eV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = eV
	h = 1036
	goto c
bb:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cN + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ai = m.Env.PyObject_VectorcallMethod(m, eR, b+76, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto ag
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	if ai == 0 {
		eS = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = eS
		h = 1035
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
aU:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c4 + 1
bf:
	U = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if U != 0 {
		goto bg
	}
	aY = 0
ah:
	V = aX
	W = aY
	c7 = n
	goto aV
bg:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		aY = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
	aY = U
	goto ah
}
func Fn13045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, K, dj, ah, ai, aH, aj, aI, ak, aJ, dk, dl, aK, dm, aL int32
	var dn, aM, al, aN, do, aO, dp, aP, am, aQ, dq, aR, dr, aS, an, aT int32
	var ds, L, aU, ao, aV, dt, aW, du, aX, ap, dv, N, dw, dx, dy, O int32
	var aY, aZ, aq, P, a0, a1, Q, a2, ar, as, at, a3, dz, a4, dA, a5 int32
	var a6, dB, a7, dC, a8, a9, dD, ba, dE, dF, dG, R, bb, dH, bc, dI int32
	var bd, dJ, g, s, au, av, aw, l, be, bf, bg, dK, ax, dL, x, bh int32
	var u, dM, bi, bj, bk, dN, dO, dP, S, bl, bm, T, bn, bo, U, bp int32
	var bq, V, br, bs, W, bt, bu, bv, bw, dQ, dR, dS, bx, n, dT, dU int32
	var ay, az, by, bz, bA, bB, bC, y, v, bD, f, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, dV, aA, dW, z, bM, bN, dX, dY, dZ, bO, o, d0, d1 int32
	var aB, aC, bP, bQ, bR, bS, A, w, bT, bU, B, bV, bW, bX, bY, bZ int32
	var b0, b1, d2, b2, d3, d4, d5, d6, C, b3, d7, d8, b4, D, b5, d9 int32
	var b6, ea, b7, b8, eb, ec, b9, ca, cb, cc, cd, ce, cf, h, i, ed int32
	var ee, ef, eg, cg, ch, ci, cj, eh, ei, ck, cl, cm, cn, co, j, cp int32
	var ej, aD, ek, E, cq, cr, el, em, en, cs, p, eo, ct, ep, cu, eq int32
	var er, q, cv, cw, es, et, aE, aF, cx, cy, cz, cA, cB, k, r, cC int32
	var eu, t, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, X, F, G, H, cS, Y, cT, cU, cV, cW, cX, cY, cZ, c0, c int32
	var d, e, c1, Z, I, aa, c2, c3, c4, c5, ab, c6, c7, ac, c8, c9 int32
	var ad, da, db, ae, dc, dd, af, de, df, ag, dg, dh, J int32
	var aG, ev, ew, ex int64
	_, _, _ = dy, dM, dP
	di = m.G0
	b = di - 128
	m.G0 = b
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	K = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	ev = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto d
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 84074
	dM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ah
	}
	bi = u + 6360
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 1 {
		goto aj
	}
	bj = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	if l2 < 1 {
		goto al
	}
	bk = u + 30796
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, u+124823, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	bv = m.G1
	Fn12972(m, bv+84067, 235, bv+3058)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto A
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto n
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		J = I
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		J = I
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		J = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	J = I
	goto c
a:
	c1 = m.G1
	Fn12972(m, c1+84067, d, c1+3058)
	a = m.M
	Z = c
	I = 0
	aa = e
	goto z
o:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G43
	if dT == dU {
		goto an
	}
	bC = b + 68
	y = n
	v = 0
	bD = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	f = Fn12971(m, y, bC, bD)
	a = m.M
	if v == 0 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if f != 0 {
		goto ap
	}
	c = l
	d = 237
	e = g
	goto a
aq:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto D
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bw, dR)
	a = m.M
	if dS != 0 {
		goto ar
	}
	c = l
	d = 237
	e = g
	goto a
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
at:
	bg = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[101])))
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[102])))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ax, dL)
	a = m.M
	if x == 0 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		n = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
	n = x
	goto o
v:
	aq = 0
	switch l2 + -1 {
	case 0:
		ar = aq
		as = aq
		goto E
	case 1:
		a1 = aq
		goto F
	case 2:
		goto au
	default:
		goto ag
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
w:
	dk = m.G1
	dl = Fn13018(m, l3, l1+l2<<2, b+64, b+96, l2, ah, dk+84074)
	a = m.M
	if dl < 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK != 0 {
		al = aK
		goto av
	}
	dm = m.G30
	aL = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aL {
		goto aw
	}
	dn = m.G30
	*(*int32)(unsafe.Add(a, uint32(dn))) = aL + 1
aw:
	aM = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	al = aM
av:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		am = aN
		goto ax
	}
	do = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aO {
		goto ay
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aO + 1
ay:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	am = aP
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		an = aQ
		goto az
	}
	dq = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aR {
		goto aA
	}
	dr = m.G31
	*(*int32)(unsafe.Add(a, uint32(dr))) = aR + 1
aA:
	aS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	an = aS
az:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT != 0 {
		ao = aT
		goto aB
	}
	ds = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[100])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ao = L
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		ap = aV
		goto aD
	}
	dt = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aW {
		goto aE
	}
	du = m.G30
	*(*int32)(unsafe.Add(a, uint32(du))) = aW + 1
aE:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ap = aX
aD:
	if l2 != 0 {
		g = am
		s = al
		au = an
		av = ao
		aw = ap
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dv != 0 {
		g = am
		s = al
		au = an
		av = ao
		aw = ap
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 84074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125401
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, N+124823, b+32)
	a = m.M
	goto d
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto x
af:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto y
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if as != 0 {
		a6 = as
		goto aJ
	}
	dz = m.G30
	a4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < a4 {
		goto aK
	}
	dA = m.G30
	*(*int32)(unsafe.Add(a, uint32(dA))) = a4 + 1
aK:
	a5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = a5
aJ:
	if ar != 0 {
		a9 = ar
		goto aL
	}
	dB = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < a7 {
		goto aM
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = a7 + 1
aM:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = a8
aL:
	dD = m.G31
	ba = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ba {
		goto aN
	}
	dE = m.G31
	*(*int32)(unsafe.Add(a, uint32(dE))) = ba + 1
aN:
	dF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dF
	dG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[100])))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dH = m.G30
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bc {
		goto aP
	}
	dI = m.G30
	*(*int32)(unsafe.Add(a, uint32(dI))) = bc + 1
aP:
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	dJ = m.G31
	g = a9
	s = a6
	au = dJ
	av = R
	aw = bd
	goto q
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	ar = a1
	as = Q
	goto E
au:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	a1 = P
	goto F
ah:
	bi = u + 7330
	goto ai
aj:
	bj = 1
	goto ak
al:
	bk = u + 125401
	goto am
D:
	bx = Fn12978(m, ax)
	a = m.M
	if bx != 0 {
		n = bx
		goto o
	}
	c = l
	d = 237
	e = g
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
an:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + 1
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bC = b + 64
	y = ay
	v = az
	bD = 2
	goto ao
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bK = m.G5
	if g != bK {
		goto aU
	}
	h = f
	i = bK
aV:
	ed = m.G31
	if s == ed {
		goto I
	}
	ee = m.G30
	if s == ee {
		goto I
	}
	ef = m.G5
	if s != ef {
		goto aW
	}
I:
	eg = m.G31
	ch = base.B2i32(s == eg)
aX:
	if ch == 0 {
		j = h
		goto J
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ci + 1
aY:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ck = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483647), cj)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto K
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if ck != 0 {
		goto aZ
	}
	c = h
	d = 245
	e = i
	goto a
r:
	c = f
	d = 242
	e = g
	goto a
L:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	c = cX
	d = cY
	e = cZ
	goto a
M:
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	if cS != 0 {
		c = F
		d = G
		e = H
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		c = F
		d = G
		e = H
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		c = F
		d = G
		e = H
		goto a
	}
	cX = F
	cY = G
	cZ = H
	c0 = Y
	goto L
O:
	X = f
	F = f
	G = 243
	H = B
	cS = cQ
	Y = cR
	goto M
aU:
	bL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[101])))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[102])))
	dW = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aA, dW)
	a = m.M
	if z == 0 {
		goto a0
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		o = z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bM + 1
	o = z
P:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d1 = m.G43
	if d0 == d1 {
		goto a1
	}
	A = o
	w = 0
	bT = b + 68
	bU = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	B = Fn12971(m, A, bT, bU)
	a = m.M
	if w == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if B == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
a3:
	d2 = m.G37
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < b2 {
		goto a4
	}
	d3 = m.G37
	*(*int32)(unsafe.Add(a, uint32(d3))) = b2 + 1
a4:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[104])))
	d6 = m.G37
	C = m.Env.PyNumber_Add(m, d5, B)
	a = m.M
	if C != 0 {
		goto a5
	}
	cQ = 0
	cR = d6
	goto O
a0:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a6
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bN, dY)
	a = m.M
	if dZ == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bO = Fn12978(m, aA)
	a = m.M
	if bO == 0 {
		goto r
	}
	o = bO
	goto P
a1:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bP + 1
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	A = aB
	w = aC
	bT = b + 64
	bU = 2
	goto a2
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	b3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[106])))
	b4 = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	D = m.Env.PyObject_VectorcallMethod(m, d8, b+64, int32(-2147483645), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		goto T
	}
	d9 = m.G37
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = b6
	if b6 != 0 {
		goto T
	}
	ea = m.G37
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if D == 0 {
		cQ = 1
		cR = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	b9 = m.Env.PyObject_VectorcallMethod(m, ec, b+64, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if b9 == 0 {
		c = f
		d = 243
		e = B
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	h = b9
	i = B
	goto aV
aW:
	cg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cg {
		ch = cg
		goto aX
	}
	c = h
	d = 244
	e = i
	goto a
J:
	cp = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[101])))
	aD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[108])))
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aD, ek)
	a = m.M
	if E == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		p = E
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cq + 1
	p = E
Y:
	eo = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[109])))
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cu == 0 {
		goto ba
	}
	eq = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, p, ct)
	a = m.M
	q = eq
bb:
	if q != 0 {
		goto bc
	}
	X = p
	F = j
	G = 246
	H = i
	cS = 1
	Y = 0
	goto M
aZ:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	j = ck
	goto J
a9:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aa
	}
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cr, em)
	a = m.M
	if en != 0 {
		goto bd
	}
	c = j
	d = 246
	e = i
	goto a
aa:
	cs = Fn12978(m, aD)
	a = m.M
	if cs != 0 {
		p = cs
		goto Y
	}
	c = j
	d = 246
	e = i
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ba:
	er = m.Env.PyObject_GetAttr(m, p, ct)
	a = m.M
	q = er
	goto bb
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	es = *(*int32)(unsafe.Add(a, uint32(q)+4))
	et = m.G43
	if es == et {
		goto be
	}
	cB = b + 64 | 4
	k = 0
	r = q
	cC = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	eu = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[110])))
	if t == 0 {
		goto bg
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bh:
	cE = m.Env.PyObject_Vectorcall(m, r, cB, cC, t)
	a = m.M
	if k == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if cE != 0 {
		Z = j
		I = cE
		aa = i
		goto z
	}
	c = j
	d = 246
	e = i
	goto a
be:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	cB = b + 64
	k = aF
	r = aE
	cC = 2
	goto bf
bg:
	if k == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(cN <= 1073741823) {
		c = j
		d = 246
		e = i
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	cP = 246
	if cO != 0 {
		c = j
		d = cP
		e = i
		goto a
	}
	cX = j
	cY = cP
	cZ = i
	c0 = r
	goto L
}
func Fn13316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, dz, b, bs, ax, bt, aT, bu, aU, bv, aV, bw, dA, dB, aW, bx int32
	var aX, by, aY, bz, ay, dC, dD, dE, dF, dG, bA, bB, aZ, a0, dH, a1 int32
	var a2, E, F, dI, dJ, dK, dL, bC, dM, c, f, a3, a4, bD, dN, dO int32
	var a5, dP, dQ, dR, dS, dT, bE, bF, bG, dU, U, dV, bH, dW, dX, dY int32
	var dZ, d0, a6, bI, d1, d2, d3, d4, a7, d5, d6, d7, d8, v, az, aA int32
	var bJ, bK, w, G, V, aB, a8, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, d, d9, a9, ea, eb, ec, ed, ee, ef, eg, u, e int32
	var ba, bY, bZ, b0, eh, bb, ei, W, b1, b2, ej, ek, el, b3, h, b4 int32
	var em, bc, en, X, b5, b6, eo, ep, eq, b7, x, Y, b8, b9, ca, er int32
	var es, bd, be, cb, cc, cd, ce, H, Z, cf, cg, j, ch, ci, cj, ck int32
	var cl, cm, cn, et, bf, eu, aa, co, cp, ev, ew, ex, cq, k, ey, ez int32
	var bg, bh, cr, cs, ct, cu, ab, cv, I, cw, y, cx, cy, cz, cA, J int32
	var ac, bi, cB, eA, bj, eB, ad, cC, cD, eC, eD, eE, cE, g, cF, eF int32
	var bk, eG, ae, cG, cH, eH, eI, eJ, cI, z, af, cJ, cK, eK, eL, bl int32
	var bm, cL, cM, cN, cO, ag, K, cP, cQ, bn, cR, cS, cT, cU, cV, cW int32
	var cX, cY, ah, cZ, c0, aC, l, n, o, i, p, q, r, s, c1, c2 int32
	var bo, L, N, O, P, Q, R, S, c3, c4, ai, aj, ak, al, am, an int32
	var aD, aE, aF, aG, aH, aI, c5, c6, A, ao, ap, aJ, B, c7, c8, c9 int32
	var da, db, bp, aK, aL, dc, aq, ar, as, dd, de, C, D, df, dg, at int32
	var T, dh, di, dj, dk, t, aM, dl, dm, aN, dn, do, aO, dp, dq, au int32
	var aP, eM, eN, eO, aQ, dr, ds, aR, dt, du, aS, dv, dw, dx, av int32
	var eP, eQ int64
	var eR, bq, eS, eT, eU, dy, aw, eV, eW float64
	_, _ = dE, eO
	br = 0
	dz = m.G0
	b = dz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bs = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eQ
	if l3 == br {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto f
	}
	if ax == 0 {
		goto A
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 93873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 30796
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ay+124823, b)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aR == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	dx = m.G1
	Fn13246(m, dx+93864, 99, dx+828)
	a = m.M
	av = 0
h:
	m.G0 = b + 96
	return av
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ == 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dr {
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ds
	if ds != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 93873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 30796
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aP+124823, b+32)
	a = m.M
	goto f
ao:
	au = F + 2
	goto b
ap:
	au = F + 3
	goto b
aq:
	au = l2 + a0
	goto b
i:
	dM = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[113])))
	if f == a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G35
	if bD != dN {
		goto ar
	}
	eR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bq = eR
E:
	bG = base.F64_eq(bq, float64(0))
as:
	if bG != 0 {
		goto D
	}
	dU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[114])))
	dV = m.G5
	if U == dV {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G35
	if bH != dW {
		goto at
	}
	eS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eT = *(*float64)(unsafe.Add(a, uint32(U)+8))
	if base.F64_le(eS, eT) != 0 {
		goto r
	}
au:
	w = Fn13288(m, c, f)
	a = m.M
	if w != 0 {
		goto av
	}
	T = 105
c:
	dh = m.G1
	Fn13246(m, dh+93864, T, dh+828)
	a = m.M
	t = 0
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aM == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		av = t
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dp {
		av = t
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dq
	if dq != 0 {
		av = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	av = t
	goto h
G:
	bA = 3
	bB = l2 & bA
	if bB == bA {
		a2 = l2
		goto aw
	}
	aZ = b + 64 + l2<<2
	a0 = 0
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dH == 0 {
		goto aq
	}
	a1 = a0 + 1
	if bB^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto ax
	}
	a2 = l2 + a1
aw:
	if uint32(l2) < 3 {
		goto i
	}
	E = b + 64 + a2<<2
	F = a2
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if dI == 0 {
		au = F
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dJ != 0 {
		goto az
	}
	au = F + 1
	goto b
al:
	dF = m.G1
	dG = Fn13286(m, l3, bt, b+80, b+64, l2, ax, dF+93873)
	a = m.M
	if dG < 0 {
		goto f
	}
	goto G
A:
	if l2 != 3 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	goto i
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	dA = m.G1
	dB = Fn13286(m, l3, bt, b+80, b+64, l2, ax, dA+93873)
	a = m.M
	if dB < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto G
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	goto B
am:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	goto C
az:
	dK = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dK == 0 {
		goto ao
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dL == 0 {
		goto ap
	}
	bC = F + 4
	if bC != 3 {
		E = E + 16
		F = bC
		goto ay
	}
	goto i
aG:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = c
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = c
	t = at
	goto d
D:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto aG
	}
	T = 101
	goto c
H:
	bF = Fn13297(m, bE)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto as
	}
	T = 100
	goto c
aK:
	dT = m.Env.PyObject_RichCompare(m, f, a3, int32(2))
	a = m.M
	bE = dT
	goto H
aL:
	dQ = m.G35
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+100))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, a3, f, 2)
	a = m.M
	bE = dS
	goto H
ar:
	dO = m.G36
	if bD != dO {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a5&1 != 0 {
		bq = float64(0)
		goto E
	}
	if 15 < uint32(a5) {
		goto aL
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = base.F64_convert_i32_s(dP * (1 - a5&2))
	goto E
j:
	if D == 0 {
		t = C
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		t = C
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		t = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	goto d
u:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dd {
		C = aq
		D = as
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = de
	if de != 0 {
		C = aq
		D = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	C = aq
	D = as
	goto j
k:
	dc = m.G1
	Fn13246(m, dc+93864, aK, dc+828)
	a = m.M
	aq = 0
	ar = d
	as = aL
	goto u
l:
	if A == 0 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto w
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	db = m.G1
	Fn13246(m, db+93864, aJ, db+828)
	a = m.M
	bp = 0
	if ao == bp {
		C = bp
		D = ap
		goto j
	}
	aq = bp
	ar = ao
	as = ap
	goto u
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		A = aD
		ao = aF
		ap = aG
		aJ = aH
		B = aI
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		A = aD
		ao = aF
		ap = aG
		aJ = aH
		B = aI
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	A = aD
	ao = aF
	ap = aG
	aJ = aH
	B = aI
	goto l
m:
	if aj == 0 {
		A = ai
		ao = ak
		ap = al
		aJ = am
		B = an
		goto l
	}
	aD = ai
	aE = aj
	aF = ak
	aG = al
	aH = am
	aI = an
	goto I
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		ai = L
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		ai = L
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ai = L
	aj = O
	ak = P
	al = Q
	am = R
	an = S
	goto m
J:
	bo = 0
	L = bo
	N = h
	O = bo
	P = d
	Q = e
	R = 107
	S = bo
	goto n
a:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if n == 0 {
		ai = l
		aj = o
		ak = p
		al = q
		am = r
		an = s
		goto m
	}
	L = l
	N = n
	O = o
	P = p
	Q = q
	R = r
	S = s
	goto n
e:
	d9 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[115])))
	ea = m.G5
	if a9 == ea {
		goto aM
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G35
	if eb != ec {
		goto aN
	}
	eV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eW = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	ed = m.Env.PyFloat_FromDouble(m, base.F64_mul(eV, eW))
	a = m.M
	u = ed
L:
	if u != 0 {
		goto aO
	}
	aK = 106
	aL = 0
	goto k
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bX
	goto e
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		d = aB
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		d = aB
		goto e
	}
	bW = G
	bX = aB
	goto M
O:
	bR = 0
	l = bL
	n = bM
	o = bN
	i = bO
	p = bR
	q = bR
	r = bP
	s = bQ
	goto a
r:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d1 = m.G35
	d2 = m.G1
	if bI != d1 {
		goto aQ
	}
	eU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aw = eU
o:
	d8 = m.Env.PyFloat_FromDouble(m, base.F64_add(aw, float64(1)))
	a = m.M
	v = d8
aR:
	if v != 0 {
		goto aS
	}
	T = 103
	goto c
P:
	if 0 <= a6 {
		goto aT
	}
	T = 102
	goto c
F:
	dZ = m.Env.PyObject_RichCompare(m, c, U, int32(1))
	a = m.M
	d0 = Fn13297(m, dZ)
	a = m.M
	a6 = d0
	goto P
at:
	dX = m.G36
	if bH != dX {
		goto F
	}
	if c == U {
		goto r
	}
	dY = Fn13303(m, c, U)
	a = m.M
	a6 = dY
	goto P
aT:
	if a6 == 0 {
		goto au
	}
	goto r
aQ:
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[116])))
	d4 = m.G36
	if bI != d4 {
		goto aU
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 != 0 {
		aw = float64(0)
		goto o
	}
	if 15 < uint32(a7) {
		goto aV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = base.F64_convert_i32_s(d5 * (1 - a7&2))
	goto o
aU:
	d7 = m.Env.PyNumber_Add(m, d3, f)
	a = m.M
	v = d7
	goto aR
aV:
	dy = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(dy, float64(-1)) != 0 {
		aw = dy
		goto o
	}
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		aw = float64(-1)
		goto o
	}
	T = 103
	goto c
aS:
	az = Fn13317(m, c, v)
	a = m.M
	if az == 0 {
		aA = 0
		bL = aA
		bM = aA
		bN = aA
		bO = v
		bP = 103
		bQ = aA
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		d = az
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK == 0 {
		bW = v
		bX = az
		goto M
	}
	d = az
	goto e
av:
	G = Fn13317(m, c, f)
	a = m.M
	if G == 0 {
		V = 0
		L = V
		N = w
		O = V
		P = V
		Q = V
		R = 105
		S = V
		goto n
	}
	aB = Fn13289(m, w, G)
	a = m.M
	if aB != 0 {
		goto aP
	}
	a8 = 0
	bL = a8
	bM = w
	bN = a8
	bO = G
	bP = 105
	bQ = a8
	goto O
aM:
	ef = m.G5
	eg = m.Env.PyNumber_Multiply(m, ef, c)
	a = m.M
	u = eg
	goto L
aN:
	ee = Fn13287(m, a9, c)
	a = m.M
	u = ee
	goto L
aO:
	e = Fn13289(m, u, d)
	a = m.M
	if e == 0 {
		ba = 0
		aD = ba
		aE = u
		aF = d
		aG = ba
		aH = 106
		aI = ba
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	b0 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[117])))
	bb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[118])))
	ei = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eh, bb, ei)
	a = m.M
	if W == 0 {
		goto aW
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		h = W
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b1 + 1
	h = W
R:
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[117])))
	bc = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[119])))
	en = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, em, bc, en)
	a = m.M
	if X == 0 {
		goto aX
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		x = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b5 + 1
	x = X
S:
	Y = Fn13288(m, a4, x)
	a = m.M
	if Y != 0 {
		goto aY
	}
	b8 = 0
	L = x
	N = h
	O = b8
	P = d
	Q = e
	R = 107
	S = b8
	goto n
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto T
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, b2, ek)
	a = m.M
	if el != 0 {
		goto aZ
	}
	aK = 107
	aL = e
	goto k
T:
	b3 = Fn13318(m, bb)
	a = m.M
	if b3 != 0 {
		h = b3
		goto R
	}
	aK = 107
	aL = e
	goto k
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aX:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a0
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b6, ep)
	a = m.M
	if eq == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b7 = Fn13318(m, bc)
	a = m.M
	if b7 == 0 {
		goto J
	}
	x = b7
	goto S
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	er = *(*int32)(unsafe.Add(a, uint32(h)+4))
	es = m.G43
	if er == es {
		goto a1
	}
	H = 0
	Z = h
	cf = b + 80 | 4
	cg = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	j = Fn13266(m, Z, cf, cg)
	a = m.M
	if H == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if j != 0 {
		goto a3
	}
	aK = 107
	aL = e
	goto k
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	H = be
	Z = bd
	cf = b + 80
	cg = 4
	goto a2
a3:
	cn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[117])))
	bf = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[118])))
	eu = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, et, bf, eu)
	a = m.M
	if aa == 0 {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		k = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = co + 1
	k = aa
Y:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ez = m.G43
	if ey == ez {
		goto a7
	}
	ab = k
	cv = b + 80 | 4
	I = 0
	cw = -2147483645
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	y = Fn13266(m, ab, cv, cw)
	a = m.M
	if I == 0 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	J = 107
	ac = 0
	if y != 0 {
		goto a9
	}
	bi = 0
	l = bi
	n = bi
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = bi
	goto a
aa:
	aC = 0
	l = aC
	n = aC
	o = aC
	i = j
	p = d
	q = e
	r = 107
	s = aC
	goto a
a6:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ba
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cp, ew)
	a = m.M
	if ex == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cq = Fn13318(m, bf)
	a = m.M
	if cq == 0 {
		goto aa
	}
	k = cq
	goto Y
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	ab = bg
	cv = b + 80
	I = bh
	cw = 4
	goto a8
a9:
	cB = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[117])))
	bj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[118])))
	eB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eA, bj, eB)
	a = m.M
	if ad == 0 {
		goto bd
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		g = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
	g = ad
ac:
	cF = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[117])))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[119])))
	eG = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eF, bk, eG)
	a = m.M
	if ae == 0 {
		goto be
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		z = ae
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG + 1
	z = ae
ad:
	af = Fn13289(m, a4, z)
	a = m.M
	if af == 0 {
		l = g
		n = y
		o = ac
		i = j
		p = d
		q = e
		r = J
		s = z
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = m.G43
	if eK == eL {
		goto bf
	}
	ag = g
	K = 0
	cP = b + 80 | 4
	cQ = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bn = Fn13266(m, ag, cP, cQ)
	a = m.M
	if K == 0 {
		goto z
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cX = 0
	if bn != 0 {
		goto bh
	}
	cY = 0
	l = cY
	n = y
	o = cY
	i = j
	p = d
	q = e
	r = J
	s = cX
	goto a
ah:
	l = 0
	n = y
	o = cZ
	i = j
	p = d
	q = e
	r = J
	s = c0
	goto a
ai:
	cZ = ac
	c0 = 0
	goto ah
bd:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bi
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cD, eD)
	a = m.M
	if eE == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cE = Fn13318(m, bj)
	a = m.M
	if cE == 0 {
		goto ai
	}
	g = cE
	goto ac
be:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto aj
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cH, eI)
	a = m.M
	if eJ != 0 {
		goto bj
	}
	l = g
	n = y
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = 0
	goto a
aj:
	cI = Fn13318(m, bk)
	a = m.M
	if cI != 0 {
		z = cI
		goto ad
	}
	l = g
	n = y
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = 0
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bf:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + 1
bk:
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM + 1
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ak
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	ag = bl
	K = bm
	cP = b + 80
	cQ = 4
	goto bg
bh:
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah == 0 {
		cZ = bn
		c0 = cX
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = j
	aq = ah
	ar = d
	as = e
	goto u
}
func Fn13767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, eW, b, k, bN, bO, eX, a9, eY, S, bP, bQ, eZ, e0, e1, bR int32
	var v, e2, bS, e3, bT, e4, e5, s, aC, bU, bV, e6, e7, aD, T, bW int32
	var bX, bY, bZ, e8, e9, b0, fa, ba, fb, b1, b2, z, U, V, b3, b4 int32
	var q, b5, b6, b7, b8, b9, ca, cb, cc, fc, fd, cd, ce, cf, aE, cg int32
	var fe, ch, ci, cj, ck, ff, bb, aF, aG, aH, cl, d, aI, W, cm, e int32
	var l, f, fg, fh, cn, fi, bc, co, bd, cp, be, cq, bf, cr, cs, fj int32
	var fk, fl, ct, cu, cv, cw, g, x, cx, fm, fn, cy, cz, aJ, cA, fo int32
	var cB, bg, cC, cD, X, fp, fq, fr, fs, bh, cE, cF, cG, ft, fu, fv int32
	var aK, cH, bi, cI, cJ, cK, bj, Y, Z, cL, cM, o, cN, cO, fw, bk int32
	var A, aa, fx, fy, cP, cQ, cR, cS, cT, i, j, cU, cV, cW, cX, w int32
	var fz, bl, B, fA, cY, bm, cZ, bn, c0, fB, C, n, p, c1, fC, bo int32
	var fD, ab, c2, c3, fE, fF, fG, c4, t, fH, fI, aL, D, c5, c6, c7 int32
	var c8, fJ, c9, bp, fK, da, ac, db, ad, E, dc, dd, r, de, df, dg int32
	var dh, di, dj, dk, aM, dl, fL, fM, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, aN, dy, dz, dA, y, dB, ae, dC, af, dD, c, u int32
	var dE, fN, bq, fO, ag, dF, dG, fP, fQ, fR, dH, h, fS, fT, fU, fV int32
	var dI, fW, dJ, br, dK, dL, bs, dM, fX, dN, bt, dO, fY, ah, dP, bu int32
	var bv, dQ, fZ, dR, bw, R, f0, f1, f2, aO, bx, dS, by, dT, f3, dU int32
	var bz, dV, f4, dW, ai, bA, f5, aP, dX, dY, f6, f7, aQ, dZ, d0, d1 int32
	var d2, d3, d4, bB, aR, d5, d6, d7, d8, aS, d9, ea, eb, ec, ed, ee int32
	var bC, ef, eg, aT, eh, ei, ej, ek, el, aU, em, en, bD, bE, bF, bG int32
	var eo, aV, ep, eq, er, es, et, eu, ev, ew, ex, f8, ey, ez, f9, ga int32
	var gb, bH, bI, aj, ak, al, am, an, ao, ap, eA, eB, F, G, H, I int32
	var J, K, aW, aX, aY, aZ, a0, a1, eC, eD, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, eE, eF, a2, a3, a4, L, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, bJ, eP, eQ, gc, a5, a6, bK, a7, bL, a8, eR, N, O int32
	var P, Q, eS, eT, eU, eV, aA, aB int32
	_, _, _, _ = fs, fv, f7, gb
	bM = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	k = m.Env.PyList_New(m, bM)
	a = m.M
	if k != 0 {
		goto au
	}
	bN = m.G1
	Fn13705(m, bN+56219, 71, bN+2899)
	a = m.M
	aA = b
	aB = bM
g:
	m.G0 = aA + 64
	return aB
au:
	bO = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[120])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[121])))
	eY = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a9, eY)
	a = m.M
	if S == 0 {
		goto av
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		v = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bP + 1
	v = S
J:
	e2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[122])))
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bT == 0 {
		goto aw
	}
	e4 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, v, bS)
	a = m.M
	s = e4
ax:
	if s != 0 {
		goto ay
	}
	aC = 0
	aW = v
	aX = aC
	aY = 72
	aZ = aC
	a0 = aC
	a1 = aC
az:
	eC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eC {
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eD
	if eD != 0 {
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aq = aX
	ar = aY
	as = aZ
	at = a0
	au = a1
k:
	if aq == 0 {
		a2 = ar
		a3 = as
		a4 = at
		L = au
		goto l
	}
	av = aq
	aw = ar
	ax = as
	ay = at
	az = au
K:
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		a2 = aw
		a3 = ax
		a4 = ay
		L = az
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		a2 = aw
		a3 = ax
		a4 = ay
		L = az
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	a2 = aw
	a3 = ax
	a4 = ay
	L = az
l:
	if L == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	eI = b
	eJ = k
	eK = a3
	eL = a2
	eM = a4
aA:
	eN = m.G1
	Fn13705(m, eN+56219, eL, eN+2899)
	a = m.M
	eO = eI
	bJ = eJ
	eP = eK
	eQ = eM
aB:
	gc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	a5 = eO
	a6 = 0
	bK = bJ
	a7 = eP
	bL = gc
	a8 = eQ
aC:
	if 1073741823 < bL {
		N = a5
		O = a6
		P = a7
		Q = a8
		goto n
	}
	eR = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eR
	if eR != 0 {
		N = a5
		O = a6
		P = a7
		Q = a8
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	N = a5
	O = a6
	P = a7
	Q = a8
n:
	if P == 0 {
		goto o
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		aA = N
		aB = O
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		aA = N
		aB = O
		goto g
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		aA = N
		aB = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aA = N
	aB = O
	goto g
c:
	if F == 0 {
		aq = G
		ar = H
		as = I
		at = J
		au = K
		goto k
	}
	aW = F
	aX = G
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto az
p:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		F = ak
		G = al
		H = am
		I = an
		J = ao
		K = ap
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		F = ak
		G = al
		H = am
		I = an
		J = ao
		K = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	F = ak
	G = al
	H = am
	I = an
	J = ao
	K = ap
	goto c
q:
	aj = g
	ak = 0
	al = d
	am = bH
	an = e
	ao = f
	ap = bI
	goto p
L:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	f8 = Fn13769(m)
	a = m.M
	if f8 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ev
	ey = m.G1
	if A != 0 {
		goto aE
	}
	ez = 30796
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	f9 = m.G25
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, ey+60307, b+32)
	a = m.M
aD:
	F = A
	G = d
	H = 72
	I = e
	J = f
	K = 0
	goto c
N:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = C
	if aV == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto s
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto t
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if bD == 0 {
		F = bE
		G = d
		H = bF
		I = i
		J = j
		K = bG
		goto c
	}
	aj = bD
	ak = bE
	al = d
	am = bF
	an = i
	ao = j
	ap = bG
	goto p
O:
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < em {
		goto P
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = en
	if en != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	F = eh
	G = el
	H = 72
	I = ei
	J = ej
	K = ek
	goto c
aG:
	aT = 0
	eh = aT
	ei = aT
	ej = aT
	ek = aT
	el = aD
	aU = T
	goto O
Q:
	ef = m.G1
	Fn13705(m, ef+56219, 72, ef+2899)
	a = m.M
	eg = 0
	eO = b
	bJ = k
	eP = eg
	eQ = eg
	goto aB
av:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aH
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bQ, e0)
	a = m.M
	if e1 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bR = Fn13707(m, a9)
	a = m.M
	if bR == 0 {
		goto Q
	}
	v = bR
	goto J
aw:
	e5 = m.Env.PyObject_GetAttr(m, v, bS)
	a = m.M
	s = e5
	goto ax
ay:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e7 = m.G43
	if e6 != e7 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
aK:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	e8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[123])))
	if b0 == 0 {
		goto aG
	}
	b2 = b + 52
	z = b0
	U = aD
	V = T
	b3 = 1
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b4 + 1
aM:
	q = m.Env.PyObject_Vectorcall(m, U, b2, b3, z)
	a = m.M
	if V == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	if q != 0 {
		goto aN
	}
	cb = 0
	eI = b
	eJ = k
	eK = cb
	eL = 72
	eM = cb
	goto aA
aO:
	bC = 0
	av = s
	aw = 72
	ax = bC
	ay = bC
	az = bC
	goto K
aI:
	fa = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	fb = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[123])))
	if b1 == ba {
		goto aO
	}
	b2 = b + 56
	z = b1
	U = s
	V = ba
	b3 = -2147483648
	goto aL
aN:
	cc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G20
	if cc == fc {
		goto aP
	}
	fd = m.G21
	if cc != fd {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if cd <= 1073741823 {
		goto aR
	}
	d = q
	aI = 0
	W = 0
v:
	cm = 0
	e = cm
	l = aI
	f = cm
b:
	if W != 0 {
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fg != fh {
		goto aT
	}
	if cn <= l {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fi+l<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	if co < 1073741824 {
		be = bc
		cq = co
		goto V
	}
	bf = bc
W:
	g = bf
	x = l + 1
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fm = m.G21
	if cx == fm {
		goto aV
	}
	fn = m.G20
	if cx != fn {
		goto aW
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		X = cy
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cA {
		cB = cz
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA + 1
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fo
aX:
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cC <= 1073741823 {
		cJ = cC
		cK = aJ
		bj = bg
		goto Y
	}
	Y = aJ
	Z = bg
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		i = Y
		j = Z
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cR = g
		cS = Y
		cT = Z
		goto aa
	}
	i = Y
	j = Z
i:
	if e == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto w
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bl = fz
aY:
	B = *(*int32)(unsafe.Add(a, uint32(bl)))
	if B == 0 {
		goto aZ
	}
	fA = m.G5
	if B != fA {
		goto a0
	}
aZ:
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cY != 0 {
		bl = cY
		goto aY
	}
	bm = 0
	C = bm
	n = bm
	p = bm
a1:
	c1 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[120])))
	bo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[124])))
	fD = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bo, fD)
	a = m.M
	if ab == 0 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c2 {
		t = ab
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2 + 1
	t = ab
ab:
	fH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fI = m.G43
	if fH != fI {
		goto a3
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c5 + 1
a4:
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c6 + 1
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto ac
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	fJ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[125])))
	if c9 == 0 {
		goto a6
	}
	ac = aL
	db = b + 52
	ad = D
	E = c9
	dc = 2
a7:
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dd + 1
a8:
	r = m.Env.PyObject_Vectorcall(m, ac, db, dc, E)
	a = m.M
	if ad == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if r == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dk <= aM {
		goto af
	}
	if aM <= dk>>1 {
		goto af
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM + 1
	fL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(fL+aM<<2))) = r
ba:
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if n == 0 {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto A
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if p == 0 {
		e = i
		l = x
		f = j
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		e = i
		l = x
		f = j
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		e = i
		l = x
		f = j
		goto b
	}
bb:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = i
	l = x
	f = j
	goto b
ah:
	if 1073741823 < bb {
		d = aF
		aI = aG
		W = aH
		goto v
	}
	cl = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		d = aF
		aI = aG
		W = aH
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = aF
	aI = aG
	W = aH
	goto v
aQ:
	aE = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aE != 0 {
		goto bc
	}
	cg = 0
	ci = cg
	cj = cg
bd:
	ck = 0
	aj = q
	ak = ck
	al = ci
	am = 72
	an = 0
	ao = cj
	ap = ck
	goto p
aR:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	cf = 0
	bb = ce
	aF = q
	aG = cf
	aH = cf
	goto ah
be:
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = ff
	aF = aE
	aG = -1
	aH = ch
	goto ah
bc:
	fe = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if ch != 0 {
		goto be
	}
	ci = aE
	cj = 0
	goto bd
h:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if cv <= 1073741823 {
		goto bf
	}
	N = b
	O = k
	P = e
	Q = f
	goto n
aS:
	cr = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cr != 0 {
		g = cr
		x = l
		goto aU
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto h
	}
	fj = m.G22
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn13765(m, cs, fk)
	a = m.M
	if fl != 0 {
		goto bg
	}
	av = d
	aw = 72
	ax = e
	ay = f
	az = 0
	goto K
V:
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + 1
	bf = be
	goto W
aT:
	if cn <= l {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cp {
		bf = bd
		goto W
	}
	be = bd
	cq = cp
	goto V
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bf:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	a5 = b
	a6 = k
	bK = k
	a7 = e
	bL = cw
	a8 = f
	goto aC
aa:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	i = cS
	j = cT
	goto i
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	fw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	A = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if A != 0 {
		goto bi
	}
	ev = 0
	goto L
ak:
	bH = 72
	bI = 0
	goto q
aW:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bh
	}
	goto ak
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cJ + 1
	Y = cK
	Z = bj
	goto Z
bj:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cH + 1
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cI {
		Y = aK
		Z = bi
		goto Z
	}
	cJ = cI
	cK = aK
	bj = bi
	goto Y
X:
	if X < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = m.G1
	fq = m.G25
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, fp+124907, b)
	a = m.M
	goto ak
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bj
	}
	X = cD
	goto X
bl:
	bh = 0
	cE = 72
	if X < bh {
		bH = cE
		bI = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cF = m.G1
	if X != 0 {
		goto bm
	}
	cG = 30796
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	ft = m.G25
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, cF+60307, b+16)
	a = m.M
	bH = cE
	bI = bh
	goto q
bm:
	cG = 125401
	goto bn
bi:
	aa = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa == 0 {
		ev = 1
		goto L
	}
	fx = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fy = Fn13768(m, fx)
	a = m.M
	if !(0 <= fy) {
		eh = A
		ei = e
		ej = f
		ek = o
		el = d
		aU = aa
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cP {
		i = A
		j = aa
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	if cQ != 0 {
		i = A
		j = aa
		goto i
	}
	cR = o
	cS = A
	cT = aa
	goto aa
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ + 1
bo:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c0 + 1
bp:
	fB = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	n = bn
	p = fB
	goto a1
a:
	y = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
	if y != 0 {
		goto bq
	}
	dB = 0
	c = dB
	u = dB
B:
	dE = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[120])))
	bq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[126])))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bq, fO)
	a = m.M
	if ag == 0 {
		goto br
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dF {
		h = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dF + 1
	h = ag
al:
	if c == h {
		aP = 1
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+84))
	if -1 < fT {
		goto C
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fU&64 == 0 {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(fV)+84))
	if -1 < dI {
		goto am
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if fW&64 == 0 {
		goto am
	}
	dJ = 1
	if c == h {
		ah = dJ
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if br == 0 {
		goto bs
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if dL < 1 {
		ah = dK
		goto d
	}
	bs = br + 16
	dM = dL
bt:
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fX == h {
		goto bu
	}
	dN = dM + -1
	if dN == 0 {
		ah = dK
		goto d
	}
	bs = bs + 4
	dM = dN
	goto bt
a2:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bv
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, c3, fF)
	a = m.M
	if fG == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c4 = Fn13707(m, bo)
	a = m.M
	if c4 == 0 {
		goto a
	}
	t = c4
	goto ab
an:
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	goto a
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dz
	if dz != 0 {
		goto a
	}
	dA = aN
	goto an
a6:
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	aN = aL
	goto ao
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	fK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[125])))
	if da == bp {
		aN = t
		goto ao
	}
	ac = t
	db = b + 56
	ad = bp
	E = da
	dc = -2147483647
	goto a7
bw:
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv == 0 {
		dA = r
		goto an
	}
	goto a
af:
	fM = m.Env.PyList_Append(m, k, r)
	a = m.M
	if fM == -1 {
		goto bw
	}
	goto ba
bq:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC + 1
bx:
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if af == 0 {
		c = ae
		u = 0
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		c = ae
		u = af
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dD + 1
	c = ae
	u = af
	goto B
br:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto by
	}
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, dG, fQ)
	a = m.M
	if fR == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dH = Fn13707(m, bq)
	a = m.M
	if dH != 0 {
		h = dH
		goto al
	}
bz:
	bD = c
	bE = y
	bF = 75
	bG = u
	goto N
j:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if f6 == u {
		goto ar
	}
	f7 = m.Env.PyException_SetTraceback(m, y, u)
	a = m.M
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = y
	if aQ == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if aP != 0 {
		goto bA
	}
	bB = 0
	bD = bB
	bE = bB
	bF = 74
	bG = bB
	goto N
C:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, c, h)
	a = m.M
	aP = f5
	goto j
am:
	if dI&67108864 == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bu {
		goto bB
	}
	bA = 0
as:
	aP = bA
	goto j
at:
	aP = dP
	goto j
d:
	dP = ah
	goto at
bs:
	bt = c
bC:
	if bt == 0 {
		goto bD
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dO != h {
		bt = dO
		goto bC
	}
	ah = dJ
	goto d
bu:
	dP = 1
	goto at
bD:
	fY = m.G14
	ah = base.B2i32(h == fY)
	goto d
bB:
	bv = h + 16
	dQ = bu
bE:
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if c == fZ {
		goto bF
	}
	dR = dQ + -1
	if dR != 0 {
		bv = bv + 4
		dQ = dR
		goto bE
	}
	bw = 0
bG:
	R = *(*int32)(unsafe.Add(a, uint32(h+16+bw<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+84))
	if -1 < f1 {
		goto e
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if f2&64 == 0 {
		goto e
	}
	aO = 1
	if c == R {
		ai = aO
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bx == 0 {
		goto bH
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dS < 1 {
		goto e
	}
	by = bx + 16
	dT = dS
bI:
	f3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if f3 == R {
		ai = aO
		goto f
	}
	dU = dT + -1
	if dU == 0 {
		goto e
	}
	by = by + 4
	dT = dU
	goto bI
bF:
	bA = 1
	goto as
f:
	bA = ai
	goto as
bJ:
	ai = 0
	goto f
e:
	dW = bw + 1
	if dW != bu {
		bw = dW
		goto bG
	}
	goto bJ
bH:
	bz = c
bK:
	if bz == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dV != R {
		bz = dV
		goto bK
	}
	ai = aO
	goto f
bL:
	f4 = m.G14
	if R == f4 {
		ai = aO
		goto f
	}
	goto e
bA:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+88))
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = d5
	if aR == d5 {
		goto G
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = C
	if aS == 0 {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d9 {
		goto H
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ea
	if ea != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	if ec != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if p == 0 {
		e = i
		l = x
		f = j
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		e = i
		l = x
		f = j
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		e = i
		l = x
		f = j
		goto b
	}
	goto bb
aE:
	ez = 125401
	goto aF
}
func Fn14017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dI, b, dJ, aH, aI, bi, dK, dL, v, ad, dM, dN, dO, ae, bj int32
	var J, bk, bl, w, dP, aJ, x, dQ, bm, aK, af, dR, dS, dT, bn, bo int32
	var bp, aL, bq, dU, B, l, n, br, dV, aM, dW, K, bs, bt, dX, dY int32
	var dZ, aN, aO, aP, y, d0, bu, d1, bv, d2, d3, j, bw, bx, by, d4 int32
	var bz, d5, bA, d6, d7, z, d8, d9, ag, aQ, bB, bC, bD, bE, L, C int32
	var bF, bG, d, bH, bI, bJ, bK, ah, bL, bM, bN, bO, ea, eb, bP, bQ int32
	var ai, bR, ec, bS, aj, bT, bU, N, ed, ee, ef, eg, aR, bV, bW, eh int32
	var ei, ej, aS, O, bX, P, bY, aT, aU, bZ, b0, b1, i, b2, b3, aV int32
	var ek, aW, o, Q, b4, b5, b6, b7, el, b8, b9, em, en, eo, ep, eq int32
	var ca, cb, k, e, aX, cc, cd, ce, cf, cg, ch, er, es, et, eu, D int32
	var ci, ev, ew, cj, ck, cl, cm, ex, aY, ey, R, cn, co, ez, eA, eB int32
	var aZ, q, eC, eD, ak, al, cp, cq, cr, cs, S, ct, E, cu, a0, cv int32
	var cw, cx, cy, eE, cz, eF, cA, eG, g, h, am, cB, cC, cD, cE, cF int32
	var an, cG, cH, cI, cJ, cK, r, a1, cL, F, cM, G, cN, c, p, cO int32
	var eH, a2, eI, T, cP, cQ, eJ, eK, eL, cR, f, eM, eN, eO, eP, cS int32
	var eQ, cT, a3, cU, cV, a4, cW, eR, cX, a5, cY, eS, U, cZ, a6, a7 int32
	var c0, eT, c1, a8, H, eU, eV, eW, ao, a9, c2, ba, c3, eX, c4, bb int32
	var c5, eY, c6, V, bc, eZ, ap, c7, c8, e0, e1, aq, c9, da, db, dc int32
	var dd, de, ar, df, dg, I, as, at, e2, e3, au, dh, di, dj, dk, dl int32
	var dm, av, aw, ax, dn, ay, do, dp, dq, dr, ds, dt, du, W, X, Y int32
	var Z, dv, dw, s, t, u, az, dx, dy, aA, dz, dA, dB, bd, be, aB int32
	var e4, bf, aC, aD, bg, dC, aa, ab, aE, aF, dD, dE, A, aG, dF, dG int32
	var dH, ac int32
	var e5 int64
	_, _, _, _, _, _, _ = dO, dT, eg, ej, eo, e1, e3
	bh = 0
	dI = m.G0
	b = dI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	dJ = m.G1
	e5 = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5
	if l3 == bh {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto c
	}
	if aH == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 12491
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 125401
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, af+124823, b+48)
	a = m.M
c:
	dH = m.G1
	Fn13916(m, dH+12421, 273, dH+1791)
	a = m.M
	ac = 0
g:
	m.G0 = b + 128
	return ac
M:
	br = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[128])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[129])))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aM, dW)
	a = m.M
	if K == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bs + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	y = K
as:
	d0 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[130])))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bv == 0 {
		goto at
	}
	d2 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, y, bu)
	a = m.M
	j = d2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	bw = 0
	if j != 0 {
		goto av
	}
	g = 0
	h = bw
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	if h == cD {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	if g == cI {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r != 0 {
		goto aw
	}
	cL = 0
	c = cL
	p = cL
p:
	cO = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[128])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[131])))
	eI = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a2, eI)
	a = m.M
	if T == 0 {
		goto ax
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		f = T
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cP + 1
	f = T
N:
	if c == f {
		ap = 1
		goto h
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if -1 < eN {
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if eO&64 == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eP)+84))
	if -1 < cS {
		goto O
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eQ&64 == 0 {
		goto O
	}
	cT = 1
	if c == f {
		U = cT
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a3 == 0 {
		goto ay
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cV < 1 {
		U = cU
		goto d
	}
	a4 = a3 + 16
	cW = cV
az:
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eR == f {
		goto aA
	}
	cX = cW + -1
	if cX == 0 {
		U = cU
		goto d
	}
	a4 = a4 + 4
	cW = cX
	goto az
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aC:
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
aD:
	dU = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	B = x
	l = aL
	n = dU
	goto M
aE:
	if v == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
r:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = b + 108
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aJ = dP
aF:
	x = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if x == 0 {
		goto aG
	}
	dQ = m.G5
	if x != dQ {
		goto aB
	}
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bm != 0 {
		aJ = bm
		goto aF
	}
	aK = 0
	B = aK
	l = aK
	n = aK
	goto M
K:
	if l2 != 1 {
		goto ap
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	J = ae
	goto r
L:
	dK = m.G1
	dL = Fn13962(m, l3, l1+l2<<2, b+104, b+100, l2, aH, dK+12491)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dL < 0 {
		goto aE
	}
	if l2 != 0 {
		J = v
		goto r
	}
	if v != 0 {
		J = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad + 12491
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad + 125401
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ad+124823, b+80)
	a = m.M
	goto c
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	goto L
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		ac = A
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		ac = A
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		ac = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = A
	goto g
P:
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		A = aE
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		A = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	A = aE
	goto i
j:
	if ab == 0 {
		A = aa
		goto i
	}
	aE = aa
	aF = ab
	goto P
Q:
	if 1073741823 < bf {
		aa = aC
		ab = aD
		goto j
	}
	dC = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dC
	if dC != 0 {
		aa = aC
		ab = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aa = aC
	ab = aD
	goto j
R:
	if aB == 0 {
		aa = bd
		ab = be
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bf = e4
	aC = bd
	aD = be
	bg = aB
	goto Q
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == 0 {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto s
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		goto t
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dA
	if dA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	dB = m.G1
	Fn13916(m, dB+12421, u, dB+1791)
	a = m.M
	bd = 0
	be = s
	aB = t
	goto R
S:
	if W == 0 {
		s = X
		t = Y
		u = Z
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		s = X
		t = Y
		u = Z
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		s = X
		t = Y
		u = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	s = X
	t = Y
	u = Z
	goto b
aq:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto T
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ != 0 {
		goto aJ
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	g = aN
	h = aN
	goto a
T:
	aO = Fn13918(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = 0
	if aO == aP {
		g = aP
		h = aP
		goto a
	}
	y = aO
	goto as
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
at:
	d3 = m.Env.PyObject_GetAttr(m, y, bu)
	a = m.M
	j = d3
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto U
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	d4 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[132])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bA == 0 {
		goto aK
	}
	d6 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, J, bz)
	a = m.M
	z = d6
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	if z != 0 {
		goto aM
	}
	g = j
	h = bw
	goto a
aK:
	d7 = m.Env.PyObject_GetAttr(m, J, bz)
	a = m.M
	z = d7
	goto aL
aM:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aN
	}
	L = j
	C = 0
	bF = -2147483647
	bG = bl
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	d = Fn13911(m, L, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if C == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	if d == bN {
		aS = ah
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = m.G21
	if bO == ea {
		goto aP
	}
	eb = m.G20
	if bO != eb {
		goto aQ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP != 2 {
		N = bP
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		bS = bQ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = ec
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	aT = aj
	aU = ai
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	k = aT
	e = aU
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	if l == aX {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	er = m.G5
	if k == er {
		goto aT
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[133])))
	if et == 0 {
		goto aa
	}
	eu = m.G5
	if e == eu {
		goto aa
	}
	D = m.Env.PyObject_Repr(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	ci = 284
	if D == 0 {
		s = k
		t = e
		u = ci
		goto b
	}
	ev = m.G23
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	Fn13978(m, ew, D)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	s = k
	t = e
	u = ci
	goto b
aN:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bB + 1
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bC + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto ac
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	L = ag
	C = aQ
	bF = 2
	bG = b + 104
	goto aO
aQ:
	b1 = 0
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == b1 {
		g = ah
		h = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	o = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == aV {
		b4 = aV
		goto aW
	}
	Q = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q != 0 {
		goto aX
	}
	b4 = 1
aW:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto ae
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	b7 = 0
	el = Fn13970(m)
	a = m.M
	if el != 0 {
		g = o
		h = b7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	b8 = m.G1
	if o != 0 {
		goto aY
	}
	b9 = 30796
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	em = m.G25
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, b8+60307, b+32)
	a = m.M
	g = o
	h = b7
	goto a
a0:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
a1:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		aT = P
		aU = O
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bY + 1
	aT = P
	aU = O
	goto Y
v:
	g = aS
	h = 0
	goto a
X:
	if N < 3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ed = m.G1
	ee = m.G25
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+124907, b)
	a = m.M
	g = ah
	h = 0
	goto a
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU == 2 {
		goto a0
	}
	N = bU
	goto X
a2:
	aR = 0
	if N < aR {
		aS = aR
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	bV = m.G1
	if N == 1 {
		goto a3
	}
	bW = 30796
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV + bW
	eh = m.G25
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bV+60307, b+16)
	a = m.M
	aS = aR
	goto v
a3:
	bW = 125401
	goto a4
aX:
	ep = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eq = Fn13969(m, ep, 2)
	a = m.M
	if 0 <= eq {
		goto a5
	}
	g = o
	h = i
	goto a
aY:
	b9 = 125401
	goto aZ
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		k = Q
		e = o
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		k = Q
		e = o
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = Q
	e = o
	goto w
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = m.G5
	if cz <= 1073741823 {
		goto a6
	}
	aE = e
	aF = eF
	goto P
aa:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[128])))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[134])))
	ey = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aY, ey)
	a = m.M
	if R == cl {
		goto a7
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	q = R
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = m.G43
	if eC == eD {
		goto ba
	}
	S = q
	ct = -2147483647
	E = 0
	cu = bl
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	a0 = Fn13911(m, S, cu, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	if E == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if a0 != 0 {
		goto bc
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = eE
	X = k
	Y = e
	Z = 285
	goto S
a7:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto ag
	}
	ez = m.G11
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, co, eA)
	a = m.M
	if eB != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	s = k
	t = e
	u = 285
	goto b
ag:
	aZ = Fn13918(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aZ == 0 {
		s = k
		t = e
		u = 285
		goto b
	}
	q = aZ
	goto a9
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
ba:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp + 1
be:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cq + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto ah
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	S = al
	ct = 2
	E = ak
	cu = b + 104
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bd = a0
	be = k
	aB = e
	goto R
a6:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	eG = m.G5
	bf = cA
	aC = e
	aD = eG
	bg = e
	goto Q
aw:
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cM + 1
bg:
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		c = F
		p = 0
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		c = F
		p = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cN + 1
	c = F
	p = G
	goto p
k:
	dn = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = B
	if ay == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ds = 0
	if n == ds {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	W = aw
	X = 0
	Y = ds
	Z = ax
	goto S
ax:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto ai
	}
	eJ = m.G11
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cQ, eK)
	a = m.M
	if eL != 0 {
		goto bh
	}
	aw = c
	ax = 281
	goto k
ai:
	cR = Fn13918(m, a2)
	a = m.M
	if cR != 0 {
		f = cR
		goto N
	}
	aw = c
	ax = 281
	goto k
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aj
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	if r == 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e0 == p {
		goto ak
	}
	e1 = m.Env.PyException_SetTraceback(m, r, p)
	a = m.M
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = r
	if aq == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	if c == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if p == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	if ap != 0 {
		goto bi
	}
	aw = ar
	ax = 280
	goto k
q:
	eZ = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	ap = eZ
	goto h
O:
	if cS&67108864 == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a6 {
		goto bj
	}
	bc = 0
al:
	ap = bc
	goto h
am:
	ap = cZ
	goto h
d:
	cZ = U
	goto am
ay:
	a5 = c
bk:
	if a5 == 0 {
		goto bl
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cY != f {
		a5 = cY
		goto bk
	}
	U = cT
	goto d
aA:
	cZ = 1
	goto am
bl:
	eS = m.G14
	U = base.B2i32(f == eS)
	goto d
bj:
	a7 = f + 16
	c0 = a6
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if c == eT {
		goto bn
	}
	c1 = c0 + -1
	if c1 != 0 {
		a7 = a7 + 4
		c0 = c1
		goto bm
	}
	a8 = 0
bo:
	H = *(*int32)(unsafe.Add(a, uint32(f+16+a8<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto e
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if eW&64 == 0 {
		goto e
	}
	ao = 1
	if c == H {
		V = ao
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a9 == 0 {
		goto bp
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c2 < 1 {
		goto e
	}
	ba = a9 + 16
	c3 = c2
bq:
	eX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eX == H {
		V = ao
		goto f
	}
	c4 = c3 + -1
	if c4 == 0 {
		goto e
	}
	ba = ba + 4
	c3 = c4
	goto bq
bn:
	bc = 1
	goto al
f:
	bc = V
	goto al
br:
	V = 0
	goto f
e:
	c6 = a8 + 1
	if c6 != a6 {
		a8 = c6
		goto bo
	}
	goto br
bp:
	bb = c
bs:
	if bb == 0 {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c5 != H {
		bb = c5
		goto bs
	}
	V = ao
	goto f
bt:
	eY = m.G14
	if H == eY {
		V = ao
		goto f
	}
	goto e
bi:
	df = m.G1
	Fn13916(m, df+12421, 280, df+1791)
	a = m.M
	Fn13992(m, w, b+116, b+120, b+124)
	a = m.M
	dg = m.Env.PyThreadState_Get(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto an
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if e2 == I {
		goto an
	}
	e3 = m.Env.PyException_SetTraceback(m, at, I)
	a = m.M
an:
	au = *(*int32)(unsafe.Add(a, uint32(dg)+88))
	*(*int32)(unsafe.Add(a, uint32(dg)+88)) = at
	if au == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto H
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	if as == 0 {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto J
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = av
	ax = 282
	goto k
}
func Fn14446(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, d, cO, aY, cP, cQ, cR, aZ, a0, N, am, a1, a2, a3, a4, a5 int32
	var a6, an, cS, cT, cU, cV, ao, a7, ap, a8, cW, a9, aq, cX, ba, cY int32
	var bb, bc, bd, be, ar, bf, bg, as, O, at, au, bh, cZ, bi, bj, P int32
	var c0, Q, c1, bk, f, g, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, av, dW int32
	var dX, dY, dZ, aw, d0, d1, bl, d2, d3, R, d4, d5, bm, S, d6, d7 int32
	var w, bn, d8, d9, ea, bo, bp, T, eb, ec, q, ed, k, ax, ee, ef int32
	var ay, B, eg, bq, eh, ei, az, ej, ek, el, aA, br, C, em, en, U int32
	var aB, eo, bs, bt, V, aC, aD, aE, ep, eq, er, es, x, et, eu, ev int32
	var bu, bv, bw, bx, by, aF, ew, ex, ey, ez, W, eA, eB, l, eC, bz int32
	var eD, bA, eE, eF, i, X, bB, bC, eG, eH, D, eI, eJ, Y, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, y, bL, bM, eK, eL, eM, bN, bO, bP, bQ int32
	var Z, aa, E, bR, bS, F, ab, G, bT, bU, ac, bV, bW, bX, c, b int32
	var eN, eO, eP, eQ, eR, H, I, eS, ad, bY, eT, ae, aG, J, aH, aI int32
	var aJ, eU, eV, eW, eX, eY, bZ, b0, aK, b1, eZ, af, b2, n, aL, r int32
	var b3, j, b4, b5, aM, b6, b7, b8, b9, ca, cb, e0, e1, cc, cd, ce int32
	var z, e, A, ag, cf, cg, ch, ci, cj, ck, e2, s, ah, cl, cm, e3 int32
	var o, cn, e4, ai, aN, K, aO, aP, aQ, e5, co, cp, L, aR, e6, aS int32
	var cq, cr, cs, t, e7, e8, ct, aT, aU, e9, p, aj, aV, ak, cu, cv int32
	var aW, u, cw, cx, cy, cz, cA, fa, fb, cB, fc, cC, cD, h, fd, fe int32
	var cE, v, ff, cF, cG, cH, cI, cJ, fg, al, fh, cK, cL, fi, fj, cM int32
	var aX int32
	var fk, fl, fm, fn, fo, fp, fq, fr int64
	_, _, _, _ = cW, es, e1, ff
	cN = m.G0
	d = cN - 256
	m.G0 = d
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[135])))
	if aY == 0 {
		goto J
	}
	if aY != l0 {
		goto K
	}
	aX = 0
l:
	m.G0 = d + 256
	return aX
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
L:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135]))) = l0
	N = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[136]))) = N
	am = 0
	if N != 0 {
		goto M
	}
	c = am
	b = 1
a:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[135])))
	if eO == 0 {
		goto N
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[136])))
	if c^1|base.B2i32(eQ == 0) != 0 {
		goto c
	}
	eR = m.G1
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[137])))
	if I == 0 {
		goto f
	}
	eS = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[138])))
	if ad < 1 {
		goto m
	}
	bY = ad + -1
	eT = *(*int32)(unsafe.Add(a, uint32(I+bY<<3)+4))
	if eT < b {
		goto f
	}
	if ad == 1 {
		goto m
	}
	ae = 0
	aG = bY
O:
	J = int32(uint32(aG-ae)>>1) + ae
	aH = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+4))
	if b < aH {
		aI = ae
		aJ = J
		goto P
	}
	if b <= aH {
		aK = J
		goto Q
	}
	aI = J + 1
	aJ = aG
P:
	if aI < aJ {
		ae = aI
		aG = aJ
		goto O
	}
	bZ = J
	b0 = aH
R:
	aK = bZ + base.B2i32(b0 < b)
Q:
	if ad <= aK {
		goto f
	}
	b1 = I + aK<<3
	eZ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eZ != b {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		h = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b2 + 1
	h = af
b:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[136])))
	cE = 0
	v = m.Env.PyFrame_New(m, H, h, fe, cE)
	a = m.M
	if v == cE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = b
	ff = m.Env.PyTraceBack_Here(m, v)
	a = m.M
S:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if v == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto c
	}
	cJ = v
T:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
c:
	fg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[135])))
	if al == 0 {
		goto d
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[135]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[135])))
	if fj != 0 {
		goto U
	}
	cM = -1
V:
	aX = cM
	goto l
K:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+120262)
	a = m.M
	aX = -1
	goto l
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
W:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[139]))) = a3
	if a3 == 0 {
		c = am
		b = 1
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140]))) = a5
	if a5 == 0 {
		c = am
		b = 1
		goto a
	}
	a6 = 0
	an = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[135])))
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[139])))
	cU = m.Env.PyObject_SetAttrString(m, cS, an+106005, cT)
	a = m.M
	if !(a6 <= cU) {
		c = a6
		b = 1
		goto a
	}
	cV = m.G7
	ao = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ao&-65536 == 51314688 {
		goto X
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ao) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ao)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap + 24277
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap + 61814
	a8 = d + 48
	cW = m.Env.PyOS_snprintf(m, a8, int32(200), ap+92658, d+a7)
	a = m.M
	a9 = 1
	aq = 0
	cX = m.Env.PyErr_WarnEx(m, aq, a8, a9)
	a = m.M
	if cX < aq {
		c = aq
		b = a9
		goto a
	}
X:
	ba = 0
	cY = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[141]))) = bb
	if bb == 0 {
		c = ba
		b = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+125401, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[142]))) = be
	if be == 0 {
		c = bc
		b = 1
		goto a
	}
	ar = 0
	bf = m.G1
	bg = m.Env.PyUnicode_FromStringAndSize(m, bf+125401, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[143]))) = bg
	if bg == ar {
		c = ar
		b = 1
		goto a
	}
	as = 0
	O = as
	at = as
	au = as
Y:
	bh = m.G1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+646016+O))))
	bi = cZ & 31
	bj = 0
	P = m.Env.PyUnicode_DecodeUTF8(m, bh+646096+at, bi, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	if P == bj {
		Q = P
		goto o
	}
	if uint32(au) < 2 {
		Q = P
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Q = c0
o:
	if Q == 0 {
		goto Z
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c1+1022964+O+28))) = Q
	bk = au + 1
	if bk != 18 {
		O = O + 4
		at = at + bi
		au = bk
		goto Y
	}
	f = 0
	g = 1
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[144])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[145])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = f
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[146])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = f
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[147])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = f
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[148])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = f
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[149])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = f
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[150])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = f
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[151])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = f
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[152])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = f
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[153])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = f
		b = g
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[154])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = f
		b = g
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[155])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = f
		b = g
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[156])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = f
		b = g
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[157])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = f
		b = g
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[158])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = f
		b = g
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[159])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = f
		b = g
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[160])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = f
		b = g
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[161])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = f
		b = g
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[162])))
	if dV == 0 {
		goto aa
	}
	av = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[135])))
	dX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[153])))
	dY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[151])))
	dZ = m.Env.PyObject_SetAttr(m, dW, dX, dY)
	a = m.M
	if dZ < 0 {
		goto e
	}
aa:
	aw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aw == 0 {
		goto e
	}
	d0 = m.G1
	d1 = m.Env.PyDict_GetItemString(m, aw, d0+24277)
	a = m.M
	if d1 != 0 {
		goto ab
	}
	bl = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[135])))
	d3 = m.Env.PyDict_SetItemString(m, aw, bl+24277, d2)
	a = m.M
	if d3 < 0 {
		goto e
	}
ab:
	R = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fk
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d5
	bm = m.Env.PyTuple_FromArray(m, d+48, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[163]))) = bm
	if bm == 0 {
		goto e
	}
	S = 0
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[156])))
	w = Fn14447(m, d7, S, S)
	a = m.M
	if w == S {
		goto e
	}
	bn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[156])))
	ea = m.Env.PyDict_SetItem(m, d8, d9, w)
	a = m.M
	if 0 <= ea {
		goto ac
	}
	Z = 1
	aa = S
	E = w
p:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if aa == 0 {
		goto ad
	}
	F = Z
	ab = aa
	G = 0
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = 1
	if G == 0 {
		c = ac
		b = F
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		c = ac
		b = F
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		c = ac
		b = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = ac
	b = F
	goto a
e:
	bX = 1
	c = bX
	b = bX
	goto a
ad:
	c = 1
	b = Z
	goto a
s:
	Z = 2
	aa = bQ
	E = k
	goto p
Z:
	c = 0
	b = 1
	goto a
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	T = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fl
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ec
	q = 1
	ed = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	k = Fn14447(m, ed, d+48, 4)
	a = m.M
	if k == 0 {
		c = q
		b = 2
		goto a
	}
	ax = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fm
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ef
	ay = 0
af:
	B = *(*int32)(unsafe.Add(a, uint32(d+48+ay)))
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bq == 0 {
		goto ag
	}
	eh = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, k, B)
	a = m.M
	az = eh
ah:
	if az != 0 {
		x = az
		goto u
	}
	ej = m.G4
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_ExceptionMatches(m, ek)
	a = m.M
	if el == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aA = 0
	br = m.Env.PyModule_GetName(m, k)
	a = m.M
	if br == aA {
		goto v
	}
	C = m.Env.PyUnicode_FromString(m, br)
	a = m.M
	if C == 0 {
		goto v
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[144])))
	U = m.Env.PyUnicode_Concat(m, C, en)
	a = m.M
	if U == 0 {
		bs = C
		goto w
	}
	aB = m.Env.PyUnicode_Concat(m, U, B)
	a = m.M
	if aB != 0 {
		goto aj
	}
	V = aA
	aC = C
	aD = U
	aE = 0
x:
	Fn14445(m, aE)
	a = m.M
	Fn14445(m, aD)
	a = m.M
	Fn14445(m, aC)
	a = m.M
	if V != 0 {
		x = V
		goto u
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	ep = m.G1
	eq = m.G3
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+115503, d)
	a = m.M
	bQ = 0
	goto s
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[136])))
	ex = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[150])))
	ey = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[163])))
	ez = m.Env.PyDict_SetItem(m, ew, ex, ey)
	a = m.M
	if 0 <= ez {
		goto al
	}
	c = q
	b = 5
	goto a
ag:
	ei = m.Env.PyObject_GetAttr(m, k, B)
	a = m.M
	az = ei
	goto ah
u:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[136])))
	ev = m.Env.PyDict_SetItem(m, eu, B, x)
	a = m.M
	if ev < 0 {
		bQ = x
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bw = ay + 4
	if bw != 16 {
		ay = bw
		goto af
	}
	goto ak
w:
	bt = 0
	V = aA
	aC = bs
	aD = bt
	aE = bt
	goto x
v:
	bs = 0
	goto w
aj:
	eo = m.Env.PyImport_GetModule(m, aB)
	a = m.M
	V = eo
	aC = C
	aD = U
	aE = aB
	goto x
al:
	W = 8
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[156])))
	l = Fn14448(m, eB)
	a = m.M
	if l == 0 {
		c = q
		b = W
		goto a
	}
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[148])))
	eD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto am
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	i = eE
an:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto ao
	}
	if 1073741823 < X {
		goto A
	}
	bB = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bC + 1
ap:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[146])))
	D = Fn14448(m, eH)
	a = m.M
	if D != 0 {
		goto aq
	}
	F = 8
	ab = i
	G = i
	goto ae
am:
	eF = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	i = eF
	goto an
ao:
	if 1073741823 < X {
		c = q
		b = W
		goto a
	}
	bP = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		c = q
		b = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = q
	b = W
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	Y = m.Env.PyObject_VectorcallMethod(m, eJ, d+48, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if Y == 0 {
		c = q
		b = 8
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto e
	}
	bL = 0
	bM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[136])))
	eL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[155])))
	eM = m.Env.PyDict_SetItem(m, eK, eL, y)
	a = m.M
	if !(bL <= eM) {
		Z = 1
		aa = bL
		E = y
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(H)+88))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aL
	if n == aL {
		goto ar
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b3 + 1
as:
	j = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if j == 0 {
		goto F
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b4 + 1
F:
	b5 = m.G1
	aM = m.Env.PyCode_NewEmpty(m, b5+1240, b5+24272, b)
	a = m.M
	if aM != 0 {
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if j == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb == 0 {
		cJ = j
		goto T
	}
	goto c
m:
	eY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bZ = 0
	b0 = eY
	goto R
N:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto d
	}
	eV = m.G1
	eW = m.G3
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+24272)
	a = m.M
	goto d
g:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = n
	if ag == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	e2 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[137])))
	if s != 0 {
		goto au
	}
	ah = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ah == 0 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[137]))) = ah
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[138]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	h = e
	goto b
ar:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+1240, cd+24272, b)
	a = m.M
	if ce == cc {
		goto c
	}
	z = cc
	e = ce
	A = aL
	goto g
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if e0 == j {
		z = j
		e = aM
		A = r
		goto g
	}
	e1 = m.Env.PyException_SetTraceback(m, n, j)
	a = m.M
	z = j
	e = aM
	A = r
	goto g
au:
	e3 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[138])))
	if o < 1 {
		goto I
	}
	cn = o + -1
	e4 = *(*int32)(unsafe.Add(a, uint32(s+cn<<3)+4))
	if e4 < b {
		t = o
		goto k
	}
	if o == 1 {
		goto I
	}
	ai = 0
	aN = cn
av:
	K = int32(uint32(aN-ai)>>1) + ai
	aO = *(*int32)(unsafe.Add(a, uint32(s+K<<3)+4))
	if b < aO {
		aP = ai
		aQ = K
		goto aw
	}
	if b <= aO {
		L = K
		goto ax
	}
	aP = K + 1
	aQ = aN
aw:
	if aP < aQ {
		ai = aP
		aN = aQ
		goto av
	}
	co = K
	cp = aO
ay:
	L = co + base.B2i32(cp < b)
ax:
	if o <= L {
		t = L
		goto k
	}
	aR = s + L<<3
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if e6 != b {
		t = L
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
az:
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cr {
		h = e
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cs
	if cs != 0 {
		h = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = e
	goto b
k:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[164])))
	if o != e8 {
		p = o
		aj = s
		goto aA
	}
	ct = o + 64
	aT = m.Env.PyMem_Realloc(m, s, ct<<3)
	a = m.M
	if aT == 0 {
		h = e
		goto b
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[164]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[137]))) = aT
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[138])))
	p = e9
	aj = aT
aA:
	if p <= t {
		cB = p
		goto aB
	}
	aV = (p - t) & 3
	if aV == 0 {
		aW = p
		goto aC
	}
	ak = p<<3 + aj + -8
	cu = aV
aD:
	fn = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(ak+8))) = fn
	cv = cu + -1
	if cv != 0 {
		ak = ak + -8
		cu = cv
		goto aD
	}
	aW = p - aV
aC:
	if 4294967292 < uint32(t-p) {
		goto aE
	}
	u = aW<<3 + aj + -32
	cw = aW
aF:
	cx = u + 24
	fo = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(u+32))) = fo
	cy = u + 16
	fp = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = u + 8
	fq = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = fq
	*(*int64)(unsafe.Add(a, uint32(cx))) = fp
	fr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = fr
	cA = cw + -4
	if t < cA {
		u = u + -32
		cw = cA
		goto aF
	}
aE:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[138])))
	cB = fb
aB:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[138]))) = cB + 1
	cC = aj + t<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = b
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	h = e
	goto b
I:
	e5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = 0
	cp = e5
	goto ay
U:
	cM = 0
	goto V
}
