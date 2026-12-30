//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p68"
	"unsafe"
)

func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dB, b, aD, dC, aE, aF, a4, a5, dD, dE, a6, dF, a7, dG, a8 int32
	var aG, a9, dH, ba, dI, bb, aH, bc, dJ, bd, dK, be, aI, bf, dL, bg int32
	var dM, bh, aJ, bi, dN, bj, dO, dP, dQ, ae, dR, bk, dS, dT, dU, bl int32
	var dV, bm, dW, bn, af, dX, dY, dZ, ag, bo, bp, ah, bq, br, ai, bs int32
	var bt, aj, bu, bv, ak, bw, bx, by, t, c, aK, aL, d, bz, bA, d0 int32
	var aM, d1, I, bB, bC, d2, d3, d4, bD, u, bE, bF, bG, bH, bI, d5 int32
	var d6, d7, bJ, d8, aN, d9, J, bK, bL, ea, eb, ec, bM, bN, ed, aO int32
	var ee, K, bO, bP, ef, eg, eh, bQ, l, ei, ej, ek, bR, bS, el, bT int32
	var al, em, en, eo, bU, q, bV, ep, eq, er, bW, L, bX, bY, bZ, b0 int32
	var es, aP, et, N, b1, b2, eu, ev, ew, b3, b4, b5, ex, ey, O, b6 int32
	var b7, am, aQ, b8, b9, n, ez, eA, aR, aS, ca, cb, cc, cd, P, ce int32
	var cf, D, cg, ch, ci, cj, ck, e, cl, g, eB, eC, cm, cn, i, eD int32
	var co, aT, eE, eF, aU, cp, eG, eH, eI, eJ, cq, cr, an, cs, ct, cu int32
	var cv, f, eK, eL, eM, eN, cw, cx, eO, eP, eQ, eR, cy, cz, cA, eS int32
	var aV, eT, Q, cB, cC, eU, eV, eW, cD, v, cE, cF, cG, eX, cH, eY int32
	var cI, eZ, e0, h, e1, e2, cJ, cK, cL, e3, aW, ao, cM, E, cN, cO int32
	var j, cP, e4, aX, e5, R, cQ, cR, e6, e7, e8, cS, o, e9, fa, aY int32
	var aZ, cT, cU, cV, cW, w, F, cX, cY, fb, x, cZ, ap, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, r, S, c8, c9, G, H, da, db, dc, dd, y int32
	var z, s, A, B, C, de, df, aq, ar, as, at, au, dg, dh, T, U int32
	var V, W, X, Y, Z, aa, di, dj, ab, ac, av, dk, dl, a0, fc, aw int32
	var a1, ax, a2, dm, dn, p, k, do, dp, ay, dq, dr, az, ds, dt, aA int32
	var du, dv, aB, dw, dx, aC, dy, dz, ad int32
	var dA, fd, fe int64
	_ = dZ
	a3 = 0
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	aD = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	fd = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	if l3 == a3 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE <= -1 {
		goto b
	}
	if aE == 0 {
		goto A
	}
	if l2 != 1 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a4 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	a5 = 0
	dD = m.G1
	dE = Fn3645(m, l3, l1+l2<<2, b+64, b+32|4, a5, aE, dD+82485)
	a = m.M
	if dE < a5 {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6 != 0 {
		aG = a6
		goto aj
	}
	dF = m.G30
	a7 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < a7 {
		goto ak
	}
	dG = m.G30
	*(*int32)(unsafe.Add(a, uint32(dG))) = a7 + 1
ak:
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	aG = a8
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 != 0 {
		aH = a9
		goto al
	}
	dH = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ba {
		goto am
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = ba + 1
am:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	aH = bb
al:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bc != 0 {
		aI = bc
		goto an
	}
	dJ = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bd {
		goto ao
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bd + 1
ao:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	aI = be
an:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bf != 0 {
		t = aG
		c = aI
		aK = aH
		aL = bf
		goto C
	}
	dL = m.G31
	bg = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bg {
		goto ap
	}
	dM = m.G31
	*(*int32)(unsafe.Add(a, uint32(dM))) = bg + 1
ap:
	bh = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	t = aG
	c = aI
	aK = aH
	aL = bh
C:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aq:
	bA = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	aM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[4])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if I == 0 {
		goto ar
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		u = I
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
	u = I
D:
	bE = 0
	bF = m.Env.PyObject_IsInstance(m, d, u)
	a = m.M
	if bF != -1 {
		goto as
	}
	db = u
	dc = 1012
at:
	dd = 0
	y = dd
	z = c
	s = db
	A = dd
	B = bE
	C = dc
e:
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if A == 0 {
		T = y
		U = z
		V = B
		W = C
		goto j
	}
	aq = y
	ar = z
	as = A
	at = B
	au = C
au:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		T = aq
		U = ar
		V = at
		W = au
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		T = aq
		U = ar
		V = at
		W = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	T = aq
	U = ar
	V = at
	W = au
j:
	if T == 0 {
		ab = U
		ac = V
		av = W
		goto k
	}
	X = T
	Y = U
	Z = V
	aa = W
F:
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		ab = Y
		ac = Z
		av = aa
		goto k
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		ab = Y
		ac = Z
		av = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	ab = Y
	ac = Z
	av = aa
k:
	dk = m.G1
	Fn3449(m, dk+82464, av, dk+1025)
	a = m.M
	if ac == 0 {
		dn = ab
		goto G
	}
	dl = ab
	a0 = ac
av:
	fc = *(*int32)(unsafe.Add(a, uint32(a0)))
	aw = dl
	a1 = fc
	ax = 0
	a2 = a0
aw:
	if 1073741823 < a1 {
		p = aw
		k = ax
		goto c
	}
	dm = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dm
	if dm != 0 {
		p = aw
		k = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	p = aw
	k = ax
c:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aB == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC == 0 {
		ad = k
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		ad = k
		goto f
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		ad = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ad = k
f:
	m.G0 = b + 96
	return ad
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aj == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ak == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	by = m.G1
	Fn3449(m, by+82464, 975, by+1025)
	a = m.M
	ad = 0
	goto f
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 82485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 125401
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, af+124823, b)
	a = m.M
	goto b
A:
	if l2 != 1 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	dN = m.G30
	bj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bj {
		goto ay
	}
	dO = m.G30
	*(*int32)(unsafe.Add(a, uint32(dO))) = bj + 1
ay:
	dP = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP
	dQ = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if ae < 1073741824 {
		goto az
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dR
I:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = m.G31
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bl {
		goto aA
	}
	dV = m.G31
	*(*int32)(unsafe.Add(a, uint32(dV))) = bl + 1
aA:
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	dW = m.G30
	bn = m.G5
	t = dW
	c = bn
	aK = bn
	aL = bm
	goto C
az:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	if ae == 1073741823 {
		goto I
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = ae + 2
	goto I
G:
	p = dn
	k = 0
	goto c
g:
	eK = m.G31
	if t == eK {
		goto J
	}
	eL = m.G30
	if t == eL {
		goto J
	}
	eM = m.G5
	if t != eM {
		goto aB
	}
J:
	eN = m.G31
	cx = base.B2i32(t == eN)
aC:
	if cx != 0 {
		goto aD
	}
	r = f
	S = c
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c8 <= 1073741823 {
		goto aE
	}
	p = S
	k = r
	goto c
u:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = m.G21
	if eB != eC {
		goto aF
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		i = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	i = d
K:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if co == 0 {
		goto aG
	}
	aT = 1015
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+19531)
	a = m.M
	if eF == 0 {
		goto aH
	}
	y = 0
	z = c
	s = g
	A = i
	B = bE
	C = aT
	goto e
a:
	cl = m.G1
	Fn3449(m, cl+82464, e, cl+1025)
	a = m.M
	dn = c
	goto G
ar:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto L
	}
	d2 = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bC, d3)
	a = m.M
	if d4 != 0 {
		goto aI
	}
	e = 1012
	goto a
L:
	bD = Fn3452(m, aM)
	a = m.M
	if bD != 0 {
		u = bD
		goto D
	}
	e = 1012
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bF == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		p = c
		k = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
	p = c
	k = d
	goto c
aJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+87)))
	if d6&4 == 0 {
		goto aK
	}
	d7 = m.Env.PyObject_Size(m, d)
	a = m.M
	switch d7 + 1 {
	case 0:
		e = 1014
		goto a
	default:
	case 3:
		goto aL
	}
aK:
	bN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	ee = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aO, ee)
	a = m.M
	if K == 0 {
		goto aM
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		l = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bO + 1
	l = K
N:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+87)))
	if ej&24 != 0 {
		goto aN
	}
	ek = m.Env.PyObject_IsInstance(m, d, l)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if ek != 0 {
		goto h
	}
	el = m.G1
	bT = 1019
	al = m.Env.PyObject_Repr(m, d)
	a = m.M
	if al == 0 {
		e = bT
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[11])))
	en = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eo = m.G17
	if en == eo {
		q = al
		goto aO
	}
	bU = Fn3726(m, al, em)
	a = m.M
	if bU == 0 {
		e = bT
		goto a
	}
	q = bU
aO:
	bV = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	er = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	L = Fn3692(m, b+64, 3, er+32, bW<<25>>31+int32(uint32(bW)>>2)&7)
	a = m.M
	if L != 0 {
		goto aP
	}
	bX = 0
	aq = bX
	ar = c
	as = q
	at = bX
	au = 1019
	goto au
aL:
	bJ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[7])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aN, d9)
	a = m.M
	if J == 0 {
		goto aQ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		g = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
	g = J
	goto u
aQ:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto P
	}
	ea = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bL, eb)
	a = m.M
	if ec != 0 {
		goto aR
	}
	e = 1015
	goto a
P:
	bM = Fn3452(m, aN)
	a = m.M
	if bM != 0 {
		g = bM
		goto u
	}
	e = 1015
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aM:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto Q
	}
	ef = m.G11
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bP, eg)
	a = m.M
	if eh != 0 {
		goto aS
	}
	e = 1016
	goto a
Q:
	bQ = Fn3452(m, aO)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto N
	}
	e = 1016
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
v:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = m.G43
	if ez == eA {
		goto aT
	}
	P = n
	ce = b + 68
	cf = -2147483647
	D = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	cg = Fn3439(m, P, ce, cf)
	a = m.M
	if D == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	if ci != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if cg != 0 {
		f = cg
		goto g
	}
	e = 1017
	goto a
aP:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	O = Fn3439(m, ey, b+92, -2147483647)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	am = 1019
	if O == 0 {
		e = am
		goto a
	}
	aQ = 0
	Fn3484(m, O, aQ, aQ, aQ)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		e = am
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = am
	goto a
h:
	b0 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3])))
	aP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[6])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aP, et)
	a = m.M
	if N == 0 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		n = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b1 + 1
	n = N
	goto v
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
aV:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto U
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, b2, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	e = 1017
	goto a
U:
	b3 = Fn3452(m, aP)
	a = m.M
	if b3 != 0 {
		n = b3
		goto v
	}
	e = 1017
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aT:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
aX:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cb + 1
aY:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	P = aR
	ce = b + 64
	cf = 2
	D = aS
	goto aU
aF:
	cn = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if cn != 0 {
		i = cn
		goto K
	}
	db = g
	dc = 1015
	goto at
W:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		f = an
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		f = an
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = an
	goto g
aG:
	cq = 0
	cr = m.Env.PyObject_Call(m, g, i, cq)
	a = m.M
	if cr != 0 {
		an = cr
		goto W
	}
	y = 0
	z = c
	s = g
	A = i
	B = cq
	C = 1015
	goto e
aH:
	aU = 0
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, g, i, aU)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cp != 0 {
		an = cp
		goto W
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		y = 0
		z = c
		s = g
		A = i
		B = aU
		C = aT
		goto e
	}
	eH = m.G1
	eI = m.G12
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+56327)
	a = m.M
	y = 0
	z = c
	s = g
	A = i
	B = aU
	C = aT
	goto e
d:
	da = m.G1
	Fn3449(m, da+82464, H, da+1025)
	a = m.M
	dl = G
	a0 = f
	goto av
aB:
	cw = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto aC
	}
	G = c
	H = 1021
	goto d
x:
	G = j
	H = 1025
	goto d
aZ:
	y = w
	z = j
	s = F
	A = 0
	B = f
	C = 1025
	goto e
aD:
	eO = m.G31
	if c == eO {
		goto Y
	}
	eP = m.G30
	if c == eP {
		goto Y
	}
	eQ = m.G5
	if c != eQ {
		goto a0
	}
Y:
	eR = m.G31
	cz = base.B2i32(c == eR)
a1:
	if cz == 0 {
		goto a2
	}
	j = c
i:
	cP = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[9])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aX, e5)
	a = m.M
	if R == 0 {
		goto a3
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		o = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ + 1
	o = R
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = m.G43
	if e9 == fa {
		goto a4
	}
	w = 0
	F = o
	cX = b + 64 | 4
	cY = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	fb = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[10])))
	if x == 0 {
		goto aZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ + 1
a6:
	ap = m.Env.PyObject_Vectorcall(m, F, cX, cY, x)
	a = m.M
	if w == 0 {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	if ap == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		r = ap
		S = j
		goto t
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		r = ap
		S = j
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = ap
	S = j
	goto t
a0:
	cy = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cy {
		cz = cy
		goto a1
	}
	G = c
	H = 1022
	goto d
a2:
	cA = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aV, eT)
	a = m.M
	if Q == 0 {
		goto a7
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		v = Q
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB + 1
	v = Q
ac:
	cE = m.Env.PyObject_IsInstance(m, f, v)
	a = m.M
	if cE != -1 {
		goto a8
	}
	X = v
	Y = c
	Z = f
	aa = 1022
	goto F
a7:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ad
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cC, eV)
	a = m.M
	if eW != 0 {
		goto a9
	}
	G = c
	H = 1022
	goto d
ad:
	cD = Fn3452(m, aV)
	a = m.M
	if cD != 0 {
		v = cD
		goto ac
	}
	G = c
	H = 1022
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ae
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if cE == 0 {
		j = c
		goto i
	}
	eX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[8])))
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cI == 0 {
		goto ba
	}
	eZ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, f, cH)
	a = m.M
	h = eZ
bb:
	if h != 0 {
		goto bc
	}
	G = c
	H = 1023
	goto d
ba:
	e0 = m.Env.PyObject_GetAttr(m, f, cH)
	a = m.M
	h = e0
	goto bb
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = m.G17
	if e1 != e2 {
		goto bd
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cJ <= 1073741823 {
		goto be
	}
	E = h
z:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		j = E
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		j = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = E
	goto i
af:
	if 1073741823 < aW {
		E = ao
		goto z
	}
	cM = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		E = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = ao
	goto z
bd:
	cL = m.Env.PyObject_Str(m, h)
	a = m.M
	if cL != 0 {
		goto bf
	}
	X = h
	Y = c
	Z = f
	aa = 1023
	goto F
be:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cK
	aW = cK
	ao = h
	goto af
bf:
	e3 = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = e3
	ao = cL
	goto af
a3:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bg
	}
	e6 = m.G11
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cR, e7)
	a = m.M
	if e8 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cS = Fn3452(m, aX)
	a = m.M
	if cS == 0 {
		goto x
	}
	o = cS
	goto Z
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cT + 1
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cU + 1
bi:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	w = aZ
	F = aY
	cX = b + 64
	cY = 2
	goto a5
aE:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	aw = S
	a1 = c9
	ax = r
	a2 = r
	goto aw
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, dq, b, d, dr, ds, ap, aT, dt, du, dv, dw, aU, aq, dx, aV int32
	var dy, dz, D, aW, aX, dA, aY, dB, ar, dC, O, aZ, a0, dD, dE, dF int32
	var a1, i, dG, dH, as, at, a2, a3, a4, a5, a6, v, E, a7, dI, dJ int32
	var P, a8, dK, a9, ba, au, bb, bc, bd, be, bf, Q, bg, bh, dL, bi int32
	var bj, w, dM, bk, bl, dN, dO, bm, c, bn, dP, bo, bp, x, av, bq int32
	var br, aw, dQ, ax, o, dR, aa, ay, bs, bt, bu, bv, R, bw, bx, by int32
	var bz, ab, ac, bA, bB, bC, bD, bE, bF, az, bG, bH, dS, aA, y, dT int32
	var bI, aB, bJ, aC, bK, dU, e, f, g, bL, dV, aD, dW, S, bM, bN int32
	var dX, dY, dZ, bO, j, d0, bP, d1, bQ, d2, d3, h, bR, bS, d4, bT int32
	var aE, d5, bU, d6, d7, k, bV, d8, bW, d9, bX, ea, eb, z, bY, bZ int32
	var ec, ed, ad, aF, b0, b1, b2, b3, T, F, b4, b5, G, b6, b7, b8 int32
	var b9, ca, cb, ee, cc, cd, ce, cf, ae, cg, ch, ci, cj, ck, cl, aG int32
	var cm, cn, U, p, V, W, co, cp, cq, cr, cs, ct, ef, cu, eg, cv int32
	var eh, ei, ej, cw, ek, el, em, en, H, cx, cy, cz, cA, eo, ep, aH int32
	var aI, cB, cC, aJ, aK, aL, aM, cD, I, A, l, B, C, J, af, eq int32
	var er, cE, es, et, eu, X, n, cF, cG, cH, cI, ev, ew, ex, ey, ez int32
	var aN, cJ, cK, eA, eB, eC, eD, aO, eE, aP, eF, eG, cL, cM, eH, aQ int32
	var eI, Y, cN, cO, eJ, eK, eL, aR, q, eM, eN, ag, ah, cP, cQ, cR int32
	var cS, cT, Z, K, cU, cV, L, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var ai, c5, c6, aS, c7, c8, c9, da, eO, db, aj, ak, r, s, t, al int32
	var dc, dd, de, df, dg, dh, u, am, di, dj, an, dk, dl, eP, dm, ao int32
	var eQ, dn, do int32
	var dp int64
	N = 0
	dq = m.G0
	b = dq - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dr {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		dn = b
		do = N
	}
aj:
	m.G0 = dn + 32
	return do
i:
	eQ = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	dn = ao
	do = eQ
	goto aj
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	ao = b
	goto i
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto j
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eP == 0 {
		goto g
	}
	dm = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, dm+43095, u, dm+2676)
	a = m.M
	goto g
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if s == 0 {
		u = t
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		u = t
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		u = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = t
	goto a
h:
	r = 0
	s = aj
	t = ak
	goto c
z:
	r = 0
	s = db
	t = 521
	goto c
d:
	db = 0
	goto z
e:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		goto g
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = da + 1
	goto g
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
al:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto n
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	if c6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ao = b
	goto i
A:
	r = 0
	s = c4
	t = 524
	goto c
f:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	cM = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[14])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[15])))
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aQ, eI)
	a = m.M
	if Y == cL {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	q = Y
ao:
	eM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eN = m.G43
	if eM == eN {
		goto ap
	}
	cT = b + 8
	Z = q
	K = 0
	cU = -2147483648
aq:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = Fn4629(m, Z, cT, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if K == cV {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if L != 0 {
		goto ar
	}
	u = 524
	goto a
b:
	Fn4580(m, J)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4580(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	Fn4580(m, I)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4580(m, er)
	a = m.M
	cE = m.G1
	Fn4633(m, cE+43054, 522, cE+2676)
	a = m.M
	Fn4907(m, l1, b+24, b+20, b+16)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	et = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	X = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if X == af {
		goto p
	}
	n = Fn4669(m, l, X, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	if n == 0 {
		goto p
	}
	ev = m.G31
	if n == ev {
		goto E
	}
	ew = m.G30
	if n == ew {
		goto E
	}
	ex = m.G5
	if n != ex {
		goto as
	}
E:
	ey = m.G31
	aN = base.B2i32(n == ey)
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if aN < 0 {
		goto p
	}
	if aN != 0 {
		goto au
	}
	eA = m.Env.PyThreadState_Get(m)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4663(m, eA, eB, eC, eD)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
p:
	Fn4933(m, l1, B, A, C)
	a = m.M
	db = af
	goto z
q:
	cD = 0
	I = cD
	A = aJ
	l = aK
	B = aL
	C = aM
	J = cD
	goto b
ai:
	if l2 != 0 {
		goto e
	}
	c4 = 0
	goto A
r:
	aH = 0
	aI = 521
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		aj = aH
		ak = aI
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		aj = aH
		ak = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = 0
	s = aH
	t = aI
	goto c
av:
	eo = m.G4
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetObject(m, ep, bp)
	a = m.M
	goto r
G:
	if V == 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if p == 0 {
		goto f
	}
	ef = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[16])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eg)+64))
	if cv != 0 {
		goto aw
	}
	eh = m.Env.PyObject_Call(m, p, cu, int32(0))
	a = m.M
	H = eh
H:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if H == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cz {
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	if cA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
ax:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	U = e
	p = c
	V = f
	W = g
	goto G
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = dp
	ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dp
	if l2 == 0 {
		aJ = cl
		aK = cj
		aL = ci
		aM = ck
		goto q
	}
	U = cl
	p = cj
	V = ci
	W = ck
	goto G
ag:
	ds = m.G5
	if l2 == ds {
		goto ay
	}
	ap = 0
	aT = 519
	if l2 == ap {
		aj = ap
		ak = aT
		goto h
	}
	dt = m.G1
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+79133)
	a = m.M
	aj = ap
	ak = aT
	goto h
ay:
	dw = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[17])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if aV == 0 {
		goto az
	}
	dy = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, aq, aU)
	a = m.M
	D = dy
aA:
	if D != 0 {
		goto aB
	}
	u = 520
	goto a
az:
	dz = m.Env.PyObject_GetAttr(m, aq, aU)
	a = m.M
	D = dz
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dA = m.G5
	if D == dA {
		goto e
	}
	aY = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	ar = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	dC = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ar, dC)
	a = m.M
	if O == 0 {
		goto aC
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		i = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ + 1
	i = O
L:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dH = m.G43
	if dG == dH {
		goto aD
	}
	a6 = b + 8
	v = 0
	E = i
	a7 = -2147483648
aE:
	dI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	dJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	if P != 0 {
		goto aF
	}
	bg = v
	bh = E
aG:
	r = bg
	s = bh
	t = 521
	goto c
aC:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aH
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, a0, dE)
	a = m.M
	if dF == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	a1 = Fn4636(m, ar)
	a = m.M
	if a1 == 0 {
		goto d
	}
	i = a1
	goto L
aD:
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	a6 = b + 4
	v = at
	E = as
	a7 = 1
	goto aE
aK:
	dL = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[20])))
	w = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if w == 0 {
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dM)+136))
	if bk != 0 {
		goto aM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		c = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	c = w
N:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	dP = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[21])))
	x = m.Env.X_PyType_Lookup(m, bo, bp)
	a = m.M
	if x == bn {
		goto av
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(av)+136))
	if bq != 0 {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		ax = av
		o = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
	ax = av
	o = x
O:
	dR = m.G43
	if ax == dR {
		goto aO
	}
	R = o
	bw = 0
	bx = b + 8
	by = -2147483648
aP:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	ab = Fn4629(m, R, bx, by)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == bz {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if ab == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = dS
aQ:
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if y == 0 {
		goto aR
	}
	dT = m.G5
	if y != dT {
		goto aS
	}
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bI != 0 {
		aA = bI
		goto aQ
	}
	aB = 0
	e = aB
	f = aB
	g = aB
aT:
	bL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[14])))
	aD = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[22])))
	dW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aD, dW)
	a = m.M
	if S == 0 {
		goto aU
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		j = S
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	j = S
S:
	d0 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[23])))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bQ == 0 {
		goto aV
	}
	d2 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, j, bP)
	a = m.M
	h = d2
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h != 0 {
		goto aX
	}
	I = j
	A = e
	l = c
	B = f
	C = g
	J = 0
	goto b
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
aY:
	dK = m.Env.PyObject_Vectorcall(m, E, a6, a7, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK
	if v == 0 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto T
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bc
	if bc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto U
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		goto aK
	}
	bg = 0
	bh = bd
	goto aG
aM:
	bm = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, w, Q, bi)
	a = m.M
	if bm == 0 {
		goto d
	}
	c = bm
	goto N
aL:
	dN = m.G4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetObject(m, dO, bj)
	a = m.M
	goto d
aN:
	aw = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, x, Q, bo)
	a = m.M
	if aw == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = dQ
	o = aw
	goto O
aO:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs + 1
aZ:
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = ay
	bw = aa
	bx = b + 4
	by = 1
	goto aP
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ + 1
a1:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bK {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bK + 1
a2:
	dU = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	e = y
	f = aC
	g = dU
	goto aT
aU:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto a3
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bN, dY)
	a = m.M
	if dZ == 0 {
		aJ = e
		aK = c
		aL = f
		aM = g
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bO = Fn4636(m, aD)
	a = m.M
	if bO == 0 {
		aJ = e
		aK = c
		aL = f
		aM = g
		goto q
	}
	j = bO
	goto S
aV:
	d3 = m.Env.PyObject_GetAttr(m, j, bP)
	a = m.M
	h = d3
	goto aW
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	d4 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bU == 0 {
		goto a4
	}
	d6 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aE, bT)
	a = m.M
	k = d6
a5:
	bV = 0
	if k != 0 {
		goto a6
	}
	I = 0
	A = e
	l = c
	B = f
	C = g
	J = bV
	goto b
a4:
	d7 = m.Env.PyObject_GetAttr(m, aE, bT)
	a = m.M
	k = d7
	goto a5
a6:
	d8 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[24])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bX == 0 {
		goto a7
	}
	ea = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, k, bW)
	a = m.M
	z = ea
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if z == 0 {
		I = k
		A = e
		l = c
		B = f
		C = g
		J = bV
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ed = m.G43
	if ec == ed {
		goto a9
	}
	T = h
	F = 0
	b4 = b + 8
	b5 = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = Fn4629(m, T, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if F == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if G != 0 {
		goto bb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = 0
	A = e
	l = c
	B = f
	C = g
	J = ee
	goto b
a7:
	eb = m.Env.PyObject_GetAttr(m, k, bW)
	a = m.M
	z = eb
	goto a8
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b0 + 1
bc:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto aa
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	T = ad
	F = aF
	b4 = b + 4
	b5 = 2
	goto ba
bb:
	cc = Fn4904(m, l0, G, b+28)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	if cc == 1 {
		goto be
	}
	if cc == 0 {
		goto ax
	}
	I = 0
	A = e
	l = c
	B = f
	C = g
	J = cf
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ao = b
	goto i
aw:
	ei = m.G1
	ej = m.Env.Py_EnterRecursiveCall(m, ei+19531)
	a = m.M
	if ej != 0 {
		goto ac
	}
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, p, cu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cw != 0 {
		H = cw
		goto H
	}
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek != 0 {
		goto ac
	}
	el = m.G1
	em = m.G12
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+56327)
	a = m.M
ac:
	H = 0
	goto H
au:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4580(m, eE)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	eF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4580(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	eG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4580(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn4933(m, l1, B, A, C)
	a = m.M
	goto f
as:
	ez = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aN = ez
	goto at
am:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ad
	}
	eJ = m.G11
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cO, eK)
	a = m.M
	if eL != 0 {
		goto bf
	}
	u = 524
	goto a
ad:
	aR = Fn4636(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	if aR != 0 {
		q = aR
		goto ao
	}
	u = 524
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP + 1
bg:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cQ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	cT = b + 4
	Z = ah
	K = ag
	cU = 1
	goto aq
ar:
	c0 = Fn4904(m, l0, L, b+28)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto af
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3
	if c0 == 1 {
		goto al
	}
	if c0 == 0 {
		goto ak
	}
	c4 = c3
	goto A
}
func Fn8567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G20
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, Q, dj, ao, ap, aQ, aq, aR, ar, aS, as, dk, dl, aT, dm int32
	var aU, dn, aV, at, aW, do, aX, dp, aY, au, aZ, dq, a0, dr, a1, av int32
	var a2, ds, a3, dt, a4, aw, a5, du, a6, dv, a7, ax, dw, R, dx, dy int32
	var dz, S, a8, a9, ay, T, ba, bb, U, bc, az, aA, aB, bd, dA, be int32
	var dB, bf, bg, dC, bh, dD, bi, bj, dE, bk, dF, dG, dH, bl, dI, dJ int32
	var dK, bm, dL, aC, dM, C, D, E, h, F, bn, V, G, bo, dN, bp int32
	var bq, o, dO, x, dP, br, bs, bt, dQ, dR, dS, W, bu, bv, X, bw int32
	var bx, Y, by, bz, Z, bA, bB, aa, bC, bD, bE, dT, bF, bG, bH, bI int32
	var bJ, d, bK, bL, bM, bN, bO, dU, dV, y, aD, aE, bP, dW, dX, c int32
	var H, bQ, bR, bS, dY, dZ, d0, d1, bT, bU, bV, d2, d3, e, bW, d4 int32
	var d5, z, p, bX, bY, bZ, b0, d6, b1, aF, d7, b2, I, b3, q, J int32
	var b4, b5, j, b6, b7, b8, b9, ca, cb, cc, cd, d8, ce, d9, cf, ea int32
	var eb, aG, cg, ch, ci, K, ec, ed, ee, ef, aH, eg, aI, cj, ck, eh int32
	var aJ, ei, L, cl, cm, ej, ek, el, cn, aK, co, cp, r, cq, cr, cs int32
	var em, ct, en, cu, eo, ep, f, eq, cv, er, cw, es, et, i, ab, cx int32
	var eu, aL, ev, cy, ew, ex, ey, ez, A, cz, cA, cB, eA, eB, N, cC int32
	var cD, ac, cE, cF, cG, s, eC, O, eD, eE, eF, eG, eH, eI, eJ, cH int32
	var aM, cI, cJ, eK, aN, B, cK, ad, cL, cM, cN, cO, g, cP, cQ, t int32
	var k, u, cR, cS, ae, af, cT, cU, cV, cW, v, cX, cY, ag, cZ, c0 int32
	var c1, aO, l, c2, c3, w, n, c4, c5, ah, c6, c7, ai, c8, c9, aj int32
	var da, db, ak, dc, dd, al, de, df, am, dg, dh, P int32
	var aP, eL, eM, eN, an int64
	_, _, _, _ = dz, dO, dP, dS
	di = m.G0
	b = di - 128
	m.G0 = b
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Q = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	eL = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto i
	}
	if ao == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 44239
	dP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	br = x + 6360
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 1 {
		goto af
	}
	bs = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	if l2 < 1 {
		goto ah
	}
	bt = x + 30796
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, x+124823, b)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	bE = m.G1
	Fn8873(m, bE+44235, 117, bE+775)
	a = m.M
	P = 0
h:
	m.G0 = b + 128
	return P
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto s
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		P = n
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		P = n
		goto h
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = n
	goto h
aj:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[32])))
	c = Fn9018(m, y, dX)
	a = m.M
	if c != 0 {
		goto ak
	}
	cY = 144
	ag = y
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	c1 = m.G1
	Fn8873(m, c1+44235, cY, c1+775)
	a = m.M
	aO = 0
	if c == aO {
		w = d
		n = aO
		goto d
	}
	l = aO
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		w = d
		n = l
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		w = d
		n = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = d
	n = l
	goto d
t:
	bP = m.G1
	Fn8873(m, bP+44235, aE, bP+775)
	a = m.M
	w = aD
	n = 0
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bN + 1
ap:
	bO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[33])))
	y = Fn8862(m, dV, b+64, 1)
	a = m.M
	if y != 0 {
		goto aj
	}
	aD = d
	aE = 144
	goto t
F:
	dT = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bF = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bF != 0 {
		d = bF
		goto E
	}
	bG = 117
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		aD = bH
		aE = bG
		goto t
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	aD = bJ
	aE = bG
	goto t
u:
	bn = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[30])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	if bo < 1 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dN != 32 {
		goto F
	}
	bp = m.G1
	bq = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[31]))) = bq
	o = *(*int32)(unsafe.Add(a, uint32(bp+978756+bq<<2)+1836))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(o))) = an
	dO = m.Env.PyObject_Init(m, o, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
	goto E
y:
	ay = 0
	switch l2 + -1 {
	case 0:
		az = ay
		aA = ay
		goto G
	case 1:
		bb = ay
		goto H
	case 2:
		goto aq
	default:
		goto ac
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto g
z:
	as = 0
	dk = m.G1
	dl = Fn8992(m, l3, l1+l2<<2, b+64, as, b+96, l2, ao, dk+44239, as)
	a = m.M
	if dl < as {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT != 0 {
		at = aT
		goto ar
	}
	dm = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aU {
		goto as
	}
	dn = m.G31
	*(*int32)(unsafe.Add(a, uint32(dn))) = aU + 1
as:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	at = aV
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		au = aW
		goto at
	}
	do = m.G30
	aX = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aX {
		goto au
	}
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(dp))) = aX + 1
au:
	aY = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	au = aY
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		av = aZ
		goto av
	}
	dq = m.G30
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a0 {
		goto aw
	}
	dr = m.G30
	*(*int32)(unsafe.Add(a, uint32(dr))) = a0 + 1
aw:
	a1 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	av = a1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 0 {
		aw = a2
		goto ax
	}
	ds = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < a3 {
		goto ay
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = a3 + 1
ay:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	aw = a4
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 != 0 {
		ax = a5
		goto az
	}
	du = m.G30
	a6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a6 {
		goto aA
	}
	dv = m.G30
	*(*int32)(unsafe.Add(a, uint32(dv))) = a6 + 1
aA:
	a7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	ax = a7
az:
	if l2 != 0 {
		C = ax
		D = at
		E = au
		h = av
		F = aw
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dw != 0 {
		C = ax
		D = at
		E = au
		h = av
		F = aw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 44239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 125401
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, R+124823, b+32)
	a = m.M
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	goto z
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto A
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	goto B
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bd + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	if az != 0 {
		bg = az
		goto aF
	}
	dA = m.G31
	be = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < be {
		goto aG
	}
	dB = m.G31
	*(*int32)(unsafe.Add(a, uint32(dB))) = be + 1
aG:
	bf = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = bf
aF:
	if aA != 0 {
		bj = aA
		goto aH
	}
	dC = m.G30
	bh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bh {
		goto aI
	}
	dD = m.G30
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh + 1
aI:
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = bi
aH:
	dE = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bk {
		goto aJ
	}
	dF = m.G30
	*(*int32)(unsafe.Add(a, uint32(dF))) = bk + 1
aJ:
	dG = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	dH = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bl {
		goto aK
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bl + 1
aK:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = m.G30
	bm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bm {
		goto aL
	}
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(dL))) = bm + 1
aL:
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	dM = m.G5
	C = aC
	D = bg
	E = bj
	h = aC
	F = dM
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bc + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	az = U
	aA = bb
	goto G
aq:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ba {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ba + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bb = T
	goto H
ad:
	br = x + 7330
	goto ae
af:
	bs = 1
	goto ag
ah:
	bt = x + 125401
	goto ai
ak:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	if H == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aO:
	dY = m.G31
	if h == dY {
		goto J
	}
	dZ = m.G30
	if h == dZ {
		goto J
	}
	d0 = m.G5
	if h != d0 {
		goto aP
	}
J:
	d1 = m.G31
	bV = base.B2i32(h == d1)
aQ:
	d2 = m.G31
	d3 = m.G30
	if bV != 0 {
		goto aR
	}
	e = d2
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G43
	if d4 != d5 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bY + 1
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d6 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[34])))
	if b1 == 0 {
		goto aX
	}
	I = z
	b3 = b + 64
	q = b1
	J = p
	b4 = 1
aY:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b5 + 1
aZ:
	j = m.Env.PyObject_Vectorcall(m, I, b3, b4, q)
	a = m.M
	if J == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if j != 0 {
		goto a0
	}
	v = 146
b:
	cX = m.G1
	Fn8873(m, cX+44235, v, cX+775)
	a = m.M
	l = 0
	goto e
O:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	v = cW
	goto b
P:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		v = af
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		v = af
		goto b
	}
	cV = ae
	cW = af
	goto O
c:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if t == 0 {
		v = u
		goto b
	}
	ae = t
	af = u
	goto P
R:
	t = cQ
	k = c
	u = 146
	goto c
aP:
	bT = 0
	bU = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bU < bT {
		cQ = bT
		goto R
	}
	bV = bU
	goto aQ
aR:
	e = d3
	goto aS
a:
	cP = m.G1
	Fn8873(m, cP+44235, g, cP+775)
	a = m.M
	l = ci
	goto e
x:
	cq = m.Env.PyObject_IsInstance(m, G, r)
	a = m.M
	if cq != -1 {
		goto a1
	}
	t = 0
	k = r
	u = 222
	goto c
aX:
	aK = 146
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		t = e
		k = z
		u = aK
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		t = e
		k = z
		u = aK
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = e
	k = z
	u = aK
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	d7 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[34])))
	if b2 == aF {
		cQ = e
		goto R
	}
	I = c
	b3 = b + 68
	q = b2
	J = aF
	b4 = -2147483648
	goto aY
a0:
	d8 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[35])))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cf == 0 {
		goto a2
	}
	ea = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, j, ce)
	a = m.M
	aG = ea
a3:
	if aG != 0 {
		goto a4
	}
	cY = 146
	ag = j
	goto al
a2:
	eb = m.Env.PyObject_GetAttr(m, j, ce)
	a = m.M
	aG = eb
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	ci = 0
	K = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	ed = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	ee = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	ef = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	aH = Fn8864(m, K+818956, ci, ec, d, ed, ee, ef)
	a = m.M
	if aH == 0 {
		g = 148
		goto a
	}
	eg = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = aI
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cj + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	ck = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[37])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[40])))
	ei = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aJ, ei)
	a = m.M
	if L == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		r = L
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cl + 1
	r = L
	goto x
a6:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto T
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, cm, ek)
	a = m.M
	if el != 0 {
		goto a7
	}
	g = 222
	goto a
T:
	cn = Fn8880(m, aJ)
	a = m.M
	if cn != 0 {
		r = cn
		goto x
	}
	g = 222
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if cq != 0 {
		goto a8
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[41])))
	en = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a9
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, G, ct)
	a = m.M
	f = eo
ba:
	if f != 0 {
		goto bb
	}
	g = 223
	goto a
bc:
	if ab <= 1073741823 {
		goto bd
	}
	v = 223
	goto b
a8:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eC = m.G5
	if s == eC {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O < 1073741824 {
		goto be
	}
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+87)))
	if eE&16 == 0 {
		goto V
	}
f:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	B = Fn8871(m, eK, b+68, -2147483647, aN)
	a = m.M
	if B != 0 {
		goto bf
	}
	g = 226
	goto a
a9:
	ep = m.Env.PyObject_GetAttr(m, G, ct)
	a = m.M
	f = ep
	goto ba
bb:
	eq = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[42])))
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cw == 0 {
		goto bg
	}
	es = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, cv)
	a = m.M
	i = es
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto bc
	}
	if 1073741823 < ab {
		goto W
	}
	cx = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	eu = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[43])))
	ev = m.G5
	if aL == ev {
		goto bi
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	ex = m.G17
	if cy == ex {
		goto X
	}
	if ew&268435456 == 0 {
		goto X
	}
bi:
	ey = m.Env.PyNumber_Remainder(m, aL, i)
	a = m.M
	A = ey
bj:
	if A != 0 {
		goto bk
	}
	ae = i
	af = 223
	goto P
bg:
	et = m.Env.PyObject_GetAttr(m, f, cv)
	a = m.M
	i = et
	goto bh
X:
	ez = m.Env.PyUnicode_Format(m, aL, i)
	a = m.M
	A = ez
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	N = Fn8871(m, eB, b+68, -2147483647, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	ac = 223
	if N == 0 {
		g = ac
		goto a
	}
	cE = 0
	Fn8906(m, N, cE, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cF {
		g = ac
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cG
	if cG != 0 {
		g = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = ac
	goto a
V:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[44])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = m.Env.PyNumber_Multiply(m, eI, eJ)
	a = m.M
	if cH != 0 {
		goto bl
	}
	g = 225
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	eF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+84))
	if O == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if eG&268435456 != 0 {
		goto f
	}
	goto V
bl:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto f
bf:
	cK = 0
	ad = Fn9019(m, B, cK, cK)
	a = m.M
	if ad == 0 {
		t = aN
		k = B
		u = 226
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		l = ad
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		l = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = ad
	goto e
bd:
	cN = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	cO = 223
	if cN != 0 {
		v = cO
		goto b
	}
	cV = f
	cW = cO
	goto O
}
func Fn9669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, dg, b, c, dh, di, aW, dj, dk, dl, aX, dm, ar, r, dn, aY int32
	var as, aZ, at, a0, do, y, i, j, s, a1, dp, dq, dr, a2, F, a3 int32
	var a4, a5, a6, Q, ds, a7, dt, R, a8, du, au, dv, G, a9, ba, dw int32
	var dx, dy, bb, k, dz, bc, dA, bd, dB, dC, g, be, bf, bg, dD, dE int32
	var z, H, bh, bi, av, bj, bk, n, S, t, T, aw, U, bl, bm, bn int32
	var bo, ax, dF, V, bp, bq, br, ay, az, bs, dG, l, dH, dI, A, B int32
	var bt, bu, aA, bv, bw, o, u, W, X, aB, aC, bx, by, bz, bA, v int32
	var bB, aD, dJ, dK, aE, bC, bD, I, dL, dM, dN, dO, bE, bF, bG, bH int32
	var bI, bJ, Y, dP, dQ, bK, bL, bM, bN, dR, J, h, bO, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, p, bQ, d0, d1, aF, bR, bS, bT, bU, bV int32
	var w, bW, d2, d3, d4, d5, q, d6, bX, d7, d8, aG, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, d9, aH, x, ea, ca, aI, cb, aJ int32
	var cc, eb, Z, aa, ab, ec, cd, aK, ce, cf, K, L, N, cg, ch, ci int32
	var cj, ck, cl, ac, aL, aM, cm, cn, ad, co, cp, aN, aO, aP, aQ, cq int32
	var ae, cr, cs, ed, ee, af, ct, cu, ef, cv, eg, aR, eh, cw, cx, ei int32
	var ej, ek, el, aS, aT, cy, em, cz, aU, cA, en, cB, ag, cC, cD, d int32
	var e, cE, ah, cF, cG, cH, ai, cI, cJ, cK, cL, cM, cN, C, cO, cP int32
	var eo, ep, aj, cQ, cR, cS, cT, cU, D, ak, al, eq, er, am, cV, cW int32
	var cX, cY, cZ, c0, aV, O, c1, an, c2, c3, c4, c5, c6, c7, f, ao int32
	var c8, c9, P, ap, da, db, aq, dc, dd, es, de, et, df int32
	var eu int64
	_ = er
	E = 0
	dg = m.G0
	b = dg - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dh {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		df = E
	}
ab:
	m.G0 = b + 64
	return df
A:
	et = *(*int32)(unsafe.Add(a, uint32(b)+60))
	df = et
	goto ab
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9221(m, l0)
	a = m.M
	goto A
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
f:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if es == 0 {
		goto c
	}
	de = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, de+8123, P, de+967)
	a = m.M
	goto c
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		P = f
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		P = f
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		P = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	P = f
	goto d
a:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == cE {
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto g
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == cH {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	if d == cK {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	cN = m.G1
	Fn9193(m, cN+8089, e, cN+967)
	a = m.M
	Fn9194(m, l1, b+56, b+48, b+52)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cO + 1
ac:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	aj = m.Env.PyObject_VectorcallMethod(m, ep, b, int32(-2147483647), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if aj != 0 {
		goto ad
	}
	O = 1239
ae:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = y
	if an == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c3
	if c3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		f = O
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		f = O
		goto b
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		f = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = O
	goto b
C:
	d = 0
	e = 1223
	goto a
af:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cy {
		cz = aT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cy + 1
	em = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = em
ag:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cz
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cA {
		cB = aU
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cA + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = en
ah:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cB
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ag == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
D:
	aQ = 0
	Fn9145(m, aQ)
	a = m.M
	Fn9145(m, aQ)
	a = m.M
	Fn9145(m, aQ)
	a = m.M
	cq = m.G1
	Fn9193(m, cq+8089, 1243, cq+967)
	a = m.M
	Fn9194(m, l1, b+52, b+48, b+56)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr + 1
ai:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[45])))
	af = m.Env.PyObject_VectorcallMethod(m, ee, b, int32(-2147483647), cs)
	a = m.M
	Fn9145(m, ae)
	a = m.M
	if af != 0 {
		goto aj
	}
	Fn9195(m, l1, aN, aO, aP)
	a = m.M
	f = 1245
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
al:
	aL = 1229
	aM = 0
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		d = aM
		e = aL
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		d = aM
		e = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = aM
	e = aL
	goto a
E:
	if K == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	ac = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ac != 0 {
		goto af
	}
	P = 1249
	goto d
F:
	if bJ == 0 {
		goto am
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dQ = m.G59
	if dP != dQ {
		goto an
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		J = bK
		goto p
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	J = bM
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		bP = J
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = dS
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dY
	dZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p == 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
ap:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[47])))
	aF = m.Env.PyObject_VectorcallMethod(m, d1, b, int32(-2147483643), p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if aF != 0 {
		b2 = aF
		goto I
	}
	d = bT
	e = 1229
	goto a
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	if l2 != 0 {
		K = bI
		L = bG
		N = bH
		goto E
	}
	aN = bI
	aO = bG
	aP = bH
	goto D
Z:
	di = m.G5
	if l2 == di {
		goto aq
	}
	aW = 1215
	if l2 == 0 {
		f = aW
		goto b
	}
	dj = m.G1
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+79133)
	a = m.M
	f = aW
	goto b
aq:
	aX = b + 4
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ar = dm
ar:
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	if r == 0 {
		goto as
	}
	dn = m.G5
	if r != dn {
		goto at
	}
as:
	aY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aY != 0 {
		ar = aY
		goto ar
	}
	as = 0
	y = as
	i = as
	j = as
au:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
av:
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	a2 = 0
	F = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483646), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if F != 0 {
		goto aw
	}
	d = a2
	e = 1222
	goto a
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ + 1
ax:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ay:
	do = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	y = r
	i = at
	j = do
	goto au
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = m.G5
	if Q == ds {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		R = Q
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dt
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	V = R
	bp = R
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		l = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = dG
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dI = m.G43
	if dH == dI {
		goto aD
	}
	o = ay
	u = l
	W = aX
	X = -2147483648
q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aC = Fn9203(m, u, W, X, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if o == aB {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if aC != 0 {
		goto aE
	}
	d = 0
	e = 1225
	goto a
az:
	a8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
	au = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[50])))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, du, au, dv)
	a = m.M
	if G == 0 {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		k = G
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	k = G
N:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[51])))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bd == 0 {
		goto aG
	}
	dB = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, k, bc)
	a = m.M
	g = dB
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	be = 1223
	if g == 0 {
		d = k
		e = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = m.G43
	if dD == dE {
		goto aI
	}
	n = 0
	S = aX
	t = g
	T = -2147483648
s:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	U = Fn9203(m, t, S, T, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	if n == aw {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	if U == ax {
		d = ax
		e = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = dF
	bp = U
	goto aB
aF:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aJ
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, ba, dx)
	a = m.M
	if dy == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bb = Fn9213(m, au)
	a = m.M
	if bb == 0 {
		goto C
	}
	k = bb
	goto N
aG:
	dC = m.Env.PyObject_GetAttr(m, k, bc)
	a = m.M
	g = dC
	goto aH
aI:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	av = 1
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		n = H
		S = b
		t = z
		T = av
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		n = H
		S = b
		t = z
		T = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = H
	S = b
	t = z
	T = av
	goto s
aD:
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	aA = 1
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		o = A
		u = B
		W = b
		X = aA
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		o = A
		u = B
		W = b
		X = aA
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = A
	u = B
	W = b
	X = aA
	goto q
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bB + 1
aO:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aE = m.Env.PyObject_VectorcallMethod(m, dK, b, int32(-2147483647), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if aE == 0 {
		d = aD
		e = 1226
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dL = m.G31
	if I == dL {
		goto R
	}
	dM = m.G30
	if I == dM {
		goto R
	}
	dN = m.G5
	if I != dN {
		goto aP
	}
R:
	dO = m.G31
	bJ = base.B2i32(I == dO)
	goto F
aP:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if bE <= bF {
		bJ = bF
		goto F
	}
	d = bE
	e = 1227
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if i == b3 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aH = d9
aQ:
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
		goto aR
	}
	ea = m.G5
	if x != ea {
		goto aS
	}
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if ca != 0 {
		aH = ca
		goto aQ
	}
	aI = 0
	Z = aI
	aa = aI
	ab = aI
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cd = Fn9534(m, l0, ec, b+60)
	a = m.M
	if cd == 1 {
		goto ak
	}
	if cd != 0 {
		aN = Z
		aO = aa
		aP = ab
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	K = Z
	L = aa
	N = ab
	goto E
am:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bW + 1
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	d5 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d6
	if q == 0 {
		goto aV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bX + 1
aW:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[54])))
	aG = m.Env.PyObject_VectorcallMethod(m, d8, b, int32(-2147483644), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aG != 0 {
		b2 = aG
		goto I
	}
aV:
	d = 0
	e = 1236
	goto a
an:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		J = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	J = dR
	goto p
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cb + 1
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cc + 1
aY:
	eb = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	Z = aJ
	aa = x
	ab = eb
	goto aT
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	ef = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < cv {
		goto aZ
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = cv + 1
aZ:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eh
	cw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	ei = m.Env.PyThreadState_Get(m)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+48))
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9238(m, ei, ej, ek, el)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn9195(m, l1, aN, aO, aP)
	a = m.M
	f = 1247
	goto b
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	cU = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al == 0 {
		goto Y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if eq == D {
		goto Y
	}
	er = m.Env.PyException_SetTraceback(m, al, D)
	a = m.M
Y:
	am = *(*int32)(unsafe.Add(a, uint32(cU)+88))
	*(*int32)(unsafe.Add(a, uint32(cU)+88)) = al
	if am == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	O = 1240
	goto ae
}
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dt, b, du, aA, aB, a3, dv, dw, A, X, dx, dy, dz, Y, a4 int32
	var c, a5, dA, a6, dB, a7, dC, Z, dD, dE, dF, a8, a9, dG, x, ba int32
	var aa, dH, ab, dI, dJ, dK, bb, G, bc, bd, dL, dM, be, bf, bg, dN int32
	var dO, dP, dQ, bh, dR, dS, bi, j, bj, aC, dT, dU, bk, bl, B, Q int32
	var bm, bn, dV, bo, dW, bp, dX, dY, h, H, dZ, d0, d1, bq, br, bs int32
	var d2, ac, aD, bt, t, d3, ad, d4, d5, d6, bu, I, bv, bw, d7, d8 int32
	var J, bx, by, bz, bA, bB, aE, bC, bD, d9, bE, ea, bF, eb, ec, k int32
	var bG, ed, ee, ef, eg, bH, bI, bJ, bK, bL, eh, bM, ei, bN, ej, ek int32
	var C, K, aF, bO, bP, R, ae, el, bQ, bR, bS, bT, af, em, bU, bV int32
	var en, aG, bW, aH, eo, r, ag, aI, ah, D, ai, bX, bY, ep, aj, bZ int32
	var ak, al, am, eq, b0, er, b1, es, b2, et, aJ, aK, aL, aM, b3, eu int32
	var b4, b5, ev, b6, u, b7, ew, ex, ey, L, b8, b9, ca, cb, cc, aN int32
	var cd, ce, ez, cf, eA, cg, eB, eC, l, ch, eD, eE, eF, eG, ci, cj int32
	var ck, cl, cm, eH, cn, eI, co, eJ, eK, E, N, aO, cp, cq, S, an int32
	var eL, cr, cs, ct, cu, ao, eM, cv, cw, eN, aP, cx, aQ, eO, s, ap int32
	var aR, aq, F, ar, cy, cz, eP, as, cA, at, au, av, eQ, cB, eR, cC int32
	var eS, cD, eT, aS, aT, aU, aV, cE, eU, cF, cG, eV, cH, v, cI, eW int32
	var eX, eY, O, cJ, cK, cL, cM, cN, aW, cO, cP, eZ, cQ, e0, cR, e1 int32
	var e2, n, cS, e3, e4, e5, e6, cT, cU, cV, cW, cX, e7, cY, e8, cZ int32
	var e9, fa, g, aw, aX, fb, c0, c1, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, ax, fn, ay, aY, c2, y, fo, fp, P, c3, c4, c5, c6 int32
	var c7, aZ, c8, c9, fq, da, fr, db, fs, ft, o, dc, fu, fv, fw, fx int32
	var dd, de, df, dg, dh, fy, fz, di, a0, dj, dk, a1, dl, dm, i, p int32
	var q, d, e, f, dn, fA, T, U, do, dp, w, z, az, dq, dr, ds int32
	var V, W int32
	var fB int64
	_, _, _, _ = dz, dF, en, eN
	a2 = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	du = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fB
	if l3 == a2 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto d
	}
	if aA == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 20235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 125401
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, Z+124823, b)
	a = m.M
d:
	ds = m.G1
	Fn10708(m, ds+20214, 87, ds+1833)
	a = m.M
	V = b
	W = 0
e:
	m.G0 = V + 96
	return W
t:
	ba = 0
	aa = 88
	if x == ba {
		i = aa
		goto b
	}
	dH = m.G1
	ab = m.Env.PyObject_Repr(m, x)
	a = m.M
	if ab != 0 {
		goto Z
	}
	d = 0
	e = x
	f = aa
a:
	Fn10685(m, e)
	a = m.M
	Fn10685(m, d)
	a = m.M
	dn = m.G1
	Fn10708(m, dn+20214, f, dn+1833)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = fA
	U = ba
aa:
	if T == 0 {
		w = b
		z = U
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		w = b
		z = U
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		w = b
		z = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = b
	z = U
f:
	az = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if az == 0 {
		V = w
		W = z
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		V = w
		W = z
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		V = w
		W = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	V = w
	W = z
	goto e
ab:
	dG = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	x = dG
	goto t
ac:
	if A == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
m:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	dA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[56])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if a7 == a5 {
		goto ab
	}
	dC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	x = dC
	goto t
r:
	if l2 != 1 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto m
s:
	dv = m.G1
	dw = Fn10815(m, l3, l1+l2<<2, b+80, b+60, l2, aA, dv+20235)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dw < 0 {
		goto ac
	}
	if l2 != 0 {
		c = A
		goto m
	}
	if A != 0 {
		c = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 20235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 125401
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, X+124823, b+32)
	a = m.M
	goto d
X:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto s
c:
	d = p
	e = 0
	f = q
	goto a
b:
	p = 0
	q = i
	goto c
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[57])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G17
	if dJ == dK {
		G = ab
		goto u
	}
	bb = Fn10828(m, ab, dI)
	a = m.M
	if bb != 0 {
		G = bb
		goto u
	}
	d = 0
	e = x
	f = aa
	goto a
u:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	be = m.Env.PyUnicode_Concat(m, dM, G)
	a = m.M
	if be == 0 {
		p = G
		q = aa
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[59])))
	dP = m.Env.PyObject_GetOptionalAttr(m, c, dO, b+80)
	a = m.M
	if dP != 0 {
		goto af
	}
	dQ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bh {
		goto ag
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bh + 1
ag:
	dS = m.G5
	B = dS
	Q = 0
g:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if Q == 0 {
		goto h
	}
	dV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[59])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bp == 0 {
		goto ah
	}
	dX = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = dX
ai:
	H = 90
	if h == 0 {
		i = H
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G20
	if dZ != d0 {
		goto y
	}
	d1 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if d1 == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq <= 1073741823 {
		goto aj
	}
	t = h
n:
	d3 = m.G1
	ad = m.Env.PyObject_Repr(m, t)
	a = m.M
	if ad == 0 {
		p = t
		q = H
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[57])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d6 = m.G17
	if d5 == d6 {
		I = ad
		goto ak
	}
	bu = Fn10828(m, ad, d4)
	a = m.M
	if bu == 0 {
		p = t
		q = H
		goto c
	}
	I = bu
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[60])))
	J = m.Env.PyUnicode_Concat(m, d8, I)
	a = m.M
	if J != 0 {
		goto al
	}
	d = 0
	e = I
	f = H
	goto a
af:
	bi = 89
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		i = bi
		goto b
	}
	bj = m.G31
	aC = base.B2i32(j == bj)
	if j == bj {
		B = j
		Q = aC
		goto g
	}
	dT = m.G30
	if j == dT {
		B = j
		Q = aC
		goto g
	}
	dU = m.G5
	if j == dU {
		B = j
		Q = aC
		goto g
	}
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bl < bk {
		d = bk
		e = j
		f = bi
		goto a
	}
	B = j
	Q = bl
	goto g
h:
	d9 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[61])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bF == 0 {
		goto am
	}
	eb = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	k = eb
an:
	bG = 91
	if k == 0 {
		i = bG
		goto b
	}
	ed = m.G31
	if k == ed {
		goto A
	}
	ee = m.G30
	if k == ee {
		goto A
	}
	ef = m.G5
	if k != ef {
		goto ao
	}
A:
	eg = m.G31
	bJ = base.B2i32(k == eg)
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bJ == 0 {
		goto i
	}
	eh = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[61])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bN == 0 {
		goto aq
	}
	ej = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	C = ej
ar:
	K = 92
	if C == 0 {
		i = K
		goto b
	}
	aF = m.Env.PyObject_Size(m, C)
	a = m.M
	if aF != -1 {
		goto as
	}
	d = 0
	e = C
	f = K
	goto a
ah:
	dY = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dY
	goto ai
C:
	if 1073741823 < aD {
		t = ac
		goto n
	}
	bt = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		t = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = ac
	goto n
y:
	bs = m.Env.PySequence_List(m, h)
	a = m.M
	if bs != 0 {
		goto at
	}
	d = 0
	e = h
	f = H
	goto a
aj:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	ac = h
	aD = br
	goto C
at:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = bs
	aD = d2
	goto C
al:
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	bz = Fn10829(m, b+76, J)
	a = m.M
	if bz == 0 {
		p = J
		q = H
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
am:
	ec = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	k = ec
	goto an
ao:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI < bH {
		d = bH
		e = k
		f = bG
		goto a
	}
	bJ = bI
	goto ap
i:
	ez = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cg == 0 {
		goto au
	}
	eB = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	l = eB
av:
	ch = 93
	if l == 0 {
		i = ch
		goto b
	}
	eD = m.G31
	if l == eD {
		goto F
	}
	eE = m.G30
	if l == eE {
		goto F
	}
	eF = m.G5
	if l != eF {
		goto aw
	}
F:
	eG = m.G31
	ck = base.B2i32(l == eG)
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ck == 0 {
		goto j
	}
	eH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[62])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if co == 0 {
		goto ay
	}
	eJ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	E = eJ
az:
	N = 94
	if E == 0 {
		i = N
		goto b
	}
	aO = m.Env.PyObject_Size(m, E)
	a = m.M
	if aO != -1 {
		goto aA
	}
	d = 0
	e = E
	f = N
	goto a
aq:
	ek = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	C = ek
	goto ar
as:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	R = b + 95
	ae = aF
aB:
	el = m.G1
	bQ = 100
	bR = base.I32_div_s(ae, bQ)
	bS = ae - bR*bQ
	bT = bS >> 31
	af = bS ^ bT - bT
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el+509072+af<<1))))
	*(*uint16)(unsafe.Add(a, uint32(R+-3))) = uint16(em)
	bU = R + -2
	if 198 < uint32(ae+99) {
		R = bU
		ae = bR
		goto aB
	}
	bV = R + -3
	en = base.B2i32(uint32(af) < 10)
	if uint32(af) < 10 {
		goto aC
	}
	aG = bV
aD:
	bW = b + 94 - aG
	if -1 < aF {
		r = bW
		ag = aG
		goto aE
	}
	if uint32(af) < 10 {
		goto aF
	}
	aH = R + -4
aG:
	eo = 45
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(eo)
	r = bW + 1
	ag = aH
aE:
	if r == 1 {
		goto aH
	}
	aI = 0
	if aI < r {
		goto aI
	}
	ah = aI
aJ:
	D = m.Env.PyUnicode_New(m, ah, int32(127))
	a = m.M
	if D == 0 {
		p = aI
		q = K
		goto c
	}
	ai = ah - r
	bX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bX&32 == 0 {
		goto aK
	}
	if bX&64 != 0 {
		goto aL
	}
	bY = 28
aM:
	aj = D + bY
aN:
	if ai < 1 {
		goto I
	}
	if ai == 0 {
		goto I
	}
	base.MemoryFill(m, aj, int32(32), ai)
I:
	if r < 1 {
		u = D
		goto o
	}
	bZ = r & 3
	if uint32(r) < 4 {
		aK = 0
		goto aO
	}
	ak = 0
aP:
	al = aj + ai + ak
	am = ag + ak
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(eq)
	b0 = 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(am+b0))))
	*(*uint8)(unsafe.Add(a, uint32(al+b0))) = uint8(er)
	b1 = 2
	es = int32(*(*uint8)(unsafe.Add(a, uint32(am+b1))))
	*(*uint8)(unsafe.Add(a, uint32(al+b1))) = uint8(es)
	b2 = 3
	et = int32(*(*uint8)(unsafe.Add(a, uint32(am+b2))))
	*(*uint8)(unsafe.Add(a, uint32(al+b2))) = uint8(et)
	aJ = ak + 4
	if r&2147483644 != aJ {
		ak = aJ
		goto aP
	}
	if bZ == 0 {
		u = D
		goto o
	}
	aK = aJ
aO:
	aL = ag + aK
	aM = aj + (aK + ah - r)
	b3 = bZ
aQ:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(eu)
	b4 = 1
	b5 = b3 + -1
	if b5 != 0 {
		aL = aL + b4
		aM = aM + b4
		b3 = b5
		goto aQ
	}
	u = D
o:
	b7 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	L = Fn10825(m, b+64, 3, ey+11, 0)
	a = m.M
	if L != 0 {
		goto aR
	}
	d = 0
	e = u
	f = K
	goto a
aC:
	aG = bU
	goto aD
aF:
	aH = bV
	goto aG
aH:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	b6 = m.Env.PyUnicode_FromOrdinal(m, ev)
	a = m.M
	if b6 == 0 {
		i = K
		goto b
	}
	u = b6
	goto o
aI:
	ah = r
	goto aJ
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aj = ep
	goto aN
aL:
	bY = 20
	goto aM
aR:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	ca = Fn10829(m, b+76, L)
	a = m.M
	if ca == 0 {
		p = L
		q = K
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto i
au:
	eC = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	l = eC
	goto av
aw:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cj < ci {
		d = ci
		e = l
		f = ch
		goto a
	}
	ck = cj
	goto ax
j:
	eZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[65])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cR == 0 {
		goto aS
	}
	e1 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	n = e1
aT:
	cS = 95
	if n == 0 {
		i = cS
		goto b
	}
	e3 = m.G31
	if n == e3 {
		goto L
	}
	e4 = m.G30
	if n == e4 {
		goto L
	}
	e5 = m.G5
	if n != e5 {
		goto aU
	}
L:
	e6 = m.G31
	cV = base.B2i32(n == e6)
aV:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if cV == 0 {
		goto k
	}
	e7 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[65])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cZ == 0 {
		goto aW
	}
	e9 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = e9
aX:
	aw = 96
	if g == 0 {
		i = aw
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G17
	if aX != fb {
		goto aY
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c0 <= 1073741823 {
		goto aZ
	}
	y = g
p:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[66])))
	P = m.Env.PyUnicode_Concat(m, fp, y)
	a = m.M
	if P == 0 {
		p = y
		q = aw
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	c5 = Fn10829(m, b+76, P)
	a = m.M
	if c5 != 0 {
		goto a0
	}
	d = 0
	e = P
	f = aw
	goto a
ay:
	eK = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	E = eK
	goto az
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto O
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	S = b + 95
	an = aO
a1:
	eL = m.G1
	cr = 100
	cs = base.I32_div_s(an, cr)
	ct = an - cs*cr
	cu = ct >> 31
	ao = ct ^ cu - cu
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+509072+ao<<1))))
	*(*uint16)(unsafe.Add(a, uint32(S+-3))) = uint16(eM)
	cv = S + -2
	if 198 < uint32(an+99) {
		S = cv
		an = cs
		goto a1
	}
	cw = S + -3
	eN = base.B2i32(uint32(ao) < 10)
	if uint32(ao) < 10 {
		goto a2
	}
	aP = cw
a3:
	cx = b + 94 - aP
	if -1 < aO {
		s = cx
		ap = aP
		goto a4
	}
	if uint32(ao) < 10 {
		goto a5
	}
	aQ = S + -4
a6:
	eO = 45
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(eO)
	s = cx + 1
	ap = aQ
a4:
	if s == 1 {
		goto a7
	}
	aR = 0
	if aR < s {
		goto a8
	}
	aq = aR
a9:
	F = m.Env.PyUnicode_New(m, aq, int32(127))
	a = m.M
	if F == 0 {
		p = aR
		q = N
		goto c
	}
	ar = aq - s
	cy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cy&32 == 0 {
		goto ba
	}
	if cy&64 != 0 {
		goto bb
	}
	cz = 28
bc:
	as = F + cz
bd:
	if ar < 1 {
		goto P
	}
	if ar == 0 {
		goto P
	}
	base.MemoryFill(m, as, int32(32), ar)
P:
	if s < 1 {
		v = F
		goto q
	}
	cA = s & 3
	if uint32(s) < 4 {
		aT = 0
		goto be
	}
	at = 0
bf:
	au = as + ar + at
	av = ap + at
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(eQ)
	cB = 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(av+cB))))
	*(*uint8)(unsafe.Add(a, uint32(au+cB))) = uint8(eR)
	cC = 2
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(av+cC))))
	*(*uint8)(unsafe.Add(a, uint32(au+cC))) = uint8(eS)
	cD = 3
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(av+cD))))
	*(*uint8)(unsafe.Add(a, uint32(au+cD))) = uint8(eT)
	aS = at + 4
	if s&2147483644 != aS {
		at = aS
		goto bf
	}
	if cA == 0 {
		v = F
		goto q
	}
	aT = aS
be:
	aU = ap + aT
	aV = as + (aT + aq - s)
	cE = cA
bg:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eU)
	cF = 1
	cG = cE + -1
	if cG != 0 {
		aU = aU + cF
		aV = aV + cF
		cE = cG
		goto bg
	}
	v = F
q:
	cI = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	eY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = Fn10825(m, b+64, 3, eY+11, 0)
	a = m.M
	if O != 0 {
		goto bh
	}
	d = 0
	e = v
	f = N
	goto a
a2:
	aP = cv
	goto a3
a5:
	aQ = cw
	goto a6
a7:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	cH = m.Env.PyUnicode_FromOrdinal(m, eV)
	a = m.M
	if cH == 0 {
		i = N
		goto b
	}
	v = cH
	goto q
a8:
	aq = s
	goto a9
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(F)+28))
	as = eP
	goto bd
bb:
	cz = 20
	goto bc
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cL = Fn10829(m, b+76, O)
	a = m.M
	if cL == 0 {
		p = O
		q = N
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP
	if cP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto j
aS:
	e2 = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	n = e2
	goto aT
aU:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cU < cT {
		d = cT
		e = n
		f = cS
		goto a
	}
	cV = cU
	goto aV
k:
	fq = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[68])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if db == 0 {
		goto bi
	}
	fs = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	o = fs
bj:
	dc = 97
	if o == 0 {
		i = dc
		goto b
	}
	fu = m.G31
	if o == fu {
		goto S
	}
	fv = m.G30
	if o == fv {
		goto S
	}
	fw = m.G5
	if o != fw {
		goto bk
	}
S:
	fx = m.G31
	df = base.B2i32(o == fx)
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if df == 0 {
		goto l
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[69])))
	di = Fn10829(m, b+76, fz)
	a = m.M
	if di != 0 {
		goto bm
	}
	p = 0
	q = 98
	goto c
aW:
	fa = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = fa
	goto aX
U:
	if 1073741823 < aY {
		y = ay
		goto p
	}
	c2 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	if c2 != 0 {
		y = ay
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	y = ay
	goto p
aY:
	fc = m.G36
	if aX != fc {
		goto bn
	}
	fd = m.G36
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ax = ff
V:
	if ax != 0 {
		goto bo
	}
	d = 0
	e = g
	f = aw
	goto a
aZ:
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	ay = g
	aY = c1
	goto U
bn:
	fg = m.G35
	if aX == fg {
		fh = m.G35
		fi = *(*int32)(unsafe.Add(a, uint32(fh)+44))
		fj = m.T0[fi].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ax = fj
		goto V
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[57])))
	fm = m.Env.PyObject_Format(m, g, fl)
	a = m.M
	ax = fm
	goto V
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = ax
	aY = fn
	goto U
a0:
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c6 {
		goto W
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c7
	if c7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto k
bi:
	ft = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	o = ft
	goto bj
bk:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if de < dd {
		d = o
		e = dd
		f = dc
		goto a
	}
	df = de
	goto bl
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dl {
		w = b
		z = a1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dl + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = dm
	U = dm
	goto aa
bm:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dj {
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dk
	if dk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto l
}
func Fn11241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, bo, d2, aj, bp, aQ, bq, aR, br, d3, d4, aS, bs, aT, bt int32
	var ak, d5, d6, d7, d8, d9, bu, aU, aV, bv, ea, bw, bx, aW, B, C int32
	var eb, ec, ed, ee, by, f, bz, aX, al, ef, eg, o, bA, bB, eh, ei int32
	var ej, ek, bC, bD, bE, bF, bG, bH, bI, bJ, el, bK, em, bL, en, eo int32
	var k, aY, bM, aZ, ep, eq, p, bN, a0, bO, bP, bQ, bR, er, es, a1 int32
	var c, bS, a2, bT, bU, bV, et, bW, bX, eu, bY, ev, ew, bZ, ex, b0 int32
	var ey, ez, h, b1, eA, b2, eB, b3, eC, eD, d, D, b4, eE, eF, b5 int32
	var b6, am, b7, eG, b8, a3, b9, ca, L, eH, eI, eJ, eK, a4, cb, cc int32
	var cd, eL, eM, eN, an, ce, a5, cf, cg, ch, a6, N, O, ci, cj, j int32
	var ck, cl, eO, a7, t, P, cm, eP, eQ, cn, co, cp, cq, cr, cs, e int32
	var g, ct, eR, a8, eS, Q, cu, cv, eT, eU, eV, cw, q, eW, cx, eX int32
	var cy, eY, eZ, u, cz, cA, E, cB, cC, cD, l, cE, cF, cG, cH, e0 int32
	var e1, e2, e3, cI, cJ, e4, ao, e5, ap, e6, e7, n, cK, cL, e8, e9 int32
	var aq, cM, a9, cN, cO, cP, cQ, cR, fa, fb, i, cS, v, cT, fc, cU int32
	var fd, fe, cV, ff, fg, ar, cW, cX, cY, cZ, c0, c1, c2, c3, c4, fh int32
	var c5, c6, fi, fj, as, c7, c8, c9, da, db, dc, dd, de, df, fk, dg int32
	var fl, dh, di, dj, R, dk, dl, dm, dn, fm, do, dp, fn, fo, fp, ba int32
	var bb, dq, dr, ds, dt, at, au, bc, bd, be, bf, bg, s, S, T, F int32
	var U, V, W, X, Y, Z, du, dv, dw, dx, dy, dz, dA, dB, av, dC int32
	var dD, dE, bh, bi, bj, bk, bl, bm, bn, aa, ab, ac, ad, ae, af, ag int32
	var dF, dG, aw, ax, ay, az, aA, w, dH, dI, G, H, I, J, K, dJ int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, dK, dL, x, y, z, A int32
	var dM, dN, dO, dP, dQ, dR, r, aL, dS, dT, aM, dU, dV, ah, aN, fq int32
	var fr, fs, aO, dW, dX, aP, dY, dZ, d0, ai int32
	var ft int64
	_, _, _, _, _ = d7, eK, eN, fp, fs
	d1 = m.G0
	b = d1 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bo = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	ft = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	if l3 == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto y
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto z
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 41916
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 30796
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ak+124823, b+48)
	a = m.M
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dY {
		goto m
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dZ
	if dZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	d0 = m.G1
	Fn11032(m, d0+41870, 296, d0+933)
	a = m.M
	ai = 0
f:
	m.G0 = b + 128
	return ai
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aO == 0 {
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dW {
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dX
	if dX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 41916
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN + 30796
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+124823, b+80)
	a = m.M
	goto d
al:
	ah = B + 2
	goto a
am:
	ah = B + 3
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	o = m.Env.PyObject_VectorcallMethod(m, eg, b+112, int32(-2147483647), al)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if o != 0 {
		goto ao
	}
	at = al
	au = 297
n:
	bc = 0
	G = bc
	H = at
	I = bc
	J = bc
	K = au
b:
	dJ = m.G1
	Fn11032(m, dJ+41870, K, dJ+933)
	a = m.M
	aB = 0
	aC = G
	aD = H
	aE = I
	aF = J
B:
	if aC == 0 {
		x = aB
		y = aD
		z = aE
		A = aF
		goto o
	}
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		x = aG
		y = aI
		z = aJ
		A = aK
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		x = aG
		y = aI
		z = aJ
		A = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	x = aG
	y = aI
	z = aJ
	A = aK
o:
	if z == 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto p
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	if dP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if y == 0 {
		r = x
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		r = x
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		r = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dS {
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dT
	if dT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		ai = r
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		ai = r
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dV
	if dV != 0 {
		ai = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ai = r
	goto f
C:
	bu = (2 - l2) & 3
	if bu == 0 {
		aW = l2
		goto aq
	}
	aU = l2
	aV = b + 104 + l2<<2
	bv = bu
ar:
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ea == 0 {
		ah = aU
		goto a
	}
	bw = aU + 1
	bx = bv + -1
	if bx != 0 {
		aU = bw
		aV = aV + 4
		bv = bx
		goto ar
	}
	aW = bw
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aW
	C = b + 104 + aW<<2
as:
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if eb == 0 {
		ah = B
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if ec != 0 {
		goto at
	}
	ah = B + 1
	goto a
ai:
	d8 = m.G1
	d9 = Fn11199(m, l3, bp, b+112, b+104, l2, aj, d8+41916)
	a = m.M
	if d9 < 0 {
		goto d
	}
	goto C
y:
	if l2 != 2 {
		goto ak
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bt {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bt + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	goto g
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = br + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	d3 = m.G1
	d4 = Fn11199(m, l3, bp, b+112, b+104, l2, aj, d3+41916)
	a = m.M
	if d4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bq + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto z
at:
	ed = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ed == 0 {
		goto al
	}
	ee = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ee == 0 {
		goto am
	}
	by = B + 4
	if by != 2 {
		B = by
		C = C + 16
		goto as
	}
	goto g
h:
	if w == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	G = ax
	H = aw
	I = az
	J = ay
	K = aA
	goto b
t:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		aw = aa
		ax = ab
		ay = ac
		az = ad
		aA = af
		w = ag
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		aw = aa
		ax = ab
		ay = ac
		az = ad
		aA = af
		w = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aw = aa
	ax = ab
	ay = ac
	az = ad
	aA = af
	w = ag
	goto h
D:
	if bl == 0 {
		aw = bh
		ax = bi
		ay = bj
		az = bk
		aA = bm
		w = bn
		goto h
	}
	aa = bh
	ab = bi
	ac = bj
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto t
E:
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	bh = dw
	bi = dx
	bj = dy
	bk = dz
	bl = dA
	bm = dB
	bn = dC
	goto D
i:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto G
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Y == 0 {
		bh = S
		bi = T
		bj = U
		bk = V
		bl = W
		bm = X
		bn = Z
		goto D
	}
	dw = S
	dx = T
	dy = U
	dz = V
	dA = W
	dB = X
	av = Y
	dC = Z
	goto E
H:
	s = 0
	if be == s {
		G = bd
		H = s
		I = bf
		J = s
		K = bg
		goto b
	}
	S = s
	T = bd
	F = be
	U = s
	V = bf
	W = s
	X = bg
	Y = s
	Z = s
	goto i
ao:
	eh = m.G31
	if o == eh {
		goto I
	}
	ei = m.G30
	if o == ei {
		goto I
	}
	ej = m.G5
	if o != ej {
		goto ay
	}
I:
	ek = m.G31
	bE = base.B2i32(o == ek)
az:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if bE == 0 {
		goto aA
	}
	bH = m.G30
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		r = bH
		goto c
	}
	bJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	r = bJ
	goto c
ay:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bC <= bD {
		bE = bD
		goto az
	}
	bd = 0
	be = o
	bf = bC
	bg = 297
	goto H
aA:
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bL == 0 {
		goto aB
	}
	en = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	k = en
aC:
	aY = 299
	if k == 0 {
		at = al
		au = aY
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
aD:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	p = m.Env.PyObject_VectorcallMethod(m, eq, b+112, int32(-2147483647), aZ)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto u
	}
	a0 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		bP = a0
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aE:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if p == 0 {
		at = aZ
		au = aY
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	a1 = 0
	c = m.Env.PyObject_VectorcallMethod(m, es, b+112, int32(-2147483646), a1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto v
	}
	a2 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		bU = a2
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT
aG:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if c == 0 {
		at = a1
		au = aY
		goto n
	}
	et = m.G5
	if c != et {
		goto aH
	}
	bW = m.G30
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	eu = m.G5
	if 1073741823 < bX {
		dr = bW
		ds = eu
		goto aI
	}
	bY = m.G30
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	ev = m.G5
	dr = bY
	ds = ev
aI:
	dt = 0
	aG = dr
	aH = ds
	aI = dt
	aJ = 0
	aK = dt
	goto ap
aB:
	eo = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	k = eo
	goto aC
aH:
	ew = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[76])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b0 == 0 {
		goto aJ
	}
	ey = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	h = ey
aK:
	if h != 0 {
		goto aL
	}
	b1 = 0
	G = c
	H = a1
	I = b1
	J = b1
	K = 302
	goto b
aJ:
	ez = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	h = ez
	goto aK
aL:
	eA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[77])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b3 == 0 {
		goto aM
	}
	eC = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	d = eC
aN:
	if d != 0 {
		goto aO
	}
	D = 0
	S = D
	T = c
	F = h
	U = D
	V = D
	W = D
	X = 302
	Y = D
	Z = D
	goto i
aM:
	eD = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	d = eD
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = m.G21
	if b4 == eE {
		goto aP
	}
	eF = m.G20
	if b4 != eF {
		goto aQ
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 != 2 {
		L = b5
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		b8 = b6
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b7 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = eG
aR:
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b9 <= 1073741823 {
		cg = am
		ch = b9
		a6 = a3
		goto L
	}
	N = am
	O = a3
M:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		e = N
		g = O
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj == 0 {
		cq = N
		cr = d
		cs = O
		goto N
	}
	e = N
	g = O
j:
	ct = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[78])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[79])))
	eS = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a8, eS)
	a = m.M
	if Q == 0 {
		goto aS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu + 1
	q = Q
O:
	eW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[80])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cy == 0 {
		goto aT
	}
	eY = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, q, cx)
	a = m.M
	u = eY
aU:
	if u == 0 {
		dk = q
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto Q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	E = m.Env.PyNumber_Invert(m, u)
	a = m.M
	if E != 0 {
		goto aV
	}
	cB = 0
	dw = g
	dx = c
	dy = e
	dz = h
	dA = cB
	dB = 303
	av = u
	dC = cB
	goto E
w:
	dq = 0
	aa = dq
	ab = c
	ac = ba
	ad = h
	ae = d
	af = bb
	ag = dq
	goto t
R:
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	fm = Fn11214(m)
	a = m.M
	if fm != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	do = m.G1
	if t != 0 {
		goto aX
	}
	dp = 30796
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + dp
	fn = m.G25
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, do+60307, b+32)
	a = m.M
aW:
	bd = c
	be = t
	bf = h
	bg = 302
	goto H
N:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	e = cq
	g = cs
	goto j
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	t = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto a0
	}
	dl = 0
	goto R
U:
	ba = 0
	bb = 302
	goto w
aQ:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aZ
	}
	goto U
L:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ch + 1
	N = cg
	O = a6
	goto M
a1:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ce + 1
a2:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= cf {
		N = an
		O = a5
		goto M
	}
	cg = an
	ch = cf
	a6 = a5
	goto L
K:
	if L < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eH = m.G1
	eI = m.G25
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+124907, b)
	a = m.M
	goto U
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 2 {
		goto a1
	}
	L = ca
	goto K
a3:
	a4 = 0
	cb = 302
	if L < a4 {
		ba = a4
		bb = cb
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cc = m.G1
	if L == 1 {
		goto a4
	}
	cd = 30796
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	eL = m.G25
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cc+60307, b+16)
	a = m.M
	ba = a4
	bb = cb
	goto w
a4:
	cd = 125401
	goto a5
a0:
	P = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		dl = 1
		goto R
	}
	cm = 0
	eP = m.T0[a7].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eQ = Fn11213(m, eP, 2)
	a = m.M
	if !(cm <= eQ) {
		cn = 0
		S = cn
		T = c
		F = t
		U = cm
		V = h
		W = cn
		X = 302
		Y = P
		Z = j
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		e = t
		g = P
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		e = t
		g = P
		goto j
	}
	cq = t
	cr = j
	cs = P
	goto N
V:
	G = c
	H = g
	I = h
	J = e
	K = 303
	goto b
aS:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a6
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cv, eU)
	a = m.M
	if eV == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cw = Fn11053(m, a8)
	a = m.M
	if cw == 0 {
		goto V
	}
	q = cw
	goto O
aT:
	eZ = m.Env.PyObject_GetAttr(m, q, cx)
	a = m.M
	u = eZ
	goto aU
P:
	aa = g
	ab = c
	ac = e
	ad = h
	ae = dk
	af = 303
	ag = 0
	goto t
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	l = Fn11200(m, h, E, 1)
	a = m.M
	if l == 0 {
		dk = E
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	e0 = m.G31
	if l == e0 {
		goto Z
	}
	e1 = m.G30
	if l == e1 {
		goto Z
	}
	e2 = m.G5
	if l != e2 {
		goto a7
	}
Z:
	e3 = m.G31
	cJ = base.B2i32(l == e3)
a8:
	e4 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[73])))
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cJ != 0 {
		goto a9
	}
	if ap == 0 {
		goto ba
	}
	e6 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	n = e6
bb:
	cK = 305
	if n == 0 {
		R = cK
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cL + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	aq = m.Env.PyObject_VectorcallMethod(m, e9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto x
	}
	a9 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		cO = a9
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN
bd:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if aq == 0 {
		R = cK
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR == 0 {
		c4 = aq
		goto aa
	}
l:
	fh = m.G5
	if e == fh {
		goto be
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
bf:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	as = m.Env.PyObject_VectorcallMethod(m, fj, b+112, int32(-2147483647), c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	if as != 0 {
		goto bg
	}
	R = 310
k:
	G = c
	H = g
	I = l
	J = e
	K = R
	goto b
a7:
	cI = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cI {
		cJ = cI
		goto a8
	}
	R = 304
	goto k
ac:
	R = 307
	goto k
aa:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto l
a9:
	if ap == 0 {
		goto bh
	}
	fa = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	i = fa
bi:
	if i == 0 {
		goto ac
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cS + 1
bj:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto bk
	}
	cT = 0
	S = g
	T = c
	F = i
	U = e
	V = l
	W = i
	X = 307
	Y = cT
	Z = cT
	goto i
ba:
	e7 = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	n = e7
	goto bb
bh:
	fb = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	i = fb
	goto bi
bk:
	fc = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < cU {
		goto bl
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = cU + 1
bl:
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fe
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, fg, b+112, int32(-2147483644), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ar == 0 {
		goto ac
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto l
	}
	c4 = ar
	goto aa
ag:
	aB = dj
	aC = c
	aD = g
	aE = l
	aF = e
	goto B
be:
	de = m.G30
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	fk = m.G5
	if 1073741823 < df {
		dh = de
		di = fk
		goto bn
	}
	dg = m.G30
	*(*int32)(unsafe.Add(a, uint32(dg))) = df + 1
	fl = m.G5
	dh = dg
	di = fl
bn:
	aB = dh
	aC = c
	aD = g
	aE = l
	aF = di
	goto B
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	db = m.G31
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		dj = db
		goto ag
	}
	dd = m.G31
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	dj = dd
	goto ag
aX:
	dp = 125401
	goto aY
}
func Fn11243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, bq, d1, aj, br, aN, bs, aO, bt, d2, d3, aP, bu, aQ, bv int32
	var ak, d4, d5, d6, d7, d8, bw, aR, aS, bx, d9, by, bz, aT, B, C int32
	var ea, eb, ec, ed, bA, f, bB, aU, al, ee, ef, n, bC, bD, eg, eh int32
	var ei, ej, bE, bF, bG, bH, bI, bJ, bK, bL, ek, bM, el, bN, em, en int32
	var k, aV, bO, aW, eo, ep, o, bP, aX, bQ, bR, bS, bT, eq, er, aY int32
	var c, bU, aZ, bV, bW, bX, es, bY, bZ, et, b0, eu, ev, b1, ew, b2 int32
	var ex, ey, g, b3, ez, b4, eA, b5, eB, eC, e, D, b6, eD, eE, b7 int32
	var b8, am, b9, eF, ca, a0, cb, cc, L, eG, eH, eI, eJ, a1, cd, ce int32
	var cf, eK, eL, eM, an, cg, a2, ch, ci, cj, a3, N, O, ck, cl, j int32
	var cm, cn, eN, a4, t, P, co, eO, eP, cp, cq, cr, cs, ct, cu, h int32
	var d, cv, eQ, a5, eR, Q, cw, cx, eS, eT, eU, cy, q, eV, cz, eW int32
	var cA, eX, eY, u, cB, cC, E, cD, cE, cF, p, cG, cH, cI, cJ, eZ int32
	var e0, e1, e2, cK, cL, e3, ao, e4, ap, e5, e6, l, cM, cN, e7, e8 int32
	var aq, cO, a6, cP, cQ, cR, cS, cT, e9, fa, i, cU, v, cV, cW, fb int32
	var cX, fc, fd, fe, ff, ar, cY, cZ, c0, c1, c2, c3, c4, c5, c6, fg int32
	var c7, c8, fh, fi, as, c9, da, db, dc, dd, de, df, dg, dh, fj, di int32
	var fk, at, au, R, dj, dk, dl, dm, fl, dn, do, fm, fn, fo, a7, a8 int32
	var dp, dq, dr, ds, av, aw, a9, ba, bb, bc, bd, s, S, T, F, U int32
	var V, W, X, Y, Z, dt, du, dv, dw, dx, dy, dz, dA, ax, dB, dC int32
	var dD, be, bf, bg, bh, bi, bj, bk, aa, ab, ac, ad, ae, af, ag, dE int32
	var dF, ay, az, aA, aB, aC, w, dG, dH, G, H, I, J, K, dI, bl int32
	var bm, bn, bo, bp, aD, aE, aF, aG, aH, dJ, dK, x, y, z, A, dL int32
	var dM, dN, dO, dP, dQ, r, aI, dR, dS, aJ, dT, dU, ah, aK, fp, fq int32
	var fr, aL, dV, dW, aM, dX, dY, dZ, ai int32
	var fs int64
	_, _, _, _, _ = d6, eJ, eM, fo, fr
	d0 = m.G0
	b = d0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bq = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d1
	fs = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fs
	if l3 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto A
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 36976
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 30796
	d4 = m.G10
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ak+124823, b+48)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	dZ = m.G1
	Fn11032(m, dZ+36930, 330, dZ+933)
	a = m.M
	ai = 0
f:
	m.G0 = b + 128
	return ai
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dV {
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dW
	if dW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 36976
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 30796
	fp = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aK+124823, b+80)
	a = m.M
	goto d
ak:
	ah = B + 2
	goto a
al:
	ah = B + 3
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, ef, b+112, int32(-2147483647), al)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if n != 0 {
		goto an
	}
	av = al
	aw = 332
o:
	a9 = 0
	G = a9
	H = av
	I = a9
	J = a9
	K = aw
b:
	dI = m.G1
	Fn11032(m, dI+36930, K, dI+933)
	a = m.M
	bl = 0
	bm = G
	bn = H
	bo = I
	bp = J
ao:
	if bm == 0 {
		x = bl
		y = bn
		z = bo
		A = bp
		goto p
	}
	aD = bl
	aE = bm
	aF = bn
	aG = bo
	aH = bp
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		x = aD
		y = aF
		z = aG
		A = aH
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		x = aD
		y = aF
		z = aG
		A = aH
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	x = aD
	y = aF
	z = aG
	A = aH
p:
	if z == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		r = x
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dP {
		r = x
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dQ
	if dQ != 0 {
		r = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		ai = r
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		ai = r
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		ai = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ai = r
	goto f
C:
	bw = (2 - l2) & 3
	if bw == 0 {
		aT = l2
		goto aq
	}
	aR = l2
	aS = b + 104 + l2<<2
	bx = bw
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if d9 == 0 {
		ah = aR
		goto a
	}
	by = aR + 1
	bz = bx + -1
	if bz != 0 {
		aR = by
		aS = aS + 4
		bx = bz
		goto ar
	}
	aT = by
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aT
	C = b + 104 + aT<<2
as:
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if ea == 0 {
		ah = B
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if eb != 0 {
		goto at
	}
	ah = B + 1
	goto a
ah:
	d7 = m.G1
	d8 = Fn11199(m, l3, br, b+112, b+104, l2, aj, d7+36976)
	a = m.M
	if d8 < 0 {
		goto d
	}
	goto C
z:
	if l2 != 2 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto g
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	d2 = m.G1
	d3 = Fn11199(m, l3, br, b+112, b+104, l2, aj, d2+36976)
	a = m.M
	if d3 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto A
at:
	ec = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ec == 0 {
		goto ak
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ed == 0 {
		goto al
	}
	bA = B + 4
	if bA != 2 {
		B = bA
		C = C + 16
		goto as
	}
	goto g
h:
	if w == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	G = az
	H = ay
	I = aB
	J = aA
	K = aC
	goto b
u:
	dE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dE {
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = af
		w = ag
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF
	if dF != 0 {
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = af
		w = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = af
	w = ag
	goto h
D:
	if bi == 0 {
		ay = be
		az = bf
		aA = bg
		aB = bh
		aC = bj
		w = bk
		goto h
	}
	aa = be
	ab = bf
	ac = bg
	ad = bh
	ae = bi
	af = bj
	ag = bk
	goto u
E:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	be = dv
	bf = dw
	bg = dx
	bh = dy
	bi = dz
	bj = dA
	bk = dB
	goto D
i:
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Y == 0 {
		be = S
		bf = T
		bg = U
		bh = V
		bi = W
		bj = X
		bk = Z
		goto D
	}
	dv = S
	dw = T
	dx = U
	dy = V
	dz = W
	dA = X
	ax = Y
	dB = Z
	goto E
H:
	s = 0
	if bb == s {
		G = ba
		H = s
		I = bc
		J = s
		K = bd
		goto b
	}
	S = s
	T = ba
	F = bb
	U = s
	V = bc
	W = s
	X = bd
	Y = s
	Z = s
	goto i
an:
	eg = m.G31
	if n == eg {
		goto I
	}
	eh = m.G30
	if n == eh {
		goto I
	}
	ei = m.G5
	if n != ei {
		goto ay
	}
I:
	ej = m.G31
	bG = base.B2i32(n == ej)
az:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if bG == 0 {
		goto aA
	}
	bJ = m.G30
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		r = bJ
		goto c
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	r = bL
	goto c
ay:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bE <= bF {
		bG = bF
		goto az
	}
	ba = 0
	bb = n
	bc = bE
	bd = 332
	goto H
aA:
	ek = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[73])))
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bN == 0 {
		goto aB
	}
	em = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, f, bM)
	a = m.M
	k = em
aC:
	aV = 334
	if k == 0 {
		av = al
		aw = aV
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
aD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	o = m.Env.PyObject_VectorcallMethod(m, ep, b+112, int32(-2147483647), aW)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto v
	}
	aX = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		bR = aX
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ
aE:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if o == 0 {
		av = aW
		aw = aV
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bT + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	aY = 0
	c = m.Env.PyObject_VectorcallMethod(m, er, b+112, int32(-2147483646), aY)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto w
	}
	aZ = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		bW = aZ
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV
aG:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if c == 0 {
		av = aY
		aw = aV
		goto o
	}
	es = m.G5
	if c != es {
		goto aH
	}
	bY = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	et = m.G5
	if 1073741823 < bZ {
		dq = bY
		dr = et
		goto aI
	}
	b0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	eu = m.G5
	dq = b0
	dr = eu
aI:
	ds = 0
	aD = dq
	aE = dr
	aF = ds
	aG = 0
	aH = ds
	goto ap
aB:
	en = m.Env.PyObject_GetAttr(m, f, bM)
	a = m.M
	k = en
	goto aC
aH:
	ev = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[76])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if b2 == 0 {
		goto aJ
	}
	ex = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	g = ex
aK:
	if g != 0 {
		goto aL
	}
	b3 = 0
	G = c
	H = aY
	I = b3
	J = b3
	K = 337
	goto b
aJ:
	ey = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	g = ey
	goto aK
aL:
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[77])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto aM
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	e = eB
aN:
	if e != 0 {
		goto aO
	}
	D = 0
	S = D
	T = c
	F = g
	U = D
	V = D
	W = D
	X = 337
	Y = D
	Z = D
	goto i
aM:
	eC = m.Env.PyObject_GetAttr(m, c, b4)
	a = m.M
	e = eC
	goto aN
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G21
	if b6 == eD {
		goto aP
	}
	eE = m.G20
	if b6 != eE {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 != 2 {
		L = b7
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		ca = b8
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b9 + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = eF
aR:
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cb <= 1073741823 {
		ci = am
		cj = cb
		a3 = a0
		goto L
	}
	N = am
	O = a0
M:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		h = N
		d = O
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl == 0 {
		cs = N
		ct = e
		cu = O
		goto N
	}
	h = N
	d = O
j:
	cv = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[79])))
	eR = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a5, eR)
	a = m.M
	if Q == 0 {
		goto aS
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		q = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw + 1
	q = Q
O:
	eV = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[84])))
	eW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cA == 0 {
		goto aT
	}
	eX = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, q, cz)
	a = m.M
	u = eX
aU:
	if u == 0 {
		dj = q
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	E = m.Env.PyNumber_Invert(m, u)
	a = m.M
	if E != 0 {
		goto aV
	}
	cD = 0
	dv = d
	dw = c
	dx = h
	dy = g
	dz = cD
	dA = 339
	ax = u
	dB = cD
	goto E
x:
	dp = 0
	aa = dp
	ab = c
	ac = a7
	ad = g
	ae = e
	af = a8
	ag = dp
	goto u
R:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto S
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	fl = Fn11214(m)
	a = m.M
	if fl != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk
	dn = m.G1
	if t != 0 {
		goto aX
	}
	do = 30796
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn + do
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, dn+60307, b+32)
	a = m.M
aW:
	ba = c
	bb = t
	bc = g
	bd = 337
	goto H
N:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	h = cs
	d = cu
	goto j
aZ:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	t = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto a0
	}
	dk = 0
	goto R
U:
	a7 = 0
	a8 = 337
	goto x
aQ:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aZ
	}
	goto U
L:
	*(*int32)(unsafe.Add(a, uint32(a3))) = cj + 1
	N = ci
	O = a3
	goto M
a1:
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cg + 1
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741824 <= ch {
		N = an
		O = a2
		goto M
	}
	ci = an
	cj = ch
	a3 = a2
	goto L
K:
	if L < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eG = m.G1
	eH = m.G25
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+124907, b)
	a = m.M
	goto U
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc == 2 {
		goto a1
	}
	L = cc
	goto K
a3:
	a1 = 0
	cd = 337
	if L < a1 {
		a7 = a1
		a8 = cd
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ce = m.G1
	if L == 1 {
		goto a4
	}
	cf = 30796
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	eK = m.G25
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, ce+60307, b+16)
	a = m.M
	a7 = a1
	a8 = cd
	goto x
a4:
	cf = 125401
	goto a5
a0:
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		dk = 1
		goto R
	}
	co = 0
	eO = m.T0[a4].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eP = Fn11213(m, eO, 2)
	a = m.M
	if !(co <= eP) {
		cp = 0
		S = cp
		T = c
		F = t
		U = co
		V = g
		W = cp
		X = 337
		Y = P
		Z = j
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		h = t
		d = P
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		h = t
		d = P
		goto j
	}
	cs = t
	ct = j
	cu = P
	goto N
V:
	G = c
	H = d
	I = g
	J = h
	K = 339
	goto b
aS:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a6
	}
	eS = m.G11
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cx, eT)
	a = m.M
	if eU == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cy = Fn11053(m, a5)
	a = m.M
	if cy == 0 {
		goto V
	}
	q = cy
	goto O
aT:
	eY = m.Env.PyObject_GetAttr(m, q, cz)
	a = m.M
	u = eY
	goto aU
P:
	aa = d
	ab = c
	ac = h
	ad = g
	ae = dj
	af = 339
	ag = 0
	goto u
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	p = Fn11200(m, g, E, 1)
	a = m.M
	if p == 0 {
		dj = E
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eZ = m.G31
	if p == eZ {
		goto Z
	}
	e0 = m.G30
	if p == e0 {
		goto Z
	}
	e1 = m.G5
	if p != e1 {
		goto a7
	}
Z:
	e2 = m.G31
	cL = base.B2i32(p == e2)
a8:
	e3 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[73])))
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cL != 0 {
		goto a9
	}
	if ap == 0 {
		goto ba
	}
	e5 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	l = e5
bb:
	cM = 341
	if l == 0 {
		R = cM
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aq = m.Env.PyObject_VectorcallMethod(m, e8, b+112, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto y
	}
	a6 = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		cQ = a6
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP
bd:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aq == 0 {
		R = cM
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT == 0 {
		c6 = aq
		goto aa
	}
l:
	fg = m.G5
	if d == fg {
		goto be
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bf:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	as = m.Env.PyObject_VectorcallMethod(m, fi, b+112, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if as != 0 {
		goto bg
	}
	R = 346
k:
	G = c
	H = d
	I = p
	J = h
	K = R
	goto b
a7:
	cK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto a8
	}
	R = 340
	goto k
ac:
	R = 343
	goto k
aa:
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto l
a9:
	if ap == 0 {
		goto bh
	}
	e9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	i = e9
bi:
	if i == 0 {
		goto ac
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cU + 1
bj:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto bk
	}
	cV = 0
	S = d
	T = c
	F = i
	U = h
	V = p
	W = i
	X = 343
	Y = cV
	Z = cV
	goto i
ba:
	e6 = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	l = e6
	goto bb
bh:
	fa = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	i = fa
	goto bi
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cW + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	fb = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < cX {
		goto bm
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = cX + 1
bm:
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, ff, b+112, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ar == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto l
	}
	c6 = ar
	goto aa
m:
	bl = at
	bm = c
	bn = au
	bo = p
	bp = h
	goto ao
be:
	dg = m.G30
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	fj = m.G5
	if 1073741823 < dh {
		at = dg
		au = fj
		goto m
	}
	di = m.G30
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	fk = m.G5
	at = di
	au = fk
	goto m
bg:
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	dd = m.G31
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if !(de <= 1073741823) {
		at = dd
		au = d
		goto m
	}
	df = m.G31
	*(*int32)(unsafe.Add(a, uint32(df))) = de + 1
	at = df
	au = d
	goto m
aX:
	do = 125401
	goto aY
}
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, df, b, I, ao, ap, aR, aq, aS, ar, aT, as, aU, at, aV, au int32
	var aW, av, aX, dg, dh, aY, di, aZ, dj, a0, o, a1, dk, a2, dl, a3 int32
	var p, a4, dm, a5, dn, a6, q, do, aw, dp, ax, dq, ay, dr, az, J int32
	var a7, a8, K, a9, ba, bb, L, bc, aA, aB, aC, aD, bd, aE, be, aF int32
	var bf, aG, bg, ds, bh, dt, bi, aH, du, bj, dv, bk, aI, dw, bl, dx int32
	var bm, w, dy, bn, bo, dz, dA, dB, k, h, i, l, dC, dD, dE, c int32
	var bp, dF, dG, dH, bq, br, N, aJ, dI, dJ, dK, bs, bt, dL, dM, e int32
	var bu, bv, bw, bx, dN, dO, O, by, aK, bz, bA, bB, bC, bD, dP, bE int32
	var dQ, bF, dR, dS, bG, bH, bI, bJ, dT, bK, dU, dV, bL, bM, dW, bN int32
	var dX, bO, dY, dZ, f, bP, d0, bQ, d1, bR, d2, d3, r, bS, bT, d4 int32
	var d5, P, bU, bV, bW, bX, bY, bZ, b0, d6, b1, d7, b2, d8, d9, j int32
	var ea, b3, eb, b4, ec, ed, n, ee, b5, ef, b6, eg, eh, s, ei, ej int32
	var Q, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ek, ch, ci, el, aL int32
	var em, x, cj, ck, en, eo, ep, cl, g, eq, cm, er, cn, es, et, t int32
	var co, cp, eu, ev, ew, R, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, aM, aN, aO, S, aP, cD, cE, y, z, A, B, cF, cG int32
	var C, D, E, T, U, V, cH, cI, F, G, W, X, cJ, cK, d, cL int32
	var u, Y, cM, cN, Z, cO, cP, aa, cQ, cR, ab, cS, cT, ac, cU, cV int32
	var ad, cW, cX, ae, cY, cZ, af, ag, ex, ey, ez, ah, c0, c1, ai, c2 int32
	var c3, aj, c4, c5, ak, c6, c7, al, c8, c9, am, da, db, an, dc, dd int32
	var de, H int32
	var aQ, eA, eB, eC, eD int64
	_, _, _ = dy, dB, ez
	v = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	I = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	if l3 == v {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30796
	dy = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ad
	}
	bn = w + 6360
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 4 {
		goto af
	}
	bo = 7
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, w+124823, b)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	de = m.G1
	Fn11032(m, de+100500, 1251, de+933)
	a = m.M
	H = 0
d:
	m.G0 = b + 128
	return H
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 30796
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ag+124823, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto ah
	}
	dC = m.G1
	dD = m.G6
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+55529)
	a = m.M
	d = 1253
a:
	cL = m.G1
	Fn11032(m, cL+100500, d, cL+933)
	a = m.M
	u = 0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae == 0 {
		H = u
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		H = u
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		H = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	H = u
	goto d
w:
	az = 0
	switch l2 + -4 {
	case 0:
		aA = v
		aB = az
		aC = az
		goto F
	case 1:
		ba = az
		bb = v
		goto G
	case 2:
		a8 = v
		goto H
	case 3:
		goto ai
	default:
		goto ac
	}
x:
	dg = m.G1
	dh = Fn11199(m, l3, l1+l2<<2, b+64, b+96, l2, ao, dg+104311)
	a = m.M
	if dh < 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY != 0 {
		o = aY
		goto aj
	}
	di = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aZ {
		goto ak
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aZ + 1
ak:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	o = a0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 != 0 {
		p = a1
		goto al
	}
	dk = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a2 {
		goto am
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a2 + 1
am:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	p = a3
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		q = a4
		goto an
	}
	dm = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a5 {
		goto ao
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = a5 + 1
ao:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	q = a6
an:
	if 3 < uint32(l2) {
		k = q
		h = o
		i = p
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if do != 0 {
		goto ap
	}
	af = l2
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	goto x
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	goto y
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	goto z
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	goto A
C:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto B
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto C
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto D
ap:
	aw = l2 + 1
	if aw == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+96+aw<<2)))
	if dp == 0 {
		af = aw
		goto e
	}
	ax = l2 + 2
	if ax == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+96+ax<<2)))
	if dq == 0 {
		af = ax
		goto e
	}
	ay = l2 + 3
	if ay == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+96+ay<<2)))
	if dr == 0 {
		af = ay
		goto e
	}
	k = q
	h = o
	i = p
	goto b
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aB != 0 {
		aH = aB
		goto aB
	}
	ds = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bh {
		goto aC
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh + 1
aC:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	aH = bi
aB:
	if aC != 0 {
		aI = aC
		goto aD
	}
	du = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bj {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bj + 1
aE:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	aI = bk
aD:
	if aA != 0 {
		k = aA
		h = aH
		i = aI
		goto b
	}
	dw = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bl {
		goto aF
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl + 1
aF:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	k = bm
	h = aH
	i = aI
	goto b
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	aA = bb
	aB = L
	aC = ba
	goto F
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ba = K
	bb = a8
	goto G
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	a8 = J
	goto H
ad:
	bn = w + 7330
	goto ae
af:
	bo = 4
	goto ag
ah:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = b + 68
	br = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[90])))
	if aJ != dI {
		goto aK
	}
	bs = 24
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(N+bs)))
	if bt == 0 {
		goto I
	}
	dL = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, bq, -2147483646, 0)
	a = m.M
	e = dL
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bw = 1253
	if e == 0 {
		d = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	O = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483643), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto t
	}
	aK = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		bA = aK
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz
aO:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if O == 0 {
		d = bw
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	dP = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[92])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bF == 0 {
		goto aP
	}
	dR = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, h)
	a = m.M
	bG = dR
aQ:
	if 0 <= bG {
		goto aR
	}
	d = 1254
	goto a
I:
	dM = m.Env.PyObject_VectorcallDict(m, N, bq, int32(-2147483646), int32(0))
	a = m.M
	e = dM
	goto aM
aK:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+85)))
	if dJ&8 == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bs = dK
	goto aL
aP:
	dS = m.Env.PyObject_SetAttr(m, c, bE, h)
	a = m.M
	bG = dS
	goto aQ
aR:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[93])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[94])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bK == 0 {
		goto aS
	}
	dU = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, c, bJ, bI)
	a = m.M
	bL = dU
aT:
	if 0 <= bL {
		goto aU
	}
	d = 1255
	goto a
aS:
	dV = m.Env.PyObject_SetAttr(m, c, bJ, bI)
	a = m.M
	bL = dV
	goto aT
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aV:
	dW = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[95])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bO == 0 {
		goto aW
	}
	dY = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	f = dY
aX:
	if f != 0 {
		goto aY
	}
	bP = 0
	y = 1256
	z = c
	A = bP
	B = bP
L:
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		C = y
		D = A
		E = B
		goto u
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		C = y
		D = A
		E = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = y
	D = A
	E = B
u:
	if E == 0 {
		F = C
		G = D
		goto v
	}
	T = C
	U = D
	V = E
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		F = T
		G = U
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		F = T
		G = U
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = T
	G = U
v:
	if G == 0 {
		d = F
		goto a
	}
	W = F
	X = G
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		d = W
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = W
	goto a
aW:
	dZ = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	f = dZ
	goto aX
aY:
	d0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[96])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bR == 0 {
		goto a1
	}
	d2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	r = d2
a2:
	if r != 0 {
		goto a3
	}
	cz = 1256
	cA = c
	cB = f
	cC = 0
a4:
	aM = cz
	aN = cA
	aO = 0
	S = cB
	aP = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if aN == 0 {
		C = aM
		D = aO
		E = aP
		goto u
	}
	y = aM
	z = aN
	A = aO
	B = aP
	goto L
a1:
	d3 = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	r = d3
	goto a2
a3:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[97])))
	P = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483645), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if P == 0 {
		d = 1256
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a6:
	d6 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[98])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b2 == 0 {
		goto a7
	}
	d8 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	j = d8
a8:
	if j != 0 {
		goto a9
	}
	W = 1258
	X = c
	goto a0
a7:
	d9 = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	j = d9
	goto a8
a9:
	ea = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[99])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b4 == 0 {
		goto ba
	}
	ec = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	n = ec
bb:
	if n != 0 {
		goto bc
	}
	y = 1258
	z = j
	A = c
	B = 0
	goto L
ba:
	ed = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	n = ed
	goto bb
bc:
	ee = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[100])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if b6 == 0 {
		goto bd
	}
	eg = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	s = eg
be:
	if s != 0 {
		goto bf
	}
	aM = 1258
	aN = j
	aO = c
	S = n
	aP = 0
	goto a5
bd:
	eh = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	s = eh
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, ej, b+64, int32(-2147483644), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if Q == 0 {
		d = 1258
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	ek = m.G5
	if i == ek {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
bg:
	ci = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[78])))
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[101])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if x == 0 {
		goto bh
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		g = x
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cj + 1
	g = x
W:
	eq = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[102])))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cn == 0 {
		goto bi
	}
	es = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, g, cm)
	a = m.M
	t = es
bj:
	if t != 0 {
		goto bk
	}
	cz = 1261
	cA = 0
	cB = g
	cC = c
	goto a4
X:
	T = 1261
	U = 0
	V = c
	goto aZ
f:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		u = cw
		goto E
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	u = cy
	goto E
bh:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bl
	}
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ck, eo)
	a = m.M
	if ep == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cl = Fn11053(m, aL)
	a = m.M
	if cl == 0 {
		goto X
	}
	g = cl
	goto W
bi:
	et = m.Env.PyObject_GetAttr(m, g, cm)
	a = m.M
	t = et
	goto bj
bk:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, ew, b+64, int32(-2147483644), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if R == 0 {
		d = 1261
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dW, b, dX, aN, aO, be, dY, dZ, O, aw, d0, d1, d2, ax, bf int32
	var d, d3, aP, bg, d4, d5, bh, H, d6, aQ, P, d7, bi, aR, ay, d8 int32
	var d9, ea, bj, bk, bl, aS, bm, eb, Q, u, w, az, h, I, f, J int32
	var v, i, C, j, s, k, e, l, ec, bn, ed, bo, ee, ef, q, bp int32
	var eg, bq, eh, br, ei, ej, aa, ek, el, c, bs, bt, bu, bv, bw, bx int32
	var by, bz, em, en, eo, ep, bA, bB, aT, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, eq, er, es, R, bO, bP, bQ, et, bR, aA, ag int32
	var bS, bT, bU, eu, ev, ew, bV, aB, bW, bX, ex, bY, ey, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, D, E, F, K, L, ah, N int32
	var cb, ai, cc, aj, cd, G, n, ce, ez, aU, eA, ak, cf, cg, eB, eC int32
	var eD, ch, r, eE, eF, eG, eH, ci, eI, cj, aV, ck, aW, aX, cl, cm int32
	var aY, cn, eJ, al, co, aZ, a0, cp, eK, cq, a1, ab, eL, eM, eN, aC int32
	var a2, cr, a3, cs, eO, ct, a4, cu, eP, cv, am, a5, eQ, aD, cw, cx int32
	var eR, eS, aE, cy, cz, cA, cB, cC, cD, a6, aF, cE, cF, cG, cH, aG int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, g, o, p, S, T int32
	var eT, cT, eU, cU, eV, eW, x, cV, eX, eY, eZ, aH, cW, a7, cX, cY int32
	var cZ, c0, c1, e0, c2, e1, c3, e2, e3, t, c4, e4, e5, e6, an, e7 int32
	var e8, aI, c5, c6, c7, c8, c9, da, db, dc, dd, e9, fa, fb, fc, de int32
	var df, dg, dh, fd, fe, aJ, di, dj, dk, dl, dm, dn, ff, fg, aK, do int32
	var dp, dq, dr, ds, dt, du, dv, a8, dw, dx, dy, fh, fi, fj, fk, a9 int32
	var ba, bb, bc, dz, aL, dA, dB, dC, dD, dE, dF, ao, ap, aq, ar, as int32
	var at, au, dG, dH, U, V, W, X, Y, Z, dI, dJ, dK, dL, y, z int32
	var A, B, dM, ac, ad, ae, af, dN, dO, dP, dQ, dR, dS, aM, dT, dU int32
	var dV, av int32
	var fl int64
	_, _, _, _, _, _ = d2, ea, es, ew, eS, fk
	bd = 0
	dW = m.G0
	b = dW - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	dX = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fl
	if l3 == bd {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto d
	}
	if aN == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 91439
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 125401
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ay+124823, b+48)
	a = m.M
d:
	dV = m.G1
	Fn11358(m, dV+91410, 786, dV+2301)
	a = m.M
	av = 0
k:
	m.G0 = b + 112
	return av
L:
	az = 0
	I = az
	J = az
	i = bh
	j = 1
	k = az
	l = az
	h = I
	f = J
	v = i
	C = j
	s = k
	e = l
b:
	ec = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[104])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bo == 0 {
		goto am
	}
	ee = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	q = ee
an:
	if q == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp + 1
ao:
	eg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[105])))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if br == 0 {
		goto ap
	}
	ei = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	aa = ei
aq:
	if aa == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	c = m.Env.PyObject_VectorcallMethod(m, el, b+104, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if c == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	em = m.G31
	if c == em {
		goto Q
	}
	en = m.G30
	if c == en {
		goto Q
	}
	eo = m.G5
	if c != eo {
		goto as
	}
Q:
	ep = m.G31
	bF = base.B2i32(c == ep)
at:
	if bF == 0 {
		goto au
	}
	if e&1 != 0 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aw:
	bH = 1
	if h == 0 {
		I = c
		i = c
		j = e
		k = bH
		l = bH
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		I = c
		i = c
		j = e
		k = bI
		l = bI
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	bL = 1
	if bK != 0 {
		I = c
		i = c
		j = e
		k = bL
		l = bL
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bM = 1
	I = c
	i = c
	j = e
	k = bM
	l = bM
	h = I
	v = i
	C = j
	s = k
	e = l
	goto b
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
az:
	eb = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	u = aS
	w = eb
	goto L
aA:
	if O == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
n:
	d3 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[107])))
	bg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bg {
		bh = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bg + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[107])))
	bh = d5
aB:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aQ = d6
aC:
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if P == 0 {
		goto aD
	}
	d7 = m.G5
	if P != d7 {
		goto ax
	}
aD:
	bi = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bi != 0 {
		aQ = bi
		goto aC
	}
	aR = 0
	Q = aR
	u = aR
	w = aR
	goto L
J:
	if l2 != 1 {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	d = ax
	goto n
K:
	dY = m.G1
	dZ = Fn11429(m, l3, l1+l2<<2, b+104, b+100, l2, aN, dY+91439)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ < 0 {
		goto aA
	}
	if l2 != 0 {
		d = O
		goto n
	}
	if O != 0 {
		d = O
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 91439
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 125401
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aw+124823, b+80)
	a = m.M
	goto d
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = be + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto K
o:
	if ad == 0 {
		goto p
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto p
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dP {
		goto q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dQ
	if dQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		av = ac
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		av = ac
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		av = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	av = ac
	goto k
a:
	dM = m.G1
	Fn11358(m, dM+91410, B, dM+2301)
	a = m.M
	ac = 0
	ad = y
	ae = z
	af = A
	goto o
l:
	if V == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	y = W
	z = X
	A = Y
	B = Z
	goto a
t:
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dG {
		U = ao
		V = ap
		W = aq
		X = ar
		Y = as
		Z = au
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dH
	if dH != 0 {
		U = ao
		V = ap
		W = aq
		X = ar
		Y = as
		Z = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	U = ao
	V = ap
	W = aq
	X = ar
	Y = as
	Z = au
	goto l
R:
	dz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = Q
	if aL == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dA {
		goto u
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dB
	if dB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if bb == 0 {
		U = a9
		V = ba
		W = D
		X = E
		Y = F
		Z = bc
		goto l
	}
	ao = a9
	ap = ba
	aq = D
	ar = E
	as = F
	at = bb
	au = bc
	goto t
c:
	if S == 0 {
		goto aG
	}
	eT = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[108])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cU == 0 {
		goto aH
	}
	eV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, d, cT)
	a = m.M
	x = eV
aI:
	if x != 0 {
		goto aJ
	}
	y = g
	z = o
	A = p
	B = 808
	goto a
S:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = cO
	o = cP
	p = cQ
	S = cR
	T = cS
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = 0
	if N != 0 {
		goto aK
	}
	cb = 0
	G = cb
	n = cb
x:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[109])))
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[110])))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aU, eA)
	a = m.M
	if ak == 0 {
		goto aL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		r = ak
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf + 1
	r = ak
T:
	if n == r {
		aD = 1
		goto y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if -1 < eF {
		goto z
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if eG&64 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+84))
	if -1 < ci {
		goto U
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if eI&64 == 0 {
		goto U
	}
	cj = 1
	if n == r {
		al = cj
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aV == 0 {
		goto aM
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 1 <= ck {
		goto aN
	}
	co = 0
aO:
	aD = co
y:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if N == 0 {
		goto W
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eR == G {
		goto W
	}
	eS = m.Env.PyException_SetTraceback(m, N, G)
	a = m.M
W:
	aE = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = N
	if aE == 0 {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if aD != 0 {
		goto aP
	}
	a6 = 0
	a9 = a6
	ba = a6
	bb = a6
	bc = ah
	goto R
aQ:
	D = c
	E = b8
	F = b9
	K = 0
	L = 1
	ah = ca
	goto g
am:
	ef = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	q = ef
	goto an
e:
	D = v
	E = f
	F = h
	K = s
	L = e
	ah = 793
	goto g
ap:
	ej = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	aa = ej
	goto aq
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto e
	}
	aT = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		bD = aT
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC
aR:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
as:
	bA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bA {
		bF = bA
		goto at
	}
	D = c
	E = f
	F = h
	K = s
	L = e
	ah = 794
	goto g
X:
	goto aQ
Y:
	J = b5
	i = c
	j = e
	k = b6
	l = b7
	f = J
	v = i
	C = j
	s = k
	e = l
	goto b
au:
	if u == 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if w == 0 {
		g = c
		o = f
		p = h
		S = s
		T = e
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		g = c
		o = f
		p = h
		S = s
		T = e
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 == 0 {
		cO = c
		cP = f
		cQ = h
		cR = s
		cS = e
		goto S
	}
	g = c
	o = f
	p = h
	S = s
	T = e
	goto c
av:
	if C&1 != 0 {
		goto aS
	}
	if h != 0 {
		goto aT
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 6354
	eq = m.G27
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, bN+11197, b+32)
	a = m.M
	b8 = f
	b9 = 0
	ca = 802
	goto X
aS:
	if f != 0 {
		goto aU
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU + 94515
	eu = m.G27
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bU+11197, b+16)
	a = m.M
	b8 = 0
	b9 = h
	ca = 804
	goto X
aT:
	R = m.Env.PyList_New(m, int32(2))
	a = m.M
	if R == 0 {
		D = c
		E = f
		F = h
		K = 0
		L = 1
		ah = 802
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		bR = bP
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	et = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bR = et
aW:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = c
	aA = 1
	ag = 0
	if f == ag {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b5 = R
	b6 = ag
	b7 = aA
	goto Y
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bV <= aB {
		goto Z
	}
	if aB <= bV>>1 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aX:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB + bX
	ex = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ex+aB<<2))) = c
	b5 = f
	b6 = 0
	b7 = bX
	goto Y
Z:
	bY = 0
	ey = m.Env.PyList_Append(m, f, c)
	a = m.M
	if ey != -1 {
		i = c
		j = e
		k = bY
		l = 1
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	D = c
	E = f
	F = h
	K = bY
	L = 1
	ah = 804
	goto g
aK:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cc + 1
aY:
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj == 0 {
		G = 0
		n = ai
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		G = aj
		n = ai
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd + 1
	G = aj
	n = ai
	goto x
aL:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aZ
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ch = Fn11374(m, aU)
	a = m.M
	if ch != 0 {
		r = ch
		goto T
	}
a0:
	a9 = G
	ba = N
	bb = n
	bc = 805
	goto R
z:
	eQ = m.Env.PyErr_GivenExceptionMatches(m, n, r)
	a = m.M
	aD = eQ
	goto y
U:
	if ci&67108864 == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= aZ {
		goto a1
	}
	a5 = 0
aa:
	aD = a5
	goto y
h:
	co = al
	goto aO
aM:
	aY = n
a2:
	if aY == 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cn != r {
		aY = cn
		goto a2
	}
	al = cj
	goto h
aN:
	aW = aV + 16
	aX = ck + -1
a4:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	cm = base.B2i32(cl == r)
	if cl == r {
		al = cm
		goto h
	}
	if aX != 0 {
		aW = aW + 4
		aX = aX + -1
		goto a4
	}
	al = cm
	goto h
a3:
	eJ = m.G14
	al = base.B2i32(r == eJ)
	goto h
a1:
	a0 = r + 16
	cp = aZ
a5:
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if n == eK {
		goto a6
	}
	cq = cp + -1
	if cq != 0 {
		a0 = a0 + 4
		cp = cq
		goto a5
	}
	a1 = 0
a7:
	ab = *(*int32)(unsafe.Add(a, uint32(r+16+a1<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if eN&64 == 0 {
		goto i
	}
	aC = 1
	if n == ab {
		am = aC
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if a2 == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cr < 1 {
		goto i
	}
	a3 = a2 + 16
	cs = cr
a9:
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eO == ab {
		am = aC
		goto j
	}
	ct = cs + -1
	if ct == 0 {
		goto i
	}
	a3 = a3 + 4
	cs = ct
	goto a9
a6:
	a5 = 1
	goto aa
j:
	a5 = am
	goto aa
ba:
	am = 0
	goto j
i:
	cv = a1 + 1
	if cv != aZ {
		a1 = cv
		goto a7
	}
	goto ba
a8:
	a4 = n
bb:
	if a4 == 0 {
		goto bc
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cu != ab {
		a4 = cu
		goto bb
	}
	am = aC
	goto j
bc:
	eP = m.G14
	if ab == eP {
		am = aC
		goto j
	}
	goto i
aP:
	aF = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cE
	if aF == cE {
		goto F
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = Q
	if aG == 0 {
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if u == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if w == 0 {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cO = D
	cP = E
	cQ = F
	cR = K
	cS = L
	goto S
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	fh = m.G1
	fi = m.G27
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, fh+11197, b)
	a = m.M
	ao = 0
	ap = a8
	aq = g
	ar = dw
	as = dx
	at = a8
	au = dy
	goto t
f:
	e9 = m.G31
	if g == e9 {
		goto ac
	}
	fa = m.G30
	if g == fa {
		goto ac
	}
	fb = m.G5
	if g != fb {
		goto bd
	}
ac:
	fc = m.G31
	df = base.B2i32(g == fc)
be:
	if df != 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
bf:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aJ = m.Env.PyObject_VectorcallMethod(m, fe, b+104, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if aJ != 0 {
		goto bg
	}
	y = g
	z = o
	A = p
	B = 813
	goto a
ae:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	goto f
aG:
	if T&1 == 0 {
		goto f
	}
	e0 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[108])))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if c3 == 0 {
		goto bh
	}
	e2 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	t = e2
bi:
	if t != 0 {
		goto bj
	}
	y = g
	z = o
	A = p
	B = 810
	goto a
aH:
	eW = m.Env.PyObject_GetAttr(m, d, cT)
	a = m.M
	x = eW
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cV + 1
bk:
	eX = m.G1
	if p == 0 {
		dv = eX + 6354
		a8 = x
		dw = o
		dx = 0
		dy = 808
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aH = m.Env.PyObject_VectorcallMethod(m, eZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto I
	}
	a7 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		cY = a7
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX
bl:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if aH == 0 {
		y = g
		z = o
		A = p
		B = 808
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 == 0 {
		dd = aH
		goto ae
	}
	goto f
bh:
	e3 = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	t = e3
	goto bi
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c4 + 1
bm:
	e4 = m.G1
	if o == 0 {
		dv = e4 + 94515
		a8 = t
		dw = 0
		dx = p
		dy = 810
		goto ab
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[113])))
	an = m.Env.PyBytes_Join(m, e6, o)
	a = m.M
	if an == 0 {
		ao = 0
		ap = t
		aq = g
		ar = o
		as = p
		at = t
		au = 810
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aI = m.Env.PyObject_VectorcallMethod(m, e8, b+104, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto af
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	if aI == 0 {
		y = g
		z = o
		A = p
		B = 810
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto f
	}
	dd = aI
	goto ae
bd:
	de = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= de {
		df = de
		goto be
	}
	y = g
	z = o
	A = p
	B = 811
	goto a
m:
	ds = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < dt {
		ac = ds
		ad = g
		ae = o
		af = p
		goto o
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = dt + 1
	ac = du
	ad = g
	ae = o
	af = p
	goto o
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bn:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dn
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aK = m.Env.PyObject_VectorcallMethod(m, fg, b+104, int32(-2147483647), dn)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if aK == 0 {
		y = g
		z = o
		A = p
		B = 814
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto m
}
func Fn12210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, c2, b, c3, ao, ap, aK, aq, c4, c5, v, X, c6, c7, c8, Y int32
	var aL, ar, aM, Z, aN, c9, aO, aP, w, da, aa, db, dc, dd, aQ, aR int32
	var as, de, aS, aT, aU, aV, aW, aX, c, aY, df, at, dg, J, aZ, a0 int32
	var dh, di, dj, a1, l, dk, dl, au, av, a2, a3, a4, a5, K, x, a6 int32
	var a7, a8, s, a9, ba, bb, bc, bd, ab, dm, dn, i, be, bf, ac, do int32
	var dp, dq, dr, ad, bg, bh, bi, bj, aw, bk, ds, bl, dt, ax, du, L int32
	var bm, bn, dv, dw, dx, bo, n, dy, bp, dz, bq, dA, dB, o, br, bs int32
	var dC, dD, ay, az, bt, bu, bv, bw, N, bx, y, by, dE, bz, d, bA int32
	var bB, bC, bD, bE, O, dF, dG, bF, bG, bH, dH, bI, dI, aA, dJ, P int32
	var bJ, bK, dK, dL, dM, bL, bM, bN, p, dN, dO, aB, aC, bO, bP, bQ int32
	var bR, Q, bS, z, bT, bU, q, bV, bW, bX, bY, A, bZ, b0, b1, dP int32
	var dQ, b2, dR, aD, dS, R, b3, b4, dT, dU, dV, b5, j, dW, b6, dX int32
	var b7, dY, dZ, k, ae, b8, d0, b9, d1, d2, d3, af, ag, ah, ca, d4 int32
	var d5, aE, aF, cb, cc, cd, ce, cf, S, B, cg, ch, ai, ci, cj, ck int32
	var cl, cm, cn, co, aG, cp, d6, cq, d7, aj, d8, cr, cs, ct, cu, T int32
	var d9, ea, eb, ec, cv, cw, U, ed, ee, ef, eg, cx, cy, V, eh, ei int32
	var ej, ek, t, cz, cA, el, em, en, eo, C, cB, ep, eq, er, ak, cC int32
	var cD, cE, cF, D, cG, es, et, eu, al, cH, cI, cJ, cK, E, cL, ev int32
	var ew, am, cM, cN, cO, cP, aH, cQ, ex, cR, cS, e, f, g, h, cT int32
	var F, G, H, I, cU, cV, cW, cX, r, u, cY, cZ, an, c0, c1, W int32
	var ey, aI, ez int64
	_, _, _, _, _ = c8, da, dd, d3, en
	aJ = 0
	c2 = m.G0
	b = c2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	c3 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	if l3 == aJ {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 87473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 125401
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+124823, b+32)
	a = m.M
b:
	aX = m.G1
	Fn11952(m, aX+87421, 942, aX+1743)
	a = m.M
	W = 0
e:
	m.G0 = b + 112
	return W
c:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto s
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		W = r
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		W = r
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		W = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = r
	goto e
g:
	if G == 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if I == 0 {
		r = F
		u = H
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		r = F
		u = H
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		r = F
		u = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = F
	u = H
	goto c
a:
	cT = m.G1
	Fn11952(m, cT+87421, e, cT+1743)
	a = m.M
	F = 0
	G = f
	H = g
	I = h
	goto g
t:
	aY = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[118])))
	at = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[119])))
	dg = *(*int32)(unsafe.Add(a, uint32(at)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, df, at, dg)
	a = m.M
	if J == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		l = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ + 1
	l = J
u:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = m.G43
	if dk == dl {
		goto ab
	}
	K = l
	x = 0
	a6 = b + 100
	a7 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a8 = 0
	s = Fn11940(m, K, a6, a7, a8)
	a = m.M
	if x == a8 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
ad:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	i = m.Env.PyObject_VectorcallMethod(m, dn, b+96, int32(-2147483647), ab)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	ac = 976
	if i != 0 {
		goto ae
	}
	e = ac
	f = ab
	g = c
	h = 0
	goto a
x:
	as = 0
	de = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	aS = m.T0[de].(func(*base.Module, int32, int32) int32)(m, Z, as)
	a = m.M
	if aS != 0 {
		c = aS
		goto t
	}
	aT = 942
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= 1073741823 {
		goto af
	}
	e = aT
	f = as
	g = aU
	h = 0
	goto a
ag:
	if v == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
k:
	aM = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[116])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	if aN < 1 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if c9 != 28 {
		goto x
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[117]))) = aP
	w = *(*int32)(unsafe.Add(a, uint32(aO+1003508+aP<<2)+2528))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w))) = aI
	da = m.Env.PyObject_Init(m, w, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	c = w
	goto t
q:
	if l2 != 1 {
		goto Z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	ar = Y
	goto k
r:
	aq = 0
	c4 = m.G1
	c5 = Fn12121(m, l3, l1+l2<<2, b+96, aq, b+92, l2, ao, c4+87473, aq)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c5 < aq {
		goto ag
	}
	if l2 != 0 {
		ar = v
		goto k
	}
	if v != 0 {
		ar = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 87473
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 125401
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, X+124823, b+64)
	a = m.M
	goto b
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto r
af:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aT
	f = as
	g = aW
	h = 0
	goto a
y:
	cS = 0
	e = cR
	f = cS
	g = c
	h = cS
	goto a
j:
	cR = 975
	goto y
aa:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aj
	}
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a0, di)
	a = m.M
	if dj == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a1 = Fn11955(m, at)
	a = m.M
	if a1 == 0 {
		goto j
	}
	l = a1
	goto u
ab:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	K = au
	x = av
	a6 = b + 96
	a7 = 2
	goto ac
ae:
	do = m.G31
	if i == do {
		goto A
	}
	dp = m.G30
	if i == dp {
		goto A
	}
	dq = m.G5
	if i != dq {
		goto am
	}
A:
	dr = m.G31
	bh = base.B2i32(i == dr)
an:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if bh == 0 {
		goto ao
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		r = aw
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk + 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = ds
	u = c
	goto c
C:
	e = 979
	f = ab
	g = c
	h = 0
	goto a
d:
	cu = 0
	T = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[118])))
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[123])))
	cv = Fn11941(m, T+874792, cu, d9, c, ea, eb, ec)
	a = m.M
	if cv != 0 {
		goto ap
	}
	e = 987
	f = d
	g = c
	h = cu
	goto a
D:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto d
l:
	d6 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < cq {
		goto aq
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = cq + 1
aq:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	if aj == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto d
	}
	ct = aj
	goto D
ar:
	aG = 983
	if 1073741823 < ae {
		e = aG
		f = d
		g = c
		h = A
		goto a
	}
	cp = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		e = aG
		f = d
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aG
	f = d
	g = c
	h = A
	goto a
as:
	co = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co == 0 {
		goto at
	}
	e = af
	f = ag
	g = c
	h = 0
	goto a
au:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d5 = m.G43
	if d4 == d5 {
		goto av
	}
	cf = b + 100
	S = k
	B = 0
	cg = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	ez = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(ez, int64(32))
	ch = 0
	ai = Fn11940(m, S, cf, cg, ch)
	a = m.M
	if B == ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if ai != 0 {
		goto ax
	}
	e = 983
	f = d
	g = c
	h = 0
	goto a
F:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca <= 1073741823 {
		goto as
	}
	e = af
	f = ag
	g = c
	h = 0
	goto a
n:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dO = m.G43
	if dN == dO {
		goto ay
	}
	Q = p
	bS = b + 100
	z = 0
	bT = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	bU = 0
	q = Fn11940(m, Q, bS, bT, bU)
	a = m.M
	if z == bU {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	A = 0
	if q != 0 {
		goto aA
	}
	e = 982
	f = d
	g = c
	h = A
	goto a
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM <= 1073741823 {
		goto aC
	}
	e = ac
	f = 0
	g = c
	h = ad
	goto a
am:
	ad = 0
	bg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bg < ad {
		goto aB
	}
	bh = bg
	goto an
ao:
	bl = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[118])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[124])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ax, du)
	a = m.M
	if L == 0 {
		goto aD
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		n = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	n = L
H:
	dy = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[125])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bq == 0 {
		goto aE
	}
	dA = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	o = dA
aF:
	if o != 0 {
		goto aG
	}
	af = 979
	ag = 0
	ah = n
	goto F
aD:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aH
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bn, dw)
	a = m.M
	if dx == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bo = Fn11955(m, ax)
	a = m.M
	if bo == 0 {
		goto C
	}
	n = bo
	goto H
aE:
	dB = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	o = dB
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dD = m.G43
	if dC == dD {
		goto aI
	}
	N = o
	bx = b + 100
	y = 0
	by = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	bz = 0
	d = Fn11940(m, N, bx, by, bz)
	a = m.M
	if y == bz {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if d != 0 {
		goto aK
	}
	cR = 979
	goto y
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu + 1
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	N = ay
	bx = b + 96
	y = az
	by = 2
	goto aJ
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
aN:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bF = m.Env.PyObject_VectorcallMethod(m, dG, b+96, int32(-2147483647), O)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if bF == 0 {
		e = 980
		f = d
		g = c
		h = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	dH = m.G5
	if d == dH {
		goto l
	}
	bI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[118])))
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aA, dJ)
	a = m.M
	if P == 0 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		p = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	p = P
	goto n
aO:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto M
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bK, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	e = 982
	f = d
	g = c
	h = O
	goto a
M:
	bL = Fn11955(m, aA)
	a = m.M
	if bL != 0 {
		p = bL
		goto n
	}
	e = 982
	f = d
	g = c
	h = O
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		e = ac
		f = 0
		g = c
		h = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = ac
	f = 0
	g = c
	h = ad
	goto a
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bO + 1
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bP {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bP + 1
aR:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	Q = aB
	bS = b + 96
	z = aC
	bT = 2
	goto az
aA:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dP = m.G5
	if q == dP {
		goto l
	}
aT:
	b2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[118])))
	aD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[124])))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aD, dS)
	a = m.M
	if R == 0 {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		j = R
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b3 + 1
	j = R
P:
	dW = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[128])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b7 == 0 {
		goto aV
	}
	dY = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, j, b6)
	a = m.M
	k = dY
aW:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ar
	}
	if 1073741823 < ae {
		goto Q
	}
	b8 = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d0 != 0 {
		goto au
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9 + 58507
	d1 = m.G27
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, b9+11197, b+16)
	a = m.M
	af = 983
	ag = d
	ah = k
	goto F
O:
	dQ = m.G5
	if q == dQ {
		goto l
	}
	goto aT
aU:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto R
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b4, dU)
	a = m.M
	if dV != 0 {
		goto aX
	}
	e = 983
	f = d
	g = c
	h = A
	goto a
R:
	b5 = Fn11955(m, aD)
	a = m.M
	if b5 != 0 {
		j = b5
		goto P
	}
	e = 983
	f = d
	g = c
	h = A
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aV:
	dZ = m.Env.PyObject_GetAttr(m, j, b6)
	a = m.M
	k = dZ
	goto aW
av:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cb + 1
aY:
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cc {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cc + 1
aZ:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cf = b + 96
	S = aE
	B = aF
	cg = 3
	goto aw
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto d
	}
	ct = ai
	goto D
at:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = af
	f = ag
	g = c
	h = 0
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = 0
	U = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	ee = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122])))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[118])))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[130])))
	cx = Fn11941(m, U+874808, cw, ed, c, ee, ef, eg)
	a = m.M
	if cx == 0 {
		e = 990
		f = d
		g = c
		h = cw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	cy = 0
	V = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	ej = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[118])))
	ek = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[132])))
	t = Fn11941(m, V+874824, cy, eh, c, ei, ej, ek)
	a = m.M
	if t == 0 {
		e = 1003
		f = d
		g = c
		h = cy
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cz == 0 {
		cA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cA + 58507
		el = m.G27
		em = *(*int32)(unsafe.Add(a, uint32(el)))
		en = m.Env.PyErr_Format(m, em, cA+11197, b)
		a = m.M
		e = 1010
		f = d
		g = c
		h = t
		goto a
	}
	eo = m.G5
	if cz == eo {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cB + 1
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	ak = m.Env.PyObject_VectorcallMethod(m, er, b+96, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if ak != 0 {
		goto a1
	}
	e = 1011
	f = d
	g = c
	h = t
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cG + 1
a2:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = es
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	al = m.Env.PyObject_VectorcallMethod(m, eu, b+96, int32(-2147483646), int32(0))
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	if al != 0 {
		goto a3
	}
	e = 1014
	f = d
	g = c
	h = t
	goto a
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	am = m.Env.PyObject_VectorcallMethod(m, ew, b+96, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto W
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if am == 0 {
		e = 1015
		f = d
		g = c
		h = t
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto X
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(cQ <= 1073741823) {
		F = aH
		G = d
		H = c
		I = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cQ + 1
	ex = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = ex
	G = d
	H = c
	I = t
	goto g
}
func Fn12582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, de, c, aZ, ao, ap, a0, aq, a1, ar, a2, df, dg, a3, dh, a4 int32
	var di, a5, as, a6, dj, a7, dk, a8, at, dl, S, dm, dn, do, T, a9 int32
	var ba, U, bb, bc, V, bd, au, av, aw, be, dp, bf, dq, bg, ax, dr int32
	var bh, ds, bi, e, o, t, bj, ay, bk, az, dt, du, dv, aA, bl, dw int32
	var dx, W, dy, bm, dz, bn, dA, u, dB, bo, bp, bq, dC, dD, dE, X int32
	var br, bs, Y, bt, bu, bv, bw, dF, dG, bx, aB, by, bz, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, B, dP, dQ, f, dR, dS, dT, bA, aC, bB, bC int32
	var bD, dU, dV, dW, dX, dY, dZ, bE, aD, bF, d0, C, d1, D, d2, bG int32
	var d3, bH, E, d4, bI, d5, bJ, bK, bL, d6, b, d, F, d7, bM, d8 int32
	var d9, ea, eb, bN, ec, G, aE, bO, aF, bP, bQ, bR, bS, H, bT, aG int32
	var aH, aI, ed, ee, aJ, bU, ef, aK, eg, bV, l, eh, ei, ej, ek, el int32
	var Z, bW, bX, em, en, eo, bY, ep, eq, bZ, er, aa, aL, ab, es, et int32
	var aM, b0, eu, ac, b1, ev, ew, ex, b2, ey, ez, eA, eB, n, eC, eD int32
	var eE, eF, eG, ad, b3, b4, p, eH, eI, I, b5, ae, v, eJ, r, eK int32
	var b6, eL, eM, eN, J, aN, b7, aO, b8, b9, ca, cb, K, cc, aP, aQ int32
	var aR, eO, eP, aS, cd, eQ, eR, aT, eS, eT, L, ce, af, cf, eU, cg int32
	var eV, ch, eW, eX, ci, eY, cj, eZ, ck, e0, e1, cl, cm, cn, co, e2 int32
	var cp, ag, e3, e4, e5, cq, k, e6, aU, ah, e7, e8, e9, cr, q, ai int32
	var fa, fb, fc, cs, fd, fe, ct, cu, cv, cw, cx, cy, cz, cA, aV, ff int32
	var j, aj, cB, cC, fg, cD, cE, cF, w, aW, N, O, aX, cG, fh, cH int32
	var cI, cJ, fi, cK, cL, cM, cN, cO, cP, fj, fk, P, cQ, cR, ak, cS int32
	var cT, g, h, i, cU, fl, fm, fn, cV, cW, x, cX, cY, cZ, c0, c1 int32
	var s, y, z, c2, c3, c4, c5, al, c6, c7, am, c8, c9, an, da, db int32
	var Q int32
	var fo, fp, fq, fr, dc, aY, dd int64
	var fs, ft, fu, A float64
	_, _, _ = do, dB, dE
	R = 0
	de = m.G0
	c = de - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aZ = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fp
	if l3 == R {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto s
	}
	if ao == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 22614
	dB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	bo = u + 6360
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	if l2 < 1 {
		goto ad
	}
	bp = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	if l2 < 1 {
		goto af
	}
	bq = u + 30796
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, u+124823, c)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if X == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Y == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	bv = m.G1
	Fn12493(m, bv+22523, 316, bv+874)
	a = m.M
	Q = 0
i:
	m.G0 = c + 112
	return Q
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto H
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c4 {
		goto I
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c5
	if c5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		Q = s
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		Q = s
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		Q = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = s
	goto i
x:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto J
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if x == 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	c1 = m.G1
	Fn12493(m, c1+22523, 327, c1+874)
	a = m.M
	s = 0
	y = b
	z = d
	goto j
k:
	x = q
	goto x
K:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
L:
	fl = m.G1
	fm = m.G44
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.Env.PyErr_SetString(m, fn, fl+63804)
	a = m.M
	goto K
a:
	cU = m.G1
	Fn12493(m, cU+22523, g, cU+874)
	a = m.M
	s = 0
	y = h
	z = i
	goto j
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = m.G35
	if F != d7 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = m.G35
	if bM != d8 {
		goto ai
	}
	ft = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(ft, fu) == 0 {
		goto c
	}
b:
	eJ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[136])))
	eK = m.G5
	if r == eK {
		goto M
	}
	if b == r {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = m.G35
	if b6 != eL {
		goto aj
	}
	eM = Fn12583(m, b, r)
	a = m.M
	aT = eM
ak:
	if 0 <= aT {
		cf = aT
		goto N
	}
	g = 325
	h = b
	i = d
	goto a
O:
	d6 = m.G5
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	b = bK
	d = bL
	goto e
z:
	d4 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bI {
		b = e
		d = E
		goto e
	}
	d5 = m.G5
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = bJ
	if bJ != 0 {
		b = e
		d = E
		goto e
	}
	bK = e
	bL = E
	goto O
m:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G36
	dT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[137])))
	if dR != dS {
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aC&1 == 0 {
		goto am
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		D = f
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
	D = f
P:
	d2 = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bG {
		b = D
		d = f
		goto e
	}
	d3 = m.G5
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	if bH == 0 {
		bK = D
		bL = f
		goto O
	}
	b = D
	d = f
	goto e
an:
	dQ = m.G5
	if e != dQ {
		b = e
		d = o
		goto e
	}
	f = o
	goto m
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = m.G36
	dG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[137])))
	if bw != dF {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto aq
	}
	if 1073741823 < az {
		E = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	E = e
	goto z
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bj + 1
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		az = ay
		goto as
	}
	bk = ay + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	az = bk
as:
	dt = m.G5
	if o != dt {
		goto an
	}
	du = m.G5
	if e != du {
		goto ao
	}
	dv = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[138])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bl {
		W = aA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bl + 1
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[138])))
	W = dx
at:
	dy = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bm {
		f = W
		goto m
	}
	dz = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = bn
	if bn != 0 {
		f = W
		goto m
	}
	dA = m.G5
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	f = W
	goto m
D:
	switch l2 + -1 {
	case 0:
		au = R
		av = 0
		goto Q
	case 1:
		bc = R
		goto R
	case 2:
		goto au
	default:
		goto aa
	}
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if T == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto h
E:
	df = m.G1
	dg = Fn12534(m, l3, l1+l2<<2, c+80, c+56, l2, ao, df+22614)
	a = m.M
	if dg < 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a3 != 0 {
		as = a3
		goto av
	}
	dh = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a4 {
		goto aw
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a4 + 1
aw:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a5
	as = a5
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a6 != 0 {
		at = a6
		goto ax
	}
	dj = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < a7 {
		goto ay
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = a7 + 1
ay:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a8
	at = a8
ax:
	if l2 != 0 {
		e = at
		o = as
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dl != 0 {
		e = at
		o = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S + 22614
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S + 7330
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S + 125401
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, S+124823, c+32)
	a = m.M
	goto s
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	goto E
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq
	goto F
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	goto G
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = be + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	if av != 0 {
		ax = av
		goto aD
	}
	dp = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bf {
		goto aE
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = bf + 1
aE:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bg
	ax = bg
aD:
	if au != 0 {
		e = au
		o = ax
		goto n
	}
	dr = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bh {
		goto aF
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = bh + 1
aF:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bi
	e = bi
	o = ax
	goto n
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	au = bc
	av = V
	goto Q
au:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	bc = U
	goto R
ab:
	bo = u + 7330
	goto ac
ad:
	bp = 1
	goto ae
af:
	bq = u + 125401
	goto ag
o:
	dP = m.G5
	if B != 0 {
		E = B
		goto z
	}
	g = 321
	h = e
	i = dP
	goto a
ap:
	dM = m.G35
	if bw != dM {
		goto aI
	}
	fs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dN = m.Env.PyFloat_FromDouble(m, base.F64_mul(fs, float64(4)))
	a = m.M
	B = dN
	goto o
aq:
	if aB&-8 != 8 {
		goto aJ
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 != 0 {
		goto aK
	}
	bz = by
aL:
	dH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bz)<<2)
	a = m.M
	B = dH
	goto o
aJ:
	dI = m.G36
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+48))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, bx, e)
	a = m.M
	B = dL
	goto o
aK:
	bz = 0 - by
	goto aL
aI:
	dO = m.Env.PyNumber_Multiply(m, bx, e)
	a = m.M
	B = dO
	goto o
p:
	d1 = m.G5
	if C != 0 {
		D = C
		goto P
	}
	g = 323
	h = d1
	i = f
	goto a
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bC != 0 {
		goto aN
	}
	aD = bE
aO:
	bF = base.I32_div_s(aD, int32(4))
	d0 = m.Env.PyLong_FromLong(m, bF-base.B2i32(aD < bF<<2))
	a = m.M
	C = d0
	goto p
al:
	dZ = m.Env.PyNumber_FloorDivide(m, f, bA)
	a = m.M
	C = dZ
	goto p
am:
	bC = aC & 2
	bD = int32(uint32(aC) >> 3)
	if bD == 1 {
		goto aM
	}
	if bD != 2 {
		goto aP
	}
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	dc = fq<<30 | fr
	if bC != 0 {
		goto aQ
	}
	aY = dc
aR:
	dd = base.I64_div_s(aY, int64(4))
	dU = m.Env.PyLong_FromLongLong(m, dd-base.I64_extend_i32_u(base.B2i32(aY < dd<<2)))
	a = m.M
	C = dU
	goto p
aP:
	dV = m.G36
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+116))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, f, bA)
	a = m.M
	C = dY
	goto p
aQ:
	aY = 0 - dc
	goto aR
aN:
	aD = 0 - bE
	goto aO
c:
	e2 = m.G1
	cp = 327
	ag = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ag == 0 {
		g = cp
		h = b
		i = d
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[139])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e5 = m.G17
	if e4 == e5 {
		k = ag
		goto aS
	}
	cq = Fn12587(m, ag, e3)
	a = m.M
	if cq == 0 {
		g = cp
		h = b
		i = d
		goto a
	}
	k = cq
aS:
	e6 = m.G1
	aU = 0
	ah = m.Env.PyObject_Repr(m, b)
	a = m.M
	if ah == aU {
		x = aU
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[139])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e9 = m.G17
	if e8 == e9 {
		q = ah
		goto aT
	}
	cr = Fn12587(m, ah, e7)
	a = m.M
	if cr == 0 {
		x = aU
		goto x
	}
	q = cr
aT:
	ai = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = k
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = q
	fd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ct = fd + fe + 38
	cu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cv = 25
	cw = 31
	cx = 2
	cy = 7
	cz = cu<<(uint(cv)%32)>>(uint(cw)%32) + int32(uint32(cu)>>(uint(cx)%32))&cy | (cs<<(uint(cv)%32)>>(uint(cw)%32) + int32(uint32(cs)>>(uint(cx)%32))&cy)
	cA = 4
	if cz < cA {
		goto aU
	}
	aV = cA
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(ai+577232+aV<<2)))
	j = m.Env.PyUnicode_New(m, ct, ff)
	a = m.M
	if j == 0 {
		goto k
	}
	aj = aV >> 1
	cB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cB&32 == 0 {
		goto aW
	}
	if cB&64 != 0 {
		goto aX
	}
	cC = 28
aY:
	cD = j + cC
aZ:
	cE = int32(base.Ui32(int32(2147483647)) >> (uint(aj) % 32))
	if cE < ct {
		goto L
	}
	cF = 0
	w = cF
	aW = cF
a0:
	N = *(*int32)(unsafe.Add(a, uint32(c+80+aW)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == 0 {
		cK = w
		goto a1
	}
	if cE-O < w {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if aX&32 == 0 {
		goto a2
	}
	if aX&64 != 0 {
		goto a3
	}
	cG = 28
a4:
	cH = N + cG
a5:
	if int32(uint32(aX)>>2)&7 != int32(1)<<(uint(aj)%32) {
		goto a6
	}
	cI = O << (uint(aj) % 32)
	if cI == 0 {
		goto A
	}
	base.MemoryCopy(m, int32(int64(cD)+int64(w<<(uint(aj)%32))), cH, cI)
A:
	cK = O + w
a1:
	cL = aW + 4
	if cL != 20 {
		w = cK
		aW = cL
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	P = Fn12500(m, fk, c+76, -2147483647)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	ak = 326
	if P == 0 {
		g = ak
		h = b
		i = d
		goto a
	}
	Fn12541(m, P)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		g = ak
		h = b
		i = d
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		g = ak
		h = b
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = ak
	h = b
	i = d
	goto a
f:
	if v == 0 {
		goto c
	}
	goto b
q:
	v = int32(uint32(ae^-1) >> 31)
	goto f
B:
	if I == 0 {
		goto b
	}
	if G&2 != 0 {
		goto a7
	}
	b5 = I
a8:
	ae = b5
	goto q
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = eH - eI
	goto B
V:
	v = int32(uint32(bY^-1) >> 31)
	goto f
d:
	if 0 <= p {
		v = p
		goto f
	}
	g = 325
	h = b
	i = d
	goto a
g:
	n = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if n != 0 {
		goto ba
	}
	g = 325
	h = b
	i = d
	goto a
ah:
	eb = m.G36
	if F != eb {
		goto bb
	}
	if d == b {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ec = m.G36
	if bN != ec {
		goto bc
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != aE {
		goto bd
	}
	H = int32(uint32(G) >> 3)
be:
	if H == 0 {
		goto b
	}
	if H == 1 {
		goto a9
	}
	bT = H<<2 + 8
	aG = b + bT
	aH = H
	aI = d + bT
bf:
	ed = *(*int32)(unsafe.Add(a, uint32(aI)))
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = ed - ee
	if uint32(aH) < 2 {
		I = aJ
		goto B
	}
	bU = -4
	if aJ == 0 {
		aG = aG + bU
		aH = aH + -1
		aI = aI + bU
		goto bf
	}
	I = aJ
	goto B
ai:
	d9 = m.G36
	if bM != d9 {
		goto g
	}
	ea = Fn12583(m, d, b)
	a = m.M
	p = ea
	goto d
bb:
	em = m.G17
	if F != em {
		goto bg
	}
	if d == b {
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = m.G17
	if en != eo {
		goto g
	}
	bY = m.Env.PyUnicode_Compare(m, d, b)
	a = m.M
	if bY != -1 {
		goto V
	}
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto V
	}
	g = 325
	h = b
	i = d
	goto a
bc:
	ef = m.G35
	if bN != ef {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aK) {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(A, base.F64_convert_i32_s(eg*(1-aK&3))) == 0 {
		goto c
	}
	goto b
bd:
	bO = 3
	aF = G & bO
	bP = aE & bO
	if !(uint32(aF) <= uint32(bP)) {
		ae = -1
		goto q
	}
	if !(uint32(bP) <= uint32(aF)) {
		ae = 1
		goto q
	}
	bQ = 3
	bR = int32(uint32(G) >> (uint(bQ) % 32))
	bS = (bR - int32(uint32(aE)>>(uint(bQ)%32))) * (1 - aF)
	if bS != 0 {
		ae = bS
		goto q
	}
	H = bR
	goto be
bh:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto bi
	}
	if base.F64_le(A, float64(0)) == 0 {
		goto c
	}
	goto b
bi:
	bV = aK & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(bV) {
		goto c
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		goto b
	}
bk:
	l = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if l != 0 {
		goto bl
	}
	g = 325
	h = b
	i = d
	goto a
bj:
	if bV == 0 {
		goto b
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bk
bl:
	eh = m.G31
	if l == eh {
		goto W
	}
	ei = m.G30
	if l == ei {
		goto W
	}
	ej = m.G5
	if l != ej {
		goto bm
	}
W:
	ek = m.G31
	Z = base.B2i32(l == ek)
bn:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		p = Z
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		p = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = Z
	goto d
bm:
	el = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Z = el
	goto bn
bg:
	eq = m.G37
	if F != eq {
		goto bo
	}
	if d == b {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	er = m.G37
	if bZ != er {
		goto bp
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa < aL {
		goto bq
	}
	ab = aL
br:
	if ab != 0 {
		goto bs
	}
	if aa == 0 {
		goto c
	}
	goto b
bo:
	ex = m.G38
	if F != ex {
		goto g
	}
	if d == b {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = m.G38
	if b2 != ey {
		goto bt
	}
	ez = Fn12585(m, d, b)
	a = m.M
	v = ez
	goto f
bp:
	ev = m.G38
	if bZ != ev {
		goto g
	}
	ew = Fn12584(m, d, b)
	a = m.M
	v = ew
	goto f
bs:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aM = es - et
	if ab < 2 {
		ac = aM
		goto X
	}
	if aM != 0 {
		ac = aM
		goto X
	}
	b0 = 16
	eu = m.Env.Memcmp(m, d+b0, b+b0, ab)
	a = m.M
	ac = eu
X:
	if ac != 0 {
		goto bu
	}
	b1 = aa - aL
bv:
	if -1 < b1 {
		goto b
	}
	goto c
bq:
	ab = aa
	goto br
bu:
	b1 = ac
	goto bv
bt:
	eA = m.G37
	if b2 != eA {
		goto g
	}
	eB = Fn12586(m, d, b)
	a = m.M
	v = eB
	goto f
ba:
	eC = m.G31
	if n == eC {
		goto Y
	}
	eD = m.G30
	if n == eD {
		goto Y
	}
	eE = m.G5
	if n != eE {
		goto bw
	}
Y:
	eF = m.G31
	ad = base.B2i32(n == eF)
bx:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		p = ad
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		p = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = ad
	goto d
bw:
	eG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ad = eG
	goto bx
a7:
	b5 = 0 - I
	goto a8
l:
	eU = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[143])))
	eV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eV)+76))
	if ch == 0 {
		goto by
	}
	eW = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, t, cg, d)
	a = m.M
	ci = eW
bz:
	if 0 <= ci {
		goto bA
	}
	g = 329
	h = b
	i = d
	goto a
N:
	if cf == 0 {
		goto c
	}
	goto l
r:
	cf = int32(uint32(af^-1) >> 31)
	goto N
C:
	if L == 0 {
		goto l
	}
	if J&2 != 0 {
		goto bB
	}
	ce = L
bC:
	af = ce
	goto r
bD:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = eS - eT
	goto C
M:
	eQ = m.Env.PyObject_RichCompare(m, b, r, int32(5))
	a = m.M
	eR = Fn12578(m, eQ)
	a = m.M
	aT = eR
	goto ak
aj:
	eN = m.G36
	if b6 != eN {
		goto M
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if J != aN {
		goto bE
	}
	K = int32(uint32(J) >> 3)
bF:
	if K == 0 {
		goto l
	}
	if K == 1 {
		goto bD
	}
	cc = K<<2 + 8
	aP = r + cc
	aQ = K
	aR = b + cc
bG:
	eO = *(*int32)(unsafe.Add(a, uint32(aR)))
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = eO - eP
	if uint32(aQ) < 2 {
		L = aS
		goto C
	}
	cd = -4
	if aS == 0 {
		aP = aP + cd
		aQ = aQ + -1
		aR = aR + cd
		goto bG
	}
	L = aS
	goto C
bE:
	b7 = 3
	aO = J & b7
	b8 = aN & b7
	if !(uint32(aO) <= uint32(b8)) {
		af = -1
		goto r
	}
	if !(uint32(b8) <= uint32(aO)) {
		af = 1
		goto r
	}
	b9 = 3
	ca = int32(uint32(J) >> (uint(b9) % 32))
	cb = (ca - int32(uint32(aN)>>(uint(b9)%32))) * (1 - aO)
	if cb != 0 {
		af = cb
		goto r
	}
	K = ca
	goto bF
bB:
	ce = 0 - L
	goto bC
by:
	eX = m.Env.PyObject_SetAttr(m, t, cg, d)
	a = m.M
	ci = eX
	goto bz
bA:
	eY = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[144])))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if ck == 0 {
		goto bH
	}
	e0 = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, t, cj, b)
	a = m.M
	cl = e0
bI:
	if 0 <= cl {
		goto bJ
	}
	g = 330
	h = b
	i = d
	goto a
bH:
	e1 = m.Env.PyObject_SetAttr(m, t, cj, b)
	a = m.M
	cl = e1
	goto bI
bJ:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		s = cm
		y = b
		z = d
		goto j
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	s = co
	y = b
	z = d
	goto j
aU:
	aV = cz
	goto aV
aW:
	fg = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cD = fg
	goto aZ
aX:
	cC = 20
	goto aY
a2:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+28))
	cH = fh
	goto a5
a3:
	cG = 20
	goto a4
a6:
	cJ = 0
	fi = m.Env.PyUnicode_CopyCharacters(m, j, w, N, cJ, O)
	a = m.M
	if fi < cJ {
		goto K
	}
	goto A
	goto A
}
func Fn12903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, di, c, dj, aM, aN, a0, aO, dk, dl, v, aq, dm, dn, do, ar int32
	var a1, d, dp, a2, dq, a3, dr, as, ds, dt, du, a4, a5, dv, n, a6 int32
	var dw, a7, dx, a8, dy, dz, at, a9, ba, b, bb, dA, dB, bc, dC, bd int32
	var dD, dE, H, be, bf, dF, bg, au, dG, av, bh, dH, dI, dJ, bi, dK int32
	var bj, dL, dM, l, dN, dO, dP, dQ, bk, bl, bm, bn, bo, aw, dR, ax int32
	var bp, dS, dT, dU, bq, dV, br, dW, dX, j, aP, dY, bs, bt, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ay, ea, az, aQ, bu, s, eb int32
	var ec, o, bv, bw, bx, by, aA, bz, ed, ee, bA, bB, ef, bC, eg, bD int32
	var eh, ei, w, U, ej, ek, el, em, bE, en, eo, bF, e, bG, bH, ep int32
	var bI, eq, bJ, er, es, I, bK, bL, et, eu, bM, ev, aR, ew, V, bN int32
	var bO, ex, ey, ez, bP, eA, bQ, eB, bR, eC, eD, J, bS, bT, bU, K int32
	var bV, eE, eF, aB, bW, bX, bY, eG, eH, aC, bZ, b0, b1, eI, p, eJ int32
	var b2, eK, b3, eL, eM, k, b4, b5, eN, b6, eO, b7, eP, eQ, t, b8 int32
	var b9, eR, aS, eS, W, ca, cb, eT, eU, eV, cc, q, eW, cd, eX, ce int32
	var eY, eZ, L, cf, cg, e0, e1, aT, aU, ch, ci, cj, ck, N, X, cl int32
	var cm, cn, i, co, cp, cq, cr, cs, ct, cu, cv, e2, e3, e4, e5, cw int32
	var cx, cy, O, cz, e6, aD, cA, e7, e8, aE, cB, e9, Y, aF, aG, aH int32
	var Z, P, aa, fa, r, fb, x, cC, fc, fd, ab, fe, ff, ac, cD, cE int32
	var cF, cG, cH, fg, cI, cJ, fh, fi, fj, fk, ad, ae, af, ag, cK, cL int32
	var cM, cN, aV, aI, aW, cO, cP, aX, ah, ai, aj, ak, cQ, cR, y, z int32
	var A, cS, cT, al, cU, f, g, h, cV, B, C, D, cW, cX, cY, aJ int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, aK, am, an, ao, c8, aY, Q int32
	var R, S, T, c9, da, E, F, G, db, dc, dd, de, u, aL, df, dg int32
	var dh, ap int32
	var fl int64
	_, _, _ = do, du, fk
	aZ = 0
	di = m.G0
	c = di - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aZ
	dj = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fl
	if l3 == aZ {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as + 125401
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, as+124823, c+16)
	a = m.M
b:
	dh = m.G1
	Fn12702(m, dh+106785, 527, dh+903)
	a = m.M
	ap = 0
f:
	m.G0 = c + 96
	return ap
v:
	if n != 0 {
		goto ag
	}
	a6 = m.G1
	Fn12702(m, a6+106785, 528, a6+903)
	a = m.M
	u = 0
g:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aL == 0 {
		ap = u
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < df {
		ap = u
		goto f
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dg
	if dg != 0 {
		ap = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ap = u
	goto f
ah:
	dv = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	n = dv
	goto v
ai:
	if v == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
l:
	dp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[146])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a3 == 0 {
		goto ah
	}
	dr = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	n = dr
	goto v
t:
	if l2 != 1 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	d = ar
	goto l
u:
	aO = 0
	dk = m.G1
	dl = Fn12822(m, l3, l1+l2<<2, c+80, aO, c+76, l2, aM, dk+108023, aO)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if dl < aO {
		goto ai
	}
	if l2 != 0 {
		d = v
		goto l
	}
	if v != 0 {
		d = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq + 125401
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aq+124823, c+48)
	a = m.M
	goto b
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	goto u
ag:
	dw = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[147])))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a8 == 0 {
		goto al
	}
	dy = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, a7)
	a = m.M
	at = dy
am:
	if at != 0 {
		goto an
	}
	B = 528
	C = 0
	D = n
h:
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if cW <= 1073741823 {
		goto ao
	}
	cX = 0
	aK = B
	am = C
	an = cX
	ao = cX
m:
	c8 = m.G1
	Fn12702(m, c8+106785, aK, c8+903)
	a = m.M
	aY = 0
	if am == aY {
		E = an
		F = ao
		G = aY
		goto n
	}
	Q = am
	R = an
	S = ao
	T = aY
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		E = R
		F = S
		G = T
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		E = R
		F = S
		G = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = R
	F = S
	G = T
n:
	if F == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if E == 0 {
		u = G
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		u = G
		goto g
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		u = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = G
	goto g
al:
	dz = m.Env.PyObject_GetAttr(m, n, a7)
	a = m.M
	at = dz
	goto am
w:
	aK = c4
	am = c5
	an = c7
	ao = c6
	goto m
x:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	c4 = cZ
	c5 = c0
	c6 = c2
	c7 = c3
	goto w
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b != 0 {
		goto ap
	}
	bb = 0
	ad = 528
	ae = at
	af = bb
	ag = bb
z:
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		c4 = ad
		c5 = b
		c6 = af
		c7 = ag
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL == 0 {
		cZ = ad
		c0 = b
		c1 = ae
		c2 = af
		c3 = ag
		goto x
	}
	aK = ad
	am = b
	an = ag
	ao = af
	goto m
a:
	cV = m.G1
	Fn12702(m, cV+106785, h, cV+903)
	a = m.M
	Q = b
	R = f
	S = g
	T = 0
	goto o
c:
	cU = 0
	f = cU
	g = cU
	h = al
	goto a
i:
	if y == 0 {
		f = z
		g = e
		h = A
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		f = z
		g = e
		h = A
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		f = z
		g = e
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = z
	g = e
	h = A
	goto a
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		y = ah
		z = aj
		A = ak
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		y = ah
		z = aj
		A = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = ah
	z = aj
	A = ak
	goto i
A:
	cO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	aX = 0
	if k == aX {
		y = aV
		z = aX
		A = aW
		goto i
	}
	ah = aV
	ai = k
	aj = aX
	ak = aW
	goto q
C:
	aV = 0
	aI = cM
	aW = cN
	goto A
D:
	cM = t
	cN = 537
	goto C
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = at
	dB = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[148])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bd == 0 {
		goto aq
	}
	dD = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	H = dD
ar:
	if H != 0 {
		goto as
	}
	al = 529
	goto c
aq:
	dE = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	H = dE
	goto ar
as:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	dF = m.G5
	if H != dF {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[155])))
	if bg <= au {
		goto F
	}
	if au <= bg>>1 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au + 1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dH+au<<2))) = av
j:
	dU = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[150])))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if br == 0 {
		goto av
	}
	dW = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	j = dW
aw:
	if j != 0 {
		goto ax
	}
	al = 533
	goto c
at:
	dJ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[149])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bj == 0 {
		goto ay
	}
	dL = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	l = dL
az:
	if l != 0 {
		goto aA
	}
	al = 531
	goto c
F:
	dI = m.Env.PyList_Append(m, b, av)
	a = m.M
	if dI != -1 {
		goto j
	}
	al = 530
	goto c
ay:
	dM = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	l = dM
	goto az
aA:
	dN = m.G31
	if l == dN {
		goto G
	}
	dO = m.G30
	if l == dO {
		goto G
	}
	dP = m.G5
	if l != dP {
		goto aB
	}
G:
	dQ = m.G31
	bl = base.B2i32(l == dQ)
aC:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bl == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[159])))
	if bo <= aw {
		goto I
	}
	if aw <= bo>>1 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dS+aw<<2))) = ax
	goto j
aB:
	bk = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aC
	}
	B = 531
	C = b
	D = l
	goto h
I:
	dT = m.Env.PyList_Append(m, b, ax)
	a = m.M
	if dT != -1 {
		goto j
	}
	al = 532
	goto c
av:
	dX = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	j = dX
	goto aw
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = m.G17
	if aP != dY {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= 1073741823 {
		goto aF
	}
	s = j
r:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[152])))
	o = m.Env.PyUnicode_Concat(m, ec, s)
	a = m.M
	if o != 0 {
		goto aG
	}
	bv = 0
	ad = 533
	ae = s
	af = bv
	ag = bv
	goto z
J:
	if 1073741823 < aQ {
		s = az
		goto r
	}
	bu = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		s = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = az
	goto r
aE:
	dZ = m.G36
	if aP != dZ {
		goto aH
	}
	d0 = m.G36
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ay = d2
K:
	if ay != 0 {
		goto aI
	}
	B = 533
	C = b
	D = j
	goto h
aF:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	az = j
	aQ = bt
	goto J
aH:
	d3 = m.G35
	if aP == d3 {
		d4 = m.G35
		d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
		d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ay = d6
		goto K
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[151])))
	d9 = m.Env.PyObject_Format(m, j, d8)
	a = m.M
	ay = d9
	goto K
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	az = ay
	aQ = ea
	goto J
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if by <= aA {
		goto M
	}
	if aA <= by>>1 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bz + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+aA<<2))) = o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[153])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto aL
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	w = eh
aM:
	U = 0
	if w != 0 {
		goto aN
	}
	f = U
	g = 0
	h = 534
	goto a
M:
	ee = m.Env.PyList_Append(m, b, o)
	a = m.M
	if ee != -1 {
		goto aK
	}
	B = 533
	C = b
	D = o
	goto h
aL:
	ei = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	w = ei
	goto aM
aN:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[154])))
	el = m.Env.PyObject_GetOptionalAttr(m, w, ek, c+80)
	a = m.M
	if el != 0 {
		goto aO
	}
	em = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bE {
		goto aP
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bE + 1
aP:
	eo = m.G5
	e = eo
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ep = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[148])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bJ == 0 {
		goto aR
	}
	er = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	I = er
aS:
	if I != 0 {
		goto aT
	}
	f = U
	g = e
	h = 535
	goto a
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bF != 0 {
		e = bF
		goto aQ
	}
	B = 534
	C = b
	D = w
	goto h
aR:
	es = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	I = es
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	et = m.G5
	if e == et {
		goto Q
	}
	eu = m.G5
	if I == eu {
		goto Q
	}
	bM = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[160])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[161])))
	ew = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ev, aR, ew)
	a = m.M
	if V == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		p = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	p = V
R:
	eJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[162])))
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b3 == 0 {
		goto aV
	}
	eL = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	k = eL
aW:
	if k != 0 {
		goto aX
	}
	cM = p
	cN = 536
	goto C
d:
	fb = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[156])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cC + 1
aY:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[157])))
	ab = m.Env.PyUnicode_Join(m, fd, b)
	a = m.M
	if ab != 0 {
		goto aZ
	}
	ah = 0
	ai = x
	aj = r
	ak = 546
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+P<<2))) = Z
	r = aa
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
	Z = Y
	P = aF
	aa = aH
	goto e
Q:
	eA = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[148])))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if bR == 0 {
		goto a0
	}
	eC = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	J = eC
a1:
	if J != 0 {
		goto a2
	}
	f = U
	g = e
	h = 542
	goto a
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto S
	}
	ex = m.G11
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, bO, ey)
	a = m.M
	if ez != 0 {
		goto a3
	}
	f = U
	g = e
	h = 536
	goto a
S:
	bP = Fn12705(m, aR)
	a = m.M
	if bP != 0 {
		p = bP
		goto R
	}
	f = U
	g = e
	h = 536
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a0:
	eD = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	J = eD
	goto a1
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = base.B2i32(K < bU) & base.B2i32(bU>>1 < K)
	eE = m.G5
	if J == eE {
		goto a4
	}
	eF = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[163])))
	if bV == 0 {
		goto a5
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bX < 1073741824 {
		Y = aB
		aF = K
		aG = bX
		aH = bW
		goto k
	}
	Z = aB
	P = K
	aa = bW
	goto e
a4:
	eH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[155])))
	if bV == 0 {
		goto a6
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b0 < 1073741824 {
		Y = aC
		aF = K
		aG = b0
		aH = bZ
		goto k
	}
	Z = aC
	P = K
	aa = bZ
	goto e
a5:
	bY = 0
	eG = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if eG != -1 {
		r = bY
		goto d
	}
	f = bY
	g = e
	h = 543
	goto a
a6:
	b1 = 0
	eI = m.Env.PyList_Append(m, b, aC)
	a = m.M
	if eI != -1 {
		r = b1
		goto d
	}
	f = b1
	g = e
	h = 545
	goto a
aV:
	eM = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	k = eM
	goto aW
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	eN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[150])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b7 == 0 {
		goto a7
	}
	eP = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, d, b6)
	a = m.M
	t = eP
a8:
	if t != 0 {
		goto a9
	}
	b8 = 0
	ah = b8
	ai = k
	aj = b8
	ak = 537
	goto q
a7:
	eQ = m.Env.PyObject_GetAttr(m, d, b6)
	a = m.M
	t = eQ
	goto a8
a9:
	b9 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[160])))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[164])))
	eS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aS, eS)
	a = m.M
	if W == 0 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ca + 1
	q = W
V:
	eW = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[165])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if ce == 0 {
		goto bb
	}
	eY = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, q, cd)
	a = m.M
	L = eY
bc:
	if L != 0 {
		goto bd
	}
	aV = q
	aI = t
	aW = 537
	goto A
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto be
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cb, eU)
	a = m.M
	if eV == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cc = Fn12705(m, aS)
	a = m.M
	if cc == 0 {
		goto D
	}
	q = cc
	goto V
bb:
	eZ = m.Env.PyObject_GetAttr(m, q, cd)
	a = m.M
	L = eZ
	goto bc
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G43
	if e0 == e1 {
		goto bf
	}
	N = 0
	X = k
	cl = c + 80 | 4
	cm = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	cn = 0
	i = Fn12691(m, X, cl, cm, cn)
	a = m.M
	if N == cn {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	if i != 0 {
		goto bh
	}
	f = 0
	g = e
	h = 536
	goto a
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ch {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ch + 1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ci + 1
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	N = aU
	X = aT
	cl = c + 80
	cm = 4
	goto bg
bh:
	e2 = m.G31
	if i == e2 {
		goto ab
	}
	e3 = m.G30
	if i == e3 {
		goto ab
	}
	e4 = m.G5
	if i != e4 {
		goto bk
	}
ab:
	e5 = m.G31
	cx = base.B2i32(i == e5)
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cz = base.B2i32(O < cy) & base.B2i32(cy>>1 < O)
	if cx == 0 {
		goto bm
	}
	e6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[166])))
	if cz == 0 {
		goto bn
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= cA {
		Z = aD
		P = O
		aa = i
		goto e
	}
	Y = aD
	aF = O
	aG = cA
	aH = i
	goto k
bk:
	cw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bl
	}
	f = i
	g = e
	h = 538
	goto a
bm:
	e8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[167])))
	if cz == 0 {
		goto bo
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cB < 1073741824 {
		Y = aE
		aF = O
		aG = cB
		aH = i
		goto k
	}
	Z = aE
	P = O
	aa = i
	goto e
bn:
	e7 = m.Env.PyList_Append(m, b, aD)
	a = m.M
	if e7 != -1 {
		r = i
		goto d
	}
	f = i
	g = e
	h = 539
	goto a
bo:
	e9 = m.Env.PyList_Append(m, b, aE)
	a = m.M
	if e9 != -1 {
		r = i
		goto d
	}
	f = i
	g = e
	h = 541
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	ac = m.Env.PyObject_VectorcallMethod(m, ff, c+80, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	if ac == 0 {
		f = r
		g = e
		h = 546
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fg = m.G17
	if cH == fg {
		Q = b
		R = r
		S = e
		T = ac
		goto o
	}
	cI = m.G5
	if ac == cI {
		Q = b
		R = r
		S = e
		T = cI
		goto o
	}
	cJ = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 30862
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fh
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, cJ+30561, c)
	a = m.M
	ad = 546
	ae = ac
	af = e
	ag = r
	goto z
ao:
	cY = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cY
	aJ = 0
	if cY != 0 {
		aK = B
		am = C
		an = aJ
		ao = aJ
		goto m
	}
	cZ = B
	c0 = C
	c1 = D
	c2 = aJ
	c3 = aJ
	goto x
}
func Fn13671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cT, b, cU, am, an, aP, cV, aQ, cW, o, V, cX, cY, cZ, W int32
	var aR, c, ao, c0, aS, c1, aT, c2, X, c3, c4, c5, aU, aV, c6, p int32
	var aW, c7, ap, c8, G, aX, aY, c9, da, db, aZ, q, a0, a1, a2, a3 int32
	var a4, dc, Y, dd, a5, de, df, H, dg, a6, dh, a7, di, dj, Z, r int32
	var dk, a8, dl, dm, dn, a9, do, dp, dq, ba, dr, ds, j, s, n, dt int32
	var bb, bc, t, du, bd, be, bf, d, dv, bg, bh, u, bi, bj, bk, aa int32
	var dw, v, bl, dx, ab, aq, bm, bn, bo, bp, I, C, bq, br, bs, J int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, K, dy, ar, w, dz, bC, as int32
	var bD, at, bE, dA, ac, x, y, dB, bF, dC, bG, dD, dE, z, au, av int32
	var bH, dF, aw, dG, L, bI, bJ, dH, dI, dJ, ax, D, bK, bL, bM, bN int32
	var bO, bP, dK, ad, dL, bQ, dM, dN, E, ay, dO, bR, dP, bS, dQ, dR int32
	var ae, A, dS, bT, dT, dU, dV, bU, dW, dX, az, dY, bV, dZ, d0, i int32
	var N, aA, bW, d1, aB, d2, O, bX, bY, d3, d4, d5, aC, P, bZ, b0 int32
	var b1, b2, b3, d6, aD, d7, Q, b4, b5, d8, d9, ea, aE, b6, b7, eb int32
	var ec, b8, b9, ed, ee, R, ca, cb, cc, cd, ce, cf, ef, aF, cg, eg int32
	var eh, ei, aG, ch, ej, ek, B, ci, af, cj, ck, cl, cm, cn, co, el int32
	var cp, em, cq, en, eo, ep, cr, eq, er, es, et, F, cs, ct, cu, cv int32
	var aH, aI, cw, g, h, eu, ev, cx, aJ, aK, aL, S, l, cy, cz, cA int32
	var cB, ew, ex, ey, ez, eA, aM, cC, cD, eB, aN, cE, cF, cG, e, f int32
	var ag, cH, cI, ah, ai, cJ, cK, T, aj, cL, cM, ak, cN, cO, cP, k int32
	var al, cQ, cR, cS, U int32
	var eC int64
	_, _ = cZ, c5
	aO = 0
	cT = m.G0
	b = cT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	cU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	if l3 == aO {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 10078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 125401
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, X+124823, b)
	a = m.M
c:
	cS = m.G1
	Fn13461(m, cS+10046, 566, cS+2597)
	a = m.M
	U = 0
f:
	m.G0 = b + 80
	return U
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if p != 0 {
		goto Y
	}
	T = 580
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	cP = m.G1
	Fn13461(m, cP+10046, T, cP+2597)
	a = m.M
	k = 0
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		U = k
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cQ {
		U = k
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	if cR != 0 {
		U = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = k
	goto f
Z:
	c6 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	p = c6
	goto u
aa:
	if o == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	c0 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[169])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aT == ao {
		goto Z
	}
	c2 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	p = c2
	goto u
s:
	if l2 != 1 {
		goto X
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	c = W
	goto j
t:
	cV = m.G1
	aQ = 0
	cW = Fn13583(m, l3, l1+l2<<2, b+56, b+52, l2, am, cV+10078, aQ)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cW < aQ {
		goto aa
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 10078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 125401
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, V+124823, b+32)
	a = m.M
	goto c
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto t
Y:
	aW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[170])))
	ap = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[171])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ap, c8)
	a = m.M
	if G == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		q = G
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
	q = G
v:
	a0 = Fn13609(m, p, q)
	a = m.M
	if 0 <= a0 {
		goto ae
	}
	e = q
	f = 580
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if e == 0 {
		T = f
		goto g
	}
	ah = e
	ai = f
af:
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		T = ai
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		T = ai
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	T = ai
	goto g
w:
	e = 0
	f = 580
	goto a
ad:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ag
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, aY, da)
	a = m.M
	if db == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aZ = Fn13464(m, ap)
	a = m.M
	if aZ == 0 {
		goto w
	}
	q = aZ
	goto v
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a0 == 0 {
		goto ah
	}
	dd = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[172])))
	if Y == 0 {
		goto ai
	}
	de = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	H = de
aj:
	if H != 0 {
		goto ak
	}
	e = 0
	f = 581
	goto a
ah:
	dq = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[173])))
	if Y == 0 {
		goto al
	}
	dr = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	j = dr
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	s = 0
	n = 584
	if j == s {
		e = s
		f = n
		goto a
	}
	dt = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[174])))
	t = m.Env.X_PyType_Lookup(m, bb, bc)
	a = m.M
	if t == 0 {
		goto an
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(du)+136))
	if bd != 0 {
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		d = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
	d = t
z:
	dv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[175])))
	u = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if u == 0 {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+136))
	if bj != 0 {
		goto aq
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = u
	bl = bi
as:
	dx = m.G43
	if bl == dx {
		goto at
	}
	I = v
	C = 0
	bq = b + 60
	br = -2147483648
au:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	J = Fn13451(m, I, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if C == bs {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	if J == bx {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ar = dy
av:
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	if w == 0 {
		goto aw
	}
	dz = m.G5
	if w != dz {
		goto ax
	}
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bC != 0 {
		ar = bC
		goto av
	}
	as = 0
	ac = as
	x = as
	y = as
ay:
	dB = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[169])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bG == 0 {
		goto az
	}
	dD = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	z = dD
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	au = 587
	av = 0
	if z == av {
		g = av
		h = au
		goto b
	}
	bH = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[170])))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[171])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aw, dG)
	a = m.M
	if L == 0 {
		goto aB
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	D = L
aD:
	bK = Fn13609(m, z, D)
	a = m.M
	if 0 <= bK {
		goto aE
	}
	g = D
	h = au
b:
	Fn13432(m, g)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13432(m, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13432(m, ev)
	a = m.M
	cx = m.G1
	Fn13461(m, cx+10046, h, cx+2597)
	a = m.M
	Fn13593(m, K, b+68, b+72, b+76)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	S = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if S == 0 {
		goto n
	}
	l = Fn13458(m, d, S)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if l == 0 {
		goto n
	}
	ew = m.G31
	if l == ew {
		goto F
	}
	ex = m.G30
	if l == ex {
		goto F
	}
	ey = m.G5
	if l != ey {
		goto aF
	}
F:
	ez = m.G31
	aM = base.B2i32(l == ez)
aG:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if aM < 0 {
		goto n
	}
	if aM != 0 {
		goto aH
	}
	eB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, eB, aJ, aK, aL)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
n:
	Fn13594(m, K, x, ac, y)
	a = m.M
	e = 0
	f = n
	goto a
ai:
	df = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	H = df
	goto aj
ak:
	dg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[176])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a7 == 0 {
		goto aI
	}
	di = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	Z = di
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if Z != 0 {
		goto aK
	}
	ah = H
	ai = 581
	goto af
aI:
	dj = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	Z = dj
	goto aJ
aK:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		e = H
		f = 581
		goto a
	}
	dk = m.G31
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto aL
	}
	dl = m.G31
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
aL:
	dm = m.G31
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = dm
	dn = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a9 {
		goto aM
	}
	do = m.G30
	*(*int32)(unsafe.Add(a, uint32(do))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = H
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dp
	k = r
	goto d
al:
	ds = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	j = ds
	goto am
o:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	g = cw
	h = aI
	goto b
e:
	ci = *(*int32)(unsafe.Add(a, uint32(K)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ac
	if af == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if x == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	el = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[177])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(em)+64))
	if cq != 0 {
		goto aN
	}
	en = m.Env.PyObject_Call(m, d, cp, int32(0))
	a = m.M
	F = en
H:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if F != 0 {
		goto aO
	}
	e = 0
	f = n
	goto a
J:
	ei = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[178])))
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ch {
		B = aG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch + 1
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[178])))
	B = ek
	goto e
K:
	ca = 0
	cb = Fn13609(m, i, R)
	a = m.M
	if cb < ca {
		g = ca
		h = N
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if cb != 0 {
		goto J
	}
	ef = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[179])))
	cg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cg {
		B = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cg + 1
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[179])))
	B = eh
	goto e
an:
	ed = m.G4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetObject(m, ee, bc)
	a = m.M
	e = s
	f = n
	goto a
ao:
	bf = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, t, j, bb)
	a = m.M
	if bf == 0 {
		e = s
		f = n
		goto a
	}
	d = bf
	goto z
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		e = s
		f = n
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		e = s
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
	f = n
	goto a
ap:
	eb = m.G4
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetObject(m, ec, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
aq:
	aa = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, u, j, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = aa
	bl = dw
	goto as
at:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	I = ab
	C = aq
	bq = b + 56
	br = 1
	goto au
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bD + 1
aR:
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bE + 1
aS:
	dA = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ac = w
	x = at
	y = dA
	goto ay
az:
	dE = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	z = dE
	goto aA
aB:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto O
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bJ, dI)
	a = m.M
	if dJ != 0 {
		goto aT
	}
	aH = b + 76
	aI = 587
	goto o
O:
	ax = Fn13464(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if ax == 0 {
		g = av
		h = au
		goto b
	}
	D = ax
	goto aD
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == bP {
		goto aU
	}
	dL = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[172])))
	if ad == 0 {
		goto aV
	}
	dM = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	E = dM
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ay = 588
	if E != 0 {
		goto aX
	}
	g = 0
	h = ay
	goto b
aU:
	dY = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[169])))
	if ad == 0 {
		goto aY
	}
	dZ = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	i = dZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	N = 589
	aA = 0
	if i == aA {
		g = aA
		h = N
		goto b
	}
	bW = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[170])))
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[180])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aB, d2)
	a = m.M
	if O == 0 {
		goto a0
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = O
a2:
	bZ = 0
	b0 = Fn13609(m, i, P)
	a = m.M
	if b0 < bZ {
		g = bZ
		h = N
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if b0 != 0 {
		goto a3
	}
	b3 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[170])))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[181])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aD, d7)
	a = m.M
	if Q == 0 {
		goto a4
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
	goto K
aV:
	dN = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	E = dN
	goto aW
aX:
	dO = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[176])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bS == 0 {
		goto a6
	}
	dQ = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	ae = dQ
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		g = E
		h = ay
		goto b
	}
	A = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	if A == 0 {
		g = E
		h = ay
		goto b
	}
	dS = m.G31
	bT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bT {
		goto a8
	}
	dT = m.G31
	*(*int32)(unsafe.Add(a, uint32(dT))) = bT + 1
a8:
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dU
	dV = m.G30
	bU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bU {
		goto a9
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = E
	dX = m.G30
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dX
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	B = A
	goto e
a6:
	dR = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	ae = dR
	goto a7
aY:
	d0 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	i = d0
	goto aZ
a0:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto S
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bY, d4)
	a = m.M
	if d5 != 0 {
		goto ba
	}
	aH = b + 72
	aI = 589
	goto o
S:
	aC = Fn13464(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		g = aA
		h = N
		goto b
	}
	P = aC
	goto a2
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto J
a4:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto U
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea != 0 {
		goto bb
	}
	aH = b + 72
	aI = 589
	goto o
U:
	aE = Fn13464(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE != 0 {
		R = aE
		goto K
	}
	g = 0
	h = N
	goto b
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aN:
	eo = m.G1
	ep = m.Env.Py_EnterRecursiveCall(m, eo+19531)
	a = m.M
	if ep != 0 {
		goto V
	}
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, d, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		F = cr
		goto H
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		goto V
	}
	er = m.G1
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetString(m, et, er+56327)
	a = m.M
V:
	F = 0
	goto H
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		k = B
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	if cv != 0 {
		k = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = B
	goto d
aH:
	Fn13432(m, aJ)
	a = m.M
	Fn13432(m, aK)
	a = m.M
	Fn13432(m, aL)
	a = m.M
	Fn13594(m, K, x, ac, y)
	a = m.M
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		k = cE
		goto d
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	k = cG
	goto d
aF:
	eA = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aM = eA
	goto aG
}
