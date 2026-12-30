//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p85"
	"unsafe"
)

func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a6, b, aa, s, ab, F, ac, G, ad, H, ae, I, a7, a8, J int32
	var af, K, ag, L, ah, t, a9, ba, bb, N, bc, bd, ai, aj, O, P int32
	var be, Q, R, j, k, bf, bg, bh, bi, ak, c, al, bj, l, bk, bl int32
	var bm, am, an, ao, bn, S, bo, o, ap, aq, bp, bq, br, ar, d, bs int32
	var as, bt, at, bu, bv, e, u, au, bw, bx, T, U, av, aw, ax, ay int32
	var az, p, n, aA, h, aB, aC, aD, aE, V, by, bz, v, w, aF, aG int32
	var aH, aI, bA, bB, aJ, aK, aL, aM, aN, aO, aP, f, g, aQ, aR, W int32
	var bC, x, X, Y, aS, i, y, aT, aU, z, aV, aW, A, aX, aY, q int32
	var B, bD, bE, bF, C, aZ, a0, D, a1, a2, E, a3, a4, a5, r int32
	var bG, bH int64
	_, _ = bb, bF
	Z = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == Z {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 53961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+94797, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a5 = m.G1
	Fn346(m, a5+53936, 157, a5+903)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 53961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24961
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+94797, b+32)
	a = m.M
	goto c
E:
	q = k + 2
	goto b
F:
	q = k + 3
	goto b
G:
	q = l2 + P
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	bm = m.Env.PyObject_HasAttrWithError(m, c, bl)
	a = m.M
	switch bm + 1 {
	case 0:
		f = 166
		g = c
		goto a
	case 1:
		goto I
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	i = c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		r = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		r = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = i
	goto e
q:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		R = l2
		goto K
	}
	O = b + 80 + l2<<2
	P = 0
L:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if be == 0 {
		goto G
	}
	Q = P + 1
	if aj^Q != 3 {
		O = O + 4
		P = Q
		goto L
	}
	R = l2 + Q
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + R<<2
	k = R
M:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		q = k
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bg != 0 {
		goto N
	}
	q = k + 1
	goto b
B:
	N = 0
	bc = m.G1
	bd = Fn430(m, l3, ab, b+64, N, b+80, l2, s, bc+53961, N)
	a = m.M
	if bd < N {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = 0
	a7 = m.G1
	a8 = Fn430(m, l3, ab, b+64, I, b+80, l2, s, a7+53961, I)
	a = m.M
	if a8 < I {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto o
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto p
N:
	bh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bh == 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bi == 0 {
		goto F
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto M
	}
	goto f
r:
	if 1073741823 < X {
		i = x
		goto i
	}
	aS = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS
	if aS != 0 {
		i = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = x
	goto i
s:
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	x = aR
	X = bC
	Y = W
	goto r
a:
	aQ = m.G1
	Fn346(m, aQ+53936, f, aQ+903)
	a = m.M
	aR = 0
	W = g
	goto s
I:
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, S, bo)
	a = m.M
	if o == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		d = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
	d = o
t:
	bs = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if at == 0 {
		goto V
	}
	bu = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bu
W:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto X
	}
	if 1073741823 < u {
		goto u
	}
	au = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = m.G21
	if bw == bx {
		goto Y
	}
	az = b + 68
	p = e
	n = 0
	aA = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn339(m, p, az, aA)
	a = m.M
	if n == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	V = 169
	if h == 0 {
		f = V
		g = c
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[6])))
	v = m.Env.PyUnicode_Join(m, bz, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto aa
	}
	if 1073741823 < w {
		goto w
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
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
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483645), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if aJ == 0 {
		goto ac
	}
	aR = aJ
	W = v
	goto s
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	x = c
	X = an
	Y = c
	goto r
m:
	f = 169
	g = c
	goto a
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ad
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ar = Fn349(m, S)
	a = m.M
	if ar == 0 {
		goto m
	}
	d = ar
	goto t
V:
	bv = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bv
	goto W
z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto m
X:
	aN = 169
	if 1073741823 < u {
		f = aN
		g = c
		goto a
	}
	aO = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		f = aN
		g = c
		goto a
	}
	aP = d
	goto z
Y:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
af:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	az = b + 64
	p = T
	n = U
	aA = 2
	goto Z
aa:
	if 1073741823 < w {
		f = V
		g = c
		goto a
	}
	aM = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM == 0 {
		aP = h
		goto z
	}
	f = V
	g = c
	goto a
ac:
	f = 170
	g = v
	goto a
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bm, bn, ac, G, bo, bp, bq, br, H, ad, bs, bt, ae, bu, I int32
	var af, bv, bw, n, o, ag, bx, by, ah, ai, aj, ak, v, bz, al, am int32
	var an, bA, bB, ao, ap, bC, bD, r, s, d, f, h, c, bE, bF, aq int32
	var bG, J, ar, K, as, L, at, N, au, av, bH, bI, bJ, aw, ax, ay int32
	var az, bK, w, O, aA, bL, aB, bM, P, aC, bN, bO, aD, x, aE, aF int32
	var y, aG, z, aH, aI, aJ, Q, aK, aL, aM, bP, bQ, p, R, aN, aO int32
	var aP, bR, bS, bT, bU, bV, bW, bX, bY, aQ, aR, bZ, q, g, aS, aT int32
	var b0, aU, b1, b2, b3, S, A, T, aV, b4, aW, B, aX, aY, b5, e int32
	var aZ, b6, b7, b8, b9, t, U, a0, a1, ca, a2, cb, cc, cd, ce, cf int32
	var a3, cg, a4, ch, u, a5, ci, a6, a7, a8, a9, C, V, ba, cj, bb int32
	var W, bc, ck, bd, D, be, bf, bg, X, Y, Z, aa, ab, bh, i, j int32
	var k, l, E, cl, bi, F, bj int32
	var cm, cn, bk, bl int64
	var co float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bm {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		bj = 0
	}
D:
	return bj
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn492(m, l0)
	a = m.M
	bj = F
	goto D
a:
	Fn465(m, i)
	a = m.M
	Fn465(m, l)
	a = m.M
	Fn465(m, k)
	a = m.M
	E = 0
	Fn465(m, E)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cl == E {
		F = E
		goto d
	}
	bi = m.G1
	Fn587(m)
	a = m.M
	Fn481(m, bi+17215, j, bi+2093)
	a = m.M
	F = E
	goto d
h:
	bh = 0
	i = bh
	j = aa
	k = ab
	l = bh
	goto a
i:
	i = X
	j = Y
	k = 0
	l = Z
	goto a
o:
	X = c
	Y = 110
	Z = d
	goto i
p:
	i = g
	j = bg
	k = 0
	l = d
	goto a
e:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto E
	}
	bg = 117
	goto p
q:
	aa = 119
	ab = 0
	goto h
r:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		F = a7
		goto d
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	F = a9
	goto d
b:
	h = r
	c = s
F:
	if f != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G30
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE != bF {
		goto H
	}
	if aq <= h {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bG+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar < 1073741824 {
		L = J
		at = ar
		goto s
	}
	N = J
t:
	y = h + 1
	aG = N
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	if z == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G34
	bQ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[8])))
	if aM != bP {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R&1 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		g = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + 1
	g = p
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b0 == 0 {
		goto M
	}
	aU = 112
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = m.Env.PyNumber_Add(m, b2, b3)
	a = m.M
	if S == 0 {
		bg = aU
		goto p
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto N
	}
	i = g
	j = aU
	k = S
	l = d
	goto a
O:
	X = ap
	Y = 117
	Z = ao
	goto i
C:
	if l2 == 0 {
		goto q
	}
	goto r
B:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = bD
	s = ap
	d = ao
	f = bC
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l2 != 0 {
		goto P
	}
	X = an
	Y = 112
	Z = am
	goto i
z:
	bn = m.G5
	if l2 == bn {
		goto Q
	}
	ac = 107
	G = 0
	if l2 == G {
		aa = ac
		ab = G
		goto h
	}
	bo = m.G1
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+32934)
	a = m.M
	aa = ac
	ab = G
	goto h
Q:
	br = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[10])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		ae = H
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[10])))
	ae = bt
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		n = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[10])))
	n = bw
S:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = m.G30
	if ag == bx {
		goto T
	}
	by = m.G31
	if ag != by {
		goto U
	}
T:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah <= 1073741823 {
		goto V
	}
	r = 0
	s = n
	d = o
	f = 0
	goto b
U:
	aj = 110
	ak = 0
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v != 0 {
		goto W
	}
	i = n
	j = aj
	k = ak
	l = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = 0
	r = ai
	s = n
	d = o
	f = ai
	goto b
W:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if al == 0 {
		i = n
		j = aj
		k = ak
		l = v
		goto a
	}
	r = -1
	s = n
	d = v
	f = al
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = bA
	s = an
	d = am
	f = bB
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bK == 0 {
		goto r
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bL
X:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	bM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		aD = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[9])))
	aD = bO
Y:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return w
G:
	au = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		y = h
		aG = au
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bH = m.G25
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn503(m, av, bI)
	a = m.M
	if bJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
	N = L
	goto t
H:
	if aq <= h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		N = K
		goto t
	}
	L = K
	at = as
	goto s
c:
	if q == 0 {
		goto o
	}
	g = q
	goto v
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aa
	}
	aR = aQ
ab:
	bZ = m.Env.PyLong_FromLong(m, aR+1)
	a = m.M
	q = bZ
	goto c
K:
	bW = m.G33
	if aM != bW {
		goto ac
	}
	co = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bX = m.Env.PyFloat_FromDouble(m, base.F64_add(co, float64(1)))
	a = m.M
	q = bX
	goto c
L:
	aO = R & 2
	aP = int32(uint32(R) >> 3)
	if aP == 1 {
		goto Z
	}
	if aP != 2 {
		goto ad
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bk = cm<<30 | cn
	if aO != 0 {
		goto ae
	}
	bl = bk
af:
	bR = m.Env.PyLong_FromLongLong(m, bl+1)
	a = m.M
	q = bR
	goto c
ad:
	bS = m.G34
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	q = bV
	goto c
ae:
	bl = 0 - bk
	goto af
ac:
	bY = m.Env.PyNumber_Add(m, c, p)
	a = m.M
	q = bY
	goto c
aa:
	aR = 0 - aQ
	goto ab
M:
	b5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[9])))
	if e == aZ {
		goto l
	}
	b6 = m.G5
	if e == b6 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G20
	if b7 != b8 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = t & 32
	a0 = int32(uint32(t)>>2) & 7
	if a0 == 1 {
		goto ah
	}
	if a0 != 2 {
		goto ai
	}
	if U == 0 {
		goto aj
	}
	if t&64 != 0 {
		goto ak
	}
	a1 = 28
al:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e+a1))))
	u = ca
g:
	if u == 92 {
		goto l
	}
	goto e
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		aW = T
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = b4
am:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return A
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	h = y
	c = g
	goto F
ag:
	a5 = 0
	ci = m.Env.PyObject_RichCompare(m, e, aZ, int32(2))
	a = m.M
	a6 = Fn586(m, ci)
	a = m.M
	if a5 <= a6 {
		goto an
	}
	i = g
	j = 114
	k = a5
	l = d
	goto a
ai:
	if U == 0 {
		goto ao
	}
	if t&64 != 0 {
		goto ap
	}
	a3 = 28
aq:
	a4 = e + a3
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(a4)))
	u = ch
	goto g
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	u = cf
	goto g
ah:
	if U == 0 {
		goto as
	}
	if t&64 != 0 {
		goto at
	}
	a2 = 28
au:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+a2))))
	u = cb
	goto g
ak:
	a1 = 20
	goto al
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	u = cd
	goto g
at:
	a2 = 20
	goto au
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = cg
	goto ar
ap:
	a3 = 20
	goto aq
an:
	if a6 == 0 {
		goto e
	}
	goto l
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		bb = V
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = cj
av:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bb
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bd = ck
aw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return C
}
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a9, b, ba, L, N, S, bb, bc, l, C, bd, be, bf, D, T int32
	var i, U, bg, bh, j, bi, bj, e, u, V, W, X, bk, O, bl, v int32
	var Y, E, bm, bn, bo, Z, aa, ab, bp, bq, br, ac, g, bs, ad, bt int32
	var ae, bu, bv, d, af, ag, bw, ah, bx, ai, by, bz, h, bA, aj, bB int32
	var ak, bC, bD, q, al, am, bE, bF, P, Q, an, ao, ap, aq, w, ar int32
	var r, as, at, c, au, av, aw, ax, ay, az, bG, bH, bI, bJ, aA, aB int32
	var aC, aD, aE, aF, n, aG, bK, aH, bL, aI, bM, bN, k, bO, aJ, bP int32
	var aK, bQ, bR, o, aL, aM, aN, aO, aP, aQ, bS, bT, x, aR, y, z int32
	var A, aS, aT, F, G, aU, aV, aW, aX, aY, s, t, H, I, aZ, a0 int32
	var J, a1, a2, a3, f, a4, a5, p, K, a6, a7, a8, B int32
	var bU int64
	_, _ = bf, bo
	R = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	ba = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == R {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 62795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 95378
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, E+94797, b)
	a = m.M
b:
	a8 = m.G1
	Fn969(m, a8+62776, 376, a8+4316)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		B = p
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		B = p
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		B = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = p
	goto d
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		p = f
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = f
	goto e
p:
	a3 = m.G1
	Fn969(m, a3+62776, a2, a3+4316)
	a = m.M
	f = 0
	goto a
h:
	a2 = 379
	goto p
f:
	a1 = m.G1
	Fn969(m, a1+62776, J, a1+4316)
	a = m.M
	f = 0
	goto a
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		J = I
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		J = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
	goto f
c:
	if s == 0 {
		J = t
		goto f
	}
	H = s
	I = t
	goto q
r:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	s = aW
	t = aY
	goto c
s:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		s = d
		t = G
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		s = d
		t = G
		goto c
	}
	aW = d
	aX = F
	aY = G
	goto r
i:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		s = y
		t = A
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		s = y
		t = A
		goto c
	}
	aW = y
	aX = z
	aY = A
	goto r
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto G
	}
	if 1073741823 < n {
		goto u
	}
	aG = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[14])))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aI == 0 {
		goto H
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	k = bM
I:
	if k != 0 {
		goto J
	}
	a2 = 381
	goto p
g:
	aE = m.G1
	Fn969(m, aE+62776, 377, aE+4316)
	a = m.M
	p = 0
	goto e
K:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
j:
	bs = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[15])))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ae == 0 {
		goto L
	}
	bu = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	d = bu
M:
	if d != 0 {
		goto N
	}
	F = g
	G = 379
	goto s
O:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ab, bq)
	a = m.M
	if br == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn972(m, O)
	a = m.M
	if ac == 0 {
		goto h
	}
	g = ac
	goto j
Q:
	if l == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	U = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	j = Fn957(m, bh, b+56, 1)
	a = m.M
	if j == 0 {
		goto g
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[12])))
	e = Fn958(m, j, bj)
	a = m.M
	if e == 0 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto v
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	X = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bk, O, bl)
	a = m.M
	if v == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		g = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	g = v
	goto j
n:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	i = D
	goto k
o:
	bb = m.G1
	bc = Fn1066(m, l3, l1+l2<<2, b+56, b+52, l2, L, bb+62795)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < 0 {
		goto Q
	}
	if l2 != 0 {
		i = l
		goto k
	}
	if l != 0 {
		i = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 62795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 95378
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+94797, b+32)
	a = m.M
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
L:
	bv = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	d = bv
	goto M
N:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ai == 0 {
		goto T
	}
	by = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	h = by
U:
	if h != 0 {
		goto V
	}
	H = d
	I = 380
	goto q
T:
	bz = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	h = bz
	goto U
V:
	bA = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ak == 0 {
		goto W
	}
	bC = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	q = bC
X:
	if q != 0 {
		goto Y
	}
	F = h
	G = 380
	goto s
W:
	bD = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	q = bD
	goto X
Y:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G21
	if bE == bF {
		goto Z
	}
	w = d
	ar = b + 60
	r = 0
	as = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	at = 0
	c = Fn965(m, w, ar, as, at)
	a = m.M
	if r == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c == 0 {
		goto h
	}
	bG = m.G12
	if c == bG {
		goto A
	}
	bH = m.G11
	if c == bH {
		goto A
	}
	bI = m.G5
	if c != bI {
		goto ab
	}
A:
	bJ = m.G12
	aF = base.B2i32(c == bJ)
	goto t
Z:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	w = P
	ar = b + 56
	r = Q
	as = 2
	goto aa
ab:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aF = aB
		goto t
	}
	y = aA
	z = c
	A = 379
	goto i
J:
	bO = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aK == 0 {
		goto ae
	}
	bQ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, aJ)
	a = m.M
	o = bQ
af:
	aL = 381
	if o != 0 {
		goto ag
	}
	y = 0
	z = k
	A = aL
	goto i
G:
	if 1073741823 < n {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
H:
	bN = m.Env.PyObject_GetAttr(m, i, aH)
	a = m.M
	k = bN
	goto I
ae:
	bR = m.Env.PyObject_GetAttr(m, e, aJ)
	a = m.M
	o = bR
	goto af
ag:
	aM = m.Env.PyObject_IsInstance(m, k, o)
	a = m.M
	if aM == -1 {
		y = o
		z = k
		A = aL
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bS = m.G12
	bT = m.G11
	if aM != 0 {
		goto ah
	}
	x = bS
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		f = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	f = x
	goto a
ah:
	x = bT
	goto ai
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Z, bm, x, aa, H, ab, I, ac, bn, bo, J, ad, K, ae int32
	var y, bp, bq, br, bs, bt, af, L, N, ag, bu, ah, ai, O, j, k int32
	var bv, bw, bx, by, aj, r, s, ak, bz, bA, al, am, z, bB, an, ao int32
	var c, P, e, d, bC, bD, ap, bE, Q, aq, R, ar, as, S, T, at int32
	var au, bF, bG, bH, av, aw, ax, ay, A, g, az, aA, aB, bI, U, bJ int32
	var t, aC, aD, bK, bL, bM, aE, f, bN, bO, V, W, aF, aG, aH, aI int32
	var l, h, aJ, aK, bP, i, aL, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, X, n, Y, o, u, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, p, q, ba, bb, C, bc, bd, D, be, bf, v int32
	var E, bQ, bR, bS, F, bg, bh, G, bi, bj, bk, w int32
	var bT int64
	_, _ = br, bS
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	bT = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto o
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 23656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+94797, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	bk = m.G1
	Fn969(m, bk+23637, 541, bk+4316)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 23656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+94797, b+32)
	a = m.M
	goto b
G:
	v = j + 2
	goto a
H:
	v = j + 3
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = m.G30
	if ak == bz {
		goto I
	}
	bA = m.G31
	if ak != bA {
		goto J
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		am = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	am = 0
K:
	ao = 0
	c = s
	P = am
L:
	e = ao
	d = 0
h:
	if P != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != bD {
		goto N
	}
	if ap <= e {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq < 1073741824 {
		as = aq
		S = Q
		goto q
	}
	T = Q
r:
	A = e + 1
	g = T
O:
	if d == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, U, bJ)
	a = m.M
	if t == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		f = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	f = t
s:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G21
	if bN == bO {
		goto Q
	}
	l = f
	h = 0
	aJ = -2147483647
	aK = b + 68
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[23])))
	if i == 0 {
		aT = l
		aU = h
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
T:
	B = m.Env.PyObject_Vectorcall(m, l, aK, aJ, i)
	a = m.M
	if h == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if B != 0 {
		goto U
	}
	aS = 0
	aT = aS
	aU = aS
S:
	X = 545
	n = aT
	Y = g
	o = aU
	u = c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	a7 = X
	a8 = Y
V:
	a9 = m.G1
	Fn969(m, a9+23637, a7, a9+4316)
	a = m.M
	p = a8
	q = 0
x:
	if p == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = q
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		w = q
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = q
	goto d
y:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto W
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
X:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if bu == 0 {
		v = L
		goto a
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto X
	}
	O = ah
W:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = O
	k = b + 56 + O<<2
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		v = j
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto Z
	}
	v = j + 1
	goto a
D:
	bs = m.G1
	bt = Fn1066(m, l3, aa, b+64, b+56, l2, x, bs+23656)
	a = m.M
	if bt < 0 {
		goto b
	}
	goto y
o:
	if l2 != 2 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bn = m.G1
	bo = Fn1066(m, l3, aa, b+64, b+56, l2, x, bn+23656)
	a = m.M
	if bo < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto p
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto H
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto Y
	}
	goto e
z:
	a0 = 0
	X = aX
	n = a0
	Y = aY
	o = a0
	u = aZ
	goto v
J:
	z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if z == 0 {
		a7 = 544
		a8 = 0
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if an != 0 {
		ao = -1
		c = z
		P = an
		goto L
	}
	aX = 544
	aY = 0
	aZ = z
	goto z
ae:
	aX = 545
	aY = g
	aZ = c
	goto z
f:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		p = d
		q = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	p = d
	q = r
	goto x
M:
	at = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if at != 0 {
		A = e
		g = at
		goto O
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto f
	}
	bF = m.G25
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn993(m, au, bG)
	a = m.M
	if bH != 0 {
		goto af
	}
	av = 0
	X = 544
	n = av
	Y = d
	o = av
	u = c
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	T = S
	goto r
N:
	if ap <= e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+e<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		T = R
		goto r
	}
	as = ar
	S = R
	goto q
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	goto ae
P:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aD, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn972(m, U)
	a = m.M
	if aE == 0 {
		goto B
	}
	f = aE
	goto s
Q:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = V
	h = W
	aJ = 2
	aK = b + 64
	goto R
U:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		e = A
		d = g
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		e = A
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	d = g
	goto h
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, c, a4, G, H, U, a5, a6, n, A, a7, a8, a9, B, V int32
	var b, ba, W, X, Y, C, bb, bc, bd, Z, aa, ab, be, p, bf, I int32
	var bg, bh, bi, bj, ac, f, bk, bl, bm, bn, bo, J, ad, ae, af, ag int32
	var bp, q, bq, K, br, bs, bt, bu, ah, g, bv, bw, bx, by, bz, L int32
	var ai, aj, ak, al, bA, r, bB, N, bC, bD, bE, bF, am, h, bG, bH int32
	var bI, bJ, bK, O, an, ao, ap, aq, bL, s, bM, P, bN, bO, bP, bQ int32
	var ar, i, bR, bS, bT, bU, bV, Q, as, at, au, av, aw, ax, bW, bX int32
	var ay, az, bY, bZ, aA, aB, aC, b0, b1, aD, b2, d, aE, aF, D, b3 int32
	var b4, aG, aH, aI, b5, b6, aJ, aK, aL, b7, b8, aM, aN, b9, ca, aO int32
	var R, aP, aQ, cb, cc, t, aR, aS, aT, aU, aV, aW, E, j, k, l int32
	var o, u, v, w, aX, S, x, y, aY, aZ, e, F, a0, a1, a2, z int32
	var cd int64
	_, _ = a9, bd
	T = 0
	a3 = m.G0
	c = a3 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	a4 = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cd
	if l3 == T {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 60347
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 95378
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, C+94797, c)
	a = m.M
d:
	a2 = m.G1
	Fn4355(m, a2+60333, 26, a2+2115)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if F == 0 {
		z = e
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		z = e
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		z = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = e
	goto f
H:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
I:
	be = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[25])))
	bf = m.G5
	if p == bf {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G33
	if I == bg {
		goto i
	}
	bh = m.G34
	if I != bh {
		goto J
	}
	if b == p {
		goto a
	}
i:
	ac = 30
	f = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	if f == 0 {
		E = ac
		goto g
	}
	bk = m.G12
	if f == bk {
		goto r
	}
	bl = m.G11
	if f == bl {
		goto r
	}
	bm = m.G5
	if f != bm {
		goto K
	}
r:
	bn = m.G12
	J = base.B2i32(f == bn)
L:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	af = 0
	if J < af {
		j = af
		k = b
		l = ac
		goto c
	}
	ag = J
M:
	if ag != 0 {
		goto a
	}
	bp = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[26])))
	bq = m.G5
	if q == bq {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = m.G33
	if K == br {
		goto h
	}
	bs = m.G34
	if K != bs {
		goto N
	}
	if b != q {
		goto h
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		e = aU
		goto b
	}
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aW
	goto b
O:
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
k:
	ba = m.G5
	if b != ba {
		goto H
	}
	W = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		e = W
		goto b
	}
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	e = Y
	goto b
p:
	if l2 != 1 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	b = B
	goto k
q:
	a5 = m.G1
	a6 = Fn4402(m, l3, l1+l2<<2, c+64, c+76, l2, G, a5+60347)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a6 < 0 {
		goto O
	}
	if l2 != 0 {
		b = n
		goto k
	}
	if n != 0 {
		b = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 60347
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 95378
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+94797, c+32)
	a = m.M
	goto d
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	goto q
l:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		e = y
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = y
	goto b
e:
	Fn4343(m, v)
	a = m.M
	Fn4343(m, u)
	a = m.M
	aX = m.G1
	Fn4355(m, aX+60333, w, aX+2115)
	a = m.M
	S = 0
	if o == S {
		e = S
		goto b
	}
	x = o
	y = S
	goto l
c:
	o = 0
	u = j
	v = k
	w = l
	goto e
g:
	j = 0
	k = b
	l = E
	goto c
J:
	bi = m.G20
	if I != bi {
		goto i
	}
	if b == p {
		goto a
	}
	bj = m.Env.PyUnicode_Equal(m, b, p)
	a = m.M
	ag = base.B2i32(bj != 0)
	goto M
K:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bo
	goto L
t:
	if al != 0 {
		goto a
	}
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[27])))
	bB = m.G5
	if r == bB {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = m.G33
	if N == bC {
		goto m
	}
	bD = m.G34
	if N != bD {
		goto R
	}
	if b == r {
		goto a
	}
m:
	am = 30
	h = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	if h == 0 {
		E = am
		goto g
	}
	bG = m.G12
	if h == bG {
		goto u
	}
	bH = m.G11
	if h == bH {
		goto u
	}
	bI = m.G5
	if h != bI {
		goto S
	}
u:
	bJ = m.G12
	O = base.B2i32(h == bJ)
T:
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
	ap = 0
	if O < ap {
		j = ap
		k = b
		l = am
		goto c
	}
	aq = O
U:
	if aq != 0 {
		goto a
	}
	bL = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	bM = m.G5
	if s == bM {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G33
	if P == bN {
		goto n
	}
	bO = m.G34
	if P != bO {
		goto V
	}
	if b == s {
		goto a
	}
n:
	ar = 30
	i = m.Env.PyObject_RichCompare(m, b, s, int32(2))
	a = m.M
	if i == 0 {
		E = ar
		goto g
	}
	bR = m.G12
	if i == bR {
		goto w
	}
	bS = m.G11
	if i == bS {
		goto w
	}
	bT = m.G5
	if i != bT {
		goto W
	}
w:
	bU = m.G12
	Q = base.B2i32(i == bU)
X:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	au = 0
	if Q < au {
		j = au
		k = b
		l = ar
		goto c
	}
	av = Q
Y:
	if av != 0 {
		goto a
	}
	aw = 0
	ax = 30
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[29])))
	ay = Fn4403(m, b, bX)
	a = m.M
	if ay < aw {
		j = aw
		k = b
		l = ax
		goto c
	}
	if ay != 0 {
		goto a
	}
	az = 0
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[30])))
	aA = Fn4403(m, b, bZ)
	a = m.M
	if aA < az {
		j = az
		k = b
		l = ax
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if aA != 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = m.G34
	if b0 != b1 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if aD <= 1073741823 {
		goto aa
	}
	d = b
z:
	if d != 0 {
		goto ab
	}
	aE = 0
	j = aE
	k = aE
	l = 39
	goto c
h:
	ah = 30
	g = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	if g == 0 {
		E = ah
		goto g
	}
	bv = m.G12
	if g == bv {
		goto A
	}
	bw = m.G11
	if g == bw {
		goto A
	}
	bx = m.G5
	if g != bx {
		goto ac
	}
A:
	by = m.G12
	L = base.B2i32(g == by)
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ak = 0
	if L < ak {
		j = ak
		k = b
		l = ah
		goto c
	}
	al = L
	goto t
N:
	bt = m.G20
	if K != bt {
		goto h
	}
	if b == q {
		goto a
	}
	bu = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	al = base.B2i32(bu != 0)
	goto t
ac:
	bz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = bz
	goto ad
R:
	bE = m.G20
	if N != bE {
		goto m
	}
	if b == r {
		goto a
	}
	bF = m.Env.PyUnicode_Equal(m, b, r)
	a = m.M
	aq = base.B2i32(bF != 0)
	goto U
S:
	bK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	O = bK
	goto T
V:
	bP = m.G20
	if P != bP {
		goto n
	}
	if b == s {
		goto a
	}
	bQ = m.Env.PyUnicode_Equal(m, b, s)
	a = m.M
	av = base.B2i32(bQ != 0)
	goto Y
W:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	Q = bV
	goto X
Z:
	b2 = m.Env.PyNumber_Long(m, b)
	a = m.M
	d = b2
	goto z
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
	d = b
	goto z
ab:
	aF = 0
	D = 40
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[31])))
	aG = Fn4404(m, d, b4)
	a = m.M
	if !(aF <= aG) {
		o = d
		u = aF
		v = 0
		w = D
		goto e
	}
	if aG != 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ae:
	aI = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[32])))
	aJ = Fn4405(m, d, b6, 204)
	a = m.M
	if aI <= aJ {
		goto af
	}
	o = d
	u = d
	v = aI
	w = D
	goto e
D:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		x = d
		y = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	x = d
	y = t
	goto l
C:
	cc = m.G11
	t = cc
	goto D
af:
	aK = 1
	if aJ != 0 {
		R = aK
		goto o
	}
	aL = 0
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[33])))
	aM = Fn4405(m, d, b8, 205)
	a = m.M
	if aL <= aM {
		goto ag
	}
	o = d
	u = d
	v = aL
	w = D
	goto e
o:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cb = m.G12
	if R == 0 {
		t = cb
		goto D
	}
	goto C
ag:
	if aM != 0 {
		R = aK
		goto o
	}
	aN = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	aO = Fn4405(m, d, ca, 304)
	a = m.M
	if !(aN <= aO) {
		o = d
		u = d
		v = aN
		w = D
		goto e
	}
	R = base.B2i32(aO != 0)
	goto o
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bQ, b, d, bR, bS, bT, bU, bV, i, at, bW, bX, bY, H, bZ, b0 int32
	var au, av, I, b1, aw, J, K, ab, ax, ay, b2, ac, g, j, b3, az int32
	var b4, ad, aA, ae, aB, af, aC, ag, q, aD, ah, aE, aF, b5, b6, b7 int32
	var r, aG, aH, aI, aJ, aK, c, h, aL, aM, aN, b8, b9, aO, aP, L int32
	var aQ, ca, aR, ai, aS, aT, u, cb, cc, cd, ce, aj, aU, aV, cf, cg int32
	var ch, N, aW, ak, aX, al, aY, aZ, v, w, a0, a1, e, a2, a3, ci int32
	var am, k, x, a4, cj, ck, a5, a6, a7, a8, a9, y, z, O, ba, bb int32
	var P, bc, bd, s, be, an, cl, cm, f, bf, bg, bh, bi, cn, co, bj int32
	var Q, bk, ao, bl, bm, bn, t, bo, bp, cp, cq, ap, aq, bq, br, R int32
	var S, bs, bt, T, U, bu, bv, bw, bx, cr, by, bz, cs, ct, cu, bA int32
	var bB, bC, bD, A, B, bE, C, D, E, F, G, V, W, X, Y, Z int32
	var bF, bG, l, n, o, p, bH, bI, bJ, bK, bL, bM, bN, bO, ar, cv int32
	var bP, aa, as int32
	_, _, _, _ = bY, ce, ch, cu
	bQ = m.G0
	b = bQ - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bR {
	case 0:
		goto H
	case 1:
		goto I
	default:
		as = 0
	}
q:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	as = aa
	goto q
a:
	ar = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cv == ar {
		aa = ar
		goto c
	}
	bP = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, bP+31976, 263, bP+1187)
	a = m.M
	aa = ar
	goto c
d:
	if l == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
r:
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		l = V
		n = W
		o = Y
		p = Z
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		l = V
		n = W
		o = Y
		p = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = V
	n = W
	o = Y
	p = Z
	goto d
e:
	if E == 0 {
		l = C
		n = D
		o = F
		p = G
		goto d
	}
	V = C
	W = D
	X = E
	Y = F
	Z = G
	goto r
b:
	bE = 0
	C = A
	D = bE
	E = h
	F = bE
	G = B
	goto e
s:
	C = 0
	D = bA
	E = bB
	F = bC
	G = bD
	goto e
t:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	cr = Fn4656(m)
	a = m.M
	if cr != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	by = m.G1
	if k != 0 {
		goto K
	}
	bz = 24961
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by + bz
	cs = m.G24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, by+48057, b+48)
	a = m.M
J:
	bA = 0
	bB = h
	bC = k
	bD = 0
	goto s
f:
	bu = 0
	bA = bu
	bB = T
	bC = bu
	bD = U
	goto s
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G31
	if aN == b8 {
		goto M
	}
	b9 = m.G30
	if aN != b9 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		u = aO
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ca
O:
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aS <= 1073741823 {
		al = ai
		aY = L
		aZ = aS
		goto x
	}
	v = ai
	w = L
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		y = v
		z = w
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a7 = c
		a8 = v
		a9 = w
		goto z
	}
	y = v
	z = w
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	if O == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if P == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = be + 1
P:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	f = m.Env.PyObject_VectorcallMethod(m, cm, b+56, int32(-2147483647), an)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if f == 0 {
		T = h
		U = an
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + 1
Q:
	bi = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bj = 0
	Q = m.Env.PyObject_VectorcallMethod(m, co, b+56, int32(-2147483646), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	ao = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		bm = ao
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl
R:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if Q == 0 {
		T = h
		U = bj
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bo + 1
S:
	bp = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ap = 0
	aq = m.Env.PyObject_VectorcallMethod(m, cq, b+56, int32(-2147483646), ap)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if aq == 0 {
		A = Q
		B = ap
		goto b
	}
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto T
	}
	C = Q
	D = 0
	E = h
	F = aq
	G = ap
	goto e
h:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aa = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aa = aK
	goto c
D:
	aE = m.T0[ah].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aE != 0 {
		c = aE
		h = q
		aL = aD
		aM = ah
		goto v
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		r = q
		goto h
	}
	b5 = m.G25
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = Fn4504(m, aF, b6)
	a = m.M
	if b7 != 0 {
		goto U
	}
	T = q
	U = 0
	goto f
o:
	b3 = m.G30
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac != b3 {
		goto V
	}
	if az <= j {
		r = g
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b4+j<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aA < 1073741824 {
		af = ad
		aC = aA
		goto E
	}
	ag = ad
F:
	c = ag
	h = g
	aL = j + 1
	aM = 0
	goto v
I:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	if l2 == ab {
		T = K
		U = ab
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ay != 0 {
		q = K
		aD = ax
		ah = ay
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ac = b2
	g = K
	j = ax
	goto o
H:
	bS = m.G5
	if l2 == bS {
		goto W
	}
	if l2 == 0 {
		goto a
	}
	bT = m.G1
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+32934)
	a = m.M
	goto a
W:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		at = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = at + 85806
		bW = m.G37
		bX = *(*int32)(unsafe.Add(a, uint32(bW)))
		bY = m.Env.PyErr_Format(m, bX, at+9457, b)
		a = m.M
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = m.G30
	if H == bZ {
		goto X
	}
	b0 = m.G31
	if H != b0 {
		goto Y
	}
X:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		ac = H
		g = i
		j = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	ac = H
	g = i
	j = au
	goto o
Y:
	I = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if I == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	if aw != 0 {
		q = I
		aD = -1
		ah = aw
		goto D
	}
	J = 0
	V = J
	W = J
	X = I
	Y = J
	Z = J
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
	ag = af
	goto F
V:
	if az <= j {
		r = g
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+j<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		ag = ae
		goto F
	}
	af = ae
	aC = aB
	goto E
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	r = q
	goto h
z:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	y = a8
	z = a9
	goto g
N:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto Z
	}
	A = c
	B = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
	v = al
	w = aY
	goto y
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= aX {
		v = ak
		w = N
		goto y
	}
	al = ak
	aY = N
	aZ = aX
	goto x
w:
	if u < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cb = m.G1
	cc = m.G24
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+94881, b+16)
	a = m.M
	A = c
	B = 0
	goto b
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	u = aT
	goto w
ac:
	aj = 0
	if u < aj {
		A = c
		B = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aU = m.G1
	if u == 1 {
		goto ad
	}
	aV = 24961
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aV
	cf = m.G24
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aU+48057, b+32)
	a = m.M
	A = c
	B = aj
	goto b
ad:
	aV = 95378
	goto ae
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	k = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bv = 0
		goto t
	}
	x = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bv = 1
		goto t
	}
	a4 = 0
	cj = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ck = Fn4653(m, cj, 2)
	a = m.M
	if ck < a4 {
		C = a4
		D = x
		E = h
		F = k
		G = e
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		y = x
		z = k
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		y = x
		z = k
		goto g
	}
	a7 = e
	a8 = x
	a9 = k
	goto z
T:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = R
	goto q
K:
	bz = 95378
	goto L
}
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, aX, b, aY, I, J, Z, K, aZ, a0, k, x, a1, a2, a3, y int32
	var aa, f, q, r, a4, L, l, a5, ab, N, z, a6, a7, a8, ac, ad int32
	var ae, O, af, a9, g, h, i, ba, ag, bb, ah, bc, bd, d, be, ai int32
	var bf, aj, bg, bh, s, ak, al, P, am, an, ao, ap, aq, ar, Q, bi int32
	var bj, bk, R, t, as, bl, at, bm, bn, e, bo, au, bp, av, bq, br int32
	var S, aw, ax, bs, T, bt, bu, bv, bw, bx, A, ay, az, aA, by, U int32
	var aB, bz, bA, aC, bB, bC, bD, aD, bE, V, bF, bG, c, W, bH, aE int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, u, bT, bU, bV, B int32
	var v, C, aF, aG, n, aH, bW, bX, bY, aI, aJ, aK, aL, aM, bZ, o int32
	var j, D, aN, aO, E, aP, aQ, aR, X, F, G, aS, aT, p, H, aU int32
	var aV, aW, w int32
	var b0 int64
	_, _ = a3, a8
	Y = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	aY = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	if l3 == Y {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 95378
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, z+94797, b)
	a = m.M
a:
	aW = m.G1
	Fn5134(m, aW+77867, 1044, aW+2003)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
n:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[39])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto w
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	d = bc
x:
	if d == 0 {
		goto o
	}
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[40])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto y
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	s = bg
z:
	if s == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if h == P {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if i == 0 {
		c = s
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		c = s
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		c = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = s
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G20
	if W != bH {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	n = c
C:
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = Fn5348(m, b+56, 3, bY+36, aI<<25>>31+int32(uint32(aI)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ != 0 {
		goto D
	}
	o = 1052
	j = c
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aR = m.G1
	Fn5134(m, aR+77867, o, aR+2003)
	a = m.M
	X = 0
	if j == X {
		p = X
		goto i
	}
	F = X
	G = j
E:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		p = F
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		p = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = F
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		w = p
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		w = p
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		w = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = p
	goto c
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
G:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
H:
	a9 = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	g = l
	h = O
	i = a9
	goto n
I:
	if k == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	L = a4
J:
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto K
	}
	a5 = m.G5
	if l != a5 {
		goto F
	}
K:
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ab != 0 {
		L = ab
		goto J
	}
	N = 0
	g = N
	h = N
	i = N
	goto n
l:
	if l2 != 1 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	f = y
	goto j
m:
	K = 0
	aZ = m.G1
	a0 = Fn5294(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, aZ+77959, K)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < K {
		goto I
	}
	if l2 != 0 {
		f = k
		goto j
	}
	if k != 0 {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+94797, b+32)
	a = m.M
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto m
w:
	bd = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	d = bd
	goto x
N:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5125(m, t, bT, bU, bV)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5125(m, r, h, g, i)
	a = m.M
	v = 0
	C = 1049
	if B == v {
		o = C
		j = v
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		o = C
		j = v
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		o = C
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = C
	j = v
	goto b
o:
	Fn5093(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bi = m.G4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn5124(m, r, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	Fn5125(m, r, h, g, i)
	a = m.M
	o = 1046
	j = Q
	goto b
y:
	bh = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	s = bh
	goto z
O:
	R = m.G1
	Fn5134(m, R+77867, 1046, R+2003)
	a = m.M
	Fn5345(m, r, b+88, b+92, b+84)
	a = m.M
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, t, b+80, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if at == 0 {
		goto P
	}
	bm = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	e = bm
Q:
	if e == 0 {
		goto q
	}
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[43])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto R
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	S = bq
S:
	if S == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5093(m, bs)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5093(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5093(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	aD = S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5093(m, bE)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5093(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5093(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn5125(m, r, h, g, i)
	a = m.M
	c = aD
	goto d
P:
	bn = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	e = bn
	goto Q
q:
	Fn5093(m, e)
	a = m.M
	bv = m.G4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn5124(m, t, bw)
	a = m.M
	if bx == 0 {
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ay
	if A == ay {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	by = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		aC = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[44])))
	aC = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5125(m, t, bB, bC, bD)
	a = m.M
	aD = aC
	goto T
R:
	br = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	S = br
	goto S
A:
	bI = m.G34
	if W != bI {
		goto V
	}
	bJ = m.G34
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = bL
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u != 0 {
		n = u
		goto C
	}
	o = 1052
	j = c
	goto b
V:
	bM = m.G33
	if W == bM {
		bN = m.G33
		bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
		bP = m.T0[bO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = bP
		goto s
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[45])))
	bS = m.Env.PyObject_Format(m, c, bR)
	a = m.M
	u = bS
	goto s
D:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	F = bZ
	G = c
	goto E
}
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ba, b, X, I, J, Y, K, Z, L, aa, bb, bc, ab, bd, ac int32
	var be, ad, t, bf, N, bg, u, ae, O, P, af, Q, ag, bh, ah, bi int32
	var ai, l, bj, aj, ak, bk, bl, bm, c, bn, bo, d, bp, bq, br, al int32
	var am, bs, v, bt, w, bu, bv, x, y, an, ao, bw, bx, R, h, ap int32
	var by, S, bz, n, aq, ar, bA, bB, bC, as, e, bD, at, bE, au, bF int32
	var bG, g, av, bH, aw, bI, ax, bJ, bK, i, bL, bM, T, U, ay, az int32
	var aA, aB, o, aC, j, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, p, z, k, V, aP, aQ, aR, aS, aT, W, q, r, aU, aV, f int32
	var A, aW, aX, B, aY, aZ, C, a0, a1, a2, D, bN, bO, bP, E, a3 int32
	var a4, F, a5, a6, G, a7, a8, a9, s int32
	var bQ, bR int64
	_, _, _ = bj, bm, bP
	H = 0
	ba = m.G0
	b = ba - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == H {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	bj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aj = l + 7248
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto H
	}
	ak = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, l+94797, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	a9 = m.G1
	Fn5477(m, a9+57744, 381, a9+3391)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 57762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, D+94797, b+32)
	a = m.M
	goto e
a:
	bn = m.G12
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == bn {
		goto s
	}
	bp = m.G11
	if c == bp {
		goto s
	}
	bq = m.G5
	if c != bq {
		goto J
	}
s:
	br = m.G12
	am = base.B2i32(c == br)
K:
	bs = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[48])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == 0 {
		goto L
	}
	if w == 0 {
		goto M
	}
	bu = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	x = bu
N:
	if x == 0 {
		goto h
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto O
	}
	an = 0
	p = x
	z = an
	k = an
	V = 382
t:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aT = m.G1
	Fn5477(m, aT+57744, V, aT+3391)
	a = m.M
	W = 0
	if z == W {
		f = W
		goto d
	}
	q = z
	r = W
v:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		f = r
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		f = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = r
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		s = f
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		s = f
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		s = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = f
	goto c
n:
	switch l2 + -2 {
	case 0:
		O = H
		goto w
	case 1:
		goto P
	default:
		goto E
	}
o:
	bb = m.G1
	bc = Fn5627(m, l3, l1+l2<<2, b+80, b+64, l2, I, bb+57762)
	a = m.M
	if bc < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		t = ab
		goto Q
	}
	bd = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ac {
		goto R
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	t = ad
Q:
	if 1 < uint32(l2) {
		c = t
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bf == 0 {
		a2 = l2
		goto r
	}
	N = l2 + 1
	if N == 2 {
		c = t
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bg == 0 {
		a2 = N
		goto r
	}
	c = t
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		c = O
		goto a
	}
	bh = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto X
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	c = ai
	goto a
P:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	O = u
	goto w
F:
	aj = l + 7675
	goto G
H:
	ak = 2
	goto I
h:
	aO = m.G1
	Fn5477(m, aO+57744, 382, aO+3391)
	a = m.M
	f = 0
	goto d
J:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto h
	}
	am = al
	goto K
x:
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	S = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50])))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, S, bz)
	a = m.M
	if n == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	e = n
y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto aa
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bF
ab:
	av = 383
	if g != 0 {
		goto ac
	}
	p = e
	z = h
	k = 0
	V = av
	goto t
L:
	if w == 0 {
		goto ad
	}
	bw = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	R = bw
ae:
	if R == 0 {
		goto h
	}
	h = R
	goto x
M:
	bv = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	x = bv
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	h = y
	goto x
ad:
	bx = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	R = bx
	goto ae
l:
	aN = m.G1
	Fn5477(m, aN+57744, 383, aN+3391)
	a = m.M
	q = h
	r = 0
	goto v
Z:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn5484(m, S)
	a = m.M
	if as == 0 {
		goto l
	}
	e = as
	goto y
aa:
	bG = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bG
	goto ab
ac:
	bH = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[52])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ax == 0 {
		goto ah
	}
	bJ = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	i = bJ
ai:
	if i == 0 {
		p = e
		z = h
		k = g
		V = av
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G21
	if bL == bM {
		goto aj
	}
	o = e
	aC = b + 80 | 4
	j = 0
	aD = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aE = Fn5470(m, o, aC, aD)
	a = m.M
	if j == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aE != 0 {
		q = h
		r = aE
		goto v
	}
	goto l
ah:
	bK = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	i = bK
	goto ai
aj:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
al:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
am:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = T
	aC = b + 80
	j = U
	aD = 5
	goto ak
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, a3, b, d, a4, a5, K, a6, a7, a8, a9, h, L, ba, bb, bc int32
	var N, bd, be, bf, A, O, P, B, Q, l, R, bg, bh, bi, bj, S int32
	var bk, bl, bm, T, e, n, bn, bo, C, D, U, V, W, X, i, Y int32
	var o, Z, bp, f, aa, ab, ac, ad, ae, af, bq, br, bs, bt, ag, s int32
	var ah, ai, aj, ak, al, bu, am, t, an, bv, bw, bx, ao, by, bz, g int32
	var bA, bB, E, F, ap, aq, ar, as, at, j, au, p, bC, bD, q, av int32
	var aw, ax, ay, az, aA, aB, aC, G, aD, aE, u, v, aF, aG, H, aH int32
	var bE, aI, bF, aJ, aK, I, aL, bG, bH, k, bI, aM, aN, bJ, bK, bL int32
	var bM, r, aO, aP, aQ, aR, aS, w, aT, aU, J, aV, aW, bN, aX, aY int32
	var bO, x, y, aZ, a0, c, bP, a1, bQ, a2 int32
	_, _, _, _ = bc, bi, bx, bL
	z = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		a2 = z
	}
E:
	m.G0 = b + 80
	return a2
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = bQ
	goto E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5488(m, l0)
	a = m.M
	goto c
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bP == 0 {
		goto b
	}
	a1 = m.G1
	Fn5644(m)
	a = m.M
	Fn5477(m, a1+51764, c, a1+3391)
	a = m.M
	goto b
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		c = y
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
j:
	I = aJ
	aL = aK
k:
	switch I {
	case 0:
		goto F
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	aL = bN
	goto k
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		aI = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = bE
H:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	aJ = 0
	aK = u
	goto j
I:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
e:
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto G
	}
	c = 491
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if t != 0 {
		goto J
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 6932
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, an+55760, b+32)
	a = m.M
	c = 490
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if aj == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = bu
	goto l
K:
	aJ = 1
	aK = z
	goto j
L:
	s = 489
	if e == 0 {
		c = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
D:
	if l2 != 0 {
		goto K
	}
	c = 493
	goto a
C:
	if l2 != 0 {
		goto e
	}
	c = 490
	goto a
B:
	a5 = m.G5
	if l2 == a5 {
		goto M
	}
	K = 486
	if l2 == 0 {
		c = K
		goto a
	}
	a6 = m.G1
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+32934)
	a = m.M
	c = K
	goto a
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if h == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = L + 51033
		ba = m.G16
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, L+55760, b)
		a = m.M
		c = 487
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
N:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if A == 0 {
		c = 487
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	B = m.Env.PyObject_Size(m, A)
	a = m.M
	if B == -1 {
		c = 488
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 49338
		bg = m.G16
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, R+55760, b+16)
		a = m.M
		c = 489
		goto a
	}
	bj = m.G5
	if l == bj {
		am = Q
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		T = B
		e = l
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	T = bk
	e = bm
O:
	n = m.Env.PyLong_FromSsize_t(m, T)
	a = m.M
	if n == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G21
	if bn == bo {
		goto P
	}
	i = 0
	Y = b + 68
	o = e
	Z = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	f = Fn5470(m, o, Y, Z)
	a = m.M
	if i == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if f != 0 {
		goto R
	}
	c = 489
	goto a
P:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	i = D
	Y = b + 64
	o = C
	Z = 3
	goto Q
R:
	bq = m.G12
	if f == bq {
		goto s
	}
	br = m.G11
	if f == br {
		goto s
	}
	bs = m.G5
	if f != bs {
		goto U
	}
s:
	bt = m.G12
	aj = base.B2i32(f == bt)
	goto m
U:
	ag = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ag {
		aj = ag
		goto m
	}
	x = f
	y = 489
	goto i
J:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		g = t
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+20))
	g = bz
V:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G21
	if bA == bB {
		goto W
	}
	at = b + 68
	j = 0
	au = -2147483646
	p = g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	q = Fn5470(m, p, at, au)
	a = m.M
	if j == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	az = 490
	if q == 0 {
		c = az
		goto a
	}
	aA = Fn5642(m, l0, q, b+76)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aA == 1 {
		goto I
	}
	if aA != 0 {
		c = az
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto e
W:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	at = b + 64
	j = F
	au = 3
	p = E
	goto X
x:
	x = k
	y = 493
	goto i
aa:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		goto b
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aY + 1
	goto b
F:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bG == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = m.Env.PyLong_FromSsize_t(m, bH)
	a = m.M
	if k == 0 {
		c = 493
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(bI)+24))
	if aM == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 40170
		bJ = m.G16
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aN+55760, b+48)
		a = m.M
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = Fn5703(m, aM, bM, k)
	a = m.M
	if r == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aQ = Fn5642(m, l0, r, b+76)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aQ == 1 {
		goto ab
	}
	if aQ != 0 {
		c = 493
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = 1
	goto k
ab:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn6486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, E, ag, N, ah, O, ai, P, bf, bg, Q, aj, R int32
	var ak, F, bh, bi, bj, S, bk, bl, al, T, U, am, bm, an, ao, V int32
	var o, p, bn, bo, bp, bq, ap, W, X, Y, w, aq, G, br, bs, x int32
	var bt, y, d, ar, bu, as, bv, at, bw, bx, e, au, av, by, bz, c int32
	var aw, Z, ax, ay, az, aA, aB, k, bA, bB, f, j, z, aa, bC, q int32
	var aC, aD, A, r, aE, aF, aG, aH, bD, bE, ab, ac, aI, aJ, aK, aL int32
	var B, aM, ad, aN, s, aO, aP, aQ, aR, aS, aT, ae, aU, aV, aW, aX int32
	var aY, l, n, g, h, i, aZ, t, u, v, a0, a1, a2, a3, H, a4 int32
	var a5, I, a6, a7, C, J, bF, bG, bH, K, a8, a9, L, ba, bb, bc int32
	var D int32
	var bI int64
	_, _ = bj, bH
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bI = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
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
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 40394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24961
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, F+94797, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bc = m.G1
	Fn6298(m, bc+40369, 697, bc+1266)
	a = m.M
	D = 0
f:
	m.G0 = b + 96
	return D
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 40394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24961
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+94797, b+32)
	a = m.M
	goto d
C:
	C = o + 2
	goto c
D:
	C = o + 3
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	w = 699
	aq = m.Env.PyObject_Size(m, X)
	a = m.M
	if aq == -1 {
		goto o
	}
	G = m.Env.PyLong_FromSsize_t(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bs = m.G34
	if br == bs {
		d = G
		goto E
	}
	x = 0
	bt = Fn6487(m, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt < x {
		goto F
	}
	d = y
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[56])))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if at == ar {
		goto G
	}
	bw = m.T0[at].(func(*base.Module, int32, int32) int32)(m, W, as)
	a = m.M
	e = bw
H:
	au = 700
	if e == 0 {
		l = d
		n = au
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto i
	}
	Z = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		ay = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax
J:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if c == 0 {
		l = d
		n = au
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = Fn6429(m, c, d)
	a = m.M
	if aA <= aB {
		goto K
	}
	g = c
	h = d
	i = 701
a:
	aZ = m.G1
	Fn6298(m, aZ+40369, i, aZ+1266)
	a = m.M
	t = Y
	u = g
	v = h
p:
	if v == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		D = t
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		D = t
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		D = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = t
	goto f
q:
	al = (2 - l2) & 3
	if al == 0 {
		V = l2
		goto L
	}
	T = l2
	U = b + 64 + l2<<2
	am = al
M:
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm == 0 {
		C = T
		goto c
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		T = an
		U = U + 4
		am = ao
		goto M
	}
	V = an
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = V
	p = b + 64 + V<<2
N:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == 0 {
		C = o
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bo != 0 {
		goto O
	}
	C = o + 1
	goto c
z:
	S = 0
	bk = m.G1
	bl = Fn6398(m, l3, ag, b+72, S, b+64, l2, E, bk+40394, S)
	a = m.M
	if bl < S {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = 0
	bf = m.G1
	bg = Fn6398(m, l3, ag, b+72, P, b+64, l2, E, bf+40394, P)
	a = m.M
	if bg < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto n
O:
	bp = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bp == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bq == 0 {
		goto D
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto N
	}
	goto g
b:
	g = 0
	h = l
	i = n
	goto a
o:
	l = 0
	n = w
	goto b
F:
	if y == 0 {
		l = x
		n = w
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		l = x
		n = w
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		l = x
		n = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = x
	n = w
	goto b
G:
	bx = m.Env.PyObject_GetAttr(m, W, as)
	a = m.M
	e = bx
	goto H
K:
	if aB == 0 {
		goto T
	}
	k = 702
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	f = Fn6279(m, bB)
	a = m.M
	if f == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	j = 0
	z = Fn6407(m, X, j, j, j, b+92, j, j, j)
	a = m.M
	if z == j {
		r = j
		goto r
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	bC = m.G35
	q = Fn6282(m, bC, b+76, -2147483647, aa)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if q == 0 {
		r = aa
		goto r
	}
	A = Fn6488(m, d, c)
	a = m.M
	if A != 0 {
		goto U
	}
	r = q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if r == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		g = c
		h = d
		i = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		g = c
		h = d
		i = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = c
	h = d
	i = k
	goto a
T:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto V
	}
	t = c
	u = c
	v = d
	goto p
U:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G21
	if bD == bE {
		goto W
	}
	B = f
	aM = b + 76
	ad = 0
	aN = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	s = Fn6282(m, B, aM, aN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn6265(m, ad)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if s == 0 {
		g = c
		h = d
		i = k
		goto a
	}
	ae = 0
	Fn6335(m, s, ae, ae, ae)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = c
	h = d
	i = k
	goto a
W:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	B = ab
	aM = b + 72
	ad = ac
	aN = 3
	goto X
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
	t = c
	u = c
	v = d
	goto p
}
func Fn6503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ab, bi, C, ac, N, ad, O, ae, P, bj, bk, Q, af, R int32
	var ag, D, bl, bm, bn, S, bo, bp, ah, T, U, ai, bq, aj, ak, V int32
	var q, r, br, bs, bt, bu, al, bv, u, s, am, h, bw, bx, g, an int32
	var ao, v, ap, by, W, bz, w, aq, ar, bA, bB, bC, as, bD, bE, bF int32
	var at, au, av, i, bG, X, j, bH, aw, Y, ax, Z, ay, bI, E, k int32
	var l, c, bJ, az, bK, aA, bL, bM, t, aB, F, aC, aD, aE, aF, aG int32
	var aH, aI, bN, bO, bP, G, aJ, aK, aL, bQ, bR, aM, aN, aO, aP, aQ int32
	var aR, n, aS, aT, aU, aV, aW, bS, aa, aX, bT, bU, x, aY, aZ, a0 int32
	var a1, a2, a3, a4, e, f, a5, y, z, o, p, a6, a7, d, H, a8 int32
	var a9, I, ba, bb, A, J, bV, bW, bX, K, bc, bd, L, be, bf, bg int32
	var B int32
	var bY int64
	_, _ = bn, bX
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bY = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 48487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+94797, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	bg = m.G1
	Fn6298(m, bg+48460, 885, bg+1266)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 48487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24961
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+94797, b+32)
	a = m.M
	goto e
B:
	A = q + 2
	goto c
C:
	A = q + 3
	goto c
h:
	bv = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != u {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
E:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	g = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	v = 896
	if g == 0 {
		e = h
		f = v
		goto a
	}
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[62])))
	W = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[63])))
	bz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, by, W, bz)
	a = m.M
	if w == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		n = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	n = w
r:
	aS = m.Env.PySequence_Contains(m, n, g)
	a = m.M
	if aS < 0 {
		x = n
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if aS != 1 {
		goto G
	}
	bS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[64])))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		d = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	d = bU
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		B = d
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		B = d
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		B = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = d
	goto g
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	ai = ah
I:
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if bq == 0 {
		A = T
		goto c
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto I
	}
	V = aj
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 72 + V<<2
J:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if br == 0 {
		A = q
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bs != 0 {
		goto K
	}
	A = q + 1
	goto c
y:
	S = 0
	bo = m.G1
	bp = Fn6398(m, l3, ac, b+56, S, b+72, l2, C, bo+48487, S)
	a = m.M
	if bp < S {
		goto e
	}
	goto v
o:
	if l2 != 2 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bj = m.G1
	bk = Fn6398(m, l3, ac, b+56, P, b+72, l2, C, bj+48487, P)
	a = m.M
	if bk < P {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto p
K:
	bt = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bu == 0 {
		goto C
	}
	al = q + 4
	if al != 2 {
		q = al
		r = r + 16
		goto J
	}
	goto h
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = p
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		d = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = p
	goto b
i:
	if y == 0 {
		d = z
		goto b
	}
	o = y
	p = z
	goto d
a:
	a5 = m.G1
	Fn6298(m, a5+48460, f, a5+1266)
	a = m.M
	y = e
	z = 0
	goto i
G:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if x == 0 {
		e = h
		f = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		e = h
		f = v
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		e = h
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = h
	f = v
	goto a
x:
	x = 0
	goto s
D:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[65])))
	bF = m.Env.PyObject_HasAttrWithError(m, u, bE)
	a = m.M
	switch bF + 1 {
	case 0:
		e = 0
		f = 901
		goto a
	case 1:
		goto P
	default:
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		d = at
		goto b
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	d = av
	goto b
F:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Q
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	as = Fn6301(m, W)
	a = m.M
	if as != 0 {
		n = as
		goto r
	}
	goto x
P:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = bG
R:
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	if j == 0 {
		goto S
	}
	bH = m.G5
	if j != bH {
		goto T
	}
S:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aw != 0 {
		X = aw
		goto R
	}
	Y = 0
	E = Y
	k = Y
	l = Y
U:
	c = m.Env.PyMemoryView_FromObject(m, u)
	a = m.M
	if c != 0 {
		goto V
	}
	aI = 907
W:
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn6296(m, i, bO)
	a = m.M
	if bP == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aJ
	if G == aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	Fn6297(m, i, k, E, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+87)))
	if bR&16 == 0 {
		goto Y
	}
	aM = 913
	aN = m.Env.PyObject_Size(m, u)
	a = m.M
	if aN == -1 {
		e = c
		f = aM
		goto a
	}
	aO = m.Env.PyLong_FromSsize_t(m, aN)
	a = m.M
	if aO != 0 {
		y = c
		z = aO
		goto i
	}
	e = c
	f = aM
	goto a
T:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
aa:
	bI = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	E = j
	k = Z
	l = bI
	goto U
V:
	bJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[66])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aA == 0 {
		goto ab
	}
	bL = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	t = bL
ac:
	if t != 0 {
		goto ad
	}
	aI = 908
	goto W
ab:
	bM = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	t = bM
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	if F == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		o = c
		p = t
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		o = c
		p = t
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		o = c
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = c
	p = t
	goto d
X:
	Fn6297(m, i, k, E, l)
	a = m.M
	e = c
	f = aI
	goto a
Y:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		y = c
		z = aP
		goto i
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	y = c
	z = aR
	goto i
}
func Fn6549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bf, b, c, K, L, n, N, O, bg, D, E, P, Q, R, bh int32
	var bi, k, S, T, U, V, W, X, Y, Z, aa, ab, w, ac, x, bj int32
	var bk, bl, p, ad, bm, F, bn, t, ae, af, bo, bp, bq, ag, f, br int32
	var ah, bs, ai, bt, bu, l, y, aj, bv, bw, G, H, ak, al, am, an int32
	var s, u, ao, ap, bx, by, aq, z, ar, as, at, au, av, aw, bz, ax int32
	var bA, I, bB, ay, bC, bD, d, J, q, az, aA, e, aB, aC, g, bE int32
	var aD, bF, bG, aE, bH, bI, bJ, bK, aF, A, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, h, i, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, j, a2, v, B, a3, a4, a5, a6, a7, a8, a9, C, bL, bM int32
	var bN, ba, bb, bc, bd, be, r int32
	var bO int64
	_, _ = bl, bN
	o = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == o {
		r = o
		goto d
	}
	K = 1
	if K < l2 {
		goto D
	}
	L = K
E:
	n = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if n != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		r = o
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		a9 = o
		goto i
	}
	r = o
d:
	m.G0 = b + 80
	return r
b:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	be = m.G1
	Fn6298(m, be+74259, 1609, be+1266)
	a = m.M
	r = o
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+94797, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = a9
	goto d
F:
	bg = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto m
	}
	if l2 == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
G:
	Q = 1
	if l2 < Q {
		goto I
	}
	R = Q
J:
	bh = m.G1
	bi = Fn6398(m, l3, l1+l2<<2, b+64, c, b+60, R, D, bh+74495, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto K
	}
	if 0 < l2 {
		p = k
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto L
	}
	T = l2
	U = S
M:
	if k == 0 {
		goto l
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto M
	}
	X = V
L:
	if uint32(l2+6) < 7 {
		p = k
		goto e
	}
	Y = X + -1
N:
	if k == 0 {
		goto l
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto N
	}
	p = k
e:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[62])))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68])))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, F, bn)
	a = m.M
	if t == 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	f = t
n:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[69])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto P
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	l = bt
Q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto R
	}
	if 1073741823 < y {
		goto o
	}
	aj = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G21
	if bv == bw {
		goto S
	}
	s = 0
	u = l
	ao = -2147483646
	ap = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	aq = 0
	z = Fn6282(m, u, ap, ao, aq)
	a = m.M
	if s == aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if z != 0 {
		goto U
	}
	j = 1610
a:
	a2 = m.G1
	Fn6298(m, a2+74259, j, a2+1266)
	a = m.M
	v = 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		r = v
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		r = v
		goto d
	}
	a9 = v
	goto i
D:
	L = l2
	goto E
m:
	if l2 < 1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	p = w
	goto e
I:
	R = l2
	goto J
K:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 95378
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, x+94797, b)
	a = m.M
	goto b
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	j = 1610
	goto a
s:
	ag = Fn6301(m, F)
	a = m.M
	if ag != 0 {
		f = ag
		goto n
	}
	j = 1610
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
P:
	bu = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	l = bu
	goto Q
t:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	j = a1
	goto a
c:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if h == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		j = J
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		j = J
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	aZ = 1611
	if aY != 0 {
		j = aZ
		goto a
	}
	a0 = i
	a1 = aZ
	goto t
R:
	if y <= 1073741823 {
		goto Y
	}
	j = 1610
	goto a
S:
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
Z:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	s = H
	u = G
	ao = 3
	ap = b + 64
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[69])))
	bA = m.G71
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ay == 0 {
		goto ab
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, I, ax)
	a = m.M
	d = bC
ac:
	J = 1611
	if d == 0 {
		j = J
		goto a
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q != 0 {
		goto ad
	}
	az = 0
	h = az
	i = az
	goto c
ab:
	bD = m.Env.PyObject_GetAttr(m, I, ax)
	a = m.M
	d = bD
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	e = m.Env.PyNumber_Add(m, q, n)
	a = m.M
	if e == 0 {
		h = 0
		i = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = 0
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if aD == 0 {
		goto af
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+12646)
	a = m.M
	if bG != 0 {
		h = e
		i = g
		goto c
	}
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, d, e, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aE != 0 {
		A = aE
		goto y
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		h = e
		i = g
		goto c
	}
	bI = m.G1
	bJ = m.G14
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+45831)
	a = m.M
	h = e
	i = g
	goto c
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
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
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		v = aO
		goto q
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	v = aQ
	goto q
af:
	aF = m.Env.PyObject_Call(m, d, e, g)
	a = m.M
	if aF == 0 {
		h = e
		i = g
		goto c
	}
	A = aF
	goto y
Y:
	aR = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 1610
	if aR != 0 {
		j = aS
		goto a
	}
	a0 = f
	a1 = aS
	goto t
}
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, be, b, bf, G, H, ac, bg, bh, h, z, bi, bj, bk, A, ad int32
	var c, I, ae, af, bl, ag, B, bm, bn, bo, ah, ai, bp, J, C, K int32
	var d, aj, bq, ak, br, bs, bt, bu, p, L, al, am, bv, an, bw, bx int32
	var by, bz, bA, ao, bB, ap, bC, q, aq, bD, ar, r, as, at, e, au int32
	var bE, av, bF, bG, bH, bI, s, N, aw, ax, bJ, ay, bK, bL, bM, bN int32
	var bO, az, bP, aA, bQ, t, aB, bR, aC, u, aD, aE, aF, aG, aH, aI int32
	var bS, bT, bU, bV, bW, O, bX, bY, D, aJ, aK, aL, bZ, P, b0, v int32
	var aM, aN, b1, b2, b3, aO, f, aP, b4, Q, b5, w, aQ, aR, b6, b7 int32
	var b8, aS, i, b9, ca, R, S, aT, aU, aV, aW, j, x, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, T, U, V, W, a7, k, l, n, o int32
	var a8, a9, X, cb, Y, Z, E, aa, ba, g, F, bb, bc, bd, y int32
	var cc int64
	_, _, _ = bk, bo, bW
	ab = 0
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bf = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	if l3 == ab {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 52750
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 95378
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, B+94797, b+16)
	a = m.M
a:
	bd = m.G1
	Fn6578(m, bd+52737, 205, bd+2443)
	a = m.M
	y = 0
d:
	m.G0 = b + 96
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		y = g
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		y = g
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		y = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = g
	goto d
o:
	if 1073741823 < Z {
		g = E
		goto c
	}
	ba = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba
	if ba != 0 {
		g = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	g = E
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	E = c
	aa = c
	goto o
q:
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = cb
	E = a9
	aa = X
	goto o
b:
	Fn6552(m, k)
	a = m.M
	Fn6552(m, n)
	a = m.M
	a8 = m.G1
	Fn6578(m, a8+52737, o, a8+2443)
	a = m.M
	a9 = 0
	X = l
	goto q
i:
	a7 = 0
	k = a7
	l = c
	n = a7
	o = W
	goto b
E:
	C = 210
	K = 0
	d = Fn6675(m, c, K, K)
	a = m.M
	if d != 0 {
		goto F
	}
	k = 0
	l = c
	n = K
	o = C
	goto b
r:
	if J <= 1073741823 {
		goto G
	}
	g = c
	goto c
H:
	if 1 < ag {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bp
	goto r
I:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		af = I
		goto J
	}
	ae = I + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
J:
	bl = m.G5
	if c == bl {
		J = af
		goto r
	}
	ag = m.Env.PyObject_Size(m, c)
	a = m.M
	if ag != -1 {
		goto H
	}
	W = 208
	goto i
m:
	if l2 != 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto j
n:
	bg = m.G1
	bh = Fn6669(m, l3, l1+l2<<2, b+80, b+76, l2, G, bg+52750)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto j
	}
	if h != 0 {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 52750
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 95378
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+94797, b+48)
	a = m.M
	goto a
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto n
G:
	Y = J + 1
	goto p
F:
	aj = 0
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	if d == ak {
		r = aj
		goto e
	}
	br = m.G5
	if d != br {
		goto M
	}
	r = 1
e:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if r != 0 {
		goto N
	}
	e = Fn6675(m, c, -1, 1)
	a = m.M
	if e == 0 {
		W = C
		goto i
	}
	au = 0
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[72])))
	if e == av {
		u = au
		goto f
	}
	bF = m.G5
	if e != bF {
		goto O
	}
	u = 1
f:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if u == 0 {
		goto P
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Q
	}
	g = c
	goto c
M:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G20
	if bs != bt {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bu != 1 {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = p & 32
	al = int32(uint32(p)>>2) & 7
	if al == 1 {
		goto T
	}
	if al != 2 {
		goto U
	}
	if L == 0 {
		goto V
	}
	if p&64 != 0 {
		goto W
	}
	am = 28
X:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+am))))
	q = bv
g:
	if q == 34 {
		r = aj
		goto e
	}
S:
	r = 1
	goto e
R:
	aq = 0
	bD = m.Env.PyObject_RichCompare(m, d, ak, int32(3))
	a = m.M
	ar = Fn6682(m, bD)
	a = m.M
	if ar < aq {
		k = d
		l = c
		n = aq
		o = C
		goto b
	}
	r = ar
	goto e
U:
	if L == 0 {
		goto Y
	}
	if p&64 != 0 {
		goto Z
	}
	ao = 28
aa:
	ap = d + ao
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = bC
	goto g
V:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	q = bA
	goto g
T:
	if L == 0 {
		goto ac
	}
	if p&64 != 0 {
		goto ad
	}
	an = 28
ae:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+an))))
	q = bw
	goto g
W:
	am = 20
	goto X
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	q = by
	goto g
ad:
	an = 20
	goto ae
Y:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = bB
	goto ab
Z:
	ao = 20
	goto aa
P:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if aH == 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 0 {
		goto ag
	}
af:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = m.G1
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, bT+58379, b)
	a = m.M
	W = 217
	goto i
O:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G20
	if bG != bH {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI != 1 {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = s & 32
	aw = int32(uint32(s)>>2) & 7
	if aw == 1 {
		goto aj
	}
	if aw != 2 {
		goto ak
	}
	if N == 0 {
		goto al
	}
	if s&64 != 0 {
		goto am
	}
	ax = 28
an:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+ax))))
	t = bJ
h:
	if t == 34 {
		u = au
		goto f
	}
ai:
	u = 1
	goto f
ah:
	aB = 0
	bR = m.Env.PyObject_RichCompare(m, e, av, int32(3))
	a = m.M
	aC = Fn6682(m, bR)
	a = m.M
	if aC < aB {
		k = e
		l = c
		n = aB
		o = C
		goto b
	}
	u = aC
	goto f
ak:
	if N == 0 {
		goto ao
	}
	if s&64 != 0 {
		goto ap
	}
	az = 28
aq:
	aA = e + az
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = bQ
	goto h
al:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	t = bO
	goto h
aj:
	if N == 0 {
		goto as
	}
	if s&64 != 0 {
		goto at
	}
	ay = 28
au:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	t = bK
	goto h
am:
	ax = 20
	goto an
as:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	t = bM
	goto h
at:
	ay = 20
	goto au
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aA = bP
	goto ar
ap:
	az = 20
	goto aq
Q:
	Y = aF + 1
	goto p
ag:
	O = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[73])))
	D = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	if D == 0 {
		k = O
		l = c
		n = 0
		o = 217
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[74])))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, P, b0)
	a = m.M
	if v == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	f = v
v:
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[74])))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[76])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Q, b5)
	a = m.M
	if w == 0 {
		goto aw
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	i = w
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G21
	if b9 == ca {
		goto ax
	}
	j = 0
	x = f
	aX = b + 84
	aY = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aZ = Fn6570(m, x, aX, aY)
	a = m.M
	if j == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aZ == 0 {
		goto az
	}
	a9 = aZ
	X = D
	goto q
l:
	k = T
	l = D
	n = U
	o = V
	goto b
z:
	T = O
	U = 0
	V = 223
	goto l
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto aA
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aN, b2)
	a = m.M
	if b3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aO = Fn6571(m, P)
	a = m.M
	if aO == 0 {
		goto z
	}
	f = aO
	goto v
A:
	T = O
	U = f
	V = 223
	goto l
aw:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aB
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aR, b7)
	a = m.M
	if b8 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aS = Fn6571(m, Q)
	a = m.M
	if aS == 0 {
		goto A
	}
	i = aS
	goto w
ax:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
aD:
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
	j = S
	x = R
	aX = b + 80
	aY = 3
	goto ay
az:
	a6 = 0
	T = a6
	U = a6
	V = 223
	goto l
}
func Fn6717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, H, I, U, J, V, bd, be, W, bf, X, bg, Y int32
	var K, bh, z, bi, bj, bk, A, Z, aa, B, ab, L, N, ac, bl, ad int32
	var bm, ae, C, af, p, bn, O, bo, t, ag, q, bp, ah, ai, aj, bq int32
	var br, bs, D, ak, al, am, an, bt, bu, bv, ao, e, bw, ap, bx, aq int32
	var by, bz, c, u, ar, as, at, bA, P, bB, v, au, av, bC, bD, bE int32
	var aw, f, bF, ax, bG, ay, bH, bI, k, az, aA, bJ, bK, g, aB, aC int32
	var bL, bM, Q, R, aD, aE, aF, aG, h, d, aH, aI, S, bN, bO, l int32
	var aJ, E, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bP, bQ, aV int32
	var aW, aX, aY, aZ, j, n, o, a0, a1, w, r, s, a2, a3, a4, a5 int32
	var i, a6, x, F, a7, a8, G, a9, ba, y int32
	var bR int64
	_, _, _ = bk, bp, bs
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 7029
	bp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = q + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto I
	}
	ai = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto K
	}
	aj = q + 24961
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+94797, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	am = m.G1
	Fn6578(m, am+6975, 412, am+2443)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		y = x
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		y = x
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		y = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = x
	goto d
a:
	a6 = m.G1
	Fn6578(m, a6+6975, i, a6+2443)
	a = m.M
	x = 0
	goto n
i:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[80])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aq == 0 {
		goto M
	}
	by = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	c = by
N:
	u = 413
	if c != 0 {
		goto O
	}
	j = e
	n = 0
	o = u
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if n == 0 {
		i = o
		goto a
	}
	w = n
	r = 0
	s = o
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if r == 0 {
		i = s
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		i = s
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = s
	goto a
P:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto r
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, an, bu)
	a = m.M
	if bv != 0 {
		goto Q
	}
	i = 413
	goto a
e:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	bo = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bn, O, bo)
	a = m.M
	if t == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		e = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
	e = t
	goto i
k:
	switch l2 + -1 {
	case 0:
		L = 0
		goto s
	case 1:
		goto R
	default:
		goto F
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
l:
	bd = m.G1
	be = Fn6669(m, l3, l1+l2<<2, b+64, b+56, l2, H, bd+7029)
	a = m.M
	if be < 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		K = W
		goto S
	}
	bf = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < X {
		goto T
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	K = Y
S:
	if l2 != 0 {
		C = K
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh != 0 {
		C = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 7029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+94797, b+32)
	a = m.M
	goto f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	goto l
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto m
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		C = L
		goto e
	}
	bl = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ad {
		goto X
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	C = ae
	goto e
R:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	L = B
	goto s
G:
	ah = q + 7675
	goto H
I:
	ai = 1
	goto J
K:
	aj = q + 95378
	goto L
r:
	ao = Fn6571(m, O)
	a = m.M
	if ao != 0 {
		e = ao
		goto i
	}
	i = 413
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bz = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	c = bz
	goto N
t:
	w = c
	r = 0
	s = 415
	goto p
O:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[74])))
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if v == 0 {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	f = v
v:
	bF = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ay == 0 {
		goto aa
	}
	bH = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	k = bH
ab:
	if k != 0 {
		goto ac
	}
	j = f
	n = c
	o = 415
	goto b
Z:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, av, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn6571(m, P)
	a = m.M
	if aw == 0 {
		goto t
	}
	f = aw
	goto v
aa:
	bI = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	k = bI
	goto ab
ac:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[82])))
	g = m.Env.PyNumber_Add(m, k, bK)
	a = m.M
	if g == 0 {
		w = c
		r = k
		s = 415
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G21
	if bL == bM {
		goto ae
	}
	h = c
	d = 0
	aH = b + 64 | 4
	aI = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	S = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	if l == 0 {
		goto ag
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
ah:
	E = m.Env.PyObject_Vectorcall(m, h, aH, aI, l)
	a = m.M
	if d == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if E != 0 {
		goto ai
	}
	i = 413
	goto a
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE + 1
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	h = Q
	d = R
	aH = b + 64
	aI = 2
	goto af
ag:
	if d == 0 {
		j = g
		n = h
		o = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		j = g
		n = h
		o = u
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		j = g
		n = h
		o = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	n = h
	o = u
	goto b
ai:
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
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if aV != 0 {
		x = aV
		goto n
	}
	i = 418
	goto a
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, bm, G, H, Y, I, bn, bo, o, z, bp, bq, br, A int32
	var Z, h, bs, aa, bt, ab, bu, B, bv, bw, bx, ac, ad, by, d, ae int32
	var bz, af, bA, ag, bB, bC, s, bD, bE, c, ah, ai, aj, ak, al, am int32
	var bF, bG, bH, bI, an, ao, J, ap, aq, ar, as, bJ, at, bK, au, bL int32
	var bM, t, av, bN, bO, bP, bQ, w, aw, ax, ay, K, az, aA, aB, aC int32
	var bR, L, bS, x, aD, aE, bT, bU, bV, aF, i, aG, N, bW, bX, e int32
	var aH, aI, aJ, bY, aK, bZ, b0, b1, b2, C, aL, aM, aN, b3, D, aO int32
	var aP, aQ, f, b4, aR, b5, aS, b6, b7, aT, b8, aU, b9, ca, aV, E int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, cb, k, l, a4, a5, a6, O, P int32
	var Q, R, a7, S, T, U, a8, V, a9, p, q, r, ba, bb, bc, bd int32
	var be, j, g, bf, W, u, v, bg, bh, n, F, bi, bj, bk, y int32
	var cc int64
	_, _ = br, bx
	X = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bm = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	if l3 == X {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 49322
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 95378
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+94797, b)
	a = m.M
b:
	bk = m.G1
	Fn7008(m, bk+49292, 239, bk+4278)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
m:
	if d == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
E:
	bz = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ag == 0 {
		goto F
	}
	bB = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, h, af)
	a = m.M
	s = bB
G:
	if s == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if c == 0 {
		goto h
	}
	bF = m.G12
	if c == bF {
		goto q
	}
	bG = m.G11
	if c == bG {
		goto q
	}
	bH = m.G5
	if c != bH {
		goto I
	}
q:
	bI = m.G12
	as = base.B2i32(c == bI)
J:
	if as != 0 {
		goto K
	}
	bJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[89])))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if au == 0 {
		goto L
	}
	bL = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	t = bL
M:
	if t != 0 {
		goto N
	}
	j = 247
	g = c
a:
	bf = m.G1
	Fn7008(m, bf+49292, j, bf+4278)
	a = m.M
	W = 0
	if g == W {
		n = W
		goto f
	}
	u = g
	v = W
i:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		n = v
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		n = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = v
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		y = n
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		y = n
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		y = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = n
	goto e
O:
	by = m.Env.PyObject_GetAttr(m, h, aa)
	a = m.M
	d = by
	goto m
P:
	if o == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	bs = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ab == 0 {
		goto O
	}
	bu = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, h, aa)
	a = m.M
	d = bu
	goto m
k:
	if l2 != 1 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	h = A
	goto j
l:
	I = 0
	bn = m.G1
	bo = Fn7196(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, bn+49322, I)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < I {
		goto P
	}
	if l2 != 0 {
		h = o
		goto j
	}
	if o != 0 {
		h = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 49322
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+94797, b+32)
	a = m.M
	goto b
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto l
r:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	j = bc
	g = bd
	goto a
g:
	if r == 0 {
		j = p
		g = q
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		j = p
		g = q
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		j = p
		g = q
		goto a
	}
	bc = p
	bd = q
	be = r
	goto r
s:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a9
	if a9 != 0 {
		p = S
		q = T
		r = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = S
	q = T
	r = V
	goto g
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a7 {
		p = O
		q = P
		r = R
		goto g
	}
	S = O
	T = P
	U = Q
	a8 = a7
	V = R
	goto s
h:
	ar = m.G1
	Fn7008(m, ar+49292, 241, ar+4278)
	a = m.M
	n = 0
	goto f
F:
	bC = m.Env.PyObject_GetAttr(m, h, af)
	a = m.M
	s = bC
	goto G
H:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto h
	}
	J = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J == 0 {
		goto S
	}
	ap = 0
	S = 241
	T = ap
	U = d
	a8 = J
	V = ap
	goto s
I:
	an = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= an {
		as = an
		goto J
	}
	j = 242
	g = c
	goto a
S:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = 0
	O = 241
	P = aq
	Q = d
	R = aq
	goto t
K:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[91])))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[92])))
	bS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, L, bS)
	a = m.M
	if x == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		i = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	i = x
u:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
U:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483647), N)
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
	aJ = 0
	if e == aJ {
		k = N
		l = aJ
		goto c
	}
	bY = m.G1
	aK = m.G5
	bZ = m.G10
	if e != aK {
		goto V
	}
	a0 = aK
	a1 = bY + 55662
	a2 = 0
	a3 = bZ
W:
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, cb, a1)
	a = m.M
	k = a0
	l = a2
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a6 = 249
	if k == 0 {
		p = a6
		q = c
		r = l
		goto g
	}
	O = a6
	P = c
	Q = k
	R = l
	goto t
L:
	bM = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	t = bM
	goto M
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	bP = m.G24
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	w = Fn7000(m, bQ, b+68, -2147483646, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ay = 243
	if w == 0 {
		j = ay
		g = c
		goto a
	}
	K = 0
	Fn7042(m, w, K, K, K)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		j = ay
		g = c
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	aB = 243
	if aA == 0 {
		bc = aB
		bd = c
		be = w
		goto r
	}
	j = aB
	g = c
	goto a
T:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto y
	}
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto X
	}
	j = 249
	g = c
	goto a
y:
	aF = Fn7015(m, L)
	a = m.M
	if aF != 0 {
		i = aF
		goto u
	}
	j = 249
	g = c
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b1 = m.G9
	if b0 != b1 {
		goto Y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b2 != 1 {
		goto Z
	}
	f = e
d:
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[95])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aS == 0 {
		goto aa
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+12646)
	a = m.M
	if b7 == 0 {
		goto ab
	}
	k = 0
	l = f
	goto c
z:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aQ
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	b3 = m.G9
	D = Fn7000(m, b3, b+68, -2147483647, aN)
	a = m.M
	if D != 0 {
		goto ac
	}
	k = e
	l = 0
	goto c
Z:
	C = m.Env.PyDict_Copy(m, e)
	a = m.M
	if C == 0 {
		k = e
		l = 0
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		f = C
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM == 0 {
		aQ = C
		goto z
	}
	f = C
	goto d
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		f = D
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		f = D
		goto d
	}
	aQ = D
	goto z
A:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		u = c
		v = E
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		u = c
		v = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = c
	v = E
	goto i
aa:
	aV = m.Env.PyObject_Call(m, i, aR, f)
	a = m.M
	if aV != 0 {
		E = aV
		goto A
	}
	k = 0
	l = f
	goto c
ab:
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, i, aR, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT != 0 {
		E = aT
		goto A
	}
	b8 = m.G1
	aU = 0
	b9 = m.G14
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca != 0 {
		k = aU
		l = f
		goto c
	}
	a0 = aU
	a1 = b8 + 45831
	a2 = f
	a3 = b9
	goto W
}
func Fn7232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, Q, aR, s, R, y, S, z, T, A, aS, aT, B, U, C int32
	var V, t, aU, aV, aW, D, aX, aY, W, E, F, X, aZ, Y, Z, G int32
	var i, j, a0, a1, a2, a3, aa, g, ab, f, ac, a4, a5, d, ad, ae int32
	var af, ag, a6, a7, c, ah, ai, l, a8, aj, a9, ba, bb, H, bc, bd int32
	var ak, be, bf, al, bg, u, I, am, an, ao, ap, n, bh, aq, J, K int32
	var L, bi, bj, N, ar, bk, O, bl, bm, as, bn, bo, bp, bq, br, bs int32
	var bt, bu, at, bv, bw, au, bx, by, bz, bA, bB, bC, av, bD, bE, bF int32
	var bG, bH, bI, aw, P, bJ, bK, k, ax, e, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, h, aH, aI, aJ, aK, o, v, bL, bM, bN, w, aL, aM int32
	var x, aN, aO, aP, p int32
	var bO int64
	var bP, bQ, q, r float64
	_, _ = aW, bN
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bO = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+94797, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	aP = m.G1
	Fn7008(m, aP+78848, 301, aP+4278)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, v+94797, b+32)
	a = m.M
	goto f
A:
	o = i + 2
	goto d
B:
	o = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if d == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
D:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G33
	if l != a8 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G33
	if aj != a9 {
		goto F
	}
	bP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ba = m.G12
	if base.F64_ne(bQ, bP) != 0 {
		goto b
	}
	e = ba
a:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		h = e
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		h = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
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
	if f == 0 {
		p = h
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		p = h
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		p = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = h
	goto h
v:
	W = (2 - l2) & 3
	if W == 0 {
		G = l2
		goto G
	}
	E = l2
	F = b + 72 + l2<<2
	X = W
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aZ == 0 {
		o = E
		goto d
	}
	Y = E + 1
	Z = X + -1
	if Z != 0 {
		E = Y
		F = F + 4
		X = Z
		goto H
	}
	G = Y
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = G
	j = b + 72 + G<<2
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 == 0 {
		o = i
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a1 != 0 {
		goto J
	}
	o = i + 1
	goto d
x:
	D = 0
	aX = m.G1
	aY = Fn7196(m, l3, R, b+56, D, b+72, l2, s, aX+79267, D)
	a = m.M
	if aY < D {
		goto f
	}
	goto v
o:
	if l2 != 2 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aS = m.G1
	aT = Fn7196(m, l3, R, b+56, A, b+72, l2, s, aS+79267, A)
	a = m.M
	if aT < A {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto p
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a2 == 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a3 == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto I
	}
	goto i
e:
	aG = m.G1
	Fn7008(m, aG+78848, 302, aG+4278)
	a = m.M
	h = 0
	goto k
s:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
l:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
	e = k
	goto a
m:
	bK = m.G11
	k = bK
	goto l
n:
	bJ = m.G12
	if P == 0 {
		k = bJ
		goto l
	}
	goto m
c:
	aw = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aw == 0 {
		goto s
	}
	e = aw
	goto a
O:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = bH - bI
	goto n
P:
	bo = m.G20
	if l != bo {
		goto Q
	}
	bp = m.G12
	if d == c {
		e = bp
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G20
	if bq != br {
		goto c
	}
	bs = m.G11
	bt = m.G12
	bu = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bu != 0 {
		goto R
	}
	at = bs
S:
	e = at
	goto a
b:
	bn = m.G11
	e = bn
	goto a
E:
	be = m.G34
	if l != be {
		goto P
	}
	bf = m.G12
	if d == c {
		e = bf
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G34
	if al != bg {
		goto T
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != I {
		goto U
	}
	n = int32(uint32(u) >> 3)
V:
	bh = m.G12
	if n == 0 {
		k = bh
		goto l
	}
	if n == 1 {
		goto O
	}
	aq = n<<2 + 8
	J = d + aq
	K = n
	L = c + aq
W:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bi - bj
	if uint32(K) < 2 {
		P = N
		goto n
	}
	ar = -4
	if N == 0 {
		J = J + ar
		K = K + -1
		L = L + ar
		goto W
	}
	P = N
	goto n
F:
	bb = m.G34
	if aj != bb {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(H) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = m.G12
	if base.F64_ne(q, base.F64_convert_i32_s(bc*(1-H&3))) != 0 {
		goto b
	}
	e = bd
	goto a
X:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto b
	}
	ak = H & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto Y
	}
	if 1 < uint32(ak) {
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Y:
	if ak == 0 {
		goto b
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bk = m.G33
	if al != bk {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto Z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = m.G12
	if base.F64_ne(r, base.F64_convert_i32_s(bl*(1-O&3))) != 0 {
		goto b
	}
	e = bm
	goto a
U:
	am = 3
	an = u & am
	if an != I&am {
		goto m
	}
	ao = 3
	ap = int32(uint32(u) >> (uint(ao) % 32))
	if base.B2i32(ap-int32(uint32(I)>>(uint(ao)%32)) != 0)&base.B2i32(an != 1) != 0 {
		goto m
	}
	n = ap
	goto V
Z:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	as = O & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	if 1 < uint32(as) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aa:
	if as == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	bv = m.G35
	if l != bv {
		goto ab
	}
	bw = m.G12
	if d == c {
		e = bw
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G35
	if au != bx {
		goto ac
	}
	by = Fn7233(m, d, c)
	a = m.M
	e = by
	goto a
R:
	at = bt
	goto S
ab:
	bB = m.G36
	if l != bB {
		goto c
	}
	bC = m.G12
	if d == c {
		e = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G36
	if av != bD {
		goto ad
	}
	bE = Fn7235(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bz = m.G36
	if au != bz {
		goto c
	}
	bA = Fn7234(m, d, c)
	a = m.M
	e = bA
	goto a
ad:
	bF = m.G35
	if av != bF {
		goto c
	}
	bG = Fn7236(m, d, c)
	a = m.M
	e = bG
	goto a
}
func Fn7254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bM, d, b, bN, bO, ar, bP, bQ, bR, k, as, bS, bT, bU, J, bV int32
	var bW, at, au, K, bX, av, A, L, aw, ax, ay, bY, Z, h, l, bZ int32
	var az, b0, aa, aA, ab, aB, aC, ac, ad, x, aD, ae, aE, aF, b1, b2 int32
	var b3, y, aG, aH, aI, aJ, aK, aL, n, aM, aN, N, aO, aP, aQ, b4 int32
	var af, b5, B, aR, aS, b6, b7, b8, aT, c, b9, aU, ag, ca, aV, cb int32
	var cc, f, O, aW, cd, aX, ce, aY, cf, cg, e, aZ, a0, a1, ch, a2 int32
	var ah, ci, a3, cj, ck, g, cl, a4, cm, a5, cn, co, i, a6, a7, cp int32
	var a8, ai, cq, a9, cr, cs, o, ct, cu, aj, ak, ba, bb, bc, bd, be int32
	var p, z, bf, cv, q, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, P, bu, bv, al, am, an, ao, bw, bx, by, Q, C, D int32
	var E, F, G, H, I, R, S, T, U, V, W, X, bz, bA, r, s int32
	var t, u, v, w, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, ap int32
	var cw, bL, Y, aq int32
	_ = bU
	bM = m.G0
	d = bM - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bN {
	case 0:
		goto H
	case 1:
		goto I
	default:
		aq = 0
	}
o:
	m.G0 = d + 32
	return aq
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	aq = Y
	goto o
a:
	ap = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cw == ap {
		Y = ap
		goto b
	}
	bL = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, bL+31976, j, bL+4278)
	a = m.M
	Y = ap
	goto b
c:
	if t == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if v == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		j = s
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		j = s
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		j = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = s
	goto a
p:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		r = R
		s = S
		t = U
		u = V
		v = W
		w = X
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = R
	s = S
	t = U
	u = V
	v = W
	w = X
	goto c
d:
	if E == 0 {
		r = C
		s = D
		t = F
		u = G
		v = H
		w = I
		goto c
	}
	R = C
	S = D
	T = E
	U = F
	V = G
	W = H
	X = I
	goto p
q:
	Q = 0
	C = Q
	D = bw
	E = bx
	F = Q
	G = Q
	H = Q
	I = by
	goto d
j:
	bw = an
	bx = ao
	by = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	if N == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91])))
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[99])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if B == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		c = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aR + 1
	c = B
s:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[89])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto K
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ag, aU)
	a = m.M
	f = cb
L:
	O = 368
	aW = 0
	if f != 0 {
		goto M
	}
	aZ = 0
N:
	al = aZ
	am = 0
t:
	C = al
	D = O
	E = n
	F = aW
	G = 0
	H = am
	I = c
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Y = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Y = aK
	goto b
v:
	aE = m.T0[ae].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aE != 0 {
		aL = aE
		n = x
		aM = aD
		aN = ae
		goto r
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		y = x
		goto e
	}
	b1 = m.G25
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn7031(m, aF, b2)
	a = m.M
	if b3 != 0 {
		goto O
	}
	an = 369
	ao = x
	goto j
l:
	bZ = m.G30
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z != bZ {
		goto P
	}
	if az <= l {
		y = h
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0+l<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aA < 1073741824 {
		aC = aA
		ac = aa
		goto w
	}
	ad = aa
x:
	aL = ad
	n = h
	aM = l + 1
	aN = 0
	goto r
I:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	if l2 != 0 {
		goto Q
	}
	bw = 368
	bx = L
	by = aw
	goto q
H:
	bO = m.G5
	if l2 == bO {
		goto R
	}
	ar = 368
	if l2 == 0 {
		j = ar
		goto a
	}
	bP = m.G1
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+32934)
	a = m.M
	j = ar
	goto a
R:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		as = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = as + 85806
		bS = m.G37
		bT = *(*int32)(unsafe.Add(a, uint32(bS)))
		bU = m.Env.PyErr_Format(m, bT, as+9457, d)
		a = m.M
		j = 369
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = m.G30
	if J == bV {
		goto S
	}
	bW = m.G31
	if J != bW {
		goto T
	}
S:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		Z = J
		h = k
		l = at
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	Z = J
	h = k
	l = at
	goto l
T:
	K = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if K == 0 {
		j = 369
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	if av != 0 {
		x = K
		aD = -1
		ae = av
		goto v
	}
	A = 0
	R = A
	S = 369
	T = K
	U = A
	V = A
	W = A
	X = A
	goto p
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		x = L
		aD = ax
		ae = ay
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Z = bY
	h = L
	l = ax
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
	ad = ac
	goto x
P:
	if az <= l {
		y = h
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		ad = ab
		goto x
	}
	aC = aB
	ac = ab
	goto w
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = x
	goto e
y:
	an = 368
	ao = n
	goto j
J:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto U
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aS, b7)
	a = m.M
	if b8 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aT = Fn7015(m, af)
	a = m.M
	if aT == 0 {
		goto y
	}
	c = aT
	goto s
K:
	cc = m.Env.PyObject_GetAttr(m, ag, aU)
	a = m.M
	f = cc
	goto L
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[89])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto W
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, ah, a2)
	a = m.M
	g = cj
X:
	if g != 0 {
		goto Y
	}
	al = 0
	am = e
	goto t
M:
	cd = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[100])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aY == 0 {
		goto Z
	}
	cf = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, f, aX)
	a = m.M
	e = cf
aa:
	if e != 0 {
		goto V
	}
	aZ = f
	goto N
Z:
	cg = m.Env.PyObject_GetAttr(m, f, aX)
	a = m.M
	e = cg
	goto aa
W:
	ck = m.Env.PyObject_GetAttr(m, ah, a2)
	a = m.M
	g = ck
	goto X
Y:
	cl = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[89])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a5 == 0 {
		goto ab
	}
	cn = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	i = cn
ac:
	if i == 0 {
		al = g
		am = e
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cp = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[100])))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a9 == 0 {
		goto ad
	}
	cr = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, ai, a8)
	a = m.M
	o = cr
ae:
	if o != 0 {
		goto af
	}
	C = 0
	D = O
	E = n
	F = aW
	G = i
	H = e
	I = c
	goto d
ab:
	co = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	i = co
	goto ac
ad:
	cs = m.Env.PyObject_GetAttr(m, ai, a8)
	a = m.M
	o = cs
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G21
	if ct == cu {
		goto ag
	}
	be = d + 16 | 4
	p = 0
	z = c
	bf = -2147483648
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	cv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101])))
	if q == 0 {
		C = o
		D = O
		E = n
		F = p
		G = i
		H = e
		I = z
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ai:
	bh = m.Env.PyObject_Vectorcall(m, z, be, bf, q)
	a = m.M
	if p == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if bh == 0 {
		an = O
		ao = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = bh
	goto o
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	be = d + 16
	p = ak
	z = aj
	bf = 1
	goto ah
}
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, O, aP, s, P, y, Q, z, R, aQ, aR, A, S, B, T int32
	var t, aS, aT, aU, aV, aW, U, C, D, V, aX, W, X, E, i, j int32
	var aY, aZ, a0, a1, Y, g, Z, f, aa, a2, a3, d, ab, ac, ad, ae int32
	var a4, a5, c, af, ag, l, a6, ah, a7, a8, a9, F, ba, bb, ai, bc int32
	var bd, aj, be, u, G, ak, al, am, an, n, bf, ao, H, I, J, bg int32
	var bh, K, ap, bi, L, bj, bk, aq, bl, bm, bn, bo, bp, bq, br, bs int32
	var ar, bt, bu, as, bv, bw, bx, by, bz, bA, at, bB, bC, bD, bE, bF int32
	var bG, au, N, bH, bI, k, av, e, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, h, aF, aG, aH, aI, o, v, bJ, bK, bL, w, aJ, aK, x, aL int32
	var aM, aN, p int32
	var bM int64
	var bN, bO, q, r float64
	_, _ = aU, bL
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	if l3 == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto o
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+94797, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	aN = m.G1
	Fn7941(m, aN+79139, 73, aN+1111)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, v+94797, b+32)
	a = m.M
	goto f
A:
	o = i + 2
	goto d
B:
	o = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if d == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
D:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G33
	if l != a6 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G33
	if ah != a7 {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a8 = m.G12
	if base.F64_ne(bO, bN) != 0 {
		goto b
	}
	e = a8
a:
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
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		h = e
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		h = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
k:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		p = h
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		p = h
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		p = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = h
	goto h
v:
	U = (2 - l2) & 3
	if U == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	V = U
H:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == 0 {
		o = C
		goto d
	}
	W = C + 1
	X = V + -1
	if X != 0 {
		C = W
		D = D + 4
		V = X
		goto H
	}
	E = W
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = E
	j = b + 72 + E<<2
I:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aY == 0 {
		o = i
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aZ != 0 {
		goto J
	}
	o = i + 1
	goto d
x:
	aV = m.G1
	aW = Fn7981(m, l3, P, b+56, b+72, l2, s, aV+79267)
	a = m.M
	if aW < 0 {
		goto f
	}
	goto v
o:
	if l2 != 2 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aQ = m.G1
	aR = Fn7981(m, l3, P, b+56, b+72, l2, s, aQ+79267)
	a = m.M
	if aR < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto p
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a0 == 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a1 == 0 {
		goto B
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto i
e:
	aE = m.G1
	Fn7941(m, aE+79139, 74, aE+1111)
	a = m.M
	h = 0
	goto k
s:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
l:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	e = k
	goto a
m:
	bI = m.G11
	k = bI
	goto l
n:
	bH = m.G12
	if N == 0 {
		k = bH
		goto l
	}
	goto m
c:
	au = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if au == 0 {
		goto s
	}
	e = au
	goto a
O:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bF - bG
	goto n
P:
	bm = m.G20
	if l != bm {
		goto Q
	}
	bn = m.G12
	if d == c {
		e = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G20
	if bo != bp {
		goto c
	}
	bq = m.G11
	br = m.G12
	bs = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bs != 0 {
		goto R
	}
	ar = bq
S:
	e = ar
	goto a
b:
	bl = m.G11
	e = bl
	goto a
E:
	bc = m.G34
	if l != bc {
		goto P
	}
	bd = m.G12
	if d == c {
		e = bd
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G34
	if aj != be {
		goto T
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != G {
		goto U
	}
	n = int32(uint32(u) >> 3)
V:
	bf = m.G12
	if n == 0 {
		k = bf
		goto l
	}
	if n == 1 {
		goto O
	}
	ao = n<<2 + 8
	H = d + ao
	I = n
	J = c + ao
W:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bg - bh
	if uint32(I) < 2 {
		N = K
		goto n
	}
	ap = -4
	if K == 0 {
		H = H + ap
		I = I + -1
		J = J + ap
		goto W
	}
	N = K
	goto n
F:
	a9 = m.G34
	if ah != a9 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(F) {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = m.G12
	if base.F64_ne(q, base.F64_convert_i32_s(ba*(1-F&3))) != 0 {
		goto b
	}
	e = bb
	goto a
X:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto b
	}
	ai = F & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto Y
	}
	if 1 < uint32(ai) {
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Y:
	if ai == 0 {
		goto b
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bi = m.G33
	if aj != bi {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto Z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = m.G12
	if base.F64_ne(r, base.F64_convert_i32_s(bj*(1-L&3))) != 0 {
		goto b
	}
	e = bk
	goto a
U:
	ak = 3
	al = u & ak
	if al != G&ak {
		goto m
	}
	am = 3
	an = int32(uint32(u) >> (uint(am) % 32))
	if base.B2i32(an-int32(uint32(G)>>(uint(am)%32)) != 0)&base.B2i32(al != 1) != 0 {
		goto m
	}
	n = an
	goto V
Z:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto b
	}
	aq = L & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	if 1 < uint32(aq) {
		goto b
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aa:
	if aq == 0 {
		goto b
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	bt = m.G35
	if l != bt {
		goto ab
	}
	bu = m.G12
	if d == c {
		e = bu
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G35
	if as != bv {
		goto ac
	}
	bw = Fn7996(m, d, c)
	a = m.M
	e = bw
	goto a
R:
	ar = br
	goto S
ab:
	bz = m.G36
	if l != bz {
		goto c
	}
	bA = m.G12
	if d == c {
		e = bA
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G36
	if at != bB {
		goto ad
	}
	bC = Fn7998(m, d, c)
	a = m.M
	e = bC
	goto a
ac:
	bx = m.G36
	if as != bx {
		goto c
	}
	by = Fn7997(m, d, c)
	a = m.M
	e = by
	goto a
ad:
	bD = m.G35
	if at != bD {
		goto c
	}
	bE = Fn7999(m, d, c)
	a = m.M
	e = bE
	goto a
}
func Fn8385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, T, bj, B, U, H, V, I, W, bk, bl, J, X, K, Y int32
	var C, bm, bn, bo, bp, bq, Z, L, N, aa, br, ab, ac, O, v, w int32
	var bs, bt, bu, bv, ad, bw, ae, o, c, bx, af, by, bz, g, P, Q int32
	var bA, ag, bB, ah, bC, bD, p, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, bE, R, bF, y, as, at, bG, bH, bI, au, q, av, aw, ax, ay int32
	var az, aA, bJ, aB, bK, aC, bL, bM, d, x, S, aD, aE, aF, bN, aG int32
	var bO, aH, bP, bQ, e, bR, aI, bS, aJ, bT, bU, r, aK, aL, s, aM int32
	var aN, aO, aP, bV, aQ, bW, aR, bX, bY, f, bZ, aS, b0, aT, b1, b2 int32
	var t, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i int32
	var j, k, a7, a8, l, n, a9, ba, u, D, bb, bc, z, E, b3, b4 int32
	var b5, F, bd, be, G, bf, bg, bh, A int32
	var b6 int64
	_, _ = bo, b5
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto j
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto k
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24961
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+94797, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bh = m.G1
	Fn8063(m, bh+76286, 731, bh+1558)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+94797, b+32)
	a = m.M
	goto d
D:
	z = v + 2
	goto b
E:
	z = v + 3
	goto b
g:
	bw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[107])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if af == 0 {
		goto F
	}
	by = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	g = by
G:
	P = 733
	Q = 0
	if g == Q {
		a2 = P
		goto l
	}
	bA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ah == 0 {
		goto H
	}
	bC = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, ag)
	a = m.M
	p = bC
I:
	if p == 0 {
		aD = g
		aE = P
		goto m
	}
	ai = 0
	aj = Fn8269(m, g, p)
	a = m.M
	if aj < ai {
		h = g
		i = p
		j = ai
		k = P
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if aj == 0 {
		goto J
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = ao
		n = c
		goto c
	}
	aq = m.G11
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = aq
	n = c
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		u = l
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		u = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		A = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		A = u
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		A = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = u
	goto f
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		O = l2
		goto K
	}
	L = l2
	N = b + 72 + l2<<2
	aa = Z
L:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		z = L
		goto b
	}
	ab = L + 1
	ac = aa + -1
	if ac != 0 {
		L = ab
		N = N + 4
		aa = ac
		goto L
	}
	O = ab
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = O
	w = b + 72 + O<<2
M:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if bs == 0 {
		z = v
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bt != 0 {
		goto N
	}
	z = v + 1
	goto b
A:
	bp = m.G1
	bq = Fn8248(m, l3, U, b+56, b+72, l2, B, bp+76461)
	a = m.M
	if bq < 0 {
		goto d
	}
	goto p
j:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bk = m.G1
	bl = Fn8248(m, l3, U, b+56, b+72, l2, B, bk+76461)
	a = m.M
	if bl < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto k
N:
	bu = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bu == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if bv == 0 {
		goto E
	}
	ad = v + 4
	if ad != 2 {
		v = ad
		w = w + 16
		goto M
	}
	goto g
F:
	bz = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	g = bz
	goto G
a:
	Fn8022(m, h)
	a = m.M
	Fn8022(m, i)
	a = m.M
	Fn8022(m, j)
	a = m.M
	a7 = m.G1
	Fn8063(m, a7+76286, k, a7+1558)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		u = Q
		goto i
	}
	l = Q
	n = a8
	goto c
q:
	h = 0
	i = a4
	j = a5
	k = a6
	goto a
l:
	a3 = 0
	a4 = a3
	a5 = a3
	a6 = a2
	goto q
H:
	bD = m.Env.PyObject_GetAttr(m, o, ag)
	a = m.M
	p = bD
	goto I
r:
	a2 = 736
	goto l
S:
	bN = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[108])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aH == 0 {
		goto T
	}
	bP = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	e = bP
U:
	if e != 0 {
		goto V
	}
	h = S
	i = d
	j = 0
	k = x
	goto a
m:
	aF = 0
	h = aD
	i = aF
	j = aF
	k = aE
	goto a
J:
	ar = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[110])))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bE, R, bF)
	a = m.M
	if y == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		q = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	q = y
s:
	av = m.Env.PyObject_IsInstance(m, o, q)
	a = m.M
	if av != -1 {
		goto X
	}
	a4 = q
	a5 = 0
	a6 = 736
	goto q
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto Y
	}
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, at, bH)
	a = m.M
	if bI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	au = Fn8070(m, R)
	a = m.M
	if au == 0 {
		goto r
	}
	q = au
	goto s
X:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if av == 0 {
		goto Z
	}
	ay = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		l = ay
		n = c
		goto c
	}
	aA = m.G11
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	l = aA
	n = c
	goto c
Z:
	bJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111])))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aC == 0 {
		goto aa
	}
	bL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, o, aB)
	a = m.M
	d = bL
ab:
	x = 741
	S = 0
	if d != 0 {
		goto S
	}
	aD = S
	aE = x
	goto m
aa:
	bM = m.Env.PyObject_GetAttr(m, o, aB)
	a = m.M
	d = bM
	goto ab
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	e = bQ
	goto U
V:
	bR = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[111])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aJ == 0 {
		goto ac
	}
	bT = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	r = bT
ad:
	if r != 0 {
		goto ae
	}
	h = e
	i = d
	j = 0
	k = x
	goto a
ac:
	bU = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	r = bU
	goto ad
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	s = Fn8279(m, d, r)
	a = m.M
	if s == 0 {
		h = S
		i = d
		j = r
		k = x
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[112])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aR == 0 {
		goto af
	}
	bX = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = bX
ag:
	if f != 0 {
		goto ah
	}
	aU = 0
ai:
	h = s
	i = 0
	j = aU
	k = x
	goto a
af:
	bY = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = bY
	goto ag
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aX = Fn8350(m, s, t)
	a = m.M
	if aX != 0 {
		goto ak
	}
	h = s
	i = t
	j = 0
	k = x
	goto a
ah:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[111])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto al
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, f, aS)
	a = m.M
	t = b1
am:
	if t != 0 {
		goto aj
	}
	aU = f
	goto ai
al:
	b2 = m.Env.PyObject_GetAttr(m, f, aS)
	a = m.M
	t = b2
	goto am
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	l = aX
	n = c
	goto c
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, u, P, z, Q, A, R, aT, aU, B, S, C, T int32
	var v, aV, aW, aX, aY, aZ, U, D, E, V, a0, W, X, F, i, j int32
	var a1, a2, a3, a4, Y, a5, Z, c, k, a6, aa, a7, a8, e, ab, ac int32
	var a9, ba, d, ad, G, ae, af, ag, bb, bc, bd, be, ah, ai, aj, ak int32
	var bf, H, bg, al, bh, bi, bj, bk, l, o, bl, bm, p, am, an, I int32
	var ao, ap, aq, bn, J, ar, bo, bp, h, bq, as, br, bs, bt, bu, n int32
	var bv, bw, q, at, au, K, av, aw, ax, r, ay, az, aA, bx, aB, by int32
	var bz, L, bA, bB, aC, bC, aD, bD, bE, bF, bG, N, aE, aF, aG, f int32
	var aH, g, aI, aJ, aK, aL, s, w, bH, bI, bJ, x, aM, aN, y, aO int32
	var aP, aQ, t int32
	var bK int64
	_, _ = aX, bJ
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+94797, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn8063(m, aQ+11074, 1761, aQ+1558)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 11092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, w+94797, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto b
A:
	s = i + 3
	goto b
g:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aa == 0 {
		goto B
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, k, Z)
	a = m.M
	e = a7
C:
	ab = 1777
	if e == 0 {
		f = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		af = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
E:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if d == 0 {
		f = ab
		goto a
	}
	bb = m.G12
	if d == bb {
		goto m
	}
	bc = m.G11
	if d == bc {
		goto m
	}
	bd = m.G5
	if d != bd {
		goto F
	}
m:
	be = m.G12
	ai = base.B2i32(d == be)
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ai != 0 {
		goto H
	}
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	bg = m.G5
	if H == bg {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+84))
	bi = m.G20
	if al == bi {
		goto o
	}
	if bh&268435456 == 0 {
		goto o
	}
I:
	bj = m.Env.PyNumber_Remainder(m, H, c)
	a = m.M
	l = bj
J:
	o = 1778
	if l == 0 {
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bl = m.G24
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = Fn8056(m, bm, b+68, -2147483647)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if p == 0 {
		f = o
		goto a
	}
	I = 0
	Fn8097(m, p, I, I, I)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		f = o
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = o
a:
	aH = m.G1
	Fn8063(m, aH+11074, f, aH+1558)
	a = m.M
K:
	g = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		t = g
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		t = g
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		t = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto f
r:
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	V = U
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		s = D
		goto b
	}
	W = D + 1
	X = V + -1
	if X != 0 {
		D = W
		E = E + 4
		V = X
		goto M
	}
	F = W
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = F
	j = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	s = i + 1
	goto b
w:
	aY = m.G1
	aZ = Fn8248(m, l3, P, b+64, b+56, l2, u, aY+11092)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn8248(m, l3, P, b+64, b+56, l2, u, aT+11092)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto N
	}
	goto g
B:
	a8 = m.Env.PyObject_GetAttr(m, k, Z)
	a = m.M
	e = a8
	goto C
T:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = m.G1
	Fn8063(m, aG+11074, 1777, aG+1558)
	a = m.M
	goto K
F:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto G
H:
	aq = m.Env.PyObject_Size(m, c)
	a = m.M
	if aq != -1 {
		goto U
	}
	f = 1781
	goto a
o:
	bk = m.Env.PyUnicode_Format(m, H, c)
	a = m.M
	l = bk
	goto J
U:
	if aq < 5 {
		goto V
	}
	bn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[118])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		h = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[118])))
	h = bp
W:
	bq = m.G5
	if h == bq {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)+84))
	bs = m.G20
	if as == bs {
		goto t
	}
	if br&268435456 == 0 {
		goto t
	}
X:
	bt = m.Env.PyNumber_Remainder(m, h, c)
	a = m.M
	n = bt
Y:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bv = m.G24
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = Fn8056(m, bw, b+68, -2147483647)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto h
	}
	K = 0
	Fn8097(m, q, K, K, K)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ax = m.G1
	Fn8063(m, ax+11074, 1783, ax+1558)
	a = m.M
	r = 0
	if h == r {
		g = r
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		g = r
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	aB = b + 68
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[120])))
	bz = m.G34
	L = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if by != L {
		goto Z
	}
	aC = 24
aa:
	bC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(bC+aC)))
	if aD == 0 {
		goto v
	}
	bD = m.G34
	bE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, bD, aB, -2147483646, 0)
	a = m.M
	N = bE
ab:
	if N != 0 {
		g = N
		goto c
	}
	f = 1785
	goto a
t:
	bu = m.Env.PyUnicode_Format(m, h, c)
	a = m.M
	n = bu
	goto Y
v:
	bF = m.G34
	bG = m.Env.PyObject_VectorcallDict(m, bF, aB, int32(-2147483646), int32(0))
	a = m.M
	N = bG
	goto ab
Z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bA&8 == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aC = bB
	goto aa
}
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bj, b, bk, O, P, ac, bl, bm, j, E, bn, bo, bp, F, ad int32
	var c, bq, ae, br, af, bs, G, bt, bu, bv, ag, ah, bw, e, ai, bx int32
	var k, by, bz, f, bA, bB, aj, ak, bC, al, bD, am, bE, bF, d, an int32
	var bG, bH, bI, ao, Q, ap, aq, ar, as, bJ, bK, bL, bM, bN, at, au int32
	var bO, bP, z, R, bQ, S, H, av, h, bR, aw, bS, ax, bT, bU, l int32
	var I, ay, T, n, az, aA, bV, aB, J, bW, bX, bY, aC, i, aD, aE int32
	var bZ, b0, aF, b1, g, aG, b2, b3, aH, b4, b5, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, U, V, o, b6, b7, A, aS, aT, b8, b9, W int32
	var X, aU, aV, aW, aX, aY, Y, B, aZ, C, a0, a1, a2, a3, Z, s int32
	var a4, a5, t, u, a6, a7, a8, a9, v, w, x, p, y, ba, K, L int32
	var bb, bc, q, r, bd, be, N, bf, bg, bh, D int32
	var ca, cb, cc, bi, aa int64
	_, _ = bp, bv
	ab = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bk = m.G1
	ca = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == ab {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 25116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 95378
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, G+94797, b)
	a = m.M
a:
	bh = m.G1
	Fn8063(m, bh+25094, 1980, bh+1558)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
m:
	ai = 0
	if e != 0 {
		goto D
	}
	t = 0
	u = 1992
b:
	a6 = 0
	a7 = t
	a8 = u
E:
	a9 = 0
	v = a6
	w = a9
	x = a7
	p = a9
	y = a8
c:
	Fn8022(m, w)
	a = m.M
	Fn8022(m, x)
	a = m.M
	Fn8022(m, v)
	a = m.M
	ba = m.G1
	Fn8063(m, ba+25094, y, ba+1558)
	a = m.M
	if e == 0 {
		q = p
		r = ai
		goto f
	}
	K = p
	L = ai
F:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		q = K
		r = L
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		q = K
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = K
	r = L
f:
	if q == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = r
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		D = r
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		D = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = r
	goto d
G:
	bw = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bw
	goto m
H:
	if j == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[122])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto G
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bs
	goto m
k:
	if l2 != 1 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto h
l:
	bl = m.G1
	bm = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, O, bl+25116)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto H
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 25116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 95378
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, E+94797, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto l
D:
	bx = m.G5
	if e != bx {
		goto K
	}
	k = 1994
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[125])))
	f = Fn8058(m, bz)
	a = m.M
	if f == 0 {
		Z = k
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G20
	if bA != bB {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	o = c
o:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[126])))
	A = m.Env.PyUnicode_Format(m, b7, o)
	a = m.M
	if A == 0 {
		a6 = o
		a7 = f
		a8 = k
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = m.G21
	if b8 == b9 {
		goto M
	}
	aY = b + 68
	Y = 0
	B = f
	aZ = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	C = Fn8056(m, B, aY, aZ)
	a = m.M
	Fn8022(m, Y)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C != 0 {
		goto O
	}
	Z = k
n:
	t = 0
	u = Z
	goto b
O:
	s = 0
	Fn8097(m, C, s, s, s)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		t = s
		u = k
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		t = s
		u = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	u = k
	goto b
K:
	bC = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[111])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if am == 0 {
		goto P
	}
	bE = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bE
Q:
	an = 1995
	if d == 0 {
		Z = an
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G34
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[123])))
	if bG != bH {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q&1 == 0 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto S
	}
	h = d
j:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ax == 0 {
		goto T
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = bT
U:
	I = 1996
	if l != 0 {
		goto V
	}
	ay = 0
	U = ay
	V = ay
s:
	v = U
	w = 0
	x = V
	p = h
	y = I
	goto c
L:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		o = ak
		goto o
	}
	t = f
	u = k
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bF
	goto Q
t:
	if 1073741823 < S {
		h = H
		goto j
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		h = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = H
	goto j
e:
	if z != 0 {
		goto W
	}
	R = 0
	v = R
	w = d
	x = R
	p = R
	y = an
	goto c
X:
	bP = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	z = bP
	goto e
i:
	bO = m.Env.PyNumber_Rshift(m, d, ao)
	a = m.M
	z = bO
	goto e
R:
	ar = Q & 2
	as = int32(uint32(Q) >> 3)
	if as == 1 {
		goto Y
	}
	if as != 2 {
		goto Z
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bi = cb<<30 | cc
	if ar != 0 {
		goto aa
	}
	aa = bi
ab:
	if aa < 0 {
		goto i
	}
	bJ = m.Env.PyLong_FromLongLong(m, int64(uint64(aa)>>32))
	a = m.M
	z = bJ
	goto e
S:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	S = aq
	H = d
	goto t
Y:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar != 0 {
		goto ac
	}
	au = at
ad:
	if 0 <= au {
		goto X
	}
	goto i
Z:
	bK = m.G34
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+48))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	z = bN
	goto e
aa:
	aa = 0 - bi
	goto ab
ac:
	au = 0 - at
	goto ad
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bQ
	H = z
	goto t
T:
	bU = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = bU
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	n = Fn8056(m, l, b+68, -2147483647)
	a = m.M
	if n == T {
		U = T
		V = l
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bV = m.G1
	aB = 0
	J = m.Env.PyObject_Str(m, n)
	a = m.M
	if J == 0 {
		v = 0
		w = n
		x = aB
		p = h
		y = I
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[127])))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bY = m.G20
	if bX == bY {
		i = J
		goto v
	}
	aC = Fn8249(m, J, bW)
	a = m.M
	if aC != 0 {
		i = aC
		goto v
	}
	v = 0
	w = n
	x = aB
	p = h
	y = I
	goto c
v:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G20
	if bZ != b0 {
		goto ae
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		g = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	g = e
x:
	aG = 0
	if g != 0 {
		goto af
	}
	U = aG
	V = i
	goto s
ae:
	b1 = m.Env.PyObject_Str(m, e)
	a = m.M
	g = b1
	goto x
af:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	aN = Fn8292(m, b+64, 3, b4+b5+1, aI<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aI)>>(uint(aL)%32))&aM|(aH<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(aH)>>(uint(aL)%32))&aM))
	a = m.M
	if aN == 0 {
		v = aG
		w = g
		x = i
		p = h
		y = I
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	K = h
	L = aN
	goto F
M:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aU + 1
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aY = b + 64
	Y = X
	B = W
	aZ = 2
	goto N
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bf, b, c, bg, bh, ad, J, bi, bj, bk, bl, ae, K, bm, af int32
	var bn, bo, e, bp, bq, ag, ah, ai, br, L, y, aj, z, ak, bs, al int32
	var N, bt, am, bu, bv, d, bw, bx, O, an, ao, P, A, Q, ap, j int32
	var aq, by, bz, p, R, ar, as, at, bA, bB, bC, bD, bE, bF, bG, bH int32
	var au, S, bI, T, av, aw, ax, bJ, q, n, k, ay, bK, bL, r, U int32
	var az, aA, aB, bM, bN, bO, bP, bQ, bR, bS, bT, aC, aD, bU, s, t int32
	var aE, bV, bW, bX, V, bY, bZ, aF, b0, aG, b1, b2, b3, b4, o, aH int32
	var aI, aJ, aK, W, B, u, b5, C, aL, aM, f, w, x, aN, b6, b7 int32
	var b8, aO, b9, ca, aP, cb, cc, X, D, aQ, aR, v, aS, cd, ce, cf int32
	var aT, Y, aU, aV, E, aW, aX, aY, aZ, a0, a1, a2, Z, a3, F, G int32
	var g, h, i, H, a4, a5, a6, a7, a8, a9, l, aa, cg, ba, I, ab int32
	var ch, ci, bb, bc, cj, ck, bd, be int64
	var cl, cm float64
	ac = 0
	bf = m.G0
	b = bf - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bg {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ab = ac
	}
p:
	m.G0 = b + 16
	return ab
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	ab = I
	goto p
a:
	aa = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == aa {
		I = aa
		goto e
	}
	ba = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, ba+13965, l, ba+1558)
	a = m.M
	I = aa
	goto e
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		l = g
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		l = g
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = g
	goto a
f:
	g = F
	h = G
	i = 0
	goto b
j:
	a3 = 0
	g = Z
	h = a3
	i = a3
	goto b
g:
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if x != 0 {
		goto C
	}
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto q
	}
	b6 = m.G25
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn8086(m, aN, b7)
	a = m.M
	if b8 != 0 {
		goto D
	}
	g = 2355
	h = 0
	i = f
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G34
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	if ay != bK {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if U&1 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		t = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	t = r
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aE = b + 4
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[120])))
	bX = m.G62
	V = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bW != V {
		goto G
	}
	aF = 24
H:
	b0 = m.G62
	aG = *(*int32)(unsafe.Add(a, uint32(b0+aF)))
	if aG == 0 {
		goto s
	}
	b1 = m.G62
	b2 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b1, aE, -2147483646, 0)
	a = m.M
	o = b2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	W = 2355
	B = 0
	if o == B {
		F = W
		G = B
		goto f
	}
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		F = W
		G = B
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if C == 0 {
		g = W
		h = B
		i = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		f = u
		w = C
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		f = u
		w = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = u
	w = C
	goto g
c:
	if q != 0 {
		n = q
		goto k
	}
	Z = 2355
	goto j
J:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		goto K
	}
	ax = aw
L:
	bJ = m.Env.PyLong_FromLong(m, ax+1)
	a = m.M
	q = bJ
	goto c
M:
	T = 2354
	if 1073741823 < P {
		l = T
		goto a
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = T
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if l2 == S {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = au
	w = bI
	goto g
A:
	bh = m.G5
	if l2 == bh {
		goto O
	}
	ad = 2346
	J = 0
	if l2 == J {
		F = ad
		G = J
		goto f
	}
	bi = m.G1
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+32934)
	a = m.M
	F = ad
	G = J
	goto f
O:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[112])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto P
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	e = bn
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto R
	}
	l = 2353
	goto a
P:
	bo = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	e = bo
	goto Q
R:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G34
	if bp != bq {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto T
	}
	z = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[129])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == ak {
		goto U
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, N, al)
	a = m.M
	d = bu
V:
	if d != 0 {
		goto W
	}
	Z = 2354
	goto j
v:
	if 1073741823 < L {
		z = y
		goto l
	}
	aj = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		z = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = y
	goto l
S:
	ai = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ai != 0 {
		goto X
	}
	Z = 2353
	goto j
T:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	L = ah
	y = e
	goto v
X:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	L = br
	y = ai
	goto v
U:
	bv = m.Env.PyObject_GetAttr(m, N, al)
	a = m.M
	d = bv
	goto V
W:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G34
	if bw != bx {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O <= 1073741823 {
		goto Z
	}
	A = O
	Q = d
w:
	if 1073741823 < A {
		goto x
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = m.G34
	bz = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[130])))
	if aq != by {
		goto aa
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&1 == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		n = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = p
	goto k
Y:
	ao = m.Env.PyNumber_Long(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		goto M
	}
	A = P
	Q = ao
	goto w
Z:
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	A = an
	Q = d
	goto w
aa:
	bF = m.G33
	if aq != bF {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_add(cl, float64(1)))
	a = m.M
	q = bG
	goto c
ab:
	as = R & 2
	at = int32(uint32(R) >> 3)
	if at == 1 {
		goto J
	}
	if at != 2 {
		goto ad
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bb = ch<<30 | ci
	if as != 0 {
		goto ae
	}
	bc = bb
af:
	bA = m.Env.PyLong_FromLongLong(m, bc+1)
	a = m.M
	q = bA
	goto c
ad:
	bB = m.G34
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	q = bE
	goto c
ae:
	bc = 0 - bb
	goto af
ac:
	bH = m.Env.PyNumber_Add(m, j, p)
	a = m.M
	q = bH
	goto c
N:
	g = 2356
	h = S
	i = au
	goto b
K:
	ax = 0 - aw
	goto L
d:
	if s != 0 {
		t = s
		goto r
	}
	g = 2355
	h = n
	i = 0
	goto b
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aA != 0 {
		goto ah
	}
	aD = aC
ai:
	bU = m.Env.PyLong_FromLong(m, aD+1)
	a = m.M
	s = bU
	goto d
E:
	bR = m.G33
	if ay != bR {
		goto aj
	}
	cm = *(*float64)(unsafe.Add(a, uint32(k)+8))
	bS = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	s = bS
	goto d
F:
	aA = U & 2
	aB = int32(uint32(U) >> 3)
	if aB == 1 {
		goto ag
	}
	if aB != 2 {
		goto ak
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bd = cj<<30 | ck
	if aA != 0 {
		goto al
	}
	be = bd
am:
	bM = m.Env.PyLong_FromLongLong(m, be+1)
	a = m.M
	s = bM
	goto d
ak:
	bN = m.G34
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, k, r)
	a = m.M
	s = bQ
	goto d
al:
	be = 0 - bd
	goto am
aj:
	bT = m.Env.PyNumber_Add(m, k, r)
	a = m.M
	s = bT
	goto d
ah:
	aD = 0 - aC
	goto ai
s:
	b3 = m.G62
	b4 = m.Env.PyObject_VectorcallDict(m, b3, aE, int32(-2147483646), int32(0))
	a = m.M
	o = b4
	goto I
G:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if bY&8 == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aF = bZ
	goto H
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		I = a0
		goto e
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	I = a2
	goto e
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	aO = m.G5
	if x == aO {
		X = aO
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = m.G34
	if b9 == ca {
		X = x
		goto m
	}
	aP = 0
	cb = Fn8378(m, b+12)
	a = m.M
	if aP <= cb {
		goto an
	}
	g = 2355
	h = aP
	i = f
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aT = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cf, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if Y != 0 {
		goto ap
	}
	g = 2356
	h = aT
	i = f
	goto b
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cc
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = Y
	goto p
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aQ, d, aR, A, B, S, aS, aT, n, v, aU, aV, aW, w, T int32
	var c, U, x, V, aX, W, X, i, aY, y, aZ, a0, a1, Y, Z, C int32
	var a2, aa, ab, ac, ad, ae, af, b, a3, ag, a4, ah, a5, a6, D, h int32
	var a7, ai, a8, aj, a9, ba, E, bb, ak, bc, al, bd, be, F, am, bf int32
	var G, bg, q, an, ao, bh, bi, bj, ap, j, bk, aq, bl, ar, bm, bn int32
	var H, as, at, bo, au, bp, av, bq, br, I, bs, aw, bt, ax, bu, bv int32
	var J, bw, ay, bx, az, by, bz, K, bA, aA, bB, aB, bC, bD, L, bE int32
	var aC, bF, aD, bG, bH, N, bI, aE, bJ, aF, bK, bL, O, bM, aG, bN int32
	var aH, bO, bP, P, bQ, aI, bR, aJ, bS, bT, Q, r, bU, bV, bW, bX int32
	var aK, s, bY, bZ, b0, b1, k, t, e, f, g, aL, l, o, aM, aN int32
	var z, aO, aP, u int32
	var b2, p int64
	_, _, _ = aW, aY, a1
	R = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	aR = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = b2
	if l3 == R {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 36615
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 95378
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+94797, d)
	a = m.M
b:
	af = m.G1
	Fn8733(m, af+36602, 15, af+2579)
	a = m.M
	u = 0
d:
	m.G0 = d + 80
	return u
c:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z == 0 {
		u = l
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		u = l
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		u = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = l
	goto d
a:
	Fn8723(m, g)
	a = m.M
	aL = m.G1
	Fn8733(m, aL+36602, e, aL+2579)
	a = m.M
	l = 0
	o = f
	goto c
i:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[135])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto p
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	D = a5
q:
	h = 0
	if D != 0 {
		goto r
	}
	e = 16
	f = b
	g = h
	goto a
j:
	C = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aa = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, x, C)
	a = m.M
	if aa != 0 {
		b = aa
		goto i
	}
	ab = 15
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		e = ab
		f = ac
		g = C
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	e = ab
	f = ae
	g = C
	goto a
s:
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
e:
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	if V < 1 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aX != 60 {
		goto j
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[134]))) = X
	i = *(*int32)(unsafe.Add(a, uint32(W+903716+X<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	aY = m.Env.PyObject_Init(m, i, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
	goto i
f:
	if l2 != 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	c = w
	goto e
g:
	aS = m.G1
	aT = Fn8790(m, l3, l1+l2<<2, d+64, d+76, l2, A, aS+36615)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aT < 0 {
		goto s
	}
	if l2 != 0 {
		c = n
		goto e
	}
	if n != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v + 36615
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v + 95378
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+94797, d+32)
	a = m.M
	goto b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	goto g
p:
	a6 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	D = a6
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[136])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto v
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	E = a9
w:
	if E != 0 {
		goto x
	}
	e = 17
	f = b
	g = h
	goto a
v:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	E = ba
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bb = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[137])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if al == 0 {
		goto y
	}
	bd = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	F = bd
z:
	if F != 0 {
		goto A
	}
	e = 18
	f = b
	g = h
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	F = be
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[138])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[139])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if q == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		j = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
	j = q
k:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto C
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, j, aq)
	a = m.M
	H = bm
D:
	if H != 0 {
		goto E
	}
	e = 19
	f = b
	g = j
	goto a
B:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto F
	}
	e = 19
	f = b
	g = h
	goto a
l:
	ap = Fn8743(m, G)
	a = m.M
	if ap != 0 {
		j = ap
		goto k
	}
	e = 19
	f = b
	g = h
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
C:
	bn = m.Env.PyObject_GetAttr(m, j, aq)
	a = m.M
	H = bn
	goto D
E:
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	bo = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if av == 0 {
		goto G
	}
	bq = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	I = bq
H:
	if I != 0 {
		goto I
	}
	e = 20
	f = b
	g = h
	goto a
G:
	br = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	I = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[142])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto J
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	J = bu
K:
	if J != 0 {
		goto L
	}
	e = 21
	f = b
	g = h
	goto a
J:
	bv = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	J = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[143])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto M
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	K = by
N:
	if K != 0 {
		goto O
	}
	e = 22
	f = b
	g = h
	goto a
M:
	bz = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	K = bz
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[144])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto P
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	L = bC
Q:
	if L != 0 {
		goto R
	}
	e = 23
	f = b
	g = h
	goto a
P:
	bD = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	L = bD
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	bE = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[145])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aD == 0 {
		goto S
	}
	bG = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	N = bG
T:
	if N != 0 {
		goto U
	}
	e = 24
	f = b
	g = h
	goto a
S:
	bH = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	N = bH
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto V
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	O = bK
W:
	if O != 0 {
		goto X
	}
	e = 25
	f = b
	g = h
	goto a
V:
	bL = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	O = bL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[147])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto Y
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	P = bO
Z:
	if P != 0 {
		goto aa
	}
	e = 26
	f = b
	g = h
	goto a
Y:
	bP = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	P = bP
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[148])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aJ == 0 {
		goto ab
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	Q = bS
ac:
	if Q != 0 {
		goto ad
	}
	e = 27
	f = b
	g = h
	goto a
ab:
	bT = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	Q = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	r = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	aK = Fn8739(m, r+768136, bU, b, bV, bW, bX)
	a = m.M
	if aK == 0 {
		e = 29
		f = b
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	k = Fn8739(m, s+768152, bY, b, bZ, b0, b1)
	a = m.M
	if k == 0 {
		e = 66
		f = b
		g = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= t {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	if t == 1073741823 {
		l = k
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		l = k
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	o = b
	goto c
}
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a7, b, U, I, J, V, K, W, a8, a9, X, ba, Y, bb, Z int32
	var v, bc, L, bd, N, aa, O, ab, be, ac, bf, ad, w, bg, bh, bi int32
	var x, f, ae, g, y, bj, bk, c, af, bl, bm, h, ag, ah, ai, aj int32
	var bn, ak, bo, al, bp, bq, d, am, an, br, bs, j, ao, P, ap, aq int32
	var ar, Q, k, as, at, au, av, aw, bt, ax, bu, ay, bv, bw, e, az int32
	var bx, aA, by, aB, bz, bA, l, aC, aD, bB, bC, aE, aF, aG, aH, aI int32
	var aJ, n, t, o, p, aK, aL, aM, aN, q, r, R, S, aO, z, A int32
	var aP, aQ, i, s, aR, aS, B, aT, aU, C, aV, aW, D, aX, aY, aZ int32
	var E, bD, bE, bF, F, a0, a1, G, a2, a3, H, a4, a5, a6, u int32
	var bG, bH int64
	_, _ = bi, bF
	T = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	U = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == T {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 55310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24961
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+94797, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	a6 = m.G1
	Fn9023(m, a6+55290, 176, a6+2340)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 55310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+94797, b+32)
	a = m.M
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[156])))
	c = Fn9019(m, bk, y, y)
	a = m.M
	if c == y {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bm, b+80, int32(-2147483646), int32(0))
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
	if h != 0 {
		goto F
	}
	R = f
	S = 184
r:
	aO = m.G1
	Fn9023(m, aO+55290, S, aO+2340)
	a = m.M
	z = 0
	A = R
G:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		i = z
		s = A
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		i = z
		s = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	s = A
h:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		u = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		u = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		u = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = i
	goto c
m:
	if l2 != 2 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	be = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto J
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
J:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	x = ad
	goto d
n:
	a8 = m.G1
	a9 = Fn9127(m, l3, l1+l2<<2, b+80, b+64, l2, I, a8+55310)
	a = m.M
	if a9 < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		v = X
		goto K
	}
	ba = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto L
	}
	bb = m.G12
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
L:
	Z = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	v = Z
K:
	if 1 < uint32(l2) {
		x = v
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto p
	}
	L = l2 + 1
	if L == 2 {
		x = v
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bd == 0 {
		aZ = L
		goto p
	}
	x = v
	goto d
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	goto n
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto o
a:
	R = q
	S = r
	goto r
k:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if p == 0 {
		q = n
		r = o
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		q = n
		r = o
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		q = n
		r = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = n
	r = o
	goto a
D:
	aJ = m.G1
	Fn9023(m, aJ+55290, 182, aJ+2340)
	a = m.M
	i = y
	s = f
	goto h
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[158])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto O
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	d = bp
P:
	am = 185
	if d == 0 {
		q = h
		r = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bs, b+80, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto l
	}
	P = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aq = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap
R:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if j == 0 {
		q = h
		r = am
		goto a
	}
	Q = 0
	k = Fn9143(m, j, 1, Q)
	a = m.M
	if k != 0 {
		goto S
	}
	n = h
	t = j
	o = 185
	p = Q
	goto k
O:
	bq = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	d = bq
	goto P
S:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
T:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[158])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ay == 0 {
		goto U
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	e = bv
V:
	az = 186
	if e != 0 {
		goto W
	}
	n = k
	t = g
	o = az
	p = Q
	goto k
U:
	bw = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	e = bw
	goto V
W:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[160])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto X
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	l = bz
Y:
	if l != 0 {
		goto Z
	}
	n = k
	t = g
	o = az
	p = e
	goto k
X:
	bA = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	l = bA
	goto Y
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aE = m.Env.PyObject_VectorcallMethod(m, bC, b+80, int32(-2147483644), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aE != 0 {
		z = aE
		A = k
		goto G
	}
	R = k
	S = 186
	goto r
}
func Fn9169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, R, bc, E, F, S, bd, be, T, bf, U, bg, V, G, bh int32
	var v, bi, bj, bk, w, W, X, H, Y, bl, Z, bm, aa, x, ab, ac int32
	var bn, I, bo, l, ad, bp, y, bq, br, bs, z, ae, af, ag, ah, ai int32
	var bt, bu, bv, J, bw, K, n, aj, bx, by, ak, bz, L, bA, o, al int32
	var am, bB, bC, bD, an, f, bE, bF, N, O, ao, ap, aq, ar, as, i int32
	var p, at, au, A, av, aw, ax, ay, az, aA, aB, bG, P, bH, q, aC int32
	var aD, bI, bJ, bK, aE, c, bL, aF, bM, aG, bN, bO, d, B, aH, bP int32
	var bQ, j, g, aI, aJ, aK, aL, bR, aM, Q, bS, aN, h, r, s, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, k, a2, a3 int32
	var a4, a5, e, a6, t, C, a7, a8, D, a9, ba, u int32
	var bT int64
	_, _ = bk, bs
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bT = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto g
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 55310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 95378
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+94797, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	ag = m.G1
	Fn9023(m, ag+55264, 353, ag+2340)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		u = t
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		u = t
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = t
	goto d
a:
	a6 = m.G1
	Fn9023(m, a6+55264, e, a6+2340)
	a = m.M
	t = 0
	goto p
b:
	aB = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[164])))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[165])))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bG, P, bH)
	a = m.M
	if q == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		c = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	c = q
q:
	bL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[166])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aG == 0 {
		goto G
	}
	bN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	d = bN
H:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto I
	}
	if 1073741823 < B {
		goto r
	}
	aH = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G21
	if bP != bQ {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
L:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bR = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[167])))
	if aM == 0 {
		goto M
	}
	h = aM
	r = j
	s = g
	aO = b + 64
	aP = 2
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
O:
	aR = m.Env.PyObject_Vectorcall(m, r, aO, aP, h)
	a = m.M
	if s == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aR == 0 {
		goto e
	}
	t = aR
	goto p
k:
	ak = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164])))
	L = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[168])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bz, L, bA)
	a = m.M
	if o == 0 {
		goto P
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		f = o
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
	f = o
v:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G21
	if bE == bF {
		goto Q
	}
	as = b + 68
	i = 0
	p = f
	at = -2147483648
R:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	A = Fn9033(m, p, as, at)
	a = m.M
	if i == au {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if A != 0 {
		goto S
	}
	e = 359
	goto a
x:
	if 1073741823 < K {
		goto y
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bx = m.G5
	if n == bx {
		goto k
	}
	goto b
T:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto z
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ai, bu)
	a = m.M
	if bv != 0 {
		goto U
	}
	e = 358
	goto a
V:
	ah = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	K = ah
	n = l
	goto x
m:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[165])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bn, I, bo)
	a = m.M
	if l == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad < 1073741824 {
		goto V
	}
	bp = m.G5
	if l == bp {
		goto k
	}
	goto b
n:
	if l2 != 1 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bl = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Z {
		goto X
	}
	bm = m.G12
	*(*int32)(unsafe.Add(a, uint32(bm))) = Z + 1
X:
	aa = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	x = aa
	goto m
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
o:
	bd = m.G1
	be = Fn9127(m, l3, l1+l2<<2, b+64, b+56, l2, E, bd+55310)
	a = m.M
	if be < 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		G = T
		goto Y
	}
	bf = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < U {
		goto Z
	}
	bg = m.G12
	*(*int32)(unsafe.Add(a, uint32(bg))) = U + 1
Z:
	V = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	G = V
Y:
	if l2 != 0 {
		x = G
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh != 0 {
		x = G
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 55310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, v+94797, b+32)
	a = m.M
	goto g
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	goto o
z:
	J = Fn9040(m, I)
	a = m.M
	if J != 0 {
		goto ab
	}
	e = 358
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bw
	n = J
	goto x
y:
	by = m.G5
	if n != by {
		goto b
	}
	goto k
P:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto A
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, am, bC)
	a = m.M
	if bD != 0 {
		goto ac
	}
	e = 359
	goto a
A:
	an = Fn9040(m, L)
	a = m.M
	if an != 0 {
		f = an
		goto v
	}
	e = 359
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Q:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto B
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	as = b + 64
	i = O
	p = N
	at = 1
	goto R
S:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
e:
	e = 360
	goto a
F:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto af
	}
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, aD, bJ)
	a = m.M
	if bK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aE = Fn9040(m, P)
	a = m.M
	if aE == 0 {
		goto e
	}
	c = aE
	goto q
G:
	bO = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	d = bO
	goto H
C:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto e
f:
	a2 = 360
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		e = a2
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		e = a2
		goto a
	}
	a5 = k
	goto C
ag:
	k = d
	goto f
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		k = j
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		k = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = j
	goto f
I:
	aY = 360
	if 1073741823 < B {
		e = aY
		goto a
	}
	aZ = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ == 0 {
		a5 = c
		goto C
	}
	e = aY
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[167])))
	if aN == Q {
		goto ag
	}
	h = aN
	r = d
	s = Q
	aO = b + 68
	aP = -2147483647
	goto N
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, P, a3, Q, B, C, R, D, S, a4, a5, T, t, U, E int32
	var a6, u, a7, a8, a9, v, V, W, w, X, F, G, Y, x, Z, c int32
	var d, aa, ab, ba, bb, i, H, ac, j, bc, ad, ae, af, bd, be, bf int32
	var y, ag, ah, ai, aj, ak, bg, bh, bi, bj, bk, bl, bm, bn, al, am int32
	var bo, k, l, I, bp, bq, br, e, an, ao, ap, aq, bs, ar, as, bt int32
	var bu, bv, bw, bx, at, au, av, aw, ax, J, ay, K, by, az, aA, o int32
	var bz, aB, aC, aD, aE, bA, L, bB, p, aF, aG, bC, bD, bE, aH, bF int32
	var bG, bH, bI, bJ, f, bK, bL, N, O, aI, aJ, aK, aL, q, n, aM int32
	var aN, aO, aP, aQ, aR, aS, h, aT, r, aU, aV, g, z, aW, aX, A int32
	var aY, aZ, s int32
	var bM, bN, bO, a0, a1 int64
	var bP, bQ float64
	_, _, _, _ = a9, bc, bf, bJ
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	bM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto g
	}
	if B == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4819
	bc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ad = j + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto G
	}
	ae = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto I
	}
	af = j + 24961
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+94797, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	ai = m.G1
	Fn9582(m, ai+4785, 29, ai+3834)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = g
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		s = g
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = g
	goto e
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		g = r
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto b
a:
	aT = m.G1
	Fn9582(m, aT+4785, h, aT+3834)
	a = m.M
	r = 0
	goto j
k:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G21
	if bK == bL {
		goto K
	}
	q = f
	n = 0
	aM = b + 84
	aN = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aO = Fn9572(m, q, aM, aN)
	a = m.M
	if n == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if aO != 0 {
		r = aO
		goto j
	}
	h = 34
	goto a
s:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = m.G1
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+58379, b+32)
	a = m.M
	h = 33
	goto a
t:
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[176])))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[177])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, L, bB)
	a = m.M
	if p == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		f = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	f = p
	goto k
u:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if K == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if by == 0 {
		goto s
	}
	az = 33
	aA = m.G5
	o = m.Env.PySlice_New(m, aA, e, aA)
	a = m.M
	if o == 0 {
		h = az
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aB = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if aB == 0 {
		h = az
		goto a
	}
	r = aB
	goto j
m:
	if J == 0 {
		goto t
	}
	goto u
N:
	ax = m.G1
	Fn9582(m, ax+4785, 31, ax+3834)
	a = m.M
	g = 0
	goto b
O:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = m.G1
	Fn9582(m, aw+4785, 31, aw+3834)
	a = m.M
	g = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	I = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, br, b+80, int32(-2147483644), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if e == 0 {
		goto N
	}
	bs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[175])))
	if e == ar {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G34
	if as != bt {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu&-6 != 10 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = base.B2i32(bv != 1)
	goto m
c:
	if k == 0 {
		goto O
	}
	l = k
	goto n
Q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj != 0 {
		goto R
	}
	am = al
S:
	bo = m.Env.PyLong_FromLong(m, am+1)
	a = m.M
	k = bo
	goto c
T:
	bl = m.G33
	if ab != bl {
		goto U
	}
	bP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bm = m.Env.PyFloat_FromDouble(m, base.F64_add(bP, float64(1)))
	a = m.M
	k = bm
	goto c
V:
	aj = H & 2
	ak = int32(uint32(H) >> 3)
	if ak == 1 {
		goto Q
	}
	if ak != 2 {
		goto W
	}
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a0 = bN<<30 | bO
	if aj != 0 {
		goto X
	}
	a1 = a0
Y:
	bg = m.Env.PyLong_FromLongLong(m, a1+1)
	a = m.M
	k = bg
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G34
	bb = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[171])))
	if ab != ba {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H&1 == 0 {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		l = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	l = i
	goto n
o:
	switch l2 + -1 {
	case 0:
		F = 0
		goto z
	case 1:
		goto aa
	default:
		goto D
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
p:
	a4 = m.G1
	a5 = Fn9680(m, l3, l1+l2<<2, b+80, b+72, l2, B, a4+4819)
	a = m.M
	if a5 < 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T != 0 {
		E = T
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	E = t
ab:
	if l2 != 0 {
		c = E
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 != 0 {
		c = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 4819
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 95378
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+94797, b+48)
	a = m.M
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto q
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		c = F
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	c = x
	goto f
aa:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	F = w
	goto z
E:
	ad = j + 7675
	goto F
G:
	ae = 1
	goto H
I:
	af = j + 95378
	goto J
W:
	bh = m.G34
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	k = bk
	goto c
X:
	a1 = 0 - a0
	goto Y
U:
	bn = m.Env.PyNumber_Add(m, c, i)
	a = m.M
	k = bn
	goto c
R:
	am = 0 - al
	goto S
P:
	bw = m.G33
	if as == bw {
		bQ = *(*float64)(unsafe.Add(a, uint32(e)+8))
		J = base.F64_ne(bQ, float64(-1))
		goto m
	}
	bx = m.Env.PyObject_RichCompare(m, e, ar, int32(3))
	a = m.M
	at = Fn9682(m, bx)
	a = m.M
	if 0 <= at {
		J = at
		goto m
	}
	h = 32
	goto a
M:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aG, bD)
	a = m.M
	if bE != 0 {
		goto ai
	}
	h = 34
	goto a
A:
	aH = Fn9585(m, L)
	a = m.M
	if aH != 0 {
		f = aH
		goto k
	}
	h = 34
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	q = N
	n = O
	aM = b + 80
	aN = 3
	goto L
}
func Fn11905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, O, aA, p, P, v, Q, w, R, x, aB, aC, y, S, z int32
	var T, q, aD, aE, aF, A, aG, aH, U, B, C, V, aI, W, X, D int32
	var f, g, aJ, aK, aL, aM, Y, c, d, i, aN, Z, aO, aP, aQ, E int32
	var aR, aS, aa, aT, aU, ab, aV, r, F, ac, ad, ae, af, j, aW, ag int32
	var G, H, I, aX, aY, J, ah, aZ, K, a0, a1, ai, a2, a3, a4, a5 int32
	var a6, a7, a8, aj, a9, ba, ak, bb, L, bc, bd, be, bf, bg, al, bh int32
	var bi, bj, bk, bl, bm, am, bn, bo, bp, bq, br, bs, an, ao, N, bt int32
	var bu, h, ap, e, aq, ar, as, at, k, s, bv, bw, bx, t, au, av int32
	var u, aw, ax, ay, l int32
	var by int64
	var bz, bA, n, o float64
	_, _ = aF, bx
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	by = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto n
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 39584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+94797, b)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ay = m.G1
	Fn11778(m, ay+39575, 35, ay+2537)
	a = m.M
	l = 0
g:
	m.G0 = b + 80
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 39584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, s+94797, b+32)
	a = m.M
	goto e
t:
	k = f + 2
	goto d
u:
	k = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G33
	if i != aN {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G33
	if Z != aO {
		goto w
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aP = m.G12
	if base.F64_ne(bA, bz) != 0 {
		goto b
	}
	e = aP
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		l = e
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		l = e
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		l = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto g
p:
	U = (2 - l2) & 3
	if U == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	V = U
y:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		k = B
		goto d
	}
	W = B + 1
	X = V + -1
	if X != 0 {
		B = W
		C = C + 4
		V = X
		goto y
	}
	D = W
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = D
	g = b + 72 + D<<2
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = f
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto A
	}
	k = f + 1
	goto d
q:
	A = 0
	aG = m.G1
	aH = Fn11892(m, l3, P, b+56, A, b+72, l2, p, aG+39584, A)
	a = m.M
	if aH < A {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto h
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aB = m.G1
	aC = Fn11892(m, l3, P, b+56, x, b+72, l2, p, aB+39584, x)
	a = m.M
	if aC < x {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto n
A:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto u
	}
	Y = f + 4
	if Y != 2 {
		f = Y
		g = g + 16
		goto z
	}
	goto h
j:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	e = h
	goto a
k:
	bu = m.G11
	h = bu
	goto j
l:
	bt = m.G12
	if N == 0 {
		h = bt
		goto j
	}
	goto k
c:
	an = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if an != 0 {
		e = an
		goto a
	}
	ao = m.G1
	Fn11778(m, ao+39575, 37, ao+2537)
	a = m.M
	e = 0
	goto a
F:
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = br - bs
	goto l
G:
	bl = m.G36
	if i != bl {
		goto c
	}
	bm = m.G12
	if d == c {
		e = bm
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G36
	if am != bn {
		goto H
	}
	bo = Fn11907(m, d, c)
	a = m.M
	e = bo
	goto a
I:
	bj = m.G36
	if ak != bj {
		goto c
	}
	bk = Fn11906(m, d, c)
	a = m.M
	e = bk
	goto a
b:
	bi = m.G11
	e = bi
	goto a
v:
	aT = m.G34
	if i != aT {
		goto J
	}
	aU = m.G12
	if d == c {
		e = aU
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G34
	if ab != aV {
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != F {
		goto L
	}
	j = int32(uint32(r) >> 3)
M:
	aW = m.G12
	if j == 0 {
		h = aW
		goto j
	}
	if j == 1 {
		goto F
	}
	ag = j<<2 + 8
	G = j
	H = d + ag
	I = c + ag
N:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aX - aY
	if uint32(G) < 2 {
		N = J
		goto l
	}
	ah = -4
	if J == 0 {
		G = G + -1
		H = H + ah
		I = I + ah
		goto N
	}
	N = J
	goto l
w:
	aQ = m.G34
	if Z != aQ {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(E) {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = m.G12
	if base.F64_ne(n, base.F64_convert_i32_s(aR*(1-E&3))) != 0 {
		goto b
	}
	e = aS
	goto a
O:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(n)<<1) {
		goto b
	}
	aa = E & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto P
	}
	if 1 < uint32(aa) {
		goto b
	}
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
P:
	if aa == 0 {
		goto b
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
J:
	a2 = m.G20
	if i != a2 {
		goto Q
	}
	a3 = m.G12
	if d == c {
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G20
	if a4 != a5 {
		goto c
	}
	a6 = m.G11
	a7 = m.G12
	a8 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if a8 != 0 {
		goto R
	}
	aj = a6
S:
	e = aj
	goto a
K:
	aZ = m.G33
	if ab != aZ {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(K) {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = m.G12
	if base.F64_ne(o, base.F64_convert_i32_s(a0*(1-K&3))) != 0 {
		goto b
	}
	e = a1
	goto a
L:
	ac = 3
	ad = r & ac
	if ad != F&ac {
		goto k
	}
	ae = 3
	af = int32(uint32(r) >> (uint(ae) % 32))
	if base.B2i32(af-int32(uint32(F)>>(uint(ae)%32)) != 0)&base.B2i32(ad != 1) != 0 {
		goto k
	}
	j = af
	goto M
T:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		goto b
	}
	ai = K & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto U
	}
	if 1 < uint32(ai) {
		goto b
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
U:
	if ai == 0 {
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Q:
	a9 = m.G35
	if i != a9 {
		goto G
	}
	ba = m.G12
	if d == c {
		e = ba
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G35
	if ak != bb {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != bc {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bd != be {
		goto b
	}
	bf = m.G12
	if L == 1 {
		e = bf
		goto a
	}
	bg = m.G12
	al = 16
	bh = m.Env.Memcmp(m, d+al, c+al, L)
	a = m.M
	if bh == 0 {
		e = bg
		goto a
	}
	goto b
R:
	aj = a7
	goto S
H:
	bp = m.G35
	if am != bp {
		goto c
	}
	bq = Fn11908(m, d, c)
	a = m.M
	e = bq
	goto a
}
