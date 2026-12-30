//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p98"
	"unsafe"
)

func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, H, bm, I, J, ae, K, af, L, ag, N, ah, O, bn, bo int32
	var ai, bp, aj, bq, ak, q, al, br, am, bs, an, r, bt, P, bu, Q int32
	var s, ao, ap, t, aq, R, S, T, ar, U, as, bv, at, bw, au, V int32
	var bx, av, by, aw, i, bz, ax, ay, bA, bB, bC, j, k, d, az, bD int32
	var aA, bE, W, bF, l, aB, aC, bG, bH, bI, aD, e, bJ, bK, X, Y int32
	var aE, aF, aG, aH, n, h, aI, aJ, c, aK, aL, aM, aN, aO, aP, bL int32
	var o, bM, aQ, aR, Z, bN, f, aS, bO, bP, aT, aU, aV, aW, aX, aa int32
	var aY, u, v, w, aZ, ab, a0, bQ, ac, x, ad, a1, g, y, a2, a3 int32
	var z, a4, a5, A, a6, a7, B, a8, a9, ba, C, bR, bS, bT, D, bb int32
	var bc, E, bd, be, F, bf, bg, G, bh, bi, bj, p int32
	var bk, bU, bV int64
	_, _, _ = bz, bC, bT
	bl = m.G0
	b = bl - 112
	m.G0 = b
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	H = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 76433
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24710
	bz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ax = i + 5792
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 2 {
		goto H
	}
	ay = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, i+98279, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bj = m.G1
	Fn393(m, bj+76414, 2568, bj+1936)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 76433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, C+98279, b+32)
	a = m.M
	goto e
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
J:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bE, W, bF)
	a = m.M
	if l == 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		e = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
	e = l
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G43
	if bJ == bK {
		goto L
	}
	n = e
	h = 0
	aI = b + 68
	aJ = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn404(m, n, aI, aJ)
	a = m.M
	if h == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if c != 0 {
		goto N
	}
	v = d
	w = 2570
j:
	aZ = m.G1
	Fn393(m, aZ+76414, w, aZ+1936)
	a = m.M
	ab = v
	a0 = 0
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ab
	x = a0
	ad = bQ
P:
	if 1073741823 < ad {
		g = x
		goto k
	}
	a1 = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1
	if a1 != 0 {
		g = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	g = x
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		p = g
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		p = g
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = g
	goto c
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = Q
		goto w
	case 1:
		ap = Q
		goto x
	case 2:
		goto Q
	default:
		goto E
	}
p:
	O = 0
	bn = m.G1
	bo = Fn529(m, l3, l1+l2<<2, b+64, O, b+96, l2, I, bn+76433, O)
	a = m.M
	if bo < O {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		q = ai
		goto R
	}
	bp = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aj {
		goto S
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj + 1
S:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	q = ak
R:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		r = al
		goto T
	}
	br = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < am {
		goto U
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = am + 1
U:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	r = an
T:
	if 1 < uint32(l2) {
		j = q
		k = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt == 0 {
		ba = l2
		goto t
	}
	P = l2 + 1
	if P == 2 {
		j = q
		k = r
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bu == 0 {
		ba = P
		goto t
	}
	j = q
	k = r
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto q
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto r
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto s
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if R != 0 {
		V = R
		goto ab
	}
	bv = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < at {
		goto ac
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = at + 1
ac:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	V = au
ab:
	if S != 0 {
		j = V
		k = S
		goto a
	}
	bx = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < av {
		goto ad
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = av + 1
ad:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	j = V
	k = aw
	goto a
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = t
	S = ap
	goto w
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	ap = s
	goto x
F:
	ax = i + 6863
	goto G
H:
	ay = 2
	goto I
K:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto y
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aC, bH)
	a = m.M
	if bI != 0 {
		goto ag
	}
	v = d
	w = 2570
	goto j
y:
	aD = Fn415(m, W)
	a = m.M
	if aD != 0 {
		e = aD
		goto u
	}
	v = d
	w = 2570
	goto j
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
L:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	n = X
	h = Y
	aI = b + 64
	aJ = 2
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bL = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[5])))
	if c != bM {
		goto aj
	}
	if o <= 1073741823 {
		goto ak
	}
	g = c
	goto k
aj:
	if 1073741823 < o {
		Z = o
		goto al
	}
	aR = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	Z = aR
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bN = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	if f == 0 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
an:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[7])))
	aT = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483645), f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if aT == 0 {
		goto ao
	}
	ab = c
	a0 = aT
	goto O
ak:
	aQ = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	ac = c
	x = c
	ad = aQ
	goto P
d:
	v = c
	w = u
	goto j
am:
	aa = 2573
	if 1073741823 < Z {
		u = aa
		goto d
	}
	aY = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		u = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = aa
	goto d
ao:
	u = 2573
	goto d
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, J, bk, x, ab, K, ac, L, ad, N, ae, O, af, P, bl int32
	var bm, Q, ag, R, ah, S, ai, T, aj, y, bn, bo, bp, U, bq, br int32
	var ak, al, V, am, W, bs, an, ao, X, o, p, bt, bu, bv, bw, ap int32
	var aq, c, ar, bx, by, bz, as, bA, Y, bB, r, at, au, bC, bD, bE int32
	var av, e, bF, bG, q, f, aw, ax, ay, az, bH, bI, aA, bJ, Z, bK int32
	var aB, s, g, t, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, bL, h, aO, bM, bN, aP, aQ, aR, aS, aT, aa, aU, aV, i, j int32
	var k, aW, aX, l, n, aY, u, z, aZ, a0, A, a1, a2, B, a3, a4 int32
	var C, a5, a6, D, a7, a8, v, E, bO, bP, bQ, F, a9, ba, G, bb int32
	var bc, H, bd, be, I, bf, bg, bh, w int32
	var bi, bR, bS int64
	_, _ = bp, bQ
	bj = m.G0
	b = bj - 112
	m.G0 = b
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	J = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 76103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, y+98279, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bh = m.G1
	Fn393(m, bh+76061, 4546, bh+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 112
	return w
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 76103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, E+98279, b+32)
	a = m.M
	goto d
F:
	v = p + 2
	goto b
G:
	v = p + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
H:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Y, bB)
	a = m.M
	if r == 0 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	e = r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF != bG {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
L:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bI = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[11])))
	if aA == 0 {
		goto M
	}
	s = q
	g = aA
	t = f
	aC = b + 64
	aD = 2
N:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
O:
	d = m.Env.PyObject_Vectorcall(m, s, aC, aD, g)
	a = m.M
	if t == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if d != 0 {
		goto P
	}
	l = 4566
	n = c
a:
	aY = m.G1
	Fn393(m, aY+76061, l, aY+1936)
	a = m.M
	u = 0
	z = n
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		w = u
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		w = u
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = u
	goto f
x:
	ak = 0
	al = (ak - l2) & 3
	if al == ak {
		X = l2
		goto R
	}
	V = b + 96 + l2<<2
	am = al
	W = l2
S:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if bs == 0 {
		v = W
		goto b
	}
	an = W + 1
	ao = am + -1
	if ao != 0 {
		V = V + 4
		am = ao
		W = an
		goto S
	}
	X = an
R:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 96 + X<<2
	p = X
T:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		v = p
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto U
	}
	v = p + 1
	goto b
C:
	U = 0
	bq = m.G1
	br = Fn529(m, l3, ab, b+64, U, b+96, l2, x, bq+76103, U)
	a = m.M
	if br < U {
		goto d
	}
	goto x
o:
	if l2 != 4 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	goto g
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	P = 0
	bl = m.G1
	bm = Fn529(m, l3, ab, b+64, P, b+96, l2, x, bl+76103, P)
	a = m.M
	if bm < P {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto x
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto p
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto q
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto r
U:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto G
	}
	ap = 4
	aq = p + ap
	if aq != ap {
		o = o + 16
		p = aq
		goto T
	}
	goto g
I:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto y
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, au, bD)
	a = m.M
	if bE != 0 {
		goto ad
	}
	l = 4566
	n = c
	goto a
y:
	av = Fn415(m, Y)
	a = m.M
	if av != 0 {
		e = av
		goto s
	}
	l = 4566
	n = c
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
c:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		l = j
		n = k
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
ae:
	i = e
	j = 4566
	k = c
	goto c
af:
	i = d
	j = 4567
	k = d
	goto c
M:
	aa = 4566
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU <= 1073741823 {
		goto ag
	}
	i = q
	j = aa
	k = c
	goto c
J:
	bJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[11])))
	if aB == Z {
		goto ae
	}
	s = e
	g = aB
	t = Z
	aC = b + 68
	aD = -2147483647
	goto N
P:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[6])))
	if h == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + 1
ai:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	aP = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483645), h)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if aP != 0 {
		u = aP
		z = d
		goto Q
	}
	l = 4567
	n = d
	goto a
ag:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		i = q
		j = aa
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = aa
	k = c
	goto c
}
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, X, bj, w, Y, N, Z, O, aa, bk, bl, P, ab, Q, ac int32
	var x, bm, bn, bo, bp, bq, ad, R, S, ae, br, af, ag, T, k, l int32
	var bs, bt, bu, bv, ah, ai, y, z, A, aj, bw, ak, al, o, bx, by int32
	var am, an, ao, ap, aq, c, ar, bz, i, bA, B, bB, C, bC, bD, e int32
	var as, at, au, bE, bF, D, av, U, aw, ax, ay, az, aA, bG, bH, d int32
	var aB, aC, aD, E, aE, bI, aF, aG, j, bJ, bK, aH, aI, aJ, aK, h int32
	var aL, aM, bL, p, bM, bN, bO, bP, bQ, q, aN, aO, bR, bS, F, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, r, s, aY, aZ, a0, a1, V, a2 int32
	var a3, a4, f, g, a5, W, a6, bT, n, t, a7, a8, G, a9, ba, H int32
	var bb, bc, u, I, bU, bV, bW, J, bd, be, K, bf, bg, bh, v int32
	var bX, L int64
	_, _, _, _ = bo, bx, bJ, bW
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bX = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 85708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24710
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, x+98279, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bh = m.G1
	Fn941(m, bh+85688, 130, bh+825)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 85708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24710
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, I+98279, b+32)
	a = m.M
	goto c
B:
	u = k + 2
	goto b
C:
	u = k + 3
	goto b
f:
	ai = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[15])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	if aj < 1 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bw != 12 {
		goto n
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+779428+al<<2)+1252))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	bx = m.Env.PyObject_Init(m, o, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		i = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = bz
E:
	bA = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if i != z {
		goto F
	}
	if C == 0 {
		goto G
	}
	bC = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, B)
	a = m.M
	e = bC
H:
	as = 132
	if e == 0 {
		f = c
		g = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	D = m.Env.PyObject_VectorcallMethod(m, bF, b+56, int32(-2147483647), au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto i
	}
	U = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		ax = U
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw
J:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if D == 0 {
		f = c
		g = as
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA == 0 {
		aX = D
		goto o
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a6 {
		n = W
		t = c
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a6 + 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = bT
	t = c
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		v = n
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		v = n
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = n
	goto e
r:
	ad = (2 - l2) & 3
	if ad == 0 {
		T = l2
		goto K
	}
	R = l2
	S = b + 72 + l2<<2
	ae = ad
L:
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if br == 0 {
		u = R
		goto b
	}
	af = R + 1
	ag = ae + -1
	if ag != 0 {
		R = af
		S = S + 4
		ae = ag
		goto L
	}
	T = af
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = T
	l = b + 72 + T<<2
M:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if bs == 0 {
		u = k
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bt != 0 {
		goto N
	}
	u = k + 1
	goto b
y:
	bp = m.G1
	bq = Fn1073(m, l3, Y, b+56, b+72, l2, w, bp+85708)
	a = m.M
	if bq < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bk = m.G1
	bl = Fn1073(m, l3, Y, b+56, b+72, l2, w, bk+85708)
	a = m.M
	if bl < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto m
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bu == 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bv == 0 {
		goto C
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto M
	}
	goto f
a:
	a5 = m.G1
	Fn941(m, a5+85688, g, a5+825)
	a = m.M
	n = 0
	t = f
	goto p
n:
	by = *(*int32)(unsafe.Add(a, uint32(y)+152))
	am = m.T0[by].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if am != 0 {
		c = am
		goto D
	}
	an = 130
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		g = an
		goto a
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
	g = an
	goto a
k:
	s = 134
	aY = m.G1
	Fn941(m, aY+29189, s, aY+825)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		f = c
		g = s
		goto a
	}
	V = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		a3 = V
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		f = c
		g = s
		goto a
	}
	a3 = a2
S:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		f = c
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = s
	goto a
o:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto g
F:
	if C == 0 {
		goto T
	}
	bG = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, B)
	a = m.M
	d = bG
U:
	aB = 134
	if d == 0 {
		f = c
		g = aB
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
V:
	aD = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[19])))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[20])))
	if aE < 1 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bI != 32 {
		goto t
	}
	aF = m.G1
	aG = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[20]))) = aG
	j = *(*int32)(unsafe.Add(a, uint32(aF+779428+aG<<2)+1288))
	L = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(j))) = L
	bJ = m.Env.PyObject_Init(m, j, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	h = j
W:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
X:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
Y:
	bL = m.G2
	p = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	q = Fn1082(m, bM, bL+431, bN, h, bO, bP, bQ)
	a = m.M
	if q == 0 {
		r = h
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	F = m.Env.PyObject_VectorcallMethod(m, bS, b+56, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if F == 0 {
		f = c
		g = aB
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto g
	}
	aX = F
	goto o
G:
	bD = m.Env.PyObject_GetAttr(m, i, B)
	a = m.M
	e = bD
	goto H
T:
	bH = m.Env.PyObject_GetAttr(m, i, B)
	a = m.M
	d = bH
	goto U
t:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+152))
	aH = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if aH != 0 {
		h = aH
		goto W
	}
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		r = aI
		goto k
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	r = aK
	goto k
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, ab, a5, v, ac, H, ad, I, ae, a6, a7, J, af, K, ag int32
	var w, a8, a9, ba, bb, bc, ah, L, N, ai, bd, aj, ak, O, k, l int32
	var be, bf, bg, bh, al, am, x, f, bi, P, bj, o, an, ao, bk, bl int32
	var bm, ap, h, aq, ar, as, bn, y, at, bo, au, bp, av, bq, br, d int32
	var Q, R, bs, aw, bt, ax, bu, bv, c, p, bw, ay, bx, by, bz, S int32
	var bA, bB, az, bC, bD, aA, bE, z, T, aB, aC, aD, aE, q, bF, aF int32
	var U, V, W, bG, bH, X, aG, bI, Y, bJ, bK, aH, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, aI, bT, bU, aJ, bV, bW, bX, bY, bZ, b0, aK, b1 int32
	var b2, b3, b4, b5, b6, aL, Z, b7, b8, n, aM, e, aN, aO, aP, aQ int32
	var aR, aS, A, B, C, aT, aa, aU, i, j, aV, aW, g, D, aX, aY int32
	var r, E, b9, ca, cb, F, aZ, a0, G, a1, a2, a3, s int32
	var cc int64
	var cd, ce, t, u float64
	_, _ = ba, cb
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	cc = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	if l3 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto p
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+98279, b)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	a3 = m.G1
	Fn1144(m, a3+87841, 33, a3+1907)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, E+98279, b+32)
	a = m.M
	goto e
A:
	r = k + 2
	goto d
B:
	r = k + 3
	goto d
h:
	am = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	bj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, P, bj)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	h = o
r:
	aq = m.Env.PyObject_IsInstance(m, x, h)
	a = m.M
	if aq != -1 {
		goto D
	}
	A = h
	B = 0
	C = 34
l:
	Fn1135(m, A)
	a = m.M
	Fn1135(m, B)
	a = m.M
	aT = m.G1
	Fn1144(m, aT+87841, C, aT+1907)
	a = m.M
	aa = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == aa {
		g = aa
		goto i
	}
	i = aU
	j = aa
j:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		g = j
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		g = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		s = g
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		s = g
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		s = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = g
	goto g
s:
	ah = (2 - l2) & 3
	if ah == 0 {
		O = l2
		goto E
	}
	L = l2
	N = b + 72 + l2<<2
	ai = ah
F:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if bd == 0 {
		r = L
		goto d
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		L = aj
		N = N + 4
		ai = ak
		goto F
	}
	O = aj
E:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = O
	l = b + 72 + O<<2
G:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be == 0 {
		r = k
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bf != 0 {
		goto H
	}
	r = k + 1
	goto d
x:
	bb = m.G1
	bc = Fn1186(m, l3, ac, b+56, b+72, l2, v, bb+87864)
	a = m.M
	if bc < 0 {
		goto e
	}
	goto s
p:
	if l2 != 2 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto h
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a6 = m.G1
	a7 = Fn1186(m, l3, ac, b+56, b+72, l2, v, a6+87864)
	a = m.M
	if a7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto q
H:
	bg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bh == 0 {
		goto B
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto G
	}
	goto h
t:
	A = 0
	B = aR
	C = aS
	goto l
u:
	aR = 0
	aS = 34
	goto t
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto M
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ao, bl)
	a = m.M
	if bm == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ap = Fn1152(m, P)
	a = m.M
	if ap == 0 {
		goto u
	}
	h = ap
	goto r
D:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aq != 0 {
		goto N
	}
	bn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
O:
	if f != 0 {
		i = f
		j = y
		goto j
	}
	g = y
	goto i
N:
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[32])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto P
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	d = bq
Q:
	Q = 0
	R = 36
	if d == Q {
		aR = Q
		aS = R
		goto t
	}
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[32])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto R
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, x, aw)
	a = m.M
	c = bu
S:
	if c == 0 {
		A = d
		B = Q
		C = R
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G35
	if p != bw {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G35
	if ay != bx {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ce = *(*float64)(unsafe.Add(a, uint32(d)+8))
	by = m.G31
	if base.F64_ne(ce, cd) != 0 {
		goto b
	}
	e = by
a:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		i = f
		j = e
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		i = f
		j = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = f
	j = e
	goto j
P:
	br = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	d = br
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, x, aw)
	a = m.M
	c = bv
	goto S
m:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
	e = n
	goto a
n:
	b8 = m.G30
	n = b8
	goto m
o:
	b7 = m.G31
	if Z == 0 {
		n = b7
		goto m
	}
	goto n
c:
	aL = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aL != 0 {
		e = aL
		goto a
	}
	A = d
	B = c
	C = R
	goto l
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = b5 - b6
	goto o
W:
	bM = m.G17
	if p != bM {
		goto X
	}
	bN = m.G31
	if d == c {
		e = bN
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G17
	if bO != bP {
		goto c
	}
	bQ = m.G30
	bR = m.G31
	bS = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bS != 0 {
		goto Y
	}
	aI = bQ
Z:
	e = aI
	goto a
b:
	bL = m.G30
	e = bL
	goto a
T:
	bC = m.G36
	if p != bC {
		goto W
	}
	bD = m.G31
	if d == c {
		e = bD
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G36
	if aA != bE {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != T {
		goto ab
	}
	q = int32(uint32(z) >> 3)
ac:
	bF = m.G31
	if q == 0 {
		n = bF
		goto m
	}
	if q == 1 {
		goto V
	}
	aF = q<<2 + 8
	U = d + aF
	V = q
	W = c + aF
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bG - bH
	if uint32(V) < 2 {
		Z = X
		goto o
	}
	aG = -4
	if X == 0 {
		U = U + aG
		V = V + -1
		W = W + aG
		goto ad
	}
	Z = X
	goto o
U:
	bz = m.G36
	if ay != bz {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = m.G31
	if base.F64_ne(t, base.F64_convert_i32_s(bA*(1-S&3))) != 0 {
		goto b
	}
	e = bB
	goto a
ae:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(t)<<1) {
		goto b
	}
	az = S & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto af
	}
	if 1 < uint32(az) {
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
af:
	if az == 0 {
		goto b
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bI = m.G35
	if aA != bI {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Y) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = m.G31
	if base.F64_ne(u, base.F64_convert_i32_s(bJ*(1-Y&3))) != 0 {
		goto b
	}
	e = bK
	goto a
ab:
	aB = 3
	aC = z & aB
	if aC != T&aB {
		goto n
	}
	aD = 3
	aE = int32(uint32(z) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(T)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto n
	}
	q = aE
	goto ac
ag:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aH = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aH) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ah:
	if aH == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
X:
	bT = m.G37
	if p != bT {
		goto ai
	}
	bU = m.G31
	if d == c {
		e = bU
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G37
	if aJ != bV {
		goto aj
	}
	bW = Fn1194(m, d, c)
	a = m.M
	e = bW
	goto a
Y:
	aI = bR
	goto Z
ai:
	bZ = m.G38
	if p != bZ {
		goto c
	}
	b0 = m.G31
	if d == c {
		e = b0
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G38
	if aK != b1 {
		goto ak
	}
	b2 = Fn1196(m, d, c)
	a = m.M
	e = b2
	goto a
aj:
	bX = m.G38
	if aJ != bX {
		goto c
	}
	bY = Fn1195(m, d, c)
	a = m.M
	e = bY
	goto a
ak:
	b3 = m.G37
	if aK != b3 {
		goto c
	}
	b4 = Fn1197(m, d, c)
	a = m.M
	e = b4
	goto a
}
func Fn1333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, f, y, bq, br, ac, bs, bt, bu, bv, ad, G, bw, ae, bx, by int32
	var c, z, bz, h, bA, H, af, bB, I, ag, bC, ah, ai, bD, q, J int32
	var aj, K, ak, al, am, an, r, ao, L, N, O, bE, bF, P, ap, bG int32
	var bH, bI, bJ, s, aq, A, i, bK, bL, bM, bN, bO, B, ar, as, t int32
	var at, au, g, av, aw, ax, bP, Q, bQ, u, ay, az, bR, bS, bT, aA int32
	var bU, aB, R, bV, aC, bW, bX, j, aD, aE, bY, aF, bZ, S, b0, v int32
	var aG, aH, b1, b2, b3, aI, aJ, aK, aL, d, b4, aM, T, b5, aN, b6 int32
	var b7, k, b8, b9, U, V, aO, aP, aQ, aR, w, aS, l, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, C, a1, a2, W, a3, a4, e, ca, a5, X, cb int32
	var a6, cc, cd, n, ce, cf, Y, Z, a7, a8, a9, ba, x, bb, o, bc int32
	var bd, be, bf, bg, bh, bi, bj, D, bk, bl, aa, bm, bn, b, ab, cg int32
	var bo, E, F int32
	var p float64
	bp = m.G0
	f = bp - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bq {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		F = 0
	}
g:
	m.G0 = f + 16
	return F
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	F = E
	goto g
a:
	ab = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == ab {
		E = ab
		goto c
	}
	bo = m.G1
	Fn1331(m)
	a = m.M
	Fn1224(m, bo+87610, b, bo+2295)
	a = m.M
	E = ab
	goto c
h:
	ca = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[33])))
	X = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a6 == 0 {
		goto H
	}
	cc = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, X, a5)
	a = m.M
	n = cc
I:
	if n == 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = m.G43
	if ce == cf {
		goto K
	}
	x = e
	bb = f + 12
	o = 0
	bc = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	bd = Fn1212(m, x, bb, bc)
	a = m.M
	if o == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if bd != 0 {
		goto M
	}
	b = 261
	goto a
j:
	b4 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[34])))
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aN == 0 {
		goto N
	}
	b6 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, T, aM)
	a = m.M
	k = b6
O:
	if k == 0 {
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G43
	if b8 == b9 {
		goto Q
	}
	w = d
	aS = f + 12
	l = 0
	aT = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	aU = Fn1212(m, w, aS, aT)
	a = m.M
	if l == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if aU != 0 {
		goto S
	}
	b = 263
	goto a
s:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		E = aJ
		goto c
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	E = aL
	goto c
t:
	bU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aC == 0 {
		goto T
	}
	bW = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, aB)
	a = m.M
	j = bW
U:
	if j != 0 {
		goto V
	}
	b = 262
	goto a
b:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g == 0 {
		goto t
	}
	ax = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[36])))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bP, Q, bQ)
	a = m.M
	if u == 0 {
		goto W
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		e = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	e = u
	goto h
d:
	g = 0
	goto b
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		b = z
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		b = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = z
	goto a
e:
	if 0 <= t {
		g = t
		goto b
	}
	goto v
w:
	i = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	if i == 0 {
		goto v
	}
	bK = m.G31
	if i == bK {
		goto x
	}
	bL = m.G30
	if i == bL {
		goto x
	}
	bM = m.G5
	if i != bM {
		goto X
	}
x:
	bN = m.G31
	B = base.B2i32(i == bN)
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		t = B
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		t = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = B
	goto e
f:
	g = base.B2i32(0 < A)
	goto b
l:
	if s == 0 {
		g = H
		goto b
	}
	if q&2 != 0 {
		goto Z
	}
	aq = s
aa:
	A = aq
	goto f
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = bI - bJ
	goto l
G:
	if l2 != 0 {
		goto s
	}
	b = 263
	goto a
F:
	if l2 != 0 {
		goto t
	}
	b = 261
	goto a
E:
	br = m.G5
	if l2 == br {
		goto ac
	}
	ac = 258
	if l2 == 0 {
		b = ac
		goto a
	}
	bs = m.G1
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+30419)
	a = m.M
	b = ac
	goto a
ac:
	bv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[33])))
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ae == 0 {
		goto ad
	}
	bx = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, G, ad)
	a = m.M
	c = bx
ae:
	z = 260
	if c == 0 {
		b = z
		goto a
	}
	bz = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[37])))
	bA = m.G5
	if h == bA {
		goto y
	}
	H = 0
	if c == h {
		g = H
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G35
	if af != bB {
		goto af
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(I) {
		goto ag
	}
	ag = 1
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_gt(p, base.F64_convert_i32_s(bC*(ag-I&3))) != 0 {
		g = ag
		goto b
	}
	goto d
ad:
	by = m.Env.PyObject_GetAttr(m, G, ad)
	a = m.M
	c = by
	goto ae
y:
	bG = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	bH = Fn1334(m, bG)
	a = m.M
	t = bH
	goto e
af:
	bD = m.G36
	if af != bD {
		goto y
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != J {
		goto ah
	}
	r = int32(uint32(q) >> 3)
ai:
	if r == 0 {
		g = H
		goto b
	}
	if r == 1 {
		goto ab
	}
	ao = r<<2 + 8
	L = c + ao
	N = r
	O = h + ao
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bE - bF
	if uint32(N) < 2 {
		s = P
		goto l
	}
	ap = -4
	if P == 0 {
		L = L + ap
		N = N + -1
		O = O + ap
		goto aj
	}
	s = P
	goto l
ag:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	if base.F64_gt(p, float64(0)) == 0 {
		goto d
	}
	g = 1
	goto b
ak:
	ah = I & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	ai = 1
	if uint32(ai) < uint32(ah) {
		g = ai
		goto b
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto w
al:
	if ah == 0 {
		goto d
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto w
	}
	g = 1
	goto b
ah:
	aj = 3
	K = q & aj
	ak = J & aj
	if !(uint32(K) <= uint32(ak)) {
		A = -1
		goto f
	}
	if !(uint32(ak) <= uint32(K)) {
		A = 1
		goto f
	}
	al = 3
	am = int32(uint32(q) >> (uint(al) % 32))
	an = (am - int32(uint32(J)>>(uint(al)%32))) * (1 - K)
	if an != 0 {
		A = an
		goto f
	}
	r = am
	goto ai
Z:
	aq = 0 - s
	goto aa
X:
	bO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	B = bO
	goto Y
W:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto z
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, az, bS)
	a = m.M
	if bT != 0 {
		goto am
	}
	b = 261
	goto a
z:
	aA = Fn1229(m, Q)
	a = m.M
	if aA != 0 {
		e = aA
		goto h
	}
	b = 261
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
T:
	bX = m.Env.PyObject_GetAttr(m, R, aB)
	a = m.M
	j = bX
	goto U
V:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bY = m.G5
	if j == bY {
		goto s
	}
	aF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35])))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, S, b0)
	a = m.M
	if v == 0 {
		goto an
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		d = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
	d = v
	goto j
an:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto B
	}
	b1 = m.G11
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aH, b2)
	a = m.M
	if b3 != 0 {
		goto ao
	}
	b = 263
	goto a
B:
	aI = Fn1229(m, S)
	a = m.M
	if aI != 0 {
		d = aI
		goto j
	}
	b = 263
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
N:
	b7 = m.Env.PyObject_GetAttr(m, T, aM)
	a = m.M
	k = b7
	goto O
P:
	W = 263
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		b = W
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		b = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = W
	goto a
Q:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	w = U
	aS = f + 8
	l = V
	aT = 2
	goto R
S:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	F = aU
	goto g
H:
	cd = m.Env.PyObject_GetAttr(m, X, a5)
	a = m.M
	n = cd
	goto I
J:
	aa = 261
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		b = aa
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		b = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = aa
	goto a
K:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7 + 1
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	x = Y
	bb = f + 8
	o = Z
	bc = 2
	goto L
M:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	F = bd
	goto g
}
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bZ, c, e, b0, b1, aD, b2, b3, b4, l, aE, b5, b6, b7, J, b8 int32
	var b9, aF, aG, K, ca, aH, A, L, aI, aJ, aK, cb, n, aa, h, cc int32
	var aL, cd, ab, aM, ac, aN, aO, ad, ae, aP, w, af, aQ, aR, ce, cf int32
	var cg, x, aS, aT, aU, aV, aW, aX, i, aY, aZ, N, a0, a1, a2, ch int32
	var ag, ci, B, a3, a4, cj, ck, cl, a5, g, cm, a6, cn, a7, co, cp int32
	var d, C, ah, a8, a9, cq, ba, ai, cr, bb, cs, ct, b, aj, bc, ak int32
	var cu, bd, be, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, O, cG int32
	var P, al, bf, f, bg, cH, cI, cJ, bh, bi, y, bj, bk, cK, cL, am int32
	var an, bl, bm, bn, bo, bp, o, z, bq, br, cM, p, bs, j, bt, bu int32
	var bv, bw, bx, by, bz, bA, ao, ap, aq, ar, cN, bB, cO, bC, cP, cQ int32
	var as, Q, bD, bE, R, bF, bG, bH, bI, bJ, bK, bL, at, D, E, F int32
	var G, H, I, au, av, aw, ax, ay, az, aA, S, T, U, V, W, X int32
	var Y, bM, bN, q, r, s, t, u, v, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, k, aB, cR, bY, Z, aC int32
	_ = b7
	bZ = m.G0
	c = bZ - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b0 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		aC = 0
	}
p:
	m.G0 = c + 32
	return aC
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1386(m, l0)
	a = m.M
	aC = Z
	goto p
a:
	aB = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == aB {
		Z = aB
		goto c
	}
	bY = m.G1
	Fn1569(m)
	a = m.M
	Fn1375(m, bY+29334, k, bY+2201)
	a = m.M
	Z = aB
	goto c
d:
	if t == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if s == 0 {
		k = r
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		k = r
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = r
	goto a
q:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bM {
		q = S
		r = T
		s = V
		t = W
		u = X
		v = Y
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		q = S
		r = T
		s = V
		t = W
		u = X
		v = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	q = S
	r = T
	s = V
	t = W
	u = X
	v = Y
	goto d
r:
	if aw == 0 {
		q = au
		r = av
		s = ax
		t = ay
		u = az
		v = aA
		goto d
	}
	S = au
	T = av
	U = aw
	V = ax
	W = ay
	X = az
	Y = aA
	goto q
b:
	au = D
	av = E
	aw = F
	ax = G
	ay = 0
	az = H
	aA = I
	goto r
s:
	at = 0
	D = at
	E = bJ
	F = bK
	G = bL
	H = at
	I = at
	goto b
t:
	bJ = bH
	bK = bI
	bL = 0
	goto s
u:
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	if N == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	a2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ag, ci)
	a = m.M
	if B == 0 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		g = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
	g = B
v:
	cm = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[41])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a7 == 0 {
		goto N
	}
	co = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, g, a6)
	a = m.M
	d = co
O:
	C = 678
	if d != 0 {
		goto P
	}
	ah = 0
	D = g
	E = C
	F = i
	G = ah
	H = ah
	I = ah
	goto b
e:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		Z = aU
		goto c
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	Z = aW
	goto c
x:
	aQ = m.T0[af].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aQ != 0 {
		aX = aP
		i = w
		aY = aQ
		aZ = af
		goto u
	}
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		x = w
		goto e
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = Fn1397(m, aR, cf)
	a = m.M
	if cg != 0 {
		goto Q
	}
	bH = 679
	bI = w
	goto t
k:
	cc = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa != cc {
		goto R
	}
	if aL <= n {
		x = h
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cd+n<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aM < 1073741824 {
		aO = aM
		ad = ab
		goto y
	}
	ae = ab
z:
	aX = n + 1
	i = h
	aY = ae
	aZ = 0
	goto u
L:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aI
	if l2 != 0 {
		goto S
	}
	bJ = 678
	bK = L
	bL = aI
	goto s
K:
	b1 = m.G5
	if l2 == b1 {
		goto T
	}
	aD = 678
	if l2 == 0 {
		k = aD
		goto a
	}
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+30419)
	a = m.M
	k = aD
	goto a
T:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		aE = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = aE + 91938
		b5 = m.G27
		b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
		b7 = m.Env.PyErr_Format(m, b6, aE+11032, c)
		a = m.M
		k = 679
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b8 = m.G20
	if J == b8 {
		goto U
	}
	b9 = m.G21
	if J != b9 {
		goto V
	}
U:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		n = aF
		aa = J
		h = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
	n = aF
	aa = J
	h = l
	goto k
V:
	K = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if K == 0 {
		k = 679
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	if aH != 0 {
		aP = -1
		w = K
		af = aH
		goto x
	}
	A = 0
	S = A
	T = 679
	U = K
	V = A
	W = A
	X = A
	Y = A
	goto q
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aK != 0 {
		aP = aJ
		w = L
		af = aK
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aJ
	aa = cb
	h = L
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
	ae = ad
	goto z
R:
	if aL <= n {
		x = h
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h+n<<2+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		ae = ac
		goto z
	}
	aO = aN
	ad = ac
	goto y
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = w
	goto e
A:
	bH = 678
	bI = i
	goto t
M:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto W
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a4, ck)
	a = m.M
	if cl == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	a5 = Fn1378(m, ag)
	a = m.M
	if a5 == 0 {
		goto A
	}
	g = a5
	goto v
N:
	cp = m.Env.PyObject_GetAttr(m, g, a6)
	a = m.M
	d = cp
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cq = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[42])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if bb == 0 {
		goto X
	}
	cs = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ai, ba)
	a = m.M
	b = cs
Y:
	aj = 0
	if b != 0 {
		goto Z
	}
	bc = 0
	D = bc
	E = C
	F = i
	G = bc
	H = aj
	I = d
	goto b
X:
	ct = m.Env.PyObject_GetAttr(m, ai, ba)
	a = m.M
	b = ct
	goto Y
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = m.G17
	if ak != cu {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= 1073741823 {
		goto ab
	}
	f = b
l:
	bg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = 2
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = Fn1549(m, c+20, 3, cJ+bh, bi<<25>>31+int32(uint32(bi)>>(uint(bh)%32))&7)
	a = m.M
	if y != 0 {
		goto ac
	}
	D = 0
	E = C
	F = i
	G = f
	H = aj
	I = d
	goto b
ad:
	cN = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[45])))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bC == 0 {
		goto ae
	}
	cP = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	as = cP
af:
	if as != 0 {
		goto ag
	}
	Q = 0
	au = Q
	av = C
	aw = i
	ax = Q
	ay = j
	az = Q
	aA = Q
	goto r
m:
	D = ap
	E = C
	F = i
	G = 0
	H = aq
	I = ar
	goto b
C:
	if 1073741823 < al {
		f = P
		goto l
	}
	bf = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	if bf != 0 {
		f = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = P
	goto l
aa:
	cv = m.G36
	if ak != cv {
		goto ah
	}
	cw = m.G36
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	O = cy
D:
	if O == 0 {
		ap = b
		aq = aj
		ar = d
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	P = O
	al = cG
	goto C
ab:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	P = b
	al = be
	goto C
ah:
	cz = m.G35
	if ak == cz {
		cA = m.G35
		cB = *(*int32)(unsafe.Add(a, uint32(cA)+44))
		cC = m.T0[cB].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		O = cC
		goto D
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[46])))
	cF = m.Env.PyObject_Format(m, b, cE)
	a = m.M
	O = cF
	goto D
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G43
	if cK == cL {
		goto ai
	}
	bp = c + 12
	o = 0
	z = d
	bq = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	br = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	p = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[48])))
	if p == 0 {
		ap = y
		aq = o
		ar = z
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bs + 1
ak:
	j = m.Env.PyObject_Vectorcall(m, z, bp, bq, p)
	a = m.M
	if o == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if j != 0 {
		goto ad
	}
	ao = 0
	ap = ao
	aq = ao
	ar = ao
	goto m
ai:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bl {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bl + 1
al:
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bm {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bm + 1
am:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bp = c + 8
	o = an
	z = am
	bq = 2
	goto aj
ae:
	cQ = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	as = cQ
	goto af
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aX
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aC = as
	goto p
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, b, ag, bl, v, ah, K, ai, L, aj, N, bm, bn, O, ak, P int32
	var al, w, bo, bp, bq, Q, br, bs, am, R, S, an, bt, ao, ap, T int32
	var l, n, bu, bv, bw, bx, aq, by, U, x, bz, bA, bB, bC, V, bD int32
	var ar, o, bE, bF, bG, y, bH, W, as, at, bI, X, bJ, p, au, av int32
	var bK, bL, bM, aw, g, bN, bO, Y, Z, ax, ay, az, aA, h, f, aB int32
	var aC, bP, q, aD, c, aE, aF, aa, aG, aH, aI, aJ, bQ, bR, bS, z int32
	var bT, bU, bV, aK, ab, bW, bX, r, ac, aL, aM, aN, bY, bZ, s, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, e int32
	var d, A, a4, a5, a6, ad, a7, B, C, b0, D, ae, E, af, a8, j int32
	var k, a9, ba, i, F, bb, bc, G, bd, be, t, H, b1, b2, b3, I int32
	var bf, bg, J, bh, bi, bj, u int32
	var b4 int64
	_, _ = bq, b3
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ag = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	b4 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 59209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bj = m.G1
	Fn1375(m, bj+59195, 1171, bj+2201)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 59209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+98279, b+32)
	a = m.M
	goto c
E:
	t = l + 2
	goto b
F:
	t = l + 3
	goto b
f:
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	bB = m.Env.PyObject_GetOptionalAttr(m, U, bA, b+64)
	a = m.M
	if bB != 0 {
		goto G
	}
	bC = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < V {
		y = V
		goto q
	}
	bD = m.G5
	ar = V + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ar
	y = ar
q:
	bH = m.G5
	if 1073741823 < y {
		i = bH
		goto g
	}
	W = m.G5
	as = y + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	D = W
	ae = as
	E = 0
	af = W
H:
	if 1073741823 < ae {
		j = D
		k = E
		goto j
	}
	a8 = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a8
	if a8 != 0 {
		j = D
		k = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	j = D
	k = E
j:
	if k == 0 {
		i = j
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		i = j
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		i = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = j
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		u = i
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		u = i
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = i
	goto e
r:
	am = (2 - l2) & 3
	if am == 0 {
		T = l2
		goto I
	}
	R = l2
	S = b + 56 + l2<<2
	an = am
J:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if bt == 0 {
		t = R
		goto b
	}
	ao = R + 1
	ap = an + -1
	if ap != 0 {
		R = ao
		S = S + 4
		an = ap
		goto J
	}
	T = ao
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = T
	n = b + 56 + T<<2
K:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if bu == 0 {
		t = l
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bv != 0 {
		goto L
	}
	t = l + 1
	goto b
B:
	Q = 0
	br = m.G1
	bs = Fn1500(m, l3, ah, b+64, Q, b+56, l2, v, br+59209, Q)
	a = m.M
	if bs < Q {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = 0
	bm = m.G1
	bn = Fn1500(m, l3, ah, b+64, N, b+56, l2, v, bm+59209, N)
	a = m.M
	if bn < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto p
L:
	bw = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bw == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bx == 0 {
		goto F
	}
	aq = l + 4
	if aq != 2 {
		l = aq
		n = n + 16
		goto K
	}
	goto f
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	D = B
	ae = b0
	E = C
	af = o
	goto H
s:
	a7 = m.G1
	Fn1375(m, a7+59195, 1180, a7+2201)
	a = m.M
	B = 0
	C = c
	goto h
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a6 = m.G1
	Fn1375(m, a6+59195, e, a6+2201)
	a = m.M
	ad = 0
	if o == ad {
		j = ad
		k = d
		goto j
	}
	B = ad
	C = d
	goto h
Q:
	at = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
	bJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bI, X, bJ)
	a = m.M
	if p == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		g = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	g = p
t:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = m.G43
	if bN == bO {
		goto S
	}
	h = g
	f = 0
	aB = b + 64 | 4
	aC = -2147483646
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bP = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q == 0 {
		goto U
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
V:
	c = m.Env.PyObject_Vectorcall(m, h, aB, aC, q)
	a = m.M
	if f == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if c != 0 {
		goto W
	}
	e = 1178
	d = 0
	goto a
G:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		e = 1176
		d = x
		goto a
	}
	bE = m.G5
	if o != bE {
		goto Q
	}
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	y = bG
	goto q
R:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto w
	}
	bK = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, av, bL)
	a = m.M
	if bM != 0 {
		goto X
	}
	e = 1178
	d = x
	goto a
w:
	aw = Fn1378(m, X)
	a = m.M
	if aw != 0 {
		g = aw
		goto t
	}
	e = 1178
	d = x
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	h = Y
	f = Z
	aB = b + 64
	aC = 3
	goto T
y:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	e = a2
	d = a3
	goto a
U:
	if f == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX <= 1073741823 {
		goto aa
	}
	e = 1178
	d = 0
	goto a
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&32 != 0 {
		goto ab
	}
	bS = m.G1
	z = m.Env.PyObject_Repr(m, U)
	a = m.M
	if z != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto s
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU <= 1073741823 {
		goto ad
	}
	B = c
	C = c
	goto h
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[46])))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bV = m.G17
	if bU != bV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
af:
	ab = 1180
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[54])))
	r = Fn1603(m, b+92, bX)
	a = m.M
	if r == 0 {
		e = ab
		d = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bY = m.G25
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = Fn1367(m, bZ, b+68, -2147483647)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if s == 0 {
		e = ab
		d = c
		goto a
	}
	aQ = 0
	Fn1408(m, s, aQ, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		e = ab
		d = c
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	aT = 1180
	if aS == 0 {
		a1 = s
		a2 = aT
		a3 = c
		goto y
	}
	e = aT
	d = c
	goto a
ae:
	aK = Fn1501(m, z, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if aK == 0 {
		goto s
	}
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	B = c
	C = c
	goto h
aa:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	aZ = 0
	a0 = 1178
	if aY != 0 {
		e = a0
		d = aZ
		goto a
	}
	a1 = h
	a2 = a0
	a3 = aZ
	goto y
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ai, b, aj, s, t, x, u, ak, al, h, l, am, an, ao, n int32
	var y, c, ap, z, aq, A, ar, o, as, at, au, B, C, av, k, D int32
	var E, aw, F, G, H, ax, I, ay, J, az, aA, e, i, aB, K, aC int32
	var L, aD, aE, d, p, N, O, P, aF, aG, f, Q, v, R, S, T int32
	var aH, U, aI, V, aJ, aK, W, q, X, Y, Z, aa, ab, ac, ad, g int32
	var ae, j, af, ag, ah, r int32
	var aL int64
	_, _ = ao, au
	w = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aj = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == w {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+98279, b)
	a = m.M
b:
	ah = m.G1
	Fn1958(m, ah+51826, 247, ah+1003)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
i:
	if k != 0 {
		goto p
	}
	g = 248
a:
	ae = m.G1
	Fn1958(m, ae+51826, g, ae+1003)
	a = m.M
	j = 0
c:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		r = j
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		r = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = j
	goto e
q:
	av = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = av
	goto i
r:
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	ap = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[56])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if A == 0 {
		goto q
	}
	ar = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = ar
	goto i
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto d
h:
	u = 0
	ak = m.G1
	al = Fn2256(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ak+51960, u)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < u {
		goto r
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 51960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+98279, b+32)
	a = m.M
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
p:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aw = m.G5
	if k == aw {
		goto t
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		j = F
		goto c
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	j = H
	goto c
t:
	ax = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if J == 0 {
		goto u
	}
	az = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = az
v:
	i = 250
	if e == 0 {
		g = i
		goto a
	}
	aB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[58])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if L == 0 {
		goto w
	}
	aD = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, K)
	a = m.M
	d = aD
x:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto k
	}
	N = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
z:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	v = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		S = v
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto f
	}
	S = R
A:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if f == 0 {
		g = i
		goto a
	}
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[56])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if V == 0 {
		goto B
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aJ
C:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if W < 0 {
		goto D
	}
	if 1073741823 < q {
		goto l
	}
	X = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		j = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	j = aa
	goto c
u:
	aA = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = aA
	goto v
w:
	aE = m.Env.PyObject_GetAttr(m, e, K)
	a = m.M
	d = aE
	goto x
m:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = i
	goto a
y:
	if 1073741823 < p {
		g = i
		goto a
	}
	ac = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		g = i
		goto a
	}
	ad = e
	goto m
B:
	aK = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aK
	goto C
D:
	if 1073741823 < q {
		g = i
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab == 0 {
		ad = f
		goto m
	}
	g = i
	goto a
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, S, bh, t, T, D, U, E, V, bi, bj, F, W, G, X int32
	var u, bk, bl, bm, bn, bo, Y, H, I, Z, bp, aa, ab, J, i, j int32
	var bq, br, bs, bt, ac, bu, d, ad, K, bv, ae, af, bw, bx, ag, by int32
	var bz, n, ah, ai, aj, ak, al, bA, L, bB, o, am, an, bC, bD, bE int32
	var ao, e, bF, bG, N, O, ap, aq, ar, as, at, p, k, au, av, h int32
	var aw, ax, ay, az, bH, aA, bI, aB, bJ, bK, aC, aD, aE, bL, aF, bM int32
	var aG, bN, bO, aH, aI, bP, P, bQ, q, aJ, aK, bR, bS, bT, aL, f int32
	var bU, aM, bV, aN, bW, bX, g, aO, aP, bY, aQ, bZ, aR, b0, b1, aS int32
	var v, aT, aU, aV, aW, b2, aX, b3, b4, aY, aZ, a0, a1, a2, a3, w int32
	var x, a4, a5, Q, R, c, a6, l, y, a7, a8, z, a9, ba, r, A int32
	var b5, b6, b7, B, bb, bc, C, bd, be, bf, s int32
	var b8 int64
	_, _ = bm, b7
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	b8 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, u+98279, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	bf = m.G1
	Fn3033(m, bf+80302, 485, bf+1449)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+98279, b+32)
	a = m.M
	goto c
A:
	r = i + 2
	goto b
B:
	r = i + 3
	goto b
f:
	bu = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[62])))
	ae = Fn3252(m, K, bv)
	a = m.M
	if ad <= ae {
		goto C
	}
	c = 487
a:
	a6 = m.G1
	Fn3033(m, a6+80302, c, a6+1449)
	a = m.M
	l = ad
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = l
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		s = l
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
n:
	Y = (2 - l2) & 3
	if Y == 0 {
		J = l2
		goto D
	}
	H = l2
	I = b + 72 + l2<<2
	Z = Y
E:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if bp == 0 {
		r = H
		goto b
	}
	aa = H + 1
	ab = Z + -1
	if ab != 0 {
		H = aa
		I = I + 4
		Z = ab
		goto E
	}
	J = aa
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 72 + J<<2
F:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		r = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto G
	}
	r = i + 1
	goto b
x:
	bn = m.G1
	bo = Fn3205(m, l3, T, b+56, b+72, l2, t, bn+81865)
	a = m.M
	if bo < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bi = m.G1
	bj = Fn3205(m, l3, T, b+56, b+72, l2, t, bi+81865)
	a = m.M
	if bj < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
G:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto B
	}
	ac = i + 4
	if ac != 2 {
		i = ac
		j = j + 16
		goto F
	}
	goto f
C:
	if ae == 0 {
		goto L
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	ag = 488
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = Fn3032(m, bz, b+60, -2147483647)
	a = m.M
	if n == af {
		c = ag
		goto a
	}
	ah = 0
	Fn3066(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		c = ag
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	ak = 488
	if aj == 0 {
		Q = n
		R = ak
		goto i
	}
	c = ak
	goto a
i:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = R
	goto a
L:
	al = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[64])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[65])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bA, L, bB)
	a = m.M
	if o == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		e = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	e = o
o:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF == bG {
		goto N
	}
	at = b + 60
	p = e
	k = 0
	au = -2147483648
O:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	h = Fn3032(m, p, at, au)
	a = m.M
	if k == av {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if h != 0 {
		goto P
	}
	c = 490
	goto a
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto q
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, an, bD)
	a = m.M
	if bE != 0 {
		goto Q
	}
	c = 490
	goto a
q:
	ao = Fn3040(m, L)
	a = m.M
	if ao != 0 {
		e = ao
		goto o
	}
	c = 490
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
N:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
R:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
S:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = b + 56
	p = N
	k = O
	au = 1
	goto O
P:
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if aB == 0 {
		goto T
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, aA, h)
	a = m.M
	aC = bJ
U:
	if 0 <= aC {
		goto V
	}
	w = h
	x = 490
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		c = x
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		c = x
		goto a
	}
	Q = w
	R = x
	goto i
T:
	bK = m.Env.PyObject_SetAttr(m, d, aA, h)
	a = m.M
	aC = bK
	goto U
V:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aG == 0 {
		goto X
	}
	bN = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, d, aF, K)
	a = m.M
	aH = bN
Y:
	if 0 <= aH {
		goto Z
	}
	c = 492
	goto a
X:
	bO = m.Env.PyObject_SetAttr(m, d, aF, K)
	a = m.M
	aH = bO
	goto Y
Z:
	aI = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[68])))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bP, P, bQ)
	a = m.M
	if q == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		f = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	f = q
t:
	bU = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[69])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aN == 0 {
		goto ab
	}
	bW = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, f, aM)
	a = m.M
	g = bW
ac:
	if g != 0 {
		goto ad
	}
	w = f
	x = 493
	goto W
aa:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto u
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aK, bS)
	a = m.M
	if bT != 0 {
		goto ae
	}
	c = 493
	goto a
u:
	aL = Fn3040(m, P)
	a = m.M
	if aL != 0 {
		f = aL
		goto t
	}
	c = 493
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ab:
	bX = m.Env.PyObject_GetAttr(m, f, aM)
	a = m.M
	g = bX
	goto ac
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bY = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[70])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aR == 0 {
		goto af
	}
	b0 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, g)
	a = m.M
	aS = b0
ag:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS < 0 {
		goto ah
	}
	if 1073741823 < v {
		goto w
	}
	aT = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[71])))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aX == 0 {
		goto ai
	}
	b3 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, aV)
	a = m.M
	aY = b3
aj:
	if 0 <= aY {
		goto ak
	}
	c = 494
	goto a
af:
	b1 = m.Env.PyObject_SetAttr(m, d, aQ, g)
	a = m.M
	aS = b1
	goto ag
ah:
	if v <= 1073741823 {
		goto al
	}
	c = 493
	goto a
ai:
	b4 = m.Env.PyObject_SetAttr(m, d, aW, aV)
	a = m.M
	aY = b4
	goto aj
ak:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		l = aZ
		goto m
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	l = a1
	goto m
al:
	a2 = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 493
	if a2 != 0 {
		c = a3
		goto a
	}
	Q = g
	R = a3
	goto i
}
func Fn3290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, br, d, E, bs, bt, X, bu, bv, bw, bx, Y, F, by, Z, bz int32
	var bA, c, z, aa, p, ab, bB, bC, bD, bE, q, bF, bG, r, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, G, al, am, A, an, ao, ap, H, bH int32
	var aq, I, bI, ar, bJ, bK, e, as, bL, J, bM, s, at, au, bN, bO int32
	var bP, av, f, bQ, aw, bR, ax, bS, bT, j, ay, az, K, aA, aB, aC int32
	var aD, bU, L, bV, t, aE, aF, bW, bX, bY, aG, g, bZ, aH, b0, aI int32
	var b1, b2, k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b3, aT, aU int32
	var aV, b4, N, b5, u, aW, aX, b6, b7, b8, aY, h, b9, aZ, ca, a0 int32
	var cb, cc, i, a1, a2, cd, ce, O, P, a3, a4, a5, a6, a7, l, v int32
	var a8, cf, cg, w, a9, ba, bb, bc, B, bd, be, bf, bg, n, o, bh int32
	var bi, bj, Q, R, S, bk, bl, T, U, V, bm, x, y, C, D, bn int32
	var bo, b, ch, bp, ci, bq int32
	W = 0
	br = m.G0
	d = br - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bs {
	case 0:
		goto F
	case 1:
		goto G
	default:
		bq = W
	}
H:
	m.G0 = d + 16
	return bq
i:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = ci
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	goto i
a:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == 0 {
		goto b
	}
	bp = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, bp+13394, b, bp+1449)
	a = m.M
	goto b
j:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		b = D
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	b = D
	goto a
c:
	if x == 0 {
		b = y
		goto a
	}
	C = x
	D = y
	goto j
k:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bm
	if bm != 0 {
		x = T
		y = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = T
	y = V
	goto c
l:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		x = Q
		y = S
		goto c
	}
	bl = bk
	T = Q
	U = R
	V = S
	goto k
m:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[70])))
	I = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ar == 0 {
		goto I
	}
	bJ = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, I, aq)
	a = m.M
	e = bJ
J:
	if e != 0 {
		goto K
	}
	b = 566
	goto a
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		b = z
		goto a
	}
	H = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto M
	}
	bl = H
	T = 0
	U = c
	V = 564
	goto k
G:
	if l2 != 0 {
		goto m
	}
	b = 564
	goto a
F:
	bt = m.G5
	if l2 == bt {
		goto N
	}
	X = 558
	if l2 == 0 {
		b = X
		goto a
	}
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+64609)
	a = m.M
	b = X
	goto a
N:
	bx = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[66])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if Z == 0 {
		goto O
	}
	bz = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, F, Y)
	a = m.M
	c = bz
P:
	z = 564
	if c == 0 {
		b = z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
Q:
	p = m.G1
	ab = 0
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	q = Fn3026(m, p+665248, ab, bB, E, bC, bD, bE)
	a = m.M
	if q == ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bG, d+4, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if r == 0 {
		b = z
		goto a
	}
	ai = Fn3212(m, l0, r, d+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if ai == 1 {
		goto R
	}
	if ai != 0 {
		b = z
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto m
O:
	bA = m.Env.PyObject_GetAttr(m, F, Y)
	a = m.M
	c = bA
	goto P
R:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
M:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = 0
	R = c
	S = 564
	goto l
I:
	bK = m.Env.PyObject_GetAttr(m, I, aq)
	a = m.M
	e = bK
	goto J
K:
	as = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[68])))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bL, J, bM)
	a = m.M
	if s == 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		f = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	f = s
s:
	bQ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ax == 0 {
		goto T
	}
	bS = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, aw)
	a = m.M
	j = bS
U:
	if j != 0 {
		goto V
	}
	n = 0
	o = f
d:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bj = 566
	if o == 0 {
		x = n
		y = bj
		goto c
	}
	Q = n
	R = o
	S = bj
	goto l
e:
	bg = 0
	n = bg
	o = bg
	goto d
S:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto W
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, au, bO)
	a = m.M
	if bP == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	av = Fn3040(m, J)
	a = m.M
	if av == 0 {
		goto e
	}
	f = av
	goto s
T:
	bT = m.Env.PyObject_GetAttr(m, f, aw)
	a = m.M
	j = bT
	goto U
V:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	K = 0
	aA = Fn3274(m, e, j)
	a = m.M
	if aA < K {
		n = j
		o = K
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aA != 0 {
		goto X
	}
	aD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[64])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bU, L, bV)
	a = m.M
	if t == 0 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	g = t
w:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[78])))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto Z
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, g, aH)
	a = m.M
	k = b1
aa:
	if k == 0 {
		n = g
		o = K
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aL = 0
	aM = Fn3274(m, e, k)
	a = m.M
	if aL <= aM {
		goto ab
	}
	n = aL
	o = k
	goto d
f:
	aV = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b4, N, b5)
	a = m.M
	if u == 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		h = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
	h = u
y:
	b9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[80])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if a0 == 0 {
		goto ad
	}
	cb = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	i = cb
ae:
	if i != 0 {
		goto af
	}
	C = h
	D = 567
	goto j
X:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
Y:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ag
	}
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aF, bX)
	a = m.M
	if bY == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aG = Fn3040(m, L)
	a = m.M
	if aG == 0 {
		goto e
	}
	g = aG
	goto w
Z:
	b2 = m.Env.PyObject_GetAttr(m, g, aH)
	a = m.M
	k = b2
	goto aa
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if aM != 0 {
		goto f
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		goto b
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aS + 1
	goto b
ac:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto B
	}
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aX, b7)
	a = m.M
	if b8 != 0 {
		goto ah
	}
	b = 567
	goto a
B:
	aY = Fn3040(m, N)
	a = m.M
	if aY != 0 {
		h = aY
		goto y
	}
	b = 567
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ad:
	cc = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	i = cc
	goto ae
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G43
	if cd == ce {
		goto ai
	}
	a7 = d + 8
	l = 0
	v = i
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cg
	w = Fn3032(m, v, a7, a8)
	a = m.M
	if l == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	B = 567
	if w == 0 {
		b = B
		goto a
	}
	bd = 0
	Fn3066(m, w, bd, bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		b = B
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		b = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b = B
	goto a
ai:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a3 + 1
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a4 + 1
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	a7 = d + 4
	l = P
	v = O
	a8 = 2
	goto aj
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, Q, a5, t, R, E, S, F, T, a6, a7, G, U, H, V int32
	var u, a8, a9, ba, bb, bc, W, I, J, X, bd, Y, Z, K, k, l int32
	var be, bf, bg, bh, aa, ab, ac, d, bi, L, bj, o, ad, ae, bk, bl int32
	var bm, af, f, bn, ag, bo, ah, bp, bq, i, v, ai, aj, ak, al, br int32
	var w, bs, am, bt, bu, g, bv, an, bw, ao, bx, by, ap, aq, ar, bz int32
	var as, bA, bB, h, bC, at, bD, au, bE, bF, av, aw, ax, ay, j, bG int32
	var bH, bI, az, aA, aB, x, N, bJ, bK, bL, aC, aD, bM, bN, e, aE int32
	var aF, aG, aH, bO, bP, y, aI, O, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var P, aR, p, q, aS, aT, c, aU, n, z, aV, aW, A, aX, aY, r int32
	var B, bQ, bR, bS, C, aZ, a0, D, a1, a2, a3, s int32
	var bT int64
	_, _ = ba, bS
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+98279, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	a3 = m.G1
	Fn3792(m, a3+44936, 966, a3+969)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24710
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, B+98279, b+32)
	a = m.M
	goto d
A:
	r = k + 2
	goto b
B:
	r = k + 3
	goto b
g:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[84])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if o == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		f = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	f = o
m:
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto D
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	i = bp
E:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto F
	}
	if 1073741823 < v {
		goto n
	}
	ai = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = m.Env.PyObject_IsInstance(m, ac, i)
	a = m.M
	if aj != -1 {
		goto G
	}
	p = i
	q = 967
o:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		c = q
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
a:
	aU = m.G1
	Fn3792(m, aU+44936, c, aU+969)
	a = m.M
	n = 0
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = n
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		s = n
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		s = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = n
	goto f
q:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto H
	}
	I = l2
	J = b + 56 + l2<<2
	X = W
I:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if bd == 0 {
		r = I
		goto b
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto I
	}
	K = Y
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = K
	l = b + 56 + K<<2
J:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be == 0 {
		r = k
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bf != 0 {
		goto K
	}
	r = k + 1
	goto b
x:
	bb = m.G1
	bc = Fn3958(m, l3, R, b+64, b+56, l2, t, bb+45313)
	a = m.M
	if bc < 0 {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a6 = m.G1
	a7 = Fn3958(m, l3, R, b+64, b+56, l2, t, a6+45313)
	a = m.M
	if a7 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bh == 0 {
		goto B
	}
	aa = k + 4
	if aa != 2 {
		k = aa
		l = l + 16
		goto J
	}
	goto g
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto r
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ae, bl)
	a = m.M
	if bm != 0 {
		goto P
	}
	c = 967
	goto a
r:
	af = Fn3813(m, L)
	a = m.M
	if af != 0 {
		f = af
		goto m
	}
	c = 967
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
D:
	bq = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	i = bq
	goto E
F:
	P = 967
	if 1073741823 < v {
		c = P
		goto a
	}
	aR = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = P
	goto a
G:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aj == 0 {
		goto Q
	}
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[87])))
	if w == 0 {
		goto R
	}
	bt = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	g = bt
S:
	if g != 0 {
		goto T
	}
	c = 968
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto U
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+46286)
	a = m.M
	c = 972
	goto a
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
Q:
	bz = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[88])))
	if w == 0 {
		goto V
	}
	bA = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	h = bA
W:
	if h != 0 {
		goto X
	}
	c = 970
	goto a
R:
	bu = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	g = bu
	goto S
T:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ao == 0 {
		goto Y
	}
	bx = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, d, an, g)
	a = m.M
	ap = bx
Z:
	if 0 <= ap {
		goto aa
	}
	p = g
	q = 968
	goto o
Y:
	by = m.Env.PyObject_SetAttr(m, d, an, g)
	a = m.M
	ap = by
	goto Z
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar == 0 {
		ay = g
		goto t
	}
	goto c
V:
	bB = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	h = bB
	goto W
X:
	bC = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[89])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if au == 0 {
		goto ab
	}
	bE = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, at, h)
	a = m.M
	av = bE
ac:
	if 0 <= av {
		goto ad
	}
	p = h
	q = 970
	goto o
ab:
	bF = m.Env.PyObject_SetAttr(m, d, at, h)
	a = m.M
	av = bF
	goto ac
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto c
	}
	ay = h
	goto t
U:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[91])))
	if N != bJ {
		goto af
	}
	aC = 24
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(x+aC)))
	if aD == 0 {
		goto u
	}
	bM = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, aA, -2147483646, 0)
	a = m.M
	e = bM
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aG = 972
	if e == 0 {
		c = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto j
	}
	O = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		aK = O
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ
aj:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if y == 0 {
		c = aG
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		n = aO
		goto p
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	n = aQ
	goto p
u:
	bN = m.Env.PyObject_VectorcallDict(m, x, aA, int32(-2147483646), int32(0))
	a = m.M
	e = bN
	goto ah
af:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bK&8 == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)+28))
	aC = bL
	goto ag
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a5, b, a6, C, D, N, E, a7, a8, j, r, a9, ba, bb, s int32
	var O, c, bc, P, bd, Q, be, t, bf, bg, bh, R, S, bi, e, T int32
	var U, V, bj, bk, g, W, F, X, Y, Z, bl, bm, bn, bo, aa, ab int32
	var ac, ad, ae, bp, G, bq, n, af, ag, br, bs, bt, ah, h, bu, ai int32
	var bv, aj, bw, bx, i, u, ak, by, bz, H, I, al, am, an, ao, o int32
	var k, ap, aq, bA, bB, ar, v, as, at, au, av, aw, ax, bC, ay, bD int32
	var az, bE, bF, f, bG, bH, bI, bJ, aA, aB, aC, aD, aE, aF, w, bK int32
	var bL, aG, p, bM, bN, x, aH, aI, aJ, aK, aL, aM, aN, bO, bP, y int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, z, A, aZ, a0, J int32
	var K, d, a1, l, B, a2, a3, a4, q int32
	var bQ int64
	_, _ = bb, bh
	L = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	a6 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == L {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 3375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, t+98279, b)
	a = m.M
b:
	a4 = m.G1
	Fn5456(m, a4+3276, 709, a4+939)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
l:
	T = 711
	if e == 0 {
		d = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	F = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		Y = F
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	Y = X
F:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if g == 0 {
		d = T
		goto a
	}
	bl = m.G31
	if g == bl {
		goto m
	}
	bm = m.G30
	if g == bm {
		goto m
	}
	bn = m.G5
	if g != bn {
		goto G
	}
m:
	bo = m.G31
	ab = base.B2i32(g == bo)
H:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab == 0 {
		goto e
	}
	ae = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[96])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[97])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, G, bq)
	a = m.M
	if n == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		h = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	h = n
o:
	bu = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[98])))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aj == 0 {
		goto J
	}
	bw = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	i = bw
K:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto L
	}
	if 1073741823 < u {
		goto p
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = m.G43
	if by == bz {
		goto M
	}
	o = i
	k = 0
	ap = b + 68
	aq = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	ar = 0
	v = Fn5445(m, o, ap, aq, ar)
	a = m.M
	if k == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if v != 0 {
		goto O
	}
	d = 712
a:
	a1 = m.G1
	Fn5456(m, a1+3276, d, a1+939)
	a = m.M
	l = 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		q = l
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		q = l
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		q = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = l
	goto d
P:
	bi = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = bi
	goto l
Q:
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	bc = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[94])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Q == 0 {
		goto P
	}
	be = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = be
	goto l
j:
	if l2 != 1 {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto h
k:
	E = 0
	a7 = m.G1
	a8 = Fn5575(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, a7+3375, E)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a8 < E {
		goto Q
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 3375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, r+98279, b+32)
	a = m.M
	goto b
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
i:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = K
	goto a
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		d = A
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		d = A
		goto a
	}
	J = z
	K = A
	goto i
G:
	aa = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto H
	}
	z = g
	A = 711
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto T
	}
	if 1073741823 < w {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
U:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bK = m.G81
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aG = 0
	p = Fn5445(m, bL, b+68, -2147483648, aG)
	a = m.M
	if p == aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if x != 0 {
		goto W
	}
	d = 714
	goto a
L:
	if u <= 1073741823 {
		goto X
	}
	d = 712
	goto a
e:
	bC = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[101])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if az == 0 {
		goto Y
	}
	bE = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	f = bE
Z:
	if f != 0 {
		goto aa
	}
	d = 713
	goto a
I:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto x
	}
	br = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ag, bs)
	a = m.M
	if bt != 0 {
		goto ab
	}
	d = 712
	goto a
x:
	ah = Fn5459(m, G)
	a = m.M
	if ah != 0 {
		h = ah
		goto o
	}
	d = 712
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
J:
	bx = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	i = bx
	goto K
M:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
ac:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	o = H
	k = I
	ap = b + 64
	aq = 3
	goto N
O:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
Y:
	bF = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	f = bF
	goto Z
aa:
	bG = m.G31
	if f == bG {
		goto z
	}
	bH = m.G30
	if f == bH {
		goto z
	}
	bI = m.G5
	if f != bI {
		goto ae
	}
z:
	bJ = m.G31
	aD = base.B2i32(f == bJ)
	goto t
ae:
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aA {
		aD = aA
		goto t
	}
	z = f
	A = 713
	goto s
X:
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = 712
	if aB == 0 {
		J = h
		K = aC
		goto i
	}
	d = aC
	goto a
V:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto af
	}
	d = 714
	goto a
c:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		l = aT
		goto r
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	l = aV
	goto r
A:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto c
T:
	if 1073741823 < w {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
ag:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bP, b+64, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if y != 0 {
		goto ah
	}
	d = 716
	goto a
W:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM == 0 {
		aS = x
		goto A
	}
	goto c
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto c
	}
	aS = y
	goto A
af:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	aY = 714
	if aX != 0 {
		d = aY
		goto a
	}
	J = c
	K = aY
	goto i
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a7, b, a8, z, A, O, B, a9, ba, j, u, bb, bc, bd, v int32
	var P, c, be, Q, bf, R, bg, w, bh, bi, bj, S, T, bk, g, bl int32
	var bm, bn, bo, U, V, W, X, Y, Z, bp, bq, br, aa, bs, ab, bt int32
	var bu, h, ac, bv, bw, bx, by, ad, ae, af, ag, bz, bA, C, bB, ah int32
	var bC, ai, bD, bE, bF, bG, aj, bH, ak, bI, al, bJ, bK, i, bL, bM int32
	var bN, bO, am, an, ao, ap, bP, aq, bQ, ar, bR, bS, e, D, as, bT int32
	var at, bU, au, bV, bW, k, bX, bY, x, av, aw, ax, ay, az, aA, aB int32
	var aC, bZ, aD, b0, aE, b1, b2, f, aF, b3, aG, b4, aH, b5, b6, l int32
	var b7, b8, b9, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, E int32
	var F, G, H, aT, aU, I, J, K, aV, n, o, aW, aX, r, s, aY int32
	var aZ, d, a0, L, a1, a2, a3, p, q, a4, a5, a6, t int32
	var ca int64
	_, _ = bd, bj
	N = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	a8 = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == N {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 55251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, w+98279, b)
	a = m.M
b:
	a6 = m.G1
	Fn5456(m, a6+55207, 784, a6+939)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	if g != 0 {
		goto D
	}
	d = 785
a:
	a0 = m.G1
	Fn5456(m, a0+55207, d, a0+939)
	a = m.M
	L = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == L {
		t = L
		goto c
	}
	p = a1
	q = L
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		t = q
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	t = q
	goto c
E:
	bk = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	g = bk
	goto k
F:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	be = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if R == 0 {
		goto E
	}
	bg = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	g = bg
	goto k
i:
	if l2 != 1 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	c = v
	goto f
j:
	B = 0
	a9 = m.G1
	ba = Fn5575(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, a9+55251, B)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ba < B {
		goto F
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 55251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, u+98279, b+32)
	a = m.M
	goto b
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto j
l:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	p = c
	q = a3
	goto e
D:
	bl = m.G31
	if g == bl {
		goto m
	}
	bm = m.G30
	if g == bm {
		goto m
	}
	bn = m.G5
	if g != bn {
		goto I
	}
m:
	bo = m.G31
	V = base.B2i32(g == bo)
J:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if V == 0 {
		goto K
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= Z {
		p = c
		q = Y
		goto e
	}
	a2 = Z
	goto l
g:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		d = r
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = r
	goto a
I:
	U = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= U {
		V = U
		goto J
	}
	r = 785
	s = g
	goto g
K:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[103])))
	if bq == 0 {
		goto L
	}
	br = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[104])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ab == 0 {
		goto M
	}
	bt = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	h = bt
N:
	ac = 787
	if h == 0 {
		d = ac
		goto a
	}
	bv = m.G31
	if h == bv {
		goto o
	}
	bw = m.G30
	if h == bw {
		goto o
	}
	bx = m.G5
	if h != bx {
		goto O
	}
o:
	by = m.G31
	ae = base.B2i32(h == by)
P:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ae == 0 {
		bz = m.G23
		bA = *(*int32)(unsafe.Add(a, uint32(bz)))
		C = 0
		Fn5446(m, bA, C, C, C)
		a = m.M
		d = ac
		goto a
	}
L:
	bB = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[102])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if ai == 0 {
		goto Q
	}
	bD = m.G31
	bE = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, bD)
	a = m.M
	aj = bE
R:
	if 0 <= aj {
		goto S
	}
	d = 788
	goto a
M:
	bu = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	h = bu
	goto N
O:
	ad = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	r = 787
	s = h
	goto g
Q:
	bF = m.G31
	bG = m.Env.PyObject_SetAttr(m, c, ah, bF)
	a = m.M
	aj = bG
	goto R
S:
	bH = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[101])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if al == 0 {
		goto T
	}
	bJ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	i = bJ
U:
	if i != 0 {
		goto V
	}
	d = 789
	goto a
T:
	bK = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	i = bK
	goto U
V:
	bL = m.G31
	if i == bL {
		goto q
	}
	bM = m.G30
	if i == bM {
		goto q
	}
	bN = m.G5
	if i != bN {
		goto W
	}
q:
	bO = m.G31
	an = base.B2i32(i == bO)
X:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if an != 0 {
		goto d
	}
	bP = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[94])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ar == 0 {
		goto Y
	}
	bR = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	e = bR
Z:
	D = 790
	if e == 0 {
		d = D
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
aa:
	bT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[105])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if au == 0 {
		goto ab
	}
	bV = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	k = bV
ac:
	if k == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if x == 0 {
		d = D
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bZ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aE == 0 {
		goto ae
	}
	b1 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = b1
af:
	if f != 0 {
		goto ag
	}
	d = 791
	goto a
W:
	am = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= am {
		an = am
		goto X
	}
	r = 789
	s = i
	goto g
h:
	if o == 0 {
		d = n
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		d = n
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = n
	goto a
w:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aV
	if aV != 0 {
		n = I
		o = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = I
	o = K
	goto h
x:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		n = F
		o = H
		goto h
	}
	aU = aT
	I = F
	J = G
	K = H
	goto w
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		d = D
		goto a
	}
	E = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		goto ah
	}
	aU = E
	I = 790
	J = e
	K = 0
	goto w
d:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR < 1073741824 {
		a2 = aR
		goto l
	}
	p = c
	q = aQ
	goto e
Y:
	bS = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	e = bS
	goto Z
ab:
	bW = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	k = bW
	goto ac
ae:
	b2 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = b2
	goto af
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
ai:
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[107])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto aj
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	l = b5
ak:
	if l != 0 {
		goto al
	}
	F = 791
	G = f
	H = f
	goto x
aj:
	b6 = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	l = b6
	goto ak
al:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	y = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483645), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if y == 0 {
		d = 791
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
ah:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = 790
	G = e
	H = 0
	goto x
}
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, U, bd, y, V, H, W, I, X, be, bf, J, Y, K, Z int32
	var z, bg, bh, bi, bj, bk, aa, L, N, ab, bl, ac, ad, O, k, l int32
	var bm, bn, bo, bp, ae, n, o, af, j, d, ag, ah, bq, br, c, ai int32
	var aj, ak, al, am, an, bs, bt, bu, bv, bw, ao, P, Q, ap, aq, ar int32
	var bx, R, by, u, as, at, bz, bA, bB, au, av, aw, ax, ay, az, e int32
	var bC, aA, bD, aB, bE, bF, i, A, aC, bG, bH, S, T, aD, aE, aF int32
	var aG, aH, v, p, aI, q, aJ, aK, aL, aM, aN, aO, aP, bI, bJ, B int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, f, g, h, aY, r, s, t, aZ int32
	var a0, a1, a2, C, a3, a4, D, a5, a6, w, E, bK, bL, bM, F, a7 int32
	var a8, G, a9, ba, bb, x int32
	var bN int64
	_, _ = bi, bM
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 68954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+98279, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bb = m.G1
	Fn5725(m, bb+68947, 424, bb+2436)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 68954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+98279, b+32)
	a = m.M
	goto c
F:
	w = k + 2
	goto b
G:
	w = k + 3
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = 0
	j = af
	d = af
h:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
H:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	c = m.Env.PyObject_VectorcallMethod(m, br, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ak = 426
	if c != 0 {
		goto I
	}
	f = j
	g = ak
	h = d
a:
	aY = m.G1
	Fn5725(m, aY+68947, g, aY+2436)
	a = m.M
	r = 0
	s = f
	t = h
r:
	if t == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if s == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = r
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		x = r
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		x = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = r
	goto e
s:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto J
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
K:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if bl == 0 {
		w = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto K
	}
	O = ac
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = O
	l = b + 72 + O<<2
L:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm == 0 {
		w = k
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bn != 0 {
		goto M
	}
	w = k + 1
	goto b
C:
	bj = m.G1
	bk = Fn5771(m, l3, V, b+56, b+72, l2, y, bj+68954)
	a = m.M
	if bk < 0 {
		goto c
	}
	goto s
o:
	if l2 != 2 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	be = m.G1
	bf = Fn5771(m, l3, V, b+56, b+72, l2, y, be+68954)
	a = m.M
	if bf < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto p
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bo == 0 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bp == 0 {
		goto G
	}
	ae = k + 4
	if ae != 2 {
		k = ae
		l = l + 16
		goto L
	}
	goto f
t:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	f = c
	g = aX
	h = d
	goto a
R:
	if A <= 1073741823 {
		goto S
	}
	f = c
	g = 427
	h = d
	goto a
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
T:
	if j == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bs = m.G31
	if c == bs {
		goto u
	}
	bt = m.G30
	if c == bt {
		goto u
	}
	bu = m.G5
	if c != bu {
		goto U
	}
u:
	bv = m.G31
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bw
	ap = base.B2i32(c == bv)
V:
	if 1073741823 < Q {
		goto v
	}
	aq = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if ap == 0 {
		goto W
	}
	ar = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[113])))
	by = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bx, R, by)
	a = m.M
	if u == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		e = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	e = u
w:
	bC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114])))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aB == 0 {
		goto Y
	}
	bE = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	i = bE
Z:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto R
	}
	if 1073741823 < A {
		goto x
	}
	aC = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = m.G43
	if bG == bH {
		goto aa
	}
	aH = -2147483647
	v = i
	p = 0
	aI = b + 60
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	q = Fn5724(m, v, aI, aH)
	a = m.M
	if p == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if q != 0 {
		goto ac
	}
	f = c
	g = 427
	h = d
	goto a
ad:
	if 1073741823 < P {
		f = c
		g = ak
		h = d
		goto a
	}
	ay = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = 426
	if ay == 0 {
		aW = c
		aX = az
		goto t
	}
	f = c
	g = az
	h = d
	goto a
U:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao < 0 {
		goto ad
	}
	Q = P
	ap = ao
	goto V
W:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		r = av
		s = c
		t = d
		goto r
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	r = ax
	s = c
	t = d
	goto r
X:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto z
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, at, bA)
	a = m.M
	if bB != 0 {
		goto ae
	}
	f = c
	g = 427
	h = d
	goto a
z:
	au = Fn5731(m, R)
	a = m.M
	if au != 0 {
		e = au
		goto w
	}
	f = c
	g = 427
	h = d
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Y:
	bF = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	i = bF
	goto Z
aa:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
af:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aH = 2
	v = S
	p = T
	aI = b + 56
	goto ab
ac:
	if d == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	B = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if B == 0 {
		f = c
		g = 428
		h = q
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		j = c
		d = q
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		j = c
		d = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = c
	d = q
	goto h
S:
	aU = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 427
	if aU != 0 {
		f = c
		g = aV
		h = d
		goto a
	}
	aW = e
	aX = aV
	goto t
}
func Fn6554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bl, b, d, R, S, g, T, U, V, K, L, W, N, X, Y int32
	var bm, bn, bo, bp, w, Z, x, aa, y, z, ab, bq, O, br, r, ac int32
	var A, bs, bt, bu, B, ad, ae, C, af, ag, ah, ai, bv, bw, bx, aj int32
	var i, by, ak, bz, al, bA, bB, e, am, an, ao, bC, ap, bD, aq, bE int32
	var bF, h, f, ar, as, at, bG, bH, D, k, au, av, aw, ax, bI, ay int32
	var P, bJ, az, aA, l, s, t, aB, aC, c, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, bK, bL, E, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, p, u, v, aY, aZ, F, G, a0, a1, n, a2, a3, a4, a5 int32
	var a6, bM, Q, H, a7, j, I, a8, a9, J, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, o int32
	_ = bu
	q = 0
	bl = m.G0
	b = bl - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == q {
		o = q
		goto a
	}
	R = 2
	if R < l2 {
		goto D
	}
	S = R
E:
	g = m.Env.PyTuple_FromArray(m, l1+8, S+-2)
	a = m.M
	if g != 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		o = q
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		bg = q
		goto l
	}
	o = q
a:
	m.G0 = b + 48
	return o
d:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bk = m.G1
	Fn6457(m, bk+74248, 246, bk+2252)
	a = m.M
	o = 0
	goto a
G:
	bh = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = bg
	goto a
F:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if l3 == V {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K <= -1 {
		goto b
	}
	if K == 0 {
		goto n
	}
	if uint32(l2) < 2 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	Y = 0
	bm = m.G1
	bn = Fn6503(m, l3, l1+l2<<2, b+36, d, b+24, Y, K, bm+74284, 1)
	a = m.M
	if bn < Y {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = bo
	z = bp
K:
	ab = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	O = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, O, br)
	a = m.M
	if r == 0 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		i = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	i = r
p:
	by = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[118])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if al == 0 {
		goto M
	}
	bA = m.T0[al].(func(*base.Module, int32, int32) int32)(m, i, ak)
	a = m.M
	e = bA
N:
	if e != 0 {
		goto O
	}
	am = 0
	p = i
	u = am
	v = am
e:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if v == 0 {
		n = u
		goto f
	}
	F = u
	G = v
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		n = F
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		n = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
f:
	if n == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	a4 = m.G1
	Fn6457(m, a4+74248, 251, a4+2252)
	a = m.M
	j = 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		o = j
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		o = j
		goto a
	}
	bg = j
	goto l
D:
	S = l2
	goto E
s:
	if 1073741823 < Q {
		j = H
		goto c
	}
	a7 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		j = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = H
	goto c
Q:
	a6 = m.G1
	Fn6457(m, a6+74248, 252, a6+2252)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bM
	H = 0
	goto s
t:
	a5 = m.G1
	Fn6457(m, a5+74248, 251, a5+2252)
	a = m.M
	j = 0
	goto c
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto R
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ai, bw)
	a = m.M
	if bx == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aj = Fn6459(m, O)
	a = m.M
	if aj == 0 {
		goto t
	}
	i = aj
	goto p
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah < 1073741824 {
		goto G
	}
	goto d
J:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 74284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24710
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+98279, b)
	a = m.M
	goto b
n:
	if l2 < 2 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = x
	z = w
	goto K
M:
	bB = m.Env.PyObject_GetAttr(m, i, ak)
	a = m.M
	e = bB
	goto N
O:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[119])))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == 0 {
		goto U
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, z, ap)
	a = m.M
	h = bE
V:
	if h != 0 {
		goto W
	}
	F = 0
	G = e
	goto P
U:
	bF = m.Env.PyObject_GetAttr(m, z, ap)
	a = m.M
	h = bF
	goto V
W:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		p = h
		u = 0
		v = e
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G43
	if bG != bH {
		goto aa
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	bI = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[120])))
	if ay == 0 {
		goto ad
	}
	aA = b + 36
	l = ay
	s = D
	t = k
	aB = 1
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
af:
	c = m.Env.PyObject_Vectorcall(m, s, aA, aB, l)
	a = m.M
	if t == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if c != 0 {
		goto ag
	}
	aN = m.G1
	Fn6457(m, aN+74248, 251, aN+2252)
	a = m.M
	j = 0
	goto c
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	p = h
	u = f
	v = D
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	bJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[120])))
	if az == P {
		p = h
		u = f
		v = e
		goto e
	}
	aA = b + 40
	l = az
	s = e
	t = P
	aB = -2147483648
	goto ae
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ah:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	E = m.Env.PyObject_VectorcallMethod(m, bL, b+36, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if E == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aU <= 1073741823) {
		j = c
		goto c
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	Q = aV
	H = c
	goto s
}
func Fn7192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bj, b, bk, F, G, U, H, bl, bm, k, x, bn, bo, bp, y int32
	var V, j, bq, W, br, X, bs, z, bt, bu, bv, Y, Z, bw, c, I int32
	var aa, bx, J, by, s, ab, ac, bz, bA, bB, ad, h, bC, ae, bD, af int32
	var bE, bF, i, ag, ah, bG, bH, K, L, ai, aj, ak, al, l, t, am int32
	var an, ao, f, ap, aq, ar, as, bI, bJ, at, A, au, bK, av, bL, bM int32
	var bN, N, B, aw, ax, ay, az, aA, aB, aC, bO, O, bP, u, aD, aE int32
	var bQ, bR, bS, aF, g, bT, aG, bU, aH, bV, bW, d, C, aI, bX, aJ int32
	var bY, aK, bZ, b0, n, b1, b2, P, Q, aL, aM, aN, aO, o, v, aP int32
	var aQ, D, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, p, q, a8, a9, ba, bb, bc, bd, be, R, S, e, bf int32
	var r, E, bg, bh, bi, w int32
	var b3 int64
	_, _ = bp, bv
	T = 0
	bj = m.G0
	b = bj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	bk = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	if l3 == T {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 98896
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+98279, b)
	a = m.M
b:
	bi = m.G1
	Fn6817(m, bi+86763, 854, bi+2180)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
n:
	I = 855
	if c == 0 {
		e = I
		goto a
	}
	aa = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if s == 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		h = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
	h = s
o:
	bC = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[126])))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if af == 0 {
		goto I
	}
	bE = m.T0[af].(func(*base.Module, int32, int32) int32)(m, h, ae)
	a = m.M
	i = bE
J:
	if i == 0 {
		a7 = h
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = m.G43
	if bG == bH {
		goto K
	}
	l = 0
	t = i
	am = b + 60
	an = -2147483648
L:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	f = Fn6815(m, t, am, an)
	a = m.M
	if l == ao {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if f == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = m.G20
	if bI != bJ {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at <= A {
		goto s
	}
	if A <= at>>1 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+A<<2))) = f
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aC = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	O = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[125])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if u == 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
	g = u
v:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[127])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto P
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	d = bV
Q:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto R
	}
	if 1073741823 < C {
		goto w
	}
	aI = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bX = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[128])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aK == 0 {
		goto S
	}
	bZ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, j, aJ)
	a = m.M
	n = bZ
T:
	if n == 0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G43
	if b1 == b2 {
		goto V
	}
	o = 0
	v = d
	aP = b + 60
	aQ = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	D = Fn6815(m, v, aP, aQ)
	a = m.M
	if o == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if D != 0 {
		goto X
	}
	e = 856
a:
	bf = m.G1
	Fn6817(m, bf+86763, e, bf+2180)
	a = m.M
	r = 0
z:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		w = r
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		w = r
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		w = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = r
	goto c
Y:
	bw = m.Env.PyObject_GetAttr(m, j, W)
	a = m.M
	c = bw
	goto n
Z:
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	bq = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if X == 0 {
		goto Y
	}
	bs = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	c = bs
	goto n
l:
	if l2 != 1 {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	j = y
	goto h
m:
	H = 0
	bl = m.G1
	bm = Fn7073(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, bl+87037, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bm < H {
		goto Z
	}
	if l2 != 0 {
		j = k
		goto h
	}
	if k != 0 {
		j = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 87037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 98896
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+98279, b+32)
	a = m.M
	goto b
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
i:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = S
	goto a
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if q == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		e = I
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		e = I
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	be = 855
	if bd != 0 {
		e = be
		goto a
	}
	R = p
	S = be
	goto i
p:
	p = a7
	q = 0
	goto j
f:
	a7 = 0
	goto p
H:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto ac
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, ac, bA)
	a = m.M
	if bB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ad = Fn6820(m, J)
	a = m.M
	if ad == 0 {
		goto f
	}
	h = ad
	goto o
I:
	bF = m.Env.PyObject_GetAttr(m, h, ae)
	a = m.M
	i = bF
	goto J
K:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto B
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	l = L
	t = K
	am = b + 56
	an = 1
	goto L
M:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = 0
	B = m.Env.PyObject_VectorcallMethod(m, bN, b+56, int32(-2147483646), N)
	a = m.M
	if B == N {
		p = N
		q = f
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
s:
	av = 0
	bL = m.Env.PyList_Append(m, c, f)
	a = m.M
	if bL < av {
		p = av
		q = f
		goto j
	}
	goto d
O:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto C
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aE, bR)
	a = m.M
	if bS != 0 {
		goto af
	}
	e = 856
	goto a
C:
	aF = Fn6820(m, O)
	a = m.M
	if aF != 0 {
		g = aF
		goto v
	}
	e = 856
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
P:
	bW = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	d = bW
	goto Q
R:
	if C <= 1073741823 {
		goto ag
	}
	e = 856
	goto a
S:
	b0 = m.Env.PyObject_GetAttr(m, j, aJ)
	a = m.M
	n = b0
	goto T
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 <= 1073741823 {
		goto ah
	}
	e = 856
	goto a
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	o = Q
	v = P
	aP = b + 56
	aQ = 2
	goto W
X:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		r = aZ
		goto z
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	r = a1
	goto z
ah:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	a4 = 856
	if a3 == 0 {
		R = d
		S = a4
		goto i
	}
	e = a4
	goto a
ag:
	a5 = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	a6 = 856
	if a5 != 0 {
		e = a6
		goto a
	}
	R = g
	S = a6
	goto i
}
func Fn7615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, c, a4, F, G, U, H, a5, a6, k, x, a7, a8, a9, y int32
	var V, h, W, ba, bb, bc, z, bd, be, bf, X, Y, bg, Z, bh, aa int32
	var bi, bj, I, ab, ac, b, bk, bl, bm, bn, ad, bo, ae, bp, bq, p int32
	var af, ag, br, bs, bt, bu, ah, bv, ai, bw, bx, q, aj, ak, by, bz int32
	var bA, bB, al, bC, am, bD, bE, r, an, ao, bF, bG, bH, bI, ap, bJ int32
	var aq, bK, bL, s, ar, as, A, g, bM, bN, at, bO, J, bP, t, au int32
	var av, bQ, bR, bS, aw, j, bT, bU, K, L, ax, ay, az, aA, u, aB int32
	var n, aC, bV, bW, aD, B, aE, aF, aG, aH, aI, aJ, f, bX, bY, bZ int32
	var aK, aL, b0, aM, N, b1, aN, b2, b3, i, b4, O, b5, aO, b6, b7 int32
	var b8, b9, o, C, aP, aQ, ca, cb, v, aR, aS, P, Q, aT, aU, aV int32
	var aW, aX, e, d, aY, cc, R, D, S, aZ, l, E, a0, a1, a2, w int32
	var cd int64
	_, _ = a9, bf
	T = 0
	a3 = m.G0
	c = a3 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	a4 = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	if l3 == T {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 15131
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, z+98279, c)
	a = m.M
c:
	a2 = m.G1
	Fn7465(m, a2+15127, 192, a2+1473)
	a = m.M
	w = 0
d:
	m.G0 = c + 80
	return w
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		w = l
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		w = l
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		w = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = l
	goto d
m:
	if 1073741823 < R {
		l = D
		goto e
	}
	aZ = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		l = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	l = D
	goto e
a:
	aY = m.G1
	Fn7465(m, aY+15127, e, aY+1473)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	R = cc
	D = 0
	S = d
	goto m
n:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[132])))
	bm = m.Env.PyObject_HasAttrWithError(m, b, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		e = 198
		d = b
		goto a
	case 1:
		goto y
	default:
	}
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[132])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ae == 0 {
		goto z
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	p = bp
A:
	if p != 0 {
		goto B
	}
	e = 199
	d = b
	goto a
C:
	bg = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[131])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if aa == 0 {
		goto D
	}
	bi = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, h, Z)
	a = m.M
	I = bi
E:
	if I != 0 {
		goto F
	}
	e = 196
	d = h
	goto a
G:
	if k == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
H:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[131])))
	bc = m.Env.PyObject_HasAttrWithError(m, h, bb)
	a = m.M
	switch bc + 1 {
	case 0:
		e = 195
		d = h
		goto a
	case 1:
		b = h
		goto n
	default:
		goto C
	}
k:
	if l2 != 1 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	h = y
	goto g
l:
	H = 0
	a5 = m.G1
	a6 = Fn7598(m, l3, l1+l2<<2, c+64, H, c+60, l2, F, a5+15131, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a6 < H {
		goto G
	}
	if l2 != 0 {
		h = k
		goto g
	}
	if k != 0 {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 15131
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 98896
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+98279, c+32)
	a = m.M
	goto c
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto l
D:
	bj = m.Env.PyObject_GetAttr(m, h, Z)
	a = m.M
	I = bj
	goto E
F:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b = I
	goto n
b:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if bN&16 != 0 {
		goto K
	}
	f = g
h:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[133])))
	bZ = m.Env.PyObject_HasAttrWithError(m, f, bY)
	a = m.M
	switch bZ + 1 {
	case 0:
		e = 210
		d = f
		goto a
	case 1:
		goto L
	default:
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK <= 1073741823 {
		goto M
	}
	l = f
	goto e
f:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = A
	goto b
y:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[134])))
	bt = m.Env.PyObject_HasAttrWithError(m, b, bs)
	a = m.M
	switch bt + 1 {
	case 0:
		e = 200
		d = b
		goto a
	case 1:
		goto N
	default:
	}
	bu = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[134])))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ai == 0 {
		goto O
	}
	bw = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	q = bw
P:
	if q != 0 {
		goto Q
	}
	e = 201
	d = b
	goto a
z:
	bq = m.Env.PyObject_GetAttr(m, b, ad)
	a = m.M
	p = bq
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		g = p
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag == 0 {
		A = p
		goto f
	}
	g = p
	goto b
N:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[135])))
	bA = m.Env.PyObject_HasAttrWithError(m, b, bz)
	a = m.M
	switch bA + 1 {
	case 0:
		e = 202
		d = b
		goto a
	case 1:
		goto R
	default:
	}
	bB = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[135])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if am == 0 {
		goto S
	}
	bD = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, al)
	a = m.M
	r = bD
T:
	if r != 0 {
		goto U
	}
	e = 203
	d = b
	goto a
O:
	bx = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	q = bx
	goto P
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		g = q
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak == 0 {
		A = q
		goto f
	}
	g = q
	goto b
R:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[136])))
	bH = m.Env.PyObject_HasAttrWithError(m, b, bG)
	a = m.M
	switch bH + 1 {
	case 0:
		e = 204
		d = b
		goto a
	case 1:
		g = b
		goto b
	default:
	}
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aq == 0 {
		goto V
	}
	bK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, b, ap)
	a = m.M
	s = bK
W:
	if s != 0 {
		goto X
	}
	e = 205
	d = b
	goto a
S:
	bE = m.Env.PyObject_GetAttr(m, b, al)
	a = m.M
	r = bE
	goto T
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		g = r
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		A = r
		goto f
	}
	g = r
	goto b
V:
	bL = m.Env.PyObject_GetAttr(m, b, ap)
	a = m.M
	s = bL
	goto W
X:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		g = s
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		g = s
		goto b
	}
	A = s
	goto f
i:
	e = 208
	d = g
	goto a
K:
	at = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[137])))
	J = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[138])))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, J, bP)
	a = m.M
	if t == 0 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		j = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
	j = t
p:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G43
	if bT == bU {
		goto Z
	}
	u = j
	aB = c + 68
	n = 0
	aC = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW
	aD = 0
	B = Fn7449(m, u, aB, aC, aD)
	a = m.M
	if n == aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if B == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		f = B
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		f = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = B
	goto h
Y:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ab
	}
	bQ = m.G11
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, av, bR)
	a = m.M
	if bS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aw = Fn7466(m, J)
	a = m.M
	if aw == 0 {
		goto i
	}
	j = aw
	goto p
Z:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	u = K
	aB = c + 64
	n = L
	aC = 3
	goto aa
L:
	b0 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aN == 0 {
		goto ae
	}
	b2 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, N, aM)
	a = m.M
	i = b2
af:
	if i != 0 {
		goto ag
	}
	e = 213
	d = f
	goto a
M:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	R = aL
	D = f
	S = f
	goto m
ae:
	b3 = m.Env.PyObject_GetAttr(m, N, aM)
	a = m.M
	i = b3
	goto af
ag:
	b4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[141])))
	b5 = m.G5
	if O == b5 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	b7 = m.G17
	if aO == b7 {
		goto s
	}
	if b6&268435456 == 0 {
		goto s
	}
ah:
	b8 = m.Env.PyNumber_Remainder(m, O, i)
	a = m.M
	o = b8
ai:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto aj
	}
	if 1073741823 < C {
		goto t
	}
	aP = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	v = Fn7449(m, cb, c+68, -2147483647, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	P = 212
	if v == 0 {
		e = P
		d = f
		goto a
	}
	Q = 0
	Fn7453(m, v, Q, Q, Q)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		e = P
		d = f
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU == 0 {
		aX = v
		goto v
	}
	e = P
	d = f
	goto a
s:
	b9 = m.Env.PyUnicode_Format(m, O, i)
	a = m.M
	o = b9
	goto ai
v:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	e = 212
	d = f
	goto a
aj:
	aV = 212
	if 1073741823 < C {
		e = aV
		d = f
		goto a
	}
	aW = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		e = aV
		d = f
		goto a
	}
	aX = i
	goto v
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bX, e, b, bY, bZ, au, b0, b1, b2, b3, av, b4, b5, o, aw, ax int32
	var b6, b7, g, ay, az, aA, b8, b9, aB, aC, aD, I, ca, aE, cb, J int32
	var K, L, ab, aF, aG, ac, cc, cd, z, c, j, k, ce, cf, aH, cg int32
	var ad, aI, ae, aJ, af, aK, ag, aL, aM, ch, ci, cj, aN, aO, aP, aQ int32
	var aR, ah, d, aS, ck, cl, aT, aU, N, aV, cm, ai, O, aW, cn, aX int32
	var aj, aY, aZ, A, co, cp, cq, cr, a0, a1, cs, ct, cu, P, a2, Q int32
	var a3, ak, a4, a5, a6, a7, al, B, C, D, a8, a9, f, ba, bb, cv int32
	var cw, R, l, bc, cx, p, cy, E, cz, cA, bd, be, bf, bg, bh, bi int32
	var F, G, H, S, bj, bk, T, bl, bm, U, bn, bo, V, bp, bq, cB int32
	var cC, br, W, bs, bt, X, am, bu, cD, bv, an, bw, cE, bx, Y, by int32
	var bz, ao, ap, Z, bA, bB, bC, bD, cF, cG, cH, cI, cJ, h, i, aq int32
	var ar, bE, bF, q, r, s, bG, bH, bI, bJ, bK, bL, t, u, v, w int32
	var x, y, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, n, as, cK, bW int32
	var aa, at int32
	_, _, _ = cr, cu, cJ
	bX = m.G0
	e = bX - 48
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bY {
	case 0:
		goto F
	case 1:
		goto G
	default:
		at = 0
	}
r:
	m.G0 = e + 48
	return at
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7482(m, l0)
	a = m.M
	at = aa
	goto r
a:
	as = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cK == as {
		aa = as
		goto e
	}
	bW = m.G1
	Fn7662(m)
	a = m.M
	Fn7465(m, bW+16721, n, bW+1473)
	a = m.M
	aa = as
	goto e
h:
	if u == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if y == 0 {
		n = t
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		n = t
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		n = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = t
	goto a
s:
	t = bH
	u = bI
	v = bJ
	w = bK
	x = bL
	y = 0
	goto h
b:
	bG = 0
	bH = q
	bI = r
	bJ = s
	bK = bG
	bL = bG
	goto s
c:
	aq = 1001
	ar = 0
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		q = aq
		r = i
		s = ar
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		q = aq
		r = i
		s = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = aq
	r = i
	s = ar
	goto b
d:
	k = z
H:
	if j != 0 {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G20
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ce != cf {
		goto J
	}
	if aH <= k {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(cg+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aI < 1073741824 {
		af = ad
		aK = aI
		goto t
	}
	ag = ad
u:
	ah = k + 1
	d = ag
K:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G21
	if aS == ck {
		goto L
	}
	cl = m.G20
	if aS != cl {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 3 {
		A = aT
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		ai = aU
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cm
N:
	O = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		aX = ai
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = cn
O:
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aY <= 1073741823 {
		a5 = aY
		a6 = N
		a7 = O
		al = aj
		goto w
	}
	B = N
	C = O
	D = aj
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		F = B
		G = C
		H = D
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 == 0 {
		bf = d
		bg = B
		bh = C
		bi = D
		goto y
	}
	F = B
	G = C
	H = D
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if S == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if T == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if U == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == bp {
		k = ah
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		br = V
		W = bp
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bq + 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = cB
	W = cC
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if X != 0 {
		goto Q
	}
	q = 1004
	r = c
	s = 0
	goto b
G:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	if l2 == ac {
		goto R
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = cd
	c = aG
	j = cc
	goto d
F:
	bZ = m.G5
	if l2 == bZ {
		goto S
	}
	au = 993
	if l2 == 0 {
		n = au
		goto a
	}
	b0 = m.G1
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+30419)
	a = m.M
	n = au
	goto a
S:
	b3 = m.G30
	av = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < av {
		goto T
	}
	b4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b4))) = av + 1
T:
	b5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ax
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	g = m.Env.PyObject_VectorcallMethod(m, b7, e+40, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if g == 0 {
		n = 1001
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = m.G20
	if aA == b8 {
		goto V
	}
	b9 = m.G21
	if aA != b9 {
		goto W
	}
V:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB <= 1073741823 {
		goto X
	}
	z = 0
	c = g
	j = 0
	goto d
B:
	if 1073741823 < ab {
		z = J
		c = K
		j = L
		goto d
	}
	aF = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		z = J
		c = K
		j = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = J
	c = K
	j = L
	goto d
W:
	I = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if I != 0 {
		goto Y
	}
	h = g
	i = 0
	goto c
X:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aD = 0
	J = aD
	K = g
	L = aD
	ab = aC
	goto B
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	if aE == 0 {
		h = g
		i = I
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	J = -1
	K = I
	L = aE
	ab = cb
	goto B
R:
	q = 1004
	r = aG
	s = ac
	goto b
p:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bC = 1001
	bD = 0
	cF = Fn7469(m)
	a = m.M
	if cF != 0 {
		bH = bC
		bI = c
		bJ = l
		bK = Z
		bL = bD
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ap
	cG = m.G1
	cH = m.G25
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+49421, e+32)
	a = m.M
	t = bC
	u = c
	v = l
	w = Z
	x = bD
	y = 0
	goto h
f:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		aa = aP
		goto e
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	aa = aR
	goto e
I:
	aL = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aL != 0 {
		ah = k
		d = aL
		goto K
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto f
	}
	ch = m.G22
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn7464(m, aM, ci)
	a = m.M
	if cj != 0 {
		goto Z
	}
	q = 1001
	r = c
	s = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	ag = af
	goto u
J:
	if aH <= k {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		ag = ae
		goto u
	}
	af = ae
	aK = aJ
	goto t
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
y:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	F = bg
	G = bh
	H = bi
	goto g
M:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		h = d
		i = c
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(cw)+112))
	l = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto aa
	}
	bc = 0
	ao = bc
	ap = cv + 24710
	Z = bc
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
	B = a6
	C = a7
	D = al
	goto x
ab:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a2 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a2 + 1
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3 + 1
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= a4 {
		B = P
		C = Q
		D = ak
		goto x
	}
	a5 = a4
	a6 = P
	a7 = Q
	al = ak
	goto w
v:
	if A < 4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	co = m.G1
	cp = m.G25
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+98363, e)
	a = m.M
	h = d
	i = c
	goto c
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ == 3 {
		goto ab
	}
	A = aZ
	goto v
ae:
	if A < 0 {
		h = d
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	a0 = m.G1
	if A == 1 {
		goto af
	}
	a1 = 24710
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a0 + a1
	cs = m.G25
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, a0+49421, e+16)
	a = m.M
	h = d
	i = c
	goto c
af:
	a1 = 98896
	goto ag
aa:
	cx = m.G1
	p = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if p == 0 {
		ao = 1
		ap = cx + 98896
		Z = 0
		goto p
	}
	cy = m.G1
	E = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		ao = 2
		ap = cy + 24710
		Z = p
		goto p
	}
	cz = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cA = Fn7596(m, cz, 3)
	a = m.M
	if !(0 <= cA) {
		t = 1001
		u = c
		v = l
		w = p
		x = E
		y = f
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		F = l
		G = p
		H = E
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		F = l
		G = p
		H = E
		goto g
	}
	bf = f
	bg = l
	bh = p
	bi = E
	goto y
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		bv = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bv = cD
ah:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bv
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		bx = an
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = cE
ai:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = X
	goto r
}
func Fn8197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bn, b, bo, S, T, ad, U, bp, bq, j, B, br, bs, bt, C int32
	var ae, c, bu, af, bv, ag, bw, D, bx, by, bz, ah, ai, bA, k, aj int32
	var l, ak, al, V, am, an, bB, W, bC, v, ao, ap, bD, bE, bF, aq int32
	var ar, h, r, E, as, at, au, av, aw, ax, bG, X, bH, w, ay, az int32
	var bI, bJ, bK, aA, e, bL, aB, bM, aC, bN, bO, s, bP, bQ, Y, Z int32
	var aD, aE, aF, aG, aH, x, t, aI, aJ, aK, aL, aM, aN, aO, aP, bR int32
	var aQ, bS, aR, bT, bU, aa, aS, aT, aU, d, bV, aV, bW, aW, bX, bY int32
	var u, aX, aY, bZ, b0, b1, n, b2, aZ, b3, a0, b4, b5, o, a1, F int32
	var a2, a3, a4, a5, a6, G, H, I, a7, a8, a9, ba, J, y, K, L int32
	var bb, bc, N, O, P, bd, be, z, Q, bf, ab, f, g, bg, bh, p int32
	var q, bi, bj, i, R, bk, bl, bm, A int32
	var b6 int64
	_, _ = bt, bz
	ac = 0
	bn = m.G0
	b = bn - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bo = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == ac {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 75254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+98279, b)
	a = m.M
b:
	bm = m.G1
	Fn7966(m, bm+75218, 561, bm+1698)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
n:
	if k != 0 {
		goto E
	}
	aj = m.G1
	Fn7966(m, aj+75218, 563, aj+1698)
	a = m.M
	i = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		A = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		A = i
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		A = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = i
	goto c
F:
	bA = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	k = bA
	goto n
G:
	if j == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[144])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == 0 {
		goto F
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	k = bw
	goto n
l:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto g
m:
	U = 0
	bp = m.G1
	bq = Fn8112(m, l3, l1+l2<<2, b+56, U, b+52, l2, S, bp+75254, U)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bq < U {
		goto G
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 75254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+98279, b+32)
	a = m.M
	goto b
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto m
E:
	l = m.Env.PySet_New(m, k)
	a = m.M
	if l != 0 {
		goto J
	}
	a8 = k
	a9 = 563
	ba = 0
K:
	J = 0
	y = a8
	K = a9
	L = ba
o:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if L == 0 {
		z = J
		Q = K
		goto h
	}
	N = J
	O = K
	P = L
L:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		z = N
		Q = O
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		z = N
		Q = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = N
	Q = O
h:
	bf = m.G1
	Fn7966(m, bf+75218, Q, bf+1698)
	a = m.M
	ab = 0
	if l == ab {
		p = z
		q = ab
		goto i
	}
	f = z
	g = ab
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		p = f
		q = g
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		p = f
		q = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = f
	q = g
i:
	if p == 0 {
		i = q
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		i = q
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
	goto d
J:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	V = 564
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if am == -1 {
		G = V
		goto e
	}
	an = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
	W = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[146])))
	bC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bB, W, bC)
	a = m.M
	if v == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		h = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	h = v
r:
	r = m.Env.PyNumber_Subtract(m, l, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto N
	}
	if 1073741823 < E {
		goto s
	}
	as = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	at = 0
	au = m.Env.PyObject_Size(m, r)
	a = m.M
	if au != -1 {
		goto O
	}
	a8 = r
	a9 = 564
	ba = at
	goto K
f:
	a7 = m.G1
	Fn7966(m, a7+75218, I, a7+1698)
	a = m.M
	f = H
	g = 0
	goto a
e:
	H = 0
	I = G
	goto f
M:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto P
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ap, bE)
	a = m.M
	if bF == 0 {
		G = V
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aq = 0
	ar = Fn7969(m, W)
	a = m.M
	if ar == aq {
		H = aq
		I = V
		goto f
	}
	h = ar
	goto r
j:
	G = 565
	goto e
t:
	bV = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[147])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aW == 0 {
		goto Q
	}
	bX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	u = bX
R:
	if u != 0 {
		goto S
	}
	H = d
	I = 568
	goto f
N:
	if 1073741823 < E {
		goto u
	}
	aS = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aT = m.G1
	Fn7966(m, aT+75218, 564, aT+1698)
	a = m.M
	aU = 0
	f = aU
	g = aU
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if am <= au {
		goto T
	}
	ax = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[145])))
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[148])))
	bH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bG, X, bH)
	a = m.M
	if w == 0 {
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		e = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	e = w
w:
	bL = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[144])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aC == 0 {
		goto V
	}
	bN = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	s = bN
W:
	if s != 0 {
		goto X
	}
	N = 0
	O = 565
	P = e
	goto L
T:
	bR = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[144])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aR == 0 {
		goto Y
	}
	bT = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	aa = bT
Z:
	if aa != 0 {
		d = aa
		goto t
	}
	G = 567
	goto e
U:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto aa
	}
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, az, bJ)
	a = m.M
	if bK == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aA = Fn7969(m, X)
	a = m.M
	if aA == 0 {
		goto j
	}
	e = aA
	goto w
V:
	bO = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	s = bO
	goto W
X:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = m.G43
	if bP == bQ {
		goto ab
	}
	aH = b + 60
	x = e
	t = 0
	aI = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aJ = Fn7958(m, x, aH, aI)
	a = m.M
	if t == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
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
	if aJ == 0 {
		goto j
	}
	d = aJ
	goto t
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aH = b + 56
	x = Y
	t = Z
	aI = 2
	goto ac
Y:
	bU = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	aa = bU
	goto Z
Q:
	bY = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	u = bY
	goto R
S:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bZ = m.G5
	if u == bZ {
		goto af
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[149])))
	n = m.Env.PyNumber_Add(m, d, b1)
	a = m.M
	if n != 0 {
		goto ag
	}
	H = d
	I = 569
	goto f
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 <= 1073741823 {
		goto ah
	}
	f = d
	g = d
	goto a
ag:
	b2 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[147])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if a0 == 0 {
		goto ai
	}
	b4 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	o = b4
aj:
	a1 = 569
	if o == 0 {
		J = d
		y = n
		K = a1
		L = at
		goto o
	}
	F = Fn8185(m, n, o, 0)
	a = m.M
	if F != 0 {
		goto ak
	}
	J = d
	y = n
	K = a1
	L = o
	goto o
ai:
	b5 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	o = b5
	goto aj
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		f = d
		g = F
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		f = d
		g = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d
	g = F
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
	f = d
	g = d
	goto a
}
func Fn8616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, cj, k, b, ck, cl, cm, cn, co, v, aA, cp, cq, cr, aB, cs int32
	var ct, aC, aD, I, cu, aE, aF, aG, J, aH, cv, cw, cx, cy, aI, aJ int32
	var aK, aL, c, K, aM, aN, aO, aP, Y, d, p, L, w, cz, cA, aQ int32
	var cB, Z, aR, aa, aS, aT, ab, ac, aU, ad, aV, N, aW, aX, x, aY int32
	var ae, cC, cD, e, aZ, a0, a1, cE, cF, cG, a2, cH, cI, a3, a4, a5 int32
	var O, cJ, a6, cK, af, a7, a8, a9, ba, q, P, r, cL, cM, bb, cN int32
	var ag, bc, ah, bd, ai, be, aj, bf, bg, cO, cP, cQ, Q, s, R, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, S, bt, bu, ak, bv int32
	var cR, bw, T, bx, by, bz, y, z, A, U, V, W, bA, bB, t, u int32
	var bC, bD, bE, bF, cS, D, al, cT, f, cU, g, cV, cW, cX, cY, bG int32
	var cZ, bH, am, bI, an, ao, bJ, bK, ap, bL, c0, E, bM, aq, ar, bN int32
	var c1, bO, as, B, c2, c3, c4, X, at, bP, au, bQ, c5, bR, av, bS int32
	var c6, bT, F, aw, c7, ax, c8, h, bU, bV, c9, bW, i, bX, j, bY int32
	var bZ, b0, b1, G, b2, b3, b4, b5, l, n, o, b6, b7, b8, b9, ca int32
	var cb, cc, da, db, C, cd, ce, dc, dd, cf, cg, ch, ci, ay, az int32
	_ = cr
	H = 0
	cj = m.G0
	k = cj - 32
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ck {
	case 0:
		goto O
	case 1:
		goto P
	default:
		az = H
	}
u:
	m.G0 = k + 32
	return az
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8527(m, l0)
	a = m.M
	az = ay
	goto u
a:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto Q
	}
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if al != 0 {
		goto R
	}
	f = 0
S:
	cU = m.G22
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	if f == g {
		h = al
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+84))
	if -1 < cW {
		goto k
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if cX&64 == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	if -1 < bG {
		goto v
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cZ&64 == 0 {
		goto v
	}
	bH = 1
	if f == g {
		E = bH
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if am == 0 {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if 1 <= bI {
		goto V
	}
	bM = 0
W:
	ax = bM
w:
	if ax == 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	h = c8
T:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bU
	if h != 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)+92))
	c9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	l = c9
	n = bW
	o = bU
d:
	if l == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 42082
	da = m.G6
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	C = m.Env.PyObject_CallFunction(m, db, cc+24710, k)
	a = m.M
	if C != 0 {
		goto Y
	}
	if h == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce == 0 {
		ch = h
		goto x
	}
b:
	ci = m.G1
	Fn8517(m, ci+29334, 113, ci+2022)
	a = m.M
Q:
	ay = 0
	goto j
h:
	if t == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if u == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
y:
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		t = U
		u = W
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		t = U
		u = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = U
	u = W
	goto h
e:
	if z == 0 {
		t = y
		u = A
		goto h
	}
	U = y
	V = z
	W = A
	goto y
z:
	Y = aL
	d = aM
	p = aN
	L = aO
	w = aP
A:
	switch Y {
	case 0:
		goto Z
	default:
	}
	if L != 0 {
		goto aa
	}
	q = p
	P = d
	r = w
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cM = m.G20
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cL != cM {
		goto ac
	}
	if r < bb {
		goto ad
	}
	Q = P
	s = q
	R = r
p:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	Y = 0
	d = Q
	p = s
	w = R
	goto A
C:
	aL = 0
	c = aI
	K = aJ
	aM = aK
	aN = H
	aO = H
	aP = H
	goto z
P:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if l2 == J {
		y = J
		z = aG
		A = aH
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = 1
	c = aG
	K = cx
	aM = cy
	aN = aH
	aO = cv
	aP = cw
	goto z
O:
	cl = m.G5
	if l2 == cl {
		goto ae
	}
	if l2 == 0 {
		goto a
	}
	cm = m.G1
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+30419)
	a = m.M
	goto a
ae:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		aA = m.G1
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aA + 91938
		cp = m.G27
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, aA+11032, k+16)
		a = m.M
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cs = m.G20
	if aB == cs {
		goto af
	}
	ct = m.G21
	if aB != ct {
		goto ag
	}
af:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		aD = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	aD = 0
ah:
	aI = v
	aJ = aD
	aK = 0
	goto C
ag:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I == 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if aE != 0 {
		aI = I
		aJ = aE
		aK = -1
		goto C
	}
	aF = 0
	U = aF
	V = I
	W = aF
	goto y
D:
	y = 0
	z = c
	A = bz
	goto e
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	if S == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		bw = ak
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = cR
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	az = bw
	goto u
i:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		ay = bl
		goto j
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	ay = bn
	goto j
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aa:
	bf = m.T0[L].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bf == 0 {
		goto ak
	}
	bo = p
	bp = bf
	bq = d
	br = L
	bs = w
	goto E
Z:
	if K != 0 {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cz != cA {
		goto am
	}
	if aQ <= d {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(cB+d<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aR < 1073741824 {
		aT = aR
		ab = Z
		goto G
	}
	ac = Z
H:
	ad = d + 1
	aV = ac
an:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	if N == 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
ao:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ae
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	e = m.Env.PyObject_VectorcallMethod(m, cD, k+24, int32(-2147483647), ae)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if e == 0 {
		y = ae
		z = c
		A = 0
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G20
	if a2 == cH {
		goto ap
	}
	cI = m.G21
	if a2 != cI {
		goto aq
	}
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		q = e
		P = ad
		r = 0
		goto ab
	}
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 0
	af = a4
	a7 = e
	a8 = a5
	a9 = a5
ar:
	if 1073741823 < af {
		goto J
	}
	ba = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	Y = 1
	d = ad
	p = a7
	L = a8
	w = a9
	goto A
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto i
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn8538(m, a1, cF)
	a = m.M
	if cG != 0 {
		goto aj
	}
	bz = 0
	goto D
al:
	aU = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aU == 0 {
		goto as
	}
	ad = d
	aV = aU
	goto an
G:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
	ac = ab
	goto H
am:
	if aQ <= d {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aS {
		ac = aa
		goto H
	}
	aT = aS
	ab = aa
	goto G
aq:
	O = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if O == 0 {
		y = e
		z = c
		A = 0
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+112))
	if a6 == 0 {
		y = e
		z = c
		A = O
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	af = cK
	a7 = O
	a8 = a6
	a9 = -1
	goto ar
t:
	bo = q
	bp = aj
	bq = P
	br = 0
	bs = r + 1
	goto E
K:
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	aj = ai
	goto t
ac:
	if r < bb {
		goto at
	}
	Q = P
	s = q
	R = r
	goto p
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cN+r<<2)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bc < 1073741824 {
		ai = ag
		be = bc
		goto K
	}
	aj = ag
	goto t
at:
	ah = *(*int32)(unsafe.Add(a, uint32(q+r<<2+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		aj = ah
		goto t
	}
	ai = ah
	be = bd
	goto K
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		Q = d
		s = p
		R = w
		goto p
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = Fn8538(m, bg, cP)
	a = m.M
	if cQ == 0 {
		bz = p
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	Q = d
	s = p
	R = w
	goto p
R:
	cT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = cT
	goto S
k:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ax = c7
	goto w
v:
	if bG&67108864 == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aq {
		goto au
	}
	aw = 0
L:
	ax = aw
	goto w
c:
	bM = E
	goto W
U:
	ap = f
av:
	if ap == 0 {
		goto aw
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+128))
	if bL != g {
		ap = bL
		goto av
	}
	E = bH
	goto c
V:
	an = am + 16
	ao = bI + -1
ax:
	bJ = *(*int32)(unsafe.Add(a, uint32(an)))
	bK = base.B2i32(bJ == g)
	if bJ == g {
		E = bK
		goto c
	}
	if ao != 0 {
		an = an + 4
		ao = ao + -1
		goto ax
	}
	E = bK
	goto c
aw:
	c0 = m.G14
	E = base.B2i32(g == c0)
	goto c
au:
	ar = g + 16
	bN = aq
ay:
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if f == c1 {
		goto az
	}
	bO = bN + -1
	if bO != 0 {
		ar = ar + 4
		bN = bO
		goto ay
	}
	as = 0
aA:
	B = *(*int32)(unsafe.Add(a, uint32(g+16+as<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto f
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if c4&64 == 0 {
		goto f
	}
	X = 1
	if f == B {
		F = X
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if at == 0 {
		goto aB
	}
	bP = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bP < 1 {
		goto f
	}
	au = at + 16
	bQ = bP
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c5 == B {
		F = X
		goto g
	}
	bR = bQ + -1
	if bR == 0 {
		goto f
	}
	au = au + 4
	bQ = bR
	goto aC
az:
	aw = 1
	goto L
g:
	aw = F
	goto L
aD:
	F = 0
	goto g
f:
	bT = as + 1
	if bT != aq {
		as = bT
		goto aA
	}
	goto aD
aB:
	av = f
aE:
	if av == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bS != B {
		av = bS
		goto aE
	}
	F = X
	goto g
aF:
	c6 = m.G14
	if B == c6 {
		F = X
		goto g
	}
	goto f
X:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bX + 1
aG:
	j = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if j == 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bY + 1
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 + 1
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	G = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = h
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if j == 0 {
		l = G
		n = 0
		o = i
		goto d
	}
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		l = G
		n = j
		o = i
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		l = G
		n = j
		o = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = G
	n = j
	o = i
	goto d
N:
	if j != 0 {
		goto aJ
	}
	l = G
	n = 0
	o = i
	goto d
x:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto b
Y:
	m.Env.PyException_SetCause(m, C, h)
	a = m.M
	dc = m.G6
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetObject(m, dd, C)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto b
	}
	ch = C
	goto x
}
func Fn8630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a3, b, T, u, U, D, V, E, W, F, X, G, a4, a5, H int32
	var Y, I, Z, J, aa, v, a6, a7, a8, K, a9, ba, ab, ac, L, N int32
	var bb, O, P, l, n, bc, bd, be, bf, ad, c, ae, bg, bh, bi, af int32
	var bj, ag, bk, bl, d, ah, bm, r, bn, bo, bp, Q, bq, br, bs, bt int32
	var bu, bv, bw, bx, ai, aj, f, ak, al, by, g, am, bz, bA, h, an int32
	var ao, ap, aq, ar, as, bB, at, bC, au, bD, bE, e, bF, av, bG, aw int32
	var bH, bI, ax, bJ, bK, bL, bM, ay, az, w, aA, aB, aC, aD, aE, aF int32
	var o, aG, aH, p, q, aI, aJ, aK, aL, aM, aN, aO, R, aP, i, j int32
	var aQ, aR, k, x, aS, aT, y, aU, aV, s, z, bN, bO, bP, A, aW int32
	var aX, B, aY, aZ, C, a0, a1, a2, t int32
	var bQ, bR int64
	_, _ = a8, bP
	S = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == S {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto r
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+98279, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a2 = m.G1
	Fn8517(m, a2+516, 346, a2+2022)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+98279, b+32)
	a = m.M
	goto b
F:
	s = n + 2
	goto a
G:
	s = n + 3
	goto a
H:
	s = l2 + N
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
I:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[153])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ag == 0 {
		goto J
	}
	bk = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = bk
K:
	ah = 0
	if d != 0 {
		goto L
	}
	p = 0
	q = ah
u:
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
	if q == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aO = m.G1
	Fn8517(m, aO+516, 355, aO+2022)
	a = m.M
	R = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == R {
		k = R
		goto m
	}
	i = aP
	j = R
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		k = j
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		k = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		t = k
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		t = k
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto d
w:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		P = l2
		goto M
	}
	L = b + 64 + l2<<2
	N = 0
N:
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if bb == 0 {
		goto H
	}
	O = N + 1
	if ac^O != 3 {
		L = L + 4
		N = O
		goto N
	}
	P = l2 + O
M:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 64 + P<<2
	n = P
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		s = n
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto P
	}
	s = n + 1
	goto a
C:
	K = 0
	a9 = m.G1
	ba = Fn8592(m, l3, U, b+80, K, b+64, l2, u, a9+543, K)
	a = m.M
	if ba < K {
		goto b
	}
	goto w
r:
	if l2 != 3 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto e
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = 0
	a4 = m.G1
	a5 = Fn8592(m, l3, U, b+80, G, b+64, l2, u, a4+543, G)
	a = m.M
	if a5 < G {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto s
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto t
P:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto G
	}
	ad = n + 4
	if ad != 3 {
		l = l + 16
		n = ad
		goto O
	}
	goto e
J:
	bl = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = bl
	goto K
L:
	bm = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[154])))
	bn = m.G5
	if r != bn {
		goto W
	}
	bo = m.G5
	bp = m.G31
	if d != bo {
		goto g
	}
	f = bp
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	by = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[155])))
	if g == 0 {
		p = f
		q = ah
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
X:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[156])))
	h = m.Env.PyObject_VectorcallMethod(m, bA, b+80, int32(-2147483645), g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto A
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if h == 0 {
		goto Y
	}
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[157])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto Z
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	e = bD
aa:
	if e == 0 {
		goto o
	}
	bF = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[158])))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+64))
	if aw == 0 {
		goto ab
	}
	bH = m.G1
	bI = m.Env.Py_EnterRecursiveCall(m, bH+15237)
	a = m.M
	if bI != 0 {
		goto p
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, av, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		w = ax
		goto B
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ != 0 {
		goto p
	}
	bK = m.G1
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+46857)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aF = m.G1
	Fn8517(m, aF+516, 356, aF+2022)
	a = m.M
	o = 0
q:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		i = c
		j = o
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		i = c
		j = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = c
	j = o
	goto f
g:
	aj = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if aj != 0 {
		f = aj
		goto h
	}
	p = 0
	q = d
	goto u
W:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G35
	if Q == bq {
		goto g
	}
	br = m.G36
	if Q != br {
		goto ac
	}
	bs = m.G31
	if d == r {
		f = bs
		goto h
	}
	goto g
ac:
	bt = m.G17
	if Q != bt {
		goto g
	}
	bu = m.G31
	if d == r {
		f = bu
		goto h
	}
	bv = m.G30
	bw = m.G31
	bx = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	if bx != 0 {
		goto ad
	}
	ai = bv
ae:
	f = ai
	goto h
ad:
	ai = bw
	goto ae
Y:
	aC = m.G1
	Fn8517(m, aC+516, 355, aC+2022)
	a = m.M
	i = c
	j = 0
	goto f
Z:
	bE = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	e = bE
	goto aa
B:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		o = w
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		o = w
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = w
	goto q
ab:
	ay = 0
	az = m.Env.PyObject_Call(m, e, av, ay)
	a = m.M
	if az == ay {
		goto p
	}
	w = az
	goto B
}
func Fn9082(m *base.Module) int32 {
	a := m.M
	var af, b, C, c, d, ag, ah, ai, aj, ak, al, am, an, D, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, E, s, aC, aD int32
	var aE, aF, aG, F, t, aH, aI, aJ, aK, aL, G, j, aM, aN, aO, aP int32
	var aQ, aR, H, u, aS, aT, aU, aV, aW, I, v, aX, aY, aZ, a0, a1 int32
	var J, g, a2, a3, a4, a5, a6, a7, a8, K, k, a9, ba, bb, bc, bd int32
	var be, L, h, bf, bg, bh, bi, bj, bk, bl, N, l, bm, bn, bo, bp int32
	var bq, br, O, w, bs, bt, bu, bv, bw, P, n, bx, by, bz, bA, bB int32
	var bC, Q, f, bD, bE, bF, bG, bH, bI, bJ, bK, R, x, bL, bM, bN int32
	var bO, bP, S, o, bQ, bR, bS, bT, bU, bV, T, y, bW, bX, bY, bZ int32
	var b0, U, i, b1, b2, b3, b4, b5, b6, b7, V, p, b8, b9, ca, cb int32
	var cc, cd, W, q, ce, cf, cg, ch, ci, cj, X, e, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, Y, r, cx, cy, cz, cA, cB int32
	var cC, Z, aa, ab, A, ac, B, ad, ae, z int32
	var cD int64
	af = m.G0
	b = af - 192
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	cD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	E = Fn9099(m, b+92, b+96, aA, az, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	F = Fn9099(m, b+88, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	G = Fn9099(m, b+84, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	H = Fn9099(m, b+80, b+96, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	I = Fn9099(m, b+76, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199]))) = I
	if I == 0 {
		goto a
	}
	v = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	J = Fn9099(m, b+72, b+96, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	K = Fn9099(m, b+68, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	L = Fn9099(m, b+64, b+96, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	N = Fn9099(m, b+60, b+96, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	O = Fn9099(m, b+56, b+96, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222]))) = O
	if O == 0 {
		goto a
	}
	w = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[224])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[225])))
	P = Fn9099(m, b+52, b+96, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[226]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	Q = Fn9099(m, b+48, b+96, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	R = Fn9099(m, b+44, b+96, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[238])))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[239])))
	S = Fn9099(m, b+40, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[240]))) = S
	if S == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	T = Fn9099(m, b+36, b+96, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244]))) = T
	if T == 0 {
		goto a
	}
	y = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[246])))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	U = Fn9099(m, b+32, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248]))) = U
	if U == 0 {
		goto a
	}
	i = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	V = Fn9099(m, b+28, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252]))) = V
	if V == 0 {
		goto a
	}
	p = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	W = Fn9099(m, b+24, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257]))) = W
	if W == 0 {
		goto a
	}
	q = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	X = Fn9099(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	Y = Fn9099(m, b+16, b+96, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269]))) = Y
	if Y == 0 {
		goto a
	}
	r = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	Z = Fn9099(m, b+12, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272]))) = Z
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		z = 0
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	A = 0
	if ab == A {
		ae = A
		goto c
	}
	z = A
b:
	m.G0 = b + 192
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ae
	goto b
a:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		z = C
		goto b
	}
	B = -1
	ad = ac + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		z = B
		goto b
	}
	ae = B
	goto c
}
func Fn9586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bg, b, bh, F, G, S, H, bi, bj, l, z, bk, bl, bm, A int32
	var T, h, U, V, bn, I, bo, s, W, B, bp, bq, br, X, Y, Z int32
	var bs, bt, bu, aa, i, bv, ab, bw, ac, bx, by, j, ad, ae, bz, bA int32
	var J, K, af, ag, ah, ai, t, o, aj, ak, al, c, am, an, ao, ap int32
	var aq, bB, bC, ar, as, C, at, bD, au, L, av, aw, u, bE, bF, bG int32
	var bH, ax, ay, bI, bJ, bK, D, az, N, aA, aB, aC, O, v, w, aD int32
	var aE, d, aF, aG, bL, P, g, n, bM, bN, aH, aI, aJ, aK, aL, e int32
	var f, aM, aN, bO, bP, bQ, bR, bS, bT, aO, aP, bU, bV, bW, bX, aQ int32
	var bY, aR, aS, aT, aU, p, q, aV, aW, aX, aY, Q, aZ, a0, a1, a2 int32
	var bZ, a3, a4, b0, b1, b2, k, a5, a6, a7, a8, a9, ba, r, x, bb int32
	var bc, E, bd, be, bf, y int32
	var b3 int64
	_, _, _, _, _ = bm, br, bH, bK, b2
	R = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	bh = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	if l3 == R {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 32489
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 98896
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+98279, b+48)
	a = m.M
a:
	bf = m.G1
	Fn9448(m, bf+32454, 329, bf+741)
	a = m.M
	y = 0
c:
	m.G0 = b + 112
	return y
f:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		y = r
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		y = r
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		y = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = r
	goto c
g:
	r = 0
	x = h
	goto f
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = m.G1
	Fn9448(m, ba+32454, 331, ba+741)
	a = m.M
	goto g
b:
	if k == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	a7 = m.G1
	Fn9448(m, a7+32454, 331, a7+741)
	a = m.M
	goto g
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bZ = Fn9540(m)
	a = m.M
	if bZ != 0 {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a3 = m.G1
	if g != 0 {
		goto I
	}
	a4 = 24710
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + a4
	b0 = m.G25
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, a3+49421, b+32)
	a = m.M
	k = g
	goto b
t:
	if 1073741823 < Q {
		goto u
	}
	aZ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	r = aY
	x = f
	goto f
i:
	aX = m.G1
	Fn9448(m, aX+32454, 331, aX+741)
	a = m.M
	goto g
j:
	bv = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[276])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ac == 0 {
		goto K
	}
	bx = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	j = bx
L:
	if j != 0 {
		goto M
	}
	p = 0
	q = i
k:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		k = p
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto b
N:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto O
	}
	bs = m.G11
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, Z, bt)
	a = m.M
	if bu == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aa = Fn9455(m, I)
	a = m.M
	if aa == 0 {
		goto i
	}
	i = aa
	goto j
P:
	if l == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
Q:
	V = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[274])))
	I = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[275])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if s == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		i = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	i = s
	goto j
n:
	if l2 != 1 {
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	h = A
	goto l
o:
	H = 0
	bi = m.G1
	bj = Fn9537(m, l3, l1+l2<<2, b+104, H, b+100, l2, F, bi+32489, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj < H {
		goto P
	}
	if l2 != 0 {
		h = l
		goto l
	}
	if l != 0 {
		h = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 32489
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 98896
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+98279, b+80)
	a = m.M
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
K:
	by = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	j = by
	goto L
M:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = m.G43
	if bz == bA {
		goto T
	}
	t = j
	o = 0
	aj = b + 108
	ak = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	al = 0
	c = Fn9439(m, t, aj, ak, al)
	a = m.M
	if o == al {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G21
	if aq == bB {
		goto V
	}
	bC = m.G20
	if aq != bC {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 2 {
		u = ar
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		au = as
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = bD
X:
	L = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if av <= 1073741823 {
		aB = C
		aC = av
		O = L
		goto y
	}
	v = C
	w = L
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = v
		f = w
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE == 0 {
		aJ = v
		aK = c
		aL = w
		goto A
	}
	e = v
	f = w
e:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[277])))
	if bP == 0 {
		goto C
	}
	bQ = m.G31
	if f == bQ {
		goto D
	}
	bR = m.G30
	if f == bR {
		goto D
	}
	bS = m.G5
	if f != bS {
		goto Y
	}
D:
	bT = m.G31
	aP = base.B2i32(f == bT)
Z:
	if aP == 0 {
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[278])))
	bW = m.G23
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Fn9481(m, bX, bV, 0)
	a = m.M
aa:
	aQ = m.G1
	Fn9448(m, aQ+32454, 332, aQ+741)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = 0
	Q = bY
	goto t
T:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto E
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	t = J
	o = K
	aj = b + 104
	ak = 2
	goto U
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		p = g
		q = d
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		p = g
		q = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = g
	q = d
	goto k
A:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	e = aJ
	f = aL
	goto e
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto F
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	g = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if g != 0 {
		goto ae
	}
	a0 = 0
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
	v = aB
	w = O
	goto z
af:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 1
ag:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= aA {
		v = D
		w = N
		goto z
	}
	aB = D
	aC = aA
	O = N
	goto y
x:
	if u < 3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bE = m.G1
	bF = m.G25
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+98363, b)
	a = m.M
	goto d
V:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw == 2 {
		goto af
	}
	u = aw
	goto x
ah:
	if u < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	ax = m.G1
	if u != 0 {
		goto ai
	}
	ay = 24710
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + ay
	bI = m.G25
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ax+49421, b+16)
	a = m.M
	goto d
ai:
	ay = 98896
	goto aj
ae:
	n = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if n == 0 {
		a0 = 1
		goto r
	}
	bM = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bN = Fn9538(m, bM)
	a = m.M
	if bN < 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		e = g
		f = n
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		e = g
		f = n
		goto e
	}
	aJ = g
	aK = d
	aL = n
	goto A
C:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ak
	}
	r = e
	x = f
	goto f
Y:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aO < 0 {
		goto aa
	}
	aP = aO
	goto Z
ak:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aY = e
	Q = aS
	goto t
I:
	a4 = 98896
	goto J
}
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bc, b, d, J, K, i, L, N, bd, E, F, O, P, Q, be int32
	var bf, j, R, S, T, U, V, W, X, Y, Z, aa, x, ab, y, bg int32
	var bh, bi, c, bj, ac, bk, bl, bm, p, bn, ad, bo, ae, bp, bq, af int32
	var ag, ah, ai, br, aj, bs, bt, bu, q, bv, ak, bw, al, bx, by, am int32
	var an, ao, ap, bz, aq, bA, bB, bC, r, bD, ar, bE, as, bF, bG, at int32
	var au, av, aw, s, bH, bI, bJ, ax, ay, az, z, G, bK, bL, bM, aA int32
	var aB, bN, bO, k, aC, aD, bP, aE, bQ, aF, bR, bS, e, aG, aH, g int32
	var bT, aI, H, bU, bV, aJ, bW, bX, bY, bZ, aK, A, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, h, l, n, aU, aV, B, C, aW, aX, f, aY int32
	var I, aZ, v, w, a0, a1, u, a2, a3, a4, a5, a6, D, b0, b1, b2 int32
	var a7, a8, a9, ba, bb, t int32
	var b3 int64
	_, _ = bi, b2
	o = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		t = o
		goto d
	}
	J = 1
	if J < l2 {
		goto z
	}
	K = J
A:
	i = m.Env.PyTuple_FromArray(m, l1+4, K+-1)
	a = m.M
	if i != 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		t = o
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		a6 = o
		goto g
	}
	t = o
d:
	m.G0 = b + 80
	return t
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	bb = m.G1
	Fn9448(m, bb+12262, 418, bb+741)
	a = m.M
	t = o
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 98896
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, D+98279, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = a6
	goto d
B:
	bd = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	if l2 == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
C:
	P = 1
	if l2 < P {
		goto E
	}
	Q = P
F:
	be = m.G1
	bf = Fn9537(m, l3, l1+l2<<2, b+64, d, b+60, Q, E, be+12525, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf < 0 {
		goto G
	}
	if 0 < l2 {
		c = j
		goto e
	}
	R = (1 - l2) & 7
	if R == 0 {
		W = l2
		goto H
	}
	S = l2
	T = R
I:
	if j == 0 {
		goto j
	}
	U = S + 1
	V = T + -1
	if V != 0 {
		S = U
		T = V
		goto I
	}
	W = U
H:
	if uint32(l2+6) < 7 {
		c = j
		goto e
	}
	X = W + -1
J:
	if j == 0 {
		goto j
	}
	Y = X + 8
	if Y != 0 {
		X = Y
		goto J
	}
	c = j
e:
	bj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[280])))
	bk = m.Env.PyDict_Pop(m, d, ac, b+64)
	a = m.M
	if bk != 0 {
		goto K
	}
	bl = m.G54
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetObject(m, bm, ac)
	a = m.M
	f = 419
a:
	aY = m.G1
	Fn9448(m, aY+12262, f, aY+741)
	a = m.M
	I = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == I {
		u = I
		goto f
	}
	v = aZ
	w = I
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		u = w
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		u = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = w
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		t = u
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		t = u
		goto d
	}
	a6 = u
	goto g
z:
	K = l2
	goto A
k:
	if l2 < 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
E:
	Q = l2
	goto F
G:
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 12525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+98279, b)
	a = m.M
	goto b
K:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		f = 419
		goto a
	}
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[281])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ae == 0 {
		goto N
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, p)
	a = m.M
	af = bp
O:
	ag = 0
	if ag <= af {
		goto P
	}
	h = p
	l = 419
	n = ag
c:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if n == 0 {
		f = l
		goto a
	}
	B = l
	C = n
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		f = B
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = B
	goto a
N:
	bq = m.Env.PyObject_SetAttr(m, c, ad, p)
	a = m.M
	af = bq
	goto O
o:
	f = 422
	goto a
P:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	br = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[282])))
	bs = m.Env.PyDict_Pop(m, d, aj, b+64)
	a = m.M
	if bs == 0 {
		bt = m.G54
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		m.Env.PyErr_SetObject(m, bu, aj)
		a = m.M
		f = 420
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		f = 420
		goto a
	}
	bv = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[283])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if al == 0 {
		goto R
	}
	bx = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, q)
	a = m.M
	am = bx
S:
	an = 0
	if an <= am {
		goto T
	}
	h = q
	l = 420
	n = an
	goto c
R:
	by = m.Env.PyObject_SetAttr(m, c, ak, q)
	a = m.M
	am = by
	goto S
T:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bz = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[284])))
	bA = m.Env.PyDict_Pop(m, d, aq, b+64)
	a = m.M
	if bA == 0 {
		bB = m.G54
		bC = *(*int32)(unsafe.Add(a, uint32(bB)))
		m.Env.PyErr_SetObject(m, bC, aq)
		a = m.M
		f = 421
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		f = 421
		goto a
	}
	bD = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[285])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if as == 0 {
		goto U
	}
	bF = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, r)
	a = m.M
	at = bF
V:
	au = 0
	if au <= at {
		goto W
	}
	h = r
	l = 421
	n = au
	goto c
U:
	bG = m.Env.PyObject_SetAttr(m, c, ar, r)
	a = m.M
	at = bG
	goto V
W:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		bH = m.G1
		bI = m.G6
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		m.Env.PyErr_SetString(m, bJ, bH+46286)
		a = m.M
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = b + 68
	az = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[286])))
	G = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[287])))
	if G != bK {
		goto Y
	}
	aA = 24
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(z+aA)))
	if aB == 0 {
		goto s
	}
	bN = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ay, -2147483646, 0)
	a = m.M
	k = bN
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if k == 0 {
		goto o
	}
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[288])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aF == 0 {
		goto ab
	}
	bR = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, k, aE)
	a = m.M
	e = bR
ac:
	if e != 0 {
		goto ad
	}
	h = k
	l = 422
	n = 0
	goto c
s:
	bO = m.Env.PyObject_VectorcallDict(m, z, ay, int32(-2147483646), int32(0))
	a = m.M
	k = bO
	goto aa
Y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if bL&8 == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aA = bM
	goto Z
ab:
	bS = m.Env.PyObject_GetAttr(m, k, aE)
	a = m.M
	e = bS
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, d)
	a = m.M
	if g == 0 {
		B = 422
		C = e
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if aI == 0 {
		goto ae
	}
	H = 422
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+15237)
	a = m.M
	if bV != 0 {
		h = g
		l = H
		n = e
		goto c
	}
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, e, i, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		A = aJ
		goto v
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		h = g
		l = H
		n = e
		goto c
	}
	bX = m.G1
	bY = m.G12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+46857)
	a = m.M
	h = g
	l = H
	n = e
	goto c
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		v = c
		w = aR
		goto l
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	v = c
	w = aT
	goto l
ae:
	aK = m.Env.PyObject_Call(m, e, i, g)
	a = m.M
	if aK != 0 {
		A = aK
		goto v
	}
	h = g
	l = 422
	n = e
	goto c
}
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, U, a8, u, V, F, W, G, X, H, a9, ba, I, Y, J int32
	var Z, v, bb, bc, bd, K, be, bf, aa, L, N, ab, bg, ac, ad, O int32
	var l, n, bh, bi, bj, bk, ae, d, e, P, bl, af, bm, ag, bn, bo int32
	var o, ah, ai, bp, f, aj, bq, br, ak, bs, al, bt, bu, am, an, ao int32
	var q, bv, Q, g, bw, ap, R, aq, S, ar, bx, h, i, j, by, as int32
	var bz, at, bA, bB, c, bC, bD, au, w, av, bE, bF, bG, aw, x, ax int32
	var ay, bH, bI, bJ, bK, T, az, bL, bM, bN, r, aA, aB, aC, aD, aE int32
	var y, z, aF, aG, k, A, aH, aI, B, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, a0, a1, s, C, bO int32
	var bP, bQ, D, a2, a3, E, a4, a5, a6, t int32
	var bR int64
	_, _ = bd, bQ
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto p
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 50873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+98279, b)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a6 = m.G1
	Fn9771(m, a6+50851, 233, a6+2156)
	a = m.M
	t = 0
g:
	m.G0 = b + 96
	return t
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 50873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, C+98279, b+32)
	a = m.M
	goto e
C:
	s = l + 2
	goto c
D:
	s = l + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bl = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[291])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ag == P {
		goto E
	}
	bn = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	o = bn
F:
	if o != 0 {
		goto G
	}
	k = 240
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	aL = m.G1
	Fn9771(m, aL+50851, k, aL+2156)
	a = m.M
	p = 0
r:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if d == 0 {
		t = p
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		t = p
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		t = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = p
	goto g
t:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto H
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
I:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if bg == 0 {
		s = L
		goto c
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto I
	}
	O = ac
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	l = O
	n = b + 72 + O<<2
J:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if bh == 0 {
		s = l
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bi != 0 {
		goto K
	}
	s = l + 1
	goto c
z:
	K = 0
	be = m.G1
	bf = Fn9873(m, l3, V, b+56, K, b+72, l2, u, be+50873, K)
	a = m.M
	if bf < K {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto h
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	a9 = m.G1
	ba = Fn9873(m, l3, V, b+56, H, b+72, l2, u, a9+50873, H)
	a = m.M
	if ba < H {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bk == 0 {
		goto D
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto h
E:
	bo = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	o = bo
	goto F
b:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		p = aV
		goto r
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	p = aX
	goto r
u:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if j == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto b
	}
	aU = i
	goto u
G:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bp = m.G5
	if o != bp {
		goto P
	}
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto Q
	}
	k = 241
	goto a
x:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		k = y
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
	goto a
P:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Q = bv
R:
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g == 0 {
		goto S
	}
	bw = m.G5
	if g != bw {
		goto T
	}
S:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ap != 0 {
		Q = ap
		goto R
	}
	R = 0
	h = R
	i = R
	j = R
U:
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[291])))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto V
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	c = bA
W:
	if c == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G20
	if bC != bD {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au <= w {
		goto y
	}
	if w <= au>>1 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bE+w<<2))) = d
	goto d
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	br = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[291])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if al == 0 {
		goto aa
	}
	bt = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, ak, f)
	a = m.M
	am = bt
ab:
	if 0 <= am {
		goto ac
	}
	y = 241
	z = f
	goto x
aa:
	bu = m.Env.PyObject_SetAttr(m, e, ak, f)
	a = m.M
	am = bu
	goto ab
ac:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao == 0 {
		aU = f
		goto u
	}
	goto b
T:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
ad:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ae:
	bx = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	h = g
	i = bx
	j = S
	goto U
V:
	bB = m.Env.PyObject_GetAttr(m, e, as)
	a = m.M
	c = bB
	goto W
n:
	Fn9747(m, c)
	a = m.M
	bI = m.G4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn9892(m, q, bJ)
	a = m.M
	if bK != 0 {
		goto af
	}
	Fn9893(m, q, j, h, i)
	a = m.M
	k = 244
	goto a
y:
	bH = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bH {
		goto d
	}
	goto n
X:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aw = 0
	x = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), aw)
	a = m.M
	if x == aw {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
af:
	T = m.G1
	Fn9771(m, T+50851, 244, T+2156)
	a = m.M
	Fn9884(m, q, b+92, b+88, b+84)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	bL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	r = Fn9763(m, bN, b+60, -2147483647)
	a = m.M
	if r == az {
		goto o
	}
	aA = 0
	Fn9806(m, r, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9893(m, q, j, h, i)
	a = m.M
	aE = 246
	if aD == 0 {
		k = aE
		goto a
	}
	y = aE
	z = aD
	goto x
}
func Fn9953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, ba, b, bb, F, G, S, H, bc, bd, i, w, be, bf, bg, x int32
	var T, d, bh, bi, U, q, V, W, bj, bk, y, j, X, Y, z, bl int32
	var bm, bn, Z, aa, ab, A, bo, bp, ac, ad, ae, af, bq, I, br, s int32
	var ag, ah, bs, bt, bu, ai, aj, g, bv, bw, J, K, ak, al, am, an int32
	var t, ao, r, ap, k, aq, ar, as, at, au, L, N, f, B, av, aw int32
	var O, bx, by, c, ax, P, ay, az, aA, aB, aC, bz, bA, e, aD, aE int32
	var bB, aF, aG, bC, bD, bE, bF, bG, aH, u, aI, aJ, bH, Q, aK, bI int32
	var bJ, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, C, D int32
	var aY, aZ, l, n, a0, a1, o, p, a2, a3, a4, a5, a6, a7, h, E int32
	var a8, a9, v int32
	var bK int64
	var bL float64
	_, _ = bg, bn
	R = 0
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bb = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == R {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 62816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, z+98279, b)
	a = m.M
b:
	aZ = m.G1
	Fn9771(m, aZ+62794, 608, aZ+2156)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		v = h
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		v = h
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		v = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = h
	goto d
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if p == 0 {
		h = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		h = o
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	goto c
p:
	o = 0
	p = a1
	goto e
a:
	a0 = m.G1
	Fn9771(m, a0+62794, n, a0+2156)
	a = m.M
	a1 = l
	goto p
i:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G43
	if bv == bw {
		goto D
	}
	t = g
	ao = U
	r = 0
	ap = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	k = Fn9763(m, t, ao, ap)
	a = m.M
	if r == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	au = 626
	L = 0
	if k == L {
		l = L
		n = au
		goto a
	}
	N = 0
	f = Fn9887(m, k, N, N)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == N {
		goto F
	}
	if 1073741823 < B {
		goto r
	}
	av = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
G:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		az = P
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto k
	}
	az = ay
H:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if c == 0 {
		l = O
		n = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
I:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e != 0 {
		goto J
	}
	l = c
	n = 628
	goto a
K:
	aj = m.G1
	Fn9771(m, aj+62794, 621, aj+2156)
	a = m.M
	h = 0
	goto c
L:
	if j != q {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
N:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483647), A)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if ac != 0 {
		o = ac
		p = A
		goto e
	}
	l = A
	n = 625
	goto a
O:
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
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[295])))
	U = b + 68
	q = Fn9763(m, bi, U, -2147483648)
	a = m.M
	if q == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	y = 0
	j = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), y)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if j != 0 {
		goto L
	}
	l = y
	n = 622
	goto a
m:
	if l2 != 1 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	d = x
	goto l
n:
	H = 0
	bc = m.G1
	bd = Fn9873(m, l3, l1+l2<<2, b+64, H, b+60, l2, F, bc+62816, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd < H {
		goto O
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 62816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+98279, b+32)
	a = m.M
	goto b
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
M:
	af = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[298])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[299])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bq, I, br)
	a = m.M
	if s == 0 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		g = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	g = s
	goto i
S:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	bs = m.G11
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ah, bt)
	a = m.M
	if bu != 0 {
		goto T
	}
	l = y
	n = 626
	goto a
v:
	ai = Fn9774(m, I)
	a = m.M
	if ai != 0 {
		g = ai
		goto i
	}
	l = y
	n = 626
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
D:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	t = J
	ao = b + 64
	r = K
	ap = 2
	goto E
x:
	o = c
	p = c
	goto e
f:
	aY = m.G1
	Fn9771(m, aY+62794, C, aY+2156)
	a = m.M
	a1 = D
	goto p
y:
	C = aW
	D = aX
	goto f
z:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aW = aT
	aX = aV
	goto y
F:
	if B <= 1073741823 {
		goto W
	}
	C = 626
	D = L
	goto f
J:
	bB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[304])))
	if e != aF {
		goto X
	}
	u = 0
g:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if u == 0 {
		goto Y
	}
	bH = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[305])))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		aL = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[305])))
	aL = bJ
Z:
	o = aL
	p = c
	goto e
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN <= 1073741823 {
		goto ab
	}
	aW = 628
	aX = c
	goto y
X:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G36
	if aG != bC {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD&-6 == 8 {
		goto ad
	}
	u = 1
	goto g
ac:
	bF = m.G35
	if aG != bF {
		goto ae
	}
	bL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	u = base.F64_ne(bL, float64(1))
	goto g
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.B2i32(bE != 1)
	goto g
ae:
	bG = m.Env.PyObject_RichCompare(m, e, aF, int32(3))
	a = m.M
	aH = Fn9896(m, bG)
	a = m.M
	if aH < 0 {
		goto aa
	}
	u = aH
	goto g
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
	goto x
ab:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = 628
	if aO == 0 {
		aT = aP
		aU = e
		aV = c
		goto z
	}
	C = aP
	D = c
	goto f
W:
	aQ = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	aR = 0
	aS = 626
	if aQ != 0 {
		C = aS
		D = aR
		goto f
	}
	aT = aS
	aU = k
	aV = aR
	goto z
}
