//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p103"
	"unsafe"
)

func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 53898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+104387, b)
	a = m.M
d:
	br = m.G1
	Fn225(m, br+53885, 914, br+2828)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G22
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn236(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn351(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+53898, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 53898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+104387, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G26
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G11
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G11
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G11
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G11
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn244(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn225(m, bo+53885, 919, bo+2828)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G19
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G19
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G19
	g = base.B2i32(j == b0)
	goto a
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 53870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+104387, b)
	a = m.M
d:
	br = m.G1
	Fn225(m, br+53857, 923, br+2828)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G22
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn236(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn351(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+53870, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 53870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+104387, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G26
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G11
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G11
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G11
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G11
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn244(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn225(m, bo+53857, 928, bo+2828)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G19
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G19
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G19
	g = base.B2i32(j == b0)
	goto a
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 36866
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+104387, b)
	a = m.M
d:
	br = m.G1
	Fn225(m, br+36853, 932, br+2828)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G22
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn236(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn351(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+36866, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 36866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+104387, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G26
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G11
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G11
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G11
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G11
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn244(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn225(m, bo+36853, 937, bo+2828)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G19
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G19
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G19
	g = base.B2i32(j == b0)
	goto a
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+104387, b)
	a = m.M
d:
	br = m.G1
	Fn225(m, br+7549, 941, br+2828)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G22
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn236(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn351(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+7562, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 7562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+104387, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G26
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G11
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G11
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G11
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G11
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn244(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn225(m, bo+7549, 946, bo+2828)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G19
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G19
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G19
	g = base.B2i32(j == b0)
	goto a
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, P, aW, A, B, Q, C, aX, aY, R, aZ, S, a0, T, D int32
	var a1, s, a2, a3, a4, t, U, V, E, W, a5, X, a6, Y, F, i int32
	var G, Z, aa, a7, j, ab, a8, a9, c, ac, ad, ae, af, ba, ag, bb int32
	var ah, bc, u, bd, be, bf, v, ai, aj, ak, bg, g, w, al, am, bh int32
	var H, bi, o, an, ao, bj, bk, bl, ap, d, bm, aq, bn, ar, bo, bp int32
	var e, I, as, bq, br, J, K, at, au, av, aw, p, ax, n, ay, az int32
	var f, aA, aB, aC, aD, bs, aE, bt, aF, bu, bv, q, x, aG, aH, aI int32
	var L, aJ, N, O, aK, aL, aM, aN, aO, k, l, aP, aQ, h, y, aR int32
	var aS, z, aT, aU, r int32
	var bw int64
	_, _ = a4, bf
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 33645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104387, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ak = m.G1
	Fn225(m, ak+33632, 1140, ak+2828)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		r = h
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = h
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto e
c:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		h = l
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
a:
	aO = m.G1
	Fn225(m, aO+33632, 1145, aO+2828)
	a = m.M
	k = g
	l = 0
	goto c
z:
	if 1073741823 < x {
		goto a
	}
	aN = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	if 1073741823 < O {
		goto o
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	aL = m.G1
	Fn225(m, aL+33632, aJ, aL+2828)
	a = m.M
	aM = 0
	if L != 0 {
		k = L
		l = aM
		goto c
	}
	h = aM
	goto b
A:
	L = 0
	aJ = 1144
	N = i
	O = aa
	goto n
f:
	aI = m.G1
	Fn225(m, aI+33632, 1144, aI+2828)
	a = m.M
	h = 0
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto B
	}
	if 1073741823 < w {
		goto q
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	am = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
r:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[13])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ar == 0 {
		goto D
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	e = bo
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto F
	}
	L = g
	aJ = 1145
	N = d
	O = I
	goto n
G:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = bg
	goto p
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		aa = G
		goto H
	}
	Z = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = Z
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[10])))
	if j == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
I:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto G
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = bc
	goto p
l:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a5 = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < X {
		goto K
	}
	a6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a6))) = X + 1
K:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	F = Y
	goto j
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	C = 0
	aX = m.G1
	aY = Fn351(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+33645, C)
	a = m.M
	if aY < C {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	aZ = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < S {
		goto M
	}
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + 1
M:
	T = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	D = T
L:
	if l2 != 0 {
		F = D
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 != 0 {
		F = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 33645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104795
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+104387, b+32)
	a = m.M
	goto g
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto m
B:
	if 1073741823 < w {
		goto f
	}
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto O
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ao, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ap = Fn244(m, H)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto r
D:
	bp = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	e = bp
	goto E
F:
	if 1073741823 < I {
		goto u
	}
	as = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G22
	if bq == br {
		goto P
	}
	p = e
	ax = b + 60
	n = 0
	ay = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	az = 0
	f = Fn236(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto a
	}
	bs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aF == 0 {
		goto R
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	q = bu
S:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto z
	}
	if 1073741823 < x {
		k = g
		l = q
		goto c
	}
	aG = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		k = g
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	l = q
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = J
	ax = b + 56
	n = K
	ay = 2
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	q = bv
	goto S
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, T, a9, r, U, B, V, C, W, D, ba, bb, E, X, F int32
	var Y, s, bc, bd, be, G, bf, bg, Z, H, I, aa, bh, ab, ac, J int32
	var i, j, bi, bj, bk, bl, ad, bm, ae, bn, af, K, bo, ag, bp, bq int32
	var c, ah, ai, L, br, aj, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, t, ak, al, bD, bE, g, N, am, an, ao, ap, bF, O, bG, k int32
	var aq, ar, bH, bI, bJ, as, f, P, bK, bL, l, bM, bN, Q, R, at int32
	var au, av, aw, n, ax, ay, bO, az, o, u, aA, aB, aC, aD, aE, aF int32
	var p, aG, aH, aI, aJ, aK, aL, aM, S, aN, aO, aP, aQ, aR, d, e int32
	var h, v, aS, aT, aU, aV, aW, aX, aY, w, aZ, a0, x, a1, a2, q int32
	var y, bP, bQ, bR, z, a3, a4, A, a5, a6, a7 int32
	var bS int64
	_, _ = be, bR
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bS = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 35707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a7 = m.G1
	Fn225(m, a7+35694, 1433, a7+2828)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 35707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+104387, b+32)
	a = m.M
	goto c
C:
	q = i + 2
	goto b
D:
	q = i + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	K = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == ae {
		goto E
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, K, af)
	a = m.M
	c = bp
F:
	ah = 1439
	ai = 0
	if c != 0 {
		goto G
	}
	d = ai
	e = 0
	h = ah
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn225(m, aW+35694, h, aW+2828)
	a = m.M
	if e == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
o:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto H
	}
	H = l2
	I = b + 80 + l2<<2
	aa = Z
I:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		q = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto I
	}
	J = ab
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
J:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if bi == 0 {
		q = i
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bj != 0 {
		goto K
	}
	q = i + 1
	goto b
z:
	G = 0
	bf = m.G1
	bg = Fn351(m, l3, U, b+64, G, b+80, l2, r, bf+35707, G)
	a = m.M
	if bg < G {
		goto c
	}
	goto o
m:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	ba = m.G1
	bb = Fn351(m, l3, U, b+64, D, b+80, l2, r, ba+35707, D)
	a = m.M
	if bb < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
K:
	bk = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bl == 0 {
		goto D
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto J
	}
	goto f
E:
	bq = m.Env.PyObject_GetAttr(m, K, af)
	a = m.M
	c = bq
	goto F
G:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G25
	if L != br {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	g = Fn435(m, b+92, bE)
	a = m.M
	if g != 0 {
		goto S
	}
	d = ai
	e = 0
	h = ah
	goto a
q:
	d = 0
	e = g
	h = 1440
	goto a
r:
	d = 0
	e = aQ
	h = aR
	goto a
s:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto r
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto U
	}
	aK = m.G1
	Fn225(m, aK+35694, 1439, aK+2828)
	a = m.M
	goto g
P:
	bs = m.G24
	if L != bs {
		goto V
	}
	bt = m.G24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = bv
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t == 0 {
		goto T
	}
	goto R
V:
	bw = m.G23
	if L == bw {
		bx = m.G23
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = bz
		goto t
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19])))
	bC = m.Env.PyObject_Format(m, c, bB)
	a = m.M
	t = bC
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[20])))
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bF, O, bG)
	a = m.M
	if k == ao {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		f = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	f = k
v:
	P = 1440
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[21])))
	l = m.Env.PyUnicode_Concat(m, g, bL)
	a = m.M
	if l == 0 {
		d = f
		e = g
		h = P
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G22
	if bM == bN {
		goto X
	}
	n = f
	ax = b + 68
	ay = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	az = 0
	o = Fn236(m, n, ax, ay, az)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if o == 0 {
		aQ = g
		aR = P
		goto r
	}
	p = 0
	Fn273(m, o, p, p, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		d = p
		e = g
		h = P
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	aI = 1440
	if aH == 0 {
		aN = o
		aO = g
		aP = aI
		goto s
	}
	d = p
	e = g
	h = aI
	goto a
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto Z
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ar, bI)
	a = m.M
	if bJ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	as = Fn244(m, O)
	a = m.M
	if as == 0 {
		goto q
	}
	f = as
	goto v
X:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	n = R
	ax = b + 64
	ay = 2
	goto Y
U:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1439
	S = 0
	if aL != 0 {
		d = S
		e = S
		h = aM
		goto a
	}
	aN = c
	aO = S
	aP = aM
	goto s
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 97097
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 104795
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+104387, b+48)
	a = m.M
a:
	aY = m.G1
	Fn886(m, aY+97079, 1684, aY+2447)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn886(m, aV+97079, 1685, aV+2447)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn886(m, aH+97079, 1685, aH+2447)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn886(m, aC+97079, 1685, aC+2447)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G22
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn895(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G32
	if aj == bk {
		goto J
	}
	bl = m.G37
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn899(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn978(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+97097)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 97097
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+104387, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn1027(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 21106
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+41674, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn1032(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+104471, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 21106
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+41674, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn886(m, aQ+97079, 1686, aQ+2447)
	a = m.M
	r = 0
	goto p
}
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aZ, b, a0, z, A, J, a1, a2, i, t, a3, a4, a5, u, K int32
	var d, L, a6, B, a7, k, N, v, a8, a9, ba, O, P, Q, bb, bc int32
	var bd, R, f, S, T, be, bf, U, l, V, W, bg, bh, C, D, X int32
	var Y, Z, aa, n, ab, j, ac, bi, bj, c, ad, ae, af, ag, ah, ai int32
	var aj, bk, bl, ak, bm, E, al, am, F, bn, bo, bp, bq, an, br, bs int32
	var bt, G, ao, ap, H, o, aq, ar, e, as, at, bu, au, p, bv, bw int32
	var av, aw, ax, ay, az, aA, bx, aB, by, bz, bA, aC, w, q, aD, aE int32
	var aF, aG, aH, h, aI, bB, bC, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var r, aR, aS, aT, aU, aV, g, y, aW, aX, aY, s int32
	var bD int64
	_, _, _, _, _ = a5, ba, bq, bt, bA
	I = 0
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	if l3 == I {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 95270
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 104795
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+104387, b+48)
	a = m.M
a:
	aY = m.G1
	Fn886(m, aY+95252, 1689, aY+2447)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		s = g
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = g
	goto e
f:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aV = m.G1
	Fn886(m, aV+95252, 1690, aV+2447)
	a = m.M
	g = 0
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bC, b+112, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if x == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		r = aN
		goto p
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	r = aP
p:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		g = r
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if q == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aH = m.G1
	Fn886(m, aH+95252, 1690, aH+2447)
	a = m.M
	g = 0
	goto b
d:
	aC = m.G1
	Fn886(m, aC+95252, 1690, aC+2447)
	a = m.M
	g = 0
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
G:
	T = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	U = 0
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483646), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if l == 0 {
		w = f
		q = U
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G22
	if bg == bh {
		goto H
	}
	n = f
	ab = b + 116
	j = 0
	ac = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	c = Fn895(m, n, ab, ac)
	a = m.M
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if c == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G32
	if aj == bk {
		goto J
	}
	bl = m.G37
	if aj != bl {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 1 {
		F = ak
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al <= 1073741823 {
		ap = al
		H = E
		goto w
	}
	o = E
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		ax = o
		ay = c
		goto y
	}
	h = o
	goto c
L:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto M
	}
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Q, bc)
	a = m.M
	if bd == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	R = Fn899(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto h
N:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	L = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a6, B, a7)
	a = m.M
	if k == 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto h
k:
	if l2 != 1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	d = u
	goto j
l:
	a1 = m.G1
	a2 = Fn978(m, l3, l1+l2<<2, b+112, b+108, l2, z, a1+95270)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 < 0 {
		goto N
	}
	if l2 != 0 {
		d = i
		goto j
	}
	if i != 0 {
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t + 95270
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+104387, b+80)
	a = m.M
	goto a
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto l
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto z
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	n = C
	ab = b + 112
	j = D
	ac = 3
	goto I
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bx = Fn1027(m)
	a = m.M
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 21106
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aB+41674, b+32)
	a = m.M
	goto d
y:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = ax
	goto c
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	p = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if p == 0 {
		goto S
	}
	bv = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bw = Fn1032(m, bv, 1)
	a = m.M
	if bw < 0 {
		w = p
		q = e
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		h = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		h = p
		goto c
	}
	ax = p
	ay = e
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	o = H
	goto x
T:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ao {
		o = G
		goto x
	}
	ap = ao
	H = G
	goto w
v:
	if F < 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	bn = m.G1
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+104471, b)
	a = m.M
	goto f
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 1 {
		goto T
	}
	F = am
	goto v
U:
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 21106
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, an+41674, b+16)
	a = m.M
	goto f
F:
	aQ = m.G1
	Fn886(m, aQ+95252, 1691, aQ+2447)
	a = m.M
	r = 0
	goto p
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bh, b, bi, K, L, X, bj, bk, l, D, bl, bm, bn, E, Y int32
	var f, bo, g, Z, N, aa, t, d, ab, c, ac, ad, bp, bq, ae, br int32
	var bs, bt, bu, O, af, ag, bv, ah, bw, ai, bx, by, n, aj, ak, al int32
	var am, an, ao, bz, P, bA, x, ap, aq, bB, bC, bD, ar, e, bE, as int32
	var bF, at, bG, bH, o, au, av, bI, bJ, Q, R, aw, ax, ay, az, u int32
	var p, aA, aB, bK, q, aC, F, aD, aE, aF, aG, aH, aI, aJ, aK, S int32
	var aL, aM, aN, aO, aP, bL, G, aQ, aR, aS, aT, aU, aV, H, T, U int32
	var aW, h, v, i, j, w, y, k, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, V, z, A, B, a8, a9, r, s, ba, bb, I, bc, bd int32
	var be, bf, J, bM, bN, bO, bg, C int32
	var bP int64
	_, _, _ = bn, bu, bO
	W = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	bi = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	if l3 == W {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 72446
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 104795
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, J+104387, b+16)
	a = m.M
a:
	bg = m.G1
	Fn1782(m, bg+72391, 174, bg+798)
	a = m.M
	C = 0
b:
	m.G0 = b + 96
	return C
E:
	if l == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
d:
	bo = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[32])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
F:
	N = 0
	aa = N
	t = N
	d = N
	ab = 1
G:
	c = *(*int32)(unsafe.Add(a, uint32(g+16+aa<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G25
	if ad == bp {
		goto q
	}
	bq = m.G5
	if c == bq {
		goto q
	}
	ae = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, ae+21069, b)
	a = m.M
	O = 0
	h = c
	v = t
	i = O
	j = O
	w = d
	y = 175
	k = O
c:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if h == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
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
	Fn1782(m, a7+72391, y, a7+798)
	a = m.M
	V = 0
	if v == V {
		r = V
		s = w
		goto i
	}
	z = V
	A = v
	B = w
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		r = z
		s = B
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		r = z
		s = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = z
	s = B
i:
	if s == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		C = r
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		C = r
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		C = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = r
	goto b
o:
	if l2 != 1 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	f = E
	goto d
p:
	bj = m.G1
	bk = Fn1884(m, l3, l1+l2<<2, b+80, b+76, l2, K, bj+72446)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk < 0 {
		goto E
	}
	if l2 != 0 {
		f = l
		goto d
	}
	if l != 0 {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 72446
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+104387, b+48)
	a = m.M
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
k:
	aW = 0
	h = T
	v = c
	i = aW
	j = ak
	w = d
	y = U
	k = aW
	goto c
t:
	T = 0
	U = 177
	goto k
K:
	H = 0
	h = H
	v = c
	i = H
	j = H
	w = F
	y = 178
	k = H
	goto c
L:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		z = aT
		A = c
		B = G
		goto s
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	z = aV
	A = c
	B = G
	goto s
q:
	if t == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bv = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[33])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ai == 0 {
		goto M
	}
	bx = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	n = bx
N:
	aj = 176
	ak = 0
	if n != 0 {
		goto O
	}
	T = 0
	U = aj
	goto k
M:
	by = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	n = by
	goto N
O:
	al = m.Env.PyObject_HasAttrWithError(m, n, c)
	a = m.M
	if al == -1 {
		T = n
		U = aj
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if al == 0 {
		G = d
		goto w
	}
	ao = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[35])))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, P, bA)
	a = m.M
	if x == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		e = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
	e = x
x:
	bE = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[36])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if at == 0 {
		goto Q
	}
	bG = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	o = bG
R:
	au = 177
	if o != 0 {
		goto S
	}
	av = 0
	h = av
	v = c
	i = e
	j = ak
	w = d
	y = au
	k = av
	goto c
w:
	aQ = 1
	if ab&aQ != 0 {
		aa = aQ
		t = c
		d = G
		ab = 0
		goto G
	}
	goto L
P:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto T
	}
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aq, bC)
	a = m.M
	if bD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ar = Fn1785(m, P)
	a = m.M
	if ar == 0 {
		goto t
	}
	e = ar
	goto x
Q:
	bH = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	o = bH
	goto R
S:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G22
	if bI == bJ {
		goto U
	}
	u = e
	p = 0
	aA = -2147483647
	aB = b + 84
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	bK = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[37])))
	if q == 0 {
		aL = u
		aM = p
		aN = o
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
X:
	F = m.Env.PyObject_Vectorcall(m, u, aB, aA, q)
	a = m.M
	if p == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if F != 0 {
		goto Y
	}
	S = 0
	aL = S
	aM = S
	aN = S
W:
	h = 0
	v = c
	i = aL
	j = aM
	w = d
	y = au
	k = aN
	goto c
U:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	u = Q
	p = R
	aA = 2
	aB = b + 80
	goto V
Y:
	if d == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bL = m.Env.PyObject_SetAttr(m, f, c, F)
	a = m.M
	if bL == -1 {
		goto K
	}
	G = F
	goto w
}
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, ai, bi, C, aj, U, ak, V, al, bj, bk, W, am, X, an int32
	var D, bl, bm, bn, bo, bp, ao, Y, Z, ap, bq, aq, ar, aa, n, o int32
	var br, bs, bt, bu, as, ab, p, at, bv, bw, au, bx, by, bz, d, av int32
	var bA, bB, aw, ax, ay, az, aA, E, aB, bC, aC, bD, F, ac, G, H int32
	var aD, I, c, s, g, e, bE, bF, aE, bG, ad, aF, ae, aG, aH, af int32
	var ag, aI, aJ, bH, bI, bJ, aK, aL, aM, bK, bL, aN, bM, bN, bO, ah int32
	var J, f, aO, aP, bP, aQ, bQ, aR, bR, bS, h, aS, bT, bU, aT, bV int32
	var bW, bX, i, bY, aU, aV, aW, aX, aY, t, K, L, N, O, aZ, a0 int32
	var u, v, w, x, a1, a2, j, k, l, a3, a4, q, r, a5, y, z int32
	var a6, a7, P, a8, a9, Q, ba, bb, A, R, bZ, b0, b1, S, bc, bd int32
	var T, be, bf, bg, B int32
	var b2 int64
	_, _ = bn, b1
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	b2 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto p
	}
	aj = l1 + l2<<2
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 14183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 21106
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, D+104387, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	bg = m.G1
	Fn2460(m, bg+14134, 2914, bg+2690)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 14183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21106
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, R+104387, b+32)
	a = m.M
	goto c
C:
	A = n + 2
	goto a
D:
	A = n + 3
	goto a
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = m.G10
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	if at == bv {
		goto E
	}
	bx = m.G38
	if at != bx {
		goto F
	}
E:
	by = Fn2446(m, p, au)
	a = m.M
	d = by
G:
	if d != 0 {
		goto H
	}
	q = 0
	r = 2916
b:
	a5 = m.G1
	Fn2460(m, a5+14134, r, a5+2690)
	a = m.M
	y = q
	z = 0
I:
	if y == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		B = z
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		B = z
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bb
	if bb != 0 {
		B = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = z
	goto e
r:
	ao = (2 - l2) & 3
	if ao == 0 {
		aa = l2
		goto J
	}
	Y = l2
	Z = b + 72 + l2<<2
	ap = ao
K:
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bq == 0 {
		A = Y
		goto a
	}
	aq = Y + 1
	ar = ap + -1
	if ar != 0 {
		Y = aq
		Z = Z + 4
		ap = ar
		goto K
	}
	aa = aq
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = aa
	o = b + 72 + aa<<2
L:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br == 0 {
		A = n
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bs != 0 {
		goto M
	}
	A = n + 1
	goto a
z:
	bo = m.G1
	bp = Fn2662(m, l3, aj, b+56, b+72, l2, C, bo+14183)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bj = m.G1
	bk = Fn2662(m, l3, aj, b+56, b+72, l2, C, bj+14183)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
A:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto q
M:
	bt = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bt == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bu == 0 {
		goto D
	}
	as = n + 4
	if as != 2 {
		n = as
		o = o + 16
		goto L
	}
	goto f
F:
	bz = m.Env.PyObject_GetItem(m, p, au)
	a = m.M
	d = bz
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G37
	if av == bA {
		goto R
	}
	bB = m.G32
	if av != bB {
		goto S
	}
R:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto T
	}
	I = 0
	c = d
	s = 0
k:
	g = I
	e = 0
l:
	if s != 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G37
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE != bF {
		goto V
	}
	if aE <= g {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bG+g<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aF < 1073741824 {
		aH = aF
		af = ad
		goto s
	}
	ag = ad
t:
	J = g + 1
	f = ag
W:
	if e == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aR == 0 {
		goto X
	}
	bR = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, ab, aQ)
	a = m.M
	h = bR
Y:
	if h != 0 {
		goto Z
	}
	u = 0
	v = f
	w = c
	x = 2917
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		j = u
		k = v
		l = x
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		j = u
		k = v
		l = x
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = u
	k = v
	l = x
n:
	if j == 0 {
		q = k
		r = l
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		q = k
		r = l
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		q = k
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
	r = l
	goto b
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if N == 0 {
		j = K
		k = L
		l = O
		goto n
	}
	u = K
	v = L
	w = N
	x = O
	goto u
w:
	if 1073741823 < ac {
		I = F
		c = G
		s = H
		goto k
	}
	aD = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		I = F
		c = G
		s = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = F
	c = G
	s = H
	goto k
S:
	az = 2916
	aA = 0
	E = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if E != 0 {
		goto aa
	}
	aB = 0
	t = d
	K = aA
	L = aB
	N = aB
	O = az
	goto o
T:
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 0
	F = ay
	ac = ax
	G = d
	H = ay
	goto w
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if aC == 0 {
		t = d
		K = aA
		L = 0
		N = E
		O = az
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	F = -1
	ac = bD
	G = E
	H = aC
	goto w
ab:
	t = h
	K = aY
	L = f
	N = c
	O = 2917
	goto o
g:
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
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = m.G10
	bL = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[42])))
	if aM == bK {
		goto ac
	}
	bM = m.G38
	if aM != bM {
		goto ad
	}
ac:
	bN = Fn2446(m, p, aN)
	a = m.M
	ah = bN
ae:
	if ah == 0 {
		goto af
	}
	y = e
	z = ah
	goto I
U:
	aI = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aI != 0 {
		J = g
		f = aI
		goto W
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto g
	}
	bH = m.G27
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn2484(m, aJ, bI)
	a = m.M
	if bJ != 0 {
		goto ag
	}
	u = 0
	v = e
	w = c
	x = 2916
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
	ag = af
	goto t
V:
	if aE <= g {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16+g<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		ag = ae
		goto t
	}
	aH = aG
	af = ae
	goto s
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ad:
	bO = m.Env.PyObject_GetItem(m, p, aN)
	a = m.M
	ah = bO
	goto ae
af:
	q = e
	r = 2918
	goto b
X:
	bS = m.Env.PyObject_GetAttr(m, ab, aQ)
	a = m.M
	h = bS
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G10
	bU = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[43])))
	if aS == bT {
		goto ah
	}
	bV = m.G38
	if aS != bV {
		goto ai
	}
ah:
	bW = Fn2446(m, f, aT)
	a = m.M
	i = bW
aj:
	if i != 0 {
		goto ak
	}
	aY = 0
al:
	goto ab
ai:
	bX = m.Env.PyObject_GetItem(m, f, aT)
	a = m.M
	i = bX
	goto aj
ak:
	bY = m.Env.PyObject_SetItem(m, h, i, f)
	a = m.M
	if bY < 0 {
		aY = i
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		g = J
		e = f
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		g = J
		e = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = J
	e = f
	goto l
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, a6, H, I, Y, a7, a8, o, y, a9, ba, bb, z, Z int32
	var J, K, bc, bd, be, bf, aa, bg, ab, bh, A, bi, bj, bk, ac, ad int32
	var f, ae, L, bl, bm, af, B, c, ag, p, bn, N, q, bo, ah, O int32
	var ai, P, aj, bp, u, j, k, ak, bq, Q, br, v, al, am, bs, bt int32
	var bu, an, R, S, l, bv, ao, bw, ap, bx, by, e, aq, ar, as, at int32
	var au, av, aw, bz, bA, bB, bC, d, ax, ay, bD, az, bE, aA, bF, bG int32
	var r, aB, aC, aD, C, T, aE, aF, aG, aH, aI, aJ, w, aK, bH, bI int32
	var bJ, bK, aL, aM, s, aN, aO, U, aP, aQ, V, aR, aS, D, aT, aU int32
	var g, n, E, aV, aW, F, aX, aY, aZ, W, h, i, a0, a1, t, G int32
	var a2, a3, a4, x int32
	var bL int64
	_, _ = bb, bk
	X = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	a6 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == X {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 44969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104795
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, A+104387, b)
	a = m.M
c:
	a4 = m.G1
	Fn3507(m, a4+44933, 50, a4+1196)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		x = t
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		x = t
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		t = i
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		t = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = i
	goto f
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if F == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aZ = m.G1
	Fn3507(m, aZ+44933, n, aZ+1196)
	a = m.M
	W = 0
	if g == W {
		t = W
		goto f
	}
	h = g
	i = W
	goto b
d:
	Fn3489(m, w)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3489(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bI = m.G51
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn3590(m, p, bJ)
	a = m.M
	if bK != 0 {
		goto B
	}
	Fn3591(m, p, j, u, k)
	a = m.M
	g = c
	n = 59
	goto a
o:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[45])))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto C
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	e = bx
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e == 0 {
		w = l
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == as {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto q
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	d = bz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto E
	}
	w = 0
	goto d
F:
	g = f
	n = 57
	goto a
s:
	if ag == 0 {
		goto G
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)+92))
	N = bn
H:
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == 0 {
		goto I
	}
	bo = m.G5
	if q != bo {
		goto J
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto H
	}
	O = 0
	u = O
	j = O
	k = O
K:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[46])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[47])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if v == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto o
N:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	if f != 0 {
		goto O
	}
	g = K
	n = 56
	goto a
P:
	if o == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[48])))
	be = m.Env.PyObject_GetOptionalAttr(m, J, bd, b+56)
	a = m.M
	if be != 0 {
		goto N
	}
	bf = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
Q:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	bh = m.G5
	c = bh
	ag = ab
	goto s
m:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	J = z
	goto i
n:
	a7 = m.G1
	a8 = Fn3589(m, l3, l1+l2<<2, b+56, b+64, l2, H, a7+44969)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 < 0 {
		goto P
	}
	if l2 != 0 {
		J = o
		goto i
	}
	if o != 0 {
		J = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 44969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+104387, b+32)
	a = m.M
	goto c
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ae = m.G12
	L = base.B2i32(f == ae)
	if f == ae {
		B = L
		goto j
	}
	bl = m.G11
	if f == bl {
		B = L
		goto j
	}
	bm = m.G5
	if f == bm {
		B = L
		goto j
	}
	af = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if af < 0 {
		goto F
	}
	B = af
j:
	c = f
	ag = B
	goto s
G:
	S = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	if S != 0 {
		goto T
	}
	g = c
	n = 63
	goto a
J:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
U:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	bp = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	j = P
	k = bp
	goto K
L:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto t
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu != 0 {
		goto W
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	w = an
	goto d
t:
	R = Fn3509(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if R != 0 {
		l = R
		goto o
	}
	w = 0
	goto d
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = c
	i = S
	goto b
C:
	by = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	e = by
	goto D
q:
	if au == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bA != 0 {
		bB = Fn3510(m, e, c)
		a = m.M
		d = bB
		goto r
	}
X:
	bC = Fn3511(m, e, c)
	a = m.M
	d = bC
	goto r
E:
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
	bD = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aA == 0 {
		goto Y
	}
	bF = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	r = bF
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		w = d
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	if C == T {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		h = c
		i = r
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		h = c
		i = r
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		h = c
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	i = r
	goto b
Y:
	bG = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	r = bG
	goto Z
B:
	aL = m.G1
	Fn3507(m, aL+44933, 59, aL+1196)
	a = m.M
	Fn3592(m, p, b+72, b+76, b+68)
	a = m.M
	aM = m.Env.PyDict_New(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto aa
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn3591(m, p, j, u, k)
	a = m.M
	h = c
	i = aM
	goto b
aa:
	Fn3591(m, p, j, u, k)
	a = m.M
	D = 62
	if s == 0 {
		g = c
		n = D
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		g = c
		n = D
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		g = c
		n = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = c
	n = D
	goto a
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, d, b, bK, bL, am, bM, bN, bO, r, an, ao, bP, bQ, e, ap int32
	var aq, ar, bR, bS, as, at, au, H, bT, av, bU, I, J, K, V, aw int32
	var ax, ay, az, aA, aB, bV, bW, A, s, h, t, i, bX, bY, aC, bZ int32
	var W, aD, X, aE, Y, aF, Z, aG, aH, b0, b1, b2, u, aI, aJ, aK int32
	var aL, aM, aa, c, ab, g, aN, b3, b4, aO, aP, L, aQ, b5, aR, ac int32
	var aS, aT, B, b6, b7, b8, b9, aU, aV, ca, cb, cc, N, aW, ad, aX int32
	var aY, ae, aZ, C, D, a0, a1, f, a2, a3, cd, af, j, E, ce, cf int32
	var a4, a5, a6, a7, a8, F, G, O, a9, ba, P, bb, bc, cg, ch, ag int32
	var bd, ci, be, Q, bf, bg, R, ah, bh, cj, bi, ai, bj, ck, bk, S int32
	var bl, bm, bn, bo, bp, bq, br, cl, bs, bt, cm, cn, co, k, l, aj int32
	var ak, bu, bv, n, o, p, bw, bx, by, bz, v, w, x, y, z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, q, al, cp, bI, T, U int32
	_, _, _ = b9, cc, co
	bJ = m.G0
	d = bJ - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bK {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		U = 0
	}
h:
	m.G0 = d + 48
	return U
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3655(m, l0)
	a = m.M
	U = T
	goto h
a:
	al = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == al {
		T = al
		goto d
	}
	bI = m.G1
	Fn3756(m)
	a = m.M
	Fn3641(m, bI+81346, q, bI+1694)
	a = m.M
	T = al
	goto d
i:
	if w == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if z == 0 {
		q = v
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		q = v
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		q = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = v
	goto a
q:
	v = bw
	w = bx
	x = by
	y = bz
	z = 0
	goto i
b:
	bw = n
	bx = o
	by = p
	bz = 0
	goto q
c:
	aj = 77
	ak = 0
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		n = aj
		o = l
		p = ak
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		n = aj
		o = l
		p = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = aj
	o = l
	p = ak
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G32
	if aN == b3 {
		goto J
	}
	b4 = m.G37
	if aN != b4 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 2 {
		B = aO
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		aR = aP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = b5
L:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aS <= 1073741823 {
		aY = L
		ae = ac
		aZ = aS
		goto t
	}
	C = L
	D = ac
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		F = C
		G = D
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		a6 = c
		a7 = C
		a8 = D
		goto v
	}
	F = C
	G = D
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if P == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = m.G5
	if cg != ch {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		be = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = ci
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	U = be
	goto h
f:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		T = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	T = aM
	goto d
O:
	aG = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aG != 0 {
		aa = A
		c = aG
		ab = s
		g = h
		goto r
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		u = h
		goto f
	}
	b0 = m.G27
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = Fn3667(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto P
	}
	n = 77
	o = h
	p = 0
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G37
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bX != bY {
		goto Q
	}
	if aC <= t {
		u = i
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bZ+t<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if aD < 1073741824 {
		Y = W
		aF = aD
		goto y
	}
	Z = W
z:
	aa = t + 1
	c = Z
	ab = 0
	g = i
	goto r
g:
	if s != 0 {
		goto O
	}
	t = A
	i = h
	goto x
A:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = bW
	s = bV
	h = aB
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if l2 != 0 {
		aB = az
		goto A
	}
	n = 81
	o = az
	p = aA
	goto b
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if l2 != 0 {
		aB = ax
		goto A
	}
	n = 79
	o = ax
	p = ay
	goto b
G:
	bL = m.G5
	if l2 == bL {
		goto R
	}
	am = 75
	if l2 == 0 {
		q = am
		goto a
	}
	bM = m.G1
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+29677)
	a = m.M
	q = am
	goto a
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
S:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ao
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	e = m.Env.PyObject_VectorcallMethod(m, bQ, d+40, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto B
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if e == 0 {
		q = 77
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G37
	if ar == bR {
		goto T
	}
	bS = m.G32
	if ar != bS {
		goto U
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto V
	}
	t = 0
	i = e
	goto x
C:
	if 1073741823 < V {
		A = I
		s = J
		h = K
		goto g
	}
	aw = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		A = I
		s = J
		h = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = I
	s = J
	h = K
	goto g
U:
	H = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if H != 0 {
		goto W
	}
	k = e
	l = 0
	goto c
V:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 0
	I = au
	J = au
	K = e
	V = at
	goto C
W:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av == 0 {
		k = e
		l = H
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	I = -1
	J = av
	K = H
	V = bU
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	Z = Y
	goto z
Q:
	if aC <= t {
		u = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+t<<2+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		Z = X
		goto z
	}
	Y = X
	aF = aE
	goto y
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = h
	goto f
D:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bq = 77
	br = 0
	cl = Fn3755(m)
	a = m.M
	if cl != 0 {
		bw = bq
		bx = g
		by = j
		bz = br
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bs = m.G1
	if j != 0 {
		goto X
	}
	bt = 21106
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bs + bt
	cm = m.G26
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bs+41674, d+32)
	a = m.M
	v = bq
	w = g
	x = j
	y = br
	z = 0
	goto i
v:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	F = a7
	G = a8
	goto e
K:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		k = c
		l = g
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j != 0 {
		goto Z
	}
	bn = 0
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	C = aY
	D = ae
	goto u
aa:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		C = N
		D = ad
		goto u
	}
	aY = N
	ae = ad
	aZ = aX
	goto t
s:
	if B < 3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	b6 = m.G1
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+104471, d)
	a = m.M
	k = c
	l = g
	goto c
J:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT == 2 {
		goto aa
	}
	B = aT
	goto s
ac:
	if B < 0 {
		k = c
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	aU = m.G1
	if B != 0 {
		goto ad
	}
	aV = 21106
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU + aV
	ca = m.G26
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aU+41674, d+16)
	a = m.M
	k = c
	l = g
	goto c
ad:
	aV = 104795
	goto ae
Z:
	E = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		bn = 1
		goto D
	}
	ce = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = Fn3754(m, ce)
	a = m.M
	if !(0 <= cf) {
		v = 77
		w = g
		x = j
		y = E
		z = f
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		F = j
		G = E
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		F = j
		G = E
		goto e
	}
	a6 = f
	a7 = j
	a8 = E
	goto v
M:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R == 0 {
		n = 81
		o = g
		p = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		bi = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bi = cj
af:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bi
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		bk = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = ck
ag:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	U = R
	goto h
X:
	bt = 104795
	goto Y
}
func Fn4950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a7, b, H, a8, a9, ba, T, bb, p, U, bc, bd, c, u, V, W int32
	var X, be, bf, v, w, Y, Z, I, J, aa, ab, z, h, A, i, ac int32
	var f, ad, ae, af, ag, bg, bh, bi, bj, ah, ai, aj, ak, B, bk, bl int32
	var e, bm, al, bn, am, bo, bp, d, K, L, an, N, bq, ao, ap, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, C, bC, O, D, aq, g int32
	var ar, bD, bE, bF, as, q, at, au, bG, bH, P, Q, av, aw, ax, ay int32
	var az, E, r, aA, aB, bI, j, aC, x, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, R, aM, bJ, bK, bL, bM, aN, bN, aO, bO, bP, aP, aQ, k int32
	var l, n, s, F, aR, aS, aT, aU, aV, aW, aX, aY, aZ, o, a0, G int32
	var a1, a2, a3, a4, S, t, a5, a6, y int32
	_ = bL
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	H = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	T = 1
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	p = Fn4877(m, ba, b+20, T, bb, T)
	a = m.M
	if p != 0 {
		goto z
	}
	U = m.G1
	Fn4889(m, U+33837, 1282, U+2245)
	a = m.M
	y = 0
b:
	m.G0 = b + 32
	return y
z:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[51])))
	c = Fn4878(m, p, bd)
	a = m.M
	if c != 0 {
		goto A
	}
	G = p
	a1 = 1282
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	a4 = m.G1
	Fn4889(m, a4+33837, a1, a4+2245)
	a = m.M
	S = 0
	if c == S {
		y = S
		goto b
	}
	t = S
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		y = t
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		y = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = t
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G22
	if be == bf {
		goto D
	}
	z = b + 24
	h = 0
	A = -2147483647
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ac = 0
	f = Fn4887(m, i, z, A, ac)
	a = m.M
	if h == ac {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f != 0 {
		goto E
	}
	o = 1284
a:
	a0 = m.G1
	Fn4889(m, a0+33837, o, a0+2245)
	a = m.M
o:
	t = 0
	goto c
D:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
G:
	I = 2
	J = b + 20
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		z = J
		h = w
		A = I
		i = v
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		z = J
		h = w
		A = I
		i = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = J
	h = w
	A = I
	i = v
	goto e
E:
	bg = m.G12
	if f == bg {
		goto p
	}
	bh = m.G11
	if f == bh {
		goto p
	}
	bi = m.G5
	if f != bi {
		goto H
	}
p:
	bj = m.G12
	ai = base.B2i32(f == bj)
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if ai == 0 {
		goto J
	}
	B = 1285
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	e = Fn4879(m, bl)
	a = m.M
	if e == 0 {
		o = B
		goto a
	}
	bm = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto K
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l1, al)
	a = m.M
	d = bo
L:
	K = 0
	L = 1286
	if d != 0 {
		goto M
	}
	an = 0
	k = an
	l = an
	n = K
	s = e
	F = L
g:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aZ = m.G1
	Fn4889(m, aZ+33837, F, aZ+2245)
	a = m.M
	goto o
H:
	ah = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	G = f
	a1 = 1284
	goto B
N:
	k = q
	l = 0
	n = E
	s = r
	F = 1285
	goto g
J:
	R = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if R != 0 {
		goto O
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 44468
	bJ = m.G14
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, aM+50000, b)
	a = m.M
	o = 1289
	goto a
K:
	bp = m.Env.PyObject_GetAttr(m, l1, al)
	a = m.M
	d = bp
	goto L
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G25
	if N != bq {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto Q
	}
	g = d
k:
	ar = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = Fn4951(m, b+20, bF+54, as<<25>>31+int32(uint32(as)>>2)&7)
	a = m.M
	if q != 0 {
		goto R
	}
	k = 0
	l = g
	n = K
	s = e
	F = L
	goto g
s:
	if 1073741823 < O {
		g = D
		goto k
	}
	aq = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		g = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = D
	goto k
P:
	br = m.G24
	if N != br {
		goto S
	}
	bs = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bu
t:
	if C != 0 {
		goto T
	}
	k = d
	l = 0
	n = K
	s = e
	F = L
	goto g
Q:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	O = ap
	D = d
	goto s
S:
	bv = m.G23
	if N == bv {
		bw = m.G23
		bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
		by = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = by
		goto t
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	bB = m.Env.PyObject_Format(m, d, bA)
	a = m.M
	C = bB
	goto t
T:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bC
	D = C
	goto s
R:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G22
	if bG == bH {
		goto U
	}
	az = b + 12
	E = 0
	r = e
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	aB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	if j == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
W:
	x = m.Env.PyObject_Vectorcall(m, r, az, aA, j)
	a = m.M
	Fn4870(m, E)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if x != 0 {
		goto X
	}
	aJ = m.G1
	Fn4889(m, aJ+33837, 1285, aJ+2245)
	a = m.M
	goto o
U:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	az = b + 8
	E = Q
	r = P
	aA = 2
	goto V
X:
	Fn4949(m, x)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		o = B
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		o = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = B
	goto a
O:
	bM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if aO == 0 {
		goto aa
	}
	bO = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l1, aN, R)
	a = m.M
	aP = bO
ab:
	if 0 <= aP {
		goto ac
	}
	o = 1289
	goto a
aa:
	bP = m.Env.PyObject_SetAttr(m, l1, aN, R)
	a = m.M
	aP = bP
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aQ {
		t = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ + 1
	t = l1
	goto c
}
func Fn5119(m *base.Module, l0 int32) {
	a := m.M
	var ba, bb, bc, bd, be, bf, bg, b, O, P, c, Q, R, d, S, T int32
	var e, U, V, f, W, X, g, Y, Z, h, aa, ab, i, ac, ad, j int32
	var ae, af, k, ag, ah, l, ai, aj, n, ak, al, o, am, an, p, ao int32
	var ap, q, aq, ar, r, as, at, s, au, av, t, aw, ax, u, ay, az int32
	var v, aA, aB, w, aC, aD, x, aE, aF, y, aG, aH, z, aI, aJ, A int32
	var aK, aL, B, aM, aN, C, aO, aP, D, aQ, aR, E, aS, aT, F, aU int32
	var aV, G, aW, aX, H, aY, aZ, I, a0, a1, J, a2, a3, K, a4, a5 int32
	var L, a6, a7, N, a8, a9, bh, bi int32
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+196))
	if bb == 0 {
		goto a
	}
	bc = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bc != 0 {
		goto a
	}
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if bf != bd+2679 {
		goto a
	}
	bg = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bg != 0 {
		goto M
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	m.T0[bi].(func(*base.Module, int32))(m, l0)
	a = m.M
M:
	return
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, a7, b, aa, s, ab, E, ac, F, ad, G, ae, H, a8, a9, I int32
	var af, J, ag, K, ah, t, ba, bb, bc, L, bd, be, ai, aj, N, O int32
	var bf, P, Q, j, k, bg, bh, bi, bj, ak, bk, al, bl, bm, R, bn int32
	var am, bo, bp, d, an, bq, S, br, l, ao, ap, aq, bs, bt, bu, T int32
	var bv, U, n, ar, as, at, au, av, aw, bw, bx, by, bz, ax, bA, bB int32
	var ay, c, az, bC, aA, bD, o, p, aB, aC, V, W, aD, aE, e, i int32
	var u, v, aF, w, aG, aH, aI, aJ, aK, aL, aM, aN, aO, X, Y, aP int32
	var f, g, aQ, aR, aS, aT, h, x, aU, aV, y, aW, aX, z, aY, aZ int32
	var q, A, bE, bF, bG, B, a0, a1, C, a2, a3, D, a4, a5, a6, r int32
	var bH, bI int64
	_, _ = bc, bG
	Z = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aa = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == Z {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+104387, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	a6 = m.G1
	Fn5078(m, a6+87465, 1600, a6+1639)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 87577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, A+104387, b+32)
	a = m.M
	goto b
D:
	q = k + 2
	goto a
E:
	q = k + 3
	goto a
F:
	q = l2 + O
	goto a
e:
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if am == 0 {
		goto G
	}
	bo = m.T0[am].(func(*base.Module, int32, int32) int32)(m, R, al)
	a = m.M
	d = bo
H:
	if d == 0 {
		goto I
	}
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[65])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[66])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if l == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 1073741824 {
		goto K
	}
	if d == l {
		goto k
	}
s:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[67])))
	by = m.Env.PyObject_GetOptionalAttr(m, d, bx, b+64)
	a = m.M
	if by != 0 {
		goto L
	}
	bz = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ax {
		goto M
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ax + 1
M:
	bB = m.G5
	c = bB
N:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if bC == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
O:
	bD = m.G22
	if az == bD {
		goto P
	}
	e = 0
	i = c
	u = b + 68
	v = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aF = 0
	w = Fn5063(m, i, u, v, aF)
	a = m.M
	if e == aF {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if w != 0 {
		goto Q
	}
	X = 1607
	Y = c
u:
	aP = m.G1
	Fn5078(m, aP+87465, X, aP+1639)
	a = m.M
	f = 0
	g = Y
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		h = f
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		h = f
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		h = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		r = h
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		r = h
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto d
w:
	ai = 3
	aj = l2 & ai
	if aj == ai {
		Q = l2
		goto R
	}
	N = b + 80 + l2<<2
	O = 0
S:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf == 0 {
		goto F
	}
	P = O + 1
	if aj^P != 3 {
		N = N + 4
		O = P
		goto S
	}
	Q = l2 + P
R:
	if uint32(l2) < 3 {
		goto e
	}
	j = b + 80 + Q<<2
	k = Q
T:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg == 0 {
		q = k
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bh != 0 {
		goto U
	}
	q = k + 1
	goto a
A:
	L = 0
	bd = m.G1
	be = Fn5203(m, l3, ab, b+64, L, b+80, l2, s, bd+87577, L)
	a = m.M
	if be < L {
		goto b
	}
	goto w
p:
	if l2 != 3 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	a8 = m.G1
	a9 = Fn5203(m, l3, ab, b+64, H, b+80, l2, s, a8+87577, H)
	a = m.M
	if a9 < H {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
U:
	bi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bi == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bj == 0 {
		goto E
	}
	ak = k + 4
	if ak != 3 {
		j = j + 16
		k = ak
		goto T
	}
	goto e
G:
	bp = m.Env.PyObject_GetAttr(m, R, al)
	a = m.M
	d = bp
	goto H
x:
	X = 1603
	Y = 0
	goto u
I:
	aw = m.G1
	Fn5078(m, aw+87465, 1602, aw+1639)
	a = m.M
	h = 0
	goto h
k:
	as = 0
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		g = as
		goto g
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
	g = as
	goto g
y:
	if 1073741823 < U {
		goto z
	}
	ar = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if d != n {
		goto s
	}
	goto k
J:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, aq, bt)
	a = m.M
	if bu == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn5081(m, S)
	a = m.M
	if T == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bv
	n = T
	goto y
K:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	U = ap
	n = l
	goto y
z:
	if d != n {
		goto s
	}
	goto k
L:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay != 0 {
		c = ay
		goto N
	}
	X = 1605
	Y = 0
	goto u
f:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		f = aM
		g = c
		goto g
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	f = aO
	g = c
	goto g
P:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aC + 1
ad:
	V = 3
	W = b + 64
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = p
		i = o
		u = W
		v = V
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		e = p
		i = o
		u = W
		v = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	i = o
	u = W
	v = V
	goto l
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto f
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, G, H, O, I, a2, a3, n, A, a4, a5, a6, B int32
	var P, g, a7, J, Q, a8, a9, d, ba, bb, bc, C, bd, be, bf, R int32
	var S, bg, T, bh, U, bi, bj, l, V, W, D, bk, bl, X, Y, s int32
	var Z, aa, ab, ac, ad, bm, K, bn, t, ae, af, bo, bp, bq, ag, ah int32
	var ai, aj, o, ak, al, am, br, an, bs, ao, bt, bu, p, ap, E, bv int32
	var bw, aq, ar, u, as, at, au, av, aw, c, ax, ay, bx, by, e, az int32
	var aA, bz, bA, bB, bC, aB, aC, q, aD, aE, aF, bD, bE, h, aG, aH int32
	var bF, bG, bH, bI, aI, aJ, aK, aL, bJ, bK, v, aM, aN, aO, w, x int32
	var y, aP, aQ, aR, aS, aT, f, i, aU, L, j, k, aV, aW, r, F int32
	var aX, aY, aZ, z int32
	var bL int64
	_, _ = a6, bf
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	if l3 == N {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 47390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 104795
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+104387, b)
	a = m.M
c:
	aZ = m.G1
	Fn5078(m, aZ+47374, 1827, aZ+1639)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		z = r
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		z = r
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = r
	goto e
b:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		r = k
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		r = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = k
	goto f
a:
	aU = m.G1
	Fn5078(m, aU+47374, i, aU+1639)
	a = m.M
	L = 0
	if f == L {
		r = L
		goto f
	}
	j = f
	k = L
	goto b
l:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	f = aR
	i = aT
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		f = w
		i = y
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		f = w
		i = y
		goto a
	}
	aR = w
	aS = x
	aT = y
	goto l
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
D:
	ay = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	bz = m.G12
	if e == bz {
		goto o
	}
	bA = m.G11
	if e == bA {
		goto o
	}
	bB = m.G5
	if e != bB {
		goto E
	}
o:
	bC = m.G12
	aC = base.B2i32(e == bC)
F:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto G
	}
	if 1073741823 < q {
		goto p
	}
	aD = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
H:
	aF = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if h == 0 {
		goto n
	}
	bF = m.G12
	if h == bF {
		goto r
	}
	bG = m.G11
	if h == bG {
		goto r
	}
	bH = m.G5
	if h != bH {
		goto I
	}
r:
	bI = m.G12
	aJ = base.B2i32(h == bI)
J:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bJ = m.G12
	bK = m.G11
	if aJ != 0 {
		goto K
	}
	v = bJ
L:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM <= 1073741823 {
		goto M
	}
	j = c
	k = v
	goto b
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = aw
	goto d
h:
	ak = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if ak != -1 {
		goto N
	}
	w = d
	x = o
	y = 1833
	goto g
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		f = d
		i = V
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	aj = 1832
	if ai != 0 {
		f = d
		i = aj
		goto a
	}
	aR = d
	aS = l
	aT = aj
	goto l
P:
	ad = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[65])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[71])))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, K, bn)
	a = m.M
	if t == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		o = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	o = t
	goto h
R:
	bg = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[77])))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if U == 0 {
		goto S
	}
	bi = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	l = bi
T:
	V = 1832
	if l == 0 {
		f = d
		i = V
		goto a
	}
	W = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[69])))
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[73])))
	bl = m.Env.PyObject_GetOptionalAttr(m, l, bk, b+56)
	a = m.M
	if bl != 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		s = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	s = D
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		c = s
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		aw = s
		goto t
	}
	c = s
	goto d
V:
	if n == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	a7 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[69])))
	Q = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Q {
		d = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Q + 1
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[69])))
	d = a9
W:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	bc = m.Env.PyObject_IsInstance(m, g, bb)
	a = m.M
	switch bc + 1 {
	case 0:
		f = d
		i = 1831
		goto a
	case 1:
		goto P
	default:
		goto R
	}
j:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	g = B
	goto i
k:
	I = 0
	a2 = m.G1
	a3 = Fn5203(m, l3, l1+l2<<2, b+56, I, b+52, l2, G, a2+47390, I)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < I {
		goto V
	}
	if l2 != 0 {
		g = n
		goto i
	}
	if n != 0 {
		g = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 47390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104795
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, A+104387, b+32)
	a = m.M
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < O {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = O + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto k
S:
	bj = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	l = bj
	goto T
U:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto O
	}
	s = Y
	goto u
Q:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto w
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, af, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	f = d
	i = 1833
	goto a
w:
	ag = Fn5081(m, K)
	a = m.M
	if ag != 0 {
		o = ag
		goto h
	}
	f = d
	i = 1833
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if ak == 0 {
		c = d
		goto d
	}
	br = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ao == 0 {
		goto aa
	}
	bt = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	p = bt
ab:
	if p != 0 {
		goto ac
	}
	f = d
	i = 1834
	goto a
aa:
	bu = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	p = bu
	goto ab
ac:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[69])))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[73])))
	bw = m.Env.PyObject_GetOptionalAttr(m, p, bv, b+56)
	a = m.M
	if bw != 0 {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		u = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
	u = E
y:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		c = u
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = u
		goto d
	}
	aw = u
	goto t
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar != 0 {
		u = ar
		goto y
	}
	w = d
	x = p
	y = 1834
	goto g
A:
	w = c
	x = aO
	y = 1836
	goto g
n:
	aN = m.G1
	Fn5078(m, aN+47374, 1836, aN+1639)
	a = m.M
	j = c
	k = 0
	goto b
E:
	aB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aB < 0 {
		aO = e
		goto A
	}
	aC = aB
	goto F
I:
	aI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aI < 0 {
		aO = h
		goto A
	}
	aJ = aI
	goto J
G:
	if !(q <= 1073741823) {
		j = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		j = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		j = c
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	k = e
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	j = c
	k = v
	goto b
K:
	v = bK
	goto L
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, R, d, S, f, F, T, G, bf, bg, U, bh, H, bi, r int32
	var V, y, bj, bk, bl, W, X, bm, bn, bo, Y, g, bp, bq, I, J int32
	var Z, aa, ab, ac, s, ad, q, ae, c, af, ag, ah, ai, aj, br, bs int32
	var ak, al, z, am, bt, an, K, ao, ap, t, bu, bv, bw, bx, aq, ar int32
	var by, bz, bA, A, as, L, at, au, N, av, u, v, aw, ax, e, ay int32
	var az, bB, O, h, n, bC, bD, aA, aB, aC, aD, aE, i, j, aF, bE int32
	var bF, w, x, aG, aH, P, Q, aI, aJ, B, k, o, C, D, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, bG, aZ, a0 int32
	var bH, bI, bJ, a1, p, a2, a3, a4, a5, a6, a7, a8, a9, l, ba, bb int32
	var bc, bd, E int32
	_, _, _, _ = bl, bx, bA, bJ
	be = m.G0
	b = be - 80
	m.G0 = b
	if l3 == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto n
	}
	if R == 0 {
		goto m
	}
	Fn6066(m, l3)
	a = m.M
n:
	W = m.G1
	Fn5905(m, W+47841, 1170, W+1278)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
a:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		E = l
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = l
	goto f
b:
	l = 0
	goto a
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a9 = m.G1
	Fn5905(m, a9+47841, 1173, a9+1278)
	a = m.M
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if p == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	a6 = m.G1
	Fn5905(m, a6+47841, 1173, a6+1278)
	a = m.M
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bG = Fn5975(m)
	a = m.M
	if bG != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	aZ = m.G1
	if h != 0 {
		goto D
	}
	a0 = 21106
E:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + a0
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, aZ+41674, b+32)
	a = m.M
C:
	if h != 0 {
		p = 0
		goto d
	}
	a1 = m.G1
	Fn5905(m, a1+47841, 1173, a1+1278)
	a = m.M
	goto b
h:
	aV = m.G1
	Fn5905(m, aV+47841, 1173, aV+1278)
	a = m.M
	goto b
F:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		p = e
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		p = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = e
	goto d
G:
	if 1073741823 < G {
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	l = f
	goto a
i:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G22
	if bp == bq {
		goto H
	}
	s = g
	ad = b + 72
	q = 0
	ae = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = Fn5898(m, s, ad, ae)
	a = m.M
	if q == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if c == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G32
	if aj == br {
		goto J
	}
	bs = m.G37
	if aj != bs {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 2 {
		t = ak
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		an = al
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = bt
L:
	K = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao <= 1073741823 {
		au = z
		N = K
		av = ao
		goto v
	}
	u = z
	v = K
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		i = u
		j = v
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aC = u
		aD = c
		aE = v
		goto x
	}
	i = u
	j = v
e:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
M:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G22
	if bE == bF {
		goto N
	}
	B = b + 72
	k = 0
	o = d
	C = -2147483646
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	D = Fn5898(m, o, B, C)
	a = m.M
	if k == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if D != 0 {
		goto O
	}
	aO = m.G1
	Fn5905(m, aO+47841, 1174, aO+1278)
	a = m.M
O:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		l = D
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		l = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = D
	goto a
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	bm = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, X, bn)
	a = m.M
	if bo == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn5908(m, H)
	a = m.M
	if Y == 0 {
		goto h
	}
	g = Y
	goto i
m:
	if l2 != 2 {
		goto R
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
S:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		G = F
		goto T
	}
	T = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	G = T
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&16 == 0 {
		goto G
	}
	U = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if r == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		g = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	g = r
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 21106
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+104387, b+48)
	a = m.M
	goto n
H:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
U:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
V:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto A
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	s = I
	ad = b + 68
	q = J
	ae = 2
	goto I
x:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	i = aC
	j = aE
	goto e
K:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto W
	}
	aW = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
	u = au
	v = N
	goto w
X:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
Y:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= at {
		u = A
		v = L
		goto w
	}
	au = A
	N = L
	av = at
	goto v
u:
	if t < 3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bu = m.G1
	bv = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+104471, b)
	a = m.M
	goto c
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == 2 {
		goto X
	}
	t = ap
	goto u
Z:
	if t < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aq = m.G1
	if t == 1 {
		goto aa
	}
	ar = 21106
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + ar
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, aq+41674, b+16)
	a = m.M
	goto c
aa:
	ar = 104795
	goto ab
W:
	n = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if n == 0 {
		aW = 1
		goto r
	}
	bC = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bD = Fn5976(m, bC, 2)
	a = m.M
	if bD < 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		i = h
		j = n
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		i = h
		j = n
		goto e
	}
	aC = h
	aD = e
	aE = n
	goto x
N:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
ad:
	P = 3
	Q = b + 68
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		B = Q
		k = x
		o = w
		C = P
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		B = Q
		k = x
		o = w
		C = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = Q
	k = x
	o = w
	C = P
	goto k
D:
	a0 = 104795
	goto E
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bB, b, A, bC, i, ae, bD, bE, bF, bG, af, bH, bI, bJ, ag int32
	var bK, bL, ah, bM, ai, aj, ak, H, p, al, bN, bO, I, J, am, an int32
	var bP, B, C, D, K, L, g, ao, ap, bQ, E, bR, aq, ar, as, at int32
	var bS, N, bT, u, au, av, bU, bV, bW, aw, j, bX, bY, O, P, ax int32
	var ay, az, aA, v, r, aB, aC, bZ, aD, b0, aE, aF, aG, aH, k, b1 int32
	var b2, b3, b4, aI, aJ, aK, aL, aM, b5, aN, b6, aO, b7, aP, b8, b9 int32
	var ca, aQ, cb, aR, cc, aS, cd, ce, aT, aU, F, aV, aW, cf, w, Q int32
	var cg, c, ch, d, ci, cj, ck, cl, aX, cm, aY, R, aZ, S, T, a0 int32
	var a1, U, a2, cn, x, a3, V, W, a4, co, a5, X, s, cp, cq, cr int32
	var G, Y, a6, Z, a7, cs, a8, aa, a9, ct, ba, y, ab, cu, ac, cv int32
	var e, bb, bc, cw, bd, f, be, h, bf, bg, bh, bi, z, bj, bk, bl int32
	var bm, l, n, o, bn, bo, bp, bq, br, bs, bt, cx, cy, t, bu, bv int32
	var cz, cA, bw, bx, by, bz, q, bA int32
	_, _ = bF, bJ
	ad = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bC != 0 {
		bA = ad
		goto D
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if i != 0 {
		goto E
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 99464
	bD = m.G35
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, ae+5851, b+16)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
d:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == 0 {
		goto F
	}
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if Q != 0 {
		goto G
	}
	c = 0
H:
	ch = m.G27
	d = *(*int32)(unsafe.Add(a, uint32(ch)))
	if c == d {
		e = Q
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto j
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ck&64 == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if -1 < aX {
		goto q
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cm&64 == 0 {
		goto q
	}
	aY = 1
	if c == d {
		x = aY
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if R == 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if 1 <= aZ {
		goto K
	}
	a3 = 0
L:
	ac = a3
r:
	if ac == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)+88))
	e = cv
I:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = bb
	if e != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cw = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	l = bd
	n = bb
	o = cw
f:
	if o == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 38495
	cx = m.G6
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	t = m.Env.PyObject_CallFunction(m, cy, bt+21106, b)
	a = m.M
	if t != 0 {
		goto N
	}
	if e == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		by = e
		goto s
	}
a:
	bz = m.G1
	Fn6689(m, bz+29050, 42, bz+1515)
	a = m.M
F:
	q = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6699(m, l0)
	a = m.M
	bA = q
D:
	m.G0 = b + 64
	return bA
E:
	bG = m.G5
	if i == bG {
		af = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 17717
		bH = m.G4
		bI = *(*int32)(unsafe.Add(a, uint32(bH)))
		bJ = m.Env.PyErr_Format(m, bI, af+104551, b+32)
		a = m.M
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = m.G10
	bL = m.G1
	if ag == bK {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[80])))
	bM = m.G38
	if ag != bM {
		goto P
	}
O:
	ai = m.Env.PyDict_Size(m, i)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		D = i
		K = 1
		L = ai
		goto t
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + ak
	D = i
	K = ak
	L = ai
t:
	if D == 0 {
		goto d
	}
	g = D
	ao = K
	ap = L
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
R:
	bQ = Fn6774(m, g, ap, b+60, 0, b+56, ao)
	a = m.M
	switch bQ + 1 {
	case 0:
		goto g
	case 1:
		goto S
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bR
	if E == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bS, N, bT)
	a = m.M
	if u == as {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		j = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	j = u
u:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = m.G22
	if bX == bY {
		goto U
	}
	v = j
	r = 0
	aB = -2147483647
	aC = b + 52
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	aD = 0
	b0 = Fn6713(m, v, aC, aB, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if r == aD {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto g
	}
	b1 = m.G12
	if k == b1 {
		goto w
	}
	b2 = m.G11
	if k == b2 {
		goto w
	}
	b3 = m.G5
	if k != b3 {
		goto W
	}
w:
	b4 = m.G12
	aJ = base.B2i32(k == b4)
X:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aJ == aM {
		goto R
	}
	b5 = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aN {
		goto Y
	}
	b6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b6))) = aN + 1
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	b7 = m.G12
	if 1073741823 < aO {
		q = b7
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	b8 = m.G12
	if aP != 0 {
		q = b8
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b9 = m.G12
	q = b9
	goto b
y:
	g = p
	ao = H
	ap = 0
	goto Q
P:
	if ah == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	H = 0
	p = m.Env.PyObject_VectorcallMethod(m, ah, b+48, int32(-2147483647), H)
	a = m.M
	if p == H {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bN = m.G32
	if al == bN {
		goto y
	}
	bO = m.G37
	if al == bO {
		goto y
	}
	I = m.Env.PyObject_GetIter(m, p)
	a = m.M
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		B = I
		C = J
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		B = I
		C = J
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	B = I
	C = J
p:
	D = B
	K = 0
	L = C
	goto t
Z:
	bP = m.Env.PyObject_GetIter(m, i)
	a = m.M
	B = bP
	C = 0
	goto p
g:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
S:
	ca = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aQ {
		goto aa
	}
	cb = m.G11
	*(*int32)(unsafe.Add(a, uint32(cb))) = aQ + 1
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = m.G11
	if 1073741823 < aR {
		q = cc
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	cd = m.G11
	if aS != 0 {
		q = cd
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ce = m.G11
	q = ce
	goto b
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ab
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, av, bV)
	a = m.M
	if bW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aw = Fn6691(m, N)
	a = m.M
	if aw == 0 {
		goto g
	}
	j = aw
	goto u
U:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	v = O
	r = P
	aB = 2
	aC = b + 48
	goto V
W:
	aI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aI < 0 {
		goto g
	}
	aJ = aI
	goto X
G:
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = cg
	goto H
j:
	cu = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ac = cu
	goto r
q:
	if aX&67108864 == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= V {
		goto ae
	}
	ab = 0
A:
	ac = ab
	goto r
e:
	a3 = x
	goto L
J:
	U = c
af:
	if U == 0 {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+128))
	if a2 != d {
		U = a2
		goto af
	}
	x = aY
	goto e
K:
	S = R + 16
	T = aZ + -1
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	a1 = base.B2i32(a0 == d)
	if a0 == d {
		x = a1
		goto e
	}
	if T != 0 {
		S = S + 4
		T = T + -1
		goto ah
	}
	x = a1
	goto e
ag:
	cn = m.G19
	x = base.B2i32(d == cn)
	goto e
ae:
	W = d + 16
	a4 = V
ai:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if c == co {
		goto aj
	}
	a5 = a4 + -1
	if a5 != 0 {
		W = W + 4
		a4 = a5
		goto ai
	}
	X = 0
ak:
	s = *(*int32)(unsafe.Add(a, uint32(d+16+X<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+84))
	if -1 < cq {
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if cr&64 == 0 {
		goto h
	}
	G = 1
	if c == s {
		y = G
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if Y == 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a6 < 1 {
		goto h
	}
	Z = Y + 16
	a7 = a6
am:
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cs == s {
		y = G
		goto i
	}
	a8 = a7 + -1
	if a8 == 0 {
		goto h
	}
	Z = Z + 4
	a7 = a8
	goto am
aj:
	ab = 1
	goto A
i:
	ab = y
	goto A
an:
	y = 0
	goto i
h:
	ba = X + 1
	if ba != V {
		X = ba
		goto ak
	}
	goto an
al:
	aa = c
ao:
	if aa == 0 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if a9 != s {
		aa = a9
		goto ao
	}
	y = G
	goto i
ap:
	ct = m.G19
	if s == ct {
		y = G
		goto i
	}
	goto h
M:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
aq:
	h = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if h == 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
B:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
as:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+92))
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if h == 0 {
		l = 0
		n = f
		o = z
		goto f
	}
at:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		l = h
		n = f
		o = z
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		l = h
		n = f
		o = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = h
	n = f
	o = z
	goto f
C:
	if h != 0 {
		goto at
	}
	l = 0
	n = f
	o = z
	goto f
s:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto a
N:
	m.Env.PyException_SetCause(m, t, e)
	a = m.M
	cz = m.G6
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetObject(m, cA, t)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto a
	}
	by = t
	goto s
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var bn, P, Q, al, am, an, ao, e, c, ap, aq, bo, f, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG int32
	var aH, r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bp, bq, br, v int32
	var aO, aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bs, bt, bu int64
	_, _, _ = a5, bf, br
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	A = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 96516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+96143, 302, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 96516
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+96143, 302, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 80 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+112, b+80, l2, l, a6+96516)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+112, b+80, l2, l, a1+96516)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G22
	if bm == bn {
		goto V
	}
	e = d
	c = 0
	ap = b + 112 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[86])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 112
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 92829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+92657, 312, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 92829
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+92657, 312, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+92829)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+92829)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G22
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[87])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 92063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+91952, 314, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 92063
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+91952, 314, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+92063)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+92063)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G22
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[88])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 99455
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+99343, 316, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 99455
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+99343, 316, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+99455)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+99455)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G22
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
func Fn6980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var bn, P, Q, al, am, an, ao, e, c, ap, aq, bo, f, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG int32
	var aH, r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bp, bq, br, v int32
	var aO, aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, bs, bt, bu int64
	_, _, _ = a5, bf, br
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	A = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 98926
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+98814, 319, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 98926
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+98814, 319, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 80 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+112, b+80, l2, l, a6+98926)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+112, b+80, l2, l, a1+98926)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G22
	if bm == bn {
		goto V
	}
	e = d
	c = 0
	ap = b + 112 | 4
	aq = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[86])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 112
	aq = 3
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 98060
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+97946, 335, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 98060
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+97946, 335, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+98060)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+98060)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G22
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 21106
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+104387, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn6807(m, a4+95958, 339, a4+839)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+104387, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 32053
	bj = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+50000, b)
	a = m.M
f:
	aJ = m.G1
	Fn6807(m, aJ+95958, 339, aJ+839)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn6927(m, l3, U, b+80, b+112, l2, n, bc+96072)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn6927(m, l3, U, b+80, b+112, l2, n, a7+96072)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[90])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[90])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 95243
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 21106
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+104387, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn6807(m, a4+95129, 341, a4+839)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 95243
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+104387, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 32053
	bj = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+50000, b)
	a = m.M
f:
	aJ = m.G1
	Fn6807(m, aJ+95129, 341, aJ+839)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn6927(m, l3, U, b+80, b+112, l2, n, bc+95243)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn6927(m, l3, U, b+80, b+112, l2, n, a7+95243)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[91])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a6, b, D, n, U, E, V, F, W, G, X, H, Y, I, Z int32
	var a7, a8, J, aa, K, ab, L, ac, N, ad, O, ae, o, a9, ba, bb int32
	var bc, bd, af, P, ag, Q, be, ah, ai, R, f, g, bf, bg, bh, bi int32
	var aj, ak, p, al, bj, bk, bl, am, bm, c, an, ao, bn, bo, q, d int32
	var ap, aq, ar, as, bp, at, S, bq, au, av, e, h, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, j, s, aK, aL int32
	var t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, k, x, br, bs int32
	var bt, y, aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3 int32
	var a4, l int32
	var a5, bu, bv, bw int64
	_, _, _ = bb, bl, bt
	T = 0
	a6 = m.G0
	b = a6 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	D = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	if l3 == T {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 94367
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 21106
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+104387, b+16)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a4 = m.G1
	Fn6807(m, a4+94253, 343, a4+839)
	a = m.M
	l = 0
d:
	m.G0 = b + 144
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 94367
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, x+104387, b+48)
	a = m.M
	goto b
D:
	k = g + 2
	goto a
E:
	k = g + 3
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if p != 0 {
		goto F
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 32053
	bj = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, al+50000, b)
	a = m.M
f:
	aJ = m.G1
	Fn6807(m, aJ+94253, 343, aJ+839)
	a = m.M
	j = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		l = j
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		l = j
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = j
	goto d
u:
	af = (1 - l2) & 3
	if af == 0 {
		R = l2
		goto H
	}
	P = b + 112 + l2<<2
	ag = af
	Q = l2
I:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if be == 0 {
		k = Q
		goto a
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		P = P + 4
		ag = ai
		Q = ah
		goto I
	}
	R = ah
H:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 112 + R<<2
	g = R
J:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		k = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bg != 0 {
		goto K
	}
	k = g + 1
	goto a
A:
	bc = m.G1
	bd = Fn6927(m, l3, U, b+80, b+112, l2, n, bc+94367)
	a = m.M
	if bd < 0 {
		goto b
	}
	goto u
p:
	if l2 != 5 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	a7 = m.G1
	a8 = Fn6927(m, l3, U, b+80, b+112, l2, n, a7+94367)
	a = m.M
	if a8 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	goto s
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	goto t
K:
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bh == 0 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bi == 0 {
		goto E
	}
	aj = g + 4
	if aj != 5 {
		f = f + 16
		g = aj
		goto J
	}
	goto e
F:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		c = p
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = bm
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn != bo {
		goto W
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
Y:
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
	if at == 0 {
		goto Z
	}
	av = b + 80
	e = at
	h = d
	i = q
	aw = 2
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ab:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, e)
	a = m.M
	if h == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if ay == 0 {
		goto f
	}
	j = ay
	goto G
y:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = q
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[92])))
	if au == S {
		r = c
		goto y
	}
	av = b + 84
	e = au
	h = S
	i = c
	aw = -2147483647
	goto aa
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a0, b, A, l, S, B, T, C, U, D, V, E, W, F, X int32
	var a1, a2, G, Y, H, Z, I, aa, J, ab, K, ac, n, a3, a4, a5 int32
	var a6, a7, ad, L, ae, N, a8, af, ag, O, g, h, a9, ba, bb, bc int32
	var ah, ai, o, aj, bd, be, bf, ak, bg, d, bh, bi, bj, bk, bl, bm int32
	var P, Q, al, am, an, ao, e, c, ap, aq, bn, f, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, i, p, aE, aF, q, aG, aH int32
	var r, aI, aJ, s, aK, aL, t, aM, aN, j, u, bo, bp, bq, v, aO int32
	var aP, w, aQ, aR, x, aS, aT, y, aU, aV, z, aW, aX, aY, k int32
	var aZ, br, bs, bt int64
	_, _, _ = a5, bf, bq
	R = 0
	a0 = m.G0
	b = a0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	A = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	if l3 == R {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto q
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 99334
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, n+104387, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aY = m.G1
	Fn6807(m, aY+99220, 352, aY+839)
	a = m.M
	k = 0
d:
	m.G0 = b + 144
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 99334
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, u+104387, b+48)
	a = m.M
	goto b
C:
	j = h + 2
	goto a
D:
	j = h + 3
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 32053
	bd = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, aj+50000, b)
	a = m.M
f:
	aD = m.G1
	Fn6807(m, aD+99220, 352, aD+839)
	a = m.M
	i = 0
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		k = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		k = i
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = i
	goto d
v:
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto G
	}
	L = b + 112 + l2<<2
	ae = ad
	N = l2
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a8 == 0 {
		j = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		L = L + 4
		ae = ag
		N = af
		goto H
	}
	O = af
G:
	if uint32(l2+-2) < 3 {
		goto e
	}
	g = b + 112 + O<<2
	h = O
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		j = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto J
	}
	j = h + 1
	goto a
z:
	a6 = m.G1
	a7 = Fn6927(m, l3, S, b+80, b+112, l2, l, a6+99334)
	a = m.M
	if a7 < 0 {
		goto b
	}
	goto v
q:
	if l2 != 5 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = m.G1
	a2 = Fn6927(m, l3, S, b+80, b+112, l2, l, a1+99334)
	a = m.M
	if a2 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto v
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	goto s
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	goto t
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto u
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto D
	}
	ah = h + 4
	if ah != 5 {
		g = g + 16
		h = ah
		goto I
	}
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		d = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d = bg
U:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G22
	if bl == bm {
		goto V
	}
	e = d
	c = 0
	ap = b + 80 | 4
	aq = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	if f == 0 {
		goto X
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Y:
	as = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
	if c == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if as == 0 {
		goto f
	}
	i = as
	goto F
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
aa:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	e = P
	c = Q
	ap = b + 80
	aq = 2
	goto W
X:
	if c == 0 {
		goto p
	}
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
	goto f
}
