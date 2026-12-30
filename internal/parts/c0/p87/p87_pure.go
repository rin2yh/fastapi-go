//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p86"
	"unsafe"
)

func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bX, b, ao, U, V, ap, W, aq, X, ar, Y, bY, bZ, as, b0 int32
	var at, b1, au, D, b2, Z, b3, E, av, aa, ab, aw, ac, ax, b4, ay int32
	var b5, az, y, b6, aA, aB, b7, b8, b9, u, l, aC, d, aD, ca, ad int32
	var cb, z, aE, aF, cc, cd, ce, aG, k, cf, cg, ae, af, aH, aI, aJ int32
	var aK, A, aL, v, aM, c, aN, aO, aP, aQ, F, aR, aS, ch, ci, aT int32
	var aU, cj, aV, ck, aW, cl, cm, i, ag, cn, co, cp, cq, aX, aY, aZ int32
	var a0, cr, a1, cs, a2, ct, cu, j, cv, cw, cx, cy, a3, a4, a5, a6 int32
	var a7, cz, o, a8, cA, cB, e, a9, ba, bb, bc, bd, cC, cD, cE, cF int32
	var be, G, bf, bg, bh, bi, bj, bk, bl, w, bm, bn, bo, cG, cH, n int32
	var bp, bq, cI, p, br, cJ, cK, bs, bt, bu, bv, bw, bx, by, ah, bz int32
	var bA, q, r, s, bB, bC, bD, bE, bF, f, g, h, bG, H, ai, aj int32
	var cL, ak, I, al, J, bH, x, B, cM, am, an, K, bI, t, L, bJ int32
	var bK, N, bL, bM, O, bN, bO, bP, P, cN, cO, cP, Q, bQ, bR, R int32
	var bS, bT, S, bU, bV, bW, C int32
	var cQ, cR int64
	_, _, _ = b6, b9, cP
	T = 0
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == T {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 115387
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aA = y + 6360
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 2 {
		goto S
	}
	aB = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, y+124823, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	bW = m.G1
	Fn389(m, bW+115368, 1290, bW+2451)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 115387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30796
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+124823, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
U:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ad, cb)
	a = m.M
	if z == 0 {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		k = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	k = z
s:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cg = m.G43
	if cf == cg {
		goto W
	}
	A = k
	aL = b + 68
	v = 0
	aM = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn400(m, A, aL, aM)
	a = m.M
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	F = 0
	if c != 0 {
		goto Y
	}
	f = F
	g = l
	h = 1292
a:
	bG = m.G1
	Fn389(m, bG+115368, h, bG+2451)
	a = m.M
	H = f
	ai = g
	aj = 0
Z:
	if H == 0 {
		x = ai
		B = aj
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = H
	I = ai
	al = cL
	J = aj
aa:
	if 1073741823 < al {
		x = I
		B = J
		goto e
	}
	bH = al + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH
	if bH != 0 {
		x = I
		B = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	x = I
	B = J
e:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	am = cM
	an = x
	K = B
ab:
	if 1073741823 < am {
		t = K
		goto k
	}
	bI = am + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bI
	if bI != 0 {
		t = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		C = t
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		C = t
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		C = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	C = t
	goto d
n:
	switch l2 + -2 {
	case 0:
		aa = T
		goto u
	case 1:
		goto ac
	default:
		goto P
	}
o:
	Y = 0
	bY = m.G1
	bZ = Fn526(m, l3, l1+l2<<2, b+64, Y, b+80, l2, U, bY+115387, Y)
	a = m.M
	if bZ < Y {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		D = as
		goto ad
	}
	b0 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto ae
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
ae:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	D = au
ad:
	if 1 < uint32(l2) {
		u = D
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b2 == 0 {
		bP = l2
		goto r
	}
	Z = l2 + 1
	if Z == 2 {
		u = D
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+80+Z<<2)))
	if b3 == 0 {
		bP = Z
		goto r
	}
	u = D
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	goto o
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	goto p
O:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto q
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	if aa != 0 {
		u = aa
		goto b
	}
	b4 = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ay {
		goto ak
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ay + 1
ak:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	u = az
	goto b
ac:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	aa = E
	goto u
Q:
	aA = y + 7330
	goto R
S:
	aB = 2
	goto T
v:
	f = 0
	g = l
	h = 1292
	goto a
V:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto am
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aF, cd)
	a = m.M
	if ce == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aG = Fn411(m, ad)
	a = m.M
	if aG == 0 {
		goto v
	}
	k = aG
	goto s
W:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
an:
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	A = ae
	aL = b + 64
	v = af
	aM = 2
	goto X
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[4])))
	if c != ci {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto aq
	}
	t = c
	goto k
ap:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5])))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto ar
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, aV)
	a = m.M
	i = cl
as:
	ag = 1296
	if i == 0 {
		f = F
		g = c
		h = ag
		goto a
	}
	cn = m.G31
	if i == cn {
		goto y
	}
	co = m.G30
	if i == co {
		goto y
	}
	cp = m.G5
	if i != cp {
		goto at
	}
y:
	cq = m.G31
	aY = base.B2i32(i == cq)
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if aY != 0 {
		goto A
	}
	cr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a2 == 0 {
		goto av
	}
	ct = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	j = ct
aw:
	if j == 0 {
		f = F
		g = c
		h = ag
		goto a
	}
	cv = m.G31
	if j == cv {
		goto B
	}
	cw = m.G30
	if j == cw {
		goto B
	}
	cx = m.G5
	if j != cx {
		goto ax
	}
B:
	cy = m.G31
	a4 = base.B2i32(j == cy)
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if a4 != 0 {
		goto A
	}
	w = 0
az:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aB:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cI = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[7])))
	if p == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
aC:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[8])))
	bs = m.Env.PyObject_VectorcallMethod(m, cK, b+64, int32(-2147483646), p)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if bs != 0 {
		H = w
		ai = c
		aj = bs
		goto Z
	}
	f = w
	g = c
	h = 1302
	goto a
aq:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	am = aU
	an = c
	K = c
	goto ab
ar:
	cm = m.Env.PyObject_GetAttr(m, d, aV)
	a = m.M
	i = cm
	goto as
I:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	f = bD
	g = c
	h = bF
	goto a
f:
	if r == 0 {
		f = q
		g = c
		h = s
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		f = q
		g = c
		h = s
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		f = q
		g = c
		h = s
		goto a
	}
	bD = q
	bE = r
	bF = s
	goto I
J:
	if bj == 0 {
		w = e
		goto az
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto aD
	}
	x = c
	B = e
	goto e
K:
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		f = F
		g = c
		h = ag
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	bh = 1296
	bi = 0
	if bg != 0 {
		f = bi
		g = c
		h = bh
		goto a
	}
	bD = bi
	bE = G
	bF = bh
	goto I
at:
	aX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aX < 0 {
		G = i
		goto K
	}
	aY = aX
	goto au
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cz = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[7])))
	if o != 0 {
		goto aF
	}
	bd = d
aG:
	q = 0
	r = bd
	s = 1297
	goto f
av:
	cu = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	j = cu
	goto aw
ax:
	a3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a3 < 0 {
		G = j
		goto K
	}
	a4 = a3
	goto ay
aH:
	cC = m.G31
	if e == cC {
		goto L
	}
	cD = m.G30
	if e == cD {
		goto L
	}
	cE = m.G5
	if e != cE {
		goto aI
	}
L:
	cF = m.G31
	bj = base.B2i32(e == cF)
	goto J
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
aJ:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	e = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483646), o)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto M
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if e != 0 {
		goto aH
	}
	bd = 0
	goto aG
aI:
	be = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= be {
		bj = be
		goto J
	}
	f = e
	g = c
	h = 1298
	goto a
aD:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	ak = e
	I = c
	al = bl
	J = e
	goto aa
E:
	ah = 1302
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		q = w
		r = n
		s = ah
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		q = w
		r = n
		s = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = w
	r = n
	s = ah
	goto f
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ab, bK, N, O, ac, P, ad, Q, bL, bM, ae, bN, af, bO int32
	var ag, R, bP, B, bQ, bR, bS, C, ah, ai, D, aj, S, T, ak, bT int32
	var al, bU, bV, bW, k, bX, am, an, ao, bY, bZ, b0, E, ap, aq, ar int32
	var o, b1, j, b2, b3, as, b4, b5, at, b6, b7, p, au, av, aw, ax int32
	var ay, b8, U, b9, q, az, aA, ca, cb, cc, aB, h, r, cd, ce, V int32
	var W, aC, aD, aE, aF, s, l, aG, aH, aI, cf, cg, t, aJ, aK, aL int32
	var aM, aN, aO, aP, ch, ci, F, aQ, aR, aS, aT, aU, c, cj, aV, ck int32
	var aW, cl, cm, f, cn, co, cp, cq, aX, aY, aZ, a0, G, a1, cr, cs int32
	var i, a2, a3, ct, cu, cv, cw, a4, a5, cx, X, cy, u, a6, a7, cz int32
	var cA, cB, a8, n, a9, cC, cD, g, ba, bb, bc, bd, cE, cF, be, bf int32
	var bg, cG, Y, H, bh, bi, bj, bk, bl, cH, cI, bm, cJ, cK, v, bn int32
	var bo, bp, bq, br, cL, cM, bs, cN, cO, w, bt, bu, bv, bw, x, y int32
	var bx, by, I, J, bz, bA, bB, bC, z, bD, Z, aa, d, bE, e, K int32
	var bF, bG, L, bH, bI, A int32
	var cP int64
	_, _, _ = bS, bX, b0
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 115237
	bX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 6360
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto O
	}
	an = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto Q
	}
	ao = k + 30796
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, k+124823, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	ar = m.G1
	Fn389(m, ar+115218, 1882, ar+2451)
	a = m.M
	A = 0
e:
	m.G0 = b + 80
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		A = e
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		A = e
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		A = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	A = e
	goto e
a:
	bE = m.G1
	Fn389(m, bE+115218, d, bE+2451)
	a = m.M
	e = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Z
	goto a
c:
	bD = m.G1
	Fn389(m, bD+115218, z, bD+2451)
	a = m.M
	e = 0
	goto b
p:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	z = bC
	goto c
q:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		z = J
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		z = J
		goto c
	}
	bB = I
	bC = J
	goto p
r:
	cj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aW == 0 {
		goto S
	}
	cl = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	f = cl
T:
	if f != 0 {
		goto U
	}
	d = 1938
	goto a
j:
	b1 = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == b1 {
		c = j
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if b3&1 != 0 {
		goto V
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	at = 1933
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = Fn400(m, b7, b+68, -2147483647)
	a = m.M
	if p == as {
		d = at
		goto a
	}
	au = 0
	Fn402(m, p, au, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		d = at
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	ax = 1933
	if aw != 0 {
		d = ax
		goto a
	}
	Z = ax
	aa = p
	goto i
m:
	switch l2 + -1 {
	case 0:
		S = 0
		goto s
	case 1:
		goto W
	default:
		goto L
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
n:
	Q = 0
	bL = m.G1
	bM = Fn526(m, l3, l1+l2<<2, b+64, Q, b+56, l2, N, bL+115237, Q)
	a = m.M
	if bM < Q {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae != 0 {
		R = ae
		goto X
	}
	bN = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < af {
		goto Y
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = af + 1
Y:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	R = ag
X:
	if l2 != 0 {
		o = R
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		o = R
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 115237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125401
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, B+124823, b+32)
	a = m.M
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto n
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		o = S
		goto j
	}
	bT = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto ac
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
ac:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = bW
	goto r
W:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	S = D
	goto s
M:
	am = k + 7330
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 125401
	goto R
V:
	ay = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[16])))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b8, U, b9)
	a = m.M
	if q == 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		h = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
	h = q
t:
	r = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if r != 0 {
		goto af
	}
	I = h
	J = 1934
	goto q
ae:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto u
	}
	ca = m.G11
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aA, cb)
	a = m.M
	if cc != 0 {
		goto ag
	}
	d = 1934
	goto a
u:
	aB = Fn411(m, U)
	a = m.M
	if aB != 0 {
		h = aB
		goto t
	}
	d = 1934
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
af:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ce = m.G43
	if cd == ce {
		goto ah
	}
	s = h
	l = 0
	aG = b + 64 | 4
	aH = -2147483645
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	aI = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	t = Fn400(m, s, aG, aH)
	a = m.M
	if l == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if t != 0 {
		goto aj
	}
	d = 1934
	goto a
ah:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
al:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	s = V
	l = W
	aG = b + 64
	aH = 4
	goto ai
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	F = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if F != 0 {
		goto an
	}
	aS = m.G1
	Fn389(m, aS+115218, 1935, aS+2451)
	a = m.M
an:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		e = F
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		e = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = F
	goto b
S:
	cm = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	f = cm
	goto T
U:
	cn = m.G31
	if f == cn {
		goto z
	}
	co = m.G30
	if f == co {
		goto z
	}
	cp = m.G5
	if f != cp {
		goto ao
	}
z:
	cq = m.G31
	aY = base.B2i32(f == cq)
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
ar:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483647), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if i != 0 {
		goto as
	}
	d = 1939
	goto a
l:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		z = y
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		z = y
		goto c
	}
	bB = x
	bC = y
	goto p
ao:
	aX = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto ap
	}
	x = f
	y = 1938
	goto l
C:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if bi == 0 {
		goto at
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	bm = 1940
	cJ = m.G25
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	v = Fn400(m, cK, b+68, -2147483647)
	a = m.M
	if v == bl {
		d = bm
		goto a
	}
	bn = 0
	Fn402(m, v, bn, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		d = bm
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	bq = 1940
	if bp == 0 {
		Z = bq
		aa = v
		goto i
	}
	d = bq
	goto a
aq:
	if 1073741823 < G {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
au:
	a5 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[12])))
	cy = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cx, X, cy)
	a = m.M
	if u == 0 {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		n = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a6 + 1
	n = u
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	a9 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if g != 0 {
		goto aw
	}
	d = 1943
	goto a
as:
	ct = m.G31
	if i == ct {
		goto H
	}
	cu = m.G30
	if i == cu {
		goto H
	}
	cv = m.G5
	if i != cv {
		goto ax
	}
H:
	cw = m.G31
	bi = base.B2i32(i == cw)
	goto C
ax:
	a4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a4 {
		bi = a4
		goto C
	}
	x = i
	y = 1939
	goto l
I:
	I = c
	J = 1943
	goto q
av:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ay
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a7, cA)
	a = m.M
	if cB == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a8 = Fn411(m, X)
	a = m.M
	if a8 == 0 {
		goto I
	}
	n = a8
	goto E
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G36
	if cE != cF {
		goto az
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be <= 1073741823 {
		goto aA
	}
	e = g
	goto b
J:
	if 1073741823 < Y {
		e = H
		goto b
	}
	bh = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = H
	goto b
az:
	bg = m.Env.PyNumber_Long(m, g)
	a = m.M
	if bg != 0 {
		goto aB
	}
	x = g
	y = 1943
	goto l
aA:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	Y = bf
	H = g
	goto J
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = cG
	H = bg
	goto J
at:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	bs = 1942
	cN = m.G44
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	w = Fn400(m, cO, b+68, -2147483647)
	a = m.M
	if w == br {
		d = bs
		goto a
	}
	bt = 0
	Fn402(m, w, bt, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		d = bs
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	bw = 1942
	if bv == 0 {
		Z = bw
		aa = w
		goto i
	}
	d = bw
	goto a
}
func Fn1499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, b, p, bB, N, O, V, P, W, Q, bC, bD, X, bE, Y, bF int32
	var Z, q, aa, bG, ab, bH, ac, r, ad, bI, ae, bJ, af, s, ag, bK int32
	var ah, bL, ai, t, bM, R, bN, S, aj, T, ak, bO, u, bP, al, bQ int32
	var bR, bS, am, bT, bU, bV, an, bW, ao, ap, bX, v, bY, bZ, b0, h int32
	var i, j, k, w, b1, b2, b3, e, x, b4, b5, b6, aq, f, b7, b8 int32
	var l, y, ar, b9, ca, n, as, at, au, av, aw, c, cb, ax, cc, ay int32
	var cd, ce, az, cf, aA, cg, aB, ch, ci, aC, cj, aD, ck, aE, cl, cm int32
	var aF, cn, aG, co, aH, cp, cq, aI, cr, aJ, cs, aK, ct, cu, aL, cv int32
	var aM, cw, aN, cx, cy, cz, cA, aO, cB, aP, cC, aQ, cD, cE, cF, cG int32
	var aR, cH, aS, cI, aT, cJ, cK, cL, cM, aU, cN, aV, cO, aW, cP, cQ int32
	var cR, cS, aX, cT, aY, cU, aZ, cV, cW, cX, cY, a0, cZ, a1, c0, a2 int32
	var c1, c2, c3, c4, a3, a4, a5, a6, a7, a8, d, a9, g, z, ba, bb int32
	var A, bc, bd, B, be, bf, C, bg, bh, D, bi, bj, E, bk, bl, bm int32
	var F, c5, c6, c7, G, bn, bo, H, bp, bq, I, br, bs, J, bt, bu int32
	var K, bv, bw, L, bx, by, bz, o int32
	var U, c8, c9, da int64
	_, _ = b0, c7
	bA = m.G0
	b = bA - 128
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	p = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	c8 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	if l3 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, v+124823, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bz = m.G1
	Fn1374(m, bz+103330, 69, bz+2848)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30796
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, F+124823, b+32)
	a = m.M
	goto e
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+87)))
	if b2&16 != 0 {
		goto A
	}
	b3 = m.G1
	e = 79
	x = m.Env.PyObject_Repr(m, w)
	a = m.M
	if x == 0 {
		d = e
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b6 = m.G17
	if b5 == b6 {
		f = x
		goto B
	}
	aq = Fn1501(m, x, b4)
	a = m.M
	if aq == 0 {
		d = e
		goto a
	}
	f = aq
B:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[38])))
	l = m.Env.PyUnicode_Concat(m, b8, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto C
	}
	if 1073741823 < y {
		goto t
	}
	ar = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	n = Fn1366(m, ca, b+68, -2147483647)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if n == 0 {
		d = e
		goto a
	}
	au = 0
	Fn1407(m, n, au, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		d = e
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		a8 = n
		goto v
	}
	d = e
a:
	a9 = m.G1
	Fn1374(m, a9+103330, d, a9+2848)
	a = m.M
	g = 0
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		o = g
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		o = g
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = g
	goto c
p:
	if l2 != 2 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	bO = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(bO)))
	if u < 1073741824 {
		goto F
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
x:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	bS = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < am {
		goto G
	}
	bT = m.G31
	*(*int32)(unsafe.Add(a, uint32(bT))) = am + 1
G:
	bU = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < an {
		goto H
	}
	bW = m.G30
	*(*int32)(unsafe.Add(a, uint32(bW))) = an + 1
H:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = m.G5
	bX = m.G31
	h = ap
	i = bX
	j = ap
	k = ao
	goto d
q:
	Q = 0
	bC = m.G1
	bD = Fn1500(m, l3, l1+l2<<2, b+64, Q, b+96, l2, N, bC+104311, Q)
	a = m.M
	if bD < Q {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		q = X
		goto I
	}
	bE = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Y {
		goto J
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = Y + 1
J:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	q = Z
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		r = aa
		goto K
	}
	bG = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ab {
		goto L
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	r = ac
K:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad != 0 {
		s = ad
		goto M
	}
	bI = m.G31
	ae = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ae {
		goto N
	}
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae + 1
N:
	af = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	s = af
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		t = ag
		goto O
	}
	bK = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ah {
		goto P
	}
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah + 1
P:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	t = ai
O:
	if 1 < uint32(l2) {
		h = r
		i = s
		j = q
		k = t
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bM == 0 {
		bm = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		h = r
		i = s
		j = q
		k = t
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bN == 0 {
		bm = R
		goto s
	}
	h = r
	i = s
	j = q
	k = t
	goto d
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto q
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto r
F:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if u == 1073741823 {
		goto x
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u + 2
	goto x
v:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	d = e
	goto a
C:
	if 1073741823 < y {
		d = e
		goto a
	}
	a7 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		d = e
		goto a
	}
	a8 = f
	goto v
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[26])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if ay == 0 {
		goto S
	}
	cd = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, w)
	a = m.M
	az = cd
T:
	if 0 <= az {
		goto U
	}
	d = 81
	goto a
S:
	ce = m.Env.PyObject_SetAttr(m, c, ax, w)
	a = m.M
	az = ce
	goto T
U:
	cf = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[27])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aB == 0 {
		goto V
	}
	ch = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, i)
	a = m.M
	aC = ch
W:
	if 0 <= aC {
		goto X
	}
	d = 82
	goto a
V:
	ci = m.Env.PyObject_SetAttr(m, c, aA, i)
	a = m.M
	aC = ci
	goto W
X:
	cj = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[28])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ck)+76))
	if aE == 0 {
		goto Y
	}
	cl = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, k)
	a = m.M
	aF = cl
Z:
	if 0 <= aF {
		goto aa
	}
	d = 83
	goto a
Y:
	cm = m.Env.PyObject_SetAttr(m, c, aD, k)
	a = m.M
	aF = cm
	goto Z
aa:
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[29])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aH == 0 {
		goto ab
	}
	cp = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, j)
	a = m.M
	aI = cp
ac:
	if 0 <= aI {
		goto ad
	}
	d = 84
	goto a
ab:
	cq = m.Env.PyObject_SetAttr(m, c, aG, j)
	a = m.M
	aI = cq
	goto ac
ad:
	cr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[30])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aK == 0 {
		goto ae
	}
	ct = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, h)
	a = m.M
	aL = ct
af:
	if 0 <= aL {
		goto ag
	}
	d = 85
	goto a
ae:
	cu = m.Env.PyObject_SetAttr(m, c, aJ, h)
	a = m.M
	aL = cu
	goto af
ag:
	cv = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[31])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aN == 0 {
		goto ah
	}
	cx = m.G5
	cy = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, cx)
	a = m.M
	aO = cy
ai:
	if 0 <= aO {
		goto aj
	}
	d = 88
	goto a
ah:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aM, cz)
	a = m.M
	aO = cA
	goto ai
aj:
	cB = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[32])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)+76))
	if aQ == 0 {
		goto ak
	}
	cD = m.G5
	cE = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, cD)
	a = m.M
	aR = cE
al:
	if 0 <= aR {
		goto am
	}
	d = 92
	goto a
ak:
	cF = m.G5
	cG = m.Env.PyObject_SetAttr(m, c, aP, cF)
	a = m.M
	aR = cG
	goto al
am:
	cH = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[33])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aT == 0 {
		goto an
	}
	cJ = m.G5
	cK = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, cJ)
	a = m.M
	aU = cK
ao:
	if 0 <= aU {
		goto ap
	}
	d = 93
	goto a
an:
	cL = m.G5
	cM = m.Env.PyObject_SetAttr(m, c, aS, cL)
	a = m.M
	aU = cM
	goto ao
ap:
	cN = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[34])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if aW == 0 {
		goto aq
	}
	cP = m.G5
	cQ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, cP)
	a = m.M
	aX = cQ
ar:
	if 0 <= aX {
		goto as
	}
	d = 96
	goto a
aq:
	cR = m.G5
	cS = m.Env.PyObject_SetAttr(m, c, aV, cR)
	a = m.M
	aX = cS
	goto ar
as:
	cT = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[35])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if aZ == 0 {
		goto at
	}
	cV = m.G5
	cW = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, cV)
	a = m.M
	a0 = cW
au:
	if 0 <= a0 {
		goto av
	}
	d = 97
	goto a
at:
	cX = m.G5
	cY = m.Env.PyObject_SetAttr(m, c, aY, cX)
	a = m.M
	a0 = cY
	goto au
av:
	cZ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[36])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if a2 == 0 {
		goto aw
	}
	c1 = m.G5
	c2 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, c1)
	a = m.M
	a3 = c2
ax:
	if 0 <= a3 {
		goto ay
	}
	d = 98
	goto a
aw:
	c3 = m.G5
	c4 = m.Env.PyObject_SetAttr(m, c, a1, c3)
	a = m.M
	a3 = c4
	goto ax
ay:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		g = a4
		goto w
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	g = a6
	goto w
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, cH, b, c, cI, cJ, aH, cK, cL, cM, aI, cN, al, cO, Q, aJ int32
	var aK, cP, cQ, cR, aL, am, an, ao, aM, aN, d, cS, aO, ap, cT, aP int32
	var cU, cV, l, cW, aQ, cX, aR, cY, cZ, w, aS, aT, aU, aV, c0, c1 int32
	var aq, ar, aW, aX, aY, aZ, G, x, a0, a1, c2, c3, y, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, as, bc, bd, be, at, c4, au, bf, c5 int32
	var c6, z, bg, c7, av, c8, R, bh, bi, c9, da, db, bj, n, dc, bk int32
	var dd, bl, de, df, e, bm, bn, bo, bp, dg, bq, aw, dh, br, di, dj int32
	var A, bs, dk, dl, ax, ay, bt, bu, bv, bw, bx, B, H, by, dm, dn int32
	var do, C, bz, S, bA, bB, bC, bD, bE, bF, bG, bH, az, bI, bJ, bK int32
	var bL, T, U, V, W, X, Y, Z, bM, bN, bO, bP, bQ, ab, bR, bS int32
	var dp, aA, o, f, ac, ad, dq, bT, aB, dr, bU, ds, dt, D, du, dv int32
	var aC, aD, bV, bW, bX, bY, I, bZ, E, b0, dw, F, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, aa, cd, ce, cf, cg, ch, J, K int32
	var L, N, O, P, aE, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, ae int32
	var cs, ct, p, q, r, s, t, u, af, ag, ah, ai, aj, ak, cu, cv int32
	var cw, aF, g, h, i, j, k, cx, cy, cz, cA, cB, cC, cD, cE, v int32
	var dx, cF, dy, cG int32
	aG = 0
	cH = m.G0
	b = cH - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cI {
	case 0:
		goto L
	case 1:
		goto M
	default:
		cG = aG
	}
N:
	m.G0 = b + 32
	return cG
o:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cG = dy
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto o
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dx == 0 {
		goto d
	}
	Fn2890(m, 0)
	a = m.M
	cF = m.G1
	Fn2382(m, cF+68859, v, cF+2328)
	a = m.M
	goto d
b:
	if h == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		v = i
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		v = i
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		v = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = i
	goto a
p:
	aF = 0
	g = aF
	h = z
	i = cw
	j = aF
	k = aF
	goto b
q:
	cw = 895
	goto p
r:
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		g = af
		h = ag
		i = ah
		j = aj
		k = ak
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		g = af
		h = ag
		i = ah
		j = aj
		k = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	g = af
	h = ag
	i = ah
	j = aj
	k = ak
	goto b
c:
	if s == 0 {
		g = p
		h = q
		i = r
		j = t
		k = u
		goto b
	}
	af = p
	ag = q
	ah = r
	ai = s
	aj = t
	ak = u
	goto r
O:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	if ae == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
s:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	p = cl
	q = cm
	r = cn
	s = co
	t = cq
	u = cr
	goto c
h:
	aE = 0
	if O == aE {
		p = J
		q = K
		r = L
		s = N
		t = P
		u = aE
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		p = J
		q = K
		r = L
		s = N
		t = P
		u = aE
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	ck = 0
	if cj != 0 {
		p = J
		q = K
		r = L
		s = N
		t = P
		u = ck
		goto c
	}
	cl = J
	cm = K
	cn = L
	co = N
	cp = O
	cq = P
	cr = ck
	goto s
i:
	dq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bU == 0 {
		goto P
	}
	ds = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aB, bT)
	a = m.M
	D = ds
Q:
	if D != 0 {
		goto R
	}
	J = o
	K = f
	L = 898
	N = ac
	O = ad
	P = 0
	goto h
j:
	cS = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aP == 0 {
		goto S
	}
	cU = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ap, aO)
	a = m.M
	l = cU
T:
	if l != 0 {
		goto U
	}
	aS = 0
V:
	aT = 0
	af = aT
	ag = aS
	ah = 893
	ai = d
	aj = aT
	ak = 0
	goto r
M:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	if l2 != 0 {
		goto W
	}
	J = 0
	K = ao
	L = 895
	N = am
	O = an
	P = aM
	goto h
L:
	cJ = m.G5
	if l2 == cJ {
		goto X
	}
	aH = 892
	if l2 == 0 {
		v = aH
		goto a
	}
	cK = m.G1
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+79133)
	a = m.M
	v = aH
	goto a
X:
	aI = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	al = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[40])))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cN, al, cO)
	a = m.M
	if Q == 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		d = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
	d = Q
	goto j
Y:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto t
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aK, cQ)
	a = m.M
	if cR != 0 {
		goto Z
	}
	v = 893
	goto a
t:
	aL = Fn2385(m, al)
	a = m.M
	if aL != 0 {
		d = aL
		goto j
	}
	v = 893
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
W:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aN {
		o = l2
		f = ao
		ac = am
		ad = an
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN + 1
	o = l2
	f = ao
	ac = am
	ad = an
	goto i
S:
	cV = m.Env.PyObject_GetAttr(m, ap, aO)
	a = m.M
	l = cV
	goto T
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ab
	}
	G = d
	x = 0
	a0 = -2147483647
	a1 = b + 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[43])))
	if y == 0 {
		bc = w
		bd = G
		be = x
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
ae:
	a3 = m.Env.PyObject_Vectorcall(m, G, a1, a0, y)
	a = m.M
	if x == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if a3 != 0 {
		goto af
	}
	as = 0
	bc = as
	bd = as
	be = as
ad:
	at = 0
	T = bc
	U = at
	V = 893
	W = bd
	X = be
	Y = at
	Z = at
ag:
	if X == 0 {
		p = T
		q = U
		r = V
		s = W
		t = Y
		u = Z
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		p = T
		q = U
		r = V
		s = W
		t = Y
		u = Z
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN == 0 {
		cl = T
		cm = U
		cn = V
		co = W
		cp = X
		cq = Y
		cr = Z
		goto s
	}
	p = T
	q = U
	r = V
	s = W
	t = Y
	u = Z
	goto c
U:
	cW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[42])))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aR == 0 {
		goto ah
	}
	cY = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l, aQ)
	a = m.M
	w = cY
ai:
	if w != 0 {
		goto aa
	}
	aS = l
	goto V
ah:
	cZ = m.Env.PyObject_GetAttr(m, l, aQ)
	a = m.M
	w = cZ
	goto ai
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	G = aq
	x = ar
	a0 = 2
	a1 = b
	goto ac
al:
	bO = Fn2889(m, l0, S, b+28)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if bO == 1 {
		goto am
	}
	if bO == 0 {
		goto an
	}
	cw = bm
	goto p
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bf {
		z = au
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bf + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	z = c6
ao:
	bg = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	av = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c7, av, c8)
	a = m.M
	if R == 0 {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		n = R
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
	n = R
A:
	dc = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[46])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bl == 0 {
		goto aq
	}
	de = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, n, bk)
	a = m.M
	e = de
ar:
	bm = 895
	if e != 0 {
		goto as
	}
	bn = 0
	g = bn
	h = z
	i = bm
	j = bn
	k = n
	goto b
ap:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto at
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bi, da)
	a = m.M
	if db == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bj = Fn2385(m, av)
	a = m.M
	if bj == 0 {
		goto q
	}
	n = bj
	goto A
aq:
	df = m.Env.PyObject_GetAttr(m, n, bk)
	a = m.M
	e = df
	goto ar
as:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	dg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[45])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if br == 0 {
		goto au
	}
	di = m.T0[br].(func(*base.Module, int32, int32) int32)(m, aw, bq)
	a = m.M
	A = di
av:
	if A != 0 {
		goto aw
	}
	bs = 0
	g = bs
	h = z
	i = 896
	j = e
	k = bs
	goto b
au:
	dj = m.Env.PyObject_GetAttr(m, aw, bq)
	a = m.M
	A = dj
	goto av
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dl = m.G43
	if dk == dl {
		goto ax
	}
	bx = b | 4
	B = 0
	H = e
	by = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	do = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[47])))
	if C == 0 {
		bI = B
		bJ = H
		bK = A
		goto az
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
aA:
	S = m.Env.PyObject_Vectorcall(m, H, bx, by, C)
	a = m.M
	if B == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if S != 0 {
		goto al
	}
	az = 0
	bI = az
	bJ = az
	bK = az
az:
	bL = 0
	T = bL
	U = z
	V = 895
	W = bL
	X = bI
	Y = bJ
	Z = bK
	goto ag
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bx = b
	B = ay
	H = ax
	by = 2
	goto ay
an:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	o = dp
	f = z
	ac = aA
	ad = aA
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
P:
	dt = m.Env.PyObject_GetAttr(m, aB, bT)
	a = m.M
	D = dt
	goto Q
R:
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G43
	if du == dv {
		goto aD
	}
	I = f
	bZ = -2147483647
	E = ac
	b0 = b + 4
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	dw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[48])))
	if F == 0 {
		cd = o
		ce = I
		cf = E
		cg = ad
		ch = D
		goto aF
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + 1
aG:
	b2 = m.Env.PyObject_Vectorcall(m, I, b0, bZ, F)
	a = m.M
	if E == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if b2 != 0 {
		goto O
	}
	aa = 0
	cd = aa
	ce = aa
	cf = aa
	cg = aa
	ch = aa
aF:
	J = cd
	K = ce
	L = 894
	N = cf
	O = cg
	P = ch
	goto h
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
aI:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	I = aC
	bZ = 2
	E = aD
	b0 = b
	goto aE
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bx, b, f, L, N, ab, O, ac, by, bz, bA, bB, ad, bC, bD int32
	var bE, bF, ae, bG, bH, bI, bJ, af, bK, bL, bM, bN, ag, bO, bP, bQ int32
	var bR, ah, bS, bT, bU, bV, ai, bW, bX, aj, bY, i, ak, j, bZ, P int32
	var b0, Q, al, R, am, b1, b2, an, b3, b4, b5, b6, ao, b7, b8, b9 int32
	var ca, ap, cb, cc, cd, ce, aq, cf, cg, ch, ci, ar, cj, ck, cl, cm int32
	var as, cn, co, at, cp, k, au, l, cq, cr, cs, e, av, n, S, T int32
	var U, V, W, X, Y, Z, aw, ct, ax, ay, o, cu, cv, az, aA, aB int32
	var aC, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, cw, p, cx, cy, aM int32
	var cz, q, aN, aO, g, aP, aQ, aR, aS, aT, aU, d, r, aV, aW, s int32
	var aX, aY, t, aZ, a0, u, a1, a2, v, a3, a4, w, a5, a6, x, a7 int32
	var a8, y, a9, ba, z, bb, bc, bd, A, cA, cB, cC, B, be, bf, C int32
	var bg, bh, D, bi, bj, E, bk, bl, F, bm, bn, G, bo, bp, H, bq int32
	var br, I, bs, bt, J, bu, bv, bw, h int32
	var K, cD, cE, cF, cG, cH int64
	_, _, _ = cs, cu, cC
	aa = 0
	bx = m.G0
	b = bx - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	f = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == aa {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, l+124823, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if D == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bw = m.G1
	Fn3449(m, bw+45303, 145, bw+1025)
	a = m.M
	h = 0
c:
	m.G0 = b + 160
	return h
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 45370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, A+124823, b+32)
	a = m.M
	goto e
a:
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[56])))
	if aw < 1 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ct != 176 {
		goto A
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+942068+ay<<2)+2060))
	base.MemoryFill(m, o, int32(0), int32(176))
	cu = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
E:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Z
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = V
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = U
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = S
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
N:
	cw = m.G2
	p = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	q = Fn3656(m, cx, cw+2112, cy, c, aM, aM, cz)
	a = m.M
	if q == 0 {
		g = c
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		d = q
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO == 0 {
		aT = q
		aU = c
		goto B
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto t
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto v
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		h = d
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		h = d
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = d
	goto c
w:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b1 != 0 {
		goto Q
	}
	b2 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < an {
		goto R
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = an + 1
R:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b5 != 0 {
		goto S
	}
	b6 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ao {
		goto T
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ao + 1
T:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b9 != 0 {
		goto U
	}
	ca = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ap {
		goto V
	}
	cb = m.G30
	*(*int32)(unsafe.Add(a, uint32(cb))) = ap + 1
V:
	cc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
U:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cd != 0 {
		goto W
	}
	ce = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aq {
		goto X
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aq + 1
X:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
W:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ch != 0 {
		goto Y
	}
	ci = m.G31
	ar = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ar {
		goto Z
	}
	cj = m.G31
	*(*int32)(unsafe.Add(a, uint32(cj))) = ar + 1
Z:
	ck = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cl != 0 {
		goto aa
	}
	cm = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < as {
		goto ab
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = as + 1
ab:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
aa:
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if at != 0 {
		e = at
		goto a
	}
	cp = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	e = k
	goto a
x:
	by = m.G1
	bz = Fn3645(m, l3, l1+l2<<2, b+64, b+112, l2, L, by+45370)
	a = m.M
	if bz < 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bA != 0 {
		goto ad
	}
	bB = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ad {
		goto ae
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ad + 1
ae:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE != 0 {
		goto af
	}
	bF = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ae {
		goto ag
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae + 1
ag:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bI != 0 {
		goto ah
	}
	bJ = m.G30
	af = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < af {
		goto ai
	}
	bK = m.G30
	*(*int32)(unsafe.Add(a, uint32(bK))) = af + 1
ai:
	bL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bM != 0 {
		goto aj
	}
	bN = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ag {
		goto ak
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = ag + 1
ak:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bQ != 0 {
		goto al
	}
	bR = m.G31
	ah = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ah {
		goto am
	}
	bS = m.G31
	*(*int32)(unsafe.Add(a, uint32(bS))) = ah + 1
am:
	bT = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
al:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bU != 0 {
		goto an
	}
	bV = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ai {
		goto ao
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ai + 1
ao:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
an:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj != 0 {
		j = aj
		goto ap
	}
	bY = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[54])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	j = i
ap:
	if 1 < uint32(l2) {
		e = j
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bZ == 0 {
		bd = l2
		goto z
	}
	P = l2 + 1
	if P == 2 {
		e = j
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+112+P<<2)))
	if b0 == 0 {
		bd = P
		goto z
	}
	e = j
	goto a
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	goto x
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	goto y
B:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	d = aT
	goto d
n:
	aP = m.G1
	Fn3449(m, aP+45303, 145, aP+1025)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		d = 0
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	aS = 0
	if aR != 0 {
		d = aS
		goto d
	}
	aT = aS
	aU = g
	goto B
A:
	cv = *(*int32)(unsafe.Add(a, uint32(n)+152))
	az = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if az != 0 {
		c = az
		goto E
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		g = aA
		goto n
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	g = aC
	goto n
}
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, d, bi, f, j, x, y, aa, bj, bk, bl, z, ab, bm, A int32
	var ac, bn, B, ad, bo, bp, ae, bq, br, bs, bt, af, bu, bv, bw, bx int32
	var ag, by, bz, bA, bB, C, ah, bC, bD, ai, bE, bF, bG, bH, D, aj int32
	var bI, bJ, ak, bK, bL, bM, bN, al, bO, bP, bQ, bR, am, bS, bT, an int32
	var bU, k, ao, E, bV, l, bW, bX, bY, n, ap, bZ, F, aq, b0, G int32
	var ar, b1, H, as, b2, b3, at, b4, b5, b6, b7, au, b8, b9, ca, cb int32
	var av, cc, cd, ce, cf, I, aw, cg, ch, ax, ci, cj, ck, cl, J, ay int32
	var cm, cn, az, co, cp, cq, cr, aA, cs, ct, cu, cv, aB, cw, cx, aC int32
	var cy, o, aD, g, aE, p, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, aF, cz, aG, aH, q, cA, r, cB, cC, cD, s, Y, t int32
	var aI, aJ, aK, aL, cE, aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, cF, u, cG, cH, a4, cI, v, a5 int32
	var a6, h, a7, a8, a9, ba, bb, bc, i, Z, w, bd, be, bf, bg int32
	var e, cJ, cK, cL, cM, cN, cO, cP int64
	_, _, _ = bY, cA, cD
	bh = m.G0
	b = bh - 192
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	d = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < j {
		s = j
		goto c
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 23802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125401
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, r+124823, b)
	a = m.M
	s = 0
c:
	Y = s
o:
	t = *(*int32)(unsafe.Add(a, uint32(b+128+Y)))
	if t == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	aK = Y + 4
	if aK != 56 {
		Y = aK
		goto o
	}
	aL = m.G1
	Fn3821(m, aL+23729, 122, aL+1858)
	a = m.M
	bg = 0
p:
	m.G0 = b + 192
	return bg
a:
	Z = 0
q:
	w = *(*int32)(unsafe.Add(a, uint32(b+128+Z)))
	if w == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	bf = Z + 4
	if bf != 56 {
		Z = bf
		goto q
	}
	bg = i
	goto p
i:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	i = bb
	goto a
f:
	a7 = m.G1
	Fn3821(m, a7+23729, 122, a7+1858)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		i = 0
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 0
	if a9 != 0 {
		i = ba
		goto a
	}
	bb = ba
	bc = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aQ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aT + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aU {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aU + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a1 + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
E:
	cF = m.G2
	u = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	v = Fn3943(m, cG, cF+2323, cH, c, a4, a4, cI)
	a = m.M
	if v == 0 {
		h = c
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		i = v
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 == 0 {
		bb = v
		bc = c
		goto i
	}
	i = v
	goto a
k:
	cE = *(*int32)(unsafe.Add(a, uint32(p)+152))
	aM = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if aM != 0 {
		c = aM
		goto j
	}
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		h = aN
		goto f
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	h = aP
	goto f
b:
	aE = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+176))
	L = *(*int32)(unsafe.Add(a, uint32(b)+172))
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	O = *(*int32)(unsafe.Add(a, uint32(b)+164))
	P = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[74])))
	if aF < 1 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cz != 68 {
		goto k
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74]))) = aH
	q = *(*int32)(unsafe.Add(a, uint32(aG+945044+aH<<2)+700))
	base.MemoryFill(m, q, int32(0), int32(68))
	cA = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
	goto j
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if ap < 1073741824 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
H:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 != 0 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		goto M
	}
	b3 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < at {
		goto N
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = at + 1
N:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b6 != 0 {
		goto O
	}
	b7 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < au {
		goto P
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = au + 1
P:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
O:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		goto Q
	}
	cb = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < av {
		goto R
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = av + 1
R:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cd
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ce != 0 {
		goto S
	}
	cf = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[75])))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
S:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cg != 0 {
		goto U
	}
	ch = m.G30
	ax = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ax {
		goto V
	}
	ci = m.G30
	*(*int32)(unsafe.Add(a, uint32(ci))) = ax + 1
V:
	cj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ck != 0 {
		goto W
	}
	cl = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[76])))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
W:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cm != 0 {
		goto Y
	}
	cn = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < az {
		goto Z
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = az + 1
Z:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cq != 0 {
		goto aa
	}
	cr = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aA {
		goto ab
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aA + 1
ab:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cu != 0 {
		goto ac
	}
	cv = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aB {
		goto ad
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aB + 1
ad:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aC != 0 {
		g = aC
		goto b
	}
	cy = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[77])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	g = o
	goto b
h:
	bj = m.G1
	bk = Fn3941(m, l3, l1+l2<<2, b+64, b+128, l2, x, bj+23802)
	a = m.M
	if bk < 0 {
		s = j
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		goto af
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
af:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm != 0 {
		goto ah
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bn != 0 {
		goto aj
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo != 0 {
		goto al
	}
	bp = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ae {
		goto am
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae + 1
am:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
al:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs != 0 {
		goto an
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto ao
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
ao:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
an:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw != 0 {
		goto ap
	}
	bx = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ag {
		goto aq
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ag + 1
aq:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		goto ar
	}
	bB = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bC != 0 {
		goto at
	}
	bD = m.G30
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ai {
		goto au
	}
	bE = m.G30
	*(*int32)(unsafe.Add(a, uint32(bE))) = ai + 1
au:
	bF = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
at:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bG != 0 {
		goto av
	}
	bH = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[76])))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
av:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI != 0 {
		goto ax
	}
	bJ = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ak {
		goto ay
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak + 1
ay:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bM != 0 {
		goto az
	}
	bN = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < al {
		goto aA
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = al + 1
aA:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bQ != 0 {
		goto aB
	}
	bR = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < am {
		goto aC
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = am + 1
aC:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bT
aB:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if an != 0 {
		E = an
		goto aD
	}
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[77])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	E = k
aD:
	if l2 != 0 {
		g = E
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 0 {
		g = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 23802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, l+124823, b+32)
	a = m.M
	s = j
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bZ != 0 {
		goto H
	}
	goto l
	goto l
}
func Fn4908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bY, b, av, n, bZ, ag, b0, N, aw, ax, b1, b2, b3, ay, k, b4 int32
	var az, b5, aA, b6, b7, e, aB, aC, aD, O, aE, b8, b9, ca, cb, aF int32
	var cc, aG, cd, ce, g, p, P, aH, cf, cg, ch, ci, aI, cj, aJ, ck int32
	var cl, c, Q, R, aK, cm, cn, co, cp, aL, cq, aM, cr, cs, d, aN int32
	var aO, S, aP, ct, cu, cv, cw, aQ, cx, aR, cy, cz, f, T, aS, cA int32
	var cB, cC, cD, aT, cE, aU, cF, cG, h, U, aV, cH, cI, cJ, cK, aW int32
	var cL, aX, cM, cN, i, V, aY, cO, cP, cQ, cR, aZ, cS, a0, cT, cU int32
	var l, W, a1, cV, cW, cX, cY, a2, cZ, a3, c0, c1, q, c2, c3, ah int32
	var ai, a4, a5, a6, a7, L, a8, j, a9, c4, r, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bA, bB, bC, bD, s, o, t, u, v, w, x, y, z, A, B int32
	var bE, bF, X, Y, Z, aa, ab, ac, ad, ae, af, bG, bH, C, D, E int32
	var F, G, H, I, J, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, K, bW, bX int32
	_, _, _, _, _, _, _, _ = ca, ch, co, cv, cC, cJ, cQ, cX
	bY = m.G0
	b = bY - 176
	m.G0 = b
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[78])))
	ag = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[79])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ag, b0)
	a = m.M
	if N == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		k = N
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
	k = N
l:
	b4 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[80])))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aA == 0 {
		goto E
	}
	b6 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, k, az)
	a = m.M
	e = b6
F:
	aB = 98
	if e != 0 {
		goto G
	}
	bB = k
	bC = 0
	bD = aB
H:
	s = 0
	o = bB
	t = bC
	u = bD
	v = s
	w = s
	x = s
	y = s
	z = s
	A = s
	B = s
b:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if t == 0 {
		C = u
		D = v
		E = w
		F = x
		G = y
		H = z
		I = A
		J = B
		goto c
	}
	X = t
	Y = u
	Z = v
	aa = w
	ab = x
	ac = y
	ad = z
	ae = A
	af = B
I:
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		C = Y
		D = Z
		E = aa
		F = ab
		G = ac
		H = ad
		I = ae
		J = af
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		C = Y
		D = Z
		E = aa
		F = ab
		G = ac
		H = ad
		I = ae
		J = af
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	C = Y
	D = Z
	E = aa
	F = ab
	G = ac
	H = ad
	I = ae
	J = af
c:
	if D == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	if E == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	if J == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	if I == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	if H == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if G == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if F == 0 {
		K = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		K = C
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		K = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	K = C
a:
	bW = m.G1
	Fn4633(m, bW+94849, K, bW+2676)
	a = m.M
	bX = 0
J:
	m.G0 = b + 176
	return bX
D:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto n
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ax, b2)
	a = m.M
	if b3 != 0 {
		goto K
	}
	K = 98
	goto a
n:
	ay = Fn4636(m, ag)
	a = m.M
	if ay != 0 {
		k = ay
		goto l
	}
	K = 98
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
E:
	b7 = m.Env.PyObject_GetAttr(m, k, az)
	a = m.M
	e = b7
	goto F
G:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if O != 0 {
		goto L
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 67342
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aE+77819, b)
	a = m.M
M:
	p = 0
	X = e
	Y = 99
	Z = p
	aa = p
	ab = p
	ac = p
	ad = p
	ae = p
	af = p
	goto I
N:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != 0 {
		goto O
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + 67342
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aH+77819, b+16)
	a = m.M
	bB = g
	bC = e
	bD = 100
	goto H
L:
	cb = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[81])))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aG == 0 {
		goto P
	}
	cd = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, O, aF)
	a = m.M
	g = cd
Q:
	if g != 0 {
		goto N
	}
	goto M
P:
	ce = m.Env.PyObject_GetAttr(m, O, aF)
	a = m.M
	g = ce
	goto Q
O:
	ci = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[82])))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aJ == 0 {
		goto R
	}
	ck = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, P, aI)
	a = m.M
	c = ck
S:
	Q = 0
	if c != 0 {
		goto T
	}
	aN = 100
	aO = 0
U:
	aj = aN
	ak = aO
	al = 0
p:
	am = aj
	an = ak
	ao = al
	ap = 0
q:
	aq = am
	ar = an
	as = ao
	at = 0
	au = ap
r:
	bA = 0
	o = g
	t = e
	u = aq
	v = ar
	w = as
	x = Q
	y = bA
	z = bA
	A = at
	B = au
	goto b
R:
	cl = m.Env.PyObject_GetAttr(m, P, aI)
	a = m.M
	c = cl
	goto S
V:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != 0 {
		goto W
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 67342
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aP+77819, b+48)
	a = m.M
	aj = 102
	ak = c
	al = d
	goto p
T:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != 0 {
		goto X
	}
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 67342
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, aK+77819, b+32)
	a = m.M
Y:
	aN = 101
	aO = c
	goto U
X:
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[83])))
	cq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aM == 0 {
		goto Z
	}
	cr = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, R, aL)
	a = m.M
	d = cr
aa:
	if d != 0 {
		goto V
	}
	goto Y
Z:
	cs = m.Env.PyObject_GetAttr(m, R, aL)
	a = m.M
	d = cs
	goto aa
W:
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[84])))
	cx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto ab
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, S, aQ)
	a = m.M
	f = cy
ac:
	if f != 0 {
		goto ad
	}
	aj = 102
	ak = c
	al = d
	goto p
ab:
	cz = m.Env.PyObject_GetAttr(m, S, aQ)
	a = m.M
	f = cz
	goto ac
ad:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == 0 {
		aS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 67342
		cA = m.G15
		cB = *(*int32)(unsafe.Add(a, uint32(cA)))
		cC = m.Env.PyErr_Format(m, cB, aS+77819, b+64)
		a = m.M
		am = 103
		an = c
		ao = d
		ap = f
		goto q
	}
	cD = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[85])))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aU == 0 {
		goto ae
	}
	cF = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, T, aT)
	a = m.M
	h = cF
af:
	if h != 0 {
		goto ag
	}
	am = 103
	an = c
	ao = d
	ap = f
	goto q
ae:
	cG = m.Env.PyObject_GetAttr(m, T, aT)
	a = m.M
	h = cG
	goto af
ag:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV + 67342
		cH = m.G15
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		cJ = m.Env.PyErr_Format(m, cI, aV+77819, b+80)
		a = m.M
		aq = 104
		ar = c
		as = d
		at = h
		au = f
		goto r
	}
	cK = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[86])))
	cL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aX == 0 {
		goto ah
	}
	cM = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, U, aW)
	a = m.M
	i = cM
ai:
	if i != 0 {
		goto aj
	}
	aq = 104
	ar = c
	as = d
	at = h
	au = f
	goto r
ah:
	cN = m.Env.PyObject_GetAttr(m, U, aW)
	a = m.M
	i = cN
	goto ai
aj:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V != 0 {
		goto ak
	}
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY + 67342
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, aY+77819, b+96)
	a = m.M
al:
	o = g
	t = e
	u = 105
	v = c
	w = d
	x = Q
	y = 0
	z = i
	A = h
	B = f
	goto b
am:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W != 0 {
		goto an
	}
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1 + 67342
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a1+77819, b+112)
	a = m.M
	o = g
	t = e
	u = 106
	v = c
	w = d
	x = Q
	y = l
	z = i
	A = h
	B = f
	goto b
ak:
	cR = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[87])))
	cS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a0 == 0 {
		goto ao
	}
	cT = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, V, aZ)
	a = m.M
	l = cT
ap:
	if l != 0 {
		goto am
	}
	goto al
ao:
	cU = m.Env.PyObject_GetAttr(m, V, aZ)
	a = m.M
	l = cU
	goto ap
an:
	cY = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[88])))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a3 == 0 {
		goto aq
	}
	c0 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, W, a2)
	a = m.M
	q = c0
ar:
	if q != 0 {
		goto as
	}
	o = g
	t = e
	u = 106
	v = c
	w = d
	x = Q
	y = l
	z = i
	A = h
	B = f
	goto b
aq:
	c1 = m.Env.PyObject_GetAttr(m, W, a2)
	a = m.M
	q = c1
	goto ar
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G43
	if c2 == c3 {
		goto at
	}
	L = e
	a8 = b + 128 | 4
	j = 0
	a9 = -2147483641
au:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	c4 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[89])))
	if r == 0 {
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ba + 1
aw:
	bb = m.Env.PyObject_Vectorcall(m, L, a8, a9, r)
	a = m.M
	if j == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if bb != 0 {
		bX = bb
		goto J
	}
	K = 98
	goto a
at:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
ay:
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
	L = ah
	a8 = b + 128
	j = ai
	a9 = 8
	goto au
av:
	if j == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	o = g
	t = L
	u = aB
	v = c
	w = d
	x = q
	y = l
	z = i
	A = h
	B = f
	goto b
}
func Fn6770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, bX, b, A, v, bY, Q, o, bZ, af, R, ag, S, ah, b0, p int32
	var e, f, B, ai, b1, b2, b3, b4, aj, b5, ak, b6, b7, c, al, am int32
	var b8, b9, C, an, T, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, ca, cb, cc, aB, U, aC, aD, aE, aF, aG, cd, D, w, q int32
	var l, ce, aH, cf, cg, ch, ci, cj, V, aI, W, aJ, ck, aK, X, aL int32
	var cl, cm, Y, aM, d, aN, r, aO, aP, cn, co, g, aQ, aR, cp, cq int32
	var cr, cs, ct, aS, aT, aU, aV, s, aW, cu, cv, E, aX, aY, cw, aZ int32
	var a0, a1, a2, F, a3, a4, a5, a6, G, a7, a8, a9, H, ba, bb, bc int32
	var bd, be, bf, Z, aa, bg, bh, bi, bj, cx, cy, cz, cA, i, j, bk int32
	var k, ab, cB, bl, bm, ac, bn, x, bo, ad, bp, y, z, bq, br, bs int32
	var bt, I, bu, bv, bw, bx, by, bz, t, J, K, cC, cD, L, bA, bB int32
	var bC, bD, bE, bF, n, h, bG, N, bH, bI, bJ, bK, bL, bM, O, bN int32
	var bO, P, bP, bQ, bR, bS, bT, bU, bV, bW, ae int32
	_, _, _, _ = b3, cc, cz, cD
	u = 0
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Q = bY
O:
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	if o == 0 {
		goto P
	}
	bZ = m.G5
	if o != bZ {
		goto Q
	}
P:
	af = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if af != 0 {
		Q = af
		goto O
	}
	R = 0
	p = R
	e = R
	f = R
R:
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if B != 0 {
		goto S
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 67342
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, ai+77819, b+16)
	a = m.M
A:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
d:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cd = m.G70
	D = 419
	w = 0
	if aG == w {
		n = D
		h = w
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cd)))
	if q == l {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if aH&67108864 == 0 {
		goto T
	}
	cf = Fn6719(m, q, l)
	a = m.M
	Y = cf
B:
	if Y == 0 {
		n = D
		h = w
		goto a
	}
g:
	aM = m.G1
	Fn6553(m, aM+58674, 419, aM+2799)
	a = m.M
	Fn6713(m, v, b+76, b+68, b+72)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if r != 0 {
		goto V
	}
	bi = 421
W:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 76004
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, bj+77819, b)
	a = m.M
	cA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i = cA
	j = bi
c:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	if k == ab {
		goto X
	}
	cB = m.G5
	if k != cB {
		goto Y
	}
X:
	if k == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bp = 0
	y = bp
	z = bp
	bq = ab
Z:
	Fn6713(m, i, b+64, b+60, b+56)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bq
	if I == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if cC == t {
		goto D
	}
	cD = m.Env.PyException_SetTraceback(m, K, t)
	a = m.M
D:
	L = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = K
	if L == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if t == 0 {
		n = j
		h = d
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		n = j
		h = d
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		n = j
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	h = d
a:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = p
	if N == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bT = m.G1
	Fn6553(m, bT+58674, n, bT+2799)
	a = m.M
	ae = 0
E:
	m.G0 = b + 80
	return ae
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
aa:
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ab:
	b0 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	e = S
	f = b0
	goto R
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ae = bU
		goto E
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ae = bW
	goto E
F:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
S:
	b4 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[90])))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ak == 0 {
		goto ac
	}
	b6 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, B, aj)
	a = m.M
	c = b6
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	if c == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
ae:
	am = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if am == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	C = m.Env.PyObject_VectorcallMethod(m, b9, b+48, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an < 1073741824 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
t:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if C == ar {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto G
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto b
	}
	goto F
ac:
	b7 = m.Env.PyObject_GetAttr(m, B, aj)
	a = m.M
	c = b7
	goto ad
af:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 55916
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aA+77819, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB < 1073741824 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto d
ag:
	T = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = T
aj:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto t
ai:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao
	goto aj
ah:
	U = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aD = U
al:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
ak:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC
	goto al
T:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if -1 < ch {
		goto e
	}
	if -1 < aH {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ci&1073741824 == 0 {
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if cj&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if V == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aI < 1 {
		n = D
		h = w
		goto a
	}
	W = V + 16
	aJ = aI
an:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if ck == l {
		goto g
	}
	aK = aJ + -1
	if aK == 0 {
		n = D
		h = w
		goto a
	}
	W = W + 4
	aJ = aK
	goto an
e:
	cm = m.Env.PyErr_GivenExceptionMatches(m, q, l)
	a = m.M
	Y = cm
	goto B
am:
	X = q
ao:
	if X == 0 {
		goto ap
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if aL != l {
		X = aL
		goto ao
	}
	goto g
ap:
	cl = m.G14
	Y = base.B2i32(l == cl)
	goto B
V:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
aq:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	g = m.Env.PyObject_VectorcallMethod(m, co, b+48, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto H
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if g == 0 {
		cp = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		i = cp
		j = 421
		goto c
	}
	cq = m.G31
	if g == cq {
		goto I
	}
	cr = m.G30
	if g == cr {
		goto I
	}
	cs = m.G5
	if g != cs {
		goto ar
	}
I:
	ct = m.G31
	aT = base.B2i32(g == ct)
as:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if aT != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if s != 0 {
		goto at
	}
	bi = 422
	goto W
au:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 421
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		i = Z
		j = aa
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		i = Z
		j = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = Z
	j = aa
	goto c
ar:
	aS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aS < 0 {
		goto au
	}
	aT = aS
	goto as
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = p
	if H == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf == 0 {
		goto F
	}
	goto b
at:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	E = m.Env.PyObject_VectorcallMethod(m, cv, b+48, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if E == 0 {
		cw = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		i = cw
		j = 422
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn + 1
aw:
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x != 0 {
		goto ax
	}
	ad = 0
N:
	y = ad
	z = ac
	bq = k
	goto Z
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		ad = x
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bo + 1
	ad = x
	goto N
}
func Fn7322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, bZ, b, c, b0, b1, ap, b2, b3, b4, aq, ar, b5, W, b6, A int32
	var as, at, b7, b8, b9, X, ca, cb, au, cc, av, aw, k, cd, ce, I int32
	var J, ax, ay, az, aA, aB, B, t, aC, aD, u, aE, aF, aG, aH, aI int32
	var aJ, aK, K, aL, aM, Y, aN, aO, aP, cf, Z, q, cg, aQ, aa, aR int32
	var ab, aS, ch, e, f, g, ci, aT, ac, cj, aU, ck, cl, l, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cm, ad, cn, C int32
	var a9, ba, co, cp, cq, ae, cr, cs, ct, cu, cv, L, cw, cx, cy, cz int32
	var af, ag, cA, n, cB, cC, D, E, bb, bc, ah, ai, bd, be, r, F int32
	var N, O, G, bf, bg, bh, bi, bj, aj, bk, bl, bm, bn, bo, cD, cE int32
	var bp, cF, cG, cH, cI, h, i, v, j, bq, P, br, bs, bt, bu, bv int32
	var bw, o, cJ, cK, w, x, bx, by, ak, al, bz, bA, s, p, Q, R int32
	var bB, y, bC, bD, bE, bF, bG, bH, bI, bJ, bK, am, bL, bM, an, bN int32
	var cL, bO, S, bP, bQ, d, T, bR, bS, H, U, bT, bU, V, bV, bW int32
	var cM, bX, cN, bY int32
	var ao int64
	_ = cv
	z = 0
	bZ = m.G0
	b = bZ - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b0 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		bY = z
	}
P:
	m.G0 = b + 32
	return bY
d:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bY = cN
	goto P
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	goto d
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM == 0 {
		goto f
	}
	Fn7332(m, 0)
	a = m.M
	bX = m.G1
	Fn7068(m, bX+96630, H, bX+1506)
	a = m.M
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T == 0 {
		H = d
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		H = d
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		H = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = d
	goto c
Q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto d
e:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bN {
		bO = an
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bN + 1
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = cL
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO
	goto f
u:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cK = m.G43
	if cJ == cK {
		goto S
	}
	s = o
	p = 0
	Q = aP
	R = -2147483648
j:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	y = Fn7060(m, s, Q, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if p == bB {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = 65
	if y == bG {
		d = bH
		goto a
	}
	bI = Fn7328(m, l0, y, b+28)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bI == 1 {
		goto Q
	}
	if bI != 0 {
		d = bH
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bL {
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bM
	if bM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
l:
	d = 65
	goto a
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = v
	if P == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if j == 0 {
		d = i
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		d = i
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = i
	goto a
T:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	cI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
x:
	cD = m.G63
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bp = 0
	cF = m.G5
	Fn7104(m, cE, bp, bp, cF)
	a = m.M
	h = bm
	i = 63
	v = bn
	j = bo
	goto b
y:
	aP = b + 12
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Z = cf
U:
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == 0 {
		goto V
	}
	cg = m.G5
	if q != cg {
		goto W
	}
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aQ != 0 {
		Z = aQ
		goto U
	}
	aa = 0
	e = aa
	f = aa
	g = aa
X:
	ci = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[94])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aU == 0 {
		goto Y
	}
	ck = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, ac, aT)
	a = m.M
	l = ck
Z:
	if l == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	if aW == 0 {
		goto aa
	}
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aX != 0 {
		goto ab
	}
	Fn7329(m)
	a = m.M
z:
	Fn7023(m, l)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn7023(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	Fn7023(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cx = m.G22
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn7330(m, l1, cy)
	a = m.M
	if cz != 0 {
		goto ac
	}
	h = e
	i = 60
	v = f
	j = g
	goto b
A:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ce = m.G43
	if cd == ce {
		goto ad
	}
	aB = b + 12
	B = k
	t = 0
	aC = -2147483648
ae:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = Fn7060(m, B, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if t == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if u != 0 {
		goto af
	}
	d = 58
	goto a
O:
	if l2 != 0 {
		goto e
	}
	goto l
N:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	if l2 != 0 {
		bm = au
		bn = aw
		bo = av
		goto x
	}
	h = au
	i = 62
	v = aw
	j = av
	goto b
M:
	if l2 != 0 {
		goto y
	}
	d = 58
	goto a
L:
	b1 = m.G5
	if l2 == b1 {
		goto ag
	}
	ap = 57
	if l2 == 0 {
		d = ap
		goto a
	}
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+79133)
	a = m.M
	d = ap
	goto a
ag:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	W = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[96])))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b5, W, b6)
	a = m.M
	if A == aq {
		goto ah
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	k = A
	goto A
ah:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto C
	}
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, at, b8)
	a = m.M
	if b9 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = 58
	goto a
C:
	X = Fn7071(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	if X != 0 {
		k = X
		goto A
	}
	d = 58
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ad:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aB = b + 8
	B = J
	t = I
	aC = 1
	goto ae
af:
	aI = Fn7328(m, l0, u, b+28)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aI == 1 {
		goto am
	}
	if aI != 0 {
		H = 58
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto y
am:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
W:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
an:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ao:
	ch = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	e = ab
	f = q
	g = ch
	goto X
Y:
	cl = m.Env.PyObject_GetAttr(m, ac, aT)
	a = m.M
	l = cl
	goto Z
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = m.G1
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+34556, b)
	a = m.M
	goto z
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	if e == a0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[95])))
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[97])))
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ad, cn)
	a = m.M
	if C == a7 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	o = C
	goto u
ap:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto H
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, ba, cp)
	a = m.M
	if cq != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto l
H:
	ae = Fn7071(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	if ae != 0 {
		o = ae
		goto u
	}
	goto l
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ac:
	af = m.G1
	Fn7068(m, af+96441, 60, af+1506)
	a = m.M
	Fn7331(m, l1, b+16, b+24, b+20)
	a = m.M
	ag = 62
	cA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	n = Fn7058(m, cA)
	a = m.M
	if n == 0 {
		h = e
		i = ag
		v = f
		j = g
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cC = m.G43
	if cB == cC {
		goto as
	}
	r = n
	F = 0
	N = aP
	O = -2147483648
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = Fn7060(m, r, N, O)
	a = m.M
	Fn7023(m, F)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if G == 0 {
		h = e
		i = ag
		v = f
		j = g
		goto b
	}
	bh = Fn7328(m, l0, G, b+28)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if bh == 1 {
		goto T
	}
	if bh != 0 {
		h = e
		i = ag
		v = f
		j = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bm = e
	bn = f
	bo = g
	goto x
as:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
at:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
au:
	ah = 1
	ai = b + 8
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		r = D
		F = E
		N = ai
		O = ah
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		r = D
		F = E
		N = ai
		O = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = D
	F = E
	N = ai
	O = ah
	goto t
S:
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bx + 1
av:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = by + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	ak = 1
	al = b + 8
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		s = x
		p = w
		Q = al
		R = ak
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		s = x
		p = w
		Q = al
		R = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = x
	p = w
	Q = al
	R = ak
	goto j
}
func Fn7390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, cd, b, ar, J, ce, W, n, cf, as, X, at, Y, au, cg, t int32
	var i, j, av, ch, Z, ci, y, aw, ax, cj, ck, cl, ay, az, e, cm int32
	var aA, cn, aB, co, cp, aa, aC, aD, aE, aF, cq, ab, cr, z, aG, aH int32
	var cs, ct, cu, aI, K, aJ, aK, f, aL, cv, ac, cw, A, aM, aN, cx int32
	var cy, cz, aO, u, cA, cB, ad, ae, aP, aQ, aR, aS, aT, B, v, aU int32
	var cC, aV, aW, aX, aY, aZ, a0, C, o, cD, cE, L, af, a1, a2, a3 int32
	var a4, D, a5, a6, w, c, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, E, cF, cG, bm, bn, cH, ag, cI, F, bo, N int32
	var bp, bq, br, bs, cJ, cK, cL, ah, p, cM, bt, cN, bu, cO, cP, q int32
	var bv, bw, bx, by, bz, bA, bB, ai, cQ, cR, x, bC, aj, bD, bE, bF int32
	var bG, r, k, bH, O, bI, bJ, bK, bL, bM, bN, cS, P, s, l, cT int32
	var bO, cU, cV, cW, cX, cY, ak, bP, al, bQ, cZ, bR, am, bS, c0, c1 int32
	var an, bT, bU, Q, c2, c3, G, bV, c4, bW, bX, g, bY, R, bZ, b0 int32
	var b1, b2, H, b3, b4, h, d, S, b5, b6, T, b7, b8, U, b9, ca int32
	var cb, c5, V, ao, ap, cc, I int32
	aq = 0
	cd = m.G0
	b = cd - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = b + 12
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(J)+92))
	W = ce
M:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n == 0 {
		goto N
	}
	cf = m.G5
	if n != cf {
		goto O
	}
N:
	as = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if as != 0 {
		W = as
		goto M
	}
	X = 0
	t = X
	i = X
	j = X
P:
	av = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	Z = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[98])))
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ch, Z, ci)
	a = m.M
	if y == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		e = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
	e = y
u:
	cm = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[99])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aB == 0 {
		goto R
	}
	co = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	aa = co
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if aa == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[95])))
	ab = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[100])))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cq, ab, cr)
	a = m.M
	if z == aE {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		f = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aG + 1
	f = z
w:
	aL = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[95])))
	ac = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[101])))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ac, cw)
	a = m.M
	if A == 0 {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		u = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 1
	u = A
x:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = m.G43
	if cA == cB {
		goto W
	}
	aT = ar
	B = f
	v = 0
	aU = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	cC = Fn7060(m, B, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	if v == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto Y
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cE = m.G43
	if cD == cE {
		goto Z
	}
	D = o
	a5 = ar
	a6 = -2147483647
	w = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	c = Fn7060(m, D, a5, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if w == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	if c == be {
		r = bb
		goto b
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	if i == bf {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	E = 419
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[102])))
	bm = Fn7354(m, c, cG)
	a = m.M
	if bm < 0 {
		h = E
		d = c
		goto a
	}
	if bm != 0 {
		goto ab
	}
	bn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[95])))
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ag, cI)
	a = m.M
	if F == 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bo + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	p = F
ae:
	cM = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[104])))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bu == 0 {
		goto af
	}
	cO = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, p, bt)
	a = m.M
	q = cO
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		h = E
		d = c
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	by = Fn7392(m, c, q)
	a = m.M
	if by < bx {
		h = E
		d = c
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	if by == bB {
		goto ah
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	cQ = m.G25
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	x = Fn7060(m, cR, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	bC = 420
	if x == ai {
		h = bC
		d = c
		goto a
	}
	aj = 0
	Fn7104(m, x, aj, aj, aj)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = bC
	d = c
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	cb = m.G1
	Fn7068(m, cb+4629, h, cb+1506)
	a = m.M
	if d != 0 {
		goto ai
	}
	I = 0
e:
	m.G0 = b + 32
	return I
O:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
ak:
	cg = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	t = n
	i = Y
	j = cg
	goto P
F:
	if 1073741823 < ao {
		I = V
		goto e
	}
	cc = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cc
	if cc != 0 {
		I = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	I = V
	goto e
d:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O == bH {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK
	if k == bK {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(J)+88))
	cS = m.G10
	P = 415
	if bN == 0 {
		g = P
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cS)))
	if s == l {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(cT)+84))
	if bO&67108864 == 0 {
		goto al
	}
	cU = Fn7335(m, s, l)
	a = m.M
	an = cU
G:
	if an == 0 {
		g = P
		goto c
	}
q:
	bT = m.G1
	Fn7068(m, bT+4629, 415, bT+1506)
	a = m.M
	Fn7331(m, J, b+28, b+20, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	Q = 417
	c2 = m.G25
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	G = Fn7060(m, c3, b+12, -2147483647)
	a = m.M
	if G == bU {
		g = Q
		goto c
	}
	bV = 0
	c4 = m.G5
	Fn7104(m, G, bV, bV, c4)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		g = Q
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		g = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = Q
c:
	bY = *(*int32)(unsafe.Add(a, uint32(J)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = t
	if R == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	H = 0
	if j == H {
		h = g
		d = H
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		h = g
		d = H
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		h = g
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = g
	d = H
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = r
	goto d
Q:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto H
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, ax, ck)
	a = m.M
	if cl != 0 {
		goto am
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	r = ay
	goto b
H:
	az = Fn7071(m, Z)
	a = m.M
	if az != 0 {
		e = az
		goto u
	}
	r = 0
	goto b
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
R:
	cp = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	aa = cp
	goto S
T:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		k = K
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		k = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = K
	goto d
U:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto I
	}
	cs = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aH, ct)
	a = m.M
	if cu != 0 {
		goto an
	}
	r = 0
	goto b
I:
	aI = Fn7071(m, ab)
	a = m.M
	if aI != 0 {
		f = aI
		goto w
	}
	r = 0
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
V:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ao
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aN, cy)
	a = m.M
	if cz == 0 {
		r = f
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aO = Fn7071(m, ac)
	a = m.M
	if aO == 0 {
		r = f
		goto b
	}
	u = aO
	goto x
W:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto J
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	aT = b + 8
	B = ad
	v = ae
	aU = 3
	goto X
ah:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if bF <= 1073741823 {
		goto ar
	}
	I = c
	goto e
ac:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto K
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bs, cK)
	a = m.M
	if cL != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = E
	d = c
	goto a
Y:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	k = br
	goto d
Z:
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	D = L
	a5 = b + 8
	a6 = 2
	w = af
	goto aa
K:
	ah = Fn7071(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	if ah == 0 {
		h = E
		d = c
		goto a
	}
	p = ah
	goto ae
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
af:
	cP = m.Env.PyObject_GetAttr(m, p, bt)
	a = m.M
	q = cP
	goto ag
ar:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	V = c
	ao = bG
	ap = c
	goto F
al:
	cV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+84))
	if -1 < cW {
		goto f
	}
	if -1 < bO {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if cX&1073741824 == 0 {
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if cY&64 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ak == 0 {
		goto av
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bP < 1 {
		g = P
		goto c
	}
	al = ak + 16
	bQ = bP
aw:
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if cZ == l {
		goto q
	}
	bR = bQ + -1
	if bR == 0 {
		g = P
		goto c
	}
	al = al + 4
	bQ = bR
	goto aw
f:
	c1 = m.Env.PyErr_GivenExceptionMatches(m, s, l)
	a = m.M
	an = c1
	goto G
av:
	am = s
ax:
	if am == 0 {
		goto ay
	}
	bS = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if bS != l {
		am = bS
		goto ax
	}
	goto q
ay:
	c0 = m.G14
	an = base.B2i32(l == c0)
	goto G
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = 0
	ao = c5
	ap = d
	goto F
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, af, bN, F, ag, T, ah, U, ai, bO, bP, V, aj, W, ak int32
	var G, bQ, bR, bS, bT, bU, al, X, Y, am, bV, an, ao, Z, r, s int32
	var bW, bX, bY, bZ, ap, b0, aq, e, d, b1, ar, b2, b3, t, as, at int32
	var au, b4, b5, H, b6, b7, x, av, aw, ax, b8, ay, b9, az, ca, cb int32
	var f, cc, cd, ce, cf, aA, aB, aC, aD, aE, aF, cg, ch, I, ci, cj int32
	var y, aG, aH, aI, ck, aJ, cl, aK, cm, cn, h, aL, co, aa, cp, z int32
	var aM, aN, cq, cr, cs, aO, g, ct, aP, cu, aQ, cv, cw, u, aR, aS int32
	var aT, aU, aV, aW, v, cx, ab, j, cy, aX, ac, aY, ad, aZ, cz, k int32
	var l, n, cA, a0, cB, a1, cC, cD, o, cE, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, cF, cG, cH, J, ba, bb, bc, cI, bd, cJ, be, cK, cL, i int32
	var cM, bf, cN, bg, cO, cP, p, bh, cQ, bi, bj, bk, bl, cR, bm, cS int32
	var bn, cT, cU, cV, cW, bo, bp, bq, br, bs, bt, bu, w, A, K, L int32
	var bv, bw, bx, by, N, O, bz, bA, c, bB, ae, bC, B, C, bD, bE int32
	var q, P, bF, bG, D, Q, cX, cY, cZ, R, bH, bI, S, bJ, bK, bL int32
	var E int32
	var c0 int64
	_, _ = bS, cZ
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	c0 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	if l3 == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 14836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 30796
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124823, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bL = m.G1
	Fn7445(m, bL+14814, 202, bL+2426)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 14836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30796
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Q+124823, b+32)
	a = m.M
	goto d
J:
	D = r + 2
	goto c
K:
	D = r + 3
	goto c
g:
	b0 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[107])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if ar == 0 {
		goto L
	}
	b2 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	t = b2
M:
	if t != 0 {
		goto N
	}
	c = 211
a:
	bB = m.G1
	Fn7445(m, bB+14814, c, bB+2426)
	a = m.M
	ae = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == ae {
		q = ae
		goto i
	}
	B = bC
	C = ae
q:
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bD {
		q = C
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	if bE != 0 {
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = C
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		E = q
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		E = q
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		E = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = q
	goto f
r:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto O
	}
	X = l2
	Y = b + 72 + l2<<2
	am = al
P:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bV == 0 {
		D = X
		goto c
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto P
	}
	Z = an
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = Z
	s = b + 72 + Z<<2
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW == 0 {
		D = r
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bX != 0 {
		goto R
	}
	D = r + 1
	goto c
G:
	bT = m.G1
	bU = Fn7566(m, l3, ag, b+56, b+72, l2, F, bT+14836)
	a = m.M
	if bU < 0 {
		goto d
	}
	goto r
o:
	if l2 != 2 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto g
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	bO = m.G1
	bP = Fn7566(m, l3, ag, b+56, b+72, l2, F, bO+14836)
	a = m.M
	if bP < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto p
R:
	bY = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bY == 0 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bZ == 0 {
		goto K
	}
	ap = r + 4
	if ap != 2 {
		r = ap
		s = s + 16
		goto Q
	}
	goto g
L:
	b3 = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	t = b3
	goto M
N:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if t == e {
		goto W
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	H = 212
	b6 = m.G25
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	x = Fn7436(m, b7, b+60, -2147483647)
	a = m.M
	if x == au {
		c = H
		goto a
	}
	av = 0
	Fn7479(m, x, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		c = H
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = H
	goto a
W:
	b8 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if az == 0 {
		goto X
	}
	ca = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	f = ca
Y:
	if f != 0 {
		goto Z
	}
	c = 214
	goto a
X:
	cb = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	f = cb
	goto Y
Z:
	cc = m.G31
	if f == cc {
		goto t
	}
	cd = m.G30
	if f == cd {
		goto t
	}
	ce = m.G5
	if f != ce {
		goto aa
	}
t:
	cf = m.G31
	aC = base.B2i32(f == cf)
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aC == 0 {
		goto ac
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	I = 215
	ci = m.G25
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	y = Fn7436(m, cj, b+60, -2147483647)
	a = m.M
	if y == aF {
		c = I
		goto a
	}
	aG = 0
	Fn7479(m, y, aG, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		c = I
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = I
	goto a
v:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		c = N
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = N
	goto a
j:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if w == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if L == 0 {
		c = K
		goto a
	}
	N = K
	O = L
	goto v
x:
	w = 0
	A = bs
	K = bt
	L = bu
	goto j
aa:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aA <= aB {
		aC = aB
		goto ab
	}
	bs = f
	bt = 214
	bu = aA
	goto x
ac:
	ck = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[111])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aK == 0 {
		goto ad
	}
	cm = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	h = cm
ae:
	if h != 0 {
		goto af
	}
	c = 217
	goto a
ad:
	cn = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	h = cn
	goto ae
af:
	aL = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[112])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[113])))
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, co, aa, cp)
	a = m.M
	if z == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		g = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	g = z
y:
	ct = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[114])))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aQ == 0 {
		goto ah
	}
	cv = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, g, aP)
	a = m.M
	u = cv
ai:
	if u != 0 {
		goto aj
	}
	w = g
	A = h
	K = 217
	L = 0
	goto j
z:
	bs = h
	bt = 217
	bu = 0
	goto x
ag:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ak
	}
	cq = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aN, cr)
	a = m.M
	if cs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aO = Fn7448(m, aa)
	a = m.M
	if aO == 0 {
		goto z
	}
	g = aO
	goto y
ah:
	cw = m.Env.PyObject_GetAttr(m, g, aP)
	a = m.M
	u = cw
	goto ai
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if h != u {
		goto al
	}
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ab = cx
am:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	if j == 0 {
		goto an
	}
	cy = m.G5
	if j != cy {
		goto ao
	}
an:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aX != 0 {
		ab = aX
		goto am
	}
	ac = 0
	k = ac
	l = ac
	n = ac
ap:
	cA = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a1 == 0 {
		goto aq
	}
	cC = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, a0)
	a = m.M
	o = cC
ar:
	if o == 0 {
		goto D
	}
	cE = m.Env.PyObject_DelItem(m, o, e)
	a = m.M
	if cE < 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if l == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[109])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if bn == 0 {
		goto as
	}
	cT = m.G31
	cU = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, cT)
	a = m.M
	bo = cU
at:
	if 0 <= bo {
		goto au
	}
	c = 225
	goto a
al:
	cI = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[111])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if be == 0 {
		goto av
	}
	cK = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, bd)
	a = m.M
	i = cK
aw:
	if i != 0 {
		goto ax
	}
	c = 223
	goto a
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aY + 1
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
az:
	cz = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = ad
	n = cz
	goto ap
aq:
	cD = m.Env.PyObject_GetAttr(m, e, a0)
	a = m.M
	o = cD
	goto ar
D:
	Fn7422(m, o)
	a = m.M
	cF = m.G54
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn7575(m, v, cG)
	a = m.M
	if cH == 0 {
		goto aA
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = ba
	if J == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	Fn7576(m, v, l, k, n)
	a = m.M
	goto b
aA:
	Fn7576(m, v, l, k, n)
	a = m.M
	c = 219
	goto a
av:
	cL = m.Env.PyObject_GetAttr(m, d, bd)
	a = m.M
	i = cL
	goto aw
ax:
	cM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[115])))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bg == 0 {
		goto aB
	}
	cO = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, e, bf)
	a = m.M
	p = cO
aC:
	if p != 0 {
		goto aD
	}
	N = 223
	O = i
	goto v
aB:
	cP = m.Env.PyObject_GetAttr(m, e, bf)
	a = m.M
	p = cP
	goto aC
aD:
	bh = 0
	cQ = m.Env.PyObject_SetItem(m, p, e, i)
	a = m.M
	if !(bh <= cQ) {
		w = bh
		A = p
		K = 223
		L = i
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
as:
	cV = m.G31
	cW = m.Env.PyObject_SetAttr(m, d, bm, cV)
	a = m.M
	bo = cW
	goto at
au:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		B = e
		C = bp
		goto q
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	B = e
	C = br
	goto q
}
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, aq, bK, J, ar, Z, as, aa, at, bL, bM, ab, au, ac, av int32
	var K, bN, bO, bP, bQ, bR, aw, ad, ae, ax, bS, ay, az, af, l, n int32
	var bT, bU, bV, bW, aA, bX, o, d, L, bY, ag, h, bZ, aB, ah, aC int32
	var ai, aD, b0, p, q, r, b1, aE, b2, aF, b3, b4, e, b5, aG, b6 int32
	var aH, b7, b8, c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b9 int32
	var ca, aj, cb, cc, cd, aT, s, aU, ce, aV, cf, aW, cg, ch, f, ak int32
	var i, al, ci, aX, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var A, t, aY, aZ, cv, cw, B, a0, a1, a2, cx, cy, C, a3, a4, N int32
	var D, a5, a6, u, v, a7, a8, a9, O, w, ba, bb, cz, cA, cB, cC int32
	var cD, cE, x, bc, y, z, bd, be, am, an, bf, bg, g, P, j, Q int32
	var E, bh, bi, bj, bk, bl, bm, bn, bo, bp, ao, bq, R, br, bs, S int32
	var bt, bu, T, bv, bw, bx, ap, F, G, by, bz, k, U, bA, bB, V int32
	var bC, bD, H, W, cF, cG, cH, X, bE, bF, Y, bG, bH, bI, I int32
	var cI int64
	_, _ = bP, cH
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cI = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto t
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 13216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30796
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+124823, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	bI = m.G1
	Fn7979(m, bI+13118, 88, bI+2741)
	a = m.M
	I = 0
e:
	m.G0 = b + 128
	return I
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 13216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 30796
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, W+124823, b+32)
	a = m.M
	goto c
H:
	H = l + 2
	goto a
I:
	H = l + 3
	goto a
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ag = bY
J:
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	if h == 0 {
		goto K
	}
	bZ = m.G5
	if h != bZ {
		goto L
	}
K:
	aB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aB != 0 {
		ag = aB
		goto J
	}
	ah = 0
	p = ah
	q = ah
	r = ah
M:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[118])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto N
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, o, aE)
	a = m.M
	e = b3
O:
	if e == 0 {
		goto u
	}
	b5 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[119])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aH == 0 {
		goto P
	}
	b7 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	c = b7
Q:
	if c == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if q == aK {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G43
	if b9 == ca {
		goto S
	}
	g = aR
	P = -2147483647
	j = c
	Q = b + 68
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = Fn7972(m, j, Q, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	if g == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if E != 0 {
		goto T
	}
	ao = c
	bq = 96
U:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if T == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	bx = m.G1
	Fn7979(m, bx+13118, bq, bx+2741)
	a = m.M
	ap = 0
	if ao == ap {
		k = ap
		goto p
	}
	F = ap
	G = ao
x:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		k = F
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		k = F
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = F
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		I = k
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bC {
		I = k
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	I = k
	goto e
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		af = l2
		goto V
	}
	ad = l2
	ae = b + 80 + l2<<2
	ax = aw
W:
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bS == 0 {
		H = ad
		goto a
	}
	ay = ad + 1
	az = ax + -1
	if az != 0 {
		ad = ay
		ae = ae + 4
		ax = az
		goto W
	}
	af = ay
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = af
	n = b + 80 + af<<2
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT == 0 {
		H = l
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bU != 0 {
		goto Y
	}
	H = l + 1
	goto a
E:
	bQ = m.G1
	bR = Fn8118(m, l3, ar, b+64, b+80, l2, J, bQ+13216)
	a = m.M
	if bR < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	bL = m.G1
	bM = Fn8118(m, l3, ar, b+64, b+80, l2, J, bL+13216)
	a = m.M
	if bM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	goto t
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bV == 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bW == 0 {
		goto I
	}
	aA = l + 4
	if aA != 2 {
		l = aA
		n = n + 16
		goto X
	}
	goto f
L:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ae:
	b0 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	p = h
	q = ai
	r = b0
	goto M
N:
	b4 = m.Env.PyObject_GetAttr(m, o, aE)
	a = m.M
	e = b4
	goto O
S:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
af:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	am = 2
	an = b + 64
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		g = y
		P = am
		j = z
		Q = an
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		g = y
		P = am
		j = z
		Q = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = y
	P = am
	j = z
	Q = an
	goto k
u:
	Fn7952(m, e)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	cb = m.G4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn8145(m, L, cc)
	a = m.M
	if cd != 0 {
		goto ah
	}
	bc = 90
ai:
	Fn8147(m, L, q, p, r)
	a = m.M
	ao = aj
	bq = bc
	goto U
P:
	b8 = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	c = b8
	goto Q
ah:
	aT = m.G1
	Fn7979(m, aT+13118, 90, aT+2741)
	a = m.M
	Fn8129(m, L, b+120, b+124, b+116)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
aj:
	ce = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[118])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aW == 0 {
		goto ak
	}
	cg = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, o, aV)
	a = m.M
	f = cg
al:
	ak = 93
	if f != 0 {
		goto am
	}
	u = ak
	v = 0
b:
	a7 = u
	a8 = 0
	a9 = v
an:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	Fn7952(m, a9)
	a = m.M
	Fn7952(m, a8)
	a = m.M
	Fn8146(m, O, b+100, b+96, b+92)
	a = m.M
	Fn8129(m, O, b+112, b+108, b+104)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8147(m, O, cz, cA, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8009(m, O, cC, cD, cE)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bc = a7
	goto ai
ak:
	ch = m.Env.PyObject_GetAttr(m, o, aV)
	a = m.M
	f = ch
	goto al
am:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G17
	if al != ci {
		goto ao
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		t = i
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = cj
r:
	if A == 0 {
		u = ak
		v = f
		goto b
	}
	t = A
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[120])))
	B = m.Env.PyUnicode_Concat(m, cw, t)
	a = m.M
	if B != 0 {
		goto aq
	}
	a7 = ak
	a8 = t
	a9 = 0
	goto an
ao:
	ck = m.G36
	if al == ck {
		cl = m.G36
		cm = *(*int32)(unsafe.Add(a, uint32(cl)+44))
		cn = m.T0[cm].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cn
		goto r
	}
	co = m.G35
	if al == co {
		cp = m.G35
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
		cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		A = cr
		goto r
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	cu = m.Env.PyObject_Format(m, i, ct)
	a = m.M
	A = cu
	goto r
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	cx = m.G57
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	C = Fn7972(m, cy, b+68, -2147483647)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	N = 92
	if C == 0 {
		u = N
		v = a2
		goto b
	}
	D = 0
	Fn8014(m, C, D, D, s)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		u = N
		v = D
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		u = N
		v = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = N
	v = D
	goto b
T:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		F = bn
		G = c
		goto x
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	F = bp
	G = c
	goto x
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bY, b, d, au, av, e, aw, ax, f, bZ, j, B, ae, af, ay int32
	var ag, az, ah, aA, aB, aC, b0, b1, aD, C, aE, D, aF, E, aG, F int32
	var aH, G, aI, H, aJ, b2, aK, b3, aL, I, aM, b4, aN, b5, aO, J int32
	var aP, b6, K, aQ, L, aR, b7, aS, b8, aT, N, aU, b9, aV, ca, aW int32
	var O, aX, cb, aY, cc, aZ, P, a0, a1, ai, aj, cd, ak, al, k, l int32
	var ce, cf, cg, ch, a2, am, a3, an, a4, ao, a5, Q, a6, R, a7, S int32
	var a8, ci, T, cj, a9, ck, cl, cm, U, ba, cn, n, co, bb, cp, bc int32
	var cq, V, bd, o, p, q, r, s, t, u, v, w, be, W, ap, aq int32
	var ar, bf, cr, bg, bh, X, cs, Y, ct, cu, cv, cw, bi, bj, bk, bl int32
	var c, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cx int32
	var y, cy, cz, cA, cB, cC, Z, bA, bB, z, bC, bD, bE, bF, bG, bH int32
	var g, as, aa, bI, bJ, bK, bL, bM, bN, bO, bP, A, ab, cD, cE, cF int32
	var ac, at, ad, bQ, bR, bS, bT, bU, bV, bW, bX, h int32
	var x, cG, cH, cI, cJ, cK, cL int64
	_, _, _ = cs, cv, cF
	i = 0
	bY = m.G0
	b = bY - 176
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		h = i
		goto a
	}
	au = 3
	if au < l2 {
		goto t
	}
	av = au
u:
	e = m.Env.PyTuple_FromArray(m, l1+12, av+-3)
	a = m.M
	if e != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		h = i
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		bP = i
		goto i
	}
	h = i
a:
	m.G0 = b + 176
	return h
d:
	at = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b+128+at)))
	if ad == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	bS = at + 4
	if bS != 48 {
		at = bS
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	bX = m.G1
	Fn9193(m, bX+93534, 1795, bX+967)
	a = m.M
	h = i
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 93568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 30796
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, ab+124823, b+32)
	a = m.M
	ac = B
	goto d
x:
	A = k + 2
	goto b
y:
	A = k + 3
	goto b
z:
	A = l2 + aj
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = bP
	goto a
v:
	f = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
	cG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	B = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < B {
		ac = B
		goto d
	}
	if ae == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
A:
	aB = 3
	if l2 < aB {
		goto G
	}
	aC = aB
H:
	b0 = m.G1
	b1 = Fn9492(m, l3, l1+l2<<2, b+64, d, b+128, aC, ae, b0+93568, 1)
	a = m.M
	if b1 < 0 {
		ac = B
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aD != 0 {
		D = aD
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	D = C
I:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aF != 0 {
		F = aF
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	F = E
K:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH != 0 {
		H = aH
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	H = G
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ != 0 {
		I = aJ
		goto O
	}
	b2 = m.G30
	aK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aK {
		goto P
	}
	b3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b3))) = aK + 1
P:
	aL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	I = aL
O:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aM != 0 {
		J = aM
		goto Q
	}
	b4 = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aN {
		goto R
	}
	b5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b5))) = aN + 1
R:
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	J = aO
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aP != 0 {
		L = aP
		goto S
	}
	b6 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[129])))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aQ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	L = K
S:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		N = aR
		goto U
	}
	b7 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aS {
		goto V
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aS + 1
V:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	N = aT
U:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aU != 0 {
		O = aU
		goto W
	}
	b9 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aV {
		goto X
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aV + 1
X:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW
	O = aW
W:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aX != 0 {
		P = aX
		goto Y
	}
	cb = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aY {
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY + 1
Z:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	P = aZ
Y:
	if 2 < l2 {
		o = P
		p = D
		q = F
		r = H
		s = L
		t = I
		u = J
		v = N
		w = O
		goto e
	}
	a0 = 3
	a1 = l2 & a0
	if a1 == a0 {
		al = l2
		goto aa
	}
	ai = b + 128 + l2<<2
	aj = 0
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cd == 0 {
		goto z
	}
	ak = aj + 1
	if a1^ak != 3 {
		ai = ai + 4
		aj = ak
		goto ab
	}
	al = l2 + ak
aa:
	if uint32(l2) < 3 {
		o = P
		p = D
		q = F
		r = H
		s = L
		t = I
		u = J
		v = N
		w = O
		goto e
	}
	k = al
	l = b + 128 + al<<2
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if ce == 0 {
		A = k
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cf != 0 {
		goto ad
	}
	A = k + 1
	goto b
t:
	av = l2
	goto u
c:
	as = 0
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b+128+as)))
	if aa == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	bK = as + 4
	if bK != 48 {
		as = bK
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		h = g
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		h = g
		goto a
	}
	bP = g
	goto i
n:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	g = bG
	goto c
h:
	bC = m.G1
	Fn9193(m, bC+93534, 1795, bC+967)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		g = 0
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	bF = 0
	if bE != 0 {
		g = bF
		goto c
	}
	bG = bF
	bH = z
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bo {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = br + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bt + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bv + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bx + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
as:
	cx = m.G2
	y = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	Z = Fn9518(m, cy, cx+5799, cz, c, cA, cB, cC)
	a = m.M
	if Z == 0 {
		z = c
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		g = Z
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB == 0 {
		bG = Z
		bH = c
		goto n
	}
	g = Z
	goto c
p:
	cw = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bi = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bi != 0 {
		c = bi
		goto o
	}
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = bj
		goto h
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = bl
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 93568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 30796
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Y+124823, b)
	a = m.M
	ac = 0
	goto d
e:
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[135])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	if bf < 1 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cr != 80 {
		goto p
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[136]))) = bh
	X = *(*int32)(unsafe.Add(a, uint32(bg+981428+bh<<2)+uint32(_consts[137])))
	base.MemoryFill(m, X, int32(0), int32(80))
	cs = m.Env.PyObject_Init(m, X, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, X)
	a = m.M
	c = X
	goto o
l:
	if l2 < 3 {
		goto at
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	ci = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(ci)))
	if T < 1073741824 {
		goto aA
	}
	cj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
q:
	cl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	cm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[129])))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	cn = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(cn)))
	if n < 1073741824 {
		goto aC
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
r:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
s:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	bd = m.G30
	o = V
	p = Q
	q = R
	r = S
	s = U
	t = bd
	u = bd
	v = V
	w = V
	goto e
G:
	aC = l2
	goto H
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cg == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ch == 0 {
		goto y
	}
	a2 = k + 4
	if a2 != 3 {
		k = a2
		l = l + 16
		goto ac
	}
	o = P
	p = D
	q = F
	r = H
	s = L
	t = I
	u = J
	v = N
	w = O
	goto e
aA:
	a9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a9))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	if T == 1073741823 {
		goto q
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = T + 2
	goto q
aD:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	if 1073741821 < n {
		goto s
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = n + 3
	goto s
aC:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	if n != 1073741823 {
		goto aD
	}
	goto r
	goto r
}
func Fn10851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, T, bD, y, U, J, V, K, W, bE, bF, L, X, N, Y int32
	var z, bG, bH, bI, bJ, bK, Z, O, P, aa, bL, ab, ac, Q, j, k int32
	var bM, bN, bO, bP, ad, bQ, ae, bR, c, bS, af, bT, bU, f, bV, bW int32
	var bX, bY, ag, ah, ai, aj, ak, bZ, b0, q, al, am, an, ao, ap, aq int32
	var b1, b2, h, ar, as, b3, b4, b5, b6, at, au, av, aw, ax, b7, b8 int32
	var r, ay, az, aA, aB, aC, b9, ca, A, aD, aE, aF, aG, cb, aH, cc int32
	var aI, cd, ce, e, aJ, aK, cf, cg, l, R, aL, aM, aN, ch, ci, cj int32
	var ck, cl, cm, cn, co, aO, aP, cp, n, i, aQ, aR, cq, aS, cr, aT int32
	var cs, ct, aU, B, aV, cu, aW, cv, aX, cw, cx, g, aY, aZ, a0, cy int32
	var cz, C, a1, S, a2, a3, a4, a5, a6, a7, cA, a8, cB, a9, cC, cD int32
	var o, cE, cF, D, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, s, t, bo, bp, u, v, d, bq, p, E, br, bs, F, bt int32
	var bu, w, G, cG, cH, cI, H, bv, bw, I, bx, by, bz, x int32
	var cJ, cK, cL, bA, bB int64
	var cM float64
	_, _ = bI, cI
	bC = m.G0
	b = bC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 12410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+124823, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bz = m.G1
	Fn10708(m, bz+12389, 156, bz+1833)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 12410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30796
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, G+124823, b+32)
	a = m.M
	goto e
H:
	w = j + 2
	goto b
I:
	w = j + 3
	goto b
h:
	bQ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[140])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if af == 0 {
		goto J
	}
	bT = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bT
K:
	if f != 0 {
		goto L
	}
	d = 163
a:
	bq = m.G1
	Fn10708(m, bq+12389, d, bq+1833)
	a = m.M
	p = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = p
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		x = p
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		x = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = p
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		Q = l2
		goto M
	}
	O = l2
	P = b + 72 + l2<<2
	aa = Z
N:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if bL == 0 {
		w = O
		goto b
	}
	ab = O + 1
	ac = aa + -1
	if ac != 0 {
		O = ab
		P = P + 4
		aa = ac
		goto N
	}
	Q = ab
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = Q
	k = b + 72 + Q<<2
O:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if bM == 0 {
		w = j
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bN != 0 {
		goto P
	}
	w = j + 1
	goto b
E:
	bJ = m.G1
	bK = Fn10815(m, l3, U, b+56, b+72, l2, y, bJ+12410)
	a = m.M
	if bK < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto h
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bE = m.G1
	bF = Fn10815(m, l3, U, b+56, b+72, l2, y, bE+12410)
	a = m.M
	if bF < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
P:
	bO = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bO == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bP == 0 {
		goto I
	}
	ad = j + 4
	if ad != 2 {
		j = ad
		k = k + 16
		goto O
	}
	goto h
J:
	bU = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bU
	goto K
L:
	bV = m.G31
	if f == bV {
		goto q
	}
	bW = m.G30
	if f == bW {
		goto q
	}
	bX = m.G5
	if f != bX {
		goto U
	}
q:
	bY = m.G31
	ah = base.B2i32(f == bY)
V:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if ah == 0 {
		goto W
	}
	ak = 164
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[141])))
	q = Fn10702(m, b0)
	a = m.M
	if q == 0 {
		d = ak
		goto a
	}
	al = 0
	Fn10740(m, q, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		d = ak
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	ao = 164
	if an == 0 {
		u = ao
		v = q
		goto c
	}
	d = ao
	goto a
c:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = u
	goto a
k:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		d = s
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		d = s
		goto a
	}
	u = s
	v = t
	goto c
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto V
	}
	s = 163
	t = f
	goto k
W:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
X:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		d = 165
		goto a
	}
	b3 = m.G31
	if h == b3 {
		goto t
	}
	b4 = m.G30
	if h == b4 {
		goto t
	}
	b5 = m.G5
	if h != b5 {
		goto Y
	}
t:
	b6 = m.G31
	au = base.B2i32(h == b6)
Z:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if au == 0 {
		goto aa
	}
	ax = 166
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[143])))
	r = Fn10702(m, b8)
	a = m.M
	if r == 0 {
		d = ax
		goto a
	}
	ay = 0
	Fn10740(m, r, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		d = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	aB = 166
	if aA == 0 {
		u = aB
		v = r
		goto c
	}
	d = aB
	goto a
Y:
	at = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= at {
		au = at
		goto Z
	}
	s = 165
	t = h
	goto k
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if A == 0 {
		d = 167
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cb = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[145])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aI == 0 {
		goto ac
	}
	cd = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	e = cd
ad:
	aJ = 168
	if e == 0 {
		d = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G36
	cg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[146])))
	if aK != cf {
		goto ae
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R&1 == 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		i = l
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aL + 1
	i = l
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cq = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[145])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aT == 0 {
		goto ag
	}
	cs = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, i)
	a = m.M
	aU = cs
ah:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU < 0 {
		goto ai
	}
	if 1073741823 < B {
		goto z
	}
	aV = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[147])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto aj
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	g = cw
ak:
	aY = 169
	if g == 0 {
		d = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	C = m.Env.PyObject_VectorcallMethod(m, cz, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto l
	}
	S = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		a3 = S
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2
am:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if C == 0 {
		d = aY
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
an:
	cA = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[149])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a9 == 0 {
		goto ao
	}
	cC = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	o = cC
ap:
	if o == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cF, b+56, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if D != 0 {
		goto ar
	}
	d = 170
	goto a
ac:
	ce = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	e = ce
	goto ad
d:
	if n != 0 {
		i = n
		goto x
	}
	s = 168
	t = e
	goto k
as:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM != 0 {
		goto at
	}
	aP = aO
au:
	cp = m.Env.PyLong_FromLong(m, aP+1)
	a = m.M
	n = cp
	goto d
ae:
	cm = m.G35
	if aK != cm {
		goto av
	}
	cM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cn = m.Env.PyFloat_FromDouble(m, base.F64_add(cM, float64(1)))
	a = m.M
	n = cn
	goto d
af:
	aM = R & 2
	aN = int32(uint32(R) >> 3)
	if aN == 1 {
		goto as
	}
	if aN != 2 {
		goto aw
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bA = cK<<30 | cL
	if aM != 0 {
		goto ax
	}
	bB = bA
ay:
	ch = m.Env.PyLong_FromLongLong(m, bB+1)
	a = m.M
	n = ch
	goto d
aw:
	ci = m.G36
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, e, l)
	a = m.M
	n = cl
	goto d
ax:
	bB = 0 - bA
	goto ay
av:
	co = m.Env.PyNumber_InPlaceAdd(m, e, l)
	a = m.M
	n = co
	goto d
at:
	aP = 0 - aO
	goto au
ag:
	ct = m.Env.PyObject_SetAttr(m, c, aS, i)
	a = m.M
	aU = ct
	goto ah
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= 1073741823 {
		goto az
	}
	d = 170
	goto a
ai:
	if 1073741823 < B {
		d = aJ
		goto a
	}
	bj = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	bk = 168
	if bj == 0 {
		u = bk
		v = i
		goto c
	}
	d = bk
	goto a
aj:
	cx = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	g = cx
	goto ak
ao:
	cD = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	o = cD
	goto ap
ar:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		p = bg
		goto o
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	p = bi
	goto o
az:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 170
	if bm != 0 {
		d = bn
		goto a
	}
	u = bn
	v = c
	goto c
}
func Fn11217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bS, b, bT, J, K, ag, bU, bV, o, w, bW, bX, bY, x, ah int32
	var g, L, f, i, bZ, N, p, b0, ai, O, aj, P, ak, b1, j, c int32
	var d, b2, al, b3, am, b4, b5, h, an, ao, ap, b6, b7, e, aq, Q int32
	var ar, as, at, au, av, aw, b8, b9, ca, cb, ax, ay, az, cc, cd, y int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, u, aM, z int32
	var aN, aO, aP, A, aQ, aR, aS, B, ce, q, l, cf, aT, cg, ch, ci int32
	var cj, ck, R, aU, aV, S, cl, aW, T, aX, cm, cn, U, co, V, aY int32
	var cp, r, n, cq, aZ, cr, cs, ct, cu, cv, W, a0, a1, X, cw, a2 int32
	var Y, a3, cx, cy, Z, a4, aa, a5, a6, ab, a7, a8, a9, C, ba, bb int32
	var ac, bc, D, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, E, bn, bo int32
	var bp, bq, br, bs, bt, s, t, bu, bv, F, bw, bx, by, ad, bz, bA int32
	var ae, bB, bC, bD, G, bE, bF, bG, H, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, I, cz, cA, cB, bR, v int32
	var cC int64
	_, _ = bY, cB
	af = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bT = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	if l3 == af {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 67331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125401
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, I+124823, b)
	a = m.M
b:
	bR = m.G1
	Fn11032(m, bR+67285, 130, bR+933)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
R:
	if o == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	f = L
a:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = bZ
S:
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if p == 0 {
		goto T
	}
	b0 = m.G5
	if p != b0 {
		goto U
	}
T:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ai != 0 {
		N = ai
		goto S
	}
	O = 0
	j = O
	c = O
	d = O
V:
	b2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[152])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if am == 0 {
		goto W
	}
	b4 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	h = b4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	an = 133
	if h == 0 {
		k = f
		u = an
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + 1
Y:
	ap = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = m.Env.PyObject_VectorcallMethod(m, b7, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq < 1073741824 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
j:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if e == au {
		k = f
		u = an
		goto i
	}
	if f == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b8 = m.G31
	if e == b8 {
		goto D
	}
	b9 = m.G30
	if e == b9 {
		goto D
	}
	ca = m.G5
	if e != ca {
		goto aa
	}
D:
	cb = m.G31
	ay = base.B2i32(e == cb)
ab:
	if ay != 0 {
		goto ac
	}
	ac = e
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+92))
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = j
	if D == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		s = bj
		t = ac
		goto E
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	s = bl
	t = ac
E:
	if t == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		v = s
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		v = s
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		v = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = s
	goto d
B:
	if l2 != 1 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	g = x
	goto h
C:
	bU = m.G1
	bV = Fn11199(m, l3, l1+l2<<2, b+56, b+52, l2, J, bU+67331)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV < 0 {
		goto R
	}
	if l2 != 0 {
		g = o
		goto h
	}
	if o != 0 {
		g = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 67331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, w+124823, b+32)
	a = m.M
	goto b
P:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto C
U:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
ag:
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ah:
	b1 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	j = p
	c = P
	d = b1
	goto V
W:
	b5 = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	h = b5
	goto X
F:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = bO
	goto a
e:
	by = m.G1
	Fn11032(m, by+67285, u, by+933)
	a = m.M
	Fn11033(m, i, b+76, b+68, b+72)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == bD {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = j
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	if H == bH {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d == 0 {
		f = k
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		f = k
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		f = k
		goto a
	}
	bO = k
	goto F
c:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = j
	if E == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bt = m.G1
	Fn11032(m, bt+67285, u, bt+933)
	a = m.M
	s = 0
	t = k
	goto E
i:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == aM {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == aP {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	B = *(*int32)(unsafe.Add(a, uint32(i)+88))
	ce = m.G79
	if B == aS {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ce)))
	if q == l {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if aT&67108864 == 0 {
		goto ai
	}
	cg = Fn11051(m, q, l)
	a = m.M
	U = cg
I:
	if U != 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+88))
	V = co
aj:
	if V == 0 {
		goto c
	}
	aY = V
ak:
	cp = m.G80
	r = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	if r == n {
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	if aZ&67108864 == 0 {
		goto al
	}
	cr = Fn11051(m, r, n)
	a = m.M
	Z = cr
J:
	if Z == 0 {
		goto c
	}
x:
	a4 = m.G1
	Fn11032(m, a4+67285, u, a4+933)
	a = m.M
	Fn11033(m, i, b+72, b+68, b+76)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == a9 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ac = k
	goto ad
Z:
	Q = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	as = Q
an:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
am:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto j
	}
	as = ar
	goto an
M:
	k = e
	u = aL
	goto i
aa:
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ax {
		ay = ax
		goto ab
	}
	aL = 134
	goto M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	y = m.Env.PyObject_VectorcallMethod(m, cd, b+56, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto N
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if y == 0 {
		aL = 136
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto O
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if c == aE {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if d == 0 {
		f = e
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		f = e
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		f = e
		goto a
	}
	bO = e
	goto F
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if -1 < ci {
		goto f
	}
	if -1 < aT {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cj&1073741824 == 0 {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ck&64 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if R == 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aU < 1 {
		aY = B
		goto ak
	}
	aV = aU
	S = R + 16
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if cl == l {
		goto e
	}
	aW = aV + -1
	if aW == 0 {
		V = B
		goto aj
	}
	aV = aW
	S = S + 4
	goto aq
f:
	cn = m.Env.PyErr_GivenExceptionMatches(m, q, l)
	a = m.M
	U = cn
	goto I
ap:
	T = q
ar:
	if T == 0 {
		goto as
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+128))
	if aX == l {
		goto e
	}
	T = aX
	goto ar
as:
	cm = m.G14
	U = base.B2i32(l == cm)
	goto I
al:
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	if -1 < ct {
		goto g
	}
	if -1 < aZ {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if cu&1073741824 == 0 {
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if cv&64 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if W == 0 {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a0 < 1 {
		goto c
	}
	a1 = a0
	X = W + 16
au:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if cw == n {
		goto x
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto c
	}
	a1 = a2
	X = X + 4
	goto au
g:
	cy = m.Env.PyErr_GivenExceptionMatches(m, r, n)
	a = m.M
	Z = cy
	goto J
at:
	Y = r
av:
	if Y == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if a3 != n {
		Y = a3
		goto av
	}
	goto x
aw:
	cx = m.G14
	Z = base.B2i32(n == cx)
	goto J
}
func Fn11756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, ca, b, e, cb, cc, an, cd, ce, cf, ao, cg, T, ch, s, ap int32
	var aq, ci, cj, ck, ar, as, i, cl, at, cm, au, cn, co, j, av, aw int32
	var ax, cp, cq, U, V, ay, az, aA, aB, t, p, aC, aD, W, aE, aF int32
	var aG, aH, aI, u, cr, cs, ct, cu, aJ, cv, aK, X, cw, aL, cx, cy int32
	var f, Y, aM, g, aN, cz, cA, cB, cC, aO, cD, cE, cF, cG, aP, cH int32
	var cI, cJ, cK, Z, aa, cL, cM, cN, cO, cP, cQ, aQ, aR, cR, cS, ab int32
	var ac, aS, aT, aU, aV, q, v, aW, aX, cT, cU, w, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, cV, c, a7, cW, cX, a8, a9, G, ba, cY, bb int32
	var ad, bc, bd, x, cZ, c0, c1, c2, be, bf, c3, c4, c5, H, bg, ae int32
	var bh, af, bi, bj, y, z, bk, bl, h, bm, bn, c6, ag, l, A, bo int32
	var c7, c8, bp, bq, br, bs, bt, B, C, bu, c9, ah, da, D, bv, bw int32
	var db, dc, dd, bx, k, de, df, ai, aj, by, bz, bA, bB, r, E, bC int32
	var bD, dg, bE, bF, bG, bH, bI, bJ, I, bK, bL, bM, bN, bO, dh, bP int32
	var bQ, di, dj, dk, bR, bS, bT, ak, bU, bV, al, bW, bX, bY, bZ, J int32
	var K, F, L, N, b0, b1, O, P, Q, R, b2, b3, n, S, o, b4 int32
	var b5, b6, b7, d, dl, b8, dm, b9 int32
	var dn int64
	_, _, _ = c2, c5, dk
	am = 0
	ca = m.G0
	b = ca - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cb {
	case 0:
		goto N
	case 1:
		goto O
	default:
		b9 = am
	}
P:
	m.G0 = b + 80
	return b9
o:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b9 = dm
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11596(m, l0)
	a = m.M
	goto o
a:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dl == 0 {
		goto b
	}
	b8 = m.G1
	Fn11737(m)
	a = m.M
	Fn11585(m, b8+55395, d, b8+1119)
	a = m.M
	goto b
c:
	if o == 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	d = S
	goto a
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		n = O
		S = Q
		o = R
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		n = O
		S = Q
		o = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = O
	S = Q
	o = R
	goto c
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if K == 0 {
		n = J
		S = L
		o = N
		goto c
	}
	O = J
	P = K
	Q = L
	R = N
	goto p
r:
	J = bW
	K = 0
	F = bX
	L = bY
	N = bZ
	goto h
i:
	bW = g
	bX = f
	bY = aM
	bZ = al
	goto r
d:
	ak = 211
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		d = ak
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		d = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = ak
	goto a
s:
	bT = 0
	bW = bT
	bX = bR
	bY = bS
	bZ = bT
	goto r
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G21
	if a7 == cW {
		goto Q
	}
	cX = m.G20
	if a7 != cX {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 != 2 {
		x = a8
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		bb = a9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cY
S:
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bc <= 1073741823 {
		af = ad
		bi = bc
		bj = G
		goto u
	}
	y = ad
	z = G
v:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		B = y
		C = z
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl == 0 {
		br = c
		bs = y
		bt = z
		goto w
	}
	B = y
	C = z
e:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = C
	bu = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[156])))
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[163])))
	da = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ah, da)
	a = m.M
	if D == 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		k = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
	k = D
x:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G43
	if de == df {
		goto U
	}
	r = 0
	E = k
	bC = -2147483645
	bD = b + 48 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	dg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dn = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(dn, int64(32))
	bE = 0
	bF = Fn11582(m, E, bD, bC, bE)
	a = m.M
	if r == bE {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	if bF != 0 {
		goto W
	}
	d = 215
	goto a
l:
	cl = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[158])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if au == 0 {
		goto X
	}
	cn = m.T0[au].(func(*base.Module, int32, int32) int32)(m, i, at)
	a = m.M
	j = cn
Y:
	if j != 0 {
		goto Z
	}
	av = 0
	O = av
	P = i
	Q = 208
	R = av
	goto p
O:
	if l2 != 0 {
		goto aa
	}
	d = 211
	goto a
N:
	cc = m.G5
	if l2 == cc {
		goto ab
	}
	an = 206
	if l2 == 0 {
		d = an
		goto a
	}
	cd = m.G1
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.Env.PyErr_SetString(m, cf, cd+79133)
	a = m.M
	d = an
	goto a
ab:
	ao = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[156])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[157])))
	ch = *(*int32)(unsafe.Add(a, uint32(T)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cg, T, ch)
	a = m.M
	if s == 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		i = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	i = s
	goto l
ac:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto z
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aq, cj)
	a = m.M
	if ck != 0 {
		goto ad
	}
	d = 208
	goto a
z:
	ar = Fn11588(m, T)
	a = m.M
	if ar != 0 {
		i = ar
		goto l
	}
	d = 208
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aa:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < as {
		c = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 1
	c = l2
	goto j
X:
	co = m.Env.PyObject_GetAttr(m, i, at)
	a = m.M
	j = co
	goto Y
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = m.G43
	if cp == cq {
		goto ae
	}
	t = j
	p = 0
	aC = -2147483648
	aD = b + 52
af:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aE = Fn11582(m, t, aD, aC, W)
	a = m.M
	if p == W {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if aE != 0 {
		goto ag
	}
	d = 208
	goto a
ae:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ah:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	t = U
	p = V
	aC = 1
	aD = b + 48
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	u = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	aJ = Fn11579(m, u+866136, 0, cr, e, cs, ct, cu)
	a = m.M
	if aJ == 0 {
		d = 209
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aJ
	cv = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[162])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aL == 0 {
		goto aj
	}
	cx = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, X, aK)
	a = m.M
	f = cx
ak:
	Y = 211
	if f == 0 {
		d = Y
		goto a
	}
	aM = 213
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		bR = f
		bS = aM
		goto s
	}
	aN = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[164])))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = m.Env.PyDict_SetItem(m, g, cA, cB)
	a = m.M
	if cC < aN {
		al = aN
		goto i
	}
	aO = 0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[165])))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cG = m.Env.PyDict_SetItem(m, g, cE, cF)
	a = m.M
	if cG < aO {
		al = aO
		goto i
	}
	aP = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[166])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cK = m.Env.PyDict_SetItem(m, g, cI, cJ)
	a = m.M
	if cK < aP {
		al = aP
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	cM = m.G28
	if aa == cM {
		goto D
	}
	if cL&536870912 != 0 {
		goto D
	}
	cN = m.G28
	cO = m.Env.PyType_IsSubtype(m, aa, cN)
	a = m.M
	if cO == 0 {
		goto al
	}
D:
	cP = Fn11757(m, g, Z)
	a = m.M
	aQ = cP
am:
	aR = 0
	if aR <= aQ {
		goto an
	}
	J = aR
	K = g
	F = f
	L = 214
	N = 0
	goto h
aj:
	cy = m.Env.PyObject_GetAttr(m, X, aK)
	a = m.M
	f = cy
	goto ak
al:
	cQ = Fn11758(m, g, Z)
	a = m.M
	aQ = cQ
	goto am
an:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cS = m.G43
	if cR == cS {
		goto ao
	}
	q = 0
	v = f
	aW = b + 52
	aX = -2147483646
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	cT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	w = m.Env.PyObject_VectorcallDict(m, v, aW, aX, g)
	a = m.M
	if q == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if w == 0 {
		d = Y
		goto a
	}
	a4 = Fn11736(m, l0, w, b+76)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if a4 == 1 {
		goto aq
	}
	if a4 != 0 {
		d = Y
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = cV
	goto j
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	q = ac
	v = ab
	aW = b + 48
	aX = 3
	goto ap
aq:
	Fn11606(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
I:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	dh = Fn11754(m)
	a = m.M
	if dh != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if l != 0 {
		goto au
	}
	bQ = 30796
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bP+60307, b+32)
	a = m.M
at:
	if l != 0 {
		bR = l
		bS = 211
		goto s
	}
	d = 211
	goto a
w:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	B = bs
	C = bt
	goto e
R:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	l = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l != 0 {
		goto aw
	}
	bM = 0
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(af))) = bi + 1
	y = af
	z = bj
	goto v
ax:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= bh {
		y = ae
		z = H
		goto v
	}
	af = ae
	bi = bh
	bj = H
	goto u
t:
	if x < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+124907, b)
	a = m.M
	goto d
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto ax
	}
	x = bd
	goto t
az:
	if x < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	be = m.G1
	if x == 1 {
		goto aA
	}
	bf = 30796
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + bf
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, be+60307, b+16)
	a = m.M
	goto d
aA:
	bf = 125401
	goto aB
aw:
	A = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A == 0 {
		bM = 1
		goto I
	}
	bo = 0
	c7 = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c8 = Fn11753(m, c7, 2)
	a = m.M
	if !(bo <= c8) {
		J = bo
		K = A
		F = l
		L = 211
		N = h
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		B = A
		C = l
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		B = A
		C = l
		goto e
	}
	br = h
	bs = A
	bt = l
	goto w
T:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto L
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bw, dc)
	a = m.M
	if dd != 0 {
		goto aC
	}
	d = 215
	goto a
L:
	bx = Fn11588(m, ah)
	a = m.M
	if bx != 0 {
		k = bx
		goto x
	}
	d = 215
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
U:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + 1
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	r = aj
	E = ai
	bC = 4
	bD = b + 48
	goto V
W:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	if I == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
au:
	bQ = 125401
	goto av
}
func Fn12214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, ak, bN, C, al, P, am, Q, an, R, bO, bP, S, ao, T int32
	var ap, D, bQ, bR, bS, U, bT, bU, aq, V, W, ar, bV, as, at, X int32
	var o, p, bW, bX, bY, bZ, au, av, E, Y, Z, aw, b0, ax, ay, q int32
	var b1, b2, az, aA, aB, aC, aD, c, aE, aF, aG, b3, aa, b4, t, aH int32
	var aI, b5, b6, b7, aJ, h, b8, aK, b9, aL, ca, cb, j, F, aM, cc int32
	var cd, ab, ac, aN, aO, aP, aQ, r, aR, u, aS, ce, aT, f, aU, aV int32
	var aW, aX, cf, cg, ch, ci, aY, aZ, a0, a1, ad, cj, ck, G, cl, cm int32
	var v, ae, a2, a3, a4, cn, af, co, w, a5, a6, cp, cq, cr, a7, a8 int32
	var a9, ba, bb, bc, i, cs, bd, ct, be, cu, cv, g, H, bf, bg, bh int32
	var cw, cx, bi, bj, ag, bk, bl, bm, x, cy, cz, cA, cB, y, s, bn int32
	var cC, cD, I, bo, bp, bq, br, ah, bs, cE, bt, bu, ai, aj, l, bv int32
	var bw, z, bx, by, d, e, bz, n, k, bA, bB, J, bC, bD, K, bE int32
	var bF, A, L, cF, cG, cH, N, bG, bH, O, bI, bJ, bK, B int32
	var cI, bL int64
	_, _, _ = bS, b1, cH
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto p
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto q
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 83362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30796
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+124823, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bK = m.G1
	Fn11952(m, bK+83348, 1019, bK+1743)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 83362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30796
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, L+124823, b+32)
	a = m.M
	goto d
I:
	A = o + 2
	goto c
J:
	A = o + 3
	goto c
g:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[169])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[170])))
	if aw < 1 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b0 != 20 {
		goto r
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[170]))) = ay
	q = *(*int32)(unsafe.Add(a, uint32(ax+1003508+ay<<2)+2564))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(q))) = bL
	b1 = m.Env.PyObject_Init(m, q, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
M:
	aG = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[171])))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[172])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b3, aa, b4)
	a = m.M
	if t == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		h = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
	h = t
s:
	b8 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[173])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aL == 0 {
		goto O
	}
	ca = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, h, aK)
	a = m.M
	j = ca
P:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto t
	}
	aM = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G43
	if cc == cd {
		goto R
	}
	r = 0
	aR = b + 60
	u = j
	aS = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	aT = 0
	f = Fn11940(m, u, aR, aS, aT)
	a = m.M
	if r == aT {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if f != 0 {
		goto T
	}
	d = c
	e = 1024
a:
	bz = m.G1
	Fn11952(m, bz+83348, e, bz+1743)
	a = m.M
	n = d
	k = 0
h:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		B = k
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		B = k
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		B = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = k
	goto f
w:
	aq = (2 - l2) & 3
	if aq == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 72 + l2<<2
	ar = aq
V:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if bV == 0 {
		A = V
		goto c
	}
	as = V + 1
	at = ar + -1
	if at != 0 {
		V = as
		W = W + 4
		ar = at
		goto V
	}
	X = as
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = X
	p = b + 72 + X<<2
W:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if bW == 0 {
		A = o
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bX != 0 {
		goto X
	}
	A = o + 1
	goto c
F:
	U = 0
	bT = m.G1
	bU = Fn12121(m, l3, al, b+56, U, b+72, l2, C, bT+83362, U)
	a = m.M
	if bU < U {
		goto d
	}
	goto w
p:
	if l2 != 2 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = 0
	bO = m.G1
	bP = Fn12121(m, l3, al, b+56, R, b+72, l2, C, bO+83362, R)
	a = m.M
	if bP < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
X:
	bY = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bY == 0 {
		goto I
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bZ == 0 {
		goto J
	}
	au = o + 4
	if au != 2 {
		o = au
		p = p + 16
		goto W
	}
	goto g
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+152))
	az = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if az != 0 {
		c = az
		goto K
	}
	aA = 1019
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		d = aB
		e = aA
		goto a
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	d = aD
	e = aA
	goto a
N:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	b5 = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aI, b6)
	a = m.M
	if b7 != 0 {
		goto ac
	}
	d = c
	e = 1024
	goto a
x:
	aJ = Fn11955(m, aa)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto s
	}
	d = c
	e = 1024
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
O:
	cb = m.Env.PyObject_GetAttr(m, h, aK)
	a = m.M
	j = cb
	goto P
l:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		n = c
		k = z
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		n = c
		k = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = c
	k = z
	goto h
ad:
	bw = m.G1
	Fn11952(m, bw+83348, 1038, bw+1743)
	a = m.M
	z = 0
	goto l
b:
	bv = m.G1
	Fn11952(m, bv+83348, l, bv+1743)
	a = m.M
	n = c
	k = 0
	goto h
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aj
	goto b
n:
	cs = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[174])))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if be == 0 {
		goto ae
	}
	cu = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	g = cu
af:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < H {
		goto y
	}
	bf = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
ah:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bi = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483647), bh)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto o
	}
	ag = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		bl = ag
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk
ai:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if bi != 0 {
		goto aj
	}
	d = c
	e = 1026
	goto a
Q:
	if F <= 1073741823 {
		goto ak
	}
	l = 1024
	goto b
R:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	r = ac
	aR = b + 56
	u = ab
	aS = 2
	goto S
T:
	cf = m.G31
	if f == cf {
		goto A
	}
	cg = m.G30
	if f == cg {
		goto A
	}
	ch = m.G5
	if f != ch {
		goto an
	}
A:
	ci = m.G31
	aZ = base.B2i32(f == ci)
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aZ != 0 {
		goto ap
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	G = 1025
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	v = Fn11940(m, cm, b+60, -2147483647, ad)
	a = m.M
	if v == ad {
		d = c
		e = G
		goto a
	}
	ae = 0
	Fn11986(m, v, ae, ae, ae)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		d = c
		e = G
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		d = c
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	e = G
	goto a
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 <= 1073741823 {
		goto ar
	}
	l = 1024
	goto b
an:
	aY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aY < 0 {
		goto aq
	}
	aZ = aY
	goto ao
ap:
	a4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[171])))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[177])))
	co = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cn, af, co)
	a = m.M
	if w == 0 {
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		i = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
	i = w
	goto n
as:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cp = m.G11
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, a6, cq)
	a = m.M
	if cr != 0 {
		goto at
	}
	d = c
	e = 1026
	goto a
C:
	a7 = Fn11955(m, af)
	a = m.M
	if a7 != 0 {
		i = a7
		goto n
	}
	d = c
	e = 1026
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ar:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	ba = 1024
	if a9 == 0 {
		ai = f
		aj = ba
		goto m
	}
	l = ba
	goto b
ak:
	bb = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	bc = 1024
	if bb != 0 {
		l = bc
		goto b
	}
	ai = h
	aj = bc
	goto m
ae:
	cv = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	g = cv
	goto af
ag:
	if H <= 1073741823 {
		goto au
	}
	l = 1026
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	x = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	y = Fn11941(m, x+874868, 0, cy, c, cz, cA, cB)
	a = m.M
	if y == 0 {
		d = c
		e = 1028
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	I = m.Env.PyObject_VectorcallMethod(m, cD, b+56, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if I == 0 {
		goto ad
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		z = ah
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = cE
	goto l
au:
	bt = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 1026
	if bt != 0 {
		l = bu
		goto b
	}
	ai = i
	aj = bu
	goto m
}
func Fn12465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bP, b, bQ, ac, ad, at, bR, bS, s, K, bT, bU, bV, L, au int32
	var d, f, bW, ae, av, bX, bY, aw, bZ, b0, ax, b1, ay, b2, N, b3 int32
	var b4, b5, az, aA, b6, t, aB, b7, af, b8, A, aC, aD, b9, ca, cb int32
	var aE, k, cc, aF, cd, aG, ce, cf, w, aH, aI, aJ, aK, aL, aM, cg int32
	var aN, ch, aO, ci, cj, x, ag, O, aP, aQ, ck, cl, aR, cm, aS, cn int32
	var co, y, ah, cp, aT, P, ai, cq, cr, cs, aU, aV, ct, cu, aj, aW int32
	var aX, aY, ak, al, aZ, a0, a1, c, am, cv, a2, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, Q, a3, u, cH, cI, l, a4, a5, a6, R int32
	var a7, cJ, cK, an, a8, a9, g, cL, cM, h, cN, ba, cO, bb, cP, cQ int32
	var n, cR, bc, cS, bd, cT, cU, e, be, bf, bg, bh, ao, cV, bi, bj int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, S, c7, ap, T, bk int32
	var i, c8, c9, da, j, bl, aq, db, dc, dd, bm, de, df, bn, bo, bp int32
	var bq, br, U, bs, bt, bu, bv, V, W, X, bw, bx, by, ar, B, z int32
	var v, C, D, E, bz, bA, bB, bC, F, G, H, I, bD, bE, Y, Z int32
	var aa, bF, o, p, q, bG, bH, bI, bJ, bK, bL, r, ab, bM, bN, bO int32
	var J int32
	var dg int64
	_, _ = bV, b5
	as = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bQ = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 125401
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, N+124823, b)
	a = m.M
a:
	bO = m.G1
	Fn12351(m, bO+106589, 76, bO+847)
	a = m.M
	J = 0
d:
	m.G0 = b + 96
	return J
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		J = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		J = r
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		J = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	J = r
	goto d
c:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if q == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if o == 0 {
		r = p
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		r = p
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		r = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = p
	goto b
e:
	bF = m.G1
	Fn12351(m, bF+106589, Z, bF+847)
	a = m.M
	o = Y
	p = 0
	q = aa
	goto c
j:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		Y = G
		Z = H
		aa = I
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		Y = G
		Z = H
		aa = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	Y = G
	Z = H
	aa = I
	goto e
f:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if v == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if B == 0 {
		Y = C
		Z = D
		aa = E
		goto e
	}
	F = B
	G = C
	H = D
	I = E
	goto j
t:
	ar = 0
	B = ar
	z = t
	v = bx
	C = ar
	D = by
	E = ar
	goto f
u:
	bx = 0
	by = 78
	goto t
g:
	bw = m.G1
	Fn12351(m, bw+106589, W, bw+847)
	a = m.M
	o = V
	p = 0
	q = X
	goto c
h:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[188])))
	h = m.Env.PyUnicode_Join(m, cM, f)
	a = m.M
	if h != 0 {
		goto N
	}
	V = 0
	W = 81
	X = g
	goto g
l:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[195])))
	l = m.Env.PyUnicode_Concat(m, cI, u)
	a = m.M
	if l != 0 {
		goto O
	}
	F = u
	G = 0
	H = 80
	I = c
	goto j
P:
	a3 = m.G1
	Fn12351(m, a3+106589, 77, a3+847)
	a = m.M
	r = 0
	goto b
v:
	if t != 0 {
		goto Q
	}
	aY = 78
R:
	ak = 0
	al = aY
w:
	V = ak
	W = al
	X = 0
	goto g
S:
	b6 = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	t = b6
	goto v
T:
	if s == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
m:
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f == 0 {
		goto P
	}
	bW = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[183])))
	av = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < av {
		aw = ae
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = av + 1
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[183])))
	aw = bY
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	b0 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[184])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if ay == 0 {
		goto S
	}
	b2 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	t = b2
	goto v
p:
	if l2 != 1 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	d = L
	goto m
q:
	bR = m.G1
	bS = Fn12446(m, l3, l1+l2<<2, b+64, b+60, l2, ac, bR+108023)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bS < 0 {
		goto T
	}
	if l2 != 0 {
		d = s
		goto m
	}
	if s != 0 {
		d = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 125401
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+124823, b+32)
	a = m.M
	goto a
L:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto q
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G17
	if am != cv {
		goto X
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		u = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	u = c
	goto l
Y:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		c = aZ
		goto n
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	c = a1
	goto n
Q:
	aB = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[185])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[186])))
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b7, af, b8)
	a = m.M
	if A == 0 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		k = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	k = A
x:
	cc = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[187])))
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aG == 0 {
		goto aa
	}
	ce = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, k, aF)
	a = m.M
	w = ce
ab:
	if w != 0 {
		goto ac
	}
	bx = k
	by = 78
	goto t
Z:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	b9 = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aD, ca)
	a = m.M
	if cb == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aE = Fn12354(m, af)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = aE
	goto x
aa:
	cf = m.Env.PyObject_GetAttr(m, k, aF)
	a = m.M
	w = cf
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if t != w {
		g = 0
		goto h
	}
	cg = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[196])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aO == 0 {
		goto ae
	}
	ci = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	x = ci
af:
	ag = 79
	O = 0
	if x == O {
		ak = O
		al = ag
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ck = m.G5
	if x == ck {
		goto Y
	}
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[196])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto ag
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aR)
	a = m.M
	y = cn
ah:
	if y == 0 {
		ak = O
		al = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	aT = b + 68
	P = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[198])))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199])))
	if ai != cq {
		goto ai
	}
	aU = 24
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(P+aU)))
	if aV == 0 {
		goto C
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, aT, -2147483646, 0)
	a = m.M
	aj = ct
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if aj != 0 {
		c = aj
		goto n
	}
	aY = ag
	goto R
ae:
	cj = m.Env.PyObject_GetAttr(m, d, aN)
	a = m.M
	x = cj
	goto af
ag:
	co = m.Env.PyObject_GetAttr(m, d, aR)
	a = m.M
	y = co
	goto ah
C:
	cu = m.Env.PyObject_VectorcallDict(m, P, aT, int32(-2147483646), int32(0))
	a = m.M
	aj = cu
	goto ak
ai:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+85)))
	if cr&8 == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aU = cs
	goto aj
X:
	cw = m.G36
	if am != cw {
		goto al
	}
	cx = m.G36
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cz
E:
	if Q != 0 {
		u = Q
		goto l
	}
	V = O
	W = 80
	X = c
	goto g
al:
	cA = m.G35
	if am == cA {
		cB = m.G35
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cD
		goto E
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[190])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	Q = cG
	goto E
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 <= R {
		goto G
	}
	if R <= a6>>1 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a7 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+R<<2))) = l
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		g = c
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		g = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = c
	goto h
G:
	cK = m.Env.PyList_Append(m, f, l)
	a = m.M
	if cK != -1 {
		goto an
	}
	an = 0
	B = an
	z = l
	v = an
	C = an
	D = 80
	E = c
	goto f
N:
	cN = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[184])))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bb == 0 {
		goto ao
	}
	cP = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	n = cP
ap:
	if n != 0 {
		goto aq
	}
	V = h
	W = 82
	X = g
	goto g
ao:
	cQ = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	n = cQ
	goto ap
aq:
	cR = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[189])))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bd == 0 {
		goto ar
	}
	cT = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, n, bc)
	a = m.M
	e = cT
as:
	be = 82
	bf = 0
	if e != 0 {
		goto at
	}
	B = 0
	z = n
	v = bf
	C = h
	D = be
	E = g
	goto f
ar:
	cU = m.Env.PyObject_GetAttr(m, n, bc)
	a = m.M
	e = cU
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G17
	if ao != cV {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= 1073741823 {
		goto av
	}
	i = e
o:
	c8 = m.G5
	if h != c8 {
		j = h
		goto aw
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[191])))
	j = da
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
ax:
	aq = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	de = *(*int32)(unsafe.Add(a, uint32(i)+8))
	df = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = Fn12453(m, b+64, 5, de+df+12, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(br<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(br)>>(uint(bp)%32))&bq))
	a = m.M
	if U == 0 {
		B = j
		z = i
		v = bf
		C = h
		D = be
		E = g
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		o = h
		p = U
		q = g
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		o = h
		p = U
		q = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = h
	p = U
	q = g
	goto c
J:
	if 1073741823 < ap {
		i = T
		goto o
	}
	bk = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		i = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = T
	goto o
au:
	cW = m.G36
	if ao != cW {
		goto ay
	}
	cX = m.G36
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = cZ
K:
	if S != 0 {
		goto az
	}
	F = e
	G = h
	H = 82
	I = g
	goto j
av:
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	ap = bj
	T = e
	goto J
ay:
	c0 = m.G35
	if ao == c0 {
		c1 = m.G35
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = c3
		goto K
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[190])))
	c6 = m.Env.PyObject_Format(m, e, c5)
	a = m.M
	S = c6
	goto K
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = c7
	T = S
	goto J
}
func Fn12475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bt, b, bu, D, E, R, bv, bw, k, u, bx, by, bz, v, S int32
	var d, T, bA, F, bB, p, U, w, bC, bD, bE, V, W, X, bF, bG int32
	var bH, Y, h, bI, Z, bJ, aa, bK, bL, j, x, ab, bM, bN, G, H int32
	var ac, ad, ae, af, n, q, ag, ah, ai, i, aj, ak, al, am, an, bO int32
	var I, bP, r, ao, ap, bQ, bR, bS, aq, f, bT, ar, as, bU, bV, c int32
	var at, au, av, bW, y, bX, bY, bZ, aw, b0, ax, ay, b1, b2, b3, b4 int32
	var az, aA, b5, aB, aC, b6, aD, b7, aE, b8, aF, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, J, cj, aG, ck, aH, aI, aJ, cl, aK, aL, cm int32
	var cn, aM, co, aN, aO, cp, cq, aP, cr, aQ, aR, cs, ct, aS, aT, cu int32
	var aU, cv, aV, cw, aW, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, e int32
	var cH, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, z, K, A, a7, g int32
	var cI, cJ, L, N, a8, a9, ba, bb, bc, s, o, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, B, bm, bn, l, C, bo, bp, bq, t int32
	var cK int64
	var cL, cM, br, O, cN, bs, P, cO float64
	_, _, _, _ = bz, bE, ch, cF
	Q = 0
	bt = m.G0
	b = bt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	bu = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	if l3 == Q {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 6279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, w+124823, b+32)
	a = m.M
d:
	bq = m.G1
	Fn12351(m, bq+6262, 144, bq+847)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		t = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		t = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		t = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = l
	goto f
v:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		l = B
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		l = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = B
	goto g
c:
	bl = m.G1
	Fn12351(m, bl+6262, 161, bl+847)
	a = m.M
	B = 0
	goto v
b:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = m.G43
	if cI == cJ {
		goto L
	}
	bc = b + 92
	s = f
	o = 0
	bd = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	be = Fn12350(m, s, bc, bd)
	a = m.M
	if o == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if be != 0 {
		B = be
		goto v
	}
	goto c
y:
	if 1073741823 < K {
		g = A
		goto b
	}
	a7 = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = A
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	K = z
	A = c
	goto y
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if c == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
A:
	l = 0
	goto g
l:
	a2 = m.G1
	Fn12351(m, a2+6262, 160, a2+847)
	a = m.M
	goto A
m:
	bI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[202])))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aa == 0 {
		goto N
	}
	bK = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, h, Z)
	a = m.M
	j = bK
O:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto P
	}
	if 1073741823 < x {
		goto B
	}
	ab = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = m.G43
	if bM == bN {
		goto Q
	}
	n = 0
	q = j
	ag = b + 92
	ah = -2147483648
R:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	i = Fn12350(m, q, ag, ah)
	a = m.M
	if n == ai {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto C
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if i == 0 {
		goto l
	}
	an = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[185])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[203])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bO, I, bP)
	a = m.M
	if r == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		f = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	f = r
D:
	bT = m.G5
	if d == bT {
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
U:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bV, b+88, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto E
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if c == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G35
	if av != bW {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G35
	if y != bX {
		goto W
	}
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bY = m.Env.PyFloat_FromDouble(m, base.F64_add(cL, cM))
	a = m.M
	e = bY
a:
	if e == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	K = cH
	A = e
	goto y
X:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Y
	}
	bF = m.G11
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, X, bG)
	a = m.M
	if bH == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	Y = Fn12354(m, F)
	a = m.M
	if Y == 0 {
		goto l
	}
	h = Y
	goto m
Z:
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
o:
	T = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[185])))
	F = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[201])))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, F, bB)
	a = m.M
	if p == 0 {
		goto X
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		h = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	h = p
	goto m
t:
	if l2 != 1 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	d = v
	goto o
u:
	bv = m.G1
	bw = Fn12446(m, l3, l1+l2<<2, b+88, b+84, l2, D, bv+6279)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bw < 0 {
		goto Z
	}
	if l2 != 0 {
		d = k
		goto o
	}
	if k != 0 {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 6279
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 125401
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, u+124823, b+64)
	a = m.M
	goto d
J:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto u
N:
	bL = m.Env.PyObject_GetAttr(m, h, Z)
	a = m.M
	j = bL
	goto O
P:
	if 1073741823 < x {
		goto F
	}
	a0 = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	a1 = m.G1
	Fn12351(m, a1+6262, 160, a1+847)
	a = m.M
	goto A
Q:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto G
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	n = H
	q = G
	ag = b + 88
	ah = 1
	goto R
S:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ae
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ap, bR)
	a = m.M
	if bS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aq = Fn12354(m, I)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto D
T:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		g = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	g = aZ
	goto b
V:
	ci = m.G36
	if av != ci {
		goto af
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = m.G36
	if J != cj {
		goto ag
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aG) {
		goto ah
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = ck * (1 - aG&3)
	if aH != 0 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI <= 1073741823 {
		goto aj
	}
	e = d
	goto a
W:
	bZ = m.G36
	if y != bZ {
		goto ak
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aw) {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = b0 * (1 - aw&3)
	if ax != 0 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto an
	}
	g = c
	goto b
ak:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if b3&1 == 0 {
		goto p
	}
	b4 = m.G35
	az = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	if az == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto p
	}
	b5 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	e = b5
	goto a
q:
	cN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b2 = m.Env.PyFloat_FromDouble(m, base.F64_add(O, cN))
	a = m.M
	e = b2
	goto a
al:
	br = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(br, float64(-1)) != 0 {
		O = br
		goto q
	}
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 != 0 {
		goto e
	}
	O = float64(-1)
	goto q
am:
	O = base.F64_convert_i32_s(ax)
	goto q
an:
	z = ay + 1
	goto k
p:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if aB == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto h
	}
	b6 = m.G41
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b6 != aD {
		e = aD
		goto a
	}
	b7 = m.G41
	aE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aE {
		goto h
	}
	b8 = m.G41
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = aF
	if aF != 0 {
		goto h
	}
	b9 = m.G41
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ce+125184, b)
	a = m.M
	goto e
af:
	cG = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	e = cG
	goto a
r:
	aS = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aS == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto i
	}
	cu = m.G41
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cu != aU {
		e = aU
		goto a
	}
	cv = m.G41
	aV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aV {
		goto i
	}
	cw = m.G41
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aW
	if aW != 0 {
		goto i
	}
	cx = m.G41
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, cC+125184, b+16)
	a = m.M
	goto e
ag:
	cq = m.G35
	if J != cq {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aP) {
		goto ao
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = cr * (1 - aP&3)
	if aQ != 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR <= 1073741823 {
		goto aq
	}
	e = d
	goto a
H:
	co = m.G36
	aN = *(*int32)(unsafe.Add(a, uint32(co)+48))
	if aN == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto r
	}
	cp = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	e = cp
	goto a
ah:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cn&1 == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ar
	}
	g = c
	goto b
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aJ) {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = cl * (1 - aJ&3)
	if aK != 0 {
		goto as
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto at
	}
	g = c
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	e = d
	goto a
as:
	cm = m.Env.PyLong_FromSsize_t(m, aK+aH)
	a = m.M
	e = cm
	goto a
at:
	z = aL + 1
	goto k
ar:
	z = aM + 1
	goto k
s:
	cO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_add(P, cO))
	a = m.M
	e = ct
	goto a
ao:
	bs = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bs, float64(-1)) != 0 {
		P = bs
		goto s
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs != 0 {
		goto e
	}
	P = float64(-1)
	goto s
ap:
	P = base.F64_convert_i32_s(aQ)
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
	e = d
	goto a
L:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	bc = b + 88
	s = L
	o = N
	bd = 2
	goto M
}
func Fn12959(m *base.Module) int32 {
	a := m.M
	var am, b, G, c, y, an, ao, ap, aq, ar, H, h, as, at, au, av int32
	var aw, ax, ay, az, aA, I, e, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, J, z, aQ, aR, aS, aT, aU, K, A, aV int32
	var aW, aX, aY, aZ, L, w, a0, a1, a2, a3, a4, a5, N, f, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, O, q, bg, bh, bi, bj, bk, bl int32
	var bm, P, g, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, Q, r, bx int32
	var by, bz, bA, bB, bC, bD, R, i, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, S, x, bN, bO, bP, bQ, bR, bS, T, n, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, U, j, b1, b2, b3, b4, b5, b6, b7, b8, b9, V, k int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, W, s, cj, ck, cl, cm, cn int32
	var co, cp, X, t, cq, cr, cs, ct, cu, cv, cw, Y, u, cx, cy, cz int32
	var cA, cB, cC, cD, Z, v, cE, cF, cG, cH, cI, cJ, cK, aa, l, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, ab, o, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, ac, p, c2, c3, c4, c5, c6, c7, c8, c9, ad, B, da, db int32
	var dc, dd, ae, C, de, df, dg, dh, di, af, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ag, ah, ai, E int32
	var aj, F, ak, al, D int32
	var dA int64
	am = m.G0
	b = am - 176
	m.G0 = b
	G = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		D = G
		goto b
	}
	y = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	H = Fn12973(m, b+108, b+112, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	I = Fn12973(m, b+104, b+112, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	J = Fn12973(m, b+100, b+112, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	K = Fn12973(m, b+96, b+112, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233]))) = K
	if K == 0 {
		goto a
	}
	A = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	L = Fn12973(m, b+92, b+112, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	N = Fn12973(m, b+88, b+112, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241]))) = N
	if N == 0 {
		goto a
	}
	f = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	O = Fn12973(m, b+84, b+112, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	P = Fn12973(m, b+80, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	Q = Fn12973(m, b+76, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255]))) = Q
	if Q == 0 {
		goto a
	}
	r = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[257])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[258])))
	R = Fn12973(m, b+72, b+112, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	S = Fn12973(m, b+68, b+112, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	T = Fn12973(m, b+64, b+112, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267]))) = T
	if T == 0 {
		goto a
	}
	n = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	U = Fn12973(m, b+60, b+112, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	V = Fn12973(m, b+56, b+112, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278]))) = V
	if V == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281])))
	W = Fn12973(m, b+52, b+112, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282]))) = W
	if W == 0 {
		goto a
	}
	s = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[285])))
	X = Fn12973(m, b+48, b+112, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[286]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288])))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[289])))
	Y = Fn12973(m, b+44, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[290]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[292])))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[293])))
	Z = Fn12973(m, b+40, b+112, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[294]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[296])))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[297])))
	aa = Fn12973(m, b+36, b+112, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298]))) = aa
	if aa == 0 {
		goto a
	}
	l = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	ab = Fn12973(m, b+32, b+112, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[306]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	ac = Fn12973(m, b+28, b+112, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310]))) = ac
	if ac == 0 {
		goto a
	}
	p = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	ad = Fn12973(m, b+24, b+112, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[317]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	dA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(dA, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[319])))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[320])))
	ae = Fn12973(m, b+20, b+112, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[321]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[324])))
	af = Fn12973(m, b+16, b+112, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[325]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	ag = Fn12973(m, b+12, b+112, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[341]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		D = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	E = 0
	if ai == E {
		al = E
		goto c
	}
	D = E
b:
	m.G0 = b + 176
	return D
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		D = G
		goto b
	}
	F = -1
	ak = aj + F
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		D = F
		goto b
	}
	al = F
	goto c
}
