//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p75"
	"unsafe"
)

func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69585
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aT = v + 6331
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
	aV = v + 30434
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, v+123345, b)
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
	Fn388(m, a0+69566, 2762, a0+2422)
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
	Fn388(m, cp+69566, p, cp+2422)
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
	ba = Fn399(m, B, a7, a8)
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
	a2 = Fn410(m, ah)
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
	cE = Fn524(m, l3, l1+l2<<2, b+64, aa, b+80, l2, W, cD+69585, aa)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 69585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 123923
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+123345, b+32)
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
	aT = v + 7301
	goto ad
ae:
	aU = 1
	goto af
ag:
	aV = v + 123923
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
	Fn388(m, co+69566, z, co+2422)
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
	Fn388(m, ch+69566, P, ch+2422)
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
	bU = Fn399(m, D, bS, bT)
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
	bA = Fn595(m, u, dC)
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
	bG = Fn410(m, an)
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
	cc = Fn399(m, F, ca, cb)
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
	b5 = Fn410(m, aq)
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
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, cM, b, cN, aw, ax, aS, ay, cO, cP, D, af, cQ, cR, cS, ag int32
	var aT, c, az, cT, aU, cU, aV, cV, ah, cW, cX, cY, aW, aX, cZ, S int32
	var c0, aY, c1, aZ, c2, c3, E, a0, c4, a1, c5, a2, c6, c7, T, a3 int32
	var u, c8, c9, k, a4, a5, da, a6, db, a7, dc, dd, d, aA, de, a8 int32
	var df, a9, dg, dh, U, ba, di, dj, bb, bc, aB, V, e, bd, dk, be int32
	var dl, bf, dm, dn, f, ai, do, bg, dp, dq, dr, bh, ds, dt, bi, du int32
	var bj, bk, bl, bm, F, aC, bn, dv, dw, aD, aE, bo, bp, dx, aj, ak int32
	var Z, aF, aG, dy, bq, dz, br, dA, dB, G, bs, dC, dD, bt, bu, bv int32
	var bw, H, bx, by, bz, bA, aH, I, J, dE, K, bB, bC, aa, bD, bE int32
	var aI, dF, dG, aJ, v, bF, dH, aK, dI, aL, bG, bH, al, L, N, bI int32
	var bJ, bK, bL, bM, aM, dJ, am, bN, bO, bP, bQ, ab, l, bR, dK, bS int32
	var dL, bT, dM, dN, r, dO, bU, dP, bV, dQ, dR, s, O, dS, dT, dU int32
	var dV, bW, bX, bY, bZ, dW, b0, dX, b1, dY, dZ, t, b2, b3, d0, d1 int32
	var W, b4, aN, b5, b6, b7, C, b8, b9, aO, d2, an, ca, cb, cc, cd int32
	var ce, X, j, cf, cg, ch, ci, cj, ao, ck, cl, cm, cn, w, x, y int32
	var z, A, aP, aQ, ac, n, o, g, h, p, q, i, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, ap, aq, ar, as, cy, cz, P, Q, R, cA int32
	var cB, B, Y, at, cC, cD, au, cE, cF, cG, cH, cI, ad, av, cJ, cK int32
	var cL, ae int32
	var d3 int64
	_, _, _ = cS, cY, dr
	aR = 0
	cM = m.G0
	b = cM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	cN = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	if l3 == aR {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto c
	}
	if aw == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah + 112782
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah + 123923
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ah+123345, b+16)
	a = m.M
c:
	cL = m.G1
	Fn1370(m, cL+112678, 331, cL+2819)
	a = m.M
	ae = 0
f:
	m.G0 = b + 96
	return ae
B:
	if S != 0 {
		goto U
	}
	B = 0
	Y = 333
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	cI = m.G1
	Fn1370(m, cI+112678, Y, cI+2819)
	a = m.M
	ad = 0
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		ae = ad
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cJ {
		ae = ad
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cK
	if cK != 0 {
		ae = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ae = ad
	goto f
W:
	cZ = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	S = cZ
	goto B
X:
	if D == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
m:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[13])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == az {
		goto W
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	S = cV
	goto B
z:
	if l2 != 1 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	c = ag
	goto m
A:
	ay = 0
	cO = m.G1
	cP = Fn1495(m, l3, l1+l2<<2, b+72, ay, b+68, l2, aw, cO+112782, ay)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cP < ay {
		goto X
	}
	if l2 != 0 {
		c = D
		goto m
	}
	if D != 0 {
		c = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 112782
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 123923
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+123345, b+48)
	a = m.M
	goto c
S:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto A
U:
	c0 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[14])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aZ == 0 {
		goto aa
	}
	c2 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	E = c2
ab:
	a0 = 0
	if E != 0 {
		goto ac
	}
	aP = a0
	aQ = 334
C:
	ac = 0
	n = ac
	o = ac
	g = ac
	h = ac
	p = aP
	q = aQ
	i = ac
a:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto D
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	if E == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if o == 0 {
		P = n
		Q = p
		R = q
		goto r
	}
	ap = n
	aq = o
	ar = p
	as = q
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		P = ap
		Q = ar
		R = as
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		P = ap
		Q = ar
		R = as
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	P = ap
	Q = ar
	R = as
r:
	if P == 0 {
		B = Q
		Y = R
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		B = Q
		Y = R
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		B = Q
		Y = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	Y = R
	goto d
aa:
	c3 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	E = c3
	goto ab
ac:
	c4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[15])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a2 == 0 {
		goto ae
	}
	c6 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	T = c6
af:
	a3 = 335
	if T == 0 {
		aP = a0
		aQ = a3
		goto C
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = Fn1362(m, c9, b+76, -2147483647)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if k == 0 {
		aP = u
		aQ = a3
		goto C
	}
	da = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[17])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a7 == 0 {
		goto ag
	}
	dc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	d = dc
ah:
	if d != 0 {
		goto ai
	}
	aA = 0
	w = aA
	x = aA
	y = u
	z = 336
	A = aA
b:
	n = w
	o = x
	g = 0
	h = k
	p = y
	q = z
	i = A
	goto a
ae:
	c7 = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	T = c7
	goto af
ag:
	dd = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	d = dd
	goto ah
ai:
	de = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[18])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a9 == 0 {
		goto aj
	}
	dg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	U = dg
ak:
	ba = 339
	if U == 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if dj&536870912 == 0 {
		goto al
	}
	aB = 0
	V = 338
	e = m.Env.PyList_New(m, aB)
	a = m.M
	if e == aB {
		ck = aB
		cl = V
		goto H
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	dk = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[18])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bf == bd {
		goto am
	}
	dm = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	f = dm
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	ai = 0
	if f == ai {
		ao = ai
		goto g
	}
	do = m.G5
	if f != do {
		goto ao
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 25335
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, bg+123566, b)
	a = m.M
	w = ai
	x = e
	y = 0
	z = V
	A = d
	goto b
aj:
	dh = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	U = dh
	goto ak
F:
	cn = 0
	w = cn
	x = cn
	y = u
	z = ba
	A = d
	goto b
H:
	cm = 0
	w = ck
	x = cm
	y = cm
	z = cl
	A = d
	goto b
g:
	w = ao
	x = e
	y = 0
	z = V
	A = d
	goto b
s:
	w = H
	x = e
	y = bK
	z = V
	A = d
	goto b
h:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto ap
	}
	bR = 0
	n = bR
	o = bR
	g = ab
	h = k
	p = u
	q = 338
	i = d
	goto a
I:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	I = aH
	J = aH
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dE = Fn1509(m, H, bx, b+92, b+84, b+88, by)
	a = m.M
	switch dE + 1 {
	case 0:
		L = I
		N = J
		goto t
	case 1:
		goto ar
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[16])))
	aJ = Fn1362(m, dG, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	if aJ == aI {
		L = K
		N = aa
		goto t
	}
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	if v == 0 {
		L = K
		N = aa
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH <= aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dI+aK<<2))) = v
	al = 0
w:
	if al == 0 {
		I = K
		J = aa
		goto aq
	}
	L = K
	N = aa
t:
	if N == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bK = 0
	if L != 0 {
		goto au
	}
	goto s
K:
	H = F
	bx = 0
	by = bm
	goto I
al:
	dy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[18])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if br == 0 {
		goto av
	}
	dA = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	G = dA
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	if G == 0 {
		goto F
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	bt = Fn1362(m, dD, b+76, -2147483647)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	if bt == bw {
		ck = bs
		cl = ba
		goto H
	}
	ab = bt
	goto h
am:
	dn = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	f = dn
	goto an
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = m.G9
	dt = m.G1
	if bh == ds {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[19])))
	du = m.G28
	if bh != du {
		goto ay
	}
ax:
	bj = m.Env.PyDict_Size(m, f)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk <= 1073741823 {
		goto az
	}
	Z = f
	aF = bj
	aG = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z == 0 {
		ao = ai
		goto g
	}
	H = Z
	bx = aF
	by = aG
	goto I
ay:
	if bi == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bm = 0
	F = m.Env.PyObject_VectorcallMethod(m, bi, b+72, int32(-2147483647), bm)
	a = m.M
	if F != 0 {
		goto aB
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	w = aC
	x = e
	y = aC
	z = V
	A = d
	goto b
az:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + bl
	Z = f
	aF = bj
	aG = bl
	goto M
i:
	Z = aj
	aF = ak
	aG = 0
	goto M
aA:
	dx = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aj = dx
	ak = 0
	goto i
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dv = m.G21
	if bn == dv {
		goto K
	}
	dw = m.G20
	if bn == dw {
		goto K
	}
	aD = m.Env.PyObject_GetIter(m, F)
	a = m.M
	aE = 0
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		aj = aD
		ak = aE
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		aj = aD
		ak = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aj = aD
	ak = aE
	goto i
av:
	dB = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	G = dB
	goto aw
au:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = H
	x = e
	y = bK
	z = V
	A = d
	goto b
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	Fn1339(m, J)
	a = m.M
	Fn1339(m, I)
	a = m.M
	aM = 0
	dJ = m.Env.PyList_Sort(m, e)
	a = m.M
	if dJ < aM {
		ao = aM
		goto g
	}
	am = m.Env.PyList_AsTuple(m, e)
	a = m.M
	if am == 0 {
		ao = aM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		ab = am
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		ab = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = am
	goto h
at:
	aL = m.Env.PyList_Append(m, e, v)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		al = aL
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		al = aL
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	al = aL
	goto w
ap:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	dK = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[20])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bT == 0 {
		goto aC
	}
	dM = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	r = dM
aD:
	if r != 0 {
		goto aE
	}
	w = l
	x = 0
	y = u
	z = 341
	A = d
	goto b
aC:
	dN = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	r = dN
	goto aD
aE:
	dO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[21])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bV == 0 {
		goto aF
	}
	dQ = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	s = dQ
aG:
	O = 342
	if s != 0 {
		goto aH
	}
	n = l
	o = 0
	g = r
	h = k
	p = u
	q = O
	i = d
	goto a
aF:
	dR = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	s = dR
	goto aG
aH:
	dS = m.G31
	if s == dS {
		goto O
	}
	dT = m.G30
	if s == dT {
		goto O
	}
	dU = m.G5
	if s != dU {
		goto aI
	}
O:
	dV = m.G31
	bX = base.B2i32(s == dV)
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if bX == 0 {
		goto aK
	}
	dW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[21])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b1 == 0 {
		goto aL
	}
	dY = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	t = dY
aM:
	if t != 0 {
		goto aN
	}
	n = l
	o = 0
	g = r
	h = k
	p = u
	q = O
	i = d
	goto a
aI:
	bW = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto aJ
	}
	n = l
	o = s
	g = r
	h = k
	p = 0
	q = O
	i = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	j = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if j != 0 {
		goto aO
	}
	n = l
	o = 0
	g = r
	h = k
	p = u
	q = 333
	i = d
	goto a
aK:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		X = cc
		goto e
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	X = ce
	goto e
aL:
	dZ = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	t = dZ
	goto aM
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
aP:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	W = m.Env.PyObject_VectorcallMethod(m, d1, b+72, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b4 < 1073741824 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
y:
	if W != 0 {
		goto aR
	}
	n = l
	o = 0
	g = r
	h = k
	p = 0
	q = O
	i = d
	goto a
aQ:
	aN = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b6 = aN
aT:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto y
aS:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto y
	}
	b6 = b5
	goto aT
aR:
	C = m.Env.PySequence_List(m, W)
	a = m.M
	if C == 0 {
		n = l
		o = W
		g = r
		h = k
		p = 0
		q = O
		i = d
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	aO = 0
	d2 = m.Env.PyList_Sort(m, C)
	a = m.M
	if !(aO <= d2) {
		n = l
		o = aO
		g = r
		h = k
		p = C
		q = O
		i = d
		goto a
	}
	an = m.Env.PyList_AsTuple(m, C)
	a = m.M
	if an == 0 {
		n = l
		o = aO
		g = r
		h = k
		p = C
		q = O
		i = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		X = an
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		X = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	X = an
	goto e
aO:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	cg = m.Env.PyObject_Hash(m, j)
	a = m.M
	if cg == -1 {
		ap = cf
		aq = j
		ar = 0
		as = 332
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	cj = m.Env.PyLong_FromSsize_t(m, cg)
	a = m.M
	if cj != 0 {
		ad = cj
		goto V
	}
	B = 0
	Y = 332
	goto d
}
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d8 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 69516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 123923
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, W+123345, b)
	a = m.M
d:
	cD = m.G1
	Fn3107(m, cD+69488, 127, cD+1930)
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
	Fn3088(m, h)
	a = m.M
	Fn3088(m, f)
	a = m.M
	Fn3088(m, e)
	a = m.M
	Fn3088(m, d)
	a = m.M
	cz = m.G1
	Fn3107(m, cz+69488, g, cz+1930)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[23])))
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
	cH = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, Y, cG+69516)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 69516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 123923
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, U+123345, b+32)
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
	cS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[26])))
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
	aN = Fn3110(m, aa)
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
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[27])))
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
	aX = Fn3214(m, h, A)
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
	cb = Fn3214(m, h, D)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[28])))
	t = Fn3099(m, c6)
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	I = Fn3100(m, H, a4, a5)
	a = m.M
	Fn3088(m, ag)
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
	Fn3141(m, I, J, J, J)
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
	db = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[26])))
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
	bf = Fn3110(m, ah)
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
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[30])))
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
	bo = Fn3214(m, h, B)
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
	br = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[31])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[24])))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[25])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[26])))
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
	by = Fn3110(m, ak)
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
	bD = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[32])))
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
	bH = Fn3214(m, h, C)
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33])))
	u = Fn3099(m, dG)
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dK
	P = Fn3100(m, O, bO, bP)
	a = m.M
	Fn3088(m, aq)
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
	Fn3141(m, P, Q, Q, Q)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[25])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[26])))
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
	bY = Fn3110(m, as)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[35])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[36])))
	v = Fn3099(m, dZ)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	E = Fn3100(m, S, ci, cj)
	a = m.M
	Fn3088(m, ax)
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
	cm = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[38])))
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
	Fn3141(m, E, X, X, F)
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
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3450(m, l0)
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
	Fn3644(m)
	a = m.M
	Fn3437(m, cZ+19277, I, cZ+1025)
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
	do = Fn3633(m, x, p)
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
	Fn3437(m, bG+19155, 970, bG+1025)
	a = m.M
	Fn3634(m, l1, b+56, b+52, b+48)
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
	dw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[39])))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[40])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[41])))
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
	Fn3634(m, F, b+28, b+24, b+20)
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
	m.Env.PyErr_SetString(m, c6, c4+78268)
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
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[42])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[41])))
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
	B = Fn3427(m, K, a4, a5)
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
	bd = Fn3655(m, l0, B, b+60)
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
	ar = Fn3440(m, aq)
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
	bL = Fn3440(m, aH)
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[43])))
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dI = m.G17
	if dH == dI {
		i = ac
		goto aL
	}
	bP = Fn3713(m, ac, dG)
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
	dW = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[45])))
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
	P = Fn3679(m, b+32, 4, dY+dZ+22, bV<<(uint(bW)%32)>>(uint(bX)%32)+int32(uint32(bV)>>(uint(bY)%32))&bZ|(bU<<(uint(bW)%32)>>(uint(bX)%32)+int32(uint32(bU)>>(uint(bY)%32))&bZ))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[43])))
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
	R = Fn3427(m, Q, b8, b9)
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
	Fn3472(m, R, S, S, d2)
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
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	d3 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 123923
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, Q+123345, b)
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
	Fn3995(m, a5+94514, 164, a5+2329)
	a = m.M
	L = 0
f:
	m.G0 = b + 96
	return L
N:
	a8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[48])))
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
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
	g = Fn3987(m, s, T, U)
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
	o = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[50])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[48])))
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[51])))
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
	Fn3995(m, c4+94514, ae, c4+2329)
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
	dc = Fn4207(m, l3, l1+l2<<2, b+56, b+72, l2, al, db+94662)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 94662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 123923
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, N+123345, b+32)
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
	at = Fn3998(m, as)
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[52])))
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
	bS = Fn3998(m, ay)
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
	Fn3995(m, ac+94514, 166, ac+2329)
	a = m.M
	Fn4208(m, i, b+84, b+88, b+92)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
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
	u = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[50])))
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
	ch = Fn3998(m, aK)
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
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, c2, b, c3, aE, aF, a1, c4, c5, u, ad, c6, c7, c8, ae, a2 int32
	var v, a3, e, af, c9, da, db, a4, a5, dc, a6, dd, a7, de, df, i int32
	var a8, dg, dh, a9, ba, bb, ag, di, bc, bd, be, dj, aG, ah, ai, aj int32
	var bf, ak, d, R, bg, p, c, dk, dl, bh, dm, aH, bi, aI, bj, aJ int32
	var bk, aK, bl, bm, dn, do, dp, bn, bo, j, bp, dq, dr, bq, br, bs int32
	var al, ds, bt, bu, dt, aL, am, an, ao, bv, f, ap, S, q, k, du int32
	var dv, bw, dw, aM, bx, aN, by, bz, aO, aP, bA, bB, dx, dy, dz, bC int32
	var bD, bE, w, dA, dB, dC, bF, bG, bH, aq, aQ, dD, dE, dF, bI, bJ int32
	var dG, dH, l, bK, bL, bM, bN, bO, dI, dJ, ar, bP, aR, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, g, aS, bY, bZ, b0, b1, dK, dL, o, b2, b3 int32
	var aT, aU, dM, dN, dO, dP, b4, b5, b6, b7, b8, b9, ca, cb, cc, dQ int32
	var aV, as, dR, dS, dT, cd, r, ce, dU, dV, dW, cf, T, cg, ch, ci int32
	var dX, dY, U, cj, ck, at, au, cl, cm, av, aw, aW, V, W, X, cn int32
	var co, aX, x, ax, cp, cq, s, dZ, d0, d1, cr, cs, ct, h, cu, cv int32
	var d2, ay, d3, az, d4, d5, d6, d7, d8, d9, ea, eb, ec, aY, y, cw int32
	var cx, cy, ed, ee, ef, aA, cz, cA, cB, aB, aZ, eg, eh, ei, cC, cD int32
	var ej, ek, el, n, cE, cF, cG, cH, A, z, B, C, D, E, cI, cJ int32
	var aC, F, G, Y, H, I, J, cK, cL, cM, cN, Z, aa, ab, t, cO int32
	var cP, cQ, cR, cS, K, L, N, cT, O, P, Q, cU, cV, cW, cX, cY int32
	var cZ, aD, c0, c1, ac int32
	var em int64
	_, _ = c8, db
	a0 = 0
	c2 = m.G0
	b = c2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	c3 = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	if l3 == a0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto b
	}
	if aE == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 104589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 123923
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, af+123345, b)
	a = m.M
b:
	cQ = m.G1
	Fn4905(m, cQ+104455, 29, cQ+2080)
	a = m.M
	ac = 0
e:
	m.G0 = b + 80
	return ac
k:
	if e == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if O == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if Q == 0 {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == 0 {
		ac = P
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c0 {
		ac = P
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c1
	if c1 != 0 {
		ac = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = P
	goto e
c:
	cT = m.G1
	Fn4905(m, cT+104455, L, cT+2080)
	a = m.M
	O = K
	P = a3
	Q = N
	goto k
C:
	cS = 0
	K = cS
	L = cR
	N = cS
	goto c
ad:
	dc = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[55])))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a7 == 0 {
		goto ae
	}
	de = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, v, a6)
	a = m.M
	i = de
af:
	if i != 0 {
		goto ag
	}
	cR = 33
	goto C
ah:
	if u == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	a3 = 0
	e = m.Env.PySet_New(m, a3)
	a = m.M
	if e != 0 {
		goto ad
	}
	cR = 32
	goto C
A:
	if l2 != 1 {
		goto ac
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	v = ae
	goto o
B:
	c4 = m.G1
	c5 = Fn4952(m, l3, l1+l2<<2, b+64, b+52, l2, aE, c4+104589)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c5 < 0 {
		goto ah
	}
	if l2 != 0 {
		v = u
		goto o
	}
	if u != 0 {
		v = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 104589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 123923
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ad+123345, b+32)
	a = m.M
	goto b
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	goto B
ae:
	df = m.Env.PyObject_GetAttr(m, v, a6)
	a = m.M
	i = df
	goto af
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G20
	if a8 == dg {
		goto ak
	}
	dh = m.G21
	if a8 != dh {
		goto al
	}
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a9 <= 1073741823 {
		goto am
	}
	ak = 0
	d = i
	R = 0
p:
	bg = b + 68
	p = ak
	c = 0
q:
	if R != 0 {
		goto an
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G20
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk != dl {
		goto ao
	}
	if bh <= p {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dm+p<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bi < 1073741824 {
		aJ = aH
		bk = bi
		goto D
	}
	aK = aH
E:
	x = aK
	ax = p + 1
ap:
	if c == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto aq
	}
	aC = 0
s:
	F = x
	G = aC
	Y = d
	H = 34
	I = 0
	J = 0
F:
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if G == 0 {
		Z = F
		aa = H
		ab = I
		t = J
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		Z = F
		aa = H
		ab = I
		t = J
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		Z = F
		aa = H
		ab = I
		t = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = F
	aa = H
	ab = I
	t = J
g:
	if t == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	K = Z
	L = aa
	N = ab
	goto c
d:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if B == 0 {
		Z = A
		aa = C
		ab = D
		t = E
		goto g
	}
	F = A
	G = 0
	Y = B
	H = C
	I = D
	J = E
	goto F
I:
	if 1073741823 < aG {
		ak = ah
		d = ai
		R = aj
		goto p
	}
	bf = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		ak = ah
		d = ai
		R = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ak = ah
	d = ai
	R = aj
	goto p
al:
	ag = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ag != 0 {
		goto ar
	}
	bd = 0
as:
	be = 0
	A = be
	z = i
	B = bd
	C = 33
	D = be
	E = 0
	goto d
am:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 0
	aG = ba
	ah = bb
	ai = i
	aj = bb
	goto I
at:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = dj
	ah = -1
	ai = ag
	aj = bc
	goto I
ar:
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(di)+112))
	if bc != 0 {
		goto at
	}
	bd = ag
	goto as
J:
	aX = 0
	F = c
	G = aX
	Y = cn
	H = co
	I = aX
	J = aX
	goto F
f:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	j = m.Env.PyObject_Dir(m, v)
	a = m.M
	if j != 0 {
		goto au
	}
	K = c
	L = 36
	N = 0
	goto c
an:
	bl = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bl != 0 {
		x = bl
		ax = p
		goto ap
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto f
	}
	dn = m.G22
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = Fn4953(m, bm, do)
	a = m.M
	if dp != 0 {
		goto av
	}
	cn = d
	co = 33
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk + 1
	aK = aJ
	goto E
ao:
	if bh <= p {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		aK = aI
		goto E
	}
	aJ = aI
	bk = bj
	goto D
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
au:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dq = m.G20
	if bp == dq {
		goto aw
	}
	dr = m.G21
	if bp != dr {
		goto ax
	}
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq <= 1073741823 {
		goto ay
	}
	f = j
	ap = 0
	S = 0
u:
	q = ap
	k = 0
L:
	if S != 0 {
		goto az
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if du != dv {
		goto aA
	}
	if bw <= q {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dw+q<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bx < 1073741824 {
		bz = bx
		aO = aM
		goto M
	}
	aP = aM
N:
	g = aP
	aS = q + 1
aB:
	if k == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aC:
	b1 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	o = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	aT = 37
	aU = 0
	if o == aU {
		aW = aT
		goto w
	}
	dM = m.G31
	if o == dM {
		goto P
	}
	dN = m.G30
	if o == dN {
		goto P
	}
	dO = m.G5
	if o != dO {
		goto aD
	}
P:
	dP = m.G31
	b6 = base.B2i32(o == dP)
aE:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if b6 != 0 {
		q = aS
		k = g
		goto L
	}
	b9 = m.Env.PySet_Contains(m, e, g)
	a = m.M
	if -1 < b9 {
		cc = b9
		goto aF
	}
	ca = 0
	cb = Fn4954(m, e, g)
	a = m.M
	if cb < ca {
		av = aT
		aw = ca
		goto i
	}
	cc = cb
aF:
	if cc != 0 {
		q = aS
		k = g
		goto L
	}
	dQ = m.G1
	aV = 39
	as = m.Env.PyObject_Repr(m, g)
	a = m.M
	if as == 0 {
		aW = aV
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[58])))
	dS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dT = m.G17
	if dS == dT {
		r = as
		goto aG
	}
	cd = Fn4955(m, as, dR)
	a = m.M
	if cd == 0 {
		aW = aV
		goto w
	}
	r = cd
aG:
	ce = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	T = Fn4956(m, b+64, dW+41, cf<<25>>31+int32(uint32(cf)>>2)&7)
	a = m.M
	if T == 0 {
		V = aU
		W = aV
		X = r
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	U = Fn4898(m, dY, b+60, -2147483647)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	at = 38
	if U == 0 {
		av = at
		aw = ci
		goto i
	}
	au = 0
	Fn4957(m, U, au)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		av = at
		aw = au
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		av = at
		aw = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = 0
	W = at
	X = au
j:
	A = c
	z = f
	B = V
	C = W
	D = g
	E = X
	goto d
T:
	if 1073741823 < aL {
		f = am
		ap = an
		S = ao
		goto u
	}
	bv = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		f = am
		ap = an
		S = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = am
	ap = an
	S = ao
	goto u
ax:
	al = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if al != 0 {
		goto aH
	}
	cn = j
	co = 36
	goto J
ay:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	bs = 0
	aL = br
	am = j
	an = bs
	ao = bs
	goto T
aH:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if bt == 0 {
		bu = 0
		A = c
		z = al
		B = j
		C = 36
		D = bu
		E = bu
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = dt
	am = al
	an = -1
	ao = bt
	goto T
w:
	V = aU
	W = aW
	X = 0
	goto j
i:
	V = 0
	W = av
	X = aw
	goto j
h:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto aI
	}
	dA = m.G1
	dB = m.G6
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetString(m, dC, dA+54851)
	a = m.M
	K = c
	L = 42
	N = k
	goto c
az:
	bA = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bA != 0 {
		g = bA
		aS = q
		goto aB
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto h
	}
	dx = m.G22
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn4953(m, bB, dy)
	a = m.M
	if dz != 0 {
		goto aJ
	}
	bC = 0
	A = c
	z = f
	B = bC
	C = 36
	D = k
	E = bC
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz + 1
	aP = aO
	goto N
aA:
	if bw <= q {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+16+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		aP = aN
		goto N
	}
	bz = by
	aO = aN
	goto M
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bG = b + 68
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[61])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[62])))
	if aQ != dD {
		goto aL
	}
	bI = 24
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq+bI)))
	if bJ == 0 {
		goto V
	}
	dG = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aq, bG, -2147483646, 0)
	a = m.M
	l = dG
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bM = 42
	if l == 0 {
		K = c
		L = bM
		N = k
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
aO:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ar = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto x
	}
	aR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		bR = aR
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ
aP:
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if ar == 0 {
		K = c
		L = bM
		N = k
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		O = c
		P = bV
		Q = k
		goto k
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	O = c
	P = bX
	Q = k
	goto k
V:
	dH = m.Env.PyObject_VectorcallDict(m, aq, bG, int32(-2147483646), int32(0))
	a = m.M
	l = dH
	goto aN
aL:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+85)))
	if dE&8 == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	bI = dF
	goto aM
aD:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto aE
	}
	V = o
	W = aT
	X = b4
	goto j
aq:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[64])))
	d1 = m.Env.PyObject_GetOptionalAttr(m, x, d0, b+64)
	a = m.M
	if d1 != 0 {
		goto aQ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cr + 1
aR:
	h = s
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	d2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[65])))
	if ay == 0 {
		goto aT
	}
	d3 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[66])))
	switch az + -128 {
	case 0:
		goto aU
	case 1:
		aY = az
		goto y
	case 2:
		goto aV
	default:
	}
	if az != 8 {
		aY = az
		goto y
	}
	d4 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	n = d4
a:
	if n == 0 {
		aC = h
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		p = ax
		c = x
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		p = ax
		c = x
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = ax
	c = x
	goto q
aQ:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != 0 {
		h = cs
		goto aS
	}
	ct = 0
	A = x
	z = s
	B = d
	C = 34
	D = ct
	E = ct
	goto d
aU:
	el = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, e, b+56, 1)
	a = m.M
	n = el
	goto a
z:
	cB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[62])))
	if aZ != eg {
		goto aW
	}
	cC = 24
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(aB+cC)))
	if cD == 0 {
		goto aa
	}
	ej = m.T0[cD].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, bg, -2147483646, 0)
	a = m.M
	n = ej
	goto a
y:
	if aY&1 == 0 {
		goto z
	}
	y = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if y == 0 {
		aC = h
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[65])))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[66]))))
	if ed&2 == 0 {
		goto aZ
	}
	ee = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, e, y, 0)
	a = m.M
	aA = ee
a0:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		n = aA
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		n = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = aA
	goto a
aT:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[67])))
	if d7 != 0 {
		goto z
	}
	d8 = Fn4958(m)
	a = m.M
	if d8 < 0 {
		aC = h
		goto s
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[65])))
	if ea == 0 {
		goto z
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[66])))
	aY = ec
	goto y
aV:
	d5 = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b+56, 1, 0)
	a = m.M
	n = d5
	goto a
aZ:
	ef = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	aA = ef
	goto a0
aa:
	ek = m.Env.PyObject_VectorcallDict(m, aB, bg, int32(-2147483646), int32(0))
	a = m.M
	n = ek
	goto a
aW:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+85)))
	if eh&8 == 0 {
		goto aa
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	cC = ei
	goto aX
}
func Fn5701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aC = m.G1
	Fn5495(m, aC+29392, 221, aC+1056)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29428
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+123345, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[71])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[71]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+940180+aa<<2)+1328))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	p = Fn5695(m, aV, aU+3479, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn5665(m, l3, N, b+64, b+80, l2, l, aK+29428)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn5665(m, l3, N, b+64, b+80, l2, l, aF+29428)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn5495(m, ak+29392, 221, ak+1056)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dv = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[78])))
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
	cf = Fn9245(m, l3, l1+l2<<2, b+80, 0, b+64, ao, U, ce+82280, ap)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 82280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30434
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, P+123345, b+32)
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
	Fn8947(m, cc+82246, 875, cc+967)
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
	Fn8947(m, bV+82246, w, bV+967)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 82280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 30434
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+123345, b)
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[80])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82])))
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
	Fn8947(m, bT+82246, q, bT+967)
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
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[83])))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[85])))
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
	c = Fn8957(m, y, a7, a8, a9)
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
	aZ = Fn8967(m, ac)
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
	Fn8947(m, bQ+82246, v, bQ+967)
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
	bu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[86])))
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
	Fn8947(m, bq+82246, 880, bq+967)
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
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[87])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[88])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[86])))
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
	db = Fn9325(m, o)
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
	bE = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[86])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[89])))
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
	do = Fn9325(m, p)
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
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8975(m, l0)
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
	Fn9279(m)
	a = m.M
	Fn8947(m, cP+80107, U, cP+967)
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
	Fn8949(m, l1, q, p, r)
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
	dA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[83])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[90])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[91])))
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
	Fn8949(m, l1, q, p, r)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[92])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[93])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	y = Fn8957(m, df, b+4, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	Fn8899(m, W)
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
	m.Env.PyErr_SetString(m, cW, cU+78268)
	a = m.M
	e = aQ
	f = an
	goto a
ak:
	cX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[79])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[95])))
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
	K = Fn8957(m, J, bo, bp, bq)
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
	ba = Fn9258(m, db)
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
	Fn8996(m, y, X, X, X)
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
	av = Fn8967(m, au)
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[96])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[97])))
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
	bL = Fn9287(m, l0, A, b+44)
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
	b6 = Fn8967(m, aC)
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
	Fn8949(m, l1, q, p, r)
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
	Fn8947(m, cx+80073, 955, cx+967)
	a = m.M
	Fn8948(m, l1, b+36, b+32, b+40)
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
	Fn8992(m, d2, d3, d4, d5)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn8949(m, l1, q, p, r)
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
	Fn8949(m, l1, q, p, r)
	a = m.M
	e = 958
	f = cy
	goto a
a1:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8899(m, d6)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8899(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8899(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn8949(m, l1, q, p, r)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[98])))
	aO = 0
	G = m.Env.PyObject_VectorcallMethod(m, ec, b, int32(-2147483643), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	Fn8899(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cC = 960
	if G == aO {
		i = cC
		j = ai
		goto b
	}
	cD = Fn9287(m, l0, G, b+44)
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
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
}
func Fn9558(m *base.Module) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	U = Fn9576(m, b+156, b+160, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = U
	if U == 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	O = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[111])))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	W = Fn9576(m, b+152, b+160, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[118]))) = W
	if W == V {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	P = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[111])))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
	Y = Fn9576(m, b+148, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121]))) = Y
	if Y == X {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	Q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
	be = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116])))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	aa = Fn9576(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123]))) = aa
	if aa == Z {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	ab = Fn9576(m, b+140, b+160, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	ac = Fn9576(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	ex = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ex
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	ad = Fn9576(m, b+132, b+160, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))) = ad
	if ad == 0 {
		goto a
	}
	g = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	ey = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ey
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	ae = Fn9576(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	ez = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ez
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	af = Fn9576(m, b+124, b+160, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	ag = Fn9576(m, b+120, b+160, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157]))) = ag
	if ag == 0 {
		goto a
	}
	A = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[159])))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[160])))
	ah = Fn9576(m, b+116, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	ai = Fn9576(m, b+112, b+160, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164]))) = ai
	if ai == 0 {
		goto a
	}
	p = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	aj = Fn9576(m, b+108, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168]))) = aj
	if aj == 0 {
		goto a
	}
	q = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	ak = Fn9576(m, b+104, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173]))) = ak
	if ak == 0 {
		goto a
	}
	C = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	al = Fn9576(m, b+100, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	am = Fn9576(m, b+96, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[179]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	an = Fn9576(m, b+92, b+160, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	ao = Fn9576(m, b+88, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	ap = Fn9576(m, b+84, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	cU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	aq = Fn9576(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197]))) = aq
	if aq == 0 {
		goto a
	}
	G = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[199])))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[200])))
	ar = Fn9576(m, b+76, b+160, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[201]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	as = Fn9576(m, b+72, b+160, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	da = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[206])))
	at = Fn9576(m, b+68, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	df = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	au = Fn9576(m, b+64, b+160, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209]))) = au
	if au == 0 {
		goto a
	}
	h = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	av = Fn9576(m, b+60, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214]))) = av
	if av == 0 {
		goto a
	}
	i = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	aw = Fn9576(m, b+56, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218]))) = aw
	if aw == 0 {
		goto a
	}
	j = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	ax = Fn9576(m, b+52, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222]))) = ax
	if ax == 0 {
		goto a
	}
	k = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	ay = Fn9576(m, b+48, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230])))
	aA = Fn9576(m, b+44, b+160, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[231]))) = aA
	if aA == 0 {
		goto a
	}
	v = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	aB = Fn9576(m, b+40, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	aC = Fn9576(m, b+36, b+160, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238]))) = aC
	if aC == 0 {
		goto a
	}
	w = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	aD = Fn9576(m, b+32, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243]))) = aD
	if aD == 0 {
		goto a
	}
	J = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[245])))
	aE = Fn9576(m, b+28, b+160, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[246]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[249])))
	aF = Fn9576(m, b+24, b+160, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250]))) = aF
	if aF == 0 {
		goto a
	}
	K = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253])))
	aG = Fn9576(m, b+20, b+160, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[254]))) = aG
	if aG == 0 {
		goto a
	}
	L = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257])))
	aH = Fn9576(m, b+16, b+160, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[258]))) = aH
	if aH == 0 {
		goto a
	}
	y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	aI = Fn9576(m, b+12, b+160, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262]))) = aI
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
func Fn10292(m *base.Module, l0 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[263])))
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
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[263]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[264]))) = O
	ae = 0
	if O != 0 {
		goto G
	}
	c = ae
	b = 1
a:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[263])))
	if dZ == 0 {
		goto H
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[264])))
	if c^1|base.B2i32(d1 == 0) != 0 {
		goto c
	}
	d2 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[265])))
	if J == 0 {
		goto e
	}
	d3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[266])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[264])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[263])))
	if ad == 0 {
		goto d
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[263]))) = 0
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
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[263])))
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
	m.Env.PyErr_SetString(m, cH, cF+121902)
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
	aR = m.Env.PyImport_AddModuleRef(m, aQ+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[267]))) = aR
	if aR == 0 {
		c = ae
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[268]))) = aT
	if aT == 0 {
		c = ae
		b = 1
		goto a
	}
	aU = 0
	af = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[263])))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[267])))
	cK = m.Env.PyObject_SetAttrString(m, cI, af+104650, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah + 61460
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah + 61061
	aW = e + 32
	cM = m.Env.PyOS_snprintf(m, aW, int32(200), ah+91543, e)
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
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[269]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+123923, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[270]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	aj = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+123923, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[271]))) = a4
	if a4 == aj {
		c = aj
		b = 1
		goto a
	}
	ak = 0
	a5 = 1
	cP = m.G1
	a6 = m.Env.PyUnicode_DecodeUTF8(m, cP+488720, a5, ak)
	a = m.M
	if a6 == ak {
		goto g
	}
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[272]))) = a6
	P = 28
	al = a5
S:
	a7 = m.G1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+488672+P+-24))))
	a8 = cR & 31
	a9 = 0
	ba = m.Env.PyUnicode_DecodeUTF8(m, a7+488720+al, a8, a9)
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
	*(*int32)(unsafe.Add(a, uint32(cS+975428+P))) = bb
	bc = P + 4
	if bc != 72 {
		P = bc
		al = al + a8
		goto S
	}
	g = 1
	h = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[272])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = h
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[273])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = h
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[274])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = h
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[275])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = h
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[276])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = h
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[277])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = h
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[278])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = h
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[279])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = h
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[280])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = h
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[281])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = h
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[282])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = h
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[283])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = h
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[284])))
	if du == 0 {
		goto T
	}
	am = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	dw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[275])))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[273])))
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
	dA = m.Env.PyDict_GetItemString(m, an, dz+61460)
	a = m.M
	if dA != 0 {
		goto U
	}
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[263])))
	dC = m.Env.PyDict_SetItemString(m, an, bd+61460, dB)
	a = m.M
	if dC < 0 {
		goto f
	}
U:
	be = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[264])))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[282])))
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
	Fn10291(m, ap)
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
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[264])))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[282])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[282])))
	j = Fn10293(m, dL)
	a = m.M
	if j == 0 {
		c = p
		b = o
		goto a
	}
	dM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[280])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[276])))
	F = Fn10293(m, dR)
	a = m.M
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	z = Fn10294(m, k, e+36)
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
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[264])))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[281])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[264])))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[278])))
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
	aA = m.Env.PyCode_NewEmpty(m, bV+2468, bV+61455, b)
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
	m.Env.PyErr_SetString(m, d8, d6+61455)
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
	u = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[265])))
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
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[265]))) = Z
	*(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[266]))) = 274877906945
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
	b4 = m.Env.PyCode_NewEmpty(m, b3+2468, b3+61455, b)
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
	q = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[266])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[285]))) = cj
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[265]))) = aH
	ek = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[266])))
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[266])))
	cr = em
at:
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[266]))) = cr + 1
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
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10470(m, l0)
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
	Fn10598(m)
	a = m.M
	Fn10459(m, cz+5950, E, cz+1804)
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
	Fn10436(m, O)
	a = m.M
	Fn10436(m, O)
	a = m.M
	Fn10436(m, O)
	a = m.M
	bL = m.G1
	Fn10459(m, bL+5929, 139, bL+1804)
	a = m.M
	Fn10594(m, l1, b+32, b+24, b+28)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[286])))
	Q = m.Env.PyObject_VectorcallMethod(m, dl, b+40, int32(-2147483647), bN)
	a = m.M
	Fn10436(m, P)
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
	Fn10597(m, l1, bI, bJ, bK)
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
	Fn10436(m, aP)
	a = m.M
	Fn10436(m, aQ)
	a = m.M
	Fn10436(m, aR)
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
	m.Env.PyErr_SetString(m, cH, cF+78268)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[287])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[288])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[289])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[290])))
	w = Fn10453(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	a8 = 135
	if w == 0 {
		n = ar
		o = a8
		goto a
	}
	as = 0
	Fn10491(m, w, as, as)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[291])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[292])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[293])))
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
	bz = Fn10593(m, l0, df, b+36)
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[294])))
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
	Fn10436(m, dj)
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
	Fn10595(m, l1, b+20, b+16, b+12)
	a = m.M
	dm = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[293])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[295])))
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
	Fn10436(m, dt)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10436(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10436(m, dv)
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[288])))
	k = m.Env.PyObject_VectorcallMethod(m, dD, b+40, int32(-2147483647), V)
	a = m.M
	Fn10436(m, U)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[296])))
	l = m.Env.PyObject_VectorcallMethod(m, dJ, b+40, int32(-2147483647), Y)
	a = m.M
	Fn10436(m, X)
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
	Fn10486(m, dY, dZ, d0, d1)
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
	cf = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[293])))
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
	Fn10597(m, l1, dO, dP, dQ)
	a = m.M
	ac = S
	ad = 144
	goto l
J:
	S = 0
	Fn10436(m, S)
	a = m.M
	Fn10436(m, S)
	a = m.M
	dw = m.G25
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn10596(m, l1, dx)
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
	Fn10597(m, l1, dz, dA, dB)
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	ci = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dX, b+40, int32(-2147483646), ci)
	a = m.M
	Fn10436(m, y)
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
func Fn10960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d7 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[298])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 77163
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 123923
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, R+123345, b+48)
	a = m.M
d:
	aA = m.G1
	Fn10781(m, aA+77117, 119, aA+933)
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
	Fn10781(m, cz+77117, f, cz+933)
	a = m.M
	D = 0
	goto h
i:
	cT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[301])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[299])))
	ad = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[300])))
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
	cH = Fn10947(m, l3, l1+l2<<2, b+112, b+108, l2, ab, cG+77163)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 77163
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 123923
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, P+123345, b+80)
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
	az = Fn10802(m, ad)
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
	d3 = Fn10962(m)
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
	cu = 30434
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	d4 = m.G25
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ct+59554, b+32)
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
	d = Fn10786(m, F, aJ, aK)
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
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[302])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[303])))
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
	c5 = m.Env.PyErr_Format(m, c4, c2+123429, b)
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
	aZ = 30434
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + aZ
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aY+59554, b+16)
	a = m.M
	r = d
	s = ah
	t = aX
	goto c
au:
	aZ = 123923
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
	db = Fn10961(m, da, 2)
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
	bq = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[302])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[304])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[303])))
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[304])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[305])))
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
	y = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[306])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[305])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[302])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[307])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[308])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[309])))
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
	cu = 123923
	goto ab
}
func Fn11045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	dQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[311])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 73230
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, B+123345, b)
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
	Fn10781(m, b9+73135, 898, b9+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 73230
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30434
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, L+123345, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[312])))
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
	Fn10781(m, b0+73135, d, b0+933)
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
	ck = Fn10947(m, l3, ab, b+64, b+56, l2, A, cj+73230)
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
	cf = Fn10947(m, l3, ab, b+64, b+56, l2, A, ce+73230)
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
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[313])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[313])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[314])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315])))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[316])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[317])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[318])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[319])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[320])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[317])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[312])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[318])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[319])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[321])))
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
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[306])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[312])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[322])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[323])))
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
func Fn12654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d4 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[325])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 34767
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30434
	cX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aU = D + 6331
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
	c0 = m.Env.PyErr_Format(m, cZ, D+123345, b)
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
	Fn12445(m, cP+34682, 600, cP+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 34767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 30434
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+123345, b+32)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[326])))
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
	Fn12445(m, cB+34682, l, cB+903)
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
	cS = Fn12564(m, l3, l1+l2<<2, b+80, ar, b+64, l2, an, cR+34767, ar)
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
	Q = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[327])))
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
	T = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[327])))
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
	aU = D + 7301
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[328])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[329])))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[330])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[331])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[332])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[329])))
	az = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[326])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[333])))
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
	bc = Fn12584(m, h, r)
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
	a5 = Fn12448(m, az)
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
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[332])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[334])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[335])))
	dw = m.Env.PyDict_SetItem(m, e, dv, A)
	a = m.M
	if dw < bx {
		aD = bx
		goto u
	}
	by = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[336])))
	dz = m.Env.PyDict_SetItem(m, e, dy, E)
	a = m.M
	if dz < by {
		aD = by
		goto u
	}
	aC = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[337])))
	dC = m.Env.PyDict_SetItem(m, e, dB, d)
	a = m.M
	if dC < aC {
		aD = aC
		goto u
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[338])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[339])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[340])))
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
	bS = Fn12448(m, aE)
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
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	u = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[342])))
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
func Fn12785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[344])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 83020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 123923
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, W+123345, b)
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
	Fn12714(m, aZ+83013, 167, aZ+3029)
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
	Fn12714(m, cL+83013, j, cL+3029)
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
	c = Fn12713(m, D, a6, a7)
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
	a1 = Fn12720(m, ax)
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
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[345])))
	ax = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[346])))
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
	c1 = Fn12760(m, l3, l1+l2<<2, b+64, b+56, l2, as, c0+83020)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 83020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 123923
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, U+123345, b+32)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[345])))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[347])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[348])))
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
	bw = Fn12720(m, aC)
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
	dA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[345])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[349])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[350])))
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
	bG = Fn12720(m, aE)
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
	u = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[351])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[352])))
	e = Fn12704(m, dP)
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[353])))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = m.G17
	if dY == dZ {
		r = Z
		goto aU
	}
	b2 = Fn12775(m, Z, dX)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = Fn12780(m, b+84, 3, d2+86, b6<<25>>31+int32(uint32(b6)>>2)&7)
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
	dU = Fn12779(m, d)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	w = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[357])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[358])))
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
