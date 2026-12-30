//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p109"
	"unsafe"
)

func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bg, b, Y, F, G, Z, H, aa, I, ab, bh, bi, ac, bj, ad int32
	var bk, ae, t, bl, J, bm, u, af, K, L, ag, N, ah, bn, ai, bo int32
	var aj, i, bp, ak, al, bq, br, bs, j, am, bt, bu, bv, O, bw, k int32
	var an, bx, ao, ap, by, bz, bA, P, bB, Q, l, aq, bC, bD, ar, bE int32
	var R, bF, n, as, at, bG, bH, bI, au, e, bJ, bK, S, T, av, aw int32
	var ax, ay, g, o, az, aA, aB, v, aC, aD, aE, aF, aG, aH, aI, bL int32
	var U, bM, p, aJ, aK, bN, bO, bP, aL, d, bQ, aM, bR, aN, bS, bT int32
	var f, w, aO, bU, bV, V, W, aP, aQ, aR, aS, q, aT, h, aU, aV int32
	var aW, aX, aY, aZ, X, a0, c, a1, r, x, a2, a3, y, a4, a5, z int32
	var a6, a7, a8, A, bW, bX, bY, B, a9, ba, C, bb, bc, D, bd, be int32
	var bf, s int32
	var bZ, b0 int64
	_, _, _ = bp, bs, bY
	E = 0
	bg = m.G0
	b = bg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	if l3 == E {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto f
	}
	if F == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61881
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ak = i + 6718
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto J
	}
	al = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, i+124398, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bf = m.G1
	Fn433(m, bf+61842, 396, bf+2336)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 61881
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, A+124398, b+32)
	a = m.M
	goto f
b:
	am = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if k == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if an < 1073741824 {
		goto M
	}
	bx = m.G5
	if k == bx {
		goto i
	}
c:
	aI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, U, bM)
	a = m.M
	if p == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		d = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
	d = p
s:
	bQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aN == 0 {
		goto O
	}
	bS = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, aM)
	a = m.M
	f = bS
P:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto t
	}
	aO = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G12
	if bU == bV {
		goto R
	}
	q = f
	aT = b + 80 | 4
	h = 0
	aU = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aV = Fn443(m, q, aT, aU)
	a = m.M
	if h == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aV != 0 {
		r = aV
		goto T
	}
	c = 410
a:
	a1 = m.G1
	Fn433(m, a1+61842, c, a1+2336)
	a = m.M
	r = 0
T:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		s = r
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		s = r
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		s = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto e
n:
	switch l2 + -2 {
	case 0:
		K = E
		goto v
	case 1:
		goto U
	default:
		goto G
	}
o:
	bh = m.G1
	bi = Fn537(m, l3, l1+l2<<2, b+80, b+64, l2, F, bh+61881)
	a = m.M
	if bi < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		t = ac
		goto V
	}
	bj = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ad {
		goto W
	}
	bk = m.G18
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad + 1
W:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	t = ae
V:
	if 1 < uint32(l2) {
		j = t
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bl == 0 {
		a8 = l2
		goto r
	}
	J = l2 + 1
	if J == 2 {
		j = t
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+64+J<<2)))
	if bm == 0 {
		a8 = J
		goto r
	}
	j = t
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto p
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto q
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if K != 0 {
		j = K
		goto b
	}
	bn = m.G18
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ai {
		goto ac
	}
	bo = m.G18
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai + 1
ac:
	aj = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	j = aj
	goto b
U:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	K = u
	goto v
H:
	ak = i + 7192
	goto I
J:
	al = 2
	goto K
i:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if n == 0 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		e = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	e = n
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = m.G12
	if bJ == bK {
		goto af
	}
	g = 0
	o = e
	az = b + 84
	aA = -2147483648
ag:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	v = Fn443(m, o, az, aA)
	a = m.M
	if g == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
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
	if v != 0 {
		goto ah
	}
	c = 409
	goto a
y:
	if 1073741823 < Q {
		goto z
	}
	aq = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bC = m.G5
	if l == bC {
		goto i
	}
	goto c
L:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto A
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto ai
	}
	c = 408
	goto a
M:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	Q = ao
	l = k
	goto y
A:
	P = Fn450(m, O)
	a = m.M
	if P != 0 {
		goto aj
	}
	c = 408
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bB
	l = P
	goto y
z:
	bD = m.G5
	if l != bD {
		goto c
	}
	goto i
ae:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto B
	}
	bG = m.G22
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI != 0 {
		goto ak
	}
	c = 409
	goto a
B:
	au = Fn450(m, R)
	a = m.M
	if au != 0 {
		e = au
		goto w
	}
	c = 409
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
al:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
am:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	g = T
	o = S
	az = b + 80
	aA = 1
	goto ag
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
N:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto D
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aK, bO)
	a = m.M
	if bP != 0 {
		goto an
	}
	c = 410
	goto a
D:
	aL = Fn450(m, U)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	c = 410
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
O:
	bT = m.Env.PyObject_GetAttr(m, d, aM)
	a = m.M
	f = bT
	goto P
Q:
	X = 410
	if 1073741823 < w {
		c = X
		goto a
	}
	a0 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = X
	goto a
R:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ + 1
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	q = V
	aT = b + 80
	h = W
	aU = 4
	goto S
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, c, j, o, N, p, O, aN, aO, q, P, r, s, t int32
	var Q, R, u, v, S, aP, T, U, aQ, aR, w, V, x, W, aS, X int32
	var aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4, aa, a5 int32
	var a6, a7, a8, ab, a9, ba, bb, bc, ac, bd, be, bf, bg, ad, bh, bi int32
	var bj, bk, ae, bl, bm, bn, bo, af, bp, bq, br, bs, ag, bt, bu, bv int32
	var bw, ah, bx, by, ai, aj, y, z, bz, ak, al, A, d, e, bA, bB int32
	var bC, bD, am, B, an, ao, C, ap, bE, aq, bF, bG, bH, f, bI, ar int32
	var as, bJ, at, bK, bL, au, D, bM, bN, av, g, bO, aw, ax, ay, bP int32
	var bQ, bR, bS, bT, E, bU, bV, az, bW, bX, F, bY, bZ, aA, b0, b1 int32
	var G, b2, b3, aB, b4, b5, H, b6, b7, aC, b8, b9, I, ca, cb, cc int32
	var cd, aD, ce, J, k, aE, aF, cf, aG, h, l, cg, ch, ci, K, n int32
	var aH, aI, aJ, aK, aL int32
	var i, cj, ck, cl, cm, cn, co int64
	_, _, _ = bO, bR, ci
	L = 0
	aM = m.G0
	b = aM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	c = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == L {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10630
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	aw = g + 6718
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto q
	}
	ax = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto s
	}
	ay = g + 27538
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, g+124398, b)
	a = m.M
b:
	K = 0
u:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if n == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aJ = K + 4
	if aJ != 44 {
		K = aJ
		goto u
	}
	aK = m.G1
	Fn1382(m, aK+10594, 182, aK+4195)
	a = m.M
	aL = 0
v:
	m.G0 = b + 160
	return aL
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+124398, b+32)
	a = m.M
	goto b
w:
	h = d + 2
	goto a
x:
	h = d + 3
	goto a
c:
	cd = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aD {
		goto y
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD + 1
y:
	J = 0
z:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if k == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	cf = m.G5
	aG = J + 4
	if aG != 44 {
		J = aG
		goto z
	}
	aL = cf
	goto v
i:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if 1073741823 < E {
		goto A
	}
	bV = m.G5
	az = E + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	F = az
B:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	if 1073741823 < F {
		goto C
	}
	bZ = m.G5
	aA = F + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	G = aA
D:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if 1073741823 < G {
		goto E
	}
	b3 = m.G5
	aB = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aB
	H = aB
F:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	if 1073741823 < H {
		goto G
	}
	b7 = m.G5
	aC = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	I = aC
H:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	if 1073741823 < I {
		goto I
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = I + 1
I:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	goto c
j:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto i
f:
	switch l2 + -1 {
	case 0:
		ao = 1
		goto k
	case 1:
		goto J
	default:
		goto n
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&4 == 0 {
		goto K
	}
	q = l2 << 2
	P = l1 + q
	r = b + 64 + q
	s = 0
L:
	t = s << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto M
	}
	u = b + 112 + q
	v = r + 4
	S = R
N:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == Q {
		goto O
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aQ = m.G1
	aR = Fn1429(m, Q, b+64, r, b+156, aQ+10630)
	a = m.M
	switch aR + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto P
	}
l:
	X = s + 1
	if X != j {
		s = X
		goto L
	}
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		goto R
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
S:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ != 0 {
		goto T
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto U
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
U:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 != 0 {
		goto V
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto W
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
W:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a7 != 0 {
		goto X
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
Y:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
X:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bb != 0 {
		goto Z
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
aa:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf != 0 {
		goto ab
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ac
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ac:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		goto ad
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ae
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ae:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto af
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto ag
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
ag:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 0 {
		goto ah
	}
	bs = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ag {
		goto ai
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag + 1
ai:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bv != 0 {
		goto aj
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto ak
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
ak:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
aj:
	if 0 < l2 {
		goto c
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		A = l2
		goto al
	}
	aj = ai
	y = l2
	z = b + 112 + l2<<2
am:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		h = y
		goto a
	}
	ak = y + 1
	al = aj + -1
	if al != 0 {
		aj = al
		y = ak
		z = z + 4
		goto am
	}
	A = ak
al:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = A
	e = b + 112 + A<<2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 0 {
		goto ao
	}
	h = d + 1
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	goto h
K:
	aT = m.G1
	aU = Fn1430(m, l3, b+64, b+112, l2, j, aT+10630, 1)
	a = m.M
	if aU < 0 {
		goto b
	}
	goto Q
P:
	x = *(*int32)(unsafe.Add(a, uint32(P+t)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aS<<2))) = x
	goto l
O:
	w = *(*int32)(unsafe.Add(a, uint32(P+t)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
as:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto l
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bD == 0 {
		goto x
	}
	am = d + 4
	if am != 1 {
		d = am
		e = e + 16
		goto an
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if ao == 0 {
		goto au
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto av
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
av:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
au:
	bH = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f < 1073741824 {
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
ax:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bJ
ay:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	if 1073741823 < D {
		goto j
	}
	bN = m.G5
	av = D + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	E = av
	goto i
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	ao = 0
	goto k
aA:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	if f < 1073741822 {
		goto aB
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	goto j
aw:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if f != 1073741823 {
		goto aA
	}
	goto ax
aB:
	bL = m.G5
	au = f + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = au
	D = au
	goto ay
o:
	aw = g + 7192
	goto p
q:
	ax = 1
	goto r
s:
	ay = g + 124857
	goto t
A:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto B
C:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto D
E:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto F
G:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto H
}
func Fn1440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aM, b, c, j, o, N, p, O, aN, aO, q, P, r, s, t int32
	var Q, R, u, v, S, aP, T, U, aQ, aR, w, V, x, W, aS, X int32
	var aT, aU, aV, aW, Y, aX, aY, aZ, a0, Z, a1, a2, a3, a4, aa, a5 int32
	var a6, a7, a8, ab, a9, ba, bb, bc, ac, bd, be, bf, bg, ad, bh, bi int32
	var bj, bk, ae, bl, bm, bn, bo, af, bp, bq, br, bs, ag, bt, bu, bv int32
	var bw, ah, bx, by, ai, aj, y, z, bz, ak, al, A, d, e, bA, bB int32
	var bC, bD, am, B, an, ao, C, ap, bE, aq, bF, bG, bH, f, bI, ar int32
	var as, bJ, at, bK, bL, au, D, bM, bN, av, g, bO, aw, ax, ay, bP int32
	var bQ, bR, bS, bT, E, bU, bV, az, bW, bX, F, bY, bZ, aA, b0, b1 int32
	var G, b2, b3, aB, b4, b5, H, b6, b7, aC, b8, b9, I, ca, cb, cc int32
	var cd, aD, ce, J, k, aE, aF, cf, aG, h, l, cg, ch, ci, K, n int32
	var aH, aI, aJ, aK, aL int32
	var i, cj, ck, cl, cm, cn, co int64
	_, _, _ = bO, bR, ci
	L = 0
	aM = m.G0
	b = aM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	c = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == L {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10630
	bO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	aw = g + 6718
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto q
	}
	ax = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto s
	}
	ay = g + 27538
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, g+124398, b)
	a = m.M
b:
	K = 0
u:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if n == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	aJ = K + 4
	if aJ != 44 {
		K = aJ
		goto u
	}
	aK = m.G1
	Fn1382(m, aK+10549, 248, aK+4195)
	a = m.M
	aL = 0
v:
	m.G0 = b + 160
	return aL
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+124398, b+32)
	a = m.M
	goto b
w:
	h = d + 2
	goto a
x:
	h = d + 3
	goto a
c:
	cd = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aD {
		goto y
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD + 1
y:
	J = 0
z:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if k == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	cf = m.G5
	aG = J + 4
	if aG != 44 {
		J = aG
		goto z
	}
	aL = cf
	goto v
i:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if 1073741823 < E {
		goto A
	}
	bV = m.G5
	az = E + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	F = az
B:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	if 1073741823 < F {
		goto C
	}
	bZ = m.G5
	aA = F + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	G = aA
D:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	if 1073741823 < G {
		goto E
	}
	b3 = m.G5
	aB = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aB
	H = aB
F:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	if 1073741823 < H {
		goto G
	}
	b7 = m.G5
	aC = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	I = aC
H:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	if 1073741823 < I {
		goto I
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = I + 1
I:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	goto c
j:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto i
f:
	switch l2 + -1 {
	case 0:
		ao = 1
		goto k
	case 1:
		goto J
	default:
		goto n
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&4 == 0 {
		goto K
	}
	q = l2 << 2
	P = l1 + q
	r = b + 64 + q
	s = 0
L:
	t = s << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto M
	}
	u = b + 112 + q
	v = r + 4
	S = R
N:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if aP == Q {
		goto O
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aQ = m.G1
	aR = Fn1429(m, Q, b+64, r, b+156, aQ+10630)
	a = m.M
	switch aR + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto P
	}
l:
	X = s + 1
	if X != j {
		s = X
		goto L
	}
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		goto R
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
S:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ != 0 {
		goto T
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto U
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
U:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 != 0 {
		goto V
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto W
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
W:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a7 != 0 {
		goto X
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
Y:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
X:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bb != 0 {
		goto Z
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
aa:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf != 0 {
		goto ab
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ac
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ac:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		goto ad
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ae
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ae:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn != 0 {
		goto af
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto ag
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
ag:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
af:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 0 {
		goto ah
	}
	bs = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ag {
		goto ai
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag + 1
ai:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bv != 0 {
		goto aj
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto ak
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
ak:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
aj:
	if 0 < l2 {
		goto c
	}
	ai = (1 - l2) & 3
	if ai == 0 {
		A = l2
		goto al
	}
	aj = ai
	y = l2
	z = b + 112 + l2<<2
am:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if bz == 0 {
		h = y
		goto a
	}
	ak = y + 1
	al = aj + -1
	if al != 0 {
		aj = al
		y = ak
		z = z + 4
		goto am
	}
	A = ak
al:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = A
	e = b + 112 + A<<2
an:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = d
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 0 {
		goto ao
	}
	h = d + 1
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	goto h
K:
	aT = m.G1
	aU = Fn1430(m, l3, b+64, b+112, l2, j, aT+10630, 1)
	a = m.M
	if aU < 0 {
		goto b
	}
	goto Q
P:
	x = *(*int32)(unsafe.Add(a, uint32(P+t)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aS<<2))) = x
	goto l
O:
	w = *(*int32)(unsafe.Add(a, uint32(P+t)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
as:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto l
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bD == 0 {
		goto x
	}
	am = d + 4
	if am != 1 {
		d = am
		e = e + 16
		goto an
	}
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	if ao == 0 {
		goto au
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto av
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
av:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
au:
	bH = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f < 1073741824 {
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
ax:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bJ
ay:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	if 1073741823 < D {
		goto j
	}
	bN = m.G5
	av = D + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	E = av
	goto i
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	ao = 0
	goto k
aA:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	if f < 1073741822 {
		goto aB
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	goto j
aw:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if f != 1073741823 {
		goto aA
	}
	goto ax
aB:
	bL = m.G5
	au = f + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = au
	D = au
	goto ay
o:
	aw = g + 7192
	goto p
q:
	ax = 1
	goto r
s:
	ay = g + 124857
	goto t
A:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto B
C:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto D
E:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto F
G:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto H
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto t
	case 5:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 6718
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+124398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn1486(m, bh+40606, 331, bh+4243)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+124398, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn1533(m, ah, b+64, G, b+124, bn+40644)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn1534(m, l3, b+64, b+96, l2, k, bq+40644, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[16])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[16])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7192
	goto C
D:
	a4 = 2
	goto E
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto t
	case 5:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66285
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 6718
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+124398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn1486(m, bh+66247, 517, bh+4243)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 66285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+124398, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn1533(m, ah, b+64, G, b+124, bn+66285)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn1534(m, l3, b+64, b+96, l2, k, bq+66285, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[16])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[16])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7192
	goto C
D:
	a4 = 2
	goto E
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, j, bj, k, A, ab, B, ac, C, ad, D, ae, E, af, bk int32
	var bl, F, ag, G, H, I, ah, ai, J, K, aj, bm, ak, al, bn, bo int32
	var L, am, N, an, bp, ao, bq, br, ap, bs, aq, bt, ar, l, bu, bv int32
	var O, as, bw, bx, P, at, by, bz, au, bA, bB, av, Q, aw, R, bC int32
	var ax, ay, S, c, d, bD, bE, bF, bG, az, f, T, aA, aB, U, aC int32
	var aD, aE, n, aF, aG, V, aH, W, aI, X, aJ, bH, aK, bI, aL, aM int32
	var bJ, Y, aN, bK, Z, aO, bL, aP, bM, bN, e, bO, aQ, bP, o, aR int32
	var aS, p, aT, aU, aV, aW, q, aX, aY, r, aZ, a0, bQ, s, a1, bR int32
	var a2, bS, bT, g, bU, a3, a4, bV, bW, bX, h, t, bY, bZ, b0, u int32
	var a5, a6, v, a7, a8, w, a9, ba, x, bb, bc, y, bd, be, z, bf int32
	var bg, bh, i int32
	var aa, b1, b2, b3 int64
	_, _, _ = bU, bX, b0
	bi = m.G0
	b = bi - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto t
	case 5:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40265
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto B
	}
	a3 = g + 6718
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto D
	}
	a4 = 5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, g+124398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bh = m.G1
	Fn1486(m, bh+40227, 540, bh+4243)
	a = m.M
	i = 0
d:
	m.G0 = b + 128
	return i
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, t+124398, b+32)
	a = m.M
	goto b
F:
	h = c + 2
	goto a
G:
	h = c + 3
	goto a
e:
	bO = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aQ {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aQ + 1
H:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bQ = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		i = bQ
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = m.G5
	if 1073741823 < a1 {
		i = bR
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	bS = m.G5
	if a2 != 0 {
		i = bS
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = m.G5
	i = bT
	goto d
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aG = f
		V = 0
		aH = f
		goto v
	case 1:
		aD = f
		aE = f
		goto w
	case 2:
		aB = f
		goto x
	case 3:
		goto I
	default:
		goto A
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&4 == 0 {
		goto J
	}
	F = l2 << 2
	ag = l1 + F
	G = b + 64 + F
	H = 0
K:
	I = H << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+I)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 0 {
		goto L
	}
	J = G + 4
	K = b + 96 + F
	aj = ai
M:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm == ah {
		goto N
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al != 0 {
		J = J + ak
		K = K + ak
		aj = al
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bn = m.G1
	bo = Fn1533(m, ah, b+64, G, b+124, bn+40265)
	a = m.M
	switch bo + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto O
	}
y:
	ao = H + 1
	if ao != k {
		H = ao
		goto K
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		l = ap
		goto Q
	}
	bs = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aq {
		goto R
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	l = ar
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bu != 0 {
		goto S
	}
	bv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw != 0 {
		goto U
	}
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
U:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		goto W
	}
	bz = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < au {
		goto X
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = au + 1
X:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
W:
	if 1 < l2 {
		e = l
		goto e
	}
	av = (2 - l2) & 3
	if av == 0 {
		S = l2
		goto Y
	}
	Q = l2
	aw = av
	R = b + 96 + l2<<2
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if bC == 0 {
		h = Q
		goto a
	}
	ax = Q + 1
	ay = aw + -1
	if ay != 0 {
		Q = ax
		aw = ay
		R = R + 4
		goto Z
	}
	S = ax
Y:
	if uint32(l2+1) < 3 {
		e = l
		goto e
	}
	c = S
	d = b + 96 + S<<2
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD == 0 {
		h = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bE != 0 {
		goto ab
	}
	h = c + 1
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto q
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto r
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto s
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto t
J:
	bq = m.G1
	br = Fn1534(m, l3, b+64, b+96, l2, k, bq+40265, 1)
	a = m.M
	if br < 0 {
		goto b
	}
	goto P
O:
	N = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bp<<2))) = N
	goto y
N:
	L = *(*int32)(unsafe.Add(a, uint32(ag+I)))
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	goto y
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bG == 0 {
		goto G
	}
	az = c + 4
	if az != 2 {
		c = az
		d = d + 16
		goto aa
	}
	e = l
	goto e
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		aM = V
		goto al
	}
	bH = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aK {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK + 1
am:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = aL
al:
	if aG == 0 {
		goto an
	}
	bJ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[16])))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
an:
	if aH == 0 {
		goto ap
	}
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[16])))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
ap:
	bL = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aP {
		goto ar
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aP + 1
ar:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	e = aM
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	aG = aD
	V = n
	aH = aE
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aD = 0
	aE = aB
	goto w
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	aB = 0
	goto x
B:
	a3 = g + 7192
	goto C
D:
	a4 = 2
	goto E
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1610(m, bn+87987, 214, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124398, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51173)
	a = m.M
a:
	a1 = m.G1
	Fn1610(m, a1+87987, 222, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+93776)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[20])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[20])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7192
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[23])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[24])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1610(m, bn+90494, 392, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124398, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51173)
	a = m.M
a:
	a1 = m.G1
	Fn1610(m, a1+90494, 399, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+93776)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[20])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[20])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7192
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[23])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[24])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, p, ak, q, al, bt, r, am, s, an, bu, ao, bv, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, x, ay, Y, bz, y, az, Z, bA, aA, bB int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1610(m, bn+92100, 463, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124398, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51173)
	a = m.M
a:
	a1 = m.G1
	Fn1610(m, a1+92100, 470, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+93776)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		q = aj
		goto M
	}
	bs = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[20])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	q = p
M:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		s = al
		goto O
	}
	bt = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	s = r
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		t = an
		goto Q
	}
	bu = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ao {
		goto R
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao + 1
R:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	t = ap
Q:
	if 1 < uint32(l2) {
		j = s
		k = t
		d = q
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = s
		k = t
		d = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = s
	k = t
	d = q
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[20])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	Y = x
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bz = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[20])))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	Z = y
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bA = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aA {
		goto ad
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aA + 1
ad:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	j = Z
	k = aB
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7192
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[28])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[24])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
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
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+124398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn1610(m, bn+92998, 530, bn+1428)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27538
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+124398, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+51173)
	a = m.M
a:
	a1 = m.G1
	Fn1610(m, a1+92998, 537, a1+1428)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+93776)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[20])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[20])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7192
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[23])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[24])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ad, bk, E, ae, P, af, Q, ag, bl, bm, R, ah, S, ai int32
	var F, bn, bo, bp, bq, br, aj, T, U, ak, bs, al, am, V, y, z int32
	var bt, bu, bv, bw, an, ao, h, c, bx, W, by, A, ap, aq, bz, bA int32
	var bB, ar, s, as, at, au, av, aw, ax, X, bC, ay, bD, az, bE, bF int32
	var i, G, H, bG, aA, bH, aB, bI, bJ, t, d, aC, aD, aE, aF, bK int32
	var bL, bM, bN, aG, aH, aI, u, aJ, bO, aK, bP, aL, bQ, bR, j, I int32
	var bS, aM, bT, aN, bU, bV, v, aO, e, aP, aQ, aR, aS, bW, bX, bY int32
	var bZ, aT, aU, aV, w, aW, b0, aX, b1, aY, b2, b3, k, Y, b4, aZ int32
	var b5, a0, b6, b7, x, l, a1, a2, a3, a4, B, J, Z, aa, ab, a5 int32
	var a6, a7, n, o, p, q, a8, ac, a9, f, g, ba, bb, r, K, bc int32
	var bd, C, L, b8, b9, ca, N, be, bf, O, bg, bh, bi, D int32
	var cb int64
	_, _ = bp, ca
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	cb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto m
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto n
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, F+124398, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bi = m.G1
	Fn1761(m, bi+100474, 42, bi+3053)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27538
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+124398, b+32)
	a = m.M
	goto d
F:
	C = y + 2
	goto c
G:
	C = y + 3
	goto c
g:
	ao = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	W = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	by = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bx, W, by)
	a = m.M
	if A == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		s = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
	s = A
o:
	as = m.Env.PyObject_IsInstance(m, h, s)
	a = m.M
	if as != -1 {
		goto I
	}
	a5 = s
	a6 = 44
J:
	a7 = 0
	n = a5
	o = a7
	p = a6
	q = a7
b:
	Fn1749(m, n)
	a = m.M
	Fn1749(m, o)
	a = m.M
	Fn1749(m, q)
	a = m.M
	a8 = m.G1
	Fn1761(m, a8+100474, p, a8+3053)
	a = m.M
	ac = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == ac {
		r = ac
		goto h
	}
	f = ac
	g = a9
a:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		r = f
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		r = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = f
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		D = r
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		D = r
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto f
p:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		C = T
		goto c
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto L
	}
	V = al
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = V
	z = b + 72 + V<<2
M:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if bt == 0 {
		C = y
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bu != 0 {
		goto N
	}
	C = y + 1
	goto c
C:
	bq = m.G1
	br = Fn1801(m, l3, ae, b+56, b+72, l2, E, bq+100700)
	a = m.M
	if br < 0 {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto g
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	bl = m.G1
	bm = Fn1801(m, l3, ae, b+56, b+72, l2, E, bl+100700)
	a = m.M
	if bm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bv == 0 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bw == 0 {
		goto G
	}
	an = y + 4
	if an != 2 {
		y = an
		z = z + 16
		goto M
	}
	goto g
q:
	a5 = 0
	a6 = 44
	goto J
H:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto S
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aq, bA)
	a = m.M
	if bB == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ar = Fn1769(m, W)
	a = m.M
	if ar == 0 {
		goto q
	}
	s = ar
	goto o
I:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if as != 0 {
		goto T
	}
	av = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		X = av
		goto U
	}
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	X = ax
U:
	if c != 0 {
		f = X
		g = c
		goto a
	}
	r = X
	goto h
T:
	bC = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if az == 0 {
		goto V
	}
	bE = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	i = bE
W:
	G = 45
	H = 0
	if i == H {
		Z = G
		goto j
	}
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aB == 0 {
		goto X
	}
	bI = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, h, aA)
	a = m.M
	t = bI
Y:
	if t == 0 {
		aa = i
		ab = G
		goto k
	}
	d = Fn1810(m, i, t)
	a = m.M
	if d == 0 {
		n = i
		o = t
		p = G
		q = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bK = m.G18
	if d == bK {
		goto u
	}
	bL = m.G17
	if d == bL {
		goto u
	}
	bM = m.G5
	if d != bM {
		goto Z
	}
u:
	bN = m.G18
	aI = base.B2i32(d == bN)
aa:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == 0 {
		goto ab
	}
	if 1073741823 < u {
		goto v
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[34])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aL == 0 {
		goto ac
	}
	bQ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	j = bQ
ad:
	I = 46
	if j == 0 {
		Z = I
		goto j
	}
	bS = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[34])))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aN == 0 {
		goto ae
	}
	bU = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	v = bU
af:
	if v != 0 {
		goto ag
	}
	aO = 0
	n = aO
	o = aO
	p = I
	q = j
	goto b
V:
	bF = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	i = bF
	goto W
k:
	n = aa
	o = 0
	p = ab
	q = H
	goto b
j:
	aa = 0
	ab = Z
	goto k
X:
	bJ = m.Env.PyObject_GetAttr(m, h, aA)
	a = m.M
	t = bJ
	goto Y
Z:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aG <= aH {
		aI = aH
		goto aa
	}
	n = aG
	o = 0
	p = G
	q = d
	goto b
l:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = J
	g = c
	goto a
ae:
	bV = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	v = bV
	goto af
ab:
	if 1073741823 < u {
		f = d
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		J = d
		goto l
	}
	f = d
	g = c
	goto a
ac:
	bR = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	j = bR
	goto ad
ag:
	e = Fn1810(m, j, v)
	a = m.M
	if e == 0 {
		n = 0
		o = v
		p = I
		q = j
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bW = m.G18
	if e == bW {
		goto y
	}
	bX = m.G17
	if e == bX {
		goto y
	}
	bY = m.G5
	if e != bY {
		goto ah
	}
y:
	bZ = m.G18
	aV = base.B2i32(e == bZ)
ai:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV == 0 {
		goto aj
	}
	if 1073741823 < w {
		goto z
	}
	aW = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	b0 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aY == 0 {
		goto ak
	}
	b2 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	k = b2
al:
	Y = 47
	if k == 0 {
		Z = Y
		goto j
	}
	b4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[35])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if a0 == 0 {
		goto am
	}
	b6 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	x = b6
an:
	if x == 0 {
		aa = k
		ab = Y
		goto k
	}
	l = Fn1810(m, k, x)
	a = m.M
	if l == 0 {
		n = k
		o = x
		p = Y
		q = H
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		f = l
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	if B == 1073741823 {
		f = l
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		f = l
		g = c
		goto a
	}
	J = l
	goto l
ah:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aT <= aU {
		aV = aU
		goto ai
	}
	n = e
	o = aT
	p = I
	q = 0
	goto b
am:
	b7 = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	x = b7
	goto an
aj:
	if 1073741823 < w {
		f = e
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		f = e
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		J = e
		goto l
	}
	f = e
	g = c
	goto a
ak:
	b3 = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	k = b3
	goto al
}
func Fn3593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, bk, Y, Z, k, t, F, aa, ab, G, bl, bm, ac, ad, ae int32
	var H, I, J, af, ag, K, ah, L, bn, ai, aj, bo, bp, N, ak, O int32
	var al, am, bq, br, n, an, ao, ap, aq, ar, as, at, au, u, av, c int32
	var aw, ax, bs, P, bt, o, ay, v, bu, bv, bw, az, aA, bx, by, bz int32
	var Q, bA, p, R, aB, aC, bB, S, bC, q, aD, aE, bD, bE, bF, aF int32
	var e, bG, aG, bH, aH, bI, bJ, d, w, aI, bK, r, bL, bM, T, bN int32
	var bO, bP, bQ, f, bR, bS, bT, bU, bV, U, aJ, aK, s, aL, aM, bW int32
	var aN, bX, V, bY, x, aO, aP, bZ, b0, b1, aQ, b2, W, b3, y, aR int32
	var aS, b4, b5, b6, aT, aU, aV, aW, aX, aY, aZ, X, a0, j, a1, a2 int32
	var g, b7, l, a3, b8, b9, a4, a5, a6, h, i, a7, z, A, a8, a9 int32
	var B, ba, bb, bc, bd, C, ca, cb, cc, D, be, bf, bg, bh, bi, E int32
	var cd int64
	_, _ = bw, cc
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bk = m.G1
	Y = 1
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	k = m.Env.PyTuple_FromArray(m, l1+4, Z+-1)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
E:
	ab = 1
	if l2 < ab {
		goto G
	}
	G = ab
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&4 == 0 {
		goto I
	}
	ac = 2
	ad = l1 + l2<<(uint(ac)%32)
	ae = G << (uint(ac) % 32)
	H = b + 72 + ae
	I = 0
J:
	J = I << 2
	af = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		goto K
	}
	K = H + 4
	ah = ag
	L = b + 64 + ae
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bn == af {
		goto M
	}
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj != 0 {
		K = K + ai
		ah = aj
		L = L + ai
		goto L
	}
K:
	bo = m.G1
	bp = Fn3572(m, af, b+72, H, b+68, bo+86903)
	a = m.M
	switch bp + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto N
	}
n:
	am = I + 1
	if am != t {
		I = am
		goto J
	}
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = n
		goto i
	}
	an = (1 - l2) & 7
	if an == 0 {
		as = l2
		goto P
	}
	ao = l2
	ap = an
Q:
	if n == 0 {
		goto o
	}
	aq = ao + 1
	ar = ap + -1
	if ar != 0 {
		ao = aq
		ap = ar
		goto Q
	}
	as = aq
P:
	if uint32(l2+6) < 7 {
		c = n
		goto i
	}
	at = as + -1
R:
	if n == 0 {
		goto o
	}
	au = at + 8
	if au != 0 {
		at = au
		goto R
	}
	c = n
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	ax = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if o == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay < 1073741824 {
		goto U
	}
	if c == o {
		goto j
	}
	g = c
c:
	b7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[39])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	a4 = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if a4 == 0 {
		goto W
	}
	z = g
	A = a4
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		E = A
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		E = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	E = A
l:
	m.G0 = b + 80
	return E
C:
	Z = l2
	goto D
d:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bi = m.G1
	Fn3445(m, bi+86823, 128, bi+4445)
	a = m.M
	E = 0
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 124857
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, C+124398, b+32)
	a = m.M
	goto e
a:
	a7 = m.G1
	Fn3445(m, a7+86823, i, a7+4445)
	a = m.M
	z = h
	A = 0
	goto X
j:
	aC = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[37])))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[41])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if q == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	e = q
s:
	bG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[42])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aH == 0 {
		goto Z
	}
	bI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	d = bI
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto ab
	}
	if 1073741823 < w {
		goto t
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bK = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	bL = m.G5
	if r != bL {
		goto ac
	}
	bM = m.G5
	if d != bM {
		goto f
	}
	s = 1
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[37])))
	if s == 0 {
		goto ad
	}
	bX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[44])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aN, V, bY)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= aO {
		j = x
		goto h
	}
	X = x
	a0 = aO
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	j = X
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
v:
	if 1073741823 < R {
		goto w
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto j
	}
	g = c
	goto c
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aA, by)
	a = m.M
	if bz != 0 {
		goto ag
	}
	h = c
	i = 134
	goto a
U:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	p = o
	R = az
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 124857
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+124398, b)
	a = m.M
	goto d
m:
	if l2 < 1 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = u
	goto i
G:
	G = l2
	goto H
I:
	bq = m.G1
	br = Fn3574(m, l3, b+72, b+64, G, t, bq+86903, 1)
	a = m.M
	if br < 0 {
		goto e
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto n
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto n
x:
	Q = Fn3464(m, P)
	a = m.M
	if Q != 0 {
		goto al
	}
	h = c
	i = 134
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = Q
	R = bA
	goto v
w:
	if c == p {
		goto j
	}
	g = c
	goto c
b:
	h = c
	i = 135
	goto a
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto am
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aE, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aF = Fn3464(m, S)
	a = m.M
	if aF == 0 {
		goto b
	}
	e = aF
	goto s
Z:
	bJ = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	d = bJ
	goto aa
y:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
z:
	aW = 135
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		h = c
		i = aW
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		h = c
		i = aW
		goto a
	}
	aZ = d
	goto y
ab:
	aU = 135
	if 1073741823 < w {
		h = c
		i = aU
		goto a
	}
	aV = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV == 0 {
		aZ = e
		goto y
	}
	h = c
	i = aU
	goto a
f:
	f = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if f == 0 {
		goto z
	}
	bR = m.G18
	if f == bR {
		goto A
	}
	bS = m.G17
	if f == bS {
		goto A
	}
	bT = m.G5
	if f != bT {
		goto an
	}
A:
	bU = m.G18
	U = base.B2i32(f == bU)
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if U < 0 {
		goto z
	}
	s = U
	goto g
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G10
	if T == bN {
		goto f
	}
	bO = m.G26
	if T != bO {
		goto ap
	}
	if d != r {
		goto f
	}
	s = 1
	goto g
ap:
	bP = m.G27
	if T != bP {
		goto f
	}
	if d == r {
		s = 1
		goto g
	}
	bQ = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	s = base.B2i32(bQ != 0)
	goto g
an:
	bV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = bV
	goto ao
ad:
	b2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aN, W, b3)
	a = m.M
	if y == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR < 1073741824 {
		X = y
		a0 = aR
		goto af
	}
	j = y
	goto h
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ar
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aP, b0)
	a = m.M
	if b1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aQ = Fn3464(m, V)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto h
	}
	goto b
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aS, b5)
	a = m.M
	if b6 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn3464(m, W)
	a = m.M
	if aT == 0 {
		goto b
	}
	j = aT
	goto h
W:
	h = g
	i = 136
	goto a
}
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, bo, J, K, ae, L, bp, bq, p, z, br, bs, bt, A int32
	var af, c, ag, q, bu, N, r, bv, ah, O, B, bw, bx, by, ai, aj int32
	var ak, P, al, bz, u, j, k, bA, am, bB, an, bC, bD, t, ao, bE int32
	var bF, bG, ap, C, aq, ar, as, at, au, av, Q, aw, bH, ax, bI, bJ int32
	var s, v, ay, bK, bL, w, az, aA, aB, aC, aD, bM, aE, bN, bO, aF int32
	var bP, R, l, bQ, aG, aH, bR, bS, aI, aJ, aK, aL, bT, aM, aN, S int32
	var bU, T, D, h, E, bV, bW, d, aO, U, aP, aQ, aR, V, aS, bX int32
	var bY, aT, bZ, b0, b1, b2, b3, aU, b4, aV, b5, b6, aW, aX, aY, aZ int32
	var a0, b7, a1, b8, a2, b9, ca, W, X, a3, a4, Y, a5, a6, Z, a7 int32
	var a8, aa, ab, ac, e, f, g, F, a9, ba, n, o, x, G, bb, bc int32
	var H, bd, be, bf, bg, bh, bi, bj, i, I, bk, bl, bm, y int32
	var cb int64
	_, _, _ = bt, by, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bo = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	if l3 == ad {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 60872
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+124398, b+16)
	a = m.M
a:
	bm = m.G1
	Fn3445(m, bm+60855, 198, bm+4445)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
q:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto C
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	t = bC
D:
	if t != 0 {
		goto E
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	bE = m.G4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = Fn3444(m, q, bF)
	a = m.M
	if bG != 0 {
		goto F
	}
	Fn3447(m, q, j, u, k)
	a = m.M
	n = ao
	o = 0
	x = 202
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bj = m.G1
	Fn3445(m, bj+60855, x, bj+4445)
	a = m.M
	i = 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		y = i
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		y = i
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto e
G:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
I:
	bz = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	u = r
	j = P
	k = bz
	goto q
J:
	if p == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(q)+92))
	N = bu
K:
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		goto L
	}
	bv = m.G5
	if r != bv {
		goto G
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto K
	}
	O = 0
	u = O
	j = O
	k = O
	goto q
o:
	if l2 != 1 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	c = A
	goto k
p:
	L = 0
	bp = m.G1
	bq = Fn3571(m, l3, l1+l2<<2, b+72, L, b+68, l2, J, bp+60872, L)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bq < L {
		goto J
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 60872
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 124857
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, z+124398, b+48)
	a = m.M
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
C:
	bD = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	t = bD
	goto D
F:
	Q = m.G1
	Fn3445(m, Q+60855, 202, Q+4445)
	a = m.M
	Fn3446(m, q, b+92, b+88, b+84)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ax == 0 {
		goto O
	}
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	s = bI
P:
	v = 0
	ay = 204
	if s != 0 {
		goto Q
	}
	e = 0
	f = v
	g = ay
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3447(m, q, j, u, k)
	a = m.M
	if F == 0 {
		n = e
		o = f
		x = g
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		n = e
		o = f
		x = g
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		n = e
		o = f
		x = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = e
	o = f
	x = g
	goto f
E:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if C == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if j == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if k == 0 {
		i = t
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		i = t
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = t
	goto c
O:
	bJ = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	s = bJ
	goto P
Q:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	w = Fn3453(m, bL)
	a = m.M
	if w == 0 {
		e = s
		f = v
		g = ay
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != w {
		goto R
	}
	bM = m.G27
	if aD != bM {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = m.G27
	if 1073741823 < aE {
		R = bN
		l = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	bO = m.G27
	R = bO
	l = c
t:
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[47])))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if aH == 0 {
		goto T
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, l)
	a = m.M
	aI = bR
U:
	aJ = 0
	if aJ <= aI {
		goto V
	}
	aa = aJ
	ab = 205
	ac = l
u:
	e = aa
	f = ac
	g = ab
	goto b
d:
	b7 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[47])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a2 == 0 {
		goto W
	}
	b9 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	W = b9
X:
	if W != 0 {
		goto Y
	}
	e = 0
	f = v
	g = 208
	goto b
v:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto d
R:
	bT = m.G27
	if aD != bT {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		h = c
		goto w
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	T = aN
	D = c
aa:
	if 1073741823 < T {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
	h = D
w:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	d = m.Env.PyObject_VectorcallMethod(m, bW, b+72, int32(-2147483647), E)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto n
	}
	U = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		aQ = U
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP
ab:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	V = 207
	if d != 0 {
		goto ac
	}
	e = E
	f = 0
	g = V
	goto b
S:
	aF = m.Env.PyObject_Str(m, c)
	a = m.M
	if aF == 0 {
		e = 0
		f = v
		g = 205
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = bP
	l = aF
	goto t
T:
	bS = m.Env.PyObject_SetAttr(m, c, aG, l)
	a = m.M
	aI = bS
	goto U
V:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL == 0 {
		a0 = l
		goto v
	}
	goto d
Z:
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S == 0 {
		e = 0
		f = v
		g = 207
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bU
	D = S
	goto aa
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G27
	if aS == bX {
		goto ad
	}
	bY = m.G5
	if d != bY {
		aT = m.G1
		bZ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = aT + 27978
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
		b0 = m.G15
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
		b2 = m.Env.PyErr_Format(m, b1, aT+27439, b)
		a = m.M
		aa = E
		ab = V
		ac = d
		goto u
	}
ad:
	b3 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[47])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aV == 0 {
		goto ae
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, d)
	a = m.M
	aW = b5
af:
	aX = 0
	if aW < aX {
		aa = aX
		ab = V
		ac = d
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto d
	}
	a0 = d
	goto v
ae:
	b6 = m.Env.PyObject_SetAttr(m, c, aU, d)
	a = m.M
	aW = b6
	goto af
W:
	ca = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	W = ca
	goto X
Y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	Fn3447(m, q, j, u, k)
	a = m.M
	i = W
	goto c
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, bk, Y, Z, k, t, F, aa, ab, G, bl, bm, ac, ad, ae int32
	var H, I, J, af, ag, K, ah, L, bn, ai, aj, bo, bp, N, ak, O int32
	var al, am, bq, br, n, an, ao, ap, aq, ar, as, at, au, u, av, c int32
	var aw, ax, bs, P, bt, o, ay, v, bu, bv, bw, az, aA, bx, by, bz int32
	var Q, bA, p, R, aB, aC, bB, S, bC, q, aD, aE, bD, bE, bF, aF int32
	var e, bG, aG, bH, aH, bI, bJ, d, w, aI, bK, r, bL, bM, T, bN int32
	var bO, bP, bQ, f, bR, bS, bT, bU, bV, U, aJ, aK, s, aL, aM, bW int32
	var aN, bX, V, bY, x, aO, aP, bZ, b0, b1, aQ, b2, W, b3, y, aR int32
	var aS, b4, b5, b6, aT, aU, aV, aW, aX, aY, aZ, X, a0, j, a1, a2 int32
	var g, b7, l, a3, b8, b9, a4, a5, a6, h, i, a7, z, A, a8, a9 int32
	var B, ba, bb, bc, bd, C, ca, cb, cc, D, be, bf, bg, bh, bi, E int32
	var cd int64
	_, _ = bw, cc
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bk = m.G1
	Y = 1
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	k = m.Env.PyTuple_FromArray(m, l1+4, Z+-1)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
E:
	ab = 1
	if l2 < ab {
		goto G
	}
	G = ab
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&4 == 0 {
		goto I
	}
	ac = 2
	ad = l1 + l2<<(uint(ac)%32)
	ae = G << (uint(ac) % 32)
	H = b + 72 + ae
	I = 0
J:
	J = I << 2
	af = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		goto K
	}
	K = H + 4
	ah = ag
	L = b + 64 + ae
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bn == af {
		goto M
	}
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj != 0 {
		K = K + ai
		ah = aj
		L = L + ai
		goto L
	}
K:
	bo = m.G1
	bp = Fn3572(m, af, b+72, H, b+68, bo+86903)
	a = m.M
	switch bp + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto N
	}
n:
	am = I + 1
	if am != t {
		I = am
		goto J
	}
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = n
		goto i
	}
	an = (1 - l2) & 7
	if an == 0 {
		as = l2
		goto P
	}
	ao = l2
	ap = an
Q:
	if n == 0 {
		goto o
	}
	aq = ao + 1
	ar = ap + -1
	if ar != 0 {
		ao = aq
		ap = ar
		goto Q
	}
	as = aq
P:
	if uint32(l2+6) < 7 {
		c = n
		goto i
	}
	at = as + -1
R:
	if n == 0 {
		goto o
	}
	au = at + 8
	if au != 0 {
		at = au
		goto R
	}
	c = n
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	ax = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if o == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay < 1073741824 {
		goto U
	}
	if c == o {
		goto j
	}
	g = c
c:
	b7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[39])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	a4 = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if a4 == 0 {
		goto W
	}
	z = g
	A = a4
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		E = A
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		E = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	E = A
l:
	m.G0 = b + 80
	return E
C:
	Z = l2
	goto D
d:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bi = m.G1
	Fn3445(m, bi+86848, 831, bi+4445)
	a = m.M
	E = 0
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 124857
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, C+124398, b+32)
	a = m.M
	goto e
a:
	a7 = m.G1
	Fn3445(m, a7+86848, i, a7+4445)
	a = m.M
	z = h
	A = 0
	goto X
j:
	aC = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[37])))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[41])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if q == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	e = q
s:
	bG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[42])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aH == 0 {
		goto Z
	}
	bI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	d = bI
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto ab
	}
	if 1073741823 < w {
		goto t
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bK = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	bL = m.G5
	if r != bL {
		goto ac
	}
	bM = m.G5
	if d != bM {
		goto f
	}
	s = 1
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[37])))
	if s == 0 {
		goto ad
	}
	bX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[52])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aN, V, bY)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= aO {
		j = x
		goto h
	}
	X = x
	a0 = aO
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	j = X
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
v:
	if 1073741823 < R {
		goto w
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto j
	}
	g = c
	goto c
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aA, by)
	a = m.M
	if bz != 0 {
		goto ag
	}
	h = c
	i = 832
	goto a
U:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	p = o
	R = az
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 124857
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+124398, b)
	a = m.M
	goto d
m:
	if l2 < 1 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = u
	goto i
G:
	G = l2
	goto H
I:
	bq = m.G1
	br = Fn3574(m, l3, b+72, b+64, G, t, bq+86903, 1)
	a = m.M
	if br < 0 {
		goto e
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto n
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto n
x:
	Q = Fn3464(m, P)
	a = m.M
	if Q != 0 {
		goto al
	}
	h = c
	i = 832
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = Q
	R = bA
	goto v
w:
	if c == p {
		goto j
	}
	g = c
	goto c
b:
	h = c
	i = 833
	goto a
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto am
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aE, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aF = Fn3464(m, S)
	a = m.M
	if aF == 0 {
		goto b
	}
	e = aF
	goto s
Z:
	bJ = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	d = bJ
	goto aa
y:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
z:
	aW = 833
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		h = c
		i = aW
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		h = c
		i = aW
		goto a
	}
	aZ = d
	goto y
ab:
	aU = 833
	if 1073741823 < w {
		h = c
		i = aU
		goto a
	}
	aV = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV == 0 {
		aZ = e
		goto y
	}
	h = c
	i = aU
	goto a
f:
	f = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if f == 0 {
		goto z
	}
	bR = m.G18
	if f == bR {
		goto A
	}
	bS = m.G17
	if f == bS {
		goto A
	}
	bT = m.G5
	if f != bT {
		goto an
	}
A:
	bU = m.G18
	U = base.B2i32(f == bU)
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if U < 0 {
		goto z
	}
	s = U
	goto g
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G10
	if T == bN {
		goto f
	}
	bO = m.G26
	if T != bO {
		goto ap
	}
	if d != r {
		goto f
	}
	s = 1
	goto g
ap:
	bP = m.G27
	if T != bP {
		goto f
	}
	if d == r {
		s = 1
		goto g
	}
	bQ = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	s = base.B2i32(bQ != 0)
	goto g
an:
	bV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = bV
	goto ao
ad:
	b2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[53])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aN, W, b3)
	a = m.M
	if y == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR < 1073741824 {
		X = y
		a0 = aR
		goto af
	}
	j = y
	goto h
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ar
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aP, b0)
	a = m.M
	if b1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aQ = Fn3464(m, V)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto h
	}
	goto b
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aS, b5)
	a = m.M
	if b6 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn3464(m, W)
	a = m.M
	if aT == 0 {
		goto b
	}
	j = aT
	goto h
W:
	h = g
	i = 834
	goto a
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bg, b, bh, P, Q, ae, bi, bj, k, z, bk, bl, bm, A, af int32
	var s, R, S, ag, bn, d, t, bo, T, l, bp, ah, U, B, bq, br int32
	var bs, ai, aj, ak, V, al, bt, W, f, g, bu, am, bv, an, bw, bx int32
	var c, X, by, bz, bA, ao, bB, bC, o, p, ap, aq, Y, Z, ar, as int32
	var n, h, C, D, q, at, au, av, aw, ax, ay, E, az, aA, aB, aC int32
	var aD, u, aE, aF, aa, aG, bD, aH, bE, bF, e, ab, bG, aI, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, F, v, bS, bT, w, ac, aJ int32
	var aK, aL, bU, bV, x, aM, aN, aO, bW, aP, aQ, r, G, H, aR, I int32
	var aS, aT, aU, aV, aW, aX, J, aY, aZ, K, a0, a1, L, a2, a3, N int32
	var a4, a5, a6, i, j, a7, a8, a9, ba, bb, bc, O, bd, be, bf, y int32
	var bX int64
	_, _ = bm, bs
	ad = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bh = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	if l3 == ad {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44346
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, B+124398, b)
	a = m.M
a:
	bf = m.G1
	Fn3777(m, bf+44334, 168, bf+1905)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
v:
	bu = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if an == 0 {
		goto D
	}
	bw = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	c = bw
E:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	if c != 0 {
		goto F
	}
	by = m.G4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn3776(m, t, bz)
	a = m.M
	if bA != 0 {
		goto G
	}
	G = X
	H = 171
e:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	if I == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	a6 = m.G1
	Fn3777(m, a6+44334, H, a6+1905)
	a = m.M
	i = G
	j = 0
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		y = j
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		y = j
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = j
	goto c
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
J:
	bt = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	W = l
	f = V
	g = bt
	goto v
K:
	if k == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		d = S
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bn
L:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = bo
M:
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	if l == 0 {
		goto N
	}
	bp = m.G5
	if l != bp {
		goto H
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ah != 0 {
		T = ah
		goto M
	}
	U = 0
	W = U
	f = U
	g = U
	goto v
t:
	if l2 != 1 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	s = A
	goto o
u:
	bi = m.G1
	bj = Fn3858(m, l3, l1+l2<<2, b+56, b+52, l2, P, bi+44346)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < 0 {
		goto K
	}
	if l2 != 0 {
		s = k
		goto o
	}
	if k != 0 {
		s = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 44346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+124398, b+32)
	a = m.M
	goto a
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto u
D:
	bx = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	c = bx
	goto E
G:
	aa = m.G1
	Fn3777(m, aa+44334, 171, aa+1905)
	a = m.M
	Fn3778(m, t, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aH == 0 {
		goto Q
	}
	bE = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	e = bE
R:
	if e != 0 {
		goto S
	}
	G = X
	H = 173
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G12
	if bB == bC {
		goto U
	}
	n = c
	h = 0
	C = b + 60
	D = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	q = Fn3807(m, n, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if h == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if q != 0 {
		goto V
	}
	G = av
	H = 176
	goto e
U:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	Y = 2
	Z = b + 56
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		n = p
		h = o
		C = Z
		D = Y
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		n = p
		h = o
		C = Z
		D = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = p
	h = o
	C = Z
	D = Y
	goto p
V:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if E == az {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	u = 0
	if g == u {
		i = u
		j = q
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		i = u
		j = q
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		i = u
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = q
	goto d
Q:
	bF = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	e = bF
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G27
	if ab != bG {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
aa:
	v = 174
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[57])))
	w = Fn3885(m, b+64, bT)
	a = m.M
	if w == 0 {
		r = v
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	x = Fn3807(m, bV, b+60, -2147483647)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		r = v
		goto b
	}
	aO = 0
	bW = m.G5
	Fn3815(m, x, aO, aO, bW)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		r = v
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = v
b:
	G = e
	H = r
	goto e
Y:
	bH = m.G26
	if ab != bH {
		goto ab
	}
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+44))
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	if F != 0 {
		goto aa
	}
	r = 174
	goto b
ab:
	bL = m.G10
	if ab == bL {
		bM = m.G10
		bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
		bO = m.T0[bN].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = bO
		goto A
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58])))
	bR = m.Env.PyObject_Format(m, e, bQ)
	a = m.M
	F = bR
	goto A
}
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bg, b, bh, G, H, S, bi, bj, h, w, bk, bl, bm, x, T int32
	var c, U, V, bn, bo, i, W, X, Y, Z, aa, bp, bq, br, bs, bt int32
	var ab, y, bu, bv, bw, ac, ad, bx, by, d, ae, af, ag, ah, ai, bz int32
	var bA, n, aj, I, ak, al, am, an, J, bB, bC, f, ao, ap, aq, ar int32
	var as, at, bD, bE, bF, bG, bH, bI, bJ, e, au, av, aw, ax, bK, bL int32
	var ay, o, az, K, aA, aB, aC, aD, aE, bM, bN, aF, t, aG, aH, z int32
	var aI, bO, bP, u, aJ, aK, bQ, bR, A, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, B, C, D, aW, aX, aY, aZ, L, a0, a1, a2, a3 int32
	var N, E, O, P, a4, a5, a6, a7, Q, p, q, r, s, a8, a9, j int32
	var k, l, ba, bb, bc, bd, g, F, be, bf, v int32
	var bS int64
	_, _, _, _ = bm, bt, bw, bH
	R = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bh = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	if l3 == R {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 6955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+124398, b+32)
	a = m.M
a:
	a0 = m.G1
	Fn4106(m, a0+6937, 1635, a0+3479)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		v = g
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		v = g
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		v = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = g
	goto c
d:
	if j == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if l == 0 {
		g = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		g = k
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = k
	goto b
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		j = p
		k = q
		l = s
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		j = p
		k = q
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = p
	k = q
	l = s
	goto d
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	a7 = m.G1
	Fn4106(m, a7+6937, a4, a7+3479)
	a = m.M
	Q = 0
	if O == Q {
		j = N
		k = Q
		l = P
		goto d
	}
	p = N
	q = Q
	r = O
	s = P
	goto e
o:
	N = a1
	E = i
	O = a2
	P = 0
	a4 = a3
	goto m
p:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aZ = m.G1
	Fn4106(m, aZ+6937, 1637, aZ+3479)
	a = m.M
	L = 0
	p = L
	q = L
	r = n
	s = L
	goto e
f:
	aW = m.G1
	Fn4106(m, aW+6937, D, aW+3479)
	a = m.M
	p = B
	q = 0
	r = n
	s = C
	goto e
r:
	p = o
	q = aV
	r = n
	s = t
	goto e
s:
	aU = m.G1
	Fn4106(m, aU+6937, 1636, aU+3479)
	a = m.M
	g = 0
	goto b
F:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[61])))
	d = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, i, by)
	a = m.M
	if d != 0 {
		goto G
	}
	ae = 0
	a1 = ae
	a2 = ae
	a3 = 1636
	goto o
H:
	if h == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
I:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bo, b+96, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	if Z == 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto F
	}
J:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+65605, b)
	a = m.M
	ab = 0
	a1 = ab
	a2 = ab
	a3 = 1636
	goto o
k:
	if l2 != 1 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	c = x
	goto h
l:
	bi = m.G1
	bj = Fn4198(m, l3, l1+l2<<2, b+96, b+92, l2, G, bi+6955)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj < 0 {
		goto H
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 6955
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 124857
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+124398, b+64)
	a = m.M
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto l
G:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
M:
	ai = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	n = m.Env.PyObject_VectorcallMethod(m, bA, b+96, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	I = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		al = I
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
N:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if n == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bC, b+96, int32(-2147483647), J)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aq = 1637
	if f == 0 {
		B = J
		C = 0
		D = aq
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if as == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at != 0 {
		goto Q
	}
P:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = m.G1
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+65605, b+16)
	a = m.M
	goto p
Q:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	e = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, bJ)
	a = m.M
	if e == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
R:
	ax = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	ay = 0
	o = m.Env.PyObject_VectorcallMethod(m, bL, b+96, int32(-2147483646), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto j
	}
	K = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		aB = K
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aD = 0
	if o == aD {
		B = ay
		C = aD
		D = aq
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aF = 0
	t = m.Env.PyObject_VectorcallMethod(m, bN, b+96, int32(-2147483645), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if t == 0 {
		B = o
		C = aF
		D = 1638
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 2
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bP, b+96, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if u == 0 {
		N = o
		E = c
		O = n
		P = t
		a4 = 1639
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bR, b+96, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if A == 0 {
		B = o
		C = t
		D = 1639
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aV = aR
		goto r
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aV = aT
	goto r
}
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bm, b, H, I, J, W, K, X, L, Y, bn, bo, Z, bp, aa int32
	var bq, ab, n, ac, br, ad, bs, ae, o, af, bt, ag, bu, ah, p, bv int32
	var N, bw, q, ai, O, P, aj, Q, ak, bx, al, by, am, an, bz, ao int32
	var bA, bB, bC, ap, bD, aq, bE, j, bF, ar, as, bG, bH, bI, r, s int32
	var t, at, bJ, bK, bL, R, bM, k, au, av, bN, bO, bP, aw, e, bQ int32
	var bR, S, T, ax, ay, az, aA, c, aB, f, aC, bS, g, aD, d, aE int32
	var aF, aG, aH, aI, aJ, aK, bT, bU, u, aL, U, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, aW, aX, h, aY, i, v, aZ, a0, w, a1 int32
	var a2, x, a3, a4, y, a5, a6, z, a7, a8, a9, A, bV, bW, bX, B int32
	var ba, bb, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj, bk, l int32
	var bl, bY, bZ, b0 int64
	_, _, _ = bF, bI, bX
	G = 0
	bm = m.G0
	b = bm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	H = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == G {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 45017
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27538
	bF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ar = j + 6718
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 2 {
		goto H
	}
	as = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, j+124398, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bk = m.G1
	Fn4106(m, bk+45010, 1892, bk+3479)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 45017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+124398, b+32)
	a = m.M
	goto e
d:
	at = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[71])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if k == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		e = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	e = k
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G12
	if bQ == bR {
		goto K
	}
	c = 0
	aB = b + 64 | 4
	f = e
	aC = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[72])))
	if g == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
N:
	d = m.Env.PyObject_Vectorcall(m, f, aB, aC, g)
	a = m.M
	if c == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if d != 0 {
		goto O
	}
	h = 1893
a:
	aY = m.G1
	Fn4106(m, aY+45010, h, aY+3479)
	a = m.M
	i = 0
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		l = i
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		l = i
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = i
	goto c
q:
	switch l2 + -2 {
	case 0:
		O = G
		goto z
	case 1:
		goto P
	default:
		goto E
	}
r:
	bn = m.G1
	bo = Fn4198(m, l3, l1+l2<<2, b+64, b+96, l2, I, bn+45017)
	a = m.M
	if bo < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		n = Z
		goto Q
	}
	bp = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto R
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
R:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	n = ab
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		o = ac
		goto S
	}
	br = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ad {
		goto T
	}
	bs = m.G18
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad + 1
T:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	o = ae
S:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		p = af
		goto U
	}
	bt = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto V
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
V:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	p = ah
U:
	if 1 < uint32(l2) {
		r = o
		s = n
		t = p
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bv == 0 {
		a9 = l2
		goto u
	}
	N = l2 + 1
	if N == 2 {
		r = o
		s = n
		t = p
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bw == 0 {
		a9 = N
		goto u
	}
	r = o
	s = n
	t = p
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto s
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto t
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	if O != 0 {
		an = O
		goto ab
	}
	bx = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto ac
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = am
ab:
	bz = m.G18
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto ad
	}
	bA = m.G18
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
ad:
	bB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ap {
		goto ae
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap + 1
ae:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	bE = m.G18
	r = bE
	s = an
	t = aq
	goto d
P:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	O = q
	goto z
F:
	ar = j + 7192
	goto G
H:
	as = 2
	goto I
J:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto A
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP != 0 {
		goto ag
	}
	h = 1893
	goto a
A:
	aw = Fn4119(m, R)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	h = 1893
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	c = T
	aB = b + 64
	f = S
	aC = 3
	goto L
M:
	if c == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	V = 1893
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		h = V
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		h = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = V
	goto a
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	U = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		aN = U
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM
ak:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if u == 0 {
		h = 1894
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		i = aR
		goto y
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	i = aT
	goto y
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bo, b, U, G, H, V, I, W, J, X, bp, bq, Y, br, Z int32
	var bs, aa, K, ab, bt, ac, bu, ad, L, bv, v, bw, bx, by, w, ae int32
	var af, x, ag, ah, y, ai, N, O, P, aj, bz, ak, bA, al, Q, bB int32
	var am, bC, an, c, o, bD, g, bE, bF, bG, k, bH, ao, ap, aq, bI int32
	var bJ, bK, z, ar, as, A, at, au, av, aw, ax, ay, az, bL, R, bM int32
	var p, aA, aB, bN, bO, bP, aC, d, h, q, bQ, bR, S, T, aD, aE int32
	var aF, aG, aH, r, l, aI, i, aJ, aK, aL, aM, aN, aO, aP, aQ, s int32
	var f, bS, aR, bT, aS, bU, bV, aT, aU, aV, bW, aW, bX, aX, bY, bZ int32
	var aY, j, b0, aZ, b1, a0, b2, b3, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, B, C, bd, be, bf, bg, e, bh, n, D, bi, bj int32
	var E, bk, bl, F, bm, bn, t int32
	var b4, b5 int64
	_, _, _ = by, bH, bK
	u = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == u {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 93776
	bH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ao = k + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto I
	}
	ap = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto K
	}
	aq = k + 27538
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, k+124398, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	av = m.G1
	Fn6727(m, av+90246, 230, av+2011)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		t = n
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		t = n
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = n
	goto d
a:
	bh = m.G1
	Fn6727(m, bh+90246, e, bh+2011)
	a = m.M
	n = 0
	goto i
q:
	if ax == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	f = c
b:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[78])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aS == 0 {
		goto N
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, g, aR, f)
	a = m.M
	aT = bU
O:
	if 0 <= aT {
		goto P
	}
	B = f
	C = 235
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		e = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		e = C
		goto a
	}
	bf = B
	bg = C
R:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
S:
	aw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto q
	}
	e = 235
	goto a
e:
	bD = m.G18
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == bD {
		goto r
	}
	bE = m.G17
	if c == bE {
		goto r
	}
	bF = m.G5
	if c != bF {
		goto S
	}
r:
	bG = m.G18
	ax = base.B2i32(c == bG)
	goto q
m:
	switch l2 + -1 {
	case 0:
		N = 0
		O = u
		goto s
	case 1:
		ah = u
		goto t
	case 2:
		goto T
	default:
		goto F
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	bp = m.G1
	bq = Fn6809(m, l3, l1+l2<<2, b+64, b+80, l2, G, bp+93776)
	a = m.M
	if bq < 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y != 0 {
		K = Y
		goto U
	}
	br = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Z {
		goto V
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Z + 1
V:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	K = aa
U:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab != 0 {
		L = ab
		goto W
	}
	bt = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ac {
		goto X
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac + 1
X:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	L = ad
W:
	if l2 != 0 {
		c = K
		o = L
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv != 0 {
		c = K
		o = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, v+124398, b+32)
	a = m.M
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto o
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto p
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	if N != 0 {
		Q = N
		goto ac
	}
	bz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ak {
		goto ad
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ak + 1
ad:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	Q = al
ac:
	if O != 0 {
		c = Q
		o = O
		goto e
	}
	bB = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < am {
		goto ae
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	c = Q
	o = an
	goto e
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	N = y
	O = ah
	goto s
T:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	ah = x
	goto t
G:
	ao = k + 7192
	goto H
I:
	ap = 1
	goto J
K:
	aq = k + 124857
	goto L
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a9 = 235
	if h == 0 {
		e = a9
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		e = a9
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	bc = 235
	if bb != 0 {
		e = bc
		goto a
	}
	bf = h
	bg = bc
	goto R
M:
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if p == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		d = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	d = p
w:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto u
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G12
	if bQ == bR {
		goto ai
	}
	aH = b + 68
	r = d
	l = 0
	aI = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn6726(m, r, aH, aI)
	a = m.M
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if i != 0 {
		goto ak
	}
	e = 235
	goto a
ah:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto A
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aB, bO)
	a = m.M
	if bP != 0 {
		goto al
	}
	e = 235
	goto a
A:
	aC = Fn6729(m, R)
	a = m.M
	if aC != 0 {
		d = aC
		goto w
	}
	e = 235
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
am:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aH = b + 64
	r = S
	l = T
	aI = 3
	goto aj
ak:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	if s == 1073741823 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto b
N:
	bV = m.Env.PyObject_SetAttr(m, g, aR, f)
	a = m.M
	aT = bV
	goto O
P:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bW = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[79])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aX == 0 {
		goto ao
	}
	bY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, o)
	a = m.M
	aY = bY
ap:
	if 0 <= aY {
		goto aq
	}
	e = 236
	goto a
ao:
	bZ = m.Env.PyObject_SetAttr(m, g, aW, o)
	a = m.M
	aY = bZ
	goto ap
aq:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		e = 237
		goto a
	}
	b0 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if a0 == 0 {
		goto ar
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, g, aZ, j)
	a = m.M
	a1 = b2
as:
	if 0 <= a1 {
		goto at
	}
	B = j
	C = 237
	goto Q
ar:
	b3 = m.Env.PyObject_SetAttr(m, g, aZ, j)
	a = m.M
	a1 = b3
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		n = a4
		goto i
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	n = a6
	goto i
}
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, Y, bc, y, Z, J, aa, K, ab, bd, be, L, ac, N, ad int32
	var z, bf, bg, bh, bi, bj, ae, O, P, af, bk, ag, ah, Q, n, o int32
	var bl, bm, bn, bo, ai, bp, aj, c, bq, ak, br, bs, e, al, am, bt int32
	var an, bu, ao, bv, bw, j, A, ap, R, bx, by, aq, ar, as, bz, B int32
	var bA, C, bB, bC, f, bD, at, bE, au, bF, bG, p, av, aw, bH, bI int32
	var g, bJ, ax, bK, ay, bL, bM, d, az, aA, bN, q, bO, bP, S, bQ int32
	var bR, bS, bT, h, bU, bV, bW, bX, bY, T, aB, aC, r, aD, aE, aF int32
	var U, aG, aH, V, aI, aJ, aK, aL, bZ, i, aM, aN, b0, b1, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, s, t, aX, aY, W, X, D, k, l int32
	var aZ, u, v, a0, a1, E, a2, a3, F, a4, a5, w, G, b2, b3, b4 int32
	var H, a6, a7, I, a8, a9, ba, x int32
	var b5 int64
	_, _ = bh, b4
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Y = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	b5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto n
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 85130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+124398, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	ba = m.G1
	Fn8736(m, ba+85090, 882, ba+3760)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 85130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27538
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+124398, b+32)
	a = m.M
	goto d
E:
	w = n + 2
	goto c
F:
	w = n + 3
	goto c
g:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[83])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto G
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = br
H:
	al = 891
	am = 0
	if e == am {
		D = al
		goto k
	}
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto I
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	j = bv
J:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto K
	}
	if 1073741823 < A {
		goto p
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	R = 0
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[85])))
	aq = m.Env.PySequence_Contains(m, j, by)
	a = m.M
	if R <= aq {
		goto L
	}
	s = j
	t = 891
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		k = R
		l = t
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		k = R
		l = t
		goto a
	}
	W = s
	X = t
r:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	D = X
k:
	k = 0
	l = D
a:
	aZ = m.G1
	Fn8736(m, aZ+85090, l, aZ+3760)
	a = m.M
	u = k
	v = am
M:
	if u == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		x = v
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		x = v
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		x = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = v
	goto f
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 56 + l2<<2
	af = ae
O:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		w = O
		goto c
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		O = ag
		P = P + 4
		af = ah
		goto O
	}
	Q = ag
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = Q
	o = b + 56 + Q<<2
P:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if bl == 0 {
		w = n
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bm != 0 {
		goto Q
	}
	w = n + 1
	goto c
B:
	bi = m.G1
	bj = Fn8873(m, l3, Z, b+64, b+56, l2, y, bi+85130)
	a = m.M
	if bj < 0 {
		goto d
	}
	goto s
n:
	if l2 != 2 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto g
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bd = m.G1
	be = Fn8873(m, l3, Z, b+64, b+56, l2, y, bd+85130)
	a = m.M
	if be < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto o
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bo == 0 {
		goto F
	}
	ai = n + 4
	if ai != 2 {
		n = ai
		o = o + 16
		goto P
	}
	goto g
G:
	bs = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bs
	goto H
I:
	bw = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	j = bw
	goto J
t:
	D = 896
	goto k
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	aW = 896
	if aV != 0 {
		k = 0
		l = aW
		goto a
	}
	W = d
	X = aW
	goto r
K:
	if 1073741823 < A {
		k = 0
		l = al
		goto a
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 891
	aT = 0
	if aR == aT {
		W = e
		X = aS
		goto r
	}
	k = aT
	l = aS
	goto a
L:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bz = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[83])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq != 1 {
		goto V
	}
	if C == 0 {
		goto W
	}
	bB = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	f = bB
X:
	if f != 0 {
		goto Y
	}
	D = 892
	goto k
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	aN = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483645), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if aO == 0 {
		goto aa
	}
	u = i
	v = aO
	goto M
V:
	if C == 0 {
		goto ab
	}
	bH = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	g = bH
ac:
	if g == 0 {
		goto t
	}
	bJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[88])))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ay == 0 {
		goto ad
	}
	bL = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	d = bL
ae:
	if d != 0 {
		goto af
	}
	s = g
	t = 896
	goto q
W:
	bC = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	f = bC
	goto X
Y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[85])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto ag
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, f, at)
	a = m.M
	p = bF
ah:
	if p != 0 {
		goto ai
	}
	s = f
	t = 892
	goto q
ag:
	bG = m.Env.PyObject_GetAttr(m, f, at)
	a = m.M
	p = bG
	goto ah
ai:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		i = p
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = p
	goto b
ab:
	bI = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	g = bI
	goto ac
ad:
	bM = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	d = bM
	goto ae
af:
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
	bN = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[89])))
	bO = m.G5
	if q != bO {
		goto aj
	}
	bP = m.G5
	if d != bP {
		goto h
	}
	r = 1
i:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if r == 0 {
		goto ak
	}
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[90])))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741824 <= aG {
		i = U
		goto b
	}
	aJ = aF + 1033156
	aK = aG
	aL = U
al:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = bZ
	goto b
h:
	h = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if h == 0 {
		goto u
	}
	bU = m.G18
	if h == bU {
		goto z
	}
	bV = m.G17
	if h == bV {
		goto z
	}
	bW = m.G5
	if h != bW {
		goto am
	}
z:
	bX = m.G18
	T = base.B2i32(h == bX)
an:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if T < 0 {
		goto u
	}
	r = T
	goto i
aj:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G10
	if S == bQ {
		goto h
	}
	bR = m.G26
	if S != bR {
		goto ao
	}
	if d != q {
		goto h
	}
	r = 1
	goto i
ao:
	bS = m.G27
	if S != bS {
		goto h
	}
	if d == q {
		r = 1
		goto i
	}
	bT = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	r = base.B2i32(bT != 0)
	goto i
am:
	bY = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	T = bY
	goto an
ak:
	aH = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[91])))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		i = V
		goto b
	}
	aJ = aH + 1032400
	aK = aI
	aL = V
	goto al
aa:
	k = i
	l = 897
	goto a
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, ba, b, bb, N, O, ae, bc, bd, r, w, be, bf, bg, x, af int32
	var c, bh, ag, bi, ah, bj, y, bk, bl, bm, ai, aj, bn, s, ak, P int32
	var al, bo, bp, am, an, ao, bq, z, br, A, bs, bt, d, t, B, Q int32
	var bu, ap, aq, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, ar int32
	var bG, R, D, as, h, bH, at, bI, au, bJ, bK, e, S, bL, av, aw int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E, bX, F, T, ax int32
	var j, U, bY, bZ, b0, ay, az, b1, b2, aA, aB, aC, aD, aE, G, aF int32
	var aG, aH, aI, b3, b4, f, u, V, aJ, aK, W, b5, aL, aM, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, H, aN, ch, I, X, aO, i int32
	var ci, aP, cj, aQ, ck, cl, g, Y, cm, aR, aS, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, J, cy, K, Z, aT, k, aU, cz, cA, aV int32
	var cB, cC, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, aa, ab, ac, l int32
	var n, o, p, a6, q, L, a7, a8, a9, v int32
	var cD int64
	_, _ = bg, bm
	ad = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bb = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ad {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 97821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 124857
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+124398, b)
	a = m.M
b:
	a9 = m.G1
	Fn9125(m, a9+97693, 1178, a9+2093)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
m:
	ak = 1179
	if s != 0 {
		goto C
	}
	P = 0
	l = P
	n = P
	o = P
	p = ak
a:
	Fn9103(m, l)
	a = m.M
	Fn9103(m, o)
	a = m.M
	Fn9103(m, n)
	a = m.M
	a6 = m.G1
	Fn9125(m, a6+97693, p, a6+2093)
	a = m.M
	q = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		v = q
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		v = q
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		v = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	v = q
	goto c
D:
	bn = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	s = bn
	goto m
E:
	if r == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
e:
	bh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[93])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ah == 0 {
		goto D
	}
	bj = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	s = bj
	goto m
k:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
l:
	bc = m.G1
	bd = Fn9182(m, l3, l1+l2<<2, b+64, b+60, l2, N, bc+97821)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd < 0 {
		goto E
	}
	if l2 != 0 {
		c = r
		goto e
	}
	if r != 0 {
		c = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 97821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 124857
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+124398, b+32)
	a = m.M
	goto b
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto l
C:
	al = 0
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[94])))
	am = m.Env.PySequence_Contains(m, s, bp)
	a = m.M
	if am < al {
		aa = s
		ab = al
		ac = ak
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[93])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if am != 1 {
		goto H
	}
	if A == 0 {
		goto I
	}
	bs = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	d = bs
J:
	t = 1180
	B = 0
	if d == B {
		aJ = B
		aK = t
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G27
	if Q != bu {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto L
	}
	h = d
g:
	bH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[96])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if au == 0 {
		goto M
	}
	bJ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bJ
N:
	if e != 0 {
		goto O
	}
	l = B
	n = 0
	o = h
	p = t
	goto a
f:
	l = aa
	n = ab
	o = 0
	p = ac
	goto a
P:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G27
	if W != b5 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL <= 1073741823 {
		goto R
	}
	i = f
h:
	ci = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[96])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aQ == 0 {
		goto S
	}
	ck = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	g = ck
T:
	if g == 0 {
		aa = V
		ab = i
		ac = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G27
	if Y != cm {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if aR <= 1073741823 {
		goto V
	}
	k = g
i:
	aU = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aX = 25
	aY = 31
	aZ = 2
	a0 = 7
	a1 = Fn9193(m, b+64, 4, cB+cC+3, aW<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(aW)>>(uint(aZ)%32))&a0|(aV<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(aV)>>(uint(aZ)%32))&a0))
	a = m.M
	if a1 == 0 {
		l = V
		n = i
		o = k
		p = u
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	q = a1
	goto d
o:
	aa = aJ
	ab = 0
	ac = aK
	goto f
H:
	if A == 0 {
		goto W
	}
	b3 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = b3
X:
	u = 1182
	V = 0
	if f != 0 {
		goto P
	}
	aJ = V
	aK = u
	goto o
I:
	bt = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	d = bt
	goto J
r:
	if 1073741823 < R {
		h = D
		goto g
	}
	as = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		h = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = D
	goto g
K:
	bv = m.G26
	if Q != bv {
		goto Y
	}
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = by
s:
	if C != 0 {
		goto Z
	}
	ar = 0
	l = d
	n = ar
	o = ar
	p = t
	goto a
L:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	R = aq
	D = d
	goto r
Y:
	bz = m.G10
	if Q == bz {
		bA = m.G10
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
		bC = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bC
		goto s
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[95])))
	bF = m.Env.PyObject_Format(m, d, bE)
	a = m.M
	C = bF
	goto s
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bG
	D = C
	goto r
M:
	bK = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bK
	goto N
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G27
	if S != bL {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av <= 1073741823 {
		goto ab
	}
	j = e
j:
	U = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	az = 5
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = 25
	aC = 31
	aD = 2
	aE = 7
	G = Fn9193(m, b+64, az, b1+b2+az, aA<<(uint(aB)%32)>>(uint(aC)%32)+int32(uint32(aA)>>(uint(aD)%32))&aE|(ay<<(uint(aB)%32)>>(uint(aC)%32)+int32(uint32(ay)>>(uint(aD)%32))&aE))
	a = m.M
	if G == 0 {
		l = B
		n = j
		o = h
		p = t
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH <= 1073741823 {
		goto ac
	}
	q = G
	goto d
u:
	if 1073741823 < T {
		j = F
		goto j
	}
	ax = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		j = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = F
	goto j
aa:
	bM = m.G26
	if S != bM {
		goto ad
	}
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = bP
v:
	if E != 0 {
		goto ae
	}
	l = e
	n = 0
	o = h
	p = t
	goto a
ab:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	F = e
	T = aw
	goto u
ad:
	bQ = m.G10
	if S == bQ {
		bR = m.G10
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		E = bT
		goto v
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[95])))
	bW = m.Env.PyObject_Format(m, e, bV)
	a = m.M
	E = bW
	goto v
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	F = E
	T = bX
	goto u
ac:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		q = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = G
	goto d
W:
	b4 = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = b4
	goto X
w:
	if 1073741823 < X {
		i = I
		goto h
	}
	aO = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		i = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = I
	goto h
Q:
	b6 = m.G26
	if W != b6 {
		goto af
	}
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = b9
x:
	if H != 0 {
		goto ag
	}
	aN = 0
	l = f
	n = aN
	o = aN
	p = u
	goto a
R:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	I = f
	X = aM
	goto w
af:
	ca = m.G10
	if W == ca {
		cb = m.G10
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cd
		goto x
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[95])))
	cg = m.Env.PyObject_Format(m, f, cf)
	a = m.M
	H = cg
	goto x
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	X = ch
	goto w
S:
	cl = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	g = cl
	goto T
y:
	if 1073741823 < Z {
		k = K
		goto i
	}
	aT = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		k = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = K
	goto i
U:
	cn = m.G26
	if Y != cn {
		goto ah
	}
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = cq
z:
	if J != 0 {
		goto ai
	}
	l = g
	n = i
	o = 0
	p = u
	goto a
V:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	K = g
	Z = aS
	goto y
ah:
	cr = m.G10
	if Y == cr {
		cs = m.G10
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		J = cu
		goto z
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[95])))
	cx = m.Env.PyObject_Format(m, g, cw)
	a = m.M
	J = cx
	goto z
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J
	Z = cy
	goto y
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a3, b, i, j, W, B, X, C, Y, D, Z, E, aa, F, ab int32
	var G, ac, H, ad, a4, a5, I, ae, J, af, K, ag, L, ah, N, ai int32
	var O, aj, P, ak, k, a6, a7, a8, a9, ba, al, am, Q, R, bb, S int32
	var T, d, e, bc, bd, be, bf, an, ao, bg, bh, bi, bj, c, ap, aq int32
	var bk, ar, g, f, as, at, au, bl, bm, bn, bo, bp, bq, br, bs, av int32
	var aw, ax, ay, az, l, aA, aB, n, aC, aD, o, aE, aF, p, aG, aH int32
	var q, aI, aJ, r, aK, aL, s, aM, aN, h, t, bt, bu, bv, u, aO int32
	var aP, v, aQ, aR, w, aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ int32
	var A, a0, a1, a2 int32
	var U, bw, bx, by, bz int64
	_, _, _ = a8, bp, bv
	V = 0
	a3 = m.G0
	b = a3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	i = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == V {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto t
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 38732
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+124398, b+16)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a2 = m.G1
	Fn9325(m, a2+38693, 40, a2+4160)
	a = m.M
e:
	m.G0 = b + 144
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 38732
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, t+124398, b+48)
	a = m.M
	goto c
G:
	h = e + 2
	goto b
H:
	h = e + 3
	goto b
I:
	h = l2 + R
	goto b
f:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = m.G44
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	c = Fn9328(m, bj, b+84, -2147483647)
	a = m.M
	if c == ao {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if aq&1073741824 == 0 {
		goto J
	}
	m.Env.PyErr_SetObject(m, ap, c)
	a = m.M
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = m.G1
	Fn9325(m, az+38693, 69, az+4160)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
A:
	al = 3
	am = l2 & al
	if am == al {
		T = l2
		goto K
	}
	Q = b + 112 + l2<<2
	R = 0
L:
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bb == 0 {
		goto I
	}
	S = R + 1
	if am^S != 3 {
		Q = Q + 4
		R = S
		goto L
	}
	T = l2 + S
K:
	if uint32(l2+-4) < 3 {
		goto f
	}
	d = b + 112 + T<<2
	e = T
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc == 0 {
		h = e
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bd != 0 {
		goto N
	}
	h = e + 1
	goto b
D:
	a9 = m.G1
	ba = Fn9371(m, l3, W, b+80, b+112, l2, j, a9+38732)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto A
t:
	if l2 != 7 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto f
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	a4 = m.G1
	a5 = Fn9371(m, l3, W, b+80, b+112, l2, j, a4+38732)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 6 < uint32(l2) {
		goto f
	}
	goto A
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	goto u
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	goto v
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	goto x
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	goto y
E:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto z
N:
	be = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if be == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bf == 0 {
		goto H
	}
	an = e + 4
	if an != 7 {
		d = d + 16
		e = an
		goto M
	}
	goto f
J:
	if -1 < aq {
		goto B
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bk&64 == 0 {
		goto B
	}
	ar = 0
	g = m.Env.PyTuple_New(m, ar)
	a = m.M
	if g == ar {
		goto a
	}
	f = m.Env.PyObject_Call(m, c, g, int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if f == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if bl&64 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	bm = m.G1
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+109661, b)
	a = m.M
ad:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	m.Env.PyErr_SetObject(m, c, f)
	a = m.M
	goto ad
B:
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+47551)
	a = m.M
	goto a
}
func Fn9744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, H, I, Z, bq, br, aa, bs, ab, bt, ac, J, ad int32
	var bu, ae, bv, af, K, bw, y, bx, by, bz, z, ag, ah, L, ai, bA int32
	var A, bB, aj, bC, N, d, O, ak, P, bD, Q, bE, r, al, B, bF int32
	var bG, bH, C, am, an, D, ao, ap, aq, ar, bI, bJ, bK, as, c, bL int32
	var at, au, av, aw, bM, bN, bO, bP, bQ, bR, bS, f, R, ax, ay, bT int32
	var S, bU, s, az, aA, bV, bW, bX, aB, h, bY, aC, bZ, aD, b0, b1 int32
	var e, aE, aF, b2, b3, b4, b5, aG, aH, aI, aJ, T, aK, o, b6, b7 int32
	var U, V, aL, aM, aN, aO, p, t, aP, aQ, W, aR, aS, aT, aU, aV int32
	var aW, aX, aY, g, aZ, a0, a1, a2, b8, b9, ca, cb, q, a3, a4, a5 int32
	var a6, a7, u, v, w, i, j, k, l, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, E, bj, bk, F, bl, bm, G, bn, bo, x int32
	var cc, cd int64
	_, _ = bz, bH
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, B+124398, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aq = m.G1
	Fn9626(m, aq+10856, 852, aq+2429)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		x = n
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = n
	goto c
a:
	bi = m.G1
	Fn9626(m, bi+10856, 865, bi+2429)
	a = m.M
	n = 0
	goto d
k:
	bL = m.G55
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto t
	}
	bM = m.G55
	bN = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, bM, P)
	a = m.M
	f = bN
u:
	R = 0
	if f != 0 {
		goto K
	}
	ax = 0
	u = ax
	v = R
	w = ax
e:
	i = 0
	j = u
	k = v
	l = w
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto M
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ar, bJ)
	a = m.M
	if bK == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	as = Fn9629(m, Q)
	a = m.M
	if as == 0 {
		goto a
	}
	c = as
	goto k
p:
	ak = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[108])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, Q, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	c = r
	goto k
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bA = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	if A < 1073741824 {
		goto O
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	d = N
	O = N
	goto p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	bq = m.G1
	br = Fn9730(m, l3, l1+l2<<2, b+64, b+80, l2, H, bq+10871)
	a = m.M
	if br < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa != 0 {
		J = aa
		goto P
	}
	bs = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ab {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	J = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad != 0 {
		K = ad
		goto R
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	K = af
R:
	if l2 != 0 {
		d = J
		O = K
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw != 0 {
		d = J
		O = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 10871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+124398, b+32)
	a = m.M
	goto f
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto s
O:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	if A == 1073741823 {
		goto w
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = A + 2
	goto w
t:
	if au == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bO != 0 {
		bP = m.G55
		bQ = Fn9634(m, bP, P)
		a = m.M
		f = bQ
		goto u
	}
U:
	bR = m.G55
	bS = Fn9635(m, bR, P)
	a = m.M
	f = bS
	goto u
K:
	ay = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[110])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	h = s
x:
	bY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[111])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aD == 0 {
		goto W
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	e = b0
X:
	if e != 0 {
		goto Y
	}
	i = h
	j = 0
	k = R
	l = f
	goto l
y:
	u = 0
	v = R
	w = f
	goto e
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Z
	}
	bV = m.G22
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aA, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aB = Fn9629(m, S)
	a = m.M
	if aB == 0 {
		goto y
	}
	h = aB
	goto x
W:
	b1 = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	e = b1
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b2 = m.G18
	if d == b2 {
		goto A
	}
	b3 = m.G17
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto aa
	}
A:
	b5 = m.G18
	aI = base.B2i32(d == b5)
ab:
	if aI == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		o = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	o = d
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G12
	if b6 == b7 {
		goto ad
	}
	p = 0
	t = e
	aP = b + 68
	aQ = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = Fn9612(m, t, aP, aQ)
	a = m.M
	if p == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if W != 0 {
		goto af
	}
	aY = 0
	i = aX
	j = aY
	k = aY
	l = f
	goto l
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH < aG {
		u = e
		v = aG
		w = f
		goto e
	}
	aI = aH
	goto ab
ac:
	T = 0
	aK = m.Env.PyLong_FromLong(m, T)
	a = m.M
	if aK == T {
		u = e
		v = T
		w = f
		goto e
	}
	o = aK
	goto B
ad:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	p = V
	t = U
	aP = b + 64
	aQ = 3
	goto ae
af:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		i = aX
		j = 0
		k = W
		l = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	q = b8
G:
	if q != 0 {
		goto ai
	}
	a3 = 0
	u = g
	v = a3
	w = a3
	goto e
F:
	if a0 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if b9 != 0 {
		ca = Fn9634(m, c, g)
		a = m.M
		q = ca
		goto G
	}
aj:
	cb = Fn9635(m, c, g)
	a = m.M
	q = cb
	goto G
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		n = q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = q
	goto d
}
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, H, I, Z, bq, br, aa, bs, ab, bt, ac, J, ad int32
	var bu, ae, bv, af, K, bw, y, bx, by, bz, z, ag, ah, L, ai, bA int32
	var A, bB, aj, bC, N, d, O, ak, P, bD, Q, bE, r, al, B, bF int32
	var bG, bH, C, am, an, D, ao, ap, aq, ar, bI, bJ, bK, as, c, bL int32
	var at, au, av, aw, bM, bN, bO, bP, bQ, bR, bS, f, R, ax, ay, bT int32
	var S, bU, s, az, aA, bV, bW, bX, aB, h, bY, aC, bZ, aD, b0, b1 int32
	var e, aE, aF, b2, b3, b4, b5, aG, aH, aI, aJ, T, aK, o, b6, b7 int32
	var U, V, aL, aM, aN, aO, p, t, aP, aQ, W, aR, aS, aT, aU, aV int32
	var aW, aX, aY, g, aZ, a0, a1, a2, b8, b9, ca, cb, q, a3, a4, a5 int32
	var a6, a7, u, v, w, i, j, k, l, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, E, bj, bk, F, bl, bm, G, bn, bo, x int32
	var cc, cd int64
	_, _ = bz, bH
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 10893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 124857
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, B+124398, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aq = m.G1
	Fn9626(m, aq+10878, 868, aq+2429)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		x = n
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = n
	goto c
a:
	bi = m.G1
	Fn9626(m, bi+10878, 881, bi+2429)
	a = m.M
	n = 0
	goto d
k:
	bL = m.G48
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto t
	}
	bM = m.G48
	bN = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, bM, P)
	a = m.M
	f = bN
u:
	R = 0
	if f != 0 {
		goto K
	}
	ax = 0
	u = ax
	v = R
	w = ax
e:
	i = 0
	j = u
	k = v
	l = w
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto M
	}
	bI = m.G22
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ar, bJ)
	a = m.M
	if bK == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	as = Fn9629(m, Q)
	a = m.M
	if as == 0 {
		goto a
	}
	c = as
	goto k
p:
	ak = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[108])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, Q, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	c = r
	goto k
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bA = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	if A < 1073741824 {
		goto O
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	d = N
	O = N
	goto p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	bq = m.G1
	br = Fn9730(m, l3, l1+l2<<2, b+64, b+80, l2, H, bq+10893)
	a = m.M
	if br < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa != 0 {
		J = aa
		goto P
	}
	bs = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ab {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	J = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad != 0 {
		K = ad
		goto R
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	K = af
R:
	if l2 != 0 {
		d = J
		O = K
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw != 0 {
		d = J
		O = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 10893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+124398, b+32)
	a = m.M
	goto f
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto s
O:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	if A == 1073741823 {
		goto w
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = A + 2
	goto w
t:
	if au == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bO != 0 {
		bP = m.G48
		bQ = Fn9634(m, bP, P)
		a = m.M
		f = bQ
		goto u
	}
U:
	bR = m.G48
	bS = Fn9635(m, bR, P)
	a = m.M
	f = bS
	goto u
K:
	ay = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[110])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	h = s
x:
	bY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[111])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aD == 0 {
		goto W
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	e = b0
X:
	if e != 0 {
		goto Y
	}
	i = h
	j = 0
	k = R
	l = f
	goto l
y:
	u = 0
	v = R
	w = f
	goto e
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Z
	}
	bV = m.G22
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aA, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aB = Fn9629(m, S)
	a = m.M
	if aB == 0 {
		goto y
	}
	h = aB
	goto x
W:
	b1 = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	e = b1
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b2 = m.G18
	if d == b2 {
		goto A
	}
	b3 = m.G17
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto aa
	}
A:
	b5 = m.G18
	aI = base.B2i32(d == b5)
ab:
	if aI == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		o = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	o = d
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G12
	if b6 == b7 {
		goto ad
	}
	p = 0
	t = e
	aP = b + 68
	aQ = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = Fn9612(m, t, aP, aQ)
	a = m.M
	if p == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if W != 0 {
		goto af
	}
	aY = 0
	i = aX
	j = aY
	k = aY
	l = f
	goto l
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH < aG {
		u = e
		v = aG
		w = f
		goto e
	}
	aI = aH
	goto ab
ac:
	T = 0
	aK = m.Env.PyLong_FromLong(m, T)
	a = m.M
	if aK == T {
		u = e
		v = T
		w = f
		goto e
	}
	o = aK
	goto B
ad:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	p = V
	t = U
	aP = b + 64
	aQ = 3
	goto ae
af:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		i = aX
		j = 0
		k = W
		l = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	q = b8
G:
	if q != 0 {
		goto ai
	}
	a3 = 0
	u = g
	v = a3
	w = a3
	goto e
F:
	if a0 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if b9 != 0 {
		ca = Fn9634(m, c, g)
		a = m.M
		q = ca
		goto G
	}
aj:
	cb = Fn9635(m, c, g)
	a = m.M
	q = cb
	goto G
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		n = q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = q
	goto d
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, c, bC, w, am, h, r, an, bD, bE, bF, ao, bG, bH, ap, aq int32
	var ar, A, B, bI, as, b, C, N, at, s, bJ, bK, au, bL, O, av int32
	var P, aw, ax, Q, R, ay, az, bM, bN, bO, aA, aB, aC, aD, D, aE int32
	var aF, aG, bP, S, bQ, x, aH, aI, bR, bS, bT, aJ, t, bU, q, f int32
	var aK, aL, T, bV, aM, aN, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, E, b7, F, U, aO, d, V, aP, b8, b9, aQ, ca, cb, cc, e int32
	var W, cd, aR, aS, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, G int32
	var cp, H, X, aT, i, aU, cq, Y, cr, y, aV, aW, cs, ct, cu, aX int32
	var u, cv, aY, g, aZ, a0, Z, cw, a1, a2, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, I, aa, cI, J, ab, a3, j, ac, cJ, cK, cL int32
	var a4, a5, cM, cN, cO, a6, ad, ae, af, ag, a7, v, a8, a9, ba, bb int32
	var bc, bd, cP, ah, cQ, ai, be, bf, K, aj, ak, bg, L, bh, bi, bj int32
	var bk, bl, bm, k, l, n, o, p, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, al, cR, bz, z, bA int32
	_ = bF
	bB = m.G0
	c = bB - 48
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bC != 0 {
		bA = 0
		goto H
	}
	if l2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = 0
	h = m.Env.PyList_New(m, am)
	a = m.M
	if h == am {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if r != 0 {
		goto I
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 117058
	bD = m.G41
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, an+9011, c)
	a = m.M
	L = 0
f:
	bh = L
	bi = 0
J:
	bj = 0
	bk = bh
	bl = bi
K:
	bm = 0
	k = bj
	l = bk
	n = bl
	o = bm
	p = bm
a:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	al = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == al {
		z = al
		goto c
	}
	bz = m.G1
	Fn11320(m)
	a = m.M
	Fn11198(m, bz+35791, 83, bz+1772)
	a = m.M
	z = al
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11212(m, l0)
	a = m.M
	bA = z
H:
	m.G0 = c + 48
	return bA
I:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = m.G14
	if ao == bG {
		goto L
	}
	bH = m.G13
	if ao != bH {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if ap <= 1073741823 {
		goto N
	}
	b = r
	C = 0
	N = 0
r:
	at = c + 44
	s = N
O:
	if C != 0 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = m.G14
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bJ != bK {
		goto Q
	}
	if au <= s {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bL+s<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if av < 1073741824 {
		ax = av
		Q = O
		goto s
	}
	R = O
t:
	aC = s + 1
	aD = R
R:
	D = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	if D == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[112])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[113])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bP, S, bQ)
	a = m.M
	if x == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		t = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	t = x
u:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bU
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	f = Fn11204(m, t, at, -2147483647, q)
	a = m.M
	if f == q {
		aj = t
		ak = q
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G27
	if T != bV {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto U
	}
	d = f
m:
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b8 = m.G16
	b9 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[114])))
	if aP == b8 {
		goto V
	}
	ca = m.G35
	if aP != ca {
		goto W
	}
V:
	cb = Fn11319(m, V, aQ)
	a = m.M
	e = cb
X:
	if e == 0 {
		aj = d
		ak = q
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G27
	if W != cd {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto Z
	}
	i = e
n:
	aU = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[112])))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[115])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if y == 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		u = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
	u = y
w:
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cv
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aY
	g = Fn11204(m, u, at, -2147483647, aY)
	a = m.M
	if g != 0 {
		goto ab
	}
	k = u
	l = b
	n = d
	o = 0
	p = i
	goto a
M:
	ar = 0
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A != 0 {
		goto ac
	}
	bh = 0
	bi = ar
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	aq = 0
	b = r
	C = aq
	N = aq
	goto r
ac:
	B = 0
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if as == B {
		k = B
		l = A
		n = ar
		o = B
		p = B
		goto a
	}
	b = A
	C = as
	N = -1
	goto r
l:
	bg = 0
	k = bg
	l = b
	n = aj
	o = ak
	p = bg
	goto a
ad:
	aj = 0
	ak = v
	goto l
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		z = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		z = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	z = h
	goto c
P:
	ay = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ay != 0 {
		aC = s
		aD = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto d
	}
	bM = m.G25
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn11225(m, az, bN)
	a = m.M
	if bO == 0 {
		L = b
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	R = Q
	goto t
Q:
	if au <= s {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16+s<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		R = P
		goto t
	}
	ax = aw
	Q = P
	goto s
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ae
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aI, bS)
	a = m.M
	if bT == 0 {
		L = b
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aJ = Fn11201(m, S)
	a = m.M
	if aJ == 0 {
		L = b
		goto f
	}
	t = aJ
	goto u
x:
	if 1073741823 < U {
		d = F
		goto m
	}
	aO = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		d = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = F
	goto m
T:
	bW = m.G26
	if T != bW {
		goto af
	}
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = bZ
y:
	if E != 0 {
		goto ag
	}
	bj = f
	bk = b
	bl = 0
	goto K
U:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	F = f
	U = aN
	goto x
af:
	b0 = m.G10
	if T == b0 {
		b1 = m.G10
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		E = b3
		goto y
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[116])))
	b6 = m.Env.PyObject_Format(m, f, b5)
	a = m.M
	E = b6
	goto y
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = E
	U = b7
	goto x
W:
	cc = m.Env.PyObject_GetItem(m, V, aQ)
	a = m.M
	e = cc
	goto X
z:
	if 1073741823 < X {
		i = H
		goto n
	}
	aT = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		i = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = H
	goto n
Y:
	ce = m.G26
	if W != ce {
		goto ah
	}
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = ch
A:
	if G != 0 {
		goto ai
	}
	k = e
	l = b
	n = d
	o = q
	p = 0
	goto a
Z:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	H = e
	X = aS
	goto z
ah:
	ci = m.G10
	if W == ci {
		cj = m.G10
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+44))
		cl = m.T0[ck].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		G = cl
		goto A
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[116])))
	co = m.Env.PyObject_Format(m, e, cn)
	a = m.M
	G = co
	goto A
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G
	X = cp
	goto z
e:
	ac = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	a5 = 6
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = 25
	ae = 31
	af = 2
	ag = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = Fn11314(m, c+16, a5, cM+cN+cO+a5, a6<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a6)>>(uint(af)%32))&ag|(a4<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a4)>>(uint(af)%32))&ag)|(a7<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a7)>>(uint(af)%32))&ag))
	a = m.M
	if v != 0 {
		goto aj
	}
	k = j
	l = b
	n = d
	o = 0
	p = i
	goto a
B:
	if 1073741823 < ab {
		j = J
		goto e
	}
	a3 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		j = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = J
	goto e
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	J = I
	ab = cI
	goto B
o:
	k = 0
	l = b
	n = d
	o = aa
	p = i
	goto a
aa:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto al
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aW, ct)
	a = m.M
	if cu == 0 {
		aa = q
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aX = Fn11201(m, Y)
	a = m.M
	if aX == 0 {
		aa = q
		goto o
	}
	u = aX
	goto w
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G27
	if Z != cw {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto an
	}
	j = g
	goto e
am:
	cx = m.G26
	if Z != cx {
		goto ao
	}
	cy = m.G26
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	I = cA
D:
	if I != 0 {
		goto ak
	}
	aa = g
	goto o
an:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	J = g
	ab = a2
	goto B
ao:
	cB = m.G10
	if Z == cB {
		cC = m.G10
		cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
		cE = m.T0[cD].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		I = cE
		goto D
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[116])))
	cH = m.Env.PyObject_Format(m, g, cG)
	a = m.M
	I = cH
	goto D
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cP <= ah {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ+ah<<2))) = v
	K = 0
p:
	if K == 0 {
		s = aC
		goto O
	}
	goto ad
ap:
	ai = m.Env.PyList_Append(m, h, v)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		K = ai
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		K = ai
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = ai
	goto p
}
func Fn11473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, D, a6, q, P, E, Q, F, a7, a8, G, a9, ba, bb, bc int32
	var r, bd, be, bf, H, bg, bh, bi, s, bj, bk, bl, R, S, T, g int32
	var I, U, V, W, t, J, bm, bn, bo, X, Y, bp, bq, c, Z, aa int32
	var ab, ac, ad, br, ae, bs, o, K, af, bt, bu, bv, bw, bx, ag, ah int32
	var u, L, by, bz, bA, ai, aj, bB, bC, h, ak, al, am, bD, bE, k int32
	var an, ao, bF, i, ap, bG, bH, v, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, d, e, f, aD, N, aE, aF, aG, aH, aI, aJ int32
	var aK, bI, bJ, bK, j, aL, bL, l, n, aM, aN, w, aO, aP, x, aQ int32
	var aR, y, aS, aT, O, aU, bM, bN, bO, bP, bQ, z, aV, aW, A, aX int32
	var aY, B, aZ, a0, C, a1, a2, a3, p int32
	var a4, bR, bS int64
	_, _, _, _, _, _ = bc, bf, bl, bs, bx, bQ
	a5 = m.G0
	b = a5 - 160
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	D = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	bR = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 124857
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, r+124398, b+16)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if A == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if B == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a3 = m.G1
	Fn11354(m, a3+88770, 641, a3+1743)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if R != 0 {
		goto E
	}
	O = b + 112 | 4
p:
	aU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aU+109593, b+48)
	a = m.M
	goto a
B:
	H = 0
	bg = m.G1
	bh = Fn11437(m, l3, P, b+112, H, b+144, l2, q, bg+93776, H)
	a = m.M
	if bh < H {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+124398, b+80)
	a = m.M
	goto a
n:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 93776
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, G+109593, b)
	a = m.M
	goto a
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	F = 0
	a7 = m.G1
	a8 = Fn11437(m, l3, P, b+112, F, b+144, l2, q, a7+93776, F)
	a = m.M
	if a8 < F {
		goto a
	}
	goto o
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if S == 0 {
		O = b + 112 | 8
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		O = b + 112 | 12
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	V = b + 116
	W = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[124])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	if J != bm {
		goto I
	}
	X = 24
J:
	Y = *(*int32)(unsafe.Add(a, uint32(t+X)))
	if Y == 0 {
		goto q
	}
	bp = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, V, -2147483646, 0)
	a = m.M
	c = bp
K:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ab = 642
	if c == 0 {
		j = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[126])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[127])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, ae, b+112)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o != 0 {
		goto M
	}
	K = 0
	af = 645
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == K {
		goto N
	}
	d = K
	e = af
	f = 0
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto i
	}
	N = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aF = N
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE
O:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if d == 0 {
		j = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		j = e
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
b:
	aL = m.G1
	Fn11354(m, aL+88770, j, aL+1743)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l = 0
	n = bL
s:
	if n == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y == 0 {
		p = l
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		p = l
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = l
	goto d
G:
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+51173)
	a = m.M
	j = 642
	goto b
q:
	bq = m.Env.PyObject_VectorcallDict(m, t, V, int32(-2147483646), int32(0))
	a = m.M
	c = bq
	goto K
I:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bn&8 == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)+28))
	X = bo
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ag = b + 116
	ah = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[128])))
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[125])))
	if L != by {
		goto P
	}
	ai = 24
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(u+ai)))
	if aj == 0 {
		goto t
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ag, -2147483646, 0)
	a = m.M
	h = bB
R:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	am = 0
	if h != 0 {
		goto S
	}
	d = 0
	e = 645
	f = am
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bu = m.G1
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+71259, b+64)
	a = m.M
	d = K
	e = af
	f = 0
	goto e
t:
	bC = m.Env.PyObject_VectorcallDict(m, u, ag, int32(-2147483646), int32(0))
	a = m.M
	h = bC
	goto R
P:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bz&8 == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ai = bA
	goto Q
S:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[129])))
	k = m.Env.PyUnicode_Join(m, bE, h)
	a = m.M
	if k == 0 {
		d = 0
		e = 645
		f = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[130])))
	if i == 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
U:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[131])))
	v = m.Env.PyObject_VectorcallMethod(m, bH, b+112, int32(-2147483647), i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if v == 0 {
		j = ab
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		n = I
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	n = I
	goto s
T:
	d = k
	e = 642
	f = am
	goto e
}
