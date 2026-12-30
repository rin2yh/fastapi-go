//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p76"
	"unsafe"
)

func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cC, b, av, W, X, aw, Y, ax, Z, ay, aa, cD, cE, az, cF int32
	var aA, cG, aB, ab, aC, cH, aD, cI, aE, ac, cJ, I, cK, cL, cM, J int32
	var aF, aG, K, aH, aI, L, aJ, ad, ae, af, aK, cN, aL, cO, aM, ag int32
	var cP, aN, cQ, aO, o, s, c, aP, aQ, cR, aR, cS, ah, cT, A, aS int32
	var v, cU, aT, aU, aV, cV, cW, cX, N, aW, aX, O, aY, aZ, a0, a1 int32
	var cY, cZ, c0, c1, c2, a2, i, c3, c4, ai, aj, a3, a4, a5, a6, B int32
	var w, a7, a8, a9, ba, bb, bc, bd, be, c5, c6, bf, c7, bg, c8, d int32
	var c9, da, bh, db, bi, dc, dd, ak, de, df, bj, dg, bk, dh, e, di int32
	var bl, dj, bm, dk, dl, g, dm, dn, do, dp, bn, bo, bp, bq, al, br int32
	var am, dq, t, bs, dr, ds, f, bt, bu, bv, bw, dt, du, dv, dw, bx int32
	var dx, by, dy, bz, dz, dA, u, dB, dC, bA, bB, bC, bD, dD, an, dE int32
	var C, bE, bF, dF, dG, dH, bG, bH, bI, dI, dJ, bJ, bK, bL, bM, bN int32
	var j, dK, dL, ao, ap, bO, bP, bQ, bR, D, bS, x, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, dM, aq, dN, E, b3, b4, dO, dP, dQ, b5 int32
	var k, dR, dS, ar, as, b6, b7, b8, b9, ca, F, y, cb, cc, cd, ce int32
	var cf, cg, P, ch, ci, dT, at, Q, cj, R, S, ck, cl, cm, cn, z int32
	var co, au, p, q, r, cp, cq, cr, l, n, h, cs, ct, cu, cv, T int32
	var cw, cx, U, cy, cz, V, cA, cB, G int32
	var dU, dV int64
	_, _, _ = cM, cU, cX
	H = 0
	cC = m.G0
	b = cC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	av = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == H {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70423
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aT = v + 6360
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto ae
	}
	aU = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto ag
	}
	aV = v + 30796
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, v+124823, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	a0 = m.G1
	Fn389(m, a0+70404, 2762, a0+2451)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
b:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto x
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		G = h
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		G = h
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		G = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	G = h
	goto e
y:
	l = cq
	n = cr
	h = 0
	goto b
a:
	cp = m.G1
	Fn389(m, cp+70404, p, cp+2451)
	a = m.M
	cq = q
	cr = r
	goto y
m:
	p = 2765
	q = o
	r = au
	goto a
z:
	c9 = m.G5
	if o != c9 {
		e = o
		goto A
	}
	da = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[8])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bi == 0 {
		goto ai
	}
	dc = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	ak = dc
aj:
	de = m.G5
	if ak != 0 {
		goto ak
	}
	p = 2767
	q = de
	r = d
	goto a
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = m.G43
	if c3 == c4 {
		goto al
	}
	B = i
	w = 0
	a7 = b + 68
	a8 = -2147483648
am:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ba = Fn400(m, B, a7, a8)
	a = m.M
	if w == a9 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	c5 = m.G5
	if ba == 0 {
		au = c5
		goto m
	}
	c6 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bf {
		goto C
	}
	c7 = m.G5
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = bg
	if bg != 0 {
		goto C
	}
	c8 = m.G5
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
C:
	d = ba
	goto z
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ao
	}
	cY = m.G11
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.G5
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a1, cZ)
	a = m.M
	if c1 == 0 {
		au = c0
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	c2 = m.G5
	a2 = Fn411(m, ah)
	a = m.M
	if a2 == 0 {
		au = c2
		goto m
	}
	i = a2
	goto n
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
aq:
	cR = m.G5
	if s != cR {
		d = s
		goto z
	}
	aR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cS, ah, cT)
	a = m.M
	if A == 0 {
		goto an
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		i = A
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
	i = A
	goto n
s:
	switch l2 + -1 {
	case 0:
		ad = 0
		ae = H
		goto D
	case 1:
		aI = H
		goto E
	case 2:
		goto ar
	default:
		goto ab
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
t:
	aa = 0
	cD = m.G1
	cE = Fn526(m, l3, l1+l2<<2, b+64, aa, b+80, l2, W, cD+70423, aa)
	a = m.M
	if cE < aa {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		ab = az
		goto as
	}
	cF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aA {
		goto at
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA + 1
at:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	ab = aB
as:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		ac = aC
		goto au
	}
	cH = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aD {
		goto av
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aD + 1
av:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	ac = aE
au:
	if l2 != 0 {
		o = ab
		s = ac
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		o = ab
		s = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 70423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125401
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+124823, b+32)
	a = m.M
	goto h
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	goto t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto u
aa:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto v
D:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	if ad != 0 {
		ag = ad
		goto aA
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto aB
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
aB:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	ag = aM
aA:
	if ae != 0 {
		o = ag
		s = ae
		goto f
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto aC
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
aC:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	o = ag
	s = aO
	goto f
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	ad = L
	ae = aI
	goto D
ar:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	aI = K
	goto E
ac:
	aT = v + 7330
	goto ad
ae:
	aU = 1
	goto af
ag:
	aV = v + 125401
	goto ah
al:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	B = ai
	w = aj
	a7 = b + 64
	a8 = 1
	goto am
A:
	di = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bm == 0 {
		goto aH
	}
	dk = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	g = dk
aI:
	if g != 0 {
		goto aJ
	}
	p = 2768
	q = e
	r = d
	goto a
ai:
	dd = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	ak = dd
	goto aj
ak:
	df = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bj {
		goto G
	}
	dg = m.G5
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk
	if bk != 0 {
		goto G
	}
	dh = m.G5
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
G:
	e = ak
	goto A
aH:
	dl = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	g = dl
	goto aI
aJ:
	dm = m.G31
	if g == dm {
		goto H
	}
	dn = m.G30
	if g == dn {
		goto H
	}
	do = m.G5
	if g != do {
		goto aK
	}
H:
	dp = m.G31
	bo = base.B2i32(g == dp)
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bo == 0 {
		goto aM
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		am = al
		goto aN
	}
	br = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	am = br
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dq = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[10])))
	if t == 0 {
		goto aO
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
aP:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[11])))
	f = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), t)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if f != 0 {
		goto aQ
	}
	z = 2769
c:
	co = m.G1
	Fn389(m, co+70404, z, co+2451)
	a = m.M
	cq = e
	cr = d
	goto y
L:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	z = cn
	goto c
M:
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		z = S
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		z = S
		goto c
	}
	cm = R
	cn = S
	goto L
aK:
	bn = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bn {
		bo = bn
		goto aL
	}
	R = g
	S = 2768
	goto M
N:
	if 1073741823 < at {
		l = e
		n = d
		h = Q
		goto b
	}
	cj = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		l = e
		n = d
		h = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	n = d
	h = Q
	goto b
O:
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	at = dT
	Q = ci
	goto N
g:
	ch = m.G1
	Fn389(m, ch+70404, P, ch+2451)
	a = m.M
	ci = 0
	goto O
P:
	if bZ == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0 <= 1073741823 {
		goto aS
	}
	l = e
	n = d
	h = f
	goto b
p:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dL = m.G43
	if dK == dL {
		goto aT
	}
	D = j
	bS = b + 68
	x = 0
	bT = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	bU = Fn400(m, D, bS, bT)
	a = m.M
	if x == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bU != 0 {
		l = e
		n = d
		h = bU
		goto b
	}
	p = 2774
	q = e
	r = d
	goto a
aO:
	if am <= 1073741823 {
		goto aV
	}
	z = 2769
	goto c
aM:
	dx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[3])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bz == 0 {
		goto aW
	}
	dz = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	u = dz
aX:
	if u != 0 {
		goto aY
	}
	p = 2773
	q = e
	r = d
	goto a
aQ:
	dt = m.G31
	if f == dt {
		goto R
	}
	du = m.G30
	if f == du {
		goto R
	}
	dv = m.G5
	if f != dv {
		goto aZ
	}
R:
	dw = m.G31
	bZ = base.B2i32(f == dw)
	goto P
aZ:
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bx {
		bZ = bx
		goto P
	}
	P = 2770
	goto g
aW:
	dA = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	u = dA
	goto aX
aY:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[4])))
	bA = Fn597(m, u, dC)
	a = m.M
	if !(0 <= bA) {
		R = u
		S = 2773
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if bA == 0 {
		goto a0
	}
	bD = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[7])))
	dE = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dD, an, dE)
	a = m.M
	if C == 0 {
		goto a1
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		j = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	j = C
	goto p
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bJ = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if bJ != 0 {
		l = e
		n = d
		h = bJ
		goto b
	}
	p = 2776
	q = e
	r = d
	goto a
a1:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto U
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bF, dG)
	a = m.M
	if dH != 0 {
		goto a3
	}
	p = 2774
	q = e
	r = d
	goto a
U:
	bG = Fn411(m, an)
	a = m.M
	if bG != 0 {
		j = bG
		goto p
	}
	p = 2774
	q = e
	r = d
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	bN = 2769
	if bM != 0 {
		z = bN
		goto c
	}
	cm = c
	cn = bN
	goto L
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO + 1
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bP {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bP + 1
a5:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	D = ao
	bS = b + 64
	x = ap
	bT = 2
	goto aU
aR:
	b2 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[6])))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[7])))
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aq, dN)
	a = m.M
	if E == 0 {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		k = E
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b3 + 1
	k = E
W:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dS = m.G43
	if dR == dS {
		goto a7
	}
	ca = b + 68
	F = k
	y = 0
	cb = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cc = Fn400(m, F, ca, cb)
	a = m.M
	if y == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if cc != 0 {
		ci = cc
		goto O
	}
	P = 2772
	goto g
aS:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	at = b1
	Q = f
	goto N
a6:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto Y
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b4, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	P = 2772
	goto g
Y:
	b5 = Fn411(m, aq)
	a = m.M
	if b5 != 0 {
		k = b5
		goto W
	}
	P = 2772
	goto g
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a7:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	ca = b + 64
	F = ar
	y = as
	cb = 2
	goto a8
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, q, at, au, i int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, j, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, k int32
	var aS, bj, bk, l int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+124823, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn1884(m, aR+98509, 167, aR+1201)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 98952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+124823, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 44 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[16]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+931444+ak<<2)+652))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a8 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	q = Fn1999(m, bb, ba+996, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn1985(m, l3, R, b+64, b+96, l2, n, a0+98952)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn1985(m, l3, R, b+64, b+96, l2, n, aV+98952)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto f
j:
	av = m.G1
	Fn1884(m, av+98509, 167, av+1201)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		e = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c6, b, c, c7, c8, a6, c9, da, db, j, a7, a8, a9, dc, dd int32
	var de, ay, H, df, dg, dh, di, az, I, dj, ba, aA, dk, bb, dl, dm int32
	var g, bc, bd, dn, do, dp, dq, dr, be, bf, aB, bg, bh, bi, bj, bk int32
	var ds, aC, dt, J, bl, bm, du, dv, dw, bn, k, dx, bo, dy, bp, dz int32
	var dA, h, bq, br, dB, bs, aD, dC, bt, dD, dE, n, dF, dG, aE, aF int32
	var bu, bv, bw, bx, x, by, o, bz, dH, dI, p, bA, K, bB, bC, bD int32
	var bE, bF, bG, bH, bI, aG, bJ, bK, bL, bM, bN, bO, aa, bP, bQ, dJ int32
	var L, ab, bR, bS, dK, e, dL, bT, bU, dM, bV, dN, dO, bW, bX, ac int32
	var bY, dP, aH, ad, bZ, dQ, b0, ae, b1, b2, N, dR, dS, dT, dU, b3 int32
	var b4, b5, dV, dW, dX, af, b6, ag, b7, ah, b8, f, dY, dZ, ai, y int32
	var b9, d0, z, d1, O, ca, d2, d3, cb, cc, q, r, s, aj, cd, ce int32
	var ak, cf, cg, al, ch, ci, cj, aI, ck, cl, d4, aJ, i, d5, cm, cn int32
	var d6, d7, t, aK, d8, d9, aL, aM, co, cp, cq, cr, u, cs, A, ct int32
	var ea, eb, v, cu, aN, cv, cw, cx, cy, cz, cA, cB, cC, aO, cD, cE int32
	var cF, aP, aQ, aR, aS, aT, aU, l, aV, cG, ec, cH, aW, cI, ed, cJ int32
	var am, cK, cL, ee, cM, cN, cO, cP, ef, eg, cQ, aX, cR, cS, an, aY int32
	var aZ, a0, cT, cU, eh, ei, ej, ek, el, a1, a2, a3, a4, P, Q, R int32
	var S, T, U, cV, cW, B, C, D, E, F, ao, ap, aq, ar, as, cX int32
	var cY, V, W, w, X, cZ, c0, at, au, av, c1, c2, Y, Z, aw, ax int32
	var c3, c4, d, em, c5, en, G int32
	_, _, _ = dU, dX, el
	a5 = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		G = a5
	}
c:
	m.G0 = b + 80
	return G
v:
	en = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = en
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto v
a:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if em == 0 {
		goto e
	}
	Fn2890(m, 1)
	a = m.M
	c5 = m.G1
	Fn2382(m, c5+59397, d, c5+2328)
	a = m.M
	goto e
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		d = aw
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		d = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	d = aw
	goto a
f:
	if Z == 0 {
		d = Y
		goto a
	}
	aw = Y
	ax = Z
	goto w
x:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		Y = au
		Z = av
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		Y = au
		Z = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Y = au
	Z = av
	goto f
g:
	if w == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if V == 0 {
		Y = W
		Z = X
		goto f
	}
	at = V
	au = W
	av = X
	goto x
y:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = ao
		W = ap
		w = ar
		X = as
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = ao
		W = ap
		w = ar
		X = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = ao
	W = ap
	w = ar
	X = as
	goto g
d:
	if D == 0 {
		V = B
		W = C
		w = E
		X = F
		goto g
	}
	ao = B
	ap = C
	aq = D
	ar = E
	as = F
	goto y
i:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		B = Q
		C = R
		D = S
		E = T
		F = U
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		B = Q
		C = R
		D = S
		E = T
		F = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	C = R
	D = S
	E = T
	F = U
	goto d
j:
	a4 = 0
	P = a1
	Q = a4
	R = a2
	S = a3
	T = a4
	U = a4
	goto i
k:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	eh = Fn3083(m)
	a = m.M
	if eh != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	ei = m.G1
	ej = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+60307, b+32)
	a = m.M
T:
	B = aY
	C = 996
	D = y
	E = 0
	F = 0
	goto d
U:
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l != 0 {
		goto V
	}
	aw = 997
	ax = aN
	goto w
A:
	aU = 0
	if aP == aU {
		B = aQ
		C = aR
		D = aS
		E = aT
		F = aU
		goto d
	}
	P = aP
	Q = aQ
	R = aR
	S = aS
	T = aT
	U = aU
	goto i
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	if ab == 0 {
		e = L
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		e = L
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = dK
B:
	dL = m.G5
	if e != dL {
		goto X
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		goto e
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bU + 1
	goto e
C:
	bk = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
	aC = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[28])))
	dt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aC, dt)
	a = m.M
	if J == 0 {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		k = J
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bl + 1
	k = J
D:
	dx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[29])))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bp == 0 {
		goto Z
	}
	dz = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, bo)
	a = m.M
	h = dz
aa:
	if h != 0 {
		goto ab
	}
	a1 = k
	a2 = 992
	a3 = 0
	goto j
S:
	if l2 != 0 {
		goto C
	}
	d = 997
	goto a
R:
	if l2 != 0 {
		goto ac
	}
	d = 992
	goto a
Q:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	a6 = 978
	if l2 == 0 {
		d = a6
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+34790)
	a = m.M
	d = a6
	goto a
ad:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		d = 984
		goto a
	}
	a7 = 0
	a8 = 984
	a9 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	dd = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[23])))
	de = m.Env.PyDict_SetItem(m, j, dc, dd)
	a = m.M
	if de < a7 {
		a1 = j
		a2 = a8
		a3 = a7
		goto j
	}
	ay = 0
	H = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	az = Fn2377(m, H+708852, ay, df, c, dg, dh, di)
	a = m.M
	if az == ay {
		a1 = j
		a2 = a8
		a3 = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = j
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	if I == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	dj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[30])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bb == 0 {
		goto ae
	}
	dl = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aA, ba)
	a = m.M
	g = dl
af:
	bc = 990
	if g == 0 {
		d = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	be = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483644), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto n
	}
	aB = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		bh = aB
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg
ah:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if be == 0 {
		d = bc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be
	goto C
ae:
	dm = m.Env.PyObject_GetAttr(m, aA, ba)
	a = m.M
	g = dm
	goto af
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		L = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj + 1
	L = l2
	goto l
Y:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto E
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw != 0 {
		goto ai
	}
	d = 992
	goto a
E:
	bn = Fn2385(m, aC)
	a = m.M
	if bn != 0 {
		k = bn
		goto D
	}
	d = 992
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
Z:
	dA = m.Env.PyObject_GetAttr(m, k, bo)
	a = m.M
	h = dA
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	dB = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[32])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bt == 0 {
		goto aj
	}
	dD = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, aD, bs)
	a = m.M
	n = dD
ak:
	if n != 0 {
		goto al
	}
	at = h
	au = 992
	av = 0
	goto x
aj:
	dE = m.Env.PyObject_GetAttr(m, aD, bs)
	a = m.M
	n = dE
	goto ak
al:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G43
	if dF == dG {
		goto am
	}
	x = h
	by = -2147483647
	o = 0
	bz = b + 52
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	dI = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[33])))
	if p == 0 {
		bJ = n
		bK = x
		bL = o
		goto ao
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
ap:
	K = m.Env.PyObject_Vectorcall(m, x, bz, by, p)
	a = m.M
	if o == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if K != 0 {
		goto aq
	}
	aG = 0
	bJ = aG
	bK = aG
	bL = aG
ao:
	aP = bJ
	aQ = bK
	aR = 992
	aS = 0
	aT = bL
	goto A
am:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bu + 1
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	x = aE
	by = 2
	o = aF
	bz = b + 48
	goto an
aq:
	bM = Fn2889(m, l0, K, b+76)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if bM == 1 {
		goto at
	}
	if bM != 0 {
		d = 992
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	L = dJ
	goto l
at:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
X:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G21
	if bV == dN {
		goto au
	}
	dO = m.G20
	if bV != dO {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bW != 3 {
		N = bW
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		aH = bX
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = dP
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		b0 = aH
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = dQ
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		q = ad
		r = ac
		s = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
	q = ad
	r = ac
	s = ae
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	if aj == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if ak == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	if al == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ck {
		aJ = cj
		i = aI
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ck + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aJ = cl
	i = d4
ay:
	d5 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[32])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if cn == 0 {
		goto az
	}
	d6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aJ, cm)
	a = m.M
	t = d6
aA:
	if t != 0 {
		goto aB
	}
	aK = 0
	ao = aK
	ap = 997
	aq = i
	ar = aK
	as = aK
	goto y
av:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aC
	}
	d = 996
	goto a
aD:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
aE:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7 + 1
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		q = ag
		r = af
		s = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b8 + 1
	q = ag
	r = af
	s = ah
	goto b
L:
	if N < 4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dR = m.G1
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+124907, b)
	a = m.M
	d = 996
	goto a
au:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 == 3 {
		goto aD
	}
	N = b2
	goto L
aG:
	b3 = 996
	if N < 0 {
		d = b3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	b4 = m.G1
	if N == 1 {
		goto aH
	}
	b5 = 30796
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	dV = m.G25
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, b4+60307, b+16)
	a = m.M
	d = b3
	goto a
aH:
	b5 = 125401
	goto aI
aC:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	y = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if y == 0 {
		b9 = 0
		aY = b9
		aZ = dY + 30796
		a0 = b9
		goto k
	}
	d0 = m.G1
	z = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == 0 {
		aY = 0
		aZ = d0 + 125401
		a0 = 1
		goto k
	}
	d1 = m.G1
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if O == 0 {
		aY = z
		aZ = d1 + 30796
		a0 = 2
		goto k
	}
	ca = 0
	d2 = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn3082(m, d2)
	a = m.M
	if !(ca <= d3) {
		P = f
		Q = z
		R = 996
		S = y
		T = ca
		U = O
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		q = z
		r = y
		s = O
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		q = z
		r = y
		s = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = z
	r = y
	s = O
	goto b
az:
	d7 = m.Env.PyObject_GetAttr(m, aJ, cm)
	a = m.M
	t = d7
	goto aA
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aJ
	}
	u = 0
	cs = -2147483647
	A = i
	ct = b + 52
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ea = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	eb = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[33])))
	if v == 0 {
		cD = t
		cE = u
		cF = A
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
aM:
	aN = m.Env.PyObject_Vectorcall(m, A, ct, cs, v)
	a = m.M
	if u == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if aN != 0 {
		goto U
	}
	aO = 0
	cD = aO
	cE = aO
	cF = aO
aL:
	aP = cD
	aQ = cE
	aR = 997
	aS = cF
	aT = 0
	goto A
aJ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < co {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = co + 1
aN:
	cp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cp + 1
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	u = aM
	cs = 2
	A = aL
	ct = b + 48
	goto aK
V:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aN
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cG {
		cH = aV
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cG + 1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = ec
aP:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cH
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cI {
		cJ = aW
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = ed
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cJ
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ee = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[34])))
	if cM == 0 {
		goto aR
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[34]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cN+933860+cO<<2)+uint32(_consts[35])))
	m.Env.X_Py_NewReference(m, cP)
	a = m.M
	an = cP
aS:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	G = an
	goto c
aR:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[36])))
	cQ = m.Env.X_PyObject_GC_New(m, eg)
	a = m.M
	if cQ != 0 {
		an = cQ
		goto aS
	}
	aX = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		G = aX
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		G = aX
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = aX
	goto c
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cE, b, cF, Y, Z, aD, cG, cH, z, U, cI, cJ, cK, V, aE int32
	var c, cL, aF, cM, aG, cN, W, cO, cP, cQ, aH, aI, cR, h, aJ, aK int32
	var cS, aa, cT, G, aL, aM, cU, cV, cW, aN, k, cX, aO, cY, aP, cZ int32
	var c0, l, ab, aQ, aR, aS, c1, aT, c2, aU, c3, c4, A, aV, aW, ac int32
	var aX, aY, aZ, ad, c5, c6, t, c7, c8, ae, af, a0, a1, a2, a3, a4 int32
	var ag, H, a5, c9, da, I, a6, a7, J, a8, a9, ba, bb, bc, db, ah int32
	var dc, K, bd, be, dd, de, df, bf, n, dg, bg, dh, bh, di, dj, o int32
	var ai, bi, bj, dk, bk, dl, bl, dm, dn, B, bm, bn, aj, bo, bp, bq int32
	var do, br, dp, bs, dq, dr, L, bt, bu, bv, ds, ak, dt, N, bw, bx int32
	var du, dv, dw, by, p, dx, bz, dy, bA, dz, dA, q, al, bB, bC, dB int32
	var bD, dC, bE, dD, dE, C, bF, bG, am, bH, bI, bJ, an, dF, dG, u int32
	var dH, dI, ao, ap, bK, bL, bM, bN, bO, aq, O, bP, dJ, dK, P, bQ int32
	var bR, Q, bS, bT, bU, ar, bV, dL, as, dM, R, bW, bX, dN, dO, dP int32
	var bY, r, dQ, bZ, dR, b0, dS, dT, s, at, b1, b2, dU, b3, dV, b4 int32
	var dW, dX, D, b5, b6, b7, b8, b9, ca, cb, cc, cd, au, dY, dZ, v int32
	var d0, d1, av, aw, ce, cf, cg, ch, ax, S, ci, cj, d2, d3, E, ck int32
	var cl, ay, d4, cm, d5, cn, d6, d7, F, X, co, cp, cq, cr, cs, az int32
	var ct, cu, cv, cw, cx, aA, aB, w, i, j, cy, d, e, f, g, cz int32
	var cA, x, y, cB, cC, cD, T int32
	var d8 int64
	_, _ = cK, cQ
	aC = 0
	cE = m.G0
	b = cE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	cF = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d8
	if l3 == aC {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 70354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 125401
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, W+124823, b)
	a = m.M
d:
	cD = m.G1
	Fn3117(m, cD+70283, 127, cD+1959)
	a = m.M
	T = 0
f:
	m.G0 = b + 64
	return T
k:
	aJ = 0
	if h != 0 {
		goto Q
	}
	w = 137
c:
	i = 0
	j = w
b:
	cy = 0
	d = i
	e = cy
	f = cy
	g = j
a:
	Fn3098(m, h)
	a = m.M
	Fn3098(m, f)
	a = m.M
	Fn3098(m, e)
	a = m.M
	Fn3098(m, d)
	a = m.M
	cz = m.G1
	Fn3117(m, cz+70283, g, cz+1959)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cA == 0 {
		T = aJ
		goto f
	}
	x = cA
	y = aJ
e:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		T = y
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		T = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	T = y
	goto f
R:
	cR = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	h = cR
	goto k
S:
	if z == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
g:
	cL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[38])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aG == 0 {
		goto R
	}
	cN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	h = cN
	goto k
i:
	if l2 != 1 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	c = V
	goto g
j:
	cG = m.G1
	cH = Fn3219(m, l3, l1+l2<<2, b+56, b+52, l2, Y, cG+70354)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cH < 0 {
		goto S
	}
	if l2 != 0 {
		c = z
		goto g
	}
	if z != 0 {
		c = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 70354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 125401
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, U+124823, b+32)
	a = m.M
	goto d
O:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto j
Q:
	aK = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[40])))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cS, aa, cT)
	a = m.M
	if G == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		k = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
	k = G
l:
	cX = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[41])))
	cY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aP == 0 {
		goto W
	}
	cZ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, k, aO)
	a = m.M
	l = cZ
X:
	ab = 138
	if l != 0 {
		goto Y
	}
	aQ = 0
	d = aQ
	e = aQ
	f = k
	g = ab
	goto a
m:
	w = 138
	goto c
V:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto Z
	}
	cU = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, aM, cV)
	a = m.M
	if cW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aN = Fn3120(m, aa)
	a = m.M
	if aN == 0 {
		goto m
	}
	k = aN
	goto l
W:
	c0 = m.Env.PyObject_GetAttr(m, k, aO)
	a = m.M
	l = c0
	goto X
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	c1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[42])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aU == 0 {
		goto aa
	}
	c3 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	A = c3
ab:
	if A == 0 {
		b5 = l
		b6 = ab
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ac = 0
	aX = Fn3225(m, h, A)
	a = m.M
	if ac <= aX {
		goto ac
	}
	d = 0
	e = ac
	f = A
	g = ab
	goto a
aa:
	c4 = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	A = c4
	goto ab
h:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	goto c
q:
	i = 0
	j = 140
	goto b
r:
	i = 0
	j = 142
	goto b
s:
	i = 0
	j = 144
	goto b
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	ca = 0
	cb = Fn3225(m, h, D)
	a = m.M
	if ca <= cb {
		goto ae
	}
	d = ca
	e = 0
	f = D
	g = at
	goto a
o:
	b7 = 0
	d = b7
	e = b5
	f = b7
	g = b6
	goto a
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if aX == 0 {
		goto af
	}
	ad = 139
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[43])))
	t = Fn3109(m, c6)
	a = m.M
	if t == 0 {
		w = ad
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c8 = m.G43
	if c7 == c8 {
		goto ag
	}
	a4 = b + 60
	ag = 0
	H = t
	a5 = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	I = Fn3110(m, H, a4, a5)
	a = m.M
	Fn3098(m, ag)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if I == 0 {
		w = ad
		goto c
	}
	J = 0
	Fn3151(m, I, J, J, J)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		i = J
		j = ad
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	ba = 139
	bb = 0
	if a9 != 0 {
		d = J
		e = bb
		f = bb
		g = ba
		goto a
	}
	aA = I
	aB = ba
	goto h
af:
	bc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[39])))
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, db, ah, dc)
	a = m.M
	if K == 0 {
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		n = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	n = K
w:
	dg = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[41])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bh == 0 {
		goto aj
	}
	di = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, n, bg)
	a = m.M
	o = di
ak:
	ai = 140
	if o != 0 {
		goto al
	}
	d = 0
	e = ac
	f = n
	g = ai
	goto a
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a0 + 1
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	a4 = b + 56
	ag = af
	H = ae
	a5 = 2
	goto ah
ai:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ao
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, be, de)
	a = m.M
	if df == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bf = Fn3120(m, ah)
	a = m.M
	if bf == 0 {
		goto q
	}
	n = bf
	goto w
aj:
	dj = m.Env.PyObject_GetAttr(m, n, bg)
	a = m.M
	o = dj
	goto ak
al:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[45])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto ap
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, bk)
	a = m.M
	B = dm
aq:
	if B == 0 {
		i = o
		j = ai
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto z
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	aj = 0
	bo = Fn3225(m, h, B)
	a = m.M
	if aj <= bo {
		goto ar
	}
	d = 0
	e = aj
	f = B
	g = ai
	goto a
ap:
	dn = m.Env.PyObject_GetAttr(m, o, bk)
	a = m.M
	B = dn
	goto aq
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bo == 0 {
		goto as
	}
	do = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[46])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bs == 0 {
		goto at
	}
	dq = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	L = dq
au:
	if L != 0 {
		goto av
	}
	i = 0
	j = 141
	goto b
as:
	bv = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[39])))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[40])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ak, dt)
	a = m.M
	if N == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		p = N
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bw + 1
	p = N
B:
	dx = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[41])))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bA == 0 {
		goto ax
	}
	dz = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, p, bz)
	a = m.M
	q = dz
ay:
	al = 142
	if q != 0 {
		goto az
	}
	d = 0
	e = aj
	f = p
	g = al
	goto a
at:
	dr = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	L = dr
	goto au
av:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bt <= 1073741823) {
		x = c
		y = L
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		x = c
		y = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = c
	y = L
	goto e
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aA
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bx, dv)
	a = m.M
	if dw == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	by = Fn3120(m, ak)
	a = m.M
	if by == 0 {
		goto r
	}
	p = by
	goto B
ax:
	dA = m.Env.PyObject_GetAttr(m, p, bz)
	a = m.M
	q = dA
	goto ay
az:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	dB = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47])))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bE == 0 {
		goto aB
	}
	dD = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, q, bD)
	a = m.M
	C = dD
aC:
	if C == 0 {
		i = q
		j = al
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	am = 0
	bH = Fn3225(m, h, C)
	a = m.M
	if am <= bH {
		goto aD
	}
	d = am
	e = 0
	f = C
	g = al
	goto a
aB:
	dE = m.Env.PyObject_GetAttr(m, q, bD)
	a = m.M
	C = dE
	goto aC
aD:
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if bH == 0 {
		goto aE
	}
	an = 143
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[48])))
	u = Fn3109(m, dG)
	a = m.M
	if u == 0 {
		w = an
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = m.G43
	if dH == dI {
		goto aF
	}
	bO = b + 60
	aq = 0
	O = u
	bP = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dK
	P = Fn3110(m, O, bO, bP)
	a = m.M
	Fn3098(m, aq)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto F
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if P == 0 {
		w = an
		goto c
	}
	Q = 0
	Fn3151(m, P, Q, Q, Q)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		i = Q
		j = an
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	bU = 143
	ar = 0
	if bT == ar {
		aA = P
		aB = bU
		goto h
	}
	d = Q
	e = ar
	f = ar
	g = bU
	goto a
aE:
	bV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[39])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dL, as, dM)
	a = m.M
	if R == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		r = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bW + 1
	r = R
G:
	dQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[41])))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if b0 == 0 {
		goto aI
	}
	dS = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, r, bZ)
	a = m.M
	s = dS
aJ:
	at = 144
	if s != 0 {
		goto aK
	}
	d = am
	e = 0
	f = r
	g = at
	goto a
aF:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL + 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bO = b + 56
	aq = ap
	O = ao
	bP = 2
	goto aG
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aN
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bX, dO)
	a = m.M
	if dP == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bY = Fn3120(m, as)
	a = m.M
	if bY == 0 {
		goto s
	}
	r = bY
	goto G
aI:
	dT = m.Env.PyObject_GetAttr(m, r, bZ)
	a = m.M
	s = dT
	goto aJ
aK:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[50])))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if b4 == 0 {
		goto aO
	}
	dW = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	D = dW
aP:
	if D != 0 {
		goto ad
	}
	b5 = s
	b6 = at
	goto o
aO:
	dX = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	D = dX
	goto aP
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if cb == 0 {
		goto aQ
	}
	au = 145
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[51])))
	v = Fn3109(m, dZ)
	a = m.M
	if v == 0 {
		w = au
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aR
	}
	ax = 0
	S = v
	ci = b + 60
	cj = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	E = Fn3110(m, S, ci, cj)
	a = m.M
	Fn3098(m, ax)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	ay = 0
	if E == ay {
		i = ay
		j = au
		goto b
	}
	d4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[53])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if cn == 0 {
		goto aT
	}
	d6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	F = d6
aU:
	if F != 0 {
		goto aV
	}
	d = ay
	e = 0
	f = E
	g = 147
	goto a
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		x = c
		y = cv
		goto e
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw + 1
	x = c
	y = cx
	goto e
aR:
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cf + 1
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto M
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	ax = aw
	S = av
	ci = b + 56
	cj = 2
	goto aS
aT:
	d7 = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	F = d7
	goto aU
aV:
	X = 0
	Fn3151(m, E, X, X, F)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		i = X
		j = au
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	cs = 145
	az = 0
	if cr == az {
		aA = F
		aB = cs
		goto h
	}
	d = X
	e = az
	f = az
	g = cs
	goto a
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c1, b, c, c2, c3, aR, c4, c5, c6, c7, an, v, c8, aS, ao int32
	var aT, ap, aU, c9, f, g, h, aV, da, aq, db, J, aW, aX, dc, dd int32
	var de, ar, e, df, aY, as, dg, aZ, dh, di, w, dj, dk, W, at, a0 int32
	var a1, a2, a3, K, a4, A, a5, B, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, dl, X, bg, bh, au, av, aw, bi, bj, ax, ay, C, D, bk int32
	var Y, bl, bm, bn, bo, bp, bq, br, Z, bs, bt, bu, bv, az, aA, aB int32
	var L, n, o, bw, aa, bx, by, bz, bA, dm, ab, x, p, dn, bB, do int32
	var dp, dq, dr, ds, aC, bC, bD, aD, dt, bE, aE, bF, du, dv, aF, bG int32
	var aG, bH, bI, dw, aH, dx, N, bJ, bK, dy, dz, dA, bL, d, dB, bM int32
	var aI, dC, bN, dD, dE, y, bO, dF, ac, dG, dH, dI, bP, i, bQ, bR int32
	var z, aJ, dJ, bS, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var O, q, bT, dW, dX, bU, dY, dZ, bV, bW, bX, bY, bZ, P, b0, b1 int32
	var b2, b3, d0, d1, aK, aL, b4, b5, b6, b7, b8, Q, E, b9, R, ca int32
	var cb, cc, cd, ce, cf, S, d2, cg, ch, ad, ci, r, s, t, F, ae int32
	var cj, ck, cl, cm, cn, co, cp, j, aM, d3, cq, cr, aN, cs, T, ct int32
	var aO, cu, U, cv, V, aP, cw, cx, cy, cz, af, cA, cB, cC, cD, cE int32
	var cF, G, ag, ah, d4, d5, ai, cG, cH, cI, cJ, cK, cL, aQ, k, u int32
	var cM, aj, cN, cO, cP, cQ, cR, cS, H, I, ak, cT, cU, al, cV, cW int32
	var am, cX, cY, d6, cZ, d7, c0 int32
	_ = d5
	l = 0
	c1 = m.G0
	b = c1 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		c0 = l
	}
ac:
	m.G0 = b + 64
	return c0
I:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = d7
	goto ac
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3462(m, l0)
	a = m.M
	goto I
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if d6 == 0 {
		goto a
	}
	cZ = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, cZ+19434, I, cZ+1025)
	a = m.M
	goto a
c:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == bw {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dm = m.G67
	ab = 970
	if bA == bz {
		k = l1
		u = ab
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dm)))
	if x == p {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if bB&67108864 == 0 {
		goto ad
	}
	do = Fn3646(m, x, p)
	a = m.M
	aF = do
J:
	if aF == 0 {
		k = l1
		u = ab
		goto e
	}
m:
	bG = m.G1
	Fn3449(m, bG+19312, 970, bG+1025)
	a = m.M
	Fn3647(m, l1, b+56, b+52, b+48)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	bI = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	dx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aH, dx)
	a = m.M
	if N == 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		d = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	d = N
K:
	dB = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[56])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bN == 0 {
		goto ag
	}
	dD = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aI, bM)
	a = m.M
	y = dD
ah:
	bO = 0
	if y != 0 {
		goto ai
	}
	r = d
	s = 0
	t = bO
f:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if r == ae {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cp = *(*int32)(unsafe.Add(a, uint32(F)+92))
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = aM
	if j == aM {
		goto aj
	}
	d3 = m.G5
	if j != d3 {
		goto ak
	}
aj:
	if j == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	cu = 0
	U = cu
	cv = aM
	V = cu
al:
	Fn3647(m, F, b+28, b+24, b+20)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(F)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cv
	if af == cy {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto r
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto s
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if d4 == G {
		goto M
	}
	d5 = m.Env.PyException_SetTraceback(m, ah, G)
	a = m.M
M:
	ai = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ah
	if ai == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	k = F
	u = 972
e:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = L
	if aj == 0 {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if o == 0 {
		H = k
		I = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		H = k
		I = u
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		H = k
		I = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = k
	I = u
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	L = az
	n = aA
	o = aB
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		L = f
		n = g
		o = h
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		L = f
		n = g
		o = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = f
	n = g
	o = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	L = f
	n = g
	o = h
	goto c
an:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ay
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if Y == bl {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if D == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
ab:
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi
	if l2 == bi {
		az = au
		aA = av
		aB = aw
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		ax = l2
		ay = au
		C = av
		D = aw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj + 1
	ax = l2
	ay = au
	C = av
	D = aw
	goto A
aa:
	c3 = m.G5
	if l2 == c3 {
		goto ao
	}
	aR = 967
	if l2 == 0 {
		H = l1
		I = aR
		goto b
	}
	c4 = m.G1
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+79133)
	a = m.M
	H = l1
	I = aR
	goto b
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = c7
ap:
	v = *(*int32)(unsafe.Add(a, uint32(an)))
	if v == 0 {
		goto aq
	}
	c8 = m.G5
	if v != c8 {
		goto ar
	}
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if aS != 0 {
		an = aS
		goto ap
	}
	ao = 0
	f = ao
	g = ao
	h = ao
as:
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[54])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[57])))
	db = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, da, aq, db)
	a = m.M
	if J == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	e = J
av:
	df = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[56])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if aZ == 0 {
		goto aw
	}
	dh = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, as, aY)
	a = m.M
	w = dh
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if w == 0 {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = m.G43
	if dj == dk {
		goto ay
	}
	K = e
	a4 = b + 36
	A = 0
	a5 = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = Fn3439(m, K, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if A == 0 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto N
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	if B == bc {
		goto an
	}
	bd = Fn3668(m, l0, B, b+60)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if bd == 1 {
		goto aA
	}
	if bd != 0 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = dl
	ay = f
	C = g
	D = h
	goto A
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aT + 1
aB:
	ap = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
aC:
	c9 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = v
	g = ap
	h = c9
	goto as
at:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto Q
	}
	dc = m.G11
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aX, dd)
	a = m.M
	if de != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	az = f
	aA = g
	aB = h
	goto z
Q:
	ar = Fn3452(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		az = f
		aA = g
		aB = h
		goto z
	}
	e = ar
	goto av
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aw:
	di = m.Env.PyObject_GetAttr(m, as, aY)
	a = m.M
	w = di
	goto ax
ay:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto R
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	K = W
	a4 = b + 32
	A = at
	a5 = 2
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto I
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	if -1 < dq {
		goto g
	}
	if -1 < bB {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dr&1073741824 == 0 {
		goto g
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ds&64 == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aC == 0 {
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bC < 1 {
		k = l1
		u = ab
		goto e
	}
	bD = bC
	aD = aC + 16
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dt == p {
		goto m
	}
	bE = bD + -1
	if bE == 0 {
		k = l1
		u = ab
		goto e
	}
	bD = bE
	aD = aD + 4
	goto aH
g:
	dv = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aF = dv
	goto J
aG:
	aE = x
aI:
	if aE == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bF != p {
		aE = bF
		goto aI
	}
	goto m
aJ:
	du = m.G14
	aF = base.B2i32(p == du)
	goto J
h:
	ci = 0
	r = ci
	s = ad
	t = ci
	goto f
F:
	ad = 0
	goto h
af:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aK
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bK, dz)
	a = m.M
	if dA == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bL = Fn3452(m, aH)
	a = m.M
	if bL == 0 {
		goto F
	}
	d = bL
	goto K
ag:
	dE = m.Env.PyObject_GetAttr(m, aI, bM)
	a = m.M
	y = dE
	goto ah
ai:
	dF = m.G1
	ac = m.Env.PyObject_Repr(m, y)
	a = m.M
	if ac == 0 {
		goto S
	}
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dI = m.G17
	if dH == dI {
		i = ac
		goto aL
	}
	bP = Fn3726(m, ac, dG)
	a = m.M
	if bP == 0 {
		goto S
	}
	i = bP
aL:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dJ = m.G17
	if aJ != dJ {
		goto aM
	}
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		q = z
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bS + 1
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = dK
G:
	if O == 0 {
		r = d
		s = i
		t = bO
		goto f
	}
	q = O
aN:
	bT = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	dY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = 25
	bX = 31
	bY = 2
	bZ = 7
	P = Fn3692(m, b+32, 4, dY+dZ+22, bV<<(uint(bW)%32)>>(uint(bX)%32)+int32(uint32(bV)>>(uint(bY)%32))&bZ|(bU<<(uint(bW)%32)>>(uint(bX)%32)+int32(uint32(bU)>>(uint(bY)%32))&bZ))
	a = m.M
	if P != 0 {
		goto aO
	}
	r = d
	s = i
	t = q
	goto f
S:
	r = d
	s = 0
	t = y
	goto f
aM:
	dL = m.G36
	if aJ == dL {
		dM = m.G36
		dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
		dO = m.T0[dN].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		O = dO
		goto G
	}
	dP = m.G35
	if aJ == dP {
		dQ = m.G35
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
		dS = m.T0[dR].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		O = dS
		goto G
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
	dV = m.Env.PyObject_Format(m, z, dU)
	a = m.M
	O = dV
	goto G
aO:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aP
	}
	b8 = b + 16
	Q = d
	E = 0
	b9 = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	R = Fn3439(m, Q, b8, b9)
	a = m.M
	if E == 0 {
		goto H
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	if R == 0 {
		goto F
	}
	S = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn3484(m, R, S, S, d2)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		ad = S
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		ad = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ad = S
	goto h
aP:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b4 + 1
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b5 + 1
aS:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	b8 = b + 12
	Q = aK
	E = aL
	b9 = 2
	goto aQ
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
aT:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if T != 0 {
		goto aU
	}
	aO = 0
Z:
	U = aO
	cv = j
	V = aN
	goto al
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		aO = T
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ct + 1
	aO = T
	goto Z
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, b, aQ, da, al, am, aR, db, dc, aS, dd, aT, de, aU, an, df int32
	var N, dg, dh, di, O, aV, aW, ao, aX, dj, aY, dk, aZ, P, a0, a1 int32
	var i, dl, ap, r, dm, a2, aq, Q, dn, do, dp, R, a3, a4, a5, a6 int32
	var ar, a7, dq, S, e, f, a8, dr, as, ds, D, a9, ba, dt, du, dv int32
	var bb, at, bc, l, dw, dx, x, E, bd, be, au, av, bf, bg, n, s int32
	var T, U, bh, g, bi, bj, bk, bl, aw, bm, dy, o, bn, dz, dA, y int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, V, bx, by, bz, bA, bB, bC int32
	var p, W, bD, bE, bF, bG, bH, X, bI, bJ, Y, bK, bL, q, ax, bM int32
	var z, bN, A, bO, j, c, bP, dB, ay, dC, F, bQ, bR, dD, dE, dF int32
	var bS, d, dG, dH, dI, dJ, bT, dK, bU, az, bV, aA, aB, bW, bX, aC int32
	var bY, dL, G, bZ, aD, aE, b0, dM, b1, aF, B, dN, dO, dP, Z, aG int32
	var b2, aH, b3, dQ, b4, aI, b5, dR, b6, H, aJ, dS, aa, b7, b8, dT int32
	var dU, ab, b9, ca, cb, cc, cd, ce, I, ac, dV, aK, dW, J, cf, cg int32
	var dX, dY, dZ, ch, k, d0, d1, aL, aM, ci, cj, ck, cl, t, C, cm int32
	var cn, d2, u, co, K, cp, cq, cr, cs, ct, cu, cv, cw, cx, aN, cy int32
	var cz, aO, cA, cB, aP, cC, cD, cE, ad, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, v, w, ae, cN, af, cO, cP, cQ, cR, cS, cT, ag, cU, cV, ah int32
	var cW, cX, cY, cZ, ai, c0, c1, c2, c3, c4, h, aj, c5, c6, ak, c7 int32
	var c8, L int32
	var d3 int64
	_, _, _ = di, dp, dU
	c9 = m.G0
	b = c9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aQ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	d3 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	if l3 == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto h
	}
	if al == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 125401
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, Q+124823, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	a5 = m.G1
	Fn4009(m, a5+95629, 164, a5+2358)
	a = m.M
	L = 0
f:
	m.G0 = b + 96
	return L
N:
	a8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[63])))
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[64])))
	ds = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dr, as, ds)
	a = m.M
	if D == 0 {
		goto ak
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a9 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	l = D
am:
	dw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dx = m.G43
	if dw == dx {
		goto an
	}
	n = 0
	s = l
	T = a1
	U = -2147483648
j:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	g = Fn4001(m, s, T, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if n == bh {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if g == aw {
		p = aw
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	dy = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o != 0 {
		goto ap
	}
	p = g
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	if p == bF {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(i)+88))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	if q != 0 {
		goto aq
	}
	bM = 0
	j = bM
	c = bM
p:
	bP = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[63])))
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[66])))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ay, dC)
	a = m.M
	if F == 0 {
		goto ar
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		d = F
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ + 1
	d = F
P:
	if c == d {
		aa = 1
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	if -1 < dH {
		goto r
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dI&64 == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dJ)+84))
	if -1 < bT {
		goto Q
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dK&64 == 0 {
		goto Q
	}
	bU = 1
	if c == d {
		G = bU
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if az == 0 {
		goto as
	}
	bV = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bV {
		goto at
	}
	bZ = 0
au:
	aa = bZ
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if q == 0 {
		goto S
	}
	dT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dT == j {
		goto S
	}
	dU = m.Env.PyException_SetTraceback(m, q, j)
	a = m.M
S:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = q
	if ab == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if aa != 0 {
		goto av
	}
	v = 0
	w = I
	ae = 166
v:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = S
	if af == 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto x
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	c4 = m.G1
	Fn4009(m, c4+95629, ae, c4+2358)
	a = m.M
	h = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto E
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		goto E
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c6
	if c6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		L = h
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		L = h
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		L = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = h
	goto f
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a6 + 1
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7 + 1
ay:
	dq = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	S = r
	e = ar
	f = dq
	goto N
F:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = b + 60
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ap = dl
az:
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	if r == 0 {
		goto aA
	}
	dm = m.G5
	if r != dm {
		goto aw
	}
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a2 != 0 {
		ap = a2
		goto az
	}
	aq = 0
	S = aq
	e = aq
	f = aq
	goto N
L:
	if l2 != 1 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dj = m.G30
	aY = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aY {
		goto aC
	}
	dk = m.G30
	*(*int32)(unsafe.Add(a, uint32(dk))) = aY + 1
aC:
	aZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	P = aZ
	goto F
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
M:
	db = m.G1
	dc = Fn4222(m, l3, l1+l2<<2, b+56, b+72, l2, al, db+95816)
	a = m.M
	if dc < 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS != 0 {
		an = aS
		goto aD
	}
	dd = m.G30
	aT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aT {
		goto aE
	}
	de = m.G30
	*(*int32)(unsafe.Add(a, uint32(de))) = aT + 1
aE:
	aU = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	an = aU
aD:
	if l2 != 0 {
		P = an
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if df != 0 {
		P = an
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125401
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, N+124823, b+32)
	a = m.M
	goto h
ai:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	goto M
T:
	cM = 0
	v = cM
	w = cM
	ae = 167
	goto v
U:
	v = 0
	w = I
	ae = 168
	goto v
V:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = cL
	goto a
ak:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto W
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, ba, du)
	a = m.M
	if dv != 0 {
		goto aG
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	p = bb
	goto g
W:
	at = Fn4012(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	bc = 0
	if at == bc {
		p = bc
		goto g
	}
	l = at
	goto am
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
an:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = be + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	au = 1
	av = b + 56
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		n = E
		s = x
		T = av
		U = au
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		n = E
		s = x
		T = av
		U = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = E
	s = x
	T = av
	U = au
	goto j
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
aJ:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[67])))
	y = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483647), o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto X
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto Y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto Z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	if y == bv {
		p = bs
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = S
	if V == 0 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if f == 0 {
		h = y
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		h = y
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC == 0 {
		cL = y
		goto V
	}
	h = y
	goto a
aq:
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aK:
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	if A == 0 {
		j = 0
		c = z
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		j = A
		c = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
	j = A
	c = z
	goto p
ar:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aL
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bR, dE)
	a = m.M
	if dF == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bS = Fn4012(m, ay)
	a = m.M
	if bS == 0 {
		goto T
	}
	d = bS
	goto P
r:
	dS = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aa = dS
	goto q
Q:
	if bT&67108864 == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aD {
		goto aM
	}
	aJ = 0
aa:
	aa = aJ
	goto q
b:
	bZ = G
	goto au
as:
	aC = c
aN:
	if aC == 0 {
		goto aO
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bY != d {
		aC = bY
		goto aN
	}
	G = bU
	goto b
at:
	aA = az + 16
	aB = bV + -1
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	bX = base.B2i32(bW == d)
	if bW == d {
		G = bX
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aP
	}
	G = bX
	goto b
aO:
	dL = m.G14
	G = base.B2i32(d == dL)
	goto b
aM:
	aE = d + 16
	b0 = aD
aQ:
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if c == dM {
		goto aR
	}
	b1 = b0 + -1
	if b1 != 0 {
		aE = aE + 4
		b0 = b1
		goto aQ
	}
	aF = 0
aS:
	B = *(*int32)(unsafe.Add(a, uint32(d+16+aF<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+84))
	if -1 < dO {
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if dP&64 == 0 {
		goto c
	}
	Z = 1
	if c == B {
		H = Z
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aG == 0 {
		goto aT
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if b2 < 1 {
		goto c
	}
	aH = aG + 16
	b3 = b2
aU:
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dQ == B {
		H = Z
		goto d
	}
	b4 = b3 + -1
	if b4 == 0 {
		goto c
	}
	aH = aH + 4
	b3 = b4
	goto aU
aR:
	aJ = 1
	goto aa
d:
	aJ = H
	goto aa
aV:
	H = 0
	goto d
c:
	b6 = aF + 1
	if b6 != aD {
		aF = b6
		goto aS
	}
	goto aV
aT:
	aI = c
aW:
	if aI == 0 {
		goto aX
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if b5 != B {
		aI = b5
		goto aW
	}
	H = Z
	goto d
aX:
	dR = m.G14
	if B == dR {
		H = Z
		goto d
	}
	goto c
av:
	ac = m.G1
	Fn4009(m, ac+95629, 166, ac+2358)
	a = m.M
	Fn4223(m, i, b+84, b+88, b+92)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aK, dW)
	a = m.M
	if J == 0 {
		goto aY
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		k = J
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cf + 1
	k = J
ab:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aZ
	}
	t = 0
	C = k
	cm = -2147483648
	cn = a1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	d2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[65])))
	if u != 0 {
		goto a1
	}
	cw = t
	cx = C
a2:
	v = cw
	w = cx
	ae = 168
	goto v
aY:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a3
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cg, dY)
	a = m.M
	if dZ == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ch = Fn4012(m, aK)
	a = m.M
	if ch == 0 {
		goto U
	}
	k = ch
	goto ab
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	t = aM
	C = aL
	cm = 1
	cn = b + 56
	goto a0
a6:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	cE = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = S
	if ad == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if f == 0 {
		h = K
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		h = K
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		h = K
		goto a
	}
	cL = K
	goto V
a1:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = co + 1
a7:
	K = m.Env.PyObject_Vectorcall(m, C, cn, cm, u)
	a = m.M
	if t == 0 {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto ah
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if K != 0 {
		goto a6
	}
	cv = 0
	cw = cv
	cx = cv
	goto a2
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, cJ, b, c, cK, cL, aC, cM, cN, cO, aD, cP, ag, cQ, E, aE int32
	var aF, cR, cS, cT, ah, u, e, v, w, S, aG, ai, aj, ak, F, f int32
	var aH, aI, aJ, aK, cU, cV, cW, cX, aL, aM, aN, aO, aP, aQ, cY, aR int32
	var cZ, aS, c0, c1, al, aT, aU, c2, am, c3, c4, aV, c5, c6, c7, c8 int32
	var x, aW, aX, aY, aZ, a0, a1, a2, g, c9, da, T, an, a3, a4, a5 int32
	var a6, G, a7, y, a8, a9, h, ba, bb, bc, bd, be, bf, db, bg, dc int32
	var bh, dd, de, l, bi, bj, bk, df, dg, bl, dh, i, di, dj, ao, H int32
	var bm, bn, ap, bo, bp, j, U, V, bq, W, z, br, bs, bt, bu, bv int32
	var bw, dk, I, bx, by, bz, dl, aq, dm, J, bA, bB, dn, do, dp, ar int32
	var n, dq, bC, dr, bD, ds, dt, K, bE, bF, bG, bH, L, as, bI, du int32
	var at, dv, N, bJ, bK, dw, dx, dy, au, k, dz, dA, X, Y, bL, bM int32
	var bN, bO, O, A, bP, bQ, dB, dC, dD, dE, o, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, dF, p, b0, b1, q, dG, b2, b3, b4, B, dH, b5 int32
	var b6, r, b7, b8, b9, Z, dI, s, ca, dJ, aa, av, cb, cc, cd, ce int32
	var P, C, cf, cg, ch, D, ci, cj, ck, cl, cm, cn, co, dK, aw, t int32
	var dL, cp, ax, cq, ay, cr, dM, cs, ct, cu, cv, dN, cw, ab, cx, cy int32
	var dO, dP, az, cz, cA, dQ, dR, d, ac, cB, cC, Q, ad, cD, cE, ae int32
	var cF, cG, aA, dS, cH, af, aB int32
	var cI int64
	R = 0
	cJ = m.G0
	b = cJ - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cK {
	case 0:
		goto R
	case 1:
		goto S
	default:
		aB = R
	}
u:
	m.G0 = b + 32
	return aB
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4408(m, l0)
	a = m.M
	aB = af
	goto u
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	aA = 0
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dS == aA {
		af = aA
		goto e
	}
	cH = m.G1
	Fn4543(m)
	a = m.M
	Fn4395(m, cH+38005, Q, cH+1687)
	a = m.M
	af = aA
	goto e
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		Q = d
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		Q = d
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		Q = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	Q = d
	goto c
b:
	d = 178
	goto a
v:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G43
	if c9 == da {
		goto T
	}
	G = g
	a7 = b + 4
	y = 0
	a8 = -2147483648
U:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	h = Fn4386(m, G, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if y == a9 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto w
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	bf = 176
	if h == be {
		d = bf
		goto a
	}
	db = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[69])))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bh == 0 {
		goto V
	}
	dd = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, h, bg)
	a = m.M
	l = dd
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		d = bf
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = m.G5
	if df == dg {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		i = l
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = dh
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	di = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dj = m.G43
	if di == dj {
		goto Z
	}
	j = 0
	U = b + 4
	V = -2147483648
j:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = Fn4386(m, W, U, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if j == bq {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	bw = 177
	if z == bv {
		d = bw
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = Fn4546(m, z, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if I == 0 {
		d = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		L = I
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by == 0 {
		bG = z
		bH = I
		goto z
	}
	L = I
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	bI = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[70])))
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[71])))
	dv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, du, at, dv)
	a = m.M
	if N == as {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	k = N
ac:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = m.G43
	if dz == dA {
		goto ad
	}
	O = k
	A = 0
	bP = b | 4
	bQ = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[72])))
	if o == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bR + 1
af:
	bS = m.Env.PyObject_Vectorcall(m, O, bP, bQ, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	if A == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bZ
	if bS == bZ {
		goto b
	}
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[73])))
	q = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if q == 0 {
		goto ag
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dG)+136))
	if b2 != 0 {
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		B = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b3 + 1
	B = q
C:
	dH = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[74])))
	r = m.Env.X_PyType_Lookup(m, b5, b6)
	a = m.M
	if r == 0 {
		goto ai
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+136))
	if b8 != 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b9 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = r
	ca = b7
al:
	dJ = m.G43
	if ca == dJ {
		goto am
	}
	P = s
	C = 0
	cf = b + 4
	cg = -2147483648
an:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = Fn4386(m, P, cf, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if C == ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	if D == cm {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = dK
ao:
	t = *(*int32)(unsafe.Add(a, uint32(aw)))
	if t == 0 {
		goto ap
	}
	dL = m.G5
	if t != dL {
		goto aq
	}
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if cp != 0 {
		aw = cp
		goto ao
	}
	ax = 0
	cs = ax
	ct = ax
	cu = ax
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		cw = D
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cv + 1
	dN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = dN
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aB = cw
	goto u
S:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cI
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cI
	if l2 != 0 {
		goto at
	}
	S = 0
	Fn4369(m, S)
	a = m.M
	Fn4369(m, S)
	a = m.M
	Fn4369(m, S)
	a = m.M
	aG = m.G1
	Fn4395(m, aG+37986, 179, aG+1687)
	a = m.M
	Fn4537(m, l1, b+28, b+24, b+20)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if F == S {
		goto p
	}
	f = Fn4431(m, e, F)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto F
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if f == 0 {
		goto p
	}
	cU = m.G31
	if f == cU {
		goto H
	}
	cV = m.G30
	if f == cV {
		goto H
	}
	cW = m.G5
	if f != cW {
		goto au
	}
H:
	cX = m.G31
	al = base.B2i32(f == cX)
av:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if al < 0 {
		goto p
	}
	if al != 0 {
		goto aw
	}
	c2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4424(m, c2, ai, aj, ak)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
p:
	Fn4538(m, l1, u, w, v)
	a = m.M
	goto b
R:
	cL = m.G5
	if l2 == cL {
		goto ax
	}
	aC = 158
	if l2 == 0 {
		d = aC
		goto a
	}
	cM = m.G1
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+34698)
	a = m.M
	d = aC
	goto a
ax:
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[70])))
	ag = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if E == 0 {
		goto ay
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	g = E
	goto v
ay:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto J
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aF, cS)
	a = m.M
	if cT != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = 176
	goto a
J:
	ah = Fn4398(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	if ah != 0 {
		g = ah
		goto v
	}
	d = 176
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
d:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		af = a0
		goto e
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	af = a2
	goto e
aw:
	Fn4369(m, ai)
	a = m.M
	Fn4369(m, aj)
	a = m.M
	Fn4369(m, ak)
	a = m.M
	Fn4538(m, l1, u, w, v)
	a = m.M
	goto d
q:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if x == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
aB:
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+19531)
	a = m.M
	if c4 != 0 {
		goto L
	}
	aV = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, e, aR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		x = aV
		goto q
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		goto L
	}
	c6 = m.G1
	c7 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+56327)
	a = m.M
L:
	x = 0
	goto q
au:
	c1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	al = c1
	goto av
at:
	if u == 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if e == 0 {
		goto d
	}
	cY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[76])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cZ)+64))
	if aS != 0 {
		goto aB
	}
	c0 = m.Env.PyObject_Call(m, e, aR, int32(0))
	a = m.M
	x = c0
	goto q
T:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a3 + 1
aC:
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto M
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	G = T
	a7 = b
	y = an
	a8 = 1
	goto U
V:
	de = m.Env.PyObject_GetAttr(m, h, bg)
	a = m.M
	l = de
	goto W
z:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	L = bH
	goto f
X:
	bz = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[70])))
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[77])))
	dm = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dl, aq, dm)
	a = m.M
	if J == 0 {
		goto aE
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bA + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	n = J
aG:
	dq = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[78])))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bD == 0 {
		goto aH
	}
	ds = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, n, bC)
	a = m.M
	K = ds
aI:
	if K != 0 {
		goto aJ
	}
	Q = 177
	goto c
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	ap = 1
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		j = H
		U = b
		V = ap
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		j = H
		U = b
		V = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = H
	U = b
	V = ap
	goto j
aE:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto N
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bB, do)
	a = m.M
	if dp != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 177
	goto a
N:
	ar = Fn4398(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	if ar != 0 {
		n = ar
		goto aG
	}
	d = 177
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aH:
	dt = m.Env.PyObject_GetAttr(m, n, bC)
	a = m.M
	K = dt
	goto aI
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		L = K
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		L = K
		goto f
	}
	bG = n
	bH = K
	goto z
aa:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto O
	}
	dw = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bK, dx)
	a = m.M
	if dy != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto b
O:
	au = Fn4398(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	if au == 0 {
		goto b
	}
	k = au
	goto ac
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ad:
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	O = Y
	A = X
	bP = b
	bQ = 2
	goto ae
ag:
	dQ = m.G4
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetObject(m, dR, b1)
	a = m.M
	goto b
ah:
	b4 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, q, p, b0)
	a = m.M
	if b4 == 0 {
		goto b
	}
	B = b4
	goto C
n:
	az = 178
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		d = az
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cA
	if cA != 0 {
		d = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = az
	goto a
ai:
	dO = m.G4
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetObject(m, dP, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto n
aj:
	Z = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, r, p, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	if Z == 0 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s = Z
	ca = dI
	goto al
am:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cb + 1
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto Q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	P = aa
	C = av
	cf = b
	cg = 1
	goto an
aq:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cq + 1
aS:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
aT:
	dM = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	cs = dM
	ct = ay
	cu = t
	goto ar
}
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, b, V, ct, W, X, at, Y, au, Z, av, aa, aw, cu, cv, ax int32
	var cw, ay, cx, az, z, cy, ab, cz, ac, cA, I, aA, ad, ae, aB, af int32
	var aC, ag, aD, cB, aE, cC, aF, A, cD, aG, aH, cE, cF, cG, g, ah int32
	var r, e, c, cH, cI, aI, cJ, w, aJ, cK, cL, d, B, aK, aL, cM int32
	var aM, cN, aN, cO, cP, aO, aP, cQ, aQ, aR, cR, ai, cS, C, aS, aT int32
	var cT, cU, cV, aU, i, cW, cX, aj, ak, aV, aW, aX, aY, D, aZ, a0 int32
	var x, a1, a2, a3, a4, a5, a6, l, cY, a7, cZ, a8, c0, c1, a9, ba int32
	var bb, bc, c2, c3, E, F, bd, be, al, am, bf, bg, J, n, K, s int32
	var bh, t, bi, bj, bk, bl, c4, bm, c5, bn, c6, c7, bo, bp, bq, c8 int32
	var br, c9, bs, da, db, dc, dd, bt, de, df, dg, bu, dh, j, di, bv int32
	var dj, bw, dk, dl, bx, by, bz, bA, dm, dn, o, do, dp, an, ao, bB int32
	var bC, bD, bE, bF, G, bG, ap, h, bH, bI, dq, dr, ds, dt, bJ, bK int32
	var bL, bM, du, bN, dv, bO, dw, dx, p, dy, bP, dz, bQ, dA, dB, bR int32
	var bS, bT, dC, dD, bU, bV, u, dE, bW, dF, bX, dG, dH, bY, bZ, b0 int32
	var aq, b1, b2, b3, f, b4, k, v, b5, b6, b7, ar, y, b8, b9, q int32
	var L, ca, cb, N, cc, cd, O, ce, cf, P, cg, ch, as, Q, dI, dJ int32
	var dK, R, ci, cj, S, ck, cl, T, cm, cn, U, co, cp, cq, H int32
	var cr, dL, dM int64
	_, _, _ = cD, cG, dK
	cs = m.G0
	b = cs - 112
	m.G0 = b
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	V = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	dL = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	if l3 == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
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
		goto z
	case 4:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30796
	cD = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto S
	}
	aG = A + 6360
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 3 {
		goto U
	}
	aH = 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, A+124823, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	cq = m.G1
	Fn4395(m, cq+103955, 302, cq+1687)
	a = m.M
	H = 0
f:
	m.G0 = b + 112
	return H
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30796
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Q+124823, b+32)
	a = m.M
	goto h
c:
	ah = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[83])))
	aI = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[84])))
	w = Fn4382(m, cI, b+64, aI, cJ, aI)
	a = m.M
	if w != 0 {
		goto W
	}
	aJ = m.G1
	Fn4395(m, aJ+103955, 308, aJ+1687)
	a = m.M
	q = 0
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		H = q
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		H = q
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		H = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = q
	goto f
v:
	switch l2 + -3 {
	case 0:
		ad = 0
		goto A
	case 1:
		goto X
	default:
		goto R
	}
w:
	cu = m.G1
	cv = Fn4519(m, l3, l1+l2<<2, b+64, b+96, l2, W, cu+104311)
	a = m.M
	if cv < 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		z = ax
		goto Y
	}
	cw = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ay {
		goto Z
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay + 1
Z:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	z = az
Y:
	if 2 < uint32(l2) {
		g = z
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cy != 0 {
		goto aa
	}
	as = l2
	goto l
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	goto w
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	goto x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	goto y
Q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto z
aa:
	ab = l2 + 1
	if ab == 3 {
		g = z
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+96+ab<<2)))
	if cz == 0 {
		as = ab
		goto l
	}
	ac = l2 + 2
	if ac == 3 {
		g = z
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+96+ac<<2)))
	if cA == 0 {
		as = ac
		goto l
	}
	g = z
	goto c
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ad != 0 {
		g = ad
		goto c
	}
	cB = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aE {
		goto ai
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	g = aF
	goto c
X:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	ad = I
	goto A
S:
	aG = A + 7330
	goto T
U:
	aH = 3
	goto V
W:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[82])))
	d = Fn4383(m, w, cL)
	a = m.M
	if d != 0 {
		goto ak
	}
	k = w
	v = 308
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	b7 = m.G1
	Fn4395(m, b7+103955, v, b7+1687)
	a = m.M
	ar = 0
	if d == ar {
		q = ar
		goto g
	}
	y = ar
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		q = y
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		q = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = y
	goto g
ak:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	if B == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[85])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if aN == 0 {
		goto al
	}
	cO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, e)
	a = m.M
	aO = cO
am:
	aP = 0
	if aP <= aO {
		goto an
	}
	f = 310
a:
	b4 = m.G1
	Fn4395(m, b4+103955, f, b4+1687)
	a = m.M
	y = aP
	goto p
al:
	cP = m.Env.PyObject_SetAttr(m, c, aM, e)
	a = m.M
	aO = cP
	goto am
an:
	cQ = m.G5
	if g == cQ {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		l = g
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	l = g
D:
	cY = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if a8 == 0 {
		goto ap
	}
	c0 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, l)
	a = m.M
	a9 = c0
aq:
	if 0 <= a9 {
		goto ar
	}
	k = l
	v = 311
	goto d
ao:
	aR = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[70])))
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[86])))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ai, cS)
	a = m.M
	if C == 0 {
		goto as
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		i = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
	i = C
E:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = m.G43
	if cW == cX {
		goto at
	}
	D = i
	aZ = b + 68
	a0 = -2147483648
	x = 0
au:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a2 = Fn4386(m, D, aZ, a0)
	a = m.M
	if x == a1 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if a2 != 0 {
		l = a2
		goto D
	}
	f = 311
	goto a
as:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto G
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, aT, cU)
	a = m.M
	if cV != 0 {
		goto av
	}
	f = 311
	goto a
G:
	aU = Fn4398(m, ai)
	a = m.M
	if aU != 0 {
		i = aU
		goto E
	}
	f = 311
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
at:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	D = aj
	aZ = b + 64
	a0 = 1
	x = ak
	goto au
ap:
	c1 = m.Env.PyObject_SetAttr(m, c, a7, l)
	a = m.M
	a9 = c1
	goto aq
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = m.G43
	if c2 == c3 {
		goto az
	}
	J = b + 68
	n = 0
	K = -2147483648
	s = d
s:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	t = Fn4386(m, s, J, K)
	a = m.M
	if n == bh {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if t != 0 {
		goto aA
	}
	f = 312
	goto a
az:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
aB:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
aC:
	al = 1
	am = b + 64
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		J = am
		n = F
		K = al
		s = E
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		J = am
		n = F
		K = al
		s = E
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = am
	n = F
	K = al
	s = E
	goto s
aA:
	c4 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[88])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bn == 0 {
		goto aD
	}
	c6 = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, t)
	a = m.M
	bo = c6
aE:
	if 0 <= bo {
		goto aF
	}
	k = t
	v = 312
	goto d
aD:
	c7 = m.Env.PyObject_SetAttr(m, c, bm, t)
	a = m.M
	bo = c7
	goto aE
aF:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	c8 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[89])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bs == 0 {
		goto aG
	}
	da = m.G5
	db = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, da)
	a = m.M
	bt = db
aH:
	if 0 <= bt {
		goto aI
	}
	f = 313
	goto a
aG:
	dc = m.G5
	dd = m.Env.PyObject_SetAttr(m, c, br, dc)
	a = m.M
	bt = dd
	goto aH
aI:
	de = m.G5
	if r == de {
		goto aJ
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dg = m.G17
	if df != dg {
		goto aK
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		j = r
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bu + 1
	j = r
L:
	if j != 0 {
		goto aL
	}
	f = 316
	goto a
b:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		y = b1
		goto p
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	y = b3
	goto p
u:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
aJ:
	bA = 317
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[90])))
	o = Fn4384(m, dn)
	a = m.M
	if o == 0 {
		f = bA
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dp = m.G43
	if do == dp {
		goto aM
	}
	bF = b + 68
	G = o
	bG = -2147483647
	ap = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	h = Fn4386(m, G, bF, bG)
	a = m.M
	Fn4369(m, ap)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if h == 0 {
		f = bA
		goto a
	}
	dq = m.G31
	if h == dq {
		goto N
	}
	dr = m.G30
	if h == dr {
		goto N
	}
	ds = m.G5
	if h != ds {
		goto aO
	}
N:
	dt = m.G31
	bK = base.B2i32(h == dt)
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	if bK == 0 {
		goto aQ
	}
	du = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[91])))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bO == 0 {
		goto aR
	}
	dw = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, bN)
	a = m.M
	p = dw
aS:
	if p != 0 {
		goto aT
	}
	f = 318
	goto a
aK:
	dh = m.Env.PyObject_Str(m, r)
	a = m.M
	j = dh
	goto L
aL:
	di = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bw == 0 {
		goto aU
	}
	dk = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, j)
	a = m.M
	bx = dk
aV:
	if 0 <= bx {
		goto aW
	}
	k = j
	v = 316
	goto d
aU:
	dl = m.Env.PyObject_SetAttr(m, c, bv, j)
	a = m.M
	bx = dl
	goto aV
aW:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz == 0 {
		aq = j
		goto u
	}
	goto b
aM:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bC + 1
aY:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bF = b + 64
	G = an
	bG = 2
	ap = ao
	goto aN
aO:
	bJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aP
	}
	k = h
	v = 317
	goto d
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G17
	if dC != dD {
		goto aZ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
a0:
	u = e
a1:
	dE = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[92])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dF)+76))
	if bX == 0 {
		goto a2
	}
	dG = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, u)
	a = m.M
	bY = dG
a3:
	if 0 <= bY {
		goto a4
	}
	k = u
	v = 320
	goto d
aR:
	dx = m.Env.PyObject_GetAttr(m, e, bN)
	a = m.M
	p = dx
	goto aS
aT:
	dy = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[92])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if bQ == 0 {
		goto a5
	}
	dA = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, p)
	a = m.M
	bR = dA
a6:
	if 0 <= bR {
		goto a7
	}
	k = p
	v = 318
	goto d
a5:
	dB = m.Env.PyObject_SetAttr(m, c, bP, p)
	a = m.M
	bR = dB
	goto a6
a7:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT == 0 {
		aq = p
		goto u
	}
	goto b
aZ:
	bV = m.Env.PyObject_Str(m, e)
	a = m.M
	if bV != 0 {
		u = bV
		goto a1
	}
	f = 320
	goto a
a2:
	dH = m.Env.PyObject_SetAttr(m, c, bW, u)
	a = m.M
	bY = dH
	goto a3
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto b
	}
	aq = u
	goto u
}
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cf, b, cg, Y, Z, al, ch, ci, D, R, cj, ck, cl, S, am int32
	var e, cm, an, cn, ao, co, T, cp, cq, cr, ap, aq, cs, f, ar, as int32
	var at, ct, cu, j, au, aa, av, aw, ax, cv, cw, cx, cy, ay, az, aA int32
	var aB, aC, cz, U, cA, aD, cB, cC, p, cD, aE, cE, aF, cF, cG, g int32
	var ab, aG, aH, cH, cI, cJ, cK, aI, cL, aJ, cM, cN, E, aK, aL, cO int32
	var cP, aM, cQ, aN, cR, cS, k, aO, cT, ac, cU, H, aP, aQ, cV, cW int32
	var cX, aR, aS, cY, ad, cZ, I, aT, aU, c0, c1, c2, aV, q, c3, aW int32
	var c4, aX, c5, c6, r, aY, aZ, c7, a0, c8, a1, c9, da, J, a2, a3 int32
	var s, db, dc, ae, af, a4, a5, a6, a7, K, a8, F, a9, ba, G, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, dd, V, de, l, bl, bm, df int32
	var dg, dh, bn, bo, bp, di, dj, dk, bq, t, dl, br, dm, bs, dn, do int32
	var u, bt, bu, dp, bv, dq, bw, dr, ds, L, bx, by, v, dt, bz, du int32
	var bA, dv, dw, w, bB, bC, dx, bD, dy, bE, dz, dA, N, bF, bG, ag int32
	var ah, bH, bI, bJ, bK, dB, W, dC, n, bL, bM, dD, dE, dF, bN, bO int32
	var bP, dG, dH, dI, bQ, x, dJ, bR, dK, bS, dL, dM, y, bT, bU, dN int32
	var bV, dO, bW, dP, dQ, O, bX, bY, z, dR, bZ, dS, b0, dT, dU, A int32
	var b1, b2, dV, b3, dW, b4, dX, dY, P, b5, b6, o, B, C, b7, b8 int32
	var ai, aj, h, i, b9, ca, c, cb, d, X, cc, cd, ce, Q int32
	var dZ int64
	_, _ = cl, cr
	ak = 0
	cf = m.G0
	b = cf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	cg = m.G1
	dZ = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	if l3 == ak {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 20596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 125401
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, T+124823, b)
	a = m.M
e:
	ce = m.G1
	Fn4395(m, ce+20566, 358, ce+1687)
	a = m.M
	Q = 0
f:
	m.G0 = b + 64
	return Q
n:
	ar = 371
	if f == 0 {
		c = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
T:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto g
	}
	aa = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		aw = aa
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto g
	}
	aw = av
U:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if j == 0 {
		c = ar
		goto a
	}
	cv = m.G31
	if j == cv {
		goto o
	}
	cw = m.G30
	if j == cw {
		goto o
	}
	cx = m.G5
	if j != cx {
		goto V
	}
o:
	cy = m.G31
	aA = base.B2i32(j == cy)
W:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aA != 0 {
		goto X
	}
	cA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[87])))
	if U == 0 {
		goto Y
	}
	cB = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	p = cB
Z:
	if p != 0 {
		goto aa
	}
	c = 372
a:
	cb = m.G1
	Fn4395(m, cb+20566, c, cb+1687)
	a = m.M
	d = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		Q = d
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		Q = d
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		Q = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Q = d
	goto f
ab:
	cs = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	f = cs
	goto n
ac:
	if D == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
h:
	cm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[88])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if ao == 0 {
		goto ab
	}
	co = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	f = co
	goto n
l:
	if l2 != 1 {
		goto S
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	e = S
	goto h
m:
	ch = m.G1
	ci = Fn4519(m, l3, l1+l2<<2, b+56, b+52, l2, Y, ch+20596)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ci < 0 {
		goto ac
	}
	if l2 != 0 {
		e = D
		goto h
	}
	if D != 0 {
		e = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 20596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 125401
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, R+124823, b+32)
	a = m.M
	goto e
R:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto m
c:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		c = i
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = i
	goto a
q:
	if ai == 0 {
		c = aj
		goto a
	}
	h = ai
	i = aj
	goto c
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ai = B
	aj = C
	goto q
V:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ay <= az {
		aA = az
		goto W
	}
	o = j
	B = ay
	C = 371
	goto d
s:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto t
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[70])))
	W = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[95])))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, dB, W, dC)
	a = m.M
	if bH == 0 {
		goto af
	}
	if n == 0 {
		goto ag
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		z = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bL + 1
	z = n
u:
	dR = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[96])))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b0 == 0 {
		goto ah
	}
	dT = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, z, bZ)
	a = m.M
	A = dT
ai:
	if A != 0 {
		goto aj
	}
	h = z
	i = 373
	goto c
X:
	cL = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[89])))
	if U == 0 {
		goto ak
	}
	cM = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	E = cM
al:
	if E != 0 {
		goto am
	}
	c = 376
	goto a
Y:
	cC = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	p = cC
	goto Z
aa:
	cD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[97])))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aF == 0 {
		goto an
	}
	cF = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, p, aE)
	a = m.M
	g = cF
ao:
	ab = 0
	if g != 0 {
		goto ap
	}
	o = p
	B = ab
	C = 372
	goto d
an:
	cG = m.Env.PyObject_GetAttr(m, p, aE)
	a = m.M
	g = cG
	goto ao
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	cH = m.G31
	if g == cH {
		goto w
	}
	cI = m.G30
	if g == cI {
		goto w
	}
	cJ = m.G5
	if g != cJ {
		goto aq
	}
w:
	cK = m.G31
	bH = base.B2i32(g == cK)
	goto s
aq:
	aI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aI {
		bH = aI
		goto s
	}
	ai = g
	aj = 372
	goto q
ak:
	cN = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	E = cN
	goto al
am:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	cO = m.G5
	if E == cO {
		goto ar
	}
	cP = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aN == 0 {
		goto as
	}
	cR = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	k = cR
at:
	if k != 0 {
		goto au
	}
	c = 377
	goto a
i:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto b
j:
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dc = m.G43
	if db == dc {
		goto av
	}
	K = s
	a8 = b + 60
	F = 0
	a9 = -2147483648
aw:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = Fn4386(m, K, a8, a9)
	a = m.M
	if F == ba {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if G != 0 {
		goto ax
	}
	h = k
	i = 377
	goto c
ar:
	aS = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[70])))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ad, cZ)
	a = m.M
	if I == 0 {
		goto ay
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		q = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
	q = I
z:
	c3 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[96])))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aX == 0 {
		goto az
	}
	c5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, q, aW)
	a = m.M
	r = c5
aA:
	if r != 0 {
		goto aB
	}
	o = q
	B = 0
	C = 382
	goto d
as:
	cS = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	k = cS
	goto at
au:
	aO = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70])))
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[98])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ac, cU)
	a = m.M
	if H == 0 {
		goto aC
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		s = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + 1
	s = H
	goto j
aC:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto A
	}
	cV = m.G11
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aQ, cW)
	a = m.M
	if cX != 0 {
		goto aD
	}
	h = k
	i = 377
	goto c
A:
	aR = Fn4398(m, ac)
	a = m.M
	if aR != 0 {
		s = aR
		goto j
	}
	h = k
	i = 377
	goto c
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ay:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto B
	}
	c0 = m.G11
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aU, c1)
	a = m.M
	if c2 != 0 {
		goto aE
	}
	c = 382
	goto a
B:
	aV = Fn4398(m, ad)
	a = m.M
	if aV != 0 {
		q = aV
		goto z
	}
	c = 382
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
az:
	c6 = m.Env.PyObject_GetAttr(m, q, aW)
	a = m.M
	r = c6
	goto aA
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	c7 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[99])))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a1 == 0 {
		goto aF
	}
	c9 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, r, a0)
	a = m.M
	J = c9
aG:
	if J != 0 {
		goto aH
	}
	h = r
	i = 382
	goto c
aF:
	da = m.Env.PyObject_GetAttr(m, r, a0)
	a = m.M
	J = da
	goto aG
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		d = J
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		d = J
		goto b
	}
	ag = J
	ah = r
	goto i
av:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	K = ae
	a8 = b + 56
	F = af
	a9 = 1
	goto aw
ax:
	bf = m.Env.PyObject_IsInstance(m, k, G)
	a = m.M
	if bf == -1 {
		o = G
		B = k
		C = 377
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bk = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[70])))
	V = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[95])))
	de = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, dd, V, de)
	a = m.M
	if bf == 0 {
		goto aK
	}
	if l == 0 {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		v = l
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
	v = l
G:
	dt = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[96])))
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bA == 0 {
		goto aM
	}
	dv = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, v, bz)
	a = m.M
	w = dv
aN:
	if w != 0 {
		goto aO
	}
	o = v
	B = 0
	C = 378
	goto d
aK:
	if l == 0 {
		goto aP
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		t = l
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
	t = l
H:
	dl = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[96])))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bs == 0 {
		goto aQ
	}
	dn = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, t, br)
	a = m.M
	u = dn
aR:
	if u != 0 {
		goto aS
	}
	o = t
	B = 0
	C = 380
	goto d
aL:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto I
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bm, dg)
	a = m.M
	if dh != 0 {
		goto aT
	}
	c = 378
	goto a
I:
	bn = Fn4398(m, V)
	a = m.M
	if bn != 0 {
		v = bn
		goto G
	}
	c = 378
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aP:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto J
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bp, dj)
	a = m.M
	if dk != 0 {
		goto aU
	}
	c = 380
	goto a
J:
	bq = Fn4398(m, V)
	a = m.M
	if bq != 0 {
		t = bq
		goto H
	}
	c = 380
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aQ:
	do = m.Env.PyObject_GetAttr(m, t, br)
	a = m.M
	u = do
	goto aR
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dp = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[100])))
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bw == 0 {
		goto aV
	}
	dr = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, u, bv)
	a = m.M
	L = dr
aW:
	if L != 0 {
		goto aX
	}
	h = u
	i = 380
	goto c
aV:
	ds = m.Env.PyObject_GetAttr(m, u, bv)
	a = m.M
	L = ds
	goto aW
aX:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		d = L
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by == 0 {
		ag = L
		ah = u
		goto i
	}
	d = L
	goto b
aM:
	dw = m.Env.PyObject_GetAttr(m, v, bz)
	a = m.M
	w = dw
	goto aN
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	dx = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[101])))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bE == 0 {
		goto aY
	}
	dz = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, w, bD)
	a = m.M
	N = dz
aZ:
	if N != 0 {
		goto a0
	}
	h = w
	i = 378
	goto c
aY:
	dA = m.Env.PyObject_GetAttr(m, w, bD)
	a = m.M
	N = dA
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		d = N
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		d = N
		goto b
	}
	ag = N
	ah = w
	goto i
af:
	if n == 0 {
		goto a1
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		x = n
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
	x = n
M:
	dJ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[96])))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bS == 0 {
		goto a2
	}
	dL = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, x, bR)
	a = m.M
	y = dL
a3:
	if y != 0 {
		goto a4
	}
	h = x
	i = 375
	goto c
ag:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto N
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bM, dE)
	a = m.M
	if dF != 0 {
		goto a5
	}
	c = 373
	goto a
N:
	bN = Fn4398(m, W)
	a = m.M
	if bN != 0 {
		z = bN
		goto u
	}
	c = 373
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
a1:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto O
	}
	dG = m.G11
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bP, dH)
	a = m.M
	if dI != 0 {
		goto a6
	}
	c = 375
	goto a
O:
	bQ = Fn4398(m, W)
	a = m.M
	if bQ != 0 {
		x = bQ
		goto M
	}
	c = 375
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a2:
	dM = m.Env.PyObject_GetAttr(m, x, bR)
	a = m.M
	y = dM
	goto a3
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	dN = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[102])))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bW == 0 {
		goto a7
	}
	dP = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, y, bV)
	a = m.M
	O = dP
a8:
	if O != 0 {
		goto a9
	}
	o = y
	B = ab
	C = 375
	goto d
a7:
	dQ = m.Env.PyObject_GetAttr(m, y, bV)
	a = m.M
	O = dQ
	goto a8
a9:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		d = O
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		d = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = O
	goto b
ah:
	dU = m.Env.PyObject_GetAttr(m, z, bZ)
	a = m.M
	A = dU
	goto ai
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	dV = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[103])))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b4 == 0 {
		goto ba
	}
	dX = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, A, b3)
	a = m.M
	P = dX
bb:
	if P != 0 {
		goto bc
	}
	o = A
	B = ab
	C = 373
	goto d
ba:
	dY = m.Env.PyObject_GetAttr(m, A, b3)
	a = m.M
	P = dY
	goto bb
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		d = P
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		d = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = P
	goto b
}
func Fn9621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cd, b, ai, aj, l, ak, U, V, al, W, am, an, ao, ce, ap int32
	var cf, aq, cg, ar, ch, as, B, at, X, Y, au, ci, av, aw, Z, s int32
	var t, cj, ck, cl, cm, ax, aa, ay, ab, az, cn, aA, co, aB, C, d int32
	var aC, aD, aE, cp, cq, D, aF, aG, E, cr, cs, ct, aH, aI, cu, aJ int32
	var cv, aK, cw, cx, f, cy, cz, cA, cB, aL, aM, aN, aO, aP, aQ, aR int32
	var cC, cD, F, aS, aT, aU, aV, aW, cE, ac, cF, x, aX, aY, cG, cH int32
	var cI, aZ, i, cJ, a0, cK, a1, cL, cM, j, G, a2, cN, cO, ad, ae int32
	var a3, a4, a5, a6, u, a7, y, a8, a9, c, ba, bb, bc, bd, cP, be int32
	var cQ, bf, cR, cS, e, cT, cU, bg, H, bh, cV, cW, cX, cY, I, bi int32
	var bj, bk, bl, cZ, bm, c0, bn, c1, c2, g, c3, c4, c5, c6, bo, bp int32
	var bq, br, bs, bt, c7, bu, c8, bv, c9, da, o, db, bw, bx, dc, by int32
	var dd, bz, de, df, h, dg, dh, di, dj, bA, bB, bC, bD, dk, bE, dl int32
	var bF, dm, dn, p, do, bG, bH, bI, bJ, dp, dq, J, bK, bL, bM, bN int32
	var bO, bP, v, bQ, k, n, q, bR, bS, bT, af, dr, ag, ah, K, bU int32
	var w, bV, r, L, bW, bX, N, bY, bZ, O, b0, b1, b2, b3, z, P int32
	var ds, dt, du, Q, b4, b5, R, b6, b7, S, b8, b9, ca, cb, cc, A int32
	var dv, dw int64
	_, _ = ct, du
	T = 0
	cd = m.G0
	b = cd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = 2
	if ai < l2 {
		goto T
	}
	aj = ai
U:
	l = m.Env.PyTuple_FromArray(m, l1+8, aj+-2)
	a = m.M
	if l == 0 {
		A = T
		goto e
	}
	ak = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	if l3 == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto u
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
W:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
V:
	an = 2
	if l2 < an {
		goto Z
	}
	ao = an
aa:
	ce = m.G1
	ap = 0
	cf = Fn9492(m, l3, l1+l2<<2, b+80, 0, b+64, ao, U, ce+83266, ap)
	a = m.M
	if cf < ap {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		B = aq
		goto ab
	}
	cg = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ar {
		goto ac
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = ar + 1
ac:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	B = as
ab:
	if 1 < l2 {
		C = B
		goto f
	}
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto ad
	}
	X = b + 64 + l2<<2
	Y = l2
	au = at
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if ci == 0 {
		z = Y
		goto g
	}
	av = Y + 1
	aw = au + -1
	if aw != 0 {
		X = X + 4
		Y = av
		au = aw
		goto ae
	}
	Z = av
ad:
	if uint32(l2+1) < 3 {
		C = B
		goto f
	}
	s = b + 64 + Z<<2
	t = Z
af:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if cj == 0 {
		z = t
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ck != 0 {
		goto ag
	}
	z = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 83266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30796
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, P+124823, b+32)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cc = m.G1
	Fn9193(m, cc+83232, 875, cc+967)
	a = m.M
	A = T
e:
	m.G0 = b + 112
	return A
T:
	aj = l2
	goto U
ah:
	z = t + 2
	goto g
ai:
	z = t + 3
	goto g
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= b2 {
		A = r
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		A = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = r
	goto e
r:
	r = 0
	goto d
b:
	bV = m.G1
	Fn9193(m, bV+83232, w, bV+967)
	a = m.M
	goto r
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	cu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[106])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aK == 0 {
		goto ak
	}
	cw = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	f = cw
al:
	if f != 0 {
		goto am
	}
	w = 878
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 83266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 30796
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+124823, b)
	a = m.M
	goto h
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if D != 0 {
		goto aj
	}
	w = 877
	goto b
t:
	if l2 < 2 {
		goto an
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	cn = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aA {
		goto ar
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aA + 1
ar:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	C = aB
	goto f
Z:
	ao = l2
	goto aa
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cl == 0 {
		goto ah
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cm == 0 {
		goto ai
	}
	ax = t + 4
	if ax != 2 {
		s = s + 16
		t = ax
		goto af
	}
	C = B
	goto f
ak:
	cx = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	f = cx
	goto al
am:
	cy = m.G31
	if f == cy {
		goto y
	}
	cz = m.G30
	if f == cz {
		goto y
	}
	cA = m.G5
	if f != cA {
		goto as
	}
y:
	cB = m.G31
	aN = base.B2i32(f == cB)
at:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aN == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	F = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if F != 0 {
		goto av
	}
	w = 879
	goto b
B:
	if 1073741823 < ag {
		r = K
		goto d
	}
	bU = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bU
	if bU != 0 {
		r = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	r = K
	goto d
C:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = dr
	ah = af
	K = 0
	goto B
a:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bT = m.G1
	Fn9193(m, bT+83232, q, bT+967)
	a = m.M
	if n == 0 {
		goto r
	}
	af = n
	goto C
as:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aL <= aM {
		aN = aM
		goto at
	}
	k = f
	n = aL
	q = 878
	goto a
i:
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[110])))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ac, cF)
	a = m.M
	if x == 0 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
	i = x
E:
	cJ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[112])))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a1 == 0 {
		goto ax
	}
	cL = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	j = cL
ay:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto az
	}
	if 1073741823 < G {
		goto F
	}
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	cN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cO = m.G43
	if cN == cO {
		goto aA
	}
	u = 0
	a7 = b + 80 | 4
	y = j
	a8 = -2147483644
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	a9 = 0
	c = Fn9203(m, y, a7, a8, a9)
	a = m.M
	if u == a9 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if c != 0 {
		goto aC
	}
	w = 880
	goto b
av:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto i
aw:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto H
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aY, cH)
	a = m.M
	if cI != 0 {
		goto aD
	}
	w = 880
	goto b
H:
	aZ = Fn9213(m, ac)
	a = m.M
	if aZ != 0 {
		i = aZ
		goto E
	}
	w = 880
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ax:
	cM = m.Env.PyObject_GetAttr(m, i, a0)
	a = m.M
	j = cM
	goto ay
c:
	bQ = m.G1
	Fn9193(m, bQ+83232, v, bQ+967)
	a = m.M
	af = c
	goto C
I:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if br == 0 {
		goto j
	}
	c7 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[113])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bv == 0 {
		goto aE
	}
	c9 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	o = c9
aF:
	if o != 0 {
		goto aG
	}
	v = 883
	goto c
az:
	if 1073741823 < G {
		goto K
	}
	bp = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bq = m.G1
	Fn9193(m, bq+83232, 880, bq+967)
	a = m.M
	goto r
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4 + 1
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	u = ae
	a7 = b + 80
	y = ad
	a8 = 5
	goto aB
aC:
	cP = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[114])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bf == 0 {
		goto aJ
	}
	cR = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	e = cR
aK:
	if e != 0 {
		goto aL
	}
	v = 881
	goto c
aJ:
	cS = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	e = cS
	goto aK
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G20
	if cT != cU {
		goto aM
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bg <= H {
		goto M
	}
	if H <= bg>>1 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H + 1
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+H<<2))) = c
k:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	cZ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[113])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bn == 0 {
		goto aO
	}
	c1 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	g = c1
aP:
	if g != 0 {
		goto aQ
	}
	v = 882
	goto c
aM:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	I = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483646), int32(0))
	a = m.M
	if I != 0 {
		goto aR
	}
	k = e
	n = c
	q = 881
	goto a
M:
	cW = m.Env.PyList_Append(m, e, c)
	a = m.M
	if 0 <= cW {
		goto k
	}
	k = e
	n = c
	q = 881
	goto a
aR:
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto k
aO:
	c2 = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	g = c2
	goto aP
aQ:
	c3 = m.G31
	if g == c3 {
		goto O
	}
	c4 = m.G30
	if g == c4 {
		goto O
	}
	c5 = m.G5
	if g != c5 {
		goto aS
	}
O:
	c6 = m.G31
	br = base.B2i32(g == c6)
	goto I
aS:
	bo = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bo {
		br = bo
		goto I
	}
	k = g
	n = c
	q = 882
	goto a
j:
	dc = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[113])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bz == 0 {
		goto aT
	}
	de = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	h = de
aU:
	if h != 0 {
		goto aV
	}
	v = 884
	goto c
aE:
	da = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	o = da
	goto aF
aG:
	db = Fn9572(m, o)
	a = m.M
	if !(0 <= db) {
		k = o
		n = c
		q = 883
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto j
aT:
	df = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	h = df
	goto aU
aV:
	dg = m.G31
	if h == dg {
		goto P
	}
	dh = m.G30
	if h == dh {
		goto P
	}
	di = m.G5
	if h != di {
		goto aW
	}
P:
	dj = m.G31
	bB = base.B2i32(h == dj)
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if bB == 0 {
		goto l
	}
	dk = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[113])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bF == 0 {
		goto aY
	}
	dm = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	p = dm
aZ:
	if p != 0 {
		goto a0
	}
	v = 885
	goto c
aW:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto aX
	}
	k = h
	n = c
	q = 884
	goto a
l:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
a1:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	J = m.Env.PyObject_VectorcallMethod(m, dq, b+80, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if J != 0 {
		goto a2
	}
	v = 886
	goto c
aY:
	dn = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	p = dn
	goto aZ
a0:
	do = Fn9572(m, p)
	a = m.M
	if !(0 <= do) {
		k = p
		n = c
		q = 885
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto l
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bO <= 1073741823) {
		r = c
		goto d
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	ag = bP
	ah = c
	K = c
	goto B
}
func Fn9805(m *base.Module) int32 {
	a := m.M
	var aO, b, T, c, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, U, V, O, a4, a5, a6, a7, W, X, P, a8, a9 int32
	var ba, bb, Y, Z, Q, bc, bd, be, bf, aa, n, bg, bh, bi, bj, bk int32
	var bl, ab, z, bm, bn, bo, bp, bq, ac, d, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, ad, g, bG, bH, bI, bJ, bK int32
	var bL, bM, ae, f, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, af, o int32
	var bX, bY, bZ, b0, b1, b2, ag, A, b3, b4, b5, b6, b7, ah, B, b8 int32
	var b9, ca, cb, cc, ai, p, cd, ce, cf, cg, ch, ci, aj, q, cj, ck int32
	var cl, cm, cn, co, ak, C, cp, cq, cr, cs, ct, al, D, cu, cv, cw int32
	var cx, cy, am, r, cz, cA, cB, cC, cD, cE, an, E, cF, cG, cH, cI int32
	var cJ, ao, s, cK, cL, cM, cN, cO, cP, ap, F, cQ, cR, cS, cT, cU int32
	var aq, G, cV, cW, cX, cY, cZ, ar, t, c0, c1, c2, c3, c4, c5, as int32
	var H, c6, c7, c8, c9, da, at, I, db, dc, dd, de, df, au, h, dg int32
	var dh, di, dj, dk, dl, dm, av, i, dn, do, dp, dq, dr, ds, dt, aw int32
	var j, du, dv, dw, dx, dy, dz, dA, ax, k, dB, dC, dD, dE, dF, dG int32
	var dH, ay, u, dI, az, dJ, dK, dL, dM, aA, v, dN, dO, dP, dQ, dR int32
	var dS, aB, l, dT, dU, dV, dW, dX, dY, dZ, aC, w, d0, d1, d2, d3 int32
	var d4, d5, aD, J, d6, d7, d8, d9, ea, aE, x, eb, ec, ed, ee, ef int32
	var eg, aF, K, eh, ei, ej, ek, el, aG, L, em, en, eo, ep, eq, aH int32
	var y, er, es, et, eu, ev, ew, aI, aJ, aK, R, aL, S, aM, aN, N int32
	var ex, ey, ez int64
	aO = m.G0
	b = aO - 224
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		N = T
		goto b
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	U = Fn9823(m, b+156, b+160, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = U
	if U == 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	O = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	W = Fn9823(m, b+152, b+160, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136]))) = W
	if W == V {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	P = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	Y = Fn9823(m, b+148, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139]))) = Y
	if Y == X {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	Q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	be = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[134])))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	aa = Fn9823(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[141]))) = aa
	if aa == Z {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	ab = Fn9823(m, b+140, b+160, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	ac = Fn9823(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	ex = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ex
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	ad = Fn9823(m, b+132, b+160, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = ad
	if ad == 0 {
		goto a
	}
	g = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ey
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	ae = Fn9823(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	ez = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ez
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	af = Fn9823(m, b+124, b+160, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	ag = Fn9823(m, b+120, b+160, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175]))) = ag
	if ag == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	ah = Fn9823(m, b+116, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	ai = Fn9823(m, b+112, b+160, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	aj = Fn9823(m, b+108, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	ak = Fn9823(m, b+104, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191]))) = ak
	if ak == 0 {
		goto a
	}
	C = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	al = Fn9823(m, b+100, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	am = Fn9823(m, b+96, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	an = Fn9823(m, b+92, b+160, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	ao = Fn9823(m, b+88, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[206]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	ap = Fn9823(m, b+84, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	cU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	aq = Fn9823(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	ar = Fn9823(m, b+76, b+160, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	as = Fn9823(m, b+72, b+160, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	da = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[224])))
	at = Fn9823(m, b+68, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[225]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[217])))
	df = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[224])))
	au = Fn9823(m, b+64, b+160, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227]))) = au
	if au == 0 {
		goto a
	}
	h = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	av = Fn9823(m, b+60, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232]))) = av
	if av == 0 {
		goto a
	}
	i = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	aw = Fn9823(m, b+56, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236]))) = aw
	if aw == 0 {
		goto a
	}
	j = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	ax = Fn9823(m, b+52, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240]))) = ax
	if ax == 0 {
		goto a
	}
	k = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	ay = Fn9823(m, b+48, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[247])))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248])))
	aA = Fn9823(m, b+44, b+160, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249]))) = aA
	if aA == 0 {
		goto a
	}
	v = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[251])))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[252])))
	aB = Fn9823(m, b+40, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[253]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	aC = Fn9823(m, b+36, b+160, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256]))) = aC
	if aC == 0 {
		goto a
	}
	w = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	aD = Fn9823(m, b+32, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[261]))) = aD
	if aD == 0 {
		goto a
	}
	J = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[165])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	aE = Fn9823(m, b+28, b+160, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[264]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267])))
	aF = Fn9823(m, b+24, b+160, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268]))) = aF
	if aF == 0 {
		goto a
	}
	K = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[270])))
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[271])))
	aG = Fn9823(m, b+20, b+160, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[272]))) = aG
	if aG == 0 {
		goto a
	}
	L = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[129])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[275])))
	aH = Fn9823(m, b+16, b+160, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[276]))) = aH
	if aH == 0 {
		goto a
	}
	y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[278])))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[279])))
	aI = Fn9823(m, b+12, b+160, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[280]))) = aI
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		N = 0
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	R = 0
	if aK == R {
		aN = R
		goto c
	}
	N = R
b:
	m.G0 = b + 224
	return N
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aN
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		N = T
		goto b
	}
	S = -1
	aM = aL + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		N = S
		goto b
	}
	aN = S
	goto c
}
func Fn10541(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, e, cE, aM, cF, cG, cH, aN, aO, O, ae, aP, aQ, aR, aS, aT int32
	var aU, af, cI, cJ, cK, cL, ag, aV, ah, aW, cM, aX, ai, cN, aY, cO int32
	var aZ, a0, a1, a2, aj, a3, a4, ak, a5, cP, a6, cQ, P, al, a7, cR int32
	var a8, a9, ba, bb, cS, bc, g, h, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, am, dv int32
	var dw, dx, dy, an, dz, dA, bd, dB, dC, be, dD, Q, n, bf, dE, bg int32
	var R, bh, bi, D, bj, bk, S, dF, bl, T, bm, bn, s, E, ao, bo int32
	var ap, bp, dG, aq, ar, y, bq, dH, dI, dJ, as, br, bs, bt, bu, o int32
	var p, dK, dL, j, dM, bv, dN, bw, dO, dP, k, U, bx, dQ, dR, F int32
	var z, by, bz, bA, bB, bC, dS, dT, dU, bD, bE, A, bF, dV, dW, dX int32
	var bG, bH, bI, bJ, bK, G, H, at, bL, bM, bN, c, b, dY, dZ, d0 int32
	var d1, d2, I, J, d3, V, bO, d4, W, au, K, av, aw, ax, d5, d6 int32
	var d7, d8, d9, bP, bQ, ay, bR, ea, X, bS, l, az, t, bT, i, bU int32
	var bV, aA, bW, bX, bY, bZ, b0, b1, eb, ec, b2, b3, b4, B, d, C int32
	var Y, b5, b6, b7, b8, b9, ca, ed, u, Z, cb, cc, ee, q, cd, ef int32
	var aa, aB, L, aC, aD, aE, eg, ce, cf, N, aF, eh, aG, cg, ch, ci int32
	var v, ei, ej, cj, aH, aI, ek, r, ab, aJ, ac, ck, cl, aK, w, cm int32
	var cn, co, cp, cq, el, em, cr, en, cs, ct, f, eo, ep, cu, x, eq int32
	var cv, cw, cx, cy, cz, er, ad, es, cA, cB, et, eu, cC, aL int32
	var ev, ew, ex, ey, ez int64
	_, _, _ = cM, ec, eq
	cD = m.G0
	e = cD - 240
	m.G0 = e
	cE = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[281])))
	if aM == 0 {
		goto D
	}
	if aM != l0 {
		goto E
	}
	aL = 0
n:
	m.G0 = e + 240
	return aL
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
F:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[281]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[282]))) = O
	ae = 0
	if O != 0 {
		goto G
	}
	c = ae
	b = 1
a:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[281])))
	if dZ == 0 {
		goto H
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[282])))
	if c^1|base.B2i32(d1 == 0) != 0 {
		goto c
	}
	d2 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[283])))
	if J == 0 {
		goto e
	}
	d3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[284])))
	if V < 1 {
		goto o
	}
	bO = V + -1
	d4 = *(*int32)(unsafe.Add(a, uint32(J+bO<<3)+4))
	if d4 < b {
		goto e
	}
	if V == 1 {
		goto o
	}
	W = 0
	au = bO
I:
	K = int32(uint32(au-W)>>1) + W
	av = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if b < av {
		aw = W
		ax = K
		goto J
	}
	if b <= av {
		ay = K
		goto K
	}
	aw = K + 1
	ax = au
J:
	if aw < ax {
		W = aw
		au = ax
		goto I
	}
	bP = K
	bQ = av
L:
	ay = bP + base.B2i32(bQ < b)
K:
	if V <= ay {
		goto e
	}
	bR = J + ay<<3
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if ea != b {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		f = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bS + 1
	f = X
b:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[282])))
	cu = 0
	x = m.Env.PyFrame_New(m, I, f, ep, cu)
	a = m.M
	if x == cu {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = b
	eq = m.Env.PyTraceBack_Here(m, x)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if x == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto c
	}
	cz = x
N:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
c:
	er = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[281])))
	if ad == 0 {
		goto d
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[281]))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
d:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[281])))
	if eu != 0 {
		goto O
	}
	cC = -1
P:
	aL = cC
	goto n
E:
	cF = m.G1
	cG = m.G6
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+123380)
	a = m.M
	aL = -1
	goto n
G:
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
Q:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[285]))) = aR
	if aR == 0 {
		c = ae
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[286]))) = aT
	if aT == 0 {
		c = ae
		b = 1
		goto a
	}
	aU = 0
	af = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[281])))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[285])))
	cK = m.Env.PyObject_SetAttrString(m, cI, af+106005, cJ)
	a = m.M
	if !(aU <= cK) {
		c = aU
		b = 1
		goto a
	}
	cL = m.G7
	ag = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ag&-65536 == 51314688 {
		goto R
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = int32(uint32(ag) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ag)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah + 62213
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah + 61814
	aW = e + 32
	cM = m.Env.PyOS_snprintf(m, aW, int32(200), ah+92658, e)
	a = m.M
	aX = 1
	ai = 0
	cN = m.Env.PyErr_WarnEx(m, ai, aW, aX)
	a = m.M
	if cN < ai {
		c = ai
		b = aX
		goto a
	}
R:
	aY = 0
	cO = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[287]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+125401, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[288]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	aj = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+125401, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[289]))) = a4
	if a4 == aj {
		c = aj
		b = 1
		goto a
	}
	ak = 0
	a5 = 1
	cP = m.G1
	a6 = m.Env.PyUnicode_DecodeUTF8(m, cP+499840, a5, ak)
	a = m.M
	if a6 == ak {
		goto g
	}
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[290]))) = a6
	P = 28
	al = a5
S:
	a7 = m.G1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+499792+P+-24))))
	a8 = cR & 31
	a9 = 0
	ba = m.Env.PyUnicode_DecodeUTF8(m, a7+499840+al, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ba
	if ba == a9 {
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bb == 0 {
		goto g
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS+992948+P))) = bb
	bc = P + 4
	if bc != 72 {
		P = bc
		al = al + a8
		goto S
	}
	g = 1
	h = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[290])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = h
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[291])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = h
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[292])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = h
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[293])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = h
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[294])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = h
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[295])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = h
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[296])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = h
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[297])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = h
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[298])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = h
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[299])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = h
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[300])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = h
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[301])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = h
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[302])))
	if du == 0 {
		goto T
	}
	am = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[281])))
	dw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[293])))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[291])))
	dy = m.Env.PyObject_SetAttr(m, dv, dw, dx)
	a = m.M
	if dy < 0 {
		goto f
	}
T:
	an = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if an == 0 {
		goto f
	}
	dz = m.G1
	dA = m.Env.PyDict_GetItemString(m, an, dz+62213)
	a = m.M
	if dA != 0 {
		goto U
	}
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[281])))
	dC = m.Env.PyDict_SetItemString(m, an, bd+62213, dB)
	a = m.M
	if dC < 0 {
		goto f
	}
U:
	be = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[282])))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[300])))
	n = m.Env.PyImport_GetModule(m, Q)
	a = m.M
	if n != 0 {
		goto V
	}
	bf = 0
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE != 0 {
		goto W
	}
	bg = bf
X:
	s = bf
	E = bg
h:
	ao = 1
	bo = 3
	if E == ao {
		ar = s
		goto Y
	}
	if E == -1 {
		c = ao
		b = bo
		goto a
	}
	ap = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if s != 0 {
		aq = s
		goto q
	}
	if ap == 0 {
		aq = s
		goto q
	}
	bp = 0
	dG = m.Env.PyImport_ImportModuleLevelObject(m, Q, dD, ap, bp, bp)
	a = m.M
	aq = dG
q:
	Fn10540(m, ap)
	a = m.M
	ar = aq
Y:
	if ar == 0 {
		c = ao
		b = bo
		goto a
	}
	y = ar
Z:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[282])))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[300])))
	dJ = m.Env.PyDict_SetItem(m, dH, dI, y)
	a = m.M
	if 0 <= dJ {
		goto aa
	}
	G = 3
	H = y
r:
	at = 1
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		c = at
		b = G
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		c = at
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = at
	b = G
	goto a
f:
	bN = 1
	c = bN
	b = bN
	goto a
g:
	c = ak
	b = 1
	goto a
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	o = 7
	p = 1
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[300])))
	j = Fn10542(m, dL)
	a = m.M
	if j == 0 {
		c = p
		b = o
		goto a
	}
	dM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[298])))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bw == 0 {
		goto ab
	}
	dO = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, j, bv)
	a = m.M
	k = dO
ac:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < U {
		goto t
	}
	bx = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[294])))
	F = Fn10542(m, dR)
	a = m.M
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	z = Fn10543(m, k, e+36)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if z == 0 {
		c = p
		b = o
		goto a
	}
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[282])))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[299])))
	dU = m.Env.PyDict_SetItem(m, dS, dT, z)
	a = m.M
	if 0 <= dU {
		goto af
	}
	G = 7
	H = z
	goto r
w:
	as = 3
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		c = R
		b = as
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		c = R
		b = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = R
	b = as
	goto a
V:
	R = 1
	bh = m.Env.PyUnicode_FindChar(m, Q, int32(46), int32(0), int32(2147483647), R)
	a = m.M
	switch bh + 2 {
	case 0:
		goto w
	case 1:
		y = n
		goto Z
	default:
	}
	bi = 0
	D = m.Env.PyUnicode_Substring(m, Q, bi, bh)
	a = m.M
	if D == bi {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	S = m.Env.PyImport_GetModule(m, D)
	a = m.M
	if S != 0 {
		T = 1
		goto ag
	}
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		goto ah
	}
	bl = 0
ai:
	T = bl
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		s = S
		E = T
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		s = S
		E = T
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = S
	E = T
	goto h
W:
	bg = -1
	goto X
ah:
	bl = -1
	goto ai
ab:
	dP = m.Env.PyObject_GetAttr(m, j, bv)
	a = m.M
	k = dP
	goto ac
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		c = p
		b = o
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		c = p
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = p
	b = o
	goto a
ad:
	if 1073741823 < U {
		c = p
		b = o
		goto a
	}
	bI = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		c = p
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = p
	b = o
	goto a
af:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto f
	}
	bF = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[282])))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[296])))
	dX = m.Env.PyDict_SetItem(m, dV, dW, A)
	a = m.M
	if !(0 <= dX) {
		G = 1
		H = A
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(I)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = az
	if l == az {
		goto aj
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bT + 1
ak:
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
z:
	bV = m.G1
	aA = m.Env.PyCode_NewEmpty(m, bV+2497, bV+62208, b)
	a = m.M
	if aA != 0 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 == 0 {
		cz = i
		goto N
	}
	goto c
o:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = 0
	bQ = d9
	goto L
H:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		goto d
	}
	d6 = m.G1
	d7 = m.G3
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+62208)
	a = m.M
	goto d
i:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = l
	if Y == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	ed = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[283])))
	if u != 0 {
		goto am
	}
	Z = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if Z == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(Z))) = d
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[283]))) = Z
	*(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[284]))) = 274877906945
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	f = d
	goto b
aj:
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyCode_NewEmpty(m, b3+2497, b3+62208, b)
	a = m.M
	if b4 == b2 {
		goto c
	}
	B = b2
	d = b4
	C = az
	goto i
al:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if eb == i {
		B = i
		d = aA
		C = t
		goto i
	}
	ec = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
	B = i
	d = aA
	C = t
	goto i
am:
	ee = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[284])))
	if q < 1 {
		goto C
	}
	cd = q + -1
	ef = *(*int32)(unsafe.Add(a, uint32(u+cd<<3)+4))
	if ef < b {
		v = q
		goto m
	}
	if q == 1 {
		goto C
	}
	aa = 0
	aB = cd
an:
	L = int32(uint32(aB-aa)>>1) + aa
	aC = *(*int32)(unsafe.Add(a, uint32(u+L<<3)+4))
	if b < aC {
		aD = aa
		aE = L
		goto ao
	}
	if b <= aC {
		N = L
		goto ap
	}
	aD = L + 1
	aE = aB
ao:
	if aD < aE {
		aa = aD
		aB = aE
		goto an
	}
	ce = L
	cf = aC
aq:
	N = ce + base.B2i32(cf < b)
ap:
	if q <= N {
		v = N
		goto m
	}
	aF = u + N<<3
	eh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if eh != b {
		v = N
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ch {
		f = d
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ci
	if ci != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	f = d
	goto b
m:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[303])))
	if q != ej {
		r = q
		ab = u
		goto as
	}
	cj = q + 64
	aH = m.Env.PyMem_Realloc(m, u, cj<<3)
	a = m.M
	if aH == 0 {
		f = d
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[303]))) = cj
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[283]))) = aH
	ek = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[284])))
	r = ek
	ab = aH
as:
	if r <= v {
		cr = r
		goto at
	}
	aJ = (r - v) & 3
	if aJ == 0 {
		aK = r
		goto au
	}
	ac = r<<3 + ab + -8
	ck = aJ
av:
	ev = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac+8))) = ev
	cl = ck + -1
	if cl != 0 {
		ac = ac + -8
		ck = cl
		goto av
	}
	aK = r - aJ
au:
	if 4294967292 < uint32(v-r) {
		goto aw
	}
	w = aK<<3 + ab + -32
	cm = aK
ax:
	cn = w + 24
	ew = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = ew
	co = w + 16
	ex = *(*int64)(unsafe.Add(a, uint32(co)))
	cp = w + 8
	ey = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(co))) = ey
	*(*int64)(unsafe.Add(a, uint32(cn))) = ex
	ez = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = ez
	cq = cm + -4
	if v < cq {
		w = w + -32
		cm = cq
		goto ax
	}
aw:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[284])))
	cr = em
at:
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[284]))) = cr + 1
	cs = ab + v<<3
	*(*int32)(unsafe.Add(a, uint32(cs))) = d
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = b
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
	f = d
	goto b
C:
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ce = 0
	cf = eg
	goto aq
O:
	cC = 0
	goto P
}
func Fn11212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cE, b, cF, ab, ac, as, cG, cH, w, P, cI, cJ, cK, Q, at int32
	var c, au, cL, ad, cM, E, av, R, cN, cO, cP, aw, ax, ay, cQ, cR int32
	var cS, az, aA, p, cT, aB, cU, aC, cV, cW, q, aD, aE, cX, cY, ae int32
	var af, aF, aG, aH, aI, aJ, x, F, aK, aL, d, aM, aN, aO, aP, aQ int32
	var cZ, c0, aR, aS, S, aT, c1, aU, ag, aV, aW, G, c2, c3, c4, c5 int32
	var ah, aX, aY, aZ, c6, c7, c8, T, a0, ai, a1, a2, a3, aj, H, I int32
	var a4, a5, g, a6, a7, c9, ak, u, J, da, db, a8, a9, ba, bb, bc int32
	var o, j, dc, bd, dd, be, de, df, bf, bg, bh, bi, bj, dg, bk, dh int32
	var bl, di, dj, bm, bn, bo, bp, dk, bq, dl, br, dm, dn, k, bs, bt int32
	var do, dp, dq, U, bu, al, bv, bw, bx, by, bz, dr, bA, ds, bB, dt int32
	var du, l, bC, bD, dv, dw, dx, V, bE, am, bF, bG, bH, bI, bJ, dy int32
	var bK, dz, bL, dA, dB, e, bM, dC, dD, y, an, bN, bO, bP, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, bQ, bR, dM, z, v, bS, bT, dN, bU, dO int32
	var bV, dP, dQ, bW, bX, bY, bZ, b0, dR, b1, dS, b2, dT, dU, n, ao int32
	var b3, ap, dV, dW, A, b4, aq, b5, b6, b7, dX, b8, dY, b9, dZ, d0 int32
	var B, d1, d2, W, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, K int32
	var L, C, N, cl, cm, X, Y, Z, cn, co, cp, cq, cr, cs, d3, ct int32
	var cu, d4, d5, d6, r, s, t, cv, cw, h, i, cx, cy, f, cz, D int32
	var aa, cA, cB, O int32
	var d7, d8, d9, cC, cD int64
	var ea float64
	_, _, _, _, _ = cK, cP, c5, c8, d6
	ar = 0
	cE = m.G0
	b = cE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	cF = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d7
	if l3 == ar {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 78028
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 125401
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, R+124823, b+48)
	a = m.M
d:
	aA = m.G1
	Fn11032(m, aA+77982, 119, aA+933)
	a = m.M
	O = 0
f:
	m.G0 = b + 128
	return O
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		O = D
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		O = D
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		O = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = D
	goto f
a:
	cz = m.G1
	Fn11032(m, cz+77982, f, cz+933)
	a = m.M
	D = 0
	goto h
i:
	cT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[307])))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aC == 0 {
		goto R
	}
	cV = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, aB)
	a = m.M
	q = cV
S:
	if q != 0 {
		goto T
	}
	X = p
	Y = 0
	Z = 121
U:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		h = Y
		i = Z
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		h = Y
		i = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = Y
	i = Z
b:
	if h == 0 {
		f = i
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		f = i
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
	goto a
V:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto r
	}
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, ay, cR)
	a = m.M
	if cS != 0 {
		goto W
	}
	f = 121
	goto a
X:
	if w == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
j:
	au = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[305])))
	ad = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[306])))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ad, cM)
	a = m.M
	if E == 0 {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		p = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
	p = E
	goto i
p:
	if l2 != 1 {
		goto Q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	c = Q
	goto j
q:
	cG = m.G1
	cH = Fn11199(m, l3, l1+l2<<2, b+112, b+108, l2, ab, cG+78028)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cH < 0 {
		goto X
	}
	if l2 != 0 {
		c = w
		goto j
	}
	if w != 0 {
		c = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 78028
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 125401
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, P+124823, b+80)
	a = m.M
	goto d
P:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto q
r:
	az = Fn11053(m, ad)
	a = m.M
	if az != 0 {
		p = az
		goto i
	}
	f = 121
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
R:
	cW = m.Env.PyObject_GetAttr(m, p, aB)
	a = m.M
	q = cW
	goto S
c:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		h = s
		i = t
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		h = s
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	i = t
	goto b
s:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cr
	if cr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cs = 121
	d3 = Fn11214(m)
	a = m.M
	if d3 != 0 {
		h = u
		i = cs
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	ct = m.G1
	if u != 0 {
		goto aa
	}
	cu = 30796
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	d4 = m.G25
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ct+60307, b+32)
	a = m.M
	h = u
	i = cs
	goto b
T:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	cX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cY = m.G43
	if cX == cY {
		goto ac
	}
	aJ = b + 116
	x = 0
	F = q
	aK = -2147483648
ad:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	d = Fn11037(m, F, aJ, aK)
	a = m.M
	if x == aL {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if d != 0 {
		goto ae
	}
	f = 121
	goto a
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	aJ = b + 112
	x = af
	F = ae
	aK = 1
	goto ad
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G21
	if aQ == cZ {
		goto ah
	}
	c0 = m.G20
	if aQ != c0 {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 2 {
		G = aR
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		aU = aS
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = c1
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aV <= 1073741823 {
		a2 = aV
		a3 = S
		aj = ag
		goto y
	}
	H = S
	I = ag
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		o = H
		j = I
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 == 0 {
		ba = d
		bb = H
		bc = I
		goto A
	}
	o = H
	j = I
g:
	dc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[308])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dd)+76))
	if be == 0 {
		goto ak
	}
	de = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, o)
	a = m.M
	bf = de
al:
	bg = 0
	bh = 121
	if bf < bg {
		K = bg
		L = o
		C = j
		N = bh
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	dg = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[309])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if bl == 0 {
		goto am
	}
	di = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, j)
	a = m.M
	bm = di
an:
	bn = 0
	if bn <= bm {
		goto ao
	}
	K = bn
	L = 0
	C = j
	N = bh
l:
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if K == 0 {
		h = L
		i = N
		goto b
	}
	X = K
	Y = L
	Z = N
	goto U
A:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = bb
	j = bc
	goto g
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c9)+112))
	u = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if u != 0 {
		goto aq
	}
	cp = 0
	goto s
E:
	r = d
	s = 0
	t = 121
	goto c
ai:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto ap
	}
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
	H = a3
	I = aj
	goto z
ar:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
as:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= a1 {
		H = T
		I = ai
		goto z
	}
	a2 = a1
	a3 = T
	aj = ai
	goto y
x:
	if G < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c2 = m.G1
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+124907, b)
	a = m.M
	goto E
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == 2 {
		goto ar
	}
	G = aW
	goto x
at:
	ah = 0
	aX = 121
	if G < ah {
		r = d
		s = ah
		t = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aY = m.G1
	if G == 1 {
		goto au
	}
	aZ = 30796
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + aZ
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aY+60307, b+16)
	a = m.M
	r = d
	s = ah
	t = aX
	goto c
au:
	aZ = 125401
	goto av
aq:
	J = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if J == 0 {
		cp = 1
		goto s
	}
	da = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	db = Fn11213(m, da, 2)
	a = m.M
	if !(0 <= db) {
		K = g
		L = u
		C = J
		N = 121
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		o = u
		j = J
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		o = u
		j = J
		goto g
	}
	ba = g
	bb = u
	bc = J
	goto A
ak:
	df = m.Env.PyObject_SetAttr(m, c, bd, o)
	a = m.M
	bf = df
	goto al
am:
	dj = m.Env.PyObject_SetAttr(m, c, bk, j)
	a = m.M
	bm = dj
	goto an
ao:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dk = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[308])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if br == 0 {
		goto aw
	}
	dm = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	k = dm
ax:
	bs = 122
	if k == 0 {
		f = bs
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + 1
ay:
	do = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = do
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	U = m.Env.PyObject_VectorcallMethod(m, dq, b+112, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto m
	}
	al = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		bw = al
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv
az:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if U == 0 {
		f = bs
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	dr = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[309])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bB == 0 {
		goto aA
	}
	dt = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	l = dt
aB:
	bC = 123
	if l == 0 {
		f = bC
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aC:
	dv = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	V = m.Env.PyObject_VectorcallMethod(m, dx, b+112, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto n
	}
	am = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		bG = am
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF
aD:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if V == 0 {
		f = bC
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	dy = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[311])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bL == 0 {
		goto aE
	}
	dA = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	e = dA
aF:
	if e != 0 {
		goto aG
	}
	f = 124
	goto a
aw:
	dn = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	k = dn
	goto ax
aA:
	du = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	l = du
	goto aB
aE:
	dB = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	e = dB
	goto aF
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dC = m.G36
	dD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[312])))
	if bM != dC {
		goto aH
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an&1 == 0 {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		v = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 1
	v = y
I:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	dN = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[311])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dO)+76))
	if bV == 0 {
		goto aJ
	}
	dP = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, c, bU, v)
	a = m.M
	bW = dP
aK:
	bX = 0
	if bX <= bW {
		goto aL
	}
	K = bX
	L = 0
	C = v
	N = 124
	goto l
e:
	if z != 0 {
		v = z
		goto I
	}
	r = e
	s = 0
	t = 124
	goto c
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bO != 0 {
		goto aN
	}
	bR = bQ
aO:
	dM = m.Env.PyLong_FromLong(m, bR+1)
	a = m.M
	z = dM
	goto e
aH:
	dJ = m.G35
	if bM != dJ {
		goto aP
	}
	ea = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dK = m.Env.PyFloat_FromDouble(m, base.F64_add(ea, float64(1)))
	a = m.M
	z = dK
	goto e
aI:
	bO = an & 2
	bP = int32(uint32(an) >> 3)
	if bP == 1 {
		goto aM
	}
	if bP != 2 {
		goto aQ
	}
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cC = d8<<30 | d9
	if bO != 0 {
		goto aR
	}
	cD = cC
aS:
	dE = m.Env.PyLong_FromLongLong(m, cD+1)
	a = m.M
	z = dE
	goto e
aQ:
	dF = m.G36
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	z = dI
	goto e
aR:
	cD = 0 - cC
	goto aS
aP:
	dL = m.Env.PyNumber_InPlaceAdd(m, e, y)
	a = m.M
	z = dL
	goto e
aN:
	bR = 0 - bQ
	goto aO
aJ:
	dQ = m.Env.PyObject_SetAttr(m, c, bU, v)
	a = m.M
	bW = dQ
	goto aK
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		goto K
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
aT:
	dR = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[308])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b2 == 0 {
		goto aU
	}
	dT = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	n = dT
aV:
	ao = 125
	if n != 0 {
		goto aW
	}
	r = c
	s = 0
	t = ao
	goto c
aU:
	dU = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	n = dU
	goto aV
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
aX:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	A = m.Env.PyObject_VectorcallMethod(m, dW, b+112, int32(-2147483647), ap)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto o
	}
	aq = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		b6 = aq
		goto aY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5
aY:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if A == 0 {
		r = c
		s = ap
		t = ao
		goto c
	}
	dX = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[314])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b9 == 0 {
		goto aZ
	}
	dZ = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	B = dZ
a0:
	if B != 0 {
		goto a1
	}
	r = c
	s = A
	t = ao
	goto c
aZ:
	d0 = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	B = d0
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	W = m.Env.PyObject_VectorcallMethod(m, d2, b+112, int32(-2147483645), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if W == 0 {
		f = 125
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		D = ci
		goto h
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	D = ck
	goto h
aa:
	cu = 125401
	goto ab
}
func Fn11297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, aa, cd, A, ab, P, ac, Q, ad, ce, cf, R, ae, S, af int32
	var B, cg, ch, ci, cj, ck, ag, T, U, ah, cl, ai, aj, V, q, r int32
	var cm, cn, co, cp, ak, cq, al, cr, c, cs, am, ct, cu, h, cv, cw int32
	var cx, cy, an, ao, ap, aq, ar, as, at, cz, au, cA, av, cB, cC, i int32
	var cD, cE, cF, cG, aw, ax, ay, az, cH, aA, cI, aB, cJ, cK, j, aC int32
	var aD, aE, cL, cM, C, aF, W, aG, aH, aI, aJ, aK, aL, aM, aN, cN int32
	var aO, cO, cP, aP, cQ, aQ, cR, aR, cS, cT, f, aS, cU, aT, cV, aU int32
	var cW, cX, s, cY, cZ, D, aV, aW, aX, aY, aZ, a0, a1, a2, c0, a3 int32
	var c1, a4, c2, c3, k, c4, c5, c6, c7, a5, a6, a7, a8, c8, a9, c9 int32
	var ba, da, db, dc, dd, bb, de, bc, df, bd, dg, dh, g, be, di, bf int32
	var dj, bg, dk, dl, t, dm, dn, E, bh, bi, bj, bk, bl, bm, bn, bo int32
	var do, bp, dp, bq, dq, dr, e, br, ds, dt, u, X, bs, bt, bu, du int32
	var dv, dw, dx, dy, dz, dA, dB, bv, bw, dC, v, l, bx, by, dD, bz int32
	var dE, bA, dF, dG, bB, bC, bD, bE, dH, bF, dI, bG, dJ, dK, w, dL int32
	var dM, F, bH, bI, bJ, bK, bL, bM, bN, bO, bP, x, Y, Z, G, bQ int32
	var bR, bS, bT, H, I, bU, bV, o, p, bW, bX, bY, bZ, d, b0, n int32
	var J, b1, b2, K, b3, b4, y, L, dN, dO, dP, N, b5, b6, O, b7 int32
	var b8, b9, z int32
	var dQ, dR, dS, ca, cb int64
	var dT float64
	_, _ = ci, dP
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	dQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto p
	}
	ab = l1 + l2<<2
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 74095
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30796
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, B+124823, b)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	b9 = m.G1
	Fn11032(m, b9+74000, 898, b9+933)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 74095
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30796
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, L+124823, b+32)
	a = m.M
	goto e
S:
	y = q + 2
	goto b
T:
	y = q + 3
	goto b
h:
	cq = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[318])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if am == 0 {
		goto U
	}
	ct = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	h = ct
V:
	if h != 0 {
		goto W
	}
	d = 899
a:
	b0 = m.G1
	Fn11032(m, b0+74000, d, b0+933)
	a = m.M
	n = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		z = n
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		z = n
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		z = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = n
	goto g
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		V = l2
		goto X
	}
	T = l2
	U = b + 56 + l2<<2
	ah = ag
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if cl == 0 {
		y = T
		goto b
	}
	ai = T + 1
	aj = ah + -1
	if aj != 0 {
		T = ai
		U = U + 4
		ah = aj
		goto Y
	}
	V = ai
X:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 56 + V<<2
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm == 0 {
		y = q
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cn != 0 {
		goto aa
	}
	y = q + 1
	goto b
P:
	cj = m.G1
	ck = Fn11199(m, l3, ab, b+64, b+56, l2, A, cj+74095)
	a = m.M
	if ck < 0 {
		goto e
	}
	goto r
p:
	if l2 != 2 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto h
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	ce = m.G1
	cf = Fn11199(m, l3, ab, b+64, b+56, l2, A, ce+74095)
	a = m.M
	if cf < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto q
aa:
	co = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if co == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cp == 0 {
		goto T
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto Z
	}
	goto h
U:
	cu = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	h = cu
	goto V
W:
	cv = m.G31
	if h == cv {
		goto s
	}
	cw = m.G30
	if h == cw {
		goto s
	}
	cx = m.G5
	if h != cx {
		goto af
	}
s:
	cy = m.G31
	ao = base.B2i32(h == cy)
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ao == 0 {
		goto ah
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		n = ar
		goto i
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	n = at
	goto i
u:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	d = bY
	goto a
c:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		d = o
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		d = o
		goto a
	}
	bY = o
	bZ = p
	goto u
af:
	an = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= an {
		ao = an
		goto ag
	}
	o = 899
	p = h
	goto c
ah:
	cz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[319])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if av == 0 {
		goto ai
	}
	cB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	i = cB
aj:
	if i != 0 {
		goto ak
	}
	d = 901
	goto a
ai:
	cC = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	i = cC
	goto aj
ak:
	cD = m.G31
	if i == cD {
		goto v
	}
	cE = m.G30
	if i == cE {
		goto v
	}
	cF = m.G5
	if i != cF {
		goto al
	}
v:
	cG = m.G31
	ax = base.B2i32(i == cG)
am:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ax == 0 {
		goto j
	}
	cH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[319])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aB == 0 {
		goto an
	}
	cJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	j = cJ
ao:
	aC = 902
	if j == 0 {
		d = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
ap:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto n
	}
	W = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		aH = W
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG
aq:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if C == 0 {
		d = aC
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[321])))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[322])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if aO == 0 {
		goto ar
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, aM)
	a = m.M
	aP = cO
as:
	if 0 <= aP {
		goto at
	}
	d = 903
	goto a
al:
	aw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto am
	}
	o = 901
	p = i
	goto c
y:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		d = H
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV == 0 {
		bY = H
		bZ = I
		goto u
	}
	d = H
	goto a
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if x == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if Z == 0 {
		d = Y
		goto a
	}
	H = Y
	I = Z
	goto y
j:
	c0 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[323])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a4 == 0 {
		goto au
	}
	c2 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	k = c2
av:
	if k != 0 {
		goto aw
	}
	d = 905
	goto a
an:
	cK = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	j = cK
	goto ao
ar:
	cP = m.Env.PyObject_SetAttr(m, c, aN, aM)
	a = m.M
	aP = cP
	goto as
at:
	cQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[324])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aR == 0 {
		goto ax
	}
	cS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = cS
ay:
	if f != 0 {
		goto az
	}
	d = 904
	goto a
ax:
	cT = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = cT
	goto ay
az:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
aA:
	cU = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[325])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aU == 0 {
		goto aB
	}
	cW = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	s = cW
aC:
	if s != 0 {
		goto aD
	}
	x = f
	Y = 904
	Z = 0
	G = f
	goto z
aB:
	cX = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	s = cX
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	D = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if D == 0 {
		d = 904
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
au:
	c3 = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	k = c3
	goto av
aw:
	c4 = m.G31
	if k == c4 {
		goto E
	}
	c5 = m.G30
	if k == c5 {
		goto E
	}
	c6 = m.G5
	if k != c6 {
		goto aE
	}
E:
	c7 = m.G31
	a6 = base.B2i32(k == c7)
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if a6 != 0 {
		goto k
	}
	c8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[323])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if ba == 0 {
		goto aG
	}
	da = m.G31
	db = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, da)
	a = m.M
	bb = db
aH:
	if 0 <= bb {
		goto aI
	}
	d = 906
	goto a
aE:
	a5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto aF
	}
	o = 905
	p = k
	goto c
k:
	do = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[318])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bq == 0 {
		goto aJ
	}
	dq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	e = dq
aK:
	if e != 0 {
		goto aL
	}
	d = 908
	goto a
aG:
	dc = m.G31
	dd = m.Env.PyObject_SetAttr(m, c, a9, dc)
	a = m.M
	bb = dd
	goto aH
aI:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[324])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aM
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	g = dg
aN:
	if g != 0 {
		goto aO
	}
	d = 907
	goto a
aM:
	dh = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	g = dh
	goto aN
aO:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
aP:
	di = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[325])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bg == 0 {
		goto aQ
	}
	dk = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	t = dk
aR:
	if t != 0 {
		goto aS
	}
	x = 0
	Y = 907
	Z = g
	G = g
	goto z
aQ:
	dl = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	t = dl
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if E == 0 {
		d = 907
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto k
aJ:
	dr = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	e = dr
	goto aK
aL:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G36
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[312])))
	if br != ds {
		goto aT
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X&1 == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		l = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bs + 1
	l = u
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[318])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bA == 0 {
		goto aV
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, l)
	a = m.M
	bB = dF
aW:
	if 0 <= bB {
		goto aX
	}
	H = 908
	I = l
	goto y
d:
	if v != 0 {
		l = v
		goto J
	}
	o = 908
	p = e
	goto c
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bt != 0 {
		goto aZ
	}
	bw = bv
a0:
	dC = m.Env.PyLong_FromLong(m, bw+1)
	a = m.M
	v = dC
	goto d
aT:
	dz = m.G35
	if br != dz {
		goto a1
	}
	dT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, float64(1)))
	a = m.M
	v = dA
	goto d
aU:
	bt = X & 2
	bu = int32(uint32(X) >> 3)
	if bu == 1 {
		goto aY
	}
	if bu != 2 {
		goto a2
	}
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ca = dR<<30 | dS
	if bt != 0 {
		goto a3
	}
	cb = ca
a4:
	du = m.Env.PyLong_FromLongLong(m, cb+1)
	a = m.M
	v = du
	goto d
a2:
	dv = m.G36
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, u)
	a = m.M
	v = dy
	goto d
a3:
	cb = 0 - ca
	goto a4
a1:
	dB = m.Env.PyNumber_InPlaceAdd(m, e, u)
	a = m.M
	v = dB
	goto d
aZ:
	bw = 0 - bv
	goto a0
aV:
	dG = m.Env.PyObject_SetAttr(m, c, bz, l)
	a = m.M
	bB = dG
	goto aW
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
a5:
	dH = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[328])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bG == 0 {
		goto a6
	}
	dJ = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	w = dJ
a7:
	if w != 0 {
		goto a8
	}
	o = 909
	p = c
	goto c
a6:
	dK = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	w = dK
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483645), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if F == 0 {
		d = 909
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		n = bN
		goto i
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	n = bP
	goto i
}
func Fn12912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, cQ, b, aK, an, ao, aL, ap, aM, aq, aN, ar, cR, cS, aO, cT int32
	var Q, aP, R, cU, as, cV, S, aQ, at, au, aR, av, aS, cW, T, aT int32
	var D, cX, aU, aV, cY, cZ, c0, A, d, E, c1, U, V, aw, ax, aW int32
	var aX, aY, ay, c2, aZ, c3, c4, a0, a1, c5, c6, h, a2, c7, az, c8 int32
	var F, a3, a4, c9, da, db, a5, i, dc, a6, dd, a7, de, df, r, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, dg, bh, dh, bi, di, dj, f, bj int32
	var bk, bl, dk, dl, g, bm, aA, bn, bo, bp, dm, dn, do, dp, bq, br int32
	var dq, bs, dr, bt, ds, dt, c, bu, bv, aB, e, bw, bx, du, dv, dw int32
	var by, dx, dy, dz, aC, dA, dB, dC, dD, bz, dE, bA, dF, dG, s, bB int32
	var dH, dI, dJ, bC, bD, dK, dL, W, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var aD, bM, bN, bO, bP, dM, aE, dN, G, bQ, bR, dO, dP, dQ, bS, j int32
	var dR, bT, dS, bU, dT, dU, k, bV, bW, dV, dW, aF, aG, bX, bY, bZ int32
	var b0, t, b1, B, b2, dX, b3, dY, u, b4, X, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, dZ, d0, Y, cj, ck, cl, cm int32
	var cn, co, cp, aH, aI, aJ, cq, H, I, J, K, L, Z, aa, ab, ac int32
	var ad, ae, cr, cs, v, w, x, y, z, ct, cu, o, p, q, N, cv int32
	var cw, cx, cy, cz, cA, l, cB, C, n, af, cC, cD, ag, cE, cF, ah int32
	var cG, cH, cI, ai, d1, d2, d3, aj, cJ, cK, ak, cL, cM, al, cN, cO int32
	var cP, O, P int32
	var d4, d5 int64
	_, _, _ = cX, c0, d3
	am = 0
	cQ = m.G0
	b = cQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	if l3 == am {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto j
	}
	if an == 0 {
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
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 35129
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30796
	cX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aU = D + 6360
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto ad
	}
	aV = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, D+124823, b)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cP = m.G1
	Fn12702(m, cP+35044, 600, cP+903)
	a = m.M
	O = 0
	P = b
g:
	m.G0 = P + 112
	return O
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 35129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 30796
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+124823, b+32)
	a = m.M
	goto j
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c1 = m.G67
	U = *(*int32)(unsafe.Add(a, uint32(E)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c1)))
	if U == V {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if aw != 0 {
		goto af
	}
	ax = U
ag:
	if ax == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if aW != V {
		ax = aW
		goto ag
	}
m:
	c4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[332])))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if a1 == 0 {
		goto ai
	}
	c5 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, E, a0)
	a = m.M
	h = c5
aj:
	if h != 0 {
		goto ak
	}
	l = 602
a:
	cB = m.G1
	Fn12702(m, cB+35044, l, cB+903)
	a = m.M
	C = 0
	n = b
B:
	af = *(*int32)(unsafe.Add(a, uint32(n)+64))
	if af == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if ag == 0 {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto o
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if ah == 0 {
		O = C
		P = n
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		O = C
		P = n
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		O = C
		P = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = C
	P = n
	goto g
w:
	switch l2 + -2 {
	case 0:
		at = am
		goto C
	case 1:
		goto al
	default:
		goto aa
	}
x:
	ar = 0
	cR = m.G1
	cS = Fn12822(m, l3, l1+l2<<2, b+80, ar, b+64, l2, an, cR+35129, ar)
	a = m.M
	if cS < ar {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		R = aO
		goto am
	}
	cT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[333])))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
am:
	if 1 < uint32(l2) {
		A = R
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cU == 0 {
		cI = l2
		goto A
	}
	as = l2 + 1
	if as == 2 {
		A = R
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+64+as<<2)))
	if cV == 0 {
		cI = as
		goto A
	}
	A = R
	goto c
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto y
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto z
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if at != 0 {
		A = at
		goto c
	}
	cW = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[333])))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	A = T
	goto c
al:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	at = S
	goto C
ab:
	aU = D + 7330
	goto ac
ad:
	aV = 2
	goto ae
d:
	if o == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	l = N
	goto a
h:
	if v == 0 {
		o = w
		p = x
		q = y
		N = z
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		o = w
		p = x
		q = y
		N = z
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		o = w
		p = x
		q = y
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	p = x
	q = y
	N = z
	goto d
D:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		v = Z
		w = ab
		x = ac
		y = ad
		z = ae
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		v = Z
		w = ab
		x = ac
		y = ad
		z = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	v = Z
	w = ab
	x = ac
	y = ad
	z = ae
	goto h
e:
	Z = H
	aa = I
	ab = J
	ac = 0
	ad = K
	ae = L
	goto D
s:
	cq = 0
	H = aH
	I = aI
	J = cq
	K = cq
	L = aJ
	goto e
E:
	aH = 0
	aI = h
	aJ = 602
	goto s
b:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if Y != 0 {
		goto aw
	}
	l = 612
	goto a
G:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto b
H:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bM == 0 {
		goto b
	}
	bP = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[335])))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[336])))
	dN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aE, dN)
	a = m.M
	if G == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		j = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
	j = G
J:
	dR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[337])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bU == 0 {
		goto ay
	}
	dT = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	k = dT
az:
	if k != 0 {
		goto aA
	}
	aH = 0
	aI = j
	aJ = 604
	goto s
i:
	dq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[338])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bt == 0 {
		goto aB
	}
	ds = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, d, bs)
	a = m.M
	c = ds
aC:
	bu = 606
	if c == 0 {
		l = bu
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aD:
	aB = 607
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aE
	}
	bw = 0
	H = bw
	I = c
	J = bw
	K = c
	L = aB
	goto e
ah:
	c3 = m.G14
	if V != c3 {
		goto i
	}
	goto m
af:
	aX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if aX < 1 {
		goto i
	}
	aY = aX
	ay = aw + 16
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c2 == V {
		goto m
	}
	aZ = aY + -1
	if aZ == 0 {
		goto i
	}
	aY = aZ
	ay = ay + 4
	goto aF
ai:
	c6 = m.Env.PyObject_GetAttr(m, E, a0)
	a = m.M
	h = c6
	goto aj
ak:
	a2 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[335])))
	az = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[332])))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c7, az, c8)
	a = m.M
	if F == 0 {
		goto aG
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		i = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	i = F
K:
	dc = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[339])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a7 == 0 {
		goto aH
	}
	de = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	r = de
aI:
	a8 = 602
	if r == 0 {
		aH = i
		aI = h
		aJ = a8
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto L
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bb = 0
	bc = Fn12842(m, h, r)
	a = m.M
	if bb <= bc {
		goto aJ
	}
	H = 0
	I = h
	J = r
	K = bb
	L = a8
	goto e
aG:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aK
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, a4, da)
	a = m.M
	if db == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	a5 = Fn12705(m, az)
	a = m.M
	if a5 == 0 {
		goto E
	}
	i = a5
	goto K
aH:
	df = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	r = df
	goto aI
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if bc == 0 {
		goto i
	}
	dg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[338])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bi == 0 {
		goto aL
	}
	di = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	f = di
aM:
	bj = 603
	if f == 0 {
		l = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
aN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	g = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto t
	}
	aA = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		bo = aA
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn
aO:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		l = bj
		goto a
	}
	dm = m.G31
	if g == dm {
		goto O
	}
	dn = m.G30
	if g == dn {
		goto O
	}
	do = m.G5
	if g != do {
		goto aP
	}
O:
	dp = m.G31
	bM = base.B2i32(g == dp)
	goto H
aL:
	dj = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	f = dj
	goto aM
aP:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bq <= br {
		bM = br
		goto H
	}
	o = g
	p = 0
	q = bq
	N = 603
	goto d
aB:
	dt = m.Env.PyObject_GetAttr(m, d, bs)
	a = m.M
	c = dt
	goto aC
aE:
	bx = 0
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[341])))
	dw = m.Env.PyDict_SetItem(m, e, dv, A)
	a = m.M
	if dw < bx {
		aD = bx
		goto u
	}
	by = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[342])))
	dz = m.Env.PyDict_SetItem(m, e, dy, E)
	a = m.M
	if dz < by {
		aD = by
		goto u
	}
	aC = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[343])))
	dC = m.Env.PyDict_SetItem(m, e, dB, d)
	a = m.M
	if dC < aC {
		aD = aC
		goto u
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[344])))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bA == 0 {
		goto aQ
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	s = dF
aR:
	if s != 0 {
		goto aS
	}
	H = e
	I = c
	J = aC
	K = c
	L = 610
	goto e
u:
	H = e
	I = c
	J = aD
	K = c
	L = aB
	goto e
aQ:
	dG = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	s = dG
	goto aR
aS:
	bB = 0
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[345])))
	dJ = m.Env.PyDict_SetItem(m, e, dI, s)
	a = m.M
	if !(bB <= dJ) {
		Z = e
		aa = c
		ab = bB
		ac = s
		ad = c
		ae = aB
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	W = m.Env.PyObject_VectorcallMethod(m, dL, b+80, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if W == 0 {
		l = bu
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto b
	}
	ch = W
	goto G
ax:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto T
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bR, dP)
	a = m.M
	if dQ != 0 {
		goto aT
	}
	l = 604
	goto a
T:
	bS = Fn12705(m, aE)
	a = m.M
	if bS != 0 {
		j = bS
		goto J
	}
	l = 604
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ay:
	dU = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	k = dU
	goto az
aA:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = m.G43
	if dV == dW {
		goto aU
	}
	t = 0
	b1 = b + 80 | 4
	B = k
	b2 = -2147483645
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	dX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	b3 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	u = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[348])))
	if u == 0 {
		cc = t
		cd = B
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b4 + 1
aX:
	X = m.Env.PyObject_Vectorcall(m, B, b1, b2, u)
	a = m.M
	if t == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto V
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if X != 0 {
		goto aY
	}
	cb = 0
	cc = cb
	cd = cb
aW:
	ce = 0
	v = cc
	w = ce
	x = ce
	y = cd
	z = 604
	goto h
aU:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX + 1
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bY {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + 1
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	t = aG
	b1 = b + 80
	B = aF
	b2 = 4
	goto aV
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto b
	}
	ch = X
	goto G
aw:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		C = cn
		n = b
		goto B
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	C = cp
	n = b
	goto B
}
func Fn13043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, aK, cZ, as, at, aL, c0, c1, aM, c2, aN, c3, aO, au, c4 int32
	var U, c5, c6, c7, V, aP, aQ, av, aR, c8, aS, c9, aT, aw, s, aU int32
	var aV, da, ax, db, C, aW, W, dc, dd, de, X, aX, aY, aZ, a0, df int32
	var dg, dh, a1, n, di, dj, ay, az, a2, a3, a4, a5, x, D, a6, a7 int32
	var c, a8, a9, ba, bb, aA, bc, bd, dk, be, dl, dm, aB, y, bf, bg int32
	var bh, bi, dn, z, bj, bk, bl, bm, do, bn, dp, bo, bp, dq, bq, dr int32
	var br, ds, d, bs, bt, dt, aC, du, E, bu, bv, dv, dw, dx, bw, A int32
	var dy, dz, k, bx, by, bz, bA, aD, bB, bC, bD, dA, aE, dB, F, bE int32
	var bF, dC, dD, dE, bG, o, dF, bH, dG, bI, dH, dI, p, bJ, bK, bL int32
	var dJ, dK, aF, aG, bM, bN, bO, bP, t, q, bQ, bR, dL, dM, u, bS int32
	var l, bT, bU, bV, bW, bX, bY, dN, dO, dP, e, bZ, dQ, dR, b0, dS int32
	var dT, dU, Y, dV, v, dW, b1, Z, dX, dY, dZ, b2, r, b3, b4, b5 int32
	var d0, d1, d2, b6, B, b7, b8, d3, d4, b9, d5, w, ca, d6, d7, aa int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ab, cj, ac, ck, d8, cl, cm, G int32
	var cn, co, cp, cq, aH, aI, ad, ae, af, ag, ah, cr, cs, ai, aj, ak int32
	var al, aJ, ct, H, am, an, I, ao, cu, cv, J, K, L, N, O, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, f, g int32
	var h, i, j, cL, P, ap, Q, R, S, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, aq, cU, cV, ar, cW, cX, T int32
	var d9 int64
	_, _ = c7, de
	cY = m.G0
	b = cY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aK = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	if l3 == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto e
	}
	if as == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 84006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 125401
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, W+124823, b)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	aZ = m.G1
	Fn12972(m, aZ+83999, 167, aZ+3058)
	a = m.M
	T = 0
c:
	m.G0 = b + 96
	return T
v:
	if P == 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	if R == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto w
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		T = S
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cW {
		T = S
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cX
	if cX != 0 {
		T = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	T = S
	goto c
a:
	cL = m.G1
	Fn12972(m, cL+83999, j, cL+3058)
	a = m.M
	P = f
	ap = g
	Q = h
	R = i
	S = 0
	goto v
x:
	cK = 0
	f = cK
	g = s
	h = cJ
	i = cK
	j = 180
	goto a
y:
	cJ = 0
	goto x
k:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = m.G43
	if di == dj {
		goto af
	}
	x = 0
	D = n
	a6 = b + 68
	a7 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	c = Fn12971(m, D, a6, a7)
	a = m.M
	if x == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aA = 0
	if c == aA {
		cJ = aA
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	dk = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < be {
		goto ah
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = be + 1
ah:
	dm = m.G5
	aB = 183
	y = m.Env.PyLong_FromLong(m, int32(43))
	a = m.M
	if y != 0 {
		goto ai
	}
	f = dm
	g = c
	h = aA
	i = 0
	j = aB
	goto a
aj:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ak
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, a0, dg)
	a = m.M
	if dh == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a1 = Fn12978(m, ax)
	a = m.M
	if a1 == 0 {
		goto y
	}
	n = a1
	goto k
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
al:
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[351])))
	ax = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[352])))
	db = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, da, ax, db)
	a = m.M
	if C == 0 {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		n = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	n = C
	goto k
t:
	if l2 != 1 {
		goto ae
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	c8 = m.G30
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aS {
		goto an
	}
	c9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c9))) = aS + 1
an:
	aT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aw = aT
	goto m
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto b
u:
	c0 = m.G1
	c1 = Fn13018(m, l3, l1+l2<<2, b+64, b+56, l2, as, c0+84006)
	a = m.M
	if c1 < 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM != 0 {
		au = aM
		goto ao
	}
	c2 = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aN {
		goto ap
	}
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c3))) = aN + 1
ap:
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	au = aO
ao:
	if l2 != 0 {
		aw = au
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c4 != 0 {
		aw = au
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 84006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 125401
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, U+124823, b+32)
	a = m.M
	goto e
ad:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	goto u
af:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a2 + 1
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	x = az
	D = ay
	a6 = b + 64
	a7 = 2
	goto ag
ai:
	bf = 0
	bg = m.Env.PySequence_Contains(m, c, y)
	a = m.M
	if bg < bf {
		ac = y
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if bg != 1 {
		goto at
	}
	bn = 43
au:
	dp = m.G5
	bo = m.Env.PyLong_FromLong(m, bn)
	a = m.M
	if bo != 0 {
		goto av
	}
	bp = 0
	f = dp
	g = c
	h = bp
	i = bp
	j = 184
	goto a
aw:
	f = d
	g = am
	h = 0
	i = an
	j = ao
	goto a
E:
	f = cE
	g = cF
	h = cG
	i = cH
	j = cI
	goto a
F:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	cE = cy
	cF = cA
	cG = cB
	cH = cC
	cI = cD
	goto E
n:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		cE = d
		cF = K
		cG = L
		cH = N
		cI = O
		goto E
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		f = d
		g = K
		h = L
		i = N
		j = O
		goto a
	}
	cy = d
	cz = J
	cA = K
	cB = L
	cC = N
	cD = O
	goto F
o:
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if H == 0 {
		goto aw
	}
	J = H
	K = am
	L = H
	N = an
	O = ao
	goto n
H:
	ct = 0
	H = ct
	am = c
	an = ct
	I = c
	ao = 186
	goto o
p:
	f = d
	g = k
	h = aJ
	i = 0
	j = 187
	goto a
d:
	J = ai
	K = k
	L = aj
	N = ak
	O = al
	goto n
I:
	ai = e
	aj = e
	ak = l
	al = 190
	goto d
J:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		ai = ad
		aj = af
		ak = ag
		al = ah
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		ai = ad
		aj = af
		ak = ag
		al = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ai = ad
	aj = af
	ak = ag
	al = ah
	goto d
K:
	P = d
	ap = k
	Q = ab
	R = l
	S = l
	goto v
q:
	H = e
	am = k
	an = l
	I = aH
	ao = aI
	goto o
ax:
	aH = B
	aI = 190
	goto q
ay:
	co = 0
	cp = 187
	if q != 0 {
		ad = t
		ae = q
		af = co
		ag = co
		ah = cp
		goto J
	}
	cq = 0
	J = t
	K = k
	L = cq
	N = cq
	O = cp
	goto n
C:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	d8 = m.G5
	if ck <= 1073741823 {
		goto az
	}
	f = d8
	g = c
	h = bf
	i = 0
	j = aB
	goto a
L:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aA:
	bt = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[351])))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[353])))
	du = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aC, du)
	a = m.M
	if E == 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		A = E
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bu + 1
	A = E
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	aD = 0
	if k != 0 {
		goto aC
	}
	f = d
	g = c
	h = aD
	i = 0
	j = 186
	goto a
at:
	dn = m.G5
	z = m.Env.PyLong_FromLong(m, int32(47))
	a = m.M
	if z == 0 {
		bj = 0
		f = dn
		g = c
		h = bj
		i = bj
		j = aB
		goto a
	}
	bk = m.Env.PySequence_Contains(m, c, z)
	a = m.M
	if bk < 0 {
		ac = z
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	do = m.G5
	if bk != 1 {
		d = do
		goto L
	}
	bn = 47
	goto au
av:
	dq = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bq {
		goto Q
	}
	dr = m.G5
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = br
	if br != 0 {
		goto Q
	}
	ds = m.G5
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
Q:
	d = bo
	goto L
aB:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aD
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bv, dw)
	a = m.M
	if dx == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bw = Fn12978(m, aC)
	a = m.M
	if bw == 0 {
		goto H
	}
	A = bw
	goto M
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[351])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[355])))
	dB = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aE, dB)
	a = m.M
	if F == 0 {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		o = F
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
	o = F
S:
	dF = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[356])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bI == 0 {
		goto aF
	}
	dH = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, o, bH)
	a = m.M
	p = dH
aG:
	if p != 0 {
		goto aH
	}
	bJ = 0
	H = bJ
	am = k
	an = bJ
	I = o
	ao = 187
	goto o
aE:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aI
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bF, dD)
	a = m.M
	if dE == 0 {
		aJ = aD
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bG = Fn12978(m, aE)
	a = m.M
	if bG == 0 {
		aJ = aD
		goto p
	}
	o = bG
	goto S
aF:
	dI = m.Env.PyObject_GetAttr(m, o, bH)
	a = m.M
	p = dI
	goto aG
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dK = m.G43
	if dJ == dK {
		goto aJ
	}
	t = p
	q = 0
	bQ = b + 64 | 4
	bR = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	dM = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[357])))
	if u == 0 {
		goto ay
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bS + 1
aL:
	l = m.Env.PyObject_Vectorcall(m, t, bQ, bR, u)
	a = m.M
	if q == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if l != 0 {
		goto aM
	}
	aJ = 0
	goto p
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto W
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	t = aF
	q = aG
	bQ = b + 64
	bR = 2
	goto aK
aM:
	dN = m.G5
	if d != dN {
		goto aP
	}
	ab = 0
s:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cj + 1
	goto K
aP:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[358])))
	e = Fn12962(m, dP)
	a = m.M
	if e == 0 {
		f = d
		g = k
		h = 0
		i = l
		j = 189
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+87)))
	if dR&1 == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(b0) {
		goto aS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = dS * (1 - b0&3)
X:
	if Y != -1 {
		goto aT
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV != 0 {
		goto I
	}
aT:
	v = m.Env.PyUnicode_FromOrdinal(m, Y)
	a = m.M
	if v == 0 {
		goto I
	}
	dW = m.G1
	b1 = 190
	Z = m.Env.PyObject_ASCII(m, v)
	a = m.M
	if Z == 0 {
		aH = v
		aI = b1
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[359])))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = m.G17
	if dY == dZ {
		r = Z
		goto aU
	}
	b2 = Fn13033(m, Z, dX)
	a = m.M
	if b2 == 0 {
		aH = v
		aI = b1
		goto q
	}
	r = b2
aU:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	b5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = Fn13038(m, b+84, 3, d2+86, b6<<25>>31+int32(uint32(b6)>>2)&7)
	a = m.M
	if B != 0 {
		goto aV
	}
	ad = e
	ae = r
	af = e
	ag = l
	ah = 190
	goto J
aR:
	dU = Fn13037(m, d)
	a = m.M
	Y = dU
	goto X
aS:
	dT = m.Env.PyLong_AsLong(m, d)
	a = m.M
	Y = dT
	goto X
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto Z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d3 = m.G87
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	w = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[363])))
	if w == 0 {
		goto ax
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca + 1
aW:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[364])))
	aa = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483645), w)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if aa == 0 {
		f = d
		g = k
		h = e
		i = l
		j = 190
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		ab = e
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		ab = e
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = e
	goto s
az:
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	cm = m.G5
	G = 0
	cn = 183
	if cl == G {
		cy = cm
		cz = ac
		cA = c
		cB = G
		cC = G
		cD = cn
		goto F
	}
	f = cm
	g = c
	h = G
	i = G
	j = cn
	goto a
}
