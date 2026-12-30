//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p102"
	"unsafe"
)

func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, J, bN, K, L, ad, N, ae, O, af, P, ag, bO, ah, bP int32
	var ai, bQ, aj, bR, ak, s, al, bS, am, bT, an, t, bU, Q, bV, R int32
	var u, ao, ap, v, aq, S, T, U, ar, V, as, bW, at, bX, au, W int32
	var bY, av, bZ, aw, o, b0, ax, ay, b1, b2, b3, j, k, g, b4, b5 int32
	var b6, c, az, aA, aB, aC, w, X, b7, b8, b9, aD, aE, ca, cb, e int32
	var aF, aG, aH, aI, aJ, cc, cd, x, aK, Y, aL, aM, aN, aO, aP, ce int32
	var aQ, cf, aR, cg, ch, aS, ci, aT, cj, aU, ck, cl, aV, cm, aW, cn int32
	var aX, co, cp, aY, h, cq, aZ, cr, a0, cs, ct, a1, a2, a3, a4, cu int32
	var Z, cv, p, a5, a6, cw, cx, cy, a7, f, cz, cA, aa, ab, a8, a9 int32
	var ba, bb, bc, q, bd, l, ac, i, be, bf, bg, bh, cB, bi, cC, bj int32
	var cD, cE, bk, bl, bm, bn, bo, bp, y, z, bq, br, d, bs, n, A int32
	var bt, bu, B, bv, bw, C, bx, by, D, bz, bA, bB, E, cF, cG, cH int32
	var F, bC, bD, G, bE, bF, H, bG, bH, I, bI, bJ, bK, r int32
	var bL, cI, cJ int64
	_, _, _ = b0, b3, cH
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	J = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ax = o + 6718
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto J
	}
	ay = 4
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, o+124398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bK = m.G1
	Fn1486(m, bK+90701, 198, bK+4243)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, E+124398, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto L
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+51173)
	a = m.M
	d = 204
a:
	bs = m.G1
	Fn1486(m, bs+90701, d, bs+4243)
	a = m.M
	n = 0
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		r = n
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		r = n
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		r = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = n
	goto d
n:
	R = 0
	switch l2 + -2 {
	case 0:
		S = R
		T = R
		goto u
	case 1:
		ap = R
		goto v
	case 2:
		goto M
	default:
		goto G
	}
o:
	bO = m.G1
	ah = 0
	bP = Fn1535(m, l3, l1+l2<<2, b+64, b+96, l2, K, bO+93776, ah)
	a = m.M
	if bP < ah {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		s = ai
		goto N
	}
	bQ = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aj {
		goto O
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aj + 1
O:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	s = ak
N:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		t = al
		goto P
	}
	bS = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < am {
		goto Q
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = am + 1
Q:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	t = an
P:
	if 1 < uint32(l2) {
		j = t
		k = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto s
	}
	Q = l2 + 1
	if Q == 2 {
		j = t
		k = s
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bV == 0 {
		bB = Q
		goto s
	}
	j = t
	k = s
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto q
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto r
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bW = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < at {
		goto Y
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	W = au
X:
	if S != 0 {
		j = S
		k = W
		goto b
	}
	bY = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < av {
		goto Z
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = av + 1
Z:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	j = aw
	k = W
	goto b
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	S = ap
	T = v
	goto u
M:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	ap = u
	goto v
H:
	ax = o + 7192
	goto I
J:
	ay = 2
	goto K
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = b + 68
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	if X != b7 {
		goto ad
	}
	aD = 24
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(w+aD)))
	if aE == 0 {
		goto w
	}
	ca = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, aB, -2147483646, 0)
	a = m.M
	e = ca
af:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aH = 204
	if e == 0 {
		d = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ag:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, cd, b+64, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	Y = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		aM = Y
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if x == 0 {
		d = aH
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ce = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[6])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aR == 0 {
		goto ai
	}
	cg = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, aA)
	a = m.M
	aS = cg
aj:
	if 0 <= aS {
		goto ak
	}
	d = 205
	goto a
w:
	cb = m.Env.PyObject_VectorcallDict(m, w, aB, int32(-2147483646), int32(0))
	a = m.M
	e = cb
	goto af
ad:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if b8&8 == 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aD = b9
	goto ae
ai:
	ch = m.Env.PyObject_SetAttr(m, c, aQ, aA)
	a = m.M
	aS = ch
	goto aj
ak:
	ci = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[7])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aU == 0 {
		goto al
	}
	ck = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, k)
	a = m.M
	aV = ck
am:
	if 0 <= aV {
		goto an
	}
	d = 206
	goto a
al:
	cl = m.Env.PyObject_SetAttr(m, c, aT, k)
	a = m.M
	aV = cl
	goto am
an:
	cm = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[8])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aX == 0 {
		goto ao
	}
	co = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, j)
	a = m.M
	aY = co
ap:
	if 0 <= aY {
		goto aq
	}
	d = 207
	goto a
ao:
	cp = m.Env.PyObject_SetAttr(m, c, aW, j)
	a = m.M
	aY = cp
	goto ap
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 208
		goto a
	}
	cq = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[9])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if a0 == 0 {
		goto ar
	}
	cs = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, h)
	a = m.M
	a1 = cs
as:
	if 0 <= a1 {
		goto at
	}
	y = h
	z = 208
au:
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		d = z
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
ar:
	ct = m.Env.PyObject_SetAttr(m, c, aZ, h)
	a = m.M
	a1 = ct
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a4 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[10])))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[11])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cu, Z, cv)
	a = m.M
	if p == 0 {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		f = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
	f = p
A:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G12
	if cz == cA {
		goto aw
	}
	bc = b + 68
	q = f
	bd = -2147483648
	l = 0
ax:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn1478(m, q, bc, bd, ac)
	a = m.M
	if l == ac {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if i != 0 {
		goto ay
	}
	d = 209
	goto a
av:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto C
	}
	cw = m.G22
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, a6, cx)
	a = m.M
	if cy != 0 {
		goto az
	}
	d = 209
	goto a
C:
	a7 = Fn1488(m, Z)
	a = m.M
	if a7 != 0 {
		f = a7
		goto A
	}
	d = 209
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a8 + 1
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bc = b + 64
	q = aa
	bd = 1
	l = ab
	goto ax
ay:
	cB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+76))
	if bj == 0 {
		goto aC
	}
	cD = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, i)
	a = m.M
	bk = cD
aD:
	if 0 <= bk {
		goto aE
	}
	y = i
	z = 209
	goto au
aC:
	cE = m.Env.PyObject_SetAttr(m, c, bi, i)
	a = m.M
	bk = cE
	goto aD
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = bn
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = bp
	goto t
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, L, bN, N, O, af, P, ag, Q, ah, R, ai, bO, aj, bP int32
	var ak, bQ, al, bR, am, u, an, bS, ao, bT, ap, v, bU, S, bV, T int32
	var w, aq, ar, x, as, U, V, W, at, X, au, bW, av, bX, aw, Y int32
	var bY, ax, bZ, ay, o, b0, az, aA, b1, b2, b3, p, q, g, b4, b5 int32
	var b6, e, aB, b7, aC, aD, y, Z, b8, b9, ca, aE, aF, cb, cc, c int32
	var aG, aH, k, aI, cd, h, aJ, ce, cf, z, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, cg, aa, ch, r, aT, aU, ci, cj, ck, aV, aW, ab, aX int32
	var aY, aZ, f, cl, cm, ac, ad, a0, a1, a2, a3, a4, s, a5, l, ae int32
	var i, a6, a7, a8, a9, cn, ba, co, bb, cp, cq, bc, bd, be, j, cr int32
	var bf, cs, bg, ct, cu, bh, bi, bj, cv, bk, cw, bl, cx, cy, cz, cA int32
	var bm, bn, bo, bp, A, B, bq, br, d, bs, n, C, bt, bu, D, bv int32
	var bw, E, bx, by, F, bz, bA, bB, G, cB, cC, cD, H, bC, bD, I int32
	var bE, bF, J, bG, bH, K, bI, bJ, bK, t int32
	var bL, cE, cF int64
	_, _, _ = b0, b3, cD
	bM = m.G0
	b = bM - 112
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	L = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	cE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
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
		goto p
	case 3:
		goto q
	case 4:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	b0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto J
	}
	az = o + 6718
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 2 {
		goto L
	}
	aA = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, o+124398, b)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bK = m.G1
	Fn1486(m, bK+90648, 565, bK+4243)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27538
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, G+124398, b+32)
	a = m.M
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto N
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+51173)
	a = m.M
	d = 571
a:
	bs = m.G1
	Fn1486(m, bs+90648, d, bs+4243)
	a = m.M
	n = 0
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		t = n
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		t = n
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = n
	goto d
m:
	T = 0
	switch l2 + -2 {
	case 0:
		U = T
		V = T
		goto t
	case 1:
		ar = T
		goto u
	case 2:
		goto O
	default:
		goto I
	}
n:
	bO = m.G1
	aj = 0
	bP = Fn1535(m, l3, l1+l2<<2, b+64, b+96, l2, N, bO+93776, aj)
	a = m.M
	if bP < aj {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		u = ak
		goto P
	}
	bQ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < al {
		goto Q
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = al + 1
Q:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	u = am
P:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		v = an
		goto R
	}
	bS = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ao {
		goto S
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ao + 1
S:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	v = ap
R:
	if 1 < uint32(l2) {
		p = v
		q = u
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		bB = l2
		goto r
	}
	S = l2 + 1
	if S == 2 {
		p = v
		q = u
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bV == 0 {
		bB = S
		goto r
	}
	p = v
	q = u
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto n
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto q
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	bW = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto aa
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
aa:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	Y = aw
Z:
	if U != 0 {
		p = U
		q = Y
		goto b
	}
	bY = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ax {
		goto ab
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ax + 1
ab:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	p = ay
	q = Y
	goto b
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	U = ar
	V = x
	goto t
O:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ar = w
	goto u
J:
	az = o + 7192
	goto K
L:
	aA = 2
	goto M
N:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = b + 68
	aD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	if Z != b8 {
		goto af
	}
	aE = 24
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(y+aE)))
	if aF == 0 {
		goto v
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, aC, -2147483646, 0)
	a = m.M
	c = cb
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	k = 571
	if c == 0 {
		d = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cd = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[13])))
	if h == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ + 1
ak:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[5])))
	z = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), h)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if z == 0 {
		d = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aa, ch)
	a = m.M
	if r == 0 {
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		f = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
	f = r
B:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = m.G12
	if cl == cm {
		goto am
	}
	a4 = b + 68
	s = f
	a5 = -2147483648
	l = 0
an:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn1478(m, s, a4, a5, ae)
	a = m.M
	if l == ae {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if i != 0 {
		goto ao
	}
	d = 572
	goto a
v:
	cc = m.Env.PyObject_VectorcallDict(m, y, aC, int32(-2147483646), int32(0))
	a = m.M
	c = cc
	goto ah
af:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if b9&8 == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aE = ca
	goto ag
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		d = k
		goto a
	}
	ab = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		aY = ab
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		d = k
		goto a
	}
	aY = aX
ap:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
al:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto D
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aU, cj)
	a = m.M
	if ck != 0 {
		goto aq
	}
	d = 572
	goto a
D:
	aV = Fn1488(m, aa)
	a = m.M
	if aV != 0 {
		f = aV
		goto B
	}
	d = 572
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
am:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
as:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a4 = b + 64
	s = ac
	a5 = 1
	l = ad
	goto an
ao:
	cn = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[14])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if bb == 0 {
		goto at
	}
	cp = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, e, ba, i)
	a = m.M
	bc = cp
au:
	if 0 <= bc {
		goto av
	}
	A = i
	B = 572
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		d = B
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = B
	goto a
at:
	cq = m.Env.PyObject_SetAttr(m, e, ba, i)
	a = m.M
	bc = cq
	goto au
av:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		d = 573
		goto a
	}
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[15])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if bg == 0 {
		goto ax
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, e, bf, j)
	a = m.M
	bh = ct
ay:
	if 0 <= bh {
		goto az
	}
	A = j
	B = 573
	goto aw
ax:
	cu = m.Env.PyObject_SetAttr(m, e, bf, j)
	a = m.M
	bh = cu
	goto ay
az:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cv = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if bl == 0 {
		goto aA
	}
	cx = m.G5
	cy = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, e, bk, cx)
	a = m.M
	bm = cy
aB:
	if 0 <= bm {
		goto aC
	}
	d = 574
	goto a
aA:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, e, bk, cz)
	a = m.M
	bm = cA
	goto aB
aC:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = bn
		goto s
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = bp
	goto s
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, ba, b, c, Y, i, n, Z, o, aa, p, ab, q, ac, r, ad int32
	var s, ae, t, af, u, ag, v, ah, w, ai, bb, bc, x, aj, y, z int32
	var A, ak, al, am, B, C, bd, an, ao, be, bf, D, ap, E, aq, bg int32
	var ar, bh, bi, bj, bk, as, bl, bm, bn, F, at, bo, bp, au, bq, br int32
	var bs, bt, av, bu, bv, bw, bx, aw, by, bz, bA, bB, ax, bC, bD, bE int32
	var bF, ay, bG, bH, bI, bJ, az, bK, bL, bM, bN, aA, bO, bP, aB, G int32
	var aC, H, bQ, aD, aE, I, d, e, bR, bS, bT, bU, aF, J, aG, K int32
	var aH, L, aI, N, aJ, O, aK, P, aL, Q, aM, R, aN, S, aO, T int32
	var aP, bV, bW, aQ, bX, bY, bZ, U, aR, b0, b1, aS, b2, b3, b4, b5 int32
	var aT, b6, b7, b8, b9, aU, ca, cb, cc, cd, aV, ce, cf, cg, ch, aW int32
	var ci, cj, ck, cl, aX, cm, cn, co, cp, aY, cq, cr, f, cs, aZ, a0 int32
	var ct, cu, cv, cw, a1, cx, V, j, a2, a3, cy, a4, g, k, cz, cA int32
	var cB, W, l, a5, a6, a7, a8, a9 int32
	var h, cC, cD, cE, cF, cG, cH int64
	_, _, _ = cs, cv, cB
	X = 0
	ba = m.G0
	b = ba - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	c = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == X {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27538
	cs = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	aZ = f + 6718
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 2 {
		goto D
	}
	a0 = 10
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, f+124398, b)
	a = m.M
c:
	W = 0
F:
	l = *(*int32)(unsafe.Add(a, uint32(b+112+W)))
	if l == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	a7 = W + 4
	if a7 != 44 {
		W = a7
		goto F
	}
	a8 = m.G1
	Fn2087(m, a8+50136, 349, a8+4378)
	a = m.M
	a9 = 0
G:
	m.G0 = b + 160
	return a9
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27538
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, k+124398, b+32)
	a = m.M
	goto c
H:
	g = e + 2
	goto a
I:
	g = e + 3
	goto a
b:
	cw = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a1 {
		goto J
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = a1 + 1
J:
	V = 0
K:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+V)))
	if j == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	cy = m.G5
	a4 = V + 4
	if a4 != 44 {
		V = a4
		goto K
	}
	a9 = cy
	goto G
f:
	switch l2 + -2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto L
	default:
		goto A
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto M
	}
	x = l2 << 2
	aj = l1 + x
	y = b + 64 + x
	z = 0
N:
	A = z << 2
	ak = *(*int32)(unsafe.Add(a, uint32(l3+16+A)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto O
	}
	am = al
	B = b + 112 + x
	C = y + 4
P:
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if bd == ak {
		goto Q
	}
	an = 4
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if ao != 0 {
		am = ao
		B = B + an
		C = C + an
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	be = m.G1
	bf = Fn2190(m, ak, b+64, y, b+156, be+50163)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto R
	}
y:
	ar = z + 1
	if ar != i {
		z = ar
		goto N
	}
S:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		goto T
	}
	bk = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < as {
		goto U
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = as + 1
U:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn != 0 {
		goto V
	}
	F = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
V:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		goto X
	}
	bp = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < au {
		goto Y
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = au + 1
Y:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs != 0 {
		goto Z
	}
	bt = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto aa
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
aa:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bw != 0 {
		goto ab
	}
	bx = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aw {
		goto ac
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aw + 1
ac:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA != 0 {
		goto ad
	}
	bB = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ax {
		goto ae
	}
	bC = m.G18
	*(*int32)(unsafe.Add(a, uint32(bC))) = ax + 1
ae:
	bD = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE != 0 {
		goto af
	}
	bF = m.G18
	ay = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ay {
		goto ag
	}
	bG = m.G18
	*(*int32)(unsafe.Add(a, uint32(bG))) = ay + 1
ag:
	bH = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bI != 0 {
		goto ah
	}
	bJ = m.G18
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < az {
		goto ai
	}
	bK = m.G18
	*(*int32)(unsafe.Add(a, uint32(bK))) = az + 1
ai:
	bL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bM != 0 {
		goto aj
	}
	bN = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aA {
		goto ak
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aA + 1
ak:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
aj:
	if 1 < l2 {
		goto b
	}
	aB = (2 - l2) & 3
	if aB == 0 {
		I = l2
		goto al
	}
	G = b + 112 + l2<<2
	aC = aB
	H = l2
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bQ == 0 {
		g = H
		goto a
	}
	aD = H + 1
	aE = aC + -1
	if aE != 0 {
		G = G + 4
		aC = aE
		H = aD
		goto am
	}
	I = aD
al:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 112 + I<<2
	e = I
an:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR == 0 {
		g = e
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bS != 0 {
		goto ao
	}
	g = e + 1
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	goto i
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	goto k
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	goto l
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	goto n
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	goto o
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	goto p
M:
	bh = m.G1
	bi = Fn2192(m, l3, b+64, b+112, l2, i, bh+50163, 1)
	a = m.M
	if bi < 0 {
		goto c
	}
	goto S
R:
	E = *(*int32)(unsafe.Add(a, uint32(aj+A)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
az:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+bg<<2))) = E
	goto y
Q:
	D = *(*int32)(unsafe.Add(a, uint32(aj+A)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto y
ao:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bT == 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bU == 0 {
		goto I
	}
	aF = e + 4
	if aF != 2 {
		d = d + 16
		e = aF
		goto an
	}
	goto b
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bV != 0 {
		goto aD
	}
	bW = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aQ {
		goto aE
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aQ + 1
aE:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ != 0 {
		goto aF
	}
	U = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b0 != 0 {
		goto aH
	}
	b1 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aS {
		goto aI
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aS + 1
aI:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 != 0 {
		goto aJ
	}
	b5 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aT {
		goto aK
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT + 1
aK:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b8 != 0 {
		goto aL
	}
	b9 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aU {
		goto aM
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aU + 1
aM:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cc != 0 {
		goto aN
	}
	cd = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aV {
		goto aO
	}
	ce = m.G18
	*(*int32)(unsafe.Add(a, uint32(ce))) = aV + 1
aO:
	cf = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cg != 0 {
		goto aP
	}
	ch = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		goto aQ
	}
	ci = m.G18
	*(*int32)(unsafe.Add(a, uint32(ci))) = aW + 1
aQ:
	cj = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
aP:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		goto aR
	}
	cl = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aX {
		goto aS
	}
	cm = m.G18
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX + 1
aS:
	cn = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
aR:
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if co != 0 {
		goto b
	}
	cp = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aY {
		goto aT
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aY + 1
aT:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto u
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	goto w
L:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	goto x
B:
	aZ = f + 7192
	goto C
D:
	a0 = 2
	goto E
}
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cf, b, aA, cg, ae, ch, z, aB, ci, aC, aD, cj, ck, cl, af, cm int32
	var A, ag, aE, cn, co, aF, cp, ah, cq, B, aG, aH, cr, cs, ct, aI int32
	var k, aJ, cu, ai, cv, C, aK, aL, cw, cx, cy, aM, g, cz, aN, cA int32
	var aO, cB, cC, l, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cD, aY, cE int32
	var aj, cF, D, aZ, a0, cG, cH, cI, a1, cJ, ak, cK, E, a2, a3, cL int32
	var cM, cN, a4, e, a5, cO, al, cP, F, a6, a7, cQ, cR, cS, a8, u int32
	var cT, cU, am, an, a9, ba, bb, bc, G, bd, v, be, cV, cW, i, bf int32
	var bg, bh, bi, bj, bk, bl, cX, ao, cY, H, bm, bn, cZ, c0, c1, bo int32
	var h, c2, c3, ap, aq, bp, bq, br, bs, n, bt, bu, w, c4, c5, o int32
	var bv, T, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, j, bH, c6 int32
	var ar, c7, I, bI, bJ, c8, c9, da, bK, f, bL, db, as, dc, J, bM int32
	var bN, dd, de, df, bO, x, dg, dh, at, au, bP, bQ, bR, bS, K, bT int32
	var y, bU, di, dj, bV, bW, bX, bY, bZ, b0, b1, b2, av, b3, aw, ax int32
	var ay, U, V, W, X, Y, az, b4, b5, L, N, O, P, Q, Z, aa int32
	var ab, ac, ad, b6, b7, p, q, r, s, b8, b9, ca, cb, c, d, cc int32
	var R, S, cd, ce, t int32
	cf = m.G0
	b = cf - 16
	m.G0 = b
	aA = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	ae = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ae, ch)
	a = m.M
	if z == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB < 1073741824 {
		goto S
	}
	ci = m.G5
	if z == ci {
		goto f
	}
	j = 0
c:
	bH = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[23])))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[26])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c6, ar, c7)
	a = m.M
	if I == 0 {
		goto T
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		f = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
	f = I
m:
	bL = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[23])))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[24])))
	dc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, db, as, dc)
	a = m.M
	if J == 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		x = J
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bM + 1
	x = J
n:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = m.G12
	if dg == dh {
		goto V
	}
	K = f
	bT = b + 8
	y = 0
	bU = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	bV = Fn2073(m, K, bT, bU)
	a = m.M
	if y == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	if bV != 0 {
		R = j
		S = bV
		goto X
	}
q:
	c = j
	d = 607
a:
	cc = m.G1
	Fn2087(m, cc+44220, d, cc+4378)
	a = m.M
	R = c
	S = 0
X:
	if R == 0 {
		t = S
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		t = S
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		t = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	t = S
b:
	m.G0 = b + 16
	return t
r:
	c = 0
	d = 598
	goto a
s:
	c = 0
	d = 601
	goto a
d:
	if q == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if s == 0 {
		c = p
		d = r
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		c = p
		d = r
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		c = p
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = p
	d = r
	goto a
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		p = aa
		q = ab
		r = ac
		s = ad
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		p = aa
		q = ab
		r = ac
		s = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	p = aa
	q = ab
	r = ac
	s = ad
	goto d
e:
	if L == 0 {
		p = N
		q = O
		r = P
		s = Q
		goto d
	}
	Z = L
	aa = N
	ab = O
	ac = P
	ad = Q
	goto t
u:
	az = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		L = V
		N = W
		O = X
		P = Y
		Q = az
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		L = V
		N = W
		O = X
		P = Y
		Q = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = V
	N = W
	O = X
	P = Y
	Q = az
	goto e
i:
	U = k
	V = aw
	W = 0
	X = ax
	Y = ay
	goto u
v:
	b3 = 0
	aw = b3
	ax = b3
	ay = 601
	goto i
w:
	c = 0
	d = 602
	goto a
j:
	c = 0
	d = 604
	goto a
x:
	av = 0
	Z = e
	aa = av
	ab = av
	ac = 604
	ad = av
	goto t
f:
	aF = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
	ah = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[25])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if B == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		k = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aG + 1
	k = B
y:
	aJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	ai = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[28])))
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ai, cv)
	a = m.M
	if C == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		g = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aK + 1
	g = C
z:
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[29])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aO == 0 {
		goto aa
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	l = cB
ab:
	aP = 601
	if l != 0 {
		goto ac
	}
	aw = g
	ax = 0
	ay = aP
	goto i
A:
	if 1073741823 < ag {
		goto B
	}
	aE = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	cn = m.G5
	if A == cn {
		goto f
	}
	j = 0
	goto c
R:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aD, ck)
	a = m.M
	if cl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	af = Fn2090(m, ae)
	a = m.M
	if af == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	A = af
	ag = cm
	goto A
S:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	A = z
	ag = aC
	goto A
B:
	co = m.G5
	if A == co {
		goto f
	}
	j = 0
	goto c
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ae
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aH, cs)
	a = m.M
	if ct == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aI = Fn2090(m, ah)
	a = m.M
	if aI == 0 {
		goto s
	}
	k = aI
	goto y
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto af
	}
	cw = m.G22
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aL, cx)
	a = m.M
	if cy == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aM = Fn2090(m, ai)
	a = m.M
	if aM == 0 {
		goto v
	}
	g = aM
	goto z
aa:
	cC = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	l = cC
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aS = 0
	aT = m.Env.PySequence_Contains(m, l, k)
	a = m.M
	if aT < aS {
		aw = aS
		ax = l
		ay = aP
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	cD = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[23])))
	if aT != 0 {
		goto ag
	}
	cE = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[30])))
	cF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, aY, aj, cF)
	a = m.M
	if D == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		t = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ + 1
	t = D
	goto b
ag:
	cJ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[31])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, aY, ak, cK)
	a = m.M
	if E == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		e = E
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
	e = E
F:
	a5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[25])))
	cP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cO, al, cP)
	a = m.M
	if F == 0 {
		goto aj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		u = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a6 + 1
	u = F
G:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G12
	if cT == cU {
		goto ak
	}
	G = e
	bd = -2147483646
	v = 0
	be = b + 8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	i = Fn2073(m, G, be, bd)
	a = m.M
	if v == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if i == 0 {
		goto j
	}
	bl = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ao, cY)
	a = m.M
	if H == 0 {
		goto am
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		h = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
	h = H
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G12
	if c2 == c3 {
		goto an
	}
	n = 0
	bt = b + 8
	bu = -2147483647
	w = h
ao:
	c4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c5 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[34])))
	if o == 0 {
		bD = n
		bE = w
		goto ap
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bv + 1
aq:
	T = m.Env.PyObject_Vectorcall(m, w, bt, bu, o)
	a = m.M
	if n == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if T != 0 {
		goto ar
	}
	bC = 0
	bD = bC
	bE = bC
ap:
	L = bD
	N = i
	O = 0
	P = 605
	Q = bE
	goto e
ah:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto as
	}
	cG = m.G22
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, a0, cH)
	a = m.M
	if cI == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a1 = Fn2090(m, aj)
	a = m.M
	if a1 == 0 {
		goto w
	}
	t = a1
	goto b
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto at
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a3, cM)
	a = m.M
	if cN == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a4 = Fn2090(m, ak)
	a = m.M
	if a4 == 0 {
		goto j
	}
	e = a4
	goto F
aj:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, a7, cR)
	a = m.M
	if cS == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn2090(m, al)
	a = m.M
	if a8 == 0 {
		goto x
	}
	u = a8
	goto G
ak:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	G = am
	bd = 3
	v = an
	be = b + 4
	goto al
am:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto N
	}
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bn, c0)
	a = m.M
	if c1 != 0 {
		goto ax
	}
	c = i
	d = 605
	goto a
N:
	bo = Fn2090(m, ao)
	a = m.M
	if bo != 0 {
		h = bo
		goto J
	}
	c = i
	d = 605
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
an:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp + 1
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq + 1
az:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	n = aq
	bt = b + 4
	bu = 2
	w = ap
	goto ao
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		j = i
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = i
	goto c
P:
	b2 = 0
	U = f
	V = b2
	W = j
	X = b2
	Y = 607
	goto u
T:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aA
	}
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bJ, c9)
	a = m.M
	if da == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bK = Fn2090(m, ar)
	a = m.M
	if bK == 0 {
		goto q
	}
	f = bK
	goto m
U:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aB
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bN, de)
	a = m.M
	if df == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bO = Fn2090(m, as)
	a = m.M
	if bO == 0 {
		goto P
	}
	x = bO
	goto n
V:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bP + 1
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ + 1
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	K = at
	bT = b + 4
	y = au
	bU = 3
	goto W
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b1, b, s, b2, al, e, n, am, b3, b4, b5, b6, an, b7, b8 int32
	var b9, ao, ca, cb, ap, cc, aq, ar, as, at, t, au, av, cd, ce, Q int32
	var R, aw, ax, cf, F, G, z, S, T, o, ay, az, cg, H, ch, aA int32
	var aB, I, ci, aC, aD, aE, cj, ck, cl, c, aF, cm, d, J, cn, co int32
	var cp, aG, cq, aH, aI, cr, cs, ct, cu, aJ, aK, cv, aL, aM, cw, aN int32
	var cx, aO, cy, aP, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, U, cJ int32
	var aQ, cK, aR, aS, aT, cL, aU, aV, cM, aW, cN, aX, aY, cO, cP, aZ int32
	var cQ, a0, a1, u, A, cR, cS, a2, a3, cT, a4, cU, a5, cV, a6, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, k, a7, a8, w, v, a9 int32
	var ba, c7, V, c8, c9, bb, bc, f, bd, be, bf, bg, K, bh, bi, L int32
	var bj, bk, da, B, W, db, g, dc, h, dd, de, df, dg, bl, dh, bm int32
	var X, bn, Y, Z, bo, bp, aa, bq, di, C, br, ab, ac, bs, dj, bt int32
	var ad, x, dk, dl, dm, N, ae, bu, af, bv, dn, bw, ag, bx, do, by int32
	var D, ah, dp, ai, dq, i, bz, bA, dr, bB, j, bC, l, bD, bE, bF int32
	var bG, E, bH, bI, bJ, bK, p, q, r, bL, bM, bN, bO, bP, bQ, bR int32
	var ds, dt, y, bS, bT, du, dv, bU, bV, bW, bX, O, bY int32
	var dw, dx, bZ, aj, dy, b0, ak, dz float64
	_, _, _, _ = b5, b9, cH, c4
	P = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b2 != 0 {
		bY = P
		goto P
	}
	if l2 == 0 {
		goto d
	}
	al = 0
	e = m.Env.PyList_New(m, al)
	a = m.M
	if e == al {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if n != 0 {
		goto Q
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 117058
	b3 = m.G41
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, am+9011, b+16)
	a = m.M
	f = 0
a:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if da == 0 {
		goto R
	}
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if W != 0 {
		goto S
	}
	g = 0
T:
	dc = m.G25
	h = *(*int32)(unsafe.Add(a, uint32(dc)))
	if g == h {
		i = W
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto r
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if df&64 == 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if -1 < bl {
		goto D
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if dh&64 == 0 {
		goto D
	}
	bm = 1
	if g == h {
		C = bm
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if X == 0 {
		goto V
	}
	bn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 1 <= bn {
		goto W
	}
	br = 0
X:
	ai = br
E:
	if ai == 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)+88))
	i = dq
U:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = bz
	if i != 0 {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	p = bz
	q = bB
	r = dr
f:
	if r == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR + 48525
	ds = m.G6
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	y = m.Env.PyObject_CallFunction(m, dt, bR+27538, b)
	a = m.M
	if y != 0 {
		goto Z
	}
	if i == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT == 0 {
		bW = i
		goto F
	}
c:
	bX = m.G1
	Fn2443(m, bX+35791, 379, bX+3187)
	a = m.M
R:
	O = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2456(m, l0)
	a = m.M
	bY = O
P:
	m.G0 = b + 96
	return bY
Q:
	b6 = m.G5
	if n == b6 {
		an = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 20011
		b7 = m.G4
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, an+124562, b+32)
		a = m.M
		f = 0
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = m.G16
	cb = m.G1
	if ao == ca {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	cc = m.G35
	if ao != cc {
		goto ab
	}
aa:
	aq = m.Env.PyDict_Size(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		z = n
		S = 1
		T = aq
		goto G
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + as
	z = n
	S = as
	T = aq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	if z != 0 {
		o = z
		ay = S
		az = T
		goto k
	}
	f = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = Fn2564(m, o, az, b+88, b+84, b+80, ay)
	a = m.M
	switch cg + 1 {
	case 0:
		f = o
		goto a
	case 1:
		goto ac
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ch
	if H == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ci
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if I == aC {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[36])))
	c = m.Env.PyNumber_Add(m, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	if c == 0 {
		f = o
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aF != cm {
		goto ad
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G10
	if J != cn {
		goto ae
	}
	dw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(dw, dx))
	a = m.M
	k = co
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		f = o
		goto a
	}
	v = k
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c7 <= V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c8+V<<2))) = v
	goto k
J:
	o = t
	ay = at
	az = 0
	goto k
ab:
	if ap == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	at = 0
	t = m.Env.PyObject_VectorcallMethod(m, ap, b+92, int32(-2147483647), at)
	a = m.M
	if t != 0 {
		goto ah
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	f = au
	goto a
l:
	z = F
	S = 0
	T = G
	goto G
ag:
	cf = m.Env.PyObject_GetIter(m, n)
	a = m.M
	F = cf
	G = 0
	goto l
ah:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cd = m.G13
	if av == cd {
		goto J
	}
	ce = m.G14
	if av == ce {
		goto J
	}
	Q = m.Env.PyObject_GetIter(m, t)
	a = m.M
	R = 0
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		F = Q
		G = R
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		F = Q
		G = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	F = Q
	G = R
	goto l
ai:
	f = o
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	v = w
	goto H
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		O = e
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		O = e
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	O = e
	goto v
aj:
	c6 = m.Env.PyLong_FromSsize_t(m, aU+aR)
	a = m.M
	k = c6
	goto b
ak:
	c5 = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	k = c5
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	f = o
	goto a
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if a2 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto n
	}
	cT = m.G33
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cT != a4 {
		k = a4
		goto b
	}
	cU = m.G33
	a5 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a5 {
		goto n
	}
	cV = m.G33
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = a6
	if a6 != 0 {
		goto n
	}
	cW = m.G33
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 92
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+124702, b+64)
	a = m.M
	goto m
z:
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, dz))
	a = m.M
	k = cS
	goto b
al:
	b0 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b0, float64(-1)) != 0 {
		ak = b0
		goto z
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto m
	}
	ak = float64(-1)
	goto z
am:
	ak = base.F64_convert_i32_s(a0)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = u
	goto H
ad:
	cI = m.G26
	if aF != cI {
		goto ak
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G26
	if U != cJ {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aQ) {
		goto ao
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cK * (1 - aQ&3)
	if aR != 0 {
		goto ap
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aS {
		w = d
		goto g
	}
	u = d
	A = aS
	goto h
ae:
	cp = m.G26
	if J != cp {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto ar
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = cq * (1 - aG&3)
	if aH != 0 {
		goto as
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		w = c
		goto g
	}
	u = c
	A = aI
	goto h
aq:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ct&1 == 0 {
		goto A
	}
	cu = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	if aJ == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto A
	}
	cv = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = cv
	goto b
B:
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dy))
	a = m.M
	k = cs
	goto b
ar:
	bZ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bZ, float64(-1)) != 0 {
		aj = bZ
		goto B
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr != 0 {
		goto m
	}
	aj = float64(-1)
	goto B
as:
	aj = base.F64_convert_i32_s(aH)
	goto B
A:
	aL = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aL == 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto o
	}
	cw = m.G33
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cw != aN {
		k = aN
		goto b
	}
	cx = m.G33
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aO {
		goto o
	}
	cy = m.G33
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP
	if aP != 0 {
		goto o
	}
	cz = m.G33
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+124702, b+48)
	a = m.M
	goto m
an:
	cP = m.G10
	if U != cP {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aZ) {
		goto al
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = cQ * (1 - aZ&3)
	if a0 != 0 {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
		w = d
		goto g
	}
	u = d
	A = a1
	goto h
K:
	cN = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if aX == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto y
	}
	cO = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = cO
	goto b
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cM&1 == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		w = c
		goto g
	}
	u = c
	A = aW
	goto h
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aT) {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cL * (1 - aT&3)
	if aU != 0 {
		goto aj
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV < 1073741824 {
		u = c
		A = aV
		goto h
	}
	w = c
	goto g
af:
	c9 = m.Env.PyList_Append(m, e, v)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if c9 == 0 {
		goto k
	}
	goto ai
S:
	db = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = db
	goto T
r:
	dp = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ai = dp
	goto E
D:
	if bl&67108864 == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= ab {
		goto at
	}
	ah = 0
M:
	ai = ah
	goto E
e:
	br = C
	goto X
V:
	aa = g
au:
	if aa == 0 {
		goto av
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if bq != h {
		aa = bq
		goto au
	}
	C = bm
	goto e
W:
	Y = X + 16
	Z = bn + -1
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	bp = base.B2i32(bo == h)
	if bo == h {
		C = bp
		goto e
	}
	if Z != 0 {
		Y = Y + 4
		Z = Z + -1
		goto aw
	}
	C = bp
	goto e
av:
	di = m.G24
	C = base.B2i32(h == di)
	goto e
at:
	ac = h + 16
	bs = ab
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if g == dj {
		goto ay
	}
	bt = bs + -1
	if bt != 0 {
		ac = ac + 4
		bs = bt
		goto ax
	}
	ad = 0
az:
	x = *(*int32)(unsafe.Add(a, uint32(h+16+ad<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	if -1 < dl {
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if dm&64 == 0 {
		goto i
	}
	N = 1
	if g == x {
		D = N
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if ae == 0 {
		goto aA
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bu < 1 {
		goto i
	}
	af = ae + 16
	bv = bu
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if dn == x {
		D = N
		goto j
	}
	bw = bv + -1
	if bw == 0 {
		goto i
	}
	af = af + 4
	bv = bw
	goto aB
ay:
	ah = 1
	goto M
j:
	ah = D
	goto M
aC:
	D = 0
	goto j
i:
	by = ad + 1
	if by != ab {
		ad = by
		goto az
	}
	goto aC
aA:
	ag = g
aD:
	if ag == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bx != x {
		ag = bx
		goto aD
	}
	D = N
	goto j
aE:
	do = m.G24
	if x == do {
		D = N
		goto j
	}
	goto i
Y:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bC + 1
aF:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
N:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bE + 1
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aH:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = i
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		p = j
		q = 0
		r = E
		goto f
	}
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		p = j
		q = l
		r = E
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		p = j
		q = l
		r = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = j
	q = l
	r = E
	goto f
O:
	if l != 0 {
		goto aI
	}
	p = j
	q = 0
	r = E
	goto f
F:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto c
Z:
	m.Env.PyException_SetCause(m, y, i)
	a = m.M
	du = m.G6
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetObject(m, dv, y)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto c
	}
	bW = y
	goto F
}
func Fn4254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bI, b, bJ, S, T, ai, bK, bL, n, H, bM, bN, bO, I, aj int32
	var c, bP, ak, J, bQ, bR, bS, al, am, an, bT, bU, bV, bW, ao, U int32
	var ap, aq, bX, bY, d, ar, as, at, au, bZ, b0, b1, av, V, aw, ax int32
	var ay, az, b2, b3, b4, b5, b6, aA, W, b7, b8, z, aB, b9, K, X int32
	var aC, e, aD, ca, cb, r, Y, aE, aF, aG, cc, cd, ce, cf, cg, ch int32
	var ci, cj, aH, aI, ck, s, cl, k, aJ, aK, Z, aL, aM, cm, aN, cn int32
	var o, aO, co, cp, f, aP, aQ, aR, aS, aT, cq, cr, aU, cs, ct, aV int32
	var aW, aX, j, cu, aY, aZ, cv, cw, cx, cy, cz, a0, aa, L, ab, N int32
	var a1, a2, A, a3, a4, h, cA, cB, a5, a6, a7, a8, a9, cC, cD, cE int32
	var cF, ac, cG, O, ad, ba, g, cH, bb, bc, cI, cJ, cK, cL, bd, P int32
	var be, bf, bg, bh, bi, cM, cN, cO, cP, cQ, cR, cS, Q, bj, bk, i int32
	var bl, bm, bn, bo, t, bp, B, C, D, E, bq, br, bs, bt, bu, bv int32
	var u, v, F, bw, ae, w, x, y, bx, by, p, q, bz, bA, bB, cT int32
	var af, bC, cU, cV, l, R, bD, bE, G int32
	var cW, cX, cY, bF, ag, cZ, c0, bG, bH int64
	var c1, c2, c3, c4 float64
	_, _, _ = bO, bS, cQ
	ah = 0
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	bJ = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	if l3 == ah {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 54614
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 124857
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+124398, b+16)
	a = m.M
c:
	bB = m.G1
	Fn4106(m, bB+54607, 372, bB+3479)
	a = m.M
	G = 0
h:
	m.G0 = b + 96
	return G
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		G = l
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		G = l
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		G = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	G = l
	goto h
t:
	cT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[39])))
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bC {
		l = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bC + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[39])))
	l = cV
	goto a
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G26
	if an != bT {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = bU & 1
u:
	if U != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
N:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bY, b+80, int32(-2147483647), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d != 0 {
		goto O
	}
	at = 395
P:
	au = m.G1
	Fn4106(m, au+54607, at, au+3479)
	a = m.M
	l = 0
	goto a
Q:
	if n == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
j:
	bP = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[38])))
	if c != ak {
		goto L
	}
	goto t
r:
	if l2 != 1 {
		goto K
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	c = I
	goto j
s:
	bK = m.G1
	bL = Fn4198(m, l3, l1+l2<<2, b+80, b+76, l2, S, bK+54614)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL < 0 {
		goto Q
	}
	if l2 != 0 {
		c = n
		goto j
	}
	if n != 0 {
		c = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 54614
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 124857
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, H+124398, b+48)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto s
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G26
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[41])))
	if bZ != b0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V&1 == 0 {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto U
	}
	e = d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G26
	cb = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[42])))
	if aD != ca {
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y&1 == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		k = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	k = r
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aM = Z
		goto X
	}
	aL = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cm = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	o = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[44])))
	if o == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO + 1
Z:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[45])))
	f = m.Env.PyObject_VectorcallMethod(m, cp, b+80, int32(-2147483646), o)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if f != 0 {
		goto aa
	}
	t = 396
d:
	bp = m.G1
	Fn4106(m, bp+54607, t, bp+3479)
	a = m.M
ab:
	w = f
	x = 0
	y = k
m:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		p = w
		q = x
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		p = w
		q = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = w
	q = x
n:
	if p == 0 {
		l = q
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		l = q
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		l = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = q
	goto a
M:
	bV = m.G10
	if an == bV {
		c1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		U = base.F64_eq(c1, float64(0))
		goto u
	}
	bW = m.Env.PyObject_RichCompare(m, c, ak, int32(2))
	a = m.M
	ao = Fn4208(m, bW)
	a = m.M
	if 0 <= ao {
		U = ao
		goto u
	}
	at = 393
	goto P
e:
	bw = m.G1
	Fn4106(m, bw+54607, F, bw+3479)
	a = m.M
	ae = 0
	if v == ae {
		p = u
		q = ae
		goto n
	}
	w = u
	x = ae
	y = v
	goto m
A:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	u = bs
	v = bu
	F = bv
	goto e
o:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		u = B
		v = D
		F = E
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		u = B
		v = D
		F = E
		goto e
	}
	bs = B
	bt = C
	bu = D
	bv = E
	goto A
B:
	if 1073741823 < X {
		e = K
		goto l
	}
	aC = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		e = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = K
	goto l
i:
	if z != 0 {
		goto ac
	}
	aB = 0
	B = aB
	C = d
	D = aB
	E = 395
	goto o
ad:
	b8 = m.Env.PyLong_FromLong(m, int32(uint32(W)>>3))
	a = m.M
	z = b8
	goto i
k:
	b7 = m.Env.PyNumber_Rshift(m, d, av)
	a = m.M
	z = b7
	goto i
T:
	ay = V & 2
	az = int32(uint32(V) >> 3)
	if az == 1 {
		goto ae
	}
	if az != 2 {
		goto af
	}
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bF = cX<<30 | cY
	if ay != 0 {
		goto ag
	}
	ag = bF
ah:
	if ag < 0 {
		goto k
	}
	b2 = m.Env.PyLong_FromLongLong(m, int64(uint64(ag)>>3))
	a = m.M
	z = b2
	goto i
U:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	K = d
	X = ax
	goto B
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay != 0 {
		goto ai
	}
	W = aA
aj:
	if 0 <= W {
		goto ad
	}
	goto k
af:
	b3 = m.G26
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	z = b6
	goto i
ag:
	ag = 0 - bF
	goto ah
ai:
	W = 0 - aA
	goto aj
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = z
	X = b9
	goto B
C:
	t = 399
	goto d
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bo = m.G1
	Fn4106(m, bo+54607, 398, bo+3479)
	a = m.M
	goto ab
b:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if bl <= 1073741823 {
		goto al
	}
	w = i
	x = i
	y = k
	goto m
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if A != 0 {
		goto am
	}
	i = f
	goto b
F:
	if 1073741823 < ab {
		u = 0
		v = L
		F = N
		goto e
	}
	a1 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	a2 = 0
	if a1 != 0 {
		u = a2
		v = L
		F = N
		goto e
	}
	bs = a2
	bt = aa
	bu = L
	bv = N
	goto A
g:
	if s != 0 {
		k = s
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = e
	L = 0
	ab = cl
	N = 395
	goto F
an:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != 0 {
		goto ao
	}
	aI = aH
ap:
	ck = m.Env.PyLong_FromLong(m, aI+1)
	a = m.M
	s = ck
	goto g
V:
	ch = m.G10
	if aD != ch {
		goto aq
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_add(c2, float64(1)))
	a = m.M
	s = ci
	goto g
W:
	aF = Y & 2
	aG = int32(uint32(Y) >> 3)
	if aG == 1 {
		goto an
	}
	if aG != 2 {
		goto ar
	}
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bG = cZ<<30 | c0
	if aF != 0 {
		goto as
	}
	bH = bG
at:
	cc = m.Env.PyLong_FromLongLong(m, bH+1)
	a = m.M
	s = cc
	goto g
ar:
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, e, r)
	a = m.M
	s = cg
	goto g
as:
	bH = 0 - bG
	goto at
aq:
	cj = m.Env.PyNumber_Add(m, e, r)
	a = m.M
	s = cj
	goto g
ao:
	aI = 0 - aH
	goto ap
Y:
	aa = c
	L = k
	ab = aM
	N = 396
	goto F
aa:
	aT = 397
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[38])))
	aU = Fn4223(m, c, cr)
	a = m.M
	if aU < 0 {
		t = aT
		goto d
	}
	if aU == 0 {
		i = f
		goto b
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
	aV = Fn4206(m, k, ct)
	a = m.M
	if aV < 0 {
		t = aT
		goto d
	}
	if aV == 0 {
		i = f
		goto b
	}
	aW = 398
	aX = 1
	j = Fn4116(m, f, -1, aX)
	a = m.M
	if j == 0 {
		t = aW
		goto d
	}
	cu = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[46])))
	if j == aY {
		A = aX
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G26
	if aZ != cv {
		goto au
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cw&-6 != 8 {
		A = 0
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = base.B2i32(cx == 255)
	goto f
au:
	cy = m.G10
	if aZ == cy {
		c3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		A = base.F64_eq(c3, float64(255))
		goto f
	}
	cz = m.Env.PyObject_RichCompare(m, j, aY, int32(2))
	a = m.M
	a0 = Fn4208(m, cz)
	a = m.M
	if 0 <= a0 {
		A = a0
		goto f
	}
	B = f
	C = j
	D = k
	E = 398
	goto o
am:
	h = Fn4116(m, f, -2, 1)
	a = m.M
	if h == 0 {
		t = aW
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G26
	if cA != cB {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a5&1 == 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a6 <= 1073741823 {
		goto ax
	}
	g = h
p:
	cH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[38])))
	if g != bb {
		goto ay
	}
	P = 0
q:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if P != 0 {
		goto az
	}
	i = f
	goto b
H:
	if 1073741823 < ad {
		g = O
		goto p
	}
	ba = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		g = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = O
	goto p
I:
	if ac != 0 {
		goto aA
	}
	B = f
	C = h
	D = k
	E = 398
	goto o
av:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[47])))
	cF = m.Env.PyNumber_And(m, h, cE)
	a = m.M
	ac = cF
	goto I
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a5&2 == 0 {
		a9 = a8
		goto aB
	}
	a9 = 1073741824 - a8
aB:
	cC = m.Env.PyLong_FromLong(m, a9&128)
	a = m.M
	ac = cC
	goto I
ax:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	O = h
	ad = a7
	goto H
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	O = ac
	ad = cG
	goto H
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G26
	if bc == cI {
		cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
		P = (cJ ^ -1) & 1
		goto q
	}
	cK = m.G10
	if bc == cK {
		c4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		P = base.F64_ne(c4, float64(0))
		goto q
	}
	cL = m.Env.PyObject_RichCompare(m, g, bb, int32(3))
	a = m.M
	bd = Fn4208(m, cL)
	a = m.M
	if bd < 0 {
		goto ak
	}
	P = bd
	goto q
az:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bh == 0 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi != 0 {
		goto aD
	}
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	cN = m.G1
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+65605, b)
	a = m.M
	goto C
aD:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48])))
	Q = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, cS)
	a = m.M
	if Q == 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		i = Q
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		i = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Q
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(i))) = bl + 1
	w = i
	x = i
	y = k
	goto m
}
func Fn4304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, ae, bH, z, af, R, ag, S, ah, bI, bJ, T, ai, U, aj int32
	var A, bK, bL, bM, bN, bO, ak, V, W, al, bP, am, an, X, l, n int32
	var bQ, bR, bS, bT, ao, bU, ap, f, c, bV, aq, bW, bX, d, ar, bY int32
	var bZ, b0, b1, as, at, au, av, B, aw, b2, Y, b3, p, ax, ay, b4 int32
	var b5, b6, az, o, b7, b8, C, aA, aB, aC, aD, aE, aF, aG, b9, Z int32
	var ca, q, aH, aI, cb, cc, cd, aJ, g, aK, ce, aa, cf, r, aL, aM int32
	var cg, ch, ci, aN, h, s, aO, aP, aQ, aR, cj, ck, D, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, cl, cm, E, a0, a1, a2, a3, a4, a5, a6, cn int32
	var co, t, a7, a8, cp, cq, F, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, G, H, I, u, bp, bq, J, K, L int32
	var br, bs, i, j, bt, bu, ab, ac, e, bv, ad, bw, v, w, bx, by int32
	var k, N, bz, bA, x, O, cr, cs, ct, P, bB, bC, Q, bD, bE, bF int32
	var y int32
	var cu int64
	_, _ = bM, ct
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto m
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto n
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 12289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27538
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, A+124398, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	bF = m.G1
	Fn4106(m, bF+12273, 1067, bF+3479)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 12289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27538
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+124398, b+32)
	a = m.M
	goto d
Q:
	x = l + 2
	goto b
R:
	x = l + 3
	goto b
g:
	bU = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[51])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aq == 0 {
		goto S
	}
	bW = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bW
T:
	ar = 1068
	if d == 0 {
		e = ar
		goto a
	}
	bY = m.G18
	if d == bY {
		goto o
	}
	bZ = m.G17
	if d == bZ {
		goto o
	}
	b0 = m.G5
	if d != b0 {
		goto U
	}
o:
	b1 = m.G18
	at = base.B2i32(d == b1)
V:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		goto W
	}
	if 1073741823 < B {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
X:
	aw = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[53])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		o = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	o = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if C != 0 {
		goto Z
	}
	e = 1069
a:
	bv = m.G1
	Fn4106(m, bv+12273, e, bv+3479)
	a = m.M
	ad = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == ad {
		k = ad
		goto j
	}
	v = ad
	w = bw
t:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		k = v
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		k = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = v
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		y = k
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		y = k
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		y = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = k
	goto f
u:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto aa
	}
	V = l2
	W = b + 56 + l2<<2
	al = ak
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if bP == 0 {
		x = V
		goto b
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto ab
	}
	X = am
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 56 + X<<2
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ == 0 {
		x = l
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bR != 0 {
		goto ad
	}
	x = l + 1
	goto b
N:
	bN = m.G1
	bO = Fn4198(m, l3, af, b+64, b+56, l2, z, bN+12289)
	a = m.M
	if bO < 0 {
		goto d
	}
	goto u
m:
	if l2 != 2 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto g
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bI = m.G1
	bJ = Fn4198(m, l3, af, b+64, b+56, l2, z, bI+12289)
	a = m.M
	if bJ < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bS == 0 {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bT == 0 {
		goto R
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto ac
	}
	goto g
S:
	bX = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bX
	goto T
k:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = ac
	goto a
h:
	if i == 0 {
		e = j
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		e = j
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		e = j
		goto a
	}
	ab = i
	ac = j
	goto k
v:
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		i = J
		j = K
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		i = J
		j = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = J
	j = K
	goto h
l:
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if I == 0 {
		i = G
		j = H
		goto h
	}
	J = G
	K = H
	L = I
	goto v
x:
	bo = 0
	G = bo
	H = 1069
	I = bo
	u = c
	goto l
y:
	J = 0
	K = 1071
	L = c
	goto v
z:
	G = 0
	H = 1071
	I = c
	u = g
	goto l
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= 1073741823 {
		goto aj
	}
	e = 1074
	goto a
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		e = ar
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	bk = 1068
	if bj == 0 {
		ab = d
		ac = bk
		goto k
	}
	e = bk
	goto a
U:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto ak
	}
	at = as
	goto V
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if E != 0 {
		goto am
	}
	e = 1073
	goto a
B:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto c
W:
	if 1073741823 < B {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
an:
	aG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[56])))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Z, ca)
	a = m.M
	if q == 0 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
	g = q
C:
	aK = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[52])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if r == 0 {
		goto ap
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		h = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	h = r
D:
	s = Fn4217(m, g, h, 0)
	a = m.M
	if s != 0 {
		goto aq
	}
	G = h
	H = 1071
	I = c
	u = g
	goto l
Y:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ar
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	az = Fn4119(m, Y)
	a = m.M
	if az == 0 {
		goto x
	}
	o = az
	goto q
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF == 0 {
		aY = C
		goto B
	}
	goto c
ao:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aI, cc)
	a = m.M
	if cd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn4119(m, Z)
	a = m.M
	if aJ == 0 {
		goto y
	}
	g = aJ
	goto C
ap:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto at
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aM, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aN = Fn4119(m, aa)
	a = m.M
	if aN == 0 {
		goto z
	}
	h = aN
	goto D
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if D == 0 {
		e = 1071
		goto a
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
	aY = D
	goto B
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
av:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	t = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if t == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if F == 0 {
		e = 1074
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		v = bf
		w = c
		goto t
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	v = bh
	w = c
	goto t
aj:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1074
	if bm != 0 {
		e = bn
		goto a
	}
	ab = c
	ac = bn
	goto k
}
func Fn4415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b0, b, S, b1, T, U, aq, ar, b2, b3, as, b4, at, b5, au int32
	var V, av, b6, w, aw, W, ax, b7, x, ay, X, az, b8, aA, b9, aB int32
	var Y, aC, ca, aD, cb, cc, cd, y, aE, ce, z, aF, cf, aG, cg, aH int32
	var ch, A, ci, cj, ck, B, aI, aJ, C, aK, aL, D, aM, aN, E, aO int32
	var aP, F, aQ, aR, aS, Z, aa, ab, ac, aT, cl, cm, aU, cn, co, G int32
	var cp, cq, o, ad, aV, aW, aX, cr, ae, cs, p, aY, aZ, ct, cu, cv int32
	var a0, d, cw, a1, cx, a2, cy, cz, e, a3, a4, a5, cA, cB, af, ag int32
	var a6, a7, a8, a9, ba, q, l, bb, n, bc, bd, be, bf, bg, cC, ah int32
	var cD, r, bh, bi, cE, cF, cG, bj, f, cH, cI, ai, aj, bk, bl, bm int32
	var bn, i, bo, g, bp, cJ, j, bq, c, br, bs, bt, bu, bv, bw, bx int32
	var by, cK, cL, bz, bA, ak, bB, bC, bD, bE, al, am, an, H, bF, bG int32
	var I, J, K, bH, bI, s, L, bJ, ao, bK, bL, t, u, bM, bN, k int32
	var bO, h, N, bP, bQ, O, bR, bS, P, bT, bU, Q, bV, bW, R, bX int32
	var bY, v int32
	var bZ, cM, cN int64
	_ = ck
	ap = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	S = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	cM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == ap {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T <= -1 {
		goto a
	}
	if T == 0 {
		goto r
	}
	if l2 != 1 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	ar = 0
	b2 = m.G1
	b3 = Fn4198(m, l3, l1+l2<<2, b+64, b+32|4, ar, T, b2+27074)
	a = m.M
	if b3 < ar {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if as != 0 {
		V = as
		goto I
	}
	b4 = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < at {
		goto J
	}
	b5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b5))) = at + 1
J:
	au = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	V = au
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		W = av
		goto K
	}
	b6 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	W = w
K:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax != 0 {
		X = ax
		goto M
	}
	b7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[64])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	X = x
M:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		Z = W
		aa = V
		ab = X
		ac = az
		goto t
	}
	b8 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aA {
		goto O
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA + 1
O:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	Z = W
	aa = V
	ab = X
	ac = aB
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if cm&16 == 0 {
		goto P
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	G = 1912
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	o = Fn4115(m, cq, b+68, -2147483647)
	a = m.M
	if o == aU {
		k = G
		goto b
	}
	ad = 0
	Fn4154(m, o, ad, ad, ad)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		k = G
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		k = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = G
b:
	bO = m.G1
	Fn4106(m, bO+27067, k, bO+3479)
	a = m.M
	h = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if R == 0 {
		v = h
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		v = h
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		v = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	v = h
d:
	m.G0 = b + 96
	return v
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aS = m.G1
	Fn4106(m, aS+27067, 1909, aS+3479)
	a = m.M
	v = 0
	goto d
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 27074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 124857
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+124398, b)
	a = m.M
	goto a
r:
	if l2 != 1 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	ca = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aD {
		goto R
	}
	cb = m.G18
	*(*int32)(unsafe.Add(a, uint32(cb))) = aD + 1
R:
	cc = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[63])))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	cf = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aG {
		goto U
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aG + 1
U:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	ch = m.G18
	Z = y
	aa = ch
	ab = z
	ac = aH
	goto t
P:
	aX = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[65])))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ae, cs)
	a = m.M
	if p == 0 {
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		d = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
	d = p
u:
	cw = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[66])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a2 == 0 {
		goto W
	}
	cy = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	e = cy
X:
	if e != 0 {
		goto Y
	}
	a3 = 0
	al = a3
	am = a3
	an = 1913
	H = d
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if am == 0 {
		s = al
		L = an
		goto m
	}
	I = al
	J = am
	K = an
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		s = I
		L = K
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		s = I
		L = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = I
	L = K
m:
	bJ = m.G1
	Fn4106(m, bJ+27067, L, bJ+3479)
	a = m.M
	ao = 0
	if s == ao {
		h = ao
		goto c
	}
	t = s
	u = ao
w:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		h = u
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
V:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto x
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aZ, cu)
	a = m.M
	if cv != 0 {
		goto ab
	}
	k = 1913
	goto b
x:
	a0 = Fn4119(m, ae)
	a = m.M
	if a0 != 0 {
		d = a0
		goto u
	}
	k = 1913
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cz = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	e = cz
	goto X
y:
	bL = m.G1
	Fn4106(m, bL+27067, bK, bL+3479)
	a = m.M
	t = n
	u = 0
	goto w
n:
	bK = 1914
	goto y
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G12
	if cA == cB {
		goto ac
	}
	ba = b + 68
	q = e
	l = 0
	bb = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	n = Fn4115(m, q, ba, bb)
	a = m.M
	if l == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if n != 0 {
		goto ae
	}
	k = 1913
	goto b
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ba = b + 64
	q = af
	l = ag
	bb = 2
	goto ad
ae:
	bg = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ah, cD)
	a = m.M
	if r == 0 {
		goto ah
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		f = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bh + 1
	f = r
C:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = m.G12
	if cH == cI {
		goto ai
	}
	i = f
	bo = b + 64 | 4
	g = 0
	bp = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cJ = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[68])))
	if j == 0 {
		goto ak
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
al:
	c = m.Env.PyObject_Vectorcall(m, i, bo, bp, j)
	a = m.M
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
am:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483647), by)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto q
	}
	ak = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		bC = ak
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB
an:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if bz != 0 {
		t = n
		u = bz
		goto w
	}
	bK = 1915
	goto y
ah:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ao
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bi, cF)
	a = m.M
	if cG == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bj = Fn4119(m, ah)
	a = m.M
	if bj == 0 {
		goto n
	}
	f = bj
	goto C
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	i = ai
	bo = b + 64
	g = aj
	bp = 2
	goto aj
ak:
	bE = 1914
	if g == 0 {
		I = n
		J = i
		K = bE
		goto aa
	}
	al = n
	am = i
	an = bE
	H = g
	goto Z
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bD, b, ac, L, N, ad, O, ae, P, af, bE, bF, ag, bG, ah int32
	var bH, ai, B, bI, Q, bJ, C, aj, R, S, ak, T, al, bK, am, bL int32
	var an, t, bM, ao, ap, bN, bO, bP, d, c, aq, ar, U, bQ, bR, bS int32
	var n, bT, bU, j, u, as, at, bV, bW, au, bX, av, bY, bZ, q, b0 int32
	var b1, aw, ax, b2, ay, b3, az, b4, b5, V, aA, aB, h, aC, b6, W int32
	var b7, v, aD, X, aE, Y, b8, o, aF, b9, ca, aG, aH, aI, aJ, aK int32
	var aL, cb, cc, cd, aM, aN, aO, aP, aQ, g, ce, cf, cg, ch, aR, aS int32
	var aT, k, w, l, ci, cj, Z, aa, aU, aV, aW, aX, x, aY, r, aZ int32
	var i, a0, a1, a2, a3, a4, a5, a6, a7, ck, cl, a8, a9, ab, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, e, f, bj, y, z, bk, bl, bm, s int32
	var p, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, bv, G, cm, cn int32
	var co, H, bw, bx, I, by, bz, J, bA, bB, bC, A int32
	var cp, cq int64
	_, _, _ = bM, bP, co
	K = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == K {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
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
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 36700
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	bM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto N
	}
	ao = t + 6718
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 2 {
		goto P
	}
	ap = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, t+124398, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bC = m.G1
	Fn5180(m, bC+36660, 33, bC+3137)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 36700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27538
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, G+124398, b+32)
	a = m.M
	goto g
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	bS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	n = Fn5171(m, bR, b+64, 1, bS, 2)
	a = m.M
	if n == 0 {
		goto f
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	j = Fn5172(m, n, bU)
	a = m.M
	if j == 0 {
		goto S
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bV = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	switch bV + 1 {
	case 0:
		e = c
		f = 63
		goto a
	case 1:
		h = c
		goto w
	default:
	}
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[76])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if av == 0 {
		goto T
	}
	bY = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	q = bY
U:
	if q != 0 {
		goto V
	}
	e = c
	f = 64
a:
	bj = m.G1
	Fn5180(m, bj+36660, f, bj+3137)
	a = m.M
	y = e
	z = 0
x:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		s = y
		p = z
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		s = y
		p = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = y
	p = z
k:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		A = p
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		A = p
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	A = p
	goto e
q:
	switch l2 + -2 {
	case 0:
		R = K
		goto z
	case 1:
		goto W
	default:
		goto M
	}
r:
	bE = m.G1
	bF = Fn5221(m, l3, l1+l2<<2, b+64, b+80, l2, L, bE+36700)
	a = m.M
	if bF < 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		B = ag
		goto X
	}
	bG = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ah {
		goto Y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ah + 1
Y:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	B = ai
X:
	if 1 < uint32(l2) {
		d = B
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bI == 0 {
		bv = l2
		goto u
	}
	Q = l2 + 1
	if Q == 2 {
		d = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+80+Q<<2)))
	if bJ == 0 {
		bv = Q
		goto u
	}
	d = B
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	goto s
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto t
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	if R != 0 {
		d = R
		goto b
	}
	bK = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < am {
		goto ae
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	d = an
	goto b
W:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	R = C
	goto z
N:
	ao = t + 7192
	goto O
P:
	ap = 2
	goto Q
f:
	bm = m.G1
	Fn5180(m, bm+36660, 61, bm+3137)
	a = m.M
	s = c
	p = 0
	goto k
A:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	e = bg
	f = bi
	goto a
n:
	ce = m.G18
	if d == ce {
		goto B
	}
	cf = m.G17
	if d == cf {
		goto B
	}
	cg = m.G5
	if d != cg {
		goto ag
	}
B:
	ch = m.G18
	aS = base.B2i32(d == ch)
ah:
	if aS == 0 {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	l = d
c:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = m.G12
	if ci == cj {
		goto aj
	}
	x = g
	aY = b + 68
	r = 0
	aZ = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	i = Fn5183(m, x, aY, aZ)
	a = m.M
	if r == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a6 = 69
	if i == 0 {
		e = h
		f = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a7 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a8 = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto p
	}
	ab = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		bb = ab
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba
am:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if a8 == 0 {
		e = h
		f = a6
		goto a
	}
	y = h
	z = a8
	goto x
an:
	if Y <= 1073741823 {
		goto ao
	}
	e = c
	f = 67
	goto a
S:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
ap:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto E
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aL, cc)
	a = m.M
	if cd != 0 {
		goto aq
	}
	e = h
	f = 69
	goto a
ar:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		Y = X
		goto as
	}
	aE = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Y = aE
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[78])))
	if o == 0 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
at:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[79])))
	aG = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483646), o)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto F
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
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
	if aG != 0 {
		y = c
		z = aG
		goto x
	}
	e = c
	f = 67
	goto a
w:
	aC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b6, W, b7)
	a = m.M
	if v == 0 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		g = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	g = v
	goto n
T:
	bZ = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	q = bZ
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto H
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if b1&268435456 == 0 {
		goto ar
	}
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[76])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if az == 0 {
		goto au
	}
	b4 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	V = b4
av:
	if V != 0 {
		goto aw
	}
	e = c
	f = 65
	goto a
au:
	b5 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	V = b5
	goto av
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto I
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	h = V
	goto w
E:
	aM = Fn5182(m, W)
	a = m.M
	if aM != 0 {
		g = aM
		goto n
	}
	e = h
	f = 69
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ao:
	aP = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	aQ = 67
	if aP != 0 {
		e = c
		f = aQ
		goto a
	}
	bg = c
	bh = c
	bi = aQ
	goto A
J:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd <= 1073741823 {
		goto ax
	}
	e = h
	f = 69
	goto a
ag:
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR < 0 {
		goto J
	}
	aS = aR
	goto ah
ai:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	if w == 1073741823 {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	goto c
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
az:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	x = Z
	aY = b + 64
	r = aa
	aZ = 3
	goto ak
ax:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 69
	if be != 0 {
		e = h
		f = bf
		goto a
	}
	bg = h
	bh = g
	bi = bf
	goto A
}
func Fn5528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bF, b, aj, C, ak, R, al, S, am, T, an, bG, bH, U, ao int32
	var V, ap, W, aq, D, bI, bJ, bK, bL, bM, ar, as, X, Y, bN, Z int32
	var aa, l, n, bO, bP, bQ, bR, at, bS, au, av, f, s, bT, aw, bU int32
	var bV, c, ax, bW, bX, bY, bZ, ay, az, aA, k, aB, b0, aC, b1, aD int32
	var b2, b3, g, aE, t, ab, d, b4, aF, b5, ac, b6, u, aG, aH, b7 int32
	var b8, b9, aI, h, ca, cb, ad, ae, aJ, aK, aL, aM, v, o, aN, aO int32
	var E, aP, aQ, aR, aS, aT, aU, cc, aV, cd, aW, ce, cf, p, aX, aY int32
	var cg, aZ, ch, af, ci, w, a0, a1, cj, ck, cl, a2, e, cm, a3, cn int32
	var a4, co, cp, q, cq, cr, ag, ah, a5, a6, a7, a8, r, x, a9, ba int32
	var F, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, G, H, I int32
	var bn, bo, i, j, bp, y, z, bq, br, J, bs, bt, K, bu, bv, L int32
	var bw, bx, A, N, cs, ct, cu, O, by, bz, P, bA, bB, Q, bC, bD int32
	var bE, B int32
	var cv, cw int64
	_, _ = bK, cu
	ai = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ai {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27538
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+124398, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bE = m.G1
	Fn5391(m, bE+56179, 222, bE+2478)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27538
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+124398, b+32)
	a = m.M
	goto d
L:
	A = n + 2
	goto c
M:
	A = n + 3
	goto c
N:
	A = l2 + Y
	goto c
g:
	bS = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[84])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aw == 0 {
		goto O
	}
	bU = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, s, au)
	a = m.M
	c = bU
P:
	ax = 232
	if c != 0 {
		goto Q
	}
	i = 0
	j = ax
a:
	bp = m.G1
	Fn5391(m, bp+56179, j, bp+2478)
	a = m.M
	y = i
	z = 0
R:
	if y == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		B = z
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		B = z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		B = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = z
	goto f
v:
	ar = 3
	as = l2 & ar
	if as == ar {
		aa = l2
		goto S
	}
	X = b + 64 + l2<<2
	Y = 0
T:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if bN == 0 {
		goto N
	}
	Z = Y + 1
	if as^Z != 3 {
		X = X + 4
		Y = Z
		goto T
	}
	aa = l2 + Z
S:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + aa<<2
	n = aa
U:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO == 0 {
		A = n
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bP != 0 {
		goto V
	}
	A = n + 1
	goto c
I:
	bL = m.G1
	bM = Fn5500(m, l3, ak, b+80, b+64, l2, C, bL+56206)
	a = m.M
	if bM < 0 {
		goto d
	}
	goto v
s:
	if l2 != 3 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bG = m.G1
	bH = Fn5500(m, l3, ak, b+80, b+64, l2, C, bG+56206)
	a = m.M
	if bH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto t
J:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto u
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bQ == 0 {
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bR == 0 {
		goto M
	}
	at = n + 4
	if at != 3 {
		l = l + 16
		n = at
		goto U
	}
	goto g
O:
	bV = m.Env.PyObject_GetAttr(m, s, au)
	a = m.M
	c = bV
	goto P
Q:
	bW = m.G18
	if c == bW {
		goto w
	}
	bX = m.G17
	if c == bX {
		goto w
	}
	bY = m.G5
	if c != bY {
		goto ac
	}
w:
	bZ = m.G18
	aA = base.B2i32(c == bZ)
ad:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		goto ae
	}
	if 1073741823 < k {
		goto x
	}
	aB = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	b0 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[84])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aD == 0 {
		goto af
	}
	b2 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	g = b2
ag:
	aE = 0
	if g == aE {
		i = aE
		j = ax
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	if t == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t == 0 {
		ab = g
		goto y
	}
	d = g
b:
	b4 = m.G5
	if d == b4 {
		goto n
	}
	aF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[85])))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[86])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ac, b6)
	a = m.M
	if u == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		h = u
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	h = u
z:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cb = m.G12
	if ca == cb {
		goto ai
	}
	v = h
	o = 0
	aN = b + 80 | 4
	aO = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	E = Fn5388(m, v, aN, aO)
	a = m.M
	if o == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if E == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[87])))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto ak
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, f, aV)
	a = m.M
	p = ce
al:
	if p != 0 {
		goto am
	}
	i = d
	j = 235
	goto a
B:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		i = H
		j = I
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		i = H
		j = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	j = I
	goto a
ac:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ay <= az {
		aA = az
		goto ad
	}
	G = c
	H = ay
	I = 232
	goto B
y:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ab
	goto b
ae:
	if 1073741823 < k {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = c
		goto b
	}
	ab = c
	goto y
af:
	b3 = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	g = b3
	goto ag
p:
	i = d
	j = 234
	goto a
ah:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto an
	}
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aH, b8)
	a = m.M
	if b9 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aI = Fn5394(m, ac)
	a = m.M
	if aI == 0 {
		goto p
	}
	h = aI
	goto z
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	v = ad
	o = ae
	aN = b + 80
	aO = 4
	goto aj
ak:
	cf = m.Env.PyObject_GetAttr(m, f, aV)
	a = m.M
	p = cf
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cg = m.G5
	if p == cg {
		goto h
	}
	aZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[85])))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	ci = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ch, af, ci)
	a = m.M
	if w == 0 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		e = w
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
	e = w
E:
	cm = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[87])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a4 == 0 {
		goto ar
	}
	co = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	q = co
as:
	if q != 0 {
		goto at
	}
	G = e
	H = d
	I = 236
	goto B
q:
	i = d
	j = 236
	goto a
h:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		bm = bj
		goto au
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	bm = bl
au:
	y = d
	z = bm
	goto R
aq:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto av
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a1, ck)
	a = m.M
	if cl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a2 = Fn5394(m, af)
	a = m.M
	if a2 == 0 {
		goto q
	}
	e = a2
	goto E
ar:
	cp = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	q = cp
	goto as
at:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G12
	if cq == cr {
		goto aw
	}
	r = 0
	x = e
	a9 = b + 80 | 4
	ba = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	F = Fn5388(m, x, a9, ba)
	a = m.M
	if r == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if F == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto h
aw:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	r = ah
	x = ag
	a9 = b + 80
	ba = 4
	goto ax
}
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b1, b, at, I, au, Y, av, Z, aw, aa, ax, b2, b3, ab, ay int32
	var ac, az, ad, aA, J, b4, b5, b6, b7, b8, aB, aC, ae, af, b9, ag int32
	var ah, r, s, ca, cb, cc, cd, aD, t, aE, ce, cf, ai, cg, ch, u int32
	var aF, aG, v, aH, c, aI, aJ, aK, aL, aM, aN, aO, ci, cj, ck, cl int32
	var aP, aQ, cm, aR, K, cn, co, cp, aS, g, w, h, aT, cq, cr, aU int32
	var aV, aW, L, N, aj, cs, aX, ak, d, O, j, P, ct, cu, aY, cv int32
	var al, aZ, am, a0, an, a1, ao, a2, a3, cw, cx, cy, a4, a5, a6, cz int32
	var cA, i, ap, a7, a8, a9, cB, cC, ba, cD, cE, bb, bc, bd, be, bf int32
	var D, aq, bg, bh, bi, bj, bk, cF, cG, E, bl, bm, bn, bo, bp, bq int32
	var br, bs, F, cH, bt, Q, cI, cJ, cK, bu, ar, cL, bv, bw, bx, x int32
	var y, z, k, A, l, n, o, p, q, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, e, f, bL, B, C, bM, bN, R, bO, bP int32
	var S, bQ, bR, T, bS, bT, G, U, cM, cN, cO, V, bU, bV, W, bW int32
	var bX, X, bY, bZ, b0, H int32
	var cP, cQ int64
	_, _ = b6, cO
	as = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	if l3 == as {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto r
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 74406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27538
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, J+124398, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	b0 = m.G1
	Fn6224(m, b0+74361, 396, b0+3705)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 74406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, U+124398, b+32)
	a = m.M
	goto d
N:
	G = s + 2
	goto b
O:
	G = s + 3
	goto b
P:
	G = l2 + af
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = m.Env.PyObject_VectorcallMethod(m, ch, b+80, int32(-2147483647), ai)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if u != 0 {
		goto R
	}
	e = ai
	f = 408
a:
	bL = m.G1
	Fn6224(m, bL+74361, f, bL+3705)
	a = m.M
	B = e
	C = 0
v:
	if B == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		H = C
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		H = C
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		H = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = C
	goto f
w:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ah = l2
		goto S
	}
	ae = b + 56 + l2<<2
	af = 0
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 == 0 {
		goto P
	}
	ag = af + 1
	if aC^ag != 3 {
		ae = ae + 4
		af = ag
		goto T
	}
	ah = l2 + ag
S:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 56 + ah<<2
	s = ah
U:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if ca == 0 {
		G = s
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cb != 0 {
		goto V
	}
	G = s + 1
	goto b
K:
	b7 = m.G1
	b8 = Fn6319(m, l3, au, b+80, b+56, l2, I, b7+74406)
	a = m.M
	if b8 < 0 {
		goto d
	}
	goto w
r:
	if l2 != 3 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto g
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	b2 = m.G1
	b3 = Fn6319(m, l3, au, b+80, b+56, l2, I, b2+74406)
	a = m.M
	if b3 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto s
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto t
V:
	cc = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cc == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cd == 0 {
		goto O
	}
	aD = s + 4
	if aD != 3 {
		r = r + 16
		s = aD
		goto U
	}
	goto g
R:
	v = m.Env.PySet_New(m, cf)
	a = m.M
	if v != 0 {
		goto ac
	}
	aH = 0
	aI = aH
	aJ = aH
ad:
	aK = 0
	k = aI
	A = u
	l = aJ
	n = 408
	o = 0
	p = aK
	q = aK
n:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if l == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto p
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if o == 0 {
		e = k
		f = n
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		e = k
		f = n
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		e = k
		f = n
		goto a
	}
	bI = k
	bJ = n
	bK = o
ae:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	e = bI
	f = bJ
	goto a
af:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = m.G18
	if c == ci {
		goto A
	}
	cj = m.G17
	if c == cj {
		goto A
	}
	ck = m.G5
	if c != ck {
		goto ag
	}
A:
	cl = m.G18
	aQ = base.B2i32(c == cl)
ah:
	if aQ == 0 {
		goto ai
	}
	cm = m.G1
	aR = 411
	K = m.Env.PyObject_Repr(m, ce)
	a = m.M
	if K == 0 {
		e = c
		f = aR
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[92])))
	co = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cp = m.G27
	if co == cp {
		g = K
		goto aj
	}
	aS = Fn6338(m, K, cn)
	a = m.M
	if aS == 0 {
		e = c
		f = aR
		goto a
	}
	g = aS
aj:
	w = 0
	h = m.Env.PyList_New(m, w)
	a = m.M
	if h == w {
		x = w
		y = w
		z = w
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G14
	if aT == cq {
		goto ak
	}
	cr = m.G13
	if aT != cr {
		goto al
	}
ak:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		ak = aU
		d = c
		O = aU
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	aW = 0
	ak = aW
	d = c
	O = aW
B:
	j = ak
	P = 0
am:
	if O != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct != cu {
		goto ao
	}
	if aY <= j {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cv+j<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		an = al
		a1 = aZ
		goto C
	}
	ao = al
D:
	bs = j + 1
	F = ao
ap:
	Fn6204(m, P)
	a = m.M
	cH = m.G1
	bt = 0
	Q = m.Env.PyObject_Repr(m, F)
	a = m.M
	if Q == bt {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[92])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cK = m.G27
	if cJ == cK {
		ar = Q
		goto aq
	}
	bu = Fn6338(m, Q, cI)
	a = m.M
	if bu == 0 {
		goto E
	}
	ar = bu
aq:
	cL = Fn6351(m, h, ar)
	a = m.M
	if cL == 0 {
		j = bs
		P = F
		goto am
	}
	x = ar
	y = d
	z = F
c:
	Fn6204(m, z)
	a = m.M
	k = c
	A = g
	l = w
	n = 411
	o = x
	p = y
	q = h
	goto n
ac:
	c = m.Env.PyNumber_Subtract(m, u, v)
	a = m.M
	if c != 0 {
		goto af
	}
	aI = 0
	aJ = v
	goto ad
ag:
	aP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto ah
	}
	e = c
	f = 409
	goto a
E:
	x = bt
	y = d
	z = F
	goto c
ai:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		B = c
		C = bv
		goto v
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	B = c
	C = bx
	goto v
al:
	L = 0
	N = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if N == L {
		x = L
		y = L
		z = L
		goto c
	}
	aj = 0
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	if aX == aj {
		x = aj
		y = N
		z = aj
		goto c
	}
	ak = -1
	d = N
	O = aX
	goto B
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	Fn6204(m, P)
	a = m.M
	a6 = 411
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93])))
	i = m.Env.PyUnicode_Join(m, cA, h)
	a = m.M
	if i != 0 {
		goto ar
	}
	ap = 0
	k = c
	A = g
	l = ap
	n = a6
	o = ap
	p = ap
	q = h
	goto n
an:
	a2 = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		bs = j
		F = a2
		goto ap
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto h
	}
	cw = m.G25
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = Fn6219(m, a3, cx)
	a = m.M
	if cy != 0 {
		goto as
	}
	x = 0
	y = d
	z = P
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto D
ao:
	if aY <= j {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto D
	}
	an = am
	a1 = a0
	goto C
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a9 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bc = 25
	bd = 31
	be = 2
	bf = 7
	D = Fn6342(m, b+80, 4, cD+cE+49, bb<<(uint(bc)%32)>>(uint(bd)%32)+int32(uint32(bb)>>(uint(be)%32))&bf|(ba<<(uint(bc)%32)>>(uint(bd)%32)+int32(uint32(ba)>>(uint(be)%32))&bf))
	a = m.M
	if D == 0 {
		aq = 0
		k = c
		A = g
		l = aq
		n = a6
		o = aq
		p = i
		q = aq
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	E = Fn6217(m, cG, b+76, -2147483647, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bn = 410
	if E == 0 {
		e = c
		f = bn
		goto a
	}
	bo = 0
	Fn6261(m, E, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		e = c
		f = bn
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	br = 410
	if bq != 0 {
		e = c
		f = br
		goto a
	}
	bI = c
	bJ = br
	bK = E
	goto ae
}
func Fn6667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b4, b, b5, af, ag, au, ah, b6, b7, s, U, b8, b9, ca, V int32
	var av, t, aw, cb, ai, cc, H, ax, W, cd, ce, cf, ay, az, aA, cg int32
	var ch, ci, aB, k, cj, ck, aj, ak, aC, aD, aE, aF, aG, C, I, aH int32
	var al, h, aI, aJ, aK, aL, aM, f, am, X, i, aN, l, aO, cl, cm int32
	var aP, aQ, Y, cn, aR, aS, aT, d, an, e, g, co, cp, aU, cq, ao int32
	var aV, ap, aW, aq, aX, ar, aY, aZ, cr, cs, ct, a0, a1, J, a2, a3 int32
	var a4, D, c, a5, a6, K, cu, Z, q, cv, cw, cx, a7, a8, j, a9 int32
	var ba, bb, bc, cy, cz, E, bd, as, be, bf, bg, cA, aa, bh, bi, bj int32
	var bk, bl, cB, bm, cC, bn, cD, cE, u, bo, cF, ab, bp, bq, br, bs int32
	var cG, bt, cH, bu, cI, cJ, v, bv, cK, ac, bw, bx, by, bz, bA, ad int32
	var bB, bC, bD, bE, bF, bG, bH, F, r, n, o, G, p, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, L, w, x, y, z, A, B, bQ, N, O, P int32
	var Q, R, S, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ae, b1, b2 int32
	var b3, T int32
	var cL int64
	_, _ = ca, cf
	at = 0
	b4 = m.G0
	b = b4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	b5 = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	if l3 == at {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 74843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 124857
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, W+124398, b)
	a = m.M
b:
	b3 = m.G1
	Fn6524(m, b3+74789, 308, b3+2958)
	a = m.M
	T = 0
e:
	m.G0 = b + 64
	return T
x:
	if P == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if R == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if N == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		T = O
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		T = O
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2
	if b2 != 0 {
		T = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	T = O
	goto e
a:
	bQ = m.G1
	Fn6524(m, bQ+74789, x, bQ+2958)
	a = m.M
	N = w
	O = 0
	P = y
	Q = z
	R = A
	S = B
	goto x
m:
	L = 0
	w = L
	x = 310
	y = L
	z = L
	A = L
	B = L
	goto a
n:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ck = m.G12
	if cj == ck {
		goto O
	}
	aG = b + 60
	C = 0
	I = k
	aH = -2147483648
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	h = Fn6515(m, I, aG, aH, al)
	a = m.M
	if C == al {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if h == 0 {
		goto m
	}
	aM = 0
	f = m.Env.PySet_New(m, aM)
	a = m.M
	if f != 0 {
		goto Q
	}
	am = 0
	w = aM
	x = 312
	y = h
	z = am
	A = am
	B = am
	goto a
R:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto S
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aA, ch)
	a = m.M
	if ci == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aB = Fn6527(m, ai)
	a = m.M
	if aB == 0 {
		goto m
	}
	k = aB
	goto n
T:
	if s == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	aw = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	ai = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[98])))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ai, cc)
	a = m.M
	if H == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		k = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
	k = H
	goto n
v:
	if l2 != 1 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	t = V
	goto p
w:
	ah = 0
	b6 = m.G1
	b7 = Fn6625(m, l3, l1+l2<<2, b+56, ah, b+52, l2, af, b6+74843, ah)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 < ah {
		goto T
	}
	if l2 != 0 {
		t = s
		goto p
	}
	if s != 0 {
		t = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 74843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 124857
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, U+124398, b+32)
	a = m.M
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto w
O:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
X:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aG = b + 56
	C = ak
	I = aj
	aH = 1
	goto P
Q:
	X = 0
	i = m.Env.PySet_New(m, X)
	a = m.M
	if i == 0 {
		aN = 0
		w = X
		x = 313
		y = h
		z = f
		A = aN
		B = aN
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		w = X
		x = 314
		y = h
		z = f
		A = 0
		B = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = m.G14
	if aO == cl {
		goto Y
	}
	cm = m.G13
	if aO != cm {
		goto Z
	}
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		aQ = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	aQ = 0
aa:
	aT = aQ
	d = t
	an = 0
ab:
	e = 0
	g = aT
c:
	if an != 0 {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co != cp {
		goto ad
	}
	if aU <= g {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cq+g<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aV < 1073741824 {
		aq = ao
		aX = aV
		goto A
	}
	ar = ao
B:
	D = g + 1
	c = ar
ae:
	if e == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	K = 0
	cu = m.Env.PyObject_IsSubclass(m, c, h)
	a = m.M
	switch cu + 1 {
	case 0:
		F = c
		r = d
		n = K
		o = K
		G = 316
		p = K
		goto d
	case 1:
		e = c
		g = D
		goto c
	default:
	}
	if c == h {
		e = c
		g = D
		goto c
	}
	Z = 318
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ad = Z
		goto g
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[99])))
	cx = m.Env.PyObject_GetOptionalAttr(m, c, cw, b+56)
	a = m.M
	if cx != 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ag:
	j = q
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ai:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	E = m.Env.PyObject_VectorcallMethod(m, cz, b+56, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto r
	}
	as = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		bf = as
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto r
	}
	bf = be
aj:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if E == 0 {
		ad = Z
		goto g
	}
	cA = m.G1
	aa = Fn6668(m, cA+1006632, f, E)
	a = m.M
	if aa != 0 {
		goto ak
	}
	bh = 0
	F = c
	r = d
	n = bh
	o = bh
	G = Z
	p = E
d:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if p == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	w = F
	x = G
	y = h
	z = f
	A = l
	B = i
	goto a
E:
	bH = 0
	F = bD
	r = bE
	n = bF
	o = bH
	G = bG
	p = bH
	goto d
Z:
	Y = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if Y == 0 {
		w = X
		x = 315
		y = h
		z = f
		A = l
		B = i
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	if aR != 0 {
		aT = -1
		d = Y
		an = aR
		goto ab
	}
	aS = 0
	bD = aS
	bE = Y
	bF = aS
	bG = 315
	goto E
F:
	F = c
	r = d
	n = bB
	o = 0
	G = bC
	p = K
	goto d
al:
	bB = 0
	bC = ad
	goto F
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	J = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if J != 0 {
		goto am
	}
	w = e
	x = 321
	y = h
	z = f
	A = l
	B = i
	goto a
ac:
	aY = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY != 0 {
		D = g
		c = aY
		goto ae
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = Fn6546(m, aZ, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	bD = e
	bE = d
	bF = 0
	bG = 315
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
	ar = aq
	goto B
ad:
	if aU <= g {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		ar = ap
		goto B
	}
	aq = ap
	aX = aW
	goto A
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = l
	N = e
	O = J
	P = h
	Q = f
	R = l
	S = i
	goto x
g:
	goto al
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 != 0 {
		j = a8
		goto ah
	}
	F = c
	r = d
	n = 0
	o = q
	G = Z
	p = K
	goto d
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	cB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bn == 0 {
		goto ar
	}
	cD = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	u = cD
as:
	bo = 319
	if u == 0 {
		ad = bo
		goto g
	}
	cF = m.G1
	ab = Fn6668(m, cF+1006632, i, u)
	a = m.M
	if ab == 0 {
		bB = u
		bC = bo
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	cG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[102])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bu == 0 {
		goto at
	}
	cI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	v = cI
au:
	bv = 320
	if v == 0 {
		ad = bv
		goto g
	}
	cK = m.G1
	ac = Fn6668(m, cK+1006592, l, v)
	a = m.M
	if ac != 0 {
		goto av
	}
	bw = 0
	F = c
	r = d
	n = bw
	o = bw
	G = bv
	p = v
	goto d
ar:
	cE = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	u = cE
	goto as
at:
	cJ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	v = cJ
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		e = c
		g = D
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		e = c
		g = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	e = c
	g = D
	goto c
}
func Fn6981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, I, aM, q, J, A, K, B, L, aN, N, aO, C, O, D int32
	var P, r, aP, aQ, aR, aS, Q, aT, R, E, F, S, aU, T, U, G int32
	var i, j, aV, aW, aX, aY, V, e, d, W, X, Y, aZ, a0, c, Z int32
	var aa, ab, s, ac, a1, ad, ae, f, a2, a3, af, ag, ah, ai, g, aj int32
	var a4, k, a5, a6, a7, a8, a9, l, ak, al, am, an, ba, bb, ao, ap int32
	var aq, ar, as, n, at, au, av, aw, ax, ay, az, aA, H, aB, t, u int32
	var aC, aD, h, v, aE, aF, o, w, bc, bd, be, x, aG, aH, y, aI int32
	var aJ, aK, p int32
	var bf, z int64
	_, _, _ = aR, a2, be
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 97263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn6861(m, aK+97223, 59, aK+2570)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 97263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+124398, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto g
	}
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	if ac < 1 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a1 != 32 {
		goto n
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107]))) = ae
	f = *(*int32)(unsafe.Add(a, uint32(ad+1009764+ae<<2)+828))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	a2 = m.Env.PyObject_Init(m, f, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
C:
	a4 = m.G2
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	l = Fn6973(m, a5, a4+3727, a6, g, a7, a8, a9)
	a = m.M
	if l == 0 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto b
	}
	t = ao
	u = e
D:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		h = t
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		h = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = h
	goto e
s:
	R = (2 - l2) & 3
	if R == 0 {
		G = l2
		goto E
	}
	E = l2
	F = b + 72 + l2<<2
	S = R
F:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU == 0 {
		o = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		E = T
		F = F + 4
		S = U
		goto F
	}
	G = T
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto H
	}
	o = i + 1
	goto a
u:
	aS = m.G1
	Q = 0
	aT = Fn6966(m, l3, J, b+56, b+72, l2, q, aS+97263, Q)
	a = m.M
	if aT < Q {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aN = m.G1
	N = 0
	aO = Fn6966(m, l3, J, b+56, b+72, l2, q, aN+97263, N)
	a = m.M
	if aO < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto y
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto G
	}
	goto f
b:
	aA = m.G1
	Fn6861(m, aA+97223, 60, aA+2570)
	a = m.M
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == H {
		h = H
		goto j
	}
	t = H
	u = aB
	goto D
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	at = m.G1
	Fn6861(m, at+35404, 60, at+2570)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	af = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if af != 0 {
		g = af
		goto B
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		n = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	n = ai
	goto i
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, as, bY, J, T, at, U, au, bZ, b0, V, av, W, X, Y int32
	var Z, aw, aa, ax, ab, b1, ay, az, aA, ac, aB, b2, ad, aC, aD, b3 int32
	var aE, ae, af, aF, b4, aG, aH, ag, q, r, b5, b6, b7, b8, aI, ah int32
	var aJ, ai, aK, K, b9, ca, cb, aL, cc, cd, ce, aj, cf, y, aM, aN int32
	var cg, ch, ci, aO, f, cj, aP, ck, aQ, cl, cm, g, aR, aS, cn, co int32
	var ak, al, aT, aU, aV, aW, s, aX, z, aY, c, aZ, a0, a1, a2, a3 int32
	var cp, cq, a4, a5, L, a6, cr, a7, am, a8, a9, A, cs, ct, cu, cv int32
	var an, ba, bb, bc, cw, cx, cy, N, bd, ao, be, bf, bg, ap, B, C int32
	var bh, bi, d, bj, bk, bl, cz, aq, e, l, cA, cB, bm, bn, bo, bp int32
	var bq, h, i, t, br, bs, cC, cD, cE, cF, cG, cH, D, n, u, v int32
	var bt, bu, bv, ar, E, F, G, bw, bx, o, p, by, bz, bA, bB, w int32
	var x, bC, bD, bE, bF, bG, bH, cI, bI, bJ, cJ, cK, cL, j, bK, bL int32
	var bM, k, O, bN, bO, P, bP, bQ, H, Q, cM, cN, cO, bR, cP, cQ int32
	var cR, R, bS, bT, S, bU, bV, bW, I int32
	var cS int64
	_, _, _, _, _, _ = cb, cv, cy, cL, cO, cR
	bX = m.G0
	b = bX - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	as = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	cS = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 55410
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 27538
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+124398, b+48)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bW = m.G1
	Fn7011(m, bW+55376, 32, bW+2836)
	a = m.M
	I = 0
e:
	m.G0 = b + 160
	return I
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR + 55410
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bR+124813, b+112)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 55410
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 27538
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Q+124398, b+80)
	a = m.M
	goto a
K:
	H = q + 2
	goto b
L:
	H = q + 3
	goto b
f:
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	aj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[117])))
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aj, cf)
	a = m.M
	if y == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		f = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
	f = y
t:
	cj = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[118])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aQ == 0 {
		goto N
	}
	cl = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, f, aP)
	a = m.M
	g = cl
O:
	if g != 0 {
		goto P
	}
	w = f
	x = 0
k:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		j = x
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		j = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
g:
	if j == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bM = m.G1
	Fn7011(m, bM+55376, 43, bM+2836)
	a = m.M
Q:
	k = 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		I = k
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		I = k
		goto e
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = k
	goto e
R:
	if aA != -1 {
		goto J
	}
	goto a
q:
	if l2 != 2 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	goto f
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if b0&4 == 0 {
		goto U
	}
	V = l2 << 2
	av = l1 + V
	W = b + 144 + V
	X = 0
V:
	Y = X << 2
	Z = *(*int32)(unsafe.Add(a, uint32(l3+16+Y)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if aw == 0 {
		goto W
	}
	aa = W + 4
	ax = aw
	ab = b + 128 + V
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b1 == Z {
		goto Y
	}
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if az != 0 {
		aa = aa + ay
		ax = az
		ab = ab + ay
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aA = Fn7051(m, Z, b+144, W, b+140)
	a = m.M
	if aA != 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(av+Y)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+128+b2<<2))) = ac
aa:
	aD = X + 1
	if aD != J {
		X = aD
		goto V
	}
ab:
	if 1 < l2 {
		goto f
	}
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto ac
	}
	ae = l2
	af = b + 128 + l2<<2
	aF = aE
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b4 == 0 {
		H = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto ad
	}
	ag = aG
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = ag
	r = b + 128 + ag<<2
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5 == 0 {
		H = q
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b6 != 0 {
		goto af
	}
	H = q + 1
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto r
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto s
U:
	b3 = Fn7052(m, l3, b+144, b+128, l2, J)
	a = m.M
	if b3 < 0 {
		goto a
	}
	goto ab
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(av+Y)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto aa
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b8 == 0 {
		goto L
	}
	aI = q + 4
	if aI != 2 {
		q = aI
		r = r + 16
		goto ae
	}
	goto f
u:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	cI = Fn7054(m)
	a = m.M
	if cI != 0 {
		j = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	bI = m.G1
	if e != 0 {
		goto aj
	}
	bJ = 27538
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cJ = m.G9
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bI+52812, b+32)
	a = m.M
	j = e
	goto g
n:
	bE = m.G1
	Fn7011(m, bE+55376, 43, bE+2836)
	a = m.M
	goto Q
M:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto al
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aN, ch)
	a = m.M
	if ci == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aO = Fn7012(m, aj)
	a = m.M
	if aO == 0 {
		goto n
	}
	f = aO
	goto t
N:
	cm = m.Env.PyObject_GetAttr(m, f, aP)
	a = m.M
	g = cm
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G12
	if cn == co {
		goto am
	}
	s = 0
	aX = b + 148
	z = g
	aY = -2147483646
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	c = Fn7013(m, z, aX, aY)
	a = m.M
	if s == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if c == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G13
	if a3 == cp {
		goto ao
	}
	cq = m.G14
	if a3 != cq {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 != 2 {
		A = a4
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		a7 = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = cr
aq:
	am = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a8 <= 1073741823 {
		bf = a8
		bg = L
		ap = am
		goto z
	}
	B = L
	C = am
A:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		h = B
		i = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = c
		bp = B
		bq = C
		goto B
	}
	h = B
	i = C
i:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto ar
	}
	br = m.G1
	Fn7011(m, br+55376, 47, br+2836)
	a = m.M
	E = 0
	F = h
	G = i
C:
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		o = E
		p = G
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		o = E
		p = G
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = G
p:
	if p == 0 {
		k = o
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		k = o
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		k = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = o
	goto h
am:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
at:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	s = al
	aX = b + 144
	z = ak
	aY = 3
	goto an
au:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		w = d
		x = e
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		w = d
		x = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = d
	x = e
	goto k
c:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bv = m.G1
	Fn7011(m, bv+55376, D, bv+2836)
	a = m.M
	ar = 0
	if u == ar {
		o = ar
		p = v
		goto p
	}
	E = ar
	F = u
	G = v
	goto C
B:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	h = bp
	i = bq
	goto i
av:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	e = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e != 0 {
		goto aw
	}
	bF = 0
	goto u
G:
	bj = 0
	D = 43
	n = c
	u = bj
	v = bj
	goto c
ap:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto av
	}
	goto G
z:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	B = bg
	C = ap
	goto A
ax:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bd + 1
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		B = N
		C = ao
		goto A
	}
	bf = be
	bg = N
	ap = ao
	goto z
y:
	if A < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cs = m.G1
	ct = m.G9
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, cs+124482, b)
	a = m.M
	goto G
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 == 2 {
		goto ax
	}
	A = a9
	goto y
az:
	an = 0
	ba = 43
	if !(an <= A) {
		D = ba
		n = c
		u = an
		v = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bb = m.G1
	if A != 0 {
		goto aA
	}
	bc = 27538
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cw = m.G9
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, bb+52812, b+16)
	a = m.M
	D = ba
	n = c
	u = an
	v = 0
	goto c
aA:
	bc = 124857
	goto aB
aw:
	l = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l == 0 {
		bF = 1
		goto u
	}
	cA = m.T0[aq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cB = Fn7053(m, cA)
	a = m.M
	if cB < 0 {
		goto au
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		h = e
		i = l
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		h = e
		i = l
		goto i
	}
	bo = d
	bp = e
	bq = l
	goto B
ar:
	bs = 47
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[119])))
	cE = m.Env.PyDict_SetItem(m, t, cD, h)
	a = m.M
	if cE < 0 {
		D = bs
		n = t
		u = h
		v = i
		goto c
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[120])))
	cH = m.Env.PyDict_SetItem(m, t, cG, i)
	a = m.M
	if -1 < cH {
		E = t
		F = h
		G = i
		goto C
	}
	D = bs
	n = t
	u = h
	v = i
	goto c
aj:
	bJ = 124857
	goto ak
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bL, b, ai, A, aj, O, ak, P, al, Q, am, bM, bN, R, an int32
	var S, ao, T, ap, B, bO, bP, bQ, bR, bS, aq, ar, U, V, bT, W int32
	var X, k, l, bU, bV, bW, bX, as, d, at, bY, bZ, b0, Y, Z, au int32
	var av, aw, ax, r, n, ay, az, s, aA, aB, aC, aD, aE, b1, aa, b2 int32
	var t, aF, aG, b3, b4, b5, aH, e, b6, aI, b7, aJ, b8, b9, c, aK int32
	var aL, aM, aN, ca, ab, cb, u, aO, aP, cc, cd, ce, aQ, f, cf, aR int32
	var cg, aS, ch, ci, g, aT, aU, cj, ck, ac, ad, aV, aW, aX, aY, aZ int32
	var v, o, a0, a1, p, a2, a3, a4, a5, cl, cm, ae, af, a6, a7, a8 int32
	var a9, ba, q, h, bb, cn, i, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, C, ag, w, bn, bo, bp, bq, D, x, E, br, bs, bt, bu int32
	var bv, F, bw, bx, j, G, by, bz, H, bA, bB, I, bC, bD, y, J int32
	var co, cp, cq, K, bE, bF, L, bG, bH, N, bI, bJ, bK, z int32
	var cr, cs int64
	_, _ = bQ, cq
	ah = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ah {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+124398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bK = m.G1
	Fn9626(m, bK+108374, 3234, bK+2429)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27538
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, J+124398, b+32)
	a = m.M
	goto c
L:
	y = l + 2
	goto b
M:
	y = l + 3
	goto b
N:
	y = l2 + V
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
O:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G12
	if bZ == b0 {
		goto P
	}
	r = d
	n = 0
	ay = b + 68
	az = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	s = Fn9612(m, r, ay, az)
	a = m.M
	if n == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if s == 0 {
		goto R
	}
	aE = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[124])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b1, aa, b2)
	a = m.M
	if t == 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		e = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
	e = t
u:
	b6 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[125])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aJ == 0 {
		goto T
	}
	b8 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	c = b8
U:
	if c != 0 {
		goto V
	}
	aK = 0
	C = e
	ag = aK
	w = aK
W:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if ag == 0 {
		goto a
	}
	D = ag
k:
	x = 0
	E = D
X:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if x == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a:
	bv = m.G1
	Fn9626(m, bv+108374, 3237, bv+2429)
	a = m.M
	F = 0
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		j = F
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		j = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		z = j
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		z = j
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = j
	goto e
x:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		X = l2
		goto Z
	}
	U = b + 80 + l2<<2
	V = 0
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if bT == 0 {
		goto N
	}
	W = V + 1
	if ar^W != 3 {
		U = U + 4
		V = W
		goto aa
	}
	X = l2 + W
Z:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + X<<2
	l = X
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU == 0 {
		y = l
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bV != 0 {
		goto ac
	}
	y = l + 1
	goto b
I:
	bR = m.G1
	bS = Fn9730(m, l3, aj, b+64, b+80, l2, A, bR+109564)
	a = m.M
	if bS < 0 {
		goto c
	}
	goto x
q:
	if l2 != 3 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	goto f
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bM = m.G1
	bN = Fn9730(m, l3, aj, b+64, b+80, l2, A, bM+109564)
	a = m.M
	if bN < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto s
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bW == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bX == 0 {
		goto M
	}
	as = l + 4
	if as != 3 {
		k = k + 16
		l = as
		goto ab
	}
	goto f
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	r = Y
	n = Z
	ay = b + 64
	az = 2
	goto Q
R:
	bm = m.G1
	Fn9626(m, bm+108374, 3236, bm+2429)
	a = m.M
	j = 0
	goto l
S:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto al
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aG, b4)
	a = m.M
	if b5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aH = Fn9629(m, aa)
	a = m.M
	if aH == 0 {
		goto a
	}
	e = aH
	goto u
T:
	b9 = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	c = b9
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ab, cb)
	a = m.M
	if u == 0 {
		goto am
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		f = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	f = u
A:
	cf = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[126])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aS == 0 {
		goto an
	}
	ch = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	g = ch
ao:
	if g == 0 {
		x = f
		E = c
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G12
	if cj == ck {
		goto ap
	}
	aZ = b + 68
	v = g
	o = 0
	a0 = -2147483648
aq:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	p = Fn9612(m, v, aZ, a0)
	a = m.M
	if o == a1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if p == 0 {
		D = c
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G12
	if cl == cm {
		goto ar
	}
	ba = b + 68
	q = c
	h = 0
	bb = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cn = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[127])))
	if i == 0 {
		C = p
		ag = q
		w = h
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
at:
	bd = m.Env.PyObject_Vectorcall(m, q, ba, bb, i)
	a = m.M
	if h == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if bd != 0 {
		F = bd
		goto Y
	}
	goto a
am:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aP, cd)
	a = m.M
	if ce == 0 {
		D = c
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn9629(m, ab)
	a = m.M
	if aQ == 0 {
		D = c
		goto k
	}
	f = aQ
	goto A
an:
	ci = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	g = ci
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	aZ = b + 64
	v = ac
	o = ad
	a0 = 1
	goto aq
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	ba = b + 64
	q = ae
	h = af
	bb = 1
	goto as
}
func Fn10146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bR, b, n, I, J, af, K, ag, L, ah, N, ai, O, aj, P int32
	var ak, Q, al, bS, bT, am, bU, an, bV, ao, o, ap, bW, aq, bX, ar int32
	var p, as, bY, at, bZ, au, q, av, b0, aw, b1, ax, r, ay, b2, az int32
	var b3, aA, s, b4, R, b5, S, aB, T, aC, U, aD, V, aE, W, aF int32
	var X, aG, Y, aH, aI, b6, aJ, b7, aK, Z, aL, b8, aM, b9, aN, aa int32
	var aO, ca, aP, cb, aQ, ab, aR, cc, aS, cd, aT, ac, aU, ce, aV, cf int32
	var aW, k, cg, aX, aY, ch, ci, cj, d, e, f, g, h, ck, aZ, a0 int32
	var c, cl, a1, cm, cn, a2, a3, co, a4, cp, a5, cq, cr, a6, cs, a7 int32
	var ct, a8, cu, cv, a9, cw, ba, cx, bb, cy, cz, bc, cA, bd, cB, be int32
	var cC, cD, bf, cE, bg, cF, bh, cG, cH, bi, bj, bk, bl, i, bm, j int32
	var t, bn, bo, u, bp, bq, v, br, bs, w, bt, bu, x, bv, bw, y int32
	var bx, by, z, bz, bA, bB, A, cI, cJ, cK, B, bC, bD, C, bE, bF int32
	var D, bG, bH, E, bI, bJ, F, bK, bL, G, bM, bN, H, bO, bP, bQ int32
	var l int32
	var ad, cL, cM, cN, cO int64
	_, _, _ = cg, cj, cK
	ae = 0
	bR = m.G0
	b = bR - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	n = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	if l3 == ae {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27538
	cg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aX = k + 6718
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto K
	}
	aY = 7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, k+124398, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bQ = m.G1
	Fn10027(m, bQ+89029, 19, bQ+1596)
	a = m.M
	l = 0
d:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, A+124398, b+32)
	a = m.M
	goto e
a:
	ck = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if a1 == 0 {
		goto M
	}
	cm = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, a0)
	a = m.M
	a2 = cm
N:
	a3 = 0
	if a3 <= a2 {
		goto O
	}
	i = 28
b:
	bm = m.G1
	Fn10027(m, bm+89029, i, bm+1596)
	a = m.M
	j = a3
A:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		l = j
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		l = j
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = j
	goto d
r:
	switch l2 + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto P
	default:
		goto H
	}
s:
	bS = m.G1
	bT = Fn10147(m, l3, l1+l2<<2, b+64, b+96, l2, I, bS+93776)
	a = m.M
	if bT < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		o = am
		goto Q
	}
	bU = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < an {
		goto R
	}
	bV = m.G17
	*(*int32)(unsafe.Add(a, uint32(bV))) = an + 1
R:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	o = ao
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		p = ap
		goto S
	}
	bW = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aq {
		goto T
	}
	bX = m.G17
	*(*int32)(unsafe.Add(a, uint32(bX))) = aq + 1
T:
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	p = ar
S:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as != 0 {
		q = as
		goto U
	}
	bY = m.G17
	at = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < at {
		goto V
	}
	bZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(bZ))) = at + 1
V:
	au = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	q = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av != 0 {
		r = av
		goto W
	}
	b0 = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aw {
		goto X
	}
	b1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b1))) = aw + 1
X:
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	r = ax
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay != 0 {
		s = ay
		goto Y
	}
	b2 = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < az {
		goto Z
	}
	b3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b3))) = az + 1
Z:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	s = aA
Y:
	if 1 < uint32(l2) {
		d = o
		e = p
		f = q
		g = r
		h = s
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b4 == 0 {
		bB = l2
		goto z
	}
	R = l2 + 1
	if R == 2 {
		d = o
		e = p
		f = q
		g = r
		h = s
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if b5 == 0 {
		bB = R
		goto z
	}
	d = o
	e = p
	f = q
	g = r
	h = s
	goto a
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto x
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto y
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		Z = aI
		goto aj
	}
	b6 = m.G17
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aJ {
		goto ak
	}
	b7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b7))) = aJ + 1
ak:
	aK = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	Z = aK
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		aa = aL
		goto al
	}
	b8 = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aM {
		goto am
	}
	b9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b9))) = aM + 1
am:
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	aa = aN
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		ab = aO
		goto an
	}
	ca = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aP {
		goto ao
	}
	cb = m.G17
	*(*int32)(unsafe.Add(a, uint32(cb))) = aP + 1
ao:
	aQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	ab = aQ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		ac = aR
		goto ap
	}
	cc = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aS {
		goto aq
	}
	cd = m.G17
	*(*int32)(unsafe.Add(a, uint32(cd))) = aS + 1
aq:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	ac = aT
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU != 0 {
		d = Z
		e = aa
		f = ab
		g = ac
		h = aU
		goto a
	}
	ce = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aV {
		goto ar
	}
	cf = m.G17
	*(*int32)(unsafe.Add(a, uint32(cf))) = aV + 1
ar:
	aW = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	d = Z
	e = aa
	f = ab
	g = ac
	h = aW
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto B
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto C
E:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto D
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	goto E
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	goto F
I:
	aX = k + 7192
	goto J
K:
	aY = 2
	goto L
M:
	cn = m.Env.PyObject_SetAttr(m, c, aZ, a0)
	a = m.M
	a2 = cn
	goto N
O:
	co = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[133])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if a5 == 0 {
		goto ax
	}
	cq = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, d)
	a = m.M
	a6 = cq
ay:
	if 0 <= a6 {
		goto az
	}
	i = 29
	goto b
ax:
	cr = m.Env.PyObject_SetAttr(m, c, a4, d)
	a = m.M
	a6 = cr
	goto ay
az:
	cs = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if a8 == 0 {
		goto aA
	}
	cu = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, e)
	a = m.M
	a9 = cu
aB:
	if 0 <= a9 {
		goto aC
	}
	i = 30
	goto b
aA:
	cv = m.Env.PyObject_SetAttr(m, c, a7, e)
	a = m.M
	a9 = cv
	goto aB
aC:
	cw = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[135])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if bb == 0 {
		goto aD
	}
	cy = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, f)
	a = m.M
	bc = cy
aE:
	if 0 <= bc {
		goto aF
	}
	i = 31
	goto b
aD:
	cz = m.Env.PyObject_SetAttr(m, c, ba, f)
	a = m.M
	bc = cz
	goto aE
aF:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[136])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto aG
	}
	cC = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, g)
	a = m.M
	bf = cC
aH:
	if 0 <= bf {
		goto aI
	}
	i = 32
	goto b
aG:
	cD = m.Env.PyObject_SetAttr(m, c, bd, g)
	a = m.M
	bf = cD
	goto aH
aI:
	cE = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[137])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bh == 0 {
		goto aJ
	}
	cG = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, h)
	a = m.M
	bi = cG
aK:
	if 0 <= bi {
		goto aL
	}
	i = 33
	goto b
aJ:
	cH = m.Env.PyObject_SetAttr(m, c, bg, h)
	a = m.M
	bi = cH
	goto aK
aL:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		j = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	j = bl
	goto A
}
func Fn10994(m *base.Module) int32 {
	a := m.M
	var ak, b, D, c, u, al, am, an, ao, ap, E, v, aq, ar, as, at int32
	var au, F, w, av, aw, ax, ay, az, G, k, aA, aB, aC, aD, aE, aF int32
	var aG, aH, H, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, I, i, aV, aW, aX, aY, aZ, J, a0, a1, a2, a3, K, l, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, L, q, bc, bd, be, bf, bg, bh, bi int32
	var N, r, bj, bk, bl, bm, bn, bo, O, s, bp, bq, br, bs, bt, bu int32
	var P, x, bv, bw, bx, by, bz, Q, n, bA, bB, bC, bD, bE, bF, bG int32
	var R, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, S, j, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var T, o, b9, ca, cb, U, cc, cd, ce, cf, V, e, cg, ch, ci, cj int32
	var ck, W, cl, cm, cn, co, cp, X, cq, cr, cs, ct, Y, y, cu, cv int32
	var cw, cx, cy, Z, t, cz, cA, cB, cC, cD, cE, aa, g, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ab, z, cS, cT, cU, cV int32
	var cW, ac, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ad int32
	var p, c9, da, db, dc, dd, de, df, dg, ae, af, ag, B, ah, C, ai int32
	var aj, A int32
	var dh, di, dj, dk int64
	ak = m.G0
	b = ak - 160
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = D
		goto b
	}
	u = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	E = Fn11016(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143]))) = E
	if E == 0 {
		goto a
	}
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	F = Fn11016(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147]))) = F
	if F == 0 {
		goto a
	}
	w = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	G = Fn11016(m, b+84, b+96, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	dh = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	H = Fn11016(m, b+80, b+96, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	di = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = di
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	I = Fn11016(m, b+76, b+96, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	K = Fn11016(m, b+72, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	L = Fn11016(m, b+68, b+96, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	N = Fn11016(m, b+64, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	O = Fn11016(m, b+60, b+96, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	P = Fn11016(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198]))) = P
	if P == 0 {
		goto a
	}
	x = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	Q = Fn11016(m, b+52, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202]))) = Q
	if Q == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dj
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	R = Fn11016(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	S = Fn11016(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	T = Fn11016(m, b+40, b+96, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[232])))
	V = Fn11016(m, b+36, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	dk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dk
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	Y = Fn11016(m, b+32, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[246])))
	Z = Fn11016(m, b+28, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247]))) = Z
	if Z == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	aa = Fn11016(m, b+24, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	ab = Fn11016(m, b+20, b+96, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260])))
	ac = Fn11016(m, b+16, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[261]))) = ac
	if ac == 0 {
		goto a
	}
	h = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	ad = Fn11016(m, b+12, b+96, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[273])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[274])))
	ae = Fn11016(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	B = 0
	if ag == B {
		aj = B
		goto c
	}
	A = B
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = D
		goto b
	}
	C = -1
	ai = ah + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = C
		goto b
	}
	aj = C
	goto c
}
func Fn11170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ca, b, aC, K, aD, ae, aE, af, aF, ag, aG, ah, cb, cc, ai int32
	var aH, aj, aI, ak, aJ, L, cd, ce, cf, al, cg, ch, aK, aL, am, an int32
	var ci, ao, ap, u, v, cj, ck, cl, cm, aM, w, aN, N, j, aq, cn int32
	var co, e, aO, aP, aQ, cp, cq, aR, aS, aT, aU, aV, O, aW, cr, aX int32
	var cs, P, ar, Q, R, aY, S, c, G, ct, cu, cv, aZ, h, i, cw int32
	var cx, a0, cy, as, a1, at, a2, au, a3, av, a4, a5, cz, cA, cB, a6 int32
	var a7, a8, a9, ba, bb, aw, d, bc, bd, cC, be, cD, bf, cE, cF, k int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cG, bq, cH, br, cI, cJ int32
	var f, ax, bs, bt, bu, cK, cL, l, bv, ay, bw, bx, by, bz, bA, cM int32
	var cN, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, n, o, p int32
	var q, r, bM, bN, y, z, A, B, C, D, E, F, bO, bP, T, s int32
	var U, bQ, bR, bS, bT, bU, az, aA, V, W, bV, bW, t, g, X, bX int32
	var bY, Y, bZ, b0, Z, b1, b2, H, aa, cO, cP, cQ, ab, b3, b4, ac int32
	var b5, b6, ad, b7, b8, b9, I, J int32
	var cR, cS int64
	_, _ = cf, cQ
	aB = 0
	ca = m.G0
	b = ca - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == aB {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto u
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 53366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27538
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+124398, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b9 = m.G1
	Fn11015(m, b9+53341, 341, b9+2158)
	a = m.M
	I = 0
	J = b
g:
	m.G0 = J + 96
	return I
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 53366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27538
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, aa+124398, b+32)
	a = m.M
	goto e
O:
	H = v + 2
	goto a
P:
	H = v + 3
	goto a
Q:
	H = l2 + an
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
R:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	e = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), aq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e != 0 {
		goto S
	}
	bS = aq
	bT = 345
T:
	bU = m.G1
	Fn11015(m, bU+53341, bT, bU+2158)
	a = m.M
	az = 0
	aA = bS
U:
	if aA == 0 {
		t = az
		g = b
		goto l
	}
	V = az
	W = aA
V:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		t = V
		g = b
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		t = V
		g = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	t = V
	g = b
l:
	X = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if X == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if Y == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if Z == 0 {
		I = t
		J = g
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		I = t
		J = g
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b2
	if b2 != 0 {
		I = t
		J = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = t
	J = g
	goto g
y:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		ap = l2
		goto W
	}
	am = b + 80 + l2<<2
	an = 0
X:
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if ci == 0 {
		goto Q
	}
	ao = an + 1
	if aL^ao != 3 {
		am = am + 4
		an = ao
		goto X
	}
	ap = l2 + ao
W:
	if uint32(l2) < 3 {
		goto h
	}
	u = b + 80 + ap<<2
	v = ap
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if cj == 0 {
		H = v
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ck != 0 {
		goto Z
	}
	H = v + 1
	goto a
L:
	al = 0
	cg = m.G1
	ch = Fn11120(m, l3, aD, b+64, al, b+80, l2, K, cg+53366, al)
	a = m.M
	if ch < al {
		goto e
	}
	goto y
u:
	if l2 != 3 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = 0
	cb = m.G1
	cc = Fn11120(m, l3, aD, b+64, ah, b+80, l2, K, cb+53366, ah)
	a = m.M
	if cc < ah {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto y
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto v
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto w
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cl == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cm == 0 {
		goto P
	}
	aM = v + 4
	if aM != 3 {
		u = u + 16
		v = aM
		goto Y
	}
	goto h
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G14
	if aQ == cp {
		goto ag
	}
	cq = m.G13
	if aQ != cq {
		goto ah
	}
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ai
	}
	S = 0
	c = e
	G = 0
o:
	ct = m.G5
	cu = m.G17
	cv = m.G18
	aZ = base.B2i32(N == cv)
	h = 0
	i = S
z:
	if G != 0 {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G14
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cw != cx {
		goto ak
	}
	if a0 <= i {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cy+i<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a1 < 1073741824 {
		au = as
		a3 = a1
		goto A
	}
	av = as
B:
	aw = i + 1
	d = av
al:
	if h == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	cC = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[279])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bf == 0 {
		goto am
	}
	cE = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	k = cE
an:
	if k != 0 {
		goto ao
	}
	C = d
	D = 0
	E = c
	F = 346
q:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		T = C
		s = D
		U = F
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		T = C
		s = D
		U = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = C
	s = D
	U = F
r:
	if s == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bS = T
	bT = U
	goto T
b:
	if A == 0 {
		T = y
		s = z
		U = B
		goto r
	}
	C = y
	D = z
	E = A
	F = B
	goto q
c:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		y = o
		z = p
		A = q
		B = r
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		y = o
		z = p
		A = q
		B = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = o
	z = p
	A = q
	B = r
	goto b
C:
	if 1073741823 < ar {
		S = P
		c = Q
		G = R
		goto o
	}
	aY = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		S = P
		c = Q
		G = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	S = P
	c = Q
	G = R
	goto o
ah:
	aU = 345
	aV = 0
	O = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if O != 0 {
		goto ap
	}
	aW = 0
	n = e
	o = aW
	p = aV
	q = aW
	r = aU
	goto c
ai:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	P = aT
	ar = aS
	Q = e
	R = aT
	goto C
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+112))
	if aX == 0 {
		n = e
		o = 0
		p = aV
		q = O
		r = aU
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	P = -1
	ar = cs
	Q = O
	R = aX
	goto C
d:
	V = d
	W = d
	goto V
D:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto d
	}
	goto D
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		bb = a8
		goto ar
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	bb = ba
ar:
	az = bb
	aA = h
	goto U
aj:
	a4 = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a4 != 0 {
		aw = i
		d = a4
		goto al
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto i
	}
	cz = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn11039(m, a5, cA)
	a = m.M
	if cB != 0 {
		goto as
	}
	C = h
	D = 0
	E = c
	F = 345
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
	av = au
	goto B
ak:
	if a0 <= i {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		av = at
		goto B
	}
	au = at
	a3 = a2
	goto A
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
am:
	cF = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	k = cF
	goto an
ao:
	bg = 0
	bh = Fn11171(m, k, j)
	a = m.M
	if !(bg <= bh) {
		n = k
		o = d
		p = bg
		q = c
		r = 346
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if bh == 0 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
au:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto d
	}
	goto D
at:
	if aZ|(base.B2i32(N == cu)|base.B2i32(N == ct)) != 0 {
		bp = aZ
		goto H
	}
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bn <= bo {
		bp = bo
		goto H
	}
	C = d
	D = bn
	E = c
	F = 348
	goto q
H:
	if bp != 0 {
		h = d
		i = aw
		goto z
	}
	cG = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[279])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if br == 0 {
		goto av
	}
	cI = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	f = cI
aw:
	ax = 0
	bs = 348
	if f == ax {
		y = d
		z = ax
		A = c
		B = bs
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
ax:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	l = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto t
	}
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bx = ay
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw
ay:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if l == 0 {
		y = d
		z = ax
		A = c
		B = bs
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
az:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	x = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bD = 348
	if x != 0 {
		goto aA
	}
	n = l
	o = d
	p = 0
	q = c
	r = bD
	goto c
av:
	cJ = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	f = cJ
	goto aw
aA:
	bE = Fn11171(m, l, x)
	a = m.M
	if bE < 0 {
		n = l
		o = d
		p = x
		q = c
		r = bD
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if bE == 0 {
		h = d
		i = aw
		goto z
	}
	goto E
	goto E
}
func Fn11307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bT, b, bU, V, W, ap, bV, bW, k, I, bX, bY, bZ, J, aq int32
	var c, X, b0, ar, b1, as, b2, K, b3, b4, b5, at, au, b6, l, Y int32
	var av, aw, ax, b7, A, b8, Z, n, b9, ay, aa, az, ab, aA, ca, o int32
	var p, q, cb, aB, cc, aC, cd, ce, f, cf, aD, cg, aE, ch, ci, v int32
	var aF, aG, ac, aH, aI, aJ, aK, aL, aM, ad, cj, ck, cl, ae, aN, cm int32
	var aO, cn, co, g, af, aP, cp, aQ, cq, aR, cr, cs, h, aS, aT, ct int32
	var aU, cu, aV, cv, cw, ag, aW, aX, cx, cy, cz, d, aY, aZ, cA, ah int32
	var cB, B, a0, a1, cC, cD, cE, a2, ai, i, cF, a3, cG, a4, cH, cI int32
	var w, L, cJ, cK, x, y, a5, a6, aj, ak, a7, a8, j, r, N, O int32
	var a9, e, ba, bb, bc, bd, be, bf, P, cL, cM, cN, al, bg, bh, am int32
	var cO, an, z, bi, bj, cP, bk, cQ, bl, cR, cS, bm, bn, bo, bp, C int32
	var cT, bq, cU, br, cV, cW, Q, s, t, u, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, R, bB, bC, D, bD, bE, E, S, bF, bG, T, bH, bI int32
	var bJ, bK, bL, bM, bN, F, G, bO, bP, U, bQ, bR, bS, H int32
	var cX int64
	_, _ = bZ, b5
	ao = 0
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bU = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	if l3 == ao {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 17933
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 124857
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, K+124398, b)
	a = m.M
a:
	bS = m.G1
	Fn11198(m, bS+17845, 58, bS+1772)
	a = m.M
	H = 0
c:
	m.G0 = b + 80
	return H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if l != 0 {
		goto H
	}
	Y = 0
	D = Y
	bD = Y
	bE = 59
	E = Y
I:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto f
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if E == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bN = m.G1
	Fn11198(m, bN+17845, bE, bN+1772)
	a = m.M
	F = 0
	G = bD
J:
	if G == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		H = F
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		H = F
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		H = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = F
	goto c
K:
	b6 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	l = b6
	goto s
L:
	if k == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
k:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[282])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == X {
		goto K
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	l = b2
	goto s
q:
	if l2 != 1 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	c = J
	goto k
r:
	bV = m.G1
	bW = Fn11299(m, l3, l1+l2<<2, b+56, b+52, l2, V, bV+17933)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bW < 0 {
		goto L
	}
	if l2 != 0 {
		c = k
		goto k
	}
	if k != 0 {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 17933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 124857
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+124398, b+32)
	a = m.M
	goto a
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto r
H:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	b7 = m.G5
	if l != b7 {
		C = ax
		goto d
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	Z = b8
O:
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
		goto P
	}
	b9 = m.G5
	if n != b9 {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ay != 0 {
		Z = ay
		goto O
	}
	aa = 0
	o = aa
	p = aa
	q = aa
R:
	cb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[283])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aC == 0 {
		goto S
	}
	cd = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	f = cd
T:
	if f == 0 {
		goto u
	}
	cf = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[284])))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aE == 0 {
		goto U
	}
	ch = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, aD)
	a = m.M
	v = ch
V:
	if v == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	if p == ac {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if q == 0 {
		d = v
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		d = v
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = v
e:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	aZ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[285])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[286])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ah, cB)
	a = m.M
	if B == aY {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	i = B
Y:
	cF = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[287])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a4 == 0 {
		goto Z
	}
	cH = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	w = cH
aa:
	L = 64
	if w != 0 {
		goto ab
	}
	s = d
	t = L
	u = 0
b:
	bx = 0
	by = t
	bz = u
	bA = s
ac:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	D = bx
	bD = bA
	bE = by
	E = bz
	goto I
w:
	Fn11310(m, A, p, o, q)
	a = m.M
	bx = bu
	by = bv
	bz = bw
	bA = ad
	goto ac
x:
	bu = 0
	bv = bs
	bw = bt
	goto w
d:
	cT = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[282])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if br == 0 {
		goto ad
	}
	cV = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	Q = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if Q != 0 {
		goto af
	}
	s = C
	t = 65
	u = 0
	goto b
Q:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	ca = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	p = ab
	q = ca
	goto R
S:
	ce = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	f = ce
	goto T
u:
	Fn11178(m, f)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = Fn11308(m, A, ck)
	a = m.M
	if cl != 0 {
		goto ai
	}
	aP = 61
aj:
	bs = aP
	bt = 0
	goto x
U:
	ci = m.Env.PyObject_GetAttr(m, f, aD)
	a = m.M
	v = ci
	goto V
ak:
	cp = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[288])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aR == 0 {
		goto al
	}
	cr = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = cr
am:
	if h != 0 {
		goto an
	}
	bu = g
	bv = af
	bw = 0
	goto w
ai:
	ae = m.G1
	Fn11198(m, ae+17845, 61, ae+1772)
	a = m.M
	Fn11309(m, A, b+72, b+76, b+68)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[283])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto ao
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	g = cn
ap:
	af = 63
	if g != 0 {
		goto ak
	}
	aP = af
	goto aj
ao:
	co = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	g = co
	goto ap
al:
	cs = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = cs
	goto am
an:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	ct = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[284])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aV == 0 {
		goto aq
	}
	cv = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	ag = cv
ar:
	if ag == 0 {
		bs = af
		bt = h
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11178(m, cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11178(m, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn11178(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn11310(m, A, p, o, q)
	a = m.M
	d = ag
	goto e
aq:
	cw = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	ag = cw
	goto ar
W:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a1, cD)
	a = m.M
	if cE != 0 {
		goto as
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	s = d
	t = 64
	u = a2
	goto b
A:
	ai = Fn11201(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		i = ai
		goto Y
	}
	s = d
	t = 64
	u = 0
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Z:
	cI = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	w = cI
	goto aa
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cK = m.G12
	if cJ == cK {
		goto at
	}
	j = 0
	r = i
	N = -2147483646
	O = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	a9 = 0
	e = Fn11204(m, r, O, N, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if j == a9 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if e == P {
		s = d
		t = L
		u = P
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G14
	if cL != cM {
		goto D
	}
	cN = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if cN == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		bh = al
		goto au
	}
	bg = al + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	an = bh
	z = e
av:
	if 1073741823 < an {
		goto E
	}
	bi = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	cP = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[282])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if bl == bj {
		goto aw
	}
	cR = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, z)
	a = m.M
	bm = cR
ax:
	bn = 0
	if bm < bn {
		s = d
		t = L
		u = bn
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		C = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		C = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = d
	goto d
at:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aj = 3
	ak = b + 56
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		j = x
		r = y
		N = aj
		O = ak
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		j = x
		r = y
		N = aj
		O = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = x
	r = y
	N = aj
	O = ak
	goto o
D:
	am = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		s = d
		t = L
		u = P
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	an = cO
	z = am
	goto av
aw:
	cS = m.Env.PyObject_SetAttr(m, c, bk, z)
	a = m.M
	bm = cS
	goto ax
ad:
	cW = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	Q = cW
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	F = Q
	G = C
	goto J
}
func Fn11313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bR, b, bS, X, Y, au, bT, bU, q, B, bV, bW, bX, C, av int32
	var g, aw, ax, bY, bZ, v, ay, az, D, E, b0, b1, b2, aA, aB, F int32
	var y, b3, aC, aD, aE, aF, G, b4, aG, aH, b5, Z, aI, aa, b6, H int32
	var i, aJ, I, r, J, aK, aL, b7, K, aM, L, N, O, b8, aN, b9 int32
	var aO, ca, aP, cb, ab, ac, ad, ae, aQ, cc, aR, aS, cd, aT, h, aU int32
	var af, aV, aW, ag, aX, aY, aZ, a0, ce, s, cf, cg, ch, f, a1, a2 int32
	var a3, ci, a4, cj, a5, ck, cl, k, P, a6, cm, a7, cn, a8, co, cp int32
	var c, a9, ba, ah, cq, bb, bc, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, Q, cC, R, ai, bd, d, be, cD, aj, cE, z, bf, bg, cF int32
	var cG, cH, bh, t, bi, bj, e, bk, bl, ak, cI, bm, bn, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, S, cU, T, al, bo, j, am, cV int32
	var cW, cX, bp, bq, br, cY, U, cZ, c0, c1, an, ao, ap, V, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, aq, ar, as, l, n, o, p, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, w, bL, x, bM, bN, u, W, bO int32
	var bP, bQ, A int32
	var c2 int64
	_, _, _ = bX, b2, b5
	at = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == at {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto a
	}
	if X == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 97821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 124857
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+124398, b)
	a = m.M
a:
	bQ = m.G1
	Fn11198(m, bQ+97365, 70, bQ+1772)
	a = m.M
	A = 0
d:
	m.G0 = b + 96
	return A
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		A = u
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		A = u
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = u
	goto d
f:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		u = x
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		u = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = x
	goto e
b:
	bL = m.G1
	Fn11198(m, bL+97365, w, bL+1772)
	a = m.M
	x = 0
	goto f
p:
	w = 74
	goto b
c:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if o == 0 {
		w = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		w = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		w = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = p
	goto b
i:
	l = aq
	n = 0
	o = ar
	p = as
	goto c
s:
	aq = d
	ar = P
	as = 75
	goto i
J:
	bA = m.G1
	Fn11198(m, bA+97365, 71, bA+1772)
	a = m.M
	u = 0
	goto e
K:
	F = D
	y = b + 79
L:
	b3 = m.G1
	aC = 100
	aD = base.I32_div_s(F, aC)
	aE = F - aD*aC
	aF = aE >> 31
	G = aE ^ aF - aF
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+744880+G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(y+-3))) = uint16(b4)
	aG = y + -2
	if 198 < uint32(F+99) {
		F = aD
		y = aG
		goto L
	}
	aH = y + -3
	b5 = base.B2i32(uint32(G) < 10)
	if uint32(G) < 10 {
		goto M
	}
	Z = aH
N:
	aI = b + 78 - Z
	if -1 < D {
		H = Z
		i = aI
		goto O
	}
	if uint32(G) < 10 {
		goto P
	}
	aa = y + -4
Q:
	b6 = 45
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b6)
	H = aa
	i = aI + 1
O:
	if i == 1 {
		goto R
	}
	aJ = 0
	if aJ < i {
		goto S
	}
	I = aJ
T:
	r = m.Env.PyUnicode_New(m, I, int32(127))
	a = m.M
	if r == 0 {
		goto p
	}
	J = I - i
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK&32 == 0 {
		goto U
	}
	if aK&64 != 0 {
		goto V
	}
	aL = 28
W:
	K = r + aL
X:
	if J < 1 {
		goto t
	}
	if J == 0 {
		goto t
	}
	base.MemoryFill(m, K, int32(32), J)
t:
	if i < 1 {
		h = r
		goto j
	}
	aM = i & 3
	if uint32(i) < 4 {
		ac = 0
		goto Y
	}
	L = 0
Z:
	N = K + J + L
	O = H + L
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(b8)
	aN = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+aN))))
	*(*uint8)(unsafe.Add(a, uint32(N+aN))) = uint8(b9)
	aO = 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aO))))
	*(*uint8)(unsafe.Add(a, uint32(N+aO))) = uint8(ca)
	aP = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O+aP))))
	*(*uint8)(unsafe.Add(a, uint32(N+aP))) = uint8(cb)
	ab = L + 4
	if i&2147483644 != ab {
		L = ab
		goto Z
	}
	if aM == 0 {
		h = r
		goto j
	}
	ac = ab
Y:
	ad = K + (ac + I - i)
	ae = H + ac
	aQ = aM
aa:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cc)
	aR = 1
	aS = aQ + -1
	if aS != 0 {
		ad = ad + aR
		ae = ae + aR
		aQ = aS
		goto aa
	}
	h = r
j:
	if D != 1 {
		goto ab
	}
	aU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[291])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aV {
		s = af
		goto u
	}
	aY = aU + 1056204
	aZ = aV
	a0 = af
ac:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = ce
u:
	cf = m.G5
	if s != cf {
		f = s
		goto ad
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[292])))
	f = ch
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ci = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[283])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a5 == 0 {
		goto af
	}
	ck = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	k = ck
ag:
	P = 0
	if k != 0 {
		goto ah
	}
	a6 = 0
	l = a6
	n = a6
	o = P
	p = 74
	goto c
ai:
	if q == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
aj:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if v == 0 {
		goto J
	}
	D = m.Env.PyObject_Size(m, v)
	a = m.M
	if D != -1 {
		goto K
	}
	w = 72
	goto b
n:
	if l2 != 1 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	g = C
	goto k
o:
	bT = m.G1
	bU = Fn11299(m, l3, l1+l2<<2, b+64, b+60, l2, X, bT+97821)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU < 0 {
		goto ai
	}
	if l2 != 0 {
		g = q
		goto k
	}
	if q != 0 {
		g = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 97821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 124857
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+124398, b+32)
	a = m.M
	goto a
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto o
M:
	Z = aG
	goto N
P:
	aa = aH
	goto Q
R:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aT = m.Env.PyUnicode_FromOrdinal(m, cd)
	a = m.M
	if aT == 0 {
		goto p
	}
	h = aT
	goto j
S:
	I = i
	goto T
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	K = b7
	goto X
V:
	aL = 20
	goto W
ab:
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[290])))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		s = ag
		goto u
	}
	aY = aW + 1056800
	aZ = aX
	a0 = ag
	goto ac
af:
	cl = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	k = cl
	goto ag
ah:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[293])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto am
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	c = co
an:
	if c != 0 {
		goto ao
	}
	aq = k
	ar = P
	as = 74
	goto i
am:
	cp = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	c = cp
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G27
	if ah != cq {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb <= 1073741823 {
		goto aq
	}
	d = c
l:
	be = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[285])))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[294])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if z == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		t = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	t = z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = 75
	e = Fn11204(m, t, b+68, -2147483647, bi)
	a = m.M
	if e != 0 {
		goto as
	}
	l = d
	n = t
	o = 0
	p = bj
	goto c
z:
	if 1073741823 < ai {
		d = R
		goto l
	}
	bd = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		d = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = R
	goto l
ap:
	cr = m.G26
	if ah != cr {
		goto at
	}
	cs = m.G26
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cu
A:
	if Q != 0 {
		goto au
	}
	l = 0
	n = c
	o = P
	p = 74
	goto c
aq:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	R = c
	ai = bc
	goto z
at:
	cv = m.G10
	if ah == cv {
		cw = m.G10
		cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
		cy = m.T0[cx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cy
		goto A
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[295])))
	cB = m.Env.PyObject_Format(m, c, cA)
	a = m.M
	Q = cB
	goto A
au:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	R = Q
	ai = cC
	goto z
ar:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto av
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bg, cG)
	a = m.M
	if cH == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bh = Fn11201(m, aj)
	a = m.M
	if bh == 0 {
		goto s
	}
	t = bh
	goto y
as:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = m.G27
	if ak != cI {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto ax
	}
	j = e
m:
	am = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	U = 7
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = 25
	ao = 31
	ap = 2
	V = Fn11314(m, b+64, U, cY+cZ+c0+c1+23, bq<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bq)>>(uint(ap)%32))&U|(bp<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bp)>>(uint(ap)%32))&U)|(br<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(br)>>(uint(ap)%32))&U))
	a = m.M
	if V != 0 {
		goto ay
	}
	l = d
	n = j
	o = 0
	p = 74
	goto c
C:
	if 1073741823 < al {
		j = T
		goto m
	}
	bo = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		j = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto m
aw:
	cJ = m.G26
	if ak != cJ {
		goto az
	}
	cK = m.G26
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = cM
D:
	if S == 0 {
		aq = d
		ar = e
		as = bj
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	al = cU
	goto C
ax:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	T = e
	al = bn
	goto C
az:
	cN = m.G10
	if ak == cN {
		cO = m.G10
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = cQ
		goto D
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[295])))
	cT = m.Env.PyObject_Format(m, e, cS)
	a = m.M
	S = cT
	goto D
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		x = V
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		x = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = V
	goto f
}
func Fn11686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bD, c, bE, I, J, S, K, bF, bG, i, C, bH, bI, bJ, D int32
	var T, b, U, V, bK, bL, E, W, X, F, bM, bN, bO, Y, Z, aa int32
	var ab, bP, ac, bQ, ad, bR, bS, e, bT, ae, bU, af, bV, bW, j, ag int32
	var ah, ai, bX, L, bY, v, aj, ak, bZ, b0, b1, al, l, am, an, ao int32
	var ap, b2, aq, b3, ar, b4, b5, f, b6, as, b7, at, b8, b9, k, au int32
	var av, aw, ca, N, cb, w, ax, ay, cc, cd, ce, az, n, aA, aB, aC int32
	var aD, aE, aF, aG, aH, cf, cg, G, aI, aJ, aK, aL, ch, aM, ci, aN int32
	var cj, ck, g, aO, cl, O, cm, x, aP, aQ, cn, co, cp, aR, o, aS int32
	var aT, aU, aV, cq, aW, cr, aX, cs, ct, cu, cv, aY, cw, aZ, cx, a0 int32
	var cy, cz, h, a1, a2, cA, P, cB, y, a3, a4, cC, cD, cE, a5, p int32
	var a6, a7, a8, a9, cF, ba, cG, bb, cH, cI, q, bc, bd, cJ, cK, be int32
	var cL, bf, cM, cN, cO, cP, bg, bh, bi, cQ, cR, H, bj, bk, bl, bm int32
	var bn, bo, bp, bq, r, s, br, bs, bt, z, A, bu, bv, bw, bx, d int32
	var by, Q, bz, t, u, bA, bB, bC, B int32
	var cS int64
	_, _ = bJ, bO
	R = 0
	bD = m.G0
	c = bD - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	bE = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cS
	if l3 == R {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 61240
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 124857
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, F+124398, c)
	a = m.M
b:
	bC = m.G1
	Fn11507(m, bC+61210, 537, bC+2541)
	a = m.M
	B = 0
c:
	m.G0 = c + 64
	return B
d:
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		B = t
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = t
	goto c
a:
	by = m.G1
	Fn11507(m, by+61210, d, by+2541)
	a = m.M
	Q = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bz == Q {
		B = Q
		goto c
	}
	t = Q
	u = bz
	goto d
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	bP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[301])))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ad == 0 {
		goto R
	}
	bR = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	e = bR
S:
	if e != 0 {
		goto T
	}
	d = 545
	goto a
U:
	if i == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
V:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	E = m.Env.PyObject_VectorcallMethod(m, bL, c+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	if E != 0 {
		goto Q
	}
	d = 544
	goto a
i:
	if l2 != 1 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	b = D
	goto f
j:
	K = 0
	bF = m.G1
	bG = Fn11625(m, l3, l1+l2<<2, c+56, K, c+52, l2, I, bF+61240, K)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bG < K {
		goto U
	}
	if l2 != 0 {
		b = i
		goto f
	}
	if i != 0 {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 61240
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 124857
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, C+124398, c+32)
	a = m.M
	goto b
O:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < S {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = S + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	goto j
R:
	bS = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	e = bS
	goto S
T:
	bT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[302])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if af == 0 {
		goto Y
	}
	bV = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	j = bV
Z:
	if j == 0 {
		bt = e
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ai = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[303])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[304])))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, L, bY)
	a = m.M
	if v == 0 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		l = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	l = v
o:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if j == l {
		goto r
	}
	b2 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[301])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if ar == 0 {
		goto ab
	}
	b4 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	f = b4
ac:
	if f != 0 {
		goto ad
	}
	d = 545
	goto a
Y:
	bW = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	j = bW
	goto Z
s:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bx
	goto a
g:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		d = A
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		d = A
		goto a
	}
	bw = z
	bx = A
	goto s
m:
	z = bt
	A = 545
	goto g
e:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		d = s
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		d = s
		goto a
	}
	bw = r
	bx = s
	goto s
t:
	r = j
	s = 545
	goto e
aa:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ae
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, ak, b0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	al = Fn11510(m, L)
	a = m.M
	if al == 0 {
		goto t
	}
	l = al
	goto o
u:
	r = k
	s = 545
	goto e
v:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	t = bq
	u = b
	goto d
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 1
ag:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	G = m.Env.PyObject_VectorcallMethod(m, cg, c+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if G != 0 {
		goto ah
	}
	d = 550
	goto a
r:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF < 1073741824 {
		bp = aF
		goto v
	}
	t = aE
	u = b
	goto d
ab:
	b5 = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	f = b5
	goto ac
ad:
	b6 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[302])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if at == 0 {
		goto ai
	}
	b8 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	k = b8
aj:
	if k == 0 {
		bt = f
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[303])))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[306])))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, N, cb)
	a = m.M
	if w == 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		n = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	n = w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if k != n {
		goto af
	}
	goto r
ai:
	b9 = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	k = b9
	goto aj
ak:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto al
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, ay, cd)
	a = m.M
	if ce == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	az = Fn11510(m, N)
	a = m.M
	if az == 0 {
		goto u
	}
	n = az
	goto y
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	ch = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[307])))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aN == 0 {
		goto am
	}
	cj = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	g = cj
an:
	if g != 0 {
		goto ao
	}
	d = 551
	goto a
am:
	ck = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	g = ck
	goto an
ao:
	aO = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[303])))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[308])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, O, cm)
	a = m.M
	if x == 0 {
		goto ap
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		o = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	o = x
C:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if g != o {
		goto F
	}
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[307])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aX == 0 {
		goto aq
	}
	cs = m.G18
	ct = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, b, aW, cs)
	a = m.M
	aY = ct
ar:
	if 0 <= aY {
		goto F
	}
	d = 552
	goto a
ap:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto G
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aQ, co)
	a = m.M
	if cp != 0 {
		goto as
	}
	z = g
	A = 551
	goto g
G:
	aR = Fn11510(m, O)
	a = m.M
	if aR != 0 {
		o = aR
		goto C
	}
	z = g
	A = 551
	goto g
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
F:
	cw = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[309])))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a0 == 0 {
		goto at
	}
	cy = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	h = cy
au:
	a1 = 553
	if h == 0 {
		d = a1
		goto a
	}
	a2 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[303])))
	P = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[308])))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, P, cB)
	a = m.M
	if y == 0 {
		goto av
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		p = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	p = y
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if h != p {
		goto h
	}
	cF = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[310])))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bb == 0 {
		goto aw
	}
	cH = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	q = cH
ax:
	if q == 0 {
		d = a1
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	cJ = m.G5
	if q != cJ {
		goto h
	}
	cK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[309])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if bf == 0 {
		goto ay
	}
	cM = m.G5
	cN = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, b, be, cM)
	a = m.M
	bg = cN
az:
	if 0 <= bg {
		goto h
	}
	d = 554
	goto a
aq:
	cu = m.G18
	cv = m.Env.PyObject_SetAttr(m, b, aW, cu)
	a = m.M
	aY = cv
	goto ar
at:
	cz = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	h = cz
	goto au
av:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto L
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a4, cD)
	a = m.M
	if cE != 0 {
		goto aA
	}
	r = h
	s = 553
	goto e
L:
	a5 = Fn11510(m, P)
	a = m.M
	if a5 != 0 {
		p = a5
		goto H
	}
	r = h
	s = 553
	goto e
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
h:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 1
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	H = m.Env.PyObject_VectorcallMethod(m, cR, c+56, int32(-2147483647), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if H != 0 {
		goto aC
	}
	d = 555
	goto a
aw:
	cI = m.Env.PyObject_GetAttr(m, b, ba)
	a = m.M
	q = cI
	goto ax
ay:
	cO = m.G5
	cP = m.Env.PyObject_SetAttr(m, b, be, cO)
	a = m.M
	bg = cP
	goto az
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= bo {
		t = bn
		u = b
		goto d
	}
	bp = bo
	goto v
}
