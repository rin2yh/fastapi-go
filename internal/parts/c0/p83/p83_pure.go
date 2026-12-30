//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p82"
	"unsafe"
)

func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 57307
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aT = v + 5792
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
	aV = v + 24710
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, v+98279, b)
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
	Fn393(m, a0+57288, 2762, a0+1936)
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
	Fn393(m, cp+57288, p, cp+1936)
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
	ba = Fn404(m, B, a7, a8)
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
	a2 = Fn415(m, ah)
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
	cE = Fn529(m, l3, l1+l2<<2, b+64, aa, b+80, l2, W, cD+57307, aa)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 57307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 98896
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+98279, b+32)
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
	aT = v + 6863
	goto ad
ae:
	aU = 1
	goto af
ag:
	aV = v + 98896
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
	Fn393(m, co+57288, z, co+1936)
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
	Fn393(m, ch+57288, P, ch+1936)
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
	bU = Fn404(m, D, bS, bT)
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
	bA = Fn600(m, u, dC)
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
	bG = Fn415(m, an)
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
	cc = Fn404(m, F, ca, cb)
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
	b5 = Fn415(m, aq)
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
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dv = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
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
	cf = Fn2256(m, l3, l1+l2<<2, b+80, 0, b+64, ao, U, ce+67878, ap)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 67878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 24710
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, P+98279, b+32)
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
	Fn1958(m, cc+67844, 875, cc+1003)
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
	Fn1958(m, bV+67844, w, bV+1003)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 67878
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24710
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+98279, b)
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[17])))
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
	Fn1958(m, bT+67844, q, bT+1003)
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
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[18])))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[19])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[20])))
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
	c = Fn1968(m, y, a7, a8, a9)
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
	aZ = Fn1978(m, ac)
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
	Fn1958(m, bQ+67844, v, bQ+1003)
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
	bu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[21])))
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
	Fn1958(m, bq+67844, 880, bq+1003)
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
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[22])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[21])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[21])))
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
	db = Fn2336(m, o)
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
	bE = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[21])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[24])))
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
	do = Fn2336(m, p)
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
func Fn2402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, cR, b, c, cS, cT, aQ, an, cU, cV, cW, cX, aR, ao, cY, aS int32
	var cZ, c0, h, c1, c2, c3, c4, aT, aU, ap, aq, ar, aV, aW, aX, aY int32
	var aZ, a0, a1, u, a2, as, c5, c6, k, a3, a4, a5, a6, c7, a7, a8 int32
	var c8, c9, da, a9, db, ba, V, bb, bc, at, W, dc, dd, de, df, y int32
	var X, bd, be, bf, bg, dg, au, dh, I, bh, bi, di, dj, dk, bj, av int32
	var o, dl, dm, Y, Z, bk, bl, bm, bn, J, z, bo, bp, dn, bq, K int32
	var br, bs, bt, bu, bv, bw, bx, v, by, do, dp, dq, dr, bz, L, bA int32
	var bB, bC, bD, ds, aw, w, dt, bE, ax, bF, ay, bG, du, N, O, P int32
	var x, bH, dv, dw, dx, dy, A, bI, bJ, bK, bL, bM, bN, dz, aa, bO int32
	var bP, az, aA, B, C, bQ, ab, bR, bS, bT, bU, bV, bW, bX, p, q int32
	var r, ac, bY, bZ, s, aB, b0, D, b1, E, b2, l, d, b3, dA, aC int32
	var dB, Q, b4, b5, dC, dD, dE, b6, n, dF, b7, dG, b8, dH, dI, g int32
	var b9, ca, dJ, dK, dL, dM, cb, dN, cc, aD, cd, aE, aF, ce, cf, aG int32
	var cg, dO, R, ch, aH, aI, ci, dP, cj, aJ, F, dQ, dR, dS, ad, aK int32
	var ck, aL, cl, dT, cm, aM, cn, dU, co, S, aN, dV, ae, cp, cq, dW int32
	var dX, af, cr, cs, ct, cu, cv, cw, ag, cx, T, dY, dZ, d0, d1, cy int32
	var cz, cA, d2, d3, d4, d5, ah, d6, ai, d7, d8, aj, cB, d9, ea, eb int32
	var ec, aO, G, cC, cD, cE, cF, cG, ed, aP, e, f, ak, cH, cI, i int32
	var j, al, cJ, cK, U, t, am, cL, cM, cN, cO, ee, cP, ef, cQ int32
	var eg float64
	var eh, ei, ej int64
	_ = dX
	H = 0
	cR = m.G0
	b = cR - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cS {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		cQ = H
	}
aa:
	m.G0 = b + 48
	return cQ
h:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cQ = ef
	goto aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto h
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if am == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == 0 {
		goto c
	}
	cP = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, cP+66402, U, cP+1003)
	a = m.M
	goto c
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if al == 0 {
		U = i
		t = j
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		U = i
		t = j
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		U = i
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = i
	t = j
	goto d
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 0 {
		i = e
		j = f
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		i = e
		j = f
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		i = e
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	i = e
	j = f
	goto b
z:
	Fn1960(m, l1, q, p, r)
	a = m.M
	e = 957
	f = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	goto c
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ac == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s != 0 {
		goto ab
	}
	b0 = 0
	l = b0
	d = b0
n:
	b3 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[25])))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aC, dB)
	a = m.M
	if Q == 0 {
		goto ac
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		n = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
	n = Q
A:
	dF = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if b8 == 0 {
		goto ad
	}
	dH = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, n, b7)
	a = m.M
	g = dH
ae:
	if g != 0 {
		goto af
	}
	Fn1960(m, l1, q, p, r)
	a = m.M
	e = 957
	f = n
	goto a
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aA
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if ab == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	if B == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if C == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	if aY == a1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2 + 1
ag:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	k = m.Env.PyObject_VectorcallMethod(m, c6, b, int32(-2147483647), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = 950
	if k == a5 {
		e = a6
		f = as
		goto a
	}
	c7 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[28])))
	if k != a7 {
		goto ah
	}
	V = 0
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if V == at {
		goto D
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	y = Fn1968(m, df, b+4, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1910(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	if y != 0 {
		goto ai
	}
	U = 951
	t = at
	goto d
Z:
	if l2 != 0 {
		goto aj
	}
	e = 960
	f = 0
	goto a
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aV
	if l2 == aV {
		p = ap
		q = aq
		r = ar
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aW {
		az = l2
		aA = ap
		B = aq
		C = ar
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW + 1
	az = l2
	aA = ap
	B = aq
	C = ar
	goto o
X:
	cT = m.G5
	if l2 == cT {
		goto ak
	}
	aQ = 948
	an = 0
	if l2 == an {
		e = aQ
		f = an
		goto a
	}
	cU = m.G1
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+64609)
	a = m.M
	e = aQ
	f = an
	goto a
ak:
	cX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[14])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aS == 0 {
		goto al
	}
	cZ = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, ao, aR)
	a = m.M
	h = cZ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h != 0 {
		goto an
	}
	i = 950
	j = 0
	goto b
al:
	c0 = m.Env.PyObject_GetAttr(m, ao, aR)
	a = m.M
	h = c0
	goto am
an:
	c1 = m.G31
	if h == c1 {
		goto G
	}
	c2 = m.G30
	if h == c2 {
		goto G
	}
	c3 = m.G5
	if h != c3 {
		goto ao
	}
G:
	c4 = m.G31
	aY = base.B2i32(h == c4)
	goto B
ao:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aT <= aU {
		aY = aU
		goto B
	}
	e = 950
	f = aT
	goto a
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aX {
		aP = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX + 1
	aP = l2
	goto k
D:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	bg = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[18])))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[30])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if I == bf {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bh + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	o = I
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto as
	}
	J = o
	z = 0
	bo = b + 4
	bp = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	bq = 0
	K = Fn1968(m, J, bo, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if z == bq {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if K != 0 {
		goto au
	}
	e = 952
	f = bt
	goto a
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G36
	if a8 == c8 {
		c9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
		V = (c9 ^ -1) & 1
		goto r
	}
	da = m.G35
	if a8 == da {
		eg = *(*float64)(unsafe.Add(a, uint32(k)+8))
		V = base.F64_ne(eg, float64(0))
		goto r
	}
	a9 = 0
	db = m.Env.PyObject_RichCompare(m, k, a7, int32(3))
	a = m.M
	ba = Fn2269(m, db)
	a = m.M
	if ba < a9 {
		e = a6
		f = a9
		goto a
	}
	V = ba
	goto r
ai:
	X = 0
	Fn2007(m, y, X, X, X)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = 951
	j = X
	goto b
ap:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto J
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bi, dj)
	a = m.M
	if dk != 0 {
		goto av
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	e = 952
	f = bj
	goto a
J:
	av = Fn1978(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	if av != 0 {
		o = av
		goto ar
	}
	e = 952
	f = 0
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
as:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bk + 1
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	J = Z
	z = Y
	bo = b
	bp = 2
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
ay:
	eh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	bz = 0
	L = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483643), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if L == 0 {
		e = 953
		f = bz
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = ds
az:
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	if w == 0 {
		goto aA
	}
	dt = m.G5
	if w != dt {
		goto aB
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bE != 0 {
		aw = bE
		goto az
	}
	ax = 0
	N = ax
	O = ax
	P = ax
aC:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH + 1
aD:
	ei = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ei
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dw
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	A = m.Env.PyObject_VectorcallMethod(m, dy, b, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	if A == bK {
		p = N
		q = O
		r = P
		goto l
	}
	bL = Fn2298(m, l0, A, b+44)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if bL == 1 {
		goto aE
	}
	if bL != 0 {
		p = N
		q = O
		r = P
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = dz
	aA = N
	B = O
	C = P
	goto o
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG + 1
aG:
	du = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	N = w
	O = ay
	P = du
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
ab:
	D = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b1 + 1
aH:
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	if E == 0 {
		l = 0
		d = D
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		l = E
		d = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b2 + 1
	l = E
	d = D
	goto n
ac:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aI
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, b5, dD)
	a = m.M
	if dE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	b6 = Fn1978(m, aC)
	a = m.M
	if b6 == 0 {
		goto z
	}
	n = b6
	goto A
ad:
	dI = m.Env.PyObject_GetAttr(m, n, b7)
	a = m.M
	g = dI
	goto ae
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if d == g {
		ae = 1
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+84))
	if -1 < dK {
		goto v
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dL&64 == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	if -1 < cb {
		goto R
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if dN&64 == 0 {
		goto R
	}
	cc = 1
	if d == g {
		R = cc
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aD == 0 {
		goto aJ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= cd {
		goto aK
	}
	ch = 0
aL:
	ae = ch
u:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto S
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if s == 0 {
		goto T
	}
	dW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if dW == l {
		goto T
	}
	dX = m.Env.PyException_SetTraceback(m, s, l)
	a = m.M
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = s
	if af == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	if ae != 0 {
		goto aM
	}
	Fn1960(m, l1, q, p, r)
	a = m.M
	e = 955
	f = ag
	goto a
v:
	dV = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	ae = dV
	goto u
R:
	if cb&67108864 == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aH {
		goto aN
	}
	aN = 0
U:
	ae = aN
	goto u
e:
	ch = R
	goto aL
aJ:
	aG = d
aO:
	if aG == 0 {
		goto aP
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if cg != g {
		aG = cg
		goto aO
	}
	R = cc
	goto e
aK:
	aE = aD + 16
	aF = cd + -1
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)))
	cf = base.B2i32(ce == g)
	if ce == g {
		R = cf
		goto e
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto aQ
	}
	R = cf
	goto e
aP:
	dO = m.G14
	R = base.B2i32(g == dO)
	goto e
aN:
	aI = g + 16
	ci = aH
aR:
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d == dP {
		goto aS
	}
	cj = ci + -1
	if cj != 0 {
		aI = aI + 4
		ci = cj
		goto aR
	}
	aJ = 0
aT:
	F = *(*int32)(unsafe.Add(a, uint32(g+16+aJ<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if dS&64 == 0 {
		goto f
	}
	ad = 1
	if d == F {
		S = ad
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK == 0 {
		goto aU
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if ck < 1 {
		goto f
	}
	aL = aK + 16
	cl = ck
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dT == F {
		S = ad
		goto g
	}
	cm = cl + -1
	if cm == 0 {
		goto f
	}
	aL = aL + 4
	cl = cm
	goto aV
aS:
	aN = 1
	goto U
g:
	aN = S
	goto U
aW:
	S = 0
	goto g
f:
	co = aJ + 1
	if co != aH {
		aJ = co
		goto aT
	}
	goto aW
aU:
	aM = d
aX:
	if aM == 0 {
		goto aY
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cn != F {
		aM = cn
		goto aX
	}
	S = ad
	goto g
aY:
	dU = m.G14
	if F == dU {
		S = ad
		goto g
	}
	goto f
aM:
	cx = m.G1
	Fn1958(m, cx+66368, 955, cx+1003)
	a = m.M
	Fn1959(m, l1, b+36, b+32, b+40)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = m.G31
	if T == dY {
		goto V
	}
	dZ = m.G30
	if T == dZ {
		goto V
	}
	d0 = m.G5
	if T != d0 {
		goto aZ
	}
V:
	d1 = m.G31
	cA = base.B2i32(T == d1)
a0:
	if cA != 0 {
		goto a1
	}
	d2 = m.Env.PyThreadState_Get(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2003(m, d2, d3, d4, d5)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn1960(m, l1, q, p, r)
	a = m.M
	e = 959
	f = ah
	goto a
aZ:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if cy <= cz {
		cA = cz
		goto a0
	}
	Fn1960(m, l1, q, p, r)
	a = m.M
	e = 958
	f = cy
	goto a
a1:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1910(m, d6)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn1910(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1910(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn1960(m, l1, q, p, r)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB + 1
a2:
	ej = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[33])))
	aO = 0
	G = m.Env.PyObject_VectorcallMethod(m, ec, b, int32(-2147483643), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	Fn1910(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cC = 960
	if G == aO {
		i = cC
		j = ai
		goto b
	}
	cD = Fn2298(m, l0, G, b+44)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cG
	if cD == 1 {
		goto a3
	}
	if cD != 0 {
		i = cC
		j = cG
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = ed
	goto k
a3:
	Fn1996(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
}
func Fn2569(m *base.Module) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	U = Fn2587(m, b+156, b+160, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = U
	if U == 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	O = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	W = Fn2587(m, b+152, b+160, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))) = W
	if W == V {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	P = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	Y = Fn2587(m, b+148, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56]))) = Y
	if Y == X {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	Q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	be = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	aa = Fn2587(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58]))) = aa
	if aa == Z {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	ab = Fn2587(m, b+140, b+160, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	ac = Fn2587(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	ex = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ex
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	ad = Fn2587(m, b+132, b+160, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = ad
	if ad == 0 {
		goto a
	}
	g = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ey
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	ae = Fn2587(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	ez = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ez
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	af = Fn2587(m, b+124, b+160, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	ag = Fn2587(m, b+120, b+160, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))) = ag
	if ag == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	ah = Fn2587(m, b+116, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	ai = Fn2587(m, b+112, b+160, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	aj = Fn2587(m, b+108, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	ak = Fn2587(m, b+104, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108]))) = ak
	if ak == 0 {
		goto a
	}
	C = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	al = Fn2587(m, b+100, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	am = Fn2587(m, b+96, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	an = Fn2587(m, b+92, b+160, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	ao = Fn2587(m, b+88, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	ap = Fn2587(m, b+84, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	cU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	aq = Fn2587(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[135])))
	ar = Fn2587(m, b+76, b+160, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	as = Fn2587(m, b+72, b+160, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[141])))
	at = Fn2587(m, b+68, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	df = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	au = Fn2587(m, b+64, b+160, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144]))) = au
	if au == 0 {
		goto a
	}
	h = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	av = Fn2587(m, b+60, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))) = av
	if av == 0 {
		goto a
	}
	i = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	aw = Fn2587(m, b+56, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153]))) = aw
	if aw == 0 {
		goto a
	}
	j = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	ax = Fn2587(m, b+52, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157]))) = ax
	if ax == 0 {
		goto a
	}
	k = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	ay = Fn2587(m, b+48, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	aA = Fn2587(m, b+44, b+160, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166]))) = aA
	if aA == 0 {
		goto a
	}
	v = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	aB = Fn2587(m, b+40, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	aC = Fn2587(m, b+36, b+160, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173]))) = aC
	if aC == 0 {
		goto a
	}
	w = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	aD = Fn2587(m, b+32, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178]))) = aD
	if aD == 0 {
		goto a
	}
	J = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	aE = Fn2587(m, b+28, b+160, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	aF = Fn2587(m, b+24, b+160, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185]))) = aF
	if aF == 0 {
		goto a
	}
	K = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[187])))
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[188])))
	aG = Fn2587(m, b+20, b+160, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189]))) = aG
	if aG == 0 {
		goto a
	}
	L = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[191])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	aH = Fn2587(m, b+16, b+160, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[193]))) = aH
	if aH == 0 {
		goto a
	}
	y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	aI = Fn2587(m, b+12, b+160, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197]))) = aI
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
func Fn3303(m *base.Module, l0 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[198]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[199]))) = O
	ae = 0
	if O != 0 {
		goto G
	}
	c = ae
	b = 1
a:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[198])))
	if dZ == 0 {
		goto H
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[199])))
	if c^1|base.B2i32(d1 == 0) != 0 {
		goto c
	}
	d2 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[200])))
	if J == 0 {
		goto e
	}
	d3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[201])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[199])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[198])))
	if ad == 0 {
		goto d
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[198]))) = 0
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
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[198])))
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
	m.Env.PyErr_SetString(m, cH, cF+97079)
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
	aR = m.Env.PyImport_AddModuleRef(m, aQ+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[202]))) = aR
	if aR == 0 {
		c = ae
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[203]))) = aT
	if aT == 0 {
		c = ae
		b = 1
		goto a
	}
	aU = 0
	af = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[198])))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[202])))
	cK = m.Env.PyObject_SetAttrString(m, cI, af+83040, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah + 51285
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah + 50801
	aW = e + 32
	cM = m.Env.PyOS_snprintf(m, aW, int32(200), ah+74492, e)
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
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[204]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+98896, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[205]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	aj = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+98896, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[206]))) = a4
	if a4 == aj {
		c = aj
		b = 1
		goto a
	}
	ak = 0
	a5 = 1
	cP = m.G1
	a6 = m.Env.PyUnicode_DecodeUTF8(m, cP+311568, a5, ak)
	a = m.M
	if a6 == ak {
		goto g
	}
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[207]))) = a6
	P = 28
	al = a5
S:
	a7 = m.G1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+311520+P+-24))))
	a8 = cR & 31
	a9 = 0
	ba = m.Env.PyUnicode_DecodeUTF8(m, a7+311568+al, a8, a9)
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
	*(*int32)(unsafe.Add(a, uint32(cS+799492+P))) = bb
	bc = P + 4
	if bc != 72 {
		P = bc
		al = al + a8
		goto S
	}
	g = 1
	h = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[207])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = h
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[208])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = h
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[209])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = h
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[210])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = h
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[211])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = h
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[212])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = h
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[213])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = h
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[214])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = h
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[215])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = h
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[216])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = h
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[217])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = h
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[218])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = h
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[219])))
	if du == 0 {
		goto T
	}
	am = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[198])))
	dw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[208])))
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
	dA = m.Env.PyDict_GetItemString(m, an, dz+51285)
	a = m.M
	if dA != 0 {
		goto U
	}
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[198])))
	dC = m.Env.PyDict_SetItemString(m, an, bd+51285, dB)
	a = m.M
	if dC < 0 {
		goto f
	}
U:
	be = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[199])))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[217])))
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
	Fn3302(m, ap)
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
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[199])))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[217])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[217])))
	j = Fn3304(m, dL)
	a = m.M
	if j == 0 {
		c = p
		b = o
		goto a
	}
	dM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[215])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[211])))
	F = Fn3304(m, dR)
	a = m.M
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	z = Fn3305(m, k, e+36)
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
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[199])))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[216])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[199])))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[213])))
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
	aA = m.Env.PyCode_NewEmpty(m, bV+1982, bV+51280, b)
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
	m.Env.PyErr_SetString(m, d8, d6+51280)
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
	u = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[200]))) = Z
	*(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[201]))) = 274877906945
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
	b4 = m.Env.PyCode_NewEmpty(m, b3+1982, b3+51280, b)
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
	q = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[201])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[220])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[220]))) = cj
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[200]))) = aH
	ek = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[201])))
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[201])))
	cr = em
at:
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[201]))) = cr + 1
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
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, cC, b, c, cD, cE, ao, aH, cF, cG, cH, aI, aJ, aK, aL, aM int32
	var aN, aO, ap, aP, aQ, aR, u, aS, aq, cI, cJ, g, aT, aU, cK, cL int32
	var cM, cN, aV, aW, aX, aY, aZ, a0, j, cO, a1, cP, a2, cQ, cR, e int32
	var cS, cT, cU, cV, a3, a4, a5, a6, a7, ar, cW, cX, w, a8, as, a9 int32
	var ba, x, bb, at, cY, cZ, h, bc, bd, be, bf, bg, c0, c1, au, bh int32
	var av, bi, bj, bk, F, G, bl, bm, c2, bn, aw, c3, bo, c4, c5, d int32
	var c6, c7, D, bp, H, bq, c8, br, c9, da, db, ax, I, bs, bt, bu int32
	var bv, dc, ay, v, dd, bw, az, bx, aA, by, de, J, K, L, df, bz int32
	var aB, bA, bB, N, bC, bD, bE, dg, dh, di, bF, aC, bG, bH, dj, bI int32
	var bJ, bK, O, bL, P, bM, bN, dk, dl, Q, bO, bP, dm, bQ, aD, dn int32
	var bR, do, dp, i, bS, dq, dr, ds, R, bT, aE, bU, bV, bW, bX, bY int32
	var dt, aF, du, dv, S, dw, dx, dy, T, bZ, b0, b1, dz, dA, dB, U int32
	var b2, V, dC, dD, k, W, dE, dF, dG, dH, b3, b4, b5, b6, b7, X int32
	var b8, Y, dI, dJ, l, dK, dL, dM, dN, b9, ca, dO, dP, dQ, cb, cc int32
	var cd, y, ce, dR, Z, dS, cf, dT, cg, dU, dV, z, ch, dW, dX, ci int32
	var aa, cj, ck, cl, cm, cn, dY, dZ, d0, d1, ab, ac, ad, A, B, C int32
	var d2, ae, af, ag, ah, co, ai, aj, ak, al, cp, cq, n, o, p, q int32
	var r, am, cr, cs, s, t, E, an, ct, cu, cv, cw, cx, cy, d3, cz int32
	var aG, d4, cA, cB int32
	f = 0
	cC = m.G0
	b = cC - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cD {
	case 0:
		goto R
	case 1:
		goto S
	default:
		cA = b
		cB = f
	}
T:
	m.G0 = cA + 48
	return cB
r:
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	cA = aG
	cB = d4
	goto T
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3481(m, l0)
	a = m.M
	aG = b
	goto r
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
h:
	if t == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == 0 {
		goto g
	}
	cz = m.G1
	Fn3609(m)
	a = m.M
	Fn3470(m, cz+5450, E, cz+1529)
	a = m.M
	goto g
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		s = p
		t = q
		E = r
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cr {
		s = p
		t = q
		E = r
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	if cs != 0 {
		s = p
		t = q
		E = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	s = p
	t = q
	E = r
	goto b
a:
	p = 0
	q = n
	r = o
	goto c
s:
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cp {
		p = ai
		q = aj
		r = ak
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		p = ai
		q = aj
		r = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = ai
	q = aj
	r = ak
	goto c
t:
	ai = 0
	aj = co
	ak = 137
	al = d
	goto s
k:
	if ah == 0 {
		p = ae
		q = af
		r = ag
		goto c
	}
	ai = ae
	aj = af
	ak = ag
	al = ah
	goto s
u:
	O = 0
	Fn3447(m, O)
	a = m.M
	Fn3447(m, O)
	a = m.M
	Fn3447(m, O)
	a = m.M
	bL = m.G1
	Fn3470(m, bL+5429, 139, bL+1529)
	a = m.M
	Fn3605(m, l1, b+32, b+24, b+28)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bM + 1
U:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[221])))
	Q = m.Env.PyObject_VectorcallMethod(m, dl, b+40, int32(-2147483647), bN)
	a = m.M
	Fn3447(m, P)
	a = m.M
	if Q != 0 {
		goto V
	}
	ac = O
	ad = 141
l:
	A = ac
	B = 0
	C = ad
d:
	Fn3608(m, l1, bI, bJ, bK)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = A
	af = B
	ag = C
	ah = d2
	goto k
v:
	ap = aL
	aP = aM
	aQ = aN
	aR = aO
w:
	switch ap {
	case 0:
		goto W
	default:
	}
	Fn3447(m, aP)
	a = m.M
	Fn3447(m, aQ)
	a = m.M
	Fn3447(m, aR)
	a = m.M
	ap = 0
	goto w
X:
	aL = 1
	aM = aJ
	aN = aI
	aO = aK
	goto v
Y:
	aL = 0
	aM = f
	aN = f
	aO = f
	goto v
S:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto X
	}
	bI = aJ
	bJ = aI
	bK = aK
	goto u
R:
	cE = m.G5
	if l2 == cE {
		goto Y
	}
	ao = 0
	aH = 125
	if l2 == ao {
		n = ao
		o = aH
		goto a
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+64609)
	a = m.M
	n = ao
	o = aH
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bE + 1
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	bF = 0
	aC = m.Env.PyObject_VectorcallMethod(m, di, b+40, int32(-2147483646), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aC != 0 {
		goto ab
	}
	n = bF
	o = 154
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = b
	goto r
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
ad:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	g = m.Env.PyObject_VectorcallMethod(m, cJ, b+40, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if g == 0 {
		s = aq
		t = 0
		E = 133
		goto b
	}
	cK = m.G31
	if g == cK {
		goto z
	}
	cL = m.G30
	if g == cL {
		goto z
	}
	cM = m.G5
	if g != cM {
		goto ae
	}
z:
	cN = m.G31
	aX = base.B2i32(g == cN)
af:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aX == a0 {
		goto Z
	}
	cO = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[224])))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a2 == 0 {
		goto ag
	}
	cQ = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, a1)
	a = m.M
	e = cQ
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto ai
	}
	n = 0
	o = 134
	goto a
ag:
	cR = m.Env.PyObject_GetAttr(m, j, a1)
	a = m.M
	e = cR
	goto ah
aj:
	ae = aV
	af = 0
	ag = 133
	ah = g
	goto k
ae:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aW < aV {
		goto aj
	}
	aX = aW
	goto af
ai:
	cS = m.G31
	if e == cS {
		goto B
	}
	cT = m.G30
	if e == cT {
		goto B
	}
	cU = m.G5
	if e != cU {
		goto ak
	}
B:
	cV = m.G31
	a5 = base.B2i32(e == cV)
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	if a5 == ar {
		goto am
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[225])))
	w = Fn3464(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	a8 = 135
	if w == 0 {
		n = ar
		o = a8
		goto a
	}
	as = 0
	Fn3502(m, w, as, as)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = as
	o = a8
	goto a
am:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
an:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	h = m.Env.PyObject_VectorcallMethod(m, cZ, b+40, int32(-2147483647), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	be = 136
	if h == 0 {
		n = at
		o = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ao:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	au = m.Env.PyObject_VectorcallMethod(m, c1, b+40, int32(-2147483647), bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh < 1073741824 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
n:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if au == F {
		n = F
		o = be
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	if G == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	c2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[228])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bo == 0 {
		goto aq
	}
	c4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aw, bn)
	a = m.M
	d = c4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d != 0 {
		goto as
	}
	n = F
	o = 137
	goto a
at:
	ae = a3
	af = 0
	ag = 134
	ah = e
	goto k
ak:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a4 < a3 {
		goto at
	}
	a5 = a4
	goto al
ap:
	av = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bj = av
av:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto n
au:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi
	goto av
aq:
	c5 = m.Env.PyObject_GetAttr(m, aw, bn)
	a = m.M
	d = c5
	goto ar
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G20
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c6 != c7 {
		goto aw
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp <= H {
		goto F
	}
	if H <= bp>>1 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bq + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c8+H<<2))) = D
f:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ay = dc
ay:
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	if v == 0 {
		goto az
	}
	dd = m.G5
	if v != dd {
		goto aA
	}
az:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bw != 0 {
		ay = bw
		goto ay
	}
	az = 0
	J = az
	K = az
	L = az
aB:
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = Fn3604(m, l0, df, b+36)
	a = m.M
	if bz == 1 {
		goto ac
	}
	if bz != 0 {
		bI = J
		bJ = K
		bK = L
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ap = 1
	aP = J
	aQ = K
	aR = L
	goto w
aw:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	ax = 0
	I = m.Env.PyObject_VectorcallMethod(m, db, b+40, int32(-2147483646), ax)
	a = m.M
	if I == ax {
		co = ax
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto f
F:
	br = 0
	c9 = m.Env.PyList_Append(m, d, D)
	a = m.M
	if br <= c9 {
		goto f
	}
	co = br
	goto t
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bx + 1
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = by + 1
aD:
	de = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	J = aA
	K = v
	L = de
	goto aB
ab:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	Fn3447(m, dj)
	a = m.M
	goto g
V:
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	Fn3606(m, l1, b+20, b+16, b+12)
	a = m.M
	dm = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[228])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bR == 0 {
		goto aE
	}
	do = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, aD, bQ)
	a = m.M
	i = do
aF:
	if i == 0 {
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bS + 1
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dq
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	R = m.Env.PyObject_VectorcallMethod(m, ds, b+40, int32(-2147483646), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto p
	}
	aE = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		bV = aE
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU
aH:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if R == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn3447(m, dt)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3447(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3447(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
aI:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b2 + 1
aJ:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[223])))
	k = m.Env.PyObject_VectorcallMethod(m, dD, b+40, int32(-2147483647), V)
	a = m.M
	Fn3447(m, U)
	a = m.M
	W = 149
	if k == V {
		ac = V
		ad = W
		goto l
	}
	dE = m.G31
	if k == dE {
		goto L
	}
	dF = m.G30
	if k == dF {
		goto L
	}
	dG = m.G5
	if k != dG {
		goto aK
	}
L:
	dH = m.G31
	b5 = base.B2i32(k == dH)
aL:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if b5 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b8 + 1
aM:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[231])))
	l = m.Env.PyObject_VectorcallMethod(m, dJ, b+40, int32(-2147483647), Y)
	a = m.M
	Fn3447(m, X)
	a = m.M
	if l != 0 {
		goto aN
	}
	A = 0
	B = Y
	C = W
	goto d
aE:
	dp = m.Env.PyObject_GetAttr(m, aD, bQ)
	a = m.M
	i = dp
	goto aF
e:
	dY = m.Env.PyThreadState_Get(m)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3497(m, dY, dZ, d0, d1)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = ab
	ad = 153
	goto l
N:
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if cb != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		Z = y
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ce + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = dR
aO:
	dS = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[228])))
	dT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if cg == 0 {
		goto aP
	}
	dU = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, Z, cf)
	a = m.M
	z = dU
aQ:
	ch = 152
	if z != 0 {
		goto aR
	}
	A = y
	B = Y
	C = ch
	goto d
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3608(m, l1, dO, dP, dQ)
	a = m.M
	ac = S
	ad = 144
	goto l
J:
	S = 0
	Fn3447(m, S)
	a = m.M
	Fn3447(m, S)
	a = m.M
	dw = m.G25
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn3607(m, l1, dx)
	a = m.M
	if dy == S {
		goto aS
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bZ
	if T == bZ {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3608(m, l1, dz, dA, dB)
	a = m.M
	goto aI
aK:
	b3 = 0
	b4 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b4 < b3 {
		A = b3
		B = k
		C = W
		goto d
	}
	b5 = b4
	goto aL
aN:
	dK = m.G31
	if l == dK {
		goto P
	}
	dL = m.G30
	if l == dL {
		goto P
	}
	dM = m.G5
	if l != dM {
		goto aT
	}
P:
	dN = m.G31
	cb = base.B2i32(l == dN)
	goto N
aT:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b9 <= ca {
		cb = ca
		goto N
	}
	A = b9
	B = l
	C = W
	goto d
aP:
	dV = m.Env.PyObject_GetAttr(m, Z, cf)
	a = m.M
	z = dV
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	ci = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dX, b+40, int32(-2147483646), ci)
	a = m.M
	Fn3447(m, y)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	cl = 0
	if aa == cl {
		A = ci
		B = cl
		C = ch
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
}
func Fn3967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, j, cC, U, V, am, an, aN, ao, aO, ap, aP, aq, aQ, ar int32
	var aR, cD, cE, aS, cF, aT, cG, aU, r, aV, cH, aW, cI, aX, s, aY int32
	var cJ, aZ, cK, a0, t, a1, cL, a2, cM, a3, u, a4, cN, a5, cO, a6 int32
	var v, a7, W, a8, w, a9, X, ba, x, bb, cP, bc, cQ, bd, y, cR int32
	var as, cS, at, cT, au, cU, Y, be, av, aw, bf, ax, bg, ay, bh, az int32
	var bi, cV, bj, cW, bk, bl, cX, bm, cY, cZ, c0, z, c1, bn, c2, bo int32
	var c3, c4, Z, bp, aa, bq, c5, br, c6, K, c7, L, c8, bs, bt, c9 int32
	var da, db, A, B, C, D, E, F, G, H, bu, h, bv, dc, dd, de int32
	var df, ab, bw, bx, by, bz, bA, dg, aA, dh, N, bB, bC, di, dj, dk int32
	var bD, d, dl, bE, dm, bF, dn, do, e, bG, bH, bI, dp, dq, aB, aC int32
	var bJ, bK, bL, bM, f, c, bN, bO, dr, k, bP, i, bQ, bR, bS, bT int32
	var bU, bV, bW, ds, aD, dt, O, bX, bY, du, dv, dw, bZ, ac, P, b0 int32
	var b1, g, dx, dy, aE, aF, b2, b3, b4, b5, l, I, b6, b7, dz, n int32
	var b8, ad, b9, ca, cb, cc, cd, ce, cf, cg, dA, ch, dB, ci, dC, dD int32
	var aG, aH, aI, aJ, ae, cj, ck, o, p, q, cl, cm, af, Q, cn, aK int32
	var co, cp, R, S, cq, cr, ag, cs, T, aL, ah, ct, cu, cv, ai, aj int32
	var dE, dF, dG, ak, aM, al, cw, cx, cy, cz, cA int32
	var J, dH, dI, dJ, dK, dL, dM int64
	_, _, _ = c8, db, dG
	cB = m.G0
	b = cB - 176
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	j = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	dH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	V = 0
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < V {
		ak = V
		goto e
	}
	if am == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 7915
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 24710
	c8 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	bs = L + 5792
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if l2 < 4 {
		goto O
	}
	bt = 5
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, L+98279, b)
	a = m.M
	ak = 0
e:
	aM = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b+128+aM)))
	if al == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
f:
	cy = aM + 4
	if cy != 48 {
		aM = cy
		goto Q
	}
	cz = m.G1
	Fn3792(m, cz+7815, 75, cz+969)
	a = m.M
	cA = 0
R:
	m.G0 = b + 176
	return cA
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 7915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 24710
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aj+98279, b+32)
	a = m.M
	ak = V
	goto e
a:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
S:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ab = m.Env.PyObject_VectorcallMethod(m, df, b+64, int32(-2147483646), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ab != 0 {
		goto T
	}
	ag = 83
g:
	cs = m.G1
	Fn3792(m, cs+7815, ag, cs+969)
	a = m.M
	T = 0
c:
	aL = 0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b+128+aL)))
	if ah == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cv = aL + 4
	if cv != 48 {
		aL = cv
		goto U
	}
	cA = T
	goto R
n:
	switch l2 + -4 {
	case 0:
		av = 0
		goto u
	case 1:
		goto V
	default:
		goto L
	}
o:
	cD = m.G1
	cE = Fn3958(m, l3, l1+l2<<2, b+64, b+128, l2, am, cD+7915)
	a = m.M
	if cE < 0 {
		ak = V
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS != 0 {
		r = aS
		goto W
	}
	cF = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aT {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aT + 1
X:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	r = aU
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV != 0 {
		s = aV
		goto Y
	}
	cH = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aW {
		goto Z
	}
	cI = m.G30
	*(*int32)(unsafe.Add(a, uint32(cI))) = aW + 1
Z:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	s = aX
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY != 0 {
		t = aY
		goto aa
	}
	cJ = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aZ {
		goto ab
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aZ + 1
ab:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a0
	t = a0
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 != 0 {
		u = a1
		goto ac
	}
	cL = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a2 {
		goto ad
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a2 + 1
ad:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	u = a3
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a4 != 0 {
		v = a4
		goto ae
	}
	cN = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a5 {
		goto af
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a5 + 1
af:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	v = a6
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a7 != 0 {
		w = a7
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	w = W
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 != 0 {
		x = a9
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	x = X
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bb != 0 {
		y = bb
		goto ak
	}
	cP = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bc {
		goto al
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bc + 1
al:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	y = bd
ak:
	if 3 < uint32(l2) {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cR != 0 {
		goto am
	}
	ai = l2
	goto b
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	goto q
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	goto r
K:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an
	goto s
am:
	as = l2 + 1
	if as == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+128+as<<2)))
	if cS == 0 {
		ai = as
		goto b
	}
	at = l2 + 2
	if at == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+128+at<<2)))
	if cT == 0 {
		ai = at
		goto b
	}
	au = l2 + 3
	if au == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+128+au<<2)))
	if cU == 0 {
		ai = au
		goto b
	}
	A = y
	B = r
	C = w
	D = x
	E = s
	F = t
	G = u
	H = v
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bf + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bg {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bg + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	if av != 0 {
		bl = av
		goto aw
	}
	cV = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bj {
		goto ax
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bj + 1
ax:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = bk
aw:
	cX = m.G30
	bm = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bm {
		goto ay
	}
	cY = m.G30
	*(*int32)(unsafe.Add(a, uint32(cY))) = bm + 1
ay:
	cZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	c0 = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	if z < 1073741824 {
		goto az
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
aA:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
v:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	Z = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	c5 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < br {
		goto aD
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = br + 1
aD:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	c7 = m.G30
	A = K
	B = bl
	C = Z
	D = aa
	E = c7
	F = K
	G = K
	H = K
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	av = Y
	goto u
aF:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = z + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	if 1073741821 < z {
		goto v
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = z + 3
	goto v
az:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
	if z != 1073741823 {
		goto aF
	}
	goto aA
M:
	bs = L + 6863
	goto N
O:
	bt = 4
	goto P
T:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	bA = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[241])))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[242])))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aA, dh)
	a = m.M
	if N == 0 {
		goto aG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		d = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	d = N
x:
	dl = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[243])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bF == 0 {
		goto aH
	}
	dn = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, bE)
	a = m.M
	e = dn
aI:
	if e != 0 {
		goto aJ
	}
	bG = 0
	aH = bG
	aI = 84
	aJ = bG
	ae = d
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if aH == 0 {
		af = aI
		Q = aJ
		goto i
	}
	o = aH
	p = aI
	q = aJ
d:
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		af = p
		Q = q
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		af = p
		Q = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	af = p
	Q = q
i:
	cn = m.G1
	Fn3792(m, cn+7815, af, cn+969)
	a = m.M
	aK = 0
	if Q == aK {
		T = aK
		goto c
	}
	R = aK
	S = Q
z:
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		T = R
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		T = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = R
	goto c
aG:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto A
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bC, dj)
	a = m.M
	if dk != 0 {
		goto aL
	}
	ag = 84
	goto g
A:
	bD = Fn3813(m, aA)
	a = m.M
	if bD != 0 {
		d = bD
		goto x
	}
	ag = 84
	goto g
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aH:
	do = m.Env.PyObject_GetAttr(m, d, bE)
	a = m.M
	e = do
	goto aI
B:
	cp = m.G1
	Fn3792(m, cp+7815, co, cp+969)
	a = m.M
	R = 0
	S = i
	goto z
j:
	co = 90
	goto B
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G43
	if dp == dq {
		goto aM
	}
	f = e
	c = 0
	bN = b + 64 | 4
	bO = -2147483642
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dr = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[244])))
	if k == 0 {
		goto aO
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bP + 1
aP:
	i = m.Env.PyObject_Vectorcall(m, f, bN, bO, k)
	a = m.M
	if c == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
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
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i != 0 {
		goto aQ
	}
	ag = 84
	goto g
aM:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto F
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	f = aB
	c = aC
	bN = b + 64
	bO = 7
	goto aN
l:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G43
	if dx == dy {
		goto aT
	}
	l = 0
	I = g
	b6 = b + 64 | 4
	b7 = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	dz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[245])))
	if n == 0 {
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b8 + 1
aW:
	ad = m.Env.PyObject_Vectorcall(m, I, b6, b7, n)
	a = m.M
	if l == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto G
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto H
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if ad == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	dA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[246])))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if ci == 0 {
		goto aX
	}
	dC = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, i, ch)
	a = m.M
	aG = dC
aY:
	if aG != 0 {
		R = aG
		S = i
		goto z
	}
	co = 92
	goto B
aO:
	ac = 84
	P = 0
	if c == P {
		o = f
		p = ac
		q = P
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		o = f
		p = ac
		q = P
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		o = f
		p = ac
		q = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = ac
	q = P
	goto d
aQ:
	bW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[241])))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[247])))
	dt = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aD, dt)
	a = m.M
	if O == 0 {
		goto aZ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		g = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
	g = O
	goto l
aZ:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto a0
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bY, dv)
	a = m.M
	if dw == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bZ = Fn3813(m, aD)
	a = m.M
	if bZ != 0 {
		g = bZ
		goto l
	}
	goto j
aT:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b2 + 1
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	l = aF
	I = aE
	b6 = b + 64
	b7 = 4
	goto aU
aV:
	aH = l
	aI = 90
	aJ = i
	ae = I
	goto aK
aX:
	dD = m.Env.PyObject_GetAttr(m, i, ch)
	a = m.M
	aG = dD
	goto aY
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d7 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[248])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 63661
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 98896
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, R+98279, b+48)
	a = m.M
d:
	aA = m.G1
	Fn3792(m, aA+63615, 119, aA+969)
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
	Fn3792(m, cz+63615, f, cz+969)
	a = m.M
	D = 0
	goto h
i:
	cT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[250])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241])))
	ad = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[249])))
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
	cH = Fn3958(m, l3, l1+l2<<2, b+112, b+108, l2, ab, cG+63661)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 63661
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 98896
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, P+98279, b+80)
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
	az = Fn3813(m, ad)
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
	d3 = Fn3973(m)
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
	cu = 24710
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	d4 = m.G25
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ct+49421, b+32)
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
	d = Fn3797(m, F, aJ, aK)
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
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[251])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[252])))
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
	c5 = m.Env.PyErr_Format(m, c4, c2+98363, b)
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
	aZ = 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + aZ
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aY+49421, b+16)
	a = m.M
	r = d
	s = ah
	t = aX
	goto c
au:
	aZ = 98896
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
	db = Fn3972(m, da, 2)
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
	bq = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[251])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[253])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[252])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[253])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[254])))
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
	y = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[255])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[254])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[251])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[256])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[257])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[258])))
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
	cu = 98896
	goto ab
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d4 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[260])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24710
	cX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aU = D + 5792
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
	c0 = m.Env.PyErr_Format(m, cZ, D+98279, b)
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
	Fn5456(m, cP+30741, 600, cP+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 30826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 24710
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+98279, b+32)
	a = m.M
	goto j
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c1 = m.G63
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[261])))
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
	Fn5456(m, cB+30741, l, cB+939)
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
	cS = Fn5575(m, l3, l1+l2<<2, b+80, ar, b+64, l2, an, cR+30826, ar)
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
	Q = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[262])))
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
	T = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[262])))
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
	aU = D + 6863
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[263])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[264])))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[265])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[266])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[267])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[264])))
	az = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[261])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[268])))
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
	bc = Fn5595(m, h, r)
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
	a5 = Fn5459(m, az)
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
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[267])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[269])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[270])))
	dw = m.Env.PyDict_SetItem(m, e, dv, A)
	a = m.M
	if dw < bx {
		aD = bx
		goto u
	}
	by = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[271])))
	dz = m.Env.PyDict_SetItem(m, e, dy, E)
	a = m.M
	if dz < by {
		aD = by
		goto u
	}
	aC = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[272])))
	dC = m.Env.PyDict_SetItem(m, e, dB, d)
	a = m.M
	if dC < aC {
		aD = aC
		goto u
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[273])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[274])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[275])))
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
	bS = Fn5459(m, aE)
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
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	u = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[277])))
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
func Fn5796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[279])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 68817
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 98896
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, W+98279, b)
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
	Fn5725(m, aZ+68810, 167, aZ+2436)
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
	Fn5725(m, cL+68810, j, cL+2436)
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
	c = Fn5724(m, D, a6, a7)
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
	a1 = Fn5731(m, ax)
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
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[280])))
	ax = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[281])))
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
	c1 = Fn5771(m, l3, l1+l2<<2, b+64, b+56, l2, as, c0+68817)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 68817
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, U+98279, b+32)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[280])))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[282])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[283])))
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
	bw = Fn5731(m, aC)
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
	dA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[280])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[284])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[285])))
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
	bG = Fn5731(m, aE)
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
	u = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[286])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[287])))
	e = Fn5715(m, dP)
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[288])))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = m.G17
	if dY == dZ {
		r = Z
		goto aU
	}
	b2 = Fn5786(m, Z, dX)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = Fn5791(m, b+84, 3, d2+86, b6<<25>>31+int32(uint32(b6)>>2)&7)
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
	dU = Fn5790(m, d)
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
	d3 = m.G86
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	w = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[292])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[293])))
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
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, aA, cp, I, aB, ag, aC, ah, aD, ai, cq, cr, aj, aE, ak int32
	var aF, J, cs, ct, cu, al, cv, cw, aG, am, an, aH, cx, aI, aJ, ao int32
	var w, x, cy, cz, cA, cB, aK, cC, aL, K, c, cD, aM, cE, cF, d int32
	var cG, cH, cI, cJ, aN, aO, cK, aP, cL, aQ, cM, cN, k, aR, cO, cP int32
	var cQ, cR, aS, aT, aU, aV, aW, cS, aX, cT, aY, cU, cV, l, cW, cX int32
	var cY, cZ, aZ, a0, a1, a2, a3, c0, a4, c1, a5, c2, c3, p, c4, a6 int32
	var c5, a7, c6, c7, f, L, a8, a9, ap, c8, ba, bb, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, N, dk, aq, O, bc, h, dl, bd, dm int32
	var be, dn, do, g, ar, dp, bf, bg, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, P, dB, as, Q, bh, o, dC, dD, bi, dE, dF, at, bj int32
	var bk, bl, bm, R, bn, bo, bp, bq, br, bs, dG, bt, dH, bu, dI, dJ int32
	var q, dK, bv, dL, bw, dM, dN, e, bx, by, dO, dP, dQ, dR, bz, bA int32
	var bB, u, bC, dS, bD, dT, bE, dU, dV, r, y, au, s, bF, bG, bH int32
	var t, v, dW, dX, dY, bI, bJ, bK, S, av, dZ, d0, d1, bL, bM, d2 int32
	var d3, n, bN, bO, bP, bQ, d4, d5, T, bR, aw, bS, bT, bU, bV, bW int32
	var d6, bX, d7, bY, d8, d9, bZ, b0, b1, b2, b3, U, b4, b5, z, A int32
	var B, V, ax, ay, az, b6, b7, W, X, Y, b8, b9, C, D, Z, aa int32
	var ca, cb, i, j, cc, E, F, cd, ce, ab, cf, cg, ac, ch, ci, G int32
	var ad, ea, eb, ec, ae, cj, ck, af, cl, cm, cn, H int32
	var ed int64
	_, _ = cu, ec
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	ed = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto r
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 24710
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, J+98279, b)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	cn = m.G1
	Fn6457(m, cn+81793, 41, cn+2252)
	a = m.M
	H = 0
h:
	m.G0 = b + 96
	return H
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 24710
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ad+98279, b+32)
	a = m.M
	goto f
X:
	G = w + 2
	goto c
Y:
	G = w + 3
	goto c
i:
	cC = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[296])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aM == 0 {
		goto Z
	}
	cE = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = cE
aa:
	if d != 0 {
		goto ab
	}
	i = 0
	j = 42
a:
	cc = m.G1
	Fn6457(m, cc+81793, j, cc+2252)
	a = m.M
	E = i
	F = 0
ac:
	if E == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		H = F
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		H = F
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		H = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = F
	goto h
t:
	aG = (2 - l2) & 3
	if aG == 0 {
		ao = l2
		goto ad
	}
	am = l2
	an = b + 56 + l2<<2
	aH = aG
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx == 0 {
		G = am
		goto c
	}
	aI = am + 1
	aJ = aH + -1
	if aJ != 0 {
		am = aI
		an = an + 4
		aH = aJ
		goto ae
	}
	ao = aI
ad:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = ao
	x = b + 56 + ao<<2
af:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if cy == 0 {
		G = w
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cz != 0 {
		goto ag
	}
	G = w + 1
	goto c
U:
	al = 0
	cv = m.G1
	cw = Fn6503(m, l3, aB, b+80, al, b+56, l2, I, cv+81865, al)
	a = m.M
	if cw < al {
		goto f
	}
	goto t
r:
	if l2 != 2 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto i
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = 0
	cq = m.G1
	cr = Fn6503(m, l3, aB, b+80, ai, b+56, l2, I, cq+81865, ai)
	a = m.M
	if cr < ai {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto t
V:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto s
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cA == 0 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cB == 0 {
		goto Y
	}
	aK = w + 4
	if aK != 2 {
		w = aK
		x = x + 16
		goto af
	}
	goto i
Z:
	cF = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = cF
	goto aa
ab:
	cG = m.G31
	if d == cG {
		goto u
	}
	cH = m.G30
	if d == cH {
		goto u
	}
	cI = m.G5
	if d != cI {
		goto al
	}
u:
	cJ = m.G31
	aO = base.B2i32(d == cJ)
am:
	if aO == 0 {
		goto an
	}
	t = d
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto ao
	}
	dW = m.G1
	dX = m.G6
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+46286)
	a = m.M
	U = 48
n:
	i = t
	j = U
	goto a
al:
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto am
	}
	i = d
	j = 43
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		i = d
		j = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		i = d
		j = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	i = d
	j = aa
	goto a
j:
	if C == 0 {
		i = d
		j = D
		goto a
	}
	Z = C
	aa = D
	goto v
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		C = W
		D = X
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		C = W
		D = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = W
	D = X
	goto j
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if az == 0 {
		C = ax
		D = ay
		goto j
	}
	W = ax
	X = ay
	Y = az
	goto w
e:
	V = z
	ax = A
	ay = B
	az = 0
	goto x
z:
	z = b4
	A = b5
	B = 44
	goto e
an:
	cK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[297])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aQ == 0 {
		goto ap
	}
	cM = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	k = cM
aq:
	aR = 44
	if k == 0 {
		i = d
		j = aR
		goto a
	}
	cO = m.G31
	if k == cO {
		goto A
	}
	cP = m.G30
	if k == cP {
		goto A
	}
	cQ = m.G5
	if k != cQ {
		goto ar
	}
A:
	cR = m.G31
	aU = base.B2i32(k == cR)
as:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aU == 0 {
		goto C
	}
	cS = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[298])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aY == 0 {
		goto at
	}
	cU = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	l = cU
au:
	if l == 0 {
		i = d
		j = aR
		goto a
	}
	cW = m.G31
	if l == cW {
		goto D
	}
	cX = m.G30
	if l == cX {
		goto D
	}
	cY = m.G5
	if l != cY {
		goto av
	}
D:
	cZ = m.G31
	a1 = base.B2i32(l == cZ)
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if a1 == 0 {
		goto C
	}
	c0 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[297])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a5 == 0 {
		goto ax
	}
	c2 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	p = c2
ay:
	if p != 0 {
		goto az
	}
	i = d
	j = 45
	goto a
ap:
	cN = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	k = cN
	goto aq
ar:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aT < aS {
		b4 = k
		b5 = aS
		goto z
	}
	aU = aT
	goto as
F:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = bH
	goto d
C:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[297])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto aA
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	q = dI
aB:
	if q != 0 {
		goto aC
	}
	i = d
	j = 47
	goto a
at:
	cV = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	l = cV
	goto au
av:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if a0 < aZ {
		b4 = l
		b5 = aZ
		goto z
	}
	a1 = a0
	goto aw
ax:
	c3 = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	p = c3
	goto ay
az:
	c4 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[299])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a7 == 0 {
		goto aD
	}
	c6 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	f = c6
aE:
	L = 45
	if f != 0 {
		goto aF
	}
	z = p
	A = 0
	B = L
	goto e
aD:
	c7 = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	f = c7
	goto aE
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G17
	if ap != c8 {
		goto aG
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba <= 1073741823 {
		goto aH
	}
	h = f
o:
	dl = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[298])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if be == 0 {
		goto aI
	}
	dn = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	g = dn
aJ:
	if g != 0 {
		goto aK
	}
	z = h
	A = 0
	B = L
	goto e
H:
	if 1073741823 < aq {
		h = O
		goto o
	}
	bc = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		h = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = O
	goto o
aG:
	c9 = m.G36
	if ap != c9 {
		goto aL
	}
	da = m.G36
	db = *(*int32)(unsafe.Add(a, uint32(da)+44))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = dc
I:
	if N != 0 {
		goto aM
	}
	W = 0
	X = 45
	Y = f
	goto w
aH:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	aq = bb
	O = f
	goto H
aL:
	dd = m.G35
	if ap == dd {
		de = m.G35
		df = *(*int32)(unsafe.Add(a, uint32(de)+44))
		dg = m.T0[df].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = dg
		goto I
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[300])))
	dj = m.Env.PyObject_Format(m, f, di)
	a = m.M
	N = dj
	goto I
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = dk
	O = N
	goto H
aI:
	do = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	g = do
	goto aJ
aK:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G17
	if ar != dp {
		goto aN
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto aO
	}
	o = g
p:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = 2
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = 25
	bl = 31
	bm = 7
	R = Fn6504(m, b+80, 3, dE+dF+at, bj<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bj)>>(uint(at)%32))&bm|(bi<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bi)>>(uint(at)%32))&bm))
	a = m.M
	if R != 0 {
		goto aP
	}
	z = h
	A = o
	B = L
	goto e
J:
	if 1073741823 < as {
		o = Q
		goto p
	}
	bh = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		o = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = Q
	goto p
aN:
	dq = m.G36
	if ar != dq {
		goto aQ
	}
	dr = m.G36
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+44))
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = dt
K:
	if P != 0 {
		goto aR
	}
	V = h
	ax = 0
	ay = L
	az = g
	goto x
aO:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	as = bg
	Q = g
	goto J
aQ:
	du = m.G35
	if ar == du {
		dv = m.G35
		dw = *(*int32)(unsafe.Add(a, uint32(dv)+44))
		dx = m.T0[dw].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = dx
		goto K
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[300])))
	dA = m.Env.PyObject_Format(m, g, dz)
	a = m.M
	P = dA
	goto K
aR:
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dB
	Q = P
	goto J
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		t = R
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs == 0 {
		bH = R
		goto F
	}
	t = R
	goto d
aA:
	dJ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	q = dJ
	goto aB
aC:
	dK = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[299])))
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bw == 0 {
		goto aS
	}
	dM = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	e = dM
aT:
	if e != 0 {
		goto aU
	}
	Z = q
	aa = 47
	goto v
aS:
	dN = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	e = dN
	goto aT
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	dO = m.G31
	if e == dO {
		goto O
	}
	dP = m.G30
	if e == dP {
		goto O
	}
	dQ = m.G5
	if e != dQ {
		goto aV
	}
O:
	dR = m.G31
	bB = base.B2i32(e == dR)
aW:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto aX
	}
	if 1073741823 < u {
		goto P
	}
	bC = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dS = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[298])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bE == 0 {
		goto aY
	}
	dU = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	r = dU
aZ:
	if r != 0 {
		goto a0
	}
	i = d
	j = 47
	goto a
aV:
	bz = 0
	bA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bz <= bA {
		bB = bA
		goto aW
	}
	z = e
	A = bz
	B = 47
	goto e
b:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		t = s
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		t = s
		goto d
	}
	bH = s
	goto F
Q:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	s = au
	goto b
a0:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
	if y == 1073741823 {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	if y != 0 {
		s = r
		goto b
	}
	au = r
	goto Q
aX:
	if 1073741823 < u {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		au = e
		goto Q
	}
	s = e
	goto b
aY:
	dV = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	r = dV
	goto aZ
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bJ = b + 72
	bK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[302])))
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[303])))
	if av != dZ {
		goto a2
	}
	bL = 24
a3:
	bM = *(*int32)(unsafe.Add(a, uint32(S+bL)))
	if bM == 0 {
		goto R
	}
	d2 = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, bJ, -2147483646, 0)
	a = m.M
	n = d2
a4:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	bP = 48
	if n == 0 {
		U = bP
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	T = m.Env.PyObject_VectorcallMethod(m, d5, b+68, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto q
	}
	aw = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		bT = aw
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS
a6:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if T == 0 {
		U = bP
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	d6 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[305])))
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bY == 0 {
		goto a7
	}
	d8 = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, K, bX, c)
	a = m.M
	bZ = d8
a8:
	if 0 <= bZ {
		goto a9
	}
	U = 49
	goto n
R:
	d3 = m.Env.PyObject_VectorcallDict(m, S, bJ, int32(-2147483646), int32(0))
	a = m.M
	n = d3
	goto a4
a2:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+85)))
	if d0&8 == 0 {
		goto R
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(av)+28))
	bL = d1
	goto a3
a7:
	d9 = m.Env.PyObject_SetAttr(m, K, bX, c)
	a = m.M
	bZ = d9
	goto a8
a9:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b3 = b0
		goto ba
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	b3 = b2
ba:
	E = t
	F = b3
	goto ac
}
func Fn6727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, dO, c, n, bz, bA, dP, a3, dQ, Y, bB, bC, dR, dS, dT, bD int32
	var q, dU, bE, dV, bF, dW, dX, r, w, bG, bH, dY, dZ, a4, a5, bI int32
	var bJ, bK, bL, bM, Z, bN, U, bO, p, bP, bQ, bR, bS, bT, d0, d1 int32
	var bU, bV, bW, bX, bY, av, aw, d2, bZ, a6, d3, a7, ax, ay, az, b0 int32
	var b, aA, aa, aB, i, j, k, f, u, d4, d5, b1, d6, a8, b2, a9 int32
	var b3, ba, b4, bb, b5, b6, d7, d8, d9, b7, b8, b9, ca, cb, e, bc int32
	var cc, ea, eb, cd, ce, aC, cf, ec, bd, aD, cg, ed, ch, be, ci, cj int32
	var ab, ee, ef, eg, eh, ck, cl, cm, ei, ej, ek, aE, cn, aF, co, bf int32
	var cp, cq, cr, bg, cs, ac, ad, ae, ct, cu, o, cv, cw, el, em, aG int32
	var v, cx, en, V, eo, af, ep, eq, cy, cz, cA, cB, cC, cD, h, l int32
	var g, cE, cF, cG, cH, cI, cJ, cK, er, bh, es, ag, cL, cM, et, eu int32
	var ev, cN, s, ew, ex, bi, bj, cO, cP, cQ, cR, ah, cS, W, cT, d int32
	var cU, cV, cW, cX, ai, cY, cZ, ey, ez, eA, c0, eB, eC, aH, c1, c2 int32
	var c3, c4, eD, eE, eF, c5, eG, c6, eH, eI, x, c7, X, c8, c9, da int32
	var db, dc, dd, de, eJ, eK, df, aI, dg, eL, eM, aJ, bk, bl, dh, di int32
	var eN, eO, eP, eQ, eR, aj, dj, dk, dl, dm, dn, bm, bn, bo, do, bp int32
	var ak, bq, br, bs, bt, bu, bv, bw, dp, dq, t, y, z, A, B, C int32
	var D, dr, ds, E, F, G, H, I, J, K, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, al, am, an, ao, ap, aq, ar, as, dt, du, L, aS, aT, N int32
	var aU, aV, aW, dv, dw, dx, dy, aX, dz, dA, dB, dC, dD, dE, eS, aY int32
	var bx, aZ, a0, a1, a2, dF, O, P, Q, R, S, T, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, at, au int32
	_, _, _ = eh, ek, eR
	by = 0
	dO = m.G0
	c = dO - 48
	m.G0 = c
	n = m.Env.PyList_New(m, by)
	a = m.M
	if n != 0 {
		goto ac
	}
	bz = m.G1
	Fn6668(m, bz+46752, 84, bz+1487)
	a = m.M
	at = c
	au = by
d:
	m.G0 = at + 48
	return au
ac:
	bA = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[306])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[307])))
	dQ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dP, a3, dQ)
	a = m.M
	if Y == 0 {
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
w:
	dU = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[308])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bF == 0 {
		goto ae
	}
	dW = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	r = dW
af:
	if r != 0 {
		goto ag
	}
	w = 0
	bp = w
	ak = q
	bq = 85
	br = w
	bs = w
	bt = w
	bu = w
	bv = w
	bw = w
x:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	aK = bp
	aL = bu
	aM = bq
	aN = bv
	aO = bw
	aP = br
	aQ = bt
	aR = bs
z:
	if aN == 0 {
		L = aK
		aS = aL
		aT = aM
		N = aO
		aU = aP
		aV = aQ
		aW = aR
		goto g
	}
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
A:
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		L = al
		aS = am
		aT = an
		N = ap
		aU = aq
		aV = ar
		aW = as
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		L = al
		aS = am
		aT = an
		N = ap
		aU = aq
		aV = ar
		aW = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	L = al
	aS = am
	aT = an
	N = ap
	aU = aq
	aV = ar
	aW = as
g:
	if N == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if L == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	dz = aT
	dA = aU
	dB = aW
	dC = aV
	dD = aS
ah:
	dE = m.G1
	Fn6668(m, dE+46752, dz, dE+1487)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = 0
	bx = eS
	aZ = dA
	a0 = dB
	a1 = dC
	a2 = dD
ai:
	if 1073741823 < bx {
		O = c
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		goto j
	}
	dF = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		O = c
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	O = c
	P = aY
	Q = aZ
	R = a0
	S = a1
	T = a2
j:
	if Q == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if R == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if S == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if T == 0 {
		at = O
		au = P
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dM {
		at = O
		au = P
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	if dN != 0 {
		at = O
		au = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	at = O
	au = P
	goto d
n:
	aX = 0
	dz = 85
	dA = aX
	dB = aX
	dC = aX
	dD = aX
	goto ah
ad:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aj
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bC, dS)
	a = m.M
	if dT == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bD = Fn6670(m, a3)
	a = m.M
	if bD == 0 {
		goto n
	}
	q = bD
	goto w
ae:
	dX = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	r = dX
	goto af
a:
	aK = 0
	aL = E
	aM = F
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	goto z
b:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	E = C
	F = y
	G = D
	H = 0
	I = z
	J = B
	K = A
	goto a
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = m.G43
	if dY == dZ {
		goto ak
	}
	bM = c + 44
	Z = r
	bN = -2147483648
	U = 0
al:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	p = Fn6663(m, Z, bM, bN)
	a = m.M
	if U == bO {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if p == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d0 = m.G20
	if bT == d0 {
		goto am
	}
	d1 = m.G21
	if bT != d1 {
		goto an
	}
am:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU <= 1073741823 {
		goto ao
	}
	b = p
	aA = 0
	aa = 0
p:
	aB = 0
	i = aB
	j = aB
	k = aB
	f = aB
	u = aA
E:
	if aa != 0 {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d4 != d5 {
		goto aq
	}
	if b1 <= u {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d6+u<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b2 < 1073741824 {
		ba = a8
		b4 = b2
		goto F
	}
	bb = a8
G:
	e = bb
	bc = u + 1
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ea = m.G21
	if cc == ea {
		goto as
	}
	eb = m.G20
	if cc != eb {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cd != 3 {
		ab = cd
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cf {
		bd = ce
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = ec
au:
	aD = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cg {
		ch = bd
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg + 1
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = ed
av:
	be = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(be)))
	if ci <= 1073741823 {
		cq = ci
		cr = aC
		bg = be
		cs = aD
		goto I
	}
	ac = aC
	ad = be
	ae = aD
J:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		h = ac
		l = ad
		g = ae
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		cA = e
		cB = ac
		cC = ad
		cD = ae
		goto K
	}
	h = ac
	l = ad
	g = ae
f:
	if i == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	cK = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[306])))
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[309])))
	es = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, er, bh, es)
	a = m.M
	if ag == 0 {
		goto aw
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		s = ag
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL + 1
	s = ag
L:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G43
	if ew == ex {
		goto ax
	}
	ah = s
	cS = -2147483647
	W = 0
	cT = c + 44
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	d = Fn6663(m, ah, cT, cS)
	a = m.M
	if W == 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		goto t
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ai = 0
	if d != 0 {
		goto az
	}
	E = f
	F = 86
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bI {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bI + 1
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bJ + 1
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bM = c + 40
	Z = a4
	bN = 1
	U = a5
	goto al
O:
	if 1073741823 < a7 {
		b = ax
		aA = ay
		aa = az
		goto p
	}
	b0 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		b = ax
		aA = ay
		aa = az
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = ax
	aA = ay
	aa = az
	goto p
an:
	bX = 85
	bY = 0
	av = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if av != 0 {
		goto aC
	}
	aw = 0
	t = p
	y = bX
	z = bY
	A = aw
	B = aw
	C = aw
	D = aw
	goto b
ao:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	bW = 0
	a7 = bV
	ax = p
	ay = bW
	az = bW
	goto O
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	if bZ == 0 {
		a6 = 0
		t = p
		y = bX
		z = bY
		A = a6
		B = a6
		C = a6
		D = av
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a7 = d3
	ax = av
	ay = -1
	az = bZ
	goto O
P:
	do = 85
	if bn == 0 {
		al = bm
		am = f
		an = do
		ao = b
		ap = bo
		aq = i
		ar = k
		as = j
		goto A
	}
	bp = bm
	ak = bn
	bq = do
	br = i
	bs = j
	bt = k
	bu = f
	bv = b
	bw = bo
	goto x
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bm = dk
	bn = dl
	bo = dj
	goto P
u:
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	eN = Fn6722(m)
	a = m.M
	if eN != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	eO = m.G1
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, eO+49421, c+32)
	a = m.M
aD:
	aj = 0
	if v == aj {
		bm = aj
		bn = aJ
		bo = aj
		goto P
	}
	dj = aj
	dk = aj
	dl = aJ
	goto Q
T:
	E = f
	F = 86
	G = b
	H = 0
	I = h
	J = l
	K = g
	goto a
U:
	E = d
	F = 91
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca <= 1073741823 {
		goto aE
	}
	O = c
	P = n
	Q = i
	R = j
	S = k
	T = f
	goto j
ap:
	b5 = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if b5 != 0 {
		e = b5
		bc = u
		goto ar
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto e
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn6723(m, b6, d8)
	a = m.M
	if d9 != 0 {
		goto aF
	}
	b7 = 0
	al = b7
	am = f
	an = 85
	ao = b
	ap = b7
	aq = i
	ar = k
	as = j
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4 + 1
	bb = ba
	goto G
aq:
	if b1 <= u {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+16+u<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b3 {
		bb = a9
		goto G
	}
	ba = a9
	b4 = b3
	goto F
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aE:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	aY = n
	bx = cb
	aZ = i
	a0 = j
	a1 = k
	a2 = f
	goto ai
K:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	h = cB
	l = cC
	g = cD
	goto f
at:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto aG
	}
	t = e
	y = 85
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
	ac = cr
	ad = bg
	ae = cs
	goto J
aH:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn + 1
aI:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < co {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = co + 1
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cp {
		ac = aE
		ad = bf
		ae = aF
		goto J
	}
	cq = cp
	cr = aE
	bg = bf
	cs = aF
	goto I
H:
	if ab < 4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	ee = m.G1
	ef = m.G25
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ee+98363, c)
	a = m.M
	t = e
	y = 85
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
as:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cj == 3 {
		goto aH
	}
	ab = cj
	goto H
aK:
	ck = 85
	if ab < 0 {
		t = e
		y = ck
		z = i
		A = j
		B = k
		C = f
		D = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	cl = m.G1
	if ab == 1 {
		goto aL
	}
	cm = 24710
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl + cm
	ei = m.G25
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cl+49421, c+16)
	a = m.M
	t = e
	y = ck
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
aL:
	cm = 98896
	goto aM
aG:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(em)+112))
	v = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if v == 0 {
		cx = 0
		aJ = cx
		bk = el + 24710
		bl = cx
		goto u
	}
	en = m.G1
	V = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if V == 0 {
		aJ = 0
		bk = en + 98896
		bl = 1
		goto u
	}
	eo = m.G1
	af = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if af == 0 {
		aJ = V
		bk = eo + 24710
		bl = 2
		goto u
	}
	ep = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eq = Fn6721(m, ep, 3)
	a = m.M
	if !(0 <= eq) {
		dj = af
		dk = o
		dl = V
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		h = v
		l = af
		g = V
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		h = v
		l = af
		g = V
		goto f
	}
	cA = o
	cB = v
	cC = af
	cD = V
	goto K
aw:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aN
	}
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, cM, eu)
	a = m.M
	if ev == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cN = Fn6670(m, bh)
	a = m.M
	if cN == 0 {
		goto T
	}
	s = cN
	goto L
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
aO:
	cP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cP + 1
aP:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	ah = bi
	cS = 2
	W = bj
	cT = c + 40
	goto ay
az:
	if f == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[310])))
	eA = m.Env.PyObject_HasAttrWithError(m, d, ez)
	a = m.M
	switch eA + 1 {
	case 0:
		aK = 0
		aL = d
		aM = 87
		aN = b
		aO = ai
		aP = h
		aQ = l
		aR = g
		goto z
	case 1:
		goto aQ
	default:
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[311])))
	if eE == 0 {
		goto c
	}
	eF = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[310])))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if c6 == 0 {
		goto aR
	}
	eH = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	x = eH
aS:
	if x != 0 {
		goto aT
	}
	E = d
	F = 90
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
c:
	df = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if df <= aI {
		goto Y
	}
	if aI <= df>>1 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI + 1
	eL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(eL+aI<<2))) = d
	i = h
	j = g
	k = l
	f = d
	u = bc
	goto E
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, eC, c+40, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if aH == 0 {
		E = d
		F = 88
		G = b
		H = ai
		I = h
		J = l
		K = g
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c4
	if c4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto c
aR:
	eI = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	x = eI
	goto aS
aT:
	c7 = 0
	X = Fn6728(m, x, c7, c7)
	a = m.M
	if X == 0 {
		t = x
		y = 90
		z = h
		A = g
		B = l
		C = d
		D = b
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	da = 0
	db = Fn6729(m, X, g)
	a = m.M
	if !(da <= db) {
		bp = da
		ak = X
		bq = 90
		br = h
		bs = g
		bt = l
		bu = d
		bv = b
		bw = 0
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	if db != 0 {
		goto c
	}
	de = 0
	eJ = m.G23
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	Fn6730(m, eK, de)
	a = m.M
	E = d
	F = 90
	G = b
	H = de
	I = h
	J = l
	K = g
	goto a
Y:
	eM = m.Env.PyList_Append(m, n, d)
	a = m.M
	if eM != -1 {
		i = h
		j = g
		k = l
		f = d
		u = bc
		goto E
	}
	goto U
	goto U
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, da, b, db, aA, aB, a2, aC, dc, dd, x, ab, de, df, dg, ac int32
	var a3, Q, a4, c, ad, dh, di, dj, a5, a6, dk, a7, dl, a8, dm, dn int32
	var j, a9, ba, bb, bc, do, dp, bd, be, bf, bg, bh, ae, bi, dq, bj int32
	var dr, aD, af, ag, ah, bk, ai, d, R, bl, k, e, f, ds, dt, bm int32
	var du, aE, bn, aF, bo, bp, aG, aH, bq, br, dv, dw, dx, aI, bs, bt int32
	var dy, dz, o, bu, bv, dA, dB, dC, dD, bw, bx, dE, dF, by, dG, aJ int32
	var bz, dH, dI, i, y, bA, dJ, dK, bB, bC, aj, bD, dL, bE, aK, bF int32
	var bG, S, dM, dN, dO, dP, bH, bI, bJ, dQ, dR, dS, ak, bK, aL, bL int32
	var aM, bM, bN, T, U, bO, bP, l, bQ, bR, dT, aN, z, V, dU, dV int32
	var bS, bT, bU, bV, bW, g, h, bX, bY, bZ, b0, dW, dX, dY, dZ, b1 int32
	var b2, b3, d0, r, b4, b5, d1, aO, d2, W, b6, b7, d3, d4, d5, b8 int32
	var p, d6, d7, aP, aQ, b9, ca, cb, cc, X, cd, ce, O, Y, cf, cg int32
	var ch, ci, cj, d8, d9, n, ck, cl, cm, cn, co, ea, eb, cp, ec, ed int32
	var ee, ef, eg, eh, cq, al, cr, ei, ej, ek, el, cs, am, ct, cu, cv int32
	var cw, em, en, cx, an, cy, eo, ep, eq, er, cz, ao, cA, cB, cC, cD int32
	var cE, es, cF, cG, et, eu, ev, q, A, B, C, D, cH, cI, aR, aS int32
	var aT, aU, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aV, aW, aX, aY, aZ int32
	var a0, E, F, G, H, P, I, J, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var s, t, u, v, c0, ap, aq, ar, as, at, au, av, aw, ax, ay, c1 int32
	var c2, w, K, L, N, c3, c4, c5, c6, az, c7, c8, c9, Z, aa int32
	var ew int64
	_, _, _, _, _, _ = dg, dj, dP, dS, ef, ev
	a1 = 0
	da = m.G0
	b = da - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	db = m.G1
	ew = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ew
	if l3 == a1 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto c
	}
	if aA == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 98896
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ad+98279, b+64)
	a = m.M
c:
	c9 = m.G1
	Fn7966(m, c9+83682, 829, c9+1698)
	a = m.M
	Z = b
	aa = 0
e:
	m.G0 = Z + 144
	return aa
f:
	if K == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if az == 0 {
		Z = w
		aa = L
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c7 {
		Z = w
		aa = L
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	if c8 != 0 {
		Z = w
		aa = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Z = w
	aa = L
	goto e
y:
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		w = av
		K = aw
		L = ax
		N = ay
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		w = av
		K = aw
		L = ax
		N = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	w = av
	K = aw
	L = ax
	N = ay
	goto f
l:
	if ap == 0 {
		w = aq
		K = ar
		L = as
		N = at
		goto f
	}
	au = ap
	av = aq
	aw = ar
	ax = as
	ay = at
	goto y
a:
	c0 = m.G1
	Fn7966(m, c0+83682, u, c0+1698)
	a = m.M
	ap = s
	aq = b
	ar = t
	as = a4
	at = v
	goto l
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = m.G20
	if bc == do {
		goto ah
	}
	dp = m.G21
	if bc != dp {
		goto ai
	}
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if bd <= 1073741823 {
		goto aj
	}
	ai = 0
	d = j
	R = 0
m:
	bl = 0
	k = ai
	e = bl
	f = bl
d:
	if R != 0 {
		goto ak
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = m.G20
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ds != dt {
		goto al
	}
	if bm <= k {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(du+k<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bn < 1073741824 {
		bp = bn
		aG = aE
		goto z
	}
	aH = aE
A:
	i = aH
	y = k + 1
am:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dJ = m.G21
	if bA == dJ {
		goto an
	}
	dK = m.G20
	if bA != dK {
		goto ao
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bB != 2 {
		S = bB
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		bE = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
	dL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = dL
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bF <= 1073741823 {
		aM = aK
		bM = aj
		bN = bF
		goto C
	}
	T = aK
	U = aj
D:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		g = T
		h = U
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP == 0 {
		bU = T
		bV = i
		bW = U
		goto E
	}
	g = T
	h = U
h:
	if e == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	dW = m.G31
	if g == dW {
		goto F
	}
	dX = m.G30
	if g == dX {
		goto F
	}
	dY = m.G5
	if g != dY {
		goto aq
	}
F:
	dZ = m.G31
	b3 = base.B2i32(g == dZ)
ar:
	if b3 == 0 {
		goto as
	}
	d0 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[314])))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b4 + 1
at:
	b5 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[315])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[316])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aO, d2)
	a = m.M
	if W == 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		p = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	p = W
G:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = m.G43
	if d6 == d7 {
		goto av
	}
	X = p
	cd = -2147483647
	ce = b + 132
	O = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	Y = Fn7958(m, X, ce, cd)
	a = m.M
	if O == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto H
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	cj = 833
	if Y != 0 {
		goto ax
	}
	aV = g
	aW = h
	aX = cj
	aY = d
	aZ = 0
	a0 = r
I:
	E = 0
	F = aW
	G = aX
	H = aV
	P = aY
	I = aZ
	J = a0
q:
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if E == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if I == 0 {
		s = c
		t = F
		u = G
		v = H
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		s = c
		t = F
		u = G
		v = H
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cZ
	if cZ != 0 {
		s = c
		t = F
		u = G
		v = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = c
	t = F
	u = G
	v = H
	goto a
K:
	bb = 0
	s = a9
	t = bb
	u = ba
	v = bb
	goto a
ay:
	dk = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[317])))
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a8 == 0 {
		goto az
	}
	dm = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, Q, a7)
	a = m.M
	j = dm
aA:
	if j != 0 {
		goto ag
	}
	a9 = c
	ba = 831
	goto K
aB:
	if x == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
t:
	a4 = 0
	c = m.Env.PyList_New(m, a4)
	a = m.M
	if c != 0 {
		goto ay
	}
	a9 = 0
	ba = 830
	goto K
w:
	if l2 != 1 {
		goto af
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	Q = ac
	goto t
x:
	aC = 0
	dc = m.G1
	dd = Fn8112(m, l3, l1+l2<<2, b+128, aC, b+124, l2, aA, dc+84124, aC)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dd < aC {
		goto aB
	}
	if l2 != 0 {
		Q = x
		goto t
	}
	if x != 0 {
		Q = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 98896
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, ab+98279, b+96)
	a = m.M
	goto c
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a2 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a2 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	goto x
az:
	dn = m.Env.PyObject_GetAttr(m, Q, a7)
	a = m.M
	j = dn
	goto aA
L:
	aV = cN
	aW = cO
	aX = cP
	aY = cQ
	aZ = cR
	a0 = 0
	goto I
M:
	cN = cJ
	cO = cK
	cP = cL
	cQ = cM
	cR = 0
	goto L
N:
	if aU != 0 {
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		goto M
	}
	s = c
	t = aS
	u = aT
	v = aR
	goto a
b:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto O
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	aR = C
	aS = A
	aT = B
	aU = D
	goto N
P:
	if 1073741823 < aD {
		ai = af
		d = ag
		R = ah
		goto m
	}
	bk = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		ai = af
		d = ag
		R = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ai = af
	d = ag
	R = ah
	goto m
ai:
	bg = 831
	bh = 0
	ae = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ae != 0 {
		goto aE
	}
	bi = 0
	q = j
	A = bh
	B = bg
	C = bi
	D = bi
	goto b
aj:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	bf = 0
	aD = be
	af = bf
	ag = j
	ah = bf
	goto P
aE:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	if bj == 0 {
		q = j
		A = bh
		B = bg
		C = 0
		D = ae
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = dr
	af = -1
	ag = ae
	ah = bj
	goto P
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	es = Fn8220(m)
	a = m.M
	if es != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	cF = m.G1
	if z != 0 {
		goto aG
	}
	cG = 24710
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF + cG
	et = m.G25
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cF+49421, b+48)
	a = m.M
aF:
	E = z
	F = e
	G = 831
	H = f
	P = d
	I = 0
	J = 0
	goto q
S:
	aV = g
	aW = h
	aX = 833
	aY = d
	aZ = 0
	a0 = r
	goto I
aI:
	q = n
	A = h
	B = 833
	C = g
	D = d
	goto b
g:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[318])))
	o = m.Env.PyUnicode_Join(m, dz, c)
	a = m.M
	if o != 0 {
		goto aJ
	}
	s = c
	t = e
	u = 836
	v = f
	goto a
ak:
	bq = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bq != 0 {
		i = bq
		y = k
		goto am
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto g
	}
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = Fn7990(m, br, dw)
	a = m.M
	if dx != 0 {
		goto aK
	}
	aI = 0
	E = aI
	F = e
	G = 831
	H = f
	P = d
	I = aI
	J = aI
	goto q
z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
	aH = aG
	goto A
al:
	if bm <= k {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		aH = aF
		goto A
	}
	bp = bo
	aG = aF
	goto z
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dA = m.G31
	if o == dA {
		goto V
	}
	dB = m.G30
	if o == dB {
		goto V
	}
	dC = m.G5
	if o != dC {
		goto aL
	}
V:
	dD = m.G31
	bx = base.B2i32(o == dD)
aM:
	if bx == 0 {
		goto aN
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[319])))
	by = m.Env.PyNumber_Add(m, dF, o)
	a = m.M
	if by == 0 {
		goto W
	}
	au = o
	av = b
	aw = e
	ax = by
	ay = f
	goto y
aN:
	dG = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[320])))
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bz <= 1073741823 {
		goto aO
	}
	ap = o
	aq = b
	ar = e
	as = aJ
	at = f
	goto l
W:
	s = o
	t = e
	u = 837
	v = f
	goto a
aL:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bw < 0 {
		goto W
	}
	bx = bw
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bz + 1
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[320])))
	ap = o
	aq = b
	ar = e
	as = dI
	at = f
	goto l
E:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bU
	h = bW
	goto h
ao:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l != 0 {
		goto aP
	}
	q = i
	A = e
	B = 831
	C = f
	D = d
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
	T = aM
	U = bM
	goto D
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bK + 1
aR:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bL {
		T = aL
		U = ak
		goto D
	}
	aM = aL
	bM = ak
	bN = bL
	goto C
B:
	if S < 3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	dM = m.G1
	dN = m.G25
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, dM+98363, b+16)
	a = m.M
	q = i
	A = e
	B = 831
	C = f
	D = d
	goto b
an:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bG == 2 {
		goto aQ
	}
	S = bG
	goto B
aS:
	bH = 831
	if S < 0 {
		q = i
		A = e
		B = bH
		C = f
		D = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	bI = m.G1
	if S == 1 {
		goto aT
	}
	bJ = 24710
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	dQ = m.G25
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, bI+49421, b+32)
	a = m.M
	q = i
	A = e
	B = bH
	C = f
	D = d
	goto b
aT:
	bJ = 98896
	goto aU
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	dT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	z = m.T0[aN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if z == 0 {
		cC = 0
		goto Q
	}
	V = m.T0[aN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if V == 0 {
		cC = 1
		goto Q
	}
	dU = m.T0[aN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dV = Fn8223(m, dU, 2)
	a = m.M
	if !(0 <= dV) {
		E = z
		F = e
		G = 831
		H = f
		P = d
		I = l
		J = V
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		g = V
		h = z
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		g = V
		h = z
		goto h
	}
	bU = V
	bV = l
	bW = z
	goto E
aq:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b1 <= b2 {
		b3 = b2
		goto ar
	}
	cN = g
	cO = h
	cP = 832
	cQ = d
	cR = b1
	goto L
u:
	goto aI
v:
	k = y
	e = h
	f = g
	goto d
as:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G20
	if em != en {
		goto aV
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cx <= an {
		goto Y
	}
	if an <= cx>>1 {
		goto Y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cy + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an + 1
	eo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eo+an<<2))) = h
	goto v
au:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aX
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, b7, d4)
	a = m.M
	if d5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b8 = Fn7969(m, aO)
	a = m.M
	if b8 == 0 {
		goto S
	}
	p = b8
	goto G
av:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b9 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b9 + 1
aY:
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ca {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	X = aP
	cd = 2
	ce = b + 128
	O = aQ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	n = m.Env.PyObject_VectorcallMethod(m, d9, b+128, int32(-2147483645), int32(0))
	a = m.M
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
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if n == 0 {
		cJ = g
		cK = h
		cL = cj
		cM = d
		goto M
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ea = m.G17
	if co == ea {
		goto a0
	}
	eb = m.G5
	if n != eb {
		cp = m.G1
		ec = *(*int32)(unsafe.Add(a, uint32(co)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cp + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
		ed = m.G10
		ee = *(*int32)(unsafe.Add(a, uint32(ed)))
		ef = m.Env.PyErr_Format(m, ee, cp+24481, b)
		a = m.M
		goto u
	}
a0:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = m.G20
	if eg != eh {
		goto a1
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cq <= al {
		goto ac
	}
	if al <= cq>>1 {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cr + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ei+al<<2))) = n
i:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		k = y
		e = h
		f = g
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		k = y
		e = h
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto v
a1:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cs = 0
	am = m.Env.PyObject_VectorcallMethod(m, el, b+128, int32(-2147483646), cs)
	a = m.M
	if am == cs {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto i
ac:
	ej = m.Env.PyList_Append(m, c, n)
	a = m.M
	if 0 <= ej {
		goto i
	}
	goto u
ad:
	aR = g
	aS = h
	aT = 835
	aU = d
	goto N
aV:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cz = 0
	ao = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483646), cz)
	a = m.M
	if ao == cz {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		k = y
		e = h
		f = g
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB
	if cB != 0 {
		k = y
		e = h
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto v
Y:
	ep = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= ep {
		k = y
		e = h
		f = g
		goto d
	}
	goto ad
aG:
	cG = 98896
	goto aH
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cA, b, cB, ak, al, aD, am, cC, cD, t, aa, cE, cF, cG, ab int32
	var aE, j, aF, cH, an, cI, B, aG, ac, cJ, cK, cL, aH, aI, aJ, cM int32
	var cN, cO, aK, l, cP, cQ, ao, ap, aL, aM, aN, aO, C, aP, v, aQ int32
	var c, aR, aS, aT, aU, cR, cS, cT, cU, aV, aW, cV, aX, cW, aY, cX int32
	var cY, d, aZ, cZ, aq, c0, D, a0, a1, c1, c2, c3, a2, n, c4, a3 int32
	var c5, a4, c6, c7, o, a5, a6, c8, c9, ar, as, a7, a8, a9, ba, bb int32
	var w, E, bc, g, bd, be, bf, bg, da, db, bh, ad, bi, dc, bj, dd int32
	var de, df, at, ae, bk, bl, bm, bn, bo, bp, bq, dg, au, dh, F, br int32
	var bs, di, dj, dk, bt, p, dl, bu, dm, bv, dn, do, q, bw, bx, dp int32
	var dq, av, aw, by, bz, bA, bB, bC, x, G, bD, k, bE, bF, bG, bH int32
	var dr, ds, dt, du, bI, bJ, bK, bL, bM, dv, bN, dw, bO, dx, dy, e int32
	var bP, dz, ax, dA, H, bQ, bR, dB, dC, dD, bS, r, dE, bT, dF, bU int32
	var dG, dH, s, I, bV, bW, dI, dJ, ay, az, bX, bY, bZ, b0, b1, J int32
	var y, b2, dK, dL, f, b3, b4, b5, b6, K, dM, dN, b7, af, b8, dO int32
	var dP, dQ, b9, ag, ca, cb, dR, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var L, N, cl, O, P, aA, cm, cn, Q, R, S, aB, T, U, V, W int32
	var co, cp, X, Y, u, cq, cr, ah, ai, cs, ct, h, i, cu, z, A int32
	var cv, cw, aj, cx, cy, cz, Z int32
	var dS int64
	_, _ = cG, cL
	aC = 0
	cA = m.G0
	b = cA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	cB = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	if l3 == aC {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 4305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 98896
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, ac+98279, b)
	a = m.M
b:
	cz = m.G1
	Fn7966(m, cz+4278, 1026, cz+1698)
	a = m.M
	Z = 0
d:
	m.G0 = b + 64
	return Z
k:
	if A == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj == 0 {
		Z = z
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		Z = z
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		Z = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Z = z
	goto d
a:
	cu = m.G1
	Fn7966(m, cu+4278, h, cu+1698)
	a = m.M
	z = 0
	A = i
	goto k
m:
	h = 1029
	i = 0
	goto a
n:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cQ = m.G43
	if cP == cQ {
		goto ab
	}
	C = l
	aP = b + 60
	v = 0
	aQ = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	c = Fn7958(m, C, aP, aQ)
	a = m.M
	if v == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if c == 0 {
		goto m
	}
	cR = m.G31
	if c == cR {
		goto A
	}
	cS = m.G30
	if c == cS {
		goto A
	}
	cT = m.G5
	if c != cT {
		goto ad
	}
A:
	cU = m.G31
	aW = base.B2i32(c == cU)
ae:
	if aW == 0 {
		goto e
	}
	cV = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[325])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aY == 0 {
		goto af
	}
	cX = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	d = cX
ag:
	if d != 0 {
		goto ah
	}
	h = 1031
	i = c
	goto a
ai:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto aj
	}
	cM = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aJ, cN)
	a = m.M
	if cO == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aK = Fn7969(m, an)
	a = m.M
	if aK == 0 {
		goto m
	}
	l = aK
	goto n
ak:
	if t == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	aF = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[315])))
	an = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[324])))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cH, an, cI)
	a = m.M
	if B == 0 {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 1
	l = B
	goto n
x:
	if l2 != 1 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	j = ab
	goto p
y:
	am = 0
	cC = m.G1
	cD = Fn8112(m, l3, l1+l2<<2, b+56, am, b+52, l2, ak, cC+4305, am)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cD < am {
		goto ak
	}
	if l2 != 0 {
		j = t
		goto p
	}
	if t != 0 {
		j = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 4305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 98896
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, aa+98279, b+32)
	a = m.M
	goto b
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	goto y
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL + 1
an:
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	C = ao
	aP = b + 56
	v = ap
	aQ = 2
	goto ac
ad:
	aV = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto ae
	}
	h = 1030
	i = c
	goto a
C:
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		h = ah
		i = c
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		h = ah
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = ah
	i = c
	goto a
f:
	if u == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if Y == 0 {
		h = X
		i = c
		goto a
	}
	ah = X
	ai = Y
	goto C
r:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		X = T
		Y = V
		u = W
		goto f
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		X = T
		Y = V
		u = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = T
	Y = V
	u = W
	goto f
g:
	aB = 0
	if R == aB {
		X = Q
		Y = aB
		u = S
		goto f
	}
	T = Q
	U = R
	V = aB
	W = S
	goto r
s:
	aA = 1031
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		Q = aA
		R = O
		S = P
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		Q = aA
		R = O
		S = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = aA
	R = O
	S = P
	goto g
D:
	O = 0
	P = cl
	goto s
t:
	cl = 0
	goto D
e:
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[315])))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[326])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if F == 0 {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		p = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
	p = F
E:
	dl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[327])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bv == 0 {
		goto aq
	}
	dn = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, p, bu)
	a = m.M
	q = dn
ar:
	if q != 0 {
		goto as
	}
	ah = 1032
	ai = p
	goto C
af:
	cY = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	d = cY
	goto ag
ah:
	aZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[315])))
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[328])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, aq, c0)
	a = m.M
	if D == 0 {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		n = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	n = D
F:
	c4 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[329])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a4 == 0 {
		goto au
	}
	c6 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	o = c6
av:
	if o == 0 {
		cl = n
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = m.G43
	if c8 == c9 {
		goto aw
	}
	bb = b + 60
	w = 0
	E = o
	bc = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	g = Fn7958(m, E, bb, bc)
	a = m.M
	if w == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if g == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G20
	if da != db {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh <= ad {
		goto I
	}
	if ad <= bh>>1 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad + 1
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+ad<<2))) = g
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
at:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aA
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a1, c2)
	a = m.M
	if c3 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a2 = Fn7969(m, aq)
	a = m.M
	if a2 == 0 {
		goto t
	}
	n = a2
	goto F
au:
	c7 = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	o = c7
	goto av
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a8 + 1
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bb = b + 56
	w = as
	E = ar
	bc = 2
	goto ax
ay:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	at = 0
	ae = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483646), at)
	a = m.M
	if ae == at {
		O = g
		P = at
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto h
I:
	bj = 0
	dd = m.Env.PyList_Append(m, d, g)
	a = m.M
	if dd < bj {
		O = g
		P = bj
		goto s
	}
	goto h
ap:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto L
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bs, dj)
	a = m.M
	if dk != 0 {
		goto aD
	}
	h = 1032
	i = c
	goto a
L:
	bt = Fn7969(m, au)
	a = m.M
	if bt != 0 {
		p = bt
		goto E
	}
	h = 1032
	i = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aq:
	do = m.Env.PyObject_GetAttr(m, p, bu)
	a = m.M
	q = do
	goto ar
as:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = m.G43
	if dp == dq {
		goto aE
	}
	bC = b + 60
	x = 0
	G = q
	bD = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	k = Fn7958(m, G, bC, bD)
	a = m.M
	if x == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if k != 0 {
		goto aG
	}
	h = 1032
	i = c
	goto a
aE:
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < by {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = by + 1
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bC = b + 56
	x = aw
	G = av
	bD = 2
	goto aF
aG:
	dr = m.G31
	if k == dr {
		goto P
	}
	ds = m.G30
	if k == ds {
		goto P
	}
	dt = m.G5
	if k != dt {
		goto aJ
	}
P:
	du = m.G31
	bK = base.B2i32(k == du)
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if bK == 0 {
		goto i
	}
	dv = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[325])))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bO == 0 {
		goto aL
	}
	dx = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, j, bN)
	a = m.M
	e = dx
aM:
	if e != 0 {
		goto aN
	}
	h = 1033
	i = c
	goto a
aJ:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aK
	}
	Q = 1032
	R = k
	S = bI
	goto g
c:
	T = L
	U = e
	V = 0
	W = N
	goto r
R:
	L = 1033
	N = 0
	goto c
i:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		z = ci
		A = c
		goto k
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	z = ck
	A = c
	goto k
aL:
	dy = m.Env.PyObject_GetAttr(m, j, bN)
	a = m.M
	e = dy
	goto aM
aN:
	bP = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[315])))
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[328])))
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ax, dA)
	a = m.M
	if H == 0 {
		goto aO
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		r = H
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ + 1
	r = H
S:
	dE = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[330])))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bU == 0 {
		goto aP
	}
	dG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, r, bT)
	a = m.M
	s = dG
aQ:
	I = 1033
	if s != 0 {
		goto aR
	}
	T = I
	U = e
	V = r
	W = 0
	goto r
aO:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aS
	}
	dB = m.G11
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bR, dC)
	a = m.M
	if dD == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bS = Fn7969(m, ax)
	a = m.M
	if bS == 0 {
		goto R
	}
	r = bS
	goto S
aP:
	dH = m.Env.PyObject_GetAttr(m, r, bT)
	a = m.M
	s = dH
	goto aQ
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = m.G43
	if dI == dJ {
		goto aT
	}
	b1 = b + 60
	J = s
	y = 0
	b2 = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	f = Fn7958(m, J, b1, b2)
	a = m.M
	if y == 0 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	K = 0
	if f == K {
		L = I
		N = K
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G20
	if dM != dN {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 <= af {
		goto V
	}
	if af <= b7>>1 {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dO+af<<2))) = f
j:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto i
aT:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bX + 1
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bY + 1
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	b1 = b + 56
	J = ay
	y = az
	b2 = 2
	goto aU
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		L = I
		N = K
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		L = I
		N = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = I
	N = K
	goto c
V:
	dR = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= dR {
		goto j
	}
	goto Y
aV:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	b9 = 0
	ag = m.Env.PyObject_VectorcallMethod(m, dQ, b+56, int32(-2147483646), b9)
	a = m.M
	if ag == b9 {
		goto Y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto j
}
func Fn9904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, L, N, ae, O, be, bf, g, A, bg, bh, bi, B int32
	var af, h, bj, bk, n, s, C, bl, bm, bn, ag, ah, ai, D, aj, bo int32
	var P, bp, t, ak, al, bq, br, bs, am, d, bt, an, bu, ao, bv, bw int32
	var c, ap, aq, ar, u, bx, by, Q, R, as, at, au, av, aw, o, v int32
	var ax, S, ay, az, aA, aB, aC, aD, T, w, aE, bz, U, bA, x, aF int32
	var aG, bB, bC, bD, aH, e, bE, aI, bF, aJ, bG, bH, f, V, aK, aL int32
	var bI, bJ, W, X, aM, aN, aO, aP, y, p, aQ, aR, aS, aT, aU, aV int32
	var aW, E, Y, Z, aa, ab, ac, aX, aY, aZ, F, G, H, I, J, a0 int32
	var a1, i, j, k, l, a2, a3, a4, a5, a6, a7, q, a8, r, K, a9 int32
	var ba, bb, z int32
	var bK int64
	_, _ = bi, bn
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == ad {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 57130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+98279, b)
	a = m.M
a:
	bb = m.G1
	Fn9771(m, bb+57116, 99, bb+2156)
	a = m.M
	z = 0
c:
	m.G0 = b + 64
	return z
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		z = r
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		z = r
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		z = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = r
	goto c
b:
	a8 = m.G1
	Fn9771(m, a8+57116, q, a8+2156)
	a = m.M
	r = 0
	goto f
d:
	if k == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if l == 0 {
		q = j
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		q = j
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = j
	goto b
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	j = H
	k = I
	l = J
	goto d
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aZ = 105
	if D == 0 {
		i = aa
		j = aZ
		k = ab
		l = ac
		goto d
	}
	F = aa
	G = D
	H = aZ
	I = ab
	J = ac
	goto p
i:
	aa = Y
	ab = 0
	ac = Z
	goto q
e:
	Y = 0
	Z = E
	goto i
D:
	aE = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[333])))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[334])))
	bA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, U, bA)
	a = m.M
	if x == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	e = x
s:
	bE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[335])))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aJ == 0 {
		goto F
	}
	bG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	f = bG
G:
	if f != 0 {
		goto H
	}
	V = 0
	F = V
	G = e
	H = 107
	I = V
	J = V
	goto p
I:
	ai = 0
	D = Fn9887(m, h, 1, ai)
	a = m.M
	if D == ai {
		E = n
		goto e
	}
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[333])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[334])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if t == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		d = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	d = t
t:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[335])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto K
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	c = bv
L:
	if c == 0 {
		Y = d
		Z = n
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ar = 0
	u = Fn9887(m, h, 2, ar)
	a = m.M
	if u != 0 {
		goto M
	}
	Y = ar
	Z = c
	goto i
N:
	if g == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&4 == 0 {
		goto D
	}
	n = 0
	s = Fn9887(m, h, n, n)
	a = m.M
	if s != 0 {
		goto I
	}
	q = 105
	goto b
n:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	h = B
	goto j
o:
	O = 0
	be = m.G1
	bf = Fn9873(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, be+57130, O)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < O {
		goto N
	}
	if l2 != 0 {
		h = g
		goto j
	}
	if g != 0 {
		h = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 57130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+98279, b+32)
	a = m.M
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
J:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		E = n
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn9774(m, P)
	a = m.M
	if am == 0 {
		E = n
		goto e
	}
	d = am
	goto t
K:
	bw = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	c = bw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G43
	if bx == by {
		goto R
	}
	aw = b + 60
	o = 0
	v = c
	ax = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = Fn9763(m, v, aw, ax)
	a = m.M
	if o == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	T = 0
	if S == T {
		E = T
		goto e
	}
	w = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if w != 0 {
		goto T
	}
	aa = 0
	ab = S
	ac = T
	goto q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
V:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aw = b + 56
	o = R
	v = Q
	ax = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	r = w
	goto f
l:
	q = 107
	goto b
E:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bB = m.G11
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aG, bC)
	a = m.M
	if bD == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn9774(m, U)
	a = m.M
	if aH == 0 {
		goto l
	}
	e = aH
	goto s
F:
	bH = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	f = bH
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G43
	if bI == bJ {
		goto X
	}
	y = f
	p = 0
	aQ = b + 60
	aR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aS = Fn9763(m, y, aQ, aR)
	a = m.M
	if p == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if aS != 0 {
		r = aS
		goto f
	}
	goto l
X:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aM + 1
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	y = W
	p = X
	aQ = b + 56
	aR = 2
	goto Y
}
func Fn9947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, dn, b, a4, aI, aJ, a5, aK, a6, aL, a7, aM, do, dp, a8, dq int32
	var a9, dr, ba, ad, ds, aN, dt, ae, bb, aO, aP, bc, aQ, bd, du, be int32
	var dv, bf, K, dw, bg, bh, dx, dy, dz, t, i, bi, E, bj, h, bk int32
	var bl, bm, dA, dB, u, bn, bo, bp, bq, dC, br, dD, bs, dE, dF, j int32
	var bt, dG, dH, bu, bv, bw, bx, by, af, bz, dI, bA, dJ, aR, ag, ah int32
	var ai, bB, aj, c, L, bC, d, e, o, dK, dL, bD, dM, aS, bE, aT int32
	var bF, bG, aU, aV, bH, bI, dN, dO, dP, aW, bJ, bK, dQ, bL, dR, bM int32
	var bN, f, N, bO, dS, dT, bP, bQ, ak, bR, dU, bS, aX, bT, bU, O int32
	var dV, dW, dX, dY, bV, bW, bX, dZ, d0, d1, al, bY, aY, bZ, b0, aZ int32
	var b1, P, Q, b2, b3, k, b4, b5, d2, a0, r, R, d3, d4, b6, b7 int32
	var b8, b9, ca, g, l, cb, cc, cd, ce, cf, cg, d5, d6, F, ch, ci int32
	var cj, ck, cl, d7, cm, d8, cn, d9, ea, n, co, cp, eb, ec, p, cq int32
	var a1, cr, cs, ct, cu, am, cv, ed, ee, cw, cx, a2, cy, cz, cA, cB int32
	var cC, cD, cE, cF, ef, cG, cH, eg, eh, ei, q, v, w, x, y, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, S, T, U, V, W, X, Y, an, ao int32
	var ap, aq, ar, as, at, cQ, cR, z, au, av, A, aw, B, cS, cT, cU int32
	var cV, cW, cX, cY, ej, cZ, c0, c1, a3, ek, Z, G, H, I, J, c2 int32
	var C, ax, D, ay, c3, c4, c5, c6, aa, az, s, c7, c8, aA, c9, da int32
	var aB, db, dc, aC, dd, de, df, aD, el, em, en, aE, dg, dh, aF, di int32
	var dj, aG, dk, dl, dm, ab, ac int32
	var eo, ep int64
	_, _, _, _, _, _ = dw, dz, dY, d1, ei, en
	aH = 0
	dn = m.G0
	b = dn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a4 = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ep
	if l3 == aH {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto h
	}
	if aI == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 46815
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24710
	dw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	bg = K + 5792
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	if l2 < 2 {
		goto ae
	}
	bh = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, K+98279, b)
	a = m.M
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aF == 0 {
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < di {
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dj
	if dj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == 0 {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto j
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	dm = m.G1
	Fn9771(m, dm+46793, 541, dm+2156)
	a = m.M
	ab = 0
	ac = b
d:
	m.G0 = ac + 144
	return ab
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aE == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD + 46815
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD + 24710
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aD+98279, b+80)
	a = m.M
	goto h
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
ag:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = 0
	h = m.Env.PyList_New(m, bj)
	a = m.M
	if h != 0 {
		goto ah
	}
	bk = m.G1
	Fn9771(m, bk+46793, 550, bk+2156)
	a = m.M
	aa = bj
	az = i
	s = b
ai:
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if aA == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c9 {
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = da
	if da != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+132))
	if aB == 0 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < db {
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dc
	if dc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+136))
	if aC == 0 {
		ab = aa
		ac = s
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dd {
		ab = aa
		ac = s
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = de
	if de != 0 {
		ab = aa
		ac = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ab = aa
	ac = s
	goto d
z:
	switch l2 + -2 {
	case 0:
		aO = aH
		goto F
	case 1:
		goto aj
	default:
		goto ab
	}
A:
	aM = 0
	do = m.G1
	dp = Fn9873(m, l3, l1+l2<<2, b+112, aM, b+128, l2, aI, do+46815, aM)
	a = m.M
	if dp < aM {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a8 != 0 {
		ad = a8
		goto ak
	}
	dq = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < a9 {
		goto al
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = a9 + 1
al:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	ad = ba
ak:
	if 1 < uint32(l2) {
		t = ad
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ds == 0 {
		df = l2
		goto D
	}
	aN = l2 + 1
	if aN == 2 {
		t = ad
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b+128+aN<<2)))
	if dt == 0 {
		df = aN
		goto D
	}
	t = ad
	goto b
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	goto B
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	goto C
F:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bd + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	if aO != 0 {
		t = aO
		goto b
	}
	du = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < be {
		goto ar
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = be + 1
ar:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	t = bf
	goto b
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	aO = ae
	goto F
ac:
	bg = K + 6863
	goto ad
ae:
	bh = 2
	goto af
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
at:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	u = m.Env.PyObject_VectorcallMethod(m, dB, b+112, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if u != 0 {
		goto au
	}
	cZ = 551
	c0 = i
av:
	c1 = m.G1
	Fn9771(m, c1+46793, cZ, c1+2156)
	a = m.M
	a3 = 0
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = ek
	G = a3
	H = a3
	I = a3
	J = c0
m:
	if 1073741823 < Z {
		C = G
		ax = H
		D = I
		ay = J
		goto n
	}
	c2 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c2
	if c2 != 0 {
		C = G
		ax = H
		D = I
		ay = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = G
	ax = H
	D = I
	ay = J
n:
	if C == 0 {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto o
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c5 {
		goto p
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c6
	if c6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	aa = ax
	az = ay
	s = b
	goto ai
au:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	dC = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[339])))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bs == 0 {
		goto aw
	}
	dE = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, E, br)
	a = m.M
	j = dE
ax:
	if j != 0 {
		goto ay
	}
	cZ = 552
	c0 = u
	goto av
aw:
	dF = m.Env.PyObject_GetAttr(m, E, br)
	a = m.M
	j = dF
	goto ax
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G20
	if bt == dG {
		goto az
	}
	dH = m.G21
	if bt != dH {
		goto aA
	}
az:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if bu <= 1073741823 {
		goto aB
	}
	aj = 0
	c = j
	L = 0
q:
	bC = 0
	d = bC
	e = bC
	o = aj
e:
	if L != 0 {
		goto aC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = m.G20
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK != dL {
		goto aD
	}
	if bD <= o {
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(dM+o<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bE < 1073741824 {
		bG = bE
		aU = aS
		goto I
	}
	aV = aS
J:
	f = aV
	N = o + 1
aE:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G21
	if bO == dS {
		goto aF
	}
	dT = m.G20
	if bO != dT {
		goto aG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bP != 2 {
		O = bP
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		bS = bQ
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bR + 1
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = dU
aH:
	aX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bT <= 1073741823 {
		b0 = ak
		aZ = aX
		b1 = bT
		goto L
	}
	P = ak
	Q = aX
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		g = P
		l = Q
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 == 0 {
		b8 = P
		b9 = f
		ca = Q
		goto N
	}
	g = P
	l = Q
g:
	if d == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aI:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	F = m.Env.PyObject_VectorcallMethod(m, d6, b+112, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto O
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if F != 0 {
		goto aJ
	}
	a2 = 553
P:
	cy = 0
	S = cy
	T = g
	U = l
	V = cy
	W = c
	X = a2
	Y = 0
t:
	if W == 0 {
		z = S
		au = T
		av = U
		A = V
		aw = X
		B = Y
		goto u
	}
	an = S
	ao = T
	ap = U
	aq = V
	ar = W
	as = X
	at = Y
aK:
	cQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cQ {
		z = an
		au = ao
		av = ap
		A = aq
		aw = as
		B = at
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cR
	if cR != 0 {
		z = an
		au = ao
		av = ap
		A = aq
		aw = as
		B = at
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	z = an
	au = ao
	av = ap
	A = aq
	aw = as
	B = at
u:
	if z == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto w
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cY = m.G1
	Fn9771(m, cY+46793, aw, cY+2156)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = ej
	G = au
	H = 0
	I = av
	J = u
	goto m
Q:
	S = cK
	T = cL
	U = cM
	V = cN
	W = cO
	X = cP
	Y = 0
	goto t
a:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto R
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	cK = 0
	cL = v
	cM = w
	cN = 0
	cO = x
	cP = y
	goto Q
S:
	if 1073741823 < aR {
		aj = ag
		c = ah
		L = ai
		goto q
	}
	bB = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		aj = ag
		c = ah
		L = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aj = ag
	c = ah
	L = ai
	goto q
aA:
	bx = 552
	by = 0
	af = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if af != 0 {
		goto aL
	}
	bz = 0
	q = j
	v = by
	w = bz
	x = bz
	y = bx
	goto a
aB:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	bw = 0
	aR = bv
	ag = bw
	ah = j
	ai = bw
	goto S
aL:
	dI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dI)+112))
	if bA == 0 {
		q = j
		v = by
		w = 0
		x = af
		y = bx
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = dJ
	ag = -1
	ah = af
	ai = bA
	goto S
T:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cE = 0
	cF = 552
	ef = Fn9908(m)
	a = m.M
	if ef != 0 {
		cK = r
		cL = d
		cM = e
		cN = cE
		cO = c
		cP = cF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	cG = m.G1
	if r != 0 {
		goto aM
	}
	cH = 24710
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eg = m.G25
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, cG+49421, b+64)
	a = m.M
	S = r
	T = d
	U = e
	V = cE
	W = c
	X = cF
	Y = 0
	goto t
V:
	q = cz
	v = g
	w = l
	x = c
	y = cA
	goto a
f:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 0 {
		goto aO
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bL + 1
aP:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = dR
	G = d
	H = t
	I = e
	J = u
	goto m
aC:
	bH = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bH != 0 {
		f = bH
		N = o
		goto aE
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto f
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = Fn9795(m, bI, dO)
	a = m.M
	if dP != 0 {
		goto aQ
	}
	aW = 0
	an = aW
	ao = d
	ap = e
	aq = aW
	ar = c
	as = 552
	at = aW
	goto aK
I:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
	aV = aU
	goto J
aD:
	if bD <= o {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		aV = aT
		goto J
	}
	bG = bF
	aU = aT
	goto I
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bM <= 1073741823) {
		C = d
		ax = h
		D = e
		ay = u
		goto n
	}
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	Z = bN
	G = d
	H = h
	I = e
	J = u
	goto m
N:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	g = b8
	l = ca
	goto g
aG:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto aR
	}
	q = f
	v = d
	w = e
	x = c
	y = 552
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b1 + 1
	P = b0
	Q = aZ
	goto M
aS:
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bY + 1
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= bZ {
		P = al
		Q = aY
		goto M
	}
	b0 = al
	aZ = aY
	b1 = bZ
	goto L
K:
	if O < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dV = m.G1
	dW = m.G25
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+98363, b+32)
	a = m.M
	q = f
	v = d
	w = e
	x = c
	y = 552
	goto a
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU == 2 {
		goto aS
	}
	O = bU
	goto K
aU:
	bV = 552
	if O < 0 {
		q = f
		v = d
		w = e
		x = c
		y = bV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	bW = m.G1
	if O == 1 {
		goto aV
	}
	bX = 24710
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW + bX
	dZ = m.G25
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, bW+49421, b+48)
	a = m.M
	q = f
	v = d
	w = e
	x = c
	y = bV
	goto a
aV:
	bX = 98896
	goto aW
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	r = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if r == 0 {
		cB = 0
		goto T
	}
	R = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		cB = 1
		goto T
	}
	d3 = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	d4 = Fn9907(m, d3, 2)
	a = m.M
	if !(0 <= d4) {
		S = r
		T = d
		U = e
		V = R
		W = c
		X = 552
		Y = k
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		g = r
		l = R
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		g = r
		l = R
		goto g
	}
	b8 = r
	b9 = k
	ca = R
	goto N
aJ:
	cj = Fn9895(m, F, u)
	a = m.M
	if !(0 <= cj) {
		cz = F
		cA = 553
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if cj == 0 {
		d = g
		e = l
		o = N
		goto e
	}
	d7 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[340])))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if cn == 0 {
		goto aX
	}
	d9 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, E, cm)
	a = m.M
	n = d9
aY:
	co = 554
	if n == 0 {
		a2 = co
		goto P
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cp + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	p = m.Env.PyObject_VectorcallMethod(m, ec, b+112, int32(-2147483645), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto y
	}
	a1 = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		cs = a1
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr
a0:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if p == 0 {
		a2 = co
		goto P
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cu <= am {
		goto Z
	}
	if am <= cu>>1 {
		goto Z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am + 1
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+am<<2))) = p
a2:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		d = g
		e = l
		o = N
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		d = g
		e = l
		o = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = g
	e = l
	o = N
	goto e
aX:
	ea = m.Env.PyObject_GetAttr(m, E, cm)
	a = m.M
	n = ea
	goto aY
Z:
	ee = m.Env.PyList_Append(m, h, p)
	a = m.M
	if ee != -1 {
		goto a2
	}
	cz = p
	cA = 554
	goto V
aM:
	cH = 98896
	goto aN
}
