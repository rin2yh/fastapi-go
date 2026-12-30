//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p88"
	"unsafe"
)

func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bi, b, bj, O, P, aa, bk, bl, n, F, bm, bn, bo, G, ab int32
	var g, bp, ac, Q, bq, ad, br, H, bs, bt, bu, ae, af, bv, k, ag int32
	var bw, R, bx, x, ah, ai, by, bz, bA, aj, o, ak, al, am, an, ao int32
	var bB, ap, bC, aq, bD, bE, l, bF, ar, bG, as, bH, bI, p, I, at int32
	var au, av, aw, ax, bJ, S, bK, y, ay, az, bL, bM, bN, aA, h, bO int32
	var bP, T, U, aB, aC, aD, aE, z, aF, t, aG, e, aH, aI, aJ, aK int32
	var A, bQ, bR, bS, bT, aL, aM, aN, q, aO, aP, J, bU, bV, aQ, aR int32
	var d, bW, bX, bY, bZ, aS, aT, aU, r, aV, aW, b0, V, b1, B, aX int32
	var aY, b2, b3, b4, aZ, W, i, b5, b6, X, Y, a0, a1, a2, a3, u int32
	var C, a4, a5, j, a6, a7, a8, a9, D, v, s, w, ba, bb, K, L int32
	var bc, bd, f, be, c, N, bf, bg, bh, E int32
	var b7 int64
	_, _ = bo, bu
	Z = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bj = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == Z {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 14653
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 89434
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, H+88888, b)
	a = m.M
c:
	bh = m.G1
	Fn762(m, bh+14634, 188, bh+2085)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
k:
	if k != 0 {
		goto G
	}
	f = 199
b:
	be = m.G1
	Fn762(m, be+14634, f, be+2085)
	a = m.M
	c = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		E = c
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		E = c
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		E = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = c
	goto d
H:
	bv = m.Env.PyObject_GetAttr(m, Q, ac)
	a = m.M
	k = bv
	goto k
I:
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
f:
	bp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ad == 0 {
		goto H
	}
	br = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, Q, ac)
	a = m.M
	k = br
	goto k
i:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto f
j:
	bk = m.G1
	bl = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, O, bk+14653)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < 0 {
		goto I
	}
	if l2 != 0 {
		g = n
		goto f
	}
	if n != 0 {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 14653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 89434
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, F+88888, b+32)
	a = m.M
	goto c
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto j
G:
	ag = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if x == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		o = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	o = x
l:
	ak = m.Env.PySequence_Contains(m, o, k)
	a = m.M
	if 0 <= ak {
		goto M
	}
	v = o
	s = k
	w = 199
e:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if v == 0 {
		f = w
		goto b
	}
	K = v
	L = w
N:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		f = L
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		f = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
	goto b
n:
	v = 0
	s = k
	w = 199
	goto e
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto O
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ai, bz)
	a = m.M
	if bA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aj = Fn774(m, R)
	a = m.M
	if aj == 0 {
		goto n
	}
	o = aj
	goto l
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if ak != 1 {
		goto P
	}
	bB = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aq == 0 {
		goto Q
	}
	bD = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, ap)
	a = m.M
	l = bD
R:
	if l != 0 {
		goto S
	}
	f = 200
	goto b
P:
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if y == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		h = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
	h = y
q:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = m.G28
	if bO == bP {
		goto U
	}
	z = h
	aF = b + 60
	t = 0
	aG = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn768(m, z, aF, aG)
	a = m.M
	if t == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = 202
	if e == 0 {
		f = A
		goto b
	}
	bQ = m.G11
	if e == bQ {
		goto s
	}
	bR = m.G12
	if e == bR {
		goto s
	}
	bS = m.G5
	if e != bS {
		goto W
	}
s:
	bT = m.G11
	aN = base.B2i32(e == bT)
X:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN != 0 {
		goto Y
	}
	if 1073741823 < q {
		goto t
	}
	aO = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	bV = m.Env.PyObject_GetOptionalAttr(m, g, bU, b+56)
	a = m.M
	if bV != 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		d = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
	d = J
u:
	bW = m.G11
	if d == bW {
		goto v
	}
	bX = m.G12
	if d == bX {
		goto v
	}
	bY = m.G5
	if d != bY {
		goto aa
	}
v:
	bZ = m.G11
	aU = base.B2i32(d == bZ)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
		goto ac
	}
	if 1073741823 < r {
		goto w
	}
	aV = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, V, b1)
	a = m.M
	if B == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		i = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	i = B
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = m.G28
	if b5 == b6 {
		goto ae
	}
	u = 0
	C = i
	a4 = b + 60
	a5 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	j = Fn768(m, C, a4, a5)
	a = m.M
	if u == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if j == 0 {
		f = A
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	if D == 1073741823 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = j
	goto a
Q:
	bE = m.Env.PyObject_GetAttr(m, g, ap)
	a = m.M
	l = bE
	goto R
S:
	bF = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[8])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if as == 0 {
		goto ag
	}
	bH = m.T0[as].(func(*base.Module, int32, int32) int32)(m, g, ar)
	a = m.M
	p = bH
ah:
	if p != 0 {
		goto ai
	}
	K = l
	L = 200
	goto N
ag:
	bI = m.Env.PyObject_GetAttr(m, g, ar)
	a = m.M
	p = bI
	goto ah
ai:
	I = Fn877(m, l, p)
	a = m.M
	if I == 0 {
		v = l
		s = p
		w = 200
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		c = I
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = I
	goto a
T:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto A
	}
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, az, bM)
	a = m.M
	if bN != 0 {
		goto aj
	}
	f = 202
	goto b
A:
	aA = Fn774(m, S)
	a = m.M
	if aA != 0 {
		h = aA
		goto q
	}
	f = 202
	goto b
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
al:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	z = T
	aF = b + 56
	t = U
	aG = 2
	goto V
W:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aL <= aM {
		aN = aM
		goto X
	}
	v = aL
	s = e
	w = 202
	goto e
C:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = W
	goto a
aa:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ab
	}
	v = aS
	s = d
	w = 202
	goto e
Y:
	if q <= 1073741823 {
		goto am
	}
	c = e
	goto a
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		f = A
		goto b
	}
	d = aR
	goto u
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		W = e
		goto C
	}
	c = e
	goto a
ac:
	if r <= 1073741823 {
		goto an
	}
	c = d
	goto a
ad:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ao
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aY, b3)
	a = m.M
	if b4 == 0 {
		f = A
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aZ = Fn774(m, V)
	a = m.M
	if aZ == 0 {
		f = A
		goto b
	}
	i = aZ
	goto x
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		W = d
		goto C
	}
	c = d
	goto a
ae:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0 + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a1 + 1
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	u = Y
	C = X
	a4 = b + 56
	a5 = 2
	goto af
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, as, bK, I, at, T, au, U, av, V, bL, bM, W, aw, X int32
	var ax, J, bN, bO, bP, Y, bQ, bR, ay, Z, aa, az, bS, aA, aB, ab int32
	var k, l, bT, bU, bV, bW, aC, c, z, aD, bX, bY, aE, aF, K, bZ int32
	var aG, aH, aI, d, ac, i, h, b0, b1, aJ, b2, ad, aK, ae, aL, aM int32
	var af, ag, aN, aO, b3, b4, b5, aP, aQ, aR, aS, aT, aU, n, aV, aW int32
	var b6, b7, aX, b8, b9, aY, e, aZ, ah, ca, cb, a0, a1, j, A, a2 int32
	var a3, ai, cc, a4, a5, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var o, a6, aj, co, cp, ak, al, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, L, f, g, am, cB, cC, cD, a7, cE, cF, a8, a9, ba, bb int32
	var bc, B, bd, be, bf, bg, an, cG, cH, C, bh, bi, N, p, bj, bk int32
	var q, r, ao, ap, aq, ar, bl, bm, bn, bo, D, s, t, u, v, w int32
	var bp, bq, br, bs, bt, bu, bv, bw, E, F, bx, x, y, by, bz, O int32
	var bA, bB, P, bC, bD, G, Q, cI, cJ, cK, R, bE, bF, S, bG, bH int32
	var bI, H int32
	var cL int64
	_, _ = bP, cK
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	cL = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto r
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 49991
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, J+88888, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bI = m.G1
	Fn956(m, bI+49973, 162, bI+1451)
	a = m.M
	H = 0
e:
	m.G0 = b + 112
	return H
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 49991
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 18628
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, Q+88888, b+32)
	a = m.M
	goto c
L:
	G = k + 2
	goto b
M:
	G = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bX = m.G20
	if aD == bX {
		goto N
	}
	bY = m.G21
	if aD != bY {
		goto O
	}
N:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		aF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	aF = 0
P:
	aI = 0
	d = z
	ac = aF
Q:
	i = aI
	h = 0
R:
	if ac != 0 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto T
	}
	if aJ <= i {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b2+i<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aK < 1073741824 {
		aM = aK
		af = ad
		goto t
	}
	ag = ad
u:
	aU = i + 1
	n = ag
U:
	if h == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	b6 = m.Env.PyObject_GetOptionalAttr(m, n, c, b+80)
	a = m.M
	if b6 != 0 {
		goto V
	}
	b7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aX {
		goto W
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aX + 1
W:
	b9 = m.G5
	j = b9
	A = 0
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if A == 0 {
		i = aU
		h = n
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G10
	if ai != cc {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto Y
	}
	f = c
	g = c
l:
	am = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = 7
	B = Fn1098(m, b+80, 5, cE+cF+88, a8<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(a8)>>(uint(bb)%32))&bc|(a7<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(a7)>>(uint(bb)%32))&bc))
	a = m.M
	if B != 0 {
		goto Z
	}
	D = d
	s = 0
	t = n
	u = 169
	v = f
	w = g
w:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if s == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		E = t
		F = u
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		E = t
		F = u
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		E = t
		F = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = t
	F = u
i:
	bx = m.G1
	Fn956(m, bx+49973, F, bx+1451)
	a = m.M
	x = 0
	y = E
y:
	if y == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		H = x
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		H = x
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		H = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = x
	goto e
z:
	ay = (2 - l2) & 3
	if ay == 0 {
		ab = l2
		goto aa
	}
	Z = l2
	aa = b + 64 + l2<<2
	az = ay
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bS == 0 {
		G = Z
		goto b
	}
	aA = Z + 1
	aB = az + -1
	if aB != 0 {
		Z = aA
		aa = aa + 4
		az = aB
		goto ab
	}
	ab = aA
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ab
	l = b + 64 + ab<<2
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if bT == 0 {
		G = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bU != 0 {
		goto ad
	}
	G = k + 1
	goto b
I:
	Y = 0
	bQ = m.G1
	bR = Fn1094(m, l3, at, b+80, Y, b+64, l2, I, bQ+49991, Y)
	a = m.M
	if bR < Y {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto f
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = 0
	bL = m.G1
	bM = Fn1094(m, l3, at, b+80, V, b+64, l2, I, bL+49991, V)
	a = m.M
	if bM < V {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto s
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bV == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bW == 0 {
		goto M
	}
	aC = k + 4
	if aC != 2 {
		k = aC
		l = l + 16
		goto ac
	}
	goto f
A:
	D = d
	s = bm
	t = n
	u = bn
	v = 0
	w = bo
	goto w
q:
	bl = 0
	D = ao
	s = ap
	t = aq
	u = ar
	v = bl
	w = bl
	goto w
O:
	K = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if K == 0 {
		E = 0
		F = 166
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aG != 0 {
		aI = -1
		d = K
		ac = aG
		goto Q
	}
	aH = 0
	ao = K
	ap = aH
	aq = aH
	ar = 166
	goto q
a:
	ao = d
	ap = q
	aq = n
	ar = r
	goto q
g:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		x = aR
		y = h
		goto y
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	x = aT
	y = h
	goto y
S:
	aN = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aN != 0 {
		aU = i
		n = aN
		goto U
	}
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto g
	}
	b3 = m.G37
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn981(m, aO, b4)
	a = m.M
	if b5 != 0 {
		goto ai
	}
	ao = d
	ap = 0
	aq = h
	ar = 166
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
	ag = af
	goto u
T:
	if aJ <= i {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		ag = ae
		goto u
	}
	aM = aL
	af = ae
	goto t
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
V:
	aY = 167
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e == 0 {
		q = 0
		r = aY
		goto a
	}
	aZ = m.G11
	ah = base.B2i32(e == aZ)
	if e == aZ {
		j = e
		A = ah
		goto h
	}
	ca = m.G12
	if e == ca {
		j = e
		A = ah
		goto h
	}
	cb = m.G5
	if e == cb {
		j = e
		A = ah
		goto h
	}
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a1 < a0 {
		bm = e
		bn = aY
		bo = a0
		goto A
	}
	j = e
	A = a1
	goto h
aj:
	cq = m.G26
	if aj != cq {
		goto ak
	}
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ct
C:
	if L != 0 {
		f = L
		g = o
		goto l
	}
	bm = a6
	bn = 170
	bo = o
	goto A
D:
	if 1073741823 < ak {
		f = c
		g = al
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	f = c
	g = al
	goto l
X:
	cd = m.G26
	if ai != cd {
		goto al
	}
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = cg
E:
	a6 = 0
	if o != 0 {
		goto am
	}
	q = a6
	r = 169
	goto a
Y:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ak = a5
	al = c
	goto D
al:
	ch = m.G27
	if ai == ch {
		ci = m.G27
		cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
		ck = m.T0[cj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		o = ck
		goto E
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[14])))
	cn = m.Env.PyObject_Format(m, c, cm)
	a = m.M
	o = cn
	goto E
am:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G10
	if aj != co {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cp
	al = o
	goto D
ak:
	cu = m.G27
	if aj == cu {
		cv = m.G27
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = cx
		goto C
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[14])))
	cA = m.Env.PyObject_Format(m, c, cz)
	a = m.M
	L = cA
	goto C
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	cG = m.G19
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	C = Fn949(m, cH, b+76, -2147483647, an)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	N = 168
	if C == 0 {
		q = an
		r = N
		goto a
	}
	p = 0
	Fn992(m, C, p, p, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		q = p
		r = N
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		q = p
		r = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	r = N
	goto a
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bE, b, bF, R, S, ao, T, bG, bH, i, z, bI, bJ, bK, A int32
	var ap, d, aq, bL, bM, ar, U, bN, bO, e, as, at, B, bP, bQ, bR int32
	var au, av, bS, bT, bU, bV, aw, ax, ay, az, aA, bW, bX, V, bY, bZ int32
	var aB, aC, b0, W, b1, r, aD, aE, b2, b3, b4, aF, X, c, b5, aG int32
	var b6, b7, b8, aH, b9, ca, aI, cb, aJ, aK, aL, aM, j, aN, aO, cc int32
	var cd, Y, Z, aP, aQ, ce, C, D, s, aa, ab, f, aR, aS, aT, aU int32
	var E, k, l, cf, p, aV, aW, q, aX, aY, ac, cg, ch, ci, aZ, cj int32
	var ck, g, cl, cm, F, ad, a0, a1, a2, a3, t, a4, a5, a6, ae, cn int32
	var G, a7, a8, a9, ba, h, co, cp, cq, cr, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, cs, af, bl, ct, cu, bm, u, v, w, x, bn, bo int32
	var ag, ah, H, I, J, K, bp, bq, br, ai, aj, bs, bt, bu, L, bv int32
	var bw, bx, ak, al, am, N, O, P, by, bz, n, o, bA, bB, Q, bC int32
	var bD, y int32
	var cv int64
	_, _, _ = bK, bR, b8
	an = 0
	bE = m.G0
	b = bE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bF = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	if l3 == an {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto a
	}
	if R == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 47753
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 89434
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, B+88888, b+16)
	a = m.M
a:
	br = m.G1
	Fn956(m, br+47735, 661, br+1451)
	a = m.M
	y = 0
b:
	m.G0 = b + 96
	return y
c:
	if o == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		y = n
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		y = n
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		y = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = n
	goto b
s:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		n = N
		o = P
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		n = N
		o = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = N
	o = P
	goto c
t:
	if al == 0 {
		n = ak
		o = am
		goto c
	}
	N = ak
	O = al
	P = am
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	bx = m.G1
	Fn956(m, bx+47735, bu, bx+1451)
	a = m.M
	ak = 0
	al = bs
	am = bt
	goto t
h:
	bs = 0
	bt = ai
	bu = aj
	goto u
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bs = I
	bt = H
	bu = J
	goto u
j:
	H = 0
	I = ag
	J = ah
	goto d
k:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		H = u
		I = w
		J = x
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		H = u
		I = w
		J = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	H = u
	I = w
	J = x
	goto d
v:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[16])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[17])))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b0, W, b1)
	a = m.M
	if r == aB {
		goto N
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	c = r
P:
	b5 = m.G5
	if c != b5 {
		goto Q
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 13808
	b6 = m.G4
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aG+89139, b)
	a = m.M
R:
	ag = 0
	ah = 666
	goto j
S:
	bS = m.G11
	if e == bS {
		goto w
	}
	bT = m.G12
	if e == bT {
		goto w
	}
	bU = m.G5
	if e != bU {
		goto T
	}
w:
	bV = m.G11
	ay = base.B2i32(e == bV)
U:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if ay != 0 {
		goto v
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[18])))
	V = 0
	bY = m.G50
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	Fn992(m, bZ, bX, V, V)
	a = m.M
	ag = V
	ah = 665
	goto j
V:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[19])))
	if bM == aq {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
W:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bO, b+72, int32(-2147483647), U)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if e != 0 {
		goto S
	}
	ai = U
	aj = 665
	goto h
q:
	if l2 != 1 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	d = A
	goto l
r:
	T = 0
	bG = m.G1
	bH = Fn1094(m, l3, l1+l2<<2, b+72, T, b+68, l2, R, bG+47753, T)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH < T {
		goto V
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 47753
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 89434
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, z+88888, b+48)
	a = m.M
	goto a
L:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto r
T:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aw <= ax {
		ay = ax
		goto U
	}
	u = aw
	v = e
	w = 0
	x = 665
	goto k
N:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto z
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aE, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	ai = aF
	aj = 666
	goto h
z:
	X = Fn959(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		c = X
		goto P
	}
	ai = 0
	aj = 666
	goto h
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
A:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	k = E
	l = E
aa:
	cf = Fn1119(m, f, aR, b+88, b+84, b+92, aS)
	a = m.M
	switch cf + 1 {
	case 0:
		u = k
		v = f
		w = l
		x = 666
		goto k
	case 1:
		goto ab
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if k == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+87)))
	if ch&16 == ac {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aZ == 0 {
		goto C
	}
	cj = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	g = cj
ac:
	if g == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G28
	if cl == cm {
		goto ad
	}
	t = g
	a4 = 0
	a5 = -2147483648
	a6 = b + 76
ae:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	cn = Fn949(m, t, a6, a5, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == ae {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h == 0 {
		goto o
	}
	co = m.G11
	if h == co {
		goto E
	}
	cp = m.G12
	if h == cp {
		goto E
	}
	cq = m.G5
	if h != cq {
		goto af
	}
E:
	cr = m.G11
	bc = base.B2i32(h == cr)
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	if bc == bf {
		k = q
		l = p
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	N = q
	O = p
	P = q
	goto s
H:
	f = j
	aR = 0
	aS = aM
	goto A
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G9
	ca = m.G1
	if aH == b9 {
		goto ai
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	cb = m.G22
	if aH != cb {
		goto aj
	}
ai:
	aJ = m.Env.PyDict_Size(m, c)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto ak
	}
	s = c
	aa = aJ
	ab = 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	if s != 0 {
		f = s
		aR = aa
		aS = ab
		goto A
	}
	goto R
aj:
	if aI == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aM = 0
	j = m.Env.PyObject_VectorcallMethod(m, aI, b+72, int32(-2147483647), aM)
	a = m.M
	if j != 0 {
		goto am
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	ag = aN
	ah = 666
	goto j
ak:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + aL
	s = c
	aa = aJ
	ab = aL
	goto I
e:
	s = C
	aa = D
	ab = 0
	goto I
al:
	ce = m.Env.PyObject_GetIter(m, c)
	a = m.M
	C = ce
	D = 0
	goto e
am:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = m.G21
	if aO == cc {
		goto H
	}
	cd = m.G20
	if aO == cd {
		goto H
	}
	Y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	Z = 0
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		C = Y
		D = Z
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		C = Y
		D = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = Y
	D = Z
	goto e
o:
	u = q
	v = f
	w = p
	x = 667
	goto k
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cs = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[22])))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bl {
		bm = af
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bl + 1
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[22])))
	bm = cu
an:
	ak = bm
	al = l
	am = k
	goto t
C:
	ck = m.Env.PyObject_GetAttr(m, d, p)
	a = m.M
	g = ck
	goto ac
ad:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a0 + 1
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 1
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	t = ad
	a4 = F
	a5 = 1
	a6 = b + 72
	goto ae
af:
	bb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bb < 0 {
		goto o
	}
	bc = bb
	goto ag
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bw, b, bx, R, S, ak, T, by, bz, q, F, bA, bB, bC, G int32
	var al, c, bD, am, bE, an, bF, H, bG, bH, bI, ao, ap, bJ, h, aq int32
	var bK, U, bL, w, ar, as, bM, bN, bO, at, k, au, I, av, aw, i int32
	var bP, V, r, bQ, ax, W, ay, X, az, bR, l, d, e, bS, bT, bU int32
	var bV, aA, Y, aB, aC, aD, bW, Z, bX, x, aE, aF, bY, bZ, b0, aG int32
	var n, aH, J, aI, b1, K, aJ, b2, b3, aK, aL, aM, aa, aN, s, aO int32
	var b4, o, f, b5, aP, b6, b7, b8, b9, ca, aQ, ab, aR, ac, ad, aS int32
	var aT, ae, aU, cb, y, aV, cc, af, cd, ce, cf, cg, ch, ci, L, aW int32
	var aX, aY, z, aZ, N, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, cj, ag, ck, A, bd, be, cl, cm, cn, bf, j, co, cp, B int32
	var C, bg, bh, ah, ai, bi, bj, p, t, O, P, bk, bl, bm, bn, bo int32
	var bp, g, bq, u, D, br, bs, v, Q, bt, bu, bv, E int32
	var cq int64
	_, _ = bC, bI
	aj = 0
	bw = m.G0
	b = bw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	bx = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == aj {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 89434
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, H+88888, b)
	a = m.M
c:
	bv = m.G1
	Fn956(m, bv+469, 676, bv+1451)
	a = m.M
	E = 0
g:
	m.G0 = b + 64
	return E
u:
	if h != 0 {
		goto N
	}
	g = 683
a:
	bq = m.G1
	Fn956(m, bq+469, g, bq+1451)
	a = m.M
	u = 0
d:
	if h == 0 {
		v = u
		goto i
	}
	D = u
v:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		v = D
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		v = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = D
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		E = v
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		E = v
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu != 0 {
		E = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = v
	goto g
O:
	bJ = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	h = bJ
	goto u
P:
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if an == 0 {
		goto O
	}
	bF = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	h = bF
	goto u
s:
	if l2 != 1 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	c = G
	goto j
t:
	T = 0
	by = m.G1
	bz = Fn1094(m, l3, l1+l2<<2, b+56, T, b+52, l2, R, by+487, T)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bz < T {
		goto P
	}
	if l2 != 0 {
		c = q
		goto j
	}
	if q != 0 {
		c = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 89434
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, F+88888, b+32)
	a = m.M
	goto c
L:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto t
N:
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[16])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[25])))
	bL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bK, U, bL)
	a = m.M
	if w == 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	k = w
w:
	au = m.Env.PySequence_Contains(m, k, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if au < 0 {
		goto T
	}
	if 1073741823 < I {
		goto x
	}
	av = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if au != 1 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		D = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	D = c
	goto v
S:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto y
	}
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, as, bN)
	a = m.M
	if bO != 0 {
		goto V
	}
	g = 684
	goto a
y:
	at = Fn959(m, U)
	a = m.M
	if at != 0 {
		k = at
		goto w
	}
	g = 684
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
e:
	bc = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ag, ck)
	a = m.M
	if A == 0 {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		j = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	j = A
z:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G28
	if co == cp {
		goto X
	}
	p = 0
	t = j
	O = -2147483647
	P = b + 60
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bk = 0
	bl = Fn949(m, t, P, O, bk)
	a = m.M
	if p == bk {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bl != 0 {
		u = bl
		goto d
	}
	g = 694
	goto a
B:
	if d == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if e == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l
	if N == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e != 0 {
		goto Y
	}
	u = z
	goto d
b:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+88))
	b4 = m.G13
	if aO == 0 {
		goto Z
	}
	o = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	if o == f {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if aP&67108864 == 0 {
		goto aa
	}
	b6 = Fn1102(m, o, f)
	a = m.M
	af = b6
D:
	if af != 0 {
		goto q
	}
Z:
	cd = m.G38
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn1096(m, i, ce)
	a = m.M
	if cf != 0 {
		goto q
	}
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn1096(m, i, ch)
	a = m.M
	if ci == 0 {
		goto ab
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aW
	if L == aW {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	Fn1100(m, i, d, l, e)
	a = m.M
	goto e
E:
	if aC != 0 {
		goto B
	}
	aD = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[27])))
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Z, bX)
	a = m.M
	if x == 0 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		n = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	n = x
F:
	aH = m.Env.PySequence_Contains(m, n, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if aH < 0 {
		goto ad
	}
	if 1073741823 < J {
		goto G
	}
	aI = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if aH != 1 {
		goto B
	}
	b1 = m.G21
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != b1 {
		goto ae
	}
	if 1073741823 < K {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
af:
	z = c
	goto C
T:
	Y = 684
	if 1073741823 < I {
		g = Y
		goto a
	}
	aB = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = Y
	goto a
U:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = bP
ag:
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 0 {
		goto ah
	}
	bQ = m.G5
	if r != bQ {
		goto ai
	}
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ax != 0 {
		V = ax
		goto ag
	}
	W = 0
	l = W
	d = W
	e = W
aj:
	bS = m.G11
	if c == bS {
		goto H
	}
	bT = m.G12
	if c == bT {
		goto H
	}
	bU = m.G5
	if c != bU {
		goto ak
	}
H:
	bV = m.G11
	aC = base.B2i32(c == bV)
	goto E
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
al:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
am:
	bR = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	l = r
	d = X
	e = bR
	goto aj
ak:
	aA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aA {
		aC = aA
		goto E
	}
	s = 687
	goto b
ac:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto I
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aF, bZ)
	a = m.M
	if b0 != 0 {
		goto an
	}
	s = 687
	goto b
I:
	aG = Fn959(m, Z)
	a = m.M
	if aG != 0 {
		n = aG
		goto F
	}
	s = 687
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ad:
	aa = 687
	if 1073741823 < J {
		s = aa
		goto b
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		s = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = aa
	goto b
ae:
	if 1073741823 < K {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
ao:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483647), aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto J
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aK != 0 {
		z = aK
		goto C
	}
	s = 689
	goto b
ab:
	Fn1100(m, i, d, l, e)
	a = m.M
	g = s
	goto a
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto h
	}
	if -1 < aP {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b9&1073741824 == 0 {
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ca&64 == 0 {
		goto h
	}
	aQ = 1
	if o == f {
		y = aQ
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ab == 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= aR {
		goto aq
	}
	aV = 0
ar:
	af = aV
	goto D
h:
	cc = m.Env.PyErr_GivenExceptionMatches(m, o, f)
	a = m.M
	af = cc
	goto D
f:
	aV = y
	goto ar
ap:
	ae = o
as:
	if ae == 0 {
		goto at
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if aU != f {
		ae = aU
		goto as
	}
	y = aQ
	goto f
aq:
	ac = ab + 16
	ad = aR + -1
au:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = base.B2i32(aS == f)
	if aS == f {
		y = aT
		goto f
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto au
	}
	y = aT
	goto f
at:
	cb = m.G18
	y = base.B2i32(f == cb)
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(a4 <= 1073741823) {
		u = z
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		u = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = z
	goto d
W:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto K
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, be, cm)
	a = m.M
	if cn != 0 {
		goto av
	}
	g = 694
	goto a
K:
	bf = Fn959(m, ag)
	a = m.M
	if bf != 0 {
		j = bf
		goto z
	}
	g = 694
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
X:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bg + 1
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bh + 1
ax:
	ah = 2
	ai = b + 56
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		p = C
		t = B
		O = ah
		P = ai
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		p = C
		t = B
		O = ah
		P = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = C
	t = B
	O = ah
	P = ai
	goto k
}
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, af, bq, D, ag, R, ah, S, ai, br, bs, T, aj, U, ak int32
	var E, bt, bu, bv, bw, bx, al, V, W, am, by, an, ao, X, p, q int32
	var bz, bA, bB, bC, ap, aq, F, bD, l, ar, bE, as, at, u, bF, bG int32
	var au, av, aw, ax, ay, i, az, bH, bI, r, Y, Z, aA, bJ, bK, c int32
	var v, aB, aC, aD, bL, aE, bM, aF, bN, bO, g, bP, bQ, w, x, aG int32
	var aH, aa, ab, aI, aJ, d, e, G, H, bR, n, aK, I, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, bS, aT, bT, aU, bU, bV, aV, f, ac, aW, bW int32
	var bX, bY, aX, bZ, b0, b1, y, b2, b3, b4, b5, s, z, aY, J, aZ int32
	var a0, A, o, a1, a2, a3, a4, a5, ad, a6, t, K, a7, a8, a9, ae int32
	var h, ba, bb, bc, bd, j, k, be, bf, L, bg, bh, N, bi, bj, B int32
	var O, b6, b7, b8, P, bk, bl, Q, bm, bn, bo, C int32
	var b9 int64
	_, _, _ = bv, bF, b8
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto r
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto s
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 22960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, E+88888, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	bo = m.G1
	Fn1227(m, bo+22937, 620, bo+1069)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 22960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 18628
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, O+88888, b+32)
	a = m.M
	goto c
H:
	B = p + 2
	goto a
I:
	B = p + 3
	goto a
f:
	aq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	if ar < 1 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bE != 12 {
		goto t
	}
	as = m.G1
	at = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32]))) = at
	u = *(*int32)(unsafe.Add(a, uint32(as+762676+at<<2)+2344))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	bF = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	i = u
J:
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	r = Fn1218(m, bI, b+64, 1)
	a = m.M
	if r != 0 {
		goto K
	}
	Y = 623
	Z = i
u:
	aA = m.G1
	Fn1227(m, aA+22937, Y, aA+1069)
	a = m.M
	j = 0
	k = Z
b:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		C = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		C = j
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		C = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = j
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		X = l2
		goto L
	}
	V = l2
	W = b + 56 + l2<<2
	am = al
M:
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if by == 0 {
		B = V
		goto a
	}
	an = V + 1
	ao = am + -1
	if ao != 0 {
		V = an
		W = W + 4
		am = ao
		goto M
	}
	X = an
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = X
	q = b + 56 + X<<2
N:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if bz == 0 {
		B = p
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bA != 0 {
		goto O
	}
	B = p + 1
	goto a
E:
	bw = m.G1
	bx = Fn1354(m, l3, ag, b+64, b+56, l2, D, bw+22960)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	br = m.G1
	bs = Fn1354(m, l3, ag, b+64, b+56, l2, D, br+22960)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto s
O:
	bB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bC == 0 {
		goto I
	}
	ap = p + 4
	if ap != 2 {
		p = ap
		q = q + 16
		goto N
	}
	goto f
K:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[33])))
	c = Fn1219(m, r, bK)
	a = m.M
	if c != 0 {
		goto T
	}
	t = r
	K = 623
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	a9 = m.G1
	Fn1227(m, a9+22937, K, a9+1069)
	a = m.M
	ae = 0
	if c == ae {
		j = ae
		k = i
		goto b
	}
	h = ae
k:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if h != 0 {
		goto U
	}
	j = 0
	k = i
	goto b
t:
	bG = *(*int32)(unsafe.Add(a, uint32(F)+152))
	au = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if au != 0 {
		i = au
		goto J
	}
	av = 620
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		Y = av
		Z = aw
		goto u
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	Y = av
	Z = ay
	goto u
T:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
V:
	bL = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[35])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aF == 0 {
		goto W
	}
	bN = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l, aE)
	a = m.M
	g = bN
X:
	if g != 0 {
		goto Y
	}
	A = 628
	o = c
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if g == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a5 = m.G1
	Fn1227(m, a5+22937, A, a5+1069)
	a = m.M
Z:
	h = 0
	goto k
W:
	bO = m.Env.PyObject_GetAttr(m, l, aE)
	a = m.M
	g = bO
	goto X
n:
	a6 = m.G1
	Fn1227(m, a6+22937, ad, a6+1069)
	a = m.M
	goto Z
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G28
	if bP == bQ {
		goto aa
	}
	d = 0
	e = c
	G = b + 64 | 4
	H = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bR = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	if n == 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
ac:
	I = m.Env.PyObject_Vectorcall(m, e, G, H, n)
	a = m.M
	if d == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if I != 0 {
		goto ad
	}
	ad = 625
	goto n
aa:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
af:
	aa = 2
	ab = b + 64
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		d = x
		e = w
		G = ab
		H = aa
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		d = x
		e = w
		G = ab
		H = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	e = w
	G = ab
	H = aa
	goto o
ab:
	J = 625
	if d == 0 {
		A = J
		o = e
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		A = J
		o = e
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		A = J
		o = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = J
	o = e
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	bS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[37])))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aU == 0 {
		goto ag
	}
	bU = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l, aT, I)
	a = m.M
	aV = bU
ah:
	if 0 <= aV {
		goto ai
	}
	ad = 630
	goto n
ag:
	bV = m.Env.PyObject_SetAttr(m, l, aT, I)
	a = m.M
	aV = bV
	goto ah
ai:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		ad = 632
		goto n
	}
	ac = 632
	aW = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	bX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	bY = m.Env.PyDict_SetItem(m, f, bW, bX)
	a = m.M
	if bY < 0 {
		t = f
		K = ac
		goto j
	}
	aX = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[40])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[41])))
	b1 = m.Env.PyDict_SetItem(m, f, bZ, b0)
	a = m.M
	if b1 < 0 {
		t = f
		K = ac
		goto j
	}
	y = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	s = Fn1222(m, y+616680, b2, i, b3, b4, b5)
	a = m.M
	if s == 0 {
		t = f
		K = ac
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	if z == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		h = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
	h = s
	goto k
U:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		j = h
		k = i
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		j = h
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = h
	k = i
	goto b
}
func Fn1473(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, a5, b, a6, V, a7, a8, a9, W, X, s, C, Y, Z, aa, ab int32
	var ac, ad, D, ba, bb, bc, bd, E, ae, F, af, be, ag, G, bf, ah int32
	var bg, ai, aj, ak, al, H, am, an, I, t, J, K, ao, bh, ap, aq int32
	var u, bi, v, bj, ar, as, at, au, av, L, w, bk, aw, N, bl, bm int32
	var bn, ax, bo, bp, ay, n, az, aA, aB, aC, bq, br, aD, bs, bt, O int32
	var bu, aE, bv, bw, bx, P, by, bz, bA, bB, Q, bC, bD, aF, bE, bF int32
	var i, aG, bG, bH, bI, bJ, R, bK, bL, bM, bN, h, S, bO, bP, bQ int32
	var bR, o, aH, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, x, b2, b3 int32
	var b4, b5, aI, b6, b7, b8, b9, ca, f, aJ, aK, cb, cc, cd, y, ce int32
	var cf, cg, ch, g, ci, p, aL, cj, ck, aM, cl, aN, aO, j, aP, aQ int32
	var cm, cn, co, aR, aS, q, r, cp, cq, cr, aT, aU, aV, c, d, z int32
	var aW, aX, k, l, A, aY, aZ, cs, a0, ct, cu, T, a1, B, cv, a2 int32
	var a3, cw, cx, cy, cz, cA, cB, a4, U int32
	_, _ = be, ci
	e = 0
	a5 = m.G0
	b = a5 - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a6 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[46])))
	if V == e {
		goto l
	}
	if V == l0 {
		U = e
		goto g
	}
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+86641)
	a = m.M
	U = -1
g:
	m.G0 = b + 272
	return U
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < W {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
m:
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[46]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[47]))) = s
	C = 0
	if s != 0 {
		goto n
	}
	c = C
	d = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		k = c
		l = d
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		k = c
		l = d
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		k = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = c
	l = d
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	cs = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[46])))
	if a0 == 0 {
		goto o
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[47])))
	if k^1|base.B2i32(cu == 0) != 0 {
		B = a0
		goto p
	}
	T = m.G1
	Fn1481(m, T+34351, l, T+1902)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[46])))
	if a1 == 0 {
		goto c
	}
	B = a1
p:
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[46]))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[46])))
	if cB != 0 {
		goto q
	}
	a4 = -1
r:
	U = a4
	goto g
n:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
s:
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48]))) = aa
	if aa == 0 {
		c = C
		d = 1
		goto a
	}
	ab = m.G1
	ac = m.Env.PyImport_AddModuleRef(m, ab+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49]))) = ac
	if ac == 0 {
		c = C
		d = 1
		goto a
	}
	ad = 0
	D = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	bc = m.Env.PyObject_SetAttrString(m, ba, D+71284, bb)
	a = m.M
	if !(ad <= bc) {
		c = ad
		d = 1
		goto a
	}
	bd = m.G7
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	if E&-65536 == 51314688 {
		goto t
	}
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(E) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(E)>>(uint(ae)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F + 34356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 38923
	af = b + 64
	be = m.Env.PyOS_snprintf(m, af, int32(200), F+58098, b+ae)
	a = m.M
	ag = 1
	G = 0
	bf = m.Env.PyErr_WarnEx(m, G, af, ag)
	a = m.M
	if bf < G {
		c = G
		d = ag
		goto a
	}
t:
	ah = 0
	bg = m.G1
	ai = m.Env.PyTuple_New(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[50]))) = ai
	if ai == 0 {
		c = ah
		d = 1
		goto a
	}
	aj = 0
	ak = m.G1
	al = m.Env.PyBytes_FromStringAndSize(m, ak+89434, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51]))) = al
	if al == 0 {
		c = aj
		d = 1
		goto a
	}
	H = 0
	am = m.G1
	an = m.Env.PyUnicode_FromStringAndSize(m, am+89434, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[52]))) = an
	if an == H {
		c = H
		d = 1
		goto a
	}
	I = 0
	t = I
	J = I
	K = I
u:
	ao = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao+129888+t))))
	ap = bh & 31
	aq = 0
	u = m.Env.PyUnicode_DecodeUTF8(m, ao+130160+J, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == aq {
		v = u
		goto h
	}
	if uint32(K) < 20 {
		v = u
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = bi
h:
	if v != 0 {
		goto v
	}
	c = 0
	d = 1
	goto a
w:
	at = m.G1
	au = at + 130160 + ar
	av = m.Env.PyBytes_FromStringAndSize(m, au, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53]))) = av
	L = 1
	w = 0
	if av == w {
		c = w
		d = L
		goto a
	}
	bk = m.G1
	aw = m.Env.PyBytes_FromStringAndSize(m, au+2, int32(141))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54]))) = aw
	if aw == 0 {
		c = w
		d = L
		goto a
	}
	N = 88
x:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+765220+N)))
	bn = m.Env.PyObject_Hash(m, bm)
	a = m.M
	if bn == -1 {
		c = w
		d = L
		goto a
	}
	ax = N + 4
	if ax != 364 {
		N = ax
		goto x
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo != 0 {
		goto b
	}
	bp = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	ay = 1
	n = m.Env.PyTuple_Pack(m, ay, b)
	a = m.M
	if n == 0 {
		goto y
	}
	az = m.G1
	aA = Fn1474(m, 0, az+616848, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		aD = aA
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[55])))
	aD = br
z:
	if aD != 0 {
		goto i
	}
y:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto i
	}
	c = ay
	d = 1
	goto a
v:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+765220+t+88))) = v
	ar = J + ap
	as = K + 1
	if as != 67 {
		t = t + 4
		J = ar
		K = as
		goto u
	}
	goto w
b:
	aV = 1
	c = aV
	d = aV
	goto a
i:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		goto b
	}
	O = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[55])))
	aE = Fn1474(m, bu, O+616936, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56]))) = aE
	if aE != 0 {
		goto B
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv != 0 {
		goto b
	}
B:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[57])))
	if bx == 0 {
		goto C
	}
	P = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	bB = m.Env.PyObject_SetAttr(m, by, bz, bA)
	a = m.M
	if bB < 0 {
		goto b
	}
C:
	Q = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Q == 0 {
		goto b
	}
	bC = m.G1
	bD = m.Env.PyDict_GetItemString(m, Q, bC+34356)
	a = m.M
	if bD != 0 {
		goto D
	}
	aF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[46])))
	bF = m.Env.PyDict_SetItemString(m, Q, aF+34356, bE)
	a = m.M
	if bF < 0 {
		goto b
	}
D:
	i = m.G1
	aG = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61]))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))) = i + 765560
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = i + 765488
	bG = Fn1475(m)
	a = m.M
	if bG < 0 {
		goto b
	}
	bH = Fn1476(m)
	a = m.M
	if bH < 0 {
		goto b
	}
	bI = Fn1477(m)
	a = m.M
	if bI < 0 {
		goto b
	}
	bJ = Fn1478(m)
	a = m.M
	if bJ < 0 {
		goto b
	}
	R = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[64])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[65])))
	bN = m.Env.PyDict_SetItem(m, bK, bL, bM)
	a = m.M
	if bN < 0 {
		goto b
	}
	h = 1
	S = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[47])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[67])))
	bR = m.Env.PyDict_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		c = h
		d = 3
		goto a
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1479(m, o, b+60, b+56, b+52)
	a = m.M
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[47])))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[68])))
	bU = m.G11
	bV = m.Env.PyDict_SetItem(m, bS, bT, bU)
	a = m.M
	if -1 < bV {
		goto E
	}
	bW = m.G4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn1480(m, o, bX)
	a = m.M
	if bY != 0 {
		goto F
	}
	q = 0
	r = 11
G:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1483(m, o, cp, cq, cr)
	a = m.M
	if q == 0 {
		c = h
		d = r
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		c = h
		d = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		c = h
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = h
	d = r
	goto a
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aJ = 16
	if f == 0 {
		c = h
		d = aJ
		goto a
	}
	aK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	cd = m.Env.PyDict_SetItem(m, f, cb, cc)
	a = m.M
	if cd < 0 {
		c = h
		d = aJ
		goto a
	}
	y = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	g = Fn1484(m, ce, cf, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		goto H
	}
	k = 1
	l = 16
	goto d
F:
	x = m.G1
	Fn1481(m, x+34356, 11, x+1902)
	a = m.M
	Fn1482(m, o, b+48, b+44, b+40)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	b4 = m.G12
	b5 = m.Env.PyDict_SetItem(m, b2, b3, b4)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= b5 {
		goto I
	}
	q = aI
	r = 13
	goto G
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1472(m, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1472(m, b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1472(m, b1)
	a = m.M
	goto j
I:
	Fn1472(m, aI)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1472(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1472(m, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1483(m, o, b8, b9, ca)
	a = m.M
	goto j
H:
	ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	if p == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[47])))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	cl = m.Env.PyDict_SetItem(m, cj, ck, g)
	a = m.M
	if !(aM <= cl) {
		c = 1
		d = 16
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		aP = 1
		k = aP
		l = aP
		goto d
	}
	aQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[47])))
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74])))
	co = m.Env.PyDict_SetItem(m, cm, cn, j)
	a = m.M
	if co < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
o:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto c
	}
	cx = m.G1
	cy = m.G3
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+34351)
	a = m.M
	goto c
q:
	a4 = 0
	goto r
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, bv, b, h, q, l, bw, bx, X, by, Y, bz, Z, r, aa, bA int32
	var ab, bB, ac, s, ad, bC, ae, bD, af, t, ag, bE, ah, bF, ai, u int32
	var aj, bG, ak, bH, al, v, am, bI, an, bJ, ao, w, ap, bK, aq, bL int32
	var ar, x, as, bM, at, bN, au, y, av, bO, aw, bP, ax, z, ay, bQ int32
	var az, bR, aA, A, aB, bS, aC, bT, aD, B, aE, bU, aF, bV, aG, C int32
	var aH, bW, aI, bX, aJ, bY, c, bZ, aK, b0, aL, b1, aM, b2, aN, b3 int32
	var aO, b4, aP, b5, aQ, b6, aR, b7, aS, b8, aT, b9, aU, ca, aV, cb int32
	var d, aW, n, cc, cd, ce, aX, D, o, aY, aZ, a0, a1, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, a2, cf, S, cg, k, a3 int32
	var a4, ch, ci, cj, a5, f, ck, cl, T, U, a6, a7, a8, a9, e, g int32
	var ba, bb, bc, cm, i, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, V, p, br, bs, bt, bu int32
	var j, cn, co, cp, cq, cr, cs, ct int64
	_ = ce
	W = 0
	bv = m.G0
	b = bv - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	h = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == W {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto g
	}
	if q == 0 {
		goto f
	}
	if l2 != 0 {
		goto h
	}
	l = 0
	bw = m.G1
	bx = Fn1888(m, l3, l1+l2<<2, b+96, l, b+32, l, q, bw+60335, l)
	a = m.M
	if bx < l {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if X != 0 {
		r = X
		goto p
	}
	by = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto q
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
q:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	r = Z
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa != 0 {
		s = aa
		goto r
	}
	bA = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ab {
		goto s
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ab + 1
s:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	s = ac
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad != 0 {
		t = ad
		goto t
	}
	bC = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ae {
		goto u
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ae + 1
u:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	t = af
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag != 0 {
		u = ag
		goto v
	}
	bE = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ah {
		goto w
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah + 1
w:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	u = ai
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aj != 0 {
		v = aj
		goto x
	}
	bG = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ak {
		goto y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ak + 1
y:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	v = al
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am != 0 {
		w = am
		goto z
	}
	bI = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < an {
		goto A
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an + 1
A:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	w = ao
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap != 0 {
		x = ap
		goto B
	}
	bK = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aq {
		goto C
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aq + 1
C:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	x = ar
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as != 0 {
		y = as
		goto D
	}
	bM = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < at {
		goto E
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = at + 1
E:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	y = au
D:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av != 0 {
		z = av
		goto F
	}
	bO = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aw {
		goto G
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw + 1
G:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	z = ax
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay != 0 {
		A = ay
		goto H
	}
	bQ = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < az {
		goto I
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = az + 1
I:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	A = aA
H:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB != 0 {
		B = aB
		goto J
	}
	bS = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aC {
		goto K
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aC + 1
K:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	B = aD
J:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE != 0 {
		C = aE
		goto L
	}
	bU = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aF {
		goto M
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF + 1
M:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	C = aG
L:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH != 0 {
		E = r
		F = aH
		G = s
		H = t
		I = u
		J = v
		K = w
		L = x
		N = y
		O = z
		P = A
		Q = B
		R = C
		goto i
	}
	bW = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aI {
		goto N
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aI + 1
N:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	E = r
	F = aJ
	G = s
	H = t
	I = u
	J = v
	K = w
	L = x
	N = y
	O = z
	P = A
	Q = B
	R = C
i:
	a2 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[83])))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cf, S, cg)
	a = m.M
	if k == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
	f = k
j:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G28
	if ck == cl {
		goto P
	}
	e = 0
	g = f
	ba = b + 96 | 4
	bb = -2147483648
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	bc = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	i = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[85])))
	if i == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
S:
	be = m.Env.PyObject_Vectorcall(m, g, ba, bb, i)
	a = m.M
	if e == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if be == 0 {
		goto a
	}
	bq = be
T:
	V = 0
U:
	p = *(*int32)(unsafe.Add(a, uint32(b+32+V)))
	if p == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	bt = V + 4
	if bt != 52 {
		V = bt
		goto U
	}
	bu = bq
V:
	m.G0 = b + 160
	return bu
m:
	D = aX
W:
	o = *(*int32)(unsafe.Add(a, uint32(b+32+D)))
	if o == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	a0 = D + 4
	if a0 != 52 {
		D = a0
		goto W
	}
	a1 = m.G1
	Fn1783(m, a1+60309, 964, a1+2303)
	a = m.M
	bu = 0
	goto V
g:
	aX = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 60335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, n+88888, b)
	a = m.M
	aX = aW
	goto m
f:
	if l2 != 0 {
		goto h
	}
	bY = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bY)))
	if c < 1073741824 {
		goto X
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
Y:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
Z:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
aa:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
ab:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
ac:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
ad:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
ae:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
af:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
ag:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
ah:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
ai:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	R = d
	goto i
aj:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	if 1073741811 < c {
		goto n
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = c + 13
	goto n
ak:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = c + 11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	if c != 1073741813 {
		goto aj
	}
	goto ai
al:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = c + 10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	if c < 1073741814 {
		goto ak
	}
	goto ah
am:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = c + 9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	if c != 1073741815 {
		goto al
	}
	goto ag
an:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	if c < 1073741816 {
		goto am
	}
	goto af
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	if c != 1073741817 {
		goto an
	}
	goto ae
ap:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if c < 1073741818 {
		goto ao
	}
	goto ad
aq:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	if c != 1073741819 {
		goto ap
	}
	goto ac
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if c < 1073741820 {
		goto aq
	}
	goto ab
as:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	if c != 1073741821 {
		goto ar
	}
	goto aa
at:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	if c < 1073741822 {
		goto as
	}
	goto Z
X:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	if c != 1073741823 {
		goto at
	}
	goto Y
a:
	bp = m.G1
	Fn1783(m, bp+60309, 1011, bp+2303)
	a = m.M
	bq = 0
	goto T
O:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto au
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a4, ci)
	a = m.M
	if cj == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a5 = Fn1799(m, S)
	a = m.M
	if a5 == 0 {
		goto a
	}
	f = a5
	goto j
P:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a6 + 1
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = U
	g = T
	ba = b + 96
	bb = 1
	goto Q
R:
	if e == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2978(m *base.Module) int32 {
	a := m.M
	var ac, b, A, c, n, ad, ae, af, ag, ah, ai, aj, B, o, ak, al int32
	var C, am, an, ao, ap, D, u, aq, E, ar, as, at, au, F, d, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, G int32
	var v, aL, aM, aN, aO, aP, aQ, H, h, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, I, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, J int32
	var e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, K, p, bs, bt, bu, bv, bw, bx, by, L, q, bz, bA, bB int32
	var bC, bD, bE, bF, N, l, bG, bH, bI, bJ, bK, bL, bM, bN, O, r int32
	var bO, bP, bQ, bR, bS, bT, bU, P, s, bV, bW, bX, bY, bZ, b0, b1 int32
	var Q, t, b2, b3, b4, b5, b6, b7, b8, R, g, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, S, j, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, T, f, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, U, k, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, V int32
	var w, cT, cU, cV, cW, cX, W, X, Y, y, Z, z, aa, ab, x int32
	var cY, cZ, c0, c1 int64
	ac = m.G0
	b = ac - 144
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	n = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	B = Fn2991(m, b+76, b+80, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	D = Fn2991(m, b+72, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99]))) = D
	if D == 0 {
		goto a
	}
	u = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	E = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	F = Fn2991(m, b+68, b+80, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	G = Fn2991(m, b+64, b+80, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	H = Fn2991(m, b+60, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	cZ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	I = Fn2991(m, b+56, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	J = Fn2991(m, b+52, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	K = Fn2991(m, b+48, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = K
	if K == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	L = Fn2991(m, b+44, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	N = Fn2991(m, b+40, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	O = Fn2991(m, b+36, b+80, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = O
	if O == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	P = Fn2991(m, b+32, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169]))) = P
	if P == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	Q = Fn2991(m, b+28, b+80, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173]))) = Q
	if Q == 0 {
		goto a
	}
	t = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	R = Fn2991(m, b+24, b+80, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c0
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = c1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	S = Fn2991(m, b+20, b+80, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	T = Fn2991(m, b+16, b+80, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	U = Fn2991(m, b+12, b+80, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	V = Fn2991(m, b+8, b+80, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	W = Fn2991(m, b+4, b+80, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205]))) = W
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		x = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	y = 0
	if Y == y {
		ab = y
		goto c
	}
	x = y
b:
	m.G0 = b + 144
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = ab
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		x = A
		goto b
	}
	z = -1
	aa = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		x = z
		goto b
	}
	ab = z
	goto c
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bo, b, bp, P, Q, aa, bq, br, r, C, bs, bt, bu, D, ab int32
	var c, bv, bw, bx, by, E, bz, bA, bB, ac, ad, ae, af, ag, ah, bC int32
	var R, ai, bD, bE, F, bF, bG, aj, bH, ak, bI, bJ, q, bK, al, am int32
	var G, bL, bM, bN, an, s, ao, ap, bO, bP, w, H, aq, ar, bQ, bR int32
	var x, as, at, au, S, av, aw, T, ax, bS, U, ay, bT, bU, d, az int32
	var aA, bV, bW, i, aB, aC, V, bX, bY, bZ, b0, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, b1, b2, g, aM, aN, aO, b3, b4, t, aP, b5, b6 int32
	var j, aQ, aR, aS, aT, aU, aV, b7, b8, b9, ca, aW, aX, aY, aZ, a0 int32
	var cb, a1, cc, a2, cd, ce, h, cf, a3, cg, a4, W, ch, ci, a5, cj int32
	var ck, cl, cm, a6, u, a7, a8, cn, co, v, a9, ba, cp, cq, I, bb int32
	var bc, X, J, Y, bd, be, y, z, A, bf, bg, k, l, bh, bi, K int32
	var L, N, e, f, bj, n, o, bk, bl, p, O, bm, bn, B int32
	var cr int64
	_, _ = bu, bB
	Z = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bp = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == Z {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 42629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 89434
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+88888, b)
	a = m.M
c:
	ag = m.G1
	Fn3332(m, ag+42591, 320, ag+682)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		B = p
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		B = p
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		B = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = p
	goto f
e:
	if n == 0 {
		p = o
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		p = o
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
	goto d
a:
	bj = m.G1
	Fn3332(m, bj+42591, f, bj+682)
	a = m.M
	n = e
	o = 0
	goto e
k:
	if ah != 0 {
		goto K
	}
	bC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[212])))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		p = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[212])))
	p = bE
	goto d
L:
	ae = 0
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ae <= af {
		ah = af
		goto k
	}
	e = ae
	f = 322
	goto a
M:
	if r == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
h:
	bv = m.G11
	if c == bv {
		goto l
	}
	bw = m.G12
	if c == bw {
		goto l
	}
	bx = m.G5
	if c != bx {
		goto L
	}
l:
	by = m.G11
	ah = base.B2i32(c == by)
	goto k
i:
	if l2 != 1 {
		goto J
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c = D
	goto h
j:
	bq = m.G1
	br = Fn3411(m, l3, l1+l2<<2, b+64, b+60, l2, P, bq+42629)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if br < 0 {
		goto M
	}
	if l2 != 0 {
		c = r
		goto h
	}
	if r != 0 {
		c = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 42629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 89434
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+88888, b+32)
	a = m.M
	goto c
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto j
K:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if bF&16 != 0 {
		goto P
	}
	bG = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[213])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ak == 0 {
		goto Q
	}
	bI = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, F, aj)
	a = m.M
	q = bI
R:
	if q == 0 {
		goto m
	}
	bK = m.G1
	al = 326
	am = 0
	G = m.Env.PyObject_Repr(m, q)
	a = m.M
	if G != 0 {
		goto S
	}
	y = am
	z = q
	A = al
n:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		e = y
		f = A
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg == 0 {
		K = y
		L = z
		N = A
		goto g
	}
	e = y
	f = A
	goto a
m:
	e = 0
	f = 326
	goto a
g:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	e = K
	f = N
	goto a
b:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		e = d
		f = l
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		e = d
		f = l
		goto a
	}
	K = d
	L = k
	N = l
	goto g
o:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if aH == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
T:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		e = d
		f = V
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b4 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[215])))
	if t == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
W:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[216])))
	j = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), t)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if j == 0 {
		e = d
		f = V
		goto a
	}
	b7 = m.G11
	if j == b7 {
		goto v
	}
	b8 = m.G12
	if j == b8 {
		goto v
	}
	b9 = m.G5
	if j != b9 {
		goto X
	}
v:
	ca = m.G11
	aX = base.B2i32(j == ca)
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if aX != 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		n = d
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
	n = d
	o = c
	goto e
Z:
	if 1073741823 < H {
		goto m
	}
	aE = H + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	aF = 0
	aG = 326
	if aE != 0 {
		e = aF
		f = aG
		goto a
	}
	K = aF
	L = s
	N = aG
	goto g
P:
	bS = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[207])))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		d = U
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[207])))
	d = bU
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ab:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	V = 333
	if i == 0 {
		e = d
		f = V
		goto a
	}
	bX = m.G11
	if i == bX {
		goto y
	}
	bY = m.G12
	if i == bY {
		goto y
	}
	bZ = m.G5
	if i != bZ {
		goto ac
	}
y:
	b0 = m.G11
	aH = base.B2i32(i == b0)
	goto o
Q:
	bJ = m.Env.PyObject_GetAttr(m, F, aj)
	a = m.M
	q = bJ
	goto R
S:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[217])))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bN = m.G10
	if bM == bN {
		s = G
		goto z
	}
	an = Fn3421(m, G, bL)
	a = m.M
	if an != 0 {
		s = an
		goto z
	}
	y = am
	z = q
	A = al
	goto n
z:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto A
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[218])))
	w = m.Env.PyUnicode_Concat(m, bP, s)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if w == 0 {
		goto Z
	}
	if 1073741823 < H {
		goto B
	}
	aq = H + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	x = Fn3324(m, bR, b+68, -2147483647)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	au = 326
	if x == 0 {
		e = ar
		f = au
		goto a
	}
	S = 0
	Fn3368(m, x, S, S)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		e = S
		f = au
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	T = 0
	ax = 326
	if aw == T {
		K = T
		L = x
		N = ax
		goto g
	}
	e = T
	f = ax
	goto a
ac:
	aD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aD {
		aH = aD
		goto o
	}
	k = i
	l = 333
	goto b
D:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if X == 0 {
		e = d
		f = Y
		goto a
	}
	y = d
	z = X
	A = Y
	goto n
q:
	cb = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[209])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a2 == 0 {
		goto ad
	}
	cd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	h = cd
ae:
	if h != 0 {
		goto af
	}
	e = d
	f = 338
	goto a
V:
	X = g
	J = g
	Y = 333
	goto D
X:
	aW = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto Y
	}
	k = j
	l = 333
	goto b
ad:
	ce = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	h = ce
	goto ae
af:
	cf = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[210])))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+64))
	if a4 == 0 {
		goto ag
	}
	W = 338
	ch = m.G1
	ci = m.Env.Py_EnterRecursiveCall(m, ch+9520)
	a = m.M
	if ci != 0 {
		k = h
		l = W
		goto b
	}
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, h, a3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 != 0 {
		u = a5
		goto F
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		k = h
		l = W
		goto b
	}
	ck = m.G1
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetString(m, cm, ck+36487)
	a = m.M
	k = h
	l = W
	goto b
F:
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
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[211])))
	v = m.Env.PyNumber_Add(m, co, u)
	a = m.M
	if v != 0 {
		goto ah
	}
	X = 0
	J = u
	Y = 338
	goto D
ag:
	a6 = m.Env.PyObject_Call(m, h, a3, int32(0))
	a = m.M
	if a6 != 0 {
		u = a6
		goto F
	}
	k = h
	l = 338
	goto b
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[211])))
	I = m.Env.PyNumber_Add(m, v, cq)
	a = m.M
	if I == 0 {
		k = v
		l = 338
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		n = d
		o = I
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		n = d
		o = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = d
	o = I
	goto e
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b1, b, b2, ad, ae, az, b3, aA, b4, o, C, b5, b6, b7, D int32
	var aB, k, af, aC, b8, ag, b9, v, aD, E, ca, cb, cc, aE, aF, aG int32
	var cd, ce, cf, aH, ah, aI, aJ, aK, c, cg, aL, ch, ci, cj, aM, ck int32
	var cl, aN, cm, aO, aP, aQ, aR, p, aS, aT, cn, co, ai, aj, aU, aV int32
	var cp, F, G, ak, al, w, aW, aX, aY, aZ, a0, d, a1, a2, H, g int32
	var h, i, cq, l, a3, a4, a5, u, a6, a7, am, e, I, a8, cr, cs int32
	var a9, ba, bb, bc, an, ct, bd, cu, ao, J, K, be, L, x, j, q int32
	var n, cv, cw, bf, cx, ap, bg, aq, bh, ar, bi, N, as, bj, cy, cz int32
	var cA, bk, bl, y, bm, bn, bo, bp, cB, cC, f, bq, br, cD, cE, cF int32
	var cG, bs, bt, bu, bv, bw, bx, by, bz, at, bA, bB, bC, bD, bE, bF int32
	var bG, bH, z, A, O, P, Q, R, bI, bJ, S, T, U, V, W, bK int32
	var bL, bM, bN, bO, bP, X, bQ, bR, bS, au, av, aw, ax, Y, Z, aa int32
	var ab, bT, bU, r, s, t, bV, bW, bX, bY, ac, bZ, b0, B int32
	var cH int64
	_, _, _ = b7, cc, cj
	ay = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	b2 = m.G1
	cH = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	if l3 == ay {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 9991
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 89434
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, E+88888, b+16)
	a = m.M
a:
	aK = m.G1
	Fn3477(m, aK+9984, 1375, aK+1979)
	a = m.M
	B = 0
c:
	m.G0 = b + 96
	return B
d:
	if t == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		B = s
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		B = s
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		B = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = s
	goto c
t:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		r = Y
		s = Z
		t = aa
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		r = Y
		s = Z
		t = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = Y
	s = Z
	t = aa
	goto d
u:
	if ax == 0 {
		r = au
		s = av
		t = aw
		goto d
	}
	Y = au
	Z = av
	aa = aw
	ab = ax
	goto t
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	bS = m.G1
	Fn3477(m, bS+9984, bN, bS+1979)
	a = m.M
	au = bM
	av = 0
	aw = bO
	ax = bP
	goto u
w:
	cg = m.G5
	if c != cg {
		goto O
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL + 13808
	ch = m.G4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, aL+89139, b)
	a = m.M
P:
	aW = 0
	aX = 1376
Q:
	aY = 0
	S = aW
	T = aY
	U = aY
	V = aX
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	bM = T
	bN = V
	bO = U
	bP = S
	goto v
R:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aG, ce)
	a = m.M
	if cf != 0 {
		goto S
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = aH
T:
	aJ = 0
	bM = aI
	bN = 1376
	bO = aJ
	bP = aJ
	goto v
U:
	if o == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	aC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[220])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[221])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ag, b9)
	a = m.M
	if v == af {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	c = v
	goto w
r:
	if l2 != 1 {
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	k = D
	goto l
s:
	b3 = m.G1
	aA = 0
	b4 = Fn3620(m, l3, l1+l2<<2, b+72, b+68, l2, ad, b3+9991, aA)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b4 < aA {
		goto U
	}
	if l2 != 0 {
		k = o
		goto l
	}
	if o != 0 {
		k = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 9991
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 89434
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, C+88888, b+48)
	a = m.M
	goto a
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto s
x:
	ah = Fn3501(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	if ah != 0 {
		c = ah
		goto w
	}
	aI = 0
	goto T
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	g = H
	h = H
	i = H
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cq = Fn3722(m, d, aZ, b+92, b+84, b+88, a0)
	a = m.M
	switch cq + 1 {
	case 0:
		O = g
		P = h
		Q = i
		R = 1376
		goto A
	case 1:
		goto Y
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == a5 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	am = 0
	e = Fn3680(m, u, am, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	I = 1377
	if e == am {
		z = h
		A = I
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G20
	if a8 == cr {
		goto Z
	}
	cs = m.G21
	if a8 != cs {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		L = a9
		x = a9
		goto p
	}
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	bc = 0
	ao = bb
	J = bc
	K = bc
ab:
	if 1073741823 < ao {
		L = J
		x = K
		goto p
	}
	be = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		L = J
		x = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = J
	x = K
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = h
	q = L
ac:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x != 0 {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cv != cw {
		goto ae
	}
	if bf <= q {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(cx+q<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bg < 1073741824 {
		ar = ap
		bi = bg
		goto B
	}
	N = ap
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	y = N
	bm = q + 1
af:
	if j == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	f = m.Env.PyObject_VectorcallMethod(m, cC, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	cD = m.G11
	if f == cD {
		goto F
	}
	cE = m.G12
	if f == cE {
		goto F
	}
	cF = m.G5
	if f != cF {
		goto ah
	}
F:
	cG = m.G11
	bt = base.B2i32(f == cG)
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bt == bw {
		j = y
		q = bm
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
aj:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Y = y
	Z = l
	aa = u
	ab = l
	goto t
J:
	aZ = 0
	a0 = aR
	d = p
	goto y
O:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G9
	cl = m.G1
	if aM == ck {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[223])))
	cm = m.G22
	if aM != cm {
		goto al
	}
ak:
	aO = m.Env.PyDict_Size(m, c)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto am
	}
	ak = aO
	al = 1
	w = c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	if w != 0 {
		aZ = ak
		a0 = al
		d = w
		goto y
	}
	goto P
al:
	if aN == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aR = 0
	p = m.Env.PyObject_VectorcallMethod(m, aN, b+72, int32(-2147483647), aR)
	a = m.M
	if p != 0 {
		goto ao
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aW = aS
	aX = 1376
	goto Q
am:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + aQ
	ak = aO
	al = aQ
	w = c
	goto K
f:
	ak = F
	al = 0
	w = G
	goto K
an:
	cp = m.Env.PyObject_GetIter(m, c)
	a = m.M
	F = 0
	G = cp
	goto f
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cn = m.G21
	if aT == cn {
		goto J
	}
	co = m.G20
	if aT == co {
		goto J
	}
	ai = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aj = 0
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		F = aj
		G = ai
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		F = aj
		G = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = aj
	G = ai
	goto f
A:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		S = O
		T = P
		U = Q
		V = R
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		S = O
		T = P
		U = Q
		V = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = O
	T = P
	U = Q
	V = R
	goto j
b:
	O = l
	P = z
	Q = u
	R = A
	goto A
E:
	z = y
	A = 1378
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		bH = bE
		goto ap
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	bH = bG
ap:
	au = h
	av = bH
	aw = i
	ax = g
	goto u
aa:
	an = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	if an == 0 {
		z = h
		A = I
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	if bd == 0 {
		z = h
		A = I
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = cu
	J = -1
	K = bd
	goto ab
e:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		g = l
		h = j
		i = u
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		g = l
		h = j
		i = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	h = j
	i = u
	goto m
ad:
	as = m.T0[x].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as != 0 {
		y = as
		bm = q
		goto af
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto e
	}
	cy = m.G37
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn3521(m, bj, cz)
	a = m.M
	if cA == 0 {
		z = j
		A = I
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bi + 1
	N = ar
	goto C
ae:
	if bf <= q {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+q<<2+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bh {
		N = aq
		goto C
	}
	ar = aq
	bi = bh
	goto B
ah:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bs < 0 {
		goto E
	}
	bt = bs
	goto ai
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bz, b, bA, K, L, Z, bB, aa, bC, n, D, bD, bE, bF, E int32
	var ab, N, ac, bG, O, bH, u, ad, F, bI, bJ, bK, ae, af, ag, bL int32
	var bM, bN, ah, f, bO, ai, bP, aj, bQ, bR, g, ak, al, bS, bT, P int32
	var Q, am, an, ao, ap, v, p, aq, ar, as, c, at, au, av, aw, ax int32
	var bU, bV, ay, az, G, aA, bW, aB, R, aC, aD, w, bX, bY, bZ, b0 int32
	var aE, aF, b1, b2, b3, H, aG, S, aH, aI, aJ, T, x, y, aK, aL int32
	var d, aM, aN, b4, U, e, o, b5, b6, aO, aP, aQ, aR, aS, h, i int32
	var q, aT, b7, V, b8, z, aU, aV, b9, ca, cb, aW, aX, aY, r, s int32
	var aZ, a0, a1, j, cc, cd, W, X, a2, a3, a4, a5, a6, A, t, a7 int32
	var a8, a9, ba, bb, bc, bd, I, be, B, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, ce, bo, bp, cf, cg, ch, k, bq, br, bs, bt, bu, bv, l int32
	var J, bw, bx, by, C int32
	var ci int64
	_, _, _, _, _ = bF, bK, b0, b3, ch
	Y = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	bA = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	if l3 == Y {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 52503
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 89434
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+88888, b+48)
	a = m.M
a:
	by = m.G1
	Fn3477(m, by+52496, 1456, by+1979)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		C = l
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		C = l
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
h:
	l = 0
	goto b
e:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bv = m.G1
	Fn3477(m, bv+52496, 1462, bv+1979)
	a = m.M
	goto h
c:
	if k == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	bs = m.G1
	Fn3477(m, bs+52496, 1462, bs+1979)
	a = m.M
	goto h
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ce = Fn3691(m)
	a = m.M
	if ce != 0 {
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	bo = m.G1
	if e != 0 {
		goto L
	}
	bp = 18628
M:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo + bp
	cf = m.G38
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, bo+37992, b+32)
	a = m.M
	k = e
	goto c
v:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if q == 0 {
		l = B
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		l = B
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		l = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = B
	goto b
f:
	be = m.G1
	Fn3477(m, be+52496, I, be+1979)
	a = m.M
	B = 0
	goto v
j:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G28
	if cc == cd {
		goto N
	}
	a6 = b + 112 | 4
	A = j
	t = 0
	a7 = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	a8 = 0
	a9 = Fn3502(m, A, a6, a7, a8)
	a = m.M
	if t == a8 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if a9 != 0 {
		B = a9
		goto v
	}
	I = 1464
	goto f
l:
	a1 = m.G1
	Fn3477(m, a1+52496, 1462, a1+1979)
	a = m.M
	goto h
m:
	bO = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[226])))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aj == 0 {
		goto P
	}
	bQ = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	g = bQ
Q:
	if g != 0 {
		goto R
	}
	r = f
	s = 0
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		k = s
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
S:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto T
	}
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ag, bM)
	a = m.M
	if bN == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ah = Fn3501(m, O)
	a = m.M
	if ah == 0 {
		goto l
	}
	f = ah
	goto m
U:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
o:
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[220])))
	O = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[225])))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bG, O, bH)
	a = m.M
	if u == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		f = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	f = u
	goto m
q:
	if l2 != 1 {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	N = E
	goto o
r:
	bB = m.G1
	aa = 0
	bC = Fn3620(m, l3, l1+l2<<2, b+112, b+108, l2, K, bB+52503, aa)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC < aa {
		goto U
	}
	if l2 != 0 {
		N = n
		goto o
	}
	if n != 0 {
		N = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 52503
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 89434
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+88888, b+80)
	a = m.M
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto r
P:
	bR = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	g = bR
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto z
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = m.G28
	if bS == bT {
		goto X
	}
	v = g
	p = 0
	aq = b + 116
	ar = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	as = 0
	c = Fn3502(m, v, aq, ar, as)
	a = m.M
	if p == as {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if c == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G21
	if ax == bU {
		goto Z
	}
	bV = m.G20
	if ax != bV {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay != 2 {
		w = ay
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		aB = az
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bW
ab:
	R = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if aC <= 1073741823 {
		aI = aC
		aJ = G
		T = R
		goto C
	}
	x = G
	y = R
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		h = x
		i = y
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = x
		aS = y
		goto E
	}
	h = x
	i = y
g:
	q = Fn3746(m, h, i)
	a = m.M
	if q != 0 {
		goto ac
	}
	I = 1463
	goto f
X:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto F
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	v = P
	p = Q
	aq = b + 112
	ar = 2
	goto Y
af:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		r = d
		s = e
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		r = d
		s = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = d
	s = e
	goto n
E:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aR
	i = aS
	goto g
aa:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto G
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	e = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e != 0 {
		goto ag
	}
	bl = 0
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
	x = aJ
	y = T
	goto D
ah:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
ai:
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aH {
		x = H
		y = S
		goto D
	}
	aI = aH
	aJ = H
	T = S
	goto C
B:
	if w < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bX = m.G1
	bY = m.G38
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, bX+88972, b)
	a = m.M
	goto e
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD == 2 {
		goto ah
	}
	w = aD
	goto B
aj:
	if w < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aE = m.G1
	if w == 1 {
		goto ak
	}
	aF = 18628
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE + aF
	b1 = m.G38
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, aE+37992, b+16)
	a = m.M
	goto e
ak:
	aF = 89434
	goto al
ag:
	o = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		bl = 1
		goto t
	}
	b5 = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b6 = Fn3690(m, b5, 2)
	a = m.M
	if b6 < 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		h = e
		i = o
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = e
		i = o
		goto g
	}
	aQ = d
	aR = e
	aS = o
	goto E
ac:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[220])))
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[227])))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, V, b8)
	a = m.M
	if z == 0 {
		goto am
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		j = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aU + 1
	j = z
	goto j
am:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto H
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	I = 1464
	goto f
H:
	aW = Fn3501(m, V)
	a = m.M
	if aW != 0 {
		j = aW
		goto j
	}
	I = 1464
	goto f
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
N:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	a6 = b + 112
	A = W
	t = X
	a7 = 4
	goto O
L:
	bp = 89434
	goto M
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bX, b, c, bY, ad, ae, az, bZ, b0, n, I, b1, b2, b3, J int32
	var aA, j, aB, b4, af, b5, x, aC, K, b6, b7, b8, aD, aE, aF, b9 int32
	var ca, cb, aG, d, aH, e, y, aI, cc, aJ, f, g, cd, ce, ag, aK int32
	var cf, h, ah, aL, cg, i, aM, aN, aO, aP, ch, ci, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, cj, ck, cl, cm, cn, o, z, A, aZ, a0, ai int32
	var aj, a1, a2, p, L, l, N, a3, O, a4, a5, a6, a7, a8, a9, ba int32
	var co, q, bb, cp, cq, bc, bd, be, bf, bg, bh, B, C, cr, cs, bi int32
	var bj, bk, bl, P, k, ct, ak, cu, al, bm, bn, Q, bo, bp, bq, br int32
	var bs, am, an, D, ao, ap, bt, bu, bv, E, bw, bx, by, bz, bA, aq int32
	var ar, as, at, au, av, aw, ax, R, S, T, U, V, W, X, Y, bB int32
	var bC, r, s, F, t, Z, u, v, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, ay, aa, ab, bO, bP, w, ac, bQ, bR, bS, bT, bU, bV int32
	var bW, G int32
	var cv int64
	_, _ = b3, b8
	H = 0
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == H {
		G = H
		goto c
	}
	bY = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 13968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 89434
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+88888, b)
	a = m.M
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bW = m.G1
	Fn4649(m, bW+13939, 169, bW+1526)
	a = m.M
	G = H
c:
	m.G0 = b + 80
	return G
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		G = w
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		G = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = w
	goto c
z:
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		w = ab
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		w = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = ab
	goto b
d:
	if s == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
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
	if u == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bN = m.G1
	Fn4649(m, bN+13939, Z, bN+1526)
	a = m.M
	ay = 0
	if F == ay {
		w = ay
		goto b
	}
	aa = F
	ab = ay
	goto z
A:
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		r = R
		s = S
		F = T
		t = U
		Z = V
		u = W
		v = Y
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		r = R
		s = S
		F = T
		t = U
		Z = V
		u = W
		v = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	r = R
	s = S
	F = T
	t = U
	Z = V
	u = W
	v = Y
	goto d
B:
	if aw == 0 {
		r = aq
		s = ar
		F = as
		t = at
		Z = au
		u = av
		v = ax
		goto d
	}
	R = aq
	S = ar
	T = as
	U = at
	V = au
	W = av
	X = aw
	Y = ax
	goto A
C:
	by = 0
	if E == by {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	aq = c
	ar = e
	as = by
	at = bv
	au = 170
	av = bw
	aw = d
	ax = bx
	goto B
m:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bv = ap
	E = an
	bw = ao
	bx = am
	goto C
E:
	am = bq
	an = i
	D = h
	ao = br
	ap = bs
	goto m
n:
	bp = m.G1
	Fn4649(m, bp+13939, 170, bp+1526)
	a = m.M
	w = 0
	goto b
o:
	aH = 0
	e = m.Env.PyList_New(m, aH)
	a = m.M
	if e != 0 {
		goto P
	}
	y = 0
	R = y
	S = y
	T = y
	U = y
	V = 170
	W = aH
	X = d
	Y = y
	goto A
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto R
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aF, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aG = Fn4652(m, af)
	a = m.M
	if aG == 0 {
		goto n
	}
	d = aG
	goto o
S:
	if n == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
p:
	aB = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[229])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[230])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if x == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	d = x
	goto o
w:
	if l2 != 1 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	j = J
	goto p
x:
	bZ = m.G1
	b0 = Fn4767(m, l3, l1+l2<<2, b+64, c, b+60, l2, ad, bZ+13968, 1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b0 < 0 {
		goto S
	}
	if l2 != 0 {
		j = n
		goto p
	}
	if n != 0 {
		j = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 13968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 89434
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, I+88888, b+32)
	a = m.M
	goto a
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto x
P:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	cc = m.Env.PyDict_Size(m, c)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
V:
	f = 0
	g = aI
W:
	cd = m.Env.PyDict_Size(m, c)
	a = m.M
	if cc != cd {
		goto X
	}
	ce = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if ce == 0 {
		goto Y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		h = ag
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = cf
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		i = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = cg
aa:
	if f == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = m.G10
	if ch != ci {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		C = h
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
	C = h
F:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G10
	if cr != cs {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		P = i
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
	P = i
G:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k != 0 {
		goto ad
	}
	bq = 0
	br = P
	bs = C
	goto E
ae:
	bo = 0
	bq = k
	br = bo
	bs = bo
	goto E
H:
	am = 0
	an = i
	D = h
	ao = bk
	ap = bl
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	a3 = 0
	O = Fn4644(m, p, N, L, a3)
	a = m.M
	if l == a3 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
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
	if O == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ba + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	co = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[231])))
	if q != 0 {
		goto ag
	}
	bh = j
ah:
	B = 0
	aq = B
	ar = B
	as = O
	at = B
	au = 171
	av = B
	aw = bh
	ax = B
	goto B
ai:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
ak:
	ai = 2
	aj = b + 64
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		p = z
		L = ai
		l = A
		N = aj
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		p = z
		L = ai
		l = A
		N = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = z
	L = ai
	l = A
	N = aj
	goto e
X:
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+33398)
	a = m.M
	o = 0
	if f == o {
		bv = o
		E = g
		bw = o
		bx = o
		goto C
	}
	am = o
	an = g
	D = f
	ao = o
	ap = o
	goto m
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if f == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G28
	if cj == ck {
		goto ai
	}
	p = d
	L = -2147483647
	l = 0
	N = b + 68
	goto e
ab:
	aR = m.Env.PyObject_Str(m, h)
	a = m.M
	if aR != 0 {
		C = aR
		goto F
	}
	aS = 0
	bk = aS
	bl = aS
	goto H
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
al:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[232])))
	bc = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), q)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if bc != 0 {
		aa = O
		ab = bc
		goto z
	}
	bh = 0
	goto ah
ac:
	bj = m.Env.PyObject_Str(m, i)
	a = m.M
	if bj != 0 {
		P = bj
		goto G
	}
	bk = 0
	bl = C
	goto H
ad:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	ct = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct <= ak {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + 1
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+ak<<2))) = k
	Q = 0
v:
	if Q == 0 {
		f = h
		g = i
		goto W
	}
	goto ae
am:
	al = m.Env.PyList_Append(m, e, k)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		Q = al
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		Q = al
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = al
	goto v
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43
	if l2 == 0 {
	} else {
		d = 61
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = m.G13
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+89279, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b5, b, b6, ab, ac, aB, ad, b7, b8, q, J, b9, ca, cb, K int32
	var aC, v, aD, j, L, cc, cd, ce, aE, aF, cf, aG, cg, aH, ch, ci int32
	var e, aI, aJ, cj, ck, aK, aL, aM, N, cl, aN, ae, af, aO, cm, O int32
	var ag, P, Q, aP, R, d, w, aQ, r, h, i, cn, co, aR, cp, ah int32
	var aS, ai, aT, aU, aj, ak, aV, aW, cq, cr, cs, al, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, a4, ct, cu, a5, a6, S, a7, cv, a8, am, a9, ba int32
	var x, cw, cx, cy, cz, an, bb, bc, cA, cB, cC, T, bd, ao, be, ap int32
	var bf, bg, y, z, bh, bi, g, bj, bk, cD, aq, s, A, bl, cE, cF int32
	var bm, bn, bo, bp, bq, f, t, br, bs, bt, bu, bv, bw, cG, cH, u int32
	var bx, by, bz, ar, cI, as, cJ, at, bA, bB, U, au, bC, bD, bE, cK int32
	var bF, bG, cL, cM, cN, V, bH, bI, bJ, bK, W, X, Y, Z, av, aw int32
	var ax, ay, az, B, bL, bM, C, D, E, F, G, bN, bO, k, l, n int32
	var o, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var H, aa, b3, b4, I int32
	var cO int64
	_, _, _, _, _ = cb, ce, cz, cC, cN
	aA = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	b6 = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	if l3 == aA {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 15995
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 89434
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, L+88888, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn4649(m, b1+15962, 555, b1+1526)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		I = H
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		I = H
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = H
	goto c
b:
	b2 = m.G1
	Fn4649(m, b2+15962, 556, b2+1526)
	a = m.M
	H = aD
	goto v
P:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[233])))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto Q
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, v, aG)
	a = m.M
	e = ch
R:
	if e != 0 {
		goto S
	}
	aI = 0
	ae = aI
	af = aI
w:
	aO = 0
	k = ae
	l = af
	n = 0
	o = aO
	p = aO
d:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
T:
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aD = 0
	j = m.Env.PyList_New(m, aD)
	a = m.M
	if j != 0 {
		goto P
	}
	goto b
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto m
u:
	ad = 0
	b7 = m.G1
	b8 = Fn4767(m, l3, l1+l2<<2, b+104, ad, b+100, l2, ab, b7+15995, ad)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 < ad {
		goto T
	}
	if l2 != 0 {
		v = q
		goto m
	}
	if q != 0 {
		v = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 15995
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 89434
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+88888, b+80)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto u
Q:
	ci = m.Env.PyObject_GetAttr(m, v, aG)
	a = m.M
	e = ci
	goto R
e:
	aQ = 0
	r = R
	h = aQ
	i = aQ
W:
	if w != 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto Y
	}
	if aR <= r {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 1073741824 {
		aU = aS
		aj = ah
		goto y
	}
	ak = ah
z:
	a3 = r + 1
	c = ak
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G21
	if a4 == ct {
		goto aa
	}
	cu = m.G20
	if a4 != cu {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		x = a5
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = cv
ac:
	am = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 <= 1073741823 {
		ap = am
		bf = a9
		bg = S
		goto B
	}
	y = am
	z = S
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		f = y
		t = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = y
		bp = c
		bq = z
		goto D
	}
	f = y
	t = z
g:
	if i == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ad:
	bw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bz = 0
	if u != 0 {
		goto ae
	}
	ar = 0
	av = f
	aw = ar
	ax = bz
	ay = ar
	az = ar
	B = t
F:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	C = aw
	D = av
	E = ax
	F = ay
	G = az
af:
	if D == 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = C
	l = d
	n = E
	o = F
	p = G
	goto d
H:
	if 1073741823 < ag {
		R = O
		d = P
		w = Q
		goto e
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		R = O
		d = P
		w = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	d = P
	w = Q
	goto e
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	O = -1
	ag = cm
	P = N
	Q = aN
	goto H
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G20
	if aJ == cj {
		goto ah
	}
	ck = m.G21
	if aJ != ck {
		goto ai
	}
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aj
	}
	R = 0
	d = e
	w = 0
	goto e
ai:
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ak
	}
	ae = e
	af = 0
	goto w
aj:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	aM = 0
	O = aM
	ag = aL
	P = e
	Q = aM
	goto H
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	if aN != 0 {
		goto ag
	}
	ae = e
	af = N
	goto w
p:
	if i == 0 {
		C = W
		D = h
		E = X
		F = Y
		G = Z
		goto af
	}
	av = h
	aw = W
	ax = X
	ay = Y
	az = Z
	B = i
	goto F
I:
	W = 0
	X = bI
	Y = bJ
	Z = bK
	goto p
h:
	bH = 0
	W = c
	X = bH
	Y = bH
	Z = V
	goto p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cK = Fn4776(m)
	a = m.M
	if cK != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bF = m.G1
	if s != 0 {
		goto an
	}
	bG = 18628
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + bG
	cL = m.G38
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bF+37992, b+32)
	a = m.M
am:
	bI = s
	bJ = 0
	bK = 0
	goto I
f:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if i == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	H = j
	goto v
X:
	aV = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aV != 0 {
		a3 = r
		c = aV
		goto Z
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto f
	}
	cq = m.G37
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn4684(m, aW, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	al = 0
	bI = al
	bJ = al
	bK = al
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	ak = aj
	goto z
Y:
	if aR <= r {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		ak = ai
		goto z
	}
	aU = aT
	aj = ai
	goto y
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto al
D:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bo
	t = bq
	goto g
ab:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	y = ap
	z = bg
	goto C
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
as:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		y = ao
		z = T
		goto C
	}
	ap = ao
	bf = be
	bg = T
	goto B
A:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G38
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+88972, b)
	a = m.M
	V = 0
	goto h
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto ar
	}
	x = ba
	goto A
at:
	an = 0
	if x < an {
		V = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bb = m.G1
	if x == 1 {
		goto au
	}
	bc = 18628
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cA = m.G38
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, bb+37992, b+16)
	a = m.M
	V = an
	goto h
au:
	bc = 89434
	goto av
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	s = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s == 0 {
		bC = 0
		goto L
	}
	A = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bC = 1
		goto L
	}
	bl = 0
	cE = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn4773(m, cE, 2)
	a = m.M
	if !(bl <= cF) {
		W = bl
		X = s
		Y = g
		Z = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		f = A
		t = s
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		f = A
		t = s
		goto g
	}
	bo = A
	bp = g
	bq = s
	goto D
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cI <= as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+as<<2))) = u
	U = 0
s:
	au = 0
	if U == au {
		r = a3
		h = f
		i = t
		goto W
	}
	av = f
	aw = u
	ax = bz
	ay = au
	az = au
	B = t
	goto F
aw:
	at = m.Env.PyList_Append(m, j, u)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		U = at
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		U = at
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = at
	goto s
an:
	bG = 89434
	goto ao
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, bt, N, O, ac, P, bu, bv, o, F, bw, bx, by, G int32
	var ad, Q, ae, H, af, bz, ag, ah, v, bA, I, bB, bC, bD, ai, aj int32
	var bE, ak, al, am, an, ao, ap, c, aq, bF, R, bG, w, ar, as, bH int32
	var bI, bJ, at, h, bK, au, bL, av, bM, bN, j, J, aw, bO, bP, S int32
	var T, ax, ay, az, aA, x, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bQ, U, bR, y, aK, aL, bS, bT, bU, aM, V, aN, i, bV, aO, bW int32
	var aP, bX, bY, k, K, aQ, bZ, b0, W, X, aR, aS, aT, aU, z, r int32
	var aV, aW, b1, aX, g, aY, aZ, a0, a1, s, f, a2, b2, b3, b4, a3 int32
	var b5, b6, b7, A, a4, b8, b9, ca, cb, t, B, cc, cd, Y, Z, a5 int32
	var a6, a7, a8, a9, C, u, ba, bb, l, bc, bd, be, bf, bg, bh, D int32
	var bi, bj, bk, bl, aa, bm, d, e, bn, n, p, bo, bp, L, bq, br int32
	var E int32
	var ce int64
	_, _, _ = by, bA, bD
	ab = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bt = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	if l3 == ab {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 3609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 89434
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+88888, b)
	a = m.M
b:
	ap = m.G1
	Fn6328(m, ap+3591, 574, ap+2057)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
c:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		E = n
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		E = n
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = n
	goto d
a:
	bn = m.G1
	Fn6328(m, bn+3591, d, bn+2057)
	a = m.M
	n = 0
	p = e
	goto c
o:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[239])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[240])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if w == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		h = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	h = w
p:
	bK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[241])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if av == 0 {
		goto G
	}
	bM = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	j = bM
H:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto I
	}
	if 1073741823 < J {
		goto q
	}
	aw = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = m.G28
	if bO == bP {
		goto J
	}
	x = j
	q = 0
	aB = b + 60
	aC = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = 0
	aE = Fn6326(m, x, aB, aC, aD)
	a = m.M
	if q == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aE != 0 {
		goto L
	}
	d = 577
	e = c
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+152))
	ak = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	al = 574
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = al
		e = am
		goto a
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = al
	e = ao
	goto a
M:
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	ae = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[237])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[238])))
	if af < 1 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bz != 12 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[238]))) = ah
	v = *(*int32)(unsafe.Add(a, uint32(ag+806180+ah<<2)+2972))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bA = m.Env.PyObject_Init(m, v, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto o
l:
	if l2 != 1 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	Q = G
	goto g
m:
	P = 0
	bu = m.G1
	bv = Fn6525(m, l3, l1+l2<<2, b+56, P, b+52, l2, N, bu+3609, P)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < P {
		goto M
	}
	if l2 != 0 {
		Q = o
		goto g
	}
	if o != 0 {
		Q = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 3609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 89434
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+88888, b+32)
	a = m.M
	goto b
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
F:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto t
	}
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, as, bI)
	a = m.M
	if bJ != 0 {
		goto P
	}
	d = 577
	e = c
	goto a
t:
	at = Fn6335(m, R)
	a = m.M
	if at != 0 {
		h = at
		goto p
	}
	d = 577
	e = c
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bN = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	j = bN
	goto H
h:
	bV = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[243])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aP == 0 {
		goto Q
	}
	bX = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	k = bX
R:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto S
	}
	if 1073741823 < K {
		goto u
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = m.G28
	if bZ == b0 {
		goto T
	}
	z = k
	r = 0
	aV = b + 60
	aW = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	aX = 0
	g = Fn6326(m, z, aV, aW, aX)
	a = m.M
	if r == aX {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	s = 579
	if g == 0 {
		d = s
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	a2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[244])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[245])))
	b4 = m.Env.PyDict_SetItem(m, f, b2, b3)
	a = m.M
	if b4 < 0 {
		goto e
	}
	a3 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[246])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[247])))
	b7 = m.Env.PyDict_SetItem(m, f, b5, b6)
	a = m.M
	if b7 < 0 {
		goto e
	}
	A = m.G1
	a4 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[249])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250])))
	t = Fn6322(m, A+694912, a4, b8, c, b9, ca, cb)
	a = m.M
	if t == a4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = f
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	if B == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G28
	if cc == cd {
		goto V
	}
	a9 = b + 60
	C = g
	u = 0
	ba = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	bb = 0
	l = Fn6326(m, C, a9, ba, bb)
	a = m.M
	if u == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if l == 0 {
		d = s
		e = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= D {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	if D == 1073741823 {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		n = l
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = l
	p = c
	goto c
I:
	V = 577
	if 1073741823 < J {
		d = V
		e = c
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		d = V
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = V
	e = c
	goto a
J:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	x = S
	q = T
	aB = b + 56
	aC = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	aJ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[239])))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[242])))
	bR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, U, bR)
	a = m.M
	if y == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
	goto h
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aL, bT)
	a = m.M
	if bU != 0 {
		goto aa
	}
	d = 579
	e = c
	goto a
z:
	aM = Fn6335(m, U)
	a = m.M
	if aM != 0 {
		i = aM
		goto h
	}
	d = 579
	e = c
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Q:
	bY = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	k = bY
	goto R
S:
	aa = 579
	if 1073741823 < K {
		d = aa
		e = c
		goto a
	}
	bm = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		d = aa
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = aa
	e = c
	goto a
T:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + 1
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	z = W
	r = X
	aV = b + 56
	aW = 2
	goto U
e:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if f == 0 {
		d = s
		e = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = s
		e = c
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = s
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = s
	e = c
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + 1
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a9 = b + 56
	C = Y
	u = Z
	ba = 2
	goto W
}
func Fn7445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bA, e, ai, bB, V, bC, x, aj, ak, bD, bE, bF, al, h, bG, am int32
	var bH, an, bI, bJ, d, ao, ap, aq, bK, y, bL, bM, W, bN, bO, bP int32
	var bQ, i, bR, bS, bT, bU, bV, X, ar, as, z, at, au, av, bW, bX int32
	var R, bY, bZ, A, aw, ax, ay, b0, Y, b1, B, az, aA, b2, b3, b4 int32
	var aB, aC, aD, aE, j, b5, b6, Z, aa, aF, aG, aH, aI, C, aJ, v int32
	var aK, aL, b, aM, aN, aO, aP, aQ, b7, b8, aR, b9, ca, cb, k, aS int32
	var cc, ab, cd, D, aT, aU, ce, cf, cg, aV, p, aW, S, ch, ci, aX int32
	var aY, q, aZ, a0, c, a1, a2, a3, a4, cj, ck, cl, cm, a5, a6, a7 int32
	var r, a8, a9, cn, co, ba, cp, cq, cr, l, bb, cs, ac, ct, E, bc int32
	var bd, cu, cv, cw, be, s, bf, T, cx, cy, bg, bh, t, bi, bj, n int32
	var bk, bl, bm, bn, F, bo, bp, o, bq, ad, ae, af, ag, w, G, H int32
	var I, J, br, bs, K, L, N, O, bt, bu, P, u, U, bv, bw, bx int32
	var ah, f, g, by, bz, Q int32
	bA = m.G0
	e = bA - 16
	m.G0 = e
	ai = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[251])))
	V = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[252])))
	bC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bB, V, bC)
	a = m.M
	if x == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		h = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	h = x
k:
	bG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[253])))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if an == 0 {
		goto O
	}
	bI = m.T0[an].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	d = bI
P:
	if d != 0 {
		goto Q
	}
	ao = 0
	ad = h
	ae = ao
	af = ao
	ag = 368
l:
	w = ad
	G = ae
	H = af
	I = ag
	J = 0
f:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if J == 0 {
		P = G
		u = H
		U = I
		goto g
	}
	K = G
	L = H
	N = I
	O = J
n:
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		P = K
		u = L
		U = N
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		P = K
		u = L
		U = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = K
	u = L
	U = N
g:
	if u == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	bx = m.G1
	Fn7350(m, bx+57022, U, bx+2462)
	a = m.M
	ah = 0
	if P == ah {
		Q = ah
		goto c
	}
	f = ah
	g = P
a:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		Q = f
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		Q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Q = f
c:
	m.G0 = e + 16
	return Q
o:
	Q = 0
	goto c
b:
	bq = m.G1
	Fn7350(m, bq+57022, o, bq+2462)
	a = m.M
	goto o
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto p
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ak, bE)
	a = m.M
	if bF != 0 {
		goto R
	}
	o = 368
	goto b
p:
	al = Fn7352(m, V)
	a = m.M
	if al != 0 {
		h = al
		goto k
	}
	o = 368
	goto b
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
O:
	bJ = m.Env.PyObject_GetAttr(m, h, am)
	a = m.M
	d = bJ
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bK = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[254])))
	bL = m.G5
	if y != bL {
		goto S
	}
	bM = m.G5
	if d != bM {
		goto d
	}
	z = 0
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if z == 0 {
		goto T
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bX
	R = 369
	bY = m.G59
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	A = Fn7342(m, bZ, e+12, -2147483647)
	a = m.M
	if A == av {
		o = R
		goto b
	}
	Fn7423(m, A, 0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		o = R
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		o = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = R
	goto b
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G28
	if b5 == b6 {
		goto U
	}
	C = j
	aJ = e + 12
	v = 0
	aK = -2147483648
V:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	b = Fn7342(m, C, aJ, aK)
	a = m.M
	if v == aL {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if b != 0 {
		goto W
	}
	o = 371
	goto b
t:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = m.G1
	Fn7350(m, aE+57022, 368, aE+2462)
	a = m.M
	goto o
d:
	i = m.Env.PyObject_RichCompare(m, d, y, int32(3))
	a = m.M
	if i == 0 {
		goto t
	}
	bR = m.G11
	if i == bR {
		goto v
	}
	bS = m.G12
	if i == bS {
		goto v
	}
	bT = m.G5
	if i != bT {
		goto X
	}
v:
	bU = m.G11
	X = base.B2i32(i == bU)
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if X < 0 {
		goto t
	}
	z = X
	goto e
S:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G27
	if W == bN {
		goto d
	}
	bO = m.G26
	if W != bO {
		goto Z
	}
	if d != y {
		goto d
	}
	z = 0
	goto e
Z:
	bP = m.G10
	if W != bP {
		goto d
	}
	if d == y {
		z = 0
		goto e
	}
	bQ = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(bQ == 0)
	goto e
X:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = bV
	goto Y
T:
	ay = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[251])))
	Y = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[256])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Y, b1)
	a = m.M
	if B == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		j = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
	j = B
	goto i
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aA, b3)
	a = m.M
	if b4 != 0 {
		goto ab
	}
	o = 371
	goto b
x:
	aB = Fn7352(m, Y)
	a = m.M
	if aB != 0 {
		j = aB
		goto i
	}
	o = 371
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	C = Z
	aJ = e + 8
	v = aa
	aK = 1
	goto V
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = m.G9
	b8 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[257])))
	if aQ == b7 {
		goto ae
	}
	b9 = m.G22
	if aQ != b9 {
		goto af
	}
ae:
	ca = Fn7340(m, b, aR)
	a = m.M
	k = ca
ag:
	if k != 0 {
		goto ah
	}
	bo = 373
ai:
	bp = m.G1
	Fn7350(m, bp+57022, bo, bp+2462)
	a = m.M
	f = 0
	g = b
	goto a
af:
	cb = m.Env.PyObject_GetItem(m, b, aR)
	a = m.M
	k = cb
	goto ag
ah:
	aS = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[251])))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[258])))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ab, cd)
	a = m.M
	if D == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		p = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aT + 1
	p = D
z:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[259])))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[260])))
	ci = m.Env.PyObject_GetOptionalAttr(m, p, ch, e+8)
	a = m.M
	if ci != 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		q = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
	q = S
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	c = Fn7446(m, k, q)
	a = m.M
	if c != 0 {
		goto al
	}
	K = b
	L = q
	N = 373
	O = k
	goto n
C:
	K = b
	L = 0
	N = 373
	O = k
	goto n
aj:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto am
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aU, cf)
	a = m.M
	if cg == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aV = Fn7352(m, ab)
	a = m.M
	if aV == 0 {
		goto C
	}
	p = aV
	goto z
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aY != 0 {
		q = aY
		goto A
	}
	w = p
	G = b
	H = 0
	I = 373
	J = k
	goto f
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cj = m.G11
	if c == cj {
		goto F
	}
	ck = m.G12
	if c == ck {
		goto F
	}
	cl = m.G5
	if c != cl {
		goto an
	}
F:
	cm = m.G11
	a7 = base.B2i32(c == cm)
ao:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 != 0 {
		goto ap
	}
	if 1073741823 < r {
		goto G
	}
	a8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = m.G9
	co = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[261])))
	if a9 == cn {
		goto aq
	}
	cp = m.G22
	if a9 != cp {
		goto ar
	}
aq:
	cq = Fn7340(m, b, ba)
	a = m.M
	l = cq
as:
	if l != 0 {
		goto at
	}
	bo = 374
	goto ai
an:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto ao
	}
	ad = c
	ae = b
	af = a5
	ag = 373
	goto l
ar:
	cr = m.Env.PyObject_GetItem(m, b, ba)
	a = m.M
	l = cr
	goto as
ap:
	if 1073741823 < r {
		f = c
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		f = c
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		f = c
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = b
	goto a
at:
	bb = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[251])))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[258])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ac, ct)
	a = m.M
	if E == 0 {
		goto au
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		s = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	s = E
H:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[259])))
	cx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[262])))
	cy = m.Env.PyObject_GetOptionalAttr(m, s, cx, e+8)
	a = m.M
	if cy != 0 {
		goto av
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		t = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
	t = T
I:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	n = Fn7446(m, l, t)
	a = m.M
	if n != 0 {
		goto aw
	}
	w = l
	G = b
	H = 0
	I = 374
	J = t
	goto f
K:
	ad = l
	ae = b
	af = 0
	ag = 374
	goto l
au:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ax
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, bd, cv)
	a = m.M
	if cw == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	be = Fn7352(m, ac)
	a = m.M
	if be == 0 {
		goto K
	}
	s = be
	goto H
av:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh != 0 {
		t = bh
		goto I
	}
	w = l
	G = b
	H = s
	I = 374
	J = 0
	goto f
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(F <= 1073741823) {
		f = n
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
	if F == 1073741823 {
		f = n
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		f = n
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = n
	g = b
	goto a
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, Z, bs, w, aa, H, ab, I, ac, bt, bu, J, ad, K, ae int32
	var x, bv, bw, bx, by, bz, af, L, N, ag, bA, ah, ai, O, i, j int32
	var bB, bC, bD, bE, aj, bF, ak, bG, al, am, bH, P, bI, o, an, ao int32
	var bJ, bK, bL, ap, bM, Q, bN, p, aq, ar, bO, bP, bQ, as, e, bR int32
	var bS, R, S, at, au, av, aw, k, q, ax, ay, y, az, aA, aB, aC int32
	var aD, aE, aF, bT, T, bU, r, aG, aH, bV, bW, bX, aI, d, bY, aJ int32
	var bZ, aK, b0, b1, f, z, aL, b2, b3, U, V, aM, aN, aO, aP, s int32
	var aQ, l, aR, b4, b5, A, aS, aT, aU, aV, aW, aX, aY, aZ, a0, W int32
	var a1, g, b6, b7, X, Y, a2, a3, a4, a5, n, t, a6, a7, B, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, c, bh, h, C, bi, bj, D, bk int32
	var bl, u, E, b8, b9, ca, F, bm, bn, G, bo, bp, bq, v int32
	var cb int64
	_, _ = bx, ca
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto m
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto n
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 56772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 18628
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, x+88888, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	bq = m.G1
	Fn7499(m, bq+56763, 296, bq+2191)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 56772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, E+88888, b+32)
	a = m.M
	goto c
I:
	u = i + 2
	goto b
J:
	u = i + 3
	goto b
f:
	bF = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[265])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != bF {
		goto K
	}
	bH = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[266])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, al, P, bI)
	a = m.M
	if o == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		g = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	g = o
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G28
	if b6 == b7 {
		goto M
	}
	n = 0
	t = g
	a6 = b + 68
	a7 = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	B = Fn7493(m, t, a6, a7)
	a = m.M
	if n == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if B != 0 {
		goto O
	}
	c = 299
a:
	bh = m.G1
	Fn7499(m, bh+56763, c, bh+2191)
	a = m.M
	h = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		v = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		v = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = h
	goto e
q:
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto P
	}
	L = l2
	N = b + 56 + l2<<2
	ag = af
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if bA == 0 {
		u = L
		goto b
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto Q
	}
	O = ah
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = O
	j = b + 56 + O<<2
R:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		u = i
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bC != 0 {
		goto S
	}
	u = i + 1
	goto b
F:
	by = m.G1
	bz = Fn7624(m, l3, aa, b+64, b+56, l2, w, by+56772)
	a = m.M
	if bz < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bt = m.G1
	bu = Fn7624(m, l3, aa, b+64, b+56, l2, w, bt+56772)
	a = m.M
	if bu < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
G:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto n
S:
	bD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bD == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bE == 0 {
		goto J
	}
	aj = i + 4
	if aj != 2 {
		i = aj
		j = j + 16
		goto R
	}
	goto f
K:
	bM = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[267])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, al, Q, bN)
	a = m.M
	if p == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		e = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	e = p
r:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G28
	if bR == bS {
		goto Y
	}
	k = 0
	q = e
	ax = b + 68
	ay = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = Fn7493(m, q, ax, ay)
	a = m.M
	if k == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if y != 0 {
		goto aa
	}
	c = 301
	goto a
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ao, bK)
	a = m.M
	if bL != 0 {
		goto ab
	}
	c = 299
	goto a
t:
	ap = Fn7512(m, P)
	a = m.M
	if ap != 0 {
		g = ap
		goto o
	}
	c = 299
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto u
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	c = 301
	goto a
u:
	as = Fn7512(m, Q)
	a = m.M
	if as != 0 {
		e = as
		goto r
	}
	c = 301
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Y:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	k = S
	q = R
	ax = b + 64
	ay = 2
	goto Z
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[265])))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[268])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if r == 0 {
		goto af
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		d = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
	d = r
x:
	bY = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[269])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aK == 0 {
		goto ag
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	f = b0
ah:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto ai
	}
	if 1073741823 < z {
		goto y
	}
	aL = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = m.G28
	if b2 == b3 {
		goto aj
	}
	s = f
	aQ = b + 68
	l = 0
	aR = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	A = Fn7493(m, s, aQ, aR)
	a = m.M
	if l == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if A != 0 {
		goto al
	}
	c = 302
	goto a
af:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto A
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aH, bW)
	a = m.M
	if bX != 0 {
		goto am
	}
	c = 302
	goto a
A:
	aI = Fn7512(m, T)
	a = m.M
	if aI != 0 {
		d = aI
		goto x
	}
	c = 302
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ag:
	b1 = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	f = b1
	goto ah
ai:
	W = 302
	if 1073741823 < z {
		c = W
		goto a
	}
	a1 = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = W
	goto a
aj:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	s = U
	aQ = b + 64
	l = V
	aR = 3
	goto ak
al:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		h = aY
		goto g
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	h = a0
	goto g
M:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	n = Y
	t = X
	a6 = b + 64
	a7 = 2
	goto N
O:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		h = be
		goto g
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	h = bg
	goto g
}
func Fn8116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Y, bm, z, Z, N, aa, O, ab, P, bn, bo, Q, ac, R int32
	var ad, A, bp, bq, br, S, bs, bt, ae, T, U, af, bu, ag, ah, V int32
	var k, l, bv, bw, bx, by, ai, aj, B, bz, C, ak, bA, al, am, p int32
	var bB, bC, an, ao, ap, aq, ar, c, as, bD, D, bE, at, bF, au, bG int32
	var bH, f, n, av, q, bI, bJ, bK, bL, r, bM, bN, g, aw, ax, ay int32
	var az, aA, aB, bO, bP, bQ, bR, aC, aD, W, aE, aF, aG, aH, aI, aJ int32
	var h, aK, aL, bS, bT, E, aM, aN, aO, aP, F, bU, bV, s, aQ, aR int32
	var bW, aS, bX, aT, bY, bZ, i, b0, b1, aU, aV, aW, G, b2, b3, t int32
	var aX, aY, b4, b5, b6, aZ, X, b7, a0, b8, b9, j, ca, cb, a1, a2 int32
	var a3, cc, cd, a4, a5, a6, u, v, a7, a8, d, e, a9, o, w, ba int32
	var bb, H, bc, bd, I, be, bf, x, J, ce, cf, cg, K, bg, bh, L int32
	var bi, bj, bk, y int32
	var ch int64
	_, _, _ = br, bB, cg
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Y = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	ch = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto j
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 8185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+88888, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	bk = m.G1
	Fn7925(m, bk+8167, 769, bk+2114)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 8185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, J+88888, b+32)
	a = m.M
	goto c
C:
	x = k + 2
	goto b
D:
	x = k + 3
	goto b
f:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[273])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[274])))
	if ak < 1 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bA != 12 {
		goto l
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[274]))) = am
	p = *(*int32)(unsafe.Add(a, uint32(al+820964+am<<2)+3152))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bB = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		D = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = bD
F:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[275])))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto G
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, D, at)
	a = m.M
	f = bG
H:
	n = 770
	if f == 0 {
		d = c
		e = n
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
I:
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276])))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	r = Fn7931(m, q+718420, bI, c, bJ, bK, bL)
	a = m.M
	if r == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483645), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		d = c
		e = n
		goto a
	}
	bO = m.G11
	if g == bO {
		goto p
	}
	bP = m.G12
	if g == bP {
		goto p
	}
	bQ = m.G5
	if g != bQ {
		goto K
	}
p:
	bR = m.G11
	aH = base.B2i32(g == bR)
L:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
N:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if E != 0 {
		goto O
	}
	d = c
	e = 772
a:
	a9 = m.G1
	Fn7925(m, a9+8167, e, a9+2114)
	a = m.M
	o = 0
	w = d
s:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		y = o
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		y = o
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		y = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = o
	goto e
u:
	ae = (2 - l2) & 3
	if ae == 0 {
		V = l2
		goto P
	}
	T = l2
	U = b + 56 + l2<<2
	af = ae
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if bu == 0 {
		x = T
		goto b
	}
	ag = T + 1
	ah = af + -1
	if ah != 0 {
		T = ag
		U = U + 4
		af = ah
		goto Q
	}
	V = ag
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = V
	l = b + 56 + V<<2
R:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv == 0 {
		x = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bw != 0 {
		goto S
	}
	x = k + 1
	goto b
z:
	S = 0
	bs = m.G1
	bt = Fn8017(m, l3, Z, b+64, S, b+56, l2, z, bs+8185, S)
	a = m.M
	if bt < S {
		goto c
	}
	goto u
j:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bn = m.G1
	bo = Fn8017(m, l3, Z, b+64, P, b+56, l2, z, bn+8185, P)
	a = m.M
	if bo < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto k
S:
	bx = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bx == 0 {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if by == 0 {
		goto D
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto R
	}
	goto f
l:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+152))
	an = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if an != 0 {
		c = an
		goto E
	}
	ao = 769
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		d = ap
		e = ao
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	d = ar
	e = ao
	goto a
G:
	bH = m.Env.PyObject_GetAttr(m, D, at)
	a = m.M
	f = bH
	goto H
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		d = c
		e = v
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		d = c
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = v
	goto a
J:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		d = c
		e = n
		goto a
	}
	W = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		aF = W
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		d = c
		e = n
		goto a
	}
	aF = aE
X:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		d = c
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = n
	goto a
K:
	aC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aC {
		aH = aC
		goto L
	}
	u = g
	v = 770
	goto i
M:
	bW = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[282])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aT == 0 {
		goto Y
	}
	bY = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, h, aS)
	a = m.M
	i = bY
Z:
	if i != 0 {
		goto aa
	}
	d = c
	e = 774
	goto a
O:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	F = 773
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[283])))
	s = Fn7929(m, bV)
	a = m.M
	if s == 0 {
		d = c
		e = F
		goto a
	}
	Fn8051(m, s, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		d = c
		e = F
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		d = c
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = c
	e = F
	goto a
Y:
	bZ = m.Env.PyObject_GetAttr(m, h, aS)
	a = m.M
	i = bZ
	goto Z
aa:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[284])))
	aU = Fn8089(m, i, b1)
	a = m.M
	if !(0 <= aU) {
		u = i
		v = 774
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if aU == 0 {
		goto ab
	}
	G = 775
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[283])))
	t = Fn7929(m, b3)
	a = m.M
	if t == 0 {
		d = c
		e = G
		goto a
	}
	Fn8051(m, t, 0)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		d = c
		e = G
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		d = c
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = c
	e = G
	goto a
ab:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[285])))
	if b5 == 0 {
		goto x
	}
	b6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[282])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if a0 == 0 {
		goto ac
	}
	b8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, X, aZ)
	a = m.M
	j = b8
ad:
	if j != 0 {
		goto ae
	}
	d = c
	e = 776
	goto a
x:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		o = a4
		w = c
		goto s
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	o = a6
	w = c
	goto s
ac:
	b9 = m.Env.PyObject_GetAttr(m, X, aZ)
	a = m.M
	j = b9
	goto ad
ae:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[286])))
	a1 = Fn8062(m, j, cb, 1)
	a = m.M
	if !(0 <= a1) {
		u = j
		v = 776
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a1 != 0 {
		goto x
	}
	cc = m.G50
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Fn8051(m, cd, 0)
	a = m.M
	d = c
	e = 776
	goto a
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bx, b, by, H, I, Z, J, bz, bA, k, y, bB, bC, bD, z int32
	var aa, h, ab, bE, K, bF, s, ac, bG, A, bH, bI, bJ, ad, ae, af int32
	var ag, bK, bL, bM, L, bN, N, t, ah, bO, bP, bQ, ai, bR, aj, bS int32
	var bT, c, ak, bU, bV, bW, bX, al, am, an, ao, ap, aq, ar, l, bY int32
	var O, n, bZ, as, P, at, Q, au, b0, o, e, d, av, b1, R, b2 int32
	var u, aw, ax, b3, b4, b5, ay, f, b6, az, b7, aA, b8, b9, q, ca int32
	var cb, S, T, aB, aC, aD, aE, v, r, aF, aG, B, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, w, cc, p, i int32
	var cd, aX, ce, cf, cg, ch, ci, U, aY, V, aZ, cj, a0, W, a1, ck int32
	var cl, X, cm, C, a2, D, a3, a4, a5, E, a6, a7, a8, a9, ba, bb int32
	var bc, F, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, g int32
	var bq, br, bs, bt, j, G, bu, bv, bw, x int32
	var cn int64
	_, _ = bD, bJ
	Y = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	by = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == Y {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 49663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, A+88888, b)
	a = m.M
c:
	bw = m.G1
	Fn7925(m, bw+49646, 1194, bw+2114)
	a = m.M
	x = 0
f:
	m.G0 = b + 64
	return x
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		x = j
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		x = j
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		x = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = j
	goto f
b:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		j = br
		goto e
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	j = bt
	goto e
v:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
a:
	bq = m.G1
	Fn7925(m, bq+49646, g, bq+2114)
	a = m.M
	j = 0
	goto e
w:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	g = bp
	goto a
L:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		g = ak
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1195
	if bm != 0 {
		g = bn
		goto a
	}
	bo = c
	bp = bn
	goto w
M:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = bY
N:
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	if n == 0 {
		goto O
	}
	bZ = m.G5
	if n != bZ {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if as != 0 {
		O = as
		goto N
	}
	P = 0
	o = P
	e = P
	d = P
Q:
	av = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[278])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[288])))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, R, b2)
	a = m.M
	if u == 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		f = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	f = u
x:
	b6 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[289])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aA == 0 {
		goto S
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, h, az)
	a = m.M
	q = b8
T:
	if q == 0 {
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G28
	if ca == cb {
		goto V
	}
	v = f
	r = 0
	aF = b + 60
	aG = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	B = Fn7937(m, v, aF, aG)
	a = m.M
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if B == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if d == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if e == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto b
	}
	goto v
g:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		j = ap
		goto e
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	j = ar
	goto e
m:
	bQ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[289])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aj == 0 {
		goto X
	}
	bS = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	c = bS
Y:
	ak = 1195
	if c == 0 {
		g = ak
		goto a
	}
	bU = m.G11
	if c == bU {
		goto B
	}
	bV = m.G12
	if c == bV {
		goto B
	}
	bW = m.G5
	if c != bW {
		goto Z
	}
B:
	bX = m.G11
	am = base.B2i32(c == bX)
aa:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto C
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if am != 0 {
		goto M
	}
	goto g
D:
	if 1073741823 < N {
		goto E
	}
	ah = N + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bO = m.G5
	if t != bO {
		goto m
	}
	goto g
ab:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto F
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ag, bL)
	a = m.M
	if bM != 0 {
		goto ac
	}
	g = 1195
	goto a
ad:
	af = ac + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	N = af
	t = s
	goto D
ae:
	if k == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
n:
	ab = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[278])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[288])))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bE, K, bF)
	a = m.M
	if s == 0 {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac < 1073741824 {
		goto ad
	}
	bG = m.G5
	if s != bG {
		goto m
	}
	goto g
t:
	if l2 != 1 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	h = z
	goto n
u:
	J = 0
	bz = m.G1
	bA = Fn8017(m, l3, l1+l2<<2, b+56, J, b+52, l2, H, bz+49663, J)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < J {
		goto ae
	}
	if l2 != 0 {
		h = k
		goto n
	}
	if k != 0 {
		h = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 49663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 89434
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+88888, b+32)
	a = m.M
	goto c
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto u
F:
	L = Fn7944(m, K)
	a = m.M
	if L != 0 {
		goto ah
	}
	g = 1195
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bN
	t = L
	goto D
E:
	bP = m.G5
	if t == bP {
		goto g
	}
	goto m
X:
	bT = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	c = bT
	goto Y
Z:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto L
	}
	am = al
	goto aa
P:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
aj:
	b0 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	e = b0
	d = Q
	goto Q
d:
	w = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cc = m.G54
	if w == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int32)(unsafe.Add(a, uint32(cc)))
	if p != i {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	D = w
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = o
	if E == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb == 0 {
		goto v
	}
	goto b
R:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto am
	}
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ax, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	ay = Fn7944(m, R)
	a = m.M
	if ay == 0 {
		goto d
	}
	f = ay
	goto x
S:
	b9 = m.Env.PyObject_GetAttr(m, h, az)
	a = m.M
	q = b9
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
V:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
an:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	v = S
	r = T
	aF = b + 56
	aG = 2
	goto W
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = o
	if F == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if d == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bh = 1198
	if e == 0 {
		g = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		g = bh
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	bk = 1198
	if bj == 0 {
		bo = e
		bp = bk
		goto w
	}
	g = bk
	goto a
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	if aX&67108864 == 0 {
		goto ap
	}
	ce = Fn7942(m, p, i)
	a = m.M
	X = ce
H:
	if X == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+88))
	C = cm
I:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = a2
	if C == a2 {
		goto o
	}
	D = C
	goto al
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if -1 < cg {
		goto i
	}
	if -1 < aX {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if ch&1073741824 == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ci&64 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if U == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aY < 1 {
		goto h
	}
	V = U + 16
	aZ = aY
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if cj == i {
		C = w
		goto I
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto h
	}
	V = V + 4
	aZ = a0
	goto ar
i:
	cl = m.Env.PyErr_GivenExceptionMatches(m, p, i)
	a = m.M
	X = cl
	goto H
aq:
	W = p
as:
	if W == 0 {
		goto at
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a1 != i {
		W = a1
		goto as
	}
	C = w
	goto I
at:
	ck = m.G18
	X = base.B2i32(i == ck)
	goto H
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ak, bF, W, X, al, Y, am, Z, bG, bH, an, bI, ao, bJ int32
	var ap, aa, bK, F, bL, bM, bN, G, aq, ar, H, as, ab, ac, at, bO int32
	var au, bP, av, f, bQ, aw, c, bR, ax, j, bS, ay, az, aA, bT, bU int32
	var bV, I, aB, aC, aD, k, aE, bW, bX, aF, A, aG, aH, aI, bY, bZ int32
	var g, aJ, aK, aL, aM, b0, b1, aN, b2, b3, b4, b5, aO, aP, b6, b7 int32
	var aQ, aR, aS, d, aT, ad, b8, aU, aV, B, b9, i, aW, aX, aY, ca int32
	var cb, l, ae, aZ, a0, a1, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, a2, a3, cp, n, e, a4, af, cq, a5, a6, C, cr, ag int32
	var a7, a8, a9, ba, J, cs, ct, cu, cv, cw, bb, bc, bd, be, cx, ah int32
	var bf, cy, cz, o, K, bg, bh, bi, p, q, r, s, bj, bk, t, u int32
	var bl, L, N, O, P, bm, bn, bo, bp, bq, br, v, w, x, Q, R int32
	var S, bs, bt, T, D, bu, ai, y, z, bv, bw, aj, bx, h, U, by int32
	var bz, V, bA, bB, E int32
	var cA, cB, cC, bC, bD int64
	var cD float64
	_, _, _, _, _ = bN, bS, bV, co, cw
	bE = m.G0
	b = bE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ak = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	cA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	if l3 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto i
	}
	if W == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 13827
	bS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	ay = j + 4318
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 1 {
		goto L
	}
	az = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	if l2 < 1 {
		goto N
	}
	aA = j + 18628
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, j+88888, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	aD = m.G1
	Fn8555(m, aD+13814, 492, aD+2168)
	a = m.M
	E = 0
e:
	m.G0 = b + 112
	return E
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		E = h
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		E = h
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		E = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = h
	goto e
l:
	bx = m.G1
	Fn8555(m, bx+13814, aj, bx+2168)
	a = m.M
	h = aw
	goto b
P:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto Q
	}
	if 1073741823 < k {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 2
s:
	aE = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aF = 0
	A = m.Env.PyObject_VectorcallMethod(m, bX, b+96, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if A != 0 {
		goto R
	}
	L = 494
	N = aF
	O = c
	P = 0
S:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		v = L
		w = N
		x = P
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		v = L
		w = N
		x = P
		goto f
	}
	bo = L
	bp = N
	bq = O
	br = P
T:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	v = bo
	w = bp
	x = br
f:
	if x == 0 {
		T = v
		D = w
		goto m
	}
	Q = v
	R = w
	S = x
U:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		T = Q
		D = R
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		T = Q
		D = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = Q
	D = R
m:
	bu = m.G1
	Fn8555(m, bu+13814, T, bu+2168)
	a = m.M
	ai = 0
	if D == ai {
		h = ai
		goto b
	}
	y = ai
	z = D
n:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		h = y
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		h = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = y
	goto b
g:
	bQ = m.G1
	aw = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[292])))
	ax = m.Env.PySequence_Contains(m, c, bR)
	a = m.M
	if aw <= ax {
		goto P
	}
	aj = 493
	goto l
p:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto u
	case 1:
		goto V
	default:
		goto I
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	Z = 0
	bG = m.G1
	bH = Fn8685(m, l3, l1+l2<<2, b+96, Z, b+88, l2, W, bG+13827, Z)
	a = m.M
	if bH < Z {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		aa = an
		goto W
	}
	bI = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ao {
		goto X
	}
	bJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ao + 1
X:
	ap = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aa = ap
W:
	if l2 != 0 {
		f = aa
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK != 0 {
		f = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F + 13827
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F + 89434
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, F+88888, b+64)
	a = m.M
	goto i
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	goto q
H:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	goto r
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	if ab != 0 {
		f = ab
		goto g
	}
	bO = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < au {
		goto ab
	}
	bP = m.G12
	*(*int32)(unsafe.Add(a, uint32(bP))) = au + 1
ab:
	av = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	f = av
	goto g
V:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	ab = H
	goto u
J:
	ay = j + 5029
	goto K
L:
	az = 1
	goto M
N:
	aA = j + 89434
	goto O
a:
	bl = m.G1
	Fn8555(m, bl+13814, t, bl+2168)
	a = m.M
	y = 0
	z = u
	goto n
h:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		v = p
		w = q
		x = s
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		v = p
		w = q
		x = s
		goto f
	}
	bo = p
	bp = q
	bq = r
	br = s
	goto T
v:
	if bb == 0 {
		goto ad
	}
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		o = bc
		goto o
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	o = be
o:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
af:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = c
	y = K
	z = g
	goto n
w:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if ad == 0 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if b8 == 0 {
		goto x
	}
	aU = 499
	aV = m.G5
	B = m.Env.PySlice_New(m, aV, d, aV)
	a = m.M
	if B == 0 {
		t = aU
		u = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if i == 0 {
		t = aU
		u = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G26
	cb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[296])))
	if aY != ca {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		e = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
	e = l
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	if af == 0 {
		goto A
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cq == 0 {
		goto A
	}
	a5 = 499
	a6 = m.G5
	C = m.Env.PySlice_New(m, e, a6, a6)
	a = m.M
	if C == 0 {
		p = a5
		q = d
		r = e
		s = i
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if ag == 0 {
		p = a5
		q = d
		r = e
		s = i
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if J != 0 {
		goto ai
	}
	L = 499
	N = d
	O = ag
	P = i
	goto S
Q:
	if 1073741823 < k {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
aj:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aQ = m.Env.PyObject_VectorcallMethod(m, b7, b+96, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if aQ != 0 {
		d = aQ
		goto w
	}
	aj = 498
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	aI = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bZ, b+96, int32(-2147483645), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if g == 0 {
		aj = 494
		goto l
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[297])))
	aN = Fn8743(m, g, b1)
	a = m.M
	if !(0 <= aN) {
		t = 495
		u = g
		goto a
	}
	if aN == 0 {
		d = g
		goto w
	}
	b2 = m.G11
	if f == b2 {
		goto G
	}
	b3 = m.G12
	if f == b3 {
		goto G
	}
	b4 = m.G5
	if f != b4 {
		goto ak
	}
G:
	b5 = m.G11
	bb = base.B2i32(f == b5)
	goto v
ak:
	aO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aO {
		bb = aO
		goto v
	}
	t = 496
	u = g
	goto a
c:
	if n != 0 {
		e = n
		goto z
	}
	Q = 499
	R = d
	S = i
	goto U
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 != 0 {
		goto am
	}
	a3 = a2
an:
	cp = m.Env.PyLong_FromLong(m, a3+1)
	a = m.M
	n = cp
	goto c
x:
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = m.G1
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, cl+52105, b+32)
	a = m.M
	t = 499
	u = d
	goto a
ag:
	ch = m.G27
	if aY != ch {
		goto ao
	}
	cD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_add(cD, float64(1)))
	a = m.M
	n = ci
	goto c
ah:
	a0 = ae & 2
	a1 = int32(uint32(ae) >> 3)
	if a1 == 1 {
		goto al
	}
	if a1 != 2 {
		goto ap
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = cB<<30 | cC
	if a0 != 0 {
		goto aq
	}
	bD = bC
ar:
	cc = m.Env.PyLong_FromLongLong(m, bD+1)
	a = m.M
	n = cc
	goto c
ap:
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = cg
	goto c
aq:
	bD = 0 - bC
	goto ar
ao:
	cj = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = cj
	goto c
am:
	a3 = 0 - a2
	goto an
ai:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	y = J
	z = d
	goto n
A:
	cs = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = m.G1
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+52105, b+48)
	a = m.M
	p = 499
	q = d
	r = e
	s = i
	goto h
ad:
	cx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[298])))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		o = ah
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[298])))
	o = cz
	goto o
ae:
	bh = 0
	bi = 496
	if o == bh {
		t = bi
		u = g
		goto a
	}
	p = bi
	q = g
	r = o
	s = bh
	goto h
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, d, bb, T, D, E, U, F, V, G, W, H, X, I, Y int32
	var J, Z, K, aa, bc, bd, be, bf, ab, bg, bh, bi, bj, ac, bk, bl int32
	var bm, bn, ad, bo, bp, bq, br, ae, bs, bt, bu, bv, af, bw, bx, by int32
	var bz, ag, bA, bB, ah, f, ai, L, bC, g, bD, bE, bF, h, aj, ak int32
	var N, al, O, am, P, an, Q, ao, R, ap, i, aq, ar, S, as, bG int32
	var at, bH, au, bI, bJ, bK, bL, av, bM, bN, bO, bP, aw, bQ, bR, bS int32
	var bT, ax, bU, bV, bW, bX, ay, bY, bZ, b0, b1, az, b2, b3, aA, j int32
	var aB, k, b4, b5, b6, b7, b8, b9, ca, l, n, aC, aD, o, aE, aF int32
	var p, aG, aH, q, aI, aJ, r, aK, aL, s, aM, aN, t, aO, aP, u int32
	var aQ, aR, c, cb, aS, aT, aU, cc, cd, ce, v, aV, aW, w, aX, aY int32
	var x, aZ, a0, y, a1, a2, z, a3, a4, A, a5, a6, B, a7, a8, a9 int32
	var e int32
	var C, cf, cg, ch, ci int64
	_, _, _ = bF, cb, ce
	ba = m.G0
	b = ba - 144
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	cf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 68419
	cb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aS = c + 4318
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	if l2 < 1 {
		goto K
	}
	aT = 7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if l2 < 1 {
		goto M
	}
	aU = c + 18628
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, c+88888, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	a9 = m.G1
	Fn8860(m, a9+68034, 178, a9+2241)
	a = m.M
	e = 0
b:
	m.G0 = b + 144
	return e
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = Fn8961(m, b4, b5, b6, b7, b8, b9, ca, k)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		e = l
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		e = l
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = l
	goto b
s:
	switch l2 + -1 {
	case 0:
		ar = 0
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto O
	default:
		goto H
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
t:
	bc = m.G1
	bd = Fn8960(m, l3, l1+l2<<2, b+64, b+112, l2, D, bc+68419)
	a = m.M
	if bd < 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be != 0 {
		goto P
	}
	bf = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ab {
		goto Q
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ab + 1
Q:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
P:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi != 0 {
		goto R
	}
	bj = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ac {
		goto S
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac + 1
S:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		goto T
	}
	bn = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ad {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad + 1
U:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bq != 0 {
		goto V
	}
	br = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ae {
		goto W
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae + 1
W:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
V:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bu != 0 {
		goto X
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto Y
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
Y:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
X:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if by != 0 {
		goto Z
	}
	bz = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ag {
		goto aa
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ag + 1
aa:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ah != 0 {
		L = ah
		goto ab
	}
	f = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	L = f
ab:
	if l2 != 0 {
		k = L
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bC != 0 {
		k = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 89434
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, g+88888, b+32)
	a = m.M
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto t
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	goto u
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	goto v
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	goto x
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	goto y
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < as {
		at = ar
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = as + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = bG
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if at != 0 {
		goto al
	}
	bH = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < au {
		goto am
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = au + 1
am:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
al:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK != 0 {
		goto an
	}
	bL = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < av {
		goto ao
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = av + 1
ao:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
an:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO != 0 {
		goto ap
	}
	bP = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aw {
		goto aq
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aw + 1
aq:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS != 0 {
		goto ar
	}
	bT = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ax {
		goto as
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = ax + 1
as:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW != 0 {
		goto at
	}
	bX = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ay {
		goto au
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = ay + 1
au:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b0 != 0 {
		goto av
	}
	b1 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < az {
		goto aw
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = az + 1
aw:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
av:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA != 0 {
		k = aA
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	k = j
	goto c
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	ar = i
	goto A
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	goto B
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto C
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto D
F:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto E
O:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	goto F
I:
	aS = c + 5029
	goto J
K:
	aT = 1
	goto L
M:
	aU = c + 89434
	goto N
}
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, V, br, y, W, K, X, L, Y, bs, bt, N, Z, O, aa int32
	var z, bu, bv, bw, bx, by, ab, P, Q, ac, bz, ad, ae, R, o, p int32
	var bA, bB, bC, bD, af, bE, i, e, ag, ah, ai, bF, bG, aj, bH, bI int32
	var bJ, q, ak, bK, bL, A, al, am, an, ao, ap, aq, bM, f, ar, S int32
	var B, bN, bO, as, at, bP, C, bQ, c, au, av, bR, bS, bT, aw, d int32
	var ax, bU, bV, ay, bW, bX, bY, r, az, bZ, b0, T, U, aA, aB, aC int32
	var aD, u, aE, s, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, b1 int32
	var b2, b3, aQ, g, b4, aR, b5, aS, b6, b7, v, aT, aU, j, aV, b8 int32
	var b9, D, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, E, k int32
	var l, n, a8, a9, ba, bb, bc, bd, be, bf, h, bg, t, F, bh, bi int32
	var G, bj, bk, w, H, ca, cb, cc, I, bl, bm, J, bn, bo, bp, x int32
	var cd int64
	_, _ = bw, cc
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	cd = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto o
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 80291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, z+88888, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bp = m.G1
	Fn8860(m, bp+80281, 284, bp+2241)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 80291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 18628
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, H+88888, b+32)
	a = m.M
	goto c
I:
	w = o + 2
	goto b
J:
	w = o + 3
	goto b
f:
	bE = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[306])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = m.G9
	bG = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[307])))
	if ai == bF {
		goto L
	}
	bH = m.G22
	if ai != bH {
		goto M
	}
L:
	bI = Fn9002(m, i, aj)
	a = m.M
	q = bI
N:
	if q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	ak = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483644), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if A != 0 {
		goto P
	}
	h = 285
a:
	bg = m.G1
	Fn8860(m, bg+80281, h, bg+2241)
	a = m.M
	t = 0
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = t
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		x = t
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
s:
	ab = (2 - l2) & 3
	if ab == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 56 + l2<<2
	ac = ab
R:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bz == 0 {
		w = P
		goto b
	}
	ad = P + 1
	ae = ac + -1
	if ae != 0 {
		P = ad
		Q = Q + 4
		ac = ae
		goto R
	}
	R = ad
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
S:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if bA == 0 {
		w = o
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bB != 0 {
		goto T
	}
	w = o + 1
	goto b
F:
	bx = m.G1
	by = Fn8960(m, l3, W, b+64, b+56, l2, y, bx+80291)
	a = m.M
	if by < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bs = m.G1
	bt = Fn8960(m, l3, W, b+64, b+56, l2, y, bs+80291)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto o
T:
	bC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bC == 0 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bD == 0 {
		goto J
	}
	af = o + 4
	if af != 2 {
		o = af
		p = p + 16
		goto S
	}
	goto f
M:
	bJ = m.Env.PyObject_GetItem(m, i, aj)
	a = m.M
	q = bJ
	goto N
t:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	goto a
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if l == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		h = n
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		h = n
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		h = n
		goto a
	}
	be = k
	bf = n
	goto t
h:
	k = S
	l = 0
	n = E
	goto g
v:
	E = 288
	goto h
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 <= 1073741823 {
		goto Y
	}
	h = 285
	goto a
P:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bM = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[306])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Z:
	S = 0
	B = 289
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[309])))
	as = m.Env.PySequence_Contains(m, i, bO)
	a = m.M
	if as < S {
		E = B
		goto h
	}
	at = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[310])))
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[311])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, bP, C, bQ)
	a = m.M
	if as != 1 {
		goto aa
	}
	if c == 0 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	d = c
x:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G9
	bV = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[309])))
	if ax == bU {
		goto ac
	}
	bW = m.G22
	if ax != bW {
		goto ad
	}
ac:
	bX = Fn9002(m, i, ay)
	a = m.M
	r = bX
ae:
	az = 288
	if r != 0 {
		goto af
	}
	k = d
	l = 0
	n = az
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aV = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	D = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483644), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if D != 0 {
		goto ag
	}
	h = 287
	goto a
aa:
	if c == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		g = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	g = c
A:
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[312])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aS == 0 {
		goto ai
	}
	b6 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	v = b6
aj:
	if v != 0 {
		goto ak
	}
	k = S
	l = g
	n = B
	goto g
ab:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto al
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, av, bS)
	a = m.M
	if bT == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aw = Fn8866(m, C)
	a = m.M
	if aw == 0 {
		goto v
	}
	d = aw
	goto x
ad:
	bY = m.Env.PyObject_GetItem(m, i, ay)
	a = m.M
	r = bY
	goto ae
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G28
	if bZ == b0 {
		goto am
	}
	u = d
	aE = b + 68
	s = 0
	aF = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aG = Fn8850(m, u, aE, aF)
	a = m.M
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if aG != 0 {
		j = aG
		goto i
	}
	aN = 0
	k = aN
	l = aN
	n = az
	goto g
am:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
ap:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = T
	aE = b + 64
	s = U
	aF = 2
	goto an
ah:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aP, b2)
	a = m.M
	if b3 == 0 {
		E = B
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn8866(m, C)
	a = m.M
	if aQ == 0 {
		E = B
		goto h
	}
	g = aQ
	goto A
ai:
	b7 = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	v = b7
	goto aj
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		j = v
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		j = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = v
	goto i
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		t = a2
		goto r
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	t = a4
	goto r
Y:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	a7 = 285
	if a6 != 0 {
		h = a7
		goto a
	}
	be = e
	bf = a7
	goto t
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bd, d, be, L, N, af, bf, bg, r, A, bh, bi, bj, B, ag int32
	var l, bk, ah, bl, ai, bm, C, bn, bo, bp, aj, ak, bq, c, s, al int32
	var am, br, O, bs, u, an, ao, bt, bu, bv, ap, b, v, bw, aq, bx int32
	var by, P, ar, bz, as, i, bA, bB, bC, bD, bE, D, at, au, bF, av int32
	var bG, E, Q, aw, ax, ay, az, aA, w, aB, R, S, T, bH, bI, aC int32
	var aD, bJ, U, aE, bK, aF, j, bL, bM, bN, bO, bP, F, aG, aH, bQ int32
	var bR, bS, bT, bU, aI, bV, V, bW, bX, bY, W, aJ, bZ, b0, b1, b2 int32
	var aK, b3, b4, b5, b6, k, b7, b8, b9, ca, cb, G, aL, aM, X, Y int32
	var n, cc, cd, e, aN, aO, aP, aQ, ce, aR, cf, aS, cg, ch, t, H int32
	var ci, cj, f, aT, aU, ck, cl, aV, aW, aX, aY, aZ, cm, cn, co, cp int32
	var Z, cq, aa, I, a0, g, cr, cs, a1, a2, a3, ct, J, ab, a4, a5 int32
	var a6, a7, a8, ac, ad, o, p, q, a9, h, K, ba, bb, bc, x int32
	var cu int64
	var cv, cw, y, z float64
	_, _ = bj, bp
	ae = 0
	bd = m.G0
	d = bd - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ae
	be = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cu
	if l3 == ae {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 34368
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 89434
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, C+88888, d)
	a = m.M
e:
	bc = m.G1
	Fn8860(m, bc+34333, 417, bc+2241)
	a = m.M
	x = 0
h:
	m.G0 = d + 80
	return x
o:
	s = 420
	al = 0
	if c == al {
		a8 = s
		goto p
	}
	am = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[310])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[314])))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, O, bs)
	a = m.M
	if u == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		b = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	b = u
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G27
	if v != bw {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = m.G27
	if aq != bx {
		goto F
	}
	cv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(cv, cw) != 0 {
		goto b
	}
	e = 1
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if e == 0 {
		goto G
	}
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[307])))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto H
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l, aR)
	a = m.M
	t = cg
I:
	H = 421
	if t == 0 {
		a8 = H
		goto p
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[315])))
	f = m.Env.PyNumber_Rshift(m, t, cj)
	a = m.M
	if f == 0 {
		ac = t
		ad = H
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G26
	if ck != cl {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aV&1 == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW <= 1073741823 {
		goto L
	}
	g = f
j:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = m.G26
	if cr != cs {
		goto M
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto N
	}
	h = g
f:
	K = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if K == 0 {
		x = h
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		x = h
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		x = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = h
	goto h
O:
	bq = m.Env.PyObject_GetAttr(m, l, ah)
	a = m.M
	c = bq
	goto o
P:
	if r == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
k:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[316])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ai == 0 {
		goto O
	}
	bm = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, ah)
	a = m.M
	c = bm
	goto o
m:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = B
	l = B
	goto k
n:
	bf = m.G1
	bg = Fn8960(m, l3, l1+l2<<2, d+64, d+76, l2, L, bf+34368)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bg < 0 {
		goto P
	}
	if l2 != 0 {
		l = r
		goto k
	}
	if r != 0 {
		l = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A + 34368
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A + 89434
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+88888, d+32)
	a = m.M
	goto e
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = N
	goto n
c:
	Fn8835(m, o)
	a = m.M
	Fn8835(m, p)
	a = m.M
	a9 = m.G1
	Fn8860(m, a9+34333, q, a9+2241)
	a = m.M
	h = al
	goto f
i:
	o = 0
	p = ac
	q = ad
	goto c
p:
	ac = 0
	ad = a8
	goto i
D:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ao, bu)
	a = m.M
	if bv != 0 {
		goto S
	}
	o = c
	p = 0
	q = s
	goto c
u:
	ap = Fn8866(m, O)
	a = m.M
	if ap != 0 {
		b = ap
		goto q
	}
	o = c
	p = 0
	q = s
	goto c
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
T:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(cc-cd == 0)
	goto a
d:
	if n < 0 {
		o = c
		p = b
		q = s
		goto c
	}
	e = n
	goto a
l:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	n = X
	goto d
g:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if k == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	b7 = m.G11
	if k == b7 {
		goto v
	}
	b8 = m.G12
	if k == b8 {
		goto v
	}
	b9 = m.G5
	if k != b9 {
		goto U
	}
v:
	ca = m.G11
	G = base.B2i32(k == ca)
V:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		n = G
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		n = G
		goto d
	}
	X = G
	Y = k
	goto l
W:
	b2 = m.G41
	if v != b2 {
		goto g
	}
	if c != b {
		goto X
	}
	e = 1
	goto a
Y:
	b0 = m.G41
	if aI != b0 {
		goto g
	}
	b1 = Fn9051(m, c, b)
	a = m.M
	e = b1
	goto a
b:
	e = 0
	goto a
E:
	bF = m.G26
	if v != bF {
		goto Z
	}
	if c == b {
		e = 1
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G26
	if av != bG {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != Q {
		goto ab
	}
	w = int32(uint32(E) >> 3)
ac:
	if w == 0 {
		e = 1
		goto a
	}
	if w == 1 {
		goto T
	}
	aB = w<<2 + 8
	R = c + aB
	S = w
	T = b + aB
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = bH - bI
	if uint32(S) < 2 {
		goto ae
	}
	aD = -4
	if aC == 0 {
		R = R + aD
		S = S + -1
		T = T + aD
		goto ad
	}
ae:
	e = base.B2i32(aC == 0)
	goto a
F:
	by = m.G26
	if aq != by {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(P) {
		goto af
	}
	ar = 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(y, base.F64_convert_i32_s(bz*(ar-P&3))) != 0 {
		goto b
	}
	e = ar
	goto a
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto b
	}
	as = P & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(as) {
		goto b
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
ah:
	i = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if i == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	bA = m.G11
	if i == bA {
		goto w
	}
	bB = m.G12
	if i == bB {
		goto w
	}
	bC = m.G5
	if i != bC {
		goto ai
	}
w:
	bD = m.G11
	D = base.B2i32(i == bD)
aj:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		n = D
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au == 0 {
		X = D
		Y = i
		goto l
	}
	n = D
	goto d
ag:
	if as == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ah
ai:
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	D = bE
	goto aj
Z:
	bQ = m.G10
	if v != bQ {
		goto ak
	}
	if c != b {
		goto al
	}
	e = 1
	goto a
aa:
	bJ = m.G27
	if av != bJ {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(U) {
		goto am
	}
	aE = 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(z, base.F64_convert_i32_s(bK*(aE-U&3))) != 0 {
		goto b
	}
	e = aE
	goto a
ab:
	aw = 3
	ax = E & aw
	if ax != Q&aw {
		e = 0
		goto a
	}
	ay = 0
	az = 3
	aA = int32(uint32(E) >> (uint(az) % 32))
	if base.B2i32(aA-int32(uint32(Q)>>(uint(az)%32)) != ay)&base.B2i32(ax != 1) != 0 {
		e = ay
		goto a
	}
	w = aA
	goto ac
am:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		goto b
	}
	aF = U & 3
	if base.F64_ge(z, float64(0)) == 0 {
		goto an
	}
	if 1 < uint32(aF) {
		goto b
	}
	if base.F64_lt(z, float64(1.073741824e+09)) != 0 {
		goto b
	}
ao:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if j == 0 {
		o = c
		p = b
		q = s
		goto c
	}
	bL = m.G11
	if j == bL {
		goto x
	}
	bM = m.G12
	if j == bM {
		goto x
	}
	bN = m.G5
	if j != bN {
		goto ap
	}
x:
	bO = m.G11
	F = base.B2i32(j == bO)
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		n = F
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH == 0 {
		X = F
		Y = j
		goto l
	}
	n = F
	goto d
an:
	if aF == 0 {
		goto b
	}
	if base.F64_gt(z, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto ao
ap:
	bP = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	F = bP
	goto aq
ak:
	bU = m.G32
	if v != bU {
		goto W
	}
	if c != b {
		goto ar
	}
	e = 1
	goto a
al:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = m.G10
	if bR != bS {
		goto g
	}
	bT = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	e = base.B2i32(bT != 0)
	goto a
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = m.G32
	if aI != bV {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V != bW {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bX != bY {
		goto b
	}
	W = 1
	if V == W {
		e = W
		goto a
	}
	aJ = 16
	bZ = m.Env.Memcmp(m, c+aJ, b+aJ, V)
	a = m.M
	if bZ == 0 {
		e = W
		goto a
	}
	goto b
X:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = m.G41
	if aK == b3 {
		b4 = Fn9052(m, c, b)
		a = m.M
		e = b4
		goto a
	}
	b5 = m.G32
	if aK != b5 {
		goto g
	}
	b6 = Fn9053(m, c, b)
	a = m.M
	e = b6
	goto a
U:
	cb = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	G = cb
	goto V
G:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		h = a5
		goto f
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	h = a7
	goto f
H:
	ch = m.Env.PyObject_GetAttr(m, l, aR)
	a = m.M
	t = ch
	goto I
y:
	if 1073741823 < aa {
		g = I
		goto j
	}
	a0 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		g = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = I
	goto j
z:
	if Z != 0 {
		goto as
	}
	o = f
	p = 0
	q = H
	goto c
J:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[317])))
	cp = m.Env.PyNumber_And(m, f, co)
	a = m.M
	Z = cp
	goto z
K:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aV&2 == 0 {
		aZ = aY
		goto at
	}
	aZ = 1073741824 - aY
at:
	cm = m.Env.PyLong_FromLong(m, aZ&15)
	a = m.M
	Z = cm
	goto z
L:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	aa = aX
	I = f
	goto y
as:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = cq
	I = Z
	goto y
A:
	if ab <= 1073741823 {
		goto au
	}
	h = J
	goto f
M:
	a3 = m.Env.PyNumber_Long(m, g)
	a = m.M
	if a3 == 0 {
		ac = g
		ad = H
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	J = a3
	ab = ct
	goto A
N:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	J = g
	ab = a2
	goto A
au:
	a4 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		h = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = J
	goto f
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, D, ag, O, ah, P, ai, bx, by, Q, aj, R, ak int32
	var E, bz, bA, bB, bC, bD, al, S, T, am, bE, an, ao, U, o, p int32
	var bF, bG, bH, bI, ap, r, bJ, V, bK, bL, bM, bN, s, aq, bO, W int32
	var bP, t, ar, as, bQ, bR, bS, at, e, bT, au, bU, av, bV, bW, j int32
	var aw, ax, bX, ay, bY, az, bZ, b0, l, c, aA, aB, aC, aD, X, b1 int32
	var aE, aF, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, F, Y, G int32
	var Z, aG, d, aH, cd, ce, cf, aI, n, aJ, aK, aL, cg, aa, ch, u int32
	var aM, aN, ci, cj, ck, aO, aP, aQ, aR, aS, f, cl, aT, cm, aU, cn int32
	var co, g, aV, aW, cp, cq, ab, ac, aX, aY, aZ, a0, q, v, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, ad, H, a9, ba, ae, bb, w, x, y, bc int32
	var bd, be, bf, bg, h, i, bh, z, A, bi, bj, bk, bl, k, I, bm int32
	var bn, J, bo, bp, B, K, cr, cs, ct, L, bq, br, N, bs, bt, bu int32
	var C int32
	var cu int64
	_, _ = bB, ct
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	cu = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 67
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+88888, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bu = m.G1
	Fn10105(m, bu+37, 91, bu+2256)
	a = m.M
	C = 0
e:
	m.G0 = b + 96
	return C
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 67
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 18628
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, K+88888, b+32)
	a = m.M
	goto c
J:
	B = o + 2
	goto b
K:
	B = o + 3
	goto b
f:
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[320])))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[321])))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[322])))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[323])))
	s = Fn10102(m, r+748208, bK, bL, bM, bN)
	a = m.M
	if s == 0 {
		goto L
	}
	aq = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[322])))
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[324])))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, W, bP)
	a = m.M
	if t == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		e = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	e = t
p:
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[325])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if av == 0 {
		goto N
	}
	bV = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	j = bV
O:
	if j == 0 {
		a8 = e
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
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[326])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto P
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, V, ay)
	a = m.M
	l = bZ
Q:
	if l != 0 {
		goto R
	}
	w = j
	x = 0
	y = 100
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		h = x
		i = y
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		h = x
		i = y
		goto a
	}
	be = w
	bf = x
	bg = y
S:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	i = bg
a:
	bh = m.G1
	Fn10105(m, bh+37, i, bh+2256)
	a = m.M
	z = h
	A = 0
T:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if z == 0 {
		k = A
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		k = A
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		k = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = A
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		C = k
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		C = k
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		C = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = k
	goto e
u:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto U
	}
	S = l2
	T = b + 56 + l2<<2
	am = al
V:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if bE == 0 {
		B = S
		goto b
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto V
	}
	U = an
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = U
	p = b + 56 + U<<2
W:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		B = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto X
	}
	B = o + 1
	goto b
G:
	bC = m.G1
	bD = Fn10190(m, l3, ag, b+64, b+56, l2, D, bC+67)
	a = m.M
	if bD < 0 {
		goto c
	}
	goto u
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bx = m.G1
	by = Fn10190(m, l3, ag, b+64, b+56, l2, D, bx+67)
	a = m.M
	if by < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
X:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto K
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto W
	}
	goto f
j:
	h = 0
	i = 100
	goto a
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ae = 0
	bb = 100
	if ad == ae {
		h = ae
		i = bb
		goto a
	}
	w = ad
	x = ae
	y = bb
	goto s
q:
	ad = 0
	H = a8
	goto v
k:
	cl = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[327])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aU == 0 {
		goto ac
	}
	cn = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, f, aT)
	a = m.M
	g = cn
ad:
	if g != 0 {
		goto ae
	}
	w = f
	x = n
	y = 101
	goto s
L:
	aS = m.G1
	Fn10105(m, aS+37, 96, aS+2256)
	a = m.M
	k = 0
	goto g
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto af
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, as, bR)
	a = m.M
	if bS == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	at = Fn10108(m, W)
	a = m.M
	if at == 0 {
		goto j
	}
	e = at
	goto p
N:
	bW = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	j = bW
	goto O
P:
	b0 = m.Env.PyObject_GetAttr(m, V, ay)
	a = m.M
	l = b0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c = Fn10130(m, j, b+68, -2147483647)
	a = m.M
	if c == 0 {
		ad = j
		H = l
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G10
	if X != b1 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto ah
	}
	d = c
l:
	aH = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Fn10198(m, b+84, cf+4, aI<<25>>31+int32(uint32(aI)>>2)&7)
	a = m.M
	if n == 0 {
		a8 = d
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aL = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[322])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[324])))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aa, ch)
	a = m.M
	if u == 0 {
		goto ai
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		f = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
	f = u
	goto k
aj:
	if 1073741823 < Y {
		goto j
	}
	aP = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	aQ = 100
	aR = 0
	if aP != 0 {
		h = aR
		i = aQ
		goto a
	}
	be = c
	bf = aR
	bg = aQ
	goto S
A:
	if 1073741823 < Z {
		d = G
		goto l
	}
	aG = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		d = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = G
	goto l
ag:
	b2 = m.G26
	if X != b2 {
		goto ak
	}
	b3 = m.G26
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = b5
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == 0 {
		goto aj
	}
	G = F
	Z = Y
	goto A
ah:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	G = c
	Z = aF
	goto A
ak:
	b6 = m.G27
	if X == b6 {
		b7 = m.G27
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
		b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = b9
		goto B
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[330])))
	cc = m.Env.PyObject_Format(m, c, cb)
	a = m.M
	F = cc
	goto B
ai:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto C
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aN, cj)
	a = m.M
	if ck != 0 {
		goto al
	}
	h = n
	i = 101
	goto a
C:
	aO = Fn10108(m, aa)
	a = m.M
	if aO != 0 {
		f = aO
		goto k
	}
	h = n
	i = 101
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ac:
	co = m.Env.PyObject_GetAttr(m, f, aT)
	a = m.M
	g = co
	goto ad
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G28
	if cp == cq {
		goto am
	}
	q = 0
	v = g
	a1 = b + 64 | 4
	a2 = -2147483645
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a3 = Fn10130(m, v, a1, a2)
	a = m.M
	if q == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if a3 != 0 {
		z = n
		A = a3
		goto T
	}
	h = n
	i = 101
	goto a
am:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	q = ac
	v = ab
	a1 = b + 64
	a2 = 4
	goto an
}
