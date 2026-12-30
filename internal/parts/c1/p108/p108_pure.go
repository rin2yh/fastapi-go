//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p107"
	"unsafe"
)

func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, S, a6, u, T, C, U, D, V, E, a7, a8, F, W, G int32
	var X, v, a9, ba, bb, H, bc, bd, Y, I, J, Z, be, aa, ab, K int32
	var h, i, bf, bg, bh, bi, ac, g, L, ad, bj, c, bk, bl, ae, af int32
	var bm, bn, d, w, ag, bo, N, bp, n, ah, ai, bq, br, bs, aj, e int32
	var bt, ak, bu, al, bv, bw, j, bx, by, O, P, am, an, ao, ap, o int32
	var k, aq, ar, as, p, at, au, av, aw, ax, ay, f, az, aA, aB, aC int32
	var aD, aE, bz, bA, Q, R, aF, aG, aH, aI, q, aJ, l, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, r, x, aW, aX, y, aY, aZ int32
	var s, z, bB, bC, bD, A, a0, a1, B, a2, a3, a4, t int32
	var bE int64
	_, _ = bb, bD
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bE = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 66116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+98397, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a4 = m.G1
	Fn268(m, a4+66111, 220, a4+874)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 66116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 26280
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+98397, b+32)
	a = m.M
	goto b
B:
	s = h + 2
	goto a
C:
	s = h + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		c = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bj
D:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if af == 0 {
		goto E
	}
	bm = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	d = bm
F:
	w = 0
	if d == w {
		f = w
		goto f
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		e = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	e = n
o:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto H
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	j = bv
I:
	if j != 0 {
		goto J
	}
	f = e
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aV = m.G1
	Fn268(m, aV+66111, 221, aV+874)
	a = m.M
	r = 0
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		t = r
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
q:
	Y = (2 - l2) & 3
	if Y == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	Z = Y
M:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		s = I
		goto a
	}
	aa = I + 1
	ab = Z + -1
	if ab != 0 {
		I = aa
		J = J + 4
		Z = ab
		goto M
	}
	K = aa
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = K
	i = b + 56 + K<<2
N:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		s = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto O
	}
	s = h + 1
	goto a
y:
	H = 0
	bc = m.G1
	bd = Fn316(m, l3, T, b+64, H, b+56, l2, u, bc+66116, H)
	a = m.M
	if bd < H {
		goto b
	}
	goto q
m:
	if l2 != 2 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	a7 = m.G1
	a8 = Fn316(m, l3, T, b+64, E, b+56, l2, u, a7+66116, E)
	a = m.M
	if a8 < E {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
O:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto C
	}
	ac = h + 4
	if ac != 2 {
		h = ac
		i = i + 16
		goto N
	}
	goto e
E:
	bn = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	d = bn
	goto F
T:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G32
	if bz == bA {
		goto U
	}
	q = c
	aJ = b + 68
	l = 0
	aK = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aL = 0
	aM = Fn270(m, q, aJ, aK, aL)
	a = m.M
	if l == aL {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aM != 0 {
		r = aM
		goto K
	}
	goto g
G:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs == 0 {
		f = w
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn271(m, N)
	a = m.M
	if aj == 0 {
		f = w
		goto f
	}
	e = aj
	goto o
H:
	bw = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	j = bw
	goto I
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G32
	if bx == by {
		goto X
	}
	o = e
	k = 0
	aq = b + 68
	ar = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	as = 0
	p = Fn270(m, o, aq, ar, as)
	a = m.M
	if k == as {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p != 0 {
		goto T
	}
	f = 0
	goto f
X:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	o = O
	k = P
	aq = b + 64
	ar = 3
	goto Y
U:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	q = Q
	aJ = b + 64
	l = R
	aK = 3
	goto V
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aW, b, Q, q, R, B, S, C, T, D, U, aX, aY, E, V int32
	var F, W, G, X, r, aZ, a0, a1, a2, a3, Y, Z, H, I, a4, J int32
	var K, j, k, a5, a6, a7, a8, aa, a9, ab, c, i, ac, ba, bb, ad int32
	var ae, af, ag, ah, bc, bd, g, ai, aj, be, ak, bf, al, bg, bh, e int32
	var n, am, an, L, bi, ao, bj, bk, d, ap, aq, ar, as, at, au, bl int32
	var bm, s, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, l, aF, bn int32
	var t, N, O, aG, aH, aI, h, u, aJ, aK, v, aL, aM, w, aN, aO int32
	var o, x, bo, bp, bq, y, aP, aQ, z, aR, aS, A, aT, aU, aV, p int32
	var br, bs int64
	_, _ = a1, bq
	P = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == P {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 34677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+98397, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aV = m.G1
	Fn363(m, aV+34669, 46, aV+2861)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 34677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+98397, b+32)
	a = m.M
	goto d
B:
	o = k + 2
	goto b
C:
	o = k + 3
	goto b
D:
	o = l2 + I
	goto b
g:
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	if c != i {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ad = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if ad != 0 {
		f = ad
		goto c
	}
	aH = 48
G:
	aI = m.G1
	Fn363(m, aI+34669, aH, aI+2861)
	a = m.M
	h = 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = h
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		p = h
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		p = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto f
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto H
	}
	H = b + 80 + l2<<2
	I = 0
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		goto D
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto I
	}
	K = l2 + J
H:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + K<<2
	k = K
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 == 0 {
		o = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a6 != 0 {
		goto K
	}
	o = k + 1
	goto b
y:
	a2 = m.G1
	a3 = Fn403(m, l3, R, b+64, b+80, l2, q, a2+34677)
	a = m.M
	if a3 < 0 {
		goto d
	}
	goto q
m:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aX = m.G1
	aY = Fn403(m, l3, R, b+64, b+80, l2, q, aX+34677)
	a = m.M
	if aY < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto n
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto o
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a8 == 0 {
		goto C
	}
	aa = k + 4
	if aa != 3 {
		j = j + 16
		k = aa
		goto J
	}
	goto g
r:
	if 1073741823 < N {
		h = t
		goto h
	}
	aG = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aG
	if aG != 0 {
		h = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = t
	goto h
a:
	aF = m.G1
	Fn363(m, aF+34669, l, aF+2861)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 0
	N = bn
	O = g
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if d == 0 {
		l = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		l = n
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		l = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = n
	goto a
c:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az <= 1073741823 {
		goto R
	}
	h = f
	goto h
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g == 0 {
		aH = 50
		goto G
	}
	be = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if al == 0 {
		goto T
	}
	bg = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	e = bg
U:
	n = 51
	if e == 0 {
		l = n
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ao == 0 {
		goto V
	}
	bj = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	d = bj
W:
	if d == 0 {
		goto s
	}
	ap = Fn415(m, e, d)
	a = m.M
	if ap < 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if ap == 0 {
		f = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483645), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if s != 0 {
		goto Y
	}
	l = 52
	goto a
T:
	bh = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	e = bh
	goto U
V:
	bk = m.Env.PyObject_GetAttr(m, L, an)
	a = m.M
	d = bk
	goto W
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		f = g
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		f = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = g
	goto c
R:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	t = f
	N = aA
	O = f
	goto r
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a1, b, X, s, Y, C, Z, D, aa, E, ab, F, a2, a3, G int32
	var ac, H, ad, I, ae, t, a4, a5, a6, J, a7, a8, af, ag, K, L int32
	var a9, N, O, g, h, ba, bb, bc, bd, ah, ai, be, bf, bg, bh, P int32
	var bi, j, aj, ak, bj, bk, bl, al, d, bm, bn, Q, R, am, an, ao int32
	var ap, k, i, aq, ar, as, c, at, au, av, aw, ax, bo, S, bp, l int32
	var ay, az, aA, bq, br, bs, T, bt, n, U, aB, aC, aD, bu, V, aE int32
	var bv, bw, f, u, aF, aG, aH, aI, aJ, o, p, aK, aL, aM, aN, e int32
	var v, aO, aP, w, aQ, aR, x, aS, aT, q, y, bx, by, bz, z, aU int32
	var aV, A, aW, aX, B, aY, aZ, a0, r int32
	var bA, bB int64
	_, _ = a6, bz
	W = 0
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == W {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto o
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 42039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 26280
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+98397, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a0 = m.G1
	Fn508(m, a0+42035, 710, a0+2099)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 42039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 26280
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+98397, b+32)
	a = m.M
	goto b
D:
	q = h + 2
	goto a
E:
	q = h + 3
	goto a
F:
	q = l2 + L
	goto a
e:
	ai = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if j == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	d = j
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G32
	if bm == bn {
		goto H
	}
	k = d
	i = 0
	aq = b + 80 | 4
	ar = -2147483645
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	as = 0
	c = Fn492(m, k, aq, ar, as)
	a = m.M
	if i == as {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if c == 0 {
		goto j
	}
	ax = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bo, S, bp)
	a = m.M
	if l == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if ay < 1073741824 {
		goto K
	}
	if c != l {
		goto k
	}
t:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		f = V
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	f = bw
u:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto L
	}
	aH = f
	aI = 720
M:
	aJ = m.G1
	Fn508(m, aJ+42035, aI, aJ+2099)
	a = m.M
	o = 0
	p = aH
N:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if p == 0 {
		e = o
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		e = o
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		r = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		r = e
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
w:
	af = 3
	ag = l2 & af
	if ag == af {
		O = l2
		goto O
	}
	K = b + 64 + l2<<2
	L = 0
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		goto F
	}
	N = L + 1
	if ag^N != 3 {
		K = K + 4
		L = N
		goto P
	}
	O = l2 + N
O:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 64 + O<<2
	h = O
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba == 0 {
		q = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bb != 0 {
		goto R
	}
	q = h + 1
	goto a
A:
	J = 0
	a7 = m.G1
	a8 = Fn641(m, l3, Y, b+80, J, b+64, l2, s, a7+42039, J)
	a = m.M
	if a8 < J {
		goto b
	}
	goto w
o:
	if l2 != 3 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = 0
	a2 = m.G1
	a3 = Fn641(m, l3, Y, b+80, F, b+64, l2, s, a2+42039, F)
	a = m.M
	if a3 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto q
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bd == 0 {
		goto E
	}
	ah = h + 4
	if ah != 3 {
		g = g + 16
		h = ah
		goto Q
	}
	goto e
n:
	aH = 0
	aI = 719
	goto M
j:
	aD = m.G1
	Fn508(m, aD+42035, 718, aD+2099)
	a = m.M
	e = 0
	goto f
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto Y
	}
	bj = m.G8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ak, bk)
	a = m.M
	if bl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	al = Fn509(m, P)
	a = m.M
	if al == 0 {
		goto j
	}
	d = al
	goto r
H:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	k = Q
	i = R
	aq = b + 80
	ar = 4
	goto I
k:
	aC = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aC == 0 {
		goto n
	}
	f = aC
	goto u
y:
	if 1073741823 < U {
		goto z
	}
	aB = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if c == n {
		goto t
	}
	goto k
J:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, aA, br)
	a = m.M
	if bs == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn509(m, S)
	a = m.M
	if T == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	n = T
	U = bt
	goto y
K:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	n = l
	U = az
	goto y
z:
	if c == n {
		goto t
	}
	goto k
L:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f
	o = u
	p = f
	goto N
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a0, b, a1, D, E, P, F, a2, a3, j, v, a4, a5, a6, w int32
	var Q, l, R, S, T, U, V, f, a7, a8, W, X, x, a9, ba, bb int32
	var Y, Z, aa, ab, bc, bd, be, bf, G, bg, bh, bi, bj, bk, ac, ad int32
	var H, c, d, bl, bm, ae, af, ag, ah, bn, bo, bp, bq, I, g, br int32
	var bs, bt, bu, ai, aj, ak, al, bv, bw, bx, am, J, an, ao, ap, aq int32
	var by, bz, bA, bB, ar, n, as, bC, bD, bE, o, bF, K, y, at, h int32
	var au, av, aw, ax, ay, e, az, aA, bG, bH, aB, aC, aD, aE, bI, bJ int32
	var bK, bL, L, bM, bN, bO, bP, bQ, k, z, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, aN, aO, p, q, r, aP, aQ, aR, s, B, t, aS, aT int32
	var aU, aV, i, C, aW, aX, u int32
	var bR, bS, bT, aY, aZ, N int64
	_, _, _, _ = a6, bb, bk, bQ
	O = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a1 = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == O {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 8498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 99017
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+98397, b+32)
	a = m.M
a:
	ad = m.G1
	Fn508(m, ad+8494, 736, ad+2099)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		u = i
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		u = i
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
m:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if s == 0 {
		i = t
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		i = t
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto b
o:
	s = aQ
	B = aR
	t = 0
	goto m
c:
	aP = m.G1
	Fn508(m, aP+8494, r, aP+2099)
	a = m.M
	aQ = p
	aR = q
	goto o
f:
	c = H
	d = f
g:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G11
	if bl != bm {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	g = d
p:
	br = m.G33
	if g == br {
		goto q
	}
	bs = m.G34
	if g == bs {
		goto q
	}
	bt = m.G5
	if g != bt {
		goto H
	}
q:
	bu = m.G33
	aj = base.B2i32(g == bu)
I:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if aj == 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G11
	bx = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	if bv != bw {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto L
	}
	h = c
i:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if av == 0 {
		goto M
	}
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aw != 0 {
		e = aw
		goto N
	}
	ax = 0
	ay = Fn723(m, ax)
	a = m.M
	if ay == ax {
		goto s
	}
	e = ay
N:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G11
	if bG != bH {
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		k = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	k = e
u:
	z = Fn724(m, h, k, 1)
	a = m.M
	if z != 0 {
		goto Q
	}
	aJ = h
	aK = e
	A = k
	aL = 742
R:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aO = m.G1
	Fn508(m, aO+8494, aL, aO+2099)
	a = m.M
	aQ = aJ
	aR = aK
	goto o
w:
	ac = m.G1
	Fn508(m, ac+8494, 737, ac+2099)
	a = m.M
	i = 0
	goto b
S:
	bg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = m.G1
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, bh+35421, b)
	a = m.M
	goto w
x:
	if G != 0 {
		H = G
		goto f
	}
	p = 0
	q = f
	r = 738
	goto c
T:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[19])))
	bf = m.Env.PyNumber_And(m, f, be)
	a = m.M
	G = bf
	goto x
U:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W&2 == 0 {
		ab = aa
		goto V
	}
	ab = 1073741824 - aa
V:
	bc = m.Env.PyLong_FromLong(m, ab&63)
	a = m.M
	G = bc
	goto x
W:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+112))
	if S == 0 {
		goto S
	}
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if T != 0 {
		f = T
		goto X
	}
	U = 0
	V = Fn723(m, U)
	a = m.M
	if V == U {
		goto w
	}
	f = V
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = m.G11
	if a7 != a8 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W&1 == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		H = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	H = f
	goto f
k:
	if l2 != 1 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	l = w
	goto j
l:
	F = 0
	a2 = m.G1
	a3 = Fn641(m, l3, l1+l2<<2, b+96, F, b+108, l2, D, a2+8498, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 < F {
		goto W
	}
	if l2 != 0 {
		l = j
		goto j
	}
	if j != 0 {
		l = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 8498
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 99017
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+98397, b+64)
	a = m.M
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto l
aa:
	p = h
	q = d
	r = 741
	goto c
y:
	if I != 0 {
		g = I
		goto p
	}
	p = c
	q = d
	r = 739
	goto c
F:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	bq = m.Env.PyNumber_And(m, d, bp)
	a = m.M
	I = bq
	goto y
G:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae&2 == 0 {
		ah = ag
		goto ab
	}
	ah = 1073741824 - ag
ab:
	bn = m.Env.PyLong_FromLong(m, ah&64)
	a = m.M
	I = bn
	goto y
H:
	ai = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto I
	}
	aJ = c
	aK = d
	A = g
	aL = 739
	goto R
z:
	if 1073741823 < K {
		h = y
		goto i
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		h = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	goto i
e:
	if o != 0 {
		goto ac
	}
	p = c
	q = d
	r = 740
	goto c
ad:
	bE = m.Env.PyLong_FromLong(m, n<<6)
	a = m.M
	o = bE
	goto e
h:
	bD = m.Env.PyNumber_InPlaceLshift(m, c, am)
	a = m.M
	o = bD
	goto e
A:
	if 288230376151711743 < uint64(N+144115188075855872) {
		goto h
	}
	bC = m.Env.PyLong_FromLongLong(m, N<<6)
	a = m.M
	o = bC
	goto e
ae:
	if uint32(n) < 33554432 {
		goto ad
	}
	N = base.I64_extend_i32_u(n)
	goto A
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
af:
	s = c
	B = d
	t = c
	goto m
K:
	ap = J & 2
	aq = int32(uint32(J) >> 3)
	if aq == 1 {
		goto ag
	}
	if aq != 2 {
		goto ah
	}
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aY = bS<<30 | bT
	if ap != 0 {
		goto ai
	}
	aZ = aY
aj:
	N = aZ
	goto A
L:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	K = ao
	y = c
	goto z
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto ak
	}
	n = ar
al:
	if 0 <= n {
		goto ae
	}
	goto h
ah:
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	o = bB
	goto e
ai:
	aZ = 0 - aY
	goto aj
ak:
	n = 0 - ar
	goto al
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bF
	y = o
	goto z
s:
	goto aa
M:
	bM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+35421, b+16)
	a = m.M
	goto s
B:
	if L != 0 {
		k = L
		goto u
	}
	p = h
	q = e
	r = 742
	goto c
O:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	bL = m.Env.PyNumber_And(m, e, bK)
	a = m.M
	L = bL
	goto B
P:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 == 0 {
		aE = aD
		goto am
	}
	aE = 1073741824 - aD
am:
	bI = m.Env.PyLong_FromLong(m, aE&63)
	a = m.M
	L = bI
	goto B
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		c = z
		d = e
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		c = z
		d = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = z
	d = e
	goto g
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, c, a2, I, J, V, K, a3, a4, r, B, a5, a6, a7, C int32
	var W, s, X, d, Y, D, a8, a9, ba, Z, aa, ab, bb, bc, ac, ad int32
	var E, bd, ae, af, ag, e, L, h, f, be, bf, ah, bg, N, ai, O int32
	var aj, ak, P, Q, al, am, bh, bi, bj, an, ao, bk, bl, ap, t, b int32
	var aq, ar, bm, as, bn, at, bo, bp, g, R, au, bq, w, br, bs, S int32
	var bt, bu, bv, o, bw, bx, by, bz, bA, T, av, aw, bB, x, ax, ay int32
	var bC, bD, az, aA, bE, aB, bF, aC, bG, bH, i, aD, aE, F, aF, bI int32
	var bJ, aG, aH, j, aI, G, aJ, bK, bL, aK, aL, aM, aN, aO, k, p int32
	var l, n, aP, aQ, aR, aS, u, v, aT, y, z, aU, aV, aW, aX, q int32
	var H, aY, aZ, a0, A int32
	var bM int64
	_, _ = a7, ba
	U = 0
	a1 = m.G0
	c = a1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	a2 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bM
	if l3 == U {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 54115
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 99017
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+98397, c)
	a = m.M
a:
	a0 = m.G1
	Fn1009(m, a0+54075, 256, a0+2354)
	a = m.M
	A = 0
f:
	m.G0 = c + 80
	return A
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H == 0 {
		A = q
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		A = q
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		A = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = q
	goto f
C:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = m.G22
	if ab == bb {
		goto D
	}
	bc = m.G16
	if ab != bc {
		goto E
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	ad = 0
F:
	ag = 0
	e = s
	L = ad
G:
	h = ag
	f = 0
d:
	if L != 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G22
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != bf {
		goto I
	}
	if ah <= h {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bg+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai < 1073741824 {
		ak = ai
		P = N
		goto n
	}
	Q = N
o:
	t = h + 1
	b = Q
J:
	if f == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[22])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto K
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	g = bo
L:
	R = 0
	au = 260
	if g != 0 {
		goto M
	}
	k = b
	p = e
	l = au
	n = R
b:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if n == 0 {
		u = k
		v = l
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		u = k
		v = l
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		u = k
		v = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = k
	v = l
e:
	aT = m.G1
	Fn1009(m, aT+54075, v, aT+2354)
	a = m.M
	y = 0
	z = u
N:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if z == 0 {
		q = y
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		q = y
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		q = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto c
O:
	if r == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	X = 0
	d = m.Env.PyList_New(m, X)
	a = m.M
	if d != 0 {
		goto C
	}
	Y = m.G1
	Fn1009(m, Y+54075, 258, Y+2354)
	a = m.M
	q = X
	goto c
l:
	if l2 != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	s = C
	goto k
m:
	K = 0
	a3 = m.G1
	a4 = Fn1155(m, l3, l1+l2<<2, c+64, K, c+76, l2, I, a3+54115, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a4 < K {
		goto O
	}
	if l2 != 0 {
		s = r
		goto k
	}
	if r != 0 {
		s = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 54115
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 99017
	a5 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+98397, c+32)
	a = m.M
	goto a
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	goto m
E:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if E == 0 {
		u = 0
		v = 259
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ae != 0 {
		ag = -1
		e = E
		L = ae
		goto G
	}
	af = 0
	k = af
	p = E
	l = 259
	n = af
	goto b
R:
	k = b
	p = e
	l = au
	n = g
	goto b
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[23])))
	ap = m.Env.PyUnicode_Join(m, bl, d)
	a = m.M
	if ap != 0 {
		y = ap
		z = f
		goto N
	}
	u = f
	v = 264
	goto e
H:
	al = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if al != 0 {
		t = h
		b = al
		goto J
	}
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto g
	}
	bh = m.G37
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn1033(m, am, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	k = f
	p = e
	l = 259
	n = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	Q = P
	goto o
I:
	if ah <= h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		Q = O
		goto o
	}
	ak = aj
	P = O
	goto n
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
K:
	bp = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	g = bp
	goto L
M:
	bq = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
	br = m.G5
	if w != br {
		goto T
	}
	bs = m.G5
	if g != bs {
		goto h
	}
	x = 1
i:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if x == 0 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G15
	if bC != bD {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		j = b
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	j = b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI <= G {
		goto u
	}
	if G <= aI>>1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+G<<2))) = j
X:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		h = t
		f = b
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		h = t
		f = b
		goto d
	}
	aO = j
Y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = t
	f = b
	goto d
v:
	goto R
Z:
	bB = m.Env.PyUnicode_Equal(m, g, w)
	a = m.M
	x = base.B2i32(bB != 0)
	goto i
h:
	o = m.Env.PyObject_RichCompare(m, g, w, int32(2))
	a = m.M
	if o == 0 {
		goto v
	}
	bw = m.G33
	if o == bw {
		goto w
	}
	bx = m.G34
	if o == bx {
		goto w
	}
	by = m.G5
	if o != by {
		goto aa
	}
w:
	bz = m.G33
	T = base.B2i32(o == bz)
ab:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if T < 0 {
		goto v
	}
	x = T
	goto i
T:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G12
	if S == bt {
		goto h
	}
	bu = m.G11
	if S != bu {
		goto ac
	}
	if g != w {
		goto h
	}
	x = 1
	goto i
ac:
	bv = m.G15
	if S != bv {
		goto h
	}
	if g != w {
		goto Z
	}
	x = 1
	goto i
aa:
	bA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	T = bA
	goto ab
y:
	k = b
	p = e
	l = aL
	n = aK
	goto b
U:
	bE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aC == 0 {
		goto ad
	}
	bG = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, aB)
	a = m.M
	i = bG
ae:
	aD = 263
	if i != 0 {
		goto af
	}
	k = b
	p = e
	l = aD
	n = R
	goto b
V:
	aA = m.Env.PyObject_Str(m, b)
	a = m.M
	if aA != 0 {
		j = aA
		goto t
	}
	k = b
	p = e
	l = 261
	n = R
	goto b
ad:
	bH = m.Env.PyObject_GetAttr(m, b, aB)
	a = m.M
	i = bH
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE <= F {
		goto z
	}
	if F <= aE>>1 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+F<<2))) = i
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		h = t
		f = b
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		h = t
		f = b
		goto d
	}
	aO = i
	goto Y
z:
	bJ = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bJ == -1 {
		aK = i
		aL = aD
		goto y
	}
	goto ah
u:
	bL = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bL != -1 {
		goto X
	}
	aK = j
	aL = 261
	goto y
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a9, b, ba, L, N, ac, O, bb, bc, n, y, bd, be, bf, z int32
	var ad, c, s, A, bg, bh, bi, ae, af, bj, P, ag, bk, bl, ah, bm int32
	var B, o, g, ai, bn, bo, aj, ak, al, C, bp, am, Q, d, D, j int32
	var e, bq, br, an, bs, R, ao, S, ap, T, aq, U, ar, as, bt, bu int32
	var bv, at, au, av, aw, ax, E, V, bw, W, ay, bx, by, az, bz, p int32
	var X, u, aA, aB, F, Y, bA, bB, bC, aC, aD, bD, bE, k, aE, aF int32
	var aG, aH, aI, bF, bG, G, H, aJ, aK, aL, Z, t, aM, aN, aO, bH int32
	var bI, q, aP, aQ, bJ, aa, bK, bL, aR, aS, v, w, aT, aU, f, h int32
	var i, aV, aW, aX, aY, aZ, a0, I, J, a1, a2, a3, a4, l, a5, r int32
	var K, a6, a7, a8, x int32
	var bM int64
	_, _ = bf, bi
	ab = 0
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ba = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == ab {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 99017
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+98397, b)
	a = m.M
c:
	a8 = m.G1
	Fn1009(m, a8+79976, 289, a8+2354)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = r
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		x = r
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		x = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = r
	goto d
a:
	a5 = m.G1
	Fn1009(m, a5+79976, l, a5+2354)
	a = m.M
	r = 0
	goto e
C:
	bj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[26])))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		ah = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
	ah = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	B = 0
	o = 292
	g = m.Env.PyList_New(m, B)
	a = m.M
	if g != 0 {
		goto E
	}
	f = 0
	h = B
	i = o
b:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		l = i
		goto a
	}
	I = h
	J = i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		l = J
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		l = J
		goto a
	}
	a3 = I
	a4 = J
G:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a4
	goto a
H:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	s = m.Env.PyList_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto C
	}
	l = 291
	goto a
l:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto i
m:
	O = 0
	bb = m.G1
	bc = Fn1155(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bb+80712, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc < O {
		goto H
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 99017
	bd = m.G26
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+98397, b+32)
	a = m.M
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G22
	if ai == bn {
		goto K
	}
	bo = m.G16
	if ai != bo {
		goto L
	}
K:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		Q = aj
		d = c
		D = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	al = 0
	Q = al
	d = c
	D = al
o:
	j = Q
	e = 0
p:
	if D != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G22
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != br {
		goto N
	}
	if an <= j {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao < 1073741824 {
		T = R
		aq = ao
		goto q
	}
	U = R
r:
	Z = j + 1
	t = U
O:
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q != 0 {
		goto Q
	}
	v = t
	w = 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		f = d
		h = w
		i = o
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		f = d
		h = w
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = d
	h = w
	i = o
	goto b
L:
	C = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if C == 0 {
		f = 0
		h = B
		i = o
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if am == 0 {
		f = C
		h = B
		i = o
		goto b
	}
	Q = -1
	d = C
	D = am
	goto o
u:
	v = t
	w = q
	goto t
R:
	bw = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[28])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		az = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[28])))
	az = by
S:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(bz))) = az
	p = m.Env.PyList_New(m, int32(3))
	a = m.M
	if p != 0 {
		goto T
	}
	f = E
	h = ax
	i = 290
	goto b
U:
	V = 0
	if e == V {
		f = d
		h = V
		i = o
		goto b
	}
	v = e
	w = V
	goto t
f:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = 0
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto R
	}
	f = 0
	h = ax
	i = 293
	goto b
M:
	ar = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		Z = j
		t = ar
		goto O
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bt = m.G37
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn1033(m, as, bu)
	a = m.M
	if bv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	U = T
	goto r
N:
	if an <= j {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		U = S
		goto r
	}
	T = S
	aq = ap
	goto q
T:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		I = p
		J = 294
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[29])))
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	if Y != bA {
		goto V
	}
	aC = 24
W:
	aD = *(*int32)(unsafe.Add(a, uint32(F+aC)))
	if aD == 0 {
		goto w
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aA, -2147483646, 0)
	a = m.M
	k = bD
X:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aI = 290
	if k == 0 {
		l = aI
		goto a
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[23])))
	G = m.Env.PyUnicode_Join(m, bG, k)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		goto Y
	}
	if 1073741823 < H {
		r = G
		goto e
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		r = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = G
	goto e
w:
	bE = m.Env.PyObject_VectorcallDict(m, F, aA, int32(-2147483646), int32(0))
	a = m.M
	k = bE
	goto X
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bB&8 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aC = bC
	goto W
Y:
	if 1073741823 < H {
		l = aI
		goto a
	}
	aK = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 290
	if aK != 0 {
		l = aL
		goto a
	}
	a3 = k
	a4 = aL
	goto G
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(bJ <= aa) {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
		bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(bK+aa<<2))) = q
		j = Z
		e = t
		goto p
	}
	bL = m.Env.PyList_Append(m, g, q)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if bL == 0 {
		j = Z
		e = t
		goto p
	}
	goto u
	goto u
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, b, G, l, n, r, o, H, I, e, g, J, K, L, h int32
	var s, d, N, t, O, u, P, i, Q, R, S, v, w, T, c, U int32
	var V, x, y, z, W, j, p, A, B, f, C, D, E, k int32
	var X int64
	_, _ = L, S
	q = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	G = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == q {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	Q = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+98397, b)
	a = m.M
a:
	E = m.G1
	Fn2491(m, E+16126, 207, E+843)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = m.G16
	if U != V {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto m
	}
	f = c
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = f
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
n:
	T = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	c = T
	goto g
o:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	N = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if u == 0 {
		goto n
	}
	P = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	c = P
	goto g
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	d = h
	goto c
f:
	o = 0
	H = m.G1
	I = Fn2580(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, H+16158, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < o {
		goto o
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 16158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	J = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+98397, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn2468(m, c)
	a = m.M
	B = m.G1
	Fn2491(m, B+16126, 209, B+843)
	a = m.M
	f = 0
	goto b
i:
	if 1073741823 < p {
		f = j
		goto b
	}
	A = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
l:
	z = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if z == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	j = z
	p = W
	goto i
m:
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	j = c
	p = y
	goto i
}
func Fn2631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a6, b, d, K, L, i, N, O, a7, E, F, P, Q, R, a8 int32
	var a9, j, S, T, U, V, W, X, Y, Z, aa, ab, u, ac, v, ba int32
	var bb, bc, g, bd, ad, be, bf, bg, w, e, bh, bi, ae, af, ag, G int32
	var x, H, ah, k, bj, ai, bk, aj, bl, bm, ak, al, am, an, bn, ao int32
	var bo, ap, bp, bq, br, bs, aq, p, bt, bu, bv, ar, as, at, y, I int32
	var bw, bx, by, au, av, bz, bA, l, aw, ax, bB, ay, bC, az, bD, bE int32
	var c, aA, aB, h, bF, aC, J, bG, bH, aD, bI, bJ, bK, bL, aE, z int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, n, q, r, aP, aQ, A int32
	var B, aR, aS, f, aT, t, C, aU, aV, aW, aX, aY, aZ, a0, D, bM int32
	var bN, bO, a1, a2, a3, a4, a5, s int32
	var bP int64
	_, _ = bc, bO
	o = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		s = o
		goto c
	}
	K = 1
	if K < l2 {
		goto y
	}
	L = K
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		s = o
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		a0 = o
		goto h
	}
	s = o
c:
	m.G0 = b + 80
	return s
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	a5 = m.G1
	Fn2491(m, a5+10593, 363, a5+843)
	a = m.M
	s = o
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 99017
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+98397, b+32)
	a = m.M
	goto b
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = a0
	goto c
A:
	a7 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	if l2 == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
B:
	Q = 1
	if l2 < Q {
		goto D
	}
	R = Q
E:
	a8 = m.G1
	a9 = Fn2580(m, l3, l1+l2<<2, b+64, d, b+60, R, E, a8+10947, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto F
	}
	if 0 < l2 {
		g = j
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto G
	}
	T = l2
	U = S
H:
	if j == 0 {
		goto k
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto H
	}
	X = V
G:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	Y = X + -1
I:
	if j == 0 {
		goto k
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto I
	}
	g = j
e:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[33])))
	be = m.Env.PyDict_Pop(m, d, ad, b+64)
	a = m.M
	if be != 0 {
		goto J
	}
	bf = m.G38
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetObject(m, bg, ad)
	a = m.M
	f = 364
a:
	aT = m.G1
	Fn2491(m, aT+10593, f, aT+843)
	a = m.M
	t = 0
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		s = t
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		s = t
		goto c
	}
	a0 = t
	goto h
y:
	L = l2
	goto z
l:
	if l2 < 1 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	g = u
	goto e
D:
	R = l2
	goto E
F:
	if j == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 10947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 99017
	ba = m.G26
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, v+98397, b)
	a = m.M
	goto b
J:
	w = 364
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
		f = w
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G16
	if bh != bi {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto N
	}
	k = e
g:
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto O
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, g, ai, k)
	a = m.M
	ak = bl
P:
	al = 0
	if al <= ak {
		goto Q
	}
	n = k
	q = al
	r = 364
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	A = q
	B = r
R:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		f = B
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
S:
	if 1073741823 < G {
		f = w
		goto a
	}
	aO = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = w
	goto a
p:
	if 1073741823 < H {
		k = x
		goto g
	}
	ah = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		k = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = x
	goto g
M:
	ag = m.Env.PySequence_Tuple(m, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto S
	}
	x = ag
	H = G
	goto p
N:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	x = e
	H = af
	goto p
O:
	bm = m.Env.PyObject_SetAttr(m, g, ai, k)
	a = m.M
	ak = bm
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[35])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ap == 0 {
		goto T
	}
	bp = m.G5
	bq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, g, ao, bp)
	a = m.M
	aq = bq
U:
	if 0 <= aq {
		goto V
	}
	f = 365
	goto a
T:
	br = m.G5
	bs = m.Env.PyObject_SetAttr(m, g, ao, br)
	a = m.M
	aq = bs
	goto U
V:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		bt = m.G1
		bu = m.G6
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		m.Env.PyErr_SetString(m, bv, bt+46945)
		a = m.M
		f = 366
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[36])))
	I = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	if I != bw {
		goto X
	}
	au = 24
Y:
	av = *(*int32)(unsafe.Add(a, uint32(y+au)))
	if av == 0 {
		goto r
	}
	bz = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, as, -2147483646, 0)
	a = m.M
	l = bz
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if l != 0 {
		goto aa
	}
	f = 366
	goto a
r:
	bA = m.Env.PyObject_VectorcallDict(m, y, as, int32(-2147483646), int32(0))
	a = m.M
	l = bA
	goto Z
X:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bx&8 == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+28))
	au = by
	goto Y
aa:
	bB = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[38])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if az == 0 {
		goto ab
	}
	bD = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, ay)
	a = m.M
	c = bD
ac:
	if c != 0 {
		goto ad
	}
	n = l
	q = 0
	r = 366
	goto d
ab:
	bE = m.Env.PyObject_GetAttr(m, l, ay)
	a = m.M
	c = bE
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h == 0 {
		A = c
		B = 366
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto ae
	}
	J = 366
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+12836)
	a = m.M
	if bH != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		z = aD
		goto u
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	bJ = m.G1
	bK = m.G28
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+47128)
	a = m.M
	n = h
	q = c
	r = J
	goto d
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		t = aL
		goto m
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	t = aN
	goto m
ae:
	aE = m.Env.PyObject_Call(m, c, i, h)
	a = m.M
	if aE != 0 {
		z = aE
		goto u
	}
	n = h
	q = c
	r = 366
	goto d
}
func Fn3030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bd, b, e, S, T, o, U, V, W, be, J, K, X, Y, Z int32
	var bf, bg, aa, bh, ab, bi, ac, B, ad, L, N, ae, bj, af, ag, O int32
	var u, v, bk, bl, bm, bn, ah, P, ai, bo, aj, bp, ak, q, w, al int32
	var bq, br, am, bs, an, bt, C, bu, bv, bw, bx, h, by, ao, Q, bz int32
	var ap, bA, aq, bB, bC, x, bD, ar, as, bE, at, bF, au, bG, c, bH int32
	var av, bI, aw, bJ, bK, d, p, R, r, ax, f, ay, az, g, bL, aA int32
	var bM, bN, aB, bO, bP, bQ, bR, aC, D, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, i, j, k, l, n, aS, y, z int32
	var aT, aU, E, aV, aW, F, aX, aY, aZ, a0, a1, a2, a3, A, G, bS int32
	var bT, bU, H, a4, a5, I, a6, a7, a8, a9, ba, bb, bc, s int32
	var bV int64
	_, _ = bw, bU
	t = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	o = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if o != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		s = t
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		a3 = t
		goto l
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Fn2814(m, bc+8872, 1142, bc+3024)
	a = m.M
	s = t
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 8982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 99017
	bS = m.G26
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+98397, b+32)
	a = m.M
	goto h
D:
	A = v + 2
	goto d
E:
	A = v + 3
	goto d
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = a3
	goto b
C:
	W = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto o
	}
	if l2 == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
F:
	Y = 1
	if l2 < Y {
		goto H
	}
	Z = Y
I:
	bf = m.G1
	bg = Fn2916(m, l3, l1+l2<<2, b+56, e, b+72, Z, J, bf+8982, 1)
	a = m.M
	if bg < 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		B = aa
		goto J
	}
	bh = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ab {
		goto K
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab + 1
K:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	B = ac
J:
	if 0 < l2 {
		q = B
		goto e
	}
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 72 + l2<<2
	ae = ad
M:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		A = L
		goto d
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		L = af
		N = N + 4
		ae = ag
		goto M
	}
	O = af
L:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
N:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk == 0 {
		A = v
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bl != 0 {
		goto O
	}
	A = v + 1
	goto d
A:
	T = l2
	goto B
i:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		s = z
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		s = z
		goto b
	}
	a3 = z
	goto l
a:
	Fn2790(m, j)
	a = m.M
	Fn2790(m, k)
	a = m.M
	Fn2790(m, n)
	a = m.M
	aS = m.G1
	Fn2814(m, aS+8872, l, aS+3024)
	a = m.M
	y = i
	z = 0
	goto i
r:
	aR = 0
	i = aO
	j = aR
	k = aP
	l = aQ
	n = aR
	goto a
f:
	bH = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aw == 0 {
		goto P
	}
	bJ = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	d = bJ
Q:
	p = 1145
	if d != 0 {
		goto R
	}
	R = 0
	i = c
	j = R
	k = R
	l = p
	n = R
	goto a
s:
	by = m.G5
	ao = 1144
	Q = 0
	if h == Q {
		aO = by
		aP = Q
		aQ = ao
		goto r
	}
	bz = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[42])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq == 0 {
		goto S
	}
	bB = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	x = bB
T:
	bD = m.G5
	if x != 0 {
		goto U
	}
	i = bD
	j = h
	k = Q
	l = ao
	n = 0
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, w, am)
	a = m.M
	h = bx
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 8982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	bu = m.G26
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+98397, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
X:
	bq = m.G5
	if q != bq {
		c = q
		goto f
	}
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[43])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto V
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, w, am)
	a = m.M
	h = bt
	goto s
o:
	if l2 < 1 {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bo = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aj {
		goto Z
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj + 1
Z:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	q = ak
	goto e
H:
	Z = l2
	goto I
O:
	bm = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bm == 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bn == 0 {
		goto E
	}
	ah = v + 4
	if ah != 1 {
		u = u + 16
		v = ah
		goto N
	}
	q = B
	goto e
S:
	bC = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	x = bC
	goto T
U:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bE = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < at {
		c = x
		goto f
	}
	bF = m.G5
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	if au != 0 {
		c = x
		goto f
	}
	bG = m.G5
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = x
	goto f
P:
	bK = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	d = bK
	goto Q
R:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		aO = c
		aP = d
		aQ = p
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, o)
	a = m.M
	if f == 0 {
		i = c
		j = r
		k = d
		l = p
		n = 0
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		i = c
		j = 0
		k = d
		l = p
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aA == 0 {
		goto ab
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+12836)
	a = m.M
	if bN != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		D = aB
		goto v
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	bP = m.G1
	bQ = m.G28
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+47128)
	a = m.M
	i = c
	j = g
	k = d
	l = p
	n = f
	goto a
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		y = c
		z = aL
		goto i
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	y = c
	z = aN
	goto i
ab:
	aC = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aC == 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	D = aC
	goto v
}
func Fn3602(m *base.Module) int32 {
	a := m.M
	var ag, b, B, c, p, ah, ai, aj, ak, al, C, q, am, an, ao, ap int32
	var aq, D, r, ar, as, at, au, av, E, s, aw, ax, ay, az, aA, F int32
	var t, aB, aC, aD, aE, aF, G, l, aG, aH, aI, aJ, aK, aL, H, u int32
	var aM, aN, aO, aP, aQ, I, h, aR, aS, aT, aU, aV, aW, aX, J, v int32
	var aY, aZ, a0, a1, a2, K, w, a3, a4, a5, a6, a7, L, i, a8, a9 int32
	var N, ba, bb, bc, bd, O, x, be, bf, bg, bh, bi, P, d, bj, bk int32
	var bl, bm, Q, bn, bo, bp, bq, R, j, br, bs, bt, bu, bv, bw, bx int32
	var S, k, by, bz, bA, bB, bC, bD, bE, T, e, bF, bG, bH, bI, U int32
	var bJ, bK, bL, bM, V, f, bN, bO, bP, bQ, W, bR, bS, bT, bU, X int32
	var n, bV, bW, bX, bY, bZ, b0, Y, o, b1, b2, b3, b4, b5, b6, Z int32
	var g, b7, b8, b9, ca, cb, cc, cd, ce, aa, ab, ac, z, ad, A, ae int32
	var af, y int32
	ag = m.G0
	b = ag - 112
	m.G0 = b
	B = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		y = B
		goto b
	}
	p = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	C = Fn3616(m, b+76, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	D = Fn3616(m, b+72, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	E = Fn3616(m, b+68, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	F = Fn3616(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	G = Fn3616(m, b+60, b+80, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	H = Fn3616(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	I = Fn3616(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	J = Fn3616(m, b+48, b+80, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = J
	if J == 0 {
		goto a
	}
	v = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	K = Fn3616(m, b+44, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84]))) = K
	if K == 0 {
		goto a
	}
	w = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	L = Fn3616(m, b+40, b+80, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	O = Fn3616(m, b+36, b+80, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))) = O
	if O == 0 {
		goto a
	}
	x = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	P = Fn3616(m, b+32, b+80, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	R = Fn3616(m, b+28, b+80, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	S = Fn3616(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	T = Fn3616(m, b+20, b+80, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	V = Fn3616(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	X = Fn3616(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	Y = Fn3616(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	Z = Fn3616(m, b+4, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	aa = Fn3616(m, b, b+80, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		y = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	z = 0
	if ac == z {
		af = z
		goto c
	}
	y = z
b:
	m.G0 = b + 112
	return y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		y = B
		goto b
	}
	A = -1
	ae = ad + A
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		y = A
		goto b
	}
	af = A
	goto c
}
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a6, b, a7, H, I, X, a8, a9, j, y, ba, bb, bc, z, Y int32
	var J, Z, bd, K, be, u, aa, A, bf, bg, bh, ab, ac, ad, bi, bj int32
	var bk, ae, af, g, bl, ag, bm, ah, bn, bo, d, ai, aj, e, ak, v int32
	var al, bp, bq, br, L, bs, bt, bu, p, bv, bw, bx, am, an, q, by int32
	var bz, bA, N, O, ao, ap, aq, ar, w, as, r, at, bB, bC, au, c int32
	var av, aw, ax, ay, az, aA, P, aB, Q, bD, bE, k, aC, bF, bG, l int32
	var aD, aE, aF, aG, aH, aI, R, S, h, B, aJ, aK, bH, bI, bJ, bK int32
	var aL, aM, aN, T, U, aO, aP, aQ, aR, f, aS, aT, bL, V, C, aU int32
	var aV, aW, s, n, t, aX, aY, D, E, aZ, a0, o, F, a1, a2, a3 int32
	var i, G, a4, a5, x int32
	var bM int64
	_, _ = bc, bh
	W = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a7 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == W {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 36206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 99017
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+98397, b)
	a = m.M
b:
	af = m.G1
	Fn3770(m, af+36187, 409, af+3699)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = i
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		x = i
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = i
	goto e
f:
	if o == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	a3 = m.G1
	Fn3770(m, a3+36187, F, a3+3699)
	a = m.M
	i = 0
	goto c
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		o = D
		F = E
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		o = D
		F = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = D
	F = E
	goto f
d:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if d == 0 {
		o = s
		F = t
		goto f
	}
	D = s
	E = t
	goto m
o:
	s = 0
	n = aV
	t = aW
	goto d
p:
	if 1073741823 < V {
		i = C
		goto c
	}
	aU = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		i = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = C
	goto c
D:
	aT = m.G1
	Fn3770(m, aT+36187, 413, aT+3699)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bL
	C = aK
	goto p
a:
	aS = m.G1
	Fn3770(m, aS+36187, f, aS+3699)
	a = m.M
	i = 0
	goto c
h:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[136])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto E
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	d = bn
F:
	if d != 0 {
		goto G
	}
	aV = g
	aW = 410
	goto o
H:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto q
	}
	bi = m.G8
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ad, bj)
	a = m.M
	if bk != 0 {
		goto I
	}
	f = 410
	goto a
J:
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	Z = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[134])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[135])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if u == 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto h
k:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	J = z
	goto i
l:
	a8 = m.G1
	a9 = Fn3867(m, l3, l1+l2<<2, b+64, b+60, l2, H, a8+36206)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto J
	}
	if l2 != 0 {
		J = j
		goto i
	}
	if j != 0 {
		J = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 36206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 99017
	ba = m.G26
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+98397, b+32)
	a = m.M
	goto b
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto l
q:
	ae = Fn3773(m, K)
	a = m.M
	if ae != 0 {
		g = ae
		goto h
	}
	f = 410
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
E:
	bo = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	d = bo
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		D = 0
		E = 411
		goto m
	}
	ak = 0
	v = 411
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138])))
	br = m.Env.PyDict_SetItem(m, e, bp, bq)
	a = m.M
	if br < ak {
		s = ak
		n = e
		t = v
		goto d
	}
	L = 0
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[139])))
	bu = m.Env.PyDict_SetItem(m, e, bt, J)
	a = m.M
	if bu < L {
		s = L
		n = e
		t = v
		goto d
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		s = L
		n = e
		t = v
		goto d
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[140])))
	bx = m.Env.PyDict_SetItem(m, e, bw, p)
	a = m.M
	if !(0 <= bx) {
		s = p
		n = e
		t = v
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		aV = e
		aW = v
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto M
	}
	w = d
	as = b + 68
	r = 0
	at = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	au = 0
	c = Fn3766(m, w, as, at, au)
	a = m.M
	if r == au {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if c != 0 {
		goto O
	}
	f = 410
	goto a
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
P:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	w = N
	as = b + 64
	r = O
	at = 3
	goto N
O:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto R
	}
	aB = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
R:
	bD = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bE = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[142])))
	if k == 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
T:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[143])))
	l = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), k)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	R = 412
	if l == 0 {
		f = R
		goto a
	}
	S = 0
	h = Fn3868(m, l, S, S)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == S {
		goto U
	}
	if 1073741823 < B {
		goto z
	}
	aJ = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aK = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	bJ = m.G5
	bK = m.Env.PyObject_SetItem(m, h, bI, bJ)
	a = m.M
	if bK < aK {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL <= 1073741823 {
		goto V
	}
	i = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	f = 412
	goto a
S:
	T = 412
	if 1073741823 < Q {
		f = T
		goto a
	}
	U = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aP = U
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		f = T
		goto a
	}
	aP = aO
W:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		f = T
		goto a
	}
	aR = c
	goto A
U:
	if 1073741823 < B {
		f = R
		goto a
	}
	aN = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN == 0 {
		aR = l
		goto A
	}
	f = R
	goto a
V:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	V = aM
	C = h
	goto p
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, V, a9, v, W, E, X, F, Y, ba, bb, G, Z, H, aa int32
	var w, bc, bd, be, bf, bg, ab, I, J, ac, bh, ad, ae, K, g, h int32
	var bi, bj, bk, bl, af, c, L, ag, ah, bm, bn, ai, aj, bo, N, bp int32
	var n, ak, al, bq, br, bs, am, d, bt, bu, O, P, an, ao, ap, aq int32
	var o, ar, i, as, at, j, au, av, aw, ax, ay, az, aA, bv, Q, bw int32
	var p, aB, aC, bx, by, bz, aD, e, bA, bB, R, S, aE, aF, aG, aH int32
	var q, aI, k, aJ, aK, l, aL, aM, aN, aO, aP, aQ, bC, bD, bE, T int32
	var r, aR, aS, aT, aU, bF, aV, U, aW, aX, bG, s, x, y, aY, f int32
	var z, aZ, a0, A, a1, a2, t, B, bH, bI, bJ, C, a3, a4, D, a5 int32
	var a6, a7, u int32
	var bK int64
	_, _ = be, bJ
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bK = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 43911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 26280
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+98397, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	a7 = m.G1
	Fn4607(m, a7+43884, 298, a7+1913)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 43911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 26280
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, B+98397, b+32)
	a = m.M
	goto b
C:
	t = g + 2
	goto a
D:
	t = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		ah = L
		goto E
	}
	ag = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = ag
E:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+87)))
	if bn&16 == 0 {
		T = ah
		r = c
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		d = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	d = n
p:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G32
	if bt == bu {
		goto H
	}
	o = d
	ar = b + 68
	i = 0
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	at = 0
	j = Fn4603(m, o, ar, as, at)
	a = m.M
	if i == at {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[146])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[148])))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bv, Q, bw)
	a = m.M
	if p == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		e = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	e = p
s:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = m.G32
	if bA == bB {
		goto K
	}
	q = e
	aI = b + 64 | 4
	k = 0
	aJ = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aK = 0
	l = Fn4603(m, q, aI, aJ, aK)
	a = m.M
	if k == aK {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if l == bD {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	T = bE
	r = l
F:
	if T <= 1073741823 {
		goto N
	}
	f = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = f
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = f
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		u = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = f
	goto d
v:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	ac = ab
P:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh == 0 {
		t = I
		goto a
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto P
	}
	K = ad
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 56 + K<<2
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi == 0 {
		t = g
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 0 {
		goto R
	}
	t = g + 1
	goto a
z:
	bf = m.G1
	bg = Fn4873(m, l3, W, b+64, b+56, l2, v, bf+43911)
	a = m.M
	if bg < 0 {
		goto b
	}
	goto v
n:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ba = m.G1
	bb = Fn4873(m, l3, W, b+64, b+56, l2, v, ba+43911)
	a = m.M
	if bb < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
R:
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bl == 0 {
		goto D
	}
	af = g + 4
	if af != 2 {
		g = af
		h = h + 16
		goto Q
	}
	goto e
m:
	if 1073741823 < y {
		f = s
		goto k
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		f = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = s
	goto k
w:
	aX = m.G1
	Fn4607(m, aX+43884, aW, aX+1913)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	s = 0
	x = U
	y = bG
	goto m
h:
	U = c
	aW = 300
	goto w
j:
	U = j
	aW = 301
	goto w
N:
	aV = T + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	s = r
	x = r
	y = aV
	goto m
M:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto W
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
W:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	s = aU
	x = l
	y = bF
	goto m
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn4614(m, N)
	a = m.M
	if am == 0 {
		goto h
	}
	d = am
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	o = O
	ar = b + 64
	i = P
	as = 2
	goto I
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aa
	}
	bx = m.G8
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aC, by)
	a = m.M
	if bz == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aD = Fn4614(m, Q)
	a = m.M
	if aD == 0 {
		goto j
	}
	e = aD
	goto s
K:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	q = R
	aI = b + 64
	k = S
	aJ = 4
	goto L
}
func Fn5075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aF, c, aG, D, E, R, aH, aI, i, v, aJ, aK, aL, w, S int32
	var b, T, U, aM, aN, f, V, W, X, x, aO, aP, aQ, Y, Z, aR int32
	var aa, aS, ab, aT, aU, d, y, ac, F, aV, aW, g, aX, aY, G, aZ int32
	var ad, h, a0, a1, a2, a3, a4, z, ae, af, a5, o, H, ag, I, ah int32
	var ai, aj, ak, p, al, J, K, L, a6, a7, N, am, a8, a9, q, an int32
	var ao, ap, ba, bb, r, aq, A, ar, bc, bd, as, at, s, be, au, bf int32
	var av, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, t, bt int32
	var bu, bv, u, aw, ax, ay, O, az, e, aA, aB, j, k, aC, aD, aE int32
	var B, C int32
	var bw int64
	var l, bx, by, bz, bA, bB, n, P float64
	_, _ = aL, aQ
	Q = 0
	aF = m.G0
	c = aF - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	aG = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bw
	if l3 == Q {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 39568
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+98397, c)
	a = m.M
c:
	aE = m.G1
	Fn5018(m, aE+39551, 59, aE+1563)
	a = m.M
	B = 0
	C = c
j:
	m.G0 = C + 80
	return B
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		B = j
		C = k
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		B = j
		C = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	B = j
	C = k
	goto j
A:
	aR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[150])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ab == 0 {
		goto B
	}
	aT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	d = aT
C:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto D
	}
	if 1073741823 < y {
		goto q
	}
	ac = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if aV&1 == 0 {
		goto e
	}
	aW = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[151])))
	aX = m.G5
	if g == aX {
		goto r
	}
	if d == g {
		goto a
	}
	aY = m.G12
	if F != aY {
		goto E
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(G) {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ge(l, base.F64_convert_i32_s(aZ*(1-G&3))) != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G12
	if s != be {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	e = b
b:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		j = e
		k = c
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		j = e
		k = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = c
	goto d
H:
	if i == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	f = m.Env.PyObject_VectorcallMethod(m, aN, c+64, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if f != 0 {
		goto A
	}
	X = m.G1
	Fn5018(m, X+39551, 77, X+1563)
	a = m.M
	j = 0
	k = c
	goto d
o:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		b = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	b = w
	goto g
p:
	aH = m.G1
	aI = Fn5070(m, l3, l1+l2<<2, c+64, c+60, l2, D, aH+39568)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI < 0 {
		goto H
	}
	if l2 != 0 {
		b = i
		goto g
	}
	if i != 0 {
		b = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 39568
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 99017
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, v+98397, c+32)
	a = m.M
	goto c
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	goto p
B:
	aU = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	d = aU
	goto C
k:
	e = 0
	goto b
l:
	az = m.G1
	Fn5018(m, az+39551, O, az+1563)
	a = m.M
	goto k
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = m.G11
	if bc != bd {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	e = b
	goto b
t:
	if ar == 0 {
		goto e
	}
	goto a
h:
	ar = int32(uint32(A^-1) >> 31)
	goto t
m:
	if r == 0 {
		goto a
	}
	if o&2 != 0 {
		goto L
	}
	aq = r
M:
	A = aq
	goto h
N:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = ba - bb
	goto m
u:
	ap = m.G1
	Fn5018(m, ap+39551, 78, ap+1563)
	a = m.M
	goto k
D:
	if 1073741823 < y {
		goto v
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ao = m.G1
	Fn5018(m, ao+39551, 77, ao+1563)
	a = m.M
	j = 0
	k = c
	goto d
i:
	if q < 0 {
		goto u
	}
	ar = q
	goto t
r:
	a8 = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	a9 = Fn5076(m, a8)
	a = m.M
	q = a9
	goto i
E:
	a5 = m.G11
	if F != a5 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != H {
		goto O
	}
	p = int32(uint32(o) >> 3)
P:
	if p == 0 {
		goto a
	}
	if p == 1 {
		goto N
	}
	al = p<<2 + 8
	J = p
	K = d + al
	L = g + al
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a6 - a7
	if uint32(J) < 2 {
		r = N
		goto m
	}
	am = -4
	if N == 0 {
		J = J + -1
		K = K + am
		L = L + am
		goto Q
	}
	r = N
	goto m
F:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto R
	}
	if base.F64_ge(l, float64(0)) == 0 {
		goto e
	}
	goto a
R:
	ad = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(ad) {
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto e
	}
T:
	h = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	if h == 0 {
		goto u
	}
	a0 = m.G33
	if h == a0 {
		goto w
	}
	a1 = m.G34
	if h == a1 {
		goto w
	}
	a2 = m.G5
	if h != a2 {
		goto U
	}
w:
	a3 = m.G33
	z = base.B2i32(h == a3)
V:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		q = z
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		q = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = z
	goto i
S:
	if ad == 0 {
		goto e
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto T
U:
	a4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	z = a4
	goto V
O:
	ag = 3
	I = o & ag
	ah = H & ag
	if !(uint32(I) <= uint32(ah)) {
		A = -1
		goto h
	}
	if !(uint32(ah) <= uint32(I)) {
		A = 1
		goto h
	}
	ai = 3
	aj = int32(uint32(o) >> (uint(ai) % 32))
	ak = (aj - int32(uint32(H)>>(uint(ai)%32))) * (1 - I)
	if ak != 0 {
		A = ak
		goto h
	}
	p = aj
	goto P
L:
	aq = 0 - r
	goto M
K:
	at = m.Env.PyNumber_Long(m, b)
	a = m.M
	if at != 0 {
		e = at
		goto b
	}
	O = 79
	goto l
G:
	bf = m.G11
	if s != bf {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(av) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = base.F64_convert_i32_s(bg * (1 - av&3))
x:
	bs = m.Env.PyFloat_FromDouble(m, P)
	a = m.M
	t = bs
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	if t != 0 {
		goto Z
	}
	O = 81
	goto l
f:
	if base.F64_ne(n, float64(-1)) != 0 {
		P = n
		goto x
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		P = float64(-1)
		goto x
	}
	O = 81
	goto l
X:
	bB = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	n = bB
	goto f
W:
	bh = m.G15
	if s != bh {
		goto aa
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bi&64 == 0 {
		goto ab
	}
	bj = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = Fn5077(m, b, bj, bk)
	a = m.M
	n = bx
	goto f
aa:
	bl = m.G17
	if s != bl {
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = Fn5077(m, b, b+16, bm)
	a = m.M
	n = bz
	goto f
ab:
	by = Fn5078(m, b)
	a = m.M
	n = by
	goto f
ac:
	bn = m.G25
	if s == bn {
		bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bA = Fn5077(m, b, bo, bp)
		a = m.M
		n = bA
		goto f
	}
	bq = m.Env.PyNumber_Float(m, b)
	a = m.M
	t = bq
	goto Y
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = m.G12
	if bt == bu {
		e = t
		goto b
	}
	bv = Fn5079(m, c+76)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bv {
		e = u
		goto b
	}
	if u == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	ay = m.G1
	Fn5018(m, ay+39551, 81, ay+1563)
	a = m.M
	goto k
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, z, a4, A, B, R, C, S, D, T, E, U, a5, a6, V int32
	var a7, W, a8, X, n, Y, a9, Z, ba, aa, o, bb, F, bc, G, p int32
	var ab, ac, q, ad, H, I, J, ae, K, af, bd, ag, be, ah, L, bf int32
	var ai, bg, aj, h, bh, ak, al, bi, bj, bk, d, i, j, k, e, bl int32
	var bm, bn, am, an, ao, r, N, bo, bp, bq, ap, aq, br, bs, c, ar int32
	var as, O, at, P, bt, f, au, bu, bv, s, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, Q, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO int32
	var aP, t, aQ, aR, aS, u, bw, bx, by, v, aT, aU, w, aV, aW, x int32
	var aX, aY, y, aZ, a0, a1, l int32
	var a2, bz, bA int64
	_, _, _ = bh, bk, by
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	z = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bz = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 26280
	bh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7019
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+98397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	a1 = m.G1
	Fn5253(m, a1+76269, 45, a1+1630)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+98397, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+46945)
	a = m.M
a:
	aJ = m.G1
	Fn5253(m, aJ+76269, 83, aJ+1630)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = g
	goto d
k:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto s
	case 1:
		ac = G
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn5293(m, l3, l1+l2<<2, b+64, b+96, l2, A, a5+77850)
	a = m.M
	if a6 < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V != 0 {
		n = V
		goto I
	}
	a7 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < W {
		goto J
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	n = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		o = Y
		goto K
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto L
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	o = aa
K:
	if 1 < uint32(l2) {
		d = n
		i = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb == 0 {
		aS = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		d = n
		i = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if bc == 0 {
		aS = F
		goto p
	}
	d = n
	i = o
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto n
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto o
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto S
	}
	bd = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ag {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	L = ah
S:
	if I != 0 {
		d = L
		i = I
		goto b
	}
	bf = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ai {
		goto U
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	d = L
	i = aj
	goto b
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = ac
	goto s
H:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ac = p
	goto t
C:
	ak = h + 7679
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[156])))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[157])))
	if N != bo {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(r+ap)))
	if aq == 0 {
		goto u
	}
	br = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, an, -2147483646, 0)
	a = m.M
	c = br
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto ab
	}
	at = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	P = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bt = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[158])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[159])))
	s = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if s == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bs = m.Env.PyObject_VectorcallDict(m, r, an, int32(-2147483646), int32(0))
	a = m.M
	c = bs
	goto aa
Y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)+28))
	ap = bq
	goto Z
ac:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aH = Q
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, h, i, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, j, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, l, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, n int32
	var a2, bq, br, g, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 26280
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+98397, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn5337(m, a1+85683, 15, a1+2695)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 85870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 26280
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+98397, b+32)
	a = m.M
	goto b
B:
	l = i + 2
	goto a
C:
	l = i + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[163])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 60 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[164]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+922004+ap<<2)+352))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	j = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 2859
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = d
		aK = c
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		n = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		l = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + R<<2
	i = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be == 0 {
		l = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bf != 0 {
		goto M
	}
	l = i + 1
	goto a
y:
	bb = m.G1
	bc = Fn5424(m, l3, W, b+64, b+96, l2, o, bb+85870)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn5424(m, l3, W, b+64, b+96, l2, o, a6+85870)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = i + ak
	if al != ak {
		h = h + 16
		i = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	f = aK
	goto f
j:
	aF = m.G1
	Fn5337(m, aF+85683, 15, aF+2695)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = k
	aK = aI
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		k = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	k = at
	goto j
}
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, C, D, O, a2, a3, o, w, a4, a5, a6, x, P int32
	var E, Q, a7, F, a8, r, R, y, a9, ba, bb, S, T, U, bc, bd int32
	var be, V, W, h, bf, X, bg, Y, bh, bi, j, z, Z, bj, bk, G int32
	var H, aa, ab, ac, ad, s, q, ae, af, k, ag, ah, ai, aj, bl, ak int32
	var bm, al, bn, bo, c, am, an, bp, ao, bq, ap, br, bs, aq, ar, bt int32
	var as, l, at, au, bu, av, bv, aw, bw, bx, d, ax, ay, by, az, bz int32
	var aA, bA, bB, aB, aC, bC, aD, n, aE, aF, bD, aG, bE, aH, bF, bG int32
	var e, aI, aJ, bH, aK, bI, aL, bJ, bK, aM, aN, bL, aO, A, aP, aQ int32
	var aR, aS, I, J, bM, bN, bO, f, g, aT, aU, t, u, aV, aW, K int32
	var L, i, aX, p, B, aY, aZ, v int32
	var bP int64
	_, _ = a6, bb
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == N {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 99017
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98397, b)
	a = m.M
c:
	W = m.G1
	Fn5469(m, W+42515, 9, W+2296)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		v = p
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
a:
	aX = m.G1
	Fn5469(m, aX+42515, i, aX+2296)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[173])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Y == 0 {
		goto B
	}
	bh = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	j = bh
C:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto D
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = m.G32
	if bj == bk {
		goto E
	}
	s = j
	q = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn5489(m, s, ae, af)
	a = m.M
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if k != 0 {
		goto G
	}
	i = 15
	goto a
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	bc = m.G8
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, U, bd)
	a = m.M
	if be != 0 {
		goto I
	}
	i = 15
	goto a
J:
	if o == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if r == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
	goto f
l:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	E = x
	goto h
m:
	a2 = m.G1
	a3 = Fn5509(m, l3, l1+l2<<2, b+56, b+52, l2, C, a2+42536)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		E = o
		goto h
	}
	if o != 0 {
		E = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 42536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 99017
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+98397, b+32)
	a = m.M
	goto c
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
p:
	V = Fn5510(m, F)
	a = m.M
	if V != 0 {
		h = V
		goto f
	}
	i = 15
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	bi = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	j = bi
	goto C
i:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = L
	goto a
j:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		i = u
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		i = u
		goto a
	}
	K = t
	L = u
	goto i
b:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		i = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		K = f
		L = g
		goto i
	}
	i = g
	goto a
k:
	bM = m.G1
	bN = m.G28
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+47128)
	a = m.M
	f = I
	g = J
	goto b
D:
	if z <= 1073741823 {
		goto M
	}
	i = 15
	goto a
E:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	s = G
	q = H
	ae = b + 56
	af = 2
	goto F
G:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[174])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto P
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, k, ak)
	a = m.M
	c = bn
Q:
	if c != 0 {
		goto R
	}
	t = k
	u = 16
	goto j
P:
	bo = m.Env.PyObject_GetAttr(m, k, ak)
	a = m.M
	c = bo
	goto Q
R:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[175])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ap == 0 {
		goto S
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+12836)
	a = m.M
	if bs == 0 {
		goto T
	}
	f = c
	g = 16
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bu = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[174])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aw == 0 {
		goto U
	}
	bw = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l, av)
	a = m.M
	d = bw
V:
	if d != 0 {
		goto W
	}
	t = l
	u = 17
	goto j
S:
	as = m.Env.PyObject_Call(m, c, ao, int32(0))
	a = m.M
	if as != 0 {
		l = as
		goto s
	}
	f = c
	g = 16
	goto b
T:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto s
	}
	ar = 16
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		f = c
		g = ar
		goto b
	}
	I = c
	J = ar
	goto k
U:
	bx = m.Env.PyObject_GetAttr(m, l, av)
	a = m.M
	d = bx
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[176])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aA == 0 {
		goto X
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+12836)
	a = m.M
	if bB == 0 {
		goto Y
	}
	f = d
	g = 17
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[174])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto Z
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, n, aG)
	a = m.M
	e = bF
aa:
	if e != 0 {
		goto ab
	}
	t = n
	u = 18
	goto j
X:
	aD = m.Env.PyObject_Call(m, d, az, int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto v
	}
	f = d
	g = 17
	goto b
Y:
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		n = aB
		goto v
	}
	aC = 17
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		I = d
		J = aC
		goto k
	}
	f = d
	g = aC
	goto b
Z:
	bG = m.Env.PyObject_GetAttr(m, n, aG)
	a = m.M
	e = bG
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[177])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if aL == 0 {
		goto ac
	}
	bJ = m.G1
	bK = m.Env.Py_EnterRecursiveCall(m, bJ+12836)
	a = m.M
	if bK == 0 {
		goto ad
	}
	f = e
	g = 18
	goto b
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		p = A
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto e
ac:
	aO = m.Env.PyObject_Call(m, e, aK, int32(0))
	a = m.M
	if aO != 0 {
		A = aO
		goto y
	}
	f = e
	g = 18
	goto b
ad:
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		A = aM
		goto y
	}
	aN = 18
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		I = e
		J = aN
		goto k
	}
	f = e
	g = aN
	goto b
M:
	aR = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 15
	if aR != 0 {
		i = aS
		goto a
	}
	K = h
	L = aS
	goto i
}
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, P, aY, s, Q, C, R, D, S, aZ, a0, E, T, F, U int32
	var t, a1, a2, a3, a4, a5, V, G, H, W, a6, X, Y, I, i, j int32
	var a7, a8, a9, ba, Z, bb, aa, bc, ab, bd, be, k, ac, ad, bf, bg int32
	var bh, bi, bj, ae, bk, J, bl, l, af, ag, bm, bn, bo, ah, d, bp int32
	var ai, bq, aj, br, bs, e, u, ak, bt, bu, v, g, al, am, an, ao int32
	var bv, bw, ap, bx, K, by, aq, h, n, ar, o, as, at, f, au, av int32
	var aw, ax, ay, az, aA, aB, aC, bz, bA, aD, aE, L, aF, aG, aH, aI int32
	var aJ, w, N, aK, aL, O, aM, c, aN, p, x, aO, aP, y, aQ, aR int32
	var q, z, bB, bC, bD, A, aS, aT, B, aU, aV, aW, r int32
	var bE int64
	_, _ = a3, bD
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	Q = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 39708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 26280
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+98397, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aW = m.G1
	Fn6047(m, aW+39636, 64, aW+2113)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 39708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 26280
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+98397, b+32)
	a = m.M
	goto c
A:
	q = i + 2
	goto b
B:
	q = i + 3
	goto b
f:
	bb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[180])))
	if bc == 0 {
		goto m
	}
	ab = 65
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[181])))
	k = Fn6038(m, be)
	a = m.M
	if k == 0 {
		c = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G5
	if k != bf {
		goto m
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[182])))
	bi = m.G42
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn6099(m, bj, bh)
	a = m.M
	c = ab
a:
	aN = m.G1
	Fn6047(m, aN+39636, c, aN+2113)
	a = m.M
	p = 0
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		r = p
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
o:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto D
	}
	G = l2
	H = b + 56 + l2<<2
	W = V
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 == 0 {
		q = G
		goto b
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto E
	}
	I = X
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		q = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto G
	}
	q = i + 1
	goto b
x:
	a4 = m.G1
	a5 = Fn6091(m, l3, Q, b+64, b+56, l2, s, a4+39708)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aZ = m.G1
	a0 = Fn6091(m, l3, Q, b+64, b+56, l2, s, aZ+39708)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto B
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto F
	}
	goto f
m:
	ae = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[183])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[181])))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bk, J, bl)
	a = m.M
	if l == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	d = l
p:
	bp = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[184])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if aj == 0 {
		goto M
	}
	br = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = br
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto O
	}
	if 1073741823 < u {
		goto q
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G32
	if bt != bu {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bv = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[185])))
	if ap == 0 {
		goto S
	}
	h = ap
	n = v
	ar = b + 64
	o = g
	as = 2
T:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
U:
	f = m.Env.PyObject_Vectorcall(m, n, ar, as, h)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 66
	if f == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
V:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	L = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aG = L
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if aD == 0 {
		c = aA
		goto a
	}
	p = aD
	goto C
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto u
	}
	bm = m.G8
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ag, bn)
	a = m.M
	if bo != 0 {
		goto X
	}
	c = 66
	goto a
u:
	ah = Fn6051(m, J)
	a = m.M
	if ah != 0 {
		d = ah
		goto p
	}
	c = 66
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
M:
	bs = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bs
	goto N
O:
	O = 66
	if 1073741823 < u {
		c = O
		goto a
	}
	aM = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
v:
	N = 66
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = N
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = N
	goto a
S:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	w = v
	goto v
P:
	bx = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[185])))
	if aq == K {
		w = e
		goto v
	}
	h = aq
	n = e
	ar = b + 68
	o = K
	as = -2147483647
	goto T
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, aa, a5, t, ab, G, ac, H, ad, a6, a7, I, ae, J, af int32
	var u, a8, a9, ba, bb, bc, ag, K, L, ah, bd, ai, aj, N, j, k int32
	var be, bf, bg, bh, ak, bi, g, h, al, am, bj, bk, an, bl, bm, ao int32
	var ap, aq, O, bn, ar, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var v, c, as, P, l, n, bz, at, au, av, Q, bA, d, i, aw, ax int32
	var bB, w, x, R, e, S, ay, bC, az, aA, T, bD, o, U, aB, bE int32
	var aC, aD, bF, aE, y, z, V, aF, bG, aG, aH, bH, aI, bI, bJ, bK int32
	var aJ, aK, aL, aM, aN, aO, aP, bL, bM, p, aQ, aR, W, aS, aT, aU int32
	var f, aV, X, bN, A, Y, Z, aW, B, q, C, aX, aY, r, D, bO int32
	var bP, bQ, E, aZ, a0, F, a1, a2, a3, s int32
	var bR int64
	_, _ = ba, bQ
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto o
	}
	ab = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 26280
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+98397, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a3 = m.G1
	Fn6741(m, a3+60397, 36, a3+2879)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 60409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 26280
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, D+98397, b+32)
	a = m.M
	goto c
A:
	r = j + 2
	goto b
B:
	r = j + 3
	goto b
f:
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == g {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = 0
	am = 37
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[190])))
	an = m.Env.PySequence_Contains(m, g, bk)
	a = m.M
	if an < al {
		f = am
		goto a
	}
	if an == 1 {
		goto q
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[191])))
	ao = m.Env.PySequence_Contains(m, g, bm)
	a = m.M
	if ao < 0 {
		f = am
		goto a
	}
	if ao == 1 {
		goto q
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		B = g
		goto j
	}
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	A = g
	Y = g
	Z = aq
D:
	if 1073741823 < Z {
		B = A
		goto j
	}
	aW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if aW != 0 {
		B = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = A
j:
	q = B
E:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = q
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		s = q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		s = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = q
	goto e
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 72 + l2<<2
	ah = ag
G:
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd == 0 {
		r = K
		goto b
	}
	ai = K + 1
	aj = ah + -1
	if aj != 0 {
		K = ai
		L = L + 4
		ah = aj
		goto G
	}
	N = ai
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto I
	}
	r = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn6781(m, l3, ab, b+56, b+72, l2, t, bb+60409)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	a6 = m.G1
	a7 = Fn6781(m, l3, ab, b+56, b+72, l2, t, a6+60409)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
I:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto H
	}
	goto f
a:
	aV = m.G1
	Fn6741(m, aV+60397, f, aV+2879)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		q = al
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	A = 0
	Y = X
	Z = bN
	goto D
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = m.G15
	if O != bn {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		c = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	c = h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[192])))
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bz + 28
	au = as<<25>>31 + int32(uint32(as)>>2)&7
	av = 4
	if au < av {
		goto O
	}
	Q = av
P:
	bA = *(*int32)(unsafe.Add(a, uint32(P+372448+Q<<2)))
	d = m.Env.PyUnicode_New(m, at, bA)
	a = m.M
	if d == 0 {
		goto k
	}
	i = Q >> 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw&32 == 0 {
		goto Q
	}
	if aw&64 != 0 {
		goto R
	}
	ax = 28
S:
	w = d + ax
T:
	x = int32(base.Ui32(int32(2147483647)) >> (uint(i) % 32))
	if x < at {
		goto g
	}
	R = int32(1) << (uint(i) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e == 0 {
		goto l
	}
	if x < e {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if S&32 == 0 {
		goto U
	}
	if S&64 != 0 {
		goto V
	}
	ay = 28
W:
	az = n + ay
X:
	if int32(uint32(S)>>2)&7 != R {
		goto Y
	}
	aA = e << (uint(i) % 32)
	if aA == 0 {
		goto l
	}
	base.MemoryCopy(m, w, az, aA)
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		y = e
		goto t
	}
	if x-o < e {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U&32 == 0 {
		goto Z
	}
	if U&64 != 0 {
		goto aa
	}
	aB = 28
ab:
	aC = c + aB
ac:
	if int32(uint32(U)>>2)&7 == R {
		goto ad
	}
	aD = 0
	bF = m.Env.PyUnicode_CopyCharacters(m, d, e, c, aD, o)
	a = m.M
	if aD <= bF {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aL = 38
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		f = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		f = aL
		goto a
	}
	aU = c
ae:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	f = 38
	goto a
N:
	bo = m.G11
	if O != bo {
		goto af
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	v = br
u:
	if v == 0 {
		f = 38
		goto a
	}
	c = v
	goto s
af:
	bs = m.G12
	if O == bs {
		bt = m.G12
		bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
		bv = m.T0[bu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		v = bv
		goto u
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[194])))
	by = m.Env.PyObject_Format(m, h, bx)
	a = m.M
	v = by
	goto u
h:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bL = m.G39
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = Fn6740(m, bM, b+60, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	W = 38
	if p == 0 {
		f = W
		goto a
	}
	Fn6782(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		f = W
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		f = W
		goto a
	}
	aU = p
	goto ae
O:
	Q = au
	goto P
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = bB
	goto T
R:
	ax = 20
	goto S
g:
	bI = m.G1
	bJ = m.G35
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+51833)
	a = m.M
	goto n
U:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = bC
	goto X
V:
	ay = 20
	goto W
Y:
	T = 0
	bD = m.Env.PyUnicode_CopyCharacters(m, d, T, n, T, e)
	a = m.M
	if bD < T {
		goto n
	}
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 0 {
		goto h
	}
	if x-z < y {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V&32 == 0 {
		goto ag
	}
	if V&64 != 0 {
		goto ah
	}
	aF = 28
ai:
	aG = l + aF
aj:
	if int32(uint32(V)>>2)&7 == R {
		goto ak
	}
	aH = 0
	bH = m.Env.PyUnicode_CopyCharacters(m, d, y, l, aH, z)
	a = m.M
	if bH < aH {
		goto n
	}
	goto h
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = bE
	goto ac
aa:
	aB = 20
	goto ab
m:
	y = o + e
	goto t
ad:
	aE = o << (uint(i) % 32)
	if aE == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(w)+int64(e<<(uint(i)%32))), aC, aE)
	goto m
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aG = bG
	goto aj
ah:
	aF = 20
	goto ai
ak:
	aI = z << (uint(i) % 32)
	if aI == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(w)+int64(y<<(uint(i)%32))), aG, aI)
	goto h
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, t, K, D, L, aV, aW, E, aX, aY, aZ, a0, u int32
	var a1, a2, a3, a4, a5, a6, v, a7, a8, a9, d, N, ba, bb, bc, bd int32
	var be, w, O, P, x, Q, R, S, bf, T, c, bg, U, bh, bi, k int32
	var V, W, X, Y, bj, F, bk, q, Z, aa, bl, bm, bn, ab, f, ac int32
	var bo, G, bp, r, ad, ae, bq, br, bs, af, h, ag, bt, i, ah, bu int32
	var bv, g, ai, aj, ak, al, am, an, ao, ap, y, bw, aq, bx, ar, by int32
	var bz, as, z, at, bA, au, bB, av, bC, bD, aw, bE, bF, bG, ax, bH int32
	var ay, bI, bJ, l, az, aA, aB, bK, bL, bM, aC, bN, aD, bO, aE, bP int32
	var bQ, H, aF, aG, n, o, p, aH, aI, aJ, aK, aL, aM, e, aN, I int32
	var aO, A, B, aP, aQ, j, C, aR, aS, s int32
	var bR int64
	_, _, _, _ = a0, a3, a9, be
	aT = m.G0
	b = aT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto i
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 40278
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 99017
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+98397, b+16)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	S = m.G1
	Fn6945(m, S+40238, 232, S+2772)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
B:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[198])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if U == 0 {
		goto C
	}
	bh = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	k = bh
D:
	if k != 0 {
		goto E
	}
	e = 233
a:
	aN = m.G1
	Fn6945(m, aN+40238, e, aN+2772)
	a = m.M
	I = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == I {
		j = I
		goto f
	}
	A = I
	B = aO
F:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		j = A
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		j = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = A
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		s = j
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		s = j
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		s = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = j
	goto d
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto B
	}
	N = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 40278
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, N+88246, b+48)
	a = m.M
	goto b
y:
	a4 = m.G1
	a5 = Fn7076(m, l3, K, b+96, b+88, l2, t, a4+40278)
	a = m.M
	if a5 < 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 40278
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 99017
	a7 = m.G26
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+98397, b+64)
	a = m.M
	goto b
i:
	if l2 != 1 {
		goto A
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 40278
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, E+88246, b)
	a = m.M
	goto b
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	aV = m.G1
	aW = Fn7076(m, l3, K, b+96, b+88, l2, t, aV+40278)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto j
C:
	bi = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	k = bi
	goto D
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if d == k {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
H:
	Y = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[199])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, F, bk)
	a = m.M
	if q == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		f = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	f = q
m:
	ac = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[199])))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[201])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, G, bp)
	a = m.M
	if r == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		h = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	h = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ag = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	i = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[203])))
	if i == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
L:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[204])))
	g = m.Env.PyObject_VectorcallMethod(m, bv, b+96, int32(-2147483645), i)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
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
	y = 234
	if g == 0 {
		e = y
		goto a
	}
	bw = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[205])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if ar == 0 {
		goto M
	}
	by = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, g)
	a = m.M
	as = by
N:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if as < 0 {
		goto O
	}
	if 1073741823 < z {
		goto s
	}
	at = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bA = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[198])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if av == 0 {
		goto P
	}
	bC = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, d)
	a = m.M
	aw = bC
Q:
	if 0 <= aw {
		goto l
	}
	e = 237
	goto a
g:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if n == 0 {
		e = p
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		e = p
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = p
	goto a
u:
	aG = 0
	n = aG
	o = aG
	p = 235
	goto g
v:
	n = 0
	o = f
	p = 235
	goto g
K:
	n = h
	o = f
	p = 234
	goto g
O:
	if 1073741823 < z {
		e = y
		goto a
	}
	aF = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = y
	goto a
l:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[206])))
	if bF == 0 {
		goto w
	}
	bG = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[205])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ay == 0 {
		goto R
	}
	bI = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	l = bI
S:
	az = 238
	if l == 0 {
		e = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bK = m.G5
	if l != bK {
		goto w
	}
	bL = m.G42
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = 0
	Fn6980(m, bM, aC, aC)
	a = m.M
	e = az
	goto a
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	bl = m.G8
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, aa, bm)
	a = m.M
	if bn == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn6948(m, F)
	a = m.M
	if ab == 0 {
		goto u
	}
	f = ab
	goto m
J:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto U
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ae, br)
	a = m.M
	if bs == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	af = Fn6948(m, G)
	a = m.M
	if af == 0 {
		goto v
	}
	h = af
	goto n
M:
	bz = m.Env.PyObject_SetAttr(m, c, aq, g)
	a = m.M
	as = bz
	goto N
P:
	bD = m.Env.PyObject_SetAttr(m, c, au, d)
	a = m.M
	aw = bD
	goto Q
w:
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[205])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aE == 0 {
		goto V
	}
	bP = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	H = bP
W:
	if H != 0 {
		A = H
		B = c
		goto F
	}
	e = 239
	goto a
R:
	bJ = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	l = bJ
	goto S
V:
	bQ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	H = bQ
	goto W
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, bb, c, B, bc, bd, O, be, bf, bg, P, bh, C, bi, r, Q int32
	var R, bj, bk, bl, S, g, bm, T, bn, U, bo, bp, h, V, W, bq int32
	var br, D, E, X, Y, Z, aa, s, p, ab, ac, bs, bt, ad, t, ae int32
	var af, ag, ah, ai, aj, ak, al, F, am, an, ao, bu, G, bv, u, ap int32
	var x, aq, ar, as, bw, bx, by, at, e, bz, au, bA, av, bB, bC, i int32
	var y, aw, bD, bE, H, I, ax, ay, az, aA, aB, q, aC, v, J, l int32
	var aD, aE, aF, aG, bF, aH, bG, aI, bH, bI, d, aJ, aK, w, o, K int32
	var aL, bJ, aM, bK, f, aN, aO, bL, aP, bM, bN, aQ, bO, bP, bQ, bR int32
	var aR, aS, aT, aU, aV, aW, aX, z, aY, aZ, A, a0, a1, a2, a3, L int32
	var a4, n, j, k, a5, a6, a7, a8, b, bS, a9, bT, ba int32
	N = 0
	bb = m.G0
	c = bb - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ba = N
	}
F:
	m.G0 = c + 16
	return ba
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = bT
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7282(m, l0)
	a = m.M
	goto i
a:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bS == 0 {
		goto b
	}
	a9 = m.G1
	Fn7449(m)
	a = m.M
	Fn7271(m, a9+70721, b, a9+1091)
	a = m.M
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if k == 0 {
		b = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		b = j
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = j
	goto a
d:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[211])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto G
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	i = bB
H:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto I
	}
	if 1073741823 < y {
		goto k
	}
	aw = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = m.G32
	if bD == bE {
		goto J
	}
	aB = c + 8
	q = 0
	aC = -2147483648
	v = i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	l = Fn7264(m, v, aB, aC, J)
	a = m.M
	if q == J {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if l != 0 {
		goto L
	}
	b = 92
	goto a
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto m
	}
	bw = m.G8
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by != 0 {
		goto N
	}
	b = 92
	goto a
O:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
n:
	ao = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[207])))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[212])))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bu, G, bv)
	a = m.M
	if u == 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	e = u
	goto d
g:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[209])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if U == 0 {
		goto P
	}
	bo = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	h = bo
Q:
	if h != 0 {
		goto R
	}
	n = g
	j = 91
	k = 0
	goto c
E:
	if l2 != 0 {
		goto n
	}
	b = 91
	goto a
D:
	bd = m.G5
	if l2 == bd {
		goto S
	}
	O = 90
	if l2 == 0 {
		b = O
		goto a
	}
	be = m.G1
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+60006)
	a = m.M
	b = O
	goto a
S:
	P = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if r == 0 {
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
	g = r
	goto g
T:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	bj = m.G8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, R, bk)
	a = m.M
	if bl != 0 {
		goto U
	}
	b = 91
	goto a
o:
	S = Fn7274(m, C)
	a = m.M
	if S != 0 {
		g = S
		goto g
	}
	b = 91
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
P:
	bp = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	h = bp
	goto Q
R:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto V
	}
	s = h
	p = 0
	ab = -2147483647
	ac = c + 8
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	ad = 0
	t = Fn7264(m, s, ac, ab, ad)
	a = m.M
	if p == ad {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ai = 91
	if t == 0 {
		b = ai
		goto a
	}
	aj = Fn7448(m, l0, t, c+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if aj == 1 {
		goto O
	}
	if aj != 0 {
		b = ai
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
V:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
X:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	s = D
	p = E
	ab = 2
	ac = c + 4
	goto W
m:
	at = Fn7274(m, G)
	a = m.M
	if at != 0 {
		e = at
		goto d
	}
	b = 92
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
G:
	bC = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	i = bC
	goto H
I:
	L = 92
	if 1073741823 < y {
		b = L
		goto a
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = L
	goto a
J:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
aa:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = c + 4
	q = I
	aC = 1
	v = H
	goto K
L:
	bF = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[213])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aI == 0 {
		goto ab
	}
	bH = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, aH)
	a = m.M
	d = bH
ac:
	if d == 0 {
		A = l
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	w = 92
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		a3 = w
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aL {
		aM = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aL + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aM = bJ
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = m.Env.PyNumber_Add(m, o, bK)
	a = m.M
	if f == 0 {
		A = o
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aP == 0 {
		goto ae
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+12836)
	a = m.M
	if bN != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, d, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ != 0 {
		aT = aQ
		goto z
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	bP = m.G1
	bQ = m.G28
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+47128)
	a = m.M
	n = d
	j = w
	k = f
	goto c
ab:
	bI = m.Env.PyObject_GetAttr(m, l, aH)
	a = m.M
	d = bI
	goto ac
x:
	n = d
	j = a3
	k = 0
	goto c
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	a2 = 92
	if d == 0 {
		b = a2
		goto a
	}
	a3 = a2
	goto x
z:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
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
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	if z == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
ae:
	aR = 0
	aS = m.Env.PyObject_Call(m, d, f, aR)
	a = m.M
	if aS == aR {
		n = d
		j = w
		k = f
		goto c
	}
	aT = aS
	goto z
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, D, V, E, W, F, a4, a5, G, X, H int32
	var Y, u, a6, a7, a8, I, a9, ba, Z, J, K, aa, bb, ab, ac, L int32
	var f, g, bc, bd, be, bf, ad, h, i, bg, bh, bi, bj, bk, bl, v int32
	var bm, bn, bo, ae, af, bp, N, bq, n, ag, ah, br, bs, bt, ai, d int32
	var bu, bv, O, P, aj, ak, al, am, j, o, an, ao, e, ap, aq, ar int32
	var as, at, bw, au, bx, av, by, bz, aw, w, ax, bA, ay, bB, az, bC int32
	var bD, aA, aB, aC, aD, aE, aF, Q, bE, bF, p, R, aG, aH, aI, bG int32
	var bH, q, aJ, aK, S, aL, aM, aN, aO, aP, c, x, aQ, aR, k, aS int32
	var l, y, aT, aU, z, aV, aW, r, A, bI, bJ, bK, B, aX, aY, C int32
	var aZ, a0, a1, s int32
	var bL int64
	_, _ = a8, bK
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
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
	U = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 26280
	a6 = m.G26
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+98397, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn7935(m, a1+77574, 1023, a1+1860)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 26280
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+98397, b+32)
	a = m.M
	goto d
A:
	r = f + 2
	goto b
B:
	r = f + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if bh != 0 {
		goto C
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[216])))
	bk = m.Env.PyObject_HasAttrWithError(m, i, bj)
	a = m.M
	switch bk + 1 {
	case 0:
		c = 1024
		goto a
	case 1:
		goto D
	default:
	}
C:
	af = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[217])))
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[218])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if n == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	d = n
m:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G32
	if bu == bv {
		goto F
	}
	j = 0
	o = d
	an = b + 68
	ao = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	e = Fn7923(m, o, an, ao)
	a = m.M
	if j == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	at = 1027
	if e == 0 {
		c = at
		goto a
	}
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[219])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if av == 0 {
		goto H
	}
	by = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, h, au, e)
	a = m.M
	aw = by
I:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto J
	}
	if 1073741823 < w {
		goto o
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[220])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto K
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, h, ay, i)
	a = m.M
	aA = bC
L:
	if 0 <= aA {
		goto M
	}
	c = 1028
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		k = c
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		k = c
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = c
c:
	aS = m.G1
	Fn7935(m, aS+77574, k, aS+1860)
	a = m.M
	l = 0
p:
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
		s = l
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		s = l
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		s = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto f
q:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto N
	}
	J = l2
	K = b + 80 + l2<<2
	aa = Z
O:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		r = J
		goto b
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto O
	}
	L = ab
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = L
	g = b + 80 + L<<2
P:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		r = f
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto Q
	}
	r = f + 1
	goto b
x:
	I = 0
	a9 = m.G1
	ba = Fn8095(m, l3, U, b+64, I, b+80, l2, t, a9+77850, I)
	a = m.M
	if ba < I {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn8095(m, l3, U, b+64, F, b+80, l2, t, a4+77850, F)
	a = m.M
	if a5 < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto l
Q:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto B
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto P
	}
	goto g
r:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	c = aO
	goto a
s:
	Q = 1025
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[221])))
	p = Fn8227(m, b+92, bF)
	a = m.M
	if p == 0 {
		c = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bG = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = Fn7923(m, bH, b+68, -2147483647)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = Q
		goto a
	}
	S = 0
	Fn7968(m, q, S, S, S)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		c = Q
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	aN = 1025
	if aM != 0 {
		c = aN
		goto a
	}
	aO = aN
	aP = q
	goto r
D:
	bl = m.G1
	v = m.Env.PyObject_Repr(m, i)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
		k = 1025
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[222])))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bo = m.G15
	if bn == bo {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
		goto s
	}
	ae = Fn8157(m, v, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae != 0 {
		goto s
	}
	k = 1025
	goto c
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	br = m.G8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ah, bs)
	a = m.M
	if bt != 0 {
		goto V
	}
	c = 1027
	goto a
v:
	ai = Fn7933(m, N)
	a = m.M
	if ai != 0 {
		d = ai
		goto m
	}
	c = 1027
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
X:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	j = P
	o = O
	an = b + 64
	ao = 2
	goto G
H:
	bz = m.Env.PyObject_SetAttr(m, h, au, e)
	a = m.M
	aw = bz
	goto I
J:
	if 1073741823 < w {
		c = at
		goto a
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	aF = 1027
	if aE != 0 {
		c = aF
		goto a
	}
	aO = aF
	aP = e
	goto r
K:
	bD = m.Env.PyObject_SetAttr(m, h, ay, i)
	a = m.M
	aA = bD
	goto L
M:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		l = aB
		goto p
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	l = aD
	goto p
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aX, b, W, t, X, F, Y, G, Z, H, aa, aY, aZ, I, ab int32
	var J, ac, K, ad, u, a0, a1, a2, a3, a4, ae, af, L, N, a5, O int32
	var P, j, k, a6, a7, a8, a9, ag, ah, v, l, Q, R, ai, ba, aj int32
	var ak, n, bb, bc, al, am, an, ao, ap, c, aq, ar, bd, be, bf, bg int32
	var as, at, bh, au, S, bi, av, bj, bk, g, w, bl, aw, x, ax, T int32
	var ay, az, o, aA, bm, bn, aB, aC, aD, p, bo, bp, bq, br, d, bs int32
	var U, aE, q, aF, e, f, aG, i, h, aH, aI, y, aJ, aK, z, aL int32
	var aM, A, aN, aO, r, B, bt, bu, bv, C, aP, aQ, D, aR, aS, E int32
	var aT, aU, aV, s int32
	var bw, bx, aW int64
	_, _, _ = a2, bb, bv
	V = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == V {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 35025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 26280
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+98397, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aV = m.G1
	Fn8278(m, aV+35007, 402, aV+3209)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 35025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 26280
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+98397, b+32)
	a = m.M
	goto c
y:
	r = k + 2
	goto b
z:
	r = k + 3
	goto b
A:
	r = l2 + N
	goto b
f:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[225])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[226])))
	if ai < 1 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ba != 20 {
		goto p
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[226]))) = ak
	n = *(*int32)(unsafe.Add(a, uint32(aj+947236+ak<<2)+1700))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(n))) = aW
	bb = m.Env.PyObject_Init(m, n, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
D:
	bd = m.G33
	if l == bd {
		goto q
	}
	be = m.G34
	if l == be {
		goto q
	}
	bf = m.G5
	if l != bf {
		goto E
	}
q:
	bg = m.G33
	at = base.B2i32(l == bg)
F:
	if at == 0 {
		goto j
	}
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[227])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto G
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, S, au)
	a = m.M
	g = bj
H:
	w = 406
	if g == 0 {
		e = c
		f = w
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = Fn8474(m, bl, g, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		goto I
	}
	if 1073741823 < x {
		goto r
	}
	ax = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aB = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if aB != 0 {
		goto K
	}
	e = c
	f = 407
a:
	aG = m.G1
	Fn8278(m, aG+35007, f, aG+3209)
	a = m.M
	i = e
	h = 0
g:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
u:
	ae = 3
	af = l2 & ae
	if af == ae {
		P = l2
		goto L
	}
	L = b + 80 + l2<<2
	N = 0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 == 0 {
		goto A
	}
	O = N + 1
	if af^O != 3 {
		L = L + 4
		N = O
		goto M
	}
	P = l2 + O
L:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + P<<2
	k = P
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		r = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto O
	}
	r = k + 1
	goto b
v:
	a3 = m.G1
	a4 = Fn8428(m, l3, X, b+64, b+80, l2, t, a3+35025)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto u
m:
	if l2 != 3 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aY = m.G1
	aZ = Fn8428(m, l3, X, b+64, b+80, l2, t, aY+35025)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto n
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto o
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto z
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto N
	}
	goto f
p:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+152))
	al = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if al != 0 {
		c = al
		goto B
	}
	am = 402
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		e = an
		f = am
		goto a
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	e = ap
	f = am
	goto a
E:
	as = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= as {
		at = as
		goto F
	}
	e = c
	f = 405
	goto a
I:
	if 1073741823 < x {
		e = c
		f = w
		goto a
	}
	aF = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = c
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = c
	f = w
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, S, au)
	a = m.M
	g = bk
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	d = Fn8269(m, p+821068, 0, bo, c, bp, bq, br)
	a = m.M
	if d == 0 {
		e = c
		f = 409
		goto a
	}
	bs = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = U
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
V:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= q {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		i = c
		h = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	h = d
	goto g
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, B, C, P, D, Q, E, aU, aV, R, aW, u, S int32
	var F, aX, v, aY, aZ, a0, w, T, U, x, V, G, H, W, a1, y int32
	var X, o, a2, Y, c, a3, Z, a4, l, a5, aa, ab, ac, a6, a7, a8 int32
	var z, ad, ae, af, a9, n, ag, ah, ai, ba, bb, aj, bc, ak, bd, be int32
	var d, bf, p, bg, bh, I, bi, bj, bk, al, g, bl, bm, bn, bo, bp int32
	var J, am, an, bq, q, ao, ap, br, K, aq, bs, bt, bu, ar, bv, as int32
	var bw, bx, e, by, bz, bA, bB, at, r, s, au, av, aw, ax, ay, az int32
	var bC, bD, aA, aB, aC, bE, aD, bF, aE, bG, bH, f, aF, aG, bI, bJ int32
	var aH, aI, L, aJ, aK, aL, h, aM, N, aN, i, j, aO, aP, k, A int32
	var aQ, aR, t int32
	var bK int64
	_, _, _ = a0, a5, a8
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49361
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aa = l + 7019
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 1 {
		goto D
	}
	ab = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	if l2 < 1 {
		goto F
	}
	ac = l + 26280
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a6 = m.G26
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, l+98397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	af = m.G1
	Fn9099(m, af+49336, 724, af+1117)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	ag = 727
	if n == 0 {
		h = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ba = m.G5
	if n == ba {
		goto H
	}
	bb = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[239])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto I
	}
	bd = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bd
J:
	if d == 0 {
		h = ag
		goto a
	}
	bf = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[240])))
	bg = m.G5
	if p != bg {
		goto K
	}
	bh = m.G5
	if d != bh {
		goto d
	}
	q = 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		goto L
	}
H:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[238])))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		i = c
		j = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[238])))
	i = c
	j = bt
f:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		k = j
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		k = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = k
	goto c
M:
	a9 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	n = a9
	goto p
g:
	a2 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[237])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Z == 0 {
		goto M
	}
	a4 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	n = a4
	goto p
m:
	switch l2 + -1 {
	case 0:
		G = 0
		goto s
	case 1:
		goto N
	default:
		goto A
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
n:
	E = 0
	aU = m.G1
	aV = Fn9199(m, l3, l1+l2<<2, b+56, E, b+72, l2, B, aU+49361, E)
	a = m.M
	if aV < E {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		F = R
		goto O
	}
	aW = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[236])))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	F = u
O:
	if l2 != 0 {
		o = F
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX != 0 {
		o = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 49361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 99017
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+98397, b+32)
	a = m.M
	goto h
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto n
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto o
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if G != 0 {
		o = G
		goto g
	}
	a1 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[236])))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	o = y
	goto g
N:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	G = x
	goto s
B:
	aa = l + 7679
	goto C
D:
	ab = 1
	goto E
F:
	ac = l + 99017
	goto G
a:
	aM = m.G1
	Fn9099(m, aM+49336, h, aM+1117)
	a = m.M
	N = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == N {
		k = N
		goto j
	}
	i = aN
	j = N
	goto f
t:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aw == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, bD, b+56, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if aA != 0 {
		i = c
		j = aA
		goto f
	}
	h = 730
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		h = s
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto a
L:
	bu = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[242])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if as == 0 {
		goto X
	}
	bw = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	e = bw
Y:
	if e != 0 {
		goto Z
	}
	h = 729
	goto a
I:
	be = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = be
	goto J
aa:
	bq = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bq != 0)
	goto e
d:
	al = 727
	g = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if g == 0 {
		r = d
		s = al
		goto k
	}
	bl = m.G33
	if g == bl {
		goto w
	}
	bm = m.G34
	if g == bm {
		goto w
	}
	bn = m.G5
	if g != bn {
		goto ab
	}
w:
	bo = m.G33
	J = base.B2i32(g == bo)
ac:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= J {
		q = J
		goto e
	}
	r = d
	s = al
	goto k
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G12
	if I == bi {
		goto d
	}
	bj = m.G11
	if I != bj {
		goto ad
	}
	if d != p {
		goto d
	}
	q = 1
	goto e
ad:
	bk = m.G15
	if I != bk {
		goto d
	}
	if d != p {
		goto aa
	}
	q = 1
	goto e
ab:
	bp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	J = bp
	goto ac
X:
	bx = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	e = bx
	goto Y
Z:
	by = m.G33
	if e == by {
		goto y
	}
	bz = m.G34
	if e == bz {
		goto y
	}
	bA = m.G5
	if e != bA {
		goto ae
	}
y:
	bB = m.G33
	aw = base.B2i32(e == bB)
	goto t
ae:
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= at {
		aw = at
		goto t
	}
	r = e
	s = 729
	goto k
V:
	bE = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[237])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aE == 0 {
		goto af
	}
	bG = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = bG
ag:
	aF = 731
	if f == 0 {
		h = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aH = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	L = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aK = L
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
ai:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aH != 0 {
		i = c
		j = aH
		goto f
	}
	h = aF
	goto a
af:
	bH = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = bH
	goto ag
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, h, bH, E, b, aa, bI, bJ, bK, ab, H, ac, ad, bL, I, ae int32
	var F, af, ag, ah, bM, J, bN, y, ai, aj, bO, bP, bQ, ak, k, bR int32
	var al, bS, am, bT, bU, i, an, ao, p, bV, bW, ap, aq, ar, as, at int32
	var au, av, aw, q, bX, bY, K, L, ax, ay, az, aA, aB, z, r, aC int32
	var j, aD, aE, aF, aG, aH, aI, bZ, b0, b1, b2, aJ, aK, aL, aM, aN int32
	var b3, aO, b4, aP, b5, aQ, b6, b7, aR, aS, aT, s, t, u, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, b8, A, N, b9, c, ca, d, cb, cc, cd int32
	var ce, a2, cf, a3, O, a4, P, Q, a5, a6, R, a7, cg, B, a8, S int32
	var T, a9, ch, ba, U, v, ci, cj, ck, G, V, bb, W, bc, cl, bd int32
	var X, be, cm, bf, C, Y, cn, Z, co, e, bg, bh, cp, bi, f, bj int32
	var g, bk, bl, bm, bn, D, bo, bp, bq, br, l, n, o, bs, bt, bu int32
	var bv, bw, bx, by, cq, cr, w, bz, bA, cs, ct, bB, bC, bD, bE, x int32
	var bF int32
	_ = bK
	bG = m.G0
	h = bG - 32
	m.G0 = h
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bH != 0 {
		bF = 0
		goto H
	}
	if l2 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if b != 0 {
		goto I
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa + 89567
	bI = m.G50
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+9653, h+16)
	a = m.M
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == 0 {
		goto J
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if N != 0 {
		goto K
	}
	c = 0
L:
	ca = m.G37
	d = *(*int32)(unsafe.Add(a, uint32(ca)))
	if c == d {
		e = N
		goto M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+84))
	if -1 < cc {
		goto h
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cd&64 == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if -1 < a2 {
		goto r
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cf&64 == 0 {
		goto r
	}
	a3 = 1
	if c == d {
		B = a3
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if O == 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if 1 <= a4 {
		goto O
	}
	a8 = 0
P:
	Z = a8
s:
	if Z == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)+88))
	e = co
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bg
	if e != 0 {
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	l = bg
	n = bi
	o = cp
d:
	if o == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 43988
	cq = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = m.Env.PyObject_CallFunction(m, cr, by+26280, h)
	a = m.M
	if w != 0 {
		goto R
	}
	if e == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA == 0 {
		bD = e
		goto t
	}
a:
	bE = m.G1
	Fn9379(m, bE+34517, 181, bE+2242)
	a = m.M
J:
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9391(m, l0)
	a = m.M
	bF = x
H:
	m.G0 = h + 32
	return bF
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
S:
	H = b + 16
	ac = -1
T:
	ad = ac + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL <= ad {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
V:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = I
	if F == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	ah = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[244])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[245])))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, J, bN)
	a = m.M
	if y == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		k = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
	k = y
u:
	bR = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[246])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if am == 0 {
		goto X
	}
	bT = m.T0[am].(func(*base.Module, int32, int32) int32)(m, k, al)
	a = m.M
	i = bT
Y:
	if i != 0 {
		goto Z
	}
	aS = k
	aT = 0
aa:
	s = aS
	t = aT
	u = 0
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if t == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	aR = 0
	aS = aR
	aT = aR
	goto aa
ab:
	b3 = m.G33
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto ac
	}
	b4 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = m.G33
	if 1073741823 < aP {
		x = b5
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b6 = m.G33
	if aQ != 0 {
		x = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b7 = m.G33
	x = b7
	goto e
p:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G32
	if bX == bY {
		goto ad
	}
	aB = -2147483647
	z = i
	r = 0
	aC = h + 28
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	j = Fn9371(m, z, aC, aB)
	a = m.M
	if r == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if j == 0 {
		goto o
	}
	bZ = m.G33
	if j == bZ {
		goto z
	}
	b0 = m.G34
	if j == b0 {
		goto z
	}
	b1 = m.G5
	if j != b1 {
		goto af
	}
z:
	b2 = m.G33
	aL = base.B2i32(j == b2)
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aL == 0 {
		H = H + 4
		ac = ad
		goto T
	}
	goto ab
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	au = m.G34
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		x = au
		goto e
	}
	aw = m.G34
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	x = aw
	goto e
W:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ah
	}
	bO = m.G8
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ak = Fn9372(m, J)
	a = m.M
	if ak == 0 {
		goto o
	}
	k = ak
	goto u
X:
	bU = m.Env.PyObject_GetAttr(m, k, al)
	a = m.M
	i = bU
	goto Y
Z:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto C
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = m.G15
	if bV != bW {
		goto ai
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		q = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	q = p
	goto p
ai:
	aq = m.Env.PyObject_Str(m, p)
	a = m.M
	if aq != 0 {
		q = aq
		goto p
	}
	ar = 0
	s = ar
	t = ar
	u = i
	goto v
ad:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aB = 2
	z = K
	r = L
	aC = h + 24
	goto ae
af:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto ag
	}
	s = 0
	t = j
	u = aJ
	goto v
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = b9
	goto L
h:
	cn = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	Z = cn
	goto s
r:
	if a2&67108864 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= S {
		goto al
	}
	Y = 0
E:
	Z = Y
	goto s
c:
	a8 = B
	goto P
N:
	R = c
am:
	if R == 0 {
		goto an
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if a7 != d {
		R = a7
		goto am
	}
	B = a3
	goto c
O:
	P = O + 16
	Q = a4 + -1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	a6 = base.B2i32(a5 == d)
	if a5 == d {
		B = a6
		goto c
	}
	if Q != 0 {
		P = P + 4
		Q = Q + -1
		goto ao
	}
	B = a6
	goto c
an:
	cg = m.G30
	B = base.B2i32(d == cg)
	goto c
al:
	T = d + 16
	a9 = S
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if c == ch {
		goto aq
	}
	ba = a9 + -1
	if ba != 0 {
		T = T + 4
		a9 = ba
		goto ap
	}
	U = 0
ar:
	v = *(*int32)(unsafe.Add(a, uint32(d+16+U<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if ck&64 == 0 {
		goto f
	}
	G = 1
	if c == v {
		C = G
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bb < 1 {
		goto f
	}
	W = V + 16
	bc = bb
at:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if cl == v {
		C = G
		goto g
	}
	bd = bc + -1
	if bd == 0 {
		goto f
	}
	W = W + 4
	bc = bd
	goto at
aq:
	Y = 1
	goto E
g:
	Y = C
	goto E
au:
	C = 0
	goto g
f:
	bf = U + 1
	if bf != S {
		U = bf
		goto ar
	}
	goto au
as:
	X = c
av:
	if X == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if be != v {
		X = be
		goto av
	}
	C = G
	goto g
aw:
	cm = m.G30
	if v == cm {
		C = G
		goto g
	}
	goto f
Q:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + 1
ax:
	g = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if g == 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
F:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+92))
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = e
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if g == 0 {
		l = f
		n = 0
		o = D
		goto d
	}
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		l = f
		n = g
		o = D
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		l = f
		n = g
		o = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	n = g
	o = D
	goto d
G:
	if g != 0 {
		goto aA
	}
	l = f
	n = 0
	o = D
	goto d
t:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto a
R:
	m.Env.PyException_SetCause(m, w, e)
	a = m.M
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetObject(m, ct, w)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto a
	}
	bD = w
	goto t
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, af, bo, u, ag, N, ah, O, ai, bp, bq, P, aj, Q, ak int32
	var v, br, bs, bt, bu, bv, al, R, S, am, bw, an, ao, T, i, j int32
	var bx, by, bz, bA, ap, f, c, U, V, bB, aq, bC, bD, ar, w, as int32
	var at, au, av, aw, o, bE, ax, bF, bG, bH, ay, bI, bJ, az, bK, aA int32
	var aB, aC, aD, h, aE, aF, bL, bM, W, X, aG, aH, bN, x, y, p int32
	var Y, Z, g, aI, aJ, aa, d, e, bO, ab, aK, aL, aM, ac, aN, aO int32
	var aP, bP, z, A, B, aQ, aR, C, D, E, F, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, q, r, a1, a2, a3, ad, ae, a4, a5, a6, G, a7 int32
	var a8, a9, k, l, n, ba, bb, bc, bd, H, be, bf, I, bg, bh, s int32
	var J, bQ, bR, bS, K, bi, bj, L, bk, bl, bm, t int32
	var bT int64
	_, _, _ = bt, bH, bS
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	bT = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	if l3 == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto q
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto r
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 70162
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 26280
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+98397, b+16)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bm = m.G1
	Fn9379(m, bm+70138, 565, bm+2242)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 70162
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 26280
	bQ = m.G26
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+98397, b+48)
	a = m.M
	goto b
E:
	s = i + 2
	goto a
F:
	s = i + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if bB&16 == U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ar = 0
	w = m.Env.PyObject_VectorcallMethod(m, bD, b+72, int32(-2147483646), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if w != 0 {
		goto I
	}
	ad = ar
	ae = 572
t:
	a4 = ad
	a5 = 0
	a6 = ae
J:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a9 = m.G1
	Fn9379(m, a9+70138, a6, a9+2242)
	a = m.M
	k = a4
	l = 0
	n = a5
u:
	if n == 0 {
		goto j
	}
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
	if k == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		t = l
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		t = l
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		t = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = l
	goto d
v:
	al = (2 - l2) & 3
	if al == 0 {
		T = l2
		goto K
	}
	R = l2
	S = b + 88 + l2<<2
	am = al
L:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if bw == 0 {
		s = R
		goto a
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		R = an
		S = S + 4
		am = ao
		goto L
	}
	T = an
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = T
	j = b + 88 + T<<2
M:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx == 0 {
		s = i
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if by != 0 {
		goto N
	}
	s = i + 1
	goto a
B:
	bu = m.G1
	bv = Fn9470(m, l3, ag, b+72, b+88, l2, u, bu+70162)
	a = m.M
	if bv < 0 {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto e
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	bp = m.G1
	bq = Fn9470(m, l3, ag, b+72, b+88, l2, u, bp+70162)
	a = m.M
	if bq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto r
N:
	bz = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bz == 0 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bA == 0 {
		goto F
	}
	ap = i + 4
	if ap != 2 {
		i = ap
		j = j + 16
		goto M
	}
	goto e
f:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		k = q
		l = a1
		n = r
		goto u
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	k = q
	l = a3
	n = r
	goto u
w:
	q = aZ
	r = a0
	goto f
x:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aZ = aW
	a0 = aX
	goto w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = m.G5
	if c != bE {
		goto S
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 19215
	bF = m.G4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, ax+98657, b)
	a = m.M
	ay = 0
	C = ay
	D = ay
	E = 575
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	a4 = C
	a5 = D
	a6 = E
	goto J
I:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		q = au
		r = au
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	o = 0
	if aw == o {
		aW = o
		aX = o
		aY = w
		goto x
	}
	q = o
	r = o
	goto f
T:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		aZ = d
		a0 = e
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		q = d
		r = e
		goto f
	}
	aW = d
	aX = e
	aY = g
	goto x
S:
	bI = m.G23
	bJ = m.G1
	if V == bI {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[250])))
	bK = m.G18
	if V != bK {
		goto V
	}
U:
	aA = m.Env.PyDict_Size(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		p = c
		Y = aA
		Z = 1
		goto y
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + aC
	p = c
	Y = aA
	Z = aC
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		g = p
		aI = Y
		aJ = Z
		goto z
	}
	ad = 0
	ae = 575
	goto t
z:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	d = aa
	e = aa
W:
	bO = Fn9506(m, g, aI, b+104, b+108, b+100, aJ)
	a = m.M
	switch bO + 1 {
	case 0:
		z = d
		A = e
		B = 575
		goto X
	case 1:
		goto T
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == aM {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	bP = m.Env.PyObject_SetItem(m, f, ab, ac)
	a = m.M
	if aP <= bP {
		d = ac
		e = ab
		goto W
	}
	z = ac
	A = ab
	B = 576
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		C = z
		D = A
		E = B
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		C = z
		D = A
		E = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = z
	D = A
	E = B
	goto m
A:
	g = h
	aI = 0
	aJ = aD
	goto z
V:
	if az == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aD = 0
	h = m.Env.PyObject_VectorcallMethod(m, az, b+72, int32(-2147483647), aD)
	a = m.M
	if h != 0 {
		goto Z
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ad = aE
	ae = 575
	goto t
g:
	p = x
	Y = y
	Z = 0
	goto y
Y:
	bN = m.Env.PyObject_GetIter(m, c)
	a = m.M
	x = bN
	y = 0
	goto g
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = m.G16
	if aF == bL {
		goto A
	}
	bM = m.G22
	if aF == bM {
		goto A
	}
	W = m.Env.PyObject_GetIter(m, h)
	a = m.M
	X = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		x = W
		y = X
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		x = W
		y = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = W
	y = X
	goto g
}
func Fn10007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, d, c, bB, bC, at, bD, bE, bF, s, au, bG, bH, bI, av, bJ int32
	var bK, aw, ax, F, bL, ay, G, az, aa, bM, bN, ab, b, w, j, bO int32
	var bP, aA, bQ, ac, aB, ad, aC, aD, ae, af, aE, aF, bR, bS, bT, aG int32
	var aH, aI, aJ, aK, ag, aL, H, aM, aN, bU, aO, ah, bV, aP, bW, bX int32
	var t, I, aQ, aR, bY, e, aS, aT, bZ, ai, b0, x, aU, aV, b1, b2 int32
	var b3, aW, g, b4, aX, b5, aY, b6, b7, f, y, aZ, a0, b8, a1, aj int32
	var b9, a2, ca, cb, u, cc, cd, z, A, a3, a4, ak, al, a5, a6, J int32
	var K, h, k, a7, v, a8, a9, ba, bb, bc, bd, am, ce, l, be, cf int32
	var cg, bf, bg, bh, bi, bj, bk, bl, bm, L, bn, bo, B, C, D, E int32
	var an, ao, ap, aq, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var bp, bq, n, o, p, q, r, br, bs, bt, bu, bv, bw, bx, by, i int32
	var ar, ch, bz, Z, as int32
	_ = bI
	bA = m.G0
	d = bA - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto D
	case 1:
		goto E
	default:
		as = 0
	}
p:
	m.G0 = d + 16
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9820(m, l0)
	a = m.M
	as = Z
	goto p
a:
	ar = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == ar {
		Z = ar
		goto c
	}
	bz = m.G1
	Fn10009(m)
	a = m.M
	Fn9809(m, bz+34517, i, bz+3661)
	a = m.M
	Z = ar
	goto c
d:
	if p == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if n == 0 {
		i = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		i = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		i = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto a
q:
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bp {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bq
	if bq != 0 {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	n = T
	o = U
	p = W
	q = X
	r = Y
	goto d
i:
	if P == 0 {
		n = N
		o = O
		p = Q
		q = R
		r = S
		goto d
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
	goto q
j:
	aq = 0
	N = aq
	O = an
	P = ao
	Q = aq
	R = aq
	S = ap
	goto i
k:
	j = ab
F:
	if w != 0 {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO != bP {
		goto H
	}
	if aA <= j {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bQ+j<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aB < 1073741824 {
		aD = aB
		ae = ac
		goto r
	}
	af = ac
s:
	ag = j + 1
	aL = af
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	if H == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	bU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[251])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aP == 0 {
		goto J
	}
	bW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ah, aO)
	a = m.M
	t = bW
K:
	I = 0
	if t != 0 {
		goto L
	}
	an = 121
	ao = b
	ap = I
	goto j
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	if l2 == aa {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = bN
	b = az
	w = bM
	goto k
D:
	bC = m.G5
	if l2 == bC {
		goto N
	}
	at = 119
	if l2 == 0 {
		i = at
		goto a
	}
	bD = m.G1
	bE = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+35711)
	a = m.M
	i = at
	goto a
N:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = au + 89567
		bG = m.G50
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, au+9653, d)
		a = m.M
		i = 120
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = m.G22
	if av == bJ {
		goto O
	}
	bK = m.G16
	if av != bK {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	ax = 0
Q:
	ab = 0
	b = s
	w = ax
	goto k
P:
	F = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if F == 0 {
		i = 120
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	if ay != 0 {
		ab = -1
		b = F
		w = ay
		goto k
	}
	G = 0
	T = G
	U = 120
	V = F
	W = G
	X = G
	Y = G
	goto q
M:
	an = 119
	ao = az
	ap = aa
	goto j
R:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
S:
	aT = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[252])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[253])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ai, b0)
	a = m.M
	if x == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		g = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	g = x
t:
	b4 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[254])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aY == 0 {
		goto U
	}
	b6 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	f = b6
V:
	y = 119
	if f == 0 {
		B = y
		C = e
		D = g
		E = I
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	b8 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[255])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a2 == 0 {
		goto W
	}
	ca = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, aj, a1)
	a = m.M
	u = ca
X:
	if u != 0 {
		goto Y
	}
	N = f
	O = y
	P = b
	Q = e
	R = 0
	S = I
	goto i
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Z = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Z = aK
	goto c
G:
	aE = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aE != 0 {
		ag = j
		aL = aE
		goto I
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bR = m.G37
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn9832(m, aF, bS)
	a = m.M
	if bT != 0 {
		goto Z
	}
	an = 120
	ao = b
	ap = 0
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
	af = ae
	goto s
H:
	if aA <= j {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		af = ad
		goto s
	}
	aD = aC
	ae = ad
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
J:
	bX = m.Env.PyObject_GetAttr(m, ah, aO)
	a = m.M
	t = bX
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bY = m.G5
	if t == bY {
		j = ag
		goto F
	}
	goto R
b:
	N = 0
	O = B
	P = b
	Q = C
	R = D
	S = E
	goto i
x:
	B = 119
	C = e
	D = 0
	E = I
	goto b
T:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aa
	}
	b1 = m.G8
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aV, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aW = Fn9816(m, ai)
	a = m.M
	if aW == 0 {
		goto x
	}
	g = aW
	goto t
U:
	b7 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	f = b7
	goto V
W:
	cb = m.Env.PyObject_GetAttr(m, aj, a1)
	a = m.M
	u = cb
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G32
	if cc == cd {
		goto ab
	}
	J = -2147483647
	K = d + 12
	h = 0
	k = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	a7 = 0
	v = Fn9801(m, k, K, J, a7)
	a = m.M
	if h == a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	am = 0
	if v != 0 {
		goto ac
	}
	B = y
	C = e
	D = am
	E = 0
	goto b
ab:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
ae:
	ak = 2
	al = d + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = ak
	K = al
	h = A
	k = z
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ce = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[256])))
	if l == 0 {
		B = y
		C = e
		D = am
		E = v
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
af:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[257])))
	bf = m.Env.PyObject_VectorcallMethod(m, cg, d+8, int32(-2147483647), l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if bf == 0 {
		bm = 0
		B = y
		C = bm
		D = am
		E = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = bf
	goto p
}
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bt, u, b, bu, bv, aj, K, bw, bx, by, t, bz, v, ak, al, e int32
	var am, an, ao, ap, k, aq, bA, bB, ar, as, at, w, L, bC, au, N int32
	var O, P, av, aw, bD, bE, Q, ax, bF, ay, R, az, aA, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, aE, c, x, aF, S, g, bL, bM, aG, bN, T int32
	var aH, U, aI, V, aJ, W, aK, aL, X, y, aM, aN, bO, aO, Y, bP int32
	var aP, bQ, aQ, bR, bS, bT, bU, f, z, A, bV, aR, Z, bW, aS, bX int32
	var bY, d, aT, bZ, b0, l, aa, aU, aV, aW, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, ab, aX, b9, aY, ac, aZ, a0, a1, a2, B, ad, a3, ca, a4 int32
	var ae, a5, cb, a6, C, a7, a8, a9, ba, cc, n, h, bb, bc, bd, be int32
	var bf, bg, bh, bi, D, af, bj, cd, bk, ag, bl, ce, bm, E, bn, bo int32
	var F, G, H, bp, i, j, ah, o, p, q, r, s, ai, cf, bq, I int32
	var J int32
	var cg, ch, br, bs int64
	var ci float64
	_ = bK
	bt = m.G0
	u = bt - 16
	m.G0 = u
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bu {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		J = 0
	}
g:
	m.G0 = u + 16
	return J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10875(m, l0)
	a = m.M
	J = I
	goto g
b:
	Fn10823(m, s)
	a = m.M
	Fn10823(m, r)
	a = m.M
	Fn10823(m, o)
	a = m.M
	Fn10823(m, q)
	a = m.M
	ai = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == ai {
		I = ai
		goto d
	}
	bq = m.G1
	Fn11071(m)
	a = m.M
	Fn10864(m, bq+63833, p, bq+1359)
	a = m.M
	I = ai
	goto d
a:
	ah = 0
	o = ah
	p = i
	q = j
	r = ah
	s = ah
	goto b
e:
	bp = 0
	o = bp
	p = F
	q = G
	r = bp
	s = H
	goto b
l:
	i = 178
	j = 0
	goto a
m:
	S = aE
	g = aF
n:
	switch S {
	case 0:
		goto B
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		aY = ab
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = b9
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	S = 0
	goto n
D:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	bH = m.G1
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+35421, u)
	a = m.M
	i = 172
	j = t
	goto a
A:
	if l2 == 0 {
		goto l
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		I = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	I = aD
	goto d
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	if l2 != 0 {
		goto E
	}
	F = 175
	G = aw
	H = av
	goto e
y:
	bv = m.G5
	if l2 == bv {
		goto F
	}
	aj = 161
	K = 0
	if l2 == K {
		i = aj
		j = K
		goto a
	}
	bw = m.G1
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+35711)
	a = m.M
	i = aj
	j = K
	goto a
F:
	t = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if v == 0 {
		i = 171
		j = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	if al == 0 {
		goto D
	}
	e = m.T0[al].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if e == 0 {
		Fn11069(m)
		a = m.M
		i = 172
		j = t
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = m.G22
	if aq == bA {
		goto I
	}
	bB = m.G16
	if aq != bB {
		goto J
	}
I:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar <= 1073741823 {
		goto K
	}
	N = k
	O = 0
	P = 0
q:
	aE = 0
	c = N
	x = O
	aF = P
	goto m
J:
	at = 173
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w == 0 {
		i = at
		j = t
		goto a
	}
	L = 0
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if au == L {
		o = L
		p = at
		q = t
		r = L
		s = w
		goto b
	}
	N = w
	O = au
	P = -1
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	as = 0
	N = k
	O = as
	P = as
	goto q
E:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		ay = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = bF
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	aE = 1
	c = av
	x = bE
	aF = bD
	goto m
M:
	S = 1
	g = X
	goto n
h:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = 0
	be = Fn11070(m, f, h)
	a = m.M
	if bd <= be {
		goto N
	}
	o = bd
	p = z
	q = h
	r = f
	s = c
	goto b
c:
	if n == 0 {
		o = d
		p = z
		q = A
		r = f
		s = c
		goto b
	}
	h = n
	goto h
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != 0 {
		goto P
	}
	ba = a9
Q:
	cc = m.Env.PyLong_FromLong(m, ba+1)
	a = m.M
	n = cc
	goto c
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		a4 = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = ca
R:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a4
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a5 {
		a6 = ae
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = cb
S:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	J = B
	goto g
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	if x != 0 {
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G22
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL != bM {
		goto V
	}
	if aG <= g {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bN+g<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if aH < 1073741824 {
		V = T
		aJ = aH
		goto u
	}
	W = T
v:
	aL = W
	X = g + 1
W:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	if y == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[258])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto X
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, Y, aO)
	a = m.M
	f = bQ
Y:
	z = 174
	A = 0
	if f == A {
		F = z
		G = A
		H = c
		goto e
	}
	bV = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[258])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aS == 0 {
		goto Z
	}
	bX = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, Z, aR)
	a = m.M
	d = bX
aa:
	if d != 0 {
		goto ab
	}
	o = 0
	p = z
	q = A
	r = f
	s = c
	goto b
X:
	bU = m.Env.PyObject_GetAttr(m, Y, aO)
	a = m.M
	f = bU
	goto Y
ac:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	bR = m.G37
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn10887(m, aQ, bS)
	a = m.M
	if bT != 0 {
		goto T
	}
	F = 173
	G = 0
	H = c
	goto e
U:
	aK = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto ac
	}
	aL = aK
	X = g
	goto W
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
	W = V
	goto v
V:
	if aG <= g {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		W = U
		goto v
	}
	V = U
	aJ = aI
	goto u
Z:
	bY = m.Env.PyObject_GetAttr(m, Z, aR)
	a = m.M
	d = bY
	goto aa
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G11
	b0 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[259])))
	if aT != bZ {
		goto ad
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa&1 == 0 {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 1
	h = l
	goto h
ad:
	b6 = m.G12
	if aT != b6 {
		goto af
	}
	ci = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_add(ci, float64(1)))
	a = m.M
	n = b7
	goto c
ae:
	aV = aa & 2
	aW = int32(uint32(aa) >> 3)
	if aW == 1 {
		goto O
	}
	if aW != 2 {
		goto ag
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	br = cg<<30 | ch
	if aV != 0 {
		goto ah
	}
	bs = br
ai:
	b1 = m.Env.PyLong_FromLongLong(m, bs+1)
	a = m.M
	n = b1
	goto c
ag:
	b2 = m.G11
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = b5
	goto c
ah:
	bs = 0 - br
	goto ai
af:
	b8 = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = b8
	goto c
P:
	ba = 0 - a9
	goto Q
N:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if be == 0 {
		goto M
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		F = 175
		G = 0
		H = c
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		bk = af
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bj + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = cd
aj:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bk
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bl {
		bm = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = ce
ak:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = D
	goto g
}
func Fn11079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, L, aV, s, N, A, O, B, P, aW, aX, C, Q, D, R int32
	var t, aY, aZ, a0, a1, a2, S, E, F, T, a3, U, V, G, n, o int32
	var a4, a5, a6, a7, W, a8, c, d, X, Y, a9, ba, bb, bc, Z, H int32
	var aa, k, l, ab, bd, be, ac, I, bf, ad, ae, bg, bh, bi, bj, bk int32
	var bl, bm, bn, af, ag, bo, e, h, ah, ai, aj, ak, al, am, bp, bq int32
	var f, an, J, ao, ap, aq, ar, as, at, br, au, av, u, K, aw, g int32
	var ax, ay, p, az, aA, aB, aC, aD, aE, aF, aG, aH, j, aI, i, v int32
	var aJ, aK, w, aL, aM, q, x, bs, bt, bu, y, aN, aO, z, aP, aQ int32
	var aR, r int32
	var bv, bw, bx, aS, aT int64
	var by, bz float64
	_, _ = a0, bu
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 15837
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 26280
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+98397, b)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn10864(m, aR+15827, 181, aR+1359)
	a = m.M
	r = 0
g:
	m.G0 = b + 80
	return r
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 15837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bs = m.G26
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+98397, b+32)
	a = m.M
	goto e
A:
	q = n + 2
	goto c
B:
	q = n + 3
	goto c
h:
	a8 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[262])))
	if d == X {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G11
	if Y != a9 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = ba & 1
o:
	if H == 0 {
		goto E
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		i = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	i = c
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = i
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = i
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = i
	goto g
p:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 72 + l2<<2
	T = S
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		q = E
		goto c
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto G
	}
	G = U
F:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = G
	o = b + 72 + G<<2
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a4 == 0 {
		q = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a5 != 0 {
		goto I
	}
	q = n + 1
	goto c
x:
	a1 = m.G1
	a2 = Fn11049(m, l3, N, b+56, b+72, l2, s, a1+15837)
	a = m.M
	if a2 < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn11049(m, l3, N, b+56, b+72, l2, s, aW+15837)
	a = m.M
	if aX < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a6 == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a7 == 0 {
		goto B
	}
	W = n + 4
	if W != 2 {
		n = W
		o = o + 16
		goto H
	}
	goto h
a:
	aI = m.G1
	Fn10864(m, aI+15827, j, aI+1359)
	a = m.M
	i = 0
	goto b
E:
	k = 194
	l = m.Env.PyNumber_Invert(m, d)
	a = m.M
	if l == 0 {
		j = k
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G11
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[259])))
	if ab != bd {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&1 == 0 {
		goto O
	}
	bf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bf
d:
	if e == 0 {
		goto q
	}
	h = Fn11080(m, l, e)
	a = m.M
	if h == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto k
	}
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		ap = J
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		j = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
R:
	as = Fn11081(m, f, c)
	a = m.M
	if as < 0 {
		goto S
	}
	if as == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
U:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	u = f
	K = br
V:
	if 1073741823 < K {
		g = u
		goto l
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		g = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p <= 1073741823 {
		goto W
	}
	i = g
	goto b
D:
	bb = m.G12
	if Y == bb {
		by = *(*float64)(unsafe.Add(a, uint32(d)+8))
		H = base.F64_eq(by, float64(0))
		goto o
	}
	bc = m.Env.PyObject_RichCompare(m, d, X, int32(2))
	a = m.M
	Z = Fn11078(m, bc)
	a = m.M
	if Z < 0 {
		j = 192
		goto a
	}
	H = Z
	goto o
X:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		goto Y
	}
	ag = af
Z:
	bo = m.Env.PyLong_FromLong(m, ag+-1)
	a = m.M
	e = bo
	goto d
N:
	bl = m.G12
	if ab != bl {
		goto aa
	}
	bz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bm = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, float64(-1)))
	a = m.M
	e = bm
	goto d
O:
	ad = I & 2
	ae = int32(uint32(I) >> 3)
	if ae == 1 {
		goto X
	}
	if ae != 2 {
		goto ab
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aS = bw<<30 | bx
	if ad != 0 {
		goto ac
	}
	aT = aS
ad:
	bg = m.Env.PyLong_FromLongLong(m, aT+-1)
	a = m.M
	e = bg
	goto d
ab:
	bh = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	e = bk
	goto d
ac:
	aT = 0 - aS
	goto ad
aa:
	bn = m.Env.PyNumber_Subtract(m, d, ac)
	a = m.M
	e = bn
	goto d
Y:
	ag = 0 - af
	goto Z
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	j = k
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if e == 0 {
		j = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		j = k
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		j = k
		goto a
	}
	aH = e
	goto u
S:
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
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = k
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		goto u
	}
	j = k
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(au <= 1073741823) {
		g = c
		goto l
	}
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	u = c
	K = av
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = g
	goto b
}
func Fn12138(m *base.Module) int32 {
	a := m.M
	var ab, b, A, c, q, ac, ad, ae, af, ag, B, r, ah, ai, aj, ak int32
	var al, C, l, am, an, ao, ap, aq, ar, D, n, as, at, au, av, aw int32
	var ax, E, d, ay, az, aA, aB, aC, F, aD, aE, aF, aG, G, g, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, H, e, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, I, f, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var J, s, ba, bb, bc, bd, be, K, o, bf, bg, bh, bi, bj, bk, L int32
	var t, bl, bm, bn, bo, bp, N, i, bq, br, bs, bt, bu, bv, bw, bx int32
	var O, h, by, bz, bA, bB, bC, bD, bE, bF, bG, P, j, bH, bI, bJ int32
	var bK, bL, bM, bN, Q, p, bO, bP, bQ, bR, bS, bT, R, u, bU, bV int32
	var bW, bX, bY, S, v, bZ, b0, b1, b2, b3, T, k, b4, b5, b6, b7 int32
	var b8, b9, ca, U, w, cb, cc, cd, ce, cf, V, W, X, y, Y, z int32
	var Z, aa, x int32
	ab = m.G0
	b = ab - 112
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	q = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	B = Fn12153(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269]))) = B
	if B == 0 {
		goto a
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	C = Fn12153(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	D = Fn12153(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[278])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[279])))
	E = Fn12153(m, b+64, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	G = Fn12153(m, b+60, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	H = Fn12153(m, b+56, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	I = Fn12153(m, b+52, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300]))) = I
	if I == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	J = Fn12153(m, b+48, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[266])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306])))
	K = Fn12153(m, b+44, b+80, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307]))) = K
	if K == 0 {
		goto a
	}
	o = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	L = Fn12153(m, b+40, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[314])))
	N = Fn12153(m, b+36, b+80, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	O = Fn12153(m, b+32, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320]))) = O
	if O == 0 {
		goto a
	}
	h = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	P = Fn12153(m, b+28, b+80, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[327])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[328])))
	Q = Fn12153(m, b+24, b+80, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[332])))
	R = Fn12153(m, b+20, b+80, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[333]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[266])))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[335])))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[336])))
	S = Fn12153(m, b+16, b+80, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[337]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[339])))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[340])))
	T = Fn12153(m, b+12, b+80, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[341]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[345])))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[346])))
	U = Fn12153(m, b+8, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266])))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[349])))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[350])))
	V = Fn12153(m, b+4, b+80, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[351]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		x = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	y = 0
	if X == y {
		aa = y
		goto c
	}
	x = y
b:
	m.G0 = b + 112
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		x = A
		goto b
	}
	z = -1
	Z = Y + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		x = z
		goto b
	}
	aa = z
	goto c
}
