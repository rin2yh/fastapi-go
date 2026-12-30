//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p91"
	"unsafe"
)

func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 90906
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	b6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aA = y + 5792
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
	b9 = m.Env.PyErr_Format(m, b8, y+98279, b)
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
	Fn393(m, bW+90887, 1290, bW+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 90906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 24710
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+98279, b+32)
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
	c = Fn404(m, A, aL, aM)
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
	Fn393(m, bG+90887, h, bG+1936)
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
	bZ = Fn529(m, l3, l1+l2<<2, b+64, Y, b+80, l2, U, bY+90906, Y)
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
	aA = y + 6863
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
	aG = Fn415(m, ad)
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
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b9, b, aC, ak, al, aD, am, aE, an, aF, ao, ca, cb, cc, cd int32
	var aG, ce, cf, cg, ap, ch, aq, aH, aI, ar, aJ, as, aK, ci, aL, cj int32
	var ck, v, cl, aM, aN, cm, cn, co, d, aO, g, aP, cp, at, cq, w int32
	var aQ, aR, cr, cs, ct, aS, e, cu, cv, Q, x, aT, aU, aV, aW, cw int32
	var cx, aX, cy, au, cz, aY, y, l, aZ, z, a0, a1, f, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, cA, av, cB, A, bb, bc, cC, cD, cE, bd int32
	var c, cF, be, cG, bf, cH, cI, h, bg, cJ, bh, cK, bi, cL, cM, i int32
	var aw, bj, cN, bk, cO, bl, cP, cQ, n, bm, cR, bn, cS, bo, cT, cU int32
	var s, cV, cW, ax, ay, bp, bq, br, bs, t, B, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, az, u, C, D, E, F int32
	var G, H, bI, bJ, aA, R, S, T, U, V, W, bK, bL, I, J, K int32
	var L, N, X, Y, Z, aa, ab, bM, bN, o, p, q, r, bO, bP, bQ int32
	var bR, j, k, bS, ac, O, bT, bU, ad, bV, bW, ae, bX, bY, af, bZ int32
	var b0, b1, ag, cX, cY, cZ, ah, b2, b3, ai, b4, b5, aj, b6, b7, b8 int32
	var P int32
	var c0, c1 int64
	_, _, _ = cl, co, cZ
	aB = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	if l3 == aB {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto h
	}
	if ak == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 43324
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	cl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	aM = v + 5792
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto R
	}
	aN = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, v+98279, b)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	b8 = m.G1
	Fn393(m, b8+43305, 3095, b8+1936)
	a = m.M
	P = 0
d:
	m.G0 = b + 112
	return P
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 43324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 24710
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, ag+98279, b+32)
	a = m.M
	goto h
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
T:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(at)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cp, at, cq)
	a = m.M
	if w == 0 {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		e = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	e = w
v:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G43
	if cu != cv {
		goto V
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
W:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
X:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	cw = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cx = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	if aX == 0 {
		goto Y
	}
	y = x
	l = aX
	aZ = b + 80
	z = Q
	a0 = 2
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
aa:
	f = m.Env.PyObject_Vectorcall(m, z, aZ, a0, l)
	a = m.M
	if y == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if f != 0 {
		goto ab
	}
	j = d
	k = 3097
a:
	bS = m.G1
	Fn393(m, bS+43305, k, bS+1936)
	a = m.M
	ac = j
	O = 0
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto z
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		P = O
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		P = O
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		P = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	P = O
	goto d
q:
	switch l2 + -2 {
	case 0:
		aI = 1
		goto A
	case 1:
		goto ad
	default:
		goto O
	}
r:
	ao = 0
	ca = m.G1
	cb = Fn529(m, l3, l1+l2<<2, b+80, ao, b+64, l2, ak, ca+43324, ao)
	a = m.M
	if cb < ao {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc != 0 {
		goto ae
	}
	cd = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aG {
		goto af
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aG + 1
af:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
ae:
	if 1 < uint32(l2) {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg == 0 {
		b1 = l2
		goto u
	}
	ap = l2 + 1
	if ap == 2 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+ap<<2)))
	if ch == 0 {
		b1 = ap
		goto u
	}
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto s
N:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	goto t
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	if aI == 0 {
		goto b
	}
	ci = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aL {
		goto al
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aL + 1
al:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	goto b
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	aI = 0
	goto A
P:
	aM = v + 6863
	goto Q
R:
	aN = 2
	goto S
U:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto B
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aR, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	j = d
	k = 3097
	goto a
B:
	aS = Fn415(m, at)
	a = m.M
	if aS != 0 {
		e = aS
		goto v
	}
	j = d
	k = 3097
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
n:
	j = f
	k = 3098
	goto a
e:
	if q == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto o
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = o
		k = p
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		j = o
		k = p
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		j = o
		k = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = o
	k = p
	goto a
C:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		o = X
		p = Z
		q = aa
		r = ab
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		o = X
		p = Z
		q = aa
		r = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = X
	p = Z
	q = aa
	r = ab
	goto e
f:
	if J == 0 {
		o = I
		p = K
		q = L
		r = N
		goto e
	}
	X = I
	Y = J
	Z = K
	aa = L
	ab = N
	goto C
D:
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		I = R
		J = S
		K = U
		L = V
		N = W
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		I = R
		J = S
		K = U
		L = V
		N = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	I = R
	J = S
	K = U
	L = V
	N = W
	goto f
ao:
	aA = 0
	R = d
	S = aA
	T = e
	U = 3097
	V = aA
	W = aA
	goto D
g:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if E == 0 {
		I = C
		J = D
		K = F
		L = G
		N = H
		goto f
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	goto D
Y:
	az = 0
	u = x
	C = d
	D = az
	E = Q
	F = 3097
	G = az
	H = az
	goto g
V:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	cz = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[10])))
	if aY == au {
		goto ao
	}
	y = au
	l = aY
	aZ = b + 84
	z = e
	a0 = -2147483647
	goto Z
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	ba = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2])))
	av = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, av, cB)
	a = m.M
	if A == 0 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		c = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	c = A
G:
	cF = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[12])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bf == 0 {
		goto aq
	}
	cH = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	h = cH
ar:
	if h != 0 {
		goto as
	}
	bg = 0
	X = f
	Y = c
	Z = 3098
	aa = bg
	ab = bg
	goto C
ap:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto at
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bc, cD)
	a = m.M
	if cE == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bd = Fn415(m, av)
	a = m.M
	if bd == 0 {
		goto n
	}
	c = bd
	goto G
aq:
	cI = m.Env.PyObject_GetAttr(m, f, be)
	a = m.M
	h = cI
	goto ar
as:
	cJ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[13])))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bi == 0 {
		goto au
	}
	cL = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	i = cL
av:
	aw = 0
	if i != 0 {
		goto aw
	}
	bj = 0
	u = h
	C = f
	D = c
	E = aw
	F = 3098
	G = bj
	H = bj
	goto g
au:
	cM = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	i = cM
	goto av
aw:
	cN = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[14])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bl == 0 {
		goto ax
	}
	cP = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, g, bk)
	a = m.M
	n = cP
ay:
	bm = 3099
	if n != 0 {
		goto az
	}
	u = h
	C = f
	D = c
	E = aw
	F = bm
	G = i
	H = 0
	goto g
ax:
	cQ = m.Env.PyObject_GetAttr(m, g, bk)
	a = m.M
	n = cQ
	goto ay
az:
	cR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[5])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bo == 0 {
		goto aA
	}
	cT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, g, bn)
	a = m.M
	s = cT
aB:
	if s != 0 {
		goto aC
	}
	u = h
	C = f
	D = c
	E = aw
	F = bm
	G = i
	H = n
	goto g
aA:
	cU = m.Env.PyObject_GetAttr(m, g, bn)
	a = m.M
	s = cU
	goto aB
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G43
	if cV == cW {
		goto aD
	}
	t = 0
	B = c
	bt = b + 80 | 4
	bu = -2147483644
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bv = Fn404(m, B, bt, bu)
	a = m.M
	if t == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bv == 0 {
		goto n
	}
	ac = f
	O = bv
	goto ac
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aG:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	t = ay
	B = ax
	bt = b + 80
	bu = 5
	goto aE
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b6, b, b7, ad, ae, ax, af, b8, b9, n, S, ca, cb, cc, T int32
	var ay, e, ag, cd, ce, cf, o, az, U, cg, ch, ci, aA, aB, aC, cj int32
	var aD, ck, d, z, c, A, aE, aF, cl, cm, cn, co, aG, aH, aI, aJ int32
	var aK, g, cp, aL, aM, cq, cr, cs, aN, ct, aO, V, aP, aQ, aR, aS int32
	var aT, aU, aV, cu, cv, cw, cx, cy, aW, ah, aX, cz, cA, p, aY, B int32
	var cB, cC, C, D, aZ, a0, ai, aj, a1, a2, i, q, W, X, E, a3 int32
	var a4, a5, a6, a7, a8, cD, cE, F, G, a9, ba, ak, al, bb, bc, Y int32
	var j, r, Z, bd, be, bf, bg, bh, bi, bj, bk, bl, k, bm, cF, am int32
	var cG, H, bn, bo, cH, cI, cJ, bp, h, cK, bq, cL, br, cM, cN, s int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, cO, cP, cQ, cR int32
	var cS, cT, cU, bE, bF, cV, cW, aa, cX, cY, I, bG, bH, bI, f, bJ int32
	var an, ao, ap, bK, bL, bM, J, x, K, L, N, bN, bO, ab, aq, y int32
	var ar, as, at, O, bP, bQ, bR, bS, au, P, Q, bT, bU, bV, bW, bX int32
	var bY, av, t, u, bZ, b0, v, w, b1, b2, l, ac, b3, b4, b5, R int32
	var cZ int64
	var c0 float64
	_, _, _, _ = cc, ci, cy, cS
	aw = 0
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	b7 = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	if l3 == aw {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 21947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, U+98279, b+32)
	a = m.M
b:
	b5 = m.G1
	Fn393(m, b5+21936, 6371, b5+1936)
	a = m.M
	R = 0
d:
	m.G0 = b + 112
	return R
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		R = l
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b3 {
		R = l
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4
	if b4 != 0 {
		R = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	R = l
	goto d
R:
	aC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[17])))
	aD = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[16])))
	d = Fn390(m, o, ck)
	a = m.M
	if d == aD {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	if z == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	c = Fn390(m, o, cj)
	a = m.M
	if c == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	if A == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cl = m.G31
	if e == cl {
		goto y
	}
	cm = m.G30
	if e == cm {
		goto y
	}
	cn = m.G5
	if e != cn {
		goto S
	}
y:
	co = m.G31
	aH = base.B2i32(e == co)
T:
	if aH != 0 {
		goto U
	}
	aI = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aI != 0 {
		t = c
		u = aI
		goto e
	}
	f = 6386
a:
	bJ = m.G1
	Fn393(m, bJ+21936, f, bJ+1936)
	a = m.M
	t = c
	u = 0
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		v = t
		w = u
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		v = t
		w = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = t
	w = u
i:
	if v == 0 {
		l = w
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		l = w
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		l = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = w
	goto c
V:
	if n == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	ag = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	o = Fn388(m, cf, b+96, 2)
	a = m.M
	if o != 0 {
		goto R
	}
	az = m.G1
	Fn393(m, az+21936, 6384, az+1936)
	a = m.M
	l = 0
	goto c
u:
	if l2 != 1 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	e = T
	goto j
v:
	af = 0
	b8 = m.G1
	b9 = Fn529(m, l3, l1+l2<<2, b+96, af, b+92, l2, ad, b8+21947, af)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b9 < af {
		goto V
	}
	if l2 != 0 {
		e = n
		goto j
	}
	if n != 0 {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 21947
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 98896
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, S+98279, b+64)
	a = m.M
	goto b
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	goto v
z:
	if Q == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if P == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bY = m.G1
	Fn393(m, bY+21936, bT, bY+1936)
	a = m.M
	av = 0
	if d == av {
		v = au
		w = av
		goto i
	}
	t = au
	u = av
	goto e
m:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if y == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	au = aq
	P = ar
	Q = as
	bT = at
	goto z
f:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ab = 0
	if N == ab {
		au = J
		P = ab
		Q = K
		bT = L
		goto z
	}
	aq = J
	y = ab
	ar = ab
	as = K
	at = L
	O = N
	goto m
C:
	J = bK
	x = bL
	K = 0
	L = bM
	N = aD
	goto f
w:
	bK = 0
	bL = o
	bM = 6384
	goto C
o:
	aq = c
	y = an
	ar = 0
	as = ao
	at = ap
	O = d
	goto m
D:
	bK = c
	bL = k
	bM = 6389
	goto C
S:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto T
	}
	f = 6385
	goto a
U:
	aJ = 6387
	aK = 1
	g = Fn543(m, e, -1, aK)
	a = m.M
	if g == 0 {
		f = aJ
		goto a
	}
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[19])))
	if g == aL {
		V = aK
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G36
	if aM != cq {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = cr & 1
p:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if V == 0 {
		goto F
	}
	aR = m.Env.PyObject_Size(m, e)
	a = m.M
	if aR == -1 {
		f = aJ
		goto a
	}
	if aR < 2 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV != 0 {
		goto ab
	}
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = m.G1
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, cv+67404, b+16)
	a = m.M
	aW = 0
	an = aW
	ao = aW
	ap = 6388
	goto o
Y:
	cs = m.G35
	if aM == cs {
		c0 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		V = base.F64_eq(c0, float64(0))
		goto p
	}
	aN = 0
	ct = m.Env.PyObject_RichCompare(m, g, aL, int32(2))
	a = m.M
	aO = Fn428(m, ct)
	a = m.M
	if aN <= aO {
		V = aO
		goto p
	}
	J = c
	x = g
	K = aN
	L = 6387
	N = 0
	goto f
F:
	k = Fn543(m, e, -1, 1)
	a = m.M
	if k != 0 {
		goto ac
	}
	f = 6389
	goto a
ab:
	ah = 6388
	aX = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20])))
	p = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, cA)
	a = m.M
	if p == 0 {
		an = 0
		ao = aX
		ap = ah
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
ad:
	B = Fn543(m, e, -2, 1)
	a = m.M
	if B == 0 {
		aq = c
		y = p
		ar = c
		as = aX
		at = ah
		O = d
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G43
	if cB == cC {
		goto ae
	}
	i = 0
	q = c
	W = b + 100
	X = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	E = Fn404(m, q, W, X)
	a = m.M
	if i == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if E != 0 {
		goto af
	}
	an = p
	ao = 0
	ap = ah
	goto o
ae:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ + 1
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
ah:
	ai = 2
	aj = b + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		i = D
		q = C
		W = aj
		X = ai
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		i = D
		q = C
		W = aj
		X = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = D
	q = C
	W = aj
	X = ai
	goto q
af:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G43
	if cD == cE {
		goto ai
	}
	Y = b + 100
	j = 0
	r = d
	Z = -2147483646
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bd = Fn404(m, r, Y, Z)
	a = m.M
	if j == 0 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if bd != 0 {
		t = c
		u = bd
		goto e
	}
	f = 6388
	goto a
ai:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
ak:
	ak = 3
	al = b + 96
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		Y = al
		j = G
		r = F
		Z = ak
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		Y = al
		j = G
		r = F
		Z = ak
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = al
	j = G
	r = F
	Z = ak
	goto s
ac:
	bm = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[2])))
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[21])))
	cG = *(*int32)(unsafe.Add(a, uint32(am)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cF, am, cG)
	a = m.M
	if H == 0 {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		h = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bn + 1
	h = H
L:
	cK = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[22])))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if br == 0 {
		goto am
	}
	cM = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	s = cM
an:
	bs = 6389
	if s != 0 {
		goto ao
	}
	J = c
	x = k
	K = 0
	L = bs
	N = h
	goto f
al:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto ap
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bo, cI)
	a = m.M
	if cJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bp = Fn415(m, am)
	a = m.M
	if bp == 0 {
		goto D
	}
	h = bp
	goto L
am:
	cN = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	s = cN
	goto an
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bv = 0
	bw = Fn397(m, k, s)
	a = m.M
	if bw < bv {
		J = c
		x = k
		K = s
		L = bs
		N = bv
		goto f
	}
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
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if bw == 0 {
		goto aq
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if bC == 0 {
		goto ar
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD != 0 {
		goto as
	}
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cO
	cP = m.G1
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+67404, b)
	a = m.M
	f = 6390
	goto a
aq:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	aa = 6392
	cX = m.G25
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	I = Fn404(m, cY, b+100, -2147483647)
	a = m.M
	if I == bF {
		f = aa
		goto a
	}
	bG = 0
	Fn406(m, I, bG, bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		f = aa
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		f = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	f = aa
	goto a
as:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[20])))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, e, cU)
	a = m.M
	if bE != 0 {
		t = c
		u = bE
		goto e
	}
	f = 6390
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
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	c8 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, v+98279, b)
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
	Fn1375(m, bz+81305, 69, bz+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24710
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, F+98279, b+32)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[40])))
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
	n = Fn1367(m, ca, b+68, -2147483647)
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
	Fn1408(m, n, au, au)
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
	Fn1375(m, a9+81305, d, a9+2201)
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
	bD = Fn1500(m, l3, l1+l2<<2, b+64, Q, b+96, l2, N, bC+81865, Q)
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
	ax = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[28])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[29])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[30])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[31])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[32])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[33])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[34])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[35])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[36])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[37])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[38])))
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
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bl, b, bm, I, J, T, K, bn, bo, i, q, bp, bq, br, r int32
	var U, c, L, V, W, bs, bt, s, X, Y, t, bu, bv, bw, Z, aa int32
	var ab, ac, ad, ae, bx, by, u, af, ag, ah, ai, bz, aj, bA, ak, bB int32
	var bC, d, al, bD, bE, bF, bG, am, an, ao, ap, aq, ar, bH, bI, v int32
	var as, at, au, av, bJ, aw, bK, bL, ax, l, n, j, w, ay, az, aA int32
	var e, N, bM, aB, aC, O, aD, o, aE, P, aF, f, g, Q, aG, aH int32
	var bN, bO, x, aI, aJ, aK, aL, aM, y, aN, aO, aP, aQ, aR, aS, k int32
	var z, A, bP, bQ, B, aT, aU, aV, aW, aX, aY, aZ, C, a0, a1, a2 int32
	var a3, a4, a5, D, a6, a7, E, a8, a9, ba, F, bb, bc, bd, be, bf int32
	var h, bg, R, bh, G, H, bi, bj, bk, p int32
	var bR int64
	_, _, _ = br, bw, bQ
	S = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	bm = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == S {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 31545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, t+98279, b)
	a = m.M
b:
	bk = m.G1
	Fn1958(m, bk+31511, 677, bk+1003)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
t:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		p = G
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		p = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = G
	goto c
a:
	bg = m.G1
	Fn1958(m, bg+31511, h, bg+1003)
	a = m.M
	R = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh == R {
		p = R
		goto c
	}
	G = R
	H = bh
	goto t
I:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
J:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u != 0 {
		goto K
	}
	ax = 682
L:
	l = 0
	n = ax
M:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if l == w {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+92))
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	if e == N {
		goto N
	}
	bM = m.G5
	if e != bM {
		goto O
	}
N:
	if e == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aF = 0
	f = aF
	g = aF
	Q = N
P:
	Fn1959(m, j, b+76, b+72, b+68)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
Q:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if x == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q
	if y == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bP == k {
		goto x
	}
	bQ = m.Env.PyException_SetTraceback(m, A, k)
	a = m.M
x:
	B = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = A
	if B == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if k == 0 {
		h = n
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		h = n
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY == 0 {
		be = k
		bf = n
		goto y
	}
	h = n
	goto a
S:
	if i == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
T:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto z
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if s != 0 {
		goto I
	}
	h = 679
	goto a
r:
	if l2 != 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto l
s:
	K = 0
	bn = m.G1
	bo = Fn2256(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bn+31545, K)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bo < K {
		goto S
	}
	if l2 != 0 {
		c = i
		goto l
	}
	if i != 0 {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 31545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, q+98279, b+32)
	a = m.M
	goto b
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto s
W:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if v != 0 {
		goto Y
	}
	h = 686
	goto a
K:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto B
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto Z
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bB
aa:
	al = 683
	if d == 0 {
		ax = al
		goto L
	}
	bD = m.G31
	if d == bD {
		goto C
	}
	bE = m.G30
	if d == bE {
		goto C
	}
	bF = m.G5
	if d != bF {
		goto ab
	}
C:
	bG = m.G31
	an = base.B2i32(d == bG)
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto D
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if an == 0 {
		goto d
	}
	goto W
Z:
	bC = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = bC
	goto aa
ab:
	am = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if am < 0 {
		l = d
		n = al
		goto M
	}
	an = am
	goto ac
Y:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto E
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bJ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aw {
		goto ad
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw + 1
ad:
	bL = m.G5
	G = bL
	H = c
	goto t
O:
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
ae:
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if o != 0 {
		goto af
	}
	P = 0
F:
	f = P
	g = O
	Q = e
	goto P
af:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		P = o
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE + 1
	P = o
	goto F
y:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	goto a
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
	if C == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	ba = 686
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		h = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		h = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	bd = 686
	if bc != 0 {
		h = bd
		goto a
	}
	be = F
	bf = bd
	goto y
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1958(m, bX+74866, 1795, bX+1003)
	a = m.M
	h = i
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 74900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 24710
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, ab+98279, b+32)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
	cG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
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
	b1 = Fn2256(m, l3, l1+l2<<2, b+64, d, b+128, aC, ae, b0+74900, 1)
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
	K = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[53])))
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
	Fn1958(m, bC+74866, 1795, bC+1003)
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
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	Z = Fn2282(m, cy, cx+1090, cz, c, cA, cB, cC)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 74900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 24710
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, Y+98279, b)
	a = m.M
	ac = 0
	goto d
e:
	be = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[59])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[60])))
	if bf < 1 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cr != 80 {
		goto p
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[60]))) = bh
	X = *(*int32)(unsafe.Add(a, uint32(bg+787972+bh<<2)+uint32(_consts[61])))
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
	U = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[53])))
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
func Fn3612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	cJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 12719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+98279, b)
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
	Fn3470(m, bz+12698, 156, bz+1529)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 12719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, G+98279, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[64])))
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
	Fn3470(m, bq+12698, d, bq+1529)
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
	bK = Fn3576(m, l3, U, b+56, b+72, l2, y, bJ+12719)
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
	bF = Fn3576(m, l3, U, b+56, b+72, l2, y, bE+12719)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[65])))
	q = Fn3464(m, b0)
	a = m.M
	if q == 0 {
		d = ak
		goto a
	}
	al = 0
	Fn3502(m, q, al, al)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[66])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[67])))
	r = Fn3464(m, b8)
	a = m.M
	if r == 0 {
		d = ax
		goto a
	}
	ay = 0
	Fn3502(m, r, ay, ay)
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[69])))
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
	l = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[70])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[69])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[71])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[72])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[73])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[74])))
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
func Fn3976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 55417
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 98896
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, I+98279, b)
	a = m.M
b:
	bR = m.G1
	Fn3792(m, bR+55371, 130, bR+969)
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
	al = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[76])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[78])))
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
	bV = Fn3958(m, l3, l1+l2<<2, b+56, b+52, l2, J, bU+55417)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 55417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, w+98279, b+32)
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
	Fn3792(m, by+55371, u, by+969)
	a = m.M
	Fn3793(m, i, b+76, b+68, b+72)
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
	Fn3792(m, bt+55371, u, bt+969)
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
	ce = m.G76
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
	cg = Fn3811(m, q, l)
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
	cp = m.G77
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
	cr = Fn3811(m, r, n)
	a = m.M
	Z = cr
J:
	if Z == 0 {
		goto c
	}
x:
	a4 = m.G1
	Fn3792(m, a4+55371, u, a4+969)
	a = m.M
	Fn3793(m, i, b+72, b+68, b+76)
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[79])))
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
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4355(m, l0)
	a = m.M
	goto o
a:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dl == 0 {
		goto b
	}
	b8 = m.G1
	Fn4495(m)
	a = m.M
	Fn4344(m, b8+46152, d, b8+1095)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[87])))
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
	bF = Fn4341(m, E, bD, bC, bE)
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
	at = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[82])))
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
	m.Env.PyErr_SetString(m, cf, cd+64609)
	a = m.M
	d = an
	goto a
ab:
	ao = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[80])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[81])))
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
	ar = Fn4347(m, T)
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
	aE = Fn4341(m, t, aD, aC, W)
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
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	aJ = Fn4338(m, u+684616, 0, cr, e, cs, ct, cu)
	a = m.M
	if aJ == 0 {
		d = 209
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aJ
	cv = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[86])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[88])))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = m.Env.PyDict_SetItem(m, g, cA, cB)
	a = m.M
	if cC < aN {
		al = aN
		goto i
	}
	aO = 0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[89])))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cG = m.Env.PyDict_SetItem(m, g, cE, cF)
	a = m.M
	if cG < aO {
		al = aO
		goto i
	}
	aP = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[90])))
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
	cP = Fn4515(m, g, Z)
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
	cQ = Fn4516(m, g, Z)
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
	a4 = Fn4494(m, l0, w, b+76)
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
	Fn4365(m, l0+16)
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
	dh = Fn4512(m)
	a = m.M
	if dh != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = m.G1
	if l != 0 {
		goto au
	}
	bQ = 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + bQ
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bP+49421, b+32)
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
	c2 = m.Env.PyErr_Format(m, c1, cZ+98363, b)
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
	bf = 24710
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + bf
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, be+49421, b+16)
	a = m.M
	goto d
aA:
	bf = 98896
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
	c8 = Fn4511(m, c7, 2)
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
	bx = Fn4347(m, ah)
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
	bQ = 98896
	goto av
}
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, b4, b, d, b5, b6, an, b7, b8, b9, ao, ca, U, cb, D, ap int32
	var aq, cc, cd, ce, ar, as, p, cf, at, cg, au, ch, ci, q, av, aw int32
	var cj, ck, V, W, ax, ay, az, aA, A, E, aB, aC, X, aD, aE, aF int32
	var aG, aH, F, cl, cm, cn, co, aI, cp, aJ, Y, cq, aK, cr, cs, f int32
	var w, Z, u, aL, aa, aM, ct, aN, ab, aO, cu, aP, cv, h, aQ, aR int32
	var e, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ac, ad, cI int32
	var cJ, cK, cL, cM, cN, aS, B, cO, aT, cP, cQ, aU, cR, cS, cT, cU int32
	var aV, G, aW, aX, aY, aZ, a0, a1, a2, a3, a4, Q, a5, a6, cV, c int32
	var a7, cW, cX, a8, a9, R, ba, cY, bb, ae, bc, bd, H, cZ, c0, c1 int32
	var c2, af, be, bf, bg, c3, c4, c5, S, bh, ag, bi, bj, bk, ah, I int32
	var J, bl, bm, i, bn, bo, c6, ai, v, K, bp, c7, c8, bq, br, bs int32
	var bt, bu, L, N, bv, c9, aj, da, O, bw, bx, db, dc, dd, by, r int32
	var de, df, ak, al, bz, bA, bB, bC, P, C, bD, bE, dg, dh, di, bF int32
	var bG, bH, bI, bJ, bK, T, bL, bM, bN, bO, bP, bQ, dj, bR, bS, dk int32
	var dl, dm, bT, l, n, o, j, k, bU, bV, bW, bX, x, y, z, bY int32
	var bZ, s, t, b0, b1, g, dn, b2, do, b3 int32
	_, _, _ = c2, c5, dm
	am = 0
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b5 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		b3 = am
	}
P:
	m.G0 = b + 80
	return b3
n:
	do = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = do
	goto P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4355(m, l0)
	a = m.M
	goto n
a:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dn == 0 {
		goto c
	}
	b2 = m.G1
	Fn4495(m)
	a = m.M
	Fn4344(m, b2+74785, g, b2+1095)
	a = m.M
	goto c
d:
	if s == 0 {
		g = t
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		g = t
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = t
	goto a
e:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		s = y
		t = z
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		s = y
		t = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = y
	t = z
	goto d
b:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if l == 0 {
		s = n
		t = o
		goto d
	}
	x = l
	y = n
	z = o
	goto e
p:
	l = bT
	n = 0
	o = 227
	j = h
	k = f
	goto b
h:
	bT = e
	goto p
i:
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
		H = a8
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ba {
		bb = a9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ba + 1
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cY
S:
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bc <= 1073741823 {
		bj = R
		bk = bc
		ah = ae
		goto r
	}
	I = R
	J = ae
s:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		L = I
		N = J
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm == 0 {
		bs = c
		bt = I
		bu = J
		goto t
	}
	L = I
	N = J
f:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	bv = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[80])))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	da = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aj, da)
	a = m.M
	if O == 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		r = O
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bw + 1
	r = O
u:
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = m.G43
	if de == df {
		goto U
	}
	P = r
	C = 0
	bD = -2147483645
	bE = b + 48 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	dg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = di
	bF = 0
	bG = Fn4341(m, P, bE, bD, bF)
	a = m.M
	if C == bF {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if bG != 0 {
		goto W
	}
	g = 229
	goto a
k:
	cf = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[82])))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if au == 0 {
		goto X
	}
	ch = m.T0[au].(func(*base.Module, int32, int32) int32)(m, p, at)
	a = m.M
	q = ch
Y:
	if q != 0 {
		goto Z
	}
	x = p
	y = 0
	z = 221
	goto e
O:
	if l2 != 0 {
		goto aa
	}
	g = 224
	goto a
N:
	b6 = m.G5
	if l2 == b6 {
		goto ab
	}
	an = 218
	if l2 == 0 {
		g = an
		goto a
	}
	b7 = m.G1
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+64609)
	a = m.M
	g = an
	goto a
ab:
	ao = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[80])))
	U = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[81])))
	cb = *(*int32)(unsafe.Add(a, uint32(U)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ca, U, cb)
	a = m.M
	if D == 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		p = D
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
	p = D
	goto k
ac:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	cc = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aq, cd)
	a = m.M
	if ce != 0 {
		goto ad
	}
	g = 221
	goto a
w:
	ar = Fn4347(m, U)
	a = m.M
	if ar != 0 {
		p = ar
		goto k
	}
	g = 221
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aa:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < as {
		c = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 1
	c = l2
	goto i
X:
	ci = m.Env.PyObject_GetAttr(m, p, at)
	a = m.M
	q = ci
	goto Y
Z:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ck = m.G43
	if cj == ck {
		goto ae
	}
	A = 0
	E = q
	aB = -2147483648
	aC = b + 52
af:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aD = Fn4341(m, E, aC, aB, X)
	a = m.M
	if A == X {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	if aD != 0 {
		goto ag
	}
	g = 221
	goto a
ae:
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	A = W
	E = V
	aB = 1
	aC = b + 48
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
	F = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[80])))
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	aI = Fn4338(m, F+684664, 0, cl, d, cm, cn, co)
	a = m.M
	if aI == 0 {
		g = 222
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI
	cp = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[93])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aK == 0 {
		goto aj
	}
	cr = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, Y, aJ)
	a = m.M
	f = cr
ak:
	w = 224
	if f == 0 {
		g = w
		goto a
	}
	Z = 0
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto al
	}
	aL = 0
	l = Z
	n = aL
	o = w
	j = aL
	k = f
	goto b
aj:
	cs = m.Env.PyObject_GetAttr(m, Y, aJ)
	a = m.M
	f = cs
	goto ak
al:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		aN = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
	ct = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = ct
am:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aN
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		aP = ab
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = cu
an:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aP
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = m.Env.PyNumber_Add(m, u, cv)
	a = m.M
	if h == 0 {
		l = Z
		n = u
		o = w
		j = 0
		k = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		bT = Z
		goto p
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[88])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = m.Env.PyDict_SetItem(m, e, cx, cy)
	a = m.M
	if cz < 0 {
		goto h
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[89])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cD = m.Env.PyDict_SetItem(m, e, cB, cC)
	a = m.M
	if cD < 0 {
		goto h
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[90])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cH = m.Env.PyDict_SetItem(m, e, cF, cG)
	a = m.M
	if cH < 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	cJ = m.G28
	if ad == cJ {
		goto B
	}
	if cI&536870912 != 0 {
		goto B
	}
	cK = m.G28
	cL = m.Env.PyType_IsSubtype(m, ad, cK)
	a = m.M
	if cL == 0 {
		goto ao
	}
B:
	cM = Fn4515(m, e, ac)
	a = m.M
	aS = cM
ap:
	B = 0
	if B <= aS {
		goto aq
	}
	l = B
	n = e
	o = 228
	j = h
	k = f
	goto b
ao:
	cN = Fn4516(m, e, ac)
	a = m.M
	aS = cN
	goto ap
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if aT == 0 {
		goto ar
	}
	cP = m.G1
	cQ = m.Env.Py_EnterRecursiveCall(m, cP+15237)
	a = m.M
	if cQ != 0 {
		l = B
		n = e
		o = w
		j = h
		k = f
		goto b
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, f, h, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aU != 0 {
		G = aU
		goto C
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		l = B
		n = e
		o = w
		j = h
		k = f
		goto b
	}
	cS = m.G1
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+46857)
	a = m.M
	l = B
	n = e
	o = w
	j = h
	k = f
	goto b
C:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	a2 = Fn4494(m, l0, G, b+76)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if a2 == 1 {
		goto as
	}
	if a2 == 0 {
		goto at
	}
	g = 224
	goto a
ar:
	aV = m.Env.PyObject_Call(m, f, h, e)
	a = m.M
	if aV == 0 {
		l = B
		n = e
		o = w
		j = h
		k = f
		goto b
	}
	G = aV
	goto C
at:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = cV
	goto i
as:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
H:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bQ = 224
	dj = Fn4512(m)
	a = m.M
	if dj != 0 {
		s = v
		t = bQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	bR = m.G1
	if v != 0 {
		goto au
	}
	bS = 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + bS
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bR+49421, b+32)
	a = m.M
	s = v
	t = bQ
	goto d
t:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	L = bt
	N = bu
	goto f
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	v = m.T0[ai].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if v != 0 {
		goto ax
	}
	bN = 0
	goto H
K:
	x = c
	y = 0
	z = 224
	goto e
R:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto aw
	}
	goto K
r:
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk + 1
	I = bj
	J = ah
	goto s
ay:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
az:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= bi {
		I = S
		J = ag
		goto s
	}
	bj = S
	bk = bi
	ah = ag
	goto r
q:
	if H < 3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+98363, b)
	a = m.M
	goto K
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto ay
	}
	H = bd
	goto q
aA:
	af = 0
	be = 224
	if H < af {
		x = c
		y = af
		z = be
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bf = m.G1
	if H == 1 {
		goto aB
	}
	bg = 24710
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bf+49421, b+16)
	a = m.M
	x = c
	y = af
	z = be
	goto e
aB:
	bg = 98896
	goto aC
ax:
	K = m.T0[ai].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		bN = 1
		goto H
	}
	bp = 0
	c7 = m.T0[ai].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c8 = Fn4511(m, c7, 2)
	a = m.M
	if !(bp <= c8) {
		l = bp
		n = v
		o = 224
		j = K
		k = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		L = v
		N = K
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		L = v
		N = K
		goto f
	}
	bs = i
	bt = v
	bu = K
	goto t
T:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto L
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bx, dc)
	a = m.M
	if dd != 0 {
		goto aD
	}
	g = 229
	goto a
L:
	by = Fn4347(m, aj)
	a = m.M
	if by != 0 {
		r = by
		goto u
	}
	g = 229
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
U:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bA + 1
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	P = ak
	C = al
	bD = 4
	bE = b + 48
	goto V
W:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	if T == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
au:
	bS = 98896
	goto av
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 67974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24710
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+98279, b)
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
	Fn4709(m, bK+67960, 1019, bK+1425)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 67974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, L+98279, b+32)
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
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	if aw < 1 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if b0 != 20 {
		goto r
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97]))) = ay
	q = *(*int32)(unsafe.Add(a, uint32(ax+810052+ay<<2)+2564))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[98])))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[99])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[100])))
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
	f = Fn4697(m, u, aR, aS, aT)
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
	Fn4709(m, bz+67960, e, bz+1425)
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
	bU = Fn4877(m, l3, al, b+56, U, b+72, l2, C, bT+67974, U)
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
	bP = Fn4877(m, l3, al, b+56, R, b+72, l2, C, bO+67974, R)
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
	aJ = Fn4712(m, aa)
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
	Fn4709(m, bw+67960, 1038, bw+1425)
	a = m.M
	z = 0
	goto l
b:
	bv = m.G1
	Fn4709(m, bv+67960, l, bv+1425)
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
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[101])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[102])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	G = 1025
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	v = Fn4697(m, cm, b+60, -2147483647, ad)
	a = m.M
	if v == ad {
		d = c
		e = G
		goto a
	}
	ae = 0
	Fn4743(m, v, ae, ae, ae)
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
	cn = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[98])))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[104])))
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
	a7 = Fn4712(m, af)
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
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	y = Fn4698(m, x+693284, 0, cy, c, cz, cA, cB)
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[108])))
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
func Fn5219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dg = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 98896
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, N+98279, b)
	a = m.M
a:
	bO = m.G1
	Fn5106(m, bO+84160, 76, bO+883)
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
	Fn5106(m, bF+84160, Z, bF+883)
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
	Fn5106(m, bw+84160, W, bw+883)
	a = m.M
	o = V
	p = 0
	q = X
	goto c
h:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[115])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[122])))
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
	Fn5106(m, a3+84160, 77, a3+883)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[110])))
	av = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < av {
		aw = ae
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = av + 1
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[110])))
	aw = bY
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	b0 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[111])))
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
	bS = Fn5200(m, l3, l1+l2<<2, b+64, b+60, l2, ac, bR+85637)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, K+98279, b+32)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[112])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[113])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[114])))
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
	aE = Fn5109(m, af)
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
	aN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[123])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[123])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	aT = b + 68
	P = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[125])))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[126])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[117])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[111])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[116])))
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[118])))
	j = da
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
ax:
	aq = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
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
	U = Fn5207(m, b+64, 5, de+df+12, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(br<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(br)>>(uint(bp)%32))&bq))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[117])))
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
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 5750
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, w+98279, b+32)
	a = m.M
d:
	bq = m.G1
	Fn5106(m, bq+5733, 144, bq+883)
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
	Fn5106(m, bl+5733, 161, bl+883)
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
	be = Fn5105(m, s, bc, bd)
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
	Fn5106(m, a2+5733, 160, a2+883)
	a = m.M
	goto A
m:
	bI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[129])))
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
	i = Fn5105(m, q, ag, ah)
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
	bO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[112])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[130])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[131])))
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
	Y = Fn5109(m, F)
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
	bA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[112])))
	F = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[128])))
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
	bw = Fn5200(m, l3, l1+l2<<2, b+88, b+84, l2, D, bv+5750)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 5750
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 98896
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, u+98279, b+64)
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
	Fn5106(m, a1+5733, 160, a1+883)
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
	aq = Fn5109(m, I)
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
	ch = m.Env.PyErr_Format(m, cg, ce+98679, b)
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
	cF = m.Env.PyErr_Format(m, cE, cC+98679, b+16)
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
func Fn5712(m *base.Module) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	H = Fn5726(m, b+108, b+112, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	I = Fn5726(m, b+104, b+112, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	J = Fn5726(m, b+100, b+112, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	K = Fn5726(m, b+96, b+112, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160]))) = K
	if K == 0 {
		goto a
	}
	A = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163])))
	L = Fn5726(m, b+92, b+112, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164]))) = L
	if L == 0 {
		goto a
	}
	w = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	N = Fn5726(m, b+88, b+112, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168]))) = N
	if N == 0 {
		goto a
	}
	f = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	O = Fn5726(m, b+84, b+112, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	P = Fn5726(m, b+80, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	Q = Fn5726(m, b+76, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))) = Q
	if Q == 0 {
		goto a
	}
	r = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	R = Fn5726(m, b+72, b+112, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186]))) = R
	if R == 0 {
		goto a
	}
	i = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	S = Fn5726(m, b+68, b+112, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))) = S
	if S == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	T = Fn5726(m, b+64, b+112, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194]))) = T
	if T == 0 {
		goto a
	}
	n = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	U = Fn5726(m, b+60, b+112, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	V = Fn5726(m, b+56, b+112, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205]))) = V
	if V == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	W = Fn5726(m, b+52, b+112, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209]))) = W
	if W == 0 {
		goto a
	}
	s = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	X = Fn5726(m, b+48, b+112, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	Y = Fn5726(m, b+44, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217]))) = Y
	if Y == 0 {
		goto a
	}
	u = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220])))
	Z = Fn5726(m, b+40, b+112, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221]))) = Z
	if Z == 0 {
		goto a
	}
	v = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[223])))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[224])))
	aa = Fn5726(m, b+36, b+112, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225]))) = aa
	if aa == 0 {
		goto a
	}
	l = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	ab = Fn5726(m, b+32, b+112, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[235])))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	ac = Fn5726(m, b+28, b+112, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237]))) = ac
	if ac == 0 {
		goto a
	}
	p = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	ad = Fn5726(m, b+24, b+112, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244]))) = ad
	if ad == 0 {
		goto a
	}
	B = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	dA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(dA, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[246])))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[247])))
	ae = Fn5726(m, b+20, b+112, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[248]))) = ae
	if ae == 0 {
		goto a
	}
	C = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	af = Fn5726(m, b+16, b+112, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	ag = Fn5726(m, b+12, b+112, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268]))) = ag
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
func Fn6767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bX, b, ap, S, T, aq, U, ar, bY, bZ, as, b0, at, b1, au int32
	var V, b2, W, b3, b4, o, p, q, av, b5, X, b6, x, aw, Y, ax int32
	var Z, ay, b7, az, b8, b9, ca, cb, aa, ab, ac, cc, ad, aA, cd, ce int32
	var H, cf, cg, ch, aB, ci, cj, ck, aC, j, cl, cm, ae, af, aD, aE int32
	var aF, aG, r, y, aH, aI, f, aJ, aK, aL, aM, aN, s, aO, cn, co int32
	var aP, cp, ag, aQ, aR, ah, cq, cr, cs, ct, aS, cu, cv, cw, ai, aT int32
	var aj, aU, z, aV, aW, h, aX, aY, cx, aZ, A, a0, cy, cz, a1, a2 int32
	var c, i, l, n, a3, cA, ak, cB, B, a4, a5, a6, cC, a7, a8, cD int32
	var cE, cF, a9, cG, cH, cI, ba, k, cJ, bb, cK, bc, cL, cM, g, bd int32
	var be, cN, bf, cO, bg, cP, cQ, t, cR, cS, al, am, bh, bi, bj, bk int32
	var C, u, bl, bm, I, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var an, by, bz, D, J, E, F, bA, bB, bC, bD, bE, bF, d, e, bG int32
	var v, w, bH, bI, K, bJ, bK, L, bL, bM, N, bN, bO, bP, O, cT int32
	var cU, cV, P, bQ, bR, Q, bS, bT, R, bU, bV, bW, G int32
	var cW, cX int64
	_, _, _, _, _ = ch, ct, cw, cF, cV
	ao = 0
	bX = m.G0
	b = bX - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ap = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	if l3 == ao {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 12719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24710
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+98279, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if R == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bW = m.G1
	Fn6668(m, bW+12649, 234, bW+1487)
	a = m.M
	G = 0
d:
	m.G0 = b + 144
	return G
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 12719
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 24710
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+98279, b+80)
	a = m.M
	goto f
i:
	if v == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		G = w
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		G = w
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	G = w
	goto d
a:
	bG = m.G1
	Fn6668(m, bG+12649, e, bG+1487)
	a = m.M
	v = d
	w = 0
	goto i
u:
	d = 0
	e = 238
	goto a
e:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		d = aN
		e = s
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		d = aN
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = 0
	e = s
	goto a
v:
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if D != 0 {
		goto O
	}
	d = E
	e = F
	goto a
m:
	cJ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[274])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bc == 0 {
		goto P
	}
	cL = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, k, bb)
	a = m.M
	g = cL
Q:
	if g != 0 {
		goto R
	}
	D = 0
	J = k
	E = c
	F = 239
	goto v
S:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto x
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a9, cH)
	a = m.M
	if cI != 0 {
		goto T
	}
	d = c
	e = 239
	goto a
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cC = Fn6722(m)
	a = m.M
	if cC == 0 {
		goto V
	}
	d = 0
	e = s
	goto a
b:
	a3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[272])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[273])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if B == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		k = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	k = B
	goto m
n:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cm = m.G43
	if cl == cm {
		goto W
	}
	r = 0
	y = j
	aH = b + 132
	aI = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	f = Fn6663(m, y, aH, aI)
	a = m.M
	if r == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aN = 0
	s = 238
	if f != 0 {
		goto Y
	}
	d = 0
	e = s
	goto a
Z:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto aa
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aB, cj)
	a = m.M
	if ck == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aC = Fn6670(m, X)
	a = m.M
	if aC == 0 {
		goto u
	}
	j = aC
	goto n
A:
	cc = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[271])))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		c = ad
		i = aa
		l = ab
		n = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[271])))
	c = ce
	i = aa
	l = ab
	n = ac
	goto b
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	b7 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < az {
		goto ad
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = az + 1
ad:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aa = ca
	ab = b + 128 | 4
	ac = cb
	goto A
r:
	bY = m.G1
	bZ = Fn6714(m, l3, l1+l2<<2, b+128, b+112, l2, S, bY+12719)
	a = m.M
	if bZ < 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as != 0 {
		V = as
		goto ae
	}
	b0 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < at {
		goto af
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = at + 1
af:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	V = au
ae:
	if 1 < uint32(l2) {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if b2 == 0 {
		bP = l2
		goto t
	}
	W = l2 + 1
	if W == 2 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+112+W<<2)))
	if b3 == 0 {
		bP = W
		goto t
	}
B:
	b4 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	q = b + 128 | 4
	if V == b4 {
		aa = p
		ab = q
		ac = o
		goto A
	}
	av = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[272])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[276])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if x == 0 {
		goto Z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		j = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	j = x
	goto n
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto r
M:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	goto s
W:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	r = af
	y = ae
	aH = b + 128
	aI = 2
	goto X
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = m.G21
	if aO == cn {
		goto ak
	}
	co = m.G20
	if aO != co {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP != 1 {
		ah = aP
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cp)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aQ <= 1073741823 {
		aj = ag
		aU = aQ
		goto E
	}
	z = ag
F:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		c = z
		i = p
		l = q
		n = o
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		c = z
		i = p
		l = q
		n = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = z
	i = p
	l = q
	n = o
	goto b
al:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	A = m.T0[aZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A == 0 {
		goto U
	}
	a0 = 0
	cy = m.T0[aZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cz = Fn6721(m, cy, 1)
	a = m.M
	if a0 <= cz {
		goto am
	}
	D = A
	J = h
	E = a0
	F = 238
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	z = aj
	goto F
an:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= aT {
		z = ai
		goto F
	}
	aj = ai
	aU = aT
	goto E
D:
	if ah < 2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	cq = m.G1
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+98363, b+32)
	a = m.M
	goto e
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR == 1 {
		goto an
	}
	ah = aR
	goto D
ao:
	if ah < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 24710
	cu = m.G25
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, aS+49421, b+48)
	a = m.M
	goto e
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		c = A
		i = p
		l = q
		n = o
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		c = A
		i = p
		l = q
		n = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = A
	i = p
	l = q
	n = o
	goto b
V:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8 + 24710
	cD = m.G25
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, a8+49421, b+64)
	a = m.M
	d = a7
	e = s
	goto a
x:
	ba = Fn6670(m, ak)
	a = m.M
	if ba != 0 {
		k = ba
		goto m
	}
	d = c
	e = 239
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
P:
	cM = m.Env.PyObject_GetAttr(m, k, bb)
	a = m.M
	g = cM
	goto Q
R:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	cN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[275])))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bg == 0 {
		goto ap
	}
	cP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, i, bf)
	a = m.M
	t = cP
aq:
	if t == 0 {
		goto ar
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cS = m.G43
	if cR == cS {
		goto as
	}
	C = g
	u = 0
	bl = l
	bm = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	I = Fn6663(m, C, bl, bm)
	a = m.M
	if u == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if I != 0 {
		goto au
	}
	d = c
	e = 239
	goto a
ap:
	cQ = m.Env.PyObject_GetAttr(m, i, bf)
	a = m.M
	t = cQ
	goto aq
ar:
	an = 239
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		d = c
		e = an
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		d = c
		e = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = an
	goto a
as:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bh + 1
av:
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bi + 1
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	C = al
	u = am
	bl = b + 128
	bm = 4
	goto at
au:
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		v = c
		w = bv
		goto i
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	v = c
	w = bx
	goto i
O:
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bC <= 1073741823) {
		d = E
		e = F
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		d = E
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = E
	e = F
	goto a
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, L, bR, v, ad, N, ae, O, af, P, ag, Q, ah, R, bS int32
	var bT, S, ai, T, aj, U, ak, V, al, w, bU, bV, bW, W, bX, bY int32
	var am, an, X, ao, Y, bZ, ap, aq, Z, q, r, b0, b1, b2, b3, ar int32
	var as, e, f, c, d, b4, b5, at, au, g, b6, b7, b8, b9, ca, av int32
	var aw, ax, cb, ay, j, cc, az, cd, ce, aA, cf, cg, ch, aB, o, aC int32
	var aD, aE, aF, ci, aG, cj, aH, ck, cl, aI, aJ, aK, aL, aM, aN, cm int32
	var aO, cn, aP, co, cp, aQ, aa, aR, aS, cq, aT, cr, aU, cs, ct, aV int32
	var aW, aX, aY, cu, aZ, cv, a0, cw, cx, a1, a2, a3, a4, cy, cz, cA int32
	var cB, a5, cC, ab, a6, a7, cD, cE, a8, ac, cF, a9, cG, cH, s, cI int32
	var cJ, ba, cK, bb, cL, p, cM, bc, cN, bd, cO, cP, be, bf, bg, bh int32
	var bi, bj, bk, bl, x, y, bm, bn, bo, bp, bq, cQ, i, h, k, l int32
	var br, bs, bt, bu, z, A, bv, bw, B, bx, n, C, by, bz, D, bA int32
	var bB, E, bC, bD, F, bE, bF, t, G, cR, cS, cT, H, bG, bH, I int32
	var bI, bJ, J, bK, bL, K, bM, bN, bO, u int32
	var bP, cU, cV int64
	_, _ = bW, cT
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	L = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	cU = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, w+98279, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	bO = m.G1
	Fn6817(m, bO+81442, 170, bO+2180)
	a = m.M
	u = 0
e:
	m.G0 = b + 112
	return u
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24710
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+98279, b+32)
	a = m.M
	goto c
N:
	t = r + 2
	goto b
O:
	t = r + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G21
	if b4 != b5 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		g = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
	g = d
v:
	b6 = m.G1
	b7 = m.G5
	b8 = m.G10
	if e != b7 {
		goto Q
	}
	bo = b6 + 63402
	bp = 0
	bq = b8
R:
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, cQ, bo)
	a = m.M
	i = g
	h = bp
	k = 0
	l = 171
a:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if h == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if k == 0 {
		B = l
		goto m
	}
	z = k
	A = l
S:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		B = A
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		B = A
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = A
m:
	bx = m.G1
	Fn6817(m, bx+81442, B, bx+2180)
	a = m.M
	n = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto p
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		u = n
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		u = n
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	u = n
	goto e
x:
	am = 0
	an = (am - l2) & 3
	if an == am {
		Z = l2
		goto T
	}
	X = b + 96 + l2<<2
	ao = an
	Y = l2
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if bZ == 0 {
		t = Y
		goto b
	}
	ap = Y + 1
	aq = ao + -1
	if aq != 0 {
		X = X + 4
		ao = aq
		Y = ap
		goto U
	}
	Z = ap
T:
	if uint32(l2+-1) < 3 {
		goto f
	}
	q = b + 96 + Z<<2
	r = Z
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b0 == 0 {
		t = r
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b1 != 0 {
		goto W
	}
	t = r + 1
	goto b
K:
	W = 0
	bX = m.G1
	bY = Fn7073(m, l3, ad, b+64, W, b+96, l2, v, bX+81865, W)
	a = m.M
	if bY < W {
		goto c
	}
	goto x
r:
	if l2 != 4 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = 0
	bS = m.G1
	bT = Fn7073(m, l3, ad, b+64, R, b+96, l2, v, bS+81865, R)
	a = m.M
	if bT < R {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto x
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto t
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto u
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b2 == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b3 == 0 {
		goto O
	}
	ar = 4
	as = r + ar
	if as != ar {
		q = q + 16
		r = as
		goto V
	}
	goto f
y:
	i = g
	h = j
	k = 0
	l = 171
	goto a
z:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		n = x
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		n = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = x
	goto g
A:
	bl = m.G1
	Fn6817(m, bl+81442, bj, bl+2180)
	a = m.M
	x = 0
	y = bk
	goto z
h:
	cM = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[280])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bd == 0 {
		goto af
	}
	cO = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, c, bc, p)
	a = m.M
	be = cO
ag:
	if 0 <= be {
		goto ah
	}
	bj = 177
	bk = p
	goto A
q:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto ai
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ac, a8)
	a = m.M
	s = cG
aj:
	cI = m.G5
	if s != 0 {
		goto ak
	}
	bj = 176
	bk = cI
	goto A
al:
	cD = m.G5
	if ab != cD {
		p = ab
		goto h
	}
	goto q
B:
	a7 = m.G1
	Fn6817(m, a7+81442, a6, a7+2180)
	a = m.M
	n = 0
	goto g
P:
	au = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if au != 0 {
		g = au
		goto v
	}
	a6 = 171
	goto B
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G9
	if b9 != ca {
		goto am
	}
	av = m.Env.PyDict_Copy(m, e)
	a = m.M
	if av != 0 {
		j = av
		goto C
	}
	aw = 0
	i = g
	h = aw
	k = aw
	l = 171
	goto a
C:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	if az == 0 {
		goto an
	}
	cd = m.G1
	ce = m.Env.Py_EnterRecursiveCall(m, cd+15237)
	a = m.M
	if ce != 0 {
		goto y
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, f, g, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		o = aA
		goto D
	}
	cf = m.G1
	cg = m.G12
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch != 0 {
		goto y
	}
	bo = cf + 46857
	bp = j
	bq = cg
	goto R
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	cb = m.G9
	ay = Fn6815(m, cb, b+68, -2147483647)
	a = m.M
	if ay != 0 {
		j = ay
		goto C
	}
	i = g
	h = ax
	k = 0
	l = 171
	goto a
D:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto F
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ci = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[281])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aH == 0 {
		goto ao
	}
	ck = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, o)
	a = m.M
	aI = ck
ap:
	if 0 <= aI {
		goto aq
	}
	z = o
	A = 171
	goto S
an:
	aB = m.Env.PyObject_Call(m, f, g, j)
	a = m.M
	if aB != 0 {
		o = aB
		goto D
	}
	i = g
	h = j
	k = 0
	l = 171
	goto a
ao:
	cl = m.Env.PyObject_SetAttr(m, c, aG, o)
	a = m.M
	aI = cl
	goto ap
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + 1
as:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
at:
	cm = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[282])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aP == 0 {
		goto au
	}
	co = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, f)
	a = m.M
	aQ = co
av:
	aa = 172
	if 0 <= aQ {
		goto aw
	}
	i = e
	h = d
	k = f
	l = aa
	goto a
au:
	cp = m.Env.PyObject_SetAttr(m, c, aO, f)
	a = m.M
	aQ = cp
	goto av
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	cq = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[283])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aU == 0 {
		goto ax
	}
	cs = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, d)
	a = m.M
	aV = cs
ay:
	aW = 0
	if aW <= aV {
		goto az
	}
	i = e
	h = d
	k = aW
	l = aa
	goto a
ax:
	ct = m.Env.PyObject_SetAttr(m, c, aT, d)
	a = m.M
	aV = ct
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	cu = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[284])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if a0 == 0 {
		goto aA
	}
	cw = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, e)
	a = m.M
	a1 = cw
aB:
	a2 = 0
	if a2 <= a1 {
		goto aC
	}
	i = e
	h = 0
	k = a2
	l = aa
	goto a
aA:
	cx = m.Env.PyObject_SetAttr(m, c, aZ, e)
	a = m.M
	a1 = cx
	goto aB
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[280])))
	cA = m.Env.PyObject_GetOptionalAttr(m, f, cz, b+64)
	a = m.M
	if cA != 0 {
		goto aD
	}
	cB = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a5 {
		goto q
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a5 + 1
	goto q
aD:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab != 0 {
		goto al
	}
	a6 = 174
	goto B
ai:
	cH = m.Env.PyObject_GetAttr(m, ac, a8)
	a = m.M
	s = cH
	goto aj
ak:
	cJ = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ba {
		p = s
		goto h
	}
	cK = m.G5
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = bb
	if bb != 0 {
		p = s
		goto h
	}
	cL = m.G5
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	p = s
	goto h
af:
	cP = m.Env.PyObject_SetAttr(m, c, bc, p)
	a = m.M
	be = cP
	goto ag
ah:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		bi = bf
		goto aE
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	bi = bh
aE:
	x = bi
	y = p
	goto z
}
func Fn7638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bO, b, n, D, E, as, F, at, G, au, H, av, I, aw, J int32
	var ax, K, ay, L, az, N, aA, O, aB, P, aC, Q, bP, bQ, aD, bR int32
	var aE, bS, aF, g, aG, bT, aH, bU, aI, h, aJ, bV, aK, bW, aL, i int32
	var bX, R, bY, S, bZ, T, b0, U, b1, V, b2, W, b3, X, b4, Y int32
	var w, aM, aN, x, aO, aP, aQ, y, aR, Z, aa, ab, ac, aS, ad, aT int32
	var ae, aU, af, aV, ag, aW, ah, aX, ai, aY, aj, aZ, b5, a0, b6, a1 int32
	var ak, b7, a2, b8, a3, al, b9, a4, ca, a5, q, cb, a6, a7, cc, cd int32
	var ce, d, e, f, a8, cf, cg, ch, ci, cj, ck, cl, z, cm, am, cn int32
	var r, a9, ba, co, cp, cq, bb, c, bc, cr, an, cs, s, bd, be, ct int32
	var cu, cv, bf, j, bg, bh, bi, bj, cw, cx, cy, cz, l, bk, bl, cA int32
	var cB, ao, ap, bm, bn, bo, bp, t, o, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, u, bA, bB, bC, bD, bE, bF, aq, A, bG, bH, bI, k int32
	var B, cC, cD, cE, ar, C, bJ, bK, bL, bM, bN int32
	var v, cF, cG, cH, cI, cJ, cK int64
	_, _, _ = cb, ce, cE
	p = 0
	bO = m.G0
	b = bO - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	n = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	if l3 == p {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 67534
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	cb = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto I
	}
	a6 = q + 5792
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 8 {
		goto K
	}
	a7 = 11
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, q+98279, b)
	a = m.M
d:
	ar = 0
M:
	C = *(*int32)(unsafe.Add(a, uint32(b+64+ar)))
	if C == 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	bL = ar + 4
	if bL != 44 {
		ar = bL
		goto M
	}
	bM = m.G1
	Fn7465(m, bM+67518, 382, bM+1473)
	a = m.M
	bN = 0
N:
	m.G0 = b + 176
	return bN
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 67534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24710
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, B+98279, b+32)
	a = m.M
	goto d
a:
	a8 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[291])))
	am = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[292])))
	cn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cm, am, cn)
	a = m.M
	if r == 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		c = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a9 + 1
	c = r
t:
	bc = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[291])))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[293])))
	cs = *(*int32)(unsafe.Add(a, uint32(an)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cr, an, cs)
	a = m.M
	if s == 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		j = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
	j = s
u:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bi == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bj == 0 {
		goto v
	}
	cw = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, z)
	a = m.M
	l = cw
w:
	if l == 0 {
		u = j
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G43
	if cA == cB {
		goto Q
	}
	t = c
	o = 0
	bq = b + 112 | 4
	br = -2147483636
R:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bs = 0
	bt = Fn7449(m, t, bq, br, bs)
	a = m.M
	if o == bs {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto z
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bt != 0 {
		bF = bt
		goto S
	}
c:
	bE = m.G1
	Fn7465(m, bE+67518, 387, bE+1473)
	a = m.M
	bF = 0
S:
	aq = 0
T:
	A = *(*int32)(unsafe.Add(a, uint32(b+64+aq)))
	if A == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	bI = aq + 4
	if bI != 44 {
		aq = bI
		goto T
	}
	bN = bF
	goto N
h:
	Y = 0
	switch l2 + -8 {
	case 0:
		Z = Y
		aa = p
		ab = Y
		goto B
	case 1:
		aP = p
		aQ = Y
		goto C
	case 2:
		aN = p
		goto D
	case 3:
		goto U
	default:
		goto H
	}
i:
	Q = 0
	bP = m.G1
	bQ = Fn7598(m, l3, l1+l2<<2, b+112, Q, b+64, l2, D, bP+67534, Q)
	a = m.M
	if bQ < Q {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD != 0 {
		g = aD
		goto V
	}
	bR = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aE {
		goto W
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aE + 1
W:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	g = aF
V:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG != 0 {
		h = aG
		goto X
	}
	bT = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aH {
		goto Y
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aH + 1
Y:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	h = aI
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ != 0 {
		i = aJ
		goto Z
	}
	bV = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aK {
		goto aa
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK + 1
aa:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	i = aL
Z:
	if 7 < uint32(l2) {
		d = g
		e = i
		f = h
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bX != 0 {
		goto ab
	}
	k = l2
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto i
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	goto j
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto k
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto l
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	goto m
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto p
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < at {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = at + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto r
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto s
ab:
	R = l2 + 1
	if R == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+64+R<<2)))
	if bY == 0 {
		k = R
		goto b
	}
	S = l2 + 2
	if S == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bZ == 0 {
		k = S
		goto b
	}
	T = l2 + 3
	if T == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if b0 == 0 {
		k = T
		goto b
	}
	U = l2 + 4
	if U == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+64+U<<2)))
	if b1 == 0 {
		k = U
		goto b
	}
	V = l2 + 5
	if V == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+64+V<<2)))
	if b2 == 0 {
		k = V
		goto b
	}
	W = l2 + 6
	if W == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+64+W<<2)))
	if b3 == 0 {
		k = W
		goto b
	}
	X = l2 + 7
	if X == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if b4 == 0 {
		k = X
		goto b
	}
	d = g
	e = i
	f = h
	goto a
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if Z != 0 {
		ak = Z
		goto av
	}
	b5 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < a0 {
		goto aw
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = a0 + 1
aw:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	ak = a1
av:
	if ab != 0 {
		al = ab
		goto ax
	}
	b7 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < a2 {
		goto ay
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = a2 + 1
ay:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	al = a3
ax:
	if aa != 0 {
		d = ak
		e = aa
		f = al
		goto a
	}
	b9 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < a4 {
		goto az
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = a4 + 1
az:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	d = ak
	e = a5
	f = al
	goto a
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	Z = y
	aa = aP
	ab = aQ
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	aP = aN
	aQ = x
	goto C
U:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aN = w
	goto D
I:
	a6 = q + 6863
	goto J
K:
	a7 = 8
	goto L
O:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aD
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, ba, cp)
	a = m.M
	if cq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bb = Fn7466(m, am)
	a = m.M
	if bb == 0 {
		goto c
	}
	c = bb
	goto t
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
P:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aE
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, be, cu)
	a = m.M
	if cv == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bf = Fn7466(m, an)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
aF:
	u = 0
	goto x
v:
	if bh == 0 {
		goto aG
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if cx != 0 {
		cy = Fn7617(m, j, z)
		a = m.M
		l = cy
		goto w
	}
aG:
	cz = Fn7618(m, j, z)
	a = m.M
	l = cz
	goto w
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm + 1
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn + 1
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	t = ao
	o = ap
	bq = b + 112
	br = 13
	goto R
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, ag, bQ, U, V, ah, W, ai, X, bR, bS, aj, bT, H, ak int32
	var Y, bU, I, bV, bW, bX, J, al, am, K, an, Z, aa, ao, bY, L int32
	var ap, N, bZ, d, p, aq, b0, ar, b1, as, b2, x, b3, at, au, av int32
	var b4, b5, b6, O, aw, ax, ay, b7, q, az, P, aA, b8, aB, b9, aC int32
	var ca, cb, c, aD, aE, cc, aF, cd, aG, ce, cf, e, r, cg, ch, ci int32
	var aH, aI, aJ, Q, ab, cj, ck, cl, aK, aL, cm, cn, f, aM, aN, aO int32
	var z, A, B, C, aP, aQ, D, co, cp, h, aR, ac, aS, aT, aU, aV int32
	var cq, aW, cr, aX, cs, ct, g, E, cu, cv, cw, cx, aY, aZ, a0, a1 int32
	var a2, cy, ad, a3, cz, cA, cB, s, a4, cC, a5, cD, a6, cE, cF, y int32
	var cG, cH, F, a7, a8, a9, ba, bb, bc, cI, bd, be, cJ, cK, cL, cM int32
	var i, j, k, l, n, o, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, t, cN, cO, u, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, cP, cQ, bD, cR, cS, cT, cU, ae, cV, bE, bF, bG, bH, bI int32
	var v, bJ, af, bK, R, S, bL, bM, w, T, bN, bO, G int32
	var cW int64
	_, _, _, _, _ = bX, b3, b6, cM, cU
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	cW = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 37098
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	at = x + 5792
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 1 {
		goto N
	}
	au = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	if l2 < 1 {
		goto P
	}
	av = x + 24710
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, x+98279, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	ay = m.G1
	Fn7966(m, ay+37062, 927, ay+1698)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
s:
	az = 930
	P = 0
	if q != 0 {
		goto R
	}
	aA = 0
	z = P
	A = aA
	B = aA
	C = az
e:
	aP = 0
	i = aP
	j = z
	k = A
	l = B
	n = C
	o = aP
a:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if k == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if i == 0 {
		v = n
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		v = n
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq == 0 {
		bH = i
		bI = n
		goto u
	}
	v = n
b:
	bJ = m.G1
	Fn7966(m, bJ+37062, v, bJ+1698)
	a = m.M
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK == af {
		w = af
		goto n
	}
	R = af
	S = bK
S:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		w = R
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		w = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	w = R
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		G = w
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		G = w
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = w
	goto d
T:
	b7 = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	q = b7
	goto s
f:
	bZ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[297])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
U:
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[298])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == 0 {
		goto T
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	q = b2
	goto s
p:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto v
	case 1:
		goto V
	default:
		goto K
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
q:
	X = 0
	bR = m.G1
	bS = Fn8112(m, l3, l1+l2<<2, b+96, X, b+88, l2, U, bR+37098, X)
	a = m.M
	if bS < X {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj != 0 {
		Y = aj
		goto W
	}
	bT = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[296])))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	Y = H
W:
	if l2 != 0 {
		N = Y
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		N = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 37098
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I + 98896
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, I+98279, b+64)
	a = m.M
	goto h
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	goto q
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	goto r
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if Z != 0 {
		N = Z
		goto f
	}
	bY = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[296])))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	N = L
	goto f
V:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Z = K
	goto v
L:
	at = x + 6863
	goto M
N:
	au = 1
	goto O
P:
	av = x + 98896
	goto Q
u:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	v = bI
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483642), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bB = 928
	if u == 0 {
		v = bB
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cP = m.G17
	if bC == cP {
		goto B
	}
	cQ = m.G5
	if u == cQ {
		goto B
	}
	bD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bD+24481, b+32)
	a = m.M
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		v = bB
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	bG = 928
	if bF != 0 {
		v = bG
		goto b
	}
	bH = u
	bI = bG
	goto u
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
af:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	h = m.Env.PyObject_VectorcallMethod(m, cp, b+96, int32(-2147483647), D)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto o
	}
	ac = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		aT = ac
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS
ag:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h != 0 {
		goto ah
	}
	aV = 0
	i = aV
	j = aV
	k = e
	l = c
	n = aO
	o = D
	goto a
R:
	b8 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[299])))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aC == 0 {
		goto ai
	}
	ca = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, q, aB)
	a = m.M
	c = ca
aj:
	if c != 0 {
		goto ak
	}
	z = P
	A = q
	B = 0
	C = az
	goto e
ai:
	cb = m.Env.PyObject_GetAttr(m, q, aB)
	a = m.M
	c = cb
	goto aj
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cc = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[300])))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aG == 0 {
		goto al
	}
	ce = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	e = ce
am:
	if e != 0 {
		goto an
	}
	z = P
	A = 0
	B = c
	C = 931
	goto e
al:
	cf = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	e = cf
	goto am
an:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		cg = m.G1
		ch = m.G6
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		m.Env.PyErr_SetString(m, ci, cg+46286)
		a = m.M
		z = P
		A = e
		B = c
		C = 932
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aI = b + 100
	aJ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[301])))
	ab = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[302])))
	if ab != cj {
		goto ap
	}
	aK = 24
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(Q+aK)))
	if aL == 0 {
		goto D
	}
	cm = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, aI, -2147483646, 0)
	a = m.M
	f = cm
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	aO = 932
	if f != 0 {
		goto ae
	}
	z = 0
	A = e
	B = c
	C = aO
	goto e
D:
	cn = m.Env.PyObject_VectorcallDict(m, Q, aI, int32(-2147483646), int32(0))
	a = m.M
	f = cn
	goto ar
ap:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if ck&8 == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aK = cl
	goto aq
ah:
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[305])))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aX == 0 {
		goto as
	}
	cs = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	g = cs
at:
	E = 933
	if g != 0 {
		goto au
	}
	i = 0
	j = h
	k = e
	l = c
	n = E
	o = D
	goto a
as:
	ct = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	g = ct
	goto at
au:
	cu = m.G31
	if g == cu {
		goto F
	}
	cv = m.G30
	if g == cv {
		goto F
	}
	cw = m.G5
	if g != cw {
		goto av
	}
F:
	cx = m.G31
	a0 = base.B2i32(g == cx)
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if a0 != 0 {
		goto ax
	}
	cy = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[296])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		t = ad
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[296])))
	t = cA
	goto g
av:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto aw
	}
	i = aY
	j = h
	k = e
	l = c
	n = E
	o = g
	goto a
ax:
	cB = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[306])))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
ay:
	cC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[305])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a6 == 0 {
		goto az
	}
	cE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	y = cE
aA:
	if y == 0 {
		i = s
		j = h
		k = e
		l = c
		n = E
		o = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	F = m.Env.PyObject_VectorcallMethod(m, cH, b+96, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	bb = 0
	if F != 0 {
		goto aB
	}
	i = bb
	j = h
	k = e
	l = c
	n = E
	o = 0
	goto a
az:
	cF = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	y = cF
	goto aA
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cI = m.G17
	if bc == cI {
		t = F
		goto g
	}
	bd = m.G5
	if F == bd {
		t = bd
		goto g
	}
	be = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, be+24481, b+48)
	a = m.M
	i = bb
	j = h
	k = e
	l = c
	n = E
	o = F
	goto a
B:
	ae = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ae == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(cV))) = u
	R = ae
	S = d
	goto S
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, as, b0, K, at, ab, au, ac, av, b1, b2, ad, aw, ae, ax int32
	var L, b3, b4, b5, b6, b7, ay, af, ag, az, b8, aA, aB, ah, v, w int32
	var b9, ca, cb, cc, aC, aD, ai, x, cd, aj, ce, B, aE, aF, cf, cg int32
	var ch, aG, j, ci, cj, ak, al, aH, aI, aJ, aK, y, aL, C, aM, ck int32
	var e, aN, aO, aP, aQ, cl, aR, cm, aS, cn, co, k, aT, aU, aV, cp int32
	var cq, cr, cs, ct, cu, cv, o, aW, aX, cw, aY, cx, aZ, cy, cz, a0 int32
	var a1, a2, a3, cA, a4, cB, a5, cC, cD, f, a6, cE, cF, a7, a8, a9 int32
	var N, cG, ba, cH, am, O, P, Q, bb, R, c, D, h, i, cI, cJ int32
	var bc, cK, an, bd, ao, be, bf, ap, aq, bg, bh, cL, cM, cN, bi, bj int32
	var bk, bl, d, E, bm, bn, cO, bo, cP, bp, cQ, cR, p, bq, br, bs int32
	var bt, bu, cS, bv, cT, bw, cU, cV, g, bx, cW, cX, by, S, bz, cY int32
	var cZ, c0, c1, T, bA, bB, bC, bD, bE, bF, bG, bH, q, l, r, s int32
	var bI, bJ, F, G, H, bK, bL, z, A, bM, c2, U, ar, V, bN, t int32
	var u, bO, bP, n, W, bQ, bR, X, bS, bT, I, Y, c3, c4, c5, Z int32
	var bU, bV, aa, bW, bX, bY, J int32
	var c6 int64
	_, _, _ = b5, ct, c5
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	as = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	c6 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	if l3 == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto t
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 90739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 24710
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, L+98279, b+16)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	bY = m.G1
	Fn8378(m, bY+90645, 530, bY+1789)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 90739
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 24710
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, Y+98279, b+48)
	a = m.M
	goto e
N:
	I = v + 2
	goto b
O:
	I = v + 3
	goto b
h:
	aD = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[309])))
	aj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[310])))
	ce = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cd, aj, ce)
	a = m.M
	if B == 0 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
	j = B
v:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cj = m.G43
	if ci == cj {
		goto Q
	}
	y = 0
	aL = -2147483647
	C = j
	aM = b + 76
R:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	e = Fn8385(m, C, aM, aL)
	a = m.M
	if y == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if e == 0 {
		goto n
	}
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[311])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto S
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, x, aR)
	a = m.M
	k = cn
T:
	if k != 0 {
		goto U
	}
	z = 0
	A = 533
c:
	bM = m.G1
	Fn8378(m, bM+90645, A, bM+1789)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	U = z
	ar = c2
	V = 0
V:
	if 1073741823 < ar {
		t = U
		u = V
		goto o
	}
	bN = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		t = U
		u = V
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = U
	u = V
o:
	if t == 0 {
		n = u
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		n = u
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		n = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		J = n
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		J = n
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		J = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = n
	goto g
x:
	ay = (2 - l2) & 3
	if ay == 0 {
		ah = l2
		goto W
	}
	af = l2
	ag = b + 88 + l2<<2
	az = ay
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b8 == 0 {
		I = af
		goto b
	}
	aA = af + 1
	aB = az + -1
	if aB != 0 {
		af = aA
		ag = ag + 4
		az = aB
		goto X
	}
	ah = aA
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = ah
	w = b + 88 + ah<<2
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b9 == 0 {
		I = v
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ca != 0 {
		goto Z
	}
	I = v + 1
	goto b
K:
	b6 = m.G1
	b7 = Fn8419(m, l3, at, b+72, b+88, l2, K, b6+90739)
	a = m.M
	if b7 < 0 {
		goto e
	}
	goto x
t:
	if l2 != 2 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	goto h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	b1 = m.G1
	b2 = Fn8419(m, l3, at, b+72, b+88, l2, K, b1+90739)
	a = m.M
	if b2 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	goto u
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cb == 0 {
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cc == 0 {
		goto O
	}
	aC = v + 4
	if aC != 2 {
		v = aC
		w = w + 16
		goto Y
	}
	goto h
q:
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		z = F
		A = G
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		z = F
		A = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = F
	A = G
	goto c
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if s == 0 {
		z = q
		A = r
		goto c
	}
	F = q
	G = r
	H = s
	goto q
z:
	q = bF
	l = bG
	r = bH
	s = 0
	goto a
n:
	bE = m.G1
	Fn8378(m, bE+90645, 532, bE+1789)
	a = m.M
	n = 0
	goto i
P:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ae
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aF, cg)
	a = m.M
	if ch == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aG = Fn8384(m, aj)
	a = m.M
	if aG == 0 {
		goto n
	}
	j = aG
	goto v
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	y = al
	aL = 2
	C = ak
	aM = b + 72
	goto R
S:
	co = m.Env.PyObject_GetAttr(m, x, aR)
	a = m.M
	k = co
	goto T
U:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV != 0 {
		goto ai
	}
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+67404, b)
	a = m.M
aj:
	bF = 0
	bG = k
	bH = 533
	goto z
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cw = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[311])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aZ == 0 {
		goto al
	}
	cy = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, e, aY, o)
	a = m.M
	a0 = cy
am:
	a1 = 0
	if a1 <= a0 {
		goto an
	}
	F = a1
	G = 533
	H = o
	goto q
ai:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[312])))
	o = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	if o != 0 {
		goto ak
	}
	goto aj
al:
	cz = m.Env.PyObject_SetAttr(m, e, aY, o)
	a = m.M
	a0 = cz
	goto am
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[311])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a5 == 0 {
		goto ao
	}
	cC = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ai, a4)
	a = m.M
	f = cC
ap:
	if f != 0 {
		goto aq
	}
	z = 0
	A = 534
	goto c
ao:
	cD = m.Env.PyObject_GetAttr(m, ai, a4)
	a = m.M
	f = cD
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G20
	if a6 == cE {
		goto ar
	}
	cF = m.G21
	if a6 != cF {
		goto as
	}
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 <= 1073741823 {
		goto at
	}
	R = 0
	c = f
	D = 0
r:
	h = 0
	i = R
j:
	if D != 0 {
		goto au
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != cJ {
		goto av
	}
	if bc <= i {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cK+i<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if bd < 1073741824 {
		bf = bd
		ap = an
		goto D
	}
	aq = an
E:
	d = aq
	E = i + 1
aw:
	if h == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cO = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[311])))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bp == 0 {
		goto ax
	}
	cQ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, x, bo)
	a = m.M
	p = cQ
ay:
	bq = 535
	br = 0
	if p != 0 {
		goto az
	}
	q = d
	l = c
	r = bq
	s = br
	goto a
F:
	if 1073741823 < am {
		R = O
		c = P
		D = Q
		goto r
	}
	bb = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		R = O
		c = P
		D = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = O
	c = P
	D = Q
	goto r
as:
	N = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if N != 0 {
		goto aA
	}
	F = 0
	G = 534
	H = f
	goto q
at:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	a9 = 0
	am = a8
	O = a9
	P = f
	Q = a9
	goto F
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if ba == 0 {
		q = 0
		l = N
		r = 534
		s = f
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cH
	O = -1
	P = N
	Q = ba
	goto F
k:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto aB
	}
	t = h
	u = e
	goto o
au:
	bg = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bg != 0 {
		d = bg
		E = i
		goto aw
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto k
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn8457(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto aC
	}
	bF = h
	bG = c
	bH = 534
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	aq = ap
	goto E
av:
	if bc <= i {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		aq = ao
		goto E
	}
	bf = be
	ap = ao
	goto D
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aB:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	U = h
	ar = bl
	V = e
	goto V
ax:
	cR = m.Env.PyObject_GetAttr(m, x, bo)
	a = m.M
	p = cR
	goto ay
az:
	bs = m.Env.PySequence_Contains(m, p, d)
	a = m.M
	if !(0 <= bs) {
		q = d
		l = c
		r = bq
		s = p
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if bs != 0 {
		h = d
		i = E
		goto j
	}
	cS = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[311])))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if bw == 0 {
		goto aD
	}
	cU = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	g = cU
aE:
	bx = 536
	if g != 0 {
		goto aF
	}
	q = d
	l = c
	r = bx
	s = br
	goto a
aD:
	cV = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	g = cV
	goto aE
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = m.G20
	if cW != cX {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if by <= S {
		goto I
	}
	if S <= by>>1 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S + 1
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+S<<2))) = d
d:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		h = d
		i = E
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		h = d
		i = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = E
	goto j
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
J:
	q = d
	l = c
	r = bx
	s = g
	goto a
aG:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	T = m.Env.PyObject_VectorcallMethod(m, c1, b+72, int32(-2147483646), int32(0))
	a = m.M
	if T != 0 {
		goto aI
	}
	goto J
I:
	cZ = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cZ < 0 {
		goto J
	}
	goto d
	goto d
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bD, b, bE, V, W, ap, X, bF, bG, q, I, bH, bI, bJ, J int32
	var aq, h, bK, ar, bL, as, bM, K, bN, bO, bP, at, au, bQ, c, av int32
	var aw, bR, Y, bS, y, ax, ay, bT, bU, bV, az, n, bW, aA, bX, aB int32
	var bY, bZ, j, aC, aD, aE, b0, b1, r, k, aF, Z, aG, aH, aI, b2 int32
	var b3, b4, b5, aJ, aK, aL, aM, aN, b6, aa, b7, z, aO, aP, b8, b9 int32
	var ca, aQ, l, cb, aR, cc, aS, cd, ce, o, L, aT, cf, cg, ab, ac int32
	var aU, aV, aW, aX, aY, s, A, aZ, a0, N, a1, a2, a3, a4, a5, a6 int32
	var d, ch, ci, cj, ck, a7, a8, a9, ad, ba, cl, O, cm, P, cn, co int32
	var i, cp, B, cq, cr, ae, cs, ct, cu, bb, p, cv, cw, cx, cy, cz int32
	var af, bc, bd, cA, C, be, bf, cB, ag, bg, cC, cD, cE, bh, cF, bi int32
	var cG, cH, ah, t, cI, u, bj, cJ, cK, D, bk, bl, bm, cL, bn, cM int32
	var cN, ai, aj, bo, cO, cP, cQ, cR, Q, R, S, T, bp, bq, br, E int32
	var F, G, bs, bt, bu, ak, al, am, an, e, f, g, bv, v, w, x int32
	var bw, bx, by, bz, U, bA, bB, bC, H int32
	var cS int64
	_, _, _ = bJ, bP, cR
	ao = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	bE = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	if l3 == ao {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 98896
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+98279, b+16)
	a = m.M
b:
	bC = m.G1
	Fn9448(m, bC+83645, 85, bC+741)
	a = m.M
	H = 0
c:
	m.G0 = b + 96
	return H
o:
	if c != 0 {
		goto M
	}
	av = 0
	e = av
	f = av
	g = 86
a:
	bv = m.G1
	Fn9448(m, bv+83645, g, bv+741)
	a = m.M
	v = e
	w = f
	x = 0
p:
	if v == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		H = x
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		H = x
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		H = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = x
	goto c
N:
	bQ = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	c = bQ
	goto o
O:
	if q == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
h:
	bK = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[315])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if as == 0 {
		goto N
	}
	bM = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	c = bM
	goto o
m:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	h = J
	goto h
n:
	X = 0
	bF = m.G1
	bG = Fn9537(m, l3, l1+l2<<2, b+80, X, b+76, l2, V, bF+84124, X)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bG < X {
		goto O
	}
	if l2 != 0 {
		h = q
		goto h
	}
	if q != 0 {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 98896
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, I+98279, b+48)
	a = m.M
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto n
M:
	aw = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[316])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[317])))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Y, bS)
	a = m.M
	if y == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		n = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	n = y
q:
	bW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[318])))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aB == 0 {
		goto S
	}
	bY = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, aA)
	a = m.M
	j = bY
T:
	if j != 0 {
		goto U
	}
	E = c
	F = n
	G = 87
r:
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if bs <= 1073741823 {
		goto V
	}
	e = E
	f = 0
	g = G
	goto a
s:
	e = c
	f = 0
	g = 87
	goto a
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto W
	}
	bT = m.G11
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ay, bU)
	a = m.M
	if bV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	az = Fn9455(m, Y)
	a = m.M
	if az == 0 {
		goto s
	}
	n = az
	goto q
S:
	bZ = m.Env.PyObject_GetAttr(m, n, aA)
	a = m.M
	j = bZ
	goto T
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = ak
	f = am
	g = an
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	r = 0
	k = m.Env.PyObject_VectorcallMethod(m, b1, b+80, int32(-2147483646), r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	Z = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		aH = Z
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
Y:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		e = c
		f = r
		g = 87
		goto a
	}
	b2 = m.G31
	if k == b2 {
		goto u
	}
	b3 = m.G30
	if k == b3 {
		goto u
	}
	b4 = m.G5
	if k != b4 {
		goto Z
	}
u:
	b5 = m.G31
	aK = base.B2i32(k == b5)
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aK == 0 {
		goto ab
	}
	d = c
k:
	ch = m.G31
	if d == ch {
		goto w
	}
	ci = m.G30
	if d == ci {
		goto w
	}
	cj = m.G5
	if d != cj {
		goto ac
	}
w:
	ck = m.G31
	ba = base.B2i32(d == ck)
ad:
	cl = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[320])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if ba == 0 {
		goto ae
	}
	if P == 0 {
		goto af
	}
	cn = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, O)
	a = m.M
	i = cn
ag:
	if i == 0 {
		goto x
	}
	cp = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[321])))
	cq = m.G5
	if B != cq {
		goto ah
	}
	cr = m.G5
	if i != cr {
		goto d
	}
	C = 1
e:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if C == 0 {
		goto ai
	}
	cB = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[322])))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		t = ag
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[322])))
	t = cD
z:
	cI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[323])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	D = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483645), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if D != 0 {
		goto ak
	}
	e = d
	f = t
	g = 91
	goto a
x:
	e = d
	f = r
	g = 90
	goto a
B:
	v = d
	w = t
	x = br
	goto p
C:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		e = Q
		f = S
		g = T
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq == 0 {
		ak = Q
		al = R
		am = S
		an = T
		goto i
	}
	e = Q
	f = S
	g = T
	goto a
Z:
	aJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto aa
	}
	Q = c
	R = k
	S = 0
	T = 87
	goto C
al:
	if L <= 1073741823 {
		goto am
	}
	e = c
	f = r
	g = 88
	goto a
ab:
	aN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[316])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[317])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aa, b7)
	a = m.M
	if z == 0 {
		goto an
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		l = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	l = z
D:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[325])))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto ao
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l, aR)
	a = m.M
	o = cd
ap:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto al
	}
	if 1073741823 < L {
		goto E
	}
	aT = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = m.G43
	if cf == cg {
		goto aq
	}
	aY = b + 84
	s = 0
	A = o
	aZ = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	a0 = 0
	N = Fn9439(m, A, aY, aZ, a0)
	a = m.M
	if s == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if N != 0 {
		goto as
	}
	e = c
	f = 0
	g = 88
	goto a
an:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto G
	}
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aP, b9)
	a = m.M
	if ca != 0 {
		goto at
	}
	e = c
	f = r
	g = 88
	goto a
G:
	aQ = Fn9455(m, aa)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto D
	}
	e = c
	f = r
	g = 88
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ao:
	ce = m.Env.PyObject_GetAttr(m, l, aR)
	a = m.M
	o = ce
	goto ap
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aY = b + 80
	s = ac
	A = ab
	aZ = 2
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		d = N
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		d = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = N
	goto k
ac:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto ad
	}
	e = d
	f = 0
	g = 89
	goto a
am:
	a8 = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	a9 = 88
	ad = 0
	if a8 == ad {
		ak = c
		al = l
		am = ad
		an = a9
		goto i
	}
	e = c
	f = ad
	g = a9
	goto a
aw:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bo+24481, b)
	a = m.M
	Q = d
	R = D
	S = t
	T = 91
	goto C
ae:
	if P == 0 {
		goto ax
	}
	cM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, O)
	a = m.M
	ai = cM
ay:
	aj = 0
	if ai == aj {
		goto az
	}
	v = d
	w = aj
	x = ai
	goto p
af:
	co = m.Env.PyObject_GetAttr(m, h, O)
	a = m.M
	i = co
	goto ag
aA:
	cA = m.Env.PyUnicode_Equal(m, i, B)
	a = m.M
	C = base.B2i32(cA != 0)
	goto e
d:
	bb = 90
	p = m.Env.PyObject_RichCompare(m, i, B, int32(2))
	a = m.M
	if p != 0 {
		goto aB
	}
	E = d
	F = i
	G = bb
	goto r
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G35
	if ae == cs {
		goto d
	}
	ct = m.G36
	if ae != ct {
		goto aC
	}
	if i != B {
		goto d
	}
	C = 1
	goto e
aC:
	cu = m.G17
	if ae != cu {
		goto d
	}
	if i != B {
		goto aA
	}
	C = 1
	goto e
aB:
	cv = m.G31
	if p == cv {
		goto I
	}
	cw = m.G30
	if p == cw {
		goto I
	}
	cx = m.G5
	if p != cx {
		goto aD
	}
I:
	cy = m.G31
	af = base.B2i32(p == cy)
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if 0 <= af {
		C = af
		goto e
	}
	E = d
	F = i
	G = bb
	goto r
aD:
	cz = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	af = cz
	goto aE
ai:
	cE = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[320])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bi == 0 {
		goto aF
	}
	cG = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, h, bh)
	a = m.M
	ah = cG
aG:
	if ah == 0 {
		goto x
	}
	t = ah
	goto z
aF:
	cH = m.Env.PyObject_GetAttr(m, h, bh)
	a = m.M
	ah = cH
	goto aG
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = m.G17
	if bm == cL {
		br = D
		goto B
	}
	bn = m.G5
	if D != bn {
		goto aw
	}
	br = bn
	goto B
ax:
	cN = m.Env.PyObject_GetAttr(m, h, O)
	a = m.M
	ai = cN
	goto ay
az:
	e = d
	f = aj
	g = 92
	goto a
V:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = 0
	if bt != 0 {
		e = E
		f = bu
		g = G
		goto a
	}
	ak = E
	al = F
	am = bu
	an = G
	goto i
}
